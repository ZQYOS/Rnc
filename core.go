package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

const port = "42438"

type Peer struct {
	Kind               string
	ID, Name, OS, Addr string
	Seen               int64
}
type Pending struct {
	Peer
	Code  string
	Until int64
}
type Config struct {
	DraftShortcut              string
	Language                   string
	Kind, Shortcut, ShortcutID string
	Sound, Notify, Private     bool
	Name, Inbox                string
	Key                        []byte
	Friends                    map[string]Peer
	Default                    string
}
type Event struct {
	PeerID              string
	When, Title, Status string
	Done, Total         int64
}
type App struct {
	shortcutSaves chan shortcutSave
	shortcutError string
	recordUntil   time.Time
	alert         func(string, bool, bool)
	sync.Mutex
	dir, id, token string
	cert           tls.Certificate
	cfg            Config
	near           map[string]Peer
	verified       map[string]int64
	started        int64
	pending        map[string]Pending
	events         []*Event
	receive        sync.Mutex
	sessions       map[string]*session
}

func save(path string, v any) error {
	b, e := json.MarshalIndent(v, "", "  ")
	if e != nil {
		return e
	}
	f, e := os.CreateTemp(filepath.Dir(path), "tmp")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(b)
	c := f.Close()
	if e != nil {
		return e
	}
	if c != nil {
		return c
	}
	return os.Rename(f.Name(), path)
}
func digest(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
func random() string         { var b [32]byte; rand.Read(b[:]); return fmt.Sprintf("%x", b) }
func load(dir string) (*App, error) {
	a := &App{verified: map[string]int64{}, started: time.Now().Unix(), dir: dir, token: random(), near: map[string]Peer{}, pending: map[string]Pending{}, sessions: map[string]*session{}}
	if e := os.MkdirAll(dir, 0700); e != nil {
		return nil, e
	}
	b, e := os.ReadFile(filepath.Join(dir, "config.json"))
	if os.IsNotExist(e) {
		home, _ := os.UserHomeDir()
		name, _ := os.Hostname()
		_, k, _ := ed25519.GenerateKey(rand.Reader)
		a.cfg = Config{Name: name, Inbox: filepath.Join(home, "Downloads", "Rnc"), Key: k, Friends: map[string]Peer{}}
		if e = a.persist(); e != nil {
			return nil, e
		}
	} else if e != nil {
		return nil, e
	} else if e = json.Unmarshal(b, &a.cfg); e != nil {
		return nil, e
	}
	if len(a.cfg.Key) != 64 || a.cfg.Friends == nil {
		return nil, fmt.Errorf("设备配置损坏")
	}
	k := ed25519.PrivateKey(a.cfg.Key)
	t := &x509.Certificate{SerialNumber: big.NewInt(1), NotBefore: time.Unix(0, 0), NotAfter: time.Date(2100, 1, 1, 0, 0, 0, 0, time.UTC)}
	der, e := x509.CreateCertificate(rand.Reader, t, t, k.Public(), k)
	if e != nil {
		return nil, e
	}
	a.cert = tls.Certificate{Certificate: [][]byte{der}, PrivateKey: k}
	a.id = digest(der)
	h, _ := os.ReadFile(filepath.Join(dir, "history.json"))
	json.Unmarshal(h, &a.events)
	for _, ev := range a.events {
		if ev.Status == "传输中" {
			ev.Status = "已中断"
		}
	}
	return a, nil
}
func (a *App) persist() error { return save(filepath.Join(a.dir, "config.json"), a.cfg) }
func (a *App) self() Peer {
	a.Lock()
	defer a.Unlock()
	kind := a.cfg.Kind
	if kind == "" {
		kind = detectOnce()
	}
	return Peer{ID: a.id, Name: a.cfg.Name, OS: runtime.GOOS, Kind: kind}
}
func (a *App) trusted(id string) bool {
	a.Lock()
	defer a.Unlock()
	_, ok := a.cfg.Friends[id]
	return ok
}
func (a *App) network() *http.Server {
	return &http.Server{Handler: http.HandlerFunc(a.remote), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 2 * time.Minute, WriteTimeout: 3 * time.Minute, IdleTimeout: 15 * time.Second, MaxHeaderBytes: 8192, TLSConfig: &tls.Config{MinVersion: tls.VersionTLS13, Certificates: []tls.Certificate{a.cert}, ClientAuth: tls.RequireAnyClientCert}}
}
func (a *App) client(id string) *http.Client {
	return &http.Client{Timeout: 150 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }, Transport: &http.Transport{TLSClientConfig: &tls.Config{Certificates: []tls.Certificate{a.cert}, MinVersion: tls.VersionTLS13,
		// Self-signed devices use the exact paired certificate as trust anchor.
		InsecureSkipVerify: true, VerifyConnection: func(s tls.ConnectionState) error {
			if len(s.PeerCertificates) == 0 || id != "" && digest(s.PeerCertificates[0].Raw) != id {
				return fmt.Errorf("设备证书不匹配")
			}
			return nil
		}},
		DialContext: (&net.Dialer{Timeout: 4 * time.Second}).DialContext}}
}
func (a *App) challenge(p Peer, s *tls.ConnectionState) (string, error) {
	b, e := s.ExportKeyingMaterial("EXPORTER-Rnc-pair-v1", nil, 8)
	if e != nil {
		return "", e
	}
	code := fmt.Sprintf("%06d", binary.BigEndian.Uint64(b)%1000000)
	a.Lock()
	defer a.Unlock()
	now := time.Now().Unix()
	for k, v := range a.pending {
		if v.Until <= now {
			delete(a.pending, k)
		}
	}
	if a.cfg.Private {
		return "", fmt.Errorf("仅已配对设备可见")
	}
	if len(a.pending) >= 8 || a.pending[p.ID].Until > now {
		return "", fmt.Errorf("已有配对请求，请先取消或等待过期")
	}
	a.pending[p.ID] = Pending{p, code, now + 120}
	return code, nil
}
func lanIP(ip net.IP) bool {
	return ip.To4() != nil && (ip.IsPrivate() || ip.IsLinkLocalUnicast())
}
func localIPs() []string {
	var ips []string
	addrs, _ := net.InterfaceAddrs()
	for _, v := range addrs {
		if n, ok := v.(*net.IPNet); ok && lanIP(n.IP) {
			ips = append(ips, n.IP.String())
		}
	}
	return ips
}
func (a *App) remote(w http.ResponseWriter, r *http.Request) {
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	if ip := net.ParseIP(host); !ip.IsLoopback() && !lanIP(ip) {
		w.WriteHeader(403)
		return
	}
	if r.Method != "POST" || r.TLS == nil || len(r.TLS.PeerCertificates) == 0 {
		w.WriteHeader(403)
		return
	}
	id := digest(r.TLS.PeerCertificates[0].Raw)
	if r.URL.Path == "/pair" || r.URL.Path == "/hello" {
		if a.privateMode() && (!a.trusted(id) || r.URL.Path == "/pair") {
			w.WriteHeader(403)
			return
		}
		var p Peer
		if json.NewDecoder(io.LimitReader(r.Body, 2048)).Decode(&p) != nil || p.ID != id || p.ID == a.id || len(p.Name) > 128 {
			w.WriteHeader(400)
			return
		}

		p.Addr = net.JoinHostPort(host, port)
		a.authenticated(p)
		if r.URL.Path == "/pair" {
			if _, e := a.challenge(p, r.TLS); e != nil {
				http.Error(w, e.Error(), 409)
				return
			}
		}
		json.NewEncoder(w).Encode(a.self())
		return
	}
	if !a.trusted(id) {
		http.Error(w, "请在两端完成配对", 403)
		return
	}
	a.Lock()
	a.verified[id] = time.Now().Unix()
	a.Unlock()
	a.receiveFile(w, r, id)
}
func (a *App) contact(p Peer, pair bool) error {
	if a.privateMode() && (pair || !a.trusted(p.ID)) {
		return fmt.Errorf("请先在设置中关闭「仅已配对设备可见」")
	}
	c := a.client(p.ID)
	defer c.CloseIdleConnections()
	c.Timeout = 6 * time.Second
	path := "/hello"
	if pair {
		path = "/pair"
	}
	b, _ := json.Marshal(a.self())
	res, e := c.Post("https://"+p.Addr+path, "application/json", strings.NewReader(string(b)))
	if e != nil {
		return e
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return responseError(res)
	}
	var other Peer
	if json.NewDecoder(io.LimitReader(res.Body, 2048)).Decode(&other) != nil || other.ID != digest(res.TLS.PeerCertificates[0].Raw) || other.ID == a.id {
		return fmt.Errorf("设备身份无效")
	}
	other.Addr = p.Addr
	a.authenticated(other)
	if pair {
		_, e = a.challenge(other, res.TLS)
	}
	return e
}
func responseError(res *http.Response) error {
	b, _ := io.ReadAll(io.LimitReader(res.Body, 512))
	return fmt.Errorf("%d %s", res.StatusCode, strings.TrimSpace(string(b)))
}
func (a *App) observe(p Peer) {
	if p.ID == a.id || len(p.ID) != 64 || len(p.Name) > 128 || len(p.OS) > 16 {
		return
	}
	a.Lock()
	defer a.Unlock()
	if _, known := a.cfg.Friends[p.ID]; a.cfg.Private && !known {
		return
	}
	if !validKind(p.OS, p.Kind) {
		p.Kind = ""
	}
	p.Seen = time.Now().Unix()
	for id, x := range a.near {
		if x.Seen+120 < p.Seen {
			delete(a.near, id)
		}
	}
	if len(a.near) < 256 {
		a.near[p.ID] = p
	}
}
func (a *App) discover() {
	go a.heartbeat()
	u, e := net.ListenUDP("udp4", &net.UDPAddr{Port: 42438})
	if e != nil {
		log.Print(e)
		return
	}
	go func() {
		for {
			if a.privateMode() {
				time.Sleep(4 * time.Second)
				continue
			}
			b, _ := json.Marshal(a.self())

			addrs, _ := net.InterfaceAddrs()
			for _, addr := range addrs {
				n, ok := addr.(*net.IPNet)
				if !ok || !lanIP(n.IP) || len(n.Mask) != 4 {
					continue
				}
				ip := append(net.IP(nil), n.IP.To4()...)
				for i := range ip {
					ip[i] |= ^n.Mask[i]
				}
				if bits, _ := n.Mask.Size(); bits >= 8 && bits <= 30 {
					u.WriteToUDP(b, &net.UDPAddr{IP: ip, Port: 42438})
				}
			}
			time.Sleep(4 * time.Second)
		}
	}()
	buf := make([]byte, 2048)
	for {
		n, src, e := u.ReadFromUDP(buf)
		if e != nil {
			return
		}
		var p Peer
		if lanIP(src.IP) && json.Unmarshal(buf[:n], &p) == nil {
			if a.privateMode() && !a.trusted(p.ID) {
				continue
			}
			p.Addr = net.JoinHostPort(src.IP.String(), port)
			a.observe(p)
		}
	}
}

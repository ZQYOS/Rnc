package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"github.com/energye/systray"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

//go:embed frontend/swallow.png
var smallIcon []byte

//go:embed packaging/icons/Rnc.ico
var icon []byte

var local = func() string {
	if os.Getenv("RNC_LOOPBACK") == "1" && os.Getenv("RNC_HOME") != "" {
		return "127.0.0.1:42449"
	}
	return "127.0.0.1:42439"
}()

type Action struct {
	DraftShortcut                 string
	Kind                          string
	Op, ID, Code, Name, Inbox, IP string
	Paths                         []string
	On                            bool
}

func (a *App) action(x Action) error {
	if x.Op == "settings" && a.shortcutSaves != nil {
		req := shortcutSave{x, make(chan error, 1)}
		select {
		case a.shortcutSaves <- req:
			return <-req.done
		case <-time.After(4 * time.Second):
			return fmt.Errorf("快捷键服务无响应，请重试")
		}
	}
	return a.applyAction(x, nil)
}

func (a *App) applyAction(x Action, register func(string) (shortcutHit, error)) error {
	if x.Op == "language" {
		return a.setLanguage(x.Code)
	}
	if x.Op == "classic" {
		return classicMenu(x.On)
	}
	if x.Op == "sound" || x.Op == "notify" || x.Op == "private" {
		return a.preference(x)
	}
	if x.Op == "show" {
		go show()
		return nil
	}
	if x.Op == "add" {
		ip := net.ParseIP(strings.TrimSpace(x.IP))
		if !lanIP(ip) {
			return fmt.Errorf("请输入局域网 IPv4 地址")
		}
		return a.contact(Peer{Addr: net.JoinHostPort(ip.String(), port)}, false)
	}
	if x.Op == "startup" {
		return autostart(x.On)
	}
	if x.Op == "pair" {
		a.Lock()
		p, ok := a.near[x.ID]
		a.Unlock()
		if !ok {
			return fmt.Errorf("设备已离线")
		}
		return a.contact(p, true)
	}
	a.Lock()
	defer a.Unlock()
	switch x.Op {
	case "recordShortcut":
		a.recordUntil = time.Time{}
		if x.On {
			a.recordUntil = time.Now().Add(3 * time.Second)
		}
		return nil
	case "open":
		if e := os.MkdirAll(a.cfg.Inbox, 0700); e != nil {
			return e
		}
		go open(a.cfg.Inbox)
		return nil
	case "settings":
		if e := a.validateShortcut(x); e != nil {
			return e
		}
		if strings.TrimSpace(x.Name) == "" || len(x.Name) > 128 || !filepath.IsAbs(x.Inbox) {
			return fmt.Errorf("请填写设备名和完整的接收目录路径")
		}
		if e := os.MkdirAll(x.Inbox, 0700); e != nil {
			return e
		}
		if x.Code == "" && x.DraftShortcut != "" {
			if _, err := parseCombination(x.DraftShortcut, runtime.GOOS); err != nil {
				return err
			}
		}
		old := a.cfg
		if register != nil {
			a.recordUntil = time.Time{}
			if _, err := register(x.Code); err != nil {
				a.restoreShortcut(old.Shortcut, register)
				return err
			}
			a.shortcutError = ""
		}
		if x.Code == "" {
			x.ID = ""
		}

		if x.Code != "" {
			a.cfg.DraftShortcut = x.Code
		} else if x.DraftShortcut != "" {

			a.cfg.DraftShortcut = x.DraftShortcut
		}
		a.cfg.Shortcut = x.Code
		a.cfg.ShortcutID = x.ID
		a.cfg.Kind = x.Kind
		a.cfg.Name = strings.TrimSpace(x.Name)
		a.cfg.Inbox = filepath.Clean(x.Inbox)
		if err := a.persist(); err != nil {
			a.cfg = old
			if register != nil {
				a.restoreShortcut(old.Shortcut, register)
			}
			return err
		}
		return nil
	case "accept", "cancel":
		v, ok := a.pending[x.ID]
		if !ok || v.Until < time.Now().Unix() || v.Code != x.Code {
			return fmt.Errorf("配对请求已过期")
		}
		delete(a.pending, x.ID)
		if x.Op == "accept" {
			a.cfg.Friends[x.ID] = v.Peer
			a.verified[x.ID] = time.Now().Unix()
		}
	case "default":
		if p, ok := a.cfg.Friends[x.ID]; !ok || p.OS == runtime.GOOS {
			return fmt.Errorf("请选择另一平台的已配对设备")
		}
		a.cfg.Default = x.ID
	case "forget":
		if x.ID == a.cfg.ShortcutID {
			a.cfg.Shortcut = ""
			a.cfg.ShortcutID = ""
		}
		if a.cfg.Default == x.ID {
			a.cfg.Default = ""
		}
		delete(a.verified, x.ID)
		delete(a.cfg.Friends, x.ID)
		delete(a.near, x.ID)
		delete(a.pending, x.ID)
	case "send":
		if x.ID == "" {
			x.ID = a.cfg.Default
		}
		var targets []Peer
		for id, p := range a.cfg.Friends {
			if x.ID == id || x.ID == "" && (p.OS != runtime.GOOS) {
				if n, ok := a.near[id]; ok {
					p.Addr = n.Addr
				}
				targets = append(targets, p)
			}
		}
		if len(targets) != 1 || len(x.Paths) == 0 {
			return fmt.Errorf("请先配对一台对端设备，多台时请在管理页选择目标")
		}
		p := targets[0]
		go func() {
			for _, path := range x.Paths {
				if !a.trusted(p.ID) {
					return
				}
				if e := a.send(p, path); e != nil {
					log.Print(e)
				}
			}
		}()
		return nil
	default:
		return fmt.Errorf("未知操作")
	}
	return a.persist()
}
func (a *App) ui(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; base-uri 'none'; frame-ancestors 'none'")
	if r.Host != local {
		w.WriteHeader(403)
		return
	}
	if r.Method != "POST" || r.Header.Get("Authorization") != "Bearer "+a.token {
		w.WriteHeader(403)
		return
	}
	var x Action
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<20)).Decode(&x) != nil {
		w.WriteHeader(400)
		return
	}
	if x.Op == "state" {
		me := a.self()
		a.Lock()
		defer a.Unlock()
		_, err := os.Stat(launchPath())
		json.NewEncoder(w).Encode(map[string]any{"language": a.cfg.Language, "english": englishFor(a.cfg.Language), "me": me, "kind": a.cfg.Kind, "draftShortcut": a.cfg.DraftShortcut, "shortcut": a.cfg.Shortcut, "shortcutID": a.cfg.ShortcutID, "shortcutError": a.shortcutError, "modern": hasModernMenu(), "classic": classicEnabled(), "started": a.started, "verified": a.verified, "ips": localIPs(), "preferred": a.cfg.Default, "friends": a.cfg.Friends, "near": a.near, "pending": a.pending, "history": a.events, "inbox": a.cfg.Inbox, "sound": a.cfg.Sound, "notify": a.cfg.Notify, "private": a.cfg.Private, "startup": err == nil, "now": time.Now().Unix()})
		return
	}
	if e := a.action(x); e != nil {
		if x.Op == "send" {
			a.failure("右键发送", e)
		}
		http.Error(w, e.Error(), 400)
	}
}

func main() {
	base, e := os.UserConfigDir()
	if e != nil {
		log.Fatal(e)
	}
	dir := filepath.Join(base, "Rnc")
	if os.Getenv("RNC_HOME") != "" {
		dir = os.Getenv("RNC_HOME")
	}
	if e = os.MkdirAll(dir, 0700); e != nil {
		log.Fatal(e)
	}
	if f, err := os.OpenFile(filepath.Join(dir, "rnc.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600); err == nil {
		log.SetOutput(f)
	}
	args := os.Args[1:]
	bg := len(args) > 0 && args[0] == "--background"
	head := len(args) > 0 && args[0] == "--headless"
	var paths []string
	if len(args) > 0 && !bg && !head && args[0] != "--window" {
		paths = args
		if args[0] == "--send" {
			paths = args[1:]
		}
		for i, p := range paths {
			paths[i], e = filepath.Abs(p)
			if e != nil {
				log.Fatal(e)
			}
		}
	}
	tokenPath := filepath.Join(dir, "token")
	if len(args) > 0 && args[0] == "--window" {
		t, err := os.ReadFile(tokenPath)
		if err != nil {
			log.Fatal(err)
		}
		if err = desktop(string(t)); err != nil {
			log.Fatal(err)
		}
		return
	}
	ln, e := net.Listen("tcp4", local)
	if e != nil {
		for i := 0; i < 25; i++ {
			t, _ := os.ReadFile(tokenPath)
			if len(t) == 64 {
				op := "send"
				if len(paths) == 0 {
					if bg || head {
						return
					}
					op = "show"
				}
				b, _ := json.Marshal(Action{Op: op, Paths: paths})
				req, _ := http.NewRequest("POST", "http://"+local+"/api", bytes.NewReader(b))
				req.Header.Set("Authorization", "Bearer "+string(t))
				res, err := (&http.Client{Timeout: time.Second, Transport: &http.Transport{}}).Do(req)
				if err == nil {
					defer res.Body.Close()
					if res.StatusCode == 200 {
						return
					}
					if res.StatusCode == 400 {
						msg, _ := io.ReadAll(res.Body)
						log.Fatal(string(msg))
					}
				}
			}
			time.Sleep(100 * time.Millisecond)
		}
		log.Fatal(e)
	}
	a, e := load(dir)
	if e != nil {
		log.Fatal(e)
	}
	addr := ":" + port
	isolated := os.Getenv("RNC_LOOPBACK") == "1"
	if isolated {
		addr = "127.0.0.1:42448"
	}
	lan, e := net.Listen("tcp4", addr)
	if e != nil {
		log.Fatal(e)
	}
	if e = os.WriteFile(tokenPath, []byte(a.token), 0600); e != nil {
		log.Fatal(e)
	}
	defer os.Remove(tokenPath)
	if !head {
		a.shortcutSaves = make(chan shortcutSave)
	}
	go func() { log.Print(a.network().ServeTLS(lan, "", "")) }()
	if !isolated {
		go a.discover()
	}
	go (&http.Server{Handler: http.HandlerFunc(a.ui), ReadTimeout: 10 * time.Second, WriteTimeout: 75 * time.Second}).Serve(ln)
	go func() {
		for range time.Tick(time.Minute) {
			a.receive.Lock()
			a.expire()
			a.receive.Unlock()
		}
	}()
	if len(paths) > 0 {
		if err := a.action(Action{Op: "send", Paths: paths}); err != nil {
			a.failure("右键发送", err)
			log.Print(err)
		}
	}
	if head {
		select {}
	}
	systray.Run(func() {
		go a.shortcutLoop()

		if runtime.GOOS == "darwin" {
			systray.SetIcon(smallIcon)
		}
		registerService()
		if runtime.GOOS == "windows" {
			systray.SetIcon(icon)
		}
		a.Lock()
		en := englishFor(a.cfg.Language)
		a.Unlock()
		systray.SetTooltip("Rnc")
		menu := func(m systray.IMenu) {
			if m != nil {
				m.ShowMenu()
			}
		}
		systray.SetOnClick(menu)
		systray.SetOnRClick(menu)
		systray.CreateMenu()
		status := systray.AddMenuItem(textFor(en, "设备与传输", "Devices & transfers"), "")
		status.Click(func() { show() })
		inbox := systray.AddMenuItem(textFor(en, "打开接收目录", "Open received files"), "")
		inbox.Click(func() { a.action(Action{Op: "open"}) })
		quit := systray.AddMenuItem(textFor(en, "退出 Rnc", "Quit Rnc"), "")
		quit.Click(systray.Quit)
		go func() {
			last := ""
			for range time.Tick(time.Second) {
				a.Lock()
				current := englishFor(a.cfg.Language)
				title := textFor(current, "设备与传输", "Devices & transfers")
				for i, v := range a.events {
					if i == 0 && strings.HasPrefix(v.Status, "失败") {
						title = textFor(current, "传输失败 · 查看记录", "Transfer failed · View history")
					}
					if v.Status == "传输中" {
						title = fmt.Sprintf(textFor(current, "传输中 · %.0f%%", "Transferring · %.0f%%"), 100*float64(v.Done)/float64(max(1, v.Total)))
						break
					}
				}
				a.Unlock()
				if current != en {
					en = current
					inbox.SetTitle(textFor(en, "打开接收目录", "Open received files"))
					quit.SetTitle(textFor(en, "退出 Rnc", "Quit Rnc"))
				}
				if title != last {
					status.SetTitle(title)
					systray.SetTooltip("Rnc · " + title)
					last = title
				}
			}
		}()

		if !bg && len(paths) == 0 {
			go show()
		}
	}, func() {})
}

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func device(t *testing.T) (*App, Peer) {
	t.Helper()
	a, e := load(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	a.cfg.Inbox = t.TempDir()
	ln, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	srv := a.network()
	go srv.ServeTLS(ln, "", "")
	t.Cleanup(func() { srv.Close() })
	p := a.self()
	p.Addr = ln.Addr().String()
	return a, p
}
func accept(t *testing.T, a *App, id string) string {
	a.Lock()
	v := a.pending[id]
	a.Unlock()
	if e := a.action(Action{Op: "accept", ID: id, Code: v.Code}); e != nil {
		t.Fatal(e)
	}
	return v.Code
}
func TestDevices(t *testing.T) {
	a, pa := device(t)
	b, pb := device(t)
	root := filepath.Join(t.TempDir(), "照片 2026")
	os.MkdirAll(filepath.Join(root, "空目录"), 0700)
	data := bytes.Repeat([]byte("视频"), 1400000)
	for name, d := range map[string][]byte{"测试.mp4": data, "空.txt": {}} {
		if e := os.WriteFile(filepath.Join(root, name), d, 0600); e != nil {
			t.Fatal(e)
		}
	}
	if e := a.send(pb, root); e == nil {
		t.Fatal("local trust missing")
	}
	a.Lock()
	a.cfg.Friends[pb.ID] = pb
	a.Unlock()
	if e := a.send(pb, root); e == nil || !strings.Contains(e.Error(), "403") {
		t.Fatalf("unpaired %v", e)
	}
	if e := a.contact(pb, true); e != nil {
		t.Fatal(e)
	}
	if accept(t, a, pb.ID) != accept(t, b, pa.ID) {
		t.Fatal("code mismatch")
	}
	for _, name := range []string{"照片 2026", "照片 2026 (1)"} {
		if e := a.send(pb, root); e != nil {
			t.Fatal(e)
		}
		dir := filepath.Join(b.cfg.Inbox, name)
		got, e := os.ReadFile(filepath.Join(dir, "测试.mp4"))
		if e != nil || !bytes.Equal(got, data) {
			t.Fatal("content mismatch", e)
		}
		for _, n := range []string{"空目录", "空.txt"} {
			if _, e = os.Stat(filepath.Join(dir, n)); e != nil {
				t.Fatal(e)
			}
		}
	}
	if e := b.send(pa, filepath.Join(root, "空.txt")); e != nil {
		t.Fatal(e)
	}
	copy, e := load(a.dir)
	if e != nil || copy.id != pa.ID || !copy.trusted(pb.ID) {
		t.Fatal("identity not persisted", e)
	}
	if e = b.action(Action{Op: "forget", ID: pa.ID}); e != nil {
		t.Fatal(e)
	}
	if e = a.send(pb, root); e == nil {
		t.Fatal("revoked")
	}
	pb.ID = random()
	if e = a.contact(pb, false); e == nil {
		t.Fatal("wrong certificate")
	}
}
func TestResume(t *testing.T) {
	a, pa := device(t)
	b, pb := device(t)
	alerts := make(chan string, 3)
	b.Lock()
	b.cfg.Notify = true
	b.alert = func(body string, sound, notify bool) {
		if sound || !notify {
			t.Error("unexpected alert options")
		}
		alerts <- body
	}

	b.cfg.Friends[pa.ID] = pa
	b.Unlock()
	id := random()
	call := func(route string, data string, want int) Cursor {
		c := a.client(pb.ID)
		defer c.CloseIdleConnections()
		res, e := c.Post("https://"+pb.Addr+"/"+route+"job="+id, "application/octet-stream", strings.NewReader(data))
		if e != nil {
			t.Fatal(e)
		}
		defer res.Body.Close()
		if res.StatusCode != want {
			t.Fatal(res.Status)
		}
		var x Cursor
		json.NewDecoder(res.Body).Decode(&x)
		return x
	}
	for _, p := range []string{"../evil", "/etc", "a:b", "..", "a\\b"} {
		call("begin?", fmt.Sprintf(`[{"Path":%q}]`, p), 400)
	}
	m := `[{"Path":"a","Size":6}]`
	call("begin?", m, 200)
	call("chunk?at=0-0&", "abc", 200)
	call("chunk?at=0-0&", "abc", 200)
	if call("begin?", m, 200).Offset != 3 {
		t.Fatal("resume")
	}
	call("chunk?at=0-3&", "def", 200)
	call("chunk?at=0-3&", "def", 200)
	select {
	case body := <-alerts:
		if !strings.HasSuffix(body, " · a") {
			t.Fatal(body)
		}
	case <-time.After(time.Second):
		t.Fatal("alert missing")
	}
	select {
	case <-alerts:
		t.Fatal("duplicate alert")
	case <-time.After(50 * time.Millisecond):
	}
	got, e := os.ReadFile(filepath.Join(b.cfg.Inbox, "a"))
	if e != nil || string(got) != "abcdef" {
		t.Fatal(e)
	}
}
func TestUI(t *testing.T) {
	a, _ := device(t)
	for _, auth := range []bool{true, false} {
		r := httptest.NewRequest("POST", "http://"+local+"/api", strings.NewReader(`{"Op":"state"}`))
		if auth {
			r.Header.Set("Authorization", "Bearer "+a.token)
		}
		w := httptest.NewRecorder()
		a.ui(w, r)
		if (w.Code == http.StatusOK) != auth || strings.Contains(w.Body.String(), "Key") {
			t.Fatal(w.Code)
		}
	}
}

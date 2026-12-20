package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestModels(t *testing.T) {
	for label, want := range map[string]string{"Mac mini": "macmini", "MacBook Air": "macbook", "MacBook Pro": "macbook", "Mac Studio": "macstudio", "iMac": "imac", "Mac Pro": "macpro"} {
		if got := modelKind(label); got != want {
			t.Errorf("%s: %s", label, got)
		}
	}
	if validKind("windows", "macbook") || !validKind("windows", "laptop") || !validKind("windows", "desktop") {
		t.Fatal("invalid device class")
	}
}
func TestShortcutSettings(t *testing.T) {
	a, pa := device(t)
	b, pb := device(t)
	a.cfg.Friends[pb.ID] = pb
	b.cfg.Friends[pa.ID] = pa
	x := Action{Op: "settings", Name: "test", Inbox: t.TempDir(), Code: "J", ID: "unknown"}
	if a.action(x) == nil {
		t.Fatal("unknown target accepted")
	}
	x.ID = pb.ID
	x.Code = "JJ"
	if a.action(x) == nil {
		t.Fatal("invalid key accepted")
	}
	x.Code = "J"
	x.Kind = "macmini"
	if runtime.GOOS == "windows" {
		x.Kind = "desktop"
	}
	if err := a.action(x); err != nil {
		t.Fatal(err)
	}
	copy, err := load(a.dir)
	if err != nil || copy.cfg.ShortcutID != pb.ID || copy.cfg.Shortcut != "J" || copy.self().Kind != x.Kind {
		t.Fatal("preferences missing", err)
	}
	dir := t.TempDir()
	file := filepath.Join(dir, "发送测试.txt")
	if err = os.WriteFile(file, []byte("rnc"), 0600); err != nil {
		t.Fatal(err)
	}
	if err = copy.action(Action{Op: "send", ID: copy.cfg.ShortcutID, Paths: []string{file}}); err != nil {
		t.Fatal(err)
	}
	for range 100 {
		copy.Lock()
		ok := len(copy.events) > 0 && copy.events[0].Status == "已完成"
		copy.Unlock()
		if ok {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if v, e := os.ReadFile(filepath.Join(b.cfg.Inbox, filepath.Base(file))); e != nil || string(v) != "rnc" {
		t.Fatal("wrong destination", e)
	}
	if err = copy.action(Action{Op: "forget", ID: pb.ID}); err != nil || copy.cfg.Shortcut != "" || copy.cfg.ShortcutID != "" {
		t.Fatal("shortcut still bound", err)
	}
}

package main

import (
	"bytes"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// Opt-in because the test registers the built app with Launch Services.
func TestFinderService(t *testing.T) {
	previous := local
	local = "127.0.0.1:42449"
	defer func() { local = previous }()
	if os.Getenv("RNC_TEST_SERVICE") != "1" {
		t.Skip("set RNC_TEST_SERVICE=1 after ./build.sh")
	}
	if c, e := net.DialTimeout("tcp", local, time.Second); e == nil {
		c.Close()
		t.Fatal("exit Rnc first")
	}
	b, pb := device(t)
	pb.OS = "windows"
	dir := t.TempDir()
	a, e := load(dir)
	if e != nil {
		t.Fatal(e)
	}
	a.cfg.Friends[pb.ID] = pb
	if e = a.persist(); e != nil {
		t.Fatal(e)
	}
	b.Lock()
	b.cfg.Friends[a.id] = a.self()
	b.Unlock()
	app, _ := filepath.Abs("dist/Rnc.app")
	probe := filepath.Join(dir, "probe")
	if out, e := exec.Command("clang", "-framework", "Cocoa", "tests/probe.m", "-o", probe).CombinedOutput(); e != nil {
		t.Fatalf("%s %s", e, out)
	}
	if e = exec.Command("/System/Library/Frameworks/CoreServices.framework/Frameworks/LaunchServices.framework/Support/lsregister", "-f", app).Run(); e != nil {
		t.Fatal(e)
	}
	cmd := exec.Command(filepath.Join(app, "Contents/MacOS/Rnc"), "--background")
	cmd.Env = append(os.Environ(), "RNC_HOME="+dir, "RNC_LOOPBACK=1")
	cmd.Stderr = os.Stderr
	if e = cmd.Start(); e != nil {
		t.Fatal(e)
	}
	defer func() { cmd.Process.Kill(); cmd.Wait() }()
	time.Sleep(2 * time.Second)
	name := "本机测试 Rnc"
	source := filepath.Join(dir, name)
	os.Mkdir(source, 0700)
	data := bytes.Repeat([]byte("文件内容"), 500000)
	if e = os.WriteFile(filepath.Join(source, "视频.mp4"), data, 0600); e != nil {
		t.Fatal(e)
	}
	if out, e := exec.Command(probe, source).CombinedOutput(); e != nil {
		t.Fatalf("%v %s", e, out)
	}
	for range 80 {
		got, err := os.ReadFile(filepath.Join(b.cfg.Inbox, name, "视频.mp4"))
		if err == nil && bytes.Equal(got, data) {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	out, _ := os.ReadFile(filepath.Join(dir, "rnc.log"))
	t.Fatalf("service failed %s", out)
}

package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// Run against the packaged WebView. Each instance must mount Vue, call Go
// twice and quit on pipe closure, without stopping the background service.
func TestDesktop(t *testing.T) {
	previous := local
	local = "127.0.0.1:42449"
	defer func() { local = previous }()
	if os.Getenv("RNC_TEST_WINDOW") != "1" {
		t.Skip("requires graphical session and built app")
	}
	ln, e := net.Listen("tcp4", local)
	if e != nil {
		t.Fatal(e)
	}
	a, e := load(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(a.dir, "token"), []byte(a.token), 0600); e != nil {
		t.Fatal(e)
	}
	hits := make(chan struct{}, 8)
	server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a.ui(w, r)
		if r.Header.Get("Authorization") == "Bearer "+a.token {
			select {
			case hits <- struct{}{}:
			default:
			}
		}
	})}
	go server.Serve(ln)
	defer server.Close()
	exe := "dist/Rnc.app/Contents/MacOS/Rnc"
	if runtime.GOOS == "windows" {
		exe = "dist/windows/Rnc.exe"
	}
	for range 2 {
		ctx, stop := context.WithTimeout(context.Background(), 12*time.Second)
		defer stop()
		cmd := exec.CommandContext(ctx, exe, "--window")
		cmd.Env = append(os.Environ(), "RNC_HOME="+a.dir, "RNC_LOOPBACK=1")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		pipe, err := cmd.StdinPipe()
		if err != nil {
			t.Fatal(err)
		}
		if err = cmd.Start(); err != nil {
			t.Fatal(err)
		}
		wait := make(chan error, 1)
		go func() { wait <- cmd.Wait() }()
		for range 2 {
			select {
			case <-hits:
				fmt.Fprintln(pipe, "focus")
			case err := <-wait:
				b, _ := os.ReadFile(filepath.Join(a.dir, "rnc.log"))
				t.Fatalf("Vue bridge unavailable: %v %s", err, b)
			}
		}
		pipe.Close()
		if err = <-wait; err != nil {
			t.Fatal(err)
		}
		stop()
	}
}

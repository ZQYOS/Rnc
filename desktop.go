package main

import (
	"bufio"
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/exec"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
	wr "github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed all:frontend/dist
var assets embed.FS

// One ephemeral WebView per tray process. Closing the pipe also closes the window.
var window struct {
	sync.Mutex
	pipe io.WriteCloser
}

func show() {
	window.Lock()
	defer window.Unlock()
	if window.pipe != nil {
		if _, err := fmt.Fprintln(window.pipe, "focus"); err == nil {
			return
		}
	}
	exe, err := os.Executable()
	if err != nil {
		log.Print(err)
		return
	}
	cmd := exec.Command(exe, "--window")
	pipe, err := cmd.StdinPipe()
	if err != nil {
		log.Print(err)
		return
	}
	cmd.Stderr = log.Writer()
	if err = cmd.Start(); err != nil {
		log.Print(err)
		pipe.Close()
		return
	}
	window.pipe = pipe
	go func() {
		if err := cmd.Wait(); err != nil {
			log.Print(err)
		}
		window.Lock()
		defer window.Unlock()
		if window.pipe == pipe {
			window.pipe = nil
		}
	}()
}

type Desktop struct {
	ctx   context.Context
	token string
}

func (d *Desktop) Call(x Action) (string, error) {
	b, err := json.Marshal(x)
	if err != nil {
		return "", err
	}
	req, _ := http.NewRequest("POST", "http://"+local+"/api", bytes.NewReader(b))
	req.Header.Set("Authorization", "Bearer "+d.token)
	res, err := (&http.Client{Timeout: 70 * time.Second, Transport: localTransport}).Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if res.StatusCode != 200 {
		return "", fmt.Errorf("%s", bytes.TrimSpace(body))
	}
	return string(body), err
}

var localTransport = &http.Transport{}

func (d *Desktop) Pick(folder, en bool) ([]string, error) {
	if folder {
		p, err := wr.OpenDirectoryDialog(d.ctx, wr.OpenDialogOptions{Title: textFor(en, "选择文件夹", "Choose folder"), CanCreateDirectories: true})
		if p == "" {
			return nil, err
		}
		return []string{p}, err
	}
	return wr.OpenMultipleFilesDialog(d.ctx, wr.OpenDialogOptions{Title: textFor(en, "选择要发送的文件", "Choose files to send")})
}
func desktop(token string) error {
	d := &Desktop{token: token}
	files, _ := fs.Sub(assets, "frontend/dist")
	return wails.Run(&options.App{
		Title: "Rnc", Width: 780, Height: 550, MinWidth: 560, MinHeight: 460,
		AssetServer: &assetserver.Options{Assets: files},
		Mac:         &mac.Options{TitleBar: mac.TitleBarHiddenInset()},
		DragAndDrop: &options.DragAndDrop{EnableFileDrop: true, DisableWebViewDrop: true},
		Bind:        []interface{}{d},
		OnStartup:   func(ctx context.Context) { d.ctx = ctx },
		OnDomReady: func(ctx context.Context) {
			prepareWindow()
			go func() {
				sc := bufio.NewScanner(os.Stdin)
				for sc.Scan() {
					wr.WindowUnminimise(ctx)
					wr.WindowShow(ctx)
				}
				wr.Quit(ctx)
			}()
		},
	})
}

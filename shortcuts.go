package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

var detectOnce = sync.OnceValue(detectDevice)

func modelKind(model string) string {
	s := strings.ToLower(strings.ReplaceAll(model, " ", ""))
	for _, word := range []string{"macbook", "macmini", "imac", "macstudio", "macpro"} {
		if strings.Contains(s, word) {
			return word
		}
	}
	return "mac"
}
func validKind(os, k string) bool {
	if k == "" {
		return true
	}
	if os == "darwin" {
		return k == "mac" || k == "macbook" || k == "macmini" || k == "imac" || k == "macstudio" || k == "macpro"
	}
	return os == "windows" && (k == "desktop" || k == "laptop")
}
func (a *App) validateShortcut(x Action) error {
	if !validKind(runtime.GOOS, x.Kind) {
		return fmt.Errorf("设备类型不匹配")
	}
	if x.Code != "" {
		if _, err := parseCombination(x.Code, runtime.GOOS); err != nil {
			return err
		}
		if _, ok := a.cfg.Friends[x.ID]; !ok {
			return fmt.Errorf("请选择已配对设备")
		}
	}
	return nil
}

type shortcutHit int

const (
	globalHit shortcutHit = iota + 1
	fileManagerHit
)

func shortcutPaths(hit shortcutHit, selection, picker func() ([]string, error)) ([]string, error) {
	if hit == fileManagerHit {
		paths, err := selection()
		if err == nil && len(paths) > 0 {
			return paths, nil
		}
	}
	if hit == 0 {
		return nil, nil
	}
	return picker()
}

type shortcutSave struct {
	action Action
	done   chan error
}

func (a *App) restoreShortcut(old string, register func(string) (shortcutHit, error)) {
	a.shortcutError = ""
	if _, err := register(old); err != nil {
		a.shortcutError = err.Error()
	}
}

func (a *App) shortcutLoop() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	var last string
	busy := make(chan struct{}, 1)
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		// RegisterHotKey and PeekMessage must use the same Windows thread.
		select {
		case req := <-a.shortcutSaves:
			err := a.applyAction(req.action, pollShortcut)
			if err == nil {
				last = req.action.Code
			}
			req.done <- err
			continue
		case <-ticker.C:
		}
		a.Lock()
		key, id := a.cfg.Shortcut, a.cfg.ShortcutID
		peer, paired := a.cfg.Friends[id]
		lang := a.cfg.Language
		if time.Now().Before(a.recordUntil) {
			key = ""
		}
		a.Unlock()
		if _, err := parseCombination(key, runtime.GOOS); err != nil {
			key = ""
		}
		if key == "" && last == "" {
			continue
		}
		pressed, err := pollShortcut(key)
		previous := last
		last = key
		a.Lock()
		if err == nil {
			a.shortcutError = ""
		}
		if err != nil {
			a.shortcutError = err.Error()
		}
		a.Unlock()
		if pressed == 0 || key == "" || id == "" || !paired || previous != key {
			continue
		}
		select {
		case busy <- struct{}{}:
			go func() {
				defer func() { <-busy }()
				title := "Rnc · " + textFor(englishFor(lang), "发送到 ", "Send to ") + peer.Name
				paths, err := shortcutPaths(pressed, selectedPaths, func() ([]string, error) { return chooseShortcutFiles(title) })
				if err == nil && len(paths) > 0 {
					a.Lock()
					same := key == a.cfg.Shortcut && id == a.cfg.ShortcutID
					a.Unlock()
					if same {
						err = a.action(Action{Op: "send", ID: id, Paths: paths})
					}
				}
				if err != nil {
					a.failure("快捷键发送", err)
				}
			}()
		default:
		}
	}
}
func readSelection(cmd func(context.Context) *exec.Cmd) ([]string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	b, e := cmd(ctx).Output()
	if e != nil {
		return nil, fmt.Errorf("无法读取所选文件，请确认文件管理器权限")
	}
	return decodeSelection(b)
}
func decodeSelection(b []byte) ([]string, error) {
	var paths []string
	if len(b) == 0 {
		return nil, nil
	}
	if e := json.Unmarshal(b, &paths); e != nil {
		return nil, e
	}
	for i, p := range paths {
		paths[i] = filepath.Clean(p)
		if !filepath.IsAbs(p) {
			return nil, fmt.Errorf("请选择本机文件")
		}
	}
	return paths, nil
}

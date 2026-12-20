package main

/*
#cgo LDFLAGS: -framework UniformTypeIdentifiers -framework UserNotifications
#include <stdio.h>
#include <stdlib.h>
void registerRnc(void);
void rncDock(void);
int requestAlerts(void);
int englishUI(void);
void rncAlert(const char *, int, int,int);
*/
import "C"
import (
	"bytes"
	"encoding/xml"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"unsafe"
)

func moveNew(from, to string) error {
	a, b := C.CString(from), C.CString(to)
	defer C.free(unsafe.Pointer(a))
	defer C.free(unsafe.Pointer(b))
	n, e := C.renamex_np(a, b, C.RENAME_EXCL)
	if n != 0 {
		return e
	}
	return nil
}
func open(s string) { exec.Command("open", s).Run() }
func launchPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Library", "LaunchAgents", "local.rnc.app.plist")
}
func autostart(on bool) error {
	p := launchPath()
	if !on {
		return os.Remove(p)
	}
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	var buf bytes.Buffer
	xml.EscapeText(&buf, []byte(exe))
	if e = os.MkdirAll(filepath.Dir(p), 0700); e != nil {
		return e
	}
	return os.WriteFile(p, []byte(`<?xml version="1.0" encoding="UTF-8"?><plist version="1.0"><dict><key>Label</key><string>local.rnc.app</string><key>ProgramArguments</key><array><string>`+buf.String()+`</string><string>--background</string></array><key>RunAtLoad</key><true/></dict></plist>`), 0600)
}
func registerService() { C.registerRnc() }

func allowNotifications() error {
	if C.requestAlerts() == 0 {
		return errors.New("请在「系统设置 → 通知 → Rnc」允许通知，再打开此选项")
	}
	return nil
}
func platformAlert(body string, sound, notify, en bool) {
	text := C.CString(body)
	defer C.free(unsafe.Pointer(text))
	var s, n C.int
	if sound {
		s = 1
	}
	if notify {
		n = 1
	}
	var language C.int
	if en {
		language = 1
	}
	C.rncAlert(text, s, n, language)
}
func prepareWindow()         { C.rncDock() }
func classicMenu(bool) error { return errors.New("仅 Windows 支持此菜单") }
func classicEnabled() bool   { return false }
func hasModernMenu() bool    { return false }
func defaultEnglish() bool   { return C.englishUI() != 0 }

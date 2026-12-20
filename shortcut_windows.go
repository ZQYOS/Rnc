package main

import (
	"context"
	"fmt"
	"golang.org/x/sys/windows"
	"os/exec"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

func hidden(ctx context.Context, script string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return cmd
}
func detectDevice() string {
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	out, _ := hidden(ctx, `(Get-CimInstance Win32_SystemEnclosure).ChassisTypes`).Output()
	for _, v := range strings.Fields(string(out)) {
		switch v {
		case "8", "9", "10", "14", "30", "31", "32":
			return "laptop"
		}
	}
	return "desktop"
}

var user32 = windows.NewLazySystemDLL("user32.dll")
var registered string

func foregroundExplorer() uintptr {
	h, _, _ := user32.NewProc("GetForegroundWindow").Call()
	var buf [128]uint16
	user32.NewProc("GetClassNameW").Call(h, uintptr(unsafe.Pointer(&buf[0])), 128)
	switch windows.UTF16ToString(buf[:]) {
	case "CabinetWClass", "ExploreWClass":
		return h
	}
	return 0
}
func pollShortcut(key string) (shortcutHit, error) {
	changed := registered != key
	if changed {
		if registered != "" {
			user32.NewProc("UnregisterHotKey").Call(0, 123)
		}
		registered = ""
		if key != "" {
			c, err := parseCombination(key, "windows")
			if err != nil {
				return 0, err
			}
			ok, _, _ := user32.NewProc("RegisterHotKey").Call(0, 123, uintptr(0x4000|c.mods), uintptr(c.key))
			if ok == 0 {
				return 0, fmt.Errorf("快捷键已被占用或无法注册，请更换组合")
			}
			registered = key
		}
	}
	var msg [64]byte
	hit, _, _ := user32.NewProc("PeekMessageW").Call(uintptr(unsafe.Pointer(&msg[0])), 0, 0x312, 0x312, 1)
	if changed || registered == "" || hit == 0 {
		return 0, nil
	}
	if foregroundExplorer() != 0 {
		return fileManagerHit, nil
	}
	return globalHit, nil
}
func selectedPaths() ([]string, error) {
	h := foregroundExplorer()
	if h == 0 {
		return nil, nil
	}
	return readSelection(func(ctx context.Context) *exec.Cmd {
		return hidden(ctx, fmt.Sprintf(`
$ErrorActionPreference='Stop'
[Console]::OutputEncoding = New-Object Text.UTF8Encoding($false)
$views=@((New-Object -ComObject Shell.Application).Windows() | Where-Object { $_.HWND -eq %d -and $_.FullName -like '*\explorer.exe' })
if ($views.Count -ne 1) {throw 'Select a single Explorer view'}
$items=@($views[0].Document.SelectedItems() | Where-Object {$_.IsFileSystem} | ForEach-Object {$_.Path})
ConvertTo-Json -InputObject $items -Compress
`, h))
	})
}

func chooseShortcutFiles(title string) ([]string, error) {
	cmd := hidden(context.Background(), `
$ErrorActionPreference='Stop'
[Console]::OutputEncoding = New-Object Text.UTF8Encoding($false)
Add-Type -AssemblyName System.Windows.Forms
$dialog = New-Object System.Windows.Forms.OpenFileDialog
$dialog.Multiselect = $true
$dialog.Title = $env:RNC_PICK_TITLE
$owner = New-Object System.Windows.Forms.Form
$owner.ShowInTaskbar = $false
$owner.Opacity = 0
$owner.TopMost = $true
try {
 $owner.Show()
 $owner.Activate()
 if ($dialog.ShowDialog($owner) -eq 'OK') {
   ConvertTo-Json -InputObject @($dialog.FileNames) -Compress
 }
} finally { $dialog.Dispose(); $owner.Dispose() }
`)
	cmd.Env = append(cmd.Environ(), "RNC_PICK_TITLE="+title)
	b, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("无法打开文件选择框")
	}
	return decodeSelection(b)
}

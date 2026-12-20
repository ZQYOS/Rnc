package main

import (
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"unsafe"
)

func moveNew(from, to string) error {
	a, e := syscall.UTF16PtrFromString(from)
	if e != nil {
		return e
	}
	b, e := syscall.UTF16PtrFromString(to)
	if e != nil {
		return e
	}
	return syscall.MoveFile(a, b)
}
func open(s string) { exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", s).Run() }
func launchPath() string {
	return filepath.Join(os.Getenv("APPDATA"), "Microsoft", "Windows", "Start Menu", "Programs", "Startup", "Rnc.lnk")
}
func autostart(on bool) error {
	if !on {
		return os.Remove(launchPath())
	}
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	cmd := exec.Command("powershell.exe", "-NoProfile", "-Command", `$ErrorActionPreference='Stop'; $l=(New-Object -ComObject WScript.Shell).CreateShortcut($env:RNC_LINK);$l.TargetPath=$env:RNC_EXE;$l.Arguments='--background';$l.Save()`)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	cmd.Env = append(os.Environ(), "RNC_EXE="+exe, "RNC_LINK="+launchPath())
	return cmd.Run()
}
func registerService() {}
func prepareWindow()   {}

const shellRoot = `Software\Classes\AllFilesystemObjects\shell\RncSend`

func classicEnabled() bool {
	if hasModernMenu() {
		k, e := registry.OpenKey(registry.CURRENT_USER, `Software\Rnc`, registry.QUERY_VALUE)
		if e != nil {
			return true
		}
		defer k.Close()
		hide, _, _ := k.GetIntegerValue("HideCommand")
		return hide == 0
	}
	k, err := registry.OpenKey(registry.CURRENT_USER, shellRoot+`\command`, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	k.Close()
	return true
}
func classicMenu(on bool) error {
	if hasModernMenu() {
		k, _, e := registry.CreateKey(registry.CURRENT_USER, `Software\Rnc`, registry.SET_VALUE)
		if e != nil {
			return e
		}
		defer k.Close()
		var hide uint32
		if !on {
			hide = 1
		}
		return k.SetDWordValue("HideCommand", hide)
	}
	if !on {
		for _, suffix := range []string{`\command`, ""} {
			if err := registry.DeleteKey(registry.CURRENT_USER, shellRoot+suffix); err != nil && err != registry.ErrNotExist {
				return err
			}
		}
		return nil
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	k, _, err := registry.CreateKey(registry.CURRENT_USER, shellRoot, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	for name, value := range map[string]string{"": textFor(systemEnglish(), "发送到 Mac（Rnc）", "Send to Mac (Rnc)"), "Icon": `"` + exe + `",0`, "MultiSelectModel": "Document"} {
		if err = k.SetStringValue(name, value); err != nil {
			return err
		}
	}
	command, _, err := registry.CreateKey(registry.CURRENT_USER, shellRoot+`\command`, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer command.Close()
	return command.SetStringValue("", `"`+exe+`" --send "%1"`)
}

func hasModernMenu() bool {
	var size uint32
	code, _, _ := windows.NewLazySystemDLL("kernel32.dll").NewProc("GetCurrentPackageFullName").Call(uintptr(unsafe.Pointer(&size)), 0)
	return code == 122
}
func defaultEnglish() bool {
	lang, _, _ := windows.NewLazySystemDLL("kernel32.dll").NewProc("GetUserDefaultUILanguage").Call()
	return lang&0x3ff != 4
}

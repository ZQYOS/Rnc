package main

import (
	"bytes"
	"encoding/xml"
	"git.sr.ht/~jackmordaunt/go-toast/v2/wintoast"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"log"
)

const alertID = "local.rnc.app"

func allowNotifications() error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, `Software\Classes\AppUserModelId\`+alertID, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	return k.SetStringValue("DisplayName", "Rnc")
}
func platformAlert(body string, sound, notify, en bool) {
	if sound {
		windows.NewLazySystemDLL("user32.dll").NewProc("MessageBeep").Call(0x40)
	}
	if notify {
		var buf bytes.Buffer
		xml.EscapeText(&buf, []byte(body))
		payload := `<toast><visual><binding template="ToastGeneric"><text>` + textFor(en, "文件接收完成", "File received") + `</text><text>` + buf.String() + `</text></binding></visual><audio silent="true"/></toast>`
		if err := wintoast.Push(alertID, payload); err != nil {
			log.Print("Windows notification: ", err)
		}
	}
}

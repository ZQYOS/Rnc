package main

import (
	"fmt"
	"sync"
)

var systemEnglish = sync.OnceValue(defaultEnglish)

func englishFor(lang string) bool { return lang == "en" || lang == "" && systemEnglish() }
func textFor(en bool, zh, other string) string {
	if en {
		return other
	}
	return zh
}
func (a *App) setLanguage(lang string) error {
	if lang != "" && lang != "zh" && lang != "en" {
		return fmt.Errorf("Unknown language")
	}
	a.Lock()
	defer a.Unlock()
	old := a.cfg.Language
	a.cfg.Language = lang
	if err := a.persist(); err != nil {
		a.cfg.Language = old
		return err
	}
	return nil
}

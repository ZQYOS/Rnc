package main

import "testing"

func TestCombinations(t *testing.T) {
	for code, want := range map[string]combination{"J": {2, 74}, "Ctrl+J": {2, 74}, "Ctrl+Shift+J": {6, 74}, "Alt+9": {1, 57}, "Ctrl+Alt+F8": {3, 119}, "Cmd+Alt+K": {9, 75}, "": {}} {
		got, e := parseCombination(code, "darwin")
		if e != nil || got != want {
			t.Fatal(code, got, e)
		}
	}
	for _, code := range []string{"Shift+A", "Ctrl+Ctrl+J", "Ctrl+", "Ctrl+F13", "Alt+F4", "Cmd+X", "Ctrl+F12", "Ctrl+JJ", "Enter"} {
		if _, e := parseCombination(code, "windows"); e == nil {
			t.Fatal(code)
		}
	}
}
func TestLanguage(t *testing.T) {
	a, e := load(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	for _, lang := range []string{"en", "zh", ""} {
		if e = a.action(Action{Op: "language", Code: lang}); e != nil {
			t.Fatal(e)
		}
		b, e := load(a.dir)
		if e != nil || b.cfg.Language != lang {
			t.Fatal(lang, e)
		}
	}
	if a.setLanguage("unknown") == nil {
		t.Fatal("invalid language accepted")
	}
}

func TestGlobalShortcut(t *testing.T) {
	for _, tc := range []struct {
		hit                    shortcutHit
		selected, picked, want string
	}{
		{0, "old", "new", ""}, {globalHit, "old", "new", "new"}, {globalHit, "old", "", ""},
		{fileManagerHit, "selected", "new", "selected"}, {fileManagerHit, "", "new", "new"},
	} {
		paths := func(p string) ([]string, error) {
			if p == "" {
				return nil, nil
			}
			return []string{p}, nil
		}
		got, err := shortcutPaths(tc.hit, func() ([]string, error) {
			if tc.hit != fileManagerHit {
				t.Fatal("read background selection")
			}
			return paths(tc.selected)
		}, func() ([]string, error) { return paths(tc.picked) })
		if err != nil || (tc.want == "" && len(got) != 0) || (tc.want != "" && (len(got) != 1 || got[0] != tc.want)) {
			t.Fatal(tc, got, err)
		}
	}
}

func TestDisabledShortcutDraft(t *testing.T) {
	dir := t.TempDir()
	a, err := load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err = a.action(Action{Op: "settings", Name: "Test", Inbox: dir, DraftShortcut: "Ctrl+Alt+7"}); err != nil {
		t.Fatal(err)
	}
	b, err := load(dir)
	if err != nil || b.cfg.Shortcut != "" || b.cfg.DraftShortcut != "Ctrl+Alt+7" {
		t.Fatal("disabled shortcut not retained", err)
	}
}

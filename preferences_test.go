package main

import (
	"testing"
	"time"
)

func TestVisibility(t *testing.T) {
	a, pa := device(t)
	b, pb := device(t)
	c, pc := device(t)
	if a.cfg.Notify || a.cfg.Sound || a.cfg.Private {
		t.Fatal("defaults")
	}
	if err := b.contact(pa, true); err != nil {
		t.Fatal(err)
	}
	accept(t, a, pb.ID)
	accept(t, b, pa.ID)
	if err := c.contact(pa, true); err != nil {
		t.Fatal(err)
	}
	for _, op := range []string{"sound", "private"} {
		if err := a.action(Action{Op: op, On: true}); err != nil {
			t.Fatal(err)
		}
	}
	saved, err := load(a.dir)
	if err != nil || !saved.cfg.Private || !saved.cfg.Sound {
		t.Fatal("preferences not persisted", err)
	}
	a.observe(pc)
	a.Lock()
	_, ok := a.near[pc.ID]
	pending := len(a.pending)
	a.Unlock()
	if ok || pending != 0 {
		t.Fatal("private mode retained stranger")
	}
	for _, pair := range []bool{false, true} {
		if err := c.contact(pa, pair); err == nil {
			t.Fatal("unknown peer could query private device")
		}
		if err := a.contact(pc, pair); err == nil {
			t.Fatal("private device exposed identity")
		}
	}
	if err := b.contact(pa, false); err != nil {
		t.Fatal(err)
	}
	if err := a.contact(pb, false); err != nil {
		t.Fatal(err)
	}
	if err := a.action(Action{Op: "private", On: false}); err != nil {
		t.Fatal(err)
	}
	if err := c.contact(pa, false); err != nil {
		t.Fatal(err)
	}
}
func TestAlertRouting(t *testing.T) {
	a, _ := device(t)
	type event struct{ sound, notify bool }
	ch := make(chan event, 8)
	a.alert = func(_ string, s, n bool) { ch <- event{s, n} }
	for _, sound := range []bool{true, false} {
		for _, notify := range []bool{true, false} {
			for _, received := range []bool{true, false} {
				a.cfg.Sound = sound
				a.cfg.Notify = notify
				a.completed("", "demo", received)
				want := event{sound, notify && received}
				select {
				case got := <-ch:
					if got != want {
						t.Fatalf("got %v want %v", got, want)
					}
				case <-time.After(50 * time.Millisecond):
					if want != (event{}) {
						t.Fatal("missing alert")
					}
				}
			}
		}
	}
}

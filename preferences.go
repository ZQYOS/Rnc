package main

import (
	"fmt"
	"time"
)

func (a *App) preference(x Action) error {
	if x.Op == "notify" && x.On {
		if err := allowNotifications(); err != nil {
			return err
		}
	}
	a.Lock()
	defer a.Unlock()
	prev := a.cfg
	switch x.Op {
	case "notify":
		a.cfg.Notify = x.On
	case "sound":
		a.cfg.Sound = x.On
	case "private":
		a.cfg.Private = x.On
	default:
		return fmt.Errorf("未知设置")
	}
	if err := a.persist(); err != nil {
		a.cfg = prev
		return err
	}
	if a.cfg.Private {
		clear(a.pending)
		for id := range a.near {
			if _, ok := a.cfg.Friends[id]; !ok {
				delete(a.near, id)
			}
		}
	}
	return nil
}

func (a *App) completed(id, name string, received bool) {
	a.Lock()
	sound, notify := a.cfg.Sound, received && a.cfg.Notify
	sender := a.cfg.Friends[id].Name
	en := englishFor(a.cfg.Language)
	a.Unlock()
	if sound || notify {
		send := a.alert
		if send == nil {
			send = func(body string, s, n bool) { platformAlert(body, s, n, en) }
		}
		go send(sender+" · "+name, sound, notify)
	}
}

func (a *App) privateMode() bool { a.Lock(); defer a.Unlock(); return a.cfg.Private }

// Only send identity to peers whose pinned certificate has been verified.
func (a *App) refreshFriends() {
	a.Lock()
	peers := make([]Peer, 0, len(a.cfg.Friends))
	for id, p := range a.cfg.Friends {
		if n, ok := a.near[id]; ok {
			p.Addr = n.Addr
		}
		peers = append(peers, p)
	}
	a.Unlock()
	for _, p := range peers {
		go func() { _ = a.contact(p, false) }()
	}
}
func (a *App) heartbeat() {
	for {
		a.refreshFriends()
		time.Sleep(8 * time.Second)
	}
}

// Remember a newly verified address across restarts. Never persist UDP hints.
func (a *App) authenticated(p Peer) {
	a.observe(p)
	a.Lock()
	defer a.Unlock()
	old, ok := a.cfg.Friends[p.ID]
	if !ok {
		return
	}
	a.verified[p.ID] = time.Now().Unix()
	if !validKind(p.OS, p.Kind) {
		p.Kind = ""
	}
	if old.Addr != p.Addr || old.Kind != p.Kind || old.Name != p.Name {
		old.Kind = p.Kind
		old.Name = p.Name
		old.Addr = p.Addr
		a.cfg.Friends[p.ID] = old
		_ = a.persist()
	}
}

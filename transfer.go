package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"
)

const chunk = 4 << 20

type Entry struct {
	Path   string
	Size   int64
	Dir    bool
	source string
	stamp  time.Time
}
type Cursor struct {
	Index  int
	Offset int64
}
type session struct {
	Cursor
	items        []Entry
	stage, inbox string
	event        *Event
	last         time.Time
}

func valid(s string) bool {
	if !fs.ValidPath(s) || s == "." || !utf8.ValidString(s) || strings.ContainsAny(s, "\\:<>|?*\"") {
		return false
	}
	for _, c := range s {
		if c < 32 {
			return false
		}
	}
	for _, v := range strings.Split(s, "/") {
		if strings.TrimRight(v, " .") != v || !filepath.IsLocal(v) {
			return false
		}
	}
	return true
}
func scan(path string) ([]Entry, error) {
	var items []Entry
	e := filepath.WalkDir(path, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		info, e := d.Info()
		if e != nil {
			return e
		}
		if !info.IsDir() && !info.Mode().IsRegular() {
			return fmt.Errorf("不支持快捷链接或特殊文件 %s", p)
		}
		rel, e := filepath.Rel(filepath.Dir(path), p)
		rel = filepath.ToSlash(rel)
		if e != nil || !valid(rel) {
			return fmt.Errorf("文件名无法跨平台传输 %s", p)
		}
		size := info.Size()
		if info.IsDir() {
			size = 0
		}
		items = append(items, Entry{rel, size, info.IsDir(), p, info.ModTime()})
		return nil
	})
	return items, e
}
func total(items []Entry) int64 {
	var n int64
	for _, v := range items {
		n += v.Size
	}
	return n
}
func (a *App) start(title string, n int64, peer string) *Event {
	a.Lock()
	defer a.Unlock()
	v := &Event{PeerID: peer, When: time.Now().Format("01-02 15:04"), Title: title, Status: "传输中", Total: n}
	a.events = append([]*Event{v}, a.events...)
	if len(a.events) > 100 {
		a.events = a.events[:100]
	}
	return v
}
func (a *App) update(v *Event, n int64, status string) {
	a.Lock()
	defer a.Unlock()
	if n >= 0 {
		v.Done = n
	}
	v.Status = status
	if status != "传输中" {
		save(filepath.Join(a.dir, "history.json"), a.events)
	}
}

// Caller holds receive while reclaiming expired jobs.
func (a *App) expire() {
	for k, s := range a.sessions {
		if time.Since(s.last) > time.Hour {
			if s.stage != "" {
				os.RemoveAll(s.stage)
				a.update(s.event, -1, "已超时")
			}
			delete(a.sessions, k)
		}
	}
}
func (a *App) receiveFile(w http.ResponseWriter, r *http.Request, id string) {
	q := r.URL.Query()
	key := id + q.Get("job")
	if len(key) != 128 {
		w.WriteHeader(400)
		return
	}
	limit := int64(chunk)
	if r.URL.Path == "/begin" {
		limit = 16 << 20
	}
	b, e := io.ReadAll(http.MaxBytesReader(w, r.Body, limit))
	if e != nil {
		w.WriteHeader(413)
		return
	}
	a.receive.Lock()
	defer a.receive.Unlock()
	if !a.trusted(id) {
		w.WriteHeader(403)
		return
	}
	s := a.sessions[key]
	if s == nil && r.URL.Path == "/begin" {
		active := 0
		for _, v := range a.sessions {
			if v.stage != "" {
				active++
			}
		}
		if active >= 16 {
			http.Error(w, "接收任务过多", 429)
			return
		}
		var list []Entry
		if json.Unmarshal(b, &list) != nil || len(list) == 0 || len(list) > 100000 || strings.Contains(list[0].Path, "/") {
			w.WriteHeader(400)
			return
		}
		for i, x := range list {
			if !valid(x.Path) || x.Size < 0 || x.Size > 1<<46 || x.Dir && x.Size != 0 || i > 0 && (!list[0].Dir || !strings.HasPrefix(x.Path, list[0].Path+"/")) {
				w.WriteHeader(400)
				return
			}
		}
		a.Lock()
		inbox := a.cfg.Inbox
		name := a.cfg.Friends[id].Name
		a.Unlock()
		if e = os.MkdirAll(inbox, 0700); e != nil {
			http.Error(w, e.Error(), 500)
			return
		}
		dir, err := os.MkdirTemp(inbox, ".rnc-")
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		s = &session{items: list, inbox: inbox, stage: dir, event: a.start("接收 · "+name+" → "+list[0].Path, total(list), id)}
		a.sessions[key] = s
	}
	if s == nil {
		w.WriteHeader(404)
		return
	}
	s.last = time.Now()
	if r.URL.Path == "/chunk" && s.Index < len(s.items) && q.Get("at") == fmt.Sprintf("%d-%d", s.Index, s.Offset) {
		e = s.write(b)
		if e == nil && s.Index == len(s.items) {
			e = s.finish()
		}
		if e != nil {
			a.update(s.event, -1, "失败 · "+e.Error())
			os.RemoveAll(s.stage)
			delete(a.sessions, key)
			http.Error(w, e.Error(), 422)
			return
		}
		if s.stage == "" {
			a.update(s.event, s.event.Total, "已完成")
			a.completed(id, s.items[0].Path, true)
			s.items = nil
		} else {
			a.update(s.event, s.event.Done+int64(len(b)), "传输中")
		}
	}
	json.NewEncoder(w).Encode(s.Cursor)
}
func (s *session) write(b []byte) error {
	v := s.items[s.Index]
	if int64(len(b)) > v.Size-s.Offset || len(b) == 0 && v.Size > s.Offset {
		return fmt.Errorf("数据长度错误")
	}
	root, e := os.OpenRoot(s.stage)
	if e != nil {
		return e
	}
	defer root.Close()
	p := filepath.FromSlash(v.Path)
	if v.Dir {
		e = root.Mkdir(p, 0700)
	} else {
		flags := os.O_WRONLY | os.O_APPEND
		if s.Offset == 0 {
			flags |= os.O_CREATE | os.O_EXCL
		}
		f, err := root.OpenFile(p, flags, 0600)
		if err != nil {
			return err
		}
		_, e = f.Write(b)
		if c := f.Close(); e == nil {
			e = c
		}
	}
	if e != nil {
		return e
	}
	s.Offset += int64(len(b))
	if s.Offset == v.Size {
		s.Index++
		s.Offset = 0
	}
	return nil
}
func (s *session) finish() error {
	name := s.items[0].Path
	ext := filepath.Ext(name)
	if s.items[0].Dir || ext == name {
		ext = ""
	}
	for i := 0; ; i++ {
		dest := filepath.Join(s.inbox, name)
		if i > 0 {
			dest = filepath.Join(s.inbox, fmt.Sprintf("%s (%d)%s", strings.TrimSuffix(name, ext), i, ext))
		}
		if _, e := os.Lstat(dest); e == nil {
			continue
		} else if !os.IsNotExist(e) {
			return e
		}
		if e := moveNew(filepath.Join(s.stage, name), dest); e != nil {
			if os.IsExist(e) {
				continue
			}
			return e
		}
		os.Remove(s.stage)
		s.items[0].Path = filepath.Base(dest)
		s.stage = ""
		return nil
	}
}
func (a *App) failure(title string, e error) {
	a.update(a.start(title, 0, ""), 0, "失败 · "+e.Error())
}
func (a *App) send(p Peer, path string) error {
	if !a.trusted(p.ID) {
		return fmt.Errorf("请先完成本机配对")
	}

	items, e := scan(path)
	if e != nil {
		a.failure("发送 · "+filepath.Base(path), e)
		return e
	}
	ev := a.start("发送 · "+filepath.Base(path)+" → "+p.Name, total(items), p.ID)
	e = a.upload(p, items, ev)
	if e != nil {
		a.update(ev, -1, "失败 · "+e.Error())
	} else {
		a.update(ev, ev.Total, "已完成")
		a.completed(p.ID, filepath.Base(path), false)
	}
	return e
}
func (a *App) upload(p Peer, items []Entry, ev *Event) error {
	c := a.client(p.ID)
	defer c.CloseIdleConnections()
	job := random()
	manifest, _ := json.Marshal(items)
	var cur Cursor
	started := false
	buf := make([]byte, chunk)
	prefix := make([]int64, len(items)+1)
	for i, x := range items {
		prefix[i+1] = prefix[i] + x.Size
	}
	for retry := 0; ; {
		if !a.trusted(p.ID) {
			return fmt.Errorf("设备已解除配对")
		}
		route := "/begin?job=" + job
		data := manifest
		if cur.Index < 0 || cur.Index > len(items) {
			return fmt.Errorf("无效进度")
		}
		if cur.Index == len(items) {
			return nil
		}
		if retry == 0 && started {
			v := items[cur.Index]
			if cur.Offset > v.Size {
				return fmt.Errorf("无效偏移")
			}
			data = buf[:min(int64(chunk), v.Size-cur.Offset)]
			if !v.Dir {
				info, e := os.Lstat(v.source)
				if e != nil {
					return e
				}
				if !info.Mode().IsRegular() || info.Size() != v.Size || !info.ModTime().Equal(v.stamp) {
					return fmt.Errorf("文件已变化")
				}
				f, e := os.Open(v.source)
				if e != nil {
					return e
				}
				_, e = f.ReadAt(data, cur.Offset)
				f.Close()
				if e != nil {
					return e
				}
			}
			route = fmt.Sprintf("/chunk?job=%s&at=%d-%d", job, cur.Index, cur.Offset)
		}
		res, e := c.Post("https://"+p.Addr+route, "application/octet-stream", bytes.NewReader(data))
		if e == nil {
			if res.StatusCode != 200 {
				defer res.Body.Close()
				return responseError(res)
			}
			e = json.NewDecoder(io.LimitReader(res.Body, 1024)).Decode(&cur)
			res.Body.Close()
		}
		if e != nil {
			retry++
			if retry > 5 {
				return e
			}
			time.Sleep(time.Duration(retry) * time.Second)
			continue
		}
		retry = 0
		started = true
		if cur.Index < 0 || cur.Index > len(items) || cur.Offset < 0 {
			return fmt.Errorf("无效进度")
		}
		a.update(ev, prefix[cur.Index]+cur.Offset, "传输中")
	}
}

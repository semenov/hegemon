package main

import (
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"net/url"
	"path/filepath"
	"testing"
	"time"
)

// A browser tied through the relay is a device like the others, but may ask only for what the page needs (webCalls), and takes itself off.
func TestWebThroughRelay(t *testing.T) {
	d, way := directRig(t)
	code, err := newPairing(false)
	if err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(code.Link)
	macKey, _ := base64.RawURLEncoding.DecodeString(u.Query().Get("key"))
	secret, _ := base64.RawURLEncoding.DecodeString(u.Query().Get("secret"))
	key, _ := ecdh.X25519().GenerateKey(rand.Reader)
	dialPhone(t, way, d.id.macID(), macKey, key, secret).c.CloseNow()
	changeDevice(func(d *pairedDevice) bool { d.Kind = "browser"; return true }) // dialPhone names no kind

	p := dialPhone(t, way, d.id.macID(), macKey, key, nil)
	if v := p.call(t, "GET", "/api/version", nil)["body"].(map[string]any); v["system"] != computerKind {
		t.Fatalf("%v", v)
	}
	p.call(t, "SUB", "/chats", nil)
	ask := func(method, path string, body map[string]any) float64 {
		p.nextID++
		p.send(map[string]any{"id": p.nextID, "method": method, "path": path, "body": body})
		for {
			if m := p.wire(t); m["id"] == float64(p.nextID) {
				return m["status"].(float64)
			}
		}
	}
	status := func(method, path string) float64 { return ask(method, path, map[string]any{}) }
	for _, c := range [][2]string{{"DELETE", "/api/devices/x"}, {"POST", "/api/devices/pair"}, {"PATCH", "/api/chats/x/more"}, {"POST", "/api/device"}, {"POST", "/api/push"}, {"POST", "/api/screen"}, {"GET", "/api/account"}, {"GET", "/api/projects/x/file?path=.env&open=1"}, {"GET", "/api/chats/x/raw?path=a"}, {"DELETE", "/api/hearing"}, {"SUB", "/elsewhere"}} {
		if s := status(c[0], c[1]); s != 403 {
			t.Errorf("%s %s: %v", c[0], c[1], s)
		}
	}
	if s := status("GET", "/api/hearing"); s != 200 {
		t.Errorf("dictation: %v", s)
	}
	// A site of a project isn't opened for it either: the message is taken for a request, which it isn't
	p.send(map[string]any{"tun": 1, "open": map[string]any{"port": 1}})
	if m := p.wire(t); m["status"] != 403.0 {
		t.Errorf("%v", m)
	}
	// Of the settings only what the page has, and of the devices no email: as on the computer itself
	for _, c := range []struct {
		body map[string]any
		want float64
	}{{map[string]any{"push_done": true}, 200}, {map[string]any{"push_done": true, "secret": 1}, 403}} {
		if s := ask("PATCH", "/api/settings", c.body); s != c.want {
			t.Errorf("%v: %v", c.body, s)
		}
	}
	m := p.call(t, "GET", "/api/devices", nil)["body"].(map[string]any)
	if ds := m["devices"].([]any); len(ds) != 1 || ds[0].(map[string]any)["me"] != true {
		t.Errorf("%v", m)
	}
	if _, there := m["account"]; there {
		t.Error("the account goes to a browser")
	}
	// What an answer links to comes, but never what may hold keys
	dir := t.TempDir()
	write(t, filepath.Join(dir, ".env"), "TOKEN=1")
	write(t, filepath.Join(dir, "a.txt"), "a")
	c := &Chat{meta: ChatMeta{ID: "linked-1", Project: "x"}, index: map[string]int{"1": 0}, items: []*Item{{ID: "1", Kind: "text", Text: "[k](" + dir + "/.env) [a](" + dir + "/a.txt)"}}}
	inList(t, c)
	for name, want := range map[string]float64{".env": 403, "a.txt": 200} {
		if s := status("GET", "/api/chats/linked-1/file?item=1&src="+url.QueryEscape(dir+"/"+name)); s != want {
			t.Errorf("%s: %v", name, s)
		}
	}
	if s := status("POST", "/api/unpair"); s != 200 {
		t.Fatal(s)
	}
	if ds := loadDevices(); len(ds) != 0 {
		t.Fatalf("%+v", ds)
	}
	ctx, done := context.WithTimeout(context.Background(), 5*time.Second)
	defer done()
	if _, _, err := p.c.Read(ctx); err == nil || ctx.Err() != nil {
		t.Fatal("still connected", err)
	}
}

func TestWebUnseen(t *testing.T) {
	emptyState(t)
	old, week := time.Now().Add(-webForget-time.Hour), time.Now().Add(-7*24*time.Hour)
	d := func(id, kind string, added, seen time.Time) pairedDevice {
		return pairedDevice{ID: id, Name: id, Kind: kind, Key: []byte(id), AddedAt: added, LastSeen: seen}
	}
	saveDevices([]pairedDevice{d("gone", "browser", old, old), d("never", "browser", old, time.Time{}), d("seen", "browser", old, week), d("new", "browser", week, time.Time{}), d("phone", "iphone", old, old)})
	var left []string
	for _, d := range loadDevices() {
		left = append(left, d.ID)
	}
	if len(left) != 3 || findDevice([]byte("gone")) != nil || findDevice([]byte("never")) != nil {
		t.Fatal(left)
	}
}

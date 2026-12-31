package main

import (
	"bytes"
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"golang.org/x/crypto/chacha20poly1305"
)

// A computer listening only on its own address, no relay anywhere.
func directRig(t *testing.T) (*directDoor, string) {
	emptyState(t)
	id, err := loadIdentity()
	if err != nil {
		t.Fatal(err)
	}
	d := newDirectDoor(id)
	d.follow(nil)
	t.Cleanup(func() { d.srv.Close() })
	info := directNow()
	if info == nil || info.Port != d.port || len(info.At) != 0 {
		t.Fatalf("%+v", info)
	}
	return d, "ws://" + netip.AddrPortFrom(loopback, uint16(d.port)).String()
}

func TestDirect(t *testing.T) {
	d, way := directRig(t)
	code, err := newPairing(false)
	if err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(code.Link)
	b64 := base64.RawURLEncoding
	macKey, _ := b64.DecodeString(u.Query().Get("key"))
	secret, _ := b64.DecodeString(u.Query().Get("secret"))
	phone, _ := ecdh.X25519().GenerateKey(rand.Reader)

	p := dialPhone(t, way, d.id.macID(), macKey, phone, secret)
	v := p.call(t, "GET", "/api/version", nil)["body"].(map[string]any)
	if v["direct"].(map[string]any)["port"].(float64) != float64(d.port) {
		t.Fatalf("%v", v["direct"])
	}
	if ds := loadDevices(); len(ds) != 1 {
		t.Fatalf("%+v", ds)
	}

	// A file there: encrypted, by a word, gone once it's taken.
	data := bytes.Repeat([]byte("a picture "), 100_000)
	up := p.call(t, "POST", "/api/uploads", map[string]any{"size": len(data)})["body"].(map[string]any)
	key := make([]byte, chacha20poly1305.KeySize)
	rand.Read(key)
	aead, _ := chacha20poly1305.New(key)
	nonce := make([]byte, aead.NonceSize())
	sealed := aead.Seal(nonce, nonce, data, nil)
	ask := func(method, at, word string, body []byte) (int, []byte) {
		t.Helper()
		req, _ := http.NewRequest(method, at, bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+word)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		got, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, got
	}
	to, word := up["url"].(string), up["token"].(string)
	if !strings.HasPrefix(to, "http://127.0.0.1:") {
		t.Fatal(to)
	}
	if s, _ := ask("PUT", to, "guess", sealed); s != 404 {
		t.Fatal("another word:", s)
	}
	if s, _ := ask("PUT", to, word, append(bytes.Clone(sealed), make([]byte, 200)...)); s == 200 {
		t.Fatal("more than it said was taken")
	}
	if s, b := ask("PUT", to, word, sealed); s != 200 {
		t.Fatalf("%d %s", s, b)
	}
	if s, _ := ask("GET", to, word, nil); s != 404 {
		t.Fatal("an upload was given back:", s)
	}
	in := fileIn{Blob: up["id"].(string), Key: base64.StdEncoding.EncodeToString(key), Name: "a.txt", Size: int64(len(data))}
	paths, err := fetchFiles(t.TempDir(), []fileIn{in})
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(paths[0]); !bytes.Equal(got, data) {
		t.Fatal("another file")
	}
	if _, err := os.Stat(passedPath(in.Blob)); err == nil {
		t.Fatal("it stayed")
	}

	// And one back.
	_, ref := fileToPass{name: "b.txt", data: data}.pass("http" + strings.TrimPrefix(way, "ws"))
	r := ref.(map[string]any)
	s, got := ask("GET", r["url"].(string), r["token"].(string), nil)
	key, _ = base64.StdEncoding.DecodeString(r["key"].(string))
	aead, _ = chacha20poly1305.New(key)
	if plain, err := aead.Open(nil, got[:12], got[12:], nil); s != 200 || err != nil || !bytes.Equal(plain, data) {
		t.Fatal(s, err)
	}
	if s, _ := ask("DELETE", r["url"].(string), r["del_token"].(string), nil); s != 200 {
		t.Fatal(s)
	}
	if s, _ := ask("GET", r["url"].(string), r["token"].(string), nil); s != 404 {
		t.Fatal(s)
	}

	// Known now, it comes without a code; taken off the list, it loses the connection at once.
	p.c.CloseNow()
	p = dialPhone(t, way, d.id.macID(), macKey, phone, nil)
	p.call(t, "GET", "/api/version", nil)
	removeDevice(loadDevices()[0].ID)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, _, err := p.c.Read(ctx); err == nil || ctx.Err() != nil {
		t.Fatal("still connected", err)
	}
	waitFor(t, "no connections left", func() bool { return len(allMuxes()) == 0 })
}

// Who doesn't know the computer isn't told a word; who does, but isn't on its list, is told so.
func TestDirectStrangers(t *testing.T) {
	d, way := directRig(t)
	say := func(hello map[string]any) string {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		c, _, err := websocket.Dial(ctx, way+"/v1/phone", nil)
		if err != nil {
			t.Fatal(err)
		}
		defer c.CloseNow()
		data, _ := json.Marshal(hello)
		c.Write(ctx, websocket.MessageBinary, data)
		_, got, _ := c.Read(ctx)
		if ctx.Err() != nil {
			t.Fatal("neither an answer nor the end")
		}
		return string(got)
	}
	key, eph := make([]byte, 32), make([]byte, 32)
	rand.Read(key)
	rand.Read(eph)
	hello := map[string]any{"t": "hello", "key": key, "eph": eph}
	if got := say(hello); got != "" {
		t.Fatal(got)
	}
	hello["to"] = directSign("0123456789abcdef0123456789abcdef", eph)
	if got := say(hello); got != "" {
		t.Fatal(got)
	}
	hello["to"] = directSign(d.id.macID(), eph)
	if got := say(hello); !strings.Contains(got, whyNotPaired) {
		t.Fatal(got)
	}
	hello["t"] = "code" // digits are for the relay's way
	if got := say(hello); got != "" {
		t.Fatal(got)
	}
	for _, path := range []string{"/", "/v1/blobs/", "/v1/blobs/0123456789abcdef0123456789abcdef", "/v1/mac"} {
		resp, err := http.Get("http" + strings.TrimPrefix(way, "ws") + path)
		if err != nil {
			t.Fatal(err)
		}
		if body, _ := io.ReadAll(resp.Body); resp.StatusCode != 404 || len(body) > 0 {
			t.Fatalf("%s: %d %q", path, resp.StatusCode, body)
		}
		resp.Body.Close()
	}
	// Those who say nothing leave room for others. The ones above have to be gone first: their ends come a little after ours.
	waitFor(t, "their places free", func() bool { d.mu.Lock(); defer d.mu.Unlock(); return d.all == 0 })
	for range directFrom {
		c, _, err := websocket.Dial(context.Background(), way+"/v1/phone", nil)
		if err != nil {
			t.Fatal(err)
		}
		defer c.CloseNow()
	}
	if _, _, err := websocket.Dial(context.Background(), way+"/v1/phone", nil); err == nil {
		t.Fatal("one more was let in")
	}
	if _, ok := d.seat(netip.MustParseAddr("192.168.1.9")); !ok {
		t.Fatal("no room for another address")
	}
}

// A hello overheard in the network and said again gets a welcome, and nothing more: no place of its own, no room for a long message, no time.
func TestDirectReplayed(t *testing.T) {
	d, way := directRig(t)
	d.proof = 700 * time.Millisecond
	phone, _ := ecdh.X25519().GenerateKey(rand.Reader)
	eph, _ := ecdh.X25519().GenerateKey(rand.Reader)
	dev, err := addDevice("A", "iphone", phone.PublicKey().Bytes())
	if err != nil {
		t.Fatal(err)
	}
	hello, _ := json.Marshal(map[string]any{"t": "hello", "key": phone.PublicKey().Bytes(), "eph": eph.PublicKey().Bytes(), "to": directSign(d.id.macID(), eph.PublicKey().Bytes())})
	guests := func() int { d.mu.Lock(); defer d.mu.Unlock(); return d.all }
	for what, then := range map[string][]byte{"silent": nil, "sealed by nobody": make([]byte, 100), "long": make([]byte, directFirst+1)} {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		c, _, err := websocket.Dial(ctx, way+"/v1/phone", nil)
		if err != nil {
			t.Fatal(err)
		}
		defer c.CloseNow()
		c.Write(ctx, websocket.MessageBinary, hello)
		if _, got, _ := c.Read(ctx); !strings.Contains(string(got), "welcome") {
			t.Fatalf("%s: %s", what, got)
		}
		if guests() != 1 {
			t.Fatal(what, "isn't a guest any more")
		}
		if then != nil {
			c.Write(ctx, websocket.MessageBinary, then)
		}
		for err == nil {
			_, _, err = c.Read(ctx)
		}
		if ctx.Err() != nil {
			t.Fatal(what, "is still connected")
		}
		waitFor(t, "its place free", func() bool { return guests() == 0 && len(allMuxes()) == 0 })
	}
	if got := findDevice(dev.Key); !got.LastSeen.IsZero() {
		t.Fatal("the device was seen, though it wasn't there")
	}

	// The device itself has its place once it has said something, and may be silent then.
	p := dialPhone(t, way, d.id.macID(), d.id.dhPrivate().PublicKey().Bytes(), phone, nil)
	p.call(t, "GET", "/api/version", nil)
	waitFor(t, "no guests", func() bool { return guests() == 0 })
	time.Sleep(d.proof + 200*time.Millisecond)
	p.call(t, "GET", "/api/version", nil)
	if findDevice(dev.Key).LastSeen.IsZero() {
		t.Fatal("it wasn't seen")
	}
}

func TestNearby(t *testing.T) {
	for at, want := range map[string]bool{"192.168.1.5:1": true, "10.1.2.3:1": true, "172.20.0.1:1": true, "127.0.0.1:1": true,
		"8.8.8.8:1": false, "100.100.1.1:1": false, "172.32.0.1:1": false, "[::ffff:8.8.8.8]:1": false, "x": false} {
		if _, ok := nearby(at); ok != want {
			t.Error(at, ok)
		}
	}
	for d, want := range map[*directInfo]string{nil: "", {Port: 5}: "", {Port: 5, At: []string{"10.0.0.1", "a.local"}}: "5,10.0.0.1,a.local",
		{Port: 5, At: []string{"10.0.0.1", "10.0.0.2", "10.0.0.3", "a.local"}}: "5,10.0.0.1,10.0.0.2,a.local"} {
		if got := d.inLink(); got != want {
			t.Errorf("%+v: %q", d, got)
		}
	}
}

package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func newTestRelay(t *testing.T) (*httptest.Server, string) {
	return serveRelay(t, nil)
}

var relays sync.Map // by its server

func relayOf(srv *httptest.Server) *relay { rl, _ := relays.Load(srv); return rl.(*relay) }

func serveRelay(t *testing.T, a *apple) (*httptest.Server, string) {
	rl, err := newRelay(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	rl.push.apple = a
	srv := httptest.NewServer(rl.routes())
	relays.Store(srv, rl)
	t.Cleanup(srv.Close)
	return srv, "ws" + strings.TrimPrefix(srv.URL, "http")
}

type testMac struct {
	id   string
	key  ed25519.PrivateKey
	conn *websocket.Conn
}

// signIn connects as a Mac, signing the challenge with key (or with `signer` to forge).
func signIn(t *testing.T, ctx context.Context, ws string, key, signer ed25519.PrivateKey) (*testMac, string) {
	return signInWith(t, ctx, ws, key, signer, nil)
}

// signInFrom connects as a Mac at this address.
func signInFrom(t *testing.T, ctx context.Context, ws string, key ed25519.PrivateKey, address string) *testMac {
	m, reply := signInWith(t, ctx, ws, key, key, http.Header{"X-Forwarded-For": {address}})
	if m == nil || reply != `{"ok":true}` {
		t.Fatalf("connecting: %q", reply)
	}
	return m
}

func signInWith(t *testing.T, ctx context.Context, ws string, key, signer ed25519.PrivateKey, h http.Header) (*testMac, string) {
	pub := key.Public().(ed25519.PublicKey)
	id := macID(pub)
	c, _, err := websocket.Dial(ctx, ws+"/v1/mac?id="+id, &websocket.DialOptions{HTTPHeader: h})
	if err != nil {
		t.Fatal(err)
	}
	c.SetReadLimit(maxFrame + 5)
	_, data, err := c.Read(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var ch struct{ Challenge string }
	json.Unmarshal(data, &ch)
	nonce, _ := base64.StdEncoding.DecodeString(ch.Challenge)
	auth, _ := json.Marshal(map[string]string{"id": id, "key": base64.StdEncoding.EncodeToString(pub),
		"sig": base64.StdEncoding.EncodeToString(ed25519.Sign(signer, append([]byte(authContext), nonce...)))})
	c.Write(ctx, websocket.MessageText, auth)
	_, reply, err := c.Read(ctx)
	if err != nil {
		return nil, err.Error()
	}
	return &testMac{id: id, key: key, conn: c}, string(reply)
}

// connect has a computer with this key come here and stay to the end of the test.
func connect(t *testing.T, ws string, key ed25519.PrivateKey) *testMac {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	t.Cleanup(cancel)
	m, reply := signIn(t, ctx, ws, key, key)
	if m == nil || reply != `{"ok":true}` {
		t.Fatalf("connecting: %q", reply)
	}
	t.Cleanup(func() { m.conn.CloseNow() })
	// It's on the list a moment after it's let in: a phone gets through once it is.
	for {
		p, _, err := websocket.Dial(ctx, ws+"/v1/phone?id="+m.id, nil)
		if err != nil {
			t.Fatal(err)
		}
		rctx, done := context.WithTimeout(ctx, 50*time.Millisecond)
		_, _, err = p.Read(rctx)
		done()
		p.CloseNow()
		if websocket.CloseStatus(err) != codeOffline {
			return m
		}
	}
}

func newKey() ed25519.PrivateKey {
	_, k, _ := ed25519.GenerateKey(rand.Reader)
	return k
}

func TestFrames(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_, ws := newTestRelay(t)

	if _, reply := signIn(t, ctx, ws, newKey(), newKey()); !strings.Contains(reply, "bad signature") {
		t.Fatalf("a forged signature got %q", reply)
	}
	key := newKey()
	// A phone before the Mac is there: offline.
	p, _, err := websocket.Dial(ctx, ws+"/v1/phone?id="+macID(key.Public().(ed25519.PublicKey)), nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := p.Read(ctx); websocket.CloseStatus(err) != codeOffline {
		t.Fatalf("phone without its Mac: %v", err)
	}

	m, reply := signIn(t, ctx, ws, key, key)
	if reply != `{"ok":true}` {
		t.Fatalf("sign in: %q", reply)
	}
	p, _, err = websocket.Dial(ctx, ws+"/v1/phone?id="+m.id, nil)
	if err != nil {
		t.Fatal(err)
	}
	read := func() (uint32, byte, []byte) {
		_, f, err := m.conn.Read(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return binary.BigEndian.Uint32(f), f[4], f[5:]
	}
	p.Write(ctx, websocket.MessageBinary, []byte("hello mac")) // before it says something the Mac doesn't hear of it (door.go)
	ch, kind, _ := read()
	if kind != frameOpen {
		t.Fatalf("first frame kind %d", kind)
	}
	if c, k, data := read(); c != ch || k != frameData || string(data) != "hello mac" {
		t.Fatalf("phone → mac: %d %d %q", c, k, data)
	}
	m.conn.Write(ctx, websocket.MessageBinary, frame(ch, frameData, []byte("hello phone")))
	if _, data, err := p.Read(ctx); err != nil || string(data) != "hello phone" {
		t.Fatalf("mac → phone: %q %v", data, err)
	}
	// The Mac goes: its phone is told it's offline.
	m.conn.Close(websocket.StatusNormalClosure, "")
	if _, _, err := p.Read(ctx); websocket.CloseStatus(err) != codeOffline {
		t.Fatalf("after the Mac left: %v", err)
	}
}

func token(key ed25519.PrivateKey, blob, op string, size int64, exp time.Time) string {
	pub := key.Public().(ed25519.PublicKey)
	payload, _ := json.Marshal(blobToken{Mac: macID(pub), Key: base64.StdEncoding.EncodeToString(pub),
		Blob: blob, Op: op, Size: size, Exp: exp.Unix()})
	sig := ed25519.Sign(key, append([]byte(blobCtx), payload...))
	return base64.RawURLEncoding.EncodeToString(payload) + "." + base64.RawURLEncoding.EncodeToString(sig)
}

func call(t *testing.T, method, url, tok string, body []byte) (int, []byte) {
	req, _ := http.NewRequest(method, url, bytes.NewReader(body))
	if tok != "" {
		req.Header.Set("Authorization", "Bearer "+tok)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			return 413, nil
		}
		t.Fatal(err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, data
}

func TestBlobs(t *testing.T) {
	srv, ws := newTestRelay(t)
	key, other := newKey(), newKey()
	idb := make([]byte, 16)
	rand.Read(idb)
	id := hex.EncodeToString(idb)
	url := srv.URL + "/v1/blobs/" + id
	later := time.Now().Add(10 * time.Minute)
	data := bytes.Repeat([]byte("ciphertext"), 100_000)

	if s, _ := call(t, "PUT", url, token(key, id, "put", 1<<20, later), data); s != 503 {
		t.Fatalf("a stranger's: %d", s)
	}
	connect(t, ws, key)
	if s, _ := call(t, "PUT", url, "", data); s != 403 {
		t.Fatalf("no token: %d", s)
	}
	if s, _ := call(t, "PUT", url, token(key, id, "get", 1<<20, later), data); s != 403 {
		t.Fatalf("a get token for a put: %d", s)
	}
	if s, _ := call(t, "PUT", url, token(key, id, "put", 1<<20, time.Now().Add(-time.Hour)), data); s != 403 {
		t.Fatalf("expired: %d", s)
	}
	if s, _ := call(t, "PUT", url, token(key, id, "put", 100, later), data); s != 400 && s != 413 {
		t.Fatalf("more than the token allows: %d", s)
	}
	if s, body := call(t, "PUT", url, token(key, id, "put", 1<<20, later), data); s != 200 {
		t.Fatalf("put: %d %s", s, body)
	}
	if s, _ := call(t, "PUT", url, token(key, id, "put", 1<<20, later), data); s != 409 {
		t.Fatalf("put twice: %d", s)
	}
	if s, _ := call(t, "GET", url, token(other, id, "get", 0, later), nil); s != 404 {
		t.Fatalf("another Mac's token: %d", s)
	}
	if s, got := call(t, "GET", url, token(key, id, "get", 0, later), nil); s != 200 || !bytes.Equal(got, data) {
		t.Fatalf("get: %d, %d bytes", s, len(got))
	}
	if s, _ := call(t, "DELETE", url, token(key, id, "del", 0, later), nil); s != 204 {
		t.Fatalf("delete: %d", s)
	}
	if s, _ := call(t, "GET", url, token(key, id, "get", 0, later), nil); s != 404 {
		t.Fatalf("after delete: %d", s)
	}
}

package main

import (
	"bytes"
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"golang.org/x/crypto/chacha20poly1305"
)

// The device's side of code.go, as ios/Hegemon/Net/PairCode.swift does it.
func deviceShare(digits, room, macID string, own *ecdh.PrivateKey) []byte {
	x, _ := own.ECDH(codePoint(digits, room, macID))
	return x
}

func deviceKeys(own *ecdh.PrivateKey, share, theirs []byte) codeKeys {
	p, err := liftX(theirs)
	if err != nil {
		panic(err)
	}
	k, _ := own.ECDH(p)
	return newCodeKeys(k, share, theirs)
}

func scalar(b byte) *ecdh.PrivateKey {
	k, err := ecdh.P256().NewPrivateKey(bytes.Repeat([]byte{b}, 32))
	if err != nil {
		panic(err)
	}
	return k
}

// The same numbers are in the app (PairCode.selfCheck): what one side changes, the other has to.
func TestCodeVector(t *testing.T) {
	mac := strings.Repeat("0123456789abcdef", 2)
	share := deviceShare("052937", "481", mac, scalar(7))
	macShare, run, err := beginCode(pendingPairing{Room: "481", Digits: "052937"}, mac, share, scalar(9))
	if err != nil {
		t.Fatal(err)
	}
	k := deviceKeys(scalar(7), share, macShare)
	if !bytes.Equal(k.box, run.keys.box) || !bytes.Equal(k.proof, run.keys.proof) {
		t.Fatal("the sides differ")
	}
	sum := sha256.Sum256(append(append(append(append([]byte{}, share...), macShare...), k.deviceProof()...), k.box...))
	if got := hex.EncodeToString(sum[:]); got != codeVector {
		t.Fatalf("the vector is %s", got)
	}
	if other := deviceShare("052938", "481", mac, scalar(7)); bytes.Equal(other, share) {
		t.Fatal("other digits, the same share")
	}
}

const codeVector = "0e655966f911ebf7271da73d121ffab7e4ad8791caa01bfc77a876ca5f68aacb"

// A relay with one computer on it, and what its channels say.
type muxRig struct {
	t    *testing.T
	m    *macMux
	conn *websocket.Conn // the relay's end
	ctx  context.Context
}

func newMuxRig(t *testing.T) *muxRig {
	emptyState(t)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute) // with -race on a loaded computer big chats take over 20 s
	t.Cleanup(cancel)
	ends := make(chan *websocket.Conn, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := websocket.Accept(w, r, nil)
		if err == nil {
			ends <- c
			<-ctx.Done()
		}
	}))
	t.Cleanup(func() { cancel(); srv.Close() })
	mine, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	if err != nil {
		t.Fatal(err)
	}
	id, _ := loadIdentity()
	return &muxRig{t, &macMux{conn: mine, ctx: ctx, id: id, chans: map[uint32]*phoneChannel{}}, <-ends, ctx}
}

func (r *muxRig) read() (ch uint32, kind byte, body map[string]any) {
	r.t.Helper()
	_, f, err := r.conn.Read(r.ctx)
	if err != nil {
		r.t.Fatal(err)
	}
	json.Unmarshal(f[5:], &body)
	return uint32(f[3]), f[4], body
}

func (r *muxRig) say(ch uint32, v map[string]any) map[string]any {
	r.t.Helper()
	data, _ := json.Marshal(v)
	r.m.handle(ch, frameData, data)
	_, _, body := r.read()
	if body["error"] != nil {
		r.read() // the close
	}
	return body
}

func fromB64(v any) []byte {
	var b []byte
	data, _ := json.Marshal(v)
	json.Unmarshal(data, &b)
	return b
}

// typed is a device where somebody typed these digits: the link, or what it was told.
func (r *muxRig) typed(ch uint32, room, digits string) (link, refused string) {
	r.m.handle(ch, frameOpen, nil)
	own, _ := ecdh.P256().GenerateKey(rand.Reader)
	share := deviceShare(digits, room, r.m.id.macID(), own)
	a := r.say(ch, map[string]any{"t": "code", "room": room, "share": share})
	if e, _ := a["error"].(string); e != "" {
		return "", e
	}
	k := deviceKeys(own, share, fromB64(a["share"]))
	a = r.say(ch, map[string]any{"t": "proof", "proof": k.deviceProof()})
	if e, _ := a["error"].(string); e != "" {
		return "", e
	}
	box := fromB64(a["box"])
	aead, _ := chacha20poly1305.New(k.box)
	plain, err := aead.Open(nil, box[:12], box[12:], nil)
	if err != nil {
		r.t.Fatal(err)
	}
	return string(plain), ""
}

func pendingWith(t *testing.T, room, digits string) pendingPairing {
	p := pendingPairing{ID: room + "id", Secret: bytes.Repeat([]byte(room[:1]), 16), ExpiresAt: time.Now().Add(time.Minute), Room: room, Digits: digits}
	if err := savePairings(append([]pendingPairing{p}, loadPairings()...)); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestCode(t *testing.T) {
	r := newMuxRig(t)
	p := pendingWith(t, "481", "052937")
	pendingWith(t, "222", "111111")

	if _, no := r.typed(1, "481", "052938"); no != errCodeWrong.Error() {
		t.Fatalf("a wrong code: %q", no)
	}
	if _, no := r.typed(2, "999", "052937"); no != errCodeWrong.Error() {
		t.Fatalf("no such room: %q", no)
	}
	link, no := r.typed(3, "481", "052937")
	if no != "" || link != pairingLink(r.m.id, p) {
		t.Fatalf("%q %q", link, no)
	}
	if _, no := r.typed(4, "481", "052937"); no == "" {
		t.Fatal("the digits worked twice")
	}
	// The link goes on as one that was scanned.
	u, _ := url.Parse(link)
	if u.Query().Get("mac") != r.m.id.macID() {
		t.Fatal(link)
	}
	for i := range codeTries {
		if _, no := r.typed(uint32(5+i), "222", "000000"); no == "" {
			t.Fatal("let in")
		}
	}
	if _, no := r.typed(20, "222", "111111"); no == "" {
		t.Fatal("works after three wrong ones")
	}

	// A share off the curve, and a proof without an exchange.
	pendingWith(t, "333", "123456")
	bad := make([]byte, 32)
	for i := 0; ; i++ {
		if bad[31] = byte(i); func() bool { _, err := liftX(bad); return err != nil }() {
			break
		}
	}
	for ch, msg := range []map[string]any{{"t": "code", "room": "333", "share": bad}, {"t": "proof", "proof": bad}, {"t": "code", "room": "333", "share": []byte("x")}} {
		r.m.handle(uint32(30+ch), frameOpen, nil)
		if a := r.say(uint32(30+ch), msg); a["error"] == nil {
			t.Fatalf("%v: %v", msg["t"], a)
		}
	}
	// One proof for one exchange: guesses can't be tried on it one after another.
	r.m.handle(40, frameOpen, nil)
	own, _ := ecdh.P256().GenerateKey(rand.Reader)
	r.say(40, map[string]any{"t": "code", "room": "333", "share": deviceShare("000000", "333", r.m.id.macID(), own)})
	r.say(40, map[string]any{"t": "proof", "proof": bad})
	data, _ := json.Marshal(map[string]any{"t": "proof", "proof": bad})
	r.m.handle(40, frameData, data) // the channel is gone
	if ps := loadPairings(); ps[0].Tries != 1 {
		t.Fatalf("tries: %+v", ps)
	}
}

func TestPairings(t *testing.T) {
	emptyState(t)
	for range maxPairings + 2 {
		if _, err := newPairing(false); err != nil {
			t.Fatal(err)
		}
	}
	ps := loadPairings()
	if len(ps) != maxPairings {
		t.Fatal(len(ps))
	}
	if err := dropPairing(ps[1].ID); err != nil || len(loadPairings()) != maxPairings-1 {
		t.Fatal(err)
	}
	for _, p := range loadPairings() {
		dropPairing(p.ID)
	}
	if len(loadPairings()) != 0 {
		t.Fatal("left")
	}
	if s := inThrees("481052937") + "|" + inThrees("1481052937"); s != "481 052 937|1 481 052 937" {
		t.Fatal(s)
	}
}

func TestDevices(t *testing.T) {
	r := newMuxRig(t)
	keys := [][]byte{bytes.Repeat([]byte{1}, 32), bytes.Repeat([]byte{2}, 32)}
	a, _ := addDevice("iPhone", "iphone", keys[0])
	b, _ := addDevice("iPhone", "toaster", keys[1])
	if a.Name != "iPhone" || b.Name != "iPhone 2" || b.Kind != "" {
		t.Fatalf("%+v %+v", a, b)
	}
	call := func(method, path, body string) (int, map[string]any) {
		s, v := callAPI(rpcRequest{Method: method, Path: path, Body: []byte(body), from: keys[0]})
		data, _ := json.Marshal(v)
		var m map[string]any
		json.Unmarshal(data, &m)
		return s, m
	}
	call("POST", "/api/device", `{"kind":"ipad"}`)
	if s, _ := call("PATCH", "/api/devices/"+b.ID, `{"name":"  Vera's\n phone "}`); s != 200 {
		t.Fatal(s)
	}
	if s, _ := call("PATCH", "/api/devices/"+b.ID, `{"name":" "}`); s != 400 {
		t.Fatal(s)
	}
	// Both are connected; the one taken off loses its connection.
	addMux(r.m)
	defer removeMux(r.m)
	for i, k := range keys {
		r.m.handle(uint32(i+1), frameOpen, nil)
		r.m.chans[uint32(i+1)].sc, r.m.chans[uint32(i+1)].phoneKey = &secureChannel{}, k
	}
	_, m := call("GET", "/api/devices", "")
	rows := m["devices"].([]any)
	one, two := rows[0].(map[string]any), rows[1].(map[string]any)
	if one["me"] != true || one["kind"] != "ipad" || one["online"] != true || two["name"] != "Vera's phone" || two["me"] != nil || two["online"] != true {
		t.Fatalf("%v", rows)
	}
	if s, _ := call("DELETE", "/api/devices/"+b.ID, ""); s != 200 {
		t.Fatal(s)
	}
	if ch, kind, _ := r.read(); ch != 2 || kind != frameClose {
		t.Fatalf("channel %d, kind %d", ch, kind)
	}
	if s, _ := call("DELETE", "/api/devices/"+b.ID, ""); s != 404 {
		t.Fatal(s)
	}
	if ds := loadDevices(); len(ds) != 1 || ds[0].ID != a.ID {
		t.Fatalf("%+v", ds)
	}
}

// The files of a server from before are read as they are.
func TestOldFiles(t *testing.T) {
	emptyState(t)
	secret := bytes.Repeat([]byte{5}, 16)
	data, _ := json.Marshal(map[string]any{"secret": secret, "expires_at": time.Now().Add(time.Minute)})
	writeAside(pairingPath(), data)
	if ps := loadPairings(); len(ps) != 1 || !bytes.Equal(ps[0].Secret, secret) {
		t.Fatalf("%+v", ps)
	}
	// And one from now by a server from before.
	p, err := newPairing(false)
	if err != nil || !strings.Contains(p.Link, "hegemon://pair?") {
		t.Fatal(err)
	}
	var old struct{ Secret []byte }
	pending := loadPairings()[0]
	file, _ := json.Marshal(pairingsFile{pending, nil})
	if json.Unmarshal(file, &old); !bytes.Equal(old.Secret, pending.Secret) {
		t.Fatal("not where it was")
	}
}

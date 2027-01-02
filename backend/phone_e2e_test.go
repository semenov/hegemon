package main

import (
	"bytes"
	"context"
	"crypto/ecdh"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"golang.org/x/crypto/chacha20poly1305"
	"golang.org/x/crypto/hkdf"
)

// A phone, against a running relay and `lunokod serve`:
//
//	LUNOKOD_E2E_LINK="$(lunokod pair --no-wait | grep -o 'lunokod://[^ ]*')" LUNOKOD_E2E_PROJECT=name go test -run TestChatE2E -v
//
// Pairs, subscribes to the list, starts a chat that writes a file, runs a command and asks a
// question; answers it; checks the stream; reconnects and catches up from a sequence number.
func TestChatE2E(t *testing.T) {
	link := os.Getenv("LUNOKOD_E2E_LINK")
	if link == "" {
		t.Skip("LUNOKOD_E2E_LINK not set")
	}
	u, _ := url.Parse(link)
	q := u.Query()
	b64 := base64.RawURLEncoding
	macKey, _ := b64.DecodeString(q.Get("key"))
	secret, _ := b64.DecodeString(q.Get("secret"))
	phone, _ := ecdh.X25519().GenerateKey(rand.Reader)

	p := dialPhone(t, q.Get("relay"), q.Get("mac"), macKey, phone, secret)
	p.call(t, "SUB", "/chats", nil)
	list := p.next(t, func(m map[string]any) bool { return m["t"] == "list" })
	t.Logf("list: %d chats", len(list["chats"].([]any)))

	r := p.call(t, "POST", "/api/chats", map[string]any{
		"project": os.Getenv("LUNOKOD_E2E_PROJECT"), "model": liveModel(agentClaude), "client_id": "e2e-1",
		"text": "Use the Write tool to create notes.txt containing 'hello tower'. Then run `cat notes.txt` with Bash. " +
			"Then use AskUserQuestion to ask whether to keep the file (options Keep, Delete). Then reply with one short sentence."})
	chat := r["body"].(map[string]any)["id"].(string)
	t.Logf("chat %s", chat)
	p.call(t, "SUB", "/chats/"+chat, map[string]any{"after": 0})

	var seq float64
	items := map[string]map[string]any{}
	appends, frames := 0, 0
	answered := false
	deadline := time.Now().Add(3 * time.Minute)
	for time.Now().Before(deadline) {
		m := p.read(t)
		switch m["t"] {
		case "snap":
			seq = m["seq"].(float64)
			for _, it := range m["items"].([]any) {
				im := it.(map[string]any)
				items[im["id"].(string)] = im
			}
		case "evs":
			frames++
			for _, e := range m["events"].([]any) {
				ev := e.(map[string]any)
				seq = ev["seq"].(float64)
				switch ev["op"] {
				case "put":
					it := ev["item"].(map[string]any)
					items[it["id"].(string)] = it
					if it["kind"] == "ask" && it["state"] == "pending" && !answered {
						answered = true
						t.Logf("ask: %v %s", it["tool"], it["input"])
						qs := it["input"].(map[string]any)["questions"].([]any)
						qq := qs[0].(map[string]any)["question"].(string)
						go p.send(map[string]any{"id": 900, "method": "POST", "path": "/api/chats/" + chat + "/answer",
							"body": map[string]any{"request_id": it["request_id"], "allow": true, "answers": map[string]string{qq: "Keep"}}})
					}
					if it["kind"] == "turn" {
						goto done
					}
				case "append":
					appends++
				case "state":
					st := ev["state"].(map[string]any)
					t.Logf("state: %v %v", st["status"], st["activity"])
				}
			}
		}
	}
	t.Fatal("no turn end")
done:
	t.Logf("frames %d, appends (merged) %d, seq %v", frames, appends, seq)
	for _, it := range items {
		desc := fmt.Sprintf("%v/%v", it["kind"], it["state"])
		if it["tool"] != nil {
			desc += fmt.Sprintf(" %v result=%q", it["tool"], clip(fmt.Sprint(it["result"]), 60))
		}
		if it["text"] != nil {
			desc += fmt.Sprintf(" text=%q", clip(fmt.Sprint(it["text"]), 80))
		}
		t.Log(desc)
	}
	data, err := os.ReadFile(os.Getenv("LUNOKOD_E2E_DIR") + "/notes.txt")
	if err != nil || !strings.Contains(string(data), "hello tower") {
		t.Errorf("notes.txt: %v %q", err, data)
	}
	p.c.Close(websocket.StatusNormalClosure, "")

	// Reconnect: catch up from seq (nothing new: no snapshot, no events), then another turn streams.
	p = dialPhone(t, q.Get("relay"), q.Get("mac"), macKey, phone, nil)
	p.call(t, "SUB", "/chats/"+chat, map[string]any{"after": seq})
	p.call(t, "POST", "/api/chats/"+chat+"/messages", map[string]any{"text": "Count from 1 to 30, one number per line.", "client_id": "e2e-2"})
	var text strings.Builder
	for time.Now().Before(deadline) {
		m := p.read(t)
		if m["t"] == "snap" {
			t.Fatal("got a snapshot, expected catch-up")
		}
		for _, e := range m["events"].([]any) {
			ev := e.(map[string]any)
			if ev["op"] == "append" {
				text.WriteString(ev["s"].(string))
			}
			if ev["op"] == "put" && ev["item"].(map[string]any)["kind"] == "turn" {
				t.Logf("second turn streamed %d chars", text.Len())
				if !strings.Contains(text.String(), "30") {
					t.Errorf("streamed text: %q", text.String())
				}
				return
			}
		}
	}
	t.Fatal("no second turn end")
}

type testPhone struct {
	c       *websocket.Conn
	send    func(any)
	read    func(*testing.T) map[string]any
	wire    func(*testing.T) map[string]any
	nextID  int
	backlog []map[string]any
}

func (p *testPhone) call(t *testing.T, method, path string, body any) map[string]any {
	m := p.ask(t, method, path, body)
	if m["status"] != float64(200) {
		t.Fatalf("%s %s: %v", method, path, m)
	}
	return m
}

// ask is call for an answer that may be a refusal.
func (p *testPhone) ask(t *testing.T, method, path string, body any) map[string]any {
	p.nextID++
	id := p.nextID
	p.send(map[string]any{"id": id, "method": method, "path": path, "body": body})
	for {
		m := p.wire(t)
		if v, ok := m["id"].(float64); ok && int(v) == id {
			return m
		}
		p.backlog = append(p.backlog, m)
	}
}

func (p *testPhone) next(t *testing.T, ok func(map[string]any) bool) map[string]any {
	for {
		m := p.read(t)
		if ok(m) {
			return m
		}
	}
}

func dialPhone(t *testing.T, relay, macID string, macKey []byte, phone *ecdh.PrivateKey, secret []byte) *testPhone {
	ctx := context.Background()
	if way := os.Getenv("LUNOKOD_E2E_WAY"); way != "" { // ws://<address>:<port>: past the relay (direct.go)
		relay = way
	}
	c, _, err := websocket.Dial(ctx, relay+"/v1/phone?id="+macID, nil)
	if err != nil {
		t.Fatal(err)
	}
	c.SetReadLimit(16 << 20)
	eph, _ := ecdh.X25519().GenerateKey(rand.Reader)
	msg := map[string]any{"t": "hello", "key": phone.PublicKey().Bytes(), "eph": eph.PublicKey().Bytes(), "compress": []string{"deflate"}, "to": directSign(macID, eph.PublicKey().Bytes())}
	if secret != nil {
		m := hmac.New(sha256.New, secret)
		m.Write([]byte("hangar-pair-v1"))
		m.Write(phone.PublicKey().Bytes())
		m.Write(eph.PublicKey().Bytes())
		msg["t"], msg["name"], msg["proof"] = "pair", "e2e test phone", m.Sum(nil)
	}
	data, _ := json.Marshal(msg)
	c.Write(ctx, websocket.MessageBinary, data)
	_, data, err = c.Read(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var w struct {
		T   string
		Eph []byte
	}
	json.Unmarshal(data, &w)
	if w.T != "welcome" {
		t.Fatalf("handshake: %s", data)
	}
	mk, _ := ecdh.X25519().NewPublicKey(macKey)
	me, _ := ecdh.X25519().NewPublicKey(w.Eph)
	ss, _ := phone.ECDH(mk)
	ee, _ := eph.ECDH(me)
	se, _ := eph.ECDH(mk)
	ikm := append(append(ss, ee...), se...)
	h := sha256.New()
	h.Write([]byte("hangar-v1"))
	h.Write(phone.PublicKey().Bytes())
	h.Write(eph.PublicKey().Bytes())
	h.Write(w.Eph)
	salt := h.Sum(nil)
	key := func(info string) []byte {
		k := make([]byte, 32)
		io.ReadFull(hkdf.New(sha256.New, ikm, salt, []byte(info)), k)
		return k
	}
	sendAEAD, _ := chacha20poly1305.New(key("phone→mac"))
	recvAEAD, _ := chacha20poly1305.New(key("mac→phone"))
	var n uint64
	sendCh := make(chan []byte, 16)
	go func() {
		for f := range sendCh {
			c.Write(ctx, websocket.MessageBinary, f)
		}
	}()
	p := &testPhone{c: c}
	p.send = func(v any) {
		plain, _ := json.Marshal(v)
		plain = append([]byte{0}, plain...)
		nonce := make([]byte, 12)
		binary.BigEndian.PutUint64(nonce[4:], n)
		n++
		sendCh <- sendAEAD.Seal(nonce, nonce, plain, nil)
	}
	p.read = func(t *testing.T) map[string]any {
		if len(p.backlog) > 0 {
			m := p.backlog[0]
			p.backlog = p.backlog[1:]
			return m
		}
		return p.wire(t)
	}
	p.wire = func(t *testing.T) map[string]any {
		rctx, cancel := context.WithTimeout(ctx, 90*time.Second)
		defer cancel()
		_, frame, err := c.Read(rctx)
		if err != nil {
			t.Fatal(err)
		}
		plain, err := recvAEAD.Open(nil, frame[:12], frame[12:], nil)
		if err != nil {
			t.Fatalf("decrypt: %v", err)
		}
		if plain, err = unpackMessage(plain); err != nil {
			t.Fatal(err)
		}
		var m map[string]any
		if err := json.Unmarshal(plain, &m); err != nil {
			t.Logf("bad json: %v %q", err, clip(string(plain), 200))
		}
		if os.Getenv("LUNOKOD_E2E_VERBOSE") != "" {
			t.Logf("recv t=%v id=%v %d bytes", m["t"], m["id"], len(plain))
		}
		return m
	}
	return p
}

// TestSend sends one message as a phone (for watching the app): LUNOKOD_E2E_LINK, LUNOKOD_SEND_CHAT
// (or LUNOKOD_SEND_PROJECT for a new chat, LUNOKOD_SEND_IDEA=1 for one named after the message), LUNOKOD_SEND_TEXT.
// A new chat is on Claude's cheap model; LUNOKOD_SEND_MODEL is another agent (codex: its cheap one) or model, "none"
// leaves it to the server's default. LUNOKOD_SEND_SWITCH=<the same> takes the chat of LUNOKOD_SEND_CHAT there first.
// LUNOKOD_SEND_RENAME=<name> with LUNOKOD_SEND_CHAT renames that chat's folder instead. LUNOKOD_SEND_RESET=1 starts it fresh.
// LUNOKOD_SEND_CALL='PATCH /api/chats/<id>/todos {"id": …}' makes any request.
// LUNOKOD_SEND_TWO=1|0 switches "Two at once" for its project's tasks.
// LUNOKOD_SEND_ARCHIVE=1|0 archives it or brings it back; LUNOKOD_SEND_DELETE=1 deletes it, its
// folder to the Trash.
func TestSend(t *testing.T) {
	link := os.Getenv("LUNOKOD_E2E_LINK")
	if link == "" || os.Getenv("LUNOKOD_SEND_CALL") == "" && os.Getenv("LUNOKOD_SEND_TEXT") == "" && os.Getenv("LUNOKOD_SEND_RENAME") == "" && os.Getenv("LUNOKOD_SEND_RESET") == "" && os.Getenv("LUNOKOD_SEND_TWO") == "" && os.Getenv("LUNOKOD_SEND_ARCHIVE") == "" && os.Getenv("LUNOKOD_SEND_DELETE") == "" {
		t.Skip("not set")
	}
	u, _ := url.Parse(link)
	q := u.Query()
	b64 := base64.RawURLEncoding
	macKey, _ := b64.DecodeString(q.Get("key"))
	secret, _ := b64.DecodeString(q.Get("secret"))
	phone, _ := ecdh.X25519().GenerateKey(rand.Reader)
	p := dialPhone(t, q.Get("relay"), q.Get("mac"), macKey, phone, secret)
	text := os.Getenv("LUNOKOD_SEND_TEXT")
	if name := os.Getenv("LUNOKOD_SEND_RENAME"); name != "" {
		r := p.call(t, "POST", "/api/chats/"+os.Getenv("LUNOKOD_SEND_CHAT")+"/rename", map[string]any{"name": name})
		fmt.Println("RENAME", r["status"], r["body"])
		return
	}
	if call := os.Getenv("LUNOKOD_SEND_CALL"); call != "" {
		f := strings.SplitN(call, " ", 3)
		var body any
		if len(f) == 3 {
			if err := json.Unmarshal([]byte(f[2]), &body); err != nil {
				t.Fatal(err)
			}
		}
		r := p.call(t, f[0], f[1], body)
		fmt.Println("CALL", r["status"], r["body"])
		return
	}
	if two := os.Getenv("LUNOKOD_SEND_TWO"); two != "" {
		r := p.call(t, "POST", "/api/chats/"+os.Getenv("LUNOKOD_SEND_CHAT")+"/auto", map[string]any{"two": two == "1"})
		t.Logf("two at once: %v %v", r["status"], r["body"])
		return
	}
	if a := os.Getenv("LUNOKOD_SEND_ARCHIVE"); a != "" {
		r := p.call(t, "POST", "/api/chats/"+os.Getenv("LUNOKOD_SEND_CHAT")+"/archive", map[string]any{"archived": a == "1"})
		fmt.Println("ARCHIVE", r["status"], r["body"])
		return
	}
	if os.Getenv("LUNOKOD_SEND_DELETE") != "" {
		r := p.call(t, "GET", "/api/chats/"+os.Getenv("LUNOKOD_SEND_CHAT")+"/folder", nil)
		fmt.Println("FOLDER", r["status"], r["body"])
		r = p.call(t, "DELETE", "/api/chats/"+os.Getenv("LUNOKOD_SEND_CHAT")+"?trash=1", nil)
		fmt.Println("DELETE", r["status"], r["body"])
		return
	}
	if os.Getenv("LUNOKOD_SEND_RESET") != "" {
		r := p.call(t, "POST", "/api/chats/"+os.Getenv("LUNOKOD_SEND_CHAT")+"/reset", nil)
		fmt.Println("RESET", r["status"], r["body"])
		return
	}
	// LUNOKOD_SEND_IMAGE=<jpeg>: attach it (as its own thumbnail), then fetch it back full size.
	var images []map[string]any
	var img []byte
	if f := os.Getenv("LUNOKOD_SEND_IMAGE"); f != "" {
		var err error
		if img, err = os.ReadFile(f); err != nil {
			t.Fatal(err)
		}
		e := base64.StdEncoding.EncodeToString(img)
		images = []map[string]any{{"data": e, "media_type": "image/jpeg", "thumb": e}}
	}
	// LUNOKOD_SEND_FILE=<path>: upload it encrypted through the relay, as the app does.
	var files []map[string]any
	var fileData []byte
	if f := os.Getenv("LUNOKOD_SEND_FILE"); f != "" {
		var err error
		if fileData, err = os.ReadFile(f); err != nil {
			t.Fatal(err)
		}
		up := p.call(t, "POST", "/api/uploads", map[string]any{"size": len(fileData)})["body"].(map[string]any)
		key := make([]byte, chacha20poly1305.KeySize)
		rand.Read(key)
		aead, _ := chacha20poly1305.New(key)
		nonce := make([]byte, aead.NonceSize())
		rand.Read(nonce)
		sealed := aead.Seal(nonce, nonce, fileData, nil)
		req, _ := http.NewRequest("PUT", up["url"].(string), bytes.NewReader(sealed))
		req.Header.Set("Authorization", "Bearer "+up["token"].(string))
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != 200 {
			t.Fatalf("upload: %d %s", resp.StatusCode, body)
		}
		fmt.Println("UPLOADED", len(sealed), "bytes to", up["url"])
		files = []map[string]any{{"blob": up["id"], "key": base64.StdEncoding.EncodeToString(key),
			"name": filepath.Base(f), "size": len(fileData)}}
	}
	// LUNOKOD_SEND_SECRET=<value>: a secret attached to the message (secrets.go).
	var secrets []string
	if v := os.Getenv("LUNOKOD_SEND_SECRET"); v != "" {
		secrets = []string{v}
	}
	clientID := fmt.Sprint(time.Now().UnixNano())
	chat := os.Getenv("LUNOKOD_SEND_CHAT")
	if m := os.Getenv("LUNOKOD_SEND_SWITCH"); m != "" && chat != "" { // another model, maybe the other engine (handoff.go)
		r := p.call(t, "PATCH", "/api/chats/"+chat, map[string]any{"model": liveModel(m)})
		fmt.Println("SWITCH", r["status"], r["body"].(map[string]any)["engine"])
	}
	if chat != "" {
		p.call(t, "POST", "/api/chats/"+chat+"/messages", map[string]any{"text": text, "images": images, "files": files, "secrets": secrets, "client_id": clientID})
	} else {
		model := "" // as the app sends it when nobody picked one
		if m := os.Getenv("LUNOKOD_SEND_MODEL"); m != "none" {
			model = liveModel(m)
		}
		r := p.call(t, "POST", "/api/chats", map[string]any{"project": os.Getenv("LUNOKOD_SEND_PROJECT"), "idea": os.Getenv("LUNOKOD_SEND_IDEA") != "", "text": text, "model": model, "images": images, "files": files, "secrets": secrets, "client_id": clientID})
		chat = r["body"].(map[string]any)["id"].(string)
		fmt.Println("CHAT", chat)
	}
	if fileData != nil {
		// The Mac saved it beside the chat (LUNOKOD_STATE is the scratch server's).
		saved := filepath.Join(os.Getenv("LUNOKOD_STATE"), "files", chat, "u-"+clientID, filepath.Base(os.Getenv("LUNOKOD_SEND_FILE")))
		got, err := os.ReadFile(saved)
		if err != nil || !bytes.Equal(got, fileData) {
			t.Fatalf("saved file %s: %v (%d bytes, sent %d)", saved, err, len(got), len(fileData))
		}
		fmt.Println("SAVED", saved)
	}
	if img != nil {
		r := p.call(t, "GET", "/api/chats/"+chat+"/image?item=u-"+clientID+"&n=0", nil)
		body, _ := r["body"].(map[string]any)
		got, _ := base64.StdEncoding.DecodeString(fmt.Sprint(body["data"]))
		if !bytes.Equal(got, img) {
			t.Fatalf("image back: %d bytes, sent %d (%v)", len(got), len(img), body["error"])
		}
		fmt.Println("IMAGE", len(got), "bytes back,", body["media_type"])
	}
}

package main

import (
	"crypto/ecdh"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/chacha20poly1305"
	"golang.org/x/crypto/hkdf"
)

func TestPushPreview(t *testing.T) {
	md := "## Done\n\nI fixed **the bug** in `main.go` ([details](/tmp/x.md)).\n\n```go\nx := 1\n```\n\n- one\n- two\n\n| a | b |\n|---|---|\n"
	want := "Done\nI fixed the bug in main.go (details).\nx := 1\n• one\n• two"
	if got := pushPreview(md); got != want {
		t.Fatalf("got %q\nwant %q", got, want)
	}
}

// The phone's side of this is ios/Shared/PushBox.swift.
func TestPushThroughRelay(t *testing.T) {
	emptyState(t)
	id, err := loadIdentity()
	if err != nil {
		t.Fatal(err)
	}
	phone, _ := ecdh.X25519().GenerateKey(rand.Reader)
	addDevice("Phone", "iphone", phone.PublicKey().Bytes())
	setPushToken(phone.PublicKey().Bytes(), "apple", "aa11", "sandbox", "ru")

	type sent struct {
		Kind, Env, To, Collapse string
		Box                     []byte
	}
	var got []sent
	var answers []int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		p64, s64, _ := strings.Cut(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "), ".")
		payload, _ := base64.RawURLEncoding.DecodeString(p64)
		sig, _ := base64.RawURLEncoding.DecodeString(s64)
		sum := sha256.Sum256(body)
		if r.URL.Path != "/v1/push" || !ed25519.Verify(id.SignKey.Public().(ed25519.PublicKey), append([]byte(pushCtx), payload...), sig) ||
			!strings.Contains(string(payload), hex.EncodeToString(sum[:])) || !strings.Contains(string(payload), id.macID()) {
			t.Errorf("%s %s", r.URL.Path, payload)
		}
		var m sent
		json.Unmarshal(body, &m)
		got = append(got, m)
		if strings.Contains(string(body), "secret") {
			t.Error("the relay can read it")
		}
		w.WriteHeader(answers[0])
		answers = answers[1:]
	}))
	defer srv.Close()
	old, wait := conf().Relay, pushAgain
	cfg.Relay, pushAgain = strings.Replace(srv.URL, "http://", "ws://", 1), []time.Duration{0, 0}
	defer func() { cfg.Relay, pushAgain = old, wait }()

	answers = []int{502, 200}
	d := *findDevice(phone.PublicKey().Bytes())
	note := pushNote{Title: "a: done", TitleRu: "a: готово", Body: "the secret", Chat: "c1", Task: "t1"}
	pushTo(d, note)
	if len(got) != 2 || got[1].Kind != "apple" || got[1].To != "aa11" || got[1].Env != "sandbox" || len(got[1].Collapse) != 32 || got[0].Collapse != got[1].Collapse {
		t.Fatalf("%+v", got)
	}
	mac, _ := ecdh.X25519().NewPublicKey(id.dhPrivate().PublicKey().Bytes())
	shared, _ := phone.ECDH(mac)
	key := make([]byte, 32)
	io.ReadFull(hkdf.New(sha256.New, shared, nil, []byte(pushCtx)), key)
	aead, _ := chacha20poly1305.New(key)
	plain, err := aead.Open(nil, got[1].Box[:12], got[1].Box[12:], []byte(id.macID()))
	if err != nil || string(plain) != `{"body":"the secret","chat":"c1","task":"t1","title":"a: готово"}` {
		t.Fatalf("%s %v", plain, err)
	}

	answers = []int{429}
	pushTo(d, note) // no use trying again
	if len(got) != 3 || findDevice(d.Key).PushToken == "" {
		t.Fatal(len(got))
	}
	answers = []int{410, 410}
	setPushToken(d.Key, "apple", "bb22", "sandbox", "ru")
	pushTo(d, note) // the old address is dead, the phone has a new one already
	if findDevice(d.Key).PushToken != "bb22" {
		t.Fatal("a new address was dropped")
	}
	pushTo(*findDevice(d.Key), note)
	if len(got) != 5 || findDevice(d.Key).PushToken != "" {
		t.Fatal("a dead address is kept")
	}
}

// The longest note still fits the relay's limit (relay/push.go: maxPushBox).
func TestPushFits(t *testing.T) {
	for _, s := range []string{"ж", "😀", "<", "\x01"} {
		box, err := pushBox(make([]byte, 32), strings.Repeat("a", 32), pushNote{Title: strings.Repeat(s, 500), Body: strings.Repeat(s, 5000),
			Chat: strings.Repeat("a", 36), Task: strings.Repeat("a", 36), Entry: strings.Repeat("e", 90), Do: doPick, To: strings.Repeat("e", 90),
			Picks: []string{strings.Repeat(s, 200), "No"}}, &Glance{Tasks: make([]glanceTask, 3)})
		if n := len(base64.StdEncoding.EncodeToString(box)); err != nil || n > 3500 {
			t.Errorf("%q: %d bytes, %v", s, n, err)
		}
	}
}

// Whose answer it would be: the phone sends words only to an agent its user has agreed to.
func TestPushAgent(t *testing.T) {
	for engine, want := range map[string]string{"": "claude", engineCodex: "codex"} {
		n := pushNote{Title: "a", Chat: "c", Agent: engine}
		n.asks(doSay, "c/c", nil)
		key := make([]byte, 32)
		box, err := pushBox(key, "mac", n, nil)
		if err != nil {
			t.Fatal(err)
		}
		aead, _ := chacha20poly1305.New(key)
		plain, err := aead.Open(nil, box[:12], box[12:], []byte("mac"))
		if err != nil || !strings.Contains(string(plain), `"agent":"`+want+`"`) {
			t.Errorf("%q: %s %v", engine, plain, err)
		}
	}
}

// A mistyped option must not go out as a text to every phone.
func TestPushTestOptions(t *testing.T) {
	for _, a := range [][]string{{"--help"}, {"--to"}, {"-to", "x"}} {
		if err := pushTest(a); err == nil || !strings.Contains(err.Error(), "--to <device>") {
			t.Errorf("%v: %v", a, err)
		}
	}
}

package main

import (
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func signPush(key, signer ed25519.PrivateKey, body []byte, exp time.Time) string {
	pub := key.Public().(ed25519.PublicKey)
	sum := sha256.Sum256(body)
	payload, _ := json.Marshal(pushToken{Mac: macID(pub), Key: base64.StdEncoding.EncodeToString(pub), Sum: hex.EncodeToString(sum[:]), Exp: exp.Unix()})
	sig := ed25519.Sign(signer, append([]byte(pushCtx), payload...))
	return base64.RawURLEncoding.EncodeToString(payload) + "." + base64.RawURLEncoding.EncodeToString(sig)
}

func TestPush(t *testing.T) {
	var got struct {
		path, topic, collapse string
		body                  []byte
	}
	calls, status, reason, oldOnes := 0, 200, "", false
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		got.path, got.topic, got.collapse = r.URL.Path, r.Header.Get("apns-topic"), r.Header.Get("apns-collapse-id")
		got.body, _ = io.ReadAll(r.Body)
		if status == 200 && oldOnes != (got.topic == oldTopic) {
			w.WriteHeader(400)
			io.WriteString(w, `{"reason":"DeviceTokenNotForTopic"}`)
			return
		}
		w.WriteHeader(status)
		io.WriteString(w, `{"reason":"`+reason+`"}`)
	}))
	defer fake.Close()
	k, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	a := newApple(k, "ABC123", "TEAM")
	a.hosts = map[string]string{"sandbox": fake.URL + "/dev", "production": fake.URL + "/prod"}
	srv, ws := serveRelay(t, a)
	url, key, later := srv.URL+"/v1/push", newKey(), time.Now().Add(time.Minute)
	phone := strings.Repeat("ab", 32)
	msg := func(change func(*pushRequest)) []byte {
		m := pushRequest{Kind: "apple", Env: "sandbox", To: phone, Box: []byte("sealed"), Collapse: "c0"}
		if change != nil {
			change(&m)
		}
		b, _ := json.Marshal(m)
		return b
	}
	good := msg(nil)
	if s, b := call(t, "POST", url, signPush(key, key, good, later), good); s != 503 || !strings.Contains(string(b), "connected") || calls != 0 {
		t.Fatalf("a stranger's: %d %s", s, b)
	}
	connect(t, ws, key)

	for name, c := range map[string]struct {
		token string
		body  []byte
		want  int
	}{
		"no token":        {"", good, 403},
		"another's key":   {signPush(key, newKey(), good, later), good, 403},
		"expired":         {signPush(key, key, good, time.Now().Add(-time.Hour)), good, 403},
		"another message": {signPush(key, key, good, later), msg(func(m *pushRequest) { m.To = strings.Repeat("cd", 32) }), 403},
		"a file's token":  {token(key, "", "", 0, later), good, 403},
	} {
		if s, b := call(t, "POST", url, c.token, c.body); s != c.want {
			t.Errorf("%s: %d %s", name, s, b)
		}
	}
	send := func(body []byte) (int, string) {
		s, b := call(t, "POST", url, signPush(key, key, body, later), body)
		return s, string(b)
	}
	for name, change := range map[string]func(*pushRequest){
		"kind":        func(m *pushRequest) { m.Kind = "huawei" },
		"google's":    func(m *pushRequest) { m.Kind, m.To = "google", "no address" },
		"env":         func(m *pushRequest) { m.Env = "" },
		"address":     func(m *pushRequest) { m.To = "../" + phone },
		"no box":      func(m *pushRequest) { m.Box = nil },
		"a large box": func(m *pushRequest) { m.Box = make([]byte, 3000) },
		"collapse":    func(m *pushRequest) { m.Collapse = "words" },
	} {
		if s, b := send(msg(change)); s != 400 {
			t.Errorf("%s: %d %s", name, s, b)
		}
	}
	if s, _ := send(make([]byte, maxPushBody+1)); s != 413 {
		t.Errorf("a large body: %d", s)
	}
	if calls != 0 {
		t.Fatalf("%d refused ones went to Apple", calls)
	}

	if s, b := send(good); s != 200 {
		t.Fatalf("%d %s", s, b)
	}
	if got.path != "/dev/3/device/"+phone || got.topic != pushTopic || got.collapse != "c0" {
		t.Fatalf("%+v", got)
	}
	var p struct {
		Aps struct {
			Alert   map[string]string
			Sound   string
			Mutable int `json:"mutable-content"`
		}
		Mac string
		Box []byte
	}
	json.Unmarshal(got.body, &p)
	if p.Aps.Mutable != 1 || p.Aps.Sound != "default" || p.Aps.Alert["body"] != "New message" || string(p.Box) != "sealed" ||
		p.Mac != macID(key.Public().(ed25519.PublicKey)) {
		t.Fatalf("%s", got.body)
	}
	// The largest box still fits Apple's 4 KB.
	if s, b := send(msg(func(m *pushRequest) {
		m.Env, m.Quiet, m.Lang, m.Box = "production", true, "ru", make([]byte, maxPushBox*3/4)
	})); s != 200 {
		t.Fatalf("%d %s", s, b)
	}
	if !strings.HasPrefix(got.path, "/prod/") || strings.Contains(string(got.body), "sound") || !strings.Contains(string(got.body), "Новое") || len(got.body) > 4096 {
		t.Fatalf("%s, %d bytes", got.path, len(got.body))
	}

	// The app under its id from before: found out by Apple's answer, once.
	oldOnes = true
	for _, want := range []int{2, 1} {
		calls = 0
		if s, b := send(good); s != 200 || calls != want || got.topic != oldTopic {
			t.Fatalf("the old app: %d %s, %d calls, the last for %s", s, b, calls, got.topic)
		}
	}
	oldOnes = false // the same address as the new app's
	if s, b := send(good); s != 200 || got.topic != pushTopic {
		t.Fatalf("the new app again: %d %s, for %s", s, b, got.topic)
	}

	status, reason = 400, "BadDeviceToken"
	if s, b := send(good); s != 410 || !strings.Contains(b, reason) {
		t.Fatalf("a dead address: %d %s", s, b)
	}
	status, reason = 500, "InternalServerError"
	if s, _ := send(good); s != 502 {
		t.Fatalf("Apple's trouble: %d", s)
	}
	fake.Close()
	if s, b := send(good); s != 502 || strings.Contains(b, phone) {
		t.Fatalf("no Apple: %d %s", s, b)
	}

	srv2, ws2 := newTestRelay(t)
	connect(t, ws2, key)
	if s, _ := call(t, "POST", srv2.URL+"/v1/push", signPush(key, key, good, later), good); s != 503 {
		t.Fatalf("without a key: %d", s)
	}
}

func TestPushLimits(t *testing.T) {
	now := time.Now()
	l := limits{now: func() time.Time { return now }}
	sent := func(mac, phone string, tries int) (n int, who string) {
		for range tries {
			w := l.take(mac, phone, standing{})
			if w == "" {
				n++
			} else {
				who = w
			}
		}
		return
	}
	if n, who := sent("a", "1", 100); n != 60 || who != "this phone" {
		t.Fatal(n, who)
	}
	if n, _ := sent("b", "1", 5); n != 0 { // from another computer, the same phone
		t.Fatal(n)
	}
	if n, who := sent("a", "2", 100); n != 60 || who == "" { // 120 for the computer
		t.Fatal(n, who)
	}
	if n, who := sent("a", "3", 5); n != 0 || who != "this computer" {
		t.Fatal(n, who)
	}
	now = now.Add(time.Minute)
	if n, _ := sent("a", "1", 100); n != 6 {
		t.Fatal(n)
	}
	now = now.Add(time.Hour)
	l.take("c", "9", standing{})
	if len(l.buckets) != 3 { // c, 9, all: the rest are full again
		t.Fatal(len(l.buckets))
	}
	total := 0
	for i := range 20 {
		n, _ := sent("m"+string(rune('a'+i)), "p"+string(rune('a'+i)), 50)
		total += n
	}
	if total != 299 {
		t.Fatal(total)
	}
}

func TestAppleToken(t *testing.T) {
	k, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	s := newApple(k, "ABC123", "TEAM")
	jwt, err := s.token()
	if err != nil {
		t.Fatal(err)
	}
	parts := strings.Split(jwt, ".")
	if len(parts) != 3 {
		t.Fatal(jwt)
	}
	sig, _ := base64.RawURLEncoding.DecodeString(parts[2])
	sum := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if len(sig) != 64 || !ecdsa.Verify(&k.PublicKey, sum[:], new(big.Int).SetBytes(sig[:32]), new(big.Int).SetBytes(sig[32:])) {
		t.Fatal("bad signature")
	}
	if again, _ := s.token(); again != jwt {
		t.Fatal("token not reused")
	}
}

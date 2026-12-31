package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

type sentLetter struct{ to, subject, text, html string }

func accountsRig(t *testing.T) (*relay, *httptest.Server, *[]sentLetter) {
	rl, err := newRelay(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	letters := &[]sentLetter{}
	rl.accounts.send = func(to, subject, text, html string) error {
		*letters = append(*letters, sentLetter{to, subject, text, html})
		return nil
	}
	srv := httptest.NewServer(rl.routes())
	t.Cleanup(srv.Close)
	return rl, srv, letters
}

func signOp(key, signer ed25519.PrivateKey, op string, body []byte) string {
	pub := key.Public().(ed25519.PublicKey)
	sum := sha256.Sum256(body)
	payload, _ := json.Marshal(pushToken{Mac: macID(pub), Key: base64.StdEncoding.EncodeToString(pub), Sum: hex.EncodeToString(sum[:]), Exp: time.Now().Add(time.Minute).Unix(), Op: op})
	sig := ed25519.Sign(signer, append([]byte(computerCtx), payload...))
	return base64.RawURLEncoding.EncodeToString(payload) + "." + base64.RawURLEncoding.EncodeToString(sig)
}

func ask(t *testing.T, url string, key ed25519.PrivateKey, op string, q any) (int, accountState) {
	t.Helper()
	body, _ := json.Marshal(q)
	s, b := call(t, "POST", url+"/v1/computer/"+op, signOp(key, key, op, body), body)
	var a accountState
	json.Unmarshal(b, &a)
	return s, a
}

func openLetter(t *testing.T, l sentLetter) string {
	t.Helper()
	m := regexp.MustCompile(`/signin#([A-Za-z0-9_-]{32})\n`).FindStringSubmatch(l.text)
	if m == nil || !strings.Contains(l.html, m[1]) {
		t.Fatalf("no link in %q", l.text)
	}
	return m[1]
}

func press(t *testing.T, url, op, token string) (int, map[string]string) {
	body, _ := json.Marshal(map[string]string{"token": token})
	s, b := call(t, "POST", url+"/v1/signin/"+op, "", body)
	var m map[string]string
	json.Unmarshal(b, &m)
	return s, m
}

func TestSignIn(t *testing.T) {
	var logged bytes.Buffer
	log.SetOutput(&logged)
	defer log.SetOutput(os.Stderr)
	rl, srv, letters := accountsRig(t)
	mac, other := newKey(), newKey()
	id := macID(mac.Public().(ed25519.PublicKey))

	s, a := ask(t, srv.URL, mac, "signin", computerRequest{Mail: " Vera@Example.com ", Name: "evil.com/x <b>", Kind: "mac"})
	if s != 200 || a.Mail != "" || a.Waiting == nil || a.Waiting.Mail != "vera@example.com" || len(a.Waiting.Check) != 4 {
		t.Fatalf("signin: %d %+v", s, a)
	}
	l := (*letters)[0]
	if l.to != "vera@example.com" || strings.Contains(l.text, "evil.com") || strings.Contains(l.html, "<b>") {
		t.Fatalf("letter: %+v", l)
	}
	token := openLetter(t, l)
	// Opening it isn't enough, however often.
	for range 2 {
		if s, m := press(t, srv.URL, "look", token); s != 200 || m["check"] != a.Waiting.Check || m["mail"] != "vera@example.com" {
			t.Fatalf("look: %d %v", s, m)
		}
	}
	if s, m := press(t, srv.URL, "anything", token); s != 200 || m["check"] == "" {
		t.Fatalf("another op: %d %v", s, m)
	}
	if _, a = ask(t, srv.URL, mac, "account", nil); a.Mail != "" {
		t.Fatal("signed in without the button")
	}
	if s, _ := press(t, srv.URL, "confirm", token); s != 200 {
		t.Fatal(s)
	}
	if s, _ := press(t, srv.URL, "confirm", token); s != 404 {
		t.Fatalf("the link worked twice: %d", s)
	}
	if _, a = ask(t, srv.URL, mac, "account", nil); a.Mail != "vera@example.com" || a.Waiting != nil {
		t.Fatalf("account: %+v", a)
	}

	// Its devices, and only what belongs there.
	d := deviceEntry{ID: strings.Repeat("ab", 8), Name: "iPhone\nof Vera", Kind: "iphone"}
	if s, _ = ask(t, srv.URL, mac, "devices", computerRequest{Name: "Studio", Devices: []deviceEntry{d, {ID: "../x"}}}); s != 200 {
		t.Fatal(s)
	}
	if s, a = ask(t, srv.URL, other, "devices", computerRequest{Devices: []deviceEntry{d}}); s != 200 || a.Mail != "" {
		t.Fatal("kept for a computer that isn't signed in")
	}
	again, err := openAccounts(filepath.Dir(rl.accounts.path)) // from the disk
	if err != nil || len(again.list) != 1 {
		t.Fatal(err, again)
	}
	c := again.list[0].Computers[0]
	if c.ID != id || c.Name != "Studio" || len(c.Devices) != 1 || c.Devices[0].Name != "iPhone of Vera" {
		t.Fatalf("kept: %+v", c)
	}
	if fi, _ := os.Stat(rl.accounts.path); fi.Mode().Perm() != 0o600 {
		t.Fatal(fi.Mode())
	}

	// A second computer with the same email; then the first moves to another one.
	ask(t, srv.URL, other, "signin", computerRequest{Mail: "vera2@example.com", Name: "Linux", Kind: "linux", Lang: "ru"})
	if !strings.Contains((*letters)[1].text, "Впустить") {
		t.Fatal((*letters)[1].text)
	}
	press(t, srv.URL, "confirm", openLetter(t, (*letters)[1]))
	ask(t, srv.URL, mac, "signin", computerRequest{Mail: "vera2@example.com", Name: "Studio"})
	if len(*letters) != 2 {
		t.Fatal("two letters to one address in a minute")
	}
	rl.accounts.limits = limits{}
	ask(t, srv.URL, mac, "signin", computerRequest{Mail: "vera2@example.com", Name: "Studio"})
	press(t, srv.URL, "confirm", openLetter(t, (*letters)[2]))
	if l := rl.accounts.list; len(l) != 1 || len(l[0].Computers) != 2 || len(l[0].Computers[1].Devices) != 1 {
		t.Fatalf("after the move: %+v", l)
	}
	ask(t, srv.URL, mac, "signout", nil)
	if _, a = ask(t, srv.URL, other, "account", nil); a.Mail == "" {
		t.Fatal("the other one went too")
	}
	ask(t, srv.URL, other, "signout", nil)
	if data, _ := os.ReadFile(rl.accounts.path); strings.Contains(string(data), "vera") {
		t.Fatalf("an email without computers is kept: %s", data)
	}
	if strings.Contains(logged.String(), "vera") || strings.Contains(logged.String(), token) {
		t.Fatalf("in the log: %s", logged.String())
	}
}

// One computer deletes the email for all of them.
func TestErase(t *testing.T) {
	var logged bytes.Buffer
	log.SetOutput(&logged)
	defer log.SetOutput(os.Stderr)
	rl, srv, letters := accountsRig(t)
	mac, second, stranger, other := newKey(), newKey(), newKey(), newKey()
	send := func(key ed25519.PrivateKey, mail string) string {
		t.Helper()
		rl.accounts.limits = limits{}
		if s, _ := ask(t, srv.URL, key, "signin", computerRequest{Mail: mail, Name: "Studio"}); s != 200 {
			t.Fatal(s)
		}
		return openLetter(t, (*letters)[len(*letters)-1])
	}
	in := func(key ed25519.PrivateKey, mail string) {
		t.Helper()
		if s, _ := press(t, srv.URL, "confirm", send(key, mail)); s != 200 {
			t.Fatal(s)
		}
	}
	erase := func(key ed25519.PrivateKey, mail string) (int, accountState) {
		t.Helper()
		return ask(t, srv.URL, key, "erase", computerRequest{Mail: mail})
	}
	disk := func() string {
		data, _ := os.ReadFile(rl.accounts.path)
		return string(data)
	}
	in(mac, "vera@example.com")
	in(second, "vera@example.com")
	in(other, "oleg@example.com")
	ask(t, srv.URL, second, "devices", computerRequest{Devices: []deviceEntry{{ID: strings.Repeat("ab", 8), Name: "Vera's iPhone"}}})
	if _, a := ask(t, srv.URL, mac, "account", nil); a.Computers != 2 {
		t.Fatalf("how many: %+v", a)
	}
	pending := send(stranger, "vera@example.com") // a third one, not let in yet

	// Who may not: another's key under this computer's name, one not let in, one with another email; and a request about another email.
	body, _ := json.Marshal(computerRequest{Mail: "vera@example.com"})
	for name, tok := range map[string]string{"another's key": signOp(mac, stranger, "erase", body), "another call": signOp(mac, mac, "signout", body)} {
		if s, _ := call(t, "POST", srv.URL+"/v1/computer/erase", tok, body); s != 403 {
			t.Errorf("%s: %d", name, s)
		}
	}
	for name, key := range map[string]ed25519.PrivateKey{"not let in": stranger, "another email": other} {
		if s, _ := erase(key, "vera@example.com"); s != 409 {
			t.Errorf("%s: %d", name, s)
		}
	}
	for _, m := range []string{"", "oleg@example.com"} {
		if s, _ := erase(mac, m); s != 409 {
			t.Errorf("about %q: %d", m, s)
		}
	}

	// It can't be saved: nothing is gone, neither here nor on the disk, and signing out is no different.
	path := rl.accounts.path
	before := disk()
	rl.accounts.path = filepath.Join(path, "no", "such")
	if s, _ := erase(mac, "vera@example.com"); s != 500 {
		t.Fatalf("not saved: %d", s)
	}
	if s, _ := ask(t, srv.URL, mac, "signout", nil); s != 500 {
		t.Fatalf("signing out, not saved: %d", s)
	}
	rl.accounts.path = path
	if _, a := ask(t, srv.URL, mac, "account", nil); a.Mail != "vera@example.com" || a.Computers != 2 || disk() != before {
		t.Fatalf("after a failure: %+v", a)
	}
	if s, _ := press(t, srv.URL, "look", pending); s != 200 {
		t.Fatalf("the letter went with a failure: %d", s)
	}

	for range 2 { // the second time as if the answer was lost
		if s, a := erase(mac, "vera@example.com"); s != 200 || a != (accountState{}) {
			t.Fatalf("erase: %d %+v", s, a)
		}
	}
	if d := disk(); strings.Contains(strings.ToLower(d), "vera") || !strings.Contains(d, "oleg@example.com") {
		t.Fatalf("on the disk: %s", d)
	}
	if s, _ := press(t, srv.URL, "confirm", pending); s != 404 {
		t.Fatalf("a letter from before let a computer in: %d", s)
	}
	if s, a := ask(t, srv.URL, second, "devices", computerRequest{Devices: []deviceEntry{{ID: strings.Repeat("ab", 8), Name: "Vera's iPhone"}}}); s != 200 || a.Mail != "" || strings.Contains(disk(), "Vera") {
		t.Fatalf("the second computer: %d %+v", s, a)
	}
	if s, _ := erase(second, "vera@example.com"); s != 409 {
		t.Fatalf("by one that's off the list: %d", s)
	}

	// In again and out: the email is still the second's, and the old word doesn't count for it.
	in(second, "vera@example.com")
	in(mac, "vera@example.com")
	ask(t, srv.URL, mac, "signout", nil)
	if s, _ := erase(mac, "vera@example.com"); s != 409 || !strings.Contains(disk(), "vera") {
		t.Fatalf("after signing out: %d", s)
	}
	if strings.Contains(logged.String(), "vera") {
		t.Fatalf("in the log: %s", logged.String())
	}
}

func TestSignInRefused(t *testing.T) {
	rl, srv, letters := accountsRig(t)
	mac := newKey()
	body := []byte(`{"mail":"a@b.co"}`)
	url := srv.URL + "/v1/computer/signin"
	for name, tok := range map[string]string{"no token": "", "another's key": signOp(mac, newKey(), "signin", body),
		"another call": signOp(mac, mac, "signout", body), "another body": signOp(mac, mac, "signin", []byte("{}")),
		"a push's": signPush(mac, mac, body, time.Now().Add(time.Minute))} {
		if s, _ := call(t, "POST", url, tok, body); s != 403 {
			t.Errorf("%s: %d", name, s)
		}
	}
	for _, m := range []string{"", "vera", "a@b", "a@b.co, c@d.co", "Vera <a@b.co>", "a@b.co\nBcc: c@d.co"} {
		if s, _ := ask(t, srv.URL, mac, "signin", computerRequest{Mail: m}); s != 400 {
			t.Errorf("%q: %d", m, s)
		}
	}
	if len(*letters) != 0 {
		t.Fatal(*letters)
	}
	// The link of an earlier letter goes with the new one, and after its time.
	ask(t, srv.URL, mac, "signin", computerRequest{Mail: "a@b.co"})
	ask(t, srv.URL, mac, "signin", computerRequest{Mail: "c@d.co"})
	if s, _ := press(t, srv.URL, "confirm", openLetter(t, (*letters)[0])); s != 404 {
		t.Fatalf("the old link: %d", s)
	}
	rl.accounts.mu.Lock()
	for _, w := range rl.accounts.waiting {
		w.until = time.Now().Add(-time.Second)
	}
	rl.accounts.mu.Unlock()
	if s, _ := press(t, srv.URL, "confirm", openLetter(t, (*letters)[1])); s != 404 {
		t.Fatalf("an old link: %d", s)
	}
	rl.accounts.send = func(string, string, string, string) error { return errors.New("no") }
	if s, a := ask(t, srv.URL, newKey(), "signin", computerRequest{Mail: "e@f.co"}); s != 502 || a.Waiting != nil {
		t.Fatalf("not sent: %d", s)
	}
	rl.accounts.send = nil
	if s, _ := ask(t, srv.URL, newKey(), "signin", computerRequest{Mail: "g@h.co"}); s != 503 {
		t.Fatalf("no letters: %d", s)
	}
}

// Strangers with a key each still can't have more letters sent than there are.
func TestLettersADay(t *testing.T) {
	rl, _, letters := accountsRig(t)
	at := time.Now()
	rl.accounts.limits.now = func() time.Time { return at }
	for range 24 * 60 { // a new key, address and network every minute
		at = at.Add(time.Minute)
		r := httptest.NewRequest("POST", "/", nil)
		r.RemoteAddr = "10.0.0.1:1"
		r.Header.Set("X-Forwarded-For", strings.Join([]string{"9.9.9.9", "1.2." + digits(2) + "." + digits(2)}, ", "))
		rl.accounts.signIn(httptest.NewRecorder(), r, strings.Repeat("0", 32), computerRequest{Mail: digits(8) + "@x.co"})
		rl.accounts.limits.mu.Lock()
		delete(rl.accounts.limits.buckets, "letters by "+strings.Repeat("0", 32))
		rl.accounts.limits.mu.Unlock()
	}
	if n := len(*letters); n < 80 || n > 100 {
		t.Fatalf("%d letters in a day", n)
	}
}

func TestRooms(t *testing.T) {
	rl, srv, _ := accountsRig(t)
	mac := newKey()
	open := func(key ed25519.PrivateKey) string {
		s, b := call(t, "POST", srv.URL+"/v1/computer/code", signOp(key, key, "code", nil), nil)
		var r struct{ Room string }
		json.Unmarshal(b, &r)
		if s != 200 || len(r.Room) != 3 {
			t.Fatalf("%d %s", s, b)
		}
		return r.Room
	}
	whose := func(room string) (int, string) {
		s, b := call(t, "GET", srv.URL+"/v1/code/"+room, "", nil)
		var r struct{ Mac string }
		json.Unmarshal(b, &r)
		return s, r.Mac
	}
	first := open(mac)
	if s, m := whose(first); s != 200 || m != macID(mac.Public().(ed25519.PublicKey)) {
		t.Fatal(s, m)
	}
	time.Sleep(2 * time.Millisecond)
	for range maxRooms {
		open(mac)
	}
	if s, _ := whose(first); s != 404 {
		t.Fatalf("more rooms than one may have: %d", s)
	}
	last := 0
	for range 30 {
		last, _ = whose("999999")
	}
	if last != 429 {
		t.Fatalf("codes can be gone through: %d", last)
	}
	rl.accounts.mu.Lock()
	for i := range 500 {
		rl.accounts.rooms["x"+digits(9)+string(rune('a'+i%26))] = &room{until: time.Now().Add(time.Hour)}
	}
	rl.accounts.mu.Unlock()
	_, b := call(t, "POST", srv.URL+"/v1/computer/code", signOp(mac, mac, "code", nil), nil)
	if !regexp.MustCompile(`"room":"\d{4}"`).Match(b) {
		t.Fatalf("%s", b)
	}
}

func TestRequired(t *testing.T) {
	rl, srv, letters := accountsRig(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	ws, mac := "ws"+strings.TrimPrefix(srv.URL, "http"), newKey()
	if _, reply := signIn(t, ctx, ws, mac, mac); !strings.Contains(reply, `"ok":true`) {
		t.Fatalf("a computer from before the sign-in: %q", reply)
	}
	rl.accounts.required = true
	if _, reply := signIn(t, ctx, ws, mac, mac); !strings.Contains(reply, "sign in") {
		t.Fatalf("not signed in: %q", reply)
	}
	ask(t, srv.URL, mac, "signin", computerRequest{Mail: "a@b.co"})
	press(t, srv.URL, "confirm", openLetter(t, (*letters)[0]))
	if _, reply := signIn(t, ctx, ws, mac, mac); !strings.Contains(reply, `"ok":true`) {
		t.Fatalf("signed in: %q", reply)
	}
}

func TestClientAddress(t *testing.T) {
	for _, c := range []struct{ remote, forwarded, want string }{
		{"8.8.8.8:1", "1.1.1.1", "8.8.8.8"}, // not our proxy: its word is worth nothing
		{"172.17.0.1:1", "6.6.6.6, 1.1.1.1", "1.1.1.1"},
		{"127.0.0.1:1", "", "127.0.0.1"},
		{"10.0.0.1:1", "2a00:1:2:3:4:5:6:7", "2a00:1:2:3::/64"},
	} {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = c.remote
		if c.forwarded != "" {
			r.Header.Set("X-Forwarded-For", c.forwarded)
		}
		if got := clientAddress(r); got != c.want {
			t.Errorf("%+v: %s", c, got)
		}
	}
}

func TestResend(t *testing.T) {
	status := 200
	var got map[string]any
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewDecoder(r.Body).Decode(&got)
		if r.Header.Get("Authorization") != "Bearer k" {
			t.Error("no key")
		}
		w.WriteHeader(status)
		io.WriteString(w, `{"name":"validation_error","message":"a@b.co is bad"}`)
	}))
	defer fake.Close()
	was := resendURL
	resendURL = fake.URL
	defer func() { resendURL = was }()
	t.Setenv("RESEND_KEY", "k")
	t.Setenv("MAIL_FROM", "Lunokod <h@x.co>")
	send := loadMail()
	if err := send("a@b.co", "s", "t", "<p>"); err != nil || got["from"] != "Lunokod <h@x.co>" || got["html"] != "<p>" {
		t.Fatal(err, got)
	}
	status = 422
	if err := send("a@b.co", "s", "t", "<p>"); err == nil || strings.Contains(err.Error(), "a@b.co") {
		t.Fatal(err)
	}
}

func TestShareOfFiles(t *testing.T) {
	b, err := openBlobs(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	b.standing = func(mac string) (standing, bool) { return standing{}, true }
	for i := range 3 {
		if !b.hold("a", maxBlob) {
			t.Fatal(i)
		}
	}
	if b.hold("a", 1) {
		t.Fatal("over its share")
	}
	if !b.hold("b", maxBlob) {
		t.Fatal("one computer took it from another")
	}
	b.letGo("a", maxBlob)
	if !b.hold("a", maxBlob) {
		t.Fatal("not given back")
	}
}

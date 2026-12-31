package main

import (
	"crypto"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestGooglePush(t *testing.T) {
	k, _ := rsa.GenerateKey(rand.Reader, 2048)
	signIns, calls, status, answer, body := 0, 0, 200, `{"name":"projects/heg/messages/1"}`, []byte(nil)
	life := 3600
	var fake *httptest.Server
	fake = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/token" {
			signIns++
			p := strings.Split(r.FormValue("assertion"), ".")
			sig, _ := base64.RawURLEncoding.DecodeString(p[2])
			sum := sha256.Sum256([]byte(p[0] + "." + p[1]))
			claims, _ := base64.RawURLEncoding.DecodeString(p[1])
			var c struct{ Iss, Aud, Scope string }
			json.Unmarshal(claims, &c)
			if rsa.VerifyPKCS1v15(&k.PublicKey, crypto.SHA256, sum[:], sig) != nil || c.Iss != "push@heg" || c.Aud != fake.URL+"/token" || !strings.HasSuffix(c.Scope, "firebase.messaging") {
				t.Errorf("signs in with %s", claims)
			}
			json.NewEncoder(w).Encode(map[string]any{"access_token": "pass", "expires_in": life})
			return
		}
		calls++
		if r.URL.Path != "/v1/projects/heg/messages:send" || r.Header.Get("Authorization") != "Bearer pass" {
			t.Errorf("%s %s", r.URL.Path, r.Header.Get("Authorization"))
		}
		body, _ = io.ReadAll(r.Body)
		w.WriteHeader(status)
		io.WriteString(w, answer)
	}))
	defer fake.Close()
	der, _ := x509.MarshalPKCS8PrivateKey(k)
	account, _ := json.Marshal(map[string]string{"type": "service_account", "project_id": "heg", "private_key_id": "1", "client_email": "push@heg",
		"private_key": string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})), "token_uri": fake.URL + "/token"})
	g, err := newGoogle(account, fake.URL)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := newGoogle([]byte(`{"project_info":{}}`), ""); err == nil {
		t.Fatal("the app's own file is taken for the key")
	}

	srv, ws := newTestRelay(t)
	key := newKey()
	connect(t, ws, key)
	phone := "c" + strings.Repeat("aB3_-", 4) + ":APA91b" + strings.Repeat("xY-_9", 26)
	send := func(change func(*pushRequest)) (int, string) {
		m := pushRequest{Kind: "google", To: phone, Box: []byte("sealed"), Collapse: "c0"}
		if change != nil {
			change(&m)
		}
		b, _ := json.Marshal(m)
		s, out := call(t, "POST", srv.URL+"/v1/push", signPush(key, key, b, time.Now().Add(time.Minute)), b)
		return s, string(out)
	}
	can := func() []string {
		r, err := http.Get(srv.URL + "/v1/about")
		if err != nil {
			t.Fatal(err)
		}
		defer r.Body.Close()
		var a about
		json.NewDecoder(r.Body).Decode(&a)
		return a.Can
	}
	if s, b := send(nil); s != 503 || !strings.Contains(b, "Google") || slices.Contains(can(), "google_push") {
		t.Fatalf("without a key: %d %s", s, b)
	}
	relayOf(srv).push.google = g
	if !slices.Contains(can(), "google_push") {
		t.Fatal("doesn't say it can")
	}

	type sent struct {
		Message struct {
			Token        string
			Data         map[string]string
			Android      map[string]string
			Notification any
		}
	}
	read := func() (m sent) { json.Unmarshal(body, &m); return }
	if s, b := send(nil); s != 200 {
		t.Fatalf("%d %s", s, b)
	}
	m := read().Message
	if m.Token != phone || m.Data["mac"] != macID(key.Public().(ed25519.PublicKey)) || m.Data["box"] != base64.StdEncoding.EncodeToString([]byte("sealed")) ||
		m.Data["collapse"] != "c0" || m.Data["quiet"] != "" || m.Android["priority"] != "HIGH" || m.Notification != nil {
		t.Fatalf("%s", body)
	}
	if s, _ := send(func(m *pushRequest) { m.Quiet, m.Box = true, make([]byte, maxPushBox*3/4) }); s != 200 {
		t.Fatal(s)
	}
	size := 0
	for k, v := range read().Message.Data {
		size += len(k) + len(v)
	}
	if m := read().Message; m.Data["quiet"] != "1" || m.Android["priority"] != "NORMAL" || size > 4096 {
		t.Fatalf("%d bytes, %v", size, m.Android)
	}
	if signIns != 1 {
		t.Fatalf("signed in %d times", signIns)
	}

	for _, c := range []struct {
		status int
		answer string
		want   int
	}{
		{404, `{"error":{"status":"NOT_FOUND","details":[{"errorCode":"UNREGISTERED"}]}}`, 410},
		{403, `{"error":{"status":"PERMISSION_DENIED","details":[{"errorCode":"SENDER_ID_MISMATCH"}]}}`, 410},
		{400, `{"error":{"status":"INVALID_ARGUMENT","details":[{"errorCode":"INVALID_ARGUMENT"},{"fieldViolations":[{"field":"message.token"}]}]}}`, 410},
		{400, `{"error":{"status":"INVALID_ARGUMENT","details":[{"errorCode":"INVALID_ARGUMENT"}]}}`, 502}, // too big, say: the address is good
		{403, `{"error":{"status":"PERMISSION_DENIED"}}`, 502},                                              // our key may not
		{404, `<html>`, 502},
		{503, ``, 502},
		{401, `{"error":{"status":"UNAUTHENTICATED"}}`, 502},
	} {
		status, answer = c.status, c.answer
		if s, b := send(nil); s != c.want || strings.Contains(b, phone) {
			t.Errorf("%d %s: %d %s", c.status, c.answer, s, b)
		}
	}
	status, answer, life = 200, "{}", 60 // over at once, with what's kept in hand
	send(nil)
	send(nil)
	if signIns != 3 { // after the 401, and as that one is over
		t.Fatalf("signed in %d times", signIns)
	}
	before := calls
	if s, _ := send(func(m *pushRequest) { m.To = strings.Repeat("a", 31) }); s != 400 || calls != before {
		t.Fatal(s)
	}
}

package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// What Apple gets for the lock screen and the widget: the right kind and place, and nothing of the content in the clear.
func TestLive(t *testing.T) {
	var head http.Header
	var body map[string]any
	calls := 0
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		head, body = r.Header, nil
		b, _ := io.ReadAll(r.Body)
		json.Unmarshal(b, &body)
	}))
	defer fake.Close()
	k, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	a := newApple(k, "ABC123", "TEAM")
	a.hosts = map[string]string{"sandbox": fake.URL}
	srv, ws := serveRelay(t, a)
	key := newKey()
	connect(t, ws, key)
	send := func(m pushRequest) int {
		m.Kind, m.Env, m.Box = "apple", "sandbox", []byte("sealed")
		b, _ := json.Marshal(m)
		s, _ := call(t, "POST", srv.URL+"/v1/push", signPush(key, key, b, time.Now().Add(time.Minute)), b)
		return s
	}
	long, phone := strings.Repeat("ab", 80)+strings.Repeat("cd", 40), strings.Repeat("ab", 32)
	for _, c := range []struct {
		m                          pushRequest
		event, kind, topic, urgent string
	}{
		{pushRequest{Type: pushLive, To: long}, "update", "liveactivity", ".push-type.liveactivity", "5"},
		{pushRequest{Type: pushLive, To: long, High: true}, "update", "liveactivity", ".push-type.liveactivity", "10"},
		{pushRequest{Type: pushStart, To: long, Lang: "ru"}, "start", "liveactivity", ".push-type.liveactivity", "10"},
		{pushRequest{Type: pushEnd, To: long, Keep: 900}, "end", "liveactivity", ".push-type.liveactivity", "10"},
		{pushRequest{Type: pushQuiet, To: phone}, "", "background", "", "5"},
	} {
		if s := send(c.m); s != 200 {
			t.Fatalf("%s: %d", c.m.Type, s)
		}
		aps := body["aps"].(map[string]any)
		if head.Get("apns-push-type") != c.kind || head.Get("apns-topic") != pushTopic+c.topic || head.Get("apns-priority") != c.urgent || !strings.HasPrefix(head.Get("authorization"), "bearer ") {
			t.Errorf("%s: %v", c.m.Type, head)
		}
		if c.event == "" {
			if aps["content-available"] != 1.0 || aps["alert"] != nil || body["box"] == nil {
				t.Errorf("quiet: %v", body)
			}
			continue
		}
		if aps["event"] != c.event || aps["content-state"].(map[string]any)["box"] != "c2VhbGVk" || aps["timestamp"] == nil {
			t.Errorf("%s: %v", c.m.Type, aps)
		}
		if c.event == "start" && (aps["attributes-type"] != activityType || aps["attributes"].(map[string]any)["mac"] == "" || aps["alert"] == nil) {
			t.Errorf("start: %v", aps)
		}
		if c.event == "end" && aps["dismissal-date"].(float64)-aps["timestamp"].(float64) != 900 {
			t.Errorf("end: %v", aps)
		}
	}
	was := calls
	for name, m := range map[string]pushRequest{"type": {Type: "x", To: phone}, "an activity's address for the phone": {To: long}, "keep": {Type: pushEnd, To: long, Keep: 1e6}} {
		if s := send(m); s != 400 {
			t.Errorf("%s: %d", name, s)
		}
	}
	// Steps use up their own share, not the questions'.
	for range 100 {
		send(pushRequest{Type: pushLive, To: long})
	}
	if s := send(pushRequest{Type: pushLive, To: long}); s != 429 {
		t.Errorf("no limit: %d", s)
	}
	if s := send(pushRequest{To: phone}); s != 200 || calls == was {
		t.Errorf("a note after them: %d", s)
	}
}

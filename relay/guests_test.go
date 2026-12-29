package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// guestRelay is one that has been running for long: who comes now is new.
func guestRelay(t *testing.T) *relay {
	rl, err := newRelay(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	rl.began = time.Now().Add(-time.Hour)
	return rl
}

func come(rl *relay, mac, net string) {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	rl.here(mac, net)
}

func TestStanding(t *testing.T) {
	rl := guestRelay(t)
	if rl.knows("a") {
		t.Fatal("a stranger is known")
	}
	come(rl, "a", "1.1.1.1")
	if s, ok := rl.standing("a"); !ok || !s.newbie || s.net != "1.1.1.1" {
		t.Fatal(s, ok)
	}
	rl.guests["a"].first = time.Now().Add(-newFor)
	if s, ok := rl.standing("a"); !ok || s.newbie {
		t.Fatal("still new after a day", s, ok)
	}
	rl.guests["a"].last = time.Now().Add(-guestLife)
	if rl.knows("a") {
		t.Fatal("known two days after it left")
	}
	rl.macs["a"] = &mac{net: "1.1.1.1"} // connected all that time
	rl.cleared = time.Time{}
	come(rl, "b", "2.2.2.2")
	if s, ok := rl.standing("a"); !ok || s.newbie {
		t.Fatal("forgotten while connected", s, ok)
	}
	rl.accounts.list = []*account{{Computers: []*computerEntry{{ID: "c"}}}}
	if s, ok := rl.standing("c"); !ok || s != (standing{}) {
		t.Fatal(s, ok)
	}
	rl.accounts.required = true
	if rl.knows("a") || !rl.knows("c") {
		t.Fatal("with the sign-in required")
	}
	rl.accounts.required = false

	rl.began = time.Now() // just restarted: who comes was here before
	come(rl, "d", "3.3.3.3")
	if s, _ := rl.standing("d"); s.newbie {
		t.Fatal("new after our restart")
	}
}

func TestManyGuests(t *testing.T) {
	rl := guestRelay(t)
	come(rl, "old", "1.1.1.1")
	rl.guests["old"].first = time.Now().Add(-newFor)
	for i := range maxGuests + 10 {
		come(rl, fmt.Sprint("new", i), "2.2.2.2")
	}
	if len(rl.guests) != maxGuests {
		t.Fatal(len(rl.guests))
	}
	rl.cleared = time.Now().Add(-time.Minute)
	come(rl, "last", "2.2.2.2")
	if len(rl.guests) != 2 || !rl.knows("old") || !rl.knows("last") {
		t.Fatal(len(rl.guests))
	}
}

// Strangers with as many keys as they like leave room for the others.
func TestFilesOfStrangers(t *testing.T) {
	rl := guestRelay(t)
	b := rl.blobs
	come(rl, "old", "9.9.9.9")
	rl.guests["old"].first = time.Now().Add(-newFor)
	took := func(net string) (n int) {
		for i := range 5 {
			m := fmt.Sprint(net, "-", i)
			come(rl, m, net)
			for b.hold(m, 100<<20) {
				n++
			}
		}
		return
	}
	if n := took("1.1.1.1"); n != 8 {
		t.Fatalf("one network: %d00 MB", n)
	}
	if n := took("2.2.2.2"); n != 2 { // up to the newcomers' 1 GB
		t.Fatalf("a second: %d00 MB", n)
	}
	if n := took("3.3.3.3"); n != 0 {
		t.Fatal("a third", n)
	}
	for i := range 3 {
		if !b.hold("old", maxBlob) {
			t.Fatal("no room for who was here before", i)
		}
	}

	// Tiny files count for more than they are.
	rl = guestRelay(t)
	come(rl, "m", "1.1.1.1")
	os.MkdirAll(filepath.Join(rl.blobs.dir, "m"), 0o700)
	for i := range 10 {
		os.WriteFile(filepath.Join(rl.blobs.dir, "m", fmt.Sprint(i)), []byte("x"), 0o600)
	}
	if rl.blobs.hold("m", maxOfMac-9*leastSize) || !rl.blobs.hold("m", maxOfMac-10*leastSize) {
		t.Fatal("tiny files")
	}
}

func TestPushesOfStrangers(t *testing.T) {
	now := time.Now()
	l := limits{now: func() time.Time { return now }}
	n := 0
	for i := range 1000 {
		if l.take(fmt.Sprint("m", i), fmt.Sprint("p", i), standing{fmt.Sprint("net", i), true}) == "" {
			n++
		}
	}
	if n != 120 {
		t.Fatalf("%d from newcomers", n)
	}
	if who := l.take("old", "phone", standing{net: "home"}); who != "" {
		t.Fatal("they used up everybody's:", who)
	}
	if len(l.buckets) != 3*121+2 {
		t.Fatalf("refused ones are kept: %d", len(l.buckets))
	}
	n = 0
	for i := range 1000 {
		if l.take(fmt.Sprint("a", i), fmt.Sprint("b", i), standing{net: "one"}) == "" {
			n++
		}
	}
	if n != 179 { // 300 for all, less those above
		t.Fatal(n)
	}
}

func TestLimitsMemory(t *testing.T) {
	now := time.Now()
	l := limits{now: func() time.Time { return now }}
	r := rate{10, time.Hour}
	for range 10 {
		l.use(limit{"", "drained", r})
	}
	for i := range maxBuckets * 2 {
		l.use(limit{"", fmt.Sprint(i), r})
	}
	if len(l.buckets) > maxBuckets {
		t.Fatal(len(l.buckets))
	}
	now = now.Add(2 * time.Second)
	if who := l.use(limit{"x", "one more", r}); who != "" || len(l.buckets) != 2 {
		t.Fatal(who, len(l.buckets))
	}
	if l.use(limit{"x", "drained", r}) != "x" {
		t.Fatal("a flood freed a drained one")
	}
}

func TestOpenConnections(t *testing.T) {
	rl := guestRelay(t)
	for range maxOpen {
		if !rl.enter("a") {
			t.Fatal("too early")
		}
	}
	if rl.enter("a") || !rl.enter("b") {
		t.Fatal("by network")
	}
	rl.exit("a")
	if !rl.enter("a") {
		t.Fatal("not given back")
	}
}

func TestHealthSaysNothing(t *testing.T) {
	srv, ws := newTestRelay(t)
	connect(t, ws, newKey())
	if s, b := call(t, "GET", srv.URL+"/healthz", "", nil); s != 200 || strings.TrimSpace(string(b)) != `{"ok":true}` {
		t.Fatal(s, string(b))
	}
}

func TestRoomsOfStrangers(t *testing.T) {
	rl := guestRelay(t)
	srv := httptest.NewServer(rl.routes())
	defer srv.Close()
	open := func() int {
		k := newKey()
		s, _ := call(t, "POST", srv.URL+"/v1/computer/code", signOp(k, k, "code", nil), nil)
		return s
	}
	for i := range 5 {
		if s := open(); s != 200 {
			t.Fatal("just installed, not connected yet:", i, s)
		}
	}
	if s := open(); s != 429 {
		t.Fatal("rooms for made-up keys:", s)
	}
	key := newKey()
	connect(t, "ws"+strings.TrimPrefix(srv.URL, "http"), key)
	if s, _ := call(t, "POST", srv.URL+"/v1/computer/code", signOp(key, key, "code", nil), nil); s != 200 {
		t.Fatal("a known one:", s)
	}
}

// The list isn't written anew each time a computer comes or goes.
func TestSeen(t *testing.T) {
	rl := guestRelay(t)
	a := rl.accounts
	a.list = []*account{{ID: "1", Mail: "a@b.co", Computers: []*computerEntry{{ID: "m", Devices: []deviceEntry{}}}}}
	a.seen("m")
	if _, err := os.Stat(a.path); err == nil {
		t.Fatal("written at once")
	}
	a.saveSeen()
	again, err := openAccounts(filepath.Dir(a.path))
	if err != nil || again.list[0].Computers[0].LastSeen.IsZero() {
		t.Fatal(err)
	}
	os.Remove(a.path)
	a.saveSeen()
	if _, err := os.Stat(a.path); err == nil {
		t.Fatal("written with nothing new")
	}
}

// An upload that stops gives its room back, and one that's done leaves the connection usable: the proxy in front keeps those.
func TestStalledUpload(t *testing.T) {
	was := uploadIdle
	uploadIdle = 200 * time.Millisecond
	rl := guestRelay(t)
	srv := httptest.NewServer(rl.routes())
	defer func() { srv.Close(); uploadIdle = was }()
	key, later := newKey(), time.Now().Add(time.Minute)
	m := connect(t, "ws"+strings.TrimPrefix(srv.URL, "http"), key)
	for _, id := range []string{strings.Repeat("a", 32), strings.Repeat("b", 32)} {
		if s, b := call(t, "PUT", srv.URL+"/v1/blobs/"+id, token(key, id, "put", 100, later), []byte("data")); s != 200 {
			t.Fatal(s, string(b))
		}
		time.Sleep(2 * uploadIdle)
	}
	id := strings.Repeat("c", 32)
	from, to := io.Pipe()
	defer to.Close()
	go to.Write([]byte("a part"))
	req, _ := http.NewRequest("PUT", srv.URL+"/v1/blobs/"+id, from)
	req.Header.Set("Authorization", "Bearer "+token(key, id, "put", maxBlob, later))
	if resp, err := http.DefaultClient.Do(req); err == nil {
		resp.Body.Close()
		if resp.StatusCode != 400 {
			t.Fatal(resp.StatusCode)
		}
	}
	rl.blobs.mu.Lock()
	defer rl.blobs.mu.Unlock()
	if n := rl.blobs.held[m.id]; n != 0 {
		t.Fatal("still held:", n)
	}
}

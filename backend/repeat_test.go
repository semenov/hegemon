package main

import (
	"crypto/ecdh"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// A request sent again after a broken connection is done once, and both get the one answer.
func TestRepeated(t *testing.T) {
	var done atomic.Int32
	hold := make(chan struct{})
	call := func(rpcRequest) (int, any) {
		n := done.Add(1)
		<-hold
		return 200, map[string]int{"n": int(n)}
	}
	ask := func(from, method, key string) string {
		status, body := answerOnce(rpcRequest{Method: method, Path: "/api/x", Key: key, from: []byte(from)}, call)
		data, _ := json.Marshal(body)
		return fmt.Sprint(status, " ", string(data))
	}
	var wg sync.WaitGroup
	got := make([]string, 5)
	for i := range got { // the first is still at it when the others come
		wg.Go(func() { got[i] = ask("phone", "POST", "one") })
	}
	time.Sleep(50 * time.Millisecond)
	close(hold)
	wg.Wait()
	for _, g := range append(got, ask("phone", "POST", "one")) { // and one after
		if g != `200 {"n":1}` {
			t.Fatalf("answers %q", got)
		}
	}
	for i, k := range [][3]string{{"phone", "POST", "two"}, {"ipad", "POST", "one"}, {"phone", "POST", ""}, {"phone", "POST", ""}, {"phone", "GET", "one"}} {
		if g, want := ask(k[0], k[1], k[2]), fmt.Sprintf(`200 {"n":%d}`, i+2); g != want {
			t.Errorf("%v: %s, want %s", k, g, want)
		}
	}

	keptAnswers.Lock() // long ago: forgotten
	for _, a := range keptAnswers.by {
		a.at = a.at.Add(-keepAnswers - time.Second)
	}
	keptAnswers.swept = time.Time{}
	keptAnswers.Unlock()
	ask("phone", "POST", "three")
	keptAnswers.Lock()
	defer keptAnswers.Unlock()
	if len(keptAnswers.by) != 1 {
		t.Errorf("%d are kept", len(keptAnswers.by))
	}
}

// Each side says its version: apps from before say nothing and are let in as they were; one that can't work with this server is told to update.
func TestVersions(t *testing.T) {
	r := newMuxRig(t)
	phone, _ := ecdh.X25519().GenerateKey(rand.Reader)
	d, _ := addDevice("iPhone", "iphone", phone.PublicKey().Bytes())
	ch := uint32(0)
	hello := func(more map[string]any) map[string]any {
		ch++
		r.m.handle(ch, frameOpen, nil)
		eph, _ := ecdh.X25519().GenerateKey(rand.Reader)
		msg := map[string]any{"t": "hello", "key": phone.PublicKey().Bytes(), "eph": eph.PublicKey().Bytes()}
		for k, v := range more {
			msg[k] = v
		}
		w := r.say(ch, msg)
		if pc := r.m.chans[ch]; pc != nil { // what it says of itself counts from its first sealed message; this one asks for nothing
			zero := make([]byte, 12)
			r.m.handle(ch, frameData, pc.sc.recv.Seal(zero, zero, []byte("x"), nil))
		}
		return w
	}
	row := func() deviceRow {
		_, body := listDevices(nil)
		return body.(map[string]any)["devices"].([]deviceRow)[0]
	}
	if w := hello(nil); w["t"] != "welcome" || w["api"] != float64(apiVersion) || w["run"] != serverRun {
		t.Fatalf("an app from before: %v", w)
	}
	if x := row(); x.App != "" || x.Old {
		t.Fatalf("it said nothing: %+v", x)
	}
	hello(map[string]any{"app": "0.1.0", "api": 1})
	if x := row(); x.App != "0.1.0" || x.Old || x.ID != d.ID {
		t.Fatalf("%+v", x)
	}
	hello(map[string]any{"app": "0.0.9", "api": 0})
	if x := row(); x.App != "0.0.9" || !x.Old {
		t.Fatalf("%+v", x)
	}
	hello(map[string]any{"app": "<b>", "api": 9})
	if x := row(); x.App != "" {
		t.Fatalf("%+v", x)
	}

	// Each app has its own ladder: the iPhone's is told to update, the others aren't.
	was := appRules
	defer func() { appRules = was }()
	appRules = map[string]appRule{"ios": {wanted: 3, oldest: 2}, "android": {wanted: 1}}
	if w := hello(map[string]any{"app": "0.1.0", "api": 1}); w["error"] != errOldApp || w["code"] != whyOldApp {
		t.Fatalf("too old: %v", w)
	}
	if w := hello(map[string]any{"client": "ios", "app": "0.1.0", "api": 1}); w["code"] != whyOldApp {
		t.Fatalf("too old, and says who it is: %v", w)
	}
	if w := hello(map[string]any{"client": "ios", "app": "0.3.0", "api": 2}); w["t"] != "welcome" || !row().Old {
		t.Fatalf("new enough to be let in, and to be updated: %v %+v", w, row())
	}
	for _, c := range []string{"android", "watch"} { // one that this server has never heard of is let in too
		if w := hello(map[string]any{"client": c, "app": "0.1.0", "api": 1}); w["t"] != "welcome" || row().Old {
			t.Fatalf("%s: %v %+v", c, w, row())
		}
	}
	if v := versionNow(phone.PublicKey().Bytes()); v.AppAPI != 0 {
		t.Fatalf("an unknown app is told to update: %+v", v)
	}
	hello(map[string]any{"client": "ios", "app": "0.3.0", "api": 2})
	if v := versionNow(phone.PublicKey().Bytes()); v.AppAPI != 3 || v.Ready {
		t.Fatalf("%+v", v)
	}
	updateSince.Store(1)
	defer updateSince.Store(0)
	if !versionNow(nil).Ready {
		t.Fatal("a new version waits, and it isn't said")
	}
}

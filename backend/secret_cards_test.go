package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const keyWhy = "Ключ нужен, чтобы показать карту магазинов. Его дают в кабинете разработчика Яндекса, раздел «Ключи»."

// nowhere: the value is in no file of the state folder but the secret's own, nor in what the apps or the phones were told.
func (r *newsRig) nowhere(value string) {
	r.t.Helper()
	filepath.Walk(stateDir, func(p string, st os.FileInfo, err error) error {
		if err != nil || st.IsDir() || filepath.Dir(p) == secretsDir() {
			return nil
		}
		if b, _ := os.ReadFile(p); strings.Contains(string(b), value) {
			r.t.Errorf("the value is in %s", p)
		}
		return nil
	})
	if s := r.snap(); strings.Contains(s, value) || strings.Contains(r.pushed(), value) {
		r.t.Error("the value is in the chat or in a notification")
	}
}

// The agent asks for a key: a card in the chat and in the inbox; what's pasted is saved under the name, and the agent hears of it without the value.
func TestSecretAskedInChat(t *testing.T) {
	r := newNewsRig(t)
	r.hold()
	ask := func() string {
		t.Helper()
		out, err := handleLocal(localRequest{Cmd: "secret", Chat: r.c.meta.ID, Text: keyWhy, Secret: &SecretCard{Kind: cardAsk, Name: "MAPS_KEY"}})
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	r.userAsks("put a map on the site", "me")
	ask()
	if out := ask(); !strings.Contains(out, "already") {
		t.Fatal(out)
	}
	if p := r.pushed(); strings.Count(p, "A key is needed: MAPS_KEY") != 1 {
		t.Fatal(p)
	}
	pushes := r.pushed()
	r.says("I need a key for the map.")
	if r.pushed() != pushes {
		t.Fatal("told twice:", r.pushed())
	}
	list := r.inbox()
	if len(list) != 1 || list[0].Kind != "question" || list[0].Need != needDo || list[0].Brief.ask() == nil || list[0].Brief.Happened != keyWhy || list[0].Ru != "Нужен ключ: MAPS_KEY" {
		t.Fatalf("%+v", list)
	}
	e := list[0]
	// Other words of the user's leave it there.
	r.userAsks("and make it green", "u2")
	r.says("Done.")
	if l := r.inbox(); len(l) != 1 {
		t.Fatalf("%+v", l)
	}
	const value = "maps-value-12345"
	body := mustJSON(map[string]any{"entry": e.ID, "value": " " + value + "\n", "shared": true, "client_id": "g1"})
	for range 2 { // the second time the answer was lost
		if st, resp := giveKey(body); st != 200 {
			t.Fatal(st, resp)
		}
	}
	all := allSecrets()
	if len(all) != 1 || all[0].Name != "MAPS_KEY" || !all[0].shared() || all[0].Value != value {
		t.Fatalf("%d", len(all))
	}
	r.got("MAPS_KEY, which you asked for")
	r.c.mu.Lock()
	it, said := r.c.find(e.Item), r.c.find("u-g1")
	r.c.mu.Unlock()
	var b Brief
	if json.Unmarshal(it.Input, &b); b.Secret.State != "given" || said == nil || len(said.Secrets) != 1 {
		t.Fatalf("%s %+v", it.Input, said)
	}
	if l := r.inbox(); len(l) != 0 {
		t.Fatalf("%+v", l)
	}
	if st, _ := giveKey(mustJSON(map[string]any{"entry": e.ID, "value": "other-value", "client_id": "g2"})); st != 409 || secretByID(all[0].ID).Value != value {
		t.Fatal("a card that's over took another", st)
	}
	r.nowhere(value)
}

// The key came another way: attached and named, or saved on the screen with all secrets, where the agent then goes on.
func TestSecretCameAnotherWay(t *testing.T) {
	r := newNewsRig(t)
	r.hold()
	r.userAsks("put a map on the site", "me")
	ask := func(name string) {
		if _, err := handleLocal(localRequest{Cmd: "secret", Chat: r.c.meta.ID, Text: keyWhy, Secret: &SecretCard{Kind: cardAsk, Name: name}}); err != nil {
			t.Fatal(err)
		}
	}
	ask("ONE_KEY")
	time.Sleep(5 * time.Millisecond)
	if _, err := keepSecret("ONE_KEY", "one-value-1", secretHome(r.c.mainDir())); err != nil {
		t.Fatal(err)
	}
	r.says("Thanks.")
	if l := r.inbox(); len(l) != 0 {
		t.Fatalf("%+v", l)
	}
	ask("TWO_KEY")
	if st, resp := addSecret(mustJSON(map[string]string{"value": "two-value-2", "name": "TWO_KEY"})); st != 200 {
		t.Fatal(st, resp)
	}
	waitFor(t, "the agent is told", func() bool { return len(r.inbox()) == 0 })
	r.got("TWO_KEY, which you asked for")
}

// A task asks: that's its report, and the key has it go on.
func TestSecretAskedInTask(t *testing.T) {
	r := newNewsRig(t)
	r.hold()
	r.add("A")
	r.call("POST", "auto", map[string]any{"on": true})
	waitFor(t, "it's being done", func() bool { return r.room("A") != nil && r.busy() })
	room := r.room("A")
	if _, err := handleLocal(localRequest{Cmd: "secret", Chat: room.meta.ID, Text: keyWhy, Secret: &SecretCard{Kind: cardAsk, Name: "MAPS_KEY"}}); err != nil {
		t.Fatal(err)
	}
	r.lineIn(room, `{"type":"result","subtype":"success"}`)
	waitFor(t, "it's asked", func() bool { return len(r.inbox()) == 1 })
	e := r.inbox()[0]
	if e.Kind != "task" || e.Brief.ask() == nil || e.Question != "A key is needed: MAPS_KEY" || e.Need != needDo {
		t.Fatalf("%+v", e)
	}
	if st, resp := giveKey(mustJSON(map[string]any{"entry": e.ID, "value": "maps-value-12345", "client_id": "g1"})); st != 200 {
		t.Fatal(st, resp)
	}
	if s, err := findSecret(r.c.mainDir(), "MAPS_KEY"); err != nil || s.shared() {
		t.Fatal(err, s)
	}
	waitFor(t, "it goes on", func() bool { return len(r.inbox()) == 0 })
	r.nowhere("maps-value-12345")
}

// A card with a secret or a file for the user: no value in the chat, the phone fetches it.
func TestSecretGiven(t *testing.T) {
	r := newNewsRig(t)
	s, err := keepSecret("ADMIN_PASSWORD", "hunter-two-22", secretHome(r.c.mainDir()))
	if err != nil {
		t.Fatal(err)
	}
	give := func(card *SecretCard) *Item {
		t.Helper()
		if _, err := handleLocal(localRequest{Cmd: "secret", Chat: r.c.meta.ID, Secret: card}); err != nil {
			t.Fatal(err)
		}
		r.c.mu.Lock()
		defer r.c.mu.Unlock()
		return r.c.items[len(r.c.items)-1]
	}
	it := give(&SecretCard{Kind: cardGive, Name: s.Name, ID: s.ID})
	get := func(item string) (int, map[string]any) {
		st, resp := callAPI(rpcRequest{Method: "GET", Path: "/api/chats/" + r.c.meta.ID + "/secret?item=" + item})
		m, _ := resp.(map[string]any)
		return st, m
	}
	if st, m := get(it.ID); st != 200 || m["value"] != "hunter-two-22" {
		t.Fatal(st, m)
	}
	if _, err := keepSecret("ADMIN_PASSWORD", "hunter-three-33", s.Folder); err != nil {
		t.Fatal(err)
	}
	if st, m := get(it.ID); st != 200 || m["value"] != "hunter-three-33" {
		t.Fatal("the one in its place", st, m)
	}
	r.nowhere("hunter-")
	key := filepath.Join(t.TempDir(), "release.p12")
	os.WriteFile(key, []byte{1, 2, 0, 3}, 0o600)
	it = give(&SecretCard{Kind: cardGive, Name: "release.p12", Path: key, Size: 4})
	if st, m := get(it.ID); st != 200 || string(m["data"].([]byte)) != "\x01\x02\x00\x03" {
		t.Fatal(st, m)
	}
	os.WriteFile(key, make([]byte, maxGiven+1), 0o600)
	if st, _ := get(it.ID); st != 404 {
		t.Fatal(st)
	}
	if st, _ := get("x-1"); st != 404 { // only what was put on a card
		t.Fatal(st)
	}
	if webMay("GET", "/api/chats/"+r.c.meta.ID+"/secret") || webMay("POST", "/api/secrets/given") {
		t.Fatal("a browser may have it")
	}
}

func TestNewPassword(t *testing.T) {
	a, b := newPassword(24), newPassword(24)
	if len(a) != 24 || a == b || !plainEnvRe.MatchString(a) {
		t.Fatal("not a password")
	}
}

// giveKey goes as the app's request does.
func giveKey(body json.RawMessage) (int, any) {
	return callAPI(rpcRequest{Method: "POST", Path: "/api/secrets/given", Body: body})
}

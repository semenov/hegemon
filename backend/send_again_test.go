package main

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A message that didn't get to the agent, sent again under its ID, gets there: once, at the chat's end, with all it had.
func TestSendAgain(t *testing.T) {
	r := newAutoRig(t)
	r.sayTo(r.c, "first", "a")
	r.c.mu.Lock()
	r.c.markSent(1)
	was := r.c.proc
	was.stdin.Close() // Claude can't be reached
	r.c.mu.Unlock()
	picture := base64.StdEncoding.EncodeToString([]byte("a picture"))
	body := map[string]any{"text": "paint it", "client_id": "b", "secrets": []string{"s3cret-value"},
		"images": []map[string]any{{"data": picture, "media_type": "image/jpeg", "thumb": "dGh1bWI="}}}
	if got := r.call("POST", "messages", body); got != 500 {
		t.Fatal("reached: ", got)
	}
	if got := users(r.c); got != "first:sent|paint it:failed" {
		t.Fatal(got)
	}
	secrets := lastOf(r.c, "user").Secrets
	if len(secrets) != 1 || !there(secretPath(secrets[0])) {
		t.Fatal("the secret went: ", secrets)
	}
	<-was.done
	for range 200 {
		r.c.mu.Lock()
		gone := r.c.proc == nil
		if gone {
			r.c.put(&Item{ID: "n-1", Kind: "notice", Text: "meanwhile"})
		}
		r.c.mu.Unlock()
		if gone {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	// The app has only its words by now: the rest is here.
	for range 2 { // the second time it's there already
		if got := r.call("POST", "messages", map[string]any{"text": "paint it", "client_id": "b"}); got != 200 {
			t.Fatal(got)
		}
	}
	it := lastOf(r.c, "user")
	if got := users(r.c); got != "first:sent|paint it:queued" || len(it.Images) != 1 || len(it.Secrets) != 1 || it.Secrets[0] != secrets[0] || len(allSecrets()) != 1 {
		t.Fatalf("%s %+v", got, it)
	}
	r.c.mu.Lock()
	last := r.c.items[len(r.c.items)-1].ID
	r.c.mu.Unlock()
	if last != "u-b" {
		t.Fatal("not at the end: ", last)
	}
	r.got("paint it")
	r.got(picture)
	if n := strings.Count(r.sentText(), "paint it"); n != 1 {
		t.Fatal("told ", n, " times")
	}
}

// What can't be sent stays there as it was, and says why.
func TestSendAgainInVain(t *testing.T) {
	r := newAutoRig(t)
	id := r.c.meta.ID
	r.c.mu.Lock()
	r.c.put(&Item{ID: "u-f", Kind: "user", Text: "look", State: "failed", Files: []FileRef{{Name: "plan.txt", Size: 4}}})
	r.c.mu.Unlock()
	if got := r.call("POST", "messages", map[string]any{"text": "look", "client_id": "f"}); got != 409 {
		t.Fatal(got)
	}
	dir := filepath.Join(filesDir(id), safeName("u-f"))
	os.MkdirAll(dir, 0o700)
	os.WriteFile(filepath.Join(dir, "plan.txt"), []byte("plan"), 0o600)
	folder := r.c.projectDir()
	os.Rename(folder, folder+"-away") // Claude can't start
	if got := r.call("POST", "messages", map[string]any{"text": "look", "client_id": "f"}); got != 500 {
		t.Fatal(got)
	}
	if got := users(r.c); got != "look:failed" {
		t.Fatal(got)
	}
	os.Rename(folder+"-away", folder)
	// By the request that was to make the chat, too.
	if status, _, ok := chatMadeBy(messageIn{Text: "look", ClientID: "f"}); !ok || status != 200 {
		t.Fatal(status, ok)
	}
	if got := users(r.c); got != "look:queued" {
		t.Fatal(got)
	}
	r.got("plan.txt")
}

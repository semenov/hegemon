package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// cutWith is the chat as the next server finds it: these messages weren't taken as the last one stopped.
func (r *autoRig) cutWith(cut Cut, items ...*Item) {
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	cut.At = time.Now().UnixMilli()
	for _, it := range items {
		it.Kind, it.State, it.Error = "user", "failed", serverStopped
		r.c.put(it)
		cut.Queued = append(cut.Queued, it.ID)
	}
	r.c.meta.Cut = &cut
}

// onDisk is the chat as a server started now would have it.
func onDisk(t *testing.T, c *Chat) *Chat {
	t.Helper()
	s, err := readChat(filepath.Join(chatsDir(), c.meta.ID+".json"))
	if err != nil {
		t.Fatal(err)
	}
	n := newChat(s.Meta)
	n.restore(s.Items)
	return n
}

func itemOf(c *Chat, id string) Item {
	c.mu.Lock()
	defer c.mu.Unlock()
	if it := c.item(id); it != nil {
		return *it
	}
	return Item{}
}

// No agent can begin: the project's folder is gone. The messages stay, with their pictures and files, and say why.
func TestCutKeptWhenRefused(t *testing.T) {
	for name, engine := range map[string]string{"Claude": "", "Codex": engineCodex, "OpenCode": engineOpenCode, "Antigravity": engineAntigravity} {
		t.Run(name, func(t *testing.T) {
			r := newAutoRig(t)
			r.c.meta.Engine = engine
			os.MkdirAll(imagesDir(r.c.meta.ID), 0o700)
			os.WriteFile(imagePath(r.c.meta.ID, "u-a", 0), []byte("picture"), 0o600)
			r.cutWith(Cut{Turn: true}, &Item{ID: "u-a", Text: "look", Images: []string{"th"}, Files: []FileRef{{Name: "x.txt", Size: 3}}}, &Item{ID: "u-b", Text: "and this"})
			os.RemoveAll(r.c.projectDir())
			r.c.goOn()
			if got := users(r.c); got != "look:failed|and this:failed" {
				t.Fatal(got)
			}
			r.c.mu.Lock()
			r.c.writeLocked()
			r.c.mu.Unlock()
			for _, c := range []*Chat{r.c, onDisk(t, r.c)} {
				if it := itemOf(c, "u-a"); it.Error != agentRefused || len(it.Images) != 1 || len(it.Files) != 1 || c.meta.Cut != nil {
					t.Fatalf("%+v", it)
				}
			}
			if russian(agentRefused) == agentRefused || russian(pictureGone) == pictureGone {
				t.Fatal("no Russian")
			}
		})
	}
}

// A picture that can't be read: its message isn't sent without it, the next one goes, with the note on the cut.
func TestCutKeptWithoutPicture(t *testing.T) {
	r := newAutoRig(t)
	r.cutWith(Cut{Turn: true}, &Item{ID: "u-a", Images: []string{"th"}}, &Item{ID: "u-b", Text: "and this"})
	r.c.goOn()
	r.got("and this")
	if it := itemOf(r.c, "u-a"); it.State != "failed" || it.Error != pictureGone || len(it.Images) != 1 {
		t.Fatalf("%+v", it)
	}
	if got := users(r.c); got != ":failed|and this:queued" || strings.Count(r.sentText(), "cut you off") != 1 {
		t.Fatal(got)
	}
}

// The server dies between the save and the sending: the message is on the disk, and isn't sent by itself again.
func TestCutKeptOverCrash(t *testing.T) {
	r := newAutoRig(t)
	r.cutWith(Cut{}, &Item{ID: "u-a", Text: "look"})
	r.c.meta.Archived = true // sending begins with foldersMu
	foldersMu.Lock()
	over := make(chan struct{})
	go func() { r.c.goOn(); close(over) }()
	path := filepath.Join(chatsDir(), r.c.meta.ID+".json")
	waitFor(t, "saved", func() bool {
		s, err := readChat(path)
		return err == nil && s.Meta.Cut == nil && len(s.Items) == 1
	})
	next := onDisk(t, r.c)
	foldersMu.Unlock()
	<-over
	if it := itemOf(next, "u-a"); it.Text != "look" || it.State != "failed" || it.Error != serverStopped || next.meta.Cut != nil {
		t.Fatalf("%+v", it)
	}
	// and without the crash: once, and not again
	r.got("look")
	r.c.goOn()
	if got := users(r.c); got != "look:queued" || strings.Count(r.sentText(), `"look"`) != 1 || itemOf(r.c, "u-a").Error != "" {
		t.Fatal(got)
	}
}

// A task's session that can't begin: the user's words stay, and it hears of the restart with the next message.
func TestCutKeptInRoom(t *testing.T) {
	r := newAutoRig(t)
	r.add("A")
	r.want("A|A|true")
	waitFor(t, "sent", func() bool { r.c.mu.Lock(); defer r.c.mu.Unlock(); return r.job("A").Sent })
	room := r.at()
	r.lineIn(room, cutText)
	room.mu.Lock()
	room.meta.Started = true
	p := room.proc
	room.proc = nil
	p.stop()
	room.put(&Item{ID: "u-m", Kind: "user", Text: "mind the edges", State: "failed", Error: serverStopped})
	room.meta.Cut = &Cut{At: time.Now().UnixMilli(), Turn: true, Queued: []string{"u-m"}}
	room.mu.Unlock()
	dir := room.projectDir()
	os.Rename(dir, dir+"-away")
	room.goOn()
	if it := itemOf(room, "u-m"); it.State != "failed" || it.Error != agentRefused {
		t.Fatalf("%+v", it)
	}
	room.mu.Lock()
	cut := room.meta.Cut
	room.mu.Unlock()
	if cut == nil || !cut.Turn || len(cut.Queued) > 0 {
		t.Fatalf("%+v", cut)
	}
	os.Rename(dir+"-away", dir)
}

// What tasks say to each other: who asked hears that the question wasn't taken; news is told again.
func TestCutKeptLinks(t *testing.T) {
	r := newLinkRig(t)
	side := LinkSide{Chat: r.home.meta.ID, Project: "two", Name: "two", Task: "S"}
	add := func(l *Link) {
		linkStore.Lock()
		defer linkStore.Unlock()
		loadLinks()
		l.Created = time.Now().UnixMilli()
		linkStore.byID[l.ID] = l
	}
	to := LinkSide{Chat: r.c.meta.ID, Project: "one", Name: "one"}
	add(&Link{ID: "q1", Kind: linkAsk, From: side, To: to, Text: "In use?", Sent: true})
	add(&Link{ID: "n1", Kind: linkNeed, From: side, To: to, Closed: 1, Replies: []Reply{{How: "asks", Text: "old", Sent: true}, {How: "done", Text: "it's built", Sent: true}}})
	add(&Link{ID: "n2", Kind: linkNeed, From: side, To: to, Closed: 1, Replies: []Reply{{How: "done", Text: "it's painted", Sent: true}}})
	add(&Link{ID: "n3", Kind: linkNeed, From: side, To: to, Closed: 1, Replies: []Reply{{How: "done", Text: "told long ago", Sent: true}}})
	r.cutWith(Cut{}, &Item{ID: "u-ln-q1", Text: "In use?"}, &Item{ID: "u-re-n1-1", Text: "it's built\n\nit's painted"})
	os.RemoveAll(r.c.projectDir())
	r.c.goOn()
	if got := users(r.c); got != "In use?:failed|it's built\n\nit's painted:failed" {
		t.Fatal(got)
	}
	is := func(id string, want ...bool) {
		t.Helper()
		l, _ := linkByID(id)
		for i, sent := range want {
			if l.Replies[i].Sent != sent {
				t.Fatalf("%s: %+v", id, l.Replies)
			}
		}
	}
	if l, _ := linkByID("q1"); l.Closed == 0 || len(l.Replies) != 1 || l.Replies[0].How != "failed" || !strings.Contains(l.Replies[0].Text, "is gone") {
		t.Fatalf("%+v", l)
	}
	is("n1", true, false)
	is("n2", false)
	is("n3", true)
	// the news comes again under the same ID, and is said this time
	os.MkdirAll(r.c.projectDir(), 0o755)
	if status, resp := r.c.send(messageIn{Text: "it's built", ClientID: "re-n1-1", From: "Done in one"}); status != 200 {
		t.Fatal(resp)
	}
	r.got("it's built")
	if it := itemOf(r.c, "u-re-n1-1"); it.State != "queued" || it.Error != "" {
		t.Fatalf("%+v", it)
	}
	// after a crash nothing was noted
	add(&Link{ID: "q2", Kind: linkAsk, From: side, To: to, Text: "And now?", Sent: true})
	r.c.mu.Lock()
	r.c.put(&Item{ID: "u-ln-q2", Kind: "user", Text: "And now?", State: "failed", Error: serverStopped})
	r.c.mu.Unlock()
	r.c.linksLeft()
	r.c.linksLeft()
	if l, _ := linkByID("q2"); l.Closed == 0 || len(l.Replies) != 1 {
		t.Fatalf("%+v", l)
	}
}

// After a crash: which of the messages still "queued" have an answer.
func TestUnanswered(t *testing.T) {
	u := func(id string) *Item { return &Item{ID: id, Kind: "user", State: "queued"} }
	sent := &Item{ID: "s", Kind: "user", State: "sent"}
	text, end := &Item{ID: "t", Kind: "text"}, &Item{ID: "e", Kind: "turn"}
	broke, quiet := &Item{ID: "b", Kind: "turn", Error: "limit"}, &Item{ID: "q", Kind: "turn", State: "quiet"}
	for name, k := range map[string]struct {
		items []*Item
		want  string
	}{
		"answered":                           {[]*Item{u("1"), text, end}, ""},
		"written into an answer":             {[]*Item{sent, text, u("1"), text, end}, "1"},
		"and then answered":                  {[]*Item{sent, text, u("1"), end, text, end}, ""},
		"after the answer":                   {[]*Item{sent, text, end, u("1")}, "1"},
		"the answer broke off":               {[]*Item{u("1"), broke}, "1"},
		"during a compact":                   {[]*Item{sent, text, end, u("1"), quiet}, "1"},
		"the second, into the first's":       {[]*Item{u("1"), u("2"), text, end}, "2"},
		"a step of an agent in between":      {[]*Item{sent, end, {ID: "x", Kind: "tool", Parent: "p"}, u("1"), text, end}, ""},
		"an old one, others came after it":   {[]*Item{sent, text, u("1"), end, sent, text, end}, ""},
		"three waited, the second's is over": {[]*Item{sent, sent, u("1"), text, end, text, end}, "1"},
		"it came after the first's end":      {[]*Item{sent, sent, sent, end, u("1"), u("2"), text, end}, "12"},
	} {
		got := ""
		for _, it := range k.items {
			if unanswered(k.items)[it.ID] {
				got += it.ID
			}
		}
		if got != k.want {
			t.Errorf("%s: %q, want %q", name, got, k.want)
		}
	}
}

// Words to a task are sent again from the session's own folder: their files stay.
func TestLendKeepsItsOwn(t *testing.T) {
	emptyState(t)
	dir := filepath.Join(filesDir("room"), safeName("u-a"))
	os.MkdirAll(dir, 0o700)
	p := filepath.Join(dir, "x.txt")
	os.WriteFile(p, []byte("here"), 0o600)
	got := lend("room", "a", []string{p})
	if data, _ := os.ReadFile(p); len(got) != 1 || got[0] != p || string(data) != "here" {
		t.Fatalf("%v %q", got, data)
	}
}

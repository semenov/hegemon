package main

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// bgEnds: a background command of the chat's own ends, and wakes its agent.
func (r *newsRig) bgEnds() {
	r.c.mu.Lock()
	r.c.put(&Item{ID: "b", Kind: "tool", Tool: "Bash", ToolID: "b", State: "done", Bg: &Background{Task: "b", Type: "bash", Status: "running"}})
	r.c.put(&Item{ID: "turn-b", Kind: "turn"})
	r.c.meta.ReadAt = time.Now().UnixMilli() + 1
	r.c.bgItems = map[string]string{"b": "b"}
	r.c.mu.Unlock()
	time.Sleep(3 * time.Millisecond)
	r.lineIn(r.c, `{"type":"system","subtype":"task_notification","task_id":"b","status":"completed","summary":"Count"}`)
}

// Whatever but the user began the turn: the word leaves nothing.
func TestSilentAnyTurn(t *testing.T) {
	sent := func(in messageIn) func(r *newsRig) {
		return func(r *newsRig) {
			if st, resp := r.c.send(in); st != 200 {
				r.t.Fatal(st, resp)
			}
			r.taken()
		}
	}
	for name, begin := range map[string]func(r *newsRig){
		"background":      (*newsRig).bgEnds,
		"another project": sent(messageIn{Text: "**A**", ClientID: replyItem + "x-0", From: "Done in two", byAgent: true}),
		"restart":         sent(messageIn{Text: "Go on.", From: fromRestart}),
		"sign-in":         sent(messageIn{Text: "Go on.", From: fromSignIn}),
		"switch":          sent(messageIn{Text: "Go on.", From: fromSwitch}),
	} {
		for _, words := range [][]string{{"SILENT"}, {"SIL", "ENT"}, {"**SIL", "ENT**\n"}, {"Nothing here.\n\nSIL", "ENT"},
			{silentTag}, {"<hege", "mon-sil", "ent/>"}, {"`<lunokod-", "silent/>`"}, {"```xml\n<lunokod-sil", "ent/>\n```"}, {"SIL", "ENT reste"}, {"<lunokod-silent/", "> reste"},
			{"<Lunokod_Silent>", "</Lunokod_Silent>"}, {"<lunokod-sil", "ent"}, {"&lt;lunokod-silent", "/&gt;"}, {"<silent/>"}, {"<lunokod-silent>All ", "is well</lunokod-silent>"}} {
			t.Run(name+" "+strings.Join(words, "+"), func(t *testing.T) {
				r := newNewsRig(t)
				was := r.summary()
				begin(r)
				if now := r.summary(); !now.Updated.Equal(was.Updated) {
					t.Fatalf("moved at the start: %v, %v", was.Updated, now.Updated)
				}
				from := r.seq()
				r.says(words...)
				if s := r.seen(from); strings.Contains(s, "SIL") || strings.Contains(s, "ENT") || strings.Contains(strings.ToLower(s), "silent") || strings.Contains(s, "reste") || strings.Contains(s, "thinking") && len(words[0]) < 10 {
					t.Fatalf("the apps saw %q", s)
				}
				now := r.summary()
				if now.Unread || now.Preview != was.Preview && name == "background" || !now.Updated.Equal(was.Updated) || r.pushed() != "" {
					t.Fatalf("%+v\n%+v\n%s", was, now, r.pushed())
				}
				r.c.mu.Lock()
				defer r.c.mu.Unlock()
				if last := lastItem(r.c); last.Kind != "turn" || last.State != "quiet" {
					t.Fatalf("%+v", last)
				}
				for _, it := range r.c.items {
					if it.Veiled || it.Kind == "thinking" || it.Kind == "text" && it.Text != "I will." {
						t.Fatalf("left: %+v", it)
					}
				}
			})
		}
	}
}

// What's said and thought under a question, or to a check of ours, never gets into the chat, not for a moment (hgm-56m986).
func TestThreadUnseen(t *testing.T) {
	for _, words := range [][]string{{"Do", "ne, noted."}, {"SIL", "VER it is."}, {"SIL", "ENT"}} {
		r := newNewsRig(t)
		from := r.seq()
		if st, resp := r.c.send(messageIn{Text: "About the questions.", From: fromCheck, thread: quietThread, byAgent: true, quiet: true}); st != 200 {
			t.Fatal(st, resp)
		}
		r.taken()
		r.says(words...)
		if s := r.seen(from); s != "" {
			t.Fatalf("%q: the apps saw %q", words, s)
		}
	}
}

// With something to say the same turns are as they were.
func TestSpokenAnyTurn(t *testing.T) {
	r := newNewsRig(t)
	was := r.summary()
	r.bgEnds()
	from := r.seq()
	r.says("S", "ILVER has ", "come.\nS", "o it's done.")
	if s := r.seen(from); !strings.Contains(s, "thinking:") || !strings.Contains(s, "text:SILV") || !strings.Contains(s, "+come.\n|+So it's done.") {
		t.Fatalf("%q", s)
	}
	if now := r.summary(); !now.Unread || !now.Updated.After(was.Updated) || !strings.Contains(r.pushed(), "SILVER has come.") {
		t.Fatalf("%+v %s", now, r.pushed())
	}
}

// The user has written: they learn that it was read, and the word is seen neither alone nor after others.
func TestSilentToUser(t *testing.T) {
	r := newNewsRig(t)
	r.userAsks("ok, thanks", "me")
	from := r.seq()
	r.says("SI", "LENT")
	if s := r.seen(from); strings.Contains(s, "SI") || !strings.Contains(s, "notice:"+nothingToAdd+"|turn:") {
		t.Fatalf("%q", s)
	}
	if now := r.summary(); !now.Unread || !strings.Contains(r.pushed(), nothingToAdd) {
		t.Fatalf("%+v %s", now, r.pushed())
	}

	r.userAsks("and the roof?", "me2")
	from = r.seq()
	r.says("It's done.", "\n\nSIL", "ENT")
	if s := r.seen(from); strings.Contains(s, "SIL") || strings.Contains(s, "ENT") || strings.Contains(s, "notice") || lastOf(r.c, "text").Text != "It's done." {
		t.Fatalf("%q", s)
	}

	r.userAsks("what's тихий in English?", "me3") // an answer, not the word
	if r.says("Sil", "ent"); lastOf(r.c, "text").Text != "Silent" {
		t.Fatalf("%+v", lastOf(r.c, "text"))
	}
}

// In a task's session: gone too, and what the user has asked there gets its line.
func TestSilentInTask(t *testing.T) {
	r := newNewsRig(t)
	c := newChat(ChatMeta{ID: newUUID(), Project: "one", Of: "nobody", Started: true})
	p := &claudeProc{}
	c.proc = p
	turn := func(it *Item) *Item {
		c.mu.Lock()
		c.put(it)
		c.setStatus("thinking", "")
		c.mu.Unlock()
		c.handleLine(p, []byte(`{"type":"assistant","message":{"id":"`+newUUID()+`","content":[{"type":"text","text":"SILENT"}]}}`))
		c.handleLine(p, []byte(turnDone))
		c.mu.Lock()
		defer c.mu.Unlock()
		if strings.Contains(string(c.snapshot()), silentWord) {
			r.t.Fatal("seen")
		}
		return c.items[len(c.items)-2]
	}
	if it := turn(&Item{ID: "u-1", Kind: "user", Text: "Go on with the task.", From: fromTasks, State: "sent"}); it.Kind != "user" || lastItem(c).State != "quiet" {
		t.Fatalf("%+v", it)
	}
	if it := turn(&Item{ID: "u-2", Kind: "user", Text: "thanks", State: "sent"}); it.Text != nothingToAdd || lastItem(c).State == "quiet" {
		t.Fatalf("%+v", it)
	}
}

func TestShownText(t *testing.T) {
	for _, c := range []struct {
		in, done, streaming string
	}{
		{"SILENT", "", ""}, {" `SILENT`. ", "", ""}, {"SIL", "SIL", ""}, {"Silent", "Silent", "Silent"},
		{"All.\n\nSILENT\n", "All.", "All.\n\n"}, {"All.\n\nSI", "All.\n\nSI", "All.\n\n"}, {"It says SILENT", "It says SILENT", "It says SILENT"},
		{silentTag, "", ""}, {"<", "<", ""}, {"<lunokod-si", "<lunokod-si", ""}, {"All.\n\n" + silentTag, "All.", "All.\n\n"}, {"All. " + silentTag, "All.", "All. "},
		{silentTag + "\nThe disk is full, and the backup has failed.", "\nThe disk is full, and the backup has failed.", "\nThe disk is full, and the backup has failed."},
		{"<lunokod-silent>The disk is full, look.</lunokod-silent>", "The disk is full, look.", "The disk is full, look."},
		{"It answers `<lunokod-silent/>` then.", "It answers `<lunokod-silent/>` then.", "It answers `<lunokod-silent/>` then."},
		{"So:\n```\n<lunokod-silent/>\n```\nThat's all.", "So:\n```\n<lunokod-silent/>\n```\nThat's all.", "So:\n```\n<lunokod-silent/>\n```\nThat's all."},
		{"a < b and <b>bold</b>", "a < b and <b>bold</b>", "a < b and <b>bold</b>"}, {"SILENT reste", "SILENT reste", ""}, {"SILENT mode is on now", "SILENT mode is on now", "SILENT mode is on now"},
		{"SILENT\nis the word", "SILENT\nis the word", "SILENT\nis the word"}, {"", "", ""},
	} {
		if a, b := shownText(c.in, false), shownText(c.in, true); a != c.done || b != c.streaming {
			t.Errorf("%q: %q %q", c.in, a, b)
		}
	}
	for _, whole := range []string{"One\n**S**\n\n- S\n```\nSI\n```\nSILENT\n\nend *S", "One <b> <lunokod-silent/> and two\n<lunokod-silent>\nthree four five six\n</lunokod-silent>\n`<lunokod-silent/>` is a < b", silentTag + " and here is more to say"} {
		shown := ""
		for i := range whole { // what's shown only grows
			now := shownText(whole[:i+1], true)
			if !strings.HasPrefix(now, shown) {
				t.Fatalf("%q after %q", now, shown)
			}
			shown = now
		}
	}
}

// Saved before: as the user's chats have it.
func TestSilentSaved(t *testing.T) {
	old := func() []*Item {
		return []*Item{
			{ID: "u-1", Kind: "user", Text: "hi", State: "sent"}, {ID: "a", Kind: "text", Text: "Hello.", State: "done"}, {ID: "t1", Kind: "turn"},
			{ID: "n", Kind: "notice", Text: "Background command “x” finished"}, {ID: "b", Kind: "text", Text: "SILENT", State: "done"}, {ID: "t2", Kind: "turn", CostUSD: 1},
			{ID: "u-re-x-0", Kind: "user", From: "Done in two", Text: "**A**", State: "sent"}, {ID: "c", Kind: "text", Text: "SILENT", State: "done"}, {ID: "t3", Kind: "turn"},
			{ID: "u-2", Kind: "user", Text: "thanks", State: "sent"}, {ID: "d", Kind: "text", Text: "SILENT", State: "done"}, {ID: "t4", Kind: "turn"},
			{ID: "u-3", Kind: "user", Text: "and?", State: "sent"}, {ID: "e", Kind: "text", Text: "Done.\n\nSILENT", State: "done"}, {ID: "t5", Kind: "turn"},
		}
	}
	const want = "u-1 a t1 n t2:quiet u-re-x-0 t3:quiet u-2 d=" + nothingToAdd + " t4 u-3 e=Done. t5"
	show := func(items []*Item) string {
		var out []string
		for _, it := range items {
			s := it.ID
			if it.Kind == "turn" && it.State != "" {
				s += ":" + it.State
			}
			if it.ID == "d" || it.ID == "e" {
				s += "=" + it.Text
			}
			out = append(out, s)
		}
		return strings.Join(out, " ")
	}
	src := old()
	if got := show(shownItems(src)); got != want {
		t.Fatal(got)
	}
	if fmt.Sprint(src[4].Text, src[5].State) != "SILENT" { // a page's own aren't touched
		t.Fatal("changed in place")
	}
	c := testChat(t, "11111111-2222-4333-8444-777777777779")
	c.restore(old())
	if got := show(c.items); got != want || strings.Contains(string(c.snapshot()), silentWord) {
		t.Fatal(got)
	}
}

func TestSilentTold(t *testing.T) {
	newNewsRig(t)
	const mark = "is never answered with that tag"
	for _, project := range []string{"one", ""} {
		for _, engine := range []string{"", engineCodex, engineOpenCode, engineAntigravity} {
			c := newChat(ChatMeta{Project: project, Engine: engine, Started: true})
			for _, rev := range []int{silentRev - 1, managerRev - 1, planningRev - 1} {
				c.meta.PromptRev = rev
				if note := c.promptNote(); !c.needsNote() || strings.Count(note, mark) != 1 {
					t.Errorf("%q %q, rev %d: %s", project, engine, rev, note)
				}
			}
			if c.meta.PromptRev = promptRev; c.needsNote() || strings.Count(c.ownPrompt(), mark) != 1 {
				t.Errorf("%q %q: told again, or not at the start", project, engine)
			}
		}
	}
}

// Words that say something stay, whatever stands beside them; what's nothing to somebody who hasn't asked goes with the mark.
func TestSilentBesideWords(t *testing.T) {
	const real = "The upload has failed: the disk is full."
	for _, words := range []string{real + "\n\n" + silentTag, silentTag + "\n\n" + real, real + "\n\nSILENT", "SILENT\n" + real, "<lunokod-silent>" + real + "</lunokod-silent>"} {
		r := newNewsRig(t)
		r.bgEnds()
		r.says(words)
		if got := strings.TrimSpace(lastOf(r.c, "text").Text); got != real {
			t.Errorf("%q left %q", words, got)
		}
	}
	for s, want := range map[string][2]bool{ // nobody waits, the user waits
		"SILENT reste": {true, false}, silentTag: {true, true}, silentTag + " reste": {true, false}, "Silent": {true, false}, "All as agreed.\n\n" + silentTag: {true, false},
		"SILENT mode is on now": {false, false}, silentTag + "\nShall I?": {false, false}, "Noted.": {false, false}, "Answer: SILENT": {true, false}, "SILENT 3": {false, false},
	} {
		if got := [2]bool{mute(s, false, false), mute(s, true, true)}; got != want {
			t.Errorf("%q: %v", s, got)
		}
	}
	r := newNewsRig(t)
	r.userAsks("is it done?", "me")
	from := r.seq()
	if r.says("Yes, done.\n\n<lunokod-", "silent/>"); lastOf(r.c, "text").Text != "Yes, done." || strings.Contains(r.seen(from), "lunokod-") {
		t.Fatalf("%q", r.seen(from))
	}
}

// "SILENT reste", as it was saved on Dec 30 in a chat on GPT-6.2 Sol.
func TestSilentSavedSlip(t *testing.T) {
	c := testChat(t, "11111111-2222-4333-8444-777777777778")
	c.restore([]*Item{
		{ID: "u-1", Kind: "user", Text: "hi", State: "sent"}, {ID: "a", Kind: "text", Text: "Added.", State: "done"}, {ID: "t1", Kind: "turn"},
		{ID: "u-tn-x", Kind: "user", From: "A task has started", Text: "**A**", State: "sent"}, {ID: "b", Kind: "text", Text: "SILENT reste", State: "done"}, {ID: "t2", Kind: "turn"},
	})
	if s := string(c.snapshot()); strings.Contains(s, "reste") || !strings.Contains(s, "Added.") || lastItem(c).State != "quiet" {
		t.Fatal(s)
	}
}

func TestTagTold(t *testing.T) {
	newNewsRig(t)
	for _, project := range []string{"one", ""} {
		c := newChat(ChatMeta{Project: project, Started: true, PromptRev: tagRev - 1})
		if note := c.promptNote(); !c.needsNote() || strings.Count(note, "instead of the single word SILENT") != 1 {
			t.Errorf("%q: %s", project, note)
		}
		if c.meta.PromptRev = managerRev - 1; strings.Contains(c.promptNote(), "instead of the single word") {
			t.Errorf("%q: told of a word it never knew", project)
		}
		if p := c.ownPrompt(); strings.Contains(p, silentWord) || !strings.Contains(p, silentTag) {
			t.Errorf("%q: %s", project, p)
		}
	}
}

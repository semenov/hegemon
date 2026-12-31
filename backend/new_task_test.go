package main

import (
	"strings"
	"testing"
)

// A task written on the screen of all tasks: the agent hears that it's one, its open question stays, the chat stays unread; the next words in the chat are as ever.
func TestNewTaskFromOutside(t *testing.T) {
	r := newNewsRig(t)
	r.hold()
	r.userAsks("paint it", "me")
	r.says(colour)
	r.wantOpen("Which colour? Blue/Red")

	in := messageIn{Text: "Mend the fence", Task: true}
	in.asksForTask()
	note, _ := r.noteFor(in)
	if !strings.Contains(note, "as a new task for this project") || strings.Contains(note, "had this question") {
		t.Fatal(note)
	}
	r.wantOpen("Which colour? Blue/Red")

	command := messageIn{Text: "/compact", Task: true}
	if command.asksForTask(); command.note != "" {
		t.Fatal(command.note)
	}

	unread := func() bool { r.c.mu.Lock(); defer r.c.mu.Unlock(); return r.c.meta.AnsweredAt > r.c.meta.ReadAt }
	if !unread() {
		t.Fatal("the answer is unread to begin with")
	}
	if st, resp := r.c.send(messageIn{Text: "Mend the fence", Task: true, ClientID: "fence"}); st != 200 {
		t.Fatal(st, resp)
	}
	if !unread() {
		t.Fatal("the chat is read, though nobody has opened it")
	}
	r.wantOpen("Which colour? Blue/Red")
	r.c.mu.Lock()
	it := r.c.find("u-fence")
	r.c.mu.Unlock()
	if it == nil || it.Text != "Mend the fence" {
		t.Fatalf("not among the chat's messages: %+v", it)
	}
}

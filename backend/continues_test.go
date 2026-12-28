package main

import "testing"

// What a task continues is told by name: before that one is done, after, once it's renamed or deleted, and never the one that only
// stands before it on the list.
func TestContinues(t *testing.T) {
	r := newAutoRig(t)
	is := func(id, of string, gone bool) {
		t.Helper()
		r.c.mu.Lock()
		defer r.c.mu.Unlock()
		for _, x := range append(r.c.todoList(), r.c.doneList()...) {
			if x.ID != id {
				continue
			}
			switch n := x.Continues; {
			case n == nil && of == "":
			case n == nil || n.ID != of || n.Gone != gone || n.Name == "" || n.Key == "":
				t.Fatalf("%s continues %+v, not %q", id, n, of)
			}
			return
		}
		t.Fatal("no", id)
	}
	r.held("A", "B", "B2", "C", "D")
	r.call("PATCH", "todos", map[string]any{"id": "B2", "follows": true})
	is("B2", "B", false)
	is("C", "", false)
	r.call("POST", "auto", map[string]any{"on": true})
	r.want("A|A,B,B2,C,D|true")
	r.moves("C", "after B") // between them
	is("B2", "B", false)
	r.report("done", "a")
	r.want("B|B,C,B2,D|true")
	is("B2", "B", false)
	r.report("done", "b")
	r.want("C|C,B2,D|true")
	is("B2", "B", false) // done, and another before it on the list
	r.c.mu.Lock()
	r.c.anyTask("B").Title = "Another name"
	n := *r.c.withContinued(*r.c.anyTask("B2")).Continues
	r.c.mu.Unlock()
	if n.Name != "Another name" {
		t.Fatalf("%+v", n)
	}
	r.report("done", "c")
	r.want("B2|B2,D|true")
	is("B2", "B", false)
	r.report("done", "b2")
	r.want("D|D|true")
	is("B2", "B", false)

	// From before it was kept: the only one it can be, or none.
	r.c.mu.Lock()
	b, b2 := r.c.anyTask("B"), r.c.anyTask("B2")
	b2.Continues, b2.Created, b.Created = nil, 100, 50
	r.c.mu.Unlock()
	is("B2", "B", false)
	r.c.mu.Lock()
	c := r.c.anyTask("C")
	room := c.Room
	c.Room, c.Created = b.Room, 60
	r.c.mu.Unlock()
	is("B2", "", false)
	r.c.mu.Lock()
	r.c.anyTask("C").Room = room
	r.c.anyTask("B2").Continues = continued(r.c.anyTask("B"))
	r.c.mu.Unlock()

	r.call("DELETE", "todos?todo=B", nil)
	is("B2", "B", true)
}

// Switched off after that one is done, it has a session of its own.
func TestContinuesOff(t *testing.T) {
	r := newAutoRig(t)
	r.held("A", "B", "C")
	r.call("PATCH", "todos", map[string]any{"id": "C", "follows": true})
	r.call("PATCH", "todos", map[string]any{"id": "C", "auto": false})
	r.call("POST", "auto", map[string]any{"on": true})
	r.want("A|A,B,C|true")
	r.report("done", "a")
	r.want("B|B,C|true")
	room := r.session()
	r.report("done", "b")
	r.want("|C|true")
	if x := r.todo("C"); !x.Ready || x.Continues == nil || x.Continues.ID != "B" {
		t.Fatalf("%+v", x)
	}
	r.call("PATCH", "todos", map[string]any{"id": "C", "follows": false})
	r.call("POST", "starttodo", map[string]any{"id": "C"})
	r.want("C|C|true")
	if r.session() == room || r.todo("C").Continues != nil {
		t.Fatal("still in that session")
	}
}

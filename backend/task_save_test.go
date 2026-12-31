package main

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"sync"
	"testing"
	"time"
)

func written() int {
	taskStore.Lock()
	defer taskStore.Unlock()
	return taskStore.written
}

func manyTasks(t *testing.T, open, done int) *Chat {
	emptyState(t)
	c := testChat(t, newUUID())
	c.mu.Lock()
	defer c.mu.Unlock()
	for i := range open + done {
		td := Todo{ID: fmt.Sprint("t", i), Text: "x", Files: []FileRef{}, Runs: []TaskRun{{Started: 1, Repos: []RepoMark{{Path: "."}}}}}
		td.event(evAdded, "")
		if i < open {
			c.todos = append(c.todos, td)
		} else {
			c.doneTodos = append(c.doneTodos, td)
		}
	}
	c.saveTasks()
	return c
}

func taskOnDisk(t *testing.T, key string) (s storedTask) {
	t.Helper()
	data, err := os.ReadFile(taskFile(key))
	if err != nil || json.Unmarshal(data, &s) != nil {
		t.Fatal(err, string(data))
	}
	return s
}

// Of three hundred tasks only the one that changed is written, however deep in it the change is.
func TestOneTaskWritten(t *testing.T) {
	c := manyTasks(t, 20, 280)
	c.mu.Lock()
	defer c.mu.Unlock()
	for name, x := range map[string]struct {
		change func()
		writes int
	}{
		"nothing":           {func() {}, 0},
		"a step":            {func() { c.todos[3].event(evStep, "a step") }, 1},
		"a commit in a run": {func() { c.todos[4].Runs[0].Repos[0].Head = "abc" }, 1},
		"a finished one":    {func() { c.doneTodos[200].Events[0].Who = "b" }, 1},
		"none for an empty": {func() { c.todos[5].Files = nil }, 0},
	} {
		was := written()
		x.change()
		c.saveTasks()
		if n := written() - was; n != x.writes {
			t.Errorf("%s: %d writes", name, n)
		}
	}
	if s := taskOnDisk(t, c.todos[3].Key); len(s.Events) != 2 {
		t.Errorf("%+v", s)
	}
	was := written() // the first is done: the others keep their places
	d := c.todos[0]
	c.todos, c.doneTodos = c.todos[1:], append([]Todo{d}, c.doneTodos...)
	c.saveTasks()
	if n := written() - was; n != 1 {
		t.Errorf("done: %d writes", n)
	}
	c.todos[0], c.todos[5] = c.todos[5], c.todos[0]
	c.saveTasks()
	fromDisk()
	open, done := projectTasks(c.folderKey())
	if len(open) != 19 || len(done) != 281 {
		t.Fatal(len(open), len(done))
	}
	for i := range open {
		if open[i].ID != c.todos[i].ID {
			t.Fatalf("place %d: %s, not %s", i, open[i].ID, c.todos[i].ID)
		}
	}
}

// Two changes of a task whose writes come to the disk the other way round: the later stays. And the one overtaken comes back
// only once the later is on the disk.
func TestTaskWritesInOrder(t *testing.T) {
	c := manyTasks(t, 2, 0)
	key := c.todos[0].Key
	change := func(text string) taskWrite {
		taskStore.Lock()
		defer taskStore.Unlock()
		td := taskStore.byID["t0"].own()
		td.Result = text
		w, changed := storeTask(&td, "p", stNew, 0, 1)
		if !changed {
			t.Fatal("not changed")
		}
		return w
	}
	first, second := change("first"), change("second")
	second.do()
	first.do()
	if s := taskOnDisk(t, key); s.Result != "second" {
		t.Fatal(s.Result)
	}
	third := change("third")
	dropTask("t0")
	third.do()
	if _, err := os.Stat(taskFile(key)); !os.IsNotExist(err) {
		t.Fatal("a deleted task is back: ", err)
	}
	for range 50 {
		var all sync.WaitGroup
		var last string
		var order sync.Mutex
		for i := range 4 {
			all.Go(func() {
				order.Lock()
				td := Todo{ID: "r", Key: "hgm-rrrrrr", Text: "x", Result: fmt.Sprint(time.Now().UnixNano(), i)}
				taskStore.Lock()
				w, _ := storeTask(&td, "p", stNew, 0, 1)
				taskStore.Unlock()
				last = td.Result
				order.Unlock()
				w.do()
			})
		}
		all.Wait()
		if s := taskOnDisk(t, "hgm-rrrrrr"); s.Result != last {
			t.Fatal(s.Result, last)
		}
	}
}

// While the disk writes, the store is free for the other projects, and the save isn't back before it's written.
func TestStoreFreeWhileWriting(t *testing.T) {
	c := manyTasks(t, 2, 0)
	key := c.todos[0].Key
	taskStore.Lock()
	turn := taskStore.turns[taskFile(key)]
	taskStore.Unlock()
	turn.Lock() // the disk is slow
	was := written()
	back := make(chan bool)
	go func() {
		c.mu.Lock()
		defer c.mu.Unlock()
		c.todos[0].event(evStep, "a step")
		c.saveTasks()
		if s := taskOnDisk(t, key); len(s.Events) != 2 {
			t.Error("back before it's on the disk")
		}
		close(back)
	}()
	for written() == was { // takes the store's lock each time
		time.Sleep(time.Millisecond)
	}
	if got, _ := storedByID("t0"); len(got.Events) != 2 {
		t.Error("the store has the old one")
	}
	select {
	case <-back:
		t.Error("back at once")
	case <-time.After(30 * time.Millisecond):
	}
	turn.Unlock()
	<-back
}

// A copy equals what it's of, and has nothing in common with it.
func TestOwnTask(t *testing.T) {
	a := Todo{ID: "a", Files: []FileRef{}, Continues: &Continued{}, Runs: []TaskRun{{With: []string{"x"}, Repos: []RepoMark{{Branches: map[string]string{"m": "1"}}}}}}
	b := a.own()
	if !reflect.DeepEqual(a, b) {
		t.Fatalf("%+v\n%+v", a, b)
	}
	b.Runs[0].With[0], b.Runs[0].Repos[0].Branches["m"] = "y", "2"
	if a.Runs[0].With[0] != "x" || a.Runs[0].Repos[0].Branches["m"] != "1" || a.Continues == b.Continues {
		t.Fatalf("%+v", a)
	}
}

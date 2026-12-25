package main

import (
	"encoding/base64"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestAnswerPictures(t *testing.T) {
	text := "Here:\n\n![icon](ios/icon.png)\n\n![a](<~/My Shots/a b.png> \"t\") and ![](https://x.com/y.png) ![x](/tmp/z.jpg)\n`![no](code)`?"
	got := answerPictures(text)
	want := []string{"ios/icon.png", "~/My Shots/a b.png", "/tmp/z.jpg", "code"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
	if p := resolvePicture("a%20b.png", "/p"); p != "/p/a b.png" {
		t.Fatal(p)
	}
}

func TestLinkedFile(t *testing.T) {
	got := answerLinks("See [a.go:12](backend/a.go#L12) and [b](<x y.txt>) ![p](q.png)")
	if !reflect.DeepEqual(got, []string{"backend/a.go#L12", "x y.txt", "q.png"}) {
		t.Fatalf("%q", got)
	}
	if p := linkedFile("backend/a.go#L12", "/p"); p != "/p/backend/a.go" {
		t.Fatal(p)
	}
	if p := linkedFile("a.go:12-20", "/p"); p != "/p/a.go" {
		t.Fatal(p)
	}
}

// A file linked in a task's report: only what it links, from the project's folder, or the task's own copy.
func TestReportFile(t *testing.T) {
	main := gitRig(t)
	w := workIn(t, main, 1, "hgm-aaaaaa")
	write(t, filepath.Join(w.Dir, "draft.md"), "draft")
	write(t, filepath.Join(w.Dir, "a.txt"), "two")
	at := func(src, branch, want string) {
		t.Helper()
		if got := reportFile(src, main, branch); got != want {
			t.Fatalf("%s for %s: %s, want %s", src, branch, got, want)
		}
	}
	inMain, inCopy := filepath.Join(main, "a.txt"), filepath.Join(w.Dir, "a.txt")
	at("a.txt", "hgm-aaaaaa", inMain)
	at("a.txt#L1", "hgm-aaaaaa", inMain)
	at(inCopy, "hgm-aaaaaa", inCopy) // still the task's
	at(inCopy, "hgm-bbbbbb", inMain) // another has the copy
	at("draft.md", "hgm-aaaaaa", filepath.Join(w.Dir, "draft.md"))
	at("draft.md", "hgm-bbbbbb", filepath.Join(main, "draft.md")) // nobody's: not there
	at("/tmp/x.pdf", "hgm-aaaaaa", "/tmp/x.pdf")

	now := time.Now().UnixMilli()
	taskStore.Lock()
	loadTasks()
	writeTask(&storedTask{Todo: Todo{ID: "A", Key: "hgm-aaaaaa", Text: "[t](a.txt)", Result: "See [it](gone.md)."}, Project: "one", Status: stDone}, now)
	writeTask(&storedTask{Todo: Todo{ID: "B", Key: "hgm-bbbbbb", Skipped: "Is [this](<my gone.md>) right?"}, Project: "idea/s", Status: stNeedsYou}, now)
	writeTask(&storedTask{Todo: Todo{ID: "D", Key: "hgm-dddddd", By: "chat", Text: "As in [the plan](plan.md)"}, Project: "one", Status: stNew}, now)
	taskStore.Unlock()
	ask := func(id, src, want string) {
		t.Helper()
		status, body := callAPI(rpcRequest{Method: "GET", Path: "/api/tasks/" + id + "/file?src=" + url.QueryEscape(src)})
		if e, _ := body.(map[string]string); status != 404 || !strings.HasPrefix(e["error"], want) {
			t.Fatalf("%s %s: %d %v", id, src, status, body)
		}
	}
	ask("A", "a.txt", "This file isn't linked")                               // in the user's own text, shown as typed
	ask("D", "plan.md", "There's no file at "+filepath.Join(main, "plan.md")) // Claude's text is Markdown
	ask("D", "a.txt", "This file isn't linked")
	ask("A", "gone.md", "There's no file at "+filepath.Join(main, "gone.md"))
	ask("B", "my%20gone.md", "There's no file at "+filepath.Join(conf().SketchesDir, "s", "my gone.md"))
	ask("C", "a.txt", "No such task")
}

// A picture in a task: only one it shows, kept when the file goes, a new one at the same path in the next text.
func TestTaskPicture(t *testing.T) {
	main := gitRig(t)
	png := func(s string) string { return "\x89PNG\r\n\x1a\n" + s }
	pic := filepath.Join(main, "shots", "a b.png")
	os.MkdirAll(filepath.Dir(pic), 0o755)
	write(t, pic, png("one"))
	put := func(td Todo, status string) {
		taskStore.Lock()
		loadTasks()
		writeTask(&storedTask{Todo: td, Project: "one", Status: status}, time.Now().UnixMilli())
		taskStore.Unlock()
	}
	get := func(id, src string) (int, string) {
		t.Helper()
		status, body := callAPI(rpcRequest{Method: "GET", Path: "/api/tasks/" + id + "/picture?src=" + url.QueryEscape(src)})
		b := body.(map[string]string)
		if status != 200 {
			return status, b["error"]
		}
		data, _ := base64.StdEncoding.DecodeString(b["data"])
		return status, string(data)
	}
	want := func(id, src string, status int, text string) {
		t.Helper()
		if s, got := get(id, src); s != status || got != text {
			t.Fatalf("%s %s: %d %q", id, src, s, got)
		}
	}
	kept := func(id, text, src string) {
		t.Helper()
		for range 200 {
			if isFile(taskPicturePath(id, text, src)) {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal("not kept: " + src)
	}
	const asks, says = "![One](<shots/a b.png>)\n\nThis one?", "Done: ![One](<shots/a b.png>)"
	put(Todo{ID: "PA", Key: "hgm-paaaaa", Skipped: asks}, stNeedsYou)
	kept("PA", asks, "shots/a b.png")
	os.Remove(pic)
	want("PA", "shots/a%20b.png", 200, png("one"))
	want("PA", "a.txt", 404, "This picture isn't in the task")
	want("PZ", "a.txt", 404, "No such task")

	write(t, pic, png("two"))
	put(Todo{ID: "PA", Key: "hgm-paaaaa", Result: says}, stDone)
	kept("PA", says, "shots/a b.png")
	want("PA", "shots/a b.png", 200, png("two"))

	put(Todo{ID: "PB", Key: "hgm-pbbbbb", Text: "![x](shots/x.png)"}, stNew) // the user's own, shown as typed
	want("PB", "shots/x.png", 404, "This picture isn't in the task")
	put(Todo{ID: "PC", Key: "hgm-pccccc", By: "chat", Text: "![x](shots/x.png)"}, stNew)
	want("PC", "shots/x.png", 404, "There's no picture at "+filepath.Join(main, "shots", "x.png"))

	dropTask("PA")
	if isFile(taskPicturePath("PA", says, "shots/a b.png")) {
		t.Fatal("its pictures stayed after Delete")
	}
}

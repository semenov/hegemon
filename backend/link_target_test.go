package main

import (
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// The cases every app's tests read too (protocol/README.md).
func TestLinkTargets(t *testing.T) {
	raw, err := os.ReadFile(examplesDir + "links.json")
	if err != nil {
		t.Fatal(err)
	}
	var all struct {
		Cases []struct {
			Written string
			Src     *string
		}
	}
	if err := json.Unmarshal(raw, &all); err != nil || len(all.Cases) < 30 {
		t.Fatal(err, len(all.Cases))
	}
	for _, c := range all.Cases {
		text := "See [it](" + c.Written + ") and (that), [b](b.md).\n![it](" + c.Written + ")\n"
		links, pictures := []string{"b.md"}, []string(nil)
		name := "See [it](" + c.Written + ") and (that), b.\n"
		if c.Src != nil {
			links, pictures = []string{*c.Src, "b.md", *c.Src}, []string{*c.Src}
			name = "See it and (that), b.\nit\n"
			if len(*c.Src) > 8 && (*c.Src)[:8] == "https://" {
				pictures = nil
			}
		} else {
			name += "![it](" + c.Written + ")\n"
		}
		if got := answerLinks(text); !slices.Equal(got, links) {
			t.Errorf("%q: links %q", c.Written, got)
		}
		if got := answerPictures(text); !slices.Equal(got, pictures) {
			t.Errorf("%q: pictures %q", c.Written, got)
		}
		if got := linkNames(text); got != name {
			t.Errorf("%q: names %q", c.Written, got)
		}
	}
	if !sameLink("/a b/100% done.png", "/a%20b/100%25%20done.png") || sameLink("/a b", "/a") {
		t.Error("sameLink")
	}
}

// A report written before this, its path with a bare space: what the phone asks for now is found, picture and file.
func TestSpaceInPath(t *testing.T) {
	main := gitRig(t)
	pic := filepath.Join(main, "Application Support", "экран (1).png")
	os.MkdirAll(filepath.Dir(pic), 0o755)
	write(t, pic, "\x89PNG\r\n\x1a\none")
	taskStore.Lock()
	loadTasks()
	writeTask(&storedTask{Todo: Todo{ID: "SP", Key: "hgm-spaaaa", Result: "Done.\n\n![Экран](" + pic + ")\n\nAnd [it](" + pic + ")"}, Project: "one", Status: stDone}, time.Now().UnixMilli())
	taskStore.Unlock()
	keeping.Wait()
	for _, src := range []string{pic, (&url.URL{Path: pic}).EscapedPath()} {
		if status, body := callAPI(rpcRequest{Method: "GET", Path: "/api/tasks/SP/picture?src=" + url.QueryEscape(src)}); status != 200 {
			t.Errorf("%s: %d %v", src, status, body)
		}
		if status, body := sendTaskFile("SP", src); status != 200 {
			t.Errorf("%s: %d %v", src, status, body)
		}
	}
}

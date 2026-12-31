package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// tools/test.sh runs nothing when just this state has passed already. Of ios/, android/ and docs/ it looks only at the files it names:
// all that a test reads there has to be among them, or a change of it would go untested.
func TestPassedKey(t *testing.T) {
	script := read("../tools/test.sh")
	if !strings.Contains(script, "state()") {
		t.Fatal("tools/test.sh has changed: this test looks at nothing")
	}
	files, _ := filepath.Glob("*_test.go")
	seen := 0
	for _, f := range files {
		for _, m := range regexp.MustCompile(`"\.\./((?:ios|android|docs)/[^"]+)"`).FindAllStringSubmatch(read(f), -1) {
			if seen++; !strings.Contains(script, m[1]) {
				t.Errorf("%s reads %s, which state() in tools/test.sh doesn't look at", f, m[1])
			}
		}
	}
	if _, err := os.Stat("../ios"); err == nil && seen < 4 {
		t.Error("the files the tests read weren't found: only", seen)
	}
}

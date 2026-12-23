package main

import "testing"

func TestDedupPath(t *testing.T) {
	got := dedupPath("/Users/x/.claude/rm-guard/b03:/opt/homebrew/bin::/usr/bin:/opt/homebrew/bin")
	if want := "/opt/homebrew/bin:/usr/bin"; got != want {
		t.Fatalf("%q, want %q", got, want)
	}
}

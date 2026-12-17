package main

import (
	"reflect"
	"testing"
)

func TestSplitReplies(t *testing.T) {
	body, r := splitReplies("Restart the server?\n\n```replies\nYes, restart\n- No\n```\n")
	if body != "Restart the server?" || !reflect.DeepEqual(r, []string{"Yes, restart", "No"}) {
		t.Fatalf("got %q %q", body, r)
	}
	body, r = splitReplies("Go on?\n```replies\nYes")
	if body != "Go on?" || !reflect.DeepEqual(r, []string{"Yes"}) {
		t.Fatalf("streaming: got %q %q", body, r)
	}
	if body, r = splitReplies("```replies\nA\n```\nmore text"); r != nil || body == "" {
		t.Fatalf("text after the block: got %q %q", body, r)
	}
	if _, r = splitReplies("plain answer"); r != nil {
		t.Fatal("no block")
	}
}

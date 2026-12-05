package main

import (
	"reflect"
	"testing"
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

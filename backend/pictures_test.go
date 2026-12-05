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

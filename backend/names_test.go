package main

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestCleanName(t *testing.T) {
	for in, want := range map[string]string{
		"sourdough-bread":                              "sourdough-bread",
		"  Photo Renamer\nbecause...":                  "photo-renamer",
		"`ai-forkable-software`":                       "ai-forkable-software",
		"Ремонт":                                       "",
		"a-very-long-name-that-goes-on-and-on-forever": "a-very-long-name-that-goes-on-and-on",
	} {
		if got := cleanName(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}

// What's asked for a name gets the start of the message and no more; any trouble gives a made-up name.
func TestProjectName(t *testing.T) {
	was := askForName
	defer func() { askForName = was }()
	var asked []string
	answer, fails := "City Bike", error(nil)
	askForName = func(text string) (string, error) {
		asked = append(asked, text)
		return answer, fails
	}
	if got := projectName("  Какой велосипед? " + strings.Repeat("ы", 5000)); got != "city-bike" {
		t.Errorf("%q", got)
	}
	if n := len([]rune(asked[0])); n != maxNameText || !strings.HasPrefix(asked[0], "Какой велосипед?") {
		t.Errorf("%d characters sent: %q", n, asked[0])
	}
	madeUp := func(what, got string) {
		t.Helper()
		a, b, _ := strings.Cut(got, "-")
		if !slices.Contains(nameAdjectives, a) || !slices.Contains(nameAnimals, b) {
			t.Errorf("%s: %q", what, got)
		}
	}
	madeUp("no text", projectName(" \n"))
	if len(asked) != 1 {
		t.Error("asked about nothing")
	}
	fails = errors.New("too many")
	madeUp("an error", projectName("x"))
	answer, fails = "../..", nil
	madeUp("no name in the answer", projectName("x"))
	askForName = relayName
	start := time.Now()
	madeUp("no connection", projectName("x"))
	if time.Since(start) > time.Second {
		t.Error("waited with no connection")
	}
}

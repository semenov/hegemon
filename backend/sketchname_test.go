package main

import (
	"os"
	"testing"
)

func TestCleanSketchName(t *testing.T) {
	for in, want := range map[string]string{
		"sourdough-bread":                              "sourdough-bread",
		"  Photo Renamer\nbecause...":                  "photo-renamer",
		"`ai-forkable-software`":                       "ai-forkable-software",
		"Ремонт":                                       "",
		"a-very-long-name-that-goes-on-and-on-forever": "a-very-long-name-that-goes-on-and-on",
	} {
		if got := cleanSketchName(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
	if !isMadeUpName("gallant-emu") || !isMadeUpName("purple-unicorn-51") || isMadeUpName("photo-renamer") || isMadeUpName("sourdough-bread") {
		t.Error("isMadeUpName")
	}
}

// TOWER_NAME_LIVE=1 go test -run TestSketchNameLive -v asks DeepSeek for a few names.
func TestSketchNameLive(t *testing.T) {
	if os.Getenv("TOWER_NAME_LIVE") == "" {
		t.Skip("TOWER_NAME_LIVE=1")
	}
	for _, m := range []string{
		"Хочу научиться печь хлеб на закваске, с чего начать?",
		"Посмотри, почему вайфай на маке отваливается после сна",
		"Есть идея: сервис, где соседи делятся инструментами. Прикинь, что уже существует",
		"Что грузит процессор на маке?",
	} {
		t.Logf("%s ← %s", sketchName(m, ""), clip(m, 50))
	}
}

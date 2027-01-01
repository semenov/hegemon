package main

import (
	"os"
	"path/filepath"
	"testing"
)

// The microphone is there with steno or with Whisper, and not with a key left from a steno that's gone.
func TestCanDictate(t *testing.T) {
	emptyState(t)
	home := homeDir
	t.Cleanup(func() { homeDir = home })
	homeDir = t.TempDir()
	t.Setenv("HOME", homeDir)
	t.Setenv("LUNOKOD_STENO_URL", "")
	t.Setenv("LUNOKOD_CONFIG", filepath.Join(homeDir, ".config", "lunokod", "config.json"))
	t.Setenv("PATH", filepath.Join(homeDir, "bin"))
	putAt := func(p string) string {
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte("x"), 0o755); err != nil {
			t.Fatal(err)
		}
		return p
	}
	put := func(path ...string) string { return putAt(filepath.Join(append([]string{homeDir}, path...)...)) }
	is := func(want bool, when string) {
		t.Helper()
		if canDictate() != want {
			t.Fatalf("%s: %v", when, !want)
		}
	}
	is(false, "nothing")
	put(".config", "lunokod", "steno.key")
	is(false, "a key without steno")
	steno := put(".local", "bin", "steno")
	is(true, "steno")
	os.Remove(steno)
	putAt(filepath.Join(stateDir, "models", "ggml-large-v3-turbo-q5_0.bin"))
	is(false, "a model without whisper-server")
	put("bin", "whisper-server")
	is(true, "Whisper")
}

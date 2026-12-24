package main

import (
	"os"
	"path/filepath"
	"testing"
)

// The microphone is there with steno or with Whisper, and not with a key left from a steno that's gone.
func TestCanDictate(t *testing.T) {
	home, state := homeDir, stateDir
	t.Cleanup(func() { homeDir, stateDir = home, state })
	homeDir = t.TempDir()
	stateDir = filepath.Join(homeDir, "state")
	t.Setenv("HOME", homeDir)
	t.Setenv("TOWER_STENO_URL", "")
	t.Setenv("TOWER_CONFIG", filepath.Join(homeDir, ".config", "hegemon", "config.json"))
	t.Setenv("PATH", filepath.Join(homeDir, "bin"))
	put := func(path ...string) string {
		p := filepath.Join(append([]string{homeDir}, path...)...)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte("x"), 0o755); err != nil {
			t.Fatal(err)
		}
		return p
	}
	is := func(want bool, when string) {
		t.Helper()
		if canDictate() != want {
			t.Fatalf("%s: %v", when, !want)
		}
	}
	is(false, "nothing")
	put(".config", "hegemon", "steno.key")
	is(false, "a key without steno")
	steno := put(".local", "bin", "steno")
	is(true, "steno")
	os.Remove(steno)
	put("state", "models", "ggml-large-v3-turbo-q5_0.bin")
	is(false, "a model without whisper-server")
	put("bin", "whisper-server")
	is(true, "Whisper")
}

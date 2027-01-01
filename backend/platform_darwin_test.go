package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sandboxProgram = "sandbox-exec"

func TestParseJob(t *testing.T) {
	p, plist := parseJob("gui/501/x = {\n\tpath = /a b/x.plist\n\tstate = running\n\tpid = 42\n\tcoalition = {\n\t\tpid = 7\n\t}\n}\n")
	if p != 42 || plist != "/a b/x.plist" {
		t.Fatal(p, plist)
	}
}

func TestSleepDisabled(t *testing.T) {
	for text, want := range map[string]bool{
		"System-wide power settings:\n SleepDisabled\t\t1\nCurrently in use:\n sleep 1\n": true,
		"System-wide power settings:\n SleepDisabled\t\t0\n":                              false,
		"Currently in use:\n sleep 1 (sleep prevented by caffeinate)\n":                   false,
	} {
		if sleepDisabled(text) != want {
			t.Fatal(text)
		}
	}
}

// Both ways to the Trash: macOS 15's program, and the script for those before it.
func TestMoveToTrash(t *testing.T) {
	ours := trashTool
	defer func() { trashTool = ours }()
	for name, tool := range map[string]string{"program": ours, "script": "/nowhere/trash"} {
		t.Run(name, func(t *testing.T) {
			if trashTool = tool; name == "program" {
				if _, err := os.Stat(tool); err != nil {
					t.Skip("macOS before 15")
				}
			}
			top := t.TempDir()
			for _, n := range []string{`lunokod-test "Про ект" é'\ $(x)`, "-lunokod-test"} {
				dir := filepath.Join(top, n)
				os.MkdirAll(filepath.Join(dir, "in"), 0o755)
				os.WriteFile(filepath.Join(dir, "in", "a"), []byte("whole"), 0o644)
				to, err := moveToTrash(dir)
				if err != nil || !strings.Contains(to, "/.Trash/") {
					t.Fatalf("%q %v", to, err)
				}
				if there(dir) {
					t.Error("it's still there")
				}
				back := filepath.Join(top, "back")
				if err := takeFromTrash(to, back); err != nil {
					t.Fatal(err)
				}
				if b, _ := os.ReadFile(filepath.Join(back, "in", "a")); string(b) != "whole" {
					t.Errorf("%q came back", b)
				}
				os.RemoveAll(back)
			}
			// What can't go stays, whole.
			held := filepath.Join(top, "held")
			dir := filepath.Join(held, "p")
			os.MkdirAll(dir, 0o755)
			os.WriteFile(filepath.Join(dir, "a"), []byte("whole"), 0o644)
			os.Chmod(held, 0o555)
			defer os.Chmod(held, 0o755)
			if to, err := moveToTrash(dir); err == nil || !strings.Contains(err.Error(), "Code=") {
				t.Errorf("%q %v", to, err)
			}
			if b, _ := os.ReadFile(filepath.Join(dir, "a")); string(b) != "whole" {
				t.Error("a folder that couldn't go isn't whole")
			}
			if _, err := moveToTrash(filepath.Join(top, "none")); err == nil {
				t.Error("nothing there, and no error")
			}
		})
	}
}

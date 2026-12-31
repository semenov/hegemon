package main

import "testing"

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

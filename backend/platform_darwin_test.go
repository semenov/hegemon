package main

import "testing"

const sandboxProgram = "sandbox-exec"

func TestParseJob(t *testing.T) {
	p, plist := parseJob("gui/501/x = {\n\tpath = /a b/x.plist\n\tstate = running\n\tpid = 42\n\tcoalition = {\n\t\tpid = 7\n\t}\n}\n")
	if p != 42 || plist != "/a b/x.plist" {
		t.Fatal(p, plist)
	}
}

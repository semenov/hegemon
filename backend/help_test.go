package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// commandsOf are the names main itself knows, so that a new command can't be forgotten here.
func commandsOf(t *testing.T) []string {
	src, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatal(err)
	}
	body := string(src)
	body = body[strings.Index(body, "switch cmd {"):strings.Index(body, "fmt.Println(helpText)")]
	var all []string
	for _, m := range regexp.MustCompile(`(?m)^\tcase (".*?"):`).FindAllStringSubmatch(body, -1) {
		for _, name := range strings.Split(m[1], ", ") {
			all = append(all, strings.Trim(name, `"`))
		}
	}
	if len(all) < 35 {
		t.Fatalf("only %d commands found: %v", len(all), all)
	}
	return all
}

func TestHelpOfEvery(t *testing.T) {
	for _, cmd := range commandsOf(t) {
		for _, args := range [][]string{{cmd, "--help"}, {cmd, "-h"}, {cmd, "-help"}, {cmd, "help"}, {"help", cmd}, {cmd, "word", "--help"}, {cmd, "--help", "word"}} {
			text, asked := helpFor(args)
			if !asked || !strings.Contains(text, "lunokod "+strings.TrimPrefix(cmd, "--")) && !strings.Contains(text, "lunokod "+cmd) {
				t.Errorf("%q: %v %q", args, asked, text)
			}
			if text == helpText {
				t.Errorf("%q has no help of its own: a line in helpText or helpMore", args)
			}
		}
	}
}

func TestHelpAsked(t *testing.T) {
	for line, want := range map[string]bool{
		"": true, "help": true, "--help": true, "-h": true, "help logout": true, "nonsense --help": true,
		"devices revoke --help": true, "devices revoke help": true, "task step help": true, "task add --help": true, "backup restore -h": true,
		"use phone --help -- x":                 true,
		"logout":                                false,
		"devices revoke phone":                  false,
		"use phone -- make --help":              false,
		"use help -- make":                      false,
		"make -- docker run -h box image":       false,
		"task run --title x --then y -- a help": false,
		"secret run KEY -- sh -h":               false,
		"send shop help":                        false,
		"task step h6 wrote help":               false,
	} {
		if _, asked := helpFor(strings.Fields(line)); asked != want {
			t.Errorf("lunokod %s: help %v", line, asked)
		}
	}
}

// The program itself: nothing is done, not even the folders are made.
func TestHelpDoesNothing(t *testing.T) {
	home := t.TempDir()
	run := func(args ...string) (string, error) {
		cmd := exec.Command(os.Args[0], args...)
		cmd.Env = []string{"HELP_MAIN=1", "HOME=" + home, "PATH=/usr/bin:/bin", "LUNOKOD_STATE=" + filepath.Join(home, "state"),
			"LUNOKOD_CONFIG=" + filepath.Join(home, "config.json")}
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	for _, a := range []string{"--help", "-h", "help"} {
		if out, err := run("logout", a); err != nil || !strings.HasPrefix(out, "lunokod logout: ") {
			t.Errorf("logout %s: %v %s", a, err, out)
		}
	}
	for _, cmd := range []string{"logout", "install", "update"} {
		if out, err := run(cmd, "--hlep"); err == nil || !strings.Contains(out, "takes nothing after it") {
			t.Errorf("%s --hlep: %v %s", cmd, err, out)
		}
	}
	if left, _ := os.ReadDir(home); len(left) > 0 {
		t.Errorf("it left %v", left)
	}
}

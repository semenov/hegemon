package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func needGuardedFolders(t *testing.T) {
	if !foldersGuarded {
		t.Skip("no folders are guarded here")
	}
}

func TestHomeSearch(t *testing.T) {
	needGuardedFolders(t)
	old := homeDir
	homeDir = "/Users/me"
	defer func() { homeDir = old }()
	const dir = "/Users/me/Dev/one"
	stopped := []string{
		`find ~ -maxdepth 5 -iname '*flower-shop*' -not -path '*/Library/*' 2>/dev/null; homebase status`,
		`P=$(find ~ -maxdepth 5 -type d -name "models" 2>/dev/null | head -1); echo "$P"`,
		`echo "at $(find "$HOME" -name x)"`,
		"x=`find ${HOME}/ -name x`",
		`for p in $(find ~ -maxdepth 4 -type d); do echo $p; done`,
		`ls && find / -name "*.wav" -path "*scratch*" 2>/dev/null | head`,
		`find -L /Users -name x`,
		`find ~/Dev ~ -name x`,
		`cd ~ && find . -name x`,
		`cd; rg foo`,
		`cd ../.. && grep -rn foo .`,
		`grep -rn "a b" ~/ | head`,
		`grep -r --include='*.go' -e foo /Users/me`,
		`rg -l foo ~`,
		`fd -d 3 name ~`,
		`du -sh ~/* | sort`,
		`du -d 1 ~`,
		`ls -laR ~`,
		`tree ~`,
		`timeout 20 find ~ -name x`,
		`sudo -n find / -name x`,
		`if true; then find ~ -name x; fi`,
		`bash -lc 'find ~ -name x'`,
		"cat <<'EOF' > /tmp/a\nhi\nEOF\nfind ~ -name x",
	}
	for _, s := range stopped {
		if homeSearch(s, dir) == "" {
			t.Errorf("goes ahead: %s", s)
		}
	}
	fine := []string{
		`find . -name x`, `rg foo`, `grep -rn foo .`, `du -sh .`, `ls -la ~`, `ls -ltr ~`, `ls ~/Downloads`,
		`find ~ -maxdepth 1 -name '*.wav'`, `tree -L 1 ~`, `fd -d 1 x ~`,
		`find ~/Dev ~/.config -name x`, `find ~/Downloads -name '*.pdf'`,
		`ssh host 'find / -xdev -name x'`, `ssh host "find / -name x"`,
		"ssh host bash <<'EOF'\nfind / -name x\nEOF\necho done",
		"cat > a.md <<EOF\nrun find ~ -name x\nEOF",
		`git commit -m "don't run find ~ -name x"`, `echo 'find ~ -name x'`, `# find ~ -name x`,
		`cat a | grep foo`, `cd ~ && cat .zshrc | rg foo`, `grep foo ~/.zshrc`, `grep -rn / src`, `rg ~ src`,
		`cd ~/Dev && find . -name x`, `find "$DIR" -name x`, `echo $((1 + 2)); ls`, `echo "unclosed`, `echo $(`, "echo `", `a <<`, ``,
	}
	for _, s := range fine {
		if what := homeSearch(s, dir); what != "" {
			t.Errorf("stopped (%s): %s", what, s)
		}
	}
	for in, want := range map[string]bool{
		`{"tool_name":"Bash","cwd":"/Users/me/Dev/one","tool_input":{"command":"find ~ -name x"}}`:                                   true,
		`{"tool_name":"Bash","cwd":"/Users/me","tool_input":{"command":"find . -name x"}}`:                                           true,
		`{"tool_name":"Bash","cwd":"/Users/me/Dev/one","tool_input":{"command":"ls"}}`:                                               false,
		`{"tool_name":"Grep","cwd":"/Users/me/Dev/one","tool_input":{"pattern":"x","path":"/Users/me"}}`:                             true,
		`{"tool_name":"Grep","cwd":"/Users/me/Dev/one","tool_input":{"pattern":"x"}}`:                                                false,
		`{"tool_name":"Glob","cwd":"/Users/me/Dev/one","tool_input":{"pattern":"/Users/me/**/*.wav"}}`:                               true,
		`{"tool_name":"Glob","cwd":"/Users/me/Dev/one","tool_input":{"pattern":"/Users/me/Dev/**/*.wav"}}`:                           false,
		`{"tool_name":"Glob","cwd":"/Users/me/Dev/one","tool_input":{"pattern":"~"}}`:                                                false,
		`{"toolCall":{"name":"run_command","args":{"CommandLine":"find ~ -name x","BypassSandbox":true}},"cwd":"/Users/me/Dev/one"}`: true,
		`{"toolCall":{"name":"run_command","args":{"CommandLine":"grep -r x ."}},"cwd":"/Users/me"}`:                                 true,
		`{"toolCall":{"name":"run_command","args":{"CommandLine":"go test ./..."}},"cwd":"/Users/me/Dev/one"}`:                       false,
		`{"toolCall":{"name":"read_file","args":{"Path":"/Users/me/x"}},"cwd":"/Users/me"}`:                                          false,
		`nonsense`: false,
	} {
		var out bytes.Buffer
		guardHook(strings.NewReader(in), &out)
		if got := strings.Contains(out.String(), `"deny"`); got != want {
			t.Errorf("%s: %q", in, out.String())
		}
		if want && !json.Valid(out.Bytes()) {
			t.Errorf("not JSON: %s", out.String())
		}
	}
}

func TestPromptNotes(t *testing.T) {
	needGuardedFolders(t)
	const folders, work, place, blocks = "Folders macOS guards", "The work itself is done as tasks", "belongs to one project", "not as a \"replies\" code block"
	for _, k := range []struct {
		meta  ChatMeta
		has   []string
		hasnt []string
	}{
		{ChatMeta{PromptRev: 0, Project: "one"}, []string{folders, work, place, blocks}, nil},
		{ChatMeta{PromptRev: 4, Project: "one"}, []string{folders, work}, []string{place, blocks}},
		{ChatMeta{PromptRev: 6, Project: "one"}, []string{folders}, []string{work, place, blocks}},
		{ChatMeta{PromptRev: 7, Project: "one"}, []string{"Commands in the app"}, []string{folders, work, place, blocks}},
		{ChatMeta{PromptRev: 7, Of: "a"}, []string{"Commands in the app"}, []string{folders, work, place, blocks}},
		{ChatMeta{PromptRev: 11, Project: "one"}, []string{"There are no sketches any more"}, []string{folders, work, place, blocks}},
		{ChatMeta{PromptRev: 12, Project: "one"}, []string{"Always give a task you add a title", "hegemon task edit"}, []string{folders, work, place, blocks, "no sketches"}},
		{ChatMeta{PromptRev: 4, Project: "one"}, []string{"hegemon task edit"}, nil}, // in the rules, not once more
		{ChatMeta{PromptRev: 13, Project: "one"}, []string{"hegemon task edit"}, []string{"Always give a task you add a title"}},
		{ChatMeta{PromptRev: 0, Of: "a"}, []string{folders}, []string{work, place, blocks}},
	} {
		k.meta.Started = true
		c := newChat(k.meta)
		if !c.needsNote() {
			t.Fatalf("%+v: no note", k.meta)
		}
		note := c.promptNote()
		for _, s := range k.has {
			if strings.Count(note, s) != 1 {
				t.Errorf("rev %d: %q is there %d times, not once", k.meta.PromptRev, s, strings.Count(note, s))
			}
		}
		for _, s := range k.hasnt {
			if strings.Contains(note, s) {
				t.Errorf("rev %d: %q is there", k.meta.PromptRev, s)
			}
		}
		k.meta.PromptRev = promptRev
		if newChat(k.meta).needsNote() {
			t.Errorf("%+v: a note again", k.meta)
		}
	}
}

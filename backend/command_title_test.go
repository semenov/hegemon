package main

import (
	"encoding/json"
	"testing"
)

func TestCommandTitle(t *testing.T) {
	for _, k := range [][2]string{
		{"cd ~/Dev/hegemon; cat backend/tasks.go", "Read tasks.go"},
		{"# look first\ncd backend && sed -n 1,80p a.go b.go | head -40; cat c.go", "Read a.go and 2 more"},
		{"cd ~/Dev/hegemon/backend; grep -rn 'one\\|two' *.go | head", "Search in backend"},
		{"grep -n \"func summaries\" api.go", "Search for “func summaries” in api.go"},
		{"grep -n a.*b x.go; grep -n c y.go", "Search in x.go, y.go"},
		{"cd backend && go vet ./... && go test -race -run 'TestOne|TestTwo' ./... 2>&1 | tail -5", "Check the code, run test TestOne"},
		{"go test ./...", "Run tests"},
		{"git add -A && git commit -qm \"$(cat <<'EOF'\nThe list keeps its place\n\nCo-Authored-By: x\nEOF\n)\" && git push -q origin main", "Commit “The list keeps its place”, push to git"},
		{"git commit -qF - <<'E'\nNotes: one\nE", "Commit “Notes: one”"},
		{"cd ~/Dev/x; python3 - <<'E'\np='backend/chat.go'; s=open(p).read()\nopen(p,'w').write(s.replace('a; rm -rf','b'))\nE\ngo test ./...", "Edit chat.go with a script, run tests"},
		{"python3 - <<'E'\nprint(1)\nE", "Run a Python script"},
		{"cat > /tmp/look.sh <<'E'\nrm -rf x\nE\nsh /tmp/look.sh", "Run look.sh"},
		{"cat > docs/notes.md <<'E'\n# hi\nE", "Write notes.md"},
		{"sed -i '' 's/a/b/' Views/List.swift", "Edit List.swift"},
		{"F=ios/App.swift; sleep 2; cat $F", "Read App.swift"},
		{"ssh -o BatchMode=yes root@10.0.0.1 'journalctl -u x -n 5; systemctl is-active x'", "Read the logs, check service x on 10.0.0.1"},
		{"sleep 100", "Wait 100 s"},
		{"for i in 1 2; do timeout 20 curl -s https://example.com/a; done", "Call example.com"},
		{"inst() { xcrun devicectl device install app --device $1 $P; }\n(inst 1 >a.log) & wait", "Install the app on the device"},
		// Nothing known: the app shows the command itself.
		{"./filmdb pk-discover -only digital", ""},
		{"", ""},
		{"cd ~/Dev", ""},
		// Broken or cut off: no panic.
		{"cat <<'E", ""},
		{"echo \"a $(b", ""},
		{"git commit -m 'x", ""},
	} {
		if got := commandTitle(k[0]).en; got != k[1] {
			t.Errorf("%q: %q, want %q", k[0], got, k[1])
		}
	}
}

func FuzzCommandTitle(f *testing.F) {
	f.Add("cat <<E > a | b $(c `d`) \"e\" && f() { g; }")
	f.Fuzz(func(t *testing.T, s string) { commandTitle(s) })
}

func TestTitleOf(t *testing.T) {
	c := testChat(t, "titles")
	c.mu.Lock()
	defer c.mu.Unlock()
	c.put(&Item{ID: "a", Kind: "tool", Tool: "Bash", State: "running", Input: json.RawMessage(`{"command":"cat a.go"}`)})
	c.put(&Item{ID: "b", Kind: "tool", Tool: "Bash", State: "running", Input: json.RawMessage(`{"command":"cat a.go","description":"See how it starts"}`)})
	if a, b := c.item("a").Title, c.item("b").Title; a != "Read a.go" || b != "" {
		t.Fatalf("%q, %q", a, b)
	}
	// A question about a command keeps to the command: a guess mustn't stand for it.
	c.put(&Item{ID: "q", Kind: "ask", Tool: "Bash", State: "pending", Input: json.RawMessage(`{"command":"cat a.go"}`)})
	if c.item("q").Title != "" {
		t.Fatal("a permission question got a made-up name")
	}
}

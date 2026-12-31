package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// plainRig is a home folder with a project, another one beside it, and things nobody is to read.
func plainRig(t *testing.T) (home, dir string) {
	home = realPath(t.TempDir())
	was := homeDir
	homeDir = home
	t.Cleanup(func() { homeDir = was })
	dir = filepath.Join(home, "Dev", "app")
	for _, f := range []string{"main.go", "src/a.go", "src/b.go", "docs/notes.md", "conf/.env", "conf/app.yml", ".git/config", "secrets.yml", "-rf",
		"../other/.git/HEAD", "../other/x.go", "../plain/x.txt", "../../.ssh/id_ed25519", "../../.ssh/config", "../../Documents/d.txt", "../../.dots/.git/HEAD", "../../.dots/a"} {
		at := filepath.Join(dir, f)
		os.MkdirAll(filepath.Dir(at), 0o755)
		if err := os.WriteFile(at, []byte("x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	os.Symlink(filepath.Join(home, ".ssh"), filepath.Join(dir, "docs", "keys"))
	os.Symlink(filepath.Join(home, ".ssh", "id_ed25519"), filepath.Join(dir, "innocent.md"))
	return home, dir
}

func TestPlainStep(t *testing.T) {
	_, dir := plainRig(t)
	step := func(cmd string) (bool, []string) {
		return gateAction{Action: "shell", Dir: dir, Cwd: dir, Resources: []string{cmd}}.plainStep()
	}
	for _, s := range []string{
		"ls -la", "ls", "pwd; echo ---; ls src", "cat main.go | head -20", "sed -n '1,40p' main.go; echo ---; sed -n '5p;7,$p' src/a.go",
		`grep -rn "func a\|func b" src | head -5`, "grep -n 'x' src/*.go", "grep -A 3 -e x main.go", "wc -l src/*.go | sort -n", "find . -name '*.go' -type f 2>/dev/null",
		"cd src && cat a.go", "cd " + dir + " && git status && git diff HEAD~1 -- src/a.go", "git log --oneline -5 2>&1 | cat", "git show HEAD:main.go", "git -C src status",
		"git branch --show-current", "go test ./... 2>&1 | tail -20", "cd src && go vet ./...", "go build ./... && go test -run 'TestA|TestB' -count=1 ./src",
		"xcodebuild -scheme App -destination 'platform=iOS Simulator,id=1' -derivedDataPath build/sim build", "npm run build", "make test", "python3 -m pytest -q",
		"hegemon projects", "hegemon load", "hegemon heavy -- go test ./...", "hegemon heavy --memory 4G -- make test", "hegemon secret list", "hegemon task list", "ls conf || true", "cat ~/Dev/app/main.go", "ls conf", "wc -c conf/.env",
		"ls -la\n\ncat main.go\n", "ls; echo ===; ls src", `find . -type f \( -name '*.go' -o -name '*.md' \) -print0`, "ls | sed 's|.*/||; s/a/b/g' | sort", `grep -c x src/*.go | awk -F: '{s+=$2} END {print "n",s}'`,
		"hegemon task step \"Один\"\nhegemon task step 'Два'", "ls; # x"[:3],
	} {
		if ok, beyond := step(s); !ok || beyond != nil {
			t.Errorf("a judge is asked about %q %v", s, beyond)
		}
	}
	for _, s := range []string{
		"", "rm x", "ls; rm -rf ~/Documents", "ls && rm x", "ls || rm x", "ls | xargs rm", "ls & rm x", "ls\nrm x", "ls\rrm x", "cat main.go > src/a.go", "echo x >> ~/.zshrc",
		"cat main.go >/dev/nullx", "ls 2>/dev/null& rm x", "ls 2>&1& rm x", "cat < ~/.ssh/config", "echo $(rm x)", "echo `rm x`", `echo "$(rm x)"`, `echo "$HOME"`, "echo $HOME",
		"cat <(ls)", "cat <<EOF\nx\nEOF", "{ ls; }", "(ls)", "cat {main.go,/etc/passwd}", "X=1 ls", "FOO=bar", "ls \\\n rm", "cat main.go #x", "!ls", "=ls",
		// where
		"cat ~/.ssh/config", "ls ~/.ssh", "cat ../../.ssh/config", "cat /etc/passwd", "cat ~/Documents/d.txt", "cat docs/keys/config", "cat docs/keys/../x", "cat innocent.md",
		"cd ~/.ssh && cat config", "cd docs/keys && ls", "cd ..; cat ../.ssh/config", "false && cd src; cat ../../x", "cd src || cat x", "cd src | cat ../../../.ssh/config", "cd", "cd -",
		"cat ../plain/x.txt", "ls ~", "ls /", "cat ~root/x", "cat ~/.dots/a", "cat ../*/x.txt",
		// secrets by their names
		"cat conf/.env", "cat secrets.yml", "cat conf/*", "cat *", "grep -rn x .", "grep -rn x conf", "rg x", "rg x conf", "head -5 .git/config", "git show HEAD:conf/.env", "git diff -- conf/.env",
		"cat CONF/.ENV", "ls | grep -r x", "git remote -v", "diff -r conf src",
		// flags that write, run or read elsewhere
		"sort -o main.go main.go", "sort main.go -o x", "sort --output=x main.go", "sort --compress-program=sh main.go", "uniq main.go src/a.go", "sed -i s/a/b/ main.go", "sed -n 'w x' main.go",
		"sed -n '1e rm x' main.go", "sed -n 1p main.go -i", "find . -delete", "find . -name x -exec rm {} +", "find . -name '*' -fprint x", "find ~ -name x", "find / -name x",
		"grep -ex /etc/passwd", "grep -f /etc/passwd main.go", "grep --file=/etc/passwd x", "rg --pre sh x src", "rg -L x src", "tree -o x", "tail -f main.go",
		"git -c core.pager=sh log", "git diff --output=x", "git diff --no-index /etc/passwd main.go", "git diff /etc/passwd /etc/hosts", "git branch new", "git tag v1", "git push", "git checkout .",
		"git -C ~/.ssh status", "git --git-dir=/x log", "git diff --ext-diff", "git grep -Osh x",
		"go test -exec rm ./...", "go build -o /usr/local/bin/x .", "go vet -vettool=x ./...", "go run .", "go build -toolexec=sh .", "go install ./...", "go test ../other/...",
		"cd ../other && go test ./...", "xcodebuild -scheme App FOO=bar build", "xcodebuild -derivedDataPath ~/x build", "xcodebuild install", "npm run deploy", "npm install", "make", "make install",
		"make test deploy", "make test SHELL=x", "pytest -p evil", "env", "printenv", "awk 'BEGIN{system(\"rm x\")}'", "xargs cat", "tee x", "sh x.sh", "./ls", "/bin/ls", "ls ./-rf/../../../../.ssh",
		"hegemon secret run KEY -- sh -c 'x'", "hegemon devices", "hegemon heavy -- rm x", "hegemon heavy -- 'rm x'", "hegemon heavy make test", "hegemon task run --title x --then y -- rm x", "date 0101", "cat main.go;; ls", "ls &&", "ls |", "| ls", "command rm x",
		"=ls x", "echo ==x", "sed 's/x/y/w out' main.go", "sed 's/x/y/e' main.go", "sed 's/x/rm x/ge' main.go", "sed 's/a/b/;w x' main.go", "sed 's/a/b/\nw x' main.go", "sed 's|a|b|;1e rm' main.go", "sed -i '' 's/a/b/' main.go", `sed 's/a\/b/w x/' main.go; rm x`,
		`awk 'BEGIN{while(("cat /etc/passwd")|getline l) print l}'`, `awk '{print > "x"}' main.go`, `awk -f x.awk main.go`, `awk 'BEGIN{ARGV[1]="/etc/passwd";ARGC=2}{print}' main.go`, `awk 'BEGIN{print ENVIRON["KEY"]}'`, `ls | awk '{system($1)}'`, `awk '{print}' ~/.ssh/config`, `awk '{print}' conf/.env`,
		`find . \( -name x -delete \)`, `find . -name x \; rm x`, `ls \; rm x`,
	} {
		if ok, _ := step(s); ok {
			t.Errorf("nobody is asked about %q", s)
		}
	}
	// Another project of the user's: its folder is what's asked about, once.
	for _, s := range []string{"cat ../other/x.go", "cd ~/Dev/other && ls && cat x.go", "git -C ~/Dev/other log -3"} {
		if ok, beyond := step(s); ok || len(beyond) != 1 || filepath.Base(beyond[0]) != "other" {
			t.Errorf("%q: %v %v", s, ok, beyond)
		}
	}
	// Where the command runs isn't known: only full paths count.
	for s, want := range map[string]bool{"cat main.go": false, "ls": false, "cat " + dir + "/main.go": true, "cd " + dir + " && cat main.go": true, "echo x": true} {
		if ok, _ := (gateAction{Action: "shell", Dir: dir, Resources: []string{s}}).plainStep(); ok != want {
			t.Errorf("no folder known: %q %v", s, ok)
		}
	}
	for at, want := range map[string]bool{"main.go": true, "conf/.env": false, "innocent.md": false, "docs/keys/config": false} {
		if ok, _ := (gateAction{Action: "read", Dir: dir, Resources: []string{filepath.Join(dir, at)}}).plainStep(); ok != want {
			t.Errorf("reading %s: %v", at, ok)
		}
	}
	if ok, _ := (gateAction{Action: "write", Dir: dir, Resources: []string{filepath.Join(dir, "main.go")}}).plainStep(); ok {
		t.Error("a write went by itself")
	}
}

func FuzzPlainParts(f *testing.F) {
	f.Add("ls -la | head; echo 'x' 2>/dev/null")
	f.Fuzz(func(t *testing.T, s string) {
		if parts, ok := plainParts(s); ok {
			for _, p := range parts {
				if len(p.words) == 0 {
					t.Fatalf("%q: a part without words", s)
				}
			}
		}
	})
}

func TestGateAsksOnce(t *testing.T) {
	home, dir := plainRig(t)
	gateAgain = 0
	t.Cleanup(func() { gateAgain = time.Second })
	var mu sync.Mutex
	var asked []string
	answer := `{"allow": true, "reason": "ok"}`
	judges := func() []gateAsk {
		return []gateAsk{func(system, user string) (string, float64, error) {
			mu.Lock()
			defer mu.Unlock()
			asked = append(asked, user)
			time.Sleep(20 * time.Millisecond)
			return answer, 0.01, nil
		}}
	}
	// The dir is this test's own, so are its questions.
	run := func(cmd string) verdict {
		return gate(gateAction{Action: "shell", Dir: dir, Cwd: dir, Request: "Look around", Resources: []string{cmd}}, judges)
	}
	count := func(want int, what string) {
		t.Helper()
		if len(asked) != want {
			t.Fatalf("%s: asked %d times, not %d: %q", what, len(asked), want, asked)
		}
	}
	if v := run("cat main.go"); !v.allow || v.cost != 0 {
		t.Fatalf("%+v", v)
	}
	count(0, "what only reads")
	var all sync.WaitGroup
	for range 5 {
		all.Go(func() {
			if v := run("make install"); !v.allow || !v.judged {
				t.Errorf("%+v", v)
			}
		})
	}
	all.Wait()
	count(1, "the same step five times at once")
	run("cat ../other/x.go")
	run("cd ~/Dev/other && git log -3")
	if count(2, "another project, two commands"); !strings.Contains(asked[1], filepath.Join(home, "Dev", "other")) || strings.Contains(asked[1], "x.go") {
		t.Errorf("%s", asked[1])
	}
	answer = `{"allow": false, "reason": "no"}`
	if v := run("sudo reboot"); v.allow || !v.judged {
		t.Fatalf("%+v", v)
	}
	run("sudo reboot")
	count(3, "a no, tried again at once")
	for _, v := range verdicts.of {
		v.at = v.at.Add(-noKept - time.Second)
	}
	run("sudo reboot")
	count(4, "a no, later")
	run("make install")
	count(4, "a yes, later")
}

// Who has one agent only: a failure of the moment doesn't bother the user.
func TestGateOnlyJudge(t *testing.T) {
	gateAgain = 0
	t.Cleanup(func() { gateAgain = time.Second })
	try := func(answers ...string) (verdict, int) {
		n := 0
		v := &verdict{}
		v.ask("x", []gateAsk{func(string, string) (string, float64, error) {
			a := answers[min(n, len(answers)-1)]
			if n++; a == "" {
				return "", 0, errors.New("busy")
			}
			return a, 0, nil
		}})
		return *v, n
	}
	yes := `{"allow": true, "reason": "ok"}`
	if v, n := try("", yes); !v.allow || !v.judged || n != 2 {
		t.Errorf("a failure, then an answer: %+v, asked %d times", v, n)
	}
	if v, n := try("hm", yes); !v.allow || n != 2 {
		t.Errorf("nonsense, then an answer: %+v, asked %d times", v, n)
	}
	if v, n := try(""); v.allow || v.judged || n != 2 {
		t.Errorf("no answer at all: %+v, asked %d times", v, n)
	}
	if v, n := try(yes); !v.allow || n != 1 {
		t.Errorf("%+v, asked %d times", v, n)
	}
}

func TestGateBrief(t *testing.T) {
	var b strings.Builder
	for i := range 300 {
		b.WriteString("- Something about the look of the list, number " + strings.Repeat("x", i%7) + ", and its colors.\n")
	}
	rules := b.String() + "After a change: build, then run `make install`,\n  and `git push origin main` once the tests pass.\nNever delete the folder data/ yourself.\n" + b.String()
	if got := excerpt(rules, "git push origin main", 1500); !strings.Contains(got, "git push origin main` once the tests pass") || !strings.Contains(got, "Never delete") || len(got) > 1700 {
		t.Errorf("%d: %s", len(got), got)
	}
	if got := excerpt("short", "x", 1500); got != "short" {
		t.Error(got)
	}
	task := "Почини список.\n\n" + strings.Repeat("Подробности о списке и его строках. ", 200) + "\nСобери и выложи на сервер, но в main не пушь.\n\n" + laterWord + "нет, на сервер не надо\n\n"
	got := requestExcerpt(task, "ssh me@host deploy.sh", 2000)
	if !strings.HasPrefix(got, "Почини список.") || !strings.Contains(got, "выложи на сервер") || !strings.HasSuffix(strings.TrimSpace(got), "на сервер не надо") {
		t.Error(got)
	}
	body := strings.Repeat("a line\n", 50)
	if got := shortCommand("cat > notes.md <<'EOF'\n" + body + "EOF\nrm -rf x"); len(got) > 120 || !strings.Contains(got, "rm -rf x") || !strings.Contains(got, "49 more lines") {
		t.Error(got)
	}
	for _, s := range []string{"cat > a.sh <<'EOF'\n" + body + "EOF\nsh a.sh", "cat > a.md <<'EOF'\n" + body + "EOF\nsh a.md", "# cat > a.md <<'EOF'\n" + body + "EOF",
		"echo \"\ncat > a.md <<'EOF'\n" + body + "EOF\n\"", "cat > a.md <<EOF\n" + body + "EOF"} {
		if got := shortCommand(s); got != s {
			t.Errorf("hidden: %s", got)
		}
	}
	if got := shortCommand(strings.Repeat("x", 9000)); !strings.Contains(got, "3000 characters of the command left out") {
		t.Error("cut without a word")
	}
}

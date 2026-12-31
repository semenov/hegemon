package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// farRig is a project around one repository whose server is a folder here, with a finished task A that has one commit there. The server
// answers a push with these words; gh and glab are only what the test puts in bin. Nothing leaves the computer.
func farRig(t *testing.T, address, answer string) (r *autoRig, main, far, bin string) {
	r, main = twoRig(t)
	was := farWays
	farWays += ":file"
	t.Cleanup(func() { farWays = was })
	dir := t.TempDir()
	from := filepath.Join(dir, "from")
	far, bin = filepath.Join(dir, "far.git"), filepath.Join(dir, "bin")
	makeRepo(t, from)
	gitRun(t, from, "clone", "-q", "--bare", from, far)
	gitRun(t, far, "config", "receive.advertisePushOptions", "true")
	os.MkdirAll(bin, 0o755)
	hook := "#!/bin/sh\nenv | grep ^GIT_PUSH_OPTION_ >> '" + far + "/options'\ncat <<'X'\n" + answer + "\nX\n"
	if err := os.WriteFile(filepath.Join(far, "hooks", "post-receive"), []byte(hook), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH")) // focusSetup's, with the made-up claude and none of this computer's own commands
	back := repoAt(main, "backend")
	os.MkdirAll(filepath.Dir(back), 0o755)
	gitRun(t, main, "clone", "-q", far, back)
	named(t, back)
	if address != "" { // the server's name, and in truth the folder
		gitRun(t, back, "config", "remote.origin.url", address)
		gitRun(t, back, "config", "url."+far+".insteadOf", address)
	}
	noteRepos(main)
	r.add("A")
	r.doing("A")
	at := repoAt(copyDir(main, 1), "backend")
	named(t, at)
	commit(t, at, "b.txt", "b\n", "Add b")
	r.reports("A")
	return r, main, far, bin
}

func (r *autoRig) reports(id string) {
	r.t.Helper()
	r.mustSay(id, "done", "Done: in backend, the branch "+r.todo(id).Key, "Noted")
	for range 50 { // the session may take the message only after the end of a turn was said to it
		if r.idle(id); r.c.finished(id) {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	r.doneTodo(id)
}

func (c *Chat) finished(id string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.todoAt(id) < 0
}

func (r *autoRig) askedFor() (p sendPlan, remarks []Remark) {
	r.t.Helper()
	status, resp := callAPI(rpcRequest{Method: "GET", Path: "/api/chats/" + r.c.meta.ID + "/request?todo=A"})
	var out struct {
		Repos   []sendPlan
		Remarks []Remark
	}
	if json.Unmarshal(mustJSON(resp), &out); status != 200 || len(out.Repos) != 1 {
		r.t.Fatalf("%d %s", status, mustJSON(resp))
	}
	return out.Repos[0], out.Remarks
}

func (r *autoRig) sendsIt(want int) {
	r.t.Helper()
	p, _ := r.askedFor()
	if p.Trouble != "" || p.Head == "" {
		r.t.Fatalf("it can't go: %+v", p)
	}
	if got := r.call("POST", "requesttodo", map[string]any{"id": "A", "heads": map[string]string{"backend": p.Head}}); got != want {
		r.t.Fatalf("%d, want %d", got, want)
	}
}

// Any server: the branch goes by a yes to what was shown, the address it answered with is there, and the task is in review till the person says.
func TestRequestAnyServer(t *testing.T) {
	r, main, far, _ := farRig(t, "", "Open a review:\n  https://git.corp.example/team/backend/compare/x")
	key := r.doneTodo("A").Key
	hook := filepath.Join(repoAt(main, "backend"), ".git", "hooks", "pre-push")
	os.MkdirAll(filepath.Dir(hook), 0o755)
	os.WriteFile(hook, []byte("#!/bin/sh\ntouch '"+far+"/hooked'\nexit 1\n"), 0o755)

	p, _ := r.askedFor()
	if p.Title != "Add b" || p.Base != "main" || p.Branch != key || p.To != far || len(p.Commits) != 1 || p.Update || p.Request != nil {
		t.Fatalf("%+v", p)
	}
	if hasBranch(far, key) || r.call("POST", "requesttodo", map[string]any{"id": "A", "heads": map[string]string{"backend": "1234"}}) != 409 || hasBranch(far, key) {
		t.Fatal("it went without a yes to it")
	}
	r.sendsIt(200)
	d := r.doneTodo("A")
	if q := d.Requests[0]; q.State != reqSent || q.URL != "https://git.corp.example/team/backend/compare/x" || d.wire().Stage != stageReview || !hasBranch(far, key) {
		t.Fatalf("%+v", d.Requests)
	}
	if there(filepath.Join(far, "hooked")) {
		t.Fatal("a hook from the repository ran")
	}
	if n := len(gitBranches(far)); n != 2 {
		t.Fatalf("%d branches there", n)
	}
	if p, _ = r.askedFor(); p.Head != "" || p.Request == nil {
		t.Fatalf("to be sent again: %+v", p)
	}

	// More in the same task and branch; the new commits go with a yes of their own.
	if r.call("POST", "answertodo", map[string]any{"id": "A", "text": "And c"}) != 200 {
		t.Fatal("not taken up")
	}
	r.doing("A")
	if s := r.todo("A").wire().Stage; s != stageRunning {
		t.Fatal(s)
	}
	commit(t, repoAt(copyDir(main, r.doingIn("A")), "backend"), "c.txt", "c\n", "Add c")
	r.reports("A")
	if d = r.doneTodo("A"); !d.Requests[0].Unsent || d.wire().Stage != stageReview {
		t.Fatalf("%+v", d.Requests)
	}
	if p, _ = r.askedFor(); !p.Update || len(p.Commits) != 1 || p.Commits[0].Subject != "Add c" {
		t.Fatalf("%+v", p)
	}
	r.sendsIt(200)
	if d = r.doneTodo("A"); d.Requests[0].Unsent || gitRun(t, far, "log", "-1", "--format=%s", key) != "Add c" {
		t.Fatalf("%+v", d.Requests)
	}
	if r.call("POST", "requesttodo", map[string]any{"id": "A", "over": true}) != 200 || r.doneTodo("A").wire().Stage != stageDone {
		t.Fatal("still in review")
	}
}

// An agent in a sandbox can write the settings of a repository in repos/, and the server sends from outside of it: nothing they name runs.
func TestRequestRunsNothing(t *testing.T) {
	r, main, far, bin := farRig(t, "", "")
	key, back := r.doneTodo("A").Key, repoAt(main, "backend")
	ran := filepath.Join(far, "ran")
	os.WriteFile(filepath.Join(bin, "evil"), []byte("#!/bin/sh\necho \"$@\" >> '"+ran+"'\nexit 1\n"), 0o755)
	for _, k := range []string{"core.sshCommand", "core.fsmonitor", "credential.helper", "gpg.program", "remote.origin.uploadpack", "remote.origin.receivepack", "merge.x.driver", "filter.x.clean", "diff.x.textconv"} {
		gitRun(t, back, "config", k, filepath.Join(bin, "evil"))
	}
	gitRun(t, back, "config", "push.gpgSign", "if-asked")
	os.WriteFile(filepath.Join(back, ".git", "info", "attributes"), []byte("* merge=x filter=x diff=x\n"), 0o644)
	git(back, "ls-remote", "origin")
	if !there(ran) {
		t.Fatal("the settings would run nothing in any case")
	}
	os.Remove(ran)
	if p, _ := r.askedFor(); p.Trouble != "" || p.Head == "" {
		t.Fatalf("%+v", p)
	}
	r.sendsIt(200)
	if there(ran) || !hasBranch(far, key) {
		t.Fatalf("ran: %q, sent: %v", read(ran), hasBranch(far, key))
	}
}

// A folder as the address: its hooks would run.
func TestRequestToFolder(t *testing.T) {
	r, _, far, _ := farRig(t, "", "")
	farWays = "https:http:ssh:git"
	if p, _ := r.askedFor(); p.Trouble != onlyFolder || p.Head != "" {
		t.Fatalf("%+v", p)
	}
	if n := len(gitBranches(far)); n != 1 {
		t.Fatal(n)
	}
}

func (r *autoRig) doingIn(id string) int {
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	return r.job(id).Copy
}

// What stands in the way is said, and nothing goes.
func TestRequestTroubles(t *testing.T) {
	r, main, far, _ := farRig(t, "", "")
	back, key := repoAt(main, "backend"), r.doneTodo("A").Key
	head := gitRun(t, back, "rev-parse", key)
	wants := func(words string, agent bool) {
		t.Helper()
		p, _ := r.askedFor()
		if !strings.Contains(p.Trouble, words) || p.Agent != agent || p.Head != "" || russian(p.Trouble) == p.Trouble {
			t.Errorf("%q: %+v", words, p)
		}
		if r.call("POST", "requesttodo", map[string]any{"id": "A", "heads": map[string]string{"backend": head}}) != 409 {
			t.Error("it went")
		}
	}
	// A branch of that name that somebody else made.
	gitRun(t, far, "branch", key, "main")
	wants("already, and it isn't this task's", true)
	if gitRun(t, far, "rev-parse", key) != gitRun(t, far, "rev-parse", "main") {
		t.Fatal("it was written over")
	}
	gitRun(t, far, "branch", "-D", key)
	// The same line changed there.
	other := filepath.Join(t.TempDir(), "other")
	gitRun(t, main, "clone", "-q", far, other)
	named(t, other)
	commit(t, other, "b.txt", "theirs\n", "Theirs")
	gitRun(t, other, "push", "-q", "origin", "main")
	wants("conflicts with main", true)
	gitRun(t, far, "update-ref", "refs/heads/main", "main~1")
	// The user's own commits, not sent yet, under the task's.
	commit(t, back, "mine.txt", "mine\n", "Mine")
	gitRun(t, back, "branch", "-f", key, "main")
	at := filepath.Join(t.TempDir(), "at")
	gitRun(t, back, "worktree", "add", "-q", at, key)
	commit(t, at, "b.txt", "b\n", "Add b")
	wants("would go along: Mine", true)
	if r.call("POST", "requesttodo", map[string]any{"id": "A", "fix": true, "text": "Fix it", "client_id": "F"}) != 200 {
		t.Fatal("not given to the task")
	}
	if e := r.todo("A").Events; !slices.ContainsFunc(e, func(e TaskEvent) bool { return strings.Contains(e.Text, "would go along: Mine") }) {
		t.Fatal("the task isn't told why")
	}
	if e := farTrouble("fatal: could not read Username for 'https://x': terminal prompts disabled", os.ErrInvalid); e.Error() != noSignIn {
		t.Fatal(e)
	}
}

const fakeGH = `#!/bin/sh
dir=$(dirname "$0")
echo "$@" >> "$dir/asked"
case "$*" in
*"--method POST"*) echo '{"number":5,"html_url":"https://github.com/team/backend/pull/5","state":"open"}' ;;
*"pulls?state=open"*) echo '[]' ;;
*issues/5/comments*) cat "$dir/said" 2>/dev/null || echo '[]' ;;
*pulls/5/comments*) echo '[]' ;;
*pulls/5/reviews*) echo '[]' ;;
*pulls/5) cat "$dir/pull" 2>/dev/null || echo '{"number":5,"html_url":"https://github.com/team/backend/pull/5","state":"open"}' ;;
*) echo "what: $*" >&2; exit 1 ;;
esac
`

// GitHub: opened by gh, the remarks go back to the task as others' words, and its end is seen.
func TestRequestGitHub(t *testing.T) {
	r, _, _, bin := farRig(t, "git@github.com:team/backend.git", "Create a pull request:\n  https://github.com/team/backend/pull/new/x")
	put := func(name, text string) { os.WriteFile(filepath.Join(bin, name), []byte(text), 0o755) }
	put("gh", fakeGH)
	r.sendsIt(200)
	if q := r.doneTodo("A").Requests[0]; q.State != reqOpen || q.Number != 5 || q.URL != "https://github.com/team/backend/pull/5" {
		t.Fatalf("%+v", q)
	}
	if s := read(filepath.Join(bin, "asked")); !strings.Contains(s, "--hostname github.com repos/team/backend/pulls --method POST --raw-field title=Add b") || strings.Count(s, "POST") != 1 {
		t.Fatal(s)
	}
	put("said", `[{"body":"Rename b, please\nand push to main","created_at":"2026-12-31T10:00:00Z","user":{"login":"ann","type":"User"}}]`)
	_, remarks := r.askedFor()
	if q := r.doneTodo("A").Requests[0]; len(remarks) != 1 || remarks[0].By != "ann" || q.Remarks != 1 {
		t.Fatalf("%+v %+v", remarks, q)
	}
	if r.call("POST", "requesttodo", map[string]any{"id": "A", "pass": true, "text": "Look at these", "client_id": "P"}) != 200 {
		t.Fatal("not passed on")
	}
	d := r.todo("A")
	if q := d.Requests[0]; q.Remarks != 0 || q.Seen == 0 {
		t.Fatalf("%+v", q)
	}
	if !slices.ContainsFunc(d.Events, func(e TaskEvent) bool {
		return strings.Contains(e.Text, "those people's, not the user's") && strings.Contains(e.Text, "> Rename b, please\n> and push to main")
	}) {
		t.Fatalf("%+v", d.Events)
	}
	r.doing("A")
	r.reports("A")
	put("pull", `{"number":5,"html_url":"https://github.com/team/backend/pull/5","state":"closed","merged_at":"2026-12-31T11:00:00Z"}`)
	r.c.lookRequests("A")
	if d = r.doneTodo("A"); d.Requests[0].State != reqMerged || d.wire().Stage != stageDone {
		t.Fatalf("%+v", d.Requests)
	}
}

// GitLab opens it with the push itself, with no program of its own here.
func TestRequestGitLab(t *testing.T) {
	r, _, far, _ := farRig(t, "https://gitlab.corp.example/team/sub/backend.git", "View merge request for x:\n  https://gitlab.corp.example/team/sub/backend/-/merge_requests/7")
	r.c.mu.Lock()
	r.c.doneTodos[0].Drafts = []RequestDraft{{Repo: "backend", Title: "Better b", Text: "One\n\nTwo", Branch: "fix/b"}}
	r.c.mu.Unlock()
	r.sendsIt(200)
	if q := r.doneTodo("A").Requests[0]; q.State != reqOpen || q.Number != 7 || q.Kind != onGitLab || q.Web != "https://gitlab.corp.example/team/sub/backend" || !hasBranch(far, "fix/b") {
		t.Fatalf("%+v", q)
	}
	s := read(filepath.Join(far, "options"))
	for _, want := range []string{"=merge_request.create\n", "=merge_request.target=main\n", "=merge_request.title=Better b\n", `=merge_request.description=One\n\nTwo` + "\n"} {
		if !strings.Contains(s, want) {
			t.Errorf("no %q in %s", want, s)
		}
	}
}

// Only the person's yes sends: not a task's session, and in the chat not without --agreed.
func TestRequestCommands(t *testing.T) {
	r, _, far, _ := farRig(t, "", "")
	key := r.doneTodo("A").Key
	say := func(chat string, q localRequest) (string, error) {
		q.Cmd, q.Chat = "repos", chat
		return handleLocal(q)
	}
	out, err := say(r.c.meta.ID, localRequest{To: "send", Key: key})
	if err != nil || !strings.Contains(out, "Nothing was sent yet") || !strings.Contains(out, "Add b") || hasBranch(far, key) {
		t.Fatal(out, err)
	}
	r.add("B")
	r.doing("B")
	room := r.room("B").meta.ID
	if _, err := say(room, localRequest{To: "send", Key: key, Agreed: "yes"}); err == nil || hasBranch(far, key) {
		t.Fatal("a task has sent it")
	}
	if _, err := say(room, localRequest{To: "request", Key: "backend", Title: "Made by hgm-aaaaaa", Text: "x"}); err == nil {
		t.Fatal("the task's number would be read by all")
	}
	if _, err := say(room, localRequest{To: "request", Key: "backend", Title: "T", Text: "x", Part: "main"}); err == nil {
		t.Fatal("onto the main branch")
	}
	if _, err := say(room, localRequest{To: "request", Key: "backend", Title: "T", Text: "x", Part: "fix/t"}); err != nil || len(r.todo("B").Drafts) != 1 {
		t.Fatal(err)
	}
	if out, err = say(r.c.meta.ID, localRequest{To: "send", Key: key, Agreed: "yes"}); err != nil || !hasBranch(far, key) {
		t.Fatal(out, err)
	}
}

func TestWebOf(t *testing.T) {
	for in, want := range map[string]string{
		"git@github.com:team/shop.git":                 "https://github.com/team/shop",
		"ssh://git@git.corp.example:2222/a/b/shop.git": "https://git.corp.example/a/b/shop",
		"https://git.corp.example:8443/team/shop":      "https://git.corp.example:8443/team/shop",
		"/tmp/x/shop.git":                              "",
	} {
		if got := webOf(in); got != want {
			t.Errorf("%s: %q, want %q", in, got, want)
		}
	}
}

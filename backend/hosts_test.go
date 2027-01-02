package main

import (
	"bytes"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// What's laid down for several computers and people (docs/hosts.md): projects' IDs, members, who did a task and where.

// freshHosts: neither file is there, before and after.
func freshHosts(t *testing.T) {
	t.Helper()
	forget := func() {
		os.Remove(projectIDsPath())
		os.Remove(membersPath())
		projectIDs.Lock()
		projectIDs.byKey = nil
		projectIDs.Unlock()
	}
	forget()
	t.Cleanup(forget)
}

// readAnew is what another start of the server finds.
func readAnew() {
	projectIDs.Lock()
	projectIDs.byKey = nil
	projectIDs.Unlock()
}

func TestProjectIDs(t *testing.T) {
	topicRig(t)
	freshHosts(t)
	toDelete(t, "ids-1")
	giveAllProjectIDs()
	id := projectID("one")
	if !projectIDRe.MatchString(id) || projectID("two") == id || projectID("") != "" || projectID(topicMark+"x") != "" {
		t.Fatal(id, projectID("two"))
	}
	for _, p := range listProjects() {
		if p.ProjectID != projectID(p.Name) || p.ProjectID == "" {
			t.Fatalf("%+v", p)
		}
	}
	if _, resp := callAPI(rpcRequest{Method: "GET", Path: "/api/chats"}); resp.([]wireRow)[0].ProjectID != id {
		t.Fatalf("%+v", resp)
	}
	if rows := storedTasks(); rows[0].wire("").ProjectID != projectID(rows[0].Project) {
		t.Fatal("the task's project")
	}
	readAnew()
	if projectID("one") != id {
		t.Fatal("another after a restart")
	}
	// Renamed, and asked for meanwhile under the new name.
	moved := projectID("uno")
	moveFolderState("one", "uno")
	if got := projectID("uno"); got != id || got == moved {
		t.Fatal(got)
	}
	if projectID("one") == id {
		t.Fatal("two projects with one ID")
	}
	moveFolderState("uno", "one")

	// Deleted: another folder of that name is another project. Back: the old one again.
	if status, resp := deleteChat("ids-1", true); status != 200 {
		t.Fatal(resp)
	}
	readAnew()
	os.Mkdir(filepath.Join(cfg.ProjectsDir, "one"), 0o755)
	if got := projectID("one"); got == id || got == "" {
		t.Fatal("the name's ID, not the project's", got)
	}
	os.Remove(filepath.Join(cfg.ProjectsDir, "one"))
	if c := restored(t, "ids-1"); projectID(c.folderKey()) != id || len(c.todos) != 1 {
		t.Fatal("came back as another")
	}
	readAnew()
	if projectID("one") != id {
		t.Fatal("on the disk it's another")
	}
}

// The old project's chat becomes a topic beside the new one's: the tasks go over, the ID doesn't.
func TestProjectIDBesideNewChat(t *testing.T) {
	topicRig(t)
	freshHosts(t)
	toDelete(t, "ids-2")
	old := projectID("one")
	deleteChat("ids-2", true)
	s, err := readChat(filepath.Join(deletedDir(), "ids-2.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := takeFromTrash(s.Meta.Deleted.folder(s.Meta.Deleted.Dir).To, filepath.Join(cfg.ProjectsDir, "renamed")); err != nil {
		t.Fatal(err)
	}
	if _, err := openProject("renamed"); err != nil {
		t.Fatal(err)
	}
	fresh := projectID("renamed")
	restored(t, "ids-2")
	if got := projectID("renamed"); got != fresh || got == old {
		t.Fatal(got, fresh, old)
	}
}

func TestProjectIDsDamaged(t *testing.T) {
	emptyState(t)
	freshHosts(t)
	giveProjectIDs("one", "two")
	one := projectID("one")
	if _, err := makeBackup("2026-12-24"); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []func(){
		func() { os.WriteFile(projectIDsPath(), []byte(`{"one":`), 0o600) },
		func() { os.WriteFile(projectIDsPath(), nil, 0o600) },
		func() { os.Remove(projectIDsPath()) },
	} {
		bad()
		readAnew()
		if got := projectID("one"); got != one {
			t.Fatalf("%q, want the copy's %q", got, one)
		}
	}
	// Can't be read: nothing is given out or written over it.
	os.Remove(projectIDsPath())
	os.Mkdir(projectIDsPath(), 0o700)
	readAnew()
	giveProjectIDs("three")
	if projectID("one") != "" || projectID("three") != "" {
		t.Fatal("made anew")
	}
	os.Remove(projectIDsPath())
	// A command beside the server only reads.
	readAnew()
	ownsState = false
	defer func() { ownsState = true }()
	if projectID("four") != "" || isFile(projectIDsPath()) {
		t.Fatal("a command gave one")
	}
}

// Killed as it goes over to IDs, at any moment: what's told once is the same at every start after.
func TestKilledWhileGivingIDs(t *testing.T) {
	if os.Getenv("LUNOKOD_KILL_CHILD") != "" {
		ownsState = true
		beginMembers()
		var keys []string
		for i := range 400 {
			keys = append(keys, "p"+strings.Repeat("x", i%40)+string(rune('a'+i%26)))
		}
		giveProjectIDs(keys...)
		os.Stdout.WriteString("said " + projectID("pa") + " " + ownerID() + "\n")
		return
	}
	dir := t.TempDir()
	told, killed := "", 0
	for round := range 24 {
		cmd := exec.Command(os.Args[0], "-test.run=^TestKilledWhileGivingIDs$")
		cmd.Env = append(os.Environ(), "LUNOKOD_KILL_CHILD=1", "LUNOKOD_STATE="+dir, "LUNOKOD_CONFIG="+filepath.Join(dir, "config.json"))
		var out bytes.Buffer
		cmd.Stdout = &out
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		if round < 20 {
			time.AfterFunc(time.Duration(4000+round*700)*time.Microsecond, func() { cmd.Process.Kill() })
		}
		if cmd.Wait() != nil {
			killed++
		}
		if _, s, ok := strings.Cut(out.String(), "said "); ok {
			s, _, _ = strings.Cut(s, "\n")
			if told != "" && s != told {
				t.Fatalf("round %d: %q, before %q", round, s, told)
			}
			told = s
		}
	}
	if f := strings.Fields(told); len(f) != 2 || !projectIDRe.MatchString(f[0]) {
		t.Fatalf("%q", told)
	}
	t.Logf("killed %d of 20", killed)
}

// ---- members ----

func writeMembers(t *testing.T, ms ...member) {
	t.Helper()
	if err := os.WriteFile(membersPath(), mustJSON(membersFile{ms}), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestMembers(t *testing.T) {
	emptyState(t)
	freshHosts(t)
	if !mayAll("any") || memberOf("any") != "" {
		t.Fatal("before the first start with them nobody is limited")
	}
	beginMembers()
	me := ownerID()
	if !strings.HasPrefix(me, memberIDPrefix) || !mayAll("phone") || memberOf("phone") != me {
		t.Fatal(me)
	}
	beginMembers()
	if ownerID() != me {
		t.Fatal("another owner after a restart")
	}
	owner := member{ID: me, Owner: true, Access: fullAccess}
	for access, want := range map[string]bool{
		`{"scope":"host"}`: true, `{ "scope": "host" }`: true,
		`{"scope":"projects","projects":["p-1"]}`: false, `{"scope":"host","projects":["p-1"]}`: false, `{"scope":"host","until":5}`: false,
		`{"scope":""}`: false, `{}`: false, `null`: false, `"host"`: false, `{"scope":"read"}`: false, `["host"]`: false,
	} {
		writeMembers(t, owner, member{ID: "m-2", Access: json.RawMessage(access), Devices: []string{"theirs"}})
		if mayAll("theirs") != want || !mayAll("mine") || memberOf("theirs") != "m-2" {
			t.Errorf("%s: %v", access, !want)
		}
	}
	os.WriteFile(membersPath(), []byte(`{"members":[{"id":"m-1","owner":true}]}`), 0o600)
	if mayAll("phone") {
		t.Error("no access said is full access")
	}
	writeMembers(t, owner, member{ID: "m-2", Access: fullAccess, Devices: []string{"a"}}, member{ID: "m-3", Access: fullAccess, Devices: []string{"a"}})
	if mayAll("a") || memberOf("a") != "" {
		t.Error("two people's device")
	}
	// Damaged: the copy's; with none, nobody is let in, and the file stays.
	writeMembers(t, owner, member{ID: "m-2", Access: json.RawMessage(`{"scope":"projects"}`), Devices: []string{"theirs"}})
	if _, err := makeBackup("2026-12-24"); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{`{"mem`, `{}`, `{"members":[]}`, ``} {
		os.WriteFile(membersPath(), []byte(bad), 0o600)
		if mayAll("mine") || mayAll("theirs") {
			t.Errorf("%q lets in", bad)
		}
		beginMembers()
		if !mayAll("mine") || mayAll("theirs") || ownerID() != me {
			t.Errorf("%q: not as the copy has it", bad)
		}
	}
	os.Remove(membersPath())
	beginMembers()
	if mayAll("theirs") || ownerID() != me {
		t.Error("gone: not from the copy")
	}
	os.RemoveAll(backupsDir())
	os.WriteFile(membersPath(), []byte(`{"mem`), 0o600)
	beginMembers()
	if b, _ := os.ReadFile(membersPath()); mayAll("mine") || string(b) != `{"mem` {
		t.Error("made anew over one that may have limited somebody")
	}
}

// A device whose access isn't full gets nothing, whichever way it asks; what it had open ends.
func TestLimitedDevice(t *testing.T) {
	d, way := directRig(t)
	freshHosts(t)
	beginMembers()
	code, err := newPairing(false)
	if err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(code.Link)
	macKey, _ := base64.RawURLEncoding.DecodeString(u.Query().Get("key"))
	secret, _ := base64.RawURLEncoding.DecodeString(u.Query().Get("secret"))
	phone, _ := ecdh.X25519().GenerateKey(rand.Reader)
	p := dialPhone(t, way, d.id.macID(), macKey, phone, secret)
	dev := loadDevices()[0]
	v := p.call(t, "GET", "/api/version", nil)["body"].(map[string]any)
	if v["host"] != d.id.macID() || v["member"] != ownerID() {
		t.Fatal(v["host"], v["member"])
	}
	_, body := listDevices(nil)
	if rows := body.(map[string]any)["devices"].([]deviceRow); rows[0].Member != ownerID() {
		t.Fatalf("%+v", rows)
	}
	setPushToken(dev.Key, "apple", "aa", "sandbox", "en")
	dev = loadDevices()[0]

	writeMembers(t, member{ID: "m-1", Owner: true, Access: fullAccess}, member{ID: "m-2", Access: json.RawMessage(`{"scope":"projects","projects":[]}`), Devices: []string{dev.ID}})
	for _, c := range [][2]string{{"GET", "/api/version"}, {"GET", "/api/projects"}, {"SUB", "/chats"}, {"SUB", "/notes"}, {"SUB", "/chats/x"}, {"POST", "/api/push"}, {"POST", "/api/uploads"}, {"POST", "/api/pairing"}, {"GET", "/api/secrets"}, {"PATCH", "/api/settings"}, {"POST", "/api/screen"}} {
		got := p.ask(t, c[0], c[1], map[string]any{})
		if b, _ := got["body"].(map[string]any); got["status"] != float64(403) || b["code"] != whyForbidden {
			t.Errorf("%v: %v", c, got)
		}
	}
	if _, _, err := sendPush(dev, pushNote{Title: "x"}); err == nil || err.Error() != errLimited {
		t.Error("a notification goes out:", err)
	}
	pc := &phoneChannel{phoneKey: dev.Key}
	allMuxes()[0].tunnelMessage(1, pc, []byte(`{"tun":1,"open":{"chat":"x","port":1}}`))
	pc.tuns.mu.Lock()
	if len(pc.tuns.all) != 0 {
		t.Error("a site is opened")
	}
	pc.tuns.mu.Unlock()
	dropGone()
	waitFor(t, "the connection to end", func() bool { return len(allMuxes()) == 0 })
	// It may come, hear why, and take itself off the list.
	p = dialPhone(t, way, d.id.macID(), macKey, phone, nil)
	if got := p.ask(t, "GET", "/api/chats", nil); got["status"] != float64(403) {
		t.Fatal(got)
	}
	if got := p.ask(t, "POST", "/api/unpair", nil); got["status"] != float64(200) || len(loadDevices()) != 0 {
		t.Fatal(got)
	}
}

func TestLimitedBrowser(t *testing.T) {
	d := webRig(t)
	freshHosts(t)
	beginMembers()
	word, _ := newWebTicket()
	b := newBrowser(t)
	if m := b.come(t, d, word, d.origin); m["t"] != "welcome" {
		t.Fatal(m)
	}
	if got := b.call(t, "GET", "/api/version", nil); got["status"] != float64(200) || got["body"].(map[string]any)["member"] != ownerID() {
		t.Fatal(got)
	}
	writeMembers(t, member{ID: "m-1", Owner: true, Access: fullAccess}, member{ID: "m-2", Access: json.RawMessage(`{"scope":"x"}`), Devices: []string{webRows()[0].ID}})
	for _, c := range [][2]string{{"GET", "/api/version"}, {"SUB", "/chats"}, {"GET", "/api/devices"}} {
		if got := b.call(t, c[0], c[1], map[string]any{}); got["status"] != float64(403) {
			t.Errorf("%v: %v", c, got)
		}
	}
}

// ---- who and where ----

func TestSignedBy(t *testing.T) {
	for body, want := range map[string]string{
		`{}`: "m-1", ` {"text":"a"} `: "m-1", `{"by_member":"m-9"}`: "m-1", `{"text":"}","BY_MEMBER":"m-9"}`: "m-1", `null`: "", ``: "", `{"text":`: "",
	} {
		var in messageIn
		json.Unmarshal(signedBy(json.RawMessage(body), "m-1"), &in)
		if in.Member != want {
			t.Errorf("%s: %q", body, in.Member)
		}
	}
	var in messageIn
	if json.Unmarshal(signedBy(json.RawMessage(`{"by_member":"m-9","text":"a"}`), ""), &in); in.Member != "" || in.Text != "a" {
		t.Errorf("who can't be told is who they say: %+v", in)
	}
}

func TestWhoAndWhere(t *testing.T) {
	topicRig(t)
	freshHosts(t)
	beginMembers()
	loadIdentity()
	me := ownerID()
	key := bytes.Repeat([]byte{7}, 32)
	dev, err := addDevice("phone", "iphone", key)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { takeOff(dev.ID, false) })
	c := toDelete(t, "who-1")
	c.autoMu.Lock() // an answered task would go on: nothing starts here
	defer c.autoMu.Unlock()
	c.mu.Lock()
	c.todos[0].Skipped = "Which?"
	c.mu.Unlock()
	post := func(path string, body map[string]any) {
		t.Helper()
		if status, resp := callAPI(rpcRequest{Method: "POST", Path: "/api/chats/who-1/" + path, Body: mustJSON(body), from: key}); status != 200 {
			t.Fatal(path, status, resp)
		}
	}
	post("todos", map[string]any{"text": "new", "client_id": "t-new", "auto": false, "by_member": "m-other"})
	post("answertodo", map[string]any{"id": "t-open-who-1", "text": "the first", "client_id": "a-1"})
	c.mu.Lock()
	defer c.mu.Unlock()
	if x := c.anyTask("t-new"); x.Member != me {
		t.Errorf("who set it: %q", x.Member)
	}
	x := c.anyTask("t-open-who-1")
	if x.Member != "" {
		t.Error("made up for an old one")
	}
	i := slices.IndexFunc(x.Events, func(e TaskEvent) bool { return e.Kind == evAnswered })
	if i < 0 || x.Events[i].By == nil || x.Events[i].By.Member != me || x.Events[i].By.Kind != auUser {
		t.Fatalf("who answered: %+v", x.Events)
	}
	x.Runs = []TaskRun{{Started: 1, Ended: 2}}
	x.runStart(nil)
	c.saveTasks()
	data, _ := os.ReadFile(taskFile(x.Key))
	var kept storedTask
	json.Unmarshal(data, &kept)
	if r := kept.Runs; len(r) != 2 || r[0].Host+r[0].Member != "" || r[1].Member != me || r[1].Host != hostID() || len(hostID()) != 32 {
		t.Fatalf("%+v", r)
	}

	// The agent files a task for what the user wrote; of a turn that began with others' words nobody is named.
	c.put(&Item{ID: "u-w1", Kind: "user", Text: "do it", State: "sent", Member: me})
	if c.turnMember() != me {
		t.Error("whose words")
	}
	if _, err := c.claudeAdds(localRequest{Text: "filed", Title: "Filed", Hold: true}, "chat"); err != nil {
		t.Fatal(err)
	}
	if x := c.todos[len(c.todos)-1]; x.Member != me {
		t.Errorf("%+v", x)
	}
	if _, err := c.claudeAdds(localRequest{Text: "found", Title: "Found", Hold: true}, "claude"); err != nil {
		t.Fatal(err)
	}
	if x := c.todos[len(c.todos)-1]; x.Member != "" {
		t.Error("what an agent found was set by somebody")
	}
	c.put(&Item{ID: "u-w2", Kind: "user", Text: "and that", State: "sent", Member: "m-2"})
	if c.turnMember() != "" {
		t.Error("two people's words are one's")
	}
	c.todos = nil
	c.setAuto(func(a *Auto) { a.Jobs = nil })
}

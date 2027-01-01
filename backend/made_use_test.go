package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func (r *madeRig) running(id, name string, made time.Time, ports string) {
	r.has["container "+id] = fmt.Sprintf("%s\t/%s\t%s\t%s\t\t\ttrue\t0001-01-01T00:00:00Z\t%s", id, name, iso(made), iso(made), ports)
}

func (r *madeRig) volume(name string) { r.has["volume "+name] = name + "\t" + iso(time.Now()) + "\t" }

// begins notes the things as made by a task that is over then, and long quiet.
func (r *madeRig) begins(things ...MadeThing) {
	r.t.Helper()
	if err := r.notes(true, things...); err != nil {
		r.t.Fatal(err)
	}
	r.over()
	r.room.mu.Lock()
	r.room.lastUse = time.Now().Add(-time.Hour)
	r.room.mu.Unlock()
}

func (r *madeRig) at(later time.Duration, states, cmds string) {
	r.t.Helper()
	tidyMade(time.Now().Add(later))
	if s, c := r.states(), strings.Join(r.cmds, ", "); s != states || c != cmds {
		r.t.Fatalf("after %v: %s; %s\nnot %s; %s", later, s, c, states, cmds)
	}
}

func dockerThing(kind, id string) MadeThing { return MadeThing{Kind: kind, ID: id, Host: testHost} }

const (
	aDay  = scratchIdle + time.Hour
	aWeek = aDay + scratchLong + time.Hour
)

// The container somebody goes on with keeps its volume, network and image, also once it's gone: docker compose down.
func TestMadeVolumeUsed(t *testing.T) {
	r := newMadeRig(t)
	now := time.Now()
	r.running("c1", "one", now, "")
	r.volume("data")
	r.has["network n1"] = "n1\tnet\t" + iso(now) + "\t"
	r.has["image shop:latest"] = "sha256:aaa\t" + iso(now)
	on := "c1"
	r.on = func(string) string { return on }
	r.begins(dockerThing(mkContainer, "c1"), dockerThing(mkVolume, "data"), dockerThing(mkNetwork, "n1"), dockerThing(mkImage, "shop:latest"))
	r.at(time.Hour, "c1: data: n1: shop:latest:", "")
	r.container("c1", "one", now, now.Add(3*time.Hour)) // started again
	r.at(4*time.Hour, "c1:used data:used n1:used shop:latest:used", "")
	on = ""
	r.at(aWeek, "c1:used data:used n1:used shop:latest:used", "")
}

// Somebody has taken the task's container away after it: between two looks they may have gone on with the volume.
func TestMadeVolumeDown(t *testing.T) {
	r := newMadeRig(t)
	r.running("c1", "one", time.Now(), "")
	r.volume("data")
	on := "c1"
	r.on = func(string) string { return on }
	r.begins(dockerThing(mkContainer, "c1"), dockerThing(mkVolume, "data"))
	delete(r.has, "container c1")
	on = ""
	r.at(aDay, "c1:gone data:used", "")
}

// One nobody has started again: turned off after a day, gone after a week more, its volume with it. Started again, both stay.
func TestMadeRunning(t *testing.T) {
	for _, again := range []bool{false, true} {
		r := newMadeRig(t)
		r.running("c1", "one", time.Now(), "")
		r.volume("data")
		r.on = func(string) string {
			if r.has["container c1"] != "" {
				return "c1"
			}
			return ""
		}
		r.begins(dockerThing(mkContainer, "c1"), dockerThing(mkVolume, "data"))
		r.at(aDay, "c1: data:", "stop c1")
		r.at(aDay+scratchLong-time.Hour, "c1: data:", "stop c1")
		if s := madeText(r.anyTodo("a").Made); !strings.Contains(s, "turned off by the app") {
			t.Error(s)
		}
		if again {
			r.container("c1", "one", time.Now(), time.Now().Add(aDay+time.Hour))
			r.at(aWeek, "c1:used data:used", "stop c1")
		} else {
			r.at(aWeek, "c1:removed data:removed", "stop c1, container c1, volume data")
		}
		madeSoon.Wait()
	}
}

// Somebody is in it, or connected to it, when it's about to be turned off.
func TestMadeAtWork(t *testing.T) {
	was, run := madeProcesses, ""
	t.Cleanup(func() { madeProcesses = was })
	for _, x := range []struct {
		cmd, lsof string
		stays     bool
	}{
		{"docker exec -it one psql", "", true},
		{"docker exec -it another-one psql", "", false},
		{"vim one exec", "p1\nn127.0.0.1:5000->127.0.0.1:5432", true},
		{"docker ps", "p1\nn10.0.0.2:5000->1.2.3.4:5432", false}, // the same port of a server elsewhere
	} {
		r := newMadeRig(t)
		fake := madeRun
		madeRun = func(limit time.Duration, env []string, name string, args ...string) (string, error) {
			if name == "lsof" {
				run = strings.Join(args, " ")
				return x.lsof, nil
			}
			return fake(limit, env, name, args...)
		}
		madeProcesses = func() []process { return []process{{pid: 5, cmd: x.cmd}} }
		r.running("c1", "one", time.Now(), "5432 ")
		r.begins(dockerThing(mkContainer, "c1"))
		if x.stays {
			r.at(aDay, "c1:used", "")
		} else if r.at(aDay, "c1:", "stop c1"); !strings.Contains(run, "-iTCP:5432 ") {
			t.Error(run)
		}
	}
}

// A task in another copy that has begun and isn't done, working or waiting for an answer, speaks of it.
func TestMadeSpokenOf(t *testing.T) {
	r := newMadeRig(t)
	r.container("c1", "shop-db", time.Now(), time.Now())
	r.begins(dockerThing(mkContainer, "c1"))
	other := newChat(ChatMeta{ID: newUUID(), Of: r.c.meta.ID, Copy: 7})
	other.items = []*Item{{ID: "i1", Kind: "tool", Input: []byte(`{"command":"docker start shop-db-2"}`)}}
	chatsMu.Lock()
	rooms[other.meta.ID] = other
	chatsMu.Unlock()
	r.c.mu.Lock()
	r.c.todos = append(r.c.todos, Todo{ID: "next", Room: other.meta.ID, Skipped: "which?"})
	r.c.mu.Unlock()
	if m := r.anyTodo("a").Made[0]; r.c.spokenOf(m, "") {
		t.Fatal("that's another one")
	}
	other.mu.Lock()
	other.items = append(other.items, &Item{ID: "i2", Kind: "tool", Result: "c1ffee\tshop-db\tUp 2 hours"})
	other.mu.Unlock()
	r.at(aWeek, "c1:", "")
	r.c.mu.Lock()
	r.c.todos = r.c.todos[:len(r.c.todos)-1]
	r.c.mu.Unlock()
	r.at(aWeek, "c1:removed", "container c1")
}

func TestNamesIt(t *testing.T) {
	for _, x := range []struct {
		s, w string
		is   bool
	}{{"up web-db now", "web-db", true}, {"web-db-2 web-db", "web-db", true}, {"my-web-db", "web-db", false}, {`{"c":"cd x\nweb up"}`, "web", true}, {"", "web", false}, {"webs", "web", false}} {
		if namesIt(x.s, x.w) != x.is {
			t.Error(x)
		}
	}
}

// tart and lima: one that's on is turned off and goes a week later; one that has run after the task, seen or by its disk, stays.
func TestMadeMachines(t *testing.T) {
	type step struct {
		later       time.Duration
		on          bool
		disk        time.Duration // written, from now
		state, cmds string
	}
	for _, tool := range []string{"tart", "limactl"} {
		for name, steps := range map[string][]step{
			"left on":          {{0, true, 0, "", ""}, {aDay, true, aDay, "", "stop"}, {aDay + time.Hour, false, aDay, "", "stop"}, {aWeek, false, aDay, "removed", "stop delete"}},
			"left off":         {{0, false, 0, "", ""}, {aDay, false, 0, "removed", "delete"}},
			"started":          {{0, false, 0, "", ""}, {3 * time.Hour, true, 0, "used", ""}},
			"ran in between":   {{0, false, 0, "", ""}, {3 * time.Hour, false, 2 * time.Hour, "used", ""}},
			"started again":    {{0, true, 0, "", ""}, {aDay, true, aDay, "", "stop"}, {aDay + 4*time.Hour, false, aDay + 2*time.Hour, "used", "stop"}},
			"turned off since": {{0, true, 0, "", ""}, {3 * time.Hour, false, 0, "used", ""}},
		} {
			t.Run(tool+" "+name, func(t *testing.T) {
				r := newMadeRig(t)
				home := t.TempDir()
				dir := filepath.Join(home, "vms", "lab")
				disk := filepath.Join(dir, "disk.img")
				write(t, disk, "x")
				on := steps[0].on
				madeRun = func(_ time.Duration, env []string, name string, args ...string) (string, error) {
					if name != tool || len(env) != 1 || !strings.HasSuffix(env[0], "_HOME="+map[string]string{"tart": home, "limactl": filepath.Dir(dir)}[tool]) {
						return "", errors.New("not " + name)
					}
					switch args[0] {
					case "list":
						if tool == "tart" {
							return fmt.Sprintf(`[{"Name":"lab","Source":"OCI","Running":true},{"Name":"lab","Source":"local","Running":%v,"Size":3}]`, on), nil
						}
						return `{"name":"other","status":"Running"}` + "\n" + `{"name":"lab","status":"` + map[bool]string{true: "Running", false: "Stopped"}[on] + `"}`, nil
					case "delete":
						os.RemoveAll(dir)
					}
					if args[len(args)-1] != "lab" {
						t.Error(args)
					}
					if args[0] != "stop" || on { // remove stops it for safety's sake
						r.cmds = append(r.cmds, args[0])
					}
					on = on && args[0] != "stop"
					return "", nil
				}
				r.begins(MadeThing{Kind: mkVM, Tool: tool, ID: dir})
				for _, s := range steps {
					on = s.on
					wrote := time.Now().Add(s.disk)
					os.Chtimes(disk, wrote, wrote)
					r.at(s.later, dir+":"+s.state, strings.ReplaceAll(s.cmds, " ", ", "))
				}
			})
		}
	}
}

// What only a copy has isn't deleted with it: moved aside, but for what tools make again.
func TestOldCopyKeepsRest(t *testing.T) {
	r, main := twoRig(t)
	r.add("A")
	r.doing("A")
	write(t, filepath.Join(main, ".gitignore"), ".env\nbuild/\nlab/\nnode_modules/\n.venv/\n*.bin\n")
	write(t, filepath.Join(main, "package.json"), "{}")
	write(t, filepath.Join(main, "android", "build.gradle.kts"), "")
	write(t, filepath.Join(main, "requirements.txt"), "")
	gitRun(t, main, "add", "-A")
	gitRun(t, main, "commit", "-qm", "names")
	dir := workIn(t, main, 2, "hgm-bbbbbb").Dir
	big := strings.Repeat("x", bringMost+1)
	for _, f := range []string{"lab/deep/data.db", "build/out", "android/build/a.apk", "node_modules/a/index.js", ".venv/pyvenv.cfg", "same.bin", "own.bin", "clone/.git/x", ".claude/worktrees/w/half.txt"} {
		write(t, filepath.Join(dir, f), big)
	}
	write(t, filepath.Join(main, "same.bin"), big)
	os.RemoveAll(filepath.Join(dir, "clone"))
	gitRun(t, main, "init", "-q", filepath.Join(dir, "clone"))
	named(t, filepath.Join(dir, "clone"))
	write(t, filepath.Join(dir, "clone", "a.txt"), "a")
	gitRun(t, filepath.Join(dir, "clone"), "add", "-A")
	gitRun(t, filepath.Join(dir, "clone"), "commit", "-qm", "a")
	os.MkdirAll(filepath.Join(dir, "sub", "lab", "empty"), 0o755)
	waitFor(t, "it's dropped", func() bool { // one that a program is at stays till the next look: git's own, left behind by the commits above
		r.c.dropOldCopies(time.Now().Add(2 * copyIdle))
		return !there(dir)
	})
	was, _ := filepath.Glob(filepath.Join(keptDir(main), "was", "*"))
	if len(was) != 1 {
		t.Fatal(was)
	}
	for f, stays := range map[string]bool{"lab/deep/data.db": true, "build/out": true, "own.bin": true, "clone/a.txt": true, "clone/.git/HEAD": true, ".claude/worktrees/w/half.txt": true,
		"same.bin": false, "android/build": false, "node_modules": false, ".venv": false, "sub": false} {
		if there(filepath.Join(was[0], f)) != stays {
			t.Errorf("%s: kept is not %v", f, stays)
		}
	}
	os.Chmod(filepath.Join(was[0], "lab", "deep"), 0o500) // nobody may write there
	dropOldKept(main, time.Now().Add(100*24*time.Hour))
	if there(was[0]) {
		t.Error("kept for good")
	}
}

func TestMultipassBoots(t *testing.T) {
	is := madeRun
	t.Cleanup(func() { madeRun = is })
	since := time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)
	const last = " 0 bbb Wed 2026-12-30 10:00:00 UTC Wed 2026-12-30 10:01:00 UTC"
	for _, x := range []struct{ boots, state string }{
		{"IDX BOOT ID FIRST ENTRY LAST ENTRY\n-1 aaa Sat 2026-12-19 10:00:00 UTC Sat 2026-12-19 11:00:00 UTC\n" + last, ""},
		{"-1 aaa Sat 2026-12-19 10:00:00 UTC—Mon 2026-12-21 11:00:00 UTC\n" + last, madeUsed},
		{last, madeUnsure},
		{"", madeUnsure},
	} {
		var did []string
		madeRun = func(_ time.Duration, _ []string, name string, args ...string) (string, error) {
			did = append(did, args[0])
			switch args[0] {
			case "list":
				return `{"list":[{"name":"lab","state":"Running","ipv4":["10.0.0.5"]}]}`, nil
			case "-T":
				return "10.0.0.5 ssh-ed25519 KEY", nil
			case "exec":
				return x.boots, nil
			}
			return "", nil
		}
		if s := (MadeThing{Kind: mkVM, Tool: "multipass", ID: "lab", Mark: "KEY"}).wakeMultipass(since); s != x.state || slices.Contains(did, "stop") != (s != "") {
			t.Errorf("%q, not %q: %v", s, x.state, did)
		}
	}
}

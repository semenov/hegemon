package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

const plistOfXcode = `<?xml version="1.0"?><plist><dict><key>WorkspacePath</key><string>/x/App.xcodeproj</string></dict></plist>`

// buildRig makes the project one with a build of cargo's.
func buildRig(t *testing.T, main string) {
	t.Helper()
	t.Cleanup(func() { clear(buildsGone); clear(buildsSaid) })
	old := diskFree
	t.Cleanup(func() { diskFree = old })
	diskFree = func(string) int64 { return 1 << 40 }
	write(t, filepath.Join(main, ".gitignore"), ".env\nbuild/\n*.log\ntarget\nnode_modules\n.build\nlab/\n")
	commit(t, main, "Cargo.toml", "[package]\n", "cargo")
}

func cargoBuilt(t *testing.T, dir string) (prog string) {
	t.Helper()
	target := filepath.Join(dir, "target")
	write(t, filepath.Join(target, "CACHEDIR.TAG"), cacheTag+"\n")
	for _, f := range []string{"debug/.fingerprint/a/x", "debug/deps/a.o", "debug/incremental/a/x", "debug/.cargo-lock", "debug/app", "debug/app.d", "debug/libapp.rlib", "debug/libapp.d",
		"aarch64-apple-ios/release/.fingerprint/a", "aarch64-apple-ios/release/deps/b.o",
		"debug/measured/one.json", "debug/result.json", "vm/run.sh", "vm/idle.log", "criterion/base.json"} {
		write(t, filepath.Join(target, f), "x")
	}
	return filepath.Join(target, "debug", "app")
}

func isCleared(t *testing.T, dir string) bool {
	t.Helper()
	target := filepath.Join(dir, "target")
	for _, f := range []string{"debug/measured/one.json", "debug/result.json", "vm/run.sh", "vm/idle.log", "criterion/base.json"} {
		if !there(filepath.Join(target, f)) {
			t.Fatal("not cargo's, and gone: " + f)
		}
	}
	return !there(filepath.Join(target, "debug", "deps"))
}

// What's on the list is found, and nothing beside it.
func TestBuildsFound(t *testing.T) {
	main := gitRig(t)
	buildRig(t, main)
	commit(t, main, "web/package.json", "{}", "web")
	commit(t, main, "web/package-lock.json", "{}", "lock")
	commit(t, main, "loose/package.json", "{}", "no lock")
	commit(t, main, "swift/Package.swift", "//", "swift")
	dir := workIn(t, main, 1, "hgm-aaaaaa").Dir
	cargoBuilt(t, dir)
	for _, f := range []string{"web/node_modules/a/index.js", "loose/node_modules/a/index.js", "swift/.build/checkouts/a/x", "swift/.build/arm64-apple-macosx/debug/x", "swift/.build/mine/notes.txt",
		"ios/build/sim/Build/Products/x", "ios/build/sim/ModuleCache.noindex/x", "ios/build/sim/Logs/Test/run.xcresult", "ios/build/notes.json",
		"other/build/Build/x", "lab/target/CACHEDIR.TAG", "lab/state/base.db", "sub/target/debug/.fingerprint/x"} {
		write(t, filepath.Join(dir, f), "x")
	}
	write(t, filepath.Join(dir, "ios/build/sim/info.plist"), plistOfXcode)
	// Files of git's in a folder of that name.
	write(t, filepath.Join(dir, "kept/target/CACHEDIR.TAG"), cacheTag)
	write(t, filepath.Join(dir, "kept/target/debug/.fingerprint/x"), "x")
	write(t, filepath.Join(dir, "kept/target/debug/deps/x"), "x")
	gitRun(t, dir, "add", "-f", "kept/target/debug/deps/x")
	// A link out of the copy.
	out := t.TempDir()
	write(t, filepath.Join(out, "CACHEDIR.TAG"), cacheTag)
	write(t, filepath.Join(out, "debug/.fingerprint/x"), "x")
	os.MkdirAll(filepath.Join(dir, "linked"), 0o755)
	os.Symlink(out, filepath.Join(dir, "linked", "target"))

	var got []string
	for _, b := range buildsIn(dir) {
		for _, p := range b.Parts {
			rel, _ := filepath.Rel(dir, p)
			got = append(got, rel)
		}
	}
	slices.Sort(got)
	want := []string{
		"ios/build/sim/Build", "ios/build/sim/ModuleCache.noindex",
		"swift/.build/arm64-apple-macosx", "swift/.build/checkouts",
		"target/aarch64-apple-ios/release/.fingerprint", "target/aarch64-apple-ios/release/deps",
		"target/debug/.cargo-lock", "target/debug/.fingerprint", "target/debug/app", "target/debug/app.d", "target/debug/deps", "target/debug/incremental", "target/debug/libapp.d", "target/debug/libapp.rlib",
		"web/node_modules",
	}
	if computerKind != "mac" {
		want = want[2:] // no Xcode there
	}
	if !slices.Equal(got, want) {
		t.Fatalf("got  %s\nwant %s", strings.Join(got, "\n     "), strings.Join(want, "\n     "))
	}
}

// A copy no task is in loses its build after some hours, sooner with little room; one in use doesn't.
func TestBuildsGo(t *testing.T) {
	r, main := twoRig(t)
	buildRig(t, main)
	r.add("A")
	r.doing("A")
	busy, free := copyDir(main, 1), workIn(t, main, 2, "hgm-bbbbbb").Dir
	cargoBuilt(t, busy)
	cargoBuilt(t, free)
	write(t, filepath.Join(free, "half.txt"), "half\n")
	now := time.Now()
	r.c.dropBuilds(now.Add(buildIdle - time.Minute))
	if isCleared(t, free) {
		t.Fatal("too early")
	}
	diskFree = func(string) int64 { return buildRoom - 1 }
	r.c.dropBuilds(now.Add(buildShort - time.Minute))
	if isCleared(t, free) {
		t.Fatal("too early, with little room too")
	}
	r.c.dropBuilds(now.Add(buildShort + time.Minute))
	if !isCleared(t, free) || isCleared(t, busy) {
		t.Fatal("with little room: the free one stays, or the busy one went")
	}
	if read(filepath.Join(free, "half.txt")) != "half\n" || read(filepath.Join(free, ".env")) != "KEY=1\n" || gitBranch(free) != "hgm-bbbbbb" {
		t.Fatal("more than the build is gone")
	}
	if there(goneDir(main)) {
		t.Fatal("moved, and not deleted")
	}
	// Used and built again, it's cleared again, with enough room after the usual time.
	diskFree = func(string) int64 { return 1 << 40 }
	workIn(t, main, 2, "hgm-bbbbbb")
	cargoBuilt(t, free)
	r.c.dropBuilds(time.Now().Add(buildIdle + time.Minute))
	if !isCleared(t, free) {
		t.Fatal("not a second time")
	}
}

// The time counts from the end of the task, not from its start.
func TestBuildsCountFromTheEnd(t *testing.T) {
	r, main := twoRig(t)
	buildRig(t, main)
	r.add("A")
	r.doing("A")
	old := time.Now().Add(-2 * buildIdle)
	os.Chtimes(copyUsed(copyDir(main, 1)), old, old)
	r.c.dropBuilds(time.Now())
	if st, _ := os.Stat(copyUsed(copyDir(main, 1))); time.Since(st.ModTime()) > time.Minute {
		t.Fatal("it looks unused while a task is in it")
	}
}

// Copies of tasks that wait: for a command of theirs, for the user's answer.
func TestBuildsOfWaiting(t *testing.T) {
	r, main := longRig(t, "A", "B")
	buildRig(t, main)
	r.run("A", "sleep 60", false)
	r.mustSay("A", "wait", "", "Noted")
	r.idle("A")
	r.doing("B")
	r.reportIn("B", "blocked", "Red or blue?")
	waitFor(t, "B is over", func() bool { return !r.todo("B").Running })
	for _, n := range []int{1, 2} {
		cargoBuilt(t, copyDir(main, n))
	}
	r.c.dropBuilds(time.Now().Add(10 * buildIdle))
	for _, n := range []int{1, 2} {
		if isCleared(t, copyDir(main, n)) {
			t.Fatal("cleared, though its task waits:", n)
		}
	}
}

// The program of the next test.
func TestBuildsProgram(t *testing.T) {
	if os.Getenv("LUNOKOD_BUILDS_PROGRAM") == "" {
		t.Skip("run by TestBuildsInUse")
	}
	fmt.Println("up")
	io.Copy(io.Discard, os.Stdin)
}

// A program nobody waits for keeps the build it works from; one beside it doesn't.
func TestBuildsInUse(t *testing.T) {
	r, main := twoRig(t)
	buildRig(t, main)
	free := workIn(t, main, 1, "hgm-bbbbbb").Dir
	prog := cargoBuilt(t, free)
	self, _ := os.Executable()
	late := time.Now().Add(buildIdle + time.Minute)
	start := func(dir, name string, args ...string) (stop func()) {
		cmd := exec.Command(name, args...)
		cmd.Dir, cmd.Env = dir, append(os.Environ(), "LUNOKOD_BUILDS_PROGRAM=1")
		in, _ := cmd.StdinPipe()
		out, _ := cmd.StdoutPipe()
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		if b := make([]byte, 1); true {
			io.ReadFull(out, b) // it's up
		}
		return func() { in.Close(); io.Copy(io.Discard, out); cmd.Wait() }
	}
	os.Remove(prog)
	if err := copyTree(self, prog); err != nil {
		t.Fatal(err)
	}
	for _, x := range []struct {
		what, dir, name string
		args            []string
	}{
		{"run from it", t.TempDir(), prog, []string{"-test.run", "^TestBuildsProgram$"}},
		{"working in it", filepath.Join(free, "target", "debug", "deps"), "/bin/sh", []string{"-c", "echo up; cat"}},
		{"started above it", free, "/bin/sh", []string{"-c", "echo up; cat"}},
		{"holding a file of it", t.TempDir(), "/bin/sh", []string{"-c", `exec 5<"$0"; echo up; cat`, filepath.Join(free, "target", "debug", "deps", "a.o")}},
	} {
		stop := start(x.dir, x.name, x.args...)
		r.c.dropBuilds(late)
		gone := isCleared(t, free)
		stop()
		if gone {
			t.Fatal("gone under a program " + x.what)
		}
	}
	stop := start(filepath.Join(free, "target", "vm"), "/bin/sh", "-c", "echo up; cat")
	defer stop()
	r.c.dropBuilds(late)
	if !isCleared(t, free) {
		t.Fatal("a program in the folder beside it keeps it")
	}
}

func TestBuildsPrograms(t *testing.T) {
	ps := readLsof([]byte("p10\nccom.apple.Virtualization.Virtua\nfcwd\nn/\nftxt\nn/System/vm\nf7\nn/c/one-1/target/debug/deps/a.o\n" +
		"p11\ncDTServiceHub\nfcwd\nn/c/one-1\np12\ncnode\nfcwd\nn/c/one-1/web\nf3\nn->0x12\n"))
	if len(ps) != 3 || ps[2].Cwd != "/c/one-1/web" || len(ps[2].Files) != 0 || len(ps[0].Files) != 2 {
		t.Fatalf("%+v", ps)
	}
	for _, x := range []struct {
		p    int
		root string
		want bool
	}{{0, "/c/one-1/target/debug", false}, {1, "/c/one-1/target/debug", false}, {2, "/c/one-1/target/debug", false}, {2, "/c/one-1/web/node_modules", true}, {2, "/c/one-1/website", false}} {
		if ps[x.p].worksIn("/c/one-1", x.root) != x.want {
			t.Fatal(x)
		}
	}
	// The whole copy: Docker's open files and the folder of Xcode's service don't keep it, a dev server does.
	for i, want := range []bool{false, false, true} {
		if ps[i].worksInCopy("/c/one-1") != want || ps[i].worksInCopy("/c/one") {
			t.Fatal(ps[i])
		}
	}
	dir, _ := filepath.EvalSymlinks(t.TempDir())
	dir = filepath.Join(dir, "Проект й")
	os.MkdirAll(dir, 0o755)
	cmd := exec.Command("/bin/sh", "-c", "cat")
	cmd.Dir = dir
	in, _ := cmd.StdinPipe()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { in.Close(); cmd.Wait() }()
	real, err := programs()
	if at := slices.IndexFunc(real, func(p procFiles) bool { return p.Pid == cmd.Process.Pid }); err != nil || at < 0 || real[at].Cwd != dir || !strings.Contains(real[at].Args, "cat") {
		t.Fatalf("%v %d", err, at)
	}
}

// What would go from real copies, with nothing deleted: LUNOKOD_BUILDS_OF=~/.lunokod/copies tools/go.sh test -run TestBuildsDry -v
// (every copy: which ones tasks are in isn't known here).
func TestBuildsDry(t *testing.T) {
	root := os.Getenv("LUNOKOD_BUILDS_OF")
	if root == "" {
		t.Skip("LUNOKOD_BUILDS_OF isn't set")
	}
	procs, err := programs()
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range subfolders(root) {
		if !there(filepath.Join(dir, ".git")) {
			continue
		}
		fmt.Printf("== %s, on %q\n", filepath.Base(dir), gitBranch(dir))
		if st, err := os.Stat(copyUsed(dir)); err == nil {
			fmt.Printf("   used %s ago\n", time.Since(st.ModTime()).Round(time.Minute))
		}
		if why := copyNeeded(dir, func() ([]procFiles, error) { return procs, nil }); why != "" {
			fmt.Printf("   the copy stays: %s\n", why)
		}
		for _, b := range buildsIn(dir) {
			size, names := int64(0), []string{}
			for _, p := range b.Parts {
				size += ownSize(p)
				names = append(names, filepath.Base(p))
			}
			rel, _ := filepath.Rel(dir, b.Root)
			why := ""
			for _, p := range procs {
				if p.worksIn(dir, b.Root) {
					why += fmt.Sprintf(" [stays: %d %s]", p.Pid, p.Name)
				}
			}
			fmt.Printf("   %6d MB  %s: %s%s\n", size>>20, rel, clip(strings.Join(names, " "), 300), why)
		}
	}
}

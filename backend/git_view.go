package main

// Git that only looks runs nothing the repository itself names (hgm-ctg3pz; docs/devices.md, What agents can't get).
//
// Git carries out commands written in a repository's own settings: filters, fsmonitor, hooks, textconv, gpg.program, sshCommand. An agent in
// a sandbox can make a repository deeper in the project, with any settings (the sandboxes close only the project's own .git), and the server's
// git runs outside of the sandbox. So where the server only looks, git doesn't read those settings at all: it's given a folder of ours in
// place of the repository's common one (GIT_COMMON_DIR), with links to its objects and refs, no hooks, and settings with only what's named in
// readsOnly. Not by -c for each found: the names of filters are anybody's, and the settings could change between our look and git's.
// The user's own settings (~/.gitconfig) hold as always, git-lfs in them too.

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
)

// readsOnly are the settings of a repository that say how its files are read, and run nothing.
var readsOnly = map[string]bool{
	"core.repositoryformatversion": true, "extensions.objectformat": true, "extensions.compatobjectformat": true, "extensions.refstorage": true,
	"extensions.relativeworktrees": true, "extensions.preciousobjects": true, "extensions.noop": true,
	"core.filemode": true, "core.ignorecase": true, "core.precomposeunicode": true, "core.symlinks": true, "core.trustctime": true, "core.checkstat": true,
	"core.autocrlf": true, "core.eol": true, "core.safecrlf": true, "core.checkroundtripencoding": true, "core.bigfilethreshold": true,
	"core.excludesfile": true, "core.attributesfile": true, "core.sparsecheckout": true, "core.sparsecheckoutcone": true, "index.sparse": true,
}

// lfsFilter is what `git lfs install --local` writes: the user's own program, to the letter, and nothing else under its name.
var lfsFilter = map[string]string{
	"filter.lfs.clean": "git-lfs clean -- %f", "filter.lfs.smudge": "git-lfs smudge -- %f", "filter.lfs.process": "git-lfs filter-process", "filter.lfs.required": "true",
}

const gitSettingsMost = 1 << 20

// plainFile reads a small file, and never waits for one that's a pipe.
func plainFile(path string) ([]byte, error) {
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if st, err := f.Stat(); err != nil || !st.Mode().IsRegular() || st.Size() > gitSettingsMost {
		return nil, errors.New(path + " isn't an ordinary small file")
	}
	return io.ReadAll(io.LimitReader(f, gitSettingsMost))
}

// gitFolders finds the repository the folder is in: its top, its git folder, and the one it shares with its worktrees.
func gitFolders(dir string) (top, own, common string, err error) {
	if top, err = filepath.Abs(dir); err != nil {
		return "", "", "", err
	}
	top = realPath(top)
	for !there(filepath.Join(top, ".git")) {
		up := filepath.Dir(top)
		if up == top {
			return "", "", "", errors.New("no repository")
		}
		top = up
	}
	own = filepath.Join(top, ".git")
	if !isDir(own) {
		data, err := plainFile(own)
		if err != nil {
			return "", "", "", err
		}
		to, ok := strings.CutPrefix(string(data), "gitdir: ")
		if to = strings.TrimRight(to, "\r\n"); !ok || to == "" {
			return "", "", "", errors.New("no repository")
		}
		if own = to; !filepath.IsAbs(to) {
			own = filepath.Join(top, to)
		}
	}
	own = realPath(own)
	common = own
	if data, err := plainFile(filepath.Join(own, "commondir")); err == nil {
		if common = strings.TrimRight(string(data), "\r\n"); !filepath.IsAbs(common) {
			common = filepath.Join(own, common)
		}
		common = realPath(common)
	}
	return top, own, common, nil
}

// harmlessSettings is the repository's settings, given as they stand in its file, with only what runs nothing.
func harmlessSettings(raw []byte) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", "config", "--file", "-", "--no-includes", "--list", "-z")
	cmd.Dir, cmd.Stdin = "/", bytes.NewReader(raw)
	list, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("the repository's settings can't be read: %w", err)
	}
	var out bytes.Buffer
	for _, l := range strings.Split(string(list), "\x00") {
		key, value, given := strings.Cut(l, "\n")
		if !given {
			value = "true"
		}
		switch {
		case lfsFilter[key] != "" && lfsFilter[key] == value:
		case key == "extensions.refstorage" && value != "files" && value != "reftable": // newer git takes an address there
			continue
		case !readsOnly[key]:
			continue
		}
		at := strings.LastIndex(key, ".")
		section, sub, deeper := strings.Cut(key[:at], ".")
		if deeper {
			section += ` "` + sub + `"`
		}
		fmt.Fprintf(&out, "[%s]\n\t%s = \"%s\"\n", section, key[at+1:], strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`, "\t", `\t`, "\b", `\b`).Replace(value))
	}
	return out.Bytes(), nil
}

// What git looks for in the common folder; none of it is run. Not there: "config", ours, and "hooks".
var gitShared = []string{"objects", "refs", "packed-refs", "reftable", "logs", "info", "shallow", "lfs"}

const gitViewKept = 30 * 24 * time.Hour

func gitViewsDir() string { return filepath.Join(stateDir, "gitviews") }

var gitViews struct {
	sync.Mutex
	of map[[32]byte]string
}

// gitView is the folder that stands in for the repository's common one.
func gitView(own, common string) (string, error) {
	raw, err := plainFile(filepath.Join(common, "config"))
	if err != nil && !os.IsNotExist(err) {
		return "", err
	}
	if more, err := plainFile(filepath.Join(own, "config.worktree")); err == nil { // `git sparse-checkout` writes there
		raw = append(append(raw, '\n'), more...)
	}
	key := sha256.Sum256(fmt.Appendf(nil, "%s\x00%s\x00%s", stateDir, common, raw))
	gitViews.Lock()
	defer gitViews.Unlock()
	if v := gitViews.of[key]; v != "" && there(filepath.Join(v, "config")) {
		return v, nil
	}
	settings, err := harmlessSettings(raw)
	if err != nil {
		return "", err
	}
	if err := ownFolder(gitViewsDir()); err != nil {
		return "", err
	}
	old, _ := os.ReadDir(gitViewsDir())
	for _, e := range old {
		if i, err := e.Info(); err == nil && time.Since(i.ModTime()) > gitViewKept {
			os.RemoveAll(filepath.Join(gitViewsDir(), e.Name()))
		}
	}
	made, err := os.MkdirTemp(gitViewsDir(), "new-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(made) // gone by then, if all went well
	for _, n := range gitShared {
		if err := os.Symlink(filepath.Join(common, n), filepath.Join(made, n)); err != nil {
			return "", err
		}
	}
	if err := os.WriteFile(filepath.Join(made, "config"), settings, 0o600); err != nil {
		return "", err
	}
	view := filepath.Join(gitViewsDir(), fmt.Sprintf("%x", key[:16]))
	os.RemoveAll(view) // of an earlier start: made anew, it costs nothing
	if err := os.Rename(made, view); err != nil {
		return "", err
	}
	if gitViews.of == nil || len(gitViews.of) > 500 {
		gitViews.of = map[[32]byte]string{}
	}
	gitViews.of[key] = view
	return view, nil
}

// gitViewEnv is what makes git see the repository so. What a partial clone lacks isn't fetched: that would run the remote's program.
func gitViewEnv(dir string) ([]string, error) {
	top, own, common, err := gitFolders(dir)
	if err != nil {
		return nil, err
	}
	view, err := gitView(own, common)
	if err != nil {
		return nil, err
	}
	return []string{"GIT_DIR=" + own, "GIT_COMMON_DIR=" + view, "GIT_OBJECT_DIRECTORY=" + filepath.Join(common, "objects"), "GIT_WORK_TREE=" + top, "GIT_NO_LAZY_FETCH=1"}, nil
}

// asksGit is git's output there; it only reads, runs nothing of the repository's, and isn't waited for long.
func asksGit(dir, stdin string, args ...string) (string, bool) {
	return asksGitFor(8*time.Second, dir, stdin, args...)
}

func asksGitFor(long time.Duration, dir, stdin string, args ...string) (string, bool) {
	if !gitThere() {
		return "", false
	}
	view, err := gitViewEnv(dir)
	if err != nil {
		return "", false
	}
	ctx, cancel := context.WithTimeout(context.Background(), long)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", dir, "-c", "core.fsmonitor=false"}, args...)...)
	cmd.Env = append(append(os.Environ(), view...), "GIT_TERMINAL_PROMPT=0", "GIT_OPTIONAL_LOCKS=0", "LC_ALL=C", "GIT_ALLOW_PROTOCOL=none")
	cmd.Stdin = strings.NewReader(stdin)
	out, err := cmd.Output()
	var code *exec.ExitError
	return string(out), err == nil || errors.As(err, &code) && code.ExitCode() == 1 // check-ignore: none of them
}

// gitStatus is `git status` there. Into submodules git would go by itself, with their own settings: so we do, each as a repository of its own.
// changed are those with something changed in them, by their paths.
func gitStatus(long time.Duration, dir string, args ...string) (out string, changed []string, ok bool) {
	out, ok = asksGitFor(long, dir, "", append([]string{"status", "--ignore-submodules=dirty"}, args...)...)
	if !ok {
		return out, nil, false
	}
	for _, m := range submodules(dir) {
		if s, more, ok := gitStatus(long, filepath.Join(dir, m), "--porcelain"); ok && cmp.Or(s, strings.Join(more, "")) != "" {
			changed = append(changed, m)
		}
	}
	return out, changed, true
}

// submodules are those checked out in the repository, by their paths in it.
func submodules(dir string) (out []string) {
	if !there(filepath.Join(dir, ".gitmodules")) {
		return nil
	}
	list, _ := asksGit(dir, "", "ls-files", "-s", "-z")
	real := realPath(dir)
	for _, l := range nulls(list) {
		about, path, _ := strings.Cut(l, "\t")
		if strings.HasPrefix(about, "160000 ") && filepath.IsLocal(path) && there(filepath.Join(dir, path, ".git")) && strings.HasPrefix(realPath(filepath.Join(dir, path)), real+"/") {
			out = append(out, path)
		}
	}
	return out
}

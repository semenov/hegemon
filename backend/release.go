package main

import (
	"bytes"
	"cmp"
	"compress/gzip"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// Released versions (docs/release.md). A released program has its number stamped in, and looks by itself whether there's a newer one:
// it's downloaded, checked, tried, and put in the old one's place; going over to it is update.go's. One built from the sources has no
// number: it never looks, and a released one is never put over it.

// Stamped by tools/release.sh. releaseKey is the public half of the key every release is signed with; the tests stamp their own.
var (
	version    = ""
	releaseKey = "+zIVeAPzF7c47YZUEtWC/sDLHlRAFDFAMvWCMnj+xmQ="
)

const (
	releaseEvery = 6 * time.Hour
	releaseFile  = "release.txt" // the version and the files' sums; signed, in release.txt.sig
	maxRelease   = 200 << 20
)

type release struct {
	version string
	sums    map[string]string // by the file's name
}

var (
	numberRE = regexp.MustCompile(`^\d{1,6}\.\d{1,6}\.\d{1,6}$`)
	sumRE    = regexp.MustCompile(`^([0-9a-f]{64})  ([a-z0-9.-]+)$`)
)

// parseRelease reads release.txt: "hegemon 0.1.0 2026-12-24 <commit>" (the old name: version 0.1.2 and older ones know no other), then sums as sha256sum prints them.
func parseRelease(data, sig []byte, key string) (*release, error) {
	pub, err := base64.StdEncoding.DecodeString(key)
	if err != nil || len(pub) != ed25519.PublicKeySize {
		return nil, errors.New("this program has no key to check releases with")
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(sig)))
	if err != nil || !ed25519.Verify(pub, data, raw) {
		return nil, errors.New("the release isn't signed with Lunokod's key")
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	head := strings.Fields(lines[0])
	if len(head) < 2 || !ours(head[0]) || !numberRE.MatchString(head[1]) {
		return nil, errors.New("the release's list can't be read")
	}
	r := &release{version: head[1], sums: map[string]string{}}
	for _, l := range lines[1:] {
		if m := sumRE.FindStringSubmatch(l); m != nil {
			r.sums[m[2]] = m[1]
		}
	}
	return r, nil
}

// newer: a is a later version than b.
func newer(a, b string) bool {
	as, bs := strings.Split(a, "."), strings.Split(b, ".")
	for i := range min(len(as), len(bs)) {
		x, _ := strconv.Atoi(as[i])
		y, _ := strconv.Atoi(bs[i])
		if x != y {
			return x > y
		}
	}
	return false
}

// programFile has a twin under the old name in each release, for the versions before it (tools/release.sh).
func programFile() string { return "lunokod-" + runtime.GOOS + "-" + runtime.GOARCH + ".gz" }

var releaseClient = &http.Client{Timeout: 15 * time.Minute} // the file is some 8 MB, the network may be slow

// fetchRelease gets a file of a version, or of "latest". The relay only says where it is.
func fetchRelease(ver, name string, limit int64) ([]byte, error) {
	resp, err := releaseClient.Get(relayHTTP() + "/dl/" + ver + "/" + name)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("%s: %s", name, resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err == nil && int64(len(data)) > limit {
		err = fmt.Errorf("%s is too big", name)
	}
	return data, err
}

func latestRelease() (*release, error) {
	data, err := fetchRelease("latest", releaseFile, 64<<10)
	if err != nil {
		return nil, err
	}
	sig, err := fetchRelease("latest", releaseFile+".sig", 4<<10)
	if err != nil {
		return nil, err
	}
	return parseRelease(data, sig, releaseKey)
}

// download puts the release's program for this computer beside the installed one, checked, ready to be renamed over it.
func (r *release) download(beside string) (string, error) {
	name := programFile()
	want := r.sums[name]
	if want == "" {
		return "", fmt.Errorf("version %s has no %s", r.version, name)
	}
	packed, err := fetchRelease(r.version, name, maxRelease)
	if err != nil {
		return "", err
	}
	if sum := sha256.Sum256(packed); hex.EncodeToString(sum[:]) != want {
		return "", errors.New("the downloaded file is damaged")
	}
	z, err := gzip.NewReader(bytes.NewReader(packed))
	if err != nil {
		return "", err
	}
	f, err := os.CreateTemp(filepath.Dir(beside), ".lunokod-new-")
	if err != nil {
		return "", err
	}
	_, err = io.Copy(f, io.LimitReader(z, maxRelease))
	err = cmp.Or(err, f.Chmod(0o755), f.Close())
	if err == nil {
		if v := programVersion(f.Name()); v != r.version {
			err = fmt.Errorf("the downloaded program doesn't work here (%q)", v)
		}
	}
	if err != nil {
		os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}

const builtHere = "built"

var versionRE = regexp.MustCompile(`^` + oursRe + ` (\d+\.\d+\.\d+)\n`)

// programVersion is what the file at path is: a released version's number, builtHere, "" if there's nothing or it doesn't run.
func programVersion(path string) string {
	if _, err := os.Stat(path); err != nil {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, path, "version").Output()
	if m := versionRE.FindSubmatch(out); m != nil {
		return string(m[1])
	}
	if err != nil && !bytes.HasPrefix(out, []byte(nowWord)) && !bytes.HasPrefix(out, []byte(oldWord)) {
		return ""
	}
	return builtHere // those from before `version` print their help
}

func versionText() string {
	name := nowWord
	if calledByOldName() {
		name = oldWord
	}
	if version == "" {
		return name + ", built from the sources"
	}
	return name + " " + version
}

// ---- the old one is kept for a while ----

func oldProgram(path string) string { return path + ".old" }

// putProgram renames the new file over the installed one. The old one stays beside it until the new one has worked for a while.
func putProgram(fresh, path string) error {
	os.Remove(oldProgram(path))
	if err := os.Link(path, oldProgram(path)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return os.Rename(fresh, path)
}

func badReleasePath() string { return filepath.Join(stateDir, "bad-release") }

func badRelease() string {
	data, _ := os.ReadFile(badReleasePath())
	return strings.TrimSpace(string(data))
}

// watchNew, in the process the old server left behind (cmdRevive): a new version that can't stay up for steady within wait is taken back.
func watchNew(path string, steady, wait time.Duration, job func() (pid int, file string)) bool {
	if _, err := os.Stat(oldProgram(path)); err != nil {
		return false // not a released one's update
	}
	last, since := 0, time.Now()
	for end := time.Now().Add(wait); time.Now().Before(end); time.Sleep(min(time.Second, steady/4)) {
		pid, file := job()
		if file == "" {
			return false // uninstalled meanwhile
		}
		if pid != last {
			last, since = pid, time.Now()
		}
		if pid != 0 && time.Since(since) >= steady {
			return false
		}
	}
	bad := programVersion(path)
	if err := os.Rename(oldProgram(path), path); err != nil {
		log.Printf("update: the new version doesn't stay up, and the old one can't be put back: %v", err)
		return false
	}
	writeAside(badReleasePath(), []byte(bad))
	log.Printf("update: version %s doesn't stay up; the old one is back", bad)
	return true
}

// ---- looking for a newer one ----

var newerMu sync.Mutex
var newerIs, newerWhy string // a version that's out and isn't installed, and why it isn't

func noteNewer(v, why string) {
	newerMu.Lock()
	defer newerMu.Unlock()
	newerIs, newerWhy = v, why
}

func newerNow() (v, why string) {
	newerMu.Lock()
	defer newerMu.Unlock()
	return newerIs, newerWhy
}

// upgrade puts the latest release in place of the program at path, if it's newer; "" if there's nothing to do. try may refuse it.
func upgrade(path string, try func(string) error) (string, error) {
	r, err := latestRelease()
	if err != nil {
		return "", err
	}
	have := programVersion(path)
	if have == builtHere {
		return "", errors.New("the program there was built from the sources; it's updated by `make install`")
	}
	if !newer(r.version, cmp.Or(have, version)) || r.version == badRelease() {
		noteNewer("", "")
		return "", nil
	}
	fresh, err := "", syscall.Access(filepath.Dir(path), 2)
	if err != nil {
		err = fmt.Errorf("%s can't be written to by this user", filepath.Dir(path))
	} else if fresh, err = r.download(path); err == nil {
		defer os.Remove(fresh)
		if try != nil {
			err = try(fresh)
		}
		if err == nil {
			err = putProgram(fresh, path)
		}
	}
	if err != nil {
		noteNewer(r.version, err.Error())
		return "", fmt.Errorf("version %s is out, but: %w", r.version, err)
	}
	noteNewer("", "")
	return r.version, nil
}

func releaseLoop() {
	if version == "" || os.Getenv("LUNOKOD_STATE") != "" && os.Getenv("LUNOKOD_SELF_RESTART") == "" {
		return
	}
	path, err := os.Executable()
	if err != nil {
		return
	}
	every, first := releaseEvery, 2*time.Minute
	if d, err := time.ParseDuration(os.Getenv("LUNOKOD_RELEASE_EVERY")); err == nil { // for a trial
		every, first = d, d
	}
	time.Sleep(first)
	if programVersion(path) == version { // up for a while: the one before isn't needed
		os.Remove(oldProgram(path))
	}
	said := ""
	for ; ; time.Sleep(every) {
		if conf().Updates == "off" {
			continue
		}
		v, err := upgrade(path, tryNew)
		switch {
		case err != nil && err.Error() != said:
			log.Printf("update: %v", err)
			said = err.Error()
		case err == nil:
			if said = ""; v != "" {
				log.Printf("update: version %s is downloaded", v)
			}
		}
	}
}

// cmdUpdate looks for a newer version now.
func cmdUpdate() error {
	if version == "" {
		return errors.New("this one was built from the sources: it's updated by `make install`")
	}
	path, err := os.Executable()
	if err != nil {
		return err
	}
	if path, err = filepath.EvalSymlinks(path); err != nil {
		return err
	}
	v, err := upgrade(path, nil)
	switch {
	case err != nil:
		return err
	case v == "":
		fmt.Println("✓ " + version + " is the latest")
	default:
		fmt.Println("✓ " + v + " is installed. The server goes over to it by itself, in 10 minutes at most")
	}
	return nil
}

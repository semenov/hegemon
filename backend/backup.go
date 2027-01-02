package main

import (
	"bufio"
	"bytes"
	"cmp"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"golang.org/x/term"
)

// A copy of what can't be made anew, once a day, on this same computer (the user, Dec 25: another disk or a cloud is for them to
// decide, and the chats never go to our server): backups/<day>/, for the last backupDays days, within backupRoom. Each file is
// packed by itself, as gunzip reads it; one that didn't change since the copy before is a link to that one's, and takes no room.
//
// Not in it: secrets (deleted ones must be gone), pictures and files (images/, files/: half a gigabyte), dictations, models.

const (
	backupDays = 7
	backupRoom = 1 << 30
	backupFree = 1 << 30             // no copy when the disk has less left: the chats need it more
	firstKeeps = 30 * 24 * time.Hour // the copy from before the tails
	firstEnd   = "-before-tails"     // its name's end
	backupList = "copy.json"
)

// backedUp is what goes in, of the state folder.
var backedUp = []string{"usage/*.json", "identity.json", "devices.json", "account.json", "settings.json", "folders.json", "places.json", "project_ids.json", "members.json", "schedules.json", "tasks/*.json", "links/*.json", "todos/*.json",
	"chats/*.json", "chats/*.tail", "chats/deleted/*.json", "chats/deleted/*.tail", "rooms/*.json", "rooms/*.tail", "topics/*.json", "topics/*.tail",
	"chats/*/*.page", "chats/deleted/*/*.page", "rooms/*/*.page", "topics/*/*.page"} // last: what leaves a .json meanwhile is in one of these

// packedAs is a file's name in the copy. A page is packed already.
func packedAs(rel string) string {
	if strings.HasSuffix(rel, pageExt) {
		return rel
	}
	return rel + ".gz"
}

type backedFile struct {
	Size  int64 `json:"size"`
	MTime int64 `json:"mtime"` // unix ns
}

type backup struct {
	name, dir string
	At        time.Time             `json:"at"`
	Files     map[string]backedFile `json:"files"`
}

func backupsDir() string { return filepath.Join(stateDir, "backups") }

var backupMu sync.Mutex // one is made, thinned out or changed at a time

var backupName = regexp.MustCompile(`^\d{4}-\d\d-\d\d(` + firstEnd + `|` + pagesFirst + `|-\d{6})?$`)

// backups is the finished copies, the newest first.
func backups() []backup {
	var out []backup
	dirs, _ := os.ReadDir(backupsDir())
	for _, d := range dirs {
		b := backup{name: d.Name(), dir: filepath.Join(backupsDir(), d.Name())}
		if !backupName.MatchString(b.name) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(b.dir, backupList))
		if err != nil || json.Unmarshal(data, &b) != nil {
			log.Printf("the copy %s has no list of its files: %v", b.name, err)
			continue
		}
		out = append(out, b)
	}
	// One made by a clock that was far ahead is the oldest, and goes with those: as "the newest" it would stay for good (clock.go).
	ahead := func(b backup) int { return btoi(byLaterClock(b.At.UnixMilli(), time.Now().Add(clockDoubt))) }
	slices.SortFunc(out, func(a, b backup) int { return cmp.Or(ahead(a)-ahead(b), b.At.Compare(a.At)) })
	return out
}

func (b backup) read(rel string) ([]byte, error) {
	if strings.HasSuffix(rel, pageExt) {
		data, err := os.ReadFile(filepath.Join(b.dir, rel))
		if err == nil {
			_, err = pageLines(data)
		}
		return data, err
	}
	f, err := os.Open(filepath.Join(b.dir, rel+".gz"))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	z, err := gzip.NewReader(bufio.NewReader(f))
	if err != nil {
		return nil, err
	}
	return io.ReadAll(z) // its sum is checked at the end
}

// makeBackup copies everything into backups/<name>, which is there only once it's complete.
func makeBackup(name string) (b backup, err error) {
	backupMu.Lock()
	defer backupMu.Unlock()
	var last backup
	if had := backups(); len(had) > 0 {
		last = had[0]
	}
	if n, err := freeRoom(stateDir); err == nil && n < backupFree {
		return b, fmt.Errorf("the disk has only %d MB left", n>>20)
	}
	b = backup{name: name, dir: filepath.Join(backupsDir(), name), At: time.Now(), Files: map[string]backedFile{}}
	making := filepath.Join(backupsDir(), ".making")
	os.RemoveAll(making)
	defer os.RemoveAll(making)
	if err := os.MkdirAll(making, 0o700); err != nil {
		return b, err
	}
	os.Chmod(backupsDir(), 0o700)
	for _, what := range backedUp {
		files, _ := filepath.Glob(filepath.Join(stateDir, what))
		for _, f := range files {
			rel, _ := filepath.Rel(stateDir, f)
			to := filepath.Join(making, packedAs(rel))
			if err := os.MkdirAll(filepath.Dir(to), 0o700); err != nil {
				return b, err
			}
			was, had := last.Files[rel]
			now, err := packFile(f, to, func(now backedFile) bool {
				return had && now == was && os.Link(filepath.Join(last.dir, packedAs(rel)), to) == nil
			})
			if errors.Is(err, os.ErrNotExist) {
				continue // deleted meanwhile, or folded
			}
			if err != nil {
				return b, fmt.Errorf("%s: %w", rel, err)
			}
			b.Files[rel] = now
		}
	}
	if err := writeAside(filepath.Join(making, backupList), mustJSON(b)); err != nil {
		return b, err
	}
	syncDir(making)
	if _, err := os.Stat(b.dir); err == nil {
		return b, fmt.Errorf("there's a copy named %s already", name)
	}
	if err := os.Rename(making, b.dir); err != nil {
		return b, err
	}
	syncDir(backupsDir())
	return b, nil
}

// packFile packs a file, unless linked says it needn't be. What's open stays the same file, whatever is put in its place.
func packFile(from, to string, linked func(backedFile) bool) (was backedFile, err error) {
	in, err := os.Open(from)
	if err != nil {
		return was, err
	}
	defer in.Close()
	st, err := in.Stat()
	if err != nil {
		return was, err
	}
	was = backedFile{st.Size(), st.ModTime().UnixNano()}
	if linked(was) {
		return was, nil
	}
	out, err := os.OpenFile(to, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return was, err
	}
	if strings.HasSuffix(from, pageExt) {
		_, err = io.Copy(out, in)
		return was, cmp.Or(err, syncFile(out), out.Close())
	}
	z, _ := gzip.NewWriterLevel(out, gzip.BestSpeed)
	_, err = io.Copy(z, in)
	return was, cmp.Or(err, z.Close(), syncFile(out), out.Close())
}

func freeRoom(dir string) (int64, error) {
	var s syscall.Statfs_t
	err := syscall.Statfs(dir, &s)
	return int64(s.Bavail) * int64(s.Bsize), err
}

// thinBackups removes the copies too old, and the oldest while all of them take over room. The newest always stays.
func thinBackups(now time.Time, room int64) {
	backupMu.Lock()
	defer backupMu.Unlock()
	all := backups()
	seen := map[uint64]bool{} // a file linked from several copies counts once, for the newest
	days, sum := map[string]bool{}, int64(0)
	for i, b := range all {
		size := int64(0)
		filepath.WalkDir(b.dir, func(_ string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			if fi, err := d.Info(); err == nil {
				if sys := fi.Sys().(*syscall.Stat_t); !seen[sys.Ino] {
					seen[sys.Ino] = true
					size += int64(sys.Blocks) * 512
				}
			}
			return nil
		})
		first := firstCopy.MatchString(b.name)
		if !first {
			days[b.name[:len("2006-01-02")]] = true
		}
		sum += size
		if i == 0 || sum <= room && (first && now.Sub(b.At) < firstKeeps || !first && len(days) <= backupDays) {
			continue
		}
		sum -= size
		if err := os.RemoveAll(b.dir); err != nil {
			log.Printf("the copy %s: %v", b.name, err)
		} else {
			log.Printf("the copy %s is removed: %d days are kept, %d MB at most", b.name, backupDays, room>>20)
		}
	}
}

// forgetInBackups takes a removed device out of the copies.
func forgetInBackups(id string) error {
	backupMu.Lock()
	defer backupMu.Unlock()
	var failed error
	for _, b := range backups() {
		data, err := b.read("devices.json")
		var ds []pairedDevice
		if err != nil || json.Unmarshal(data, &ds) != nil {
			continue
		}
		left := slices.DeleteFunc(ds, func(d pairedDevice) bool { return d.ID == id })
		if len(left) == len(ds) {
			continue
		}
		var z bytes.Buffer
		w := gzip.NewWriter(&z)
		w.Write(mustJSON(left))
		w.Close()
		if err := writeAside(filepath.Join(b.dir, "devices.json.gz"), z.Bytes()); err != nil { // the other copies' links stay as they were
			failed = fmt.Errorf("the device is removed, but it's still in the copy of %s: %w", b.name, err)
		}
	}
	return failed
}

// ---- when ----

func tailsMark() string { return filepath.Join(stateDir, "tails") }

// copyBeforeTails: before the first tail is ever written, everything is copied as it is. Without that copy the chats go on
// being written whole.
func copyBeforeTails() {
	tailsReady.Store(isFile(tailsMark()) || copyFirst(firstEnd, tailsMark(), "The chats' changes since they were last written whole are in the .tail files: docs/storage.md\n"))
}

// copyFirst copies everything as it is before the chats are kept in a new way, and leaves the mark that it's done.
func copyFirst(end, mark, says string) bool {
	if files, _ := filepath.Glob(filepath.Join(chatsDir(), "*.json")); len(files) > 0 {
		start := time.Now()
		name := start.Format("2006-01-02") + end
		if _, err := os.Stat(filepath.Join(backupsDir(), name)); err != nil {
			b, err := makeBackup(name)
			if err != nil {
				log.Printf("no copy could be made of the chats, so they're kept as before: %v", err)
				return false
			}
			log.Printf("the chats are saved in a new way from now on; as they were, they're in %s (%d files, %s)", b.dir, len(b.Files), time.Since(start).Round(time.Millisecond))
		}
	}
	if err := writeAside(mark, []byte(says)); err != nil {
		log.Printf("%v", err)
		return false
	}
	return true
}

// dailyBackup makes today's, if there's none yet.
func dailyBackup(now time.Time) error {
	name := now.Format("2006-01-02")
	if _, err := os.Stat(filepath.Join(backupsDir(), name)); err == nil {
		return nil
	}
	b, err := backupNow(name)
	if err == nil {
		log.Printf("copied for %s: %d files", name, len(b.Files))
	}
	return err
}

// backupNow is a copy from the server at work.
func backupNow(name string) (backup, error) {
	for _, c := range everyChat() {
		if err := c.foldTail(); err != nil {
			log.Printf("copying: %v", err) // its tail goes along
		}
	}
	b, err := makeBackup(name)
	if err == nil && clockSure(time.Now()) {
		thinBackups(time.Now(), backupRoom)
	}
	return b, err
}

func backupLoop() {
	time.Sleep(3 * time.Minute) // the start has enough to do
	failed := time.Time{}
	for ; ; time.Sleep(10 * time.Minute) {
		if time.Since(failed) < time.Hour {
			continue
		}
		if err := dailyBackup(time.Now()); err != nil {
			failed = time.Now()
			log.Printf("today's copy of the chats couldn't be made, trying again in an hour: %v", err)
			if had := backups(); len(had) == 0 || time.Since(had[0].At) > 3*24*time.Hour {
				tellTrouble("", "The daily copy of the chats on this computer hasn't worked for days: "+diskTrouble(err))
			}
		}
	}
}

// ---- lunokod backup ----

const backupUsage = "lunokod backup; lunokod backup now; lunokod backup restore <copy> <what>, where <what> is all, keys, devices, tasks, chats, or a chat's ID or its beginning"

func cmdBackup(args []string) error {
	switch {
	case len(args) == 0:
		all := backups()
		for _, b := range all {
			chats := 0
			for f := range b.Files {
				if ok, _ := filepath.Match("chats/*.json", f); ok {
					chats++
				}
			}
			fmt.Printf("%-26s made %s, %d chats, %d files\n", b.name, b.At.Local().Format("2006-01-02 15:04"), chats, len(b.Files))
		}
		if len(all) == 0 {
			fmt.Println("No copies yet: the server makes one a day.")
		}
		fmt.Println("\nThey are in " + backupsDir() + "\n" + backupUsage)
		return nil
	case len(args) == 1 && args[0] == "now":
		if a, err := askLocal(localRequest{Cmd: "backup"}); err == nil {
			if a.Error != "" {
				return errors.New(a.Error)
			}
			fmt.Println(a.Out)
			return nil
		}
		if err := lockState("lunokod backup now", lockCommand); err != nil { // it's there, and only doesn't answer
			return err
		}
		defer unlockState()
		b, err := makeBackup(time.Now().Format("2006-01-02-150405")) // no server: the tails go along
		if err == nil {
			fmt.Println("✓ " + b.dir)
		}
		return err
	case len(args) == 3 && args[0] == "restore":
		return cmdRestore(args[1], args[2])
	}
	return errors.New(backupUsage)
}

// cmdRestore stops the server, puts files back and starts it again.
func cmdRestore(name, what string) error {
	all := backups()
	i := slices.IndexFunc(all, func(b backup) bool { return b.name == name })
	if i < 0 {
		return fmt.Errorf("no copy %q; lunokod backup lists them", name)
	}
	files, err := all[i].pick(what)
	if err != nil {
		return err
	}
	if os.Getenv("LUNOKOD_CHAT") != "" {
		return errors.New("this stops the server, and this chat with it: run it in Terminal")
	}
	fmt.Printf("%d files come back as they were on %s. What's there now goes into a folder of its own, nothing is deleted; chats and tasks begun since stay, ones deleted since come back.\n", len(files), all[i].At.Local().Format("2006-01-02 15:04"))
	if term.IsTerminal(int(os.Stdin.Fd())) {
		fmt.Printf("The server stops for that, and what the agents do now is cut off. Go on? [y/N] ")
		line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
		if a := strings.ToLower(strings.TrimSpace(line)); a != "y" && a != "yes" && a != "д" && a != "да" {
			return errors.New("nothing was changed")
		}
	}
	job, err := stopForFiles("lunokod backup restore")
	if err != nil {
		return err
	}
	aside, err := all[i].restore(files)
	if aside != "" {
		fmt.Println("  What was there is in " + aside)
	}
	err = errors.Join(err, startAfterFiles(job))
	if err == nil {
		fmt.Printf("✓ Restored: %d files\n", len(files))
	}
	return err
}

// stopForFiles stops the service and takes the state folder, so that the files can be changed by hand; job is for startAfterFiles.
func stopForFiles(what string) (job string, err error) {
	if os.Getenv("LUNOKOD_CHAT") != "" {
		return "", errors.New("this stops the server, and this chat with it: run it in Terminal")
	}
	if os.Getenv("LUNOKOD_STATE") == "" { // a scratch server is its owner's to stop
		var pid int
		if pid, job = serviceJob(serviceName()); job != "" {
			if err := stopService(); err != nil {
				return "", err
			}
			for end := time.Now().Add(time.Minute); pid != 0 && syscall.Kill(pid, 0) == nil; time.Sleep(200 * time.Millisecond) {
				if time.Now().After(end) {
					return "", fmt.Errorf("the server (%d) doesn't end; nothing was changed", pid)
				}
			}
		}
	}
	if err := lockState(what, lockCommand); err != nil {
		return "", errors.Join(fmt.Errorf("%w. Stop it first; nothing was changed", err), startAfterFiles(job))
	}
	return job, nil
}

// startAfterFiles lets go of the state folder and starts the service again, if stopForFiles stopped one.
func startAfterFiles(job string) error {
	unlockState()
	if job == "" {
		return nil
	}
	return registerService(serviceName(), job)
}

// pick is the copy's files that what means.
func (b backup) pick(what string) ([]string, error) {
	var want []string
	switch what {
	case "all":
		want = backedUp
	case "keys":
		want = []string{"identity.json"}
	case "devices":
		want = []string{"devices.json", "members.json", "account.json"}
	case "tasks": // with their conversations
		want = []string{"schedules.json", "tasks/*.json", "links/*.json", "todos/*.json", "rooms/*.json", "rooms/*.tail", "rooms/*/*.page"}
	case "chats":
		want = []string{"chats/*.json", "chats/*.tail", "chats/*/*.page", "topics/*.json", "topics/*.tail", "topics/*/*.page", "folders.json", "places.json"}
	default:
		if len(what) < 4 || safeName(what) != what {
			return nil, errors.New(backupUsage)
		}
		want = []string{"chats/" + what + "*", "rooms/" + what + "*", "topics/" + what + "*", "chats/deleted/" + what + "*",
			"chats/" + what + "*/*.page", "rooms/" + what + "*/*.page", "topics/" + what + "*/*.page", "chats/deleted/" + what + "*/*.page"}
	}
	var out []string
	for f := range b.Files {
		if slices.ContainsFunc(want, func(w string) bool { ok, _ := filepath.Match(w, f); return ok }) {
			out = append(out, f)
		}
	}
	slices.Sort(out)
	if len(out) == 0 {
		return nil, fmt.Errorf("the copy of %s has nothing for %q", b.name, what)
	}
	return out, nil
}

// restore puts the files in their places; what was there is moved to aside. All are read first: a damaged copy changes nothing.
func (b backup) restore(files []string) (aside string, err error) {
	for _, f := range files {
		if _, err := b.read(f); err != nil {
			return "", fmt.Errorf("the copy's %s can't be read, nothing was changed: %w", f, err)
		}
	}
	aside = filepath.Join(stateDir, "before-restore-"+time.Now().Format("20060102-150405"))
	if err := os.Mkdir(aside, 0o700); err != nil {
		return "", err
	}
	move := func(rel string) error {
		to := filepath.Join(aside, rel)
		os.MkdirAll(filepath.Dir(to), 0o700)
		if err := os.Rename(filepath.Join(stateDir, rel), to); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	for _, f := range files {
		data, err := b.read(f)
		if err == nil {
			err = move(f)
		}
		if err == nil && strings.HasSuffix(f, ".json") && !slices.Contains(files, tailPath(f)) {
			err = move(tailPath(f)) // of the chat that was there
		}
		if err == nil {
			path := filepath.Join(stateDir, f)
			os.MkdirAll(filepath.Dir(path), 0o700)
			err = writeAside(path, data)
		}
		if err != nil {
			return aside, fmt.Errorf("%s: %w", f, err)
		}
	}
	return aside, nil
}

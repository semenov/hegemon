package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

// keptIsChat: after each save, in every test, what was handed over is the chat, so no change went unseen (savedItem.same).
func keptIsChat(c *Chat) {
	madeChats.oneOwner(c)
	if len(c.file.kept) != len(c.items) {
		panic(fmt.Sprintf("chat %s: %d items kept of %d", c.meta.ID, len(c.file.kept), len(c.items)))
	}
	for i, it := range c.items {
		if a, b := c.file.kept[i].json(), mustJSON(it); !bytes.Equal(a, b) && b != nil {
			panic(fmt.Sprintf("chat %s: a change wasn't seen:\n%s\n%s", c.meta.ID, a, b))
		}
	}
}

// diskIsKept: the .json and its tail give just that.
func diskIsKept(path string, j saveJob) {
	data, err := os.ReadFile(path)
	if err != nil {
		return // a test that has emptied its folder meanwhile
	}
	s, err := parseChat(data)
	if err != nil {
		panic(fmt.Sprintf("%s: %v", path, err))
	}
	if tail, err := os.ReadFile(tailPath(path)); err == nil {
		if stray := s.readTail(tail); stray || s.lost > 0 {
			panic(fmt.Sprintf("%s: the tail doesn't fit (stray %v, lost %d)", path, stray, s.lost))
		}
	}
	whole, err := parseChat(append(savedWhole(j), '}')) // read, some of it is put in order (Auto)
	if err != nil {
		panic(fmt.Sprintf("%s: %v", path, err))
	}
	if got, want := chatText(s), chatText(whole); got != want {
		panic(fmt.Sprintf("%s: the disk has something else:\n%s\n%s", path, clip(got, 3000), clip(want, 3000)))
	}
}

func chatText(s *savedChat) string {
	j := saveJob{meta: mustJSON(s.Meta)}
	for _, it := range s.Items {
		j.items = append(j.items, &savedItem{Item: *it})
	}
	return string(savedWhole(j))
}

// Each field of an item, changed alone, is a change.
func TestSavedItemSame(t *testing.T) {
	full := func() *Item {
		return &Item{ID: "x", Kind: "tool", Images: []string{"a"}, Files: []FileRef{{Name: "f"}}, Secrets: []string{"s"},
			Input: json.RawMessage(`{"a":1}`), Bg: &Background{Task: "t"}, Todo: &Todo{ID: "t"}, Review: &deniedReview{Why: "w"}}
	}
	n := reflect.TypeFor[Item]().NumField()
	for i := range n {
		it := full()
		s := keepItem(it)
		if !s.same(it) {
			t.Fatal("an item isn't the same as itself")
		}
		name := reflect.TypeFor[Item]().Field(i).Name
		switch v := reflect.ValueOf(it).Elem().Field(i); v.Interface().(type) {
		case string:
			v.SetString(v.String() + "1")
		case bool:
			v.SetBool(true)
		case int, int64:
			v.SetInt(7)
		case float64:
			v.SetFloat(7)
		case time.Time:
			v.Set(reflect.ValueOf(time.Now()))
		case []NewsLine:
			v.Set(reflect.ValueOf([]NewsLine{{What: "done"}}))
		case []string:
			v.Set(reflect.ValueOf([]string{"other"}))
		case []FileRef:
			it.Files = []FileRef{{Name: "f", Size: 1}}
		case json.RawMessage:
			it.Input = json.RawMessage(`{"a":2}`)
		case *Todo:
			it.Todo = &Todo{ID: "t", Text: "new"}
		case *Author:
			it.By = &Author{Kind: auHQ}
		case *deniedReview:
			it.Review = &deniedReview{Why: "new"}
		case *Background:
			for k := range reflect.TypeFor[Background]().NumField() {
				it := full()
				s := keepItem(it)
				switch f := reflect.ValueOf(it.Bg).Elem().Field(k); f.Kind() {
				case reflect.String:
					f.SetString("new")
				default:
					f.SetInt(9)
				}
				if s.same(it) {
					t.Errorf("Bg changed in place isn't seen: field %d", k)
				}
			}
			it.Bg = nil
		default:
			t.Fatalf("%s: teach the test and savedItem.same this type", name)
		}
		if s.same(it) {
			t.Errorf("a change of %s isn't seen", name)
		}
	}
}

func savedPath(c *Chat) string { return filepath.Join(chatsDir(), c.meta.ID+".json") }

func mustRead(t *testing.T, path string) *savedChat {
	t.Helper()
	s, err := readChat(path)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func texts(s *savedChat) string {
	var out []string
	for _, it := range s.Items {
		out = append(out, it.Text)
	}
	return strings.Join(out, ",")
}

// say adds a message and saves.
func say(t *testing.T, c *Chat, text string) {
	t.Helper()
	c.mu.Lock()
	defer c.mu.Unlock()
	c.put(&Item{ID: "i-" + text, Kind: "text", Text: text})
	if err := c.writeLocked(); err != nil {
		t.Fatal(err)
	}
}

// All sorts of changes, saved one after another: the hooks above compare the disk with the chat each time.
func TestTailRandom(t *testing.T) {
	emptyState(t)
	c := testChat(t, "11111111-0000-4000-8000-000000000001")
	r := rand.New(rand.NewPCG(1, 2))
	wholes, gen := 0, ""
	for n := range 250 {
		c.mu.Lock()
		for range r.IntN(4) {
			pick := func() *Item {
				if len(c.items) == 0 {
					return nil
				}
				return c.items[r.IntN(len(c.items))]
			}
			do := r.IntN(7)
			if len(c.items) > 80 {
				do = 5
			}
			switch do {
			case 0, 1:
				c.put(&Item{ID: fmt.Sprint("i", n, r.IntN(9)), Kind: "text", Text: strings.Repeat("слово ", r.IntN(200))})
			case 2:
				if it := pick(); it != nil {
					c.appendTo(it.ID, "text", " and more")
				}
			case 3:
				if it := pick(); it != nil {
					cp := *it
					cp.State, cp.Bg = "done", &Background{Task: "t", Status: "running"}
					c.put(&cp)
				}
			case 4:
				if it := pick(); it != nil && it.Bg != nil {
					it.Bg.Status = fmt.Sprint(n) // in place
				}
			case 5:
				if it := pick(); it != nil {
					c.del(it.ID)
					if r.IntN(8) == 0 {
						c.put(&Item{ID: it.ID, Kind: "text", Text: "again"})
					}
				}
			case 6:
				c.meta.Title = fmt.Sprint("title ", n)
			}
		}
		if err := c.writeNow(r.IntN(200) == 0); err != nil {
			t.Fatal(err)
		}
		if c.file.gen != gen {
			wholes, gen = wholes+1, c.file.gen
		}
		c.mu.Unlock()
	}
	if wholes > 25 {
		t.Errorf("written whole %d times of 250", wholes)
	}
}

// A test's chats save nothing once it's over, also one that another with its ID has taken the place of.
func TestNoLateSaves(t *testing.T) {
	var old []*Chat
	t.Run("before", func(t *testing.T) {
		emptyState(t)
		for range 2 {
			c := newChat(ChatMeta{ID: "11111111-0000-4000-8000-00000000000f", Project: "p"})
			c.mu.Lock()
			c.saveIn(50 * time.Millisecond)
			c.mu.Unlock()
			old = append(old, c)
		}
	})
	emptyState(t)
	time.Sleep(150 * time.Millisecond)
	for _, c := range old {
		c.mu.Lock()
		if c.saveTimer != nil || c.saves() {
			t.Error("still at work")
		}
		c.mu.Unlock()
	}
	if isFile(savedPath(old[0])) {
		t.Error("saved into the next test's folder")
	}
}

// Cut off at any byte, the file gives the chat as of the last save that got through.
func TestTailCutAnywhere(t *testing.T) {
	emptyState(t)
	c := testChat(t, "11111111-0000-4000-8000-000000000002")
	say(t, c, "one")
	say(t, c, "two")
	say(t, c, "three")
	path := savedPath(c)
	tail, err := os.ReadFile(tailPath(path))
	if err != nil {
		t.Fatal(err)
	}
	for n := range len(tail) + 1 {
		os.WriteFile(tailPath(path), tail[:n], 0o600)
		got := texts(mustRead(t, path))
		lines := bytes.Count(tail[:n], []byte("\n"))
		if n < len(tail) && tail[n] == '\n' {
			lines++ // only the line's end is missing
		}
		if want := []string{"one", "one", "one,two", "one,two,three"}[lines]; got != want {
			t.Fatalf("%d bytes of %d: %q, want %q", n, len(tail), got, want)
		}
	}
	// A bad byte in the middle takes one save, not those after it.
	bad := slices.Clone(tail)
	bad[bytes.Index(bad, []byte("two"))] ^= 1
	os.WriteFile(tailPath(path), bad, 0o600)
	if got := texts(mustRead(t, path)); got != "one,three" {
		t.Fatal(got)
	}
}

// The server ends after the new .json is there and before the old tail is removed: nothing twice, nothing deleted comes back.
func TestTailAlreadyFolded(t *testing.T) {
	emptyState(t)
	c := testChat(t, "11111111-0000-4000-8000-000000000003")
	say(t, c, "one")
	say(t, c, "two")
	old, _ := os.ReadFile(tailPath(savedPath(c)))
	c.mu.Lock()
	c.del("i-two")
	c.writeNow(true)
	c.mu.Unlock()
	if isFile(tailPath(savedPath(c))) {
		t.Fatal("the tail stays after a fold")
	}
	os.WriteFile(tailPath(savedPath(c)), old, 0o600)
	if got := texts(mustRead(t, savedPath(c))); got != "one" {
		t.Fatal(got)
	}
}

// An older server knows only the .json: after an orderly stop it has everything; after a crash of ours it wrote on
// without the tail, and what was in that comes back.
func TestTailAndOlderServer(t *testing.T) {
	emptyState(t)
	os.MkdirAll(chatsDir(), 0o755)
	c := testChat(t, "11111111-0000-4000-8000-000000000004")
	say(t, c, "one")
	say(t, c, "two")
	path := savedPath(c)
	type oldChat struct {
		Meta  ChatMeta `json:"meta"`
		Items []*Item  `json:"items"`
	}
	readOld := func() (o oldChat) {
		data, _ := os.ReadFile(path)
		if err := json.Unmarshal(data, &o); err != nil {
			t.Fatal(err)
		}
		return o
	}
	if n := len(readOld().Items); n != 1 {
		t.Fatalf("%d items in the .json, the second should be in the tail", n)
	}
	o := readOld()
	o.Items = append(o.Items, &Item{ID: "i-old", Kind: "text", Text: "old", TS: time.Now().Add(time.Hour)})
	data, _ := json.Marshal(map[string]any{"meta": o.Meta, "items": o.Items})
	os.WriteFile(path, data, 0o600)
	if got := texts(mustRead(t, path)); got != "one,two,old" {
		t.Fatal(got)
	}
	if kept, _ := os.ReadDir(damagedDir()); len(kept) != 1 {
		t.Fatal("the stray tail isn't kept")
	}
	// Our next start folds it.
	endChat(c)
	chatsMu.Lock()
	clear(chats)
	chatsMu.Unlock()
	t.Cleanup(func() { chatsMu.Lock(); clear(chats); chatsMu.Unlock() })
	readChats()
	foldTails()
	if isFile(tailPath(path)) || len(readOld().Items) != 3 {
		t.Fatal("not folded at the start")
	}
}

// A stop with nothing new writes nothing: neither to a file of ours nor to one from before.
func TestStopWritesNothingNew(t *testing.T) {
	emptyState(t)
	c := testChat(t, "11111111-0000-4000-8000-000000000005")
	say(t, c, "one")
	c.mu.Lock()
	c.writeNow(true)
	c.mu.Unlock()
	path := savedPath(c)
	s := mustRead(t, path) // a chat that was read counts its session anew: from then on nothing changes
	endChat(c)
	c = newChat(s.Meta)
	c.restore(s.Items)
	c.mu.Lock()
	c.writeNow(true)
	c.mu.Unlock()
	for _, before := range []bool{false, true} {
		if before {
			s := mustRead(t, path)
			data, _ := json.Marshal(map[string]any{"meta": s.Meta, "items": s.Items})
			os.WriteFile(path, data, 0o600)
		}
		endChat(c)
		was, _ := stampOf(path)
		s := mustRead(t, path)
		again := newChat(s.Meta)
		again.restore(s.Items)
		again.mu.Lock()
		again.writeNow(true)
		again.mu.Unlock()
		if now, _ := stampOf(path); now != was {
			t.Errorf("written again though nothing changed (a file from before: %v)", before)
		}
		// and what comes next is saved
		say(t, again, fmt.Sprint("next", before))
		if got := texts(mustRead(t, path)); !strings.HasSuffix(got, fmt.Sprint("next", before)) {
			t.Fatal(got)
		}
		again.mu.Lock()
		again.writeNow(true)
		again.mu.Unlock()
		endChat(again)
	}
}

// The disk doesn't take it: the user hears of it, the file stays good, and once there's room all of it is there.
func TestSaveFails(t *testing.T) {
	emptyState(t)
	c := testChat(t, "11111111-0000-4000-8000-000000000006")
	say(t, c, "one")
	say(t, c, "two")
	path := savedPath(c)
	// Neither the tail nor a new .json can be written.
	os.Chmod(tailPath(path), 0o400)
	os.Chmod(chatsDir(), 0o500)
	defer os.Chmod(chatsDir(), 0o755)
	c.mu.Lock()
	c.put(&Item{ID: "i-three", Kind: "text", Text: "three"})
	for range 3 {
		if c.writeLocked() == nil {
			t.Fatal("saved where nothing can be")
		}
	}
	last := c.items[len(c.items)-1]
	if last.Kind != "notice" || !strings.Contains(last.Text, "isn't being saved: its folder can't be written to") || russian(last.Text) == last.Text {
		t.Fatalf("the user isn't told: %+v", last)
	}
	c.mu.Unlock()
	chatsMu.Lock()
	chats[c.meta.ID] = c
	chatsMu.Unlock()
	t.Cleanup(func() { chatsMu.Lock(); delete(chats, c.meta.ID); chatsMu.Unlock() })
	if !slices.ContainsFunc(atWork(), func(w work) bool { return strings.Contains(w.what, "isn't saved") }) {
		t.Error("it would restart, and lose it")
	}
	if got := texts(mustRead(t, path)); got != "one,two" {
		t.Fatal(got)
	}
	os.Chmod(chatsDir(), 0o755)
	os.Chmod(tailPath(path), 0o600)
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.writeLocked(); err != nil {
		t.Fatal(err)
	}
	if err := c.writeLocked(); err != nil { // with the word that it's saved again
		t.Fatal(err)
	}
	if got := texts(mustRead(t, path)); !strings.HasPrefix(got, "one,two,three,This chat isn't") || !strings.HasSuffix(got, "saved again") {
		t.Fatal(got)
	}
	if diskTrouble(fmt.Errorf("x: %w", syscall.ENOSPC)) != "no room is left on the disk" {
		t.Error("a full disk isn't called that")
	}
}

// The tail was taken away under the server: the chat is written whole again.
func TestTailGone(t *testing.T) {
	emptyState(t)
	c := testChat(t, "11111111-0000-4000-8000-000000000007")
	say(t, c, "one")
	say(t, c, "two")
	os.Remove(tailPath(savedPath(c)))
	c.mu.Lock()
	defer c.mu.Unlock()
	c.put(&Item{ID: "i-3", Kind: "text", Text: "three"})
	c.writeLocked()
	if err := c.writeLocked(); err != nil {
		t.Fatal(err)
	}
	if got := texts(mustRead(t, savedPath(c))); got != "one,two,three" {
		t.Fatal(got)
	}
}

// A chat that can't be moved to the deleted ones isn't deleted.
func TestDeleteWhenDiskRefuses(t *testing.T) {
	emptyState(t)
	c := testChat(t, "11111111-0000-4000-8000-000000000008")
	say(t, c, "one")
	chatsMu.Lock()
	chats[c.meta.ID] = c
	chatsMu.Unlock()
	t.Cleanup(func() { chatsMu.Lock(); delete(chats, c.meta.ID); chatsMu.Unlock() })
	os.WriteFile(deletedDir(), nil, 0o600) // no folder can be there
	if status, _ := deleteChat(c.meta.ID, false); status != 500 || getChat(c.meta.ID) == nil || texts(mustRead(t, savedPath(c))) != "one" {
		t.Fatal("deleted, and saved nowhere")
	}
}

// An item that can't be made JSON doesn't take the chat with it.
func TestSaveOddItem(t *testing.T) {
	emptyState(t)
	c := testChat(t, "11111111-0000-4000-8000-000000000009")
	c.mu.Lock()
	c.items = append(c.items, &Item{ID: "a", Kind: "text", Text: "one"}, &Item{ID: "b", Kind: "tool", Text: "two", Input: json.RawMessage(`{"half`)})
	c.index["a"], c.index["b"] = 0, 1
	err := c.writeLocked()
	c.mu.Unlock()
	if err != nil || texts(mustRead(t, savedPath(c))) != "one,two" {
		t.Fatal(err)
	}
}

// ---- the keys ----

func TestIdentityNeverAnew(t *testing.T) {
	emptyState(t)
	id, err := loadIdentity()
	if err != nil {
		t.Fatal(err)
	}
	good, _ := os.ReadFile(identityPath())
	for _, bad := range []string{"", string(good[:60]), "{}", strings.Repeat("\x00", len(good))} {
		os.WriteFile(identityPath(), []byte(bad), 0o600)
		if _, err := loadIdentity(); err == nil {
			t.Fatalf("new keys in place of the damaged %q", bad)
		}
		if now, _ := os.ReadFile(identityPath()); string(now) != bad {
			t.Fatal("the damaged file was changed")
		}
	}
	loadIdentity()
	if kept, _ := os.ReadDir(damagedDir()); len(kept) != 4 {
		t.Errorf("%d damaged files kept, want each once", len(kept))
	}
	// With a copy it's back, the same.
	os.WriteFile(identityPath(), good, 0o600)
	if _, err := makeBackup("2026-12-24"); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(identityPath(), []byte("{"), 0o600)
	if back, err := loadIdentity(); err != nil || back.macID() != id.macID() {
		t.Fatal(err)
	}
	// One that can't be opened is left alone.
	os.Chmod(identityPath(), 0)
	if _, err := loadIdentity(); err == nil {
		t.Fatal("new keys though the file is there")
	}
	os.Chmod(identityPath(), 0o600)
	os.Remove(identityPath())
	if fresh, err := loadIdentity(); err != nil || fresh.macID() == id.macID() {
		t.Fatal("no new keys though there's no file")
	}
}

func TestDevicesDamaged(t *testing.T) {
	emptyState(t)
	a, _ := addDevice("A", "iphone", bytes.Repeat([]byte{1}, 32))
	addDevice("B", "ipad", bytes.Repeat([]byte{2}, 32))
	if _, err := makeBackup("2026-12-24"); err != nil {
		t.Fatal(err)
	}
	if _, err := makeBackup("2026-12-25"); err != nil {
		t.Fatal(err)
	}
	savePairings([]pendingPairing{{ID: "1", Secret: []byte("s"), ExpiresAt: time.Now().Add(time.Minute)}})
	if _, err := revokeDevice("nobody"); err == nil || len(loadPairings()) != 1 {
		t.Fatal("nobody was removed, but the code is gone")
	}
	if _, err := revokeDevice(a.ID); err != nil {
		t.Fatal(err)
	}
	if len(loadPairings()) != 0 {
		t.Fatal("it could come back by a code from before")
	}
	os.WriteFile(devicesPath(), []byte(`[{"id":`), 0o600)
	if _, err := addDevice("C", "", bytes.Repeat([]byte{3}, 32)); err == nil {
		t.Fatal("written over a list that can't be read")
	}
	mendDevices()
	if ds := loadDevices(); len(ds) != 1 || ds[0].Name != "B" {
		t.Fatalf("%+v: want B, and not the one removed", ds)
	}
	for _, b := range backups() {
		if data, err := b.read("devices.json"); err != nil || strings.Contains(string(data), a.ID) {
			t.Errorf("%s still lets the removed device in", b.name)
		}
	}
}

// ---- the copies ----

func TestBackup(t *testing.T) {
	emptyState(t)
	t.Cleanup(func() { chatsMu.Lock(); clear(chats); chatsMu.Unlock() })
	one, two := testChat(t, "11111111-0000-4000-8000-00000000000a"), testChat(t, "22222222-0000-4000-8000-00000000000b")
	chatsMu.Lock()
	chats[one.meta.ID], chats[two.meta.ID] = one, two
	chatsMu.Unlock()
	say(t, one, "one")
	say(t, one, "two") // in its tail
	say(t, two, "other")
	loadIdentity()
	if _, err := backupNow("2026-12-20"); err != nil {
		t.Fatal(err)
	}
	say(t, one, "three")
	b, err := backupNow("2026-12-21")
	if err != nil {
		t.Fatal(err)
	}
	ino := func(day, rel string) uint64 {
		st, err := stampOf(filepath.Join(backupsDir(), day, rel+".gz"))
		if err != nil {
			t.Fatal(err)
		}
		return st.inode
	}
	if same := "chats/" + two.meta.ID + ".json"; ino("2026-12-20", same) != ino("2026-12-21", same) {
		t.Error("an unchanged chat takes room again")
	}
	filepath.WalkDir(backupsDir(), func(p string, d os.DirEntry, _ error) error {
		if fi, err := d.Info(); err != nil || fi.Mode().Perm()&0o077 != 0 {
			t.Errorf("%s is open to others: %v", p, fi.Mode())
		}
		return nil
	})
	// Damaged, the chat is back from the copy, and says so.
	path := savedPath(one)
	os.WriteFile(path, []byte(`{"items":[{"id"`), 0o600)
	if got := texts(mustRead(t, path)); !strings.HasPrefix(got, "one,two,three,This chat's file was damaged. It's back from the copy of 2026-12-21") {
		t.Fatal(got)
	}
	// Restored by hand from the older one; what's newer stays.
	third := testChat(t, "33333333-0000-4000-8000-00000000000c")
	say(t, third, "new")
	say(t, one, "four")
	all := backups()
	files, err := all[1].pick("chats")
	if err != nil || len(files) != 2 {
		t.Fatal(files, err)
	}
	aside, err := all[1].restore(files)
	if err != nil {
		t.Fatal(err)
	}
	if got := texts(mustRead(t, path)); got != "one,two" {
		t.Fatal(got)
	}
	if texts(mustRead(t, savedPath(third))) != "new" || !isFile(filepath.Join(aside, "chats", one.meta.ID+".json")) {
		t.Fatal("something newer is lost")
	}
	if files, err := b.pick("1111"); err != nil || len(files) != 1 {
		t.Error(files, err)
	}
	if _, err := b.pick("../identity"); err == nil {
		t.Error("a path isn't refused")
	}
	// A damaged copy changes nothing.
	os.Truncate(filepath.Join(backupsDir(), "2026-12-21", "chats", one.meta.ID+".json.gz"), 40)
	if aside, err := b.restore([]string{"chats/" + two.meta.ID + ".json", "chats/" + one.meta.ID + ".json"}); err == nil || aside != "" {
		t.Error("restored from a damaged copy")
	}
}

func TestThinBackups(t *testing.T) {
	emptyState(t)
	os.MkdirAll(chatsDir(), 0o755)
	names := func() string {
		var out []string
		for _, b := range backups() {
			out = append(out, b.name)
		}
		return strings.Join(out, " ")
	}
	put := func(day int, end string) {
		b := make([]byte, 100_000)
		for i := range b {
			b[i] = byte(rand.Int())
		}
		os.WriteFile(filepath.Join(chatsDir(), "x.json"), b, 0o600)
		at := time.Date(2026, 12, day, 1, 0, 0, 0, time.Local)
		c, err := makeBackup(at.Format("2006-01-02") + end)
		if err != nil {
			t.Fatal(err)
		}
		c.At = at
		writeAside(filepath.Join(c.dir, backupList), mustJSON(c))
	}
	put(1, firstEnd)
	for d := 2; d <= 11; d++ {
		put(d, "")
	}
	now := time.Date(2026, 12, 11, 2, 0, 0, 0, time.Local)
	thinBackups(now, 1<<30)
	if got := names(); got != "2026-12-11 2026-12-10 2026-12-09 2026-12-08 2026-12-07 2026-12-06 2026-12-05 2026-12-01-before-tails" {
		t.Fatal(got)
	}
	thinBackups(now, 350_000)
	if got := names(); got != "2026-12-11 2026-12-10 2026-12-09" {
		t.Fatal(got)
	}
	thinBackups(now.AddDate(1, 0, 0), 1)
	if got := names(); got != "2026-12-11" {
		t.Fatal(got)
	}
}

// The tails begin only once there's a copy from before them.
func TestCopyBeforeTails(t *testing.T) {
	emptyState(t)
	tailsReady.Store(false)
	t.Cleanup(func() { tailsReady.Store(true) })
	c := testChat(t, "11111111-0000-4000-8000-00000000000d")
	say(t, c, "one")
	say(t, c, "two")
	if isFile(tailPath(savedPath(c))) {
		t.Fatal("a tail before the copy")
	}
	os.WriteFile(backupsDir(), nil, 0o600) // it can't be made
	copyBeforeTails()
	if tailsReady.Load() {
		t.Fatal("tails without a copy")
	}
	os.Remove(backupsDir())
	copyBeforeTails()
	if b := backups(); !tailsReady.Load() || len(b) != 1 || !strings.HasSuffix(b[0].name, firstEnd) {
		t.Fatal("no copy")
	}
	say(t, c, "three")
	if !isFile(tailPath(savedPath(c))) {
		t.Fatal("no tail after it")
	}
	if !errors.Is(os.Mkdir(backupsDir(), 0o700), os.ErrExist) {
		t.Fatal("no folder of copies")
	}
}

// The disk takes half a line and no more, as when it fills up: the half is taken back, and what was saved stays readable.
// In a process of its own: the limit is a whole process's, and `go test` has it keep a log of the files opened, whose write failed now and
// then ("can't write testlog.txt: file too large"), and with it the whole run after every test had passed.
func TestSaveHalfWritten(t *testing.T) {
	if os.Getenv("LUNOKOD_TEST_HALF") == "" {
		if realStateDir == "" {
			t.Skip("empties the state folder: run it without LUNOKOD_STATE")
		}
		cmd := exec.Command(os.Args[0], "-test.run=^TestSaveHalfWritten$", "-test.v")
		cmd.Env = append(os.Environ(), "LUNOKOD_TEST_HALF=1")
		if out, err := cmd.CombinedOutput(); err != nil || !strings.Contains(string(out), "--- PASS: TestSaveHalfWritten") {
			t.Fatalf("%v\n%s", err, out)
		}
		return
	}
	emptyState(t)
	c := testChat(t, "11111111-0000-4000-8000-00000000000e")
	say(t, c, "one")
	say(t, c, "two")
	path := savedPath(c)
	st, _ := os.Stat(tailPath(path))
	var was syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_FSIZE, &was); err != nil {
		t.Skip(err)
	}
	signal.Ignore(syscall.SIGXFSZ)
	defer signal.Reset(syscall.SIGXFSZ)
	less := was
	less.Cur = uint64(st.Size()) + 100 // for the next line, and for a .json of that much
	syscall.Setrlimit(syscall.RLIMIT_FSIZE, &less)
	c.mu.Lock()
	c.put(&Item{ID: "i-long", Kind: "text", Text: strings.Repeat("long ", 1000)})
	err1 := c.writeLocked()
	err2 := c.writeNow(true)
	syscall.Setrlimit(syscall.RLIMIT_FSIZE, &was)
	defer c.mu.Unlock()
	if err1 == nil || err2 == nil {
		t.Fatal("saved past the limit")
	}
	if now, _ := os.Stat(tailPath(path)); now.Size() != st.Size() {
		t.Errorf("half a line stays: %d bytes, %d before", now.Size(), st.Size())
	}
	if s := mustRead(t, path); texts(s) != "one,two" || s.lost > 0 {
		t.Fatal(texts(s), s.lost)
	}
	if err := c.writeLocked(); err != nil {
		t.Fatal(err)
	}
	if got := texts(mustRead(t, path)); !strings.HasPrefix(got, "one,two,long long") {
		t.Fatal(got)
	}
}

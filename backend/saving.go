package main

import (
	"bytes"
	"cmp"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

// How a chat is kept on disk (docs/storage.md; before Dec 25 it was written whole every second, with its lock held).
//
//	<id>.json  the whole chat, as every version of the server reads it
//	<id>.tail  what changed since: a line for each save, added at the end
//
// The tail goes into the .json once it's long, and at every orderly stop, so an older server finds all in the .json. The two
// are tied by a number: the .json says its own (gen) and the one before (was), the tail's first line says whose it is. A tail of
// the one before is in the .json already: the server ended between writing the one and removing the other.
//
// What changed is found by comparing the chat with a copy of it as last saved, so nobody has to say what they changed. That and
// the changes' JSON are all that's done under c.mu; the disk has a lock of its own (chatFile.io), in which c.mu is never taken.

const (
	tailLeast = 1 << 20 // a tail shorter than this isn't folded, however short the chat
	foldAgain = time.Minute
)

// tailsReady: the copy from before the first tail is there (backup.go). Until then everything is written whole.
var tailsReady atomic.Bool

// useTails: while the program before this one lies beside it (release.go), it may be put back, and it doesn't know of tails.
func useTails() bool {
	if !tailsReady.Load() {
		return false
	}
	self, err := os.Executable()
	if err != nil {
		return true
	}
	_, err = os.Lstat(oldProgram(self))
	return err != nil
}

// savedItem is an item as it was last saved; it never changes, so it's read without c.mu.
type savedItem struct {
	Item
	todo *Todo // the chat's own: a card gets another Todo when it changes (showTasks)
}

func keepItem(it *Item) *savedItem {
	s := &savedItem{Item: *it, todo: it.Todo}
	if it.Bg != nil { // changed in place
		b := *it.Bg
		s.Bg = &b
	}
	if it.Todo != nil { // shares its lists with the chat's tasks
		var t Todo
		json.Unmarshal(mustJSON(it.Todo), &t)
		s.Todo = &t
	}
	return s
}

// same: nothing in the item changed. TestSavedItemSame fails for a field forgotten here.
func (s *savedItem) same(b *Item) bool {
	a := &s.Item
	return a.ID == b.ID && a.Kind == b.Kind && a.State == b.State && a.Text == b.Text && a.Result == b.Result &&
		a.TS.Equal(b.TS) && slices.Equal(a.Images, b.Images) && slices.Equal(a.Files, b.Files) && slices.Equal(a.Secrets, b.Secrets) &&
		a.Takeable == b.Takeable && a.From == b.From && a.Re == b.Re && a.Chat == b.Chat && s.todo == b.Todo &&
		a.Tool == b.Tool && a.ToolID == b.ToolID && bytes.Equal(a.Input, b.Input) && a.InputRaw == b.InputRaw &&
		a.Title == b.Title && a.TitleRu == b.TitleRu && a.Pictures == b.Pictures && a.Parent == b.Parent &&
		(a.Bg == nil) == (b.Bg == nil) && (a.Bg == nil || *a.Bg == *b.Bg) &&
		a.RequestID == b.RequestID && a.Answer == b.Answer && a.Review == b.Review && a.Summary == b.Summary && a.Auto == b.Auto &&
		a.DurationMS == b.DurationMS && a.CostUSD == b.CostUSD && a.Session == b.Session && a.About == b.About && a.Turns == b.Turns &&
		a.Error == b.Error && a.SignIn == b.SignIn && a.Until == b.Until && a.Limit == b.Limit && a.GoesOn == b.GoesOn && a.Cut == b.Cut && a.Veiled == b.Veiled && a.Settled == b.Settled && a.Thread == b.Thread && a.Answers == b.Answers && a.By == b.By && a.Member == b.Member && slices.Equal(a.News, b.News)
}

// json is the item for the file. One that can't be written mustn't take the others with it.
func (s *savedItem) json() json.RawMessage {
	if b, err := json.Marshal(&s.Item); err == nil {
		return b
	}
	it := s.Item
	it.InputRaw, it.Input, it.CostUSD, it.Review = string(it.Input), nil, 0, nil
	log.Printf("item %s (%s) can't be saved as it is, only its text", it.ID, it.Kind)
	return mustJSON(&it)
}

func savedJSON(m ChatMeta) []byte {
	b, err := json.Marshal(m)
	if err != nil { // a cost that's no number
		log.Printf("chat %s: its costs can't be saved: %v", m.ID, err)
		m.CostUSD, m.SessionCost, m.Left = 0, 0, nil
		b = mustJSON(m)
	}
	return b
}

// tailLine is one save: taken whole or not at all.
type tailLine struct {
	Gen  string            `json:"gen,omitempty"` // the first line: the .json it goes on from
	Del  []string          `json:"del,omitempty"`
	Put  []json.RawMessage `json:"put,omitempty"` // in the place of the item with that ID, or at the end
	Meta json.RawMessage   `json:"meta,omitempty"`
}

var crcTable = crc32.MakeTable(crc32.Castagnoli)

func (l tailLine) bytes() []byte {
	data, _ := json.Marshal(l)
	return fmt.Appendf(nil, "%08x %s\n", crc32.Checksum(data, crcTable), data)
}

// saveJob is the chat at one moment.
type saveJob struct {
	dir   string
	items []*savedItem
	meta  []byte
	line  []byte // what changed since the job before; none: all of it has to be written
	fold  bool   // leave no tail
}

// chatFile is where a chat is saved.
type chatFile struct {
	// under c.mu
	kept     []*savedItem // as last handed over; nil: not saved since it was read
	keptMeta []byte
	keptDir  string

	queue struct {
		sync.Mutex
		jobs []saveJob
	}

	io      sync.Mutex // whoever writes; c.mu is never taken in it
	id      string
	dir     string
	gen     string // the .json's number; "": what's on disk isn't known, so it's written whole
	size    int64  // of the .json
	tail    int64
	pending []byte // lines the disk didn't take
	refused time.Time
	err     error // of the last save
	gone    bool  // deleted for good
}

// handOver queues the chat as it is now, if anything changed. Caller holds c.mu.
func (c *Chat) handOver(fold bool) {
	f := &c.file
	dir := c.savedIn()
	c.meta.Answering = c.answering()
	meta := savedJSON(c.meta)
	job := saveJob{dir: dir, meta: meta, fold: fold}
	line, whole := tailLine{}, f.kept == nil || f.keptDir != dir || len(c.index) != len(c.items)
	next := make([]*savedItem, 0, len(c.items))
	if !whole {
		j := 0
		for _, s := range f.kept {
			switch _, there := c.index[s.ID]; {
			case j < len(c.items) && c.items[j].ID == s.ID:
				if !s.same(c.items[j]) {
					s = keepItem(c.items[j])
					line.Put = append(line.Put, s.json())
				}
				next = append(next, s)
				j++
			case !there:
				line.Del = append(line.Del, s.ID)
			default:
				whole = true // in another order
			}
			if whole {
				break
			}
		}
		for _, it := range c.items[j:] {
			if whole {
				break
			}
			s := keepItem(it)
			line.Put = append(line.Put, s.json())
			next = append(next, s)
		}
	}
	if whole {
		next = next[:0]
		for _, it := range c.items {
			next = append(next, keepItem(it))
		}
	} else {
		if !bytes.Equal(meta, f.keptMeta) {
			line.Meta = meta
		}
		if len(line.Put)+len(line.Del)+len(line.Meta) > 0 {
			job.line = line.bytes()
		} else if !fold && c.saveFails == nil {
			return
		}
	}
	job.items = next
	if whole {
		job.line = nil
	} else if job.line == nil {
		job.line = []byte{} // nothing new, but the disk may lack what came before
	}
	f.kept, f.keptMeta, f.keptDir = next, meta, dir
	f.queue.Lock()
	f.queue.jobs = append(f.queue.jobs, job)
	f.queue.Unlock()
	if checkKept != nil {
		checkKept(c)
	}
}

// For the tests: whether what's handed over is the chat, and whether the disk has just that; and each chat made, to end it with its test.
var (
	chatMade   func(*Chat)
	checkKept  func(*Chat)
	checkSaved func(path string, j saveJob)
)

// flush writes what's queued, in its order, and says whether the disk has all of it.
func (f *chatFile) flush() error {
	f.io.Lock()
	defer f.io.Unlock()
	for {
		f.queue.Lock()
		if len(f.queue.jobs) == 0 {
			f.queue.jobs = nil
			f.queue.Unlock()
			return f.err
		}
		job := f.queue.jobs[0]
		f.queue.jobs = f.queue.jobs[1:]
		f.queue.Unlock()
		if !f.gone {
			if f.err = f.write(job); f.err == nil && checkSaved != nil {
				checkSaved(filepath.Join(f.dir, f.id+".json"), job)
			}
		}
	}
}

// write: caller holds f.io.
func (f *chatFile) write(j saveJob) error {
	if j.line == nil || f.dir != j.dir {
		f.gen = "" // not to be gone on from
	}
	if f.gen == "" {
		return f.whole(j)
	}
	long := f.tail+int64(len(f.pending)+len(j.line)) > max(tailLeast, f.size/2)
	some := f.tail > 0 || len(f.pending)+len(j.line) > 0
	if some && (j.fold || (long || !useTails()) && time.Since(f.refused) > foldAgain) {
		err := f.whole(j)
		if err == nil {
			return nil
		}
		f.refused = time.Now() // a line may still fit where the whole doesn't
		log.Printf("chat %s: not written whole: %v", f.id, err)
	}
	return f.add(j.line)
}

// savedWhole is the .json's end, after the items and the meta.
func savedWhole(j saveJob) []byte {
	var b bytes.Buffer
	b.WriteString(`{"items":[`)
	for i, s := range j.items {
		if i > 0 {
			b.WriteByte(',')
		}
		b.Write(s.json())
	}
	b.WriteString(`],"meta":`)
	b.Write(j.meta)
	return b.Bytes()
}

// whole writes the .json anew; the tail is over with it.
func (f *chatFile) whole(j saveJob) error {
	path := filepath.Join(j.dir, f.id+".json")
	data := savedWhole(j)
	if f.gen == "" && f.dir != j.dir { // the first time since it was read: often nothing changed (a server that stops)
		if g, ok := sameSaved(path, data); ok && !isFile(tailPath(path)) {
			f.dir, f.gen, f.size, f.tail, f.pending = j.dir, g, int64(len(data)), 0, nil
			return nil
		}
	}
	os.MkdirAll(j.dir, 0o700)
	gen := newGen()
	data = fmt.Appendf(data, `,"gen":%q,"was":%q}`, gen, f.gen)
	if err := writeAside(path, data); err != nil {
		return err
	}
	syncDir(j.dir) // before the tail goes
	os.Remove(tailPath(path))
	f.dir, f.gen, f.size, f.tail, f.pending, f.refused = j.dir, gen, int64(len(data)), 0, nil, time.Time{}
	return nil
}

// sameSaved: the file has just this, and its number.
func sameSaved(path string, data []byte) (gen string, ok bool) {
	old, err := os.ReadFile(path)
	if err != nil || !bytes.HasPrefix(old, data) {
		return "", false
	}
	var end struct{ Gen string }
	rest := bytes.TrimPrefix(old[len(data):], []byte(","))
	if json.Unmarshal(append([]byte("{"), rest...), &end) != nil {
		return "", false
	}
	return end.Gen, true // "" in a file from before: the next change writes it whole
}

// add puts a line at the tail's end.
func (f *chatFile) add(line []byte) error {
	if f.pending = append(f.pending, line...); len(f.pending) == 0 {
		return nil
	}
	path := tailPath(filepath.Join(f.dir, f.id+".json"))
	data, flags := f.pending, os.O_WRONLY|os.O_APPEND
	if f.tail == 0 {
		data, flags = append(tailLine{Gen: f.gen}.bytes(), data...), os.O_WRONLY|os.O_CREATE|os.O_TRUNC
	}
	t, err := os.OpenFile(path, flags, 0o600)
	if errors.Is(err, os.ErrNotExist) {
		f.gen = "" // somebody took it away
	}
	if err == nil {
		_, err = t.Write(data)
		if err = cmp.Or(err, syncFile(t)); err != nil && t.Truncate(f.tail) != nil {
			f.gen = "" // half a line may be there: all anew
		}
		err = cmp.Or(err, t.Close())
	}
	if err != nil {
		if int64(len(f.pending)) > max(tailLeast, f.size) {
			f.gen, f.pending = "", nil // written whole when there's room again
		}
		return err
	}
	if f.tail == 0 {
		syncDir(f.dir)
	}
	f.tail += int64(len(data))
	f.pending = nil
	return nil
}

// remove deletes what's saved in a folder; for good: nothing is saved after it.
func (f *chatFile) remove(dir string, good bool) {
	f.io.Lock()
	defer f.io.Unlock()
	f.gone = f.gone || good
	path := filepath.Join(dir, f.id+".json")
	os.Remove(tailPath(path))
	os.Remove(path)
}

func tailPath(path string) string { return strings.TrimSuffix(path, ".json") + ".tail" }

func newGen() string {
	b := make([]byte, 8)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// ---- saving a chat ----

func (c *Chat) scheduleSave() { c.saveIn(time.Second) }

func (c *Chat) saveIn(wait time.Duration) {
	if c.released {
		c.comeBack()
	}
	if c.saveTimer != nil {
		return
	}
	c.saveTimer = time.AfterFunc(wait, func() {
		c.mu.Lock()
		c.saveTimer = nil
		if !c.saves() {
			c.mu.Unlock()
			return
		}
		c.handOver(false)
		c.mu.Unlock()
		err := c.file.flush()
		c.mu.Lock()
		c.saved(err)
		c.mu.Unlock()
	})
}

// saves: a chat is saved where it belongs: chats/, or chats/deleted/ once deleted; a task's conversation in rooms/, and
// none once it's deleted.
func (c *Chat) saves() bool { return !c.down && !c.released && !(c.isRoom() && c.deleted) }

// writeLocked saves the chat before it returns. Caller holds c.mu.
func (c *Chat) writeLocked() error { return c.writeNow(false) }

func (c *Chat) writeNow(fold bool) error {
	if c.released {
		c.comeBack()
	}
	if !c.saves() {
		return nil
	}
	c.handOver(fold)
	err := c.file.flush()
	c.saved(err)
	return err
}

// foldTail has all of the chat in its .json, for what reads only that (the daily copy).
func (c *Chat) foldTail() error {
	c.mu.Lock()
	if !c.saves() || c.file.kept == nil { // not saved since it was read, when it had no tail
		c.mu.Unlock()
		return nil
	}
	c.handOver(true)
	c.mu.Unlock()
	f := &c.file
	if err := f.flush(); err != nil {
		return err
	}
	f.io.Lock()
	defer f.io.Unlock()
	if f.tail > 0 {
		return fmt.Errorf("chat %s can't be written whole", f.id)
	}
	return nil
}

// saveTrouble is a chat the disk doesn't take.
type saveTrouble struct {
	since time.Time
	tries int
	told  bool
}

const (
	saveRetry = 5 * time.Second
	saveSlow  = time.Minute
)

// saved: what came of it. The user hears of it once it has failed again, and when it's over. Caller holds c.mu.
func (c *Chat) saved(err error) {
	if err == nil {
		if t := c.saveFails; t != nil {
			c.saveFails = nil
			log.Printf("chat %s: saved again, after %s", c.meta.ID, time.Since(t.since).Round(time.Second))
			if t.told {
				c.put(&Item{ID: c.newID("n"), Kind: "notice", Text: "This chat is saved again"})
			}
		}
		return
	}
	t := c.saveFails
	if t == nil {
		t = &saveTrouble{since: time.Now()}
		c.saveFails = t
	}
	if t.tries++; t.tries <= 3 || t.tries%60 == 0 {
		log.Printf("chat %s (%s): NOT SAVED: %v", c.meta.ID, c.name(), err)
	}
	if t.tries >= 2 && !t.told {
		t.told = true
		text := "This chat isn't being saved: " + diskTrouble(err) + ". It goes on being tried; until it works, a restart would lose what is new here"
		c.put(&Item{ID: c.newID("n"), Kind: "notice", Text: text, State: "error"})
		id := c.meta.ID
		if c.isRoom() {
			id = c.meta.Of
		}
		tellTrouble(id, text)
	}
	if c.saveTimer != nil { // put has just set it to a second
		c.saveTimer.Stop()
		c.saveTimer = nil
	}
	c.saveIn(map[bool]time.Duration{true: saveRetry, false: saveSlow}[t.tries < 5])
}

func diskTrouble(err error) string {
	switch {
	case errors.Is(err, syscall.ENOSPC), errors.Is(err, syscall.EDQUOT):
		return "no room is left on the disk"
	case errors.Is(err, fs.ErrPermission), errors.Is(err, syscall.EROFS):
		return "its folder can't be written to"
	}
	return err.Error()
}

var (
	troubleMu sync.Mutex
	troubleAt time.Time
)

// tellTrouble notifies the phones, once an hour at most: when the disk is full, every chat says so.
func tellTrouble(chat, text string) {
	troubleMu.Lock()
	defer troubleMu.Unlock()
	if time.Since(troubleAt) < time.Hour {
		return
	}
	troubleAt = time.Now()
	go notify(pushNote{Chat: chat, Title: "Lunokod", Body: text, BodyRu: russian(text)})
}

// ---- reading it ----

type savedChat struct {
	Meta  ChatMeta `json:"meta"`
	Items []*Item  `json:"items"`
	Todos []Todo   `json:"todos"` // from before Dec 23 (migrateTasks)
	Done  []Todo   `json:"done_todos"`
	Gen   string   `json:"gen"`
	Was   string   `json:"was"`

	tailed bool // some of it is in the tail
	lost   int  // lines of the tail that can't be read
}

func parseChat(data []byte) (*savedChat, error) {
	var s savedChat
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, err
	}
	if s.Meta.ID == "" || slices.Contains(s.Items, nil) {
		return nil, errors.New("not a chat")
	}
	return &s, nil
}

// readTail lays the tail over the chat. A line cut off by a crash or a lost power isn't taken, those before and after it are.
// stray: the tail is of another .json, written since by an older server or put there from a copy; of such a one only the
// messages the chat lacks are taken.
func (s *savedChat) readTail(data []byte) (stray bool) {
	lines := bytes.Split(data, []byte("\n"))
	at := map[string]int{}
	for i, it := range s.Items {
		at[it.ID] = i
	}
	drop := map[string]bool{}
	first := true
	for _, raw := range lines {
		if len(raw) == 0 {
			continue
		}
		var l tailLine
		sum, body, ok := bytes.Cut(raw, []byte(" "))
		if !ok || string(sum) != fmt.Sprintf("%08x", crc32.Checksum(body, crcTable)) || json.Unmarshal(body, &l) != nil {
			s.lost++
			continue
		}
		if l.Gen != "" {
			if first && l.Gen == s.Was {
				return false // all of it is in the .json
			}
			stray = l.Gen != s.Gen
			first = false
			continue
		}
		if first { // its first line is lost, so whose it is isn't known
			stray, first = true, false
		}
		s.tailed = true
		if !stray {
			for _, id := range l.Del {
				if _, ok := at[id]; ok {
					drop[id] = true
				}
			}
			if len(l.Meta) > 0 {
				var m ChatMeta
				if json.Unmarshal(l.Meta, &m) == nil && m.ID == s.Meta.ID {
					s.Meta = m
				}
			}
		}
		for _, p := range l.Put {
			var it Item
			if json.Unmarshal(p, &it) != nil || it.ID == "" {
				continue
			}
			i, had := at[it.ID]
			switch {
			case had && !stray && !drop[it.ID]:
				s.Items[i] = &it
			case had && !stray: // deleted, then there again: at the end
				s.Items[i] = &Item{}
				delete(drop, it.ID)
				at[it.ID] = len(s.Items)
				s.Items = append(s.Items, &it)
			case !had && !stray:
				at[it.ID] = len(s.Items)
				s.Items = append(s.Items, &it)
			case !had:
				k := slices.IndexFunc(s.Items, func(o *Item) bool { return o.TS.After(it.TS) })
				if k < 0 {
					k = len(s.Items)
				}
				s.Items = slices.Insert(s.Items, k, &it)
				for id, n := range at {
					if n >= k {
						at[id] = n + 1
					}
				}
				at[it.ID] = k
			}
		}
	}
	s.Items = slices.DeleteFunc(s.Items, func(it *Item) bool { return it.ID == "" || drop[it.ID] })
	return stray
}

// readChat reads a saved chat with its tail, writing nothing, unless the file is damaged and this is the server (mend).
func readChat(path string) (*savedChat, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	s, err := parseChat(data)
	from := ""
	if err != nil {
		if data, from = mend(path, func(b []byte) bool { _, err := parseChat(b); return err == nil }); data == nil {
			return nil, err
		}
		s, _ = parseChat(data)
	}
	if tail, err := os.ReadFile(tailPath(path)); err == nil {
		stray := s.readTail(tail)
		if s.lost > 0 {
			log.Printf("chat %s: %d saves in its tail were cut off or are damaged", s.Meta.ID, s.lost)
		}
		if ownsState && (stray || s.lost > 0) {
			log.Printf("chat %s: its tail (stray: %v) is kept as %s", s.Meta.ID, stray, keepDamaged(tailPath(path), tail))
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err // written over, it would be lost
	}
	if from != "" {
		s.Items = append(s.Items, &Item{ID: "n-mended-" + newGen(), Kind: "notice", State: "error", TS: time.Now(),
			Text: "This chat's file was damaged. It's back from the copy of " + from + ": what came after that may be missing"})
	}
	return s, nil
}

// foldTails puts what a crash left in the tails into the chats, at the start: the .json is whole again for any version.
func foldTails() {
	for _, dir := range []string{chatsDir(), roomsDir(), topicsDir()} {
		tails, _ := filepath.Glob(filepath.Join(dir, "*.tail"))
		for _, t := range tails {
			id := strings.TrimSuffix(filepath.Base(t), ".tail")
			c := getChat(id)
			if c == nil {
				log.Printf("%s: a tail without its chat stays", t)
				continue
			}
			c.mu.Lock()
			err := c.writeNow(true)
			c.mu.Unlock()
			if err == nil {
				log.Printf("chat %s: read with its tail, after a stop that wasn't orderly", id)
			}
		}
	}
}

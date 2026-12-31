package main

import (
	"bufio"
	"bytes"
	"cmp"
	"compress/gzip"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"io"
	"iter"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

// Only the end of a chat is in memory and in its .json (saving.go). What's older is in pages, <id>/0001.page and on, about 1 MB
// of items each: gzip, a line that says what's in it, then a line for each item. A page is written once, read back and compared
// before its items leave the .json, and never changed after, so the daily copy only links it (docs/storage.md, Pages).
//
// An item may be in a page and in the .json too: the server ended in between, or the .json was put back from a copy. The page's counts.

var pageSize = 1 << 20 // of a page's JSON, about; keepBytes goes by it. The tests make it smaller.

func pageLeast() int { return pageSize / 2 }
func keepBytes() int { return 3 * pageSize }

const (
	keepItems = 300              // these stay in memory at least, and all from the last cut on (snapshotFrom),
	keepLeast = 100              // unless that's longer than keepBytes: then at least these
	pageQuiet = 10 * time.Minute // nothing newer goes into a page
	pageExt   = ".page"
)

// pagesReady: the copy from before the first page is there (backup.go). Until then none is made.
var pagesReady atomic.Bool

type pageHead struct {
	Page     int       `json:"page"`
	Chat     string    `json:"chat"`
	Count    int       `json:"count"`
	Messages int       `json:"messages"` // countMessages
	First    time.Time `json:"first"`
	// What tallySession needs of it: whether a session began in it, and since then, or since its beginning, the cost and the answers.
	Fresh time.Time `json:"fresh,omitzero"`
	Cost  float64   `json:"cost,omitempty"`
	Turns int       `json:"turns,omitempty"`
	IDs   []byte    `json:"ids"` // idSum of each item, sorted
}

// page is what's in memory of one.
type page struct {
	pageHead
	ids  []uint32
	path string
	lost bool // its file can't be read
}

func idSum(id string) uint32 {
	h := fnv.New32a()
	io.WriteString(h, id)
	return h.Sum32()
}

func pagePath(dir, id string, n int) string {
	return filepath.Join(dir, id, fmt.Sprintf("%04d%s", n, pageExt))
}

// ---- a page's file ----

func packPage(chat string, n int, items []*Item, lines []json.RawMessage) []byte {
	h := pageHead{Page: n, Chat: chat, Count: len(items), Messages: countMessages(forApps(items)), First: items[0].TS}
	sums := make([]uint32, len(items))
	for i, it := range items {
		sums[i] = idSum(it.ID)
		switch it.Kind {
		case "fresh":
			h.Fresh, h.Cost, h.Turns = it.TS, 0, 0
		case "turn":
			h.Cost += it.CostUSD
			if it.State != "quiet" {
				h.Turns++
			}
		}
	}
	slices.Sort(sums)
	for _, s := range sums {
		h.IDs = binary.LittleEndian.AppendUint32(h.IDs, s)
	}
	var out bytes.Buffer
	z := gzip.NewWriter(&out) // the head is packed by itself, to be read alone; gunzip gives both
	z.Write(append(mustJSON(h), '\n'))
	z.Close()
	z.Reset(&out)
	for _, l := range lines {
		z.Write(l)
		z.Write([]byte("\n"))
	}
	z.Close()
	return out.Bytes()
}

func readHead(r io.Reader) (h pageHead, ids []uint32, err error) {
	z, err := gzip.NewReader(bufio.NewReader(r))
	if err != nil {
		return h, nil, err
	}
	z.Multistream(false)
	data, err := io.ReadAll(z)
	if err == nil {
		err = json.Unmarshal(data, &h)
	}
	if err == nil && (h.Page == 0 || h.Count == 0 || len(h.IDs) != 4*h.Count) {
		err = errors.New("not a page")
	}
	if err != nil {
		return h, nil, err
	}
	ids = make([]uint32, h.Count)
	for i := range ids {
		ids[i] = binary.LittleEndian.Uint32(h.IDs[4*i:])
	}
	h.IDs = nil
	return h, ids, nil
}

// pageLines is all of a page: its items' JSON as it was written.
func pageLines(data []byte) ([][]byte, error) {
	h, _, err := readHead(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	z, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	all, err := io.ReadAll(z) // the sums are checked at the end of each part
	if err != nil {
		return nil, err
	}
	lines := bytes.Split(bytes.TrimSuffix(all, []byte("\n")), []byte("\n"))[1:]
	if len(lines) != h.Count {
		return nil, fmt.Errorf("a page of %d items has %d", h.Count, len(lines))
	}
	return lines, nil
}

func parsePage(data []byte) ([]*Item, error) {
	lines, err := pageLines(data)
	if err != nil {
		return nil, err
	}
	items := make([]*Item, len(lines))
	for i, l := range lines {
		if err := json.Unmarshal(l, &items[i]); err != nil {
			return nil, err
		}
		if items[i] == nil || items[i].ID == "" {
			return nil, errors.New("not an item")
		}
	}
	return items, nil
}

func goodPage(data []byte) bool { _, err := parsePage(data); return err == nil }

// ---- a chat's pages ----

// savedIn is the folder the chat is saved in. Caller holds c.mu.
func (c *Chat) savedIn() string {
	switch {
	case c.isRoom():
		return roomsDir()
	case c.deleted:
		return deletedDir()
	case c.isTopic():
		return topicsDir()
	}
	return chatsDir()
}

// takePages finds the chat's pages, and gives back its items without those that are in one. Nobody else has the chat yet.
func (c *Chat) takePages(dir string, items []*Item) []*Item {
	id := c.meta.ID
	folder := filepath.Join(dir, id)
	if _, err := os.Stat(folder); err != nil && dir == chatsDir() && ownsState {
		if aside := filepath.Join(deletedDir(), id); isDir(aside) { // the server ended while the chat was being deleted
			log.Printf("chat %s: its pages are taken back from the deleted ones: %v", id, os.Rename(aside, folder))
		}
	}
	last := c.meta.Pages
	files, _ := filepath.Glob(filepath.Join(folder, "*"+pageExt))
	for _, f := range files {
		if n, err := strconv.Atoi(strings.TrimSuffix(filepath.Base(f), pageExt)); err == nil {
			last = max(last, n)
		}
	}
	for n := 1; n <= last; n++ {
		c.pages = append(c.pages, openPage(pagePath(dir, id, n), n))
	}
	c.meta.Pages = last
	if last == 0 {
		return items
	}
	paged := map[*page]map[string]bool{}
	return slices.DeleteFunc(items, func(it *Item) bool {
		for _, p := range c.pagesWith(it.ID) {
			if paged[p] == nil {
				paged[p] = map[string]bool{}
				for _, x := range p.items() {
					paged[p][x.ID] = true
				}
			}
			if paged[p][it.ID] {
				return true
			}
		}
		return false
	})
}

func openPage(path string, n int) *page {
	p := &page{path: path}
	read := func() error {
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		p.pageHead, p.ids, err = readHead(f)
		return err
	}
	err := read()
	if err != nil {
		if data, _ := mend(path, goodPage); data != nil {
			err = read()
		}
	}
	if err != nil {
		log.Printf("%s: this part of the chat CAN'T BE READ: %v", path, err)
		p.lost = true
	}
	p.Page = n
	return p
}

// lostID is the item's that stands for a page that can't be read; the app asks for what's before it.
func (p *page) lostID() string { return fmt.Sprintf("n-page-%d", p.Page) }

// items reads the page. One that can't be read says so in its place.
func (p *page) items() []*Item {
	data, err := os.ReadFile(p.path)
	var items []*Item
	if err == nil {
		items, err = parsePage(data)
	}
	if err != nil {
		if data, _ = mend(p.path, goodPage); data != nil {
			items, err = parsePage(data)
		}
	}
	if err != nil {
		log.Printf("%s can't be read: %v", p.path, err)
		return []*Item{{ID: p.lostID(), Kind: "notice", State: "error", TS: p.First,
			Text: "This part of the conversation can't be read from the disk. Its file is kept"}}
	}
	for _, it := range items {
		it.nameCommand()
	}
	return items
}

// pagesWith is the pages that may have the item, the newest first; hardly ever one that doesn't.
func (c *Chat) pagesWith(id string) []*page {
	if len(c.pages) == 0 {
		return nil
	}
	var out []*page
	sum := idSum(id)
	for _, p := range slices.Backward(c.pages) {
		if _, ok := slices.BinarySearch(p.ids, sum); ok || id == p.lostID() {
			out = append(out, p)
		}
	}
	return out
}

// find is the item, however old. One from a page is a copy: a change of it isn't kept. Caller holds c.mu.
func (c *Chat) find(id string) *Item {
	if it := c.item(id); it != nil {
		return it
	}
	for _, p := range c.pagesWith(id) {
		for _, it := range p.items() {
			if it.ID == id {
				return it
			}
		}
	}
	return nil
}

// backward is the whole chat, the latest first; the pages are read only as far as it's asked for. Caller holds c.mu.
func (c *Chat) backward() iter.Seq[*Item] {
	return func(yield func(*Item) bool) {
		for i := len(c.items) - 1; i >= 0; i-- {
			if !yield(c.items[i]) {
				return
			}
		}
		for _, p := range slices.Backward(c.pages) {
			for _, it := range slices.Backward(p.items()) {
				if !yield(it) {
					return
				}
			}
		}
	}
}

// itemsFrom is the chat's items from some place before the latest one that is it, or all of them. Caller holds c.mu.
func (c *Chat) itemsFrom(is func(*Item) bool) []*Item {
	items := c.items
	for i := len(c.pages) - 1; i >= 0 && !slices.ContainsFunc(items, is); i-- {
		items = append(c.pages[i].items(), items...)
	}
	return items
}

func isFresh(it *Item) bool { return it.Kind == "fresh" }

// whole is all of it. Caller holds c.mu.
func (c *Chat) whole() []*Item { return c.itemsFrom(func(*Item) bool { return false }) }

// pagedMessages counts the messages in the first n pages.
func (c *Chat) pagedMessages(n int) int {
	sum := 0
	for _, p := range c.pages[:n] {
		if sum += p.Messages; p.lost {
			sum++
		}
	}
	return sum
}

// pagedTally is what tallySession begins with: the session's cost and answers in the pages, and when it began.
func (c *Chat) pagedTally() (cost float64, turns int, since time.Time) {
	for _, p := range c.pages {
		if !p.Fresh.IsZero() {
			cost, turns, since = 0, 0, p.Fresh
		} else if since.IsZero() {
			since = p.First
		}
		cost, turns = cost+p.Cost, turns+p.Turns
	}
	return cost, turns, since
}

// ---- making them ----

// goesOn: the item may still change.
func goesOn(it *Item) bool {
	switch it.State {
	case "queued", "running", "streaming", "pending":
		return true
	}
	return it.Bg != nil && it.Bg.Status == "running" || it.Veiled
}

func roughSize(it *Item) int {
	n := 250 + len(it.Text) + len(it.Input) + len(it.Result) + len(it.Summary) + len(it.InputRaw)
	for _, s := range it.Images {
		n += len(s)
	}
	return n
}

// toPage is how many of the first items make the next page, 0 for none. Caller holds c.mu.
func (c *Chat) toPage() int {
	n := len(c.items)
	from := min(snapshotFrom(c.items), n-keepItems)
	size, at := 0, n
	for ; at > 0 && size < keepBytes(); at-- {
		size += roughSize(c.items[at-1])
	}
	from = max(from, min(at, n-keepLeast))
	size = 0
	for i := 0; i < from; i++ {
		if it := c.items[i]; goesOn(it) || time.Since(it.TS) < pageQuiet {
			from = i
			break
		}
		if size += roughSize(c.items[i]); size >= pageSize {
			return i + 1
		}
	}
	if size < pageLeast() {
		return 0
	}
	return from
}

// quiet: nothing goes on in the chat, and all of it is saved. Caller holds c.mu.
func (c *Chat) quiet() bool {
	return !c.busy() && !c.busyInBackground() && len(c.queued)+len(c.heldBack) == 0 && c.compacting == nil && c.saves() && c.saveFails == nil && !c.deleted
}

// makePage moves the chat's oldest items into a page, if there are enough of them. No lock held.
func (c *Chat) makePage() (made bool, err error) {
	if !ownsState || !pagesReady.Load() || !useTails() {
		return false, nil
	}
	if !backupMu.TryLock() { // a copy being made would get the .json without them, and not the page
		return false, nil
	}
	defer backupMu.Unlock()
	c.mu.Lock()
	k := 0
	if c.quiet() {
		k = c.toPage()
	}
	if k == 0 {
		c.mu.Unlock()
		return false, nil
	}
	c.handOver(false)
	old, n, dir := c.file.kept[:k:k], len(c.pages)+1, c.savedIn()
	c.mu.Unlock()
	if err := c.file.flush(); err != nil {
		return false, err // tried again by itself
	}

	items, lines := make([]*Item, k), make([]json.RawMessage, k)
	for i, s := range old {
		items[i], lines[i] = &s.Item, s.json()
	}
	path := pagePath(dir, c.meta.ID, n)
	if isFile(path) {
		return false, fmt.Errorf("%s is there already", path)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return false, err
	}
	draft := path + ".new" // nobody reads it under this name
	defer os.Remove(draft)
	if err := writeAside(draft, packPage(c.meta.ID, n, items, lines)); err != nil {
		return false, err
	}
	p, err := checkPage(draft, lines)
	if err != nil {
		return false, fmt.Errorf("%s isn't what was written, and isn't used: %w", draft, err)
	}
	p.path = path

	c.mu.Lock()
	same := c.quiet() && c.savedIn() == dir && len(c.pages) == n-1 && len(c.items) > k && len(c.file.kept) >= k
	for i := 0; same && i < k; i++ {
		same = c.file.kept[i] == old[i] && old[i].same(c.items[i])
	}
	if !same {
		c.mu.Unlock()
		return false, nil // the next time
	}
	if err := os.Rename(draft, path); err != nil {
		c.mu.Unlock()
		return false, err
	}
	syncDir(filepath.Dir(path))
	syncDir(dir)
	c.pages = append(c.pages, p)
	c.meta.Pages = n
	c.items = slices.Clone(c.items[k:]) // the old list would hold on to them
	clear(c.index)
	for i, it := range c.items {
		c.index[it.ID] = i
	}
	c.forgetEvents(items)
	c.handOver(true)
	c.mu.Unlock()
	err = c.file.flush()
	c.mu.Lock()
	c.saved(err)
	c.mu.Unlock()
	return true, err
}

// checkPage reads a page from the disk and compares it with what it should have.
func checkPage(path string, lines []json.RawMessage) (*page, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	got, err := pageLines(data)
	if err != nil {
		return nil, err
	}
	if !slices.EqualFunc(got, lines, func(a []byte, b json.RawMessage) bool { return bytes.Equal(a, b) }) {
		return nil, errors.New("its items differ")
	}
	if _, err := parsePage(data); err != nil {
		return nil, err
	}
	p := &page{path: path}
	p.pageHead, p.ids, err = readHead(bytes.NewReader(data))
	return p, err
}

// forgetEvents drops the events up to the last one about these items: they'd hold on to them. Caller holds c.mu.
func (c *Chat) forgetEvents(items []*Item) {
	ids := map[string]bool{}
	for _, it := range items {
		ids[it.ID] = true
	}
	for i, ev := range slices.Backward(c.ring) {
		if ids[ev.ID] || ev.Item != nil && ids[ev.Item.ID] {
			c.ring = slices.Clone(c.ring[i+1:])
			return
		}
	}
}

// ---- tasks' conversations leave the memory ----

const roomRest = 10 * time.Minute

// Of the rooms not in memory, with chatsMu: how far each's events had got, so that an app that has them all is told so, and one
// that lacks some isn't.
var roomSeq = map[string]int64{}

// countOn: a conversation read from disk goes on from the number it had when it left the memory; not there yet in this run, from
// firstSeq. Caller holds chatsMu.
func (c *Chat) countOn() {
	if n, ok := roomSeq[c.meta.ID]; ok {
		c.seq = n
		delete(roomSeq, c.meta.ID)
	}
}

// among is where a task's conversation or a topic is while it's in memory. Caller holds chatsMu.
func (c *Chat) among() map[string]*Chat {
	if c.isTopic() {
		return topics
	}
	return rooms
}

// restRoom lets go of a conversation nobody looks at, where nothing goes on: a task's, or a topic that has left the list. No lock held.
func restRoom(r *Chat) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.ofProject() || r.isTopic() && r.topicFresh() || r.released || !r.quiet() || r.proc != nil || len(r.subs) > 0 || time.Since(r.lastUse) < roomRest || r.meta.Cut != nil {
		return false
	}
	chatsMu.Lock()
	asked := time.Since(r.asked) < roomRest
	chatsMu.Unlock()
	if asked {
		return false
	}
	r.letGo()
	if r.writeNow(true) != nil {
		return false
	}
	if r.saveTimer != nil {
		r.saveTimer.Stop()
		r.saveTimer = nil
	}
	chatsMu.Lock()
	defer chatsMu.Unlock()
	if r.among()[r.meta.ID] != r || time.Since(r.asked) < roomRest {
		return false
	}
	if r.isTopic() {
		topicRows[r.meta.ID] = r.topicRow()
	}
	delete(r.among(), r.meta.ID)
	roomSeq[r.meta.ID] = r.seq
	r.released = true
	return true
}

// comeBack: something held on to a conversation that had left the memory, and has now changed it. Caller holds c.mu.
func (c *Chat) comeBack() {
	chatsMu.Lock()
	other := c.among()[c.meta.ID]
	if other == nil {
		c.among()[c.meta.ID] = c
		delete(topicRows, c.meta.ID)
		c.asked = time.Now()
		c.released = false
	}
	chatsMu.Unlock()
	if other == nil {
		return
	}
	log.Printf("room %s: changed after it left the memory, and read again since; what's new in it goes over", c.meta.ID)
	items := []*Item{}
	for _, it := range c.items {
		items = append(items, &keepItem(it).Item)
	}
	go func() {
		other.mu.Lock()
		defer other.mu.Unlock()
		for _, it := range items {
			if had := other.item(it.ID); had == nil || !keepItem(it).same(had) {
				other.put(it)
			}
		}
	}()
}

// restLoop keeps the memory small: old parts of the chats go into pages, conversations at rest out of it.
func restLoop() {
	time.Sleep(30 * time.Second) // the start has enough to do
	for ; ; time.Sleep(time.Minute) {
		restOnce()
	}
}

func restOnce() {
	pages, start := 0, time.Now()
	for _, c := range everyChat() {
		for !restarting.Load() {
			made, err := c.makePage()
			if err != nil {
				log.Printf("chat %s: its old part stays where it is for now: %v", c.meta.ID, err)
			}
			if !made || err != nil {
				break
			}
			pages++
			time.Sleep(20 * time.Millisecond) // others want the disk too
		}
	}
	if pages > 0 {
		log.Printf("%d pages made of the chats' old parts, in %s", pages, time.Since(start).Round(time.Millisecond))
	}
	working := map[string]bool{}
	for _, c := range allChats() {
		c.mu.Lock()
		for _, j := range c.auto().Jobs {
			if i := c.todoAt(j.Task); i >= 0 {
				working[c.todos[i].Room] = true
			}
		}
		for id := range c.opening {
			if i := c.todoAt(id); i >= 0 {
				working[c.todos[i].Room] = true
			}
		}
		c.mu.Unlock()
	}
	for _, c := range allTopics() {
		restRoom(c)
	}
	for _, r := range openRooms() {
		if !working[r.meta.ID] {
			restRoom(r)
		}
	}
}

// ---- the way back ----

func pagesMark() string { return filepath.Join(stateDir, "pages") }

const pagesOff = "off"

// cmdWhole puts the pages back into the .json files, for a server from before Dec 25, and has ours make no more. The pages are
// kept aside.
func cmdWhole() error {
	job, err := stopForFiles("hegemon chats whole")
	if err != nil {
		return err
	}
	aside := filepath.Join(stateDir, "pages-"+time.Now().Format("20060102-150405"))
	n, err := unpageAll(aside)
	if err == nil {
		err = writeAside(pagesMark(), []byte(pagesOff+"\n"))
	}
	err = errors.Join(err, startAfterFiles(job))
	if err == nil {
		fmt.Printf("✓ %d chats are whole in their files again, as an older server reads them. Nothing is moved out of them until `hegemon chats pages`.\n", n)
		if isDir(aside) {
			fmt.Println("  The parts they were in are kept in " + aside)
		}
	}
	return err
}

// cmdPages: pages are made again, from the server's next start.
func cmdPages() error {
	if data, _ := os.ReadFile(pagesMark()); strings.TrimSpace(string(data)) != pagesOff {
		fmt.Println("The chats' old parts go into pages already.")
		return nil
	}
	if err := os.Remove(pagesMark()); err != nil {
		return err
	}
	fmt.Println("✓ From the server's next start.")
	return nil
}

func unpageAll(aside string) (n int, err error) {
	for _, dir := range []string{chatsDir(), deletedDir(), roomsDir(), topicsDir()} {
		files, _ := filepath.Glob(filepath.Join(dir, "*.json"))
		for _, f := range files {
			did, e := unpage(f, aside)
			if e != nil {
				err = errors.Join(err, fmt.Errorf("%s stays as it is: %w", f, e))
			} else if did {
				n++
			}
		}
	}
	return n, err
}

// unpage: no server runs.
func unpage(path, aside string) (bool, error) {
	id := strings.TrimSuffix(filepath.Base(path), ".json")
	folder := filepath.Join(filepath.Dir(path), id)
	if !isDir(folder) {
		return false, nil
	}
	s, err := readChat(path)
	if err != nil {
		return false, err
	}
	if s.Meta.ID != id {
		return false, errors.New("it's another chat's")
	}
	c := &Chat{meta: s.Meta, index: map[string]int{}}
	c.items = c.takePages(filepath.Dir(path), s.Items)
	if i := slices.IndexFunc(c.pages, func(p *page) bool { return p.lost }); i >= 0 {
		return false, fmt.Errorf("%s can't be read", c.pages[i].path)
	}
	var items []*Item
	for _, p := range c.pages { // as they were written
		data, err := os.ReadFile(p.path)
		if err != nil {
			return false, err
		}
		more, err := parsePage(data)
		if err != nil {
			return false, fmt.Errorf("%s: %w", p.path, err)
		}
		items = append(items, more...)
	}
	items = append(items, c.items...)
	c.meta.Pages = 0
	j := saveJob{dir: filepath.Dir(path), meta: savedJSON(c.meta)}
	for _, it := range items {
		j.items = append(j.items, keepItem(it))
	}
	if err := writeAside(path, fmt.Appendf(savedWhole(j), `,"gen":%q}`, newGen())); err != nil {
		return false, err
	}
	if back, err := readChatFile(path); err != nil || len(back.Items) != len(items) {
		return false, fmt.Errorf("written, it doesn't read as it should (%v); the pages stay", err)
	}
	os.Remove(tailPath(path))
	rel, err := filepath.Rel(stateDir, folder)
	if err != nil {
		return false, err
	}
	to := filepath.Join(aside, rel)
	return true, cmp.Or(os.MkdirAll(filepath.Dir(to), 0o700), os.Rename(folder, to))
}

func readChatFile(path string) (*savedChat, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return parseChat(data)
}

// ---- the copy before the first of them ----

const pagesFirst = "-before-pages"

var firstCopy = regexp.MustCompile(`(` + firstEnd + `|` + pagesFirst + `)$`)

func copyBeforePages() {
	if data, err := os.ReadFile(pagesMark()); err == nil {
		pagesReady.Store(strings.TrimSpace(string(data)) != pagesOff)
		return
	}
	pagesReady.Store(copyFirst(pagesFirst, pagesMark(), "The chats' old parts are in <chat>/*.page: docs/storage.md\n"))
}

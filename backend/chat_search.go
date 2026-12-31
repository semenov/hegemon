package main

import (
	"bytes"
	"encoding/json"
	"os"
	"slices"
	"strings"
	"time"
)

// Search in one chat (hgm-kbkvgr): by words, in all of it, the pages on the disk too, and the conversation around what was found. The app shows that
// on a screen of its own: the chat itself has only its end, and would have to load and lay out everything from there to here (docs/chat-ui.md, Search).

const (
	foundPage      = 40      // messages in an answer
	aroundMessages = 14      // in one direction from the place
	aroundItems    = 90      // steps count here too
	aroundBytes    = 400_000 // roughSize
)

// foundItem is a message a search found.
type foundItem struct {
	ID    string    `json:"id"`
	TS    time.Time `json:"ts"`
	Mine  bool      `json:"mine,omitempty"` // the user's own words
	By    *Author   `json:"by,omitempty"`   // another's, who isn't the chat's agent
	Found string    `json:"found"`          // the words around
}

// searched: what's said in the chat, by the user and to them. Not the steps, nor the news of the tasks: those have a search of their own.
func (it *Item) searched() bool {
	switch it.Kind {
	case "user":
		return roleOf(it) == roleUser || roleOf(it) == roleLetter
	case "text":
		return it.Parent == "" && it.State != "streaming"
	}
	return false
}

// searchChat: GET /api/chats/:id/search?q=&before=, the messages with every word of q, the latest first. next is the before of what follows.
func searchChat(id, q, before string) (int, any) {
	c := getChat(id)
	if c == nil {
		return 404, errBody("No such chat")
	}
	words := searchWords(q)
	out, next := []foundItem{}, ""
	if len(words) == 0 {
		return 200, map[string]any{"found": out, "next": next}
	}
	// One part of the chat, the latest first; false once there's enough.
	take := func(items []*Item) bool {
		shown := forApps(items)
		var in map[string]string
		for i := len(shown) - 1; i >= 0; i-- {
			it := shown[i]
			if !it.searched() || !hasWords(plainText(it.Text), words) {
				continue
			}
			if in == nil {
				if in = folds(shown); in == nil {
					in = map[string]string{}
				}
			}
			if in[it.ID] != "" { // said between agents, in a card
				continue
			}
			if len(out) == foundPage {
				next = out[len(out)-1].ID
				return false
			}
			f := foundItem{ID: it.ID, TS: it.TS, By: it.By, Mine: it.Kind == "user" && roleOf(it) == roleUser, Found: aroundWords(it.Text, words)}
			out = append(out, f)
		}
		return true
	}
	upTo := func(items []*Item) []*Item {
		if i := slices.IndexFunc(items, func(it *Item) bool { return it.ID == before }); i >= 0 {
			return items[:i]
		}
		return nil
	}

	c.mu.Lock()
	var pages []page // copies: they're read without the chat's lock, a page never changes
	for _, p := range c.pages {
		pages = append(pages, *p)
	}
	more := true
	if at, ok := c.index[before]; before == "" || ok {
		items := c.items
		if ok {
			items = items[:at]
		}
		more = take(items)
	} else {
		from := -1
		for _, p := range c.pagesWith(before) {
			if items := p.items(); slices.ContainsFunc(items, func(it *Item) bool { return it.ID == before }) {
				from = p.Page - 1
				more = take(upTo(items))
				break
			}
		}
		if from < 0 {
			c.mu.Unlock()
			return 404, errBody("No such message")
		}
		pages = pages[:from]
	}
	c.mu.Unlock()

	for i := len(pages) - 1; i >= 0 && more; i-- {
		if pages[i].mayHave(words) {
			more = take(pages[i].items())
		}
	}
	return 200, map[string]any{"found": out, "next": next}
}

// mayHave: whether some message in the page has the words. It reads only the messages: most of a page is the steps' output.
func (p *page) mayHave(words []string) bool {
	data, err := os.ReadFile(p.path)
	if err != nil {
		return false
	}
	lines, err := pageLines(data)
	if err != nil {
		return true // items() mends it
	}
	for _, l := range lines {
		head := l[:min(len(l), 200)] // the ID and the kind come first
		if !bytes.Contains(head, []byte(`"kind":"user"`)) && !bytes.Contains(head, []byte(`"kind":"text"`)) {
			continue
		}
		var it struct{ Text string }
		if json.Unmarshal(l, &it) == nil && hasWords(plainText(it.Text), words) {
			return true
		}
	}
	return false
}

// aroundWords is a piece of the text with them: where they stand together, else around the longest.
func aroundWords(text string, words []string) string {
	if s := around(text, strings.Join(words, " ")); s != "" {
		return s
	}
	return around(text, slices.MaxFunc(words, func(a, b string) int { return len(a) - len(b) }))
}

// chatAround: GET /api/chats/:id/around?item=, a piece of the conversation with the item in it; ?before= and ?after=, what goes on from there.
// earlier and later are how many messages are left on each side.
func chatAround(id, item, before, after string) (int, any) {
	c := getChat(id)
	if c == nil {
		return 404, errBody("No such chat")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	is := func(it *Item) bool { return it.ID == item+before+after } // one of them
	// The chat's parts: its pages, and its end in memory. The one with the item, and one on each side.
	part := func(n int) []*Item {
		if n == len(c.pages) {
			return c.items
		}
		return c.pages[n].items()
	}
	at := -1
	if _, ok := c.index[item+before+after]; ok {
		at = len(c.pages)
	} else {
		for _, p := range c.pagesWith(item + before + after) {
			if slices.ContainsFunc(p.items(), is) {
				at = p.Page - 1
				break
			}
		}
	}
	if at < 0 {
		return 404, errBody("No such message")
	}
	first, last := max(0, at-1), min(len(c.pages), at+1)
	var all []*Item
	for n := first; n <= last; n++ {
		all = append(all, part(n)...)
	}
	all = forApps(all)
	i := slices.IndexFunc(all, is)
	if i < 0 {
		return 404, errBody("No such message")
	}
	lo, hi := i, i+1
	if before != "" {
		hi = i
	} else if after != "" {
		lo = i + 1
	}
	enough := func(from, step int) int {
		n, said, size := 0, 0, 0
		for k := from; k >= 0 && k < len(all); k += step {
			if size += roughSize(all[k]); n > 0 && size > aroundBytes || n == aroundItems || said == aroundMessages {
				break
			}
			n++
			said += countMessages(all[k : k+1])
		}
		return n
	}
	if after == "" {
		lo -= enough(lo-1, -1)
	}
	if before == "" {
		hi += enough(hi, 1)
	}
	// Steps alone are left: still something.
	left := func(rest []*Item, beyond int) int {
		if n := countMessages(rest) + beyond; n > 0 || len(rest) == 0 {
			return n
		}
		return 1
	}
	beyond := 0
	if last < len(c.pages) {
		beyond = c.pagedMessages(len(c.pages)) - c.pagedMessages(last+1) + countMessages(forApps(c.items))
	}
	out := make([]*Item, 0, hi-lo)
	for _, it := range withNews(all[lo:hi]) {
		out = append(out, c.cardNow(it))
	}
	return 200, map[string]any{"items": wireItems(out, all), "earlier": left(all[:lo], c.pagedMessages(first)), "later": left(all[hi:], beyond)}
}

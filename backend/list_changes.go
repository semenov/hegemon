package main

import (
	"regexp"
	"slices"
	"strings"
)

// A project's chat hears how its list of tasks stands with every piece of news, and each copy stays in its conversation: 1237 a
// week, 810 tokens each (hgm-4x59s7, Dec 31). So while it has the last one, it gets only what has changed since (tasksNote).

var (
	listKey  = regexp.MustCompile(`^- [^"]*?: ([a-z0-9]+-[a-z0-9]{6}) "`)
	listMore = regexp.MustCompile(`^- and \d+ more waiting$`)
)

const (
	goneWord  = "Not on the list any more: "
	orderWord = "The order now: "
	noMore    = "- no others are waiting"
	moreKey   = "more" // the line that counts those not shown
)

// listSince is what makes the list told before into the one of now: lines that are new or say something else, the keys of those
// gone, and the order where it can't be told from that (new ones stand at the end). What's finished has no order, and what falls
// out of the last finished isn't said. "" if the whole list is as well given: more than half of it has changed, or something
// about the list itself. news: what has been finished comes with the news of it.
func listSince(was, now string, news bool) string {
	old, okOld := readList(was)
	list, okNow := readList(now)
	if !okOld || !okNow || len(list) == 0 {
		return ""
	}
	at := map[string]string{}
	var order []string // as the reader would have it
	for _, l := range old {
		at[l.key] = l.text
		if l.inOrder() {
			order = append(order, l.key)
		}
	}
	var lines, keys, gone []string
	open, changed := 0, 0
	for _, l := range list {
		if l.inOrder() {
			open++
			keys = append(keys, l.key)
			if !slices.Contains(order, l.key) {
				order = append(order, l.key)
			}
		}
		if at[l.key] == l.text {
			continue
		}
		if l.inOrder() {
			changed++
		} else if news && strings.HasPrefix(l.text, "- done: ") {
			continue
		}
		text := l.text
		if news {
			text = clip(text, 200)
		}
		lines = append(lines, text)
	}
	order = slices.DeleteFunc(order, func(k string) bool {
		if slices.Contains(keys, k) {
			return false
		}
		changed++
		if !slices.ContainsFunc(lines, func(l string) bool { return keyOf(l) == k }) { // else its line says it's finished
			gone = append(gone, k)
		}
		return true
	})
	if changed*2 > open {
		return ""
	}
	if at[moreKey] != "" && !slices.ContainsFunc(list, func(l listLine) bool { return l.key == moreKey }) {
		lines = append(lines, noMore)
	}
	if len(gone) > 0 {
		lines = append(lines, goneWord+strings.Join(gone, ", "))
	}
	if !slices.Equal(order, keys) {
		lines = append(lines, orderWord+strings.Join(keys, ", "))
	}
	if len(lines) == 0 {
		lines = []string{"nothing but what the news say"}
	}
	return strings.Join(lines, "\n")
}

type listLine struct{ key, text string }

// over: finished or cancelled.
func (l listLine) over() bool {
	return strings.HasPrefix(l.text, "- done") || strings.HasPrefix(l.text, "- cancelled")
}

// inOrder: a task that waits or is being done.
func (l listLine) inOrder() bool { return !l.over() && l.key != moreKey }

func keyOf(line string) string {
	if listMore.MatchString(line) {
		return moreKey
	}
	if m := listKey.FindStringSubmatch(line); m != nil {
		return m[1]
	}
	return ""
}

// readList: not ok with a line that's no task's (the list is on hold).
func readList(s string) (list []listLine, ok bool) {
	if s == "" {
		return nil, true
	}
	for _, l := range strings.Split(s, "\n") {
		k := keyOf(l)
		if k == "" {
			return nil, false
		}
		list = append(list, listLine{k, l})
	}
	return list, true
}

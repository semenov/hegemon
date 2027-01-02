package main

import (
	"regexp"
	"slices"
	"strings"
)

// How the user sees news of the tasks to which the chat did something (hgm-evqfh3; the user, Dec 27, of a bubble like their own with
// nothing but two titles in it: "what's this message, why does it look so odd?"). The message says itself what has happened to which
// task (Item.News), and the app shows it as a quiet card with what the chat did folded in (NewsCard.swift).

// NewsLine is one task's part of the news, how it stands after them; or the whole list's, or a program's (no Key).
type NewsLine struct {
	What    string `json:"what"` // as TaskNews.What
	Key     string `json:"key,omitempty"`
	Title   string `json:"title,omitempty"` // a program's name
	Project string `json:"project,omitempty"`
	How     string `json:"how,omitempty"`  // given: as a Reply's
	Text    string `json:"text,omitempty"` // a program's message
}

func newsLines(news []TaskNews) (lines []NewsLine) {
	at := map[string]int{}
	for _, n := range news {
		l := NewsLine{What: n.What, Key: n.Key, Title: n.Title, Project: n.Project, How: n.How}
		if n.What == newsRemind {
			l.What = n.Text
		}
		if n.kept() {
			l.Title, l.Text = n.By, headTail(n.Text, 1500)
		}
		if i, ok := at[n.ID]; ok {
			lines[i] = l
			continue
		}
		at[n.ID] = len(lines)
		lines = append(lines, l)
	}
	return lines
}

// Messages from before Dec 27 have the titles alone, and over them what happened, unless that was different things.
var (
	oldNewsRe = regexp.MustCompile(`(?m)^\*\*(.+?)\*\*(?:: (.+?))?(?: \((` + keyPattern + `)\))?$`)
	oldLabels = map[string]string{}
	oldLists  = map[string]string{}
)

func init() {
	for _, what := range []string{newsStarted, newsDone, newsAsks, newsAnswered, newsFailed, newsStopped, newsHolds, newsQuiet, newsCancelled, newsRestored, newsWaits} {
		oldLabels[TaskNews{What: what}.label()] = what
	}
	for _, what := range []string{newsHeld, newsLetGo, newsLimit, newsHalted} {
		oldLists[TaskNews{What: what}.listWord()] = what
	}
}

// what a task's event was as news.
var eventNews = map[string]string{evStarted: newsStarted, evDone: newsDone, evAsked: newsAsks, evFailed: newsFailed, evAnswered: newsAnswered, evWaits: newsWaits,
	evStopped: newsStopped, evCancelled: newsCancelled, evRestored: newsRestored, evUndone: newsUndone, evReturned: newsReturned, evReview: newsReview, evJoined: newsJoined, evAdded: newsAdded, evNeeds: newsOthers, evInquired: newsOthers, evHeard: newsOthers}

// oldNews makes the lines of such a message.
func oldNews(it *Item) (lines []NewsLine) {
	for part := range strings.SplitSeq(it.Text, "\n\n") {
		if what := oldLists[part]; what != "" {
			lines = append(lines, NewsLine{What: what})
			continue
		}
		m := oldNewsRe.FindStringSubmatch(part)
		if m == nil {
			return nil // a program's words, say: shown as they are
		}
		l := NewsLine{What: oldLabels[it.From], Key: m[3], Title: m[1]}
		if m[2] != "" {
			l.What, l.Project, l.Title, l.How = newsGiven, m[1], m[2], oldHow(it.From)
		} else if l.What == "" {
			l.What = eventBefore(l.Key, it.TS.UnixMilli())
		}
		lines = append(lines, l)
	}
	return lines
}

func oldHow(from string) string {
	for _, how := range []string{"done", "blocked", "cancelled", "failed"} {
		if name := (Link{}).label(how); strings.HasPrefix(from, name) {
			return how
		}
	}
	return ""
}

// eventBefore is what had last happened to the task by then, "" if that isn't known.
func eventBefore(key string, at int64) (what string) {
	if key == "" {
		return ""
	}
	taskStore.Lock()
	defer taskStore.Unlock()
	loadTasks()
	for _, t := range taskStore.byID {
		if t.Key != key {
			continue
		}
		for _, e := range t.Events {
			if w := eventNews[e.Kind]; w != "" && e.At <= at {
				what = w
			}
		}
		break
	}
	return what
}

// withNews is the items for an app, the old news among them with their lines.
func withNews(items []*Item) []*Item {
	old := func(it *Item) bool { return newsItem(it.ID) && it.News == nil }
	if !slices.ContainsFunc(items, old) {
		return items
	}
	out := slices.Clone(items)
	for i, it := range out {
		if old(it) {
			cp := *it
			cp.News = oldNews(it)
			out[i] = &cp
		}
	}
	return out
}

package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Compaction: Claude swaps the conversation for a summary it writes (/compact, or on its own near
// the window's end). The chat gets a "compact" item there with that summary, what Claude works
// from now; the app folds everything above it (the user asked: after a compact, show the new
// context, the old history only on a tap). Claude doesn't send the summary on stdout, it writes
// it to its transcript (a user message with isCompactSummary), so it is read from there.

type compactSummary struct {
	At   time.Time
	Text string
}

// compactSummaries reads the summaries in Claude's transcripts: one file, or all for a folder.
func compactSummaries(files []string) []compactSummary {
	var out []compactSummary
	for _, name := range files {
		f, err := os.Open(name)
		if err != nil {
			continue
		}
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 1<<20), 64<<20)
		for sc.Scan() {
			line := sc.Bytes()
			if !bytes.Contains(line, []byte(`"isCompactSummary":true`)) {
				continue
			}
			var e struct {
				Timestamp time.Time `json:"timestamp"`
				Message   struct {
					Content json.RawMessage `json:"content"`
				} `json:"message"`
			}
			if json.Unmarshal(line, &e) != nil {
				continue
			}
			if text := summaryText(e.Message.Content); text != "" {
				out = append(out, compactSummary{e.Timestamp, text})
			}
		}
		f.Close()
	}
	return out
}

// summaryText is the summary itself, without what Claude Code wraps it in for the model.
func summaryText(content json.RawMessage) string {
	var text string
	if json.Unmarshal(content, &text) != nil {
		var blocks []struct {
			Type, Text string
		}
		json.Unmarshal(content, &blocks)
		for _, b := range blocks {
			if b.Type == "text" {
				text += b.Text
			}
		}
	}
	if i := strings.Index(text, "\nSummary:\n"); i >= 0 {
		text = text[i+len("\nSummary:\n"):]
	} else if i := strings.Index(text, "</system-reminder>"); i >= 0 {
		text = text[i+len("</system-reminder>"):]
	}
	for _, tail := range []string{"\nIf you need specific details from before compaction", "\nContinue the conversation from where it left off"} {
		if i := strings.Index(text, tail); i >= 0 {
			text = text[:i]
		}
	}
	return strings.TrimSpace(text)
}

// findSummary is the summary written closest to t, within two minutes.
func findSummary(all []compactSummary, t time.Time) string {
	best, gap := "", 2*time.Minute
	for _, s := range all {
		d := s.At.Sub(t)
		if d < 0 {
			d = -d
		}
		if d <= gap {
			best, gap = s.Text, d
		}
	}
	return best
}

// fetchSummary puts the summary into a fresh compact item (c.mu not held): the transcript may
// get it a moment after Claude says it compacted.
func (c *Chat) fetchSummary(itemID string, at time.Time) {
	c.mu.Lock()
	file := filepath.Join(claudeProjectDir(c.projectDir()), c.session()+".jsonl")
	c.mu.Unlock()
	for try := 0; try < 10; try++ {
		if text := findSummary(compactSummaries([]string{file}), at); text != "" {
			c.mu.Lock()
			if it := c.item(itemID); it != nil {
				cp := *it
				cp.Summary = text
				c.put(&cp)
			}
			c.mu.Unlock()
			return
		}
		time.Sleep(time.Second)
	}
}

// backfillCompacts turns the "Conversation compacted" notices of chats from before into compact
// items with their summaries, once, at startup.
func backfillCompacts() {
	for _, c := range chats {
		var found []compactSummary
		read := false
		for _, it := range c.items {
			if it.Kind != "notice" || !strings.HasPrefix(it.Text, "Conversation compacted") {
				continue
			}
			if !read {
				files, _ := filepath.Glob(filepath.Join(claudeProjectDir(c.projectDir()), "*.jsonl"))
				found, read = compactSummaries(files), true
			}
			it.Kind = "compact"
			it.Summary = findSummary(found, it.TS)
		}
		if read {
			c.writeLocked()
		}
	}
}

// freshText is the "fresh" item's: Start fresh or /clear began a new Claude session there.
const freshText = "New session: Claude starts fresh"

// backfillFresh turns the "New session" notices of chats from before into fresh items, once, at
// startup, so the history above them folds too.
func backfillFresh() {
	for _, c := range chats {
		changed := false
		for _, it := range c.items {
			if it.Kind == "notice" && strings.HasPrefix(it.Text, "New session") {
				it.Kind, it.Text, changed = "fresh", freshText, true
			}
		}
		if changed {
			c.writeLocked()
		}
	}
}

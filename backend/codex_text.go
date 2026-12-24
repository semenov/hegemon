package main

// Codex's answers may have marks meant for its desktop app, which draws them itself: a file it made is
// `:codex-file-citation{path="…" purpose="output"}` (the skills it brings for documents, tables, slides and
// PDFs demand that), an action of the app `::git-commit{…}`. Here each becomes ordinary Markdown as the
// text comes in, so the chat, the previews, the notifications, Copy and another engine all get a link to
// the file, as Claude writes one. The names are from the desktop app's own code (docs/engines.md).

import (
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
)

// cxHidden are the marks with nothing in them to read: buttons and records of the desktop app.
var cxHidden = map[string]bool{
	"archive-thread": true, "artifact-template": true, "automation-citation": true, "automation-update": true,
	"created-thread": true, "git-commit": true, "git-create-branch": true, "git-create-pr": true, "git-push": true,
	"git-stage": true, "inbox-item": true, "pr-auto-fix-progress": true, "thread-purpose-changed": true,
}

const (
	cxCodex   = "codex-" // any mark of this family, those to come too
	cxComment = "code-comment"
)

func cxKnown(name string) bool {
	return cxHidden[name] || name == cxComment || (strings.HasPrefix(name, cxCodex) && len(name) > len(cxCodex))
}

// cxBegins: a known name may still come of this.
func cxBegins(s string) bool {
	if strings.HasPrefix(cxCodex, s) || strings.HasPrefix(s, cxCodex) || strings.HasPrefix(cxComment, s) {
		return true
	}
	for n := range cxHidden {
		if strings.HasPrefix(n, s) {
			return true
		}
	}
	return false
}

// cxShown is an answer as we show it. While it's `coming`, a mark not written to its end is held back.
// Code is left as it is: there a mark is an example.
func cxShown(raw string, coming bool) string {
	var b strings.Builder
	b.Grow(len(raw))
	ru := strings.IndexFunc(raw, func(r rune) bool { return unicode.Is(unicode.Cyrillic, r) }) >= 0
	line := 0 // where the current line begins in b
	add := func(s string) {
		if i := strings.LastIndexByte(s, '\n'); i >= 0 {
			line = b.Len() + i + 1
		}
		b.WriteString(s)
	}
	bare := func() bool { return strings.TrimSpace(b.String()[line:]) == "" }
	for i := 0; i < len(raw); {
		rest := raw[i:]
		if i == 0 || raw[i-1] == '\n' {
			if n := fenced(rest); n > 0 {
				add(rest[:n])
				i += n
				continue
			}
		}
		switch {
		case rest[0] == '`':
			n := inlineCode(rest, coming)
			if n == 0 { // open so far: whether a mark in it is an example isn't known yet
				before, _, _ := strings.Cut(rest, ":")
				add(before)
				return b.String()
			}
			add(rest[:n])
			i += n
			continue
		case rest[0] == ':':
			m, n, half := cxMark(rest)
			if half && (coming || m.name != "") {
				if !coming { // it never came: stopped in the middle
					return strings.TrimRight(b.String(), " \t\n")
				}
				return b.String()
			}
			if n == 0 {
				for n < len(rest) && rest[n] == ':' {
					n++
				}
				add(rest[:n])
				i += n
				continue
			}
			alone := bare()
			text := m.markdown(ru)
			i += n
			if text != "" {
				if strings.HasSuffix(b.String(), "!") {
					add(" ") // "Done!" and a link would be a picture
				}
				add(text)
				continue
			}
			if alone { // with its line
				for i < len(raw) && (raw[i] == ' ' || raw[i] == '\t') {
					i++
				}
				if i < len(raw) && raw[i] == '\n' {
					i++
				}
			}
			continue
		case strings.HasPrefix(rest, "【"):
			if m := cxPlace.FindStringSubmatch(rest); m != nil {
				add(cxLink(m[1], ":"+m[2], m[2]))
				i += len(m[0])
				continue
			}
			if coming && len(rest) < 1000 && !strings.ContainsAny(rest, "\n】") && (strings.HasPrefix(rest, "【F:") || strings.HasPrefix("【F:", rest)) {
				return b.String()
			}
		case strings.HasPrefix(rest, cxOpen):
			end := strings.Index(rest, cxClose)
			if end < 0 {
				if coming || !strings.Contains(rest, "\n") {
					return b.String()
				}
				break
			}
			if name, body, _ := strings.Cut(rest[len(cxOpen):end], cxSep); name == "visualize" {
				if m := cxJSONPath.FindStringSubmatch(body); m != nil {
					add(cxLink(m[1], "", ""))
				}
			}
			i += end + len(cxClose)
			continue
		}
		// As far as nothing of the above can begin.
		n := 1
		for n < len(rest) && rest[n-1] != '\n' && rest[n] != '`' && rest[n] != ':' && rest[n] != "【"[0] && rest[n] != cxOpen[0] {
			n++
		}
		add(rest[:n])
		i += n
	}
	if s := b.String(); s != raw && !coming {
		return strings.TrimRight(s, " \t\n")
	}
	return b.String()
}

// The older form of a place in a file, 【F:main.go†L10-L12】, and the one of ChatGPT's models, whose
// brackets are private characters: a page they draw, a search result they cite.
var (
	cxPlace    = regexp.MustCompile(`^【F:([^†】\n]+)†L(\d+(?:-L?\d+)?)】`)
	cxJSONPath = regexp.MustCompile(`"path"\s*:\s*"([^"\\]+)"`)
)

const cxOpen, cxClose, cxSep = "\ue200", "\ue201", "\ue202"

// fenced is the length of the code block s begins with, up to its end or the text's; 0 if none does.
func fenced(s string) int {
	l, _, _ := strings.Cut(s, "\n")
	t := strings.TrimSpace(l)
	if !strings.HasPrefix(t, "```") && !strings.HasPrefix(t, "~~~") {
		return 0
	}
	for n := len(l) + 1; n < len(s); {
		l, _, _ := strings.Cut(s[n:], "\n")
		n += len(l) + 1
		if strings.HasPrefix(strings.TrimSpace(l), t[:3]) {
			return min(n, len(s))
		}
	}
	return len(s)
}

// inlineCode is the length of the `code` s begins with; without an end in its paragraph the ticks
// alone, or 0 while the text is coming.
func inlineCode(s string, coming bool) int {
	n := 0
	for n < len(s) && s[n] == '`' {
		n++
	}
	para := len(s)
	if i := strings.Index(s, "\n\n"); i >= 0 {
		para = i
	}
	for i := n; i < para; {
		if s[i] != '`' {
			i++
			continue
		}
		k := i
		for k < para && s[k] == '`' {
			k++
		}
		if k-i == n {
			return k
		}
		i = k
	}
	if coming && para == len(s) {
		return 0
	}
	return n
}

type cxMarkup struct {
	name string
	attr map[string]string
}

// cxMark reads the mark s begins with, and its length. half: the text ended before the mark did; with
// a name it's surely one.
func cxMark(s string) (m cxMarkup, n int, half bool) {
	i := 1
	if i < len(s) && s[i] == ':' {
		i++
	}
	from := i
	for i < len(s) && (s[i] >= 'a' && s[i] <= 'z' || s[i] == '-') {
		i++
	}
	name := s[from:i]
	if i == len(s) {
		return m, 0, cxBegins(name)
	}
	if s[i] != '{' || !cxKnown(name) {
		return m, 0, false
	}
	m = cxMarkup{name, map[string]string{}}
	for i++; ; {
		for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == ',') {
			i++
		}
		if i == len(s) {
			return m, 0, true
		}
		if s[i] == '}' {
			return m, i + 1, false
		}
		from := i
		for i < len(s) && (s[i] == '_' || s[i] == '-' || s[i] < 0x80 && (unicode.IsLetter(rune(s[i])) || unicode.IsDigit(rune(s[i])))) {
			i++
		}
		key := s[from:i]
		if i == len(s) {
			return m, 0, true
		}
		if key == "" || s[i] != '=' {
			return cxMarkup{}, 0, false // {...}: they talk about it
		}
		if i++; i == len(s) {
			return m, 0, true
		}
		var v strings.Builder
		if q := s[i]; q == '"' || q == '\'' {
			for i++; i < len(s) && s[i] != q; i++ {
				if s[i] == '\n' {
					return cxMarkup{}, 0, false
				}
				if s[i] == '\\' && i+1 < len(s) && (s[i+1] == q || s[i+1] == '\\') {
					i++
				}
				v.WriteByte(s[i])
			}
			if i == len(s) {
				return m, 0, true
			}
			i++
		} else {
			for i < len(s) && !strings.ContainsRune(" \t\n}", rune(s[i])) {
				v.WriteByte(s[i])
				i++
			}
		}
		m.attr[key] = strings.TrimSpace(v.String())
	}
}

// markdown is what the mark says, "" if nothing to a reader.
func (m cxMarkup) markdown(ru bool) string {
	a := m.attr
	path := a["path"]
	if path == "" {
		path = a["file"]
	}
	word := func(en, r string) string {
		if ru {
			return r
		}
		return en
	}
	switch {
	case m.name == cxComment:
		var parts []string
		if a["title"] != "" {
			parts = append(parts, "**"+a["title"]+"**")
		}
		if a["body"] != "" {
			parts = append(parts, a["body"])
		}
		if path != "" {
			at := a["start"]
			if at != "" && a["end"] != "" && a["end"] != at {
				at += "-" + a["end"]
			}
			if at == "" {
				parts = append(parts, cxLink(path, "", ""))
			} else {
				parts = append(parts, cxLink(path, ":"+at, at))
			}
		}
		return strings.Join(parts, " ")
	case path == "" || cxHidden[m.name]:
		return ""
	}
	var where []string
	if s := a["label"]; s != "" {
		where = append(where, s)
	} else if s := a["title"]; s != "" {
		where = append(where, s)
	}
	if n := a["page_number"]; n != "" {
		where = append(where, word("p. ", "стр. ")+n)
	}
	if n := a["slide_number"]; n != "" {
		where = append(where, word("slide ", "слайд ")+n)
	}
	switch s, r := a["sheet"], a["range"]; {
	case s != "" && r != "":
		where = append(where, s+"!"+r)
	case s+r != "":
		where = append(where, s+r)
	}
	more, at := "", a["line_range_start"]
	if at != "" {
		if e := a["line_range_end"]; e != "" && e != at {
			at += "-" + e
		}
		more = ":" + at
	}
	if len(where) > 0 {
		more += " (" + strings.Join(where, ", ") + ")"
	}
	return cxLink(path, more, at)
}

var cxLabel = strings.NewReplacer("[", "(", "]", ")", "|", "-", "`", "'", "*", "", "\n", " ")

// cxLink links a file by its name, with `more` after it; `at` is a line in it.
func cxLink(path, more, at string) string {
	to := path
	if !strings.Contains(path, "://") {
		to = (&url.URL{Path: path}).EscapedPath()
	}
	to = strings.NewReplacer("(", "%28", ")", "%29", "[", "%5B", "]", "%5D", "*", "%2A", "|", "%7C", " ", "%20").Replace(to)
	if at != "" {
		to += ":" + at
	}
	return "[" + cxLabel.Replace(filepath.Base(path)+more) + "](" + to + ")"
}

// cxWrite adds to an answer that's coming. Caller holds c.mu.
func (c *Chat) cxWrite(id, delta string) {
	it := c.item(id)
	if it == nil || delta == "" {
		return
	}
	if c.cx.raw == nil {
		c.cx.raw = map[string]string{}
	}
	c.cx.raw[id] += delta
	text := cxShown(c.cx.raw[id], true)
	if more, ok := strings.CutPrefix(text, it.Text); ok {
		c.appendTo(id, "text", more)
		return
	}
	cp := *it // what looked like one thing turned out another
	cp.Text = text
	c.put(&cp)
}

// cxCutShort: the turn ended before these answers did; what was held back of them is shown, as far as
// it's text. Caller holds c.mu.
func (c *Chat) cxCutShort() {
	for id, raw := range c.cx.raw {
		if it := c.item(id); it != nil && it.State == "streaming" {
			cp := *it
			cp.Text = cxShown(raw, false)
			c.put(&cp)
		}
	}
	c.cx.raw = nil
}

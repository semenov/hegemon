package main

import (
	"embed"
	"encoding/json"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"
)

// The server's texts in the languages besides English and Russian (docs/language.md): words/server-<language>.json by the English text, the same
// keys as russian.json and those of words/pieces.json. The apps have copies of them; here they're for the notifications, the widget and the lock
// screen, whose words the server puts together. Everything is said and saved in English, and translated when it's sent (pushNote.in, glanceNow).

//go:embed words/server-*.json words/pieces.json
var wordFiles embed.FS

// appName is what the translations say for "{app}". The app was Hegemon until Dec 31, 2026, its inner names a day longer (docs/renaming.md).
const appName = "Lunokod"

type wordPattern struct {
	en   []string
	said string
}

type wordTable struct {
	exact    map[string]string
	patterns []wordPattern
}

var wordTables sync.Map // language → *wordTable; nil: none of ours

func wordTableOf(lang string) *wordTable {
	if t, ok := wordTables.Load(lang); ok {
		return t.(*wordTable)
	}
	var t *wordTable
	var all map[string]string
	// The language comes from an app: only letters and "-" make a file's name.
	if b, err := wordFiles.ReadFile("words/server-" + lang + ".json"); err == nil && json.Unmarshal(b, &all) == nil {
		t = newWords(all)
	}
	if t != nil { // of the unknown ones there may be any number
		wordTables.Store(lang, t)
	}
	return t
}

func newWords(all map[string]string) *wordTable {
	t := &wordTable{exact: map[string]string{}}
	named := strings.NewReplacer("{app}", appName)
	for en, said := range all {
		if strings.HasPrefix(en, wordPiece) {
			continue // a command's name is put together by the apps
		}
		en, said = named.Replace(en), named.Replace(said)
		if strings.Contains(en, "*") {
			t.patterns = append(t.patterns, wordPattern{strings.Split(en, "*"), said})
		} else {
			t.exact[en] = said
		}
	}
	// The most said first: "Renamed to *, in *" before "Renamed to *".
	size := func(p wordPattern) int { return utf8.RuneCountInString(strings.Join(p.en, "")) }
	slices.SortFunc(t.patterns, func(a, b wordPattern) int {
		if d := size(b) - size(a); d != 0 {
			return d
		}
		return strings.Compare(b.en[0], a.en[0])
	})
	return t
}

// wordPiece begins the keys of what commands' names are made of.
const wordPiece = "▸ "

// sayIn is one of the server's texts in a language; what isn't in its table stays as it is.
func sayIn(lang, s string) string {
	switch lang {
	case "", "en":
		return s
	case "ru":
		return russian(s)
	}
	if t := wordTableOf(lang); t != nil {
		return t.say(lang, s)
	}
	return s
}

func (t *wordTable) say(lang, s string) string {
	if r, ok := t.exact[s]; ok {
		return r
	}
next:
	for _, p := range t.patterns {
		rest, ok := strings.CutPrefix(s, p.en[0])
		if !ok {
			continue
		}
		var parts []string
		for i, part := range p.en[1:] {
			end := strings.Index(rest, part)
			if i == len(p.en)-2 {
				if end = len(rest) - len(part); !strings.HasSuffix(rest, part) {
					end = -1
				}
			}
			if end <= 0 {
				continue next
			}
			parts = append(parts, t.say(lang, rest[:end]))
			rest = rest[end+len(part):]
		}
		return fillWords(lang, p.said, parts)
	}
	return s
}

var wordHole = regexp.MustCompile(`\{(\d+)(?:\|([^|}]*)\|([^|}]*))?\}`)

// fillWords: "{2} von {1}" is what's put in by its number; "{1|Datei|Dateien}" a word in its number, by what stands in {1}. As Wordbook.fill.
func fillWords(lang, said string, parts []string) string {
	return wordHole.ReplaceAllStringFunc(said, func(hole string) string {
		m := wordHole.FindStringSubmatch(hole)
		n, _ := strconv.Atoi(m[1])
		if n < 1 || n > len(parts) {
			return hole
		}
		if !strings.Contains(hole, "|") {
			return parts[n-1]
		}
		x, err := strconv.ParseFloat(strings.ReplaceAll(parts[n-1], ",", "."), 64)
		if err == nil && (x == 1 || x < 2 && (lang == "fr" || lang == "pt-BR")) {
			return m[2]
		}
		return m[3]
	})
}

// ownIn is a text the server has in English and in Russian, in a language. Where both are the same they're somebody's words (an agent's, a
// project's name) and stay; so it goes line by line, since a notification has a task's title over them.
func ownIn(lang, en, ru string) string {
	switch {
	case lang == "" || lang == "en" || ru == "" || ru == en:
		return en
	case lang == "ru":
		return ru
	}
	a, b := strings.Split(en, "\n"), strings.Split(ru, "\n")
	if len(a) != len(b) {
		return sayIn(lang, en)
	}
	for i := range a {
		if a[i] != b[i] {
			a[i] = sayIn(lang, a[i])
		}
	}
	return strings.Join(a, "\n")
}

package main

import (
	_ "embed"
	"encoding/json"
	"slices"
	"strings"
	"sync"
	"unicode/utf8"
)

// The interface in Russian (the user asked, Dec 24). The server says everything in English, and so
// it's saved; russian.json has its texts (errors, notices, pushes) in Russian, one table for both
// sides: the app has a copy inside and shows them in its own language (ServerText, Language.swift),
// so old chats and any device come out right. Here it's for the pushes, whose language each phone
// tells (POST /api/push). A new text for the user goes into the table: TestRussian fails without it.
// In a key each "*" is whatever stands there, put into Russian as well if it's in the table.
//
// Commands' names are put together from pieces, so they're made in both languages here
// (command_title_ru.go) and sent as title_ru and activity_ru.

//go:embed russian.json
var russianJSON []byte

type ruPattern struct{ en, ru []string }

var ruTable = sync.OnceValues(func() (map[string]string, []ruPattern) {
	var exact map[string]string
	if err := json.Unmarshal(russianJSON, &exact); err != nil {
		panic(err)
	}
	var ps []ruPattern
	for en, ru := range exact {
		if strings.Contains(en, "*") {
			ps = append(ps, ruPattern{strings.Split(en, "*"), strings.Split(ru, "*")})
			delete(exact, en)
		}
	}
	// The most said first: "Renamed to *, in *" before "Renamed to *".
	size := func(p ruPattern) int { return utf8.RuneCountInString(strings.Join(p.en, "")) }
	slices.SortFunc(ps, func(a, b ruPattern) int {
		if d := size(b) - size(a); d != 0 {
			return d
		}
		return strings.Compare(b.en[0], a.en[0])
	})
	return exact, ps
})

// russian is one of the server's texts in Russian; what isn't in the table stays as it is.
func russian(s string) string {
	exact, ps := ruTable()
	if r, ok := exact[s]; ok {
		return r
	}
	for _, p := range ps {
		if r, ok := p.match(s); ok {
			return r
		}
	}
	return s
}

func (p ruPattern) match(s string) (string, bool) {
	rest, ok := strings.CutPrefix(s, p.en[0])
	if !ok {
		return "", false
	}
	out := p.ru[0]
	for i, part := range p.en[1:] {
		end := strings.Index(rest, part)
		if i == len(p.en)-2 {
			if end = len(rest) - len(part); !strings.HasSuffix(rest, part) {
				end = -1
			}
		}
		if end <= 0 {
			return "", false
		}
		out += russian(rest[:end]) + p.ru[i+1]
		rest = rest[end+len(part):]
	}
	return out, true
}

// ifRussian is the Russian text for the app, "" when it's no different.
func ifRussian(s, ru string) string {
	if ru == s {
		return ""
	}
	return ru
}

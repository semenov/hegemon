package main

import (
	"embed"
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
)

// The relay's pages, letters and notices in the interface's languages (docs/language.md). English and Russian stand side by side in the code
// (class en, ru); the others are in words/<lang>.json by the English text, a page's piece by piece: a paragraph, a heading, an item.
// What isn't there is shown in English.

var languages = []string{"en", "ru", "de", "fr", "es", "pt-BR", "ja", "ko"}

// What each calls itself, for the links between the policy's versions.
var languageNames = map[string]string{"en": "English", "ru": "Русский", "de": "Deutsch", "fr": "Français", "es": "Español", "pt-BR": "Português (Brasil)", "ja": "日本語", "ko": "한국어"}

//go:embed words/*.json
var wordFiles embed.FS

var words = func() map[string]map[string]string {
	all := map[string]map[string]string{}
	for _, l := range languages[2:] {
		m := map[string]string{}
		if b, err := wordFiles.ReadFile("words/" + l + ".json"); err == nil {
			if err := json.Unmarshal(b, &m); err != nil {
				panic(l + ": " + err.Error())
			}
		}
		all[l] = m
	}
	return all
}()

// languageOf is ours for "pt-br", "pt", "de-AT"; "" for one we haven't got.
func languageOf(tag string) string {
	tag = strings.ToLower(strings.TrimSpace(tag))
	for _, l := range languages {
		if base, _, _ := strings.Cut(strings.ToLower(l), "-"); tag == base || strings.HasPrefix(tag, base+"-") {
			return l
		}
	}
	return ""
}

// asked is a page's language: ?lang=, as the app opens it, or the browser's first that we have. Browsers list theirs by preference.
func asked(r *http.Request) string {
	for _, tag := range append([]string{r.URL.Query().Get("lang")}, strings.Split(r.Header.Get("Accept-Language"), ",")...) {
		tag, _, _ = strings.Cut(tag, ";")
		if l := languageOf(tag); l != "" {
			return l
		}
	}
	return "en"
}

// said is a text in that language; {1} in it is what.
func said(lang, en, ru, what string) string {
	s := en
	if lang == "ru" {
		s = ru
	} else if t := words[lang][en]; t != "" {
		s = t
	}
	return strings.ReplaceAll(s, "{1}", what)
}

var (
	otherSpan = regexp.MustCompile(`(?s)<span class="(en|ru)">(.*?)</span>\s*`)
	otherDiv  = regexp.MustCompile(`(?s)<div class="(en|ru)">\n(.*?)\n</div>\n`)
	piece     = regexp.MustCompile(`(?s)(<(?:p|h1|h2|li|a class="button"[^>]*)>)(.*?)(</(?:p|h1|h2|li|a)>\n)`)
	spaces    = regexp.MustCompile(`\s+`)
)

// inLanguage leaves one language of a page's two, or puts another in place of the English.
func inLanguage(html, lang string) string {
	keep := "en"
	if lang == "ru" {
		keep = lang
	}
	put := func(s string) string {
		if t := words[lang][spaces.ReplaceAllString(s, " ")]; t != "" {
			return t
		}
		return s
	}
	html = otherDiv.ReplaceAllStringFunc(html, func(s string) string {
		m := otherDiv.FindStringSubmatch(s)
		if m[1] != keep {
			return ""
		}
		return piece.ReplaceAllStringFunc(m[2]+"\n", func(s string) string {
			p := piece.FindStringSubmatch(s)
			return p[1] + put(p[2]) + p[3]
		})
	})
	html = otherSpan.ReplaceAllStringFunc(html, func(s string) string {
		m := otherSpan.FindStringSubmatch(s)
		if m[1] != keep {
			return ""
		}
		return "<span>" + put(m[2]) + "</span>"
	})
	html = strings.Replace(html, `<html lang="en">`, `<html lang="`+lang+`">`, 1)
	return strings.ReplaceAll(html, "?lang=en", "?lang="+lang)
}

// inTheirs is a page in the reader's language.
func inTheirs(html string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Vary", "Accept-Language")
		page(inLanguage(html, asked(r)))(w, r)
	}
}

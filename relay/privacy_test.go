package main

import (
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The policy opens at the address that's in the App Store card and in the app, in every language, with nothing left to fill in.
func TestPrivacyPage(t *testing.T) {
	_, srv, _ := accountsRig(t)
	for _, lang := range languages {
		r, err := http.Get(srv.URL + "/privacy?lang=" + lang)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(r.Body)
		r.Body.Close()
		text := string(b)
		if r.StatusCode != 200 || !strings.HasPrefix(r.Header.Get("Content-Type"), "text/html") || !strings.Contains(text, `<html lang="`+lang+`">`) {
			t.Fatal(lang, r.Status, r.Header)
		}
		body := text[strings.Index(text, "<main>"):]
		if want := map[string]string{"en": "<h1>Lunokod: Privacy Policy</h1>", "ru": "<h1>Lunokod: политика конфиденциальности</h1>"}[lang]; !strings.Contains(body, want) {
			t.Error("no", want)
		}
		if m := regexp.MustCompile("\\*\\*|`|\\]\\(|>#|\\[[a-zа-я]|Draft|Черновик").FindString(body); m != "" {
			t.Errorf("%s: %q is left in the page", lang, m)
		}
		// The same in all: as many parts, lines, bold words, commands and links.
		for _, mark := range []string{"<h2>", "<li>", "<p>", "<strong>", "<code>", "<a href"} {
			if en, n := strings.Count(policyHTML(policy("en")), mark), strings.Count(policyHTML(policy(lang)), mark); en != n {
				t.Errorf("%s: %d of %s, %d in English", lang, n, mark, en)
			}
		}
	}
	// homebase lets through only the paths it's told of.
	if s, _ := os.ReadFile("homebase.toml"); !strings.Contains(string(s), `"/privacy"`) {
		t.Error("homebase.toml doesn't let /privacy through")
	}
}

func TestLanguages(t *testing.T) {
	for tag, want := range map[string]string{"pt": "pt-BR", "pt-PT": "pt-BR", "de-AT": "de", "ES": "es", "zh-Hans": "", "": "", "../ru": ""} {
		if got := languageOf(tag); got != want {
			t.Errorf("%q: %q", tag, got)
		}
	}
	r, _ := http.NewRequest("GET", "/", nil)
	r.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,ja;q=0.8,en;q=0.7")
	if got := asked(r); got != "ja" {
		t.Error(got)
	}
	texts := map[string]bool{"New message": true, "Work on your tasks has begun": true, "Sign in to Lunokod": true, "Let it in": true,
		"The computer “{1}” is signing in with this address.": true, "The link works for 15 minutes, once. If you didn't ask for this, do nothing: without the link nobody gets in.": true}
	for _, p := range []string{landingHTML, pairHTML, signInHTML, androidHTML} {
		p = strings.NewReplacer("<!--android", "", "android-->", "").Replace(p)
		en, ru := inLanguage(p, "en"), inLanguage(p, "ru")
		if regexp.MustCompile(`\p{Cyrillic}`).MatchString(en) || !regexp.MustCompile(`\p{Cyrillic}`).MatchString(ru) || strings.Contains(en+ru, `class="en"`) || strings.Contains(ru, "lang=en") {
			t.Error("a page's languages are mixed:", en[strings.Index(en, "<main>"):])
		}
		for _, m := range otherSpan.FindAllStringSubmatch(p, -1) {
			if m[1] == "en" {
				texts[spaces.ReplaceAllString(m[2], " ")] = true
			}
		}
		for _, d := range otherDiv.FindAllStringSubmatch(p, -1) {
			for _, m := range piece.FindAllStringSubmatch(d[2]+"\n", -1) {
				if d[1] == "en" {
					texts[spaces.ReplaceAllString(m[2], " ")] = true
				}
			}
		}
	}
	tags := regexp.MustCompile(`<[^>]+>|\{\w+\}`)
	sorted := func(s string) string { a := tags.FindAllString(s, -1); slices.Sort(a); return strings.Join(a, "") }
	if f := os.Getenv("WORDS_OUT"); f != "" { // for a translator: all the texts
		b, _ := json.MarshalIndent(slices.Sorted(maps.Keys(texts)), "", " ")
		os.WriteFile(f, b, 0o600)
	}
	for lang, all := range words {
		for en := range texts {
			if s := all[en]; s == "" {
				t.Errorf("words/%s.json has no %q", lang, en)
			} else if sorted(s) != sorted(en) {
				t.Errorf("words/%s.json: other tags in %q", lang, s)
			}
		}
		for en := range all {
			if !texts[en] {
				t.Errorf("words/%s.json: nothing says %q", lang, en)
			}
		}
	}
}

// What the policy says of Android shows with the app's first release, the same in all languages, and nothing of the marks is seen either way.
func TestPrivacyOfAndroid(t *testing.T) {
	was := appsOut
	defer func() { appsOut = was }()
	for _, version := range []string{"", "0.1.2"} {
		appsOut = map[string]string{"android": version}
		for _, lang := range languages {
			p := policyHTML(policy(lang))
			if strings.Contains(p, "android--") || strings.Contains(p, "--android") || strings.Contains(strings.SplitN(p, "<h2>", 2)[0], "Android") != (version != "") {
				t.Errorf("%s, out %q: %s", lang, version, strings.SplitN(p, "<h2>", 2)[0])
			}
			for _, mark := range []string{"<li>", "<p>", "<strong>", "Android"} {
				if en, n := strings.Count(policyHTML(policy("en")), mark), strings.Count(p, mark); en != n {
					t.Errorf("%s, out %q: %d of %s, %d in English", lang, version, n, mark, en)
				}
			}
		}
	}
}

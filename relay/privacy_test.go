package main

import (
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"testing"
)

// The policy opens at the address that's in the App Store card and in the app, in both languages, with nothing left to fill in.
func TestPrivacyPage(t *testing.T) {
	_, srv, _ := accountsRig(t)
	r, err := http.Get(srv.URL + "/privacy")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(r.Body)
	r.Body.Close()
	page := string(b)
	if r.StatusCode != 200 || !strings.HasPrefix(r.Header.Get("Content-Type"), "text/html") {
		t.Fatal(r.Status, r.Header)
	}
	body := page[strings.Index(page, "<main>"):]
	for _, want := range []string{"<h1>Hegemon: Privacy Policy</h1>", "<h1>Hegemon: политика конфиденциальности</h1>", "<strong>In the server&#39;s log</strong>"} {
		if !strings.Contains(body, want) {
			t.Error("no", want)
		}
	}
	if m := regexp.MustCompile("\\*\\*|`|\\]\\(|>#|\\[[a-zа-я]|Draft|Черновик").FindString(body); m != "" {
		t.Errorf("%q is left in the page", m)
	}
	// The same in both: as many parts and lines.
	for _, mark := range []string{"## ", "- ", ""} {
		count := func(s string) (n int) {
			for _, l := range strings.Split(s, "\n") {
				if l != "" && strings.HasPrefix(l, mark) {
					n++
				}
			}
			return n
		}
		if en, ru := count(privacyEn), count(privacyRu); en != ru {
			t.Errorf("lines with %q: %d in English, %d in Russian", mark, en, ru)
		}
	}
	// homebase lets through only the paths it's told of.
	if s, _ := os.ReadFile("homebase.toml"); !strings.Contains(string(s), `"/privacy"`) {
		t.Error("homebase.toml doesn't let /privacy through")
	}
}

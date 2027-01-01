package main

import (
	"embed"
	"html"
	"net/http"
	"regexp"
	"strings"
)

// The privacy policy, GET /privacy: the App Store card and the app lead there. The files, one a language, are the text itself, in the few marks of
// Markdown that policyHTML knows. What they say of Android shows with its first release (androidPart). What the relay keeps or sends on changes: so do they, with the date at their top (docs/app-store/).

//go:embed privacy.*.md
var policies embed.FS

func policy(lang string) string {
	b, err := policies.ReadFile("privacy." + lang + ".md")
	if err != nil {
		b, _ = policies.ReadFile("privacy.en.md")
	}
	return androidPart(string(b), appsOut["android"])
}

func privacyPage(w http.ResponseWriter, r *http.Request) {
	lang := asked(r)
	md, links := policy(lang), []string{}
	title, _, _ := strings.Cut(strings.TrimPrefix(md, "# "), "\n")
	for _, l := range languages {
		if l != lang {
			links = append(links, `<a href="?lang=`+l+`" lang="`+l+`">`+languageNames[l]+`</a>`)
		}
	}
	w.Header().Set("Vary", "Accept-Language")
	page(`<!doctype html><html lang="`+lang+`"><head><meta charset="utf-8"><title>`+html.EscapeString(title)+`</title>`+pageStyle+
		`<style>h1 { font-size: 27px; hyphens: auto; } /* the longest word fits a phone */</style></head>
<body><main>
<div class="beacon"></div>
<p>`+strings.Join(links, " · ")+`</p>
`+policyHTML(md)+`</main></body></html>`)(w, r)
}

var (
	mdBold = regexp.MustCompile(`\*\*(.+?)\*\*`)
	mdCode = regexp.MustCompile("`(.+?)`")
	mdLink = regexp.MustCompile(`\[(.+?)\]\((https://[^)\s]+)\)`)
)

// policyHTML knows a line for a paragraph, "# ", "## ", "- ", a whole line in *...*, and within them bold, code and links.
func policyHTML(md string) string {
	var b strings.Builder
	list := false
	for _, l := range strings.Split(md, "\n") {
		l = strings.TrimSpace(l)
		item, isItem := strings.CutPrefix(l, "- ")
		if l == "" {
			continue
		}
		if list != isItem {
			b.WriteString(map[bool]string{true: "<ul>\n", false: "</ul>\n"}[isItem])
			list = isItem
		}
		tag := "p"
		if isItem {
			tag, l = "li", item
		} else if t, ok := strings.CutPrefix(l, "## "); ok {
			tag, l = "h2", t
		} else if t, ok := strings.CutPrefix(l, "# "); ok {
			tag, l = "h1", t
		} else if strings.HasPrefix(l, "*") && !strings.HasPrefix(l, "**") {
			l = strings.Trim(l, "*")
		}
		l = html.EscapeString(l)
		l = mdBold.ReplaceAllString(l, "<strong>$1</strong>")
		l = mdCode.ReplaceAllString(l, "<code>$1</code>")
		l = mdLink.ReplaceAllString(l, `<a href="$2">$1</a>`)
		b.WriteString("<" + tag + ">" + l + "</" + tag + ">\n")
	}
	if list {
		b.WriteString("</ul>\n")
	}
	return b.String()
}

package main

import (
	_ "embed"
	"html"
	"regexp"
	"strings"
)

// The privacy policy, GET /privacy: the App Store card and the app lead there. The two files are the text itself, in the few marks of
// Markdown that policyHTML knows. What the relay keeps or sends on changes: so do they, with the date at their top (docs/app-store/).

//go:embed privacy.en.md
var privacyEn string

//go:embed privacy.ru.md
var privacyRu string

var privacyHTML = `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Hegemon: Privacy Policy</title>` + pageStyle + `<style>h1 { font-size: 27px; } /* the longest Russian word fits a phone */</style></head>
<body><main>
<div class="beacon"></div>
<div class="en"><p><a href="?lang=ru">По-русски</a></p>
` + policyHTML(privacyEn) + `</div>
<div class="ru"><p><a href="?lang=en">In English</a></p>
` + policyHTML(privacyRu) + `</div>
</main></body></html>`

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

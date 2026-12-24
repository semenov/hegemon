package main

import (
	"strings"
	"testing"
	"time"
)

func TestCodexShown(t *testing.T) {
	const pdf = `:codex-file-citation{path="/U/out/a.pdf" purpose="output"}`
	for _, k := range [][2]string{
		{"Готово. " + pdf + "\n\nТри страницы:\n- Одна.", "Готово. [a.pdf](/U/out/a.pdf)\n\nТри страницы:\n- Одна."},
		{"Created " + pdf + ", with it.", "Created [a.pdf](/U/out/a.pdf), with it."},
		{"Done!" + pdf, "Done! [a.pdf](/U/out/a.pdf)"},
		{`:codex-file-citation{path="/U/Мой (2) [x] 50%.docx" purpose="source" artifact_kind="document" page_number="4"}`,
			"[Мой (2) (x) 50%.docx (стр. 4)](/U/%D0%9C%D0%BE%D0%B9%20%282%29%20%5Bx%5D%2050%25.docx)"},
		{`See :codex-file-citation{path="/a/deck.pptx" purpose="source" artifact_kind="presentation" slide_number="1" slide_id="sl/g" object_id="ch/p" label="ARR by segment"}`,
			"See [deck.pptx (ARR by segment, slide 1)](/a/deck.pptx)"},
		{`:codex-file-citation{path="/a/book.xlsx" purpose="source" artifact_kind="workbook" sheet="Revenue Model" range="C27"}`, "[book.xlsx (Revenue Model!C27)](/a/book.xlsx)"},
		{`:codex-file-citation{path="/a/m.go" line_range_start="3" line_range_end="5"}`, "[m.go:3-5](/a/m.go:3-5)"},
		{"In 【F:src/m.go†L3-L5】.", "In [m.go:3-L5](src/m.go:3-L5)."},
		{"::codex-inline-vis{file=\"/v/chart.html\"}", "[chart.html](/v/chart.html)"},
		{"\ue200visualize\ue202{\"path\":\"/v/c.html\"}\ue201 and\ue200cite\ue202turn0search1\ue201.", "[c.html](/v/c.html) and."},
		{"Done.\n\n::git-stage{cwd=\"/a\"} ::git-commit{cwd=\"/a\"}\n", "Done."},
		{"One\n::archive-thread{}\nTwo", "One\nTwo"},
		{"::code-comment{title=\"[P2] Off\" body=\"Past {the} end.\" file=\"/a/f.ts\" start=10 end=11 priority=2}", "**[P2] Off** Past {the} end. [f.ts:10-11](/a/f.ts:10-11)"},
		{":codex-new-thing{a=\"b\"}Text", "Text"},
		// left as they are
		{"`" + pdf + "` is code", "`" + pdf + "` is code"},
		{"```\n" + pdf + "\n```\n", "```\n" + pdf + "\n```\n"},
		{":codex-file-citation{...} and ::git-commit{…}", ":codex-file-citation{...} and ::git-commit{…}"},
		{"a: b :: c https://x.y:80/ :smile: 10:30 a::b{}", "a: b :: c https://x.y:80/ :smile: 10:30 a::b{}"},
		{"One ` tick: " + pdf, "One ` tick: [a.pdf](/U/out/a.pdf)"},
		{"The end:", "The end:"},
		// stopped in the middle
		{"Here: :codex-file-citation{path=\"/U", "Here:"},
	} {
		got := cxShown(k[0], false)
		if got != k[1] {
			t.Errorf("%q:\n got %q\nwant %q", k[0], got, k[1])
		}
		if cxShown(got, false) != got {
			t.Errorf("not the same again: %q", got)
		}
		// As it comes, byte by byte: nothing of a mark shows.
		if strings.HasPrefix(k[1], k[0]) || strings.Contains(k[0], "...") {
			continue
		}
		for i := range k[0] {
			s := cxShown(k[0][:i], true)
			if strings.Contains(k[1], ":codex") {
				continue
			}
			for _, bad := range []string{":c", "::", "【", "\ue200", "purpose"} {
				if strings.Contains(s, bad) {
					t.Errorf("%q shows while it comes: %q", bad, s)
				}
			}
			if !strings.HasPrefix(strings.TrimRight(k[1], " \n"), strings.TrimRight(s, " \n")) {
				t.Errorf("%q isn't how %q begins", s, k[1])
			}
		}
	}
}

func TestCodexFileLink(t *testing.T) {
	emptyState(t)
	c := testChat(t, newUUID())
	const raw = `Готово. :codex-file-citation{path="/U/мой отчёт (1).pdf" purpose="output"} и всё.`
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cxStarted(&cxItem{Type: "agentMessage", ID: "m"}, "t")
	for _, r := range raw {
		c.cxWrite("cx:m", string(r))
	}
	it := c.item("cx:m")
	if links := answerLinks(it.Text); len(links) != 1 || linkedFile(links[0], "/p") != "/U/мой отчёт (1).pdf" {
		t.Errorf("%q: %q", it.Text, links)
	}
	c.cxCompleted(&cxItem{Type: "agentMessage", ID: "m", Text: raw}, "t")
	const plain = "Готово. мой отчёт (1).pdf и всё."
	if got := c.summary().Preview; got != plain {
		t.Errorf("preview %q", got)
	}
	if got := pushPreview(c.lastAnswer()); got != plain {
		t.Errorf("push %q", got)
	}
	c.cxStarted(&cxItem{Type: "agentMessage", ID: "only"}, "t")
	c.cxCompleted(&cxItem{Type: "agentMessage", ID: "only", Text: "::archive-thread{}"}, "t")
	if c.item("cx:only") != nil {
		t.Error("an answer of nothing but marks stays")
	}
	c.cxStarted(&cxItem{Type: "agentMessage", ID: "cut"}, "t")
	c.cxWrite("cx:cut", "So:")
	c.cxCutShort()
	if got := c.item("cx:cut").Text; got != "So:" {
		t.Errorf("cut short: %q", got)
	}

	old := newChat(ChatMeta{ID: newUUID()})
	old.restore([]*Item{{ID: "cx:a", Kind: "text", Text: raw, TS: time.Now()}, {ID: "t1", Kind: "text", Text: raw, TS: time.Now()}})
	if strings.Contains(old.items[0].Text, "citation") || old.items[1].Text != raw {
		t.Errorf("saved: %q, %q", old.items[0].Text, old.items[1].Text)
	}
}

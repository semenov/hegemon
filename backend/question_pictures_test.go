package main

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func drawPicture(t *testing.T, path string, w, h int, c color.Color) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	n := uint32(1)
	for y := range h {
		for x := range w {
			if n = n*1664525 + 1013904223; n>>28 == 0 { // so that it isn't a few bytes
				img.Set(x, y, color.Gray{uint8(n >> 16)})
			} else {
				img.Set(x, y, c)
			}
		}
	}
	var b bytes.Buffer
	png.Encode(&b, img)
	os.MkdirAll(filepath.Dir(path), 0o755)
	if err := os.WriteFile(path, b.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

// Each variant's picture stands at its answer, comes small and whole, and is kept as it was; the agent hears of one that isn't there.
func TestQuestionPictures(t *testing.T) {
	r := newNewsRig(t)
	r.hold()
	dir := r.c.projectDir()
	drawPicture(t, filepath.Join(dir, "icons/moon.png"), 1100, 2600, color.RGBA{20, 20, 90, 255})
	drawPicture(t, filepath.Join(dir, "icons/track.png"), 60, 60, color.RGBA{20, 190, 90, 255})
	give := func(text string) error {
		_, err := handleLocal(localRequest{Cmd: "task", To: "context", Chat: r.c.meta.ID, Text: text})
		return err
	}
	own := strings.NewReplacer("- → Да, по Туле", "- → Да, по Туле ![](icons/moon.png)", "- → Нет, по Москве", "- → Нет, по Москве ![](icons/track.png)")
	r.userAsks("paint it", "me")
	if err := give(strings.Replace(own.Replace(goodBrief), "track.png", "none.png", 1)); err == nil || !strings.Contains(err.Error(), "icons/none.png") {
		t.Fatal(err)
	}
	if err := give(own.Replace(goodBrief)); err != nil {
		t.Fatal(err)
	}
	r.says("Два склада.\n\nСчитать ли остатки магазина по складу в Туле?\n\n- → Да, по Туле\n- → Нет, по Москве")
	keeping.Wait()
	e := r.inbox()[0]
	if len(e.Pictures) != 2 || e.Pictures[0].Reply != "Да, по Туле" || e.Pictures[0].H != 2600 || e.Pictures[1].Reply != e.Replies[1] || e.Brief.Pictures != nil {
		t.Fatalf("%+v", e)
	}
	os.Remove(filepath.Join(dir, "icons/moon.png"))
	size := func(p Picture, small string) image.Config {
		t.Helper()
		st, resp := callAPI(rpcRequest{Method: "GET", Path: "/api/inbox/picture?id=" + e.ID + "&p=" + p.ID + small})
		if st != 200 {
			t.Fatal(st, resp)
		}
		data, _ := base64.StdEncoding.DecodeString(resp.(map[string]string)["data"])
		c, _, err := image.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	if s := size(e.Pictures[0], "&small=1"); s.Width != 800 && s.Height != 2000 {
		t.Error(s.Width, s.Height)
	}
	if s := size(e.Pictures[0], ""); s.Width != 1100 {
		t.Error(s.Width)
	}
	if s := size(e.Pictures[1], "&small=1"); s.Width != 60 {
		t.Error("blown up", s.Width)
	}
	for _, p := range []string{"../../state.json", "b-1", e.Pictures[0].ID + "-s"} {
		if st, _ := inboxPicture(e.ID, p, false); st != 404 {
			t.Error(p, st)
		}
	}
	both := (&noteShots{folder: r.c.meta.ID, list: e.Pictures}).picture()
	if c, _, err := image.DecodeConfig(bytes.NewReader(both)); err != nil || c.Width != noteSide {
		t.Error(err, c.Width)
	}
}

// What stands in the message is taken from there, and a sheet for all the answers stays one.
func TestPicturesOfTheMessage(t *testing.T) {
	r := newNewsRig(t)
	r.hold()
	dir := r.c.projectDir()
	drawPicture(t, filepath.Join(dir, "sheet.png"), 90, 240, color.White)
	drawPicture(t, filepath.Join(dir, "a.png"), 50, 50, color.Black)
	drawPicture(t, filepath.Join(dir, "b.png"), 51, 50, color.Black)
	r.userAsks("paint it", "me")
	r.says("Here.\n\n![All six](sheet.png)\n\nWhich icon shall the shop have?\n\n- → Moon\n- → Track")
	keeping.Wait()
	if p := r.inbox()[0].Pictures; len(p) != 1 || p[0].Reply != "" || !p[0].InText || p[0].Alt != "All six" {
		t.Fatalf("%+v", p)
	}
	for text, want := range map[string]string{
		"![Moon](a.png) ![track.](b.png)\n\nWhich?\n\n- → Moon\n- → Track":   "Moon/true Track/true",
		"![Moon](a.png) ![other](b.png)\n\nWhich?\n\n- → Moon\n- → Track":    "/true /true",
		"Which?\n\n- → Moon ![](a.png)\n- → ![Track](b.png)":                 "Moon/false Track/false",
		"![x](https://example.com/a.png) ![y](no.png)\n\nWhich?\n\n- → Moon": "",
	} {
		b := Brief{Pictures: keepPictures("c", messagePictures(text), func(s string) string { return resolvePicture(s, dir) })}
		b.good()
		var got []string
		for _, p := range b.Pictures {
			got = append(got, p.Reply+"/"+map[bool]string{true: "true", false: "false"}[p.InText])
		}
		if strings.Join(got, " ") != want {
			t.Errorf("%q: %v", text, got)
		}
	}
}

func TestBriefPictures(t *testing.T) {
	text := strings.Replace(goodBrief, "question:", "pictures:\n![Склады](<a b.png>)\n- `c.png`\nquestion:", 1)
	b := parseBrief(text)
	if len(b.Pictures) != 2 || b.Pictures[0].src != "a b.png" || b.Pictures[1].src != "c.png" || strings.Contains(b.Advice, "png") || b.check(false) != nil {
		t.Fatalf("%+v", b)
	}
	if s := b.report(); !strings.Contains(s, "![Склады](<a b.png>)\n\n![](<c.png>)\n\nСчитать ли") || theQuestion(s) != b.question {
		t.Fatal(s)
	}
	// About how something looks, without a picture: back once, then it's taken.
	looks := strings.NewReplacer("Считать ли остатки магазина по складу в Туле?", "Какой значок поставить магазину: луну или след?").Replace(goodBrief)
	n, checked := 0, checkBriefs
	checkBriefs = true
	defer func() { checkBriefs = checked }()
	if _, err := takeBrief(parseBrief(looks), looks, false, &n, asksClearly); err == nil || !strings.Contains(err.Error(), "no picture") {
		t.Fatal(err)
	}
	if _, err := takeBrief(parseBrief(looks), looks, false, &n, asksClearly); err != nil {
		t.Fatal(err)
	}
}

// A picture stands for the answer its words are about, in any ending; one that could be of two stands for none.
func TestPictureCalled(t *testing.T) {
	for _, c := range []struct {
		alt     string
		replies []string
		want    int
	}{
		{"луна", []string{"Корабль", "Луну"}, 1},
		{"moon.png: a plain blue square", []string{"The ship (red)", "The moon (blue)"}, 1},
		{"Variant 2", []string{"Variant 1", "Variant 2"}, 1},
		{"All the variants", []string{"Variant 1", "Variant 2"}, -1},
		{"The sheet", []string{"Blue", "Green"}, -1},
	} {
		if got := called(c.alt, c.replies); got != c.want {
			t.Errorf("%q among %q: %d, not %d", c.alt, c.replies, got, c.want)
		}
	}
}

// Lines one pixel wide are an even gray in the small one: none is left out.
func TestSmallerPictureIsEven(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 1290, 2000))
	for y := range 2000 {
		for x := range 1290 {
			img.Set(x, y, color.Gray{uint8(y % 2 * 255)})
		}
	}
	small := scaled(img, 200, 310)
	for y := range 310 {
		if v := small.RGBAAt(100, y).R; v < 100 || v > 156 {
			t.Fatalf("line %d is %d", y, v)
		}
	}
}

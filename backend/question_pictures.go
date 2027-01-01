package main

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

// Pictures of a question (hgm-xnf3jq; the user, Dec 31: "questions about the icon came to me just now, and there were no pictures in
// them"). The agent names them in a part of the brief, `pictures:`, or beside a ready answer, "- → Moon ![](moon.png)"; where it named none,
// those in the message that asks are taken. Each is copied beside the chat, or the task, at once, by what's in it: the file may change
// before the question is read. With it goes a small one, for the card and the notification. The question itself carries only their
// numbers, so it never waits for them (docs/inbox.md).

// Picture is one of a question's.
type Picture struct {
	ID     string `json:"id"`
	Alt    string `json:"alt,omitempty"`
	Reply  string `json:"reply,omitempty"` // the ready answer it stands for
	W      int    `json:"w,omitempty"`
	H      int    `json:"h,omitempty"`
	InText bool   `json:"in_text,omitempty"` // the message in the chat shows it too

	src string
	bad error // it can't be read
}

const (
	maxPictures    = 8
	smallWide      = 800
	smallHigh      = 2000
	smallAsItIs    = 120_000 // bytes: such a one is its own small one, so an icon keeps its transparent ground
	maxPixelsHere  = 24_000_000
	notePictureFor = 8 * time.Second // a notification waits no longer for its picture's way to the relay
)

var pictureID = regexp.MustCompile(`^b-[0-9a-f]{24}$`)

func smallOf(path string) string { return path + "-s" }

// takeImages takes the Markdown images out of a text.
func takeImages(text string) (rest string, pics []Picture) {
	if !strings.Contains(text, "![") {
		return text, nil
	}
	var b strings.Builder
	for {
		m := imageOpens.FindStringIndex(text)
		if m == nil {
			break
		}
		src, n, ok := linkTarget(text[m[1]:])
		if !ok {
			b.WriteString(text[:m[1]])
			text = text[m[1]:]
			continue
		}
		pics = append(pics, Picture{Alt: strings.TrimSpace(text[m[0]+2 : m[1]-2]), src: src})
		b.WriteString(text[:m[0]])
		text = text[m[1]+n:]
	}
	return b.String() + text, pics
}

var gaps = regexp.MustCompile(`\n[ \t]*\n(?:[ \t]*\n)+`)

// withoutImages is takeImages for a part of a brief: no holes are left where they stood.
func withoutImages(text string) (string, []Picture) {
	rest, pics := takeImages(text)
	if len(pics) == 0 {
		return text, nil
	}
	return strings.TrimSpace(gaps.ReplaceAllString(rest, "\n\n")), pics
}

// replyOf is a ready answer without its picture; one that's only a picture is called as that is.
func replyOf(raw string) (string, []Picture) {
	rest, pics := takeImages(raw)
	if len(pics) == 0 {
		return raw, nil
	}
	if rest = oneLine(rest); rest == "" {
		rest = pics[0].Alt
	}
	for i := range pics {
		pics[i].Reply = rest
	}
	return rest, pics[:1]
}

func plainReplies(raw []string) (out []string) {
	for _, r := range raw {
		if r, _ = replyOf(r); r != "" {
			out = append(out, r)
		}
	}
	return out
}

// namedPictures reads the part `pictures:`: Markdown images, or bare paths, one in a line.
func namedPictures(part string) (pics []Picture) {
	for _, l := range strings.Split(part, "\n") {
		if _, in := takeImages(l); len(in) > 0 {
			pics = append(pics, in...)
		} else if l = strings.Trim(strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(l), "-*•")), "`"); l != "" {
			pics = append(pics, Picture{src: l})
		}
	}
	return pics
}

// messagePictures are those of a message that asks: in its text, and beside its ready answers.
func messagePictures(text string) (pics []Picture) {
	body, raw := splitRaw(text)
	var replies []string
	for _, r := range raw {
		s, in := replyOf(r)
		replies, pics = append(replies, s), append(pics, in...)
	}
	_, in := takeImages(body)
	for i := range in {
		in[i].InText = true
	}
	return tied(append(in, pics...), replies)
}

// tied: pictures called as the ready answers, each as another one, stand for them.
func tied(pics []Picture, replies []string) []Picture {
	free := 0
	is := map[string]int{}
	for i, p := range pics {
		if p.Reply != "" {
			return pics // the agent has said itself what stands where
		}
		free++
		if j := called(p.Alt, replies); j >= 0 {
			if _, twice := is[replies[j]]; twice {
				return pics
			}
			is[replies[j]] = i
		}
	}
	if len(is) < 2 || len(is) != free {
		return pics
	}
	for r, i := range is {
		pics[i].Reply = r
	}
	return pics
}

// called: which answer a picture's words are about: the same words, or the one answer with the most of them in any ending ("луна", "Луну"). -1: none, or two.
func called(alt string, replies []string) int {
	if j := slices.IndexFunc(replies, func(r string) bool { return sameName(alt, r) }); j >= 0 {
		return j
	}
	words := func(s string) []string {
		return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	}
	alike := func(a, b string) bool {
		x, y := []rune(a), []rune(b)
		n := 0
		for n < min(len(x), len(y)) && x[n] == y[n] {
			n++
		}
		return a == b || n >= 3 && n >= max(len(x), len(y))-2
	}
	best, at, twice := 0, -1, false
	for j, r := range replies {
		n := 0
		for _, w := range words(r) {
			if slices.ContainsFunc(words(alt), func(a string) bool { return alike(a, w) }) {
				n++
			}
		}
		if n > best {
			best, at, twice = n, j, false
		} else if n == best {
			twice = true
		}
	}
	if best == 0 || twice {
		return -1
	}
	return at
}

func sameName(alt, reply string) bool {
	plain := func(s string) string {
		return strings.ToLower(strings.Trim(oneLine(s), " .!,:;\"'«»“”"))
	}
	return plain(alt) != "" && plain(alt) == plain(reply)
}

// keep copies them into the folder of a chat, or a task: no lock held, it takes a moment. resolve: where a path of the agent's leads.
func keepPictures(folder string, pics []Picture, resolve func(string) string) []Picture {
	var out []Picture
	for _, p := range pics {
		if strings.HasPrefix(p.src, "http://") || strings.HasPrefix(p.src, "https://") || strings.HasPrefix(p.src, "data:") {
			p.bad = errors.New("it isn't a file on this computer: save it in one first")
		} else if data, err := preparePicture(resolve(p.src)); err != nil {
			p.bad = err
		} else {
			p.bad = p.keep(folder, data)
		}
		if p.bad == nil && slices.ContainsFunc(out, func(o Picture) bool { return o.ID == p.ID && (o.Reply == p.Reply || p.Reply == "") }) {
			continue
		}
		if p.Alt = clip(oneLine(p.Alt), 200); len(out) < maxPictures {
			out = append(out, p)
		}
	}
	return out
}

// keep writes the picture and its small one, unless they're there.
func (p *Picture) keep(folder string, data []byte) error {
	size, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || size.Width < 1 || size.Height < 1 {
		return fmt.Errorf("%s isn't a picture the "+computer+" can read", filepath.Base(p.src))
	}
	h := sha256.Sum256(data)
	p.ID, p.W, p.H = fmt.Sprintf("b-%x", h[:12]), size.Width, size.Height
	path := filepath.Join(imagesDir(folder), p.ID)
	if !isFile(path) {
		savePicture(folder, path, data)
	}
	if !isFile(smallOf(path)) && len(data) > smallAsItIs {
		if small := smaller(path, data, p.W, p.H, smallWide, smallHigh); small != nil && len(small) < len(data) {
			savePicture(folder, smallOf(path), small)
		}
	}
	return nil
}

// smaller: of the file at path, w by h, one that fits into wide by high. Nil if it can't, then the whole one goes.
func smaller(path string, data []byte, w, h, wide, high int) []byte {
	k := min(1, float64(wide)/float64(w), float64(high)/float64(h))
	sw, sh := max(1, int(float64(w)*k)), max(1, int(float64(h)*k))
	if http.DetectContentType(data) == "image/jpeg" || w > maxPixelsHere/h { // a photo may have to be turned: toJPEG knows how
		tmp, err := os.CreateTemp("", "lunokod-picture-*.jpg")
		if err != nil {
			return nil
		}
		tmp.Close()
		defer os.Remove(tmp.Name())
		if toJPEG(path, tmp.Name(), fmt.Sprint(max(sw, sh))) != nil {
			return nil
		}
		small, _ := os.ReadFile(tmp.Name())
		return small
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil
	}
	return jpegOf(scaled(img, sw, sh))
}

// halved makes a picture twice smaller until it's less than twice as large as wanted: in one step ApproxBiLinear leaves
// pixels out, and small letters fall apart into dots. The kinds that don't would hold a long screenshot in floats, 32 bytes a pixel.
func halved(img image.Image, w, h int) image.Image {
	for b := img.Bounds(); b.Dx() >= 2*w && b.Dy() >= 2*h; b = img.Bounds() {
		half := image.NewRGBA(image.Rect(0, 0, b.Dx()/2, b.Dy()/2))
		draw.ApproxBiLinear.Scale(half, half.Bounds(), img, b, draw.Src, nil)
		img = half
	}
	return img
}

func scaled(img image.Image, w, h int) *image.RGBA {
	img = halved(img, w, h)
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(out, out.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	draw.ApproxBiLinear.Scale(out, out.Bounds(), img, img.Bounds(), draw.Over, nil)
	return out
}

func jpegOf(img image.Image) []byte {
	var b bytes.Buffer
	if jpeg.Encode(&b, img, &jpeg.Options{Quality: 82}) != nil {
		return nil
	}
	return b.Bytes()
}

func readPicture(folder, id string, small bool) ([]byte, error) {
	path := filepath.Join(imagesDir(folder), id)
	if small {
		if data, err := os.ReadFile(smallOf(path)); err == nil {
			return data, nil
		}
	}
	return os.ReadFile(path)
}

// entryFolder is where the pictures of an entry of the inbox lie; "": it can have none.
func entryFolder(entry string) string {
	at := strings.Split(entry, "/")
	switch {
	case len(at) < 3:
		return ""
	case at[0] == "t":
		return taskPictures(at[2])
	case at[0] == "q" || at[0] == "n":
		return at[1]
	}
	return ""
}

// inboxPicture: GET /api/inbox/picture?id=<entry>&p=<picture>&small=1. Only what was copied for a question is read.
func inboxPicture(entry, id string, small bool) (int, any) {
	folder := entryFolder(entry)
	if folder == "" || !pictureID.MatchString(id) {
		return 404, errBody("There's no such picture")
	}
	data, err := readPicture(folder, id, small)
	if err != nil {
		return 404, errBody("There's no such picture")
	}
	return 200, pictureBody(data)
}

// ---- whose they are ----

// readBrief is parseBrief with its pictures copied. No lock held.
func readBrief(text, folder string, resolve func(string) string) Brief {
	b := parseBrief(text)
	b.Pictures = keepPictures(folder, b.Pictures, resolve)
	return b
}

// badPictures says which can't be shown, for the agent.
func (b Brief) badPictures() (out []string) {
	for _, p := range b.Pictures {
		if p.bad != nil {
			out = append(out, "the picture “"+p.src+"” can't be shown: "+strings.TrimSuffix(p.bad.Error(), ".")+". Give its path from the project's folder, or the whole one")
		}
	}
	return out
}

// good drops them.
func (b *Brief) good() {
	b.Pictures = slices.DeleteFunc(slices.Clone(b.Pictures), func(p Picture) bool { return p.bad != nil })
}

// bare is the brief for the apps, which have its pictures beside it.
func (b *Brief) bare() *Brief {
	if b == nil || len(b.Pictures) == 0 {
		return b
	}
	cp := *b
	cp.Pictures = nil
	return &cp
}

// picturesPrompt is how a question is given its pictures.
const picturesPrompt = `A question about something that can be seen (an icon, a screen, a colour, a drawing, a chart) never goes to the user without its picture, if there is one or you can easily make one: they choose by looking. Pictures are files on this computer, by their paths. In the message they stand as always, ![what it shows](path). When each ready answer has a picture of its own, put it beside that answer: "- → The moon ![](icons/moon.png)"; the app shows it with the button, and the user chooses by the picture. So make a picture for each variant rather than one sheet with all of them; one sheet will do too, if its variants are named in it as in the answers. The app takes the pictures of the message with the question into the user's inbox and the notification by itself; what isn't in the message, or should stand there instead, goes into the question's context, in a part of its own, "pictures:", with a line for each.`

const picturesNews = "The user's inbox shows the pictures of a question now.\n\n"

// picturesRev brought it to the chats that go on; a task's rules come with it.
const picturesRev = nameRev + 1

func (c *Chat) tellPictures() bool {
	return !c.isRoom() && c.meta.PromptRev >= inboxRev && c.meta.PromptRev < picturesRev
}

// aboutLooks: a question of how something looks, which mustn't come without a picture if there is one.
var aboutLooks = regexp.MustCompile(`(?i)\b(icon|logo|design|colou?r|font|layout|mock-?up|sketch|screenshot|look)s?\b|знач(ок|к)|икон|логотип|дизайн|макет|эскиз|набросо?к|цвет|шрифт|картинк|снимо?к|выгляд`)

func (b Brief) looks() bool {
	return b.Kind == needDecide && len(b.Pictures) == 0 && aboutLooks.MatchString(b.question+"\n"+strings.Join(b.replies, "\n"))
}

const looksWithout = "it's about how something looks, and has no picture. If there is one, or you can easily make one, give it: `pictures:` with a line for each, ![what it shows](path), or beside the ready answer it stands for, “- → The moon ![](moon.png)”. If there's none, send the same text again"

// pictures are the question's own, from its brief, or those of its message.
func (q OpenQuestion) pictures() []Picture {
	if q.Brief == nil || len(q.Brief.Pictures) == 0 {
		return q.Shown
	}
	out := slices.Clone(q.Brief.Pictures)
	for i := range out {
		out[i].InText = slices.ContainsFunc(q.Shown, func(p Picture) bool { return p.ID == out[i].ID && p.InText })
	}
	return out
}

// showsPictures copies those of the message that asks, a moment after. Caller holds c.mu.
func (c *Chat) showsPictures(q OpenQuestion) {
	it := c.find(cmp.Or(q.Msg, q.ID))
	if it == nil {
		return
	}
	pics := messagePictures(it.Text)
	if len(pics) == 0 {
		return
	}
	chat, dir := c.meta.ID, c.projectDir()
	keeping.Add(1)
	go func() {
		defer keeping.Done()
		b := Brief{Pictures: keepPictures(chat, pics, func(src string) string { return resolvePicture(src, dir) })}
		if b.good(); len(b.Pictures) == 0 {
			return
		}
		c.eachQuestion(func(o *OpenQuestion) {
			if o.ID == q.ID && o.Msg == q.Msg {
				o.Shown = b.Pictures
			}
		})
		c.mu.Lock()
		c.emitMeta()
		c.mu.Unlock()
		listChanged()
	}()
}

// ---- the notification's ----

// noteShots is what a notification shows: the list, and what it's made of if the list isn't there yet.
type noteShots struct {
	folder string
	list   []Picture
	text   string // the message
	dir    string

	once sync.Once
	data []byte
}

// canNotePicture is what an app says it can (AppVersion.can): its notifications fetch a picture.
const canNotePicture = "note_picture"

// pass puts the picture into the relay's store, sealed with a key of its own, for one phone: the note then has where it is, and the key.
// Without it, or if that takes long, the note goes as it is.
func (s *noteShots) pass() json.RawMessage {
	if s == nil {
		return nil
	}
	s.once.Do(func() { s.data = s.picture() })
	if len(s.data) == 0 {
		return nil
	}
	got := make(chan json.RawMessage, 1)
	go func() {
		m, err := uploadBlob(s.data, "")
		if err != nil {
			log.Printf("push: the picture: %v", err)
			got <- nil
			return
		}
		got <- mustJSON(map[string]any{"url": m["url"], "key": m["key"], "token": m["token"]})
	}()
	select {
	case p := <-got:
		return p
	case <-time.After(notePictureFor):
		return nil
	}
}

const (
	noteSide = 1000
	noteGap  = 24
)

// picture is one for the notification: iOS shows one there, so several stand side by side. nil: none.
func (s *noteShots) picture() []byte {
	list := s.list
	if len(list) == 0 && s.text != "" {
		b := Brief{Pictures: keepPictures(s.folder, messagePictures(s.text), func(src string) string { return resolvePicture(src, s.dir) })}
		b.good()
		list = b.Pictures
	}
	var own []Picture
	for _, p := range list {
		if p.Reply != "" {
			own = append(own, p)
		}
	}
	if len(own) < 2 {
		own = list[:min(1, len(list))]
	}
	var imgs []image.Image
	for _, p := range own[:min(4, len(own))] {
		data, err := readPicture(s.folder, p.ID, true)
		if err != nil || p.W > maxPixelsHere/max(1, p.H) {
			return nil
		}
		known := http.DetectContentType(data) != "image/webp" // iOS puts none by a notification
		if len(own) == 1 && known {
			if len(data) <= 600_000 {
				return data
			}
			return nil
		}
		img, _, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			return nil
		}
		if len(own) == 1 {
			return jpegOf(scaled(img, img.Bounds().Dx(), img.Bounds().Dy()))
		}
		imgs = append(imgs, img)
	}
	if len(imgs) == 0 {
		return nil
	}
	return jpegOf(sideBySide(imgs))
}

// sideBySide puts two to four pictures into one, in the order of the answers.
func sideBySide(imgs []image.Image) image.Image {
	cols, rows := len(imgs), 1
	if len(imgs) == 4 {
		cols, rows = 2, 2
	}
	cell := (noteSide - noteGap*(cols+1)) / cols
	out := image.NewRGBA(image.Rect(0, 0, noteSide, rows*cell+(rows+1)*noteGap))
	draw.Draw(out, out.Bounds(), image.NewUniform(color.Gray{0xf2}), image.Point{}, draw.Src)
	for i, img := range imgs {
		b := img.Bounds()
		k := min(float64(cell)/float64(b.Dx()), float64(cell)/float64(b.Dy()))
		w, h := max(1, int(float64(b.Dx())*k)), max(1, int(float64(b.Dy())*k))
		x := noteGap + i%cols*(cell+noteGap) + (cell-w)/2
		y := noteGap + i/cols*(cell+noteGap) + (cell-h)/2
		img = halved(img, w, h)
		draw.ApproxBiLinear.Scale(out, image.Rect(x, y, x+w, y+h), img, img.Bounds(), draw.Over, nil)
	}
	return out
}

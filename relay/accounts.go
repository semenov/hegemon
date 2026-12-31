package main

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math/big"
	"net"
	"net/http"
	"net/mail"
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"
)

// Who is where: an email, its computers, and the devices tied to each computer.
//
// Only computers sign in. A computer asks with an email (POST /v1/computer/signin), a letter with a link goes
// there, and the page behind the link names the computer and lets it in by a button: mail programs open links by themselves.
// The page and the computer show the same number, so that one isn't talked into letting somebody else's computer in.
//
// The lists here are a record and nothing more. Who may talk to a computer is decided by the computer, by its own
// list of keys, so whoever gets into this server can't add a device of theirs. No keys of devices here, no addresses
// for notifications (relay/push.go keeps none either), and no emails in the log.
//
// Every request of a computer is signed as a push is (signedBody), so its key is all it needs.

const (
	computerCtx = "hegemon-computer-v1"
	signInLife  = 15 * time.Minute
	roomLife    = 10 * time.Minute
	maxRooms    = 3 // of one computer at once
	maxDevices  = 100
)

type deviceEntry struct {
	ID       string    `json:"id"` // the computer's name for it, made from its key
	Name     string    `json:"name"`
	Kind     string    `json:"kind,omitempty"` // iphone | ipad | mac | android
	Added    time.Time `json:"added,omitzero"`
	LastSeen time.Time `json:"last_seen,omitzero"`
}

type computerEntry struct {
	ID       string        `json:"id"`
	Name     string        `json:"name"`
	Kind     string        `json:"kind,omitempty"` // mac | linux
	Added    time.Time     `json:"added,omitzero"`
	LastSeen time.Time     `json:"last_seen,omitzero"`
	Devices  []deviceEntry `json:"devices"`
}

type account struct {
	ID        string           `json:"id"`
	Mail      string           `json:"mail"`
	Added     time.Time        `json:"added,omitzero"`
	Computers []*computerEntry `json:"computers"`
}

// A computer that asked to be let in and waits for the button to be pressed.
type asking struct {
	mac, mail, name, kind string
	check                 string
	until                 time.Time
}

type room struct {
	mac   string
	until time.Time
}

// An email that a computer has just erased, by its hash: the same request again, when the answer was lost, isn't refused.
type erasure struct {
	mail  [32]byte
	until time.Time
}

type accounts struct {
	path   string
	base   string // what links begin with: https://hegemon.semenov.ai
	send   func(to, subject, text, html string) error
	limits limits

	knows func(mac string) bool // guests.go; not with mu held

	mu       sync.Mutex
	unsaved  bool // only when somebody was seen last (keepSeen)
	list     []*account
	waiting  map[[32]byte]*asking // by the hash of the link's token
	rooms    map[string]*room
	erased   map[string]erasure // by the computer that did it
	required bool               // a computer that isn't signed in isn't connected
}

func openAccounts(dataDir string) (*accounts, error) {
	a := &accounts{path: filepath.Join(dataDir, "accounts.json"), base: "https://hegemon.semenov.ai",
		waiting: map[[32]byte]*asking{}, rooms: map[string]*room{}, erased: map[string]erasure{}}
	data, err := os.ReadFile(a.path)
	if errors.Is(err, os.ErrNotExist) {
		return a, nil
	}
	if err == nil {
		err = json.Unmarshal(data, &a.list)
	}
	if err != nil { // never begun anew over a list that can't be read
		return nil, fmt.Errorf("%s: %w", a.path, err)
	}
	return a, nil
}

// save is called with mu held.
func (a *accounts) save() error {
	data, err := json.MarshalIndent(a.list, "", " ")
	if err != nil {
		return err
	}
	f, err := os.OpenFile(a.path+".new", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	if err = os.Rename(a.path+".new", a.path); err == nil {
		a.unsaved = false
	}
	return err
}

// of is called with mu held.
func (a *accounts) of(mac string) (*account, *computerEntry) {
	for _, u := range a.list {
		for _, c := range u.Computers {
			if c.ID == mac {
				return u, c
			}
		}
	}
	return nil, nil
}

// leave takes a computer off the list, and with the last one its email: nothing is kept that isn't used. With mu held.
func (a *accounts) leave(mac string) bool {
	u, c := a.of(mac)
	if c == nil {
		return false
	}
	u.Computers = slices.DeleteFunc(u.Computers, func(x *computerEntry) bool { return x == c })
	if len(u.Computers) == 0 {
		a.list = slices.DeleteFunc(a.list, func(x *account) bool { return x == u })
	}
	return true
}

// signOut is leave, saved. If it can't be, the computer is still signed in, here as on the disk. With mu held.
func (a *accounts) signOut(mac string) (bool, error) {
	u, _ := a.of(mac)
	if u == nil {
		return false, nil
	}
	list, computers := slices.Clone(a.list), slices.Clone(u.Computers)
	a.leave(mac)
	if err := a.save(); err != nil {
		a.list, u.Computers = list, computers
		return false, err
	}
	return true, nil
}

var errOtherMail = errors.New("not signed in with this email")

// erase deletes an email whole: with all its computers, their devices' names and the letters on their way to it. Only a computer signed in
// with it may; the others find out when they ask next. The computer names the email it means: what was confirmed there may be about
// one it no longer has. With mu held.
func (a *accounts) erase(mac, mail string) error {
	sum := sha256.Sum256([]byte(mail))
	u, _ := a.of(mac)
	if u == nil || u.Mail != mail {
		if e, ok := a.erased[mac]; u == nil && ok && e.mail == sum && time.Now().Before(e.until) {
			return nil
		}
		return errOtherMail
	}
	was := a.list
	a.list = slices.DeleteFunc(slices.Clone(a.list), func(x *account) bool { return x == u })
	if err := a.save(); err != nil {
		a.list = was
		return err
	}
	for k, w := range a.waiting {
		if w.mail == mail {
			delete(a.waiting, k)
		}
	}
	a.forget(mac)
	for k, e := range a.erased {
		if time.Now().After(e.until) {
			delete(a.erased, k)
		}
	}
	a.erased[mac] = erasure{sum, time.Now().Add(10 * time.Minute)}
	log.Printf("computer %s… erased its email, with %d computers", mac[:8], len(u.Computers))
	return nil
}

func (a *accounts) mayConnect(mac string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	_, c := a.of(mac)
	return !a.required || c != nil
}

// seen: the computer came or went. Written with the next save: one that comes and goes would have the file written each time.
func (a *accounts) seen(mac string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, c := a.of(mac); c != nil {
		c.LastSeen = now()
		a.unsaved = true
	}
}

func (a *accounts) keepSeen() {
	for {
		time.Sleep(10 * time.Minute)
		a.saveSeen()
	}
}

func (a *accounts) saveSeen() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.unsaved {
		if err := a.save(); err != nil {
			log.Printf("accounts: %v", err)
		}
	}
}

func now() time.Time { return time.Now().UTC().Truncate(time.Second) }

// ---- a computer's requests ----

type computerRequest struct {
	Mail    string        `json:"mail"`
	Name    string        `json:"name"`
	Kind    string        `json:"kind"`
	Lang    string        `json:"lang"`
	Devices []deviceEntry `json:"devices"`
}

type accountState struct {
	Mail      string        `json:"mail,omitempty"`      // signed in with it
	Computers int           `json:"computers,omitempty"` // how many are, this one among them
	Waiting   *waitingState `json:"waiting,omitempty"`
}

type waitingState struct {
	Mail  string    `json:"mail"`
	Check string    `json:"check"`
	Until time.Time `json:"until"`
}

// state is called with mu held.
func (a *accounts) state(mac string) accountState {
	var s accountState
	if u, _ := a.of(mac); u != nil {
		s.Mail, s.Computers = u.Mail, len(u.Computers)
	}
	for _, w := range a.waiting {
		if w.mac == mac && time.Now().Before(w.until) {
			s.Waiting = &waitingState{Mail: w.mail, Check: w.check, Until: w.until}
		}
	}
	return s
}

func (a *accounts) computer(w http.ResponseWriter, r *http.Request) {
	op := r.PathValue("op")
	mac, body, ok := signedBody(w, r, computerCtx, op, 64<<10)
	if !ok {
		return
	}
	var q computerRequest
	if len(body) > 0 && json.Unmarshal(body, &q) != nil {
		fail(w, http.StatusBadRequest, errors.New("bad request"))
		return
	}
	if who := a.limits.use(limit{"this computer", "mac " + mac, rate{120, time.Second}},
		limit{"this network", "asks " + clientAddress(r), rate{300, 500 * time.Millisecond}}); who != "" {
		tooMany(w, who)
		return
	}
	switch op {
	case "signin":
		a.signIn(w, r, mac, q)
	case "account":
		a.mu.Lock()
		defer a.mu.Unlock()
		answer(w, a.state(mac))
	case "signout":
		a.mu.Lock()
		defer a.mu.Unlock()
		a.forget(mac)
		if left, err := a.signOut(mac); err != nil {
			a.broken(w, err)
			return
		} else if left {
			log.Printf("computer %s… signed out", mac[:8])
		}
		answer(w, a.state(mac))
	case "erase":
		a.mu.Lock()
		defer a.mu.Unlock()
		if err := a.erase(mac, q.Mail); err == errOtherMail {
			fail(w, http.StatusConflict, err)
		} else if err != nil {
			a.broken(w, err)
		} else {
			answer(w, a.state(mac))
		}
	case "devices":
		a.devices(w, mac, q)
	case "code":
		a.openRoom(w, r, mac)
	default:
		fail(w, http.StatusNotFound, errors.New("no such call"))
	}
}

func (a *accounts) broken(w http.ResponseWriter, err error) {
	log.Printf("accounts: %v", err)
	fail(w, http.StatusInternalServerError, errors.New("couldn't save it"))
}

// forget drops what a computer asked for before. With mu held.
func (a *accounts) forget(mac string) {
	for k, w := range a.waiting {
		if w.mac == mac || time.Now().After(w.until) {
			delete(a.waiting, k)
		}
	}
}

var (
	kindRe     = regexp.MustCompile(`^[a-z]{0,16}$`)
	deviceIDRe = regexp.MustCompile(`^[0-9a-f]{16}$`)
	tokenRe    = regexp.MustCompile(`^[A-Za-z0-9_-]{32}$`)
)

func cleanMail(s string) (string, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	p, err := mail.ParseAddress(s)
	return s, err == nil && p.Address == s && len(s) <= 254 && strings.Contains(s[strings.LastIndex(s, "@")+1:], ".")
}

// cleanName is a name as it may be shown.
func cleanName(s string, most int) string {
	s = strings.Join(strings.FieldsFunc(s, func(r rune) bool { return unicode.IsControl(r) || unicode.IsSpace(r) || r == unicode.ReplacementChar }), " ")
	if r := []rune(s); len(r) > most {
		s = strings.TrimSpace(string(r[:most])) + "…"
	}
	return s
}

// nameInLetter: a stranger's computer may be called anything, and a letter from us must not carry a link of theirs.
func nameInLetter(s string) string {
	return cleanName(strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || strings.ContainsRune(" -_'’()", r) {
			return r
		}
		return ' '
	}, s), 40)
}

// signIn sends the letter. The answer is the same whether we know the address or not.
func (a *accounts) signIn(w http.ResponseWriter, r *http.Request, mac string, q computerRequest) {
	to, ok := cleanMail(q.Mail)
	if !ok {
		fail(w, http.StatusBadRequest, errors.New("not an email address"))
		return
	}
	if a.send == nil {
		fail(w, http.StatusServiceUnavailable, errors.New("no letters from here yet"))
		return
	}
	if !kindRe.MatchString(q.Kind) {
		q.Kind = ""
	}
	name := cleanName(q.Name, 60)
	if name == "" {
		name = "computer"
	}
	// Resend's free plan stops at 100 letters a day: 50 at once and 50 more over the day.
	if who := a.limits.use(
		limit{"this address, for a minute", "gap " + to, rate{1, time.Minute}},
		limit{"this address", "letters " + to, rate{4, 6 * time.Hour}},
		limit{"this computer", "letters by " + mac, rate{5, 4 * time.Hour}},
		limit{"this network", "letters from " + clientAddress(r), rate{8, 15 * time.Minute}},
		limit{"all", "letters", rate{50, 29 * time.Minute}}); who != "" {
		log.Printf("computer %s…: no letter, over the limit (%s)", mac[:8], who)
		tooMany(w, who)
		return
	}
	raw := make([]byte, 24)
	rand.Read(raw)
	token := base64.RawURLEncoding.EncodeToString(raw)
	s := &asking{mac: mac, mail: to, name: name, kind: q.Kind, check: digits(4), until: time.Now().Add(signInLife)}
	key := sha256.Sum256([]byte(token))
	a.mu.Lock()
	a.forget(mac)
	a.waiting[key] = s
	a.mu.Unlock()
	// Behind the "#", which browsers don't send: the token isn't in any log on the way.
	subject, text, html := letter(q.Lang, nameInLetter(name), a.base+"/signin#"+token)
	if err := a.send(to, subject, text, html); err != nil {
		log.Printf("letter: %v", err)
		a.mu.Lock()
		delete(a.waiting, key)
		a.mu.Unlock()
		fail(w, http.StatusBadGateway, errors.New("the letter wasn't sent"))
		return
	}
	log.Printf("computer %s… asked to sign in", mac[:8])
	a.mu.Lock()
	defer a.mu.Unlock()
	answer(w, a.state(mac))
}

func (a *accounts) devices(w http.ResponseWriter, mac string, q computerRequest) {
	a.mu.Lock()
	defer a.mu.Unlock()
	_, c := a.of(mac)
	if c == nil {
		answer(w, a.state(mac)) // not signed in: nothing is kept
		return
	}
	if len(q.Devices) > maxDevices {
		q.Devices = q.Devices[:maxDevices]
	}
	was, _ := json.Marshal(c)
	c.Devices = []deviceEntry{}
	for _, d := range q.Devices {
		if deviceIDRe.MatchString(d.ID) && kindRe.MatchString(d.Kind) {
			d.Name = cleanName(d.Name, 60)
			c.Devices = append(c.Devices, d)
		}
	}
	if n := cleanName(q.Name, 60); n != "" {
		c.Name = n
	}
	if q.Kind != "" && kindRe.MatchString(q.Kind) {
		c.Kind = q.Kind
	}
	if is, _ := json.Marshal(c); !bytes.Equal(was, is) {
		if err := a.save(); err != nil {
			a.broken(w, err)
			return
		}
	}
	c.LastSeen, a.unsaved = now(), true
	answer(w, a.state(mac))
}

// ---- the page behind the link ----

func (a *accounts) page(w http.ResponseWriter, r *http.Request) {
	var q struct{ Token string }
	if json.NewDecoder(io.LimitReader(r.Body, 1<<10)).Decode(&q) != nil || !tokenRe.MatchString(q.Token) {
		fail(w, http.StatusBadRequest, errors.New("bad request"))
		return
	}
	if who := a.limits.use(limit{"this network", "page " + clientAddress(r), rate{60, 5 * time.Second}}); who != "" {
		tooMany(w, who)
		return
	}
	key := sha256.Sum256([]byte(q.Token))
	a.mu.Lock()
	defer a.mu.Unlock()
	s := a.waiting[key]
	if s == nil || time.Now().After(s.until) {
		fail(w, http.StatusNotFound, errors.New("no longer good"))
		return
	}
	if r.PathValue("op") == "confirm" {
		if err := a.letIn(s); err != nil {
			a.broken(w, err)
			return
		}
		delete(a.waiting, key)
		log.Printf("computer %s… signed in", s.mac[:8])
	}
	answer(w, map[string]string{"computer": s.name, "kind": s.kind, "mail": s.mail, "check": s.check})
}

// letIn is called with mu held.
func (a *accounts) letIn(s *asking) error {
	delete(a.erased, s.mac)
	c := &computerEntry{ID: s.mac, Added: now(), Devices: []deviceEntry{}}
	if u, old := a.of(s.mac); old != nil {
		c = old // signed in again, or with another email
		if u.Mail != s.mail {
			a.leave(s.mac)
		}
	}
	c.Name, c.Kind, c.LastSeen = s.name, s.kind, now()
	i := slices.IndexFunc(a.list, func(u *account) bool { return u.Mail == s.mail })
	if i < 0 {
		id := make([]byte, 8)
		rand.Read(id)
		a.list = append(a.list, &account{ID: hex.EncodeToString(id), Mail: s.mail, Added: now()})
		i = len(a.list) - 1
	}
	if u := a.list[i]; !slices.Contains(u.Computers, c) {
		u.Computers = append(u.Computers, c)
	}
	return a.save()
}

// ---- codes for tying a device ----

// A code a person types is <room><secret>. The room, given out here, says only which computer it is; the secret's six
// digits never come here, and the devices prove they know them in a way that gives nothing to try them on (backend/code.go).
func (a *accounts) openRoom(w http.ResponseWriter, r *http.Request, mac string) {
	of := []limit{{"this network", "rooms " + clientAddress(r), rate{30, 20 * time.Second}}}
	if !a.knows(mac) {
		// Not refused: a computer just installed asks a moment before it's connected. But rooms given to made-up keys make
		// everybody's codes longer (below), so there are few of them.
		of = append(of, limit{"this network", "strange rooms " + clientAddress(r), rate{5, time.Minute}},
			limit{"all new computers", "strange rooms", rate{100, 6 * time.Second}})
	}
	if who := a.limits.use(of...); who != "" {
		tooMany(w, who)
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	var mine []string
	for k, x := range a.rooms {
		if time.Now().After(x.until) {
			delete(a.rooms, k)
		} else if x.mac == mac {
			mine = append(mine, k)
		}
	}
	slices.SortFunc(mine, func(x, y string) int { return a.rooms[x].until.Compare(a.rooms[y].until) })
	for len(mine) >= maxRooms {
		delete(a.rooms, mine[0])
		mine = mine[1:]
	}
	long := 3
	for n := 500; len(a.rooms) >= n; n *= 10 {
		long++
	}
	name := digits(long)
	for a.rooms[name] != nil {
		name = digits(long)
	}
	x := &room{mac: mac, until: time.Now().Add(roomLife)}
	a.rooms[name] = x
	answer(w, map[string]any{"room": name, "until": x.until})
}

func (a *accounts) whoseRoom(w http.ResponseWriter, r *http.Request) {
	if who := a.limits.use(limit{"this network", "code " + clientAddress(r), rate{15, 20 * time.Second}}); who != "" {
		tooMany(w, who)
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	x := a.rooms[r.PathValue("room")]
	if x == nil || time.Now().After(x.until) {
		fail(w, http.StatusNotFound, errors.New("no such code"))
		return
	}
	answer(w, map[string]string{"mac": x.mac})
}

// ---- small things ----

func answer(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(v)
}

func tooMany(w http.ResponseWriter, who string) {
	w.Header().Set("Retry-After", "60")
	fail(w, http.StatusTooManyRequests, errors.New("too many requests, limit for "+who))
}

func digits(n int) string {
	most := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(n)), nil)
	x, err := rand.Int(rand.Reader, most)
	if err != nil {
		panic(err)
	}
	return fmt.Sprintf("%0*d", n, x)
}

// clientAddress is whose limit it is: the address the proxy in front of us saw, for IPv6 the network, of which one has plenty.
func clientAddress(r *http.Request) string {
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	ip, err := netip.ParseAddr(host)
	if err == nil && (ip.IsLoopback() || ip.IsPrivate()) {
		all := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
		if x, err := netip.ParseAddr(strings.TrimSpace(all[len(all)-1])); err == nil { // the last is the proxy's own word
			ip = x
		}
	}
	if ip = ip.Unmap(); ip.Is6() {
		p, _ := ip.WithZone("").Prefix(64)
		return p.String()
	}
	return ip.String()
}

// ---- letters ----

func letter(lang, computer, link string) (subject, text, html string) {
	type words struct{ subject, head, what, button, not string }
	t := words{"Sign in to Hegemon", "Sign in to Hegemon", "The computer “" + computer + "” is signing in with this address.",
		"Let it in", "The link works for 15 minutes, once. If you didn't ask for this, do nothing: without the link nobody gets in."}
	if lang == "ru" {
		t = words{"Вход в Hegemon", "Вход в Hegemon", "Компьютер «" + computer + "» входит с этим адресом.",
			"Впустить", "Ссылка работает 15 минут, один раз. Если вы этого не просили, ничего не делайте: без ссылки никто не войдёт."}
	}
	text = t.what + "\n\n" + t.button + ": " + link + "\n\n" + t.not + "\n"
	html = `<div style="font:16px/1.5 -apple-system,Helvetica,Arial,sans-serif;max-width:480px;margin:0 auto;padding:24px;color:#1b1b1f">
<h1 style="font-size:24px;margin:0 0 12px">` + t.head + `</h1><p>` + t.what + `</p>
<p style="margin:24px 0"><a href="` + link + `" style="background:#5CF2CF;color:#161618;padding:13px 26px;border-radius:999px;text-decoration:none;font-weight:600;display:inline-block">` + t.button + `</a></p>
<p style="color:#6b6b76;font-size:14px">` + t.not + `</p></div>`
	return t.subject, text, html // the name is letters and digits only (nameInLetter)
}

var resendURL = "https://api.resend.com/emails"

// loadMail: letters go through resend.com with RESEND_KEY and MAIL_FROM ("Hegemon <hello@…>", a domain confirmed there);
// for tries MAIL_FILE has them written into a file instead. nil: nobody can sign in, everything else works.
func loadMail() func(to, subject, text, html string) error {
	if f := os.Getenv("MAIL_FILE"); f != "" {
		return func(to, subject, text, html string) error {
			return os.WriteFile(f, []byte("To: "+to+"\nSubject: "+subject+"\n\n"+text), 0o600)
		}
	}
	key, from := os.Getenv("RESEND_KEY"), os.Getenv("MAIL_FROM")
	if key == "" || from == "" {
		return nil
	}
	client := &http.Client{Timeout: 15 * time.Second}
	return func(to, subject, text, html string) error {
		body, _ := json.Marshal(map[string]any{"from": from, "to": []string{to}, "subject": subject, "text": text, "html": html})
		req, err := http.NewRequest("POST", resendURL, bytes.NewReader(body))
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+key)
		req.Header.Set("Content-Type", "application/json")
		resp, err := client.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		if resp.StatusCode/100 == 2 {
			return nil
		}
		var e struct{ Name string } // not the message: it may have the address in it
		json.NewDecoder(io.LimitReader(resp.Body, 4<<10)).Decode(&e)
		return fmt.Errorf("resend: %s %s", resp.Status, e.Name)
	}
}

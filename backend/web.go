package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math/big"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
)

// Lunokod in a browser on this very computer (docs/web-app.md): the page and its connection. The door is on 127.0.0.1 alone, never on the
// network's addresses, and lets in only a browser that the user has let in with `lunokod web`.
//
// Who may come to a door on localhost: any page open in the browser, and any program on this computer. So:
//   - Host must be 127.0.0.1 with our port: a site that has its own name lead here (DNS rebinding) is turned away.
//   - Origin must be ours, on the WebSocket: another site's page can open one, but can't say it's from here.
//   - A browser shows itself by a key it can't give out (WebCrypto, not extractable, kept for this origin alone) and signs our random number with
//     it. No cookie: those are shared by all the ports of a host, so any project's site on localhost would get it; and nothing that is sent can
//     be used again by a program that has taken the port while the server was off.
//   - What a browser may ask for is a list (webCalls): what the page needs. It can't tie devices, take others off or see the account.
const (
	webPort     = 47434 // always this one: a browser's key belongs to the address with its port
	webCtx      = "hegemon-web-v1"
	webGuests   = 16               // connections that haven't said who they are
	webPatience = 10 * time.Second // for them to say it
	webTicket   = 10 * time.Minute // how long a link of `lunokod web` works
	webForget   = 90 * 24 * time.Hour
	webMost     = 20 // browsers on the list, the longest unseen go
	webLook     = 3 * time.Second
)

// ---- who is let in ----

type webBrowser struct {
	ID    string    `json:"id"`
	Name  string    `json:"name"`
	Key   []byte    `json:"key"` // P-256, uncompressed
	Added time.Time `json:"added"`
	Seen  time.Time `json:"seen"`
}

// webFile is web.json. A ticket is there by its hash, so that who reads the file has none.
type webFile struct {
	Tickets  []webPass    `json:"tickets,omitempty"`
	Browsers []webBrowser `json:"browsers,omitempty"`
}

type webPass struct {
	Hash  []byte    `json:"hash"`
	Until time.Time `json:"until"`
}

func webPath() string { return filepath.Join(stateDir, "web.json") }

func readWeb() (f webFile, err error) {
	data, err := os.ReadFile(webPath())
	if errors.Is(err, os.ErrNotExist) {
		return f, nil
	}
	if err == nil {
		err = json.Unmarshal(data, &f)
	}
	return f, err
}

// changeWeb goes one after another, in the server and in the command alike.
func changeWeb(change func(*webFile) bool) error {
	defer lockIdentity()()
	f, err := readWeb()
	if err != nil {
		return err
	}
	now := time.Now()
	f.Tickets = slices.DeleteFunc(f.Tickets, func(t webPass) bool { left := t.Until.Sub(now); return left <= 0 || left > webTicket+clockSlack })
	f.Browsers = slices.DeleteFunc(f.Browsers, func(b webBrowser) bool { return now.Sub(b.Seen) > webForget })
	if !change(&f) {
		return nil
	}
	return writeAside(webPath(), mustJSON(f))
}

// newWebTicket: the word goes into the link, once.
func newWebTicket() (string, error) {
	word := randomHex(24)
	sum := sha256.Sum256([]byte(word))
	return word, changeWeb(func(f *webFile) bool {
		f.Tickets = append(f.Tickets, webPass{sum[:], time.Now().Add(webTicket)})
		f.Tickets = f.Tickets[max(0, len(f.Tickets)-5):]
		return true
	})
}

// enterWeb puts a browser on the list for a ticket, which is used up by that.
func enterWeb(word, name string, key []byte) (b webBrowser, err error) {
	sum := sha256.Sum256([]byte(word))
	ok := false
	err = changeWeb(func(f *webFile) bool {
		i := slices.IndexFunc(f.Tickets, func(t webPass) bool { return slices.Equal(t.Hash, sum[:]) })
		if i < 0 {
			return false
		}
		ok = true
		f.Tickets = slices.Delete(f.Tickets, i, i+1)
		now := time.Now()
		b = webBrowser{ID: "web-" + randomHex(8), Name: name, Key: key, Added: now, Seen: now}
		if at := slices.IndexFunc(f.Browsers, func(x webBrowser) bool { return slices.Equal(x.Key, key) }); at >= 0 { // the same one with a new link
			b.ID, b.Added = f.Browsers[at].ID, f.Browsers[at].Added
			f.Browsers = slices.Delete(f.Browsers, at, at+1)
		}
		f.Browsers = append([]webBrowser{b}, f.Browsers...)
		if len(f.Browsers) > webMost {
			slices.SortStableFunc(f.Browsers, func(a, b webBrowser) int { return b.Seen.Compare(a.Seen) })
			f.Browsers = f.Browsers[:webMost]
		}
		return true
	})
	if err == nil && !ok {
		err = errWebTicket
	}
	return b, err
}

var errWebTicket = errors.New("this link has been used or is too old")

func findBrowser(key []byte) *webBrowser {
	f, _ := readWeb()
	for _, b := range f.Browsers {
		if slices.Equal(b.Key, key) && time.Since(b.Seen) <= webForget {
			return &b
		}
	}
	return nil
}

// removeBrowser takes one off the list by its ID, or by a name that only one has. Its connection ends at once.
func removeBrowser(id string) (*webBrowser, error) {
	var gone *webBrowser
	err := changeWeb(func(f *webFile) bool {
		var at []int
		for i, b := range f.Browsers {
			if b.ID == id || b.Name == id {
				at = append(at, i)
			}
		}
		if len(at) != 1 {
			return false
		}
		b := f.Browsers[at[0]]
		gone = &b
		f.Browsers = slices.Delete(f.Browsers, at[0], at[0]+1)
		return true
	})
	if err == nil && gone == nil {
		err = fmt.Errorf("no browser %q", id)
	}
	if gone != nil {
		endSessions(gone.ID)
	}
	return gone, err
}

func renameBrowser(id, name string) (found bool, err error) {
	err = changeWeb(func(f *webFile) bool {
		for i := range f.Browsers {
			if f.Browsers[i].ID == id {
				f.Browsers[i].Name, found = name, true
			}
		}
		return found
	})
	return found, err
}

// webRows are the browsers in the apps' list of devices.
func webRows() (rows []deviceRow) {
	f, _ := readWeb()
	webOn.Lock()
	defer webOn.Unlock()
	for _, b := range f.Browsers {
		on := false
		for s := range webOn.all {
			on = on || s.browser.ID == b.ID
		}
		rows = append(rows, deviceRow{ID: b.ID, Name: b.Name, Kind: "browser", Added: b.Added, LastSeen: b.Seen, Online: on, Member: memberOf(b.ID)})
	}
	return rows
}

// ---- the door ----

type webDoor struct {
	port   int
	origin string
	files  map[string]webAsset
	page   string // changes with any of the files: a page that's open sees that it's an old one
	srv    *http.Server
	guests chan struct{}
	wait   time.Duration // webPatience; tests shorten it
}

func newWebDoor(port int) *webDoor {
	d := &webDoor{port: port, origin: fmt.Sprintf("http://127.0.0.1:%d", port), guests: make(chan struct{}, webGuests), wait: webPatience}
	d.files, d.page = webAssets()
	d.srv = &http.Server{Handler: d, ReadHeaderTimeout: webPatience, IdleTimeout: time.Minute, MaxHeaderBytes: 16 << 10, ErrorLog: log.New(io.Discard, "", 0)}
	return d
}

// webAt is where the door is now; 0: it isn't open.
var webAt struct {
	sync.Mutex
	port int
	why  string
}

func webPortPath() string { return filepath.Join(stateDir, "web-port") }

// watchWeb opens the door. The real server's port is never exchanged for another: a program that had taken it would else be asked for the
// chats by a browser that knows the address. A scratch server has any free one, and keeps it.
func watchWeb() {
	port := webPort
	if os.Getenv("LUNOKOD_STATE") != "" {
		port = 0
		if data, err := os.ReadFile(webPortPath()); err == nil {
			fmt.Sscan(string(data), &port)
		}
	}
	said := ""
	for {
		l, err := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", port))
		webAt.Lock()
		if webAt.port, webAt.why = 0, ""; err != nil {
			webAt.why = err.Error()
		} else {
			port = l.Addr().(*net.TCPAddr).Port
			webAt.port = port
		}
		webAt.Unlock()
		if err != nil {
			if err.Error() != said {
				said = err.Error()
				log.Printf("web: %v", err)
			}
			time.Sleep(webLook)
			continue
		}
		if port != webPort {
			writeAside(webPortPath(), []byte(fmt.Sprint(port)))
		}
		log.Printf("web: listening on 127.0.0.1, port %d", port)
		err = newWebDoor(port).srv.Serve(l)
		log.Printf("web: %v", err)
		time.Sleep(webLook)
	}
}

func (d *webDoor) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; font-src 'self'; img-src 'self' data: blob:; connect-src 'self' ws://"+
		strings.TrimPrefix(d.origin, "http://")+"; base-uri 'none'; form-action 'none'; frame-ancestors 'none'; require-trusted-types-for 'script'; trusted-types 'none'")
	h.Set("X-Frame-Options", "DENY")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Cross-Origin-Opener-Policy", "same-origin")
	h.Set("Cross-Origin-Resource-Policy", "same-origin")
	h.Set("Cache-Control", "no-cache")
	blob, isFile := strings.CutPrefix(r.URL.Path, "/v1/blobs/")
	if r.Method != http.MethodGet && r.Method != http.MethodHead && !isFile {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	// "localhost" may lead to ::1, where somebody else's program may listen, so the address is always the number. The part after # goes along.
	if r.Host == fmt.Sprintf("localhost:%d", d.port) && r.URL.Path == "/" {
		http.Redirect(w, r, d.origin+"/", http.StatusTemporaryRedirect)
		return
	}
	if "http://"+r.Host != d.origin {
		w.WriteHeader(http.StatusMisdirectedRequest)
		return
	}
	if r.URL.Path == "/door" {
		d.session(w, r)
		return
	}
	if isFile {
		d.passed(w, r, blob)
		return
	}
	f, ok := d.files[r.URL.Path]
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	h.Set("Content-Type", f.kind)
	h.Set("ETag", f.tag)
	if r.Header.Get("If-None-Match") == f.tag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.Write(f.body)
}

// passed is a file on its way to or from the page: as with a device that's connected directly (direct.go), sealed, by a word that only the page
// has got, over its connection. The word is in a header another site's page can't send without asking first, which nobody answers here; and where
// a browser says whose page it is, it has to be ours.
func (d *webDoor) passed(w http.ResponseWriter, r *http.Request, blob string) {
	from := r.Header.Get("Origin")
	if from != d.origin && (from != "" || r.Method != http.MethodGet) || !blobRE.MatchString(blob) {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Cache-Control", "no-store")
	servePassed(w, r, blob)
}

// ---- a browser's connection ----

type webSession struct {
	browser webBrowser
	conn    *websocket.Conn
	here    string // the door's address, for files
	ctx     context.Context
	mu      sync.Mutex // one message at a time
	pc      *phoneChannel
}

var webOn = struct {
	sync.Mutex
	all map[*webSession]struct{}
}{all: map[*webSession]struct{}{}}

func endSessions(id string) {
	webOn.Lock()
	defer webOn.Unlock()
	for s := range webOn.all {
		if s.browser.ID == id {
			s.conn.CloseNow()
		}
	}
}

// webSays is what a browser says of itself. Ticket: it isn't on the list yet.
type webSays struct {
	T      string `json:"t"`
	Key    []byte `json:"key"`
	Sign   []byte `json:"sign"`
	Ticket string `json:"ticket"`
}

// webSigned: WebCrypto's signature, r and s of 32 bytes, of our number and our address. The address is in it so that a page elsewhere can't
// have a browser sign for it.
func webSigned(key, sign, nonce []byte, origin string) bool {
	if len(sign) != 64 {
		return false
	}
	pub, err := ecdsa.ParseUncompressedPublicKey(elliptic.P256(), key)
	if err != nil {
		return false
	}
	sum := sha256.Sum256(webWords(nonce, origin))
	return ecdsa.Verify(pub, sum[:], new(big.Int).SetBytes(sign[:32]), new(big.Int).SetBytes(sign[32:]))
}

func webWords(nonce []byte, origin string) []byte {
	return []byte(webCtx + "\n" + hex.EncodeToString(nonce) + "\n" + origin)
}

func (d *webDoor) session(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Origin") != d.origin { // none at all is no browser
		w.WriteHeader(http.StatusForbidden)
		return
	}
	select {
	case d.guests <- struct{}{}:
	default:
		w.WriteHeader(http.StatusTooManyRequests)
		return
	}
	leave := sync.OnceFunc(func() { <-d.guests })
	defer leave()
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer conn.CloseNow()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s := &webSession{conn: conn, here: d.origin, ctx: ctx}
	conn.SetReadLimit(8 << 10)
	nonce := make([]byte, 32)
	rand.Read(nonce)
	if s.send(mustJSON(map[string]any{"t": "who", "nonce": hex.EncodeToString(nonce)})) != nil {
		return
	}
	first, done := context.WithTimeout(ctx, d.wait)
	_, msg, err := conn.Read(first)
	done()
	var says webSays
	if err != nil || json.Unmarshal(msg, &says) != nil {
		return
	}
	refuse := func(why string) {
		s.send(mustJSON(map[string]string{"t": "no", "why": why}))
		conn.Close(websocket.StatusPolicyViolation, why)
	}
	if !webSigned(says.Key, says.Sign, nonce, d.origin) {
		refuse("unknown")
		return
	}
	if says.Ticket != "" {
		if s.browser, err = enterWeb(says.Ticket, browserName(r.UserAgent()), says.Key); err != nil {
			refuse("ticket")
			return
		}
		log.Printf("web: %s is let in (%s)", s.browser.Name, s.browser.ID)
	} else if b := findBrowser(says.Key); b == nil {
		refuse("unknown")
		return
	} else if s.browser = *b; time.Since(b.Seen) > time.Hour {
		changeWeb(func(f *webFile) bool {
			for i := range f.Browsers {
				if f.Browsers[i].ID == b.ID {
					f.Browsers[i].Seen = time.Now()
				}
			}
			return true
		})
	}
	leave()
	s.pc = &phoneChannel{subs: map[string]*subscriber{}, phoneKey: []byte(s.browser.ID)}
	defer s.pc.stopSubs()
	webOn.Lock()
	webOn.all[s] = struct{}{}
	webOn.Unlock()
	defer func() {
		webOn.Lock()
		delete(webOn.all, s)
		webOn.Unlock()
	}()
	// The same words as the relay's welcome, so that the page may once come through it too.
	if s.send(mustJSON(map[string]any{"t": "welcome", "name": conf().MacName, "api": apiVersion, "run": serverRun, "system": computerKind, "version": version, "page": d.page})) != nil {
		return
	}
	conn.SetReadLimit(4 << 20)
	go keepAlive(ctx, conn)
	go s.watch()
	for {
		_, msg, err := conn.Read(ctx)
		if err != nil {
			return
		}
		go s.serve(msg)
	}
}

// watch ends the connection once the browser is off the list: `lunokod devices revoke` is another program.
func (s *webSession) watch() {
	for {
		select {
		case <-s.ctx.Done():
			return
		case <-time.After(webLook):
		}
		if findBrowser(s.browser.Key) == nil {
			s.conn.CloseNow()
			return
		}
		if !mayAll(s.browser.ID) {
			s.pc.stopSubs()
		}
	}
}

func (s *webSession) send(msg []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	ctx, done := context.WithTimeout(s.ctx, 30*time.Second)
	defer done()
	return s.conn.Write(ctx, websocket.MessageText, msg)
}

func (s *webSession) serve(msg []byte) {
	var req rpcRequest
	if json.Unmarshal(msg, &req) != nil {
		return
	}
	if findBrowser(s.browser.Key) == nil {
		s.conn.CloseNow()
		return
	}
	reply := func(status int, body any) {
		s.send(mustJSON(rpcResponse{ID: req.ID, Status: status, Body: mustJSON(body)}))
	}
	if req.Path != "/api/unpair" && !mayAll(s.browser.ID) {
		reply(403, withCode(403, errBody(errLimited)))
		return
	}
	if !webMay(req.Method, req.Path) && !webMayOf(req.Method, req.Path, webHere) || !webBodyFits(req) {
		reply(403, errBody("not from a browser"))
		return
	}
	switch req.Method + " " + req.Path {
	case "GET /api/devices":
		reply(200, webDevices(nil, s.browser.ID))
		return
	case "POST /api/unpair": // this browser alone, whatever else is on the list
		reply(200, map[string]bool{"ok": true})
		if _, err := removeBrowser(s.browser.ID); err == nil {
			log.Printf("web: %s (%s) left by itself", s.browser.Name, s.browser.ID)
		}
		return
	}
	req.from, req.packs, req.here, req.web = s.pc.phoneKey, true, s.here, true
	serving.RLock() // as macMux.serveRequest
	defer serving.RUnlock()
	noteUser(req)
	if s.pc.serveSub(req, true, reply, func(_ string, msg []byte) error { return s.send(msg) }) {
		return
	}
	reply(answerLogged(req))
}

// webDevices, for the browser with this key (tied through the relay) or this ID: only what they're called and when they were here. The account's email and anything to change about another device stay with the apps.
func webDevices(key []byte, me string) any {
	_, body := listDevices(key)
	rows := body.(map[string]any)["devices"].([]deviceRow)
	for i := range rows {
		rows[i].Me = rows[i].Me || rows[i].ID == me
	}
	return map[string]any{"computer": conf().MacName, "devices": rows}
}

// webCalls is all that the page asks for, on this computer and from another device (relay.go) alike; ":id" is one part of the path. Nothing that ties
// a device or removes another. Of files only what's inside a project's own folder, what a task changed there, or what a message, an answer or a report
// in sight has or links to (sendFile, sendTaskFile); never one that may hold keys (webMay, passFile).
var webCalls = map[string]bool{
	"SUB chats": true, "SUB chats :id": true, "UNSUB chats": true, "UNSUB chats :id": true, "SUB notes": true, "UNSUB notes": true,
	"GET version": true, "GET projects": true, "GET tasks": true, "GET inbox": true, "GET chats :id earlier": true, "GET chats :id session": true, "GET chats :id search": true, "GET chats :id around": true, "GET topics": true, "GET chats :id comments": true,
	"POST chats": true, "POST topics": true, "POST chats :id messages": true, "POST chats :id question": true, "POST chats :id answer": true, "POST chats :id interrupt": true, "POST chats :id takeback": true,
	"POST chats :id read": true, "POST chats :id goon": true, "POST chats :id dontgoon": true, "POST inbox read": true,
	"POST chats :id answertodo": true, "POST chats :id saytodo": true, "POST chats :id starttodo": true, "POST chats :id canceltodo": true,
	"POST chats :id restoretodo": true, "POST chats :id auto": true, "GET chats :id undo": true, "POST chats :id undotodo": true, "PATCH chats :id todos": true,
	"GET projects :id files": true, "GET projects :id changes": true, "GET projects :id file": true, "GET projects :id find": true,
	"GET chats :id taskchanges": true, "GET chats :id taskfile": true,
	"GET tasks history": true, "GET tasks days": true, "GET tasks stats": true, "GET tasks feed": true, // what's finished, and what happened
	"GET chats :id request": true, "POST chats :id requesttodo": true, "GET projects :id repos": true, // the review of a task's branch
	"GET chats :id parallel": true, "DELETE chats :id todos": true,
	"GET commands": true, // their names and what they do, for the list after "/"
	"GET models":   true, "POST agents": true, "GET tasks usage": true, "PATCH settings": true, "PATCH chats :id": true,
	"GET devices": true, "POST unpair": true, // serve answers these two itself
	"POST uploads": true, "GET chats :id image": true, "GET chats :id picture": true, "GET chats :id file": true, "GET tasks :id picture": true, "GET tasks :id file": true,
	"GET inbox picture": true, "GET inbox entry": true, "POST chats :id comment": true, // the page of a question
	"POST chats :id pin": true, "POST chats :id archive": true, "POST projects :id pin": true, "POST projects :id archive": true, // the main screen: nothing is deleted or renamed by them
	"POST chats :id ordertodos": true, "PATCH schedules :id": true, "DELETE schedules :id": true, "POST schedules :id run": true, // the queue's order, what goes by the clock
	"POST chats :id rename": true, "POST chats :id reset": true, "POST projects :id rename": true, "GET projects :id folder": true, // a chat's panel, "About the project". Deleting one stays with the apps
	"GET hearing": true, "POST hearing": true, "POST hearing :id": true, "DELETE hearing :id": true, // dictation; :id is the dictation, its own device's
}

// webHere is what only the page on this computer may ask for besides: removing a speech model, which is every device's.
var webHere = map[string]bool{
	"DELETE hearing": true,
}

// webFields: a call that takes many things takes only these from the page, so that a new one there isn't the page's by itself. Every PATCH is here.
var webFields = map[string][]string{
	"PATCH settings":  {"model", "effort", "push_done", "stay_awake", "pace"},
	"PATCH chats :id": {"model", "effort", "go_on", "title"}, // the title is a topic's name; a project's is its folder's (rename)
	// Of a task who does it, whether it starts by itself and how it's to be done: not its text (docs/web-app.md)
	"PATCH chats :id todos": {"id", "auto", "model", "effort", "follows", "readonly", "alone"},
	"PATCH schedules :id":   {"title", "text", "paused", "at", "days", "dates", "once"},
	// A branch sent for review is the very one that was shown ("heads"); "text" is what's said to the task's agent
	"POST chats :id requesttodo": {"id", "heads", "over", "pass", "fix", "text", "client_id"},
	"POST chats :id ordertodos":  {"ids"},
	"POST chats :id rename":      {"name"},
	"POST projects :id rename":   {"name"},
}

func webBodyFits(req rpcRequest) bool {
	call, ok := webCall(req.Method, req.Path)
	if !ok {
		return false
	}
	may, listed := webFields[call]
	if !listed {
		return req.Method != "PATCH"
	}
	var body map[string]json.RawMessage
	if json.Unmarshal(req.Body, &body) != nil {
		return false
	}
	for k := range body {
		if !slices.Contains(may, k) {
			return false
		}
	}
	return true
}

func webMay(method, path string) bool { return webMayOf(method, path, webCalls) }

func webMayOf(method, path string, calls map[string]bool) bool {
	call, ok := webCall(method, path)
	if !ok || !calls[call] {
		return false
	}
	// A file with keys is shown when it's asked for apart, with "open": not in a browser. In the history it's "those not finished too".
	u, _ := url.Parse(path)
	return !u.Query().Has("open") || call == "GET tasks history"
}

// webCall is a request as webCalls and webFields name it: as it is understood when it's answered (callAPI), not as it's written.
func webCall(method, path string) (string, bool) {
	u, err := url.Parse(path)
	if err != nil || u.Host != "" || u.Scheme != "" {
		return "", false
	}
	at := u.Path
	if method != "SUB" && method != "UNSUB" {
		var ok bool
		if at, ok = strings.CutPrefix(at, "/api"); !ok {
			return "", false
		}
	}
	if !strings.HasPrefix(at, "/") || strings.HasSuffix(at, "/") {
		return "", false
	}
	parts := strings.Split(at[1:], "/") // as callAPI cuts it
	if len(parts) > 1 && slices.Contains([]string{"chats", "projects", "hearing", "schedules"}, parts[0]) || len(parts) == 3 && parts[0] == "tasks" {
		if parts[1] == "" {
			return "", false
		}
		parts[1] = ":id"
	}
	return method + " " + strings.Join(parts, " "), true
}

// browserName: "Safari", "Chrome"… for the list, where the user tells them apart.
func browserName(agent string) string {
	for _, b := range [][2]string{{"Edg/", "Edge"}, {"OPR/", "Opera"}, {"YaBrowser/", "Yandex Browser"}, {"Vivaldi/", "Vivaldi"}, {"Firefox/", "Firefox"}, {"Chrome/", "Chrome"}, {"Safari/", "Safari"}} {
		if strings.Contains(agent, b[0]) {
			return b[1]
		}
	}
	return "Browser"
}

// ---- lunokod web ----

// cmdWeb lets the user's browser in: a link with a ticket, opened at once where there's a screen.
func cmdWeb(args []string) error {
	show := len(args) == 1 && args[0] == "--link"
	if len(args) > 0 && !show {
		return errors.New("lunokod web [--link]")
	}
	if err := webAllowed(stateDir); err != nil {
		return err
	}
	// The server itself says where its door is: another program may have the port.
	a, err := askLocal(localRequest{Cmd: "web"})
	if err != nil {
		return err
	}
	if a.Error != "" {
		return errors.New(a.Error)
	}
	word, err := newWebTicket()
	if err != nil {
		return err
	}
	link := a.Out + "/#" + word
	if !show && openLink(link) {
		fmt.Println("Lunokod opens in the browser. If it doesn't, or for another browser on this " + computer + ": ~/.local/bin/lunokod web --link")
		return nil
	}
	fmt.Println("\n  Open this in a browser on this " + computer + ":\n\n  " + link + "\n\n  It works once, for 10 minutes. Afterwards the address is " + a.Out)
	return nil
}

// webLocal answers `lunokod web`.
func webLocal() (a localReply) {
	webAt.Lock()
	defer webAt.Unlock()
	switch {
	case webAt.port != 0:
		a.Out = fmt.Sprintf("http://127.0.0.1:%d", webAt.port)
	case webAt.why != "":
		a.Error = "the page can't be shown, its address is taken by another program: " + webAt.why
	default:
		a.Error = "the server is still starting, try again in a moment"
	}
	return a
}

// webAllowed: a link into the real server is for the user to get, not for an agent.
func webAllowed(state string) error {
	if pairAllowed(state) != nil {
		return errors.New("not from an agent's session: whoever has the link gets into this " + computer + ". The user can run `~/.local/bin/lunokod web` in a terminal of their own")
	}
	return nil
}

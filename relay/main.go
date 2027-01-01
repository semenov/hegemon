// lunokod-relay connects the Lunokod apps to computers running `lunokod serve`, so neither side needs
// an open port. Everything after the handshake's public keys is end-to-end encrypted between the
// phone and the Mac; the relay moves frames and holds encrypted files it can't read.
//
//	GET  /v1/mac?id=<mac id>    the Mac: signs a challenge with the key whose hash is its ID, then
//	                            carries every phone's frames as channel (uint32) ‖ kind ‖ payload,
//	                            kind 1 open, 2 data, 3 close
//	GET  /v1/phone?id=<mac id>  a phone: plain frames, forwarded on its own channel, from its first message on (door.go)
//	PUT  /v1/blobs/<id>         an encrypted file from the phone, with a token the Mac signed
//	GET  /v1/blobs/<id>         the Mac fetches it (blobs.go); DELETE when done, else gone in an hour
//	GET  /v1/model/<v>/<file>   the speech model for the phone, with a token its Mac signed (models.go)
//	POST /v1/push               a notification for a phone, encrypted, passed on to Apple or Google (push.go)
//	POST /v1/computer/<op>      a computer's own requests: signing in by email, its devices, a code (accounts.go)
//	GET  /v1/code/<room>        which computer shows a code that begins so
//	POST /v1/signin/<op>        the page behind the letter's link
//	POST /v1/report             "Report a problem" in an app: a letter to us (reports.go)
//	GET  /v1/about              what this relay can (about.go)
//	GET  /healthz, /, /pair, /signin
//
// One goroutine per connection: Lunokod has a Mac and a phone or two per person, and plain
// net/http lets uploads stream to disk.
package main

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/coder/websocket"
)

const (
	frameOpen  = 1
	frameData  = 2
	frameClose = 3

	maxFrame        = 4 << 20
	maxPhonesPerMac = 32
	pingEvery       = 25 * time.Second
	pingTimeout     = 15 * time.Second
	writeTimeout    = 30 * time.Second
	authTimeout     = 15 * time.Second

	// Close codes the app understands.
	codeOffline = 4404
	codeTooMany = 4429
)

// New connections from one network: a house of phones coming back after the relay's restart is far below.
var doorRate = rate{300, 500 * time.Millisecond}

// The Mac signs this followed by the relay's challenge.
const authContext = "tower-relay-v1"

var macIDRe = regexp.MustCompile(`^[0-9a-f]{32}$`)

// macID is the ID a key gives: the first 16 bytes of its SHA-256, in hex.
func macID(key ed25519.PublicKey) string {
	sum := sha256.Sum256(key)
	return hex.EncodeToString(sum[:16])
}

type mac struct {
	id   string
	net  string // the network it connected from
	conn *websocket.Conn
	ctx  context.Context

	mu     sync.Mutex
	phones map[uint32]*phone
	next   uint32

	crowded time.Time // when the log last said so (door.go)
}

type relay struct {
	mu     sync.Mutex
	macs   map[string]*mac
	guests map[string]*guest // the computers that were here lately (guests.go)
	open   map[string]int    // open connections by network
	memory *memory           // what they hold (memory.go)

	began, cleared time.Time

	macCount, phoneCount atomic.Int64
	blobs                *blobStore
	push                 pusher
	accounts             *accounts
	reports              *reports
	turns                turns  // of the model
	models               string // the folder with the speech model for phones
	web                  string // the address of the page that may be a device (web.go), or none
}

func write(ctx context.Context, c *websocket.Conn, data []byte) error {
	ctx, cancel := context.WithTimeout(ctx, writeTimeout)
	defer cancel()
	return c.Write(ctx, websocket.MessageBinary, data)
}

func frame(ch uint32, kind byte, payload []byte) []byte {
	f := make([]byte, 5+len(payload))
	binary.BigEndian.PutUint32(f, ch)
	f[4] = kind
	copy(f[5:], payload)
	return f
}

// keepalive pings until the connection ends; a peer that doesn't answer is closed. Proxies and
// NATs drop idle WebSockets otherwise.
func keepalive(ctx context.Context, c *websocket.Conn) {
	t := time.NewTicker(pingEvery)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			pctx, cancel := context.WithTimeout(ctx, pingTimeout)
			err := c.Ping(pctx)
			cancel()
			if err != nil {
				c.Close(websocket.StatusGoingAway, "ping timeout")
				return
			}
		}
	}
}

func (rl *relay) serveMac(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if !macIDRe.MatchString(id) {
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}
	net := clientAddress(r)
	if who := rl.accounts.limits.use(limit{"this network", "door " + net, doorRate}); who != "" {
		tooMany(w, who)
		return
	}
	c, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer c.CloseNow()
	c.SetReadLimit(authSays) // until it has signed
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	in := &reader{c: c, hold: holdOf(r)}
	in.hold.endsBy(func() { c.CloseNow() })

	// Sign in: an Ed25519 signature over the challenge, by the key whose hash is the ID.
	nonce := make([]byte, 32)
	rand.Read(nonce)
	hello, _ := json.Marshal(map[string]string{"challenge": base64.StdEncoding.EncodeToString(nonce)})
	if c.Write(ctx, websocket.MessageText, hello) != nil {
		return
	}
	actx, acancel := context.WithTimeout(ctx, authTimeout)
	data, err := in.next(actx, 0)
	acancel()
	if err != nil {
		return
	}
	var auth struct{ ID, Key, Sig string }
	json.Unmarshal(data, &auth)
	key, _ := base64.StdEncoding.DecodeString(auth.Key)
	sig, _ := base64.StdEncoding.DecodeString(auth.Sig)
	if auth.ID != id || len(key) != ed25519.PublicKeySize || macID(key) != id ||
		!ed25519.Verify(key, append([]byte(authContext), nonce...), sig) {
		c.Write(ctx, websocket.MessageText, []byte(`{"ok":false,"code":"forbidden","error":"bad signature"}`))
		c.Close(websocket.StatusPolicyViolation, "bad signature")
		return
	}
	if !rl.accounts.mayConnect(id) {
		c.Write(ctx, websocket.MessageText, []byte(`{"ok":false,"code":"sign_in","error":"sign in"}`))
		c.Close(websocket.StatusPolicyViolation, "sign in")
		return
	}
	c.SetReadLimit(maxFrame + 5)
	if c.Write(ctx, websocket.MessageText, []byte(`{"ok":true}`)) != nil {
		return
	}

	m := &mac{id: id, net: net, conn: c, ctx: ctx, phones: map[uint32]*phone{}}
	rl.mu.Lock()
	old := rl.macs[id]
	rl.macs[id] = m
	rl.here(id, net)
	rl.mu.Unlock()
	if old != nil { // the Mac reconnected; its phones reconnect too
		go old.conn.Close(websocket.StatusGoingAway, "replaced") // the old connection may be dead, and this waits for its answer
	}
	rl.macCount.Add(1)
	log.Printf("mac %s… connected", id[:8])
	rl.accounts.seen(id)
	defer rl.accounts.seen(id)
	defer func() {
		rl.mu.Lock()
		if rl.macs[id] == m {
			delete(rl.macs, id)
			rl.here(id, net)
		}
		rl.mu.Unlock()
		rl.macCount.Add(-1)
		m.mu.Lock()
		phones := m.phones
		m.phones = map[uint32]*phone{}
		m.mu.Unlock()
		for _, p := range phones {
			p.close(codeOffline, "mac went offline")
		}
		log.Printf("mac %s… disconnected", id[:8])
	}()
	go keepalive(ctx, c)

	for {
		data, err := in.next(ctx, 0)
		if err != nil {
			return
		}
		if len(data) < 5 {
			continue
		}
		ch, kind := binary.BigEndian.Uint32(data), data[4]
		m.mu.Lock()
		p := m.phones[ch]
		welcomed := p != nil && p.welcomed
		if kind == frameClose {
			delete(m.phones, ch)
		}
		m.mu.Unlock()
		if p == nil {
			continue
		}
		switch kind {
		case frameData:
			if welcomed || rl.heard(m, p, data[5:]) {
				p.send(data[5:])
			}
		case frameClose:
			if !welcomed && p.known { // taken off the computer's list
				rl.noteDevice(id, p.mark, false)
			}
			p.close(websocket.StatusNormalClosure, "closed by mac")
		}
	}
}

func (rl *relay) servePhone(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if !macIDRe.MatchString(id) {
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}
	net := clientAddress(r)
	if who := rl.accounts.limits.use(limit{"this network", "door " + net, doorRate}); who != "" {
		tooMany(w, who)
		return
	}
	c, err := websocket.Accept(w, r, rl.webMay())
	if err != nil {
		return
	}
	defer c.CloseNow()
	c.SetReadLimit(strangerSays) // until it's welcomed (door.go)
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	in := &reader{c: c, hold: holdOf(r)}
	in.hold.endsBy(func() { c.CloseNow() })
	came := time.Now()

	online := func() *mac {
		rl.mu.Lock()
		defer rl.mu.Unlock()
		return rl.macs[id]
	}
	if online() == nil {
		c.Close(codeOffline, "mac offline")
		return
	}
	data, err := firstWords(ctx, in)
	if err != nil {
		return
	}
	m := online() // it may have come back meanwhile, on another connection
	if m == nil {
		c.Close(codeOffline, "mac offline")
		return
	}
	p := newPhone(c, rl.memory, m.net)
	p.net, p.mark = neighbours(net), deviceMark(readOpening(data[5:]).Key)
	p.known = rl.isDevice(id, p.mark)
	if !m.letIn(p) {
		c.Close(codeTooMany, "too many connections")
		return
	}
	defer func() {
		m.mu.Lock()
		_, still := m.phones[p.ch]
		delete(m.phones, p.ch)
		welcomed := p.welcomed
		m.mu.Unlock()
		if welcomed {
			rl.phoneCount.Add(-1)
		}
		if still {
			write(m.ctx, m.conn, frame(p.ch, frameClose, nil))
		}
	}()
	go p.run(ctx)
	tooLate := time.AfterFunc(introduction-time.Since(came), func() { m.late(p) })
	defer tooLate.Stop()
	if write(m.ctx, m.conn, frame(p.ch, frameOpen, nil)) != nil {
		c.Close(codeOffline, "mac offline")
		return
	}
	go keepalive(ctx, c)

	for said := 1; ; said++ {
		here, welcomed := m.has(p)
		if !here { // said goodbye to: it's closed once it has read that, or in a few seconds
			in.next(ctx, 0)
			return
		}
		if !welcomed && said > strangerMsgs {
			c.Close(websocket.StatusPolicyViolation, "no introduction")
			return
		}
		binary.BigEndian.PutUint32(data, p.ch)
		data[4] = frameData
		if write(m.ctx, m.conn, data) != nil {
			c.Close(codeOffline, "mac went offline")
			return
		}
		if data, err = in.next(ctx, 5); err != nil {
			return
		}
	}
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	dir := os.Getenv("DATA_DIR")
	if dir == "" {
		dir = os.TempDir()
	}
	rl, err := newRelay(dir)
	if err != nil {
		log.Fatal(err)
	}
	if rl.push.apple, err = loadApple(); err != nil {
		log.Printf("push: off (%v)", err)
	} else if rl.push.apple == nil {
		log.Print("push: off (no APNS_KEY)")
	} else {
		log.Printf("push: on (key %s)", rl.push.apple.keyID)
	}
	if rl.push.google, err = loadGoogle(); err != nil {
		log.Printf("push to Android: off (%v)", err)
	} else if rl.push.google == nil {
		log.Print("push to Android: off (no GOOGLE_PUSH_KEY)")
	} else {
		log.Printf("push to Android: on (project %s)", rl.push.google.project)
	}
	if rl.accounts.send = loadMail(); rl.accounts.send == nil {
		log.Print("letters: off (no RESEND_KEY and MAIL_FROM)")
	}
	if u := os.Getenv("PUBLIC_URL"); u != "" {
		rl.accounts.base = strings.TrimSuffix(u, "/")
	}
	// Off until everybody's computer is signed in: with it a computer without an email isn't connected.
	rl.accounts.required = os.Getenv("SIGNIN_REQUIRED") == "1"
	rl.web = webOrigin(os.Getenv("WEB_ORIGIN"))
	go rl.blobs.sweep()
	go rl.report()
	go rl.accounts.keepSeen()
	if rl.reports.to = strings.TrimSpace(os.Getenv("REPORT_MAIL")); rl.reports.to == "" {
		log.Print("reports: no letters (no REPORT_MAIL), they wait here")
	}
	go rl.sendReports()
	mux := rl.routes()
	limitGo()

	srv := &http.Server{Addr: ":" + port, Handler: mux, ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout: 5 * time.Minute, ConnContext: smallBuffers}
	go func() {
		log.Printf("lunokod-relay on :%s, files in %s", port, rl.blobs.dir)
		l, err := listen(srv.Addr)
		if err != nil {
			log.Fatal(err)
		}
		if err := srv.Serve(l); err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	srv.Shutdown(ctx)
	rl.accounts.saveSeen()
}

func newRelay(dataDir string) (*relay, error) {
	blobs, err := openBlobs(dataDir)
	if err != nil {
		return nil, err
	}
	acc, err := openAccounts(dataDir)
	if err != nil {
		return nil, err
	}
	rep, err := openReports(dataDir)
	if err != nil {
		return nil, err
	}
	rl := &relay{macs: map[string]*mac{}, guests: map[string]*guest{}, open: map[string]int{}, memory: newMemory(), began: time.Now(),
		blobs: blobs, accounts: acc, reports: rep, models: filepath.Join(dataDir, "models")}
	blobs.standing, acc.knows = rl.standing, rl.knows
	return rl, nil
}

func (rl *relay) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/mac", rl.serveMac)
	mux.HandleFunc("GET /v1/phone", rl.servePhone)
	mux.HandleFunc("PUT /v1/blobs/{id}", rl.forWeb(rl.blobs.put))
	mux.HandleFunc("GET /v1/blobs/{id}", rl.forWeb(rl.blobs.get))
	mux.HandleFunc("DELETE /v1/blobs/{id}", rl.forWeb(rl.blobs.del))
	mux.HandleFunc("OPTIONS /v1/blobs/{id}", rl.forWeb(webAsks))
	mux.HandleFunc("GET /v1/model/{version}/{file...}", rl.serveModel)
	mux.HandleFunc("POST /v1/push", rl.servePush)
	mux.HandleFunc("POST /v1/computer/{op}", rl.accounts.computer)
	mux.HandleFunc("GET /v1/code/{room}", rl.forWeb(rl.accounts.whoseRoom))
	mux.HandleFunc("POST /v1/signin/{op}", rl.accounts.page) // look, confirm
	mux.HandleFunc("POST /v1/report", rl.serveReport)
	mux.HandleFunc("GET /v1/about", rl.serveAbout)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		answer(w, map[string]bool{"ok": true}) // how many are here is in the log (report)
	})
	mux.HandleFunc("GET /{$}", withAndroid(landingHTML))
	mux.HandleFunc("GET /pair", withAndroid(pairHTML))
	mux.HandleFunc("GET /signin", inTheirs(signInHTML))
	mux.HandleFunc("GET /privacy", privacyPage)
	mux.HandleFunc("GET /android", androidOnly(withAndroid(androidHTML)))
	mux.HandleFunc("GET /.well-known/assetlinks.json", androidOnly(serveAssetLinks))
	mux.HandleFunc("GET /install", serveInstall)
	mux.HandleFunc("GET /dl/{version}/{file}", serveRelease)
	return rl.countIn(mux)
}

func page(html string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		w.Write([]byte(html))
	}
}

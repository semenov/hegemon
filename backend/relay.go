package main

import (
	"bytes"
	"compress/flate"
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
)

// The Mac's side of the relay (relay/ in this repo; it began as hangar's): one WebSocket to the
// relay, a channel per phone, frames are channel (uint32) ‖ kind (1 byte) ‖ payload, and every
// payload after the handshake is sealed end to end (e2e.go).
//
// On top of hangar's request/answer ({id, method, path, body} → {id, status, body}), we push:
// a request with method "SUB" subscribes the channel to the chat list ("/chats") or to one chat
// ("/chats/<id>", body {"after": seq}); the Mac then sends {"t": "list"|"snap"|"evs", ...} messages
// without an id until "UNSUB" or the channel closes.

const (
	frameOpen  = 1
	frameData  = 2
	frameClose = 3
)

// What the Mac signs, with the relay's challenge, to sign in (relay/main.go: authContext).
const relayAuthContext = "tower-relay-v1"

type rpcRequest struct {
	ID     int             `json:"id"`
	Method string          `json:"method"`
	Path   string          `json:"path"`
	Body   json.RawMessage `json:"body,omitempty"`
	Key    string          `json:"key,omitempty"`

	from  []byte // the device's key
	packs bool   // it takes messages packed
	here  string // where it gets and brings files, if it's connected directly (direct.go); "": the relay's store
	web   bool   // from a browser, on this computer or through the relay: no file that may hold keys
}

type rpcResponse struct {
	ID     int             `json:"id"`
	Status int             `json:"status"`
	Body   json.RawMessage `json:"body"`
}

var relayStatus struct {
	sync.Mutex
	connected bool
	err       string
}

func runRelay(relay string) {
	id, err := loadIdentity()
	if err != nil {
		log.Printf("relay: %v", err)
		return
	}
	backoff := time.Second
	for {
		start := time.Now()
		err := relaySession(relay, id)
		relayStatus.Lock()
		relayStatus.connected, relayStatus.err = false, fmt.Sprint(err)
		relayStatus.Unlock()
		if time.Since(start) > time.Minute {
			backoff = time.Second
		}
		log.Printf("relay: %v; reconnecting in %s", err, backoff)
		waitForRelay(backoff)
		backoff = min(backoff*2, relayWaits)
	}
}

func relaySession(relay string, id *identity) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	dialCtx, dialCancel := context.WithTimeout(ctx, 20*time.Second)
	conn, _, err := websocket.Dial(dialCtx, strings.TrimSuffix(relay, "/")+"/v1/mac?id="+id.macID(), nil)
	dialCancel()
	if err != nil {
		return err
	}
	defer conn.CloseNow()
	conn.SetReadLimit(16 << 20)

	_, data, err := conn.Read(ctx)
	if err != nil {
		return err
	}
	var ch struct {
		Challenge string `json:"challenge"`
	}
	if err := json.Unmarshal(data, &ch); err != nil || ch.Challenge == "" {
		return fmt.Errorf("unexpected greeting %q", data)
	}
	nonce, err := base64.StdEncoding.DecodeString(ch.Challenge)
	if err != nil {
		return err
	}
	pub := id.SignKey.Public().(ed25519.PublicKey)
	auth, _ := json.Marshal(map[string]string{
		"id":  id.macID(),
		"key": base64.StdEncoding.EncodeToString(pub),
		"sig": base64.StdEncoding.EncodeToString(ed25519.Sign(id.SignKey, append([]byte(relayAuthContext), nonce...))),
	})
	if err := conn.Write(ctx, websocket.MessageText, auth); err != nil {
		return err
	}
	if _, data, err = conn.Read(ctx); err != nil {
		return err
	}
	if !bytes.Contains(data, []byte(`"ok":true`)) {
		return fmt.Errorf("relay refused: %s", data)
	}
	relayStatus.Lock()
	relayStatus.connected, relayStatus.err = true, ""
	relayStatus.Unlock()
	log.Printf("relay: connected to %s as %s", relay, id.macID())
	go askRelayAbout(ctx)

	go keepAlive(ctx, conn)

	m := &macMux{conn: conn, ctx: ctx, id: id, chans: map[uint32]*phoneChannel{}}
	addMux(m)
	defer m.closeAll()
	defer removeMux(m)
	for {
		_, frame, err := conn.Read(ctx)
		if err != nil {
			return err
		}
		countReceived(len(frame))
		if len(frame) < 5 {
			continue
		}
		m.handle(binary.BigEndian.Uint32(frame), frame[4], frame[5:])
	}
}

type macMux struct {
	conn  *websocket.Conn
	ctx   context.Context
	id    *identity
	wmu   sync.Mutex
	mu    sync.Mutex
	chans map[uint32]*phoneChannel

	bare bool   // no relay between: the connection is one device's, its messages go as they are (direct.go)
	here string // its address then, for files
}

type phoneChannel struct {
	turn     sync.Mutex // one message after another, though in parts; held while it's written, so never by the reading loop
	mu       sync.Mutex // serializes sealing (the nonce counter); held while a frame is written, so never by the reading loop
	sc       *secureChannel
	phoneKey []byte
	hello    *handshakeMsg // what it said of itself, until its first message opens; the reading loop's alone
	browser  bool          // not an app of ours: it may ask for what the page needs and no more (webMay, docs/web-app.md)
	code     *codeRun      // a device that typed digits is halfway (code.go)
	deflate  bool
	parts    bool   // long messages go in parts (parts.go)
	coming   []byte // the parts of one that are here; the reading loop's alone
	subMu    sync.Mutex
	subs     map[string]*subscriber // by path
	closed   bool
	tuns     *tunnels   // what of a site goes through here (tunnel.go)
	subbing  sync.Mutex // one SUB at a time: what the one before sent is on its way before this one's list or snapshot
}

func (pc *phoneChannel) stopSubs() {
	pc.subMu.Lock()
	defer pc.subMu.Unlock()
	pc.closed = true
	for k, s := range pc.subs {
		s.stop()
		delete(pc.subs, k)
	}
	if pc.tuns != nil {
		pc.tuns.close()
	}
	go pc.goneFrom()
}

func (m *macMux) closeAll() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for k, pc := range m.chans {
		pc.stopSubs()
		delete(m.chans, k)
	}
}

func (m *macMux) send(ch uint32, pc *phoneChannel, kind string, plain []byte) error {
	pc.turn.Lock()
	defer pc.turn.Unlock()
	if pc.sc == nil {
		return errors.New("no channel")
	}
	if pc.deflate {
		plain = packMessage(plain)
	}
	if len(plain)+sealAdds > frameLimit() { // before sealing, which counts the messages: the next one has to open
		log.Printf("relay: %s of %d bytes is too big, not sent", kind, len(plain))
		return errBigFrame
	}
	all := [][]byte{plain}
	if pc.parts {
		all = inParts(plain)
	}
	for _, p := range all {
		if err := m.sendFrame(ch, pc, kind, p); err != nil {
			return err
		}
	}
	return nil
}

func (m *macMux) sendFrame(ch uint32, pc *phoneChannel, kind string, plain []byte) error {
	pc.mu.Lock()
	defer pc.mu.Unlock()
	sealed := pc.sc.seal(plain)
	if !m.bare {
		countSent(kind, len(sealed))
	}
	return m.write(ch, frameData, sealed)
}

func (m *macMux) write(ch uint32, kind byte, payload []byte) error {
	if len(payload) > frameLimit() { // the relay would end the connection, with all the devices on it
		log.Printf("relay: a frame of %d bytes is too big, not sent", len(payload))
		return errBigFrame
	}
	frame := payload
	if m.bare {
		if kind == frameClose {
			return m.conn.Close(websocket.StatusNormalClosure, "closed by mac")
		}
	} else {
		frame = make([]byte, 5+len(payload))
		binary.BigEndian.PutUint32(frame, ch)
		frame[4] = kind
		copy(frame[5:], payload)
	}
	m.wmu.Lock()
	defer m.wmu.Unlock()
	ctx, cancel := context.WithTimeout(m.ctx, 30*time.Second)
	defer cancel()
	return m.conn.Write(ctx, websocket.MessageBinary, frame)
}

// closeChan ends a device's channel; why, if it's to be told: a code for the app and a sentence for the person.
func (m *macMux) closeChan(ch uint32, code, why string) {
	m.mu.Lock()
	pc := m.chans[ch]
	delete(m.chans, ch)
	m.mu.Unlock()
	if pc != nil {
		pc.stopSubs()
	}
	go func() { // as later: the reading loop closes channels too
		if why != "" {
			msg, _ := json.Marshal(map[string]string{"t": "error", "code": code, "error": why})
			if pc != nil {
				m.send(ch, pc, "other", msg) // sealed, if they got so far: anybody on the way can write the other, and since Dec 25 the app doesn't take its word
			}
			m.write(ch, frameData, msg)
		}
		m.write(ch, frameClose, nil)
	}()
}

// later writes without waiting for it: for the reading loop. On a slow network a write takes up to 30 s, and all the
// devices would wait with it (Dec 25).
func (m *macMux) later(ch uint32, kind byte, payload []byte) { go m.write(ch, kind, payload) }

func (m *macMux) handle(ch uint32, kind byte, payload []byte) {
	switch kind {
	case frameOpen:
		m.mu.Lock()
		m.chans[ch] = &phoneChannel{subs: map[string]*subscriber{}}
		m.mu.Unlock()
	case frameClose:
		m.mu.Lock()
		pc := m.chans[ch]
		delete(m.chans, ch)
		m.mu.Unlock()
		if pc != nil {
			pc.stopSubs()
		}
	case frameData:
		m.mu.Lock()
		pc := m.chans[ch]
		m.mu.Unlock()
		if pc == nil {
			return
		}
		if pc.sc == nil {
			m.handshake(ch, pc, payload)
			return
		}
		plain, err := pc.sc.open(payload) // the receiving side is this loop's alone, so without pc.mu
		var got bool
		if err == nil {
			plain, got, err = pc.whole(plain)
		}
		if err == nil && pc.deflate && plain != nil {
			plain, err = unpackMessage(plain)
		}
		if err != nil {
			m.closeChan(ch, whyHandshake, "bad frame")
			return
		}
		if h := pc.hello; h != nil { // only now is it known to be the device, and not somebody who repeats its hello
			pc.hello = nil
			touchDevice(h.Key, h.Client, h.App, h.API)
		}
		if got { // it sends the next ones only as it hears of these
			go m.sendFrame(ch, pc, "other", append([]byte{0}, `{"t":"got"}`...)) // between the parts of what's going there
		}
		if plain == nil {
			return
		}
		if !pc.browser && m.tunnelMessage(ch, pc, plain) {
			return
		}
		go m.serveRequest(ch, pc, plain)
	}
}

type handshakeMsg struct {
	T        string   `json:"t"`
	Compress []string `json:"compress,omitempty"`
	Key      []byte   `json:"key"`
	Eph      []byte   `json:"eph"`
	Name     string   `json:"name,omitempty"`
	Kind     string   `json:"kind,omitempty"`
	Proof    []byte   `json:"proof,omitempty"`
	Room     string   `json:"room,omitempty"`   // code.go
	Share    []byte   `json:"share,omitempty"`  // code.go
	App      string   `json:"app,omitempty"`    // its version, "0.1.0"
	API      int      `json:"api,omitempty"`    // what it can show (appRule)
	Parts    bool     `json:"parts,omitempty"`  // it takes long messages in parts, and sends them so (parts.go)
	To       []byte   `json:"to,omitempty"`     // directSign, when it comes directly
	Client   string   `json:"client,omitempty"` // which app: "ios", "mac", "android", "linux", "web"; none from before Dec 31
}

func (m *macMux) handshake(ch uint32, pc *phoneChannel, payload []byte) {
	var h handshakeMsg
	err := json.Unmarshal(payload, &h)
	if err == nil && (h.T == "code" || h.T == "proof") {
		m.codeStep(ch, pc, h)
		return
	}
	if err != nil || len(h.Key) != 32 || len(h.Eph) != 32 {
		m.closeChan(ch, whyHandshake, "bad handshake")
		return
	}
	known, kind := findDevice(h.Key), h.Kind
	if known != nil && h.T == "hello" {
		kind = known.Kind
	}
	if h.API < appRules[clientOf(h.Client, kind)].oldest {
		m.closeChan(ch, whyOldApp, errOldApp)
		return
	}
	switch h.T {
	case "hello":
		if known == nil {
			m.closeChan(ch, whyNotPaired, "not paired")
			return
		}
	case "pair":
		if !checkPairing(h.Key, h.Eph, h.Proof) {
			m.closeChan(ch, whyPairing, "pairing code expired or already used; run `~/.local/bin/lunokod pair` for a new one")
			return
		}
		name := strings.TrimSpace(h.Name)
		if name == "" {
			name = "iPhone"
		}
		d, err := addDevice(name, h.Kind, h.Key)
		if err != nil {
			m.closeChan(ch, whyFailed, err.Error())
			return
		}
		kind = d.Kind
		log.Printf("relay: paired %s (%s)", d.Name, d.ID)
	default:
		m.closeChan(ch, whyHandshake, "bad handshake")
		return
	}
	eph, err := newEphemeral()
	if err != nil {
		m.closeChan(ch, whyFailed, err.Error())
		return
	}
	sc, err := deriveChannel(m.id.dhPrivate(), eph, h.Key, h.Eph)
	if err != nil {
		m.closeChan(ch, whyHandshake, "bad keys")
		return
	}
	w := map[string]any{"t": "welcome", "eph": eph.PublicKey().Bytes(), "name": conf().MacName, "api": apiVersion, "run": serverRun}
	for _, c := range h.Compress {
		if c == "deflate" {
			pc.deflate = true
			w["compress"] = "deflate"
		}
	}
	if h.Parts && pc.deflate {
		pc.parts = true
		w["parts"] = true
	}
	welcome, _ := json.Marshal(w)
	pc.mu.Lock()
	pc.sc, pc.phoneKey, pc.hello, pc.browser = sc, h.Key, &h, kind == "browser"
	pc.mu.Unlock()
	m.later(ch, frameData, welcome) // nothing goes before it: the phone asks for something only once it has it
}

func (m *macMux) serveRequest(ch uint32, pc *phoneChannel, plain []byte) {
	var req rpcRequest
	if err := json.Unmarshal(plain, &req); err != nil {
		return
	}
	dev := findDevice(pc.phoneKey)
	if dev == nil {
		m.closeChan(ch, whyNotPaired, "not paired")
		return
	}
	reply := func(status int, body any) {
		b, _ := json.Marshal(body)
		resp, _ := json.Marshal(rpcResponse{ID: req.ID, Status: status, Body: b})
		err := m.send(ch, pc, callKind(req.Method, req.Path), resp)
		if errors.Is(err, errBigFrame) { // so that the app doesn't wait for it
			resp, _ = json.Marshal(rpcResponse{ID: req.ID, Status: 413, Body: mustJSON(withCode(413, errBody("This is too big to send")))})
			m.send(ch, pc, "other", resp)
		}
		if err != nil {
			log.Printf("reply %s %s: %v", req.Method, req.Path, err)
		}
	}
	if req.Path != "/api/unpair" && !mayAll(dev.ID) {
		reply(403, withCode(403, errBody(errLimited)))
		return
	}
	if pc.browser {
		if !webMay(req.Method, req.Path) || !webBodyFits(req) {
			reply(403, errBody("not from a browser"))
			return
		}
		if req.Path == "/api/devices" {
			reply(200, webDevices(pc.phoneKey, ""))
			return
		}
	}
	req.from, req.packs, req.here, req.web = pc.phoneKey, pc.deflate, m.here, pc.browser
	serving.RLock() // until it's answered; for good once the server is stopping (update.go)
	defer serving.RUnlock()
	noteUser(req)
	pc.heard()
	if os.Getenv("LUNOKOD_DEBUG") != "" {
		log.Printf("req %d %s %s", req.ID, req.Method, req.Path)
	}
	if pc.serveSub(req, pc.deflate, reply, func(kind string, msg []byte) error { return m.send(ch, pc, kind, msg) }) {
		return
	}
	if req.Path == "/api/push" {
		var args struct {
			Kind  string `json:"kind"` // "apple" or "google"; none from an app before Dec 24
			Token string `json:"token"`
			Env   string `json:"env"`
			Lang  string `json:"lang"` // the app's language there; none from an app before Dec 24
		}
		json.Unmarshal(req.Body, &args)
		if args.Kind == "google" {
			args.Env = "" // that's Apple's
		} else if args.Env != "sandbox" {
			args.Env = "production"
		}
		setPushToken(pc.phoneKey, args.Kind, args.Token, args.Env, args.Lang)
		reply(200, map[string]bool{"ok": true})
		return
	}
	if req.Path == "/api/screen" {
		pc.looksAt(req.Body)
		reply(200, map[string]bool{"ok": true})
		return
	}
	if req.Path == "/api/unpair" {
		if d := findDevice(pc.phoneKey); d != nil {
			takeOff(d.ID, false)
			log.Printf("relay: %s unpaired itself", d.Name)
		}
		reply(200, map[string]bool{"ok": true})
		m.closeChan(ch, "", "")
		return
	}
	reply(answerLogged(req))
}

func answerLogged(req rpcRequest) (int, any) {
	start := time.Now()
	status, body := answerOnce(req, callAPI)
	often := strings.HasPrefix(req.Path, "/api/dictation/") || strings.HasPrefix(req.Path, "/api/hearing") // pieces come several times a second
	if !often || status != 200 {
		log.Printf("api: %s %s → %d (%s)", req.Method, req.Path, status, time.Since(start).Round(time.Millisecond))
	}
	return status, body
}

// serveSub answers SUB and UNSUB, of a device or a browser (web.go); false: it's another request.
func (pc *phoneChannel) serveSub(req rpcRequest, packs bool, reply func(int, any), send func(kind string, msg []byte) error) bool {
	switch req.Method {
	case "SUB":
		var args struct {
			After   int64  `json:"after"`
			Lang    string `json:"lang"`    // of the notifications
			Changes bool   `json:"changes"` // the app takes what changed instead of the whole (changes.go)
		}
		json.Unmarshal(req.Body, &args)
		pc.subbing.Lock()
		defer pc.subbing.Unlock()
		pc.subMu.Lock()
		if old := pc.subs[req.Path]; old != nil {
			old.stop() // before the new one: it sends nothing later than what the new one begins with
			delete(pc.subs, req.Path)
		}
		pc.subMu.Unlock()
		var s *subscriber
		var err error
		if req.Path == "/chats" {
			s = subscribeList(args.Changes, func(msg []byte) error { return send("list", msg) })
		} else if req.Path == "/notes" {
			s = subscribeNotes(args.After, args.Lang, func(msg []byte) error { return send("notes", msg) })
		} else if id, ok := strings.CutPrefix(req.Path, "/chats/"); ok {
			s, err = subscribeChat(id, args.After, args.Changes, packs, func(msg []byte) error { return send(pushKind(msg), msg) })
		} else {
			err = fmt.Errorf("can't subscribe to %s", req.Path)
		}
		if err != nil {
			reply(404, withCode(404, errBody(err.Error())))
			return true
		}
		pc.subMu.Lock()
		pc.subs[req.Path] = s
		if pc.closed { // meanwhile: nobody would stop it, and it would send to nobody
			s.stop()
		}
		pc.subMu.Unlock()
		// The answer goes first, then the list or the snapshot.
		reply(200, map[string]bool{"ok": true})
		s.start()
	case "UNSUB":
		pc.subMu.Lock()
		if s := pc.subs[req.Path]; s != nil {
			s.stop()
			delete(pc.subs, req.Path)
		}
		pc.subMu.Unlock()
		reply(200, map[string]bool{"ok": true})
	default:
		return false
	}
	return true
}

// Messages on a channel that agreed to "deflate" start with a flag byte: 0 = as is, 1 = raw DEFLATE.
const compressAbove = 512

func packMessage(plain []byte) []byte {
	if len(plain) > compressAbove {
		var b bytes.Buffer
		b.WriteByte(1)
		fw, _ := flate.NewWriter(&b, flate.BestSpeed)
		fw.Write(plain)
		fw.Close()
		if b.Len() > len(plain)*9/10 { // what's packed already, in base64: Go's quick way leaves its spare quarter
			b.Truncate(1)
			fw, _ = flate.NewWriter(&b, flate.HuffmanOnly)
			fw.Write(plain)
			fw.Close()
		}
		if b.Len() < len(plain) {
			return b.Bytes()
		}
	}
	return append([]byte{0}, plain...)
}

func unpackMessage(msg []byte) ([]byte, error) {
	if len(msg) == 0 {
		return nil, errors.New("empty message")
	}
	switch msg[0] {
	case 0:
		return msg[1:], nil
	case 1:
		return io.ReadAll(io.LimitReader(flate.NewReader(bytes.NewReader(msg[1:])), 64<<20))
	}
	return nil, errors.New("unknown message encoding")
}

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
// On top of hangar's request/answer ({id, method, path, body} → {id, status, body}), Tower pushes:
// a request with method "SUB" subscribes the channel to the chat list ("/chats") or to one chat
// ("/chats/<id>", body {"after": seq}); the Mac then sends {"t": "list"|"snap"|"evs", ...} messages
// without an id until "UNSUB" or the channel closes.

const (
	frameOpen  = 1
	frameData  = 2
	frameClose = 3
)

// What this server can do, one number for the app to compare (ios: Versions.swift): 3, a repeated request is recognised (repeat.go);
// 4, folders are connected (places.go); 5, agents are installed and signed in to (agent_setup.go); 6, talks on tasks; 7, tasks are cancelled (cancel.go);
// 8, topics (topics.go); 9, the speech model (dictation_phone.go); 10, projects around repositories (around.go); 11, a project's files (project_files.go); 12, new projects named here (naming.go); 13, what a task changed (task_changes.go); 14, usage; 15, sites (site.go); 16, what a task changed is undone (undo.go).
// Raise it when the app is to say "Update the computer" to those with an older one.
const apiVersion = 16

// The same number of the app's, said in its hello (0: from before Dec 25): below appWanted it doesn't show all there is here and says
// "Update the app"; below oldestApp it can't work with this server and isn't let in.
const appWanted = 1

var oldestApp = 0 // a test raises it

const errOldApp = "This app is too old for the computer it connects to. Update the app"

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
		time.Sleep(backoff)
		backoff = min(backoff*2, 30*time.Second)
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

	go func() {
		t := time.NewTicker(25 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				pctx, pc := context.WithTimeout(ctx, 15*time.Second)
				err := conn.Ping(pctx)
				pc()
				if err != nil {
					conn.Close(websocket.StatusGoingAway, "ping timeout")
					return
				}
			}
		}
	}()

	m := &macMux{conn: conn, ctx: ctx, id: id, chans: map[uint32]*phoneChannel{}}
	liveMux.Store(m)
	defer m.closeAll()
	defer liveMux.CompareAndSwap(m, nil)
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
}

type phoneChannel struct {
	mu       sync.Mutex // serializes sealing (the nonce counter); held while a message is written, so never by the reading loop
	sc       *secureChannel
	phoneKey []byte
	code     *codeRun // a device that typed digits is halfway (code.go)
	deflate  bool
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
	pc.mu.Lock()
	defer pc.mu.Unlock()
	if pc.sc == nil {
		return errors.New("no channel")
	}
	if pc.deflate {
		plain = packMessage(plain)
	}
	if len(plain)+sealAdds > frameMost { // before sealing, which counts the messages: the next one has to open
		log.Printf("relay: %s of %d bytes is too big, not sent", kind, len(plain))
		return errBigFrame
	}
	sealed := pc.sc.seal(plain)
	countSent(kind, len(sealed))
	return m.write(ch, frameData, sealed)
}

func (m *macMux) write(ch uint32, kind byte, payload []byte) error {
	if len(payload) > frameMost { // the relay would end the connection, with all the devices on it
		log.Printf("relay: a frame of %d bytes is too big, not sent", len(payload))
		return errBigFrame
	}
	frame := make([]byte, 5+len(payload))
	binary.BigEndian.PutUint32(frame, ch)
	frame[4] = kind
	copy(frame[5:], payload)
	m.wmu.Lock()
	defer m.wmu.Unlock()
	ctx, cancel := context.WithTimeout(m.ctx, 30*time.Second)
	defer cancel()
	return m.conn.Write(ctx, websocket.MessageBinary, frame)
}

func (m *macMux) closeChan(ch uint32, why string) {
	m.mu.Lock()
	pc := m.chans[ch]
	delete(m.chans, ch)
	m.mu.Unlock()
	if pc != nil {
		pc.stopSubs()
	}
	go func() { // as later: the reading loop closes channels too
		if why != "" {
			msg, _ := json.Marshal(map[string]string{"t": "error", "error": why})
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
		if err == nil && pc.deflate {
			plain, err = unpackMessage(plain)
		}
		if err != nil {
			m.closeChan(ch, "bad frame")
			return
		}
		if m.tunnelMessage(ch, pc, plain) {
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
	Room     string   `json:"room,omitempty"`  // code.go
	Share    []byte   `json:"share,omitempty"` // code.go
	App      string   `json:"app,omitempty"`   // its version, "0.1.0"
	API      int      `json:"api,omitempty"`   // appWanted
}

func (m *macMux) handshake(ch uint32, pc *phoneChannel, payload []byte) {
	var h handshakeMsg
	err := json.Unmarshal(payload, &h)
	if err == nil && (h.T == "code" || h.T == "proof") {
		m.codeStep(ch, pc, h)
		return
	}
	if err != nil || len(h.Key) != 32 || len(h.Eph) != 32 {
		m.closeChan(ch, "bad handshake")
		return
	}
	if h.API < oldestApp {
		m.closeChan(ch, errOldApp)
		return
	}
	switch h.T {
	case "hello":
		if findDevice(h.Key) == nil {
			m.closeChan(ch, "not paired")
			return
		}
	case "pair":
		if !checkPairing(h.Key, h.Eph, h.Proof) {
			m.closeChan(ch, "pairing code expired or already used; run `hegemon pair` for a new one")
			return
		}
		name := strings.TrimSpace(h.Name)
		if name == "" {
			name = "iPhone"
		}
		d, err := addDevice(name, h.Kind, h.Key)
		if err != nil {
			m.closeChan(ch, err.Error())
			return
		}
		log.Printf("relay: paired %s (%s)", d.Name, d.ID)
	default:
		m.closeChan(ch, "bad handshake")
		return
	}
	eph, err := newEphemeral()
	if err != nil {
		m.closeChan(ch, err.Error())
		return
	}
	sc, err := deriveChannel(m.id.dhPrivate(), eph, h.Key, h.Eph)
	if err != nil {
		m.closeChan(ch, "bad keys")
		return
	}
	w := map[string]any{"t": "welcome", "eph": eph.PublicKey().Bytes(), "name": conf().MacName, "api": apiVersion, "run": serverRun}
	for _, c := range h.Compress {
		if c == "deflate" {
			pc.deflate = true
			w["compress"] = "deflate"
		}
	}
	welcome, _ := json.Marshal(w)
	pc.mu.Lock()
	pc.sc, pc.phoneKey = sc, h.Key
	pc.mu.Unlock()
	m.later(ch, frameData, welcome) // nothing goes before it: the phone asks for something only once it has it
	touchDevice(h.Key, h.App, h.API)
}

func (m *macMux) serveRequest(ch uint32, pc *phoneChannel, plain []byte) {
	var req rpcRequest
	if err := json.Unmarshal(plain, &req); err != nil {
		return
	}
	if findDevice(pc.phoneKey) == nil {
		m.closeChan(ch, "not paired")
		return
	}
	reply := func(status int, body any) {
		b, _ := json.Marshal(body)
		resp, _ := json.Marshal(rpcResponse{ID: req.ID, Status: status, Body: b})
		err := m.send(ch, pc, callKind(req.Method, req.Path), resp)
		if errors.Is(err, errBigFrame) { // so that the app doesn't wait for it
			resp, _ = json.Marshal(rpcResponse{ID: req.ID, Status: 413, Body: mustJSON(errBody("This is too big to send"))})
			m.send(ch, pc, "other", resp)
		}
		if err != nil {
			log.Printf("reply %s %s: %v", req.Method, req.Path, err)
		}
	}
	req.from, req.packs = pc.phoneKey, pc.deflate
	serving.RLock() // until it's answered; for good once the server is stopping (update.go)
	defer serving.RUnlock()
	noteUser(req)
	if os.Getenv("TOWER_DEBUG") != "" {
		log.Printf("req %d %s %s", req.ID, req.Method, req.Path)
	}
	switch req.Method {
	case "SUB":
		var args struct {
			After   int64 `json:"after"`
			Changes bool  `json:"changes"` // the app takes what changed instead of the whole (changes.go)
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
			s = subscribeList(args.Changes, func(msg []byte) error { return m.send(ch, pc, "list", msg) })
		} else if id, ok := strings.CutPrefix(req.Path, "/chats/"); ok {
			s, err = subscribeChat(id, args.After, args.Changes, pc.deflate, func(msg []byte) error { return m.send(ch, pc, pushKind(msg), msg) })
		} else {
			err = fmt.Errorf("can't subscribe to %s", req.Path)
		}
		if err != nil {
			reply(404, map[string]string{"error": err.Error()})
			return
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
		return
	case "UNSUB":
		pc.subMu.Lock()
		if s := pc.subs[req.Path]; s != nil {
			s.stop()
			delete(pc.subs, req.Path)
		}
		pc.subMu.Unlock()
		reply(200, map[string]bool{"ok": true})
		return
	}
	if req.Path == "/api/push" {
		var args struct {
			Kind  string `json:"kind"` // "apple"; none from an app before Dec 24
			Token string `json:"token"`
			Env   string `json:"env"`
			Lang  string `json:"lang"` // the app's language there; none from an app before Dec 24
		}
		json.Unmarshal(req.Body, &args)
		if args.Env != "sandbox" {
			args.Env = "production"
		}
		setPushToken(pc.phoneKey, args.Kind, args.Token, args.Env, args.Lang)
		reply(200, map[string]bool{"ok": true})
		return
	}
	if req.Path == "/api/unpair" {
		if d := findDevice(pc.phoneKey); d != nil {
			revokeDevice(d.ID)
			log.Printf("relay: %s unpaired itself", d.Name)
		}
		reply(200, map[string]bool{"ok": true})
		m.closeChan(ch, "")
		return
	}
	start := time.Now()
	status, body := answerOnce(req, callAPI)
	if !strings.HasPrefix(req.Path, "/api/dictation/") || status != 200 { // pieces come twice a second
		log.Printf("api: %s %s → %d (%s)", req.Method, req.Path, status, time.Since(start).Round(time.Millisecond))
	}
	reply(status, body)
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

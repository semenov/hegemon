package main

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
)

// The direct way: a device in the same network as this computer talks to it without the relay (docs/devices.md, Directly). It's the relay's
// device side made here: the same WebSocket, handshake, keys and messages, so all above it (macMux) is the same. The files, which go around the
// messages through the relay's store, are kept and given here then.
//
// It listens on the private addresses of real networks and on this computer's own, never on one that can be reached from the internet, and not
// at all on a server in a cloud. It isn't announced in the network. Who comes has to know the computer's ID before it hears a word, and be on the
// list of devices, or have a code, before it's let in.

const (
	directPort     = 47433 // when it's free; then another, kept in direct.json, so that a firewall can be opened for it
	directCtx      = "hegemon-direct-v1"
	directGuests   = 32               // connections that haven't said who they are, of all
	directFrom     = 8                // and of one address
	directPatience = 10 * time.Second // for the first message
	directProof    = 20 * time.Second // for the first sealed one: an app from before this rule may be silent for ten, going over from the relay
	directFirst    = 64 << 10         // and how long that one may be
	directEvery    = 3 * time.Second  // how soon another network is noticed
	directMost     = 4                // addresses told to devices
)

// directInfo is where this computer listens: in GET /api/version and in the link of the code.
type directInfo struct {
	Port int      `json:"port"`
	At   []string `json:"at"` // addresses, and the name by which the network finds it when they've changed
}

func directPath() string { return filepath.Join(stateDir, "direct.json") }

// directNow is what the server wrote last: the command that shows a code asks too.
func directNow() *directInfo {
	var d directInfo
	data, err := os.ReadFile(directPath())
	if err != nil || json.Unmarshal(data, &d) != nil || d.Port <= 0 {
		return nil
	}
	return &d
}

// inLink is how a code's link says it: the port, then the addresses. A few, or the QR code gets too fine.
func (d *directInfo) inLink() string {
	if d == nil || len(d.At) == 0 {
		return ""
	}
	at := d.At
	if len(at) > 3 {
		at = append(slices.Clone(at[:2]), at[len(at)-1])
	}
	return strconv.Itoa(d.Port) + "," + strings.Join(at, ",")
}

var carrierNet = netip.MustParsePrefix("100.64.0.0/10") // a provider's inner one, Tailscale's too

// lanAddrs are the addresses in the networks at hand. None on a computer that has an address of the internet's.
func lanAddrs() []netip.Addr {
	if inCloud() {
		return nil
	}
	ifs, err := net.Interfaces()
	if err != nil {
		return nil
	}
	var out []netip.Addr
	for _, i := range ifs {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagBroadcast == 0 || i.Flags&(net.FlagLoopback|net.FlagPointToPoint) != 0 {
			continue // a VPN is point to point
		}
		as, _ := i.Addrs()
		for _, a := range as {
			p, err := netip.ParsePrefix(a.String())
			if err != nil {
				continue
			}
			switch ip := p.Addr().Unmap(); {
			case !ip.Is4():
			case ip.IsPrivate():
				if !madeNet(i.Name) {
					out = append(out, ip)
				}
			case ip.IsGlobalUnicast() && !carrierNet.Contains(ip):
				return nil
			}
		}
	}
	return out
}

// nearby: who may come at all. A router or a cloud may pass on what comes from outside to a private address.
func nearby(remote string) (netip.Addr, bool) {
	ap, err := netip.ParseAddrPort(remote)
	if err != nil {
		return netip.Addr{}, false
	}
	ip := ap.Addr().Unmap()
	return ip, ip.IsPrivate() || ip.IsLoopback()
}

// ---- listening ----

// directDoor holds the listeners, one for each address, all on one port.
type directDoor struct {
	id   *identity
	port int
	open map[netip.Addr]net.Listener
	srv  *http.Server
	mu   sync.Mutex
	from map[netip.Addr]int // guests, by address
	all  int

	proof time.Duration // directProof; tests shorten it
}

func newDirectDoor(id *identity) *directDoor {
	d := &directDoor{id: id, open: map[netip.Addr]net.Listener{}, from: map[netip.Addr]int{}, proof: directProof}
	d.srv = &http.Server{Handler: d, ReadHeaderTimeout: directPatience, IdleTimeout: time.Minute, MaxHeaderBytes: 8 << 10, ErrorLog: log.New(io.Discard, "", 0)}
	return d
}

var loopback = netip.MustParseAddr("127.0.0.1")

func watchDirect() {
	id, err := loadIdentity()
	if err != nil {
		return
	}
	os.MkdirAll(passingDir(), 0o700)
	dropPassed(time.Now().Add(-uploadWithin))
	d := newDirectDoor(id)
	if was := directNow(); was != nil {
		d.port = was.Port
	} else if os.Getenv("TOWER_STATE") == "" {
		d.port = directPort
	}
	for {
		d.follow(lanAddrs())
		time.Sleep(directEvery)
	}
}

// follow listens on these addresses, and on this computer's own for the app on it, and on no others.
func (d *directDoor) follow(at []netip.Addr) {
	want := append([]netip.Addr{loopback}, at...)
	changed := false
	for ip, l := range d.open {
		if !slices.Contains(want, ip) {
			l.Close()
			delete(d.open, ip)
			changed = true
		}
	}
	for _, ip := range want {
		if d.open[ip] != nil {
			continue
		}
		l, err := net.Listen("tcp4", netip.AddrPortFrom(ip, uint16(d.port)).String())
		if err != nil && ip == loopback { // taken by somebody else: another one, for all addresses
			if l, err = net.Listen("tcp4", "127.0.0.1:0"); err == nil {
				d.port = 0
			}
		}
		if err != nil {
			continue // the address may not be ready yet: again in a moment
		}
		if ip == loopback {
			d.port = l.Addr().(*net.TCPAddr).Port
		}
		d.open[ip] = l
		changed = true
		go d.srv.Serve(l)
	}
	if !changed || d.open[loopback] == nil {
		return
	}
	info := directInfo{Port: d.port, At: []string{}}
	for _, ip := range want[1:] {
		if d.open[ip] != nil && len(info.At) < directMost {
			info.At = append(info.At, ip.String())
		}
	}
	if len(info.At) > 0 {
		if n := lanName(); n != "" {
			info.At = append(info.At, n)
		}
	}
	if err := writeAside(directPath(), mustJSON(info)); err != nil {
		log.Printf("direct: %v", err)
	}
	log.Printf("direct: listening on %d addresses, port %d", len(d.open), d.port)
}

// ---- a device ----

// seat: whether one more that hasn't said who it is may come from there.
func (d *directDoor) seat(ip netip.Addr) (leave func(), ok bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.all >= directGuests || d.from[ip] >= directFrom {
		return nil, false
	}
	d.all++
	d.from[ip]++
	return sync.OnceFunc(func() {
		d.mu.Lock()
		defer d.mu.Unlock()
		d.all--
		if d.from[ip]--; d.from[ip] == 0 {
			delete(d.from, ip)
		}
	}), true
}

// directSign is what a device says to show that it knows whom it wants, without saying it to who listens: the ID is what the relay finds a computer by.
func directSign(id string, eph []byte) []byte {
	h := sha256.New()
	h.Write([]byte(directCtx))
	h.Write([]byte(id))
	h.Write(eph)
	return h.Sum(nil)[:16]
}

func (d *directDoor) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ip, near := nearby(r.RemoteAddr)
	blob, isBlob := strings.CutPrefix(r.URL.Path, "/v1/blobs/")
	switch {
	case !near:
	case isBlob:
		servePassed(w, r, blob)
		return
	case r.URL.Path == "/v1/phone":
		d.device(w, r, ip)
		return
	}
	w.WriteHeader(http.StatusNotFound)
}

func (d *directDoor) device(w http.ResponseWriter, r *http.Request, ip netip.Addr) {
	leave, ok := d.seat(ip)
	if !ok {
		w.WriteHeader(http.StatusTooManyRequests)
		return
	}
	defer leave()
	conn, err := websocket.Accept(w, r, nil) // a page in a browser is turned away by its Origin
	if err != nil {
		return
	}
	defer conn.CloseNow()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	conn.SetReadLimit(8 << 10)
	first, done := context.WithTimeout(ctx, directPatience)
	_, hello, err := conn.Read(first)
	done()
	var h handshakeMsg
	if err != nil || json.Unmarshal(hello, &h) != nil || h.T != "hello" && h.T != "pair" || !hmac.Equal(h.To, directSign(d.id.macID(), h.Eph)) {
		return // not a word: it may be anybody
	}
	m := &macMux{conn: conn, ctx: ctx, id: d.id, chans: map[uint32]*phoneChannel{}, bare: true, here: "http://" + r.Host}
	if a, ok := r.Context().Value(http.LocalAddrContextKey).(net.Addr); ok {
		m.here = "http://" + a.String() // not what the device says
	}
	m.handle(1, frameOpen, nil)
	pc := m.chans[1]
	m.handshake(1, pc, hello)
	if pc.sc == nil { // it's being told why
		last, done := context.WithTimeout(ctx, 5*time.Second)
		conn.Read(last)
		done()
		return
	}
	// The hello comes in the open: whoever heard it can say it again, word for word, and gets a welcome. So it stays a guest, with a guest's limits,
	// until a message opens: only the device itself can seal one.
	defer m.closeAll()
	conn.SetReadLimit(directFirst)
	first, done = context.WithTimeout(ctx, d.proof)
	_, msg, err := conn.Read(first)
	done()
	if err != nil {
		return
	}
	addMux(m) // before the message: who's taken off the list meanwhile is looked for there
	defer removeMux(m)
	m.handle(1, frameData, msg)
	if pc.hello != nil { // it didn't open
		return
	}
	leave()
	conn.SetReadLimit(16 << 20)
	if dev := findDevice(pc.phoneKey); dev != nil {
		log.Printf("direct: %s is connected", dev.Name)
	}
	go keepAlive(ctx, conn)
	for {
		_, msg, err := conn.Read(ctx)
		if err != nil {
			return
		}
		m.handle(1, frameData, msg)
	}
}

// keepAlive pings; a connection that doesn't answer is closed.
func keepAlive(ctx context.Context, conn *websocket.Conn) {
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
}

// ---- its files ----

// A file on its way to or from a device that's connected directly: what the relay's store would have, kept here, encrypted all the same with a key
// that goes in the sealed messages. On the disk by its number, so one that was uploaded is still there after a restart; the words that open it are
// in memory.

type passed struct {
	put, get string // the words, "" for what may not be done
	most     int64
}

var passing struct {
	sync.Mutex
	all map[string]passed
}

var blobRE = regexp.MustCompile(`^[0-9a-f]{32}$`)

func passingDir() string            { return filepath.Join(stateDir, "passing") }
func passedPath(blob string) string { return filepath.Join(passingDir(), blob) }
func randomHex(n int) string        { b := make([]byte, n); rand.Read(b); return hex.EncodeToString(b) }
func bearer(r *http.Request) string {
	return strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
}
func sameWord(said, word string) bool { return word != "" && hmac.Equal([]byte(said), []byte(word)) }

// holdPassed remembers a file for as long as the relay's tokens would be good.
func holdPassed(blob string, p passed) {
	passing.Lock()
	defer passing.Unlock()
	if passing.all == nil {
		passing.all = map[string]passed{}
	}
	passing.all[blob] = p
	time.AfterFunc(uploadWithin, func() { dropFile(blob) })
}

func dropFile(blob string) {
	passing.Lock()
	delete(passing.all, blob)
	passing.Unlock()
	os.Remove(passedPath(blob))
}

// dropPassed removes what a server before this one left.
func dropPassed(before time.Time) {
	files, _ := os.ReadDir(passingDir())
	for _, f := range files {
		if i, err := f.Info(); err == nil && i.ModTime().Before(before) {
			os.Remove(filepath.Join(passingDir(), f.Name()))
		}
	}
}

// uploadHere is newUpload's answer for such a device.
func uploadHere(here string, size int64) map[string]string {
	blob, word := randomHex(16), randomHex(32)
	holdPassed(blob, passed{put: word, most: size + 64})
	return map[string]string{"id": blob, "url": here + "/v1/blobs/" + blob, "token": word}
}

// passHere is uploadBlob's.
func passHere(here string, sealed []byte) (string, string, error) {
	blob, word := randomHex(16), randomHex(32)
	os.MkdirAll(passingDir(), 0o700)
	if err := os.WriteFile(passedPath(blob), sealed, 0o600); err != nil {
		return "", "", err
	}
	holdPassed(blob, passed{get: word})
	return here + "/v1/blobs/" + blob, word, nil
}

// takePassed is a file that a device has uploaded here, and it's gone then; nil: it isn't here, so it's in the relay's store.
func takePassed(blob string) []byte {
	if !blobRE.MatchString(blob) {
		return nil
	}
	data, err := os.ReadFile(passedPath(blob))
	if err != nil {
		return nil
	}
	return data
}

func servePassed(w http.ResponseWriter, r *http.Request, blob string) {
	passing.Lock()
	p, ok := passing.all[blob]
	passing.Unlock()
	word := bearer(r)
	switch {
	case ok && r.Method == "PUT" && sameWord(word, p.put):
		if err := savePassed(blob, http.MaxBytesReader(w, r.Body, p.most)); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintf(w, `{"error":"it didn't arrive whole"}`)
			return
		}
		io.WriteString(w, `{"ok":true}`)
	case ok && r.Method == "GET" && sameWord(word, p.get):
		f, err := os.Open(passedPath(blob))
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		defer f.Close()
		if st, err := f.Stat(); err == nil {
			w.Header().Set("Content-Length", strconv.FormatInt(st.Size(), 10))
		}
		io.Copy(w, f)
	case ok && r.Method == "DELETE" && sameWord(word, p.get):
		dropFile(blob)
		io.WriteString(w, `{"ok":true}`)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func savePassed(blob string, from io.Reader) error {
	os.MkdirAll(passingDir(), 0o700)
	f, err := os.CreateTemp(passingDir(), "part-*") // 0600
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = io.Copy(f, from)
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), passedPath(blob))
}

// ---- all the connections ----

// The relay's, with a channel for each device, and one for each device that's connected directly.
var muxes struct {
	sync.Mutex
	all []*macMux
}

func addMux(m *macMux) {
	muxes.Lock()
	defer muxes.Unlock()
	muxes.all = append(muxes.all, m)
}

func removeMux(m *macMux) {
	muxes.Lock()
	defer muxes.Unlock()
	muxes.all = slices.DeleteFunc(muxes.all, func(o *macMux) bool { return o == m })
}

func allMuxes() []*macMux {
	muxes.Lock()
	defer muxes.Unlock()
	return slices.Clone(muxes.all)
}

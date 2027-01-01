package main

import (
	"bytes"
	"cmp"
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Notifications: Apple and Google take them only with our keys, which can't be given to every computer, so they are sent
// from here (Google's: google.go). POST /v1/push, with a token the computer signed for this very message, has the phone's address and a box
// only that phone can open (backend/push.go, ios/Shared/PushBox.swift).
//
//   - What's in it isn't seen here: iOS gets a general text, which the phone replaces with the box's. The computer
//     has no say in that text, so nobody can put words of theirs on a phone that wasn't paired with them.
//   - Who may send to a phone: who knows its address (the device token, 32 random bytes from Apple), and the phone tells it
//     only to the computers it's paired with, inside the encrypted channel. Nothing here lists or keeps addresses.
//   - How many: limits for each computer, each phone and all together; only for computers that are known here, and newcomers
//     have a part of their own (guests.go), so that strangers' made-up keys can't use up everybody's.

const (
	pushCtx   = "hegemon-push-v1"
	pushTopic = "app.lunokod"
	oldTopic  = "ai.semenov.hegemon" // the app's id until Jan 1, 2027: whoever has that one still gets its notifications
	// Apple takes 4 KB in all.
	maxPushBox  = 3500
	maxPushBody = 8 << 10
)

// The phone shows this if it can't open the box. Not a loc-key: iOS takes the phone's language for that, not the app's.
func pushText(lang string) string {
	return said(lang, "New message", "Новое сообщение", "")
}

var (
	appleTokenRe = regexp.MustCompile(`^[0-9a-f]{64,200}$`)
	collapseRe   = regexp.MustCompile(`^[0-9a-f]{0,64}$`)
)

type pushToken struct {
	Mac string `json:"mac"`
	Key string `json:"key"`          // the computer's Ed25519 public key, base64
	Sum string `json:"sum"`          // SHA-256 of the body, hex
	Exp int64  `json:"exp"`          // unix seconds
	Op  string `json:"op,omitempty"` // accounts.go: which call
}

type pushRequest struct {
	Kind     string `json:"kind"` // "apple" or "google"
	Env      string `json:"env"`  // Apple's: "sandbox" for development builds, "production" for TestFlight and the App Store
	To       string `json:"to"`   // the device's address: Apple's device token, Google's registration token
	Box      []byte `json:"box"`
	Collapse string `json:"collapse,omitempty"` // a later one with the same replaces it on the screen
	Quiet    bool   `json:"quiet,omitempty"`
	Lang     string `json:"lang,omitempty"` // the app's (languages.go); one we don't know is English

	Type string `json:"type,omitempty"` // "": a notification; the others: live.go
	High bool   `json:"high,omitempty"` // live: at once, not when the phone finds it convenient
	Keep int    `json:"keep,omitempty"` // end: how many seconds the last word stays on the screen
}

type pusher struct {
	apple  *apple  // nil: no key given
	google *google // the same
	limits limits
}

// signedBody reads a request signed by a computer for this very body; what's wrong with it is answered here. op is
// which call it was signed for, "" for a push.
func signedBody(w http.ResponseWriter, r *http.Request, context, op string, most int64) (mac string, body []byte, ok bool) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, most))
	if err != nil {
		if big := new(http.MaxBytesError); errors.As(err, &big) {
			fail(w, http.StatusRequestEntityTooLarge, errors.New("too large"))
		} else {
			fail(w, http.StatusRequestTimeout, errors.New("the request didn't come whole"))
		}
		return
	}
	var t pushToken
	if err := openToken(r, context, &t, func() (string, string, int64) { return t.Mac, t.Key, t.Exp }); err != nil {
		fail(w, http.StatusForbidden, err)
		return
	}
	if sum := sha256.Sum256(body); t.Sum != hex.EncodeToString(sum[:]) || t.Op != op {
		fail(w, http.StatusForbidden, errors.New("token is for another message"))
		return
	}
	return t.Mac, body, true
}

func (rl *relay) servePush(w http.ResponseWriter, r *http.Request) {
	p := &rl.push
	mac, body, ok := signedBody(w, r, pushCtx, "", maxPushBody)
	if !ok {
		return
	}
	var m pushRequest
	if json.Unmarshal(body, &m) != nil {
		fail(w, http.StatusBadRequest, errors.New("bad request"))
		return
	}
	var err error
	switch {
	case m.Kind != "apple" && m.Kind != "google":
		err = fmt.Errorf("can't send to %q", m.Kind)
	case m.Kind == "apple" && m.Env != "sandbox" && m.Env != "production":
		err = errors.New("bad env")
	case m.toLive() && !liveTokenRe.MatchString(m.To),
		!m.toLive() && !map[string]*regexp.Regexp{"apple": appleTokenRe, "google": googleTokenRe}[m.Kind].MatchString(m.To):
		err = errors.New("bad address")
	case len(m.Box) == 0 || len(m.Box) > maxPushBox*3/4:
		err = errors.New("bad box")
	case !collapseRe.MatchString(m.Collapse):
		err = errors.New("bad collapse")
	default:
		err = m.checkLive()
	}
	if err != nil {
		fail(w, http.StatusBadRequest, err)
		return
	}
	st, known := rl.standing(mac)
	if !known {
		notKnown(w)
		return
	}
	var send func(string, pushRequest) (bool, error)
	where := m.Env
	switch {
	case m.Kind == "google" && p.google != nil:
		send, where = p.google.send, "google"
	case m.Kind == "apple" && p.apple != nil:
		send = p.apple.send
	default:
		fail(w, http.StatusServiceUnavailable, fmt.Errorf("the relay has no key for %s", map[string]string{"apple": "Apple", "google": "Google"}[m.Kind]))
		return
	}
	take := p.limits.take
	if m.live() {
		take = p.limits.takeLive
	}
	if who := take(mac, m.To, st); who != "" {
		log.Printf("push from mac %s…: over the limit (%s)", mac[:8], who)
		w.Header().Set("Retry-After", "60")
		fail(w, http.StatusTooManyRequests, errors.New("too many notifications, limit for "+who))
		return
	}
	gone, err := send(mac, m)
	if err != nil {
		log.Printf("push from mac %s…: %v", mac[:8], err)
		status := http.StatusBadGateway
		if gone {
			status = http.StatusGone // the computer forgets this address
		}
		fail(w, status, err)
		return
	}
	log.Printf("push from mac %s…: sent (%s %s, %d bytes)", mac[:8], where, cmp.Or(m.Type, "note"), len(m.Box))
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"ok":true}`))
}

// ---- limits ----

// A bucket fills with one more every `every`, up to `most`.
type rate struct {
	most  float64
	every time.Duration
}

// Far above what a day of many tasks sends, low enough that nobody is buried in them.
var (
	macRate   = rate{120, 5 * time.Second}
	phoneRate = rate{60, 10 * time.Second}
	// Apple closes the door on a sender it finds abusive, for everybody: a cap on what strangers' made-up keys can do.
	allRate = rate{300, 100 * time.Millisecond}
	// The computers of one network that have no email, and of the above the newcomers' part.
	netRate = rate{240, 2500 * time.Millisecond}
	newRate = rate{120, time.Second}
)

type bucket struct {
	left float64
	at   time.Time
	rate rate
}

// Some 150 bytes each.
const maxBuckets = 50000

type limits struct {
	mu      sync.Mutex
	buckets map[string]*bucket
	swept   time.Time
	now     func() time.Time // for tests
}

func (b *bucket) fill(now time.Time) {
	b.left = min(b.rate.most, b.left+float64(now.Sub(b.at))/float64(b.rate.every))
	b.at = now
}

// take counts one more from this computer to this phone; not "" is whose limit it's over, and then none is counted.
func (l *limits) take(mac, phone string, st standing) string {
	all := []limit{{"this computer", "mac " + mac, macRate}, {"this phone", "phone " + phone, phoneRate}, {"all", "all", allRate}}
	if st.net != "" {
		all = append(all, limit{"this network", "net " + st.net, netRate})
	}
	if st.newbie {
		all = append(all, limit{"all new computers", "new", newRate})
	}
	return l.use(all...)
}

type limit struct {
	who, key string
	rate     rate
}

// use counts one more under each of these, or, if one is over, under none, and says whose that is.
func (l *limits) use(all ...limit) string {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	if l.now != nil {
		now = l.now()
	}
	if l.buckets == nil {
		l.buckets = map[string]*bucket{}
	}
	if age := now.Sub(l.swept); age > 10*time.Minute || age > time.Second && len(l.buckets) >= maxBuckets {
		l.swept = now
		enough := 1.0 // the full ones say nothing
		if len(l.buckets) >= maxBuckets {
			enough = 0.75 // and the nearly full ones little
		}
		for k, b := range l.buckets {
			if b.fill(now); b.left >= b.rate.most*enough {
				delete(l.buckets, k)
			}
		}
	}
	var of []*bucket
	for _, x := range all {
		b := l.buckets[x.key]
		if b == nil {
			if len(l.buckets) >= maxBuckets {
				return "all"
			}
			b = &bucket{left: x.rate.most, at: now, rate: x.rate}
		}
		b.fill(now)
		if b.left < 1 {
			return x.who
		}
		of = append(of, b)
	}
	// Kept only now: what's refused leaves nothing behind, else made-up keys would fill the memory at no cost.
	for i, b := range of {
		b.left--
		l.buckets[all[i].key] = b
	}
	return ""
}

// spend takes n more from these, below nothing if need be: what is known only afterwards.
func (l *limits) spend(n float64, all ...limit) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, x := range all {
		if b := l.buckets[x.key]; b != nil {
			b.left -= n
		}
	}
}

// ---- Apple ----

type apple struct {
	key    *ecdsa.PrivateKey
	keyID  string
	team   string
	client *http.Client
	hosts  map[string]string // by env

	mu     sync.Mutex
	jwt    string
	jwtAge time.Time
	old    map[string]bool // the addresses that turned out to be the old app's
}

// maxOld: an address is some 100 bytes; over it they're found out anew.
const maxOld = 10000

func (s *apple) isOld(to string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.old[to]
}

func (s *apple) setOld(to string, old bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !old {
		delete(s.old, to)
		return
	}
	if s.old == nil || len(s.old) >= maxOld {
		s.old = map[string]bool{}
	}
	s.old[to] = true
}

// loadApple takes the key from the environment, where `homebase env set --prod` puts it: APNS_KEY (the .p8 file in
// base64), APNS_KEY_ID, APNS_TEAM. nil without them.
func loadApple() (*apple, error) {
	k64, id, team := os.Getenv("APNS_KEY"), os.Getenv("APNS_KEY_ID"), os.Getenv("APNS_TEAM")
	if k64 == "" {
		return nil, nil
	}
	if id == "" || team == "" {
		return nil, errors.New("APNS_KEY without APNS_KEY_ID and APNS_TEAM")
	}
	raw, err := base64.StdEncoding.DecodeString(k64)
	if err != nil {
		return nil, errors.New("APNS_KEY isn't base64")
	}
	blk, _ := pem.Decode(raw)
	if blk == nil {
		return nil, errors.New("APNS_KEY isn't a PEM key")
	}
	k, err := x509.ParsePKCS8PrivateKey(blk.Bytes)
	if err != nil {
		return nil, errors.New("APNS_KEY can't be read")
	}
	ek, ok := k.(*ecdsa.PrivateKey)
	if !ok {
		return nil, errors.New("APNS_KEY isn't an EC key")
	}
	return newApple(ek, id, team), nil
}

func newApple(key *ecdsa.PrivateKey, keyID, team string) *apple {
	return &apple{key: key, keyID: keyID, team: team, client: &http.Client{Timeout: 20 * time.Second},
		hosts: map[string]string{"sandbox": "https://api.sandbox.push.apple.com", "production": "https://api.push.apple.com"}}
}

// token is the provider JWT; Apple wants it renewed between 20 and 60 minutes.
func (s *apple) token() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.jwt != "" && time.Since(s.jwtAge) < 40*time.Minute {
		return s.jwt, nil
	}
	enc := base64.RawURLEncoding
	head, _ := json.Marshal(map[string]string{"alg": "ES256", "kid": s.keyID})
	now := time.Now()
	claims, _ := json.Marshal(map[string]any{"iss": s.team, "iat": now.Unix()})
	unsigned := enc.EncodeToString(head) + "." + enc.EncodeToString(claims)
	sum := sha256.Sum256([]byte(unsigned))
	r, sv, err := ecdsa.Sign(rand.Reader, s.key, sum[:])
	if err != nil {
		return "", err
	}
	sig := make([]byte, 64)
	r.FillBytes(sig[:32])
	sv.FillBytes(sig[32:])
	s.jwt, s.jwtAge = unsigned+"."+enc.EncodeToString(sig), now
	return s.jwt, nil
}

// send delivers to one device; gone is true when Apple says the token is no longer valid. Whose app the address is, the new or the old one's,
// nobody tells us: Apple refuses the wrong one without showing anything, and then it's the other.
func (s *apple) send(mac string, m pushRequest) (gone bool, err error) {
	old := s.isOld(m.To)
	gone, reason, err := s.sendAs(mac, m, old)
	if reason == wrongTopic {
		old = !old
		if gone, reason, err = s.sendAs(mac, m, old); reason != wrongTopic {
			s.setOld(m.To, old)
		}
	}
	return gone, err
}

const wrongTopic = "DeviceTokenNotForTopic"

func (s *apple) sendAs(mac string, m pushRequest, old bool) (gone bool, reason string, err error) {
	aps := map[string]any{"alert": map[string]string{"title": "Lunokod", "body": pushText(m.Lang)}, "mutable-content": 1}
	if !m.Quiet {
		aps["sound"] = "default"
	}
	content, head := map[string]any{"aps": aps, "mac": mac, "box": m.Box}, http.Header{}
	head.Set("apns-topic", pushTopic)
	head.Set("apns-push-type", "alert")
	head.Set("apns-priority", "10")
	if m.live() {
		content, head = livePayload(mac, m, time.Now())
	}
	if old {
		head.Set("apns-topic", strings.Replace(head.Get("apns-topic"), pushTopic, oldTopic, 1))
	}
	payload, _ := json.Marshal(content)
	jwt, err := s.token()
	if err != nil {
		return false, "", err
	}
	req, _ := http.NewRequest("POST", s.hosts[m.Env]+"/3/device/"+m.To, bytes.NewReader(payload))
	req.Header = head
	req.Header.Set("authorization", "bearer "+jwt)
	if m.Collapse != "" {
		req.Header.Set("apns-collapse-id", m.Collapse)
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return false, "", errors.New("Apple can't be reached") // the error itself has the address in it
	}
	defer resp.Body.Close()
	if resp.StatusCode == 200 {
		return false, "", nil
	}
	var e struct {
		Reason string `json:"reason"`
	}
	json.NewDecoder(resp.Body).Decode(&e)
	if e.Reason == "ExpiredProviderToken" {
		s.mu.Lock()
		s.jwt = ""
		s.mu.Unlock()
	}
	gone = resp.StatusCode == 410 || e.Reason == "BadDeviceToken" || e.Reason == "Unregistered" || e.Reason == wrongTopic
	return gone, e.Reason, fmt.Errorf("apns %d %s", resp.StatusCode, e.Reason)
}

package main

import (
	"crypto/ecdh"
	"crypto/elliptic"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math/big"
	"strings"
	"time"

	"golang.org/x/crypto/chacha20poly1305"
	"golang.org/x/crypto/hkdf"
)

// Tying a device by digits instead of the QR code: "481 052 937". The first digits are a room, which the relay gives
// out and by which it says whose code it is; the last six are a secret between the screen and the person who types it.
//
// Six digits are too few to be a key: whoever carries the messages (the relay) could go through a million of them at
// home. So both sides run CPace, a password-authenticated key exchange, and from the exchange nobody learns anything to try the
// digits on: the relay gets one guess for each time somebody types the code, and after codeTries wrong ones the
// code is dead. What travels under the resulting key is the same link the QR code holds, and the device goes on as if it had
// scanned it (identity.go), so everything after is as strong as with the QR code.
//
//	device → computer  {"t":"code", "room", "share": x(a·G)}
//	computer → device  {"t":"code", "share": x(b·G)}
//	device → computer  {"t":"proof", "proof": HMAC(k1, "device")}
//	computer → device  {"t":"link", "box": ChaCha20-Poly1305(k2, the link)}  or {"t":"error"}
//
// G is a point of P-256 made from the digits, the room and the computer's ID (codePoint); K = x(ab·G); k1 and k2 come by
// HKDF-SHA256 from K, salt SHA-256(codeCtx ‖ device's share ‖ computer's share). Only x is sent and used: that is what CryptoKit
// gives, and the sign of y changes nothing in x(ab·G). A share that isn't on the curve is refused. The app's side:
// ios/Hegemon/Net/PairCode.swift; TestCodeVector holds the two together.

const (
	codeCtx    = "hegemon-code-v1"
	codeDigits = 6
	codeTries  = 3
)

// liftX is the point of P-256 with this x and an even y.
func liftX(x []byte) (*ecdh.PublicKey, error) {
	px, py := elliptic.UnmarshalCompressed(elliptic.P256(), append([]byte{2}, x...))
	if px == nil {
		return nil, errors.New("not on the curve")
	}
	raw := make([]byte, 65)
	raw[0] = 4
	px.FillBytes(raw[1:33])
	py.FillBytes(raw[33:])
	return ecdh.P256().NewPublicKey(raw)
}

// codePoint: hashes with a counter, until one is the x of a point (every second is). Nobody knows its logarithm.
func codePoint(secret, room, macID string) *ecdh.PublicKey {
	var in []byte
	for _, s := range []string{codeCtx, secret, room, macID} {
		in = append(binary.BigEndian.AppendUint16(in, uint16(len(s))), s...)
	}
	for i := 0; ; i++ {
		x := sha256.Sum256(append(in[:len(in):len(in)], byte(i)))
		if p, err := liftX(x[:]); err == nil {
			return p
		}
	}
}

type codeKeys struct{ proof, box []byte }

func newCodeKeys(k, deviceShare, macShare []byte) codeKeys {
	h := sha256.New()
	h.Write([]byte(codeCtx))
	h.Write(deviceShare)
	h.Write(macShare)
	salt := h.Sum(nil)
	key := func(info string) []byte {
		out := make([]byte, 32)
		io.ReadFull(hkdf.New(sha256.New, k, salt, []byte(info)), out)
		return out
	}
	return codeKeys{key("proof"), key("link")}
}

func (k codeKeys) deviceProof() []byte {
	m := hmac.New(sha256.New, k.proof)
	m.Write([]byte("device"))
	return m.Sum(nil)
}

// codeRun is one try of one device, on the computer's side.
type codeRun struct {
	pairing string // its ID
	keys    codeKeys
}

func beginCode(p pendingPairing, macID string, deviceShare []byte, own *ecdh.PrivateKey) (share []byte, run *codeRun, err error) {
	their, err := liftX(deviceShare)
	if err != nil {
		return nil, nil, err
	}
	if share, err = own.ECDH(codePoint(p.Digits, p.Room, macID)); err != nil {
		return nil, nil, err
	}
	k, err := own.ECDH(their)
	if err != nil {
		return nil, nil, err
	}
	return share, &codeRun{pairing: p.ID, keys: newCodeKeys(k, deviceShare, share)}, nil
}

var errCodeWrong = errors.New("That code is wrong or no longer works. Look at the computer, it may show a new one")

// takeCode checks a device's proof. A wrong one costs the code a try, the right one uses it up; the pairing itself goes on by its secret.
func (r *codeRun) takeCode(proof []byte) (pendingPairing, error) {
	defer lockIdentity()()
	ps := loadPairings()
	for i := range ps {
		if ps[i].ID != r.pairing || ps[i].Digits == "" {
			continue
		}
		if !hmac.Equal(r.keys.deviceProof(), proof) {
			if ps[i].Tries++; ps[i].Tries >= codeTries {
				ps[i].Digits = ""
				log.Printf("pairing: a code is off after %d wrong tries", codeTries)
			}
			savePairings(ps)
			return pendingPairing{}, errCodeWrong
		}
		ps[i].Digits = ""
		return ps[i], savePairings(ps)
	}
	return pendingPairing{}, errCodeWrong
}

func (r *codeRun) seal(link string) []byte {
	aead, _ := chacha20poly1305.New(r.keys.box)
	nonce := make([]byte, aead.NonceSize())
	rand.Read(nonce)
	return aead.Seal(nonce, nonce, []byte(link), nil)
}

// codeStep answers "code" and "proof" on a channel that isn't encrypted yet.
func (m *macMux) codeStep(ch uint32, pc *phoneChannel, h handshakeMsg) {
	say := func(v map[string]any) {
		msg, _ := json.Marshal(v)
		m.later(ch, frameData, msg)
	}
	switch {
	case h.T == "code" && pc.code == nil:
		var p *pendingPairing
		unlock := lockIdentity()
		for _, x := range loadPairings() {
			if x.Room == h.Room && x.Digits != "" {
				p = &x
			}
		}
		unlock()
		if p == nil {
			m.closeChan(ch, whyDigits, errCodeWrong.Error())
			return
		}
		own, err := ecdh.P256().GenerateKey(rand.Reader)
		if err != nil {
			m.closeChan(ch, whyFailed, err.Error())
			return
		}
		share, run, err := beginCode(*p, m.id.macID(), h.Share, own)
		if err != nil {
			m.closeChan(ch, whyHandshake, "bad handshake")
			return
		}
		pc.code = run
		say(map[string]any{"t": "code", "share": share})
	case h.T == "proof" && pc.code != nil:
		run := pc.code
		pc.code = nil // one proof for one exchange
		p, err := run.takeCode(h.Proof)
		if err != nil {
			m.closeChan(ch, whyDigits, err.Error())
			return
		}
		say(map[string]any{"t": "link", "box": run.seal(pairingLink(m.id, p))})
	default:
		m.closeChan(ch, whyHandshake, "bad handshake")
	}
}

// ---- making one ----

type newCode struct {
	ID     string    `json:"id"`
	Link   string    `json:"link"`
	Digits string    `json:"digits,omitempty"` // none when the relay gave no room: the link works all the same
	Until  time.Time `json:"until"`
}

// newPairing makes a one-time secret, valid for 10 minutes, the link with it for the QR code, and digits to type.
func newPairing(digits bool) (newCode, error) {
	id, err := loadIdentity()
	if err != nil {
		return newCode{}, err
	}
	raw := make([]byte, 24)
	rand.Read(raw)
	p := pendingPairing{ID: fmt.Sprintf("%x", raw[:8]), Secret: raw[8:], ExpiresAt: time.Now().Add(10 * time.Minute)}
	if digits {
		var r struct {
			Room  string    `json:"room"`
			Until time.Time `json:"until"`
		}
		if err := askRelay("code", nil, &r); err != nil {
			log.Printf("pairing: no digits: %v", err)
		} else if r.Room != "" {
			n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
			if err != nil {
				return newCode{}, err
			}
			p.Room, p.Digits = r.Room, fmt.Sprintf("%0*d", codeDigits, n)
		}
	}
	defer lockIdentity()()
	ps := append([]pendingPairing{p}, loadPairings()...)
	if err := savePairings(ps[:min(len(ps), maxPairings)]); err != nil {
		return newCode{}, err
	}
	return newCode{ID: p.ID, Link: pairingLink(id, p), Digits: p.Room + p.Digits, Until: p.ExpiresAt}, nil
}

// inThrees is how digits are shown: "481 052 937", from the end, so that the secret's six are two groups.
func inThrees(s string) string {
	var out []string
	for ; len(s) > 3; s = s[:len(s)-3] {
		out = append([]string{s[len(s)-3:]}, out...)
	}
	return strings.Join(append([]string{s}, out...), " ")
}

func dropPairing(id string) error {
	defer lockIdentity()()
	ps := loadPairings()
	for i := range ps {
		if ps[i].ID == id {
			return savePairings(append(ps[:i:i], ps[i+1:]...))
		}
	}
	return nil
}

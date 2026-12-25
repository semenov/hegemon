package main

import (
	"cmp"
	"crypto/ecdh"
	"crypto/ed25519"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"sync"
	"syscall"
	"time"
)

// The Mac's keys and the phones paired with it.
//
//   - Ed25519 signs the relay's challenge, so nobody else can take this Mac's ID.
//   - X25519 is the Mac's static key in the end-to-end handshake with paired phones.
//   - The Mac ID is the start of SHA-256 of the Ed25519 public key.

type identity struct {
	SignKey ed25519.PrivateKey `json:"sign_key"`
	DHKey   []byte             `json:"dh_key"` // X25519 private key
}

type pairedDevice struct {
	ID       string    `json:"id"` // hex of the start of SHA-256 of the phone's public key
	Name     string    `json:"name"`
	Kind     string    `json:"kind,omitempty"` // iphone | ipad | mac | android; "" until an app since Dec 24 says it
	Key      []byte    `json:"key"`            // phone's X25519 public key
	AddedAt  time.Time `json:"added_at"`
	LastSeen time.Time `json:"last_seen,omitempty"`
	// Where its notifications go: "apple" ("google" is to come; "": Apple, from before Dec 24), Apple's device token, and
	// "sandbox" (development builds) or "production"
	PushKind  string `json:"push_kind,omitempty"`
	PushToken string `json:"push_token,omitempty"`
	PushEnv   string `json:"push_env,omitempty"`
	PushLang  string `json:"push_lang,omitempty"` // "ru", else English
	// The app there, as it last said: its version, and appWanted's number. "": from before Dec 25, or not heard of since
	App    string `json:"app,omitempty"`
	AppAPI int    `json:"app_api,omitempty"`
}

type pendingPairing struct {
	ID        string    `json:"id,omitempty"`
	Secret    []byte    `json:"secret"`
	ExpiresAt time.Time `json:"expires_at"`
	// The digits to type (code.go): which computer, and the secret; how often they were wrong.
	Room   string `json:"room,omitempty"`
	Digits string `json:"digits,omitempty"`
	Tries  int    `json:"tries,omitempty"`
}

// Several at once: the terminal's and one shown in an app don't cancel each other.
const maxPairings = 5

// pairingsFile: the newest where the only one used to be, for a server from before that is still running.
type pairingsFile struct {
	pendingPairing
	Others []pendingPairing `json:"others,omitempty"`
}

var idMu sync.Mutex

// lockIdentity guards the files here, from the `hegemon` command in a terminal too: it changes them beside the server.
func lockIdentity() (unlock func()) {
	idMu.Lock()
	os.MkdirAll(stateDir, 0o755)
	f, err := os.OpenFile(filepath.Join(stateDir, "identity.lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err == nil {
		syscall.Flock(int(f.Fd()), syscall.LOCK_EX)
	}
	return func() {
		if err == nil {
			f.Close() // which lets go of it
		}
		idMu.Unlock()
	}
}

// loadPairings are those that still work, the newest first.
func loadPairings() []pendingPairing {
	var f pairingsFile
	data, err := os.ReadFile(pairingPath())
	if err != nil || json.Unmarshal(data, &f) != nil {
		return nil
	}
	var out []pendingPairing
	for _, p := range append([]pendingPairing{f.pendingPairing}, f.Others...) {
		if len(p.Secret) > 0 && time.Now().Before(p.ExpiresAt) {
			out = append(out, p)
		}
	}
	return out
}

func savePairings(ps []pendingPairing) error {
	if len(ps) == 0 {
		if err := os.Remove(pairingPath()); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	data, _ := json.Marshal(pairingsFile{ps[0], ps[1:]})
	return writeAside(pairingPath(), data)
}

func identityPath() string { return filepath.Join(stateDir, "identity.json") }
func devicesPath() string  { return filepath.Join(stateDir, "devices.json") }
func pairingPath() string  { return filepath.Join(stateDir, "pairing.json") }

// loadIdentity reads the Mac's keys, creating them on first use.
func loadIdentity() (*identity, error) {
	defer lockIdentity()()
	var id identity
	if data, err := os.ReadFile(identityPath()); err == nil {
		if err := json.Unmarshal(data, &id); err == nil && len(id.SignKey) == ed25519.PrivateKeySize && len(id.DHKey) == 32 {
			return &id, nil
		}
	}
	_, sk, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	dh, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	id = identity{SignKey: sk, DHKey: dh.Bytes()}
	data, _ := json.MarshalIndent(id, "", "  ")
	os.MkdirAll(stateDir, 0o755)
	if err := os.WriteFile(identityPath(), data, 0o600); err != nil {
		return nil, err
	}
	return &id, nil
}

func (id *identity) macID() string {
	sum := sha256.Sum256(id.SignKey.Public().(ed25519.PublicKey))
	return hex.EncodeToString(sum[:16])
}

func (id *identity) dhPrivate() *ecdh.PrivateKey {
	k, _ := ecdh.X25519().NewPrivateKey(id.DHKey)
	return k
}

func deviceID(pub []byte) string {
	sum := sha256.Sum256(pub)
	return hex.EncodeToString(sum[:8])
}

func loadDevices() []pairedDevice {
	var ds []pairedDevice
	if data, err := os.ReadFile(devicesPath()); err == nil {
		json.Unmarshal(data, &ds)
	}
	return ds
}

func saveDevices(ds []pairedDevice) error {
	sort.Slice(ds, func(i, j int) bool { return ds[i].AddedAt.Before(ds[j].AddedAt) })
	data, _ := json.MarshalIndent(ds, "", "  ")
	tmp := devicesPath() + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, devicesPath())
}

func findDevice(pub []byte) *pairedDevice {
	for _, d := range loadDevices() {
		if hmac.Equal(d.Key, pub) {
			d := d
			return &d
		}
	}
	return nil
}

func addDevice(name, kind string, pub []byte) (pairedDevice, error) {
	defer lockIdentity()()
	ds := loadDevices()
	for _, d := range ds {
		if hmac.Equal(d.Key, pub) {
			return d, nil // tied again: it keeps the name it was given
		}
	}
	if !deviceKinds[kind] {
		kind = ""
	}
	// iOS calls every iPhone "iPhone": the second is "iPhone 2", until it's renamed.
	base := cmp.Or(deviceName(name), "iPhone")
	name = base
	for n := 2; slices.ContainsFunc(ds, func(d pairedDevice) bool { return d.Name == name }); n++ {
		name = fmt.Sprintf("%s %d", base, n)
	}
	d := pairedDevice{ID: deviceID(pub), Name: name, Kind: kind, Key: pub, AddedAt: time.Now().Truncate(time.Second)}
	return d, saveDevices(append(ds, d))
}

var appVersionRE = regexp.MustCompile(`^[0-9][0-9.]{0,19}$`)

// touchDevice: it has just connected, with this version of the app.
func touchDevice(pub []byte, app string, api int) {
	if !appVersionRE.MatchString(app) {
		app, api = "", 0
	}
	defer lockIdentity()()
	ds := loadDevices()
	for i := range ds {
		if hmac.Equal(ds[i].Key, pub) && (time.Since(ds[i].LastSeen) > time.Minute || ds[i].App != app || ds[i].AppAPI != api) {
			ds[i].LastSeen, ds[i].App, ds[i].AppAPI = time.Now().Truncate(time.Second), app, api
			saveDevices(ds)
		}
	}
}

func revokeDevice(nameOrID string) (pairedDevice, error) {
	defer lockIdentity()()
	ds := loadDevices()
	for i, d := range ds {
		if d.ID == nameOrID || d.Name == nameOrID {
			return d, saveDevices(append(ds[:i], ds[i+1:]...))
		}
	}
	return pairedDevice{}, fmt.Errorf("no paired device %q (see `hegemon devices`)", nameOrID)
}

// pairingLink is what the QR code holds.
func pairingLink(id *identity, p pendingPairing) string {
	b64 := base64.RawURLEncoding
	q := url.Values{}
	q.Set("relay", conf().Relay)
	q.Set("mac", id.macID())
	q.Set("key", b64.EncodeToString(id.dhPrivate().PublicKey().Bytes()))
	q.Set("secret", b64.EncodeToString(p.Secret))
	q.Set("name", conf().MacName)
	return "hegemon://pair?" + q.Encode()
}

// checkPairing verifies a phone's proof against the pending secrets and uses that secret up.
func checkPairing(phoneKey, phoneEph, proof []byte) bool {
	defer lockIdentity()()
	ps := loadPairings()
	for i, p := range ps {
		m := hmac.New(sha256.New, p.Secret)
		m.Write([]byte("hangar-pair-v1"))
		m.Write(phoneKey)
		m.Write(phoneEph)
		if hmac.Equal(m.Sum(nil), proof) {
			savePairings(append(ps[:i:i], ps[i+1:]...))
			return true
		}
	}
	return false
}

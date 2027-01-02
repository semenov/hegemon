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
	"errors"
	"fmt"
	"log"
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
	Kind     string    `json:"kind,omitempty"` // iphone | ipad | mac | android | linux | browser (docs/web-app.md); "" until an app since Dec 24 says it
	Key      []byte    `json:"key"`            // phone's X25519 public key
	AddedAt  time.Time `json:"added_at"`
	LastSeen time.Time `json:"last_seen,omitempty"`
	// Where its notifications go: "apple" ("": from before Dec 24) or "google", the address they gave, and for Apple
	// "sandbox" (development builds) or "production"
	PushKind  string `json:"push_kind,omitempty"`
	PushToken string `json:"push_token,omitempty"`
	PushEnv   string `json:"push_env,omitempty"`
	PushLang  string `json:"push_lang,omitempty"` // the app's: "ru", "de"…; else English
	Live      *live  `json:"live,omitempty"`      // how the work goes, on its lock screen (live.go)
	// The app there, as it last said: its version, and its number (appRule). "": from before Dec 25, or not heard of since
	App    string `json:"app,omitempty"`
	AppAPI int    `json:"app_api,omitempty"`
	// Which app, and what it can (versions.go); none from before Dec 31
	Client string   `json:"client,omitempty"`
	Can    []string `json:"can,omitempty"`
}

const pairingLasts = 10 * time.Minute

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

// lockIdentity guards the files here, from the `lunokod` command in a terminal too: it changes them beside the server.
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
		if left := time.Until(p.ExpiresAt); len(p.Secret) > 0 && left > 0 && left <= pairingLasts+clockSlack { // more: by a clock that was ahead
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

func readIdentity(data []byte) *identity {
	var id identity
	if json.Unmarshal(data, &id) != nil || len(id.SignKey) != ed25519.PrivateKeySize || len(id.DHKey) != 32 {
		return nil
	}
	return &id
}

// loadIdentity reads the Mac's keys. It makes new ones only where there's no file: with other keys every device has to be
// connected again. A damaged file is replaced from the daily copy; without one it's an error, for the user to decide.
func loadIdentity() (*identity, error) {
	defer lockIdentity()()
	path := identityPath()
	data, err := os.ReadFile(path)
	if err == nil {
		id := readIdentity(data)
		if id != nil {
			return id, nil
		}
		data, from := mend(path, func(b []byte) bool { return readIdentity(b) != nil })
		if data == nil {
			return nil, fmt.Errorf("the keys in %s are damaged, and there's no copy of them. Put a good file there; or remove it, and Lunokod makes new keys, but then every device has to be connected again (docs/storage.md)", path)
		}
		tellTrouble("", "The file with this computer's keys was damaged. It's back from the copy of "+from)
		return readIdentity(data), nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("the keys can't be read: %w", err)
	}
	if ds, _ := readDevices(); len(ds) > 0 {
		log.Printf("%s is GONE, though devices are connected: making new keys, so they all have to be connected again; the old keys may be in a copy: lunokod backup", path)
	}
	_, sk, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	dh, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	id := identity{SignKey: sk, DHKey: dh.Bytes()}
	data, _ = json.MarshalIndent(id, "", "  ")
	os.MkdirAll(stateDir, 0o755)
	if err := writeAside(path, data); err != nil {
		return nil, err
	}
	syncDir(stateDir)
	return &id, nil
}

func (id *identity) macID() string {
	sum := sha256.Sum256(id.SignKey.Public().(ed25519.PublicKey))
	return hex.EncodeToString(sum[:16])
}

var hostIs struct {
	sync.Mutex
	dir, id string
}

// hostID is macID of this computer, for what's written down often; "" if the keys can't be read.
func hostID() string {
	hostIs.Lock()
	defer hostIs.Unlock()
	if hostIs.dir != stateDir || hostIs.id == "" {
		data, _ := os.ReadFile(identityPath())
		hostIs.dir, hostIs.id = stateDir, ""
		if id := readIdentity(data); id != nil {
			hostIs.id = id.macID()
		}
	}
	return hostIs.id
}

func (id *identity) dhPrivate() *ecdh.PrivateKey {
	k, _ := ecdh.X25519().NewPrivateKey(id.DHKey)
	return k
}

func deviceID(pub []byte) string {
	sum := sha256.Sum256(pub)
	return hex.EncodeToString(sum[:8])
}

// loadDevices is for who only looks; nobody, when the file can't be read. It's called without lockIdentity too.
func loadDevices() []pairedDevice {
	ds, err := readDevices()
	if err != nil {
		devicesTold.Do(func() { log.Printf("devices: %v", err) })
	}
	return ds
}

var devicesTold sync.Once

// readDevices: whoever writes them back stops at an error, or the devices that couldn't be read would be lost.
func readDevices() ([]pairedDevice, error) {
	data, err := os.ReadFile(devicesPath())
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var ds []pairedDevice
	if err := json.Unmarshal(data, &ds); err != nil {
		return nil, fmt.Errorf("%s is damaged: %w", devicesPath(), err)
	}
	// A browser is somebody's other computer, perhaps not theirs any more: not seen for long, it's off the list, as in web.go
	return slices.DeleteFunc(ds, func(d pairedDevice) bool {
		return d.Kind == "browser" && time.Since(d.AddedAt) > webForget && time.Since(d.LastSeen) > webForget
	}), nil
}

// mendDevices, at the server's start.
func mendDevices() {
	defer lockIdentity()()
	if _, err := readDevices(); err == nil || errors.Is(err, os.ErrPermission) {
		return
	}
	good := func(b []byte) bool { var ds []pairedDevice; return json.Unmarshal(b, &ds) == nil }
	if data, from := mend(devicesPath(), good); data != nil {
		tellTrouble("", "The list of connected devices was damaged. It's back from the copy of "+from+": a device connected after that has to be connected again")
	}
}

func saveDevices(ds []pairedDevice) error {
	sort.Slice(ds, func(i, j int) bool { return ds[i].AddedAt.Before(ds[j].AddedAt) })
	data, _ := json.MarshalIndent(ds, "", "  ")
	err := writeAside(devicesPath(), data)
	if err != nil { // not everybody who saves looks
		log.Printf("devices: NOT SAVED: %v", err)
	}
	return err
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
	ds, err := readDevices()
	if err != nil {
		return pairedDevice{}, err
	}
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

// touchDevice: it has just connected, with this version of this app.
func touchDevice(pub []byte, client, app string, api int) {
	if !appVersionRE.MatchString(app) {
		app, api = "", 0
	}
	if !clientRE.MatchString(client) {
		client = ""
	}
	defer lockIdentity()()
	ds := loadDevices()
	for i := range ds {
		d := &ds[i]
		other := d.Client != client || d.App != app || d.AppAPI != api
		if hmac.Equal(d.Key, pub) && (other || time.Since(d.LastSeen) > time.Minute) {
			if other { // it says anew what it can; one put back to an older version may not
				d.Can = nil
			}
			d.LastSeen, d.Client, d.App, d.AppAPI = time.Now().Truncate(time.Second), client, app, api
			saveDevices(ds)
		}
	}
}

// revokeDevice is somebody else taking it off. The codes that wait go too: it may have got one before, and would be back with it.
func revokeDevice(nameOrID string) (pairedDevice, error) { return takeOff(nameOrID, true) }

// takeOff removes a device from the list. One that leaves by itself keeps the codes working: the one on the computer's screen may be for coming back.
func takeOff(nameOrID string, codes bool) (pairedDevice, error) {
	defer lockIdentity()()
	ds, err := readDevices()
	if err != nil {
		return pairedDevice{}, err
	}
	for i, d := range ds {
		if d.ID == nameOrID || d.Name == nameOrID {
			if codes {
				if err := savePairings(nil); err != nil {
					return d, err
				}
			}
			takenOff.Store(d.ID, true)
			if err := saveDevices(append(ds[:i], ds[i+1:]...)); err != nil {
				return d, err
			}
			return d, forgetInBackups(d.ID) // or a copy would let it in again
		}
	}
	return pairedDevice{}, fmt.Errorf("no paired device %q (see `lunokod devices`)", nameOrID)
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
	if at := directNow().inLink(); at != "" {
		q.Set("at", at)
	}
	return "lunokod://pair?" + q.Encode()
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

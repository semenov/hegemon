package main

import (
	"encoding/json"
	"log"
	"maps"
	"slices"
	"strings"
	"sync/atomic"
	"time"
)

// The devices tied to this computer, for the app's settings: the list, a new one, another name, off the list.

var liveMux atomic.Pointer[macMux] // the connection to the relay, nil while there's none

// connected: the devices' keys by channel. A channel's lock may be held for as long as a message goes out, so not under m.mu.
func (m *macMux) connected() map[uint32]string {
	out, all := map[uint32]string{}, map[uint32]*phoneChannel{}
	if m == nil {
		return out
	}
	m.mu.Lock()
	maps.Copy(all, m.chans)
	m.mu.Unlock()
	for ch, pc := range all {
		pc.mu.Lock()
		if pc.sc != nil {
			out[ch] = string(pc.phoneKey)
		}
		pc.mu.Unlock()
	}
	return out
}

// dropGone ends the connections of devices that aren't on the list any more: what they subscribed to would go on coming.
func dropGone() {
	m := liveMux.Load()
	on := m.connected()
	known := map[string]bool{}
	for _, d := range loadDevices() {
		known[string(d.Key)] = true
	}
	for ch, key := range on {
		if !known[key] {
			m.closeChan(ch, "", "")
		}
	}
}

type deviceRow struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Kind     string    `json:"kind,omitempty"`
	Added    time.Time `json:"added"`
	LastSeen time.Time `json:"last_seen,omitzero"`
	Online   bool      `json:"online,omitempty"`
	Me       bool      `json:"me,omitempty"`  // the one that asks
	App      string    `json:"app,omitempty"` // the app's version there
	Old      bool      `json:"old,omitempty"` // and it's to be updated
}

// listDevices: GET /api/devices.
func listDevices(from []byte) (int, any) {
	on := map[string]bool{}
	for _, key := range liveMux.Load().connected() {
		on[key] = true
	}
	rows := []deviceRow{}
	for _, d := range loadDevices() {
		rows = append(rows, deviceRow{d.ID, d.Name, d.Kind, d.AddedAt, d.LastSeen, on[string(d.Key)], string(d.Key) == string(from),
			d.App, d.oldApp()})
	}
	return 200, map[string]any{"computer": conf().MacName, "kind": computerKind, "account": accountNow(), "devices": rows}
}

// noteDevice: POST /api/device {"kind", "can"}, on every connection of an app that knows what it runs on and, since Dec 31, what it can.
func noteDevice(from, body []byte) (int, any) {
	var args struct {
		Kind string
		Can  []string
	}
	json.Unmarshal(body, &args)
	can := namesOf(args.Can)
	changeDevice(func(d *pairedDevice) bool {
		if string(d.Key) != string(from) {
			return false
		}
		kind := d.Kind
		if deviceKinds[args.Kind] {
			kind = args.Kind
		}
		if d.Kind == kind && slices.Equal(d.Can, can) {
			return false
		}
		d.Kind, d.Can = kind, can
		return true
	})
	return 200, map[string]bool{"ok": true}
}

var deviceKinds = map[string]bool{"iphone": true, "ipad": true, "mac": true, "android": true}

// changeDevice saves the first device that change says it changed.
func changeDevice(change func(*pairedDevice) bool) (bool, error) {
	defer lockIdentity()()
	ds, err := readDevices()
	if err != nil {
		return false, err
	}
	for i := range ds {
		if change(&ds[i]) {
			return true, saveDevices(ds)
		}
	}
	return false, nil
}

func deviceName(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > 40 {
		s = strings.TrimSpace(string(r[:40]))
	}
	return s
}

func renameDevice(id string, body []byte) (int, any) {
	var args struct{ Name string }
	json.Unmarshal(body, &args)
	name := deviceName(args.Name)
	if name == "" {
		return 400, errBody("a device needs a name")
	}
	found, err := changeDevice(func(d *pairedDevice) bool {
		if d.ID != id {
			return false
		}
		d.Name = name
		return true
	})
	if err != nil {
		return 500, errBody(err.Error())
	}
	if !found {
		return 404, errBody("This device isn't on the list any more")
	}
	return 200, map[string]bool{"ok": true}
}

func removeDevice(id string) (int, any) {
	d, err := revokeDevice(id)
	if err != nil {
		return 404, errBody("This device isn't on the list any more")
	}
	log.Printf("devices: %s (%s) removed from the app", d.Name, d.ID)
	go dropGone()
	return 200, map[string]bool{"ok": true}
}

func pairingForApp() (int, any) {
	p, err := newPairing(true)
	if err != nil {
		return 500, errBody(err.Error())
	}
	return 200, p
}

func signInFromApp(body []byte) (int, any) {
	var args struct{ Mail, Lang string }
	json.Unmarshal(body, &args)
	a, err := requestSignIn(args.Mail, args.Lang)
	if err != nil {
		return 502, errBody(err.Error())
	}
	return 200, a
}

func signOutFromApp() (int, any) {
	if err := signOut(); err != nil {
		return 502, errBody(err.Error())
	}
	return 200, accountNow()
}

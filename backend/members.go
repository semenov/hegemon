package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"
)

// The people with access to this computer (docs/hosts.md): for now one, the owner, whose all its devices are. Nobody can be added yet and nothing
// limits anyone. But a later version will, and this one may run on its files again: so whatever isn't the plain full access is refused here,
// never let through.

const memberIDPrefix = "m-"

type member struct {
	ID    string `json:"id"`
	Owner bool   `json:"owner,omitempty"`
	Added int64  `json:"added"` // unix ms
	// What they may see and do: {"scope":"host"}, all of it, or {"scope":"projects","projects":["p-…"]}. Kept as it is, for what a later version
	// may add to it.
	Access json.RawMessage `json:"access"`
	// Their devices and browsers, by deviceRow.ID. The owner's aren't listed: any device that nobody else has is theirs. Another's has to be here
	// before it's in devices.json.
	Devices []string `json:"devices,omitempty"`
}

type membersFile struct {
	Members []member `json:"members"`
}

const scopeHost = "host"

var fullAccess = json.RawMessage(`{"scope":"host"}`)

var membersTold sync.Once

var errMembers = errors.New("it makes no sense")

func membersPath() string { return filepath.Join(stateDir, "members.json") }

func parseMembers(data []byte) (f membersFile, err error) {
	if err := json.Unmarshal(data, &f); err != nil {
		return f, err
	}
	owners := 0
	for _, m := range f.Members {
		if m.ID == "" {
			return f, errMembers
		}
		if m.Owner {
			owners++
		}
	}
	if owners != 1 {
		return f, errMembers
	}
	return f, nil
}

// readMembers: none before the server's first start with them.
func readMembers() (membersFile, error) {
	data, err := os.ReadFile(membersPath())
	if errors.Is(err, os.ErrNotExist) {
		return membersFile{}, nil
	}
	if err != nil {
		return membersFile{}, err
	}
	return parseMembers(data)
}

// beginMembers, at the server's start: the owner gets their ID. A file that's damaged or gone is put back from the daily copy; a damaged one without
// a copy stays, and no device is let in until it's seen to: it may have said that somebody's access is limited.
func beginMembers() {
	defer lockIdentity()()
	good := func(b []byte) bool { _, err := parseMembers(b); return err == nil }
	data, err := os.ReadFile(membersPath())
	switch {
	case err == nil && good(data):
		return
	case err != nil && !errors.Is(err, os.ErrNotExist):
		log.Printf("members: %v", err)
		return
	}
	if old, from := mend(membersPath(), good); old != nil {
		if err == nil {
			tellTrouble("", "The list of who has access to this computer was damaged. It's back from the copy of "+from)
		}
		return
	}
	if err == nil {
		log.Printf("members: %s is damaged and there's no copy of it: no device is let in (docs/hosts.md)", membersPath())
		return
	}
	f := membersFile{[]member{{ID: randomID(memberIDPrefix), Owner: true, Added: time.Now().UnixMilli(), Access: fullAccess}}}
	out, _ := json.MarshalIndent(f, "", "  ")
	if err := writeAside(membersPath(), out); err != nil {
		log.Printf("members: NOT SAVED: %v", err)
	}
}

// full: everything on this computer. Only the very words; a field or a scope this version doesn't know is a limit it can't keep to.
func (m member) full() bool {
	var a struct {
		Scope string `json:"scope"`
	}
	d := json.NewDecoder(bytes.NewReader(m.Access))
	d.DisallowUnknownFields()
	return d.Decode(&a) == nil && a.Scope == scopeHost
}

// of is whose the device is; in two lists at once it's nobody's.
func (f membersFile) of(device string) (m member, ok bool) {
	n := 0
	for _, x := range f.Members {
		if slices.Contains(x.Devices, device) {
			m, n = x, n+1
		}
	}
	if n == 0 {
		return f.owner()
	}
	return m, n == 1
}

func (f membersFile) owner() (member, bool) {
	i := slices.IndexFunc(f.Members, func(m member) bool { return m.Owner })
	if i < 0 {
		return member{}, false
	}
	return f.Members[i], true
}

func membersNow() (membersFile, error) {
	f, err := readMembers()
	if err != nil {
		membersTold.Do(func() { log.Printf("members: %v", err) })
	}
	return f, err
}

// mayAll: the device (deviceRow.ID) is let in. Without the file nobody has ever been limited here.
func mayAll(device string) bool {
	f, err := membersNow()
	if err != nil {
		return false
	}
	if len(f.Members) == 0 {
		return true
	}
	m, ok := f.of(device)
	return ok && m.full()
}

// memberOf is the ID of whose the device is, "" if that isn't known.
func memberOf(device string) string {
	f, _ := membersNow()
	m, ok := f.of(device)
	if !ok {
		return ""
	}
	return m.ID
}

// memberFrom is who asks: from is rpcRequest.from, a device's key or a browser's ID.
func memberFrom(from []byte) string {
	if len(from) == 0 {
		return ""
	}
	return memberOf(callerID(from))
}

func callerID(from []byte) string {
	if d := findDevice(from); d != nil {
		return d.ID
	}
	return string(from)
}

// ownerID is the owner's, "" if that can't be told.
func ownerID() string {
	f, _ := membersNow()
	m, _ := f.owner()
	return m.ID
}

// errLimited is the answer to everything such a device asks.
const errLimited = "This device's access is limited, and this version of Lunokod on the computer can't do that yet. Update Lunokod there"

// signedBy is the body of a call with who sends it, over anything it says of that itself (messageIn.Member). Only the server's word counts.
func signedBy(body json.RawMessage, id string) json.RawMessage {
	b := bytes.TrimSpace(body)
	if len(b) < 2 || b[0] != '{' || b[len(b)-1] != '}' {
		return body
	}
	head := bytes.TrimSpace(b[:len(b)-1])
	out := make([]byte, 0, len(b)+40)
	out = append(out, head...)
	if len(head) > 1 {
		out = append(out, ',')
	}
	return append(append(append(out, `"by_member":`...), mustJSON(id)...), '}') // the last of several counts, in whatever case they are
}

// turnMember is whose words the chat's turn under way goes on from; "" if they're several people's, nobody's, or it isn't known. Caller holds c.mu.
func (c *Chat) turnMember() string {
	id := ""
	for it := range c.backward() {
		if it.Kind == "turn" && it.State != "quiet" || it.Kind == "fresh" {
			break
		}
		if it.Kind != "user" || it.State == "queued" || it.author() != nil {
			continue
		}
		if it.Member == "" || id != "" && id != it.Member {
			return ""
		}
		id = it.Member
	}
	return id
}

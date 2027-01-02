package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// This computer signs in on the relay by email (relay/accounts.go), so that it's clear who is where: `lunokod login`, or the
// app's settings. Nobody is asked for a password: the relay sends a link, and a button behind it lets this
// computer's key in. The devices tied here ask for no email; the relay is told their names, never who may come in: that's
// devices.json's to say. Without an email everything works as before, unless the relay is told to want one.

const computerCtx = "hegemon-computer-v1"

type signInWait struct {
	Mail  string    `json:"mail"`
	Check string    `json:"check"` // the page shows the same number
	Until time.Time `json:"until"`
}

// accountState is what the relay said last, kept in account.json, for the command and the server both.
type accountState struct {
	Mail      string      `json:"mail,omitempty"`
	Computers int         `json:"computers,omitempty"` // signed in with it, this one among them; 0: a relay that doesn't say
	Waiting   *signInWait `json:"waiting,omitempty"`
}

// accountAsk is held while the relay is asked about the email and its word kept: a slow answer from before a change doesn't undo it.
var accountAsk sync.Mutex

func accountPath() string { return filepath.Join(stateDir, "account.json") }

func accountNow() accountState {
	var a accountState
	if data, err := os.ReadFile(accountPath()); err == nil {
		json.Unmarshal(data, &a)
	}
	if a.Waiting != nil && time.Now().After(a.Waiting.Until) {
		a.Waiting = nil
	}
	return a
}

func keepAccount(a accountState) {
	defer lockIdentity()()
	data, _ := json.Marshal(a)
	if old, _ := os.ReadFile(accountPath()); bytes.Equal(old, data) {
		return
	}
	if err := writeAside(accountPath(), data); err != nil {
		log.Printf("account: %v", err)
	}
}

type relayError struct {
	status int
	text   string
}

func (e relayError) Error() string { return e.text }

// askRelay makes one of the computer's own requests, signed with its key.
func askRelay(op string, body, out any) error {
	id, err := loadIdentity()
	if err != nil {
		return err
	}
	var data []byte
	if body != nil {
		data, _ = json.Marshal(body)
	}
	sum := sha256.Sum256(data)
	ctx, cancel := context.WithTimeout(context.Background(), pushClient.Timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "POST", relayHTTP()+"/v1/computer/"+op, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+signToken(id, computerCtx, map[string]any{
		"sum": hex.EncodeToString(sum[:]), "op": op, "exp": time.Now().Add(2 * time.Minute).Unix()}))
	resp, err := pushClient.Do(req)
	if err != nil {
		return fmt.Errorf("Lunokod's server can't be reached: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == 200 {
		return json.NewDecoder(resp.Body).Decode(out)
	}
	var e struct{ Error string }
	json.NewDecoder(resp.Body).Decode(&e)
	return relayError{resp.StatusCode, strings.TrimSpace(fmt.Sprintf("relay %d %s", resp.StatusCode, e.Error))}
}

func refreshAccount() (accountState, error) {
	accountAsk.Lock()
	defer accountAsk.Unlock()
	var a accountState
	if err := askRelay("account", nil, &a); err != nil {
		return accountNow(), err
	}
	keepAccount(a)
	return a, nil
}

// requestSignIn has the letter sent. lang is the letter's.
func requestSignIn(mail, lang string) (accountState, error) {
	accountAsk.Lock()
	defer accountAsk.Unlock()
	var a accountState
	err := askRelay("signin", map[string]string{"mail": mail, "lang": lang, "name": conf().MacName, "kind": computerKind}, &a)
	var re relayError
	if errors.As(err, &re) {
		switch re.status {
		case http.StatusBadRequest:
			return a, errors.New("That isn't an email address")
		case http.StatusTooManyRequests:
			return a, errors.New("Too many letters for now. Try again in a while")
		case http.StatusServiceUnavailable, http.StatusNotFound:
			return a, errors.New("Lunokod's server can't send letters yet")
		case http.StatusBadGateway:
			return a, errors.New("The letter wasn't sent. Check the address and try again")
		}
	}
	if err != nil {
		return a, err
	}
	keepAccount(a)
	return a, nil
}

func signOut() error {
	accountAsk.Lock()
	defer accountAsk.Unlock()
	var a accountState
	if err := askRelay("signout", nil, &a); err != nil {
		return err
	}
	keepAccount(a)
	return nil
}

// eraseMail has the relay delete the email whole, with all its computers. mail is the one that was confirmed.
func eraseMail(mail string) error {
	accountAsk.Lock()
	defer accountAsk.Unlock()
	var a accountState
	err := askRelay("erase", map[string]string{"mail": mail}, &a)
	var re relayError
	if errors.As(err, &re) {
		switch re.status {
		case http.StatusConflict:
			var now accountState
			if askRelay("account", nil, &now) == nil {
				keepAccount(now)
			}
			return errors.New("This computer isn't signed in with that email any more, so nothing was deleted")
		case http.StatusNotFound:
			return errors.New("Lunokod's server can't delete an email yet")
		case http.StatusTooManyRequests:
			return errors.New("Too many requests for now, nothing was deleted. Try again in a minute")
		}
		return errors.New("Lunokod's server couldn't delete the email, it's still there. Try again later")
	}
	if err != nil {
		return err
	}
	keepAccount(a)
	log.Print("account: the email is deleted from the relay")
	return nil
}

var accountLook atomic.Int64 // when the app last had it asked anew, unix seconds

// accountSoon asks the relay again while somebody looks at the email or the devices, once a minute at most: another computer may have deleted it.
func accountSoon() {
	at, now := accountLook.Load(), time.Now().Unix()
	if now-at < 60 || accountNow().Mail == "" || !accountLook.CompareAndSwap(at, now) {
		return
	}
	go refreshAccount()
}

// ---- what the relay is told of the devices ----

type deviceNote struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Kind     string    `json:"kind,omitempty"`
	Added    time.Time `json:"added,omitzero"`
	LastSeen time.Time `json:"last_seen,omitzero"`
}

func deviceNotes(ds []pairedDevice) []deviceNote {
	out := []deviceNote{}
	for _, d := range ds {
		out = append(out, deviceNote{d.ID, d.Name, d.Kind, d.AddedAt, d.LastSeen})
	}
	return out
}

// watchDevices looks at the list every other second, whoever changed it, the app or `lunokod devices revoke`: a device taken off
// it loses its connection, and the relay hears of a change. Also waits for the button behind the letter's link.
func watchDevices() {
	var told string // what the relay knows
	var at, asked time.Time
	var file, members time.Time
	were := loadDevices()
	for ; ; time.Sleep(2 * time.Second) {
		if fi, err := os.Stat(devicesPath()); err == nil && !fi.ModTime().Equal(file) {
			file = fi.ModTime()
			dropGone()
			now := loadDevices()
			go clearRevoked(were, now)
			were = now
		}
		if fi, err := os.Stat(membersPath()); err == nil && !fi.ModTime().Equal(members) {
			members = fi.ModTime()
			dropGone()
		}
		a := accountNow()
		if a.Waiting != nil || time.Since(asked) > time.Hour { // deleted from another computer, or the file is lost
			if n, err := refreshAccount(); err == nil {
				if a.Mail == "" && n.Mail != "" {
					log.Print("account: signed in")
				} else if a.Mail != "" && n.Mail == "" {
					log.Print("account: the relay doesn't have the email any more")
				}
				a, asked = n, time.Now()
			} else if time.Since(asked) > time.Hour {
				asked = time.Now().Add(-time.Hour + time.Minute) // again in a minute
			}
		}
		if a.Mail == "" {
			told = ""
			continue
		}
		ds := loadDevices()
		key := a.Mail + "\n" + conf().MacName
		for _, d := range ds {
			key += "\n" + d.ID + " " + d.Kind + " " + d.Name
		}
		if key == told && time.Since(at) < 6*time.Hour || time.Since(at) < 10*time.Second {
			continue
		}
		at = time.Now()
		var n accountState
		if err := askRelay("devices", map[string]any{"name": conf().MacName, "kind": computerKind, "devices": deviceNotes(ds)}, &n); err != nil {
			log.Printf("account: the devices' list: %v", err)
			continue
		}
		told = key
	}
}

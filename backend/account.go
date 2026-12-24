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
	"time"
)

// This computer signs in on the relay by email (relay/accounts.go), so that it's clear who is where: `hegemon login`, or the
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
	Mail    string      `json:"mail,omitempty"`
	Waiting *signInWait `json:"waiting,omitempty"`
}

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

// writeAside replaces a file of ours whole; only the user reads it.
func writeAside(path string, data []byte) error {
	if err := os.WriteFile(path+".tmp", data, 0o600); err != nil {
		return err
	}
	return os.Rename(path+".tmp", path)
}

type relayError struct {
	status int
	text   string
}

func (e relayError) Error() string { return e.text }

// askRelay makes one of the computer's own requests, signed with its key.
func askRelay(op string, body, out any) error {
	return askRelayFor(pushClient.Timeout, op, body, out)
}

// askRelayFor gives up after that long.
func askRelayFor(wait time.Duration, op string, body, out any) error {
	id, err := loadIdentity()
	if err != nil {
		return err
	}
	var data []byte
	if body != nil {
		data, _ = json.Marshal(body)
	}
	sum := sha256.Sum256(data)
	ctx, cancel := context.WithTimeout(context.Background(), wait)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "POST", relayHTTP()+"/v1/computer/"+op, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+signToken(id, computerCtx, map[string]any{
		"sum": hex.EncodeToString(sum[:]), "op": op, "exp": time.Now().Add(2 * time.Minute).Unix()}))
	resp, err := pushClient.Do(req)
	if err != nil {
		return fmt.Errorf("Hegemon's server can't be reached: %w", err)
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
	var a accountState
	if err := askRelay("account", nil, &a); err != nil {
		return accountNow(), err
	}
	keepAccount(a)
	return a, nil
}

// requestSignIn has the letter sent. lang is the letter's.
func requestSignIn(mail, lang string) (accountState, error) {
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
			return a, errors.New("Hegemon's server can't send letters yet")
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
	var a accountState
	if err := askRelay("signout", nil, &a); err != nil {
		return err
	}
	keepAccount(a)
	return nil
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

// watchDevices looks at the list every other second, whoever changed it, the app or `hegemon devices revoke`: a device taken off
// it loses its connection, and the relay hears of a change. Also waits for the button behind the letter's link.
func watchDevices() {
	var told string // what the relay knows
	var at, asked time.Time
	var file time.Time
	for ; ; time.Sleep(2 * time.Second) {
		if fi, err := os.Stat(devicesPath()); err == nil && !fi.ModTime().Equal(file) {
			file = fi.ModTime()
			dropGone()
		}
		a := accountNow()
		if a.Waiting != nil || time.Since(asked) > 6*time.Hour { // signed out elsewhere, or the file is lost
			if n, err := refreshAccount(); err == nil {
				if a.Mail == "" && n.Mail != "" {
					log.Print("account: signed in")
				}
				a, asked = n, time.Now()
			} else if time.Since(asked) > 6*time.Hour {
				asked = time.Now().Add(-6*time.Hour + time.Minute) // again in a minute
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

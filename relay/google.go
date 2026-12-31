package main

import (
	"bytes"
	"cmp"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Notifications for Android, through Firebase Cloud Messaging (docs/android.md, Notifications). As Apple's (push.go), but there's no general text
// in them that the system would show: the app is woken, opens the box and shows what's in it, or a general text of its own.
//
// Google has a second way of sending, not final yet, that is just like Apple's. When it is, message is the one place here that changes.

var googleTokenRe = regexp.MustCompile(`^[A-Za-z0-9_:-]{32,1000}$`)

type google struct {
	key     *rsa.PrivateKey
	keyID   string
	email   string // the service account
	project string
	signIn  string // where a signed word is changed for a token
	host    string
	client  *http.Client

	mu    sync.Mutex
	token string
	until time.Time
}

// loadGoogle takes the service account's key from the environment: GOOGLE_PUSH_KEY, the JSON file that Firebase gives, in base64. nil without it.
// GOOGLE_PUSH_HOST is for a pretend Google (tools/fake-google.py); the file itself says where to sign in.
func loadGoogle() (*google, error) {
	k64 := os.Getenv("GOOGLE_PUSH_KEY")
	if k64 == "" {
		return nil, nil
	}
	raw, err := base64.StdEncoding.DecodeString(k64)
	if err != nil {
		return nil, errors.New("GOOGLE_PUSH_KEY isn't base64")
	}
	return newGoogle(raw, os.Getenv("GOOGLE_PUSH_HOST"))
}

func newGoogle(account []byte, host string) (*google, error) {
	var a struct {
		Type     string `json:"type"`
		Project  string `json:"project_id"`
		KeyID    string `json:"private_key_id"`
		Key      string `json:"private_key"`
		Email    string `json:"client_email"`
		TokenURI string `json:"token_uri"`
	}
	if json.Unmarshal(account, &a) != nil || a.Type != "service_account" || a.Project == "" || a.Email == "" {
		return nil, errors.New("GOOGLE_PUSH_KEY isn't a service account's file")
	}
	blk, _ := pem.Decode([]byte(a.Key))
	if blk == nil {
		return nil, errors.New("GOOGLE_PUSH_KEY has no key in it")
	}
	k, err := x509.ParsePKCS8PrivateKey(blk.Bytes)
	if err != nil {
		return nil, errors.New("GOOGLE_PUSH_KEY: its key can't be read")
	}
	rk, ok := k.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("GOOGLE_PUSH_KEY: its key isn't an RSA key")
	}
	return &google{key: rk, keyID: a.KeyID, email: a.Email, project: a.Project, client: &http.Client{Timeout: 20 * time.Second},
		signIn: cmp.Or(a.TokenURI, "https://oauth2.googleapis.com/token"), host: cmp.Or(host, "https://fcm.googleapis.com")}, nil
}

// access is a token for sending; Google gives one for an hour.
func (g *google) access() (string, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.token != "" && time.Now().Before(g.until) {
		return g.token, nil
	}
	enc, now := base64.RawURLEncoding, time.Now()
	head, _ := json.Marshal(map[string]string{"alg": "RS256", "typ": "JWT", "kid": g.keyID})
	claims, _ := json.Marshal(map[string]any{"iss": g.email, "aud": g.signIn, "scope": "https://www.googleapis.com/auth/firebase.messaging",
		"iat": now.Unix(), "exp": now.Add(time.Hour).Unix()})
	unsigned := enc.EncodeToString(head) + "." + enc.EncodeToString(claims)
	sum := sha256.Sum256([]byte(unsigned))
	sig, err := rsa.SignPKCS1v15(rand.Reader, g.key, crypto.SHA256, sum[:])
	if err != nil {
		return "", err
	}
	resp, err := g.client.PostForm(g.signIn, url.Values{"grant_type": {"urn:ietf:params:oauth:grant-type:jwt-bearer"},
		"assertion": {unsigned + "." + enc.EncodeToString(sig)}})
	if err != nil {
		return "", errors.New("Google can't be reached")
	}
	defer resp.Body.Close()
	var t struct {
		Token string `json:"access_token"`
		For   int    `json:"expires_in"`
		Error string `json:"error"`
	}
	json.NewDecoder(resp.Body).Decode(&t)
	if resp.StatusCode != 200 || t.Token == "" {
		return "", fmt.Errorf("signing in to Google: %d %s", resp.StatusCode, t.Error)
	}
	g.token, g.until = t.Token, now.Add(time.Duration(t.For)*time.Second-5*time.Minute)
	return g.token, nil
}

// message is what Google gets. All of it is data, so the app itself shows it, also when it wasn't running. Neither Google's collapse_key is in it
// (it keeps four for a phone and slows down a sender) nor any words.
func (g *google) message(mac string, m pushRequest) []byte {
	data := map[string]string{"mac": mac, "box": base64.StdEncoding.EncodeToString(m.Box)}
	if m.Collapse != "" {
		data["collapse"] = m.Collapse
	}
	priority := "HIGH" // it wakes a sleeping phone
	if m.Quiet {
		data["quiet"], priority = "1", "NORMAL"
	}
	b, _ := json.Marshal(map[string]any{"message": map[string]any{"token": m.To, "data": data, "android": map[string]string{"priority": priority}}})
	return b
}

func (g *google) send(mac string, m pushRequest) (gone bool, err error) {
	token, err := g.access()
	if err != nil {
		return false, err
	}
	req, err := http.NewRequest("POST", g.host+"/v1/projects/"+url.PathEscape(g.project)+"/messages:send", bytes.NewReader(g.message(mac, m)))
	if err != nil {
		return false, errors.New("bad address of Google")
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := g.client.Do(req)
	if err != nil {
		return false, errors.New("Google can't be reached")
	}
	defer resp.Body.Close()
	if resp.StatusCode == 200 {
		return false, nil
	}
	var e struct {
		Error struct {
			Status  string
			Details []struct {
				Code   string `json:"errorCode"`
				Fields []struct {
					Field string
				} `json:"fieldViolations"`
			}
		}
	}
	json.NewDecoder(resp.Body).Decode(&e)
	why, badAddress := e.Error.Status, false
	for _, d := range e.Error.Details {
		why = cmp.Or(d.Code, why)
		for _, f := range d.Fields {
			badAddress = badAddress || f.Field == "message.token"
		}
	}
	if resp.StatusCode == http.StatusUnauthorized { // the token was taken back
		g.mu.Lock()
		if g.token == token {
			g.token = ""
		}
		g.mu.Unlock()
	}
	// The app was removed, or hasn't been opened for 270 days; the address is another Firebase project's; it's none at all.
	gone = why == "UNREGISTERED" || why == "SENDER_ID_MISMATCH" || badAddress
	return gone, fmt.Errorf("google %d %s", resp.StatusCode, strings.ToValidUTF8(why, ""))
}

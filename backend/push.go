package main

import (
	"bytes"
	"cmp"
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Push notifications: the Mac sends them to Apple (APNs) itself, with the team's APNs key
// (~/.config/hegemon/AuthKey_<key id>.p8, or `apns_key` in the config), to each paired phone that
// gave its device token (POST /api/push). The relay isn't involved. The text is a plain preview
// (the user chose it): the project name and the start of the answer or the question.

const apnsTopic = "ai.semenov.hegemon"

type apnsSender struct {
	key    *ecdsa.PrivateKey
	keyID  string
	team   string
	client *http.Client

	mu     sync.Mutex
	jwt    string
	jwtAge time.Time
}

var (
	apnsMu    sync.Mutex
	apns      *apnsSender
	apnsTried time.Time
	apnsErr   string
)

// pushSender is nil while there's no key or team; it looks again every minute, so a key put
// in place later works without a restart.
func pushSender() *apnsSender {
	apnsMu.Lock()
	defer apnsMu.Unlock()
	if apns != nil || time.Since(apnsTried) < time.Minute {
		return apns
	}
	apnsTried = time.Now()
	s, err := loadAPNs()
	if err != nil {
		if err.Error() != apnsErr {
			apnsErr = err.Error()
			log.Printf("push: off (%v)", err)
		}
		return nil
	}
	log.Printf("push: on (key %s, team %s)", s.keyID, s.team)
	apns = s
	return apns
}

func loadAPNs() (*apnsSender, error) {
	c := conf()
	path := expandHome(c.APNsKey)
	if path == "" {
		m, _ := filepath.Glob(filepath.Join(filepath.Dir(configPath()), "AuthKey_*.p8"))
		if len(m) == 0 {
			return nil, errors.New("no APNs key: put AuthKey_<id>.p8 in " + filepath.Dir(configPath()))
		}
		path = m[0]
	}
	keyID := c.APNsKeyID
	if keyID == "" {
		keyID = strings.TrimSuffix(strings.TrimPrefix(filepath.Base(path), "AuthKey_"), ".p8")
	}
	if c.APNsTeam == "" {
		return nil, errors.New("no apns_team in " + configPath())
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	blk, _ := pem.Decode(raw)
	if blk == nil {
		return nil, fmt.Errorf("%s isn't a PEM key", path)
	}
	k, err := x509.ParsePKCS8PrivateKey(blk.Bytes)
	if err != nil {
		return nil, err
	}
	ek, ok := k.(*ecdsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("%s isn't an EC key", path)
	}
	return &apnsSender{key: ek, keyID: keyID, team: c.APNsTeam, client: &http.Client{Timeout: 20 * time.Second}}, nil
}

// token is the provider JWT; Apple wants it renewed between 20 and 60 minutes.
func (s *apnsSender) token() (string, error) {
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

type pushNote struct {
	Chat  string
	Title string
	Body  string
	// The same for a phone whose app is in Russian; "": no different.
	TitleRu, BodyRu string
	Task            string // a tap opens it in the chat's list
	Quiet           bool   // no sound
}

// send delivers to one device; gone is true when Apple says the token is no longer valid.
func (s *apnsSender) send(token, env string, n pushNote) (gone bool, err error) {
	host := "https://api.push.apple.com"
	if env == "sandbox" {
		host = "https://api.sandbox.push.apple.com"
	}
	alert := map[string]string{"title": n.Title, "body": n.Body}
	aps := map[string]any{"alert": alert, "thread-id": n.Chat}
	if !n.Quiet {
		aps["sound"] = "default"
	}
	body := map[string]any{"aps": aps, "chat": n.Chat}
	collapse := n.Chat
	if n.Task != "" {
		body["task"], collapse = n.Task, n.Task // each task's own: one mustn't replace another's
	}
	payload, _ := json.Marshal(body)
	jwt, err := s.token()
	if err != nil {
		return false, err
	}
	req, _ := http.NewRequest("POST", host+"/3/device/"+token, bytes.NewReader(payload))
	req.Header.Set("authorization", "bearer "+jwt)
	req.Header.Set("apns-topic", apnsTopic)
	req.Header.Set("apns-push-type", "alert")
	req.Header.Set("apns-priority", "10")
	if collapse != "" {
		req.Header.Set("apns-collapse-id", clip(collapse, 60))
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == 200 {
		return false, nil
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
	gone = resp.StatusCode == 410 || e.Reason == "BadDeviceToken" || e.Reason == "Unregistered" || e.Reason == "DeviceTokenNotForTopic"
	return gone, fmt.Errorf("apns %d %s", resp.StatusCode, e.Reason)
}

// in is the note in the phone's language.
func (n pushNote) in(lang string) pushNote {
	if lang == "ru" {
		n.Title, n.Body = cmp.Or(n.TitleRu, n.Title), cmp.Or(n.BodyRu, n.Body)
	}
	return n
}

var onNotify func(pushNote) // the live comparison of agents looks at what would be sent (parity_live_test.go)

// notify sends to every phone with a token, in the background.
func notify(n pushNote) {
	if onNotify != nil {
		onNotify(n)
	}
	s := pushSender()
	if s == nil {
		return
	}
	n.Body, n.BodyRu = clip(n.Body, 300), clip(n.BodyRu, 300)
	go func() {
		for _, d := range loadDevices() {
			if d.PushToken == "" {
				continue
			}
			gone, err := s.send(d.PushToken, d.PushEnv, n.in(d.PushLang))
			if err != nil {
				log.Printf("push to %s: %v", d.Name, err)
			} else if os.Getenv("TOWER_DEBUG") != "" {
				log.Printf("push to %s: %q", d.Name, n.Body)
			}
			if gone {
				setPushToken(d.Key, "", "", "")
			}
		}
	}()
}

// setPushToken records a phone's device token ("" turns pushes off for it).
func setPushToken(pub []byte, token, env, lang string) {
	idMu.Lock()
	defer idMu.Unlock()
	ds := loadDevices()
	for i := range ds {
		if bytes.Equal(ds[i].Key, pub) {
			if ds[i].PushToken == token && ds[i].PushEnv == env && ds[i].PushLang == lang {
				return
			}
			ds[i].PushToken, ds[i].PushEnv, ds[i].PushLang = token, env, lang
			saveDevices(ds)
			log.Printf("push: %s token %s", ds[i].Name, map[bool]string{true: "set", false: "cleared"}[token != ""])
		}
	}
}

// ---- what a chat says ----

// The chat's lock is held in these; notify itself doesn't block.

// notifyStopped: the agent's program went away in the middle of an answer; short is msg without the details.
// A task goes on by itself (autoLoop), and a compact the app began is nobody's answer.
func (c *Chat) notifyStopped(msg, short string) {
	if !c.isRoom() && c.compacting == nil {
		notifyIf(true, pushNote{Chat: c.meta.ID, Title: c.name(), TitleRu: c.nameRu(), Body: msg, BodyRu: russian(msg)}, short)
	}
}

func (c *Chat) notifyAnswer(turn *Item) {
	if turn.Error == agDied {
		c.notifyStopped(agDied, agDied)
		return
	}
	body, short, asks := "", "The answer is ready", false
	if turn.Error != "" {
		body, short = "Error: "+turn.Error, "An error"
	} else {
		if _, replies := splitReplies(c.lastAnswer()); len(replies) > 0 {
			short, asks = agentName(c.meta.Engine)+" has a question", true
		}
		body = pushPreview(c.lastAnswer())
		if body == "" {
			body = "Done"
		}
	}
	ru := body // Claude's own words stay as they are
	if turn.Error != "" || body == "Done" {
		ru = russian(body)
	}
	if turn.Until > 0 { // a used-up limit: when it's back
		t := time.Unix(turn.Until, 0)
		body, ru = body+". It resets "+t.Format("Jan 2, 15:04"), ru+". Обновится "+ruMoment(t)
	}
	notifyIf(asks, pushNote{Chat: c.meta.ID, Title: c.name(), TitleRu: c.nameRu(), Body: body, BodyRu: ru}, short)
}

// notifyIf sends what the settings let through. asks: the agent can't go on without the user (a
// question, also one at the end of an answer, or it stopped); else it's an answer. short is said
// instead of the text when the user wants none on the lock screen.
func notifyIf(asks bool, n pushNote, short string) {
	s := settings()
	if !(asks && s.PushWaiting || !asks && s.PushAnswers) {
		return
	}
	if !s.PushText {
		n.Body, n.BodyRu = short, russian(short)
	}
	notify(n)
}

func notifyWaiting(c *Chat, it *Item) {
	text := strings.TrimSpace(it.Text)
	body := titled{text, russian(text)}
	if body.en == "" {
		body = toolActivity(it.Tool, it.Input)
		if cp := *it; it.Tool == "Bash" {
			// A name made up from the command mustn't stand for what is being allowed.
			if cp.Kind = "tool"; titleOf(&cp).en != "" {
				body = titled{"Run a command", ruTitle("Run a command")}
			}
		}
	}
	notifyIf(true, pushNote{Chat: c.meta.ID, Title: c.name(), TitleRu: c.nameRu(),
		Body: "Waiting for you: " + body.en, BodyRu: "Ждёт вас: " + body.ru}, "Waiting for you")
}

// lastAnswer is the last text of the main conversation since the last user message.
func (c *Chat) lastAnswer() string {
	for i := len(c.items) - 1; i >= 0; i-- {
		it := c.items[i]
		if it.Kind == "user" {
			break
		}
		if it.Kind == "text" && it.Parent == "" && strings.TrimSpace(it.Text) != "" {
			return it.Text
		}
	}
	return ""
}

var (
	mdLink   = regexp.MustCompile(`!?\[([^\]]*)\]\([^)]*\)`)
	mdMarks  = regexp.MustCompile("\\*\\*|__|`")
	mdPrefix = regexp.MustCompile(`^(#{1,6}\s+|>\s?|[-*+]\s+)`)
)

// pushPreview turns Markdown into a few plain lines for the lock screen.
func pushPreview(md string) string {
	md, _ = splitReplies(md)
	var out []string
	inCode := false
	for _, l := range strings.Split(md, "\n") {
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, "```") {
			inCode = !inCode
			continue
		}
		if t == "" || strings.HasPrefix(t, "|") || strings.Trim(t, "-*_ ") == "" {
			continue
		}
		if !inCode {
			bullet := strings.HasPrefix(t, "- ") || strings.HasPrefix(t, "* ") || strings.HasPrefix(t, "+ ")
			t = mdPrefix.ReplaceAllString(t, "")
			t = mdLink.ReplaceAllString(t, "$1")
			t = mdMarks.ReplaceAllString(t, "")
			if bullet {
				t = "• " + t
			}
		}
		out = append(out, t)
		if len(out) >= 6 {
			break
		}
	}
	return strings.Join(out, "\n")
}

// pushTest: `tower push-test [text]` sends one notification and waits for Apple's answers.
func pushTest(text string) error {
	s := pushSender()
	if s == nil {
		return errors.New("push is off; see the log line above")
	}
	if text == "" {
		text = "A test from " + conf().MacName
	}
	sent := 0
	for _, d := range loadDevices() {
		if d.PushToken == "" {
			fmt.Printf("%s: no token yet (open Hegemon on it and allow notifications)\n", d.Name)
			continue
		}
		if _, err := s.send(d.PushToken, d.PushEnv, pushNote{Title: "Hegemon", Body: text}); err != nil {
			fmt.Printf("%s: %v\n", d.Name, err)
			continue
		}
		fmt.Printf("✓ %s (%s)\n", d.Name, d.PushEnv)
		sent++
	}
	if sent == 0 {
		return errors.New("nothing sent")
	}
	return nil
}

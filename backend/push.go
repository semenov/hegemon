package main

import (
	"bytes"
	"cmp"
	"crypto/ecdh"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"golang.org/x/crypto/chacha20poly1305"
	"golang.org/x/crypto/hkdf"
)

// Push notifications: Apple and Google take them only with our keys, which are on the relay (relay/push.go). Here a note is
// encrypted for the phone, signed with this computer's key and posted to the relay, for each paired phone that gave its
// address (POST /api/push). The phone decrypts it before it's shown (ios/LunokodNotify, Notes.kt in android/); if it can't, it shows
// a general text. The relay learns that a phone gets a notification, and how long it is, not what it's about.

const pushCtx = "hegemon-push-v1" // in the key's derivation and before what is signed

// pushKey is what a phone's notes are encrypted with: from the keys pairing left on both sides (ios/Shared/PushBox.swift).
func pushKey(id *identity, phoneKey []byte) ([]byte, error) {
	pk, err := ecdh.X25519().NewPublicKey(phoneKey)
	if err != nil {
		return nil, err
	}
	shared, err := id.dhPrivate().ECDH(pk)
	if err != nil {
		return nil, err
	}
	k := make([]byte, chacha20poly1305.KeySize)
	_, err = io.ReadFull(hkdf.New(sha256.New, shared, nil, []byte(pushCtx)), k)
	return k, err
}

// pushBox is the note as only that phone reads it: nonce ‖ ciphertext ‖ tag, bound to this computer's ID.
func pushBox(key []byte, macID string, n pushNote, g *Glance) ([]byte, error) {
	m := n.fields()
	plain := mustJSON(m)
	if len(n.pic) > 0 && len(plain)+len(n.pic)+100 <= maxBoxPlain { // the words and the buttons go first
		m["pic"] = n.pic
		plain = mustJSON(m)
	}
	if len(plain) > maxBoxPlain { // answers as long as that aren't for buttons
		delete(m, "picks")
		if n.Do == doPick {
			m["do"] = doSay
		}
		plain = mustJSON(m)
	}
	for most := 200; len(plain) > maxBoxPlain && most > 0; most -= 50 {
		m["body"] = clip(n.Body, most)
		plain = mustJSON(m)
	}
	if g != nil {
		if b := g.fit(maxBoxPlain - len(plain) - 20); len(plain)+len(b)+20 <= maxBoxPlain {
			m["glance"] = json.RawMessage(b)
			plain = mustJSON(m)
		}
	}
	return sealBox(key, macID, plain)
}

// fields are what an app is told of a note.
func (n pushNote) fields() map[string]any {
	m := map[string]any{"title": clip(n.Title, 100), "body": clip(n.Body, 300), "chat": n.Chat, "task": n.Task}
	if n.Entry != "" {
		m["entry"] = n.Entry
	}
	if n.Done {
		m["done"] = "1"
	}
	if n.Do != "" {
		m["do"], m["to"], m["agent"] = n.Do, n.To, engineName(n.Agent)
		if len(n.Picks) > 0 {
			m["picks"] = n.Picks
		}
	}
	return m
}

// maxBoxPlain: the relay takes 2625 bytes (maxPushBox there), the seal is 28.
const maxBoxPlain = 2560

func sealBox(key []byte, macID string, plain []byte) ([]byte, error) {
	aead, err := chacha20poly1305.New(key)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, aead.NonceSize())
	rand.Read(nonce)
	return aead.Seal(nonce, nonce, plain, []byte(macID)), nil
}

// pushCollapse: a later note of the same chat, or task, replaces the one before on the screen. Said so
// that the relay and Apple don't learn which chat.
func pushCollapse(key []byte, n pushNote) string {
	of := n.about() // each task's own: one mustn't replace another's
	if of == "" {
		return ""
	}
	m := hmac.New(sha256.New, key)
	m.Write([]byte(of))
	return hex.EncodeToString(m.Sum(nil)[:16])
}

type pushNote struct {
	Chat  string
	Title string
	Body  string
	// The same for a phone whose app is in Russian; "": no different.
	TitleRu, BodyRu string
	Task            string // a tap opens it in the chat's list
	Quiet           bool   // no sound
	Done            bool   // an answer nobody has to do anything about: Android lets one silence these apart from the questions
	Entry           string // of the inbox: a tap opens that (inbox.go)
	// How it's answered without the app (note_answer.go); "": only a tap.
	Do, To string
	Picks  []string
	Shots  *noteShots      // its picture (question_pictures.go)
	pic    json.RawMessage // where it lies, for one phone
	Agent  string          // whose engine the answer goes to: the phone sends words only to one its user has agreed to
}

var pushClient = &http.Client{Timeout: 30 * time.Second}

// sendPush hands a note for one phone to the relay. gone: Apple or Google says the phone's address is no longer valid;
// again: it may work a little later.
func sendPush(d pairedDevice, n pushNote) (gone, again bool, err error) {
	if !mayAll(d.ID) { // limited since the note was made
		return false, false, errors.New(errLimited)
	}
	id, err := loadIdentity()
	if err != nil {
		return false, false, err
	}
	key, err := pushKey(id, d.Key)
	if err != nil {
		return false, false, err
	}
	var g *Glance
	if slices.Contains(d.Can, canGlance) {
		now := glanceNow(d.PushLang)
		g = &now
	}
	box, err := pushBox(key, id.macID(), n.in(d.PushLang), g)
	if err != nil {
		return false, false, err
	}
	gone, again, err = postPush(id, map[string]any{"kind": cmp.Or(d.PushKind, "apple"), "env": d.PushEnv, "to": d.PushToken,
		"box": box, "collapse": pushCollapse(key, n), "quiet": n.Quiet, "lang": d.PushLang})
	if err == nil && g != nil {
		widgetTold(d.ID, *g)
	}
	return gone, again, err
}

// postPush hands the relay a signed request (relay/push.go).
func postPush(id *identity, m map[string]any) (gone, again bool, err error) {
	body, _ := json.Marshal(m)
	sum := sha256.Sum256(body)
	req, err := http.NewRequest("POST", relayHTTP()+"/v1/push", bytes.NewReader(body))
	if err != nil {
		return false, false, err
	}
	req.Header.Set("Authorization", "Bearer "+signToken(id, pushCtx, map[string]any{
		"sum": hex.EncodeToString(sum[:]), "exp": time.Now().Add(2 * time.Minute).Unix()}))
	resp, err := pushClient.Do(req)
	if err != nil {
		return false, true, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == 200 {
		return false, false, nil
	}
	var e struct{ Error string }
	json.NewDecoder(resp.Body).Decode(&e)
	return resp.StatusCode == http.StatusGone, resp.StatusCode >= 500, fmt.Errorf("relay %d %s", resp.StatusCode, e.Error)
}

// The relay restarts on a deploy, the network comes back after sleep. A note that did arrive is replaced by its repeat.
var pushAgain = []time.Duration{2 * time.Second, 10 * time.Second, 30 * time.Second}

func pushTo(d pairedDevice, n pushNote) {
	if d.can(canNotePicture) {
		n.pic = n.Shots.pass()
	}
	for try := 0; ; try++ {
		gone, again, err := sendPush(d, n)
		if err == nil {
			if os.Getenv("LUNOKOD_DEBUG") != "" {
				log.Printf("push to %s: %q", d.Name, n.Body)
			}
			return
		}
		log.Printf("push to %s: %v", d.Name, err)
		if gone {
			dropPushToken(d.Key, d.PushToken)
		}
		if !again || try >= len(pushAgain) {
			return
		}
		time.Sleep(pushAgain[try])
	}
}

// in is the note in the phone's language.
func (n pushNote) in(lang string) pushNote {
	n.Title, n.Body = ownIn(lang, n.Title, n.TitleRu), ownIn(lang, n.Body, n.BodyRu)
	return n
}

var onNotify atomic.Pointer[func(pushNote)] // the live comparison of agents looks at what would be sent (parity_live_test.go)

// notify sends to every phone with a token, in the background, and to the apps that listen for them (notes_open.go).
func notify(n pushNote) {
	if f := onNotify.Load(); f != nil {
		(*f)(n)
	}
	n.Body, n.BodyRu = keysNamed(n.Body), keysNamed(n.BodyRu)
	keepNoted(n)
	for _, d := range loadDevices() {
		if d.PushToken != "" && mayAll(d.ID) && !holds(d, n) {
			go pushTo(d, n)
		}
	}
}

// dropPushToken forgets an address that is no longer valid, unless the phone gave another meanwhile.
func dropPushToken(pub []byte, token string) {
	if d := findDevice(pub); d != nil && d.PushToken == token {
		setPushToken(pub, "", "", "", "")
	}
}

// setPushToken records a phone's address, Apple's device token or Google's ("" turns pushes off for it).
func setPushToken(pub []byte, kind, token, env, lang string) {
	defer lockIdentity()()
	ds := loadDevices()
	for i := range ds {
		if bytes.Equal(ds[i].Key, pub) {
			if ds[i].PushKind == kind && ds[i].PushToken == token && ds[i].PushEnv == env && ds[i].PushLang == lang {
				return
			}
			ds[i].PushKind, ds[i].PushToken, ds[i].PushEnv, ds[i].PushLang = kind, token, env, lang
			saveDevices(ds)
			log.Printf("push: %s token %s", ds[i].Name, map[bool]string{true: "set", false: "cleared"}[token != ""])
		}
	}
}

// ---- what a chat says ----

// The chat's lock is held in these; notify itself doesn't block.

// notifyStopped: the agent's program went away in the middle of an answer; short is msg without the details.
// A task goes on by itself (autoLoop), and a compact the app began is nobody's answer.
func (c *Chat) notifyStopped(msg string) {
	if !c.isRoom() && c.compacting == nil && !c.newsVeiled() {
		notifyIf(true, pushNote{Chat: c.meta.ID, Title: c.name(), TitleRu: c.nameRu(), Body: msg, BodyRu: russian(msg)})
	}
}

func (c *Chat) notifyAnswer(turn *Item) {
	if turn.Error == agDied {
		c.notifyStopped(agDied)
		return
	}
	if turn.GoesOn > 0 && c.wentOn && time.Until(time.Unix(turn.GoesOn, 0)) < time.Hour { // told the first time; it only looks again
		return
	}
	if turn.Thread != "" {
		c.notifyComment(turn.Thread)
		return
	}
	entry := ""
	var shots *noteShots
	body, asks := "", turn.Error != ""
	var replies []string
	if turn.Error != "" {
		why, _ := payless(turn.Error)
		body = "Error: " + why
	} else {
		if _, replies = splitReplies(c.lastAnswer()); len(replies) > 0 && c.lastAnswerItem().Settled == "" {
			asks = true
			for _, q := range c.meta.Questions {
				if q.ID == c.lastAnswerItem().ID || q.Msg == c.lastAnswerItem().ID {
					entry = questionEntry(c.meta.ID, q.ID)
					shots = &noteShots{folder: c.meta.ID, list: q.pictures(), text: c.lastAnswer(), dir: c.projectDir()}
				}
			}
		}
		if !asks && c.askedKeySince(turn.TS.UnixMilli()-turn.DurationMS-2000) { // its card has told the phones (secret_cards.go)
			return
		}
		body = pushPreview(c.lastAnswer())
		if body == "" {
			body = "Done"
			if n := len(c.items); n > 1 && c.items[n-2].Kind == "notice" && c.items[n-2].Text == nothingToAdd {
				body = nothingToAdd
			}
		}
	}
	ru := body // Claude's own words stay as they are
	if turn.Error != "" || body == "Done" || body == nothingToAdd {
		ru = russian(body)
	}
	if turn.GoesOn > 0 {
		t := time.Unix(turn.GoesOn, 0)
		body, ru = body+". It goes on by itself "+t.Format("Jan 2, 15:04"), ru+". Продолжу сам "+ruMoment(t)
	} else if turn.Until > 0 { // a used-up limit: when it's back
		t := time.Unix(turn.Until, 0)
		body, ru = body+". It resets "+t.Format("Jan 2, 15:04"), ru+". Обновится "+ruMoment(t)
	}
	n := pushNote{Chat: c.meta.ID, Title: c.name(), TitleRu: c.nameRu(), Body: body, BodyRu: ru, Entry: entry, Agent: c.meta.Engine, Shots: shots}
	if entry != "" {
		n.asks(doPick, entry, replies)
	} else if turn.Error == "" {
		n.asks(doSay, answerTo("c", c.meta.ID), nil)
	}
	notifyIf(asks, n)
}

// notifyComment: the agent has answered under a question; a quiet one, as in a talk about a task.
func (c *Chat) notifyComment(root string) {
	if root == quietThread {
		return
	}
	text := ""
	for it := range c.backward() {
		if it.Kind == "user" {
			break
		}
		if it.Kind == "text" && it.Thread == root && it.Parent == "" {
			text = pushPreview(it.Text)
			break
		}
	}
	if text == "" {
		return
	}
	entry := questionEntry(c.meta.ID, root)
	if it := c.find(root); it != nil && it.Kind == "ask" {
		entry = askEntry(c.meta.ID, root)
	} else if it != nil && it.Kind == "notice" {
		entry = "n/" + c.meta.ID + "/" + root
	}
	by, ru := ": the project chat answers", ": отвечает чат проекта"
	if a := c.chatAuthor(); a.Kind != auChat { // HQ and a topic have their own names
		by, ru = ": "+agentName(a.Engine)+" answers", ": отвечает "+agentName(a.Engine)
	}
	n := pushNote{Chat: c.meta.ID, Entry: entry, Quiet: true, Title: c.name() + by, TitleRu: c.nameRu() + ru, Body: text, BodyRu: text, Agent: c.meta.Engine}
	n.asks(doSay, answerTo("k", c.meta.ID, root), nil)
	notify(n)
}

// notifyIf: asks is that the agent can't go on without the user (a question, also one at the end of an answer, or it stopped),
// else it's an answer, which the user may not want to be told of.
func notifyIf(asks bool, n pushNote) {
	n.Done = !asks
	if asks || settings().PushDone {
		notify(n)
	}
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
	n := pushNote{Chat: c.meta.ID, Title: c.name(), TitleRu: c.nameRu(),
		Body: "Waiting for you: " + body.en, BodyRu: "Ждёт вас: " + body.ru, Entry: askEntry(c.meta.ID, it.ID), Agent: c.meta.Engine}
	if it.Tool != "AskUserQuestion" {
		n.asks(doAllow, n.Entry, nil)
	} else if q, picks := askPicks(it); q != "" {
		n.asks(doPick, n.Entry, picks)
		if text == "" {
			n.Body, n.BodyRu = q, q
		}
	}
	notifyIf(true, n)
}

// lastAnswer is the last text of the main conversation since the last user message.
func (c *Chat) lastAnswer() string {
	if it := c.lastAnswerItem(); it != nil {
		return it.Text
	}
	return ""
}

func (c *Chat) lastAnswerItem() *Item {
	for it := range c.backward() {
		if it.inThread() {
			continue
		}
		if it.Kind == "user" && !it.Veiled { // news that came in the middle of the answer don't end it
			break
		}
		if it.Kind == "text" && it.Parent == "" && !it.Veiled && strings.TrimSpace(it.Text) != "" {
			return it
		}
	}
	return nil
}

var (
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
			t = linkNames(t)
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

// pushTest: `lunokod push-test [--to <device>] [text]` sends one notification to each phone, or to that one, and says what came of it.
func pushTest(args []string) error {
	to := ""
	if len(args) > 0 && strings.HasPrefix(args[0], "-") { // a mistyped option isn't a text for everybody
		if args[0] != "--to" || len(args) < 2 {
			return errors.New("lunokod push-test [--to <device>] [text]")
		}
		to, args = args[1], args[2:]
	}
	text := cmp.Or(strings.Join(args, " "), "A test from "+conf().MacName)
	sent := 0
	for _, d := range loadDevices() {
		if to != "" && to != d.Name && to != d.ID {
			continue
		}
		if d.PushToken == "" {
			fmt.Printf("%s: no address yet (open Lunokod on it and allow notifications)\n", d.Name)
			continue
		}
		if _, _, err := sendPush(d, pushNote{Title: "Lunokod", Body: text, Chat: os.Getenv("LUNOKOD_PUSH_CHAT")}); err != nil {
			fmt.Printf("%s: %v\n", d.Name, err)
			continue
		}
		fmt.Printf("✓ %s (%s)\n", d.Name, cmp.Or(d.PushEnv, d.PushKind))
		sent++
	}
	if sent == 0 {
		return errors.New("nothing sent")
	}
	return nil
}

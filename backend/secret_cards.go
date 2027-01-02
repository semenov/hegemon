package main

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math/big"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// Secrets on cards in the chat, both ways (the user, Jan 1: "sometimes I need to take a secret from the Mac to the iPhone", of a card for that and one
// to paste into: "yes, the screen and the cards"). The agent names a secret or a file and never sees or prints its value: `lunokod secret give` puts
// a card, and the phone fetches the value when the user opens it with Face ID. `lunokod secret ask` is a question to the user with a field in place of
// the ready answers; what they paste is kept under the name asked for, and the agent goes on. What an app without cards shows is the item's
// text, or the entry's in the inbox. docs/secrets-push.md.

// SecretCard goes in a Brief: in a question's, a task's, and in Item.Input. Never a value.
type SecretCard struct {
	Kind    string `json:"kind"` // give | ask
	Name    string `json:"name"` // the secret's, or the file's
	ID      string `json:"id,omitempty"`
	Path    string `json:"path,omitempty"` // give: a file on this computer
	Size    int64  `json:"size,omitempty"`
	Shared  bool   `json:"shared,omitempty"`  // ask: proposed for all projects
	Replace bool   `json:"replace,omitempty"` // ask: the one there is no longer works
	State   string `json:"state,omitempty"`   // ask: given
}

const (
	cardGive = "give"
	cardAsk  = "ask"

	maxGiven = 1 << 20 // a file on a card: it goes in one frame (frameMost)

	errNoCard     = "There's no such card any more"
	errNotNeeded  = "This key isn't needed any more"
	errGivenGone  = "This secret was removed on the computer"
	errGivenFile  = "This file is no longer on the computer"
	keyIsNeeded   = "A key is needed: "
	whereItPastes = "Paste it on the card, in the app. Where there's no card: attach it with the plus button, Secret."
	whatFollows   = "Once the key is here, the work goes on by itself. Until then it waits."
)

// ask is the card of a question or a task that waits for a secret; nil if it waits for something else.
func (b *Brief) ask() *SecretCard {
	if b == nil || b.Secret == nil || b.Secret.Kind != cardAsk {
		return nil
	}
	return b.Secret
}

// secretCardsRev brought the cards to chats that go on.
const secretCardsRev = picturesRev + 1

const secretsNews = "Secrets go both ways on cards now.\n\n"

func (c *Chat) tellSecrets() bool { return !c.isRoom() && c.meta.PromptRev < secretCardsRev }

// ---- the agent's commands ----

// secretPut keeps a value from standard input, or a new password, without showing it.
func secretPut(dir, name string, made int, shared, replace bool) error {
	if !secretNameRe.MatchString(name) {
		return errors.New("a secret's name is like an environment variable's: TELEGRAM_BOT_TOKEN")
	}
	folder := secretHome(projectTop(dir))
	if shared {
		folder = sharedFolder
	}
	if o := namesake("", name, folder); o != nil && !replace {
		return fmt.Errorf("there's a %s already, added %s: pick another name, or add --replace if the new one takes its place", name, o.Created.Format("2006-01-02"))
	}
	value := ""
	if made > 0 {
		value = newPassword(made)
	} else {
		b, err := io.ReadAll(io.LimitReader(os.Stdin, maxSecret+2))
		if err != nil {
			return err
		}
		value = string(b)
	}
	value, err := secretValue(value)
	if err != nil {
		return err
	}
	if _, err := keepSecret(name, value, folder); err != nil {
		return err
	}
	what, whose := "Saved", "this project"
	if made > 0 {
		what = fmt.Sprintf("Made a password of %d characters and saved it", made)
	}
	if folder == sharedFolder {
		whose = "all projects"
	}
	fmt.Printf("%s as %s, for %s. The value isn't shown: use it with lunokod secret run or write; the user gets it with lunokod secret give %s.\n", what, name, whose, name)
	return nil
}

// projectTop is the folder a secret given in dir belongs to: the project's own, not one inside it.
func projectTop(dir string) string {
	dir = realPath(dir)
	root := realPath(conf().ProjectsDir)
	if rel, err := filepath.Rel(root, dir); err == nil && filepath.IsLocal(rel) {
		first, _, _ := strings.Cut(rel, string(filepath.Separator))
		return filepath.Join(root, first)
	}
	if top, err := git(dir, "rev-parse", "--show-toplevel"); err == nil && top != "" {
		return realPath(top)
	}
	return dir
}

// keepSecret saves a value under a name, in place of the one that had it in that folder.
func keepSecret(name, value, folder string) (*secret, error) {
	secretsMu.Lock()
	defer secretsMu.Unlock()
	s := &secret{ID: newSecretID(), Name: name, Value: value, Folder: folder, Created: time.Now()}
	old := namesake(s.ID, name, folder)
	if err := s.save(); err != nil {
		return nil, err
	}
	if old != nil {
		os.Remove(secretPath(old.ID))
	}
	return s, nil
}

const passwordLetters = "abcdefghijkmnopqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789-"

// newPassword has small and capital letters, digits and a hyphen: what every site takes, and nothing that a shell or an address would trip over.
func newPassword(n int) string {
	for {
		b := make([]byte, n)
		for i := range b {
			at, err := rand.Int(rand.Reader, big.NewInt(int64(len(passwordLetters))))
			if err != nil {
				panic(err)
			}
			b[i] = passwordLetters[at.Int64()]
		}
		s := string(b)
		if strings.ContainsAny(s, passwordLetters[:25]) && strings.ContainsAny(s, passwordLetters[25:49]) && strings.ContainsAny(s, "23456789") &&
			strings.Contains(s, "-") && s[0] != '-' && s[n-1] != '-' {
			return s
		}
	}
}

// secretGive is `lunokod secret give NAME`, or --file: the server puts the card.
func secretGive(dir, name string, file bool) error {
	card := &SecretCard{Kind: cardGive, Name: name}
	if file {
		abs, err := filepath.Abs(name)
		if err != nil {
			return err
		}
		if _, err := givenFile(abs); err != nil { // as the agent, who may be in a sandbox
			return err
		}
		st, err := os.Stat(abs)
		if err != nil {
			return err
		}
		card.Name, card.Path, card.Size = filepath.Base(abs), abs, st.Size()
	} else {
		s, err := findSecret(dir, name)
		if err != nil {
			return err
		}
		card.Name, card.ID = s.label(), s.ID
	}
	return askServer(localRequest{Cmd: "secret", Secret: card})
}

func givenFile(path string) ([]byte, error) {
	st, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !st.Mode().IsRegular() || st.Size() == 0 || st.Size() > maxGiven {
		return nil, fmt.Errorf("%s: a card takes a file, not a folder, not empty and up to 1 MB", filepath.Base(path))
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, maxGiven+1))
	if err == nil && len(b) > maxGiven {
		err = errors.New("the file is over 1 MB")
	}
	return b, err
}

// secretAsk is `lunokod secret ask NAME`, what it's for on standard input.
func secretAsk(dir, name string, shared, replace bool) error {
	if !secretNameRe.MatchString(name) {
		return errors.New("a secret's name is like an environment variable's: TELEGRAM_BOT_TOKEN")
	}
	if s, err := findSecret(dir, name); err == nil && !replace {
		return fmt.Errorf("%s is here already, added %s: use it. Only if it doesn't work any more, add --replace", name, s.Created.Format("2006-01-02"))
	}
	b, err := io.ReadAll(io.LimitReader(os.Stdin, 8<<10))
	if err != nil {
		return err
	}
	why := strings.TrimSpace(string(b))
	if utf8.RuneCountInString(why) < 30 {
		return errors.New("say on standard input, in the user's language, what the key is for and where they get it (the page, and what to press there), in a few plain sentences: they read it on the card, perhaps without the rest of the chat. Never put a value there")
	}
	return askServer(localRequest{Cmd: "secret", Secret: &SecretCard{Kind: cardAsk, Name: name, Shared: shared, Replace: replace}, Text: why})
}

// passwordLength reads --length=24.
func passwordLength(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil || n < 12 || n > 128 {
		return 0, errors.New("--length is from 12 to 128")
	}
	return n, nil
}

// ---- the server's side ----

// secretCommand puts a card, from a project's chat, a topic or a task.
func (c *Chat) secretCommand(r localRequest) (string, error) {
	card := r.Secret
	if card == nil || card.Name == "" || card.Kind != cardGive && card.Kind != cardAsk {
		return "", errors.New(secretHelp)
	}
	of := c
	if c.isRoom() {
		if of = getChat(c.meta.Of); of == nil {
			return "", errors.New("the project's chat was deleted")
		}
	}
	if card.Kind == cardGive {
		return of.putGiven(c, card)
	}
	ru := inRussian(r.Text)
	b := Brief{Happened: clip(strings.TrimSpace(r.Text), 3000), Kind: needDo, Secret: card, named: true,
		Need: russianOr(ru, whereItPastes, russian(whereItPastes)), Then: russianOr(ru, whatFollows, russian(whatFollows)),
		question: russianOr(ru, keyIsNeeded+card.Name, russian(keyIsNeeded+card.Name))}
	if c.isRoom() { // it's the task's report
		return of.taskCommand(c, localRequest{Cmd: "task", To: "blocked", Text: b.report(), needs: &b})
	}
	return c.putAsked(b)
}

func (c *Chat) putGiven(from *Chat, card *SecretCard) (string, error) {
	text := "The secret " + card.Name + " is ready. To see or copy it, open this chat in the Lunokod app."
	if card.Path != "" {
		text = "The file " + card.Name + " is ready. To save or send it, open this chat in the Lunokod app."
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	b := Brief{Kind: needKnow, Secret: card}
	it := &Item{ID: c.newID("n"), Kind: "notice", Text: text}
	where := "here in the chat"
	if from != c { // the user isn't looking at a task
		if t := c.anyTask(from.meta.Task); t != nil {
			b.Happened = t.name()
		}
		it.State, where = "important", "in the project's chat and in their inbox, with a notification"
	}
	it.Input = mustJSON(b)
	c.put(it)
	if from != c {
		addNotice(c, it, b)
	}
	log.Printf("chat %s: a card with a secret", c.meta.ID[:8])
	return "The user has a card with " + card.Name + " " + where + ": they unlock it, then copy or share it. Say in a few words what it is, without the value.", nil
}

// putAsked: a question whose answer is a secret (open_question.go).
func (c *Chat) putAsked(b Brief) (string, error) {
	name := b.Secret.Name
	const end = " End your turn now with a few words: as soon as they paste it, it comes to you as a message, and you go on. Don't ask for it in words or with quick replies as well."
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, q := range c.meta.Questions {
		if a := q.Brief.ask(); a != nil && a.Name == name {
			return "The user has the card for " + name + " before them already." + end, nil
		}
	}
	it := &Item{ID: c.newID("n"), Kind: "notice", Input: mustJSON(b),
		Text: "The agent needs the key " + name + ". Paste it in the Lunokod app, or attach it here with the plus button, Secret."}
	c.put(it)
	at := it.TS.UnixMilli()
	c.meta.QuestionN++
	c.meta.Holds = true
	list := append([]OpenQuestion{{ID: it.ID, N: c.meta.QuestionN, Text: keyIsNeeded + name, Replies: []string{}, At: at, Began: at, Ended: at, Brief: &b}}, c.meta.Questions...)
	c.meta.Questions = list[:min(len(list), maxOpen)]
	c.scheduleSave()
	c.emitMeta()
	// No answer from the notification: what's typed there would be a message.
	notifyIf(true, pushNote{Chat: c.meta.ID, Entry: questionEntry(c.meta.ID, it.ID), Title: c.name(), TitleRu: c.nameRu(), Body: keyIsNeeded + name, BodyRu: russian(keyIsNeeded + name), Agent: c.meta.Engine})
	listChanged()
	log.Printf("chat %s: a card for a secret", c.meta.ID[:8])
	return "The user has a card with a field for " + name + " in the chat and in their inbox, with a notification." + end, nil
}

// askedKeySince: the turn that began then has put a card for a key, which has told the phones already. Caller holds c.mu.
func (c *Chat) askedKeySince(at int64) bool {
	return slices.ContainsFunc(c.meta.Questions, func(q OpenQuestion) bool { return q.Brief.ask() != nil && q.At >= at })
}

// keysCame takes off the cards whose secret was saved another way meanwhile: attached with the plus button and named by the agent. Caller holds c.mu.
func (c *Chat) keysCame() {
	for _, q := range slices.Clone(c.meta.Questions) {
		if a := q.Brief.ask(); a != nil {
			if s, err := findSecret(c.mainDir(), a.Name); err == nil && s.Created.UnixMilli() > q.At {
				c.keyGiven(q.ID)
			}
		}
	}
}

// keyGiven closes the question and marks its card. Caller holds c.mu.
func (c *Chat) keyGiven(id string) {
	q, open := c.questionAt(id)
	if !open {
		return
	}
	c.entryClosed(questionEntry(c.meta.ID, id), closedAnswered, "")
	c.closeQuestion(id)
	if it := c.item(id); it != nil && q.Brief.ask() != nil {
		b, card := *q.Brief, *q.Brief.Secret
		card.State = "given"
		b.Secret = &card
		cp := *it
		cp.Input = mustJSON(b)
		c.put(&cp)
	}
	c.emitMeta()
}

// ---- for the app ----

// givenSecret: GET /api/chats/:id/secret?item=, what a card holds. Inside the encrypted connection, and never for a browser (webCalls).
func givenSecret(id, item string) (int, any) {
	c := getChat(id)
	if c == nil {
		return 404, errBody("No such chat")
	}
	c.mu.Lock()
	it, dir := c.find(item), c.mainDir()
	c.mu.Unlock()
	var b Brief
	if it == nil || it.Kind != "notice" || json.Unmarshal(it.Input, &b) != nil || b.Secret == nil || b.Secret.Kind != cardGive {
		return 404, errBody(errNoCard)
	}
	if b.Secret.Path != "" {
		data, err := givenFile(b.Secret.Path)
		if err != nil {
			return 404, errBody(errGivenFile)
		}
		return 200, map[string]any{"name": b.Secret.Name, "data": data}
	}
	s := secretByID(b.Secret.ID)
	if s == nil { // a new one took its place
		s, _ = findSecret(dir, b.Secret.Name)
	}
	if s == nil {
		return 404, errBody(errGivenGone)
	}
	return 200, map[string]any{"value": s.Value}
}

var givingSecret sync.Mutex // the same one may come twice at once

// takeSecret: POST /api/secrets/given {entry, value, shared, client_id}: what the user has pasted on a card, in the chat or in the inbox.
func takeSecret(body json.RawMessage) (int, any) {
	var in struct {
		Entry    string `json:"entry"`
		Value    string `json:"value"`
		Shared   bool   `json:"shared"`
		ClientID string `json:"client_id"`
		Member   string `json:"by_member"`
	}
	if json.Unmarshal(body, &in) != nil || in.ClientID == "" {
		return 400, errBody("bad request")
	}
	value, err := secretValue(in.Value)
	if err != nil {
		return 400, errBody("Couldn't keep the secret: " + err.Error())
	}
	kind, rest, _ := strings.Cut(in.Entry, "/")
	chat, id, _ := strings.Cut(rest, "/")
	c := getChat(chat)
	if c == nil {
		return 404, errBody("No such chat")
	}
	givingSecret.Lock()
	defer givingSecret.Unlock()
	c.mu.Lock()
	dir, open := c.mainDir(), c.entries()
	c.mu.Unlock()
	i := slices.IndexFunc(open, func(e Entry) bool { return e.ID == in.Entry && e.Brief.ask() != nil })
	if i < 0 {
		if c.landed(kind, id, noteAnswer{ClientID: in.ClientID}) {
			return 200, map[string]bool{"ok": true}
		}
		return 409, coded(whyOver, errBody(errNotNeeded))
	}
	card, folder := open[i].Brief.ask(), secretHome(dir)
	if in.Shared {
		folder = sharedFolder
	}
	s, err := keepSecret(card.Name, value, folder)
	if err != nil {
		return 500, errBody("Couldn't keep the secret: " + err.Error())
	}
	if card.Replace && folder == sharedFolder { // the project's own would still win over it
		if old, err := findSecret(dir, card.Name); err == nil && old.ID != s.ID {
			os.Remove(secretPath(old.ID))
		}
	}
	return c.handSecret(open[i], s.ID, in.ClientID, in.Member)
}

// handSecret tells the agent that waits for it. No lock held.
func (c *Chat) handSecret(e Entry, id, clientID, member string) (status int, resp any) {
	msg := messageIn{ClientID: clientID, secretIDs: []string{id}, given: true, Member: member}
	if e.Kind == "task" {
		status, resp = answerTask(c.meta.ID, e.Task, msg)
	} else if status, resp = c.say(msg); status == 200 {
		c.mu.Lock()
		c.keyGiven(e.Item)
		c.mu.Unlock()
	}
	log.Printf("chat %s: a secret that was asked for: %d", c.meta.ID[:8], status)
	return status, resp
}

// secretArrived: a secret was saved or named on the screen with all of them: an agent may wait for just that one.
func secretArrived(s *secret) {
	serving.RLock()
	defer serving.RUnlock()
	givingSecret.Lock()
	defer givingSecret.Unlock()
	for _, c := range append(allChats(), allTopics()...) {
		c.mu.Lock()
		dir, open := realPath(c.mainDir()), c.entries()
		c.mu.Unlock()
		for _, e := range open {
			if a := e.Brief.ask(); a != nil && a.Name == s.Name && (!a.Replace || s.Created.UnixMilli() > e.At) && inFolder(dir, s.Folder) {
				c.handSecret(e, s.ID, newUUID(), "")
			}
		}
	}
}

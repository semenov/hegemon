package main

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"sync/atomic"
	"time"
)

// Who is older than whom, and what each can do (docs/versions.md). Two things: a number, for "too old", and names, for "has it".

// What this server can do, one number for the app to compare (ios: Versions.swift). Until 16 each new thing raised it; since Dec 31 a new thing
// gets a name in serverCan, and the number goes up only when an app is to say "Update the computer" to those with an older one.
const apiVersion = 16

// serverCan: what an app has to know of before it asks for it or shows it, told sealed, in GET /api/version. The names of a server that says none
// follow from its number (ServerInfo.since in Versions.swift; the numbers here are when). A name stays for as long as the thing does.
var serverCan = []string{
	"repeat",            // 3, a repeated request is recognised (repeat.go)
	"places",            // 4, folders are connected (places.go)
	"agent_setup",       // 5, agents are installed and signed in to (agent_setup.go)
	"task_talk",         // 6, talks on tasks
	"cancel",            // 7, tasks are cancelled (cancel.go)
	"topics",            // 8 (topics.go)
	"speech",            // 9, the speech model (dictation_phone.go)
	"repos",             // 10, projects around repositories (around.go)
	"files",             // 11, a project's files (project_files.go)
	"naming",            // 12, new projects named here (naming.go)
	"task_changes",      // 13, what a task changed (task_changes.go)
	"usage",             // 14
	"sites",             // 15 (site.go)
	"undo",              // 16, what a task changed is undone (undo.go)
	"worked_out",        // whose words, how a task stands, a question's answers come ready (wire.go); later names have no number
	"hearing",           // Dec 31, dictation is recognized here for a device that leaves it to the computer (hearing.go)
	"log",               // Dec 31, the log without names and words, for a report of a problem (sharelog.go)
	"hearing_models",    // the same day, by one of several models, and in a language (hearing_files.go)
	"requests",          // the same day, a task's branch is sent for review (requests.go)
	"deleted",           // the same day, deleted chats come back (deleted.go)
	"screen",            // the same day, no notifications about what a device says it shows (looking.go)
	"note_answers",      // the same day, a notification is answered without the app (note_answer.go)
	"glance",            // and how the work goes on the lock screen and in a widget (live.go)
	"chat_search",       // the same day, search in a chat (chat_search.go)
	"question_pictures", // Dec 31 (question_pictures.go)
	"notes",             // the same day, notifications over the connection (notes_open.go)
	"secrets",           // Jan 1, the list of secrets, their values, and those for all projects (secrets_api.go)
	"secret_cards",      // the same day, a secret on a card in the chat, to take or to paste (secret_cards.go)
	"project_ids",       // Jan 2, projects' permanent IDs beside their names (project_ids.go)
	"members",           // the same day, whose a device is, and who of them set a task or answered (members.go)
	"task_names",        // Jan 2, the tasks' titles by their numbers, for the texts (task_names.go)
}

// appRule is what this server wants of an app, by the number it says in its hello (0: from before Dec 25). Each app has a ladder of its own:
// what the iPhone's learns is no reason to send an Android to its store.
type appRule struct {
	wanted int // below it the app doesn't show all there is here, and says "Update the app"
	oldest int // below it the app can't work with this server and isn't let in: only for a hole in the encryption or a loss of data
}

// By what an app calls itself. One that isn't here is told nothing and is always let in.
var appRules = map[string]appRule{"ios": {wanted: 1}, "mac": {wanted: 1}, "android": {wanted: 1}, "linux": {wanted: 1}}

// Those from before Dec 25 know it by its beginning.
const errOldApp = "This app is too old for the computer it connects to. Update the app"

var (
	clientRE = regexp.MustCompile(`^[a-z]{1,16}$`)
	canRE    = regexp.MustCompile(`^[a-z0-9_]{1,40}$`)
)

// clientOf is which app it is: what its hello says or, from one before Dec 31, what the device is.
func clientOf(said, kind string) string {
	switch {
	case clientRE.MatchString(said):
		return said
	case kind == "mac" || kind == "android" || kind == "linux":
		return kind
	}
	return "ios"
}

func (d pairedDevice) client() string { return clientOf(d.Client, d.Kind) }

// oldApp: the app there is to be updated.
func (d pairedDevice) oldApp() bool { return d.App != "" && d.AppAPI < appRules[d.client()].wanted }

// can: the app there has said so. For what the server does by itself; what the answer to a request hangs on, the request says ("changes").
func (d pairedDevice) can(name string) bool { return slices.Contains(d.Can, name) }

// namesOf are the names somebody else says they can, without what isn't one.
func namesOf(said []string) []string {
	var out []string
	for _, s := range said[:min(len(said), 200)] {
		if canRE.MatchString(s) && !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	return out
}

// ---- the relay ----

// relayInfo is what the relay says of itself: GET /v1/about, since Dec 31.
type relayInfo struct {
	API   int      `json:"api"` // 0: from before it said anything
	Can   []string `json:"can"`
	Frame int      `json:"frame,omitempty"` // the longest message it takes, bytes
	// The version last released of each app that others can get. It's there and not here so that an app's release needs none of the server's.
	apps map[string]string
}

var relayAbout atomic.Pointer[relayInfo] // nil until it has answered

// askRelayAbout, each time the computer connects: the relay is started anew with each version of it.
func askRelayAbout(ctx context.Context) {
	for wait := 2 * time.Second; ; wait *= 4 {
		about, err := fetchRelayAbout(ctx)
		if err == nil {
			relayAbout.Store(about)
			if about.API == 0 {
				log.Print("relay: it's from before /v1/about, and works as it did")
			} else {
				log.Printf("relay: api %d, can %s", about.API, strings.Join(about.Can, ", "))
			}
			return
		}
		if wait > 2*time.Minute {
			log.Printf("relay: what it can isn't known: %v", err)
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
	}
}

func fetchRelayAbout(ctx context.Context) (*relayInfo, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", relayHTTP()+"/v1/about", nil)
	if err != nil {
		return nil, err
	}
	resp, err := pushClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return &relayInfo{Can: []string{}}, nil
	}
	if resp.StatusCode != 200 {
		return nil, relayError{resp.StatusCode, "relay " + resp.Status}
	}
	var in struct {
		relayInfo
		Apps map[string]string `json:"apps"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&in); err != nil {
		return nil, err
	}
	in.Can, in.apps = append([]string{}, namesOf(in.Can)...), map[string]string{}
	for c, v := range in.Apps {
		if clientRE.MatchString(c) && appVersionRE.MatchString(v) {
			in.apps[c] = v
		}
	}
	return &in.relayInfo, nil
}

// frameLimit is the longest message that may go out: ours, or the relay's if that's shorter. A longer one there doesn't make ours longer, the
// devices have to take it too.
func frameLimit() int {
	if r := relayAbout.Load(); r != nil && r.Frame >= 1<<20 {
		return min(frameMost, r.Frame)
	}
	return frameMost
}

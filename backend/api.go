package main

import (
	"bytes"
	"cmp"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"crypto/rand"
)

// wordsCome: the calls that may bring somebody's words (messageIn).
var wordsCome = []string{"chats", "topics", "inbox", "secrets"}

// callAPI answers one request from the phone. Paths are /api/...; bodies are JSON.
func callAPI(req rpcRequest) (status int, body any) {
	defer func() {
		if p := recover(); p != nil {
			log.Printf("api: %s %s panicked: %v", req.Method, req.Path, p)
			status, body = 500, errBody(fmt.Sprint("internal error: ", p))
		}
		if f, ok := body.(fileToPass); ok {
			if req.web && f.keys {
				status, body = 403, errBody("There may be keys or passwords in this file: it isn't shown in a browser, only in the app")
			} else {
				status, body = f.pass(req.here)
			}
		}
		body = withCode(status, body)
	}()
	u, err := url.Parse(req.Path)
	if err != nil {
		return 400, errBody("bad path")
	}
	parts := strings.Split(strings.Trim(strings.TrimPrefix(u.Path, "/api"), "/"), "/")
	route := req.Method + " " + parts[0]
	if len(parts) > 1 {
		route += " :id"
	}
	if len(parts) > 2 {
		route += " " + parts[2]
	}
	id := ""
	if len(parts) > 1 {
		id = parts[1]
	}
	if req.Method == "POST" && slices.Contains(wordsCome, parts[0]) {
		req.Body = signedBy(req.Body, memberFrom(req.from))
	}
	if parts[0] == "chats" && len(parts) > 1 && roomRefuses(id, strings.Join(parts[2:], "/")) {
		return 409, errBody("This is a task's conversation: that's done on the task")
	}
	if parts[0] == "chats" && len(parts) > 1 && topicRefuses(id, strings.Join(parts[2:], "/")) {
		return 409, errBody("A topic has none of that")
	}
	switch route {
	case "GET version":
		return 200, versionNow(req.from)
	case "GET log":
		return logForApp()
	case "GET devices":
		return listDevices(req.from)
	case "PATCH devices :id":
		return renameDevice(id, req.Body)
	case "DELETE devices :id":
		return removeDevice(id)
	case "POST device":
		return noteDevice(req.from, req.Body)
	case "POST pairing":
		return pairingForApp()
	case "DELETE pairing :id":
		if err := dropPairing(id); err != nil {
			return 500, errBody(err.Error())
		}
		return 200, map[string]bool{"ok": true}
	case "POST account":
		return signInFromApp(req.Body)
	case "GET account":
		return freshAccount()
	case "DELETE account":
		return signOutFromApp()
	case "POST account :id": // only "erase"
		if id != "erase" {
			return 404, errBody("no such call: " + req.Method + " " + req.Path)
		}
		return eraseFromApp(req.Body)
	case "GET models":
		go agentsAnew(every(5 * time.Minute)) // the app has just been opened: a new login or plan is seen soon after
		return 200, allModels()
	case "POST agents":
		return refreshAgents()
	case "GET agents :id": // only "setup"
		return 200, setupsNow()
	case "POST agents :id install":
		return setUpAgent(id, setupInstall, req.Body)
	case "POST agents :id signin":
		return setUpAgent(id, setupSignIn, req.Body)
	case "DELETE agents :id setup":
		return dropSetup(id)
	case "GET projects":
		return 200, listProjects()
	case "GET places":
		return 200, foundFolders()
	case "POST places":
		return addProject(req.Body)
	case "GET folders":
		return listFolders(u.Query().Get("path"), u.Query().Get("open") != "")
	case "POST projects :id place":
		return placeProject(id, req.Body)
	case "POST projects :id pin":
		return pinProject(id, req.Body)
	case "POST projects :id archive":
		return archiveProject(id, req.Body)
	case "GET projects :id repos":
		noteOpened(id)
		return projectRepos(id)
	case "GET projects :id files":
		noteOpened(id)
		return listFiles(id, u.Query()["path"], u.Query().Get("rev"))
	case "GET projects :id changes":
		return projectChanges(id, u.Query().Get("rev"))
	case "GET projects :id file":
		return showFile(id, askOf(u.Query()))
	case "GET projects :id find":
		return findFiles(id, u.Query().Get("q"))
	case "GET projects :id raw":
		return passProjectFile(id, askOf(u.Query()))
	case "GET projects :id folder":
		noteOpened(id)
		return projectFolder(id)
	case "POST projects :id rename":
		return renameProject(id, req.Body)
	case "DELETE projects :id":
		return deleteProject(id)
	case "POST projects :id describe":
		return describeProject(id)
	case "POST chats :id pin":
		return pinChat(id, req.Body)
	case "POST chats :id read":
		return markRead(id)
	case "GET secrets":
		return listSecrets()
	case "POST secrets":
		return addSecret(req.Body)
	case "POST secrets :id": // only "given"
		if id != "given" {
			return 404, errBody("no such call: " + req.Method + " " + req.Path)
		}
		return takeSecret(req.Body)
	case "GET secrets :id":
		return showSecret(id)
	case "PATCH secrets :id":
		return changeSecret(id, req.Body)
	case "DELETE secrets :id":
		return deleteSecret(id)
	case "GET deleted":
		return listDeleted()
	case "POST deleted :id restore":
		return restoreDeleted(id)
	case "GET chats":
		return 200, wireRows(summaries())
	case "POST chats":
		return createChat(req.Body)
	case "GET topics":
		return 200, wireRows(findTopics(u.Query().Get("q")))
	case "POST topics":
		return createTopic(req.Body)
	case "POST chats :id messages":
		return sendMessage(id, req.Body)
	case "POST chats :id comment":
		return comment(id, req.Body)
	case "GET chats :id comments":
		return commentsOf(id, u.Query().Get("item"), u.Query().Get("todo"))
	case "GET inbox":
		return 200, inboxPage(u.Query().Get("before"))
	case "GET inbox :id":
		if id == "picture" {
			return inboxPicture(u.Query().Get("id"), u.Query().Get("p"), u.Query().Get("small") != "")
		}
		return inboxEntry(u.Query().Get("id"))
	case "POST inbox :id":
		if id == "answer" {
			return answerFromNote(req.Body)
		}
		return readNotice(req.Body)
	case "GET glance":
		return 200, glanceNow(u.Query().Get("lang"))
	case "POST live":
		return noteLive(req.from, req.Body)
	case "POST chats :id question":
		return dropQuestion(id, req.Body)
	case "POST chats :id goon":
		return goOnAsked(id)
	case "POST chats :id dontgoon":
		return dontGoOn(id)
	case "POST chats :id interrupt":
		return interrupt(id)
	case "POST chats :id takeback":
		return giveBack(id, req.Body)
	case "POST chats :id stoptask":
		return stopTask(id, req.Body)
	case "GET chats :id bgoutput":
		return backgroundOutput(id, u.Query().Get("task"))
	case "POST chats :id answer":
		return answer(id, req.Body)
	case "PATCH chats :id":
		return patchChat(id, req.Body)
	case "DELETE chats :id":
		return deleteChat(id, u.Query().Get("trash") != "")
	case "POST chats :id archive":
		return archiveChat(id, req.Body)
	case "GET chats :id folder":
		return chatFolder(id)
	case "POST chats :id reset":
		return resetChat(id)
	case "POST chats :id rename":
		return renameChat(id, req.Body)
	case "POST uploads":
		return newUpload(req.Body, req.here)
	case "GET chats :id earlier":
		return earlierItems(id, u.Query().Get("before"), req.packs)
	case "GET chats :id search":
		return searchChat(id, u.Query().Get("q"), u.Query().Get("before"))
	case "GET chats :id around":
		q := u.Query()
		return chatAround(id, q.Get("item"), q.Get("before"), q.Get("after"))
	case "GET chats :id secret":
		return givenSecret(id, u.Query().Get("item"))
	case "GET chats :id image":
		return chatImage(id, u.Query().Get("item"), u.Query().Get("n"), u.Query().Get("small") != "")
	case "GET chats :id file":
		return sendFile(id, u.Query().Get("item"), u.Query().Get("src"))
	case "GET chats :id picture":
		return answerPicture(id, u.Query().Get("item"), u.Query().Get("src"))
	case "POST dictation":
		return startDictation(req.Body)
	case "GET speech":
		return phoneModel()
	case "POST dictation :id":
		return dictationPiece(id, req.Body)
	case "DELETE dictation :id":
		return stopDictation(id)
	case "GET hearing":
		return hearingState()
	case "POST hearing":
		return loadHearing(req.Body)
	case "DELETE hearing":
		return dropHearing(req.Body)
	case "POST hearing :id":
		return hearPiece(id, req.Body)
	case "DELETE hearing :id":
		return dropHeard(id)
	case "POST chats :id todos":
		return addTodo(id, req.Body)
	case "PATCH chats :id todos":
		status, resp := editTodo(id, req.Body)
		var in struct{ Model string }
		if json.Unmarshal(req.Body, &in); status == 200 {
			noteSwitched("", in.Model, false) // here, not in editTodo: agents name a task's model through that too
		}
		return status, resp
	case "DELETE chats :id todos":
		return deleteTodo(id, u.Query().Get("todo"))
	case "POST chats :id ordertodos":
		return orderTodos(id, req.Body)
	case "POST chats :id canceltodo":
		return cancelTodo(id, req.Body)
	case "POST chats :id restoretodo":
		return restoreTodo(id, req.Body)
	case "GET chats :id undo":
		return undoView(id, u.Query())
	case "POST chats :id undotodo":
		return undoTodo(id, req.Body)
	case "GET chats :id request":
		return requestView(id, u.Query())
	case "POST chats :id requesttodo":
		return requestTodo(id, req.Body)
	case "POST chats :id starttodo":
		return startTodo(id, req.Body)
	case "POST chats :id answertodo", "POST chats :id answerwith":
		return answerTodo(id, req.Body)
	case "POST chats :id saytodo":
		return sayTodo(id, req.Body)
	case "POST chats :id auto":
		return switchAuto(id, req.Body)
	case "GET chats :id parallel":
		return parallelState(id)
	case "PATCH settings":
		return patchSettings(req.Body)
	case "GET tasks":
		q := u.Query()
		return listTasks(q.Get("project"), q.Get("status"), q.Get("key"))
	case "GET tasks :id":
		q := u.Query()
		switch id {
		case "days":
			return taskDays(q.Get("tz"), q.Get("q"))
		case "usage":
			return 200, meter.report(q, time.Now())
		case "stats":
			days, _ := strconv.Atoi(q.Get("days"))
			week, _ := strconv.Atoi(q.Get("week"))
			return 200, taskStats(q.Get("tz"), days, week, time.Now())
		case "names":
			since, _ := strconv.ParseInt(q.Get("since"), 10, 64)
			return taskNames(since)
		case "feed":
			return feed(q.Get("after"))
		case "history":
			return taskHistory(q.Get("q"), q.Get("project"), q.Get("before"), q.Get("after"), q.Get("open") != "")
		}
	case "GET tasks :id file":
		return sendTaskFile(id, u.Query().Get("src"))
	case "GET tasks :id picture":
		return sendTaskPicture(id, u.Query().Get("src"))
	case "GET chats :id session":
		return taskConversation(id, u.Query().Get("todo"), u.Query().Get("before"), req.packs)
	case "GET chats :id taskchanges":
		return taskChanges(id, u.Query().Get("todo"))
	case "GET chats :id taskfile":
		return taskFileChange(id, u.Query())
	case "PATCH schedules :id":
		return patchSchedule(id, req.Body)
	case "DELETE schedules :id":
		return deleteSchedule(id)
	case "POST schedules :id run":
		return startSchedule(id)
	case "GET site":
		q := u.Query()
		return siteNow(q.Get("chat"), q.Get("project"), q.Get("port"), q.Get("src"), q.Get("task"))
	case "POST site":
		return startSite(req.Body)
	case "GET commands":
		project := u.Query().Get("project")
		noteOpened(project) // every chat and every project without one asks this when it's opened
		return 200, commandsFor(project)
	}
	return 404, coded(whyUnknownCall, errBody("no such call: "+req.Method+" "+req.Path)) // these words: refusals.go
}

func errBody(s string) map[string]string { return map[string]string{"error": s} }

// ---- projects ----

type Project struct {
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	Modified    time.Time `json:"modified"`
	LastChat    time.Time `json:"last_chat,omitempty"`
	Chats       int       `json:"chats"`
	Git         bool      `json:"git"`
	Archived    bool      `json:"archived,omitempty"`   // under Archived (projects.go)
	Pinned      bool      `json:"pinned,omitempty"`     // stays in Recent
	Chat        string    `json:"chat,omitempty"`       // its chat's id
	Path        string    `json:"path,omitempty"`       // of one connected from elsewhere (places.go)
	Connected   time.Time `json:"connected,omitzero"`   // when: a fresh one is among the recent, chat or not
	ProjectID   string    `json:"project_id,omitempty"` // permanent (project_ids.go)
	Folder      string    `json:"folder,omitempty"`     // "gone", "closed", "asking"; "": it's there
}

var nameRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)

func listProjects() []Project {
	nameDoubles()
	descs := loadDescriptions() // describe.go
	foldersMu.Lock()
	states := map[string]folderState{}
	for k, v := range readFolders() {
		states[k] = v
	}
	foldersMu.Unlock()
	byProject := map[string][]Summary{}
	for _, s := range summaries() {
		byProject[s.Project] = append(byProject[s.Project], s)
	}
	out := []Project{}
	for _, at := range allProjects() {
		l := look(at.Dir, 0)
		if l.State == lookGone && !at.Connected {
			continue
		}
		p := Project{Name: at.Name, Modified: l.Modified, Description: projectDescription(at.Name, l.Empty, descs), Git: l.Git, Folder: l.State, ProjectID: projectID(at.Name)}
		if at.Connected {
			p.Path = tildePath(at.Dir)
			if pl, _ := placeOf(at.Name); pl.Added > 0 {
				p.Connected = time.UnixMilli(pl.Added)
			}
		}
		for _, c := range byProject[at.Name] {
			if c.Idea {
				continue
			}
			p.Chats++
			if p.Chat == "" {
				p.Chat, p.LastChat = c.ID, c.Updated
			}
		}
		st := states[at.Name]
		p.Pinned, p.Archived = st.Pinned, st.Archived
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Archived != b.Archived {
			return b.Archived
		}
		ta, tb := a.Modified, b.Modified
		if a.LastChat.After(ta) {
			ta = a.LastChat
		}
		if b.LastChat.After(tb) {
			tb = b.LastChat
		}
		return ta.After(tb)
	})
	return out
}

// ---- chats ----

type imageIn struct {
	Data      string `json:"data"` // base64
	MediaType string `json:"media_type"`
	Thumb     string `json:"thumb"` // small base64 JPEG for the chat
}

type messageIn struct {
	Text     string    `json:"text"`
	Images   []imageIn `json:"images"`
	Files    []fileIn  `json:"files"`
	ClientID string    `json:"client_id"`
	Secrets  []string  `json:"secrets,omitempty"` // values, kept by secrets.go and nowhere else
	// Which of them, by their places from 0, are for all projects
	SharedSecrets []int `json:"shared_secrets,omitempty"`

	// The question it answers, by its button; the one that was before the user as they wrote (open_question.go).
	Answers string `json:"answers,omitempty"`
	Shown   string `json:"shown,omitempty"`
	// Written on the screen of all tasks as a new one, without the chat before the user (new_task.go)
	Task bool `json:"task,omitempty"`
	// Who says it (members.go): by the device it came from, whatever it says itself (signedBy).
	Member string `json:"by_member,omitempty"`
	thread string // the question it's a comment on (threads.go)
	re     string // Item.Re
	again  bool   // sent before, by the last server
	resent bool   // a failed one sent again by the app, without the question it was written under (send_again.go)

	// Written by Claude in another chat or session, not typed here (focus.go): where it comes
	// from, and what Claude is told about it.
	From string `json:"-"`
	note string
	// A task's rules, which are in the note too, whole: withRules puts a line there if the session has them.
	rules string

	secretIDs []string // once kept
	given     bool     // one the agent asked for, from its card: no answer to another question (secret_cards.go)

	// The first of a project named after it (naming.go): its agent is asked for a better name before it begins; or
	// that name is waited for, since it's told to another agent at once.
	unnamed, settled bool

	takeable bool // can be taken back while it waits (take_back.go)

	// A task from the chat's list (todos.go): its files are here already.
	paths []string

	// From other agents (links.go). byAgent: nobody has read the chat because of it; quiet: a question to it, which
	// doesn't bring it back from the archive either. by: who says it to a task, instead of the user; who: the project.
	byAgent, quiet bool
	by, who        string
	author         *Author // of such words; nil: the user's own (author.go)
	late           bool    // written under a question of the task's that may be over: no word on a step it asks about now (note_answer.go)
	talk, decided  bool    // to a task: only a talk, if it isn't being done; what the agent took for the decision in one (task_talk.go)
	through        bool    // the user's word on a task, passed on by the chat over all projects
	inChat         bool    // the user's word on a task, passed on by the project's chat, which knows it (manager.go)

	first bool   // from a step that waited for the agent to start: before what's held (whenUp)
	undo  func() // called with the chat's lock, if its agent doesn't start
}

func (m *messageIn) empty() bool {
	return strings.TrimSpace(m.Text) == "" && len(m.Images) == 0 && len(m.Files) == 0 && len(m.Secrets) == 0 && len(m.secretIDs) == 0
}

func createChat(body json.RawMessage) (int, any) {
	var in struct {
		messageIn
		Project string   `json:"project"`
		Create  bool     `json:"create"`
		Model   string   `json:"model"`
		Effort  string   `json:"effort"` // for that model; "" is its usual
		Idea    bool     `json:"idea"`   // New: a project named after the message (it was a sketch before Dec 24)
		Repos   []string `json:"repos"`  // with it: around these repositories, and named after them (around_make.go)
	}
	if err := json.Unmarshal(body, &in); err != nil {
		return 400, errBody("bad request")
	}
	if in.Idea {
		return startNamed(in.messageIn, in.Model, in.Effort, in.Repos...)
	}
	if in.Project == planningProject {
		in.Project = ""
	}
	if status, resp, ok := chatMadeBy(in.messageIn); ok { // before the folder is looked at: it may have another name by now
		return status, resp
	}
	_, placed := placeOf(in.Project)
	dir, made := dirOf(in.Project), false
	if in.Project != "" && !nameRe.MatchString(in.Project) && !(goodName(in.Project) && (placed || isDir(dir))) {
		return 400, errBody("A project name is letters, digits, '.', '_' and '-'.")
	}
	if placed {
		if err := folderReady(dir); err != nil {
			return 409, errBody(err.Error())
		}
	} else if _, err := os.Stat(dir); err != nil {
		if !in.Create {
			return 404, errBody("No project " + in.Project)
		}
		if in.Model == "" { // before anything is made
			if _, err := startingModel(); err != nil {
				return 409, errBody(err.Error())
			}
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return 500, errBody(err.Error())
		}
		beginGit(dir)
		made = true
	}
	if in.empty() {
		return 400, errBody("Empty message")
	}
	if made {
		return startNew(in.Project, false, in.messageIn, in.Model, in.Effort)
	}
	return startChat(ChatMeta{Project: in.Project, Effort: in.Effort, Title: clip(oneLine(in.Text), 60)}, in.messageIn, in.Model)
}

// chatMadeBy finds the chat a create request already made (the same request again, its
// answer lost). If the message didn't get to the agent then, it's sent now.
func chatMadeBy(in messageIn) (int, any, bool) {
	if in.ClientID == "" {
		return 0, nil, false
	}
	for _, c := range append(allChats(), allTopics()...) {
		c.mu.Lock()
		it := c.find("u-" + in.ClientID)
		c.mu.Unlock()
		if it == nil {
			continue
		}
		if failedBefore(it, &in) {
			c.say(in) // in vain again: the chat shows the message, and why
		}
		c.mu.Lock()
		defer c.mu.Unlock()
		return 200, c.summary().wire(), true
	}
	return 0, nil, false
}

// startChat sends a message to the project's chat, made for it if there's none yet (one_chat.go); whichever device or agent was first, all
// that's written comes to the same one. The project's folder is there already.
func startChat(meta ChatMeta, in messageIn, model string) (int, any) {
	c, status, err := oneChat(meta, model)
	if err != nil {
		return status, errBody(err.Error())
	}
	return c.begin(in)
}

// startTopic makes a topic (its folder is there already) and sends it the first message; before goes above that.
func startTopic(meta ChatMeta, in messageIn, model string, before ...*Item) (int, any) {
	model, effort, word, err := modelToStart(model, meta.Effort)
	if err != nil {
		return 409, errBody(err.Error())
	}
	meta.Effort = effort
	c := makeChat(meta, model)
	if word != "" {
		before = append(before, &Item{Kind: "notice", Text: word})
	}
	c.mu.Lock()
	for _, it := range before {
		it.ID = c.newID("n")
		c.put(it)
	}
	c.mu.Unlock()
	return c.begin(in)
}

// begin sends the message, and answers with the chat's row.
func (c *Chat) begin(in messageIn) (int, any) {
	if status, resp := c.say(in); status != 200 {
		return status, resp
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return 200, c.summary().wire()
}

// makeChat is a new chat with nothing in it yet: a project's only for oneChat.
func makeChat(meta ChatMeta, model string) *Chat {
	now := time.Now()
	meta.ID, meta.Created, meta.Updated, meta.Model = newUUID(), now, now, model
	meta.Engine = engineOf(model)
	meta.TurnCosts = true // costs per turn from the start (fixTurnCosts leaves it)
	meta.ResumedCosts = true
	if meta.Title == "" {
		meta.Title = "Picture"
	}
	if (&Chat{meta: meta}).isTopic() {
		c := newChat(meta)
		chatsMu.Lock()
		topics[c.meta.ID] = c
		chatsMu.Unlock()
		return c
	}
	st := getFolder(folderKey(meta.Idea, meta.Project))
	meta.Pinned, meta.Archived = st.Pinned, st.Archived // the message below unarchives it
	c := newChat(meta)
	c.todos, c.doneTodos = projectTasks(c.folderKey()) // the project's, kept when its chat was deleted
	chatsMu.Lock()
	chats[c.meta.ID] = c
	chatsMu.Unlock()
	return c
}

func sendMessage(id string, body json.RawMessage) (int, any) {
	c := getChat(id)
	if c == nil {
		return 404, errBody("No such chat")
	}
	var in messageIn
	if err := json.Unmarshal(body, &in); err != nil {
		return 400, errBody("bad request")
	}
	if c.isRoom() {
		return sayInRoom(c, in)
	}
	return c.say(in)
}

// send gives the agent a message, and says what came of that: it waits for the agent to be up. No lock held, a chat's own least of all.
func (c *Chat) send(in messageIn) (int, any) {
	if c.wantsAgent(&in) {
		if err := c.agentUp(); err != nil {
			return 500, errBody(err.Error())
		}
	}
	status, resp := c.say(in)
	if status != 200 {
		c.mu.Lock()
		if c.state.TurnStart != nil && !c.busy() && !c.holds() { // it was said to be starting
			c.atRest()
		}
		c.mu.Unlock()
	}
	return status, resp
}

// wantsAgent: the message goes to the agent now, as far as can be told before it's looked at.
func (c *Chat) wantsAgent(in *messageIn) bool {
	if in.empty() || in.unnamed || strings.TrimSpace(in.Text) == "/clear" {
		return false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return in.ClientID == "" || in.again || c.find("u-"+in.ClientID) == nil || c.find("u-"+in.ClientID).State == "failed"
}

// say is send that waits for nothing: while the agent starts, the message is held in the chat, and goes to it after that (starting.go).
func (c *Chat) say(in messageIn) (status int, resp any) {
	id := c.meta.ID
	if in.ClientID != "" {
		c.mu.Lock()
		old, why := c.find("u-"+in.ClientID), ""
		if failedBefore(old, &in) {
			why = c.fromFailed(old, &in)
		}
		c.mu.Unlock()
		if why != "" {
			return 409, errBody(why)
		}
	}
	if in.empty() {
		return 400, errBody("Empty message")
	}
	if !in.quiet {
		c.unarchive() // writing to an archived chat brings it back
	}
	if !in.quiet && !in.byAgent && !in.Task {
		markRead(id) // whoever writes has read it
	}
	c.lookOneByOne() // it's told how its tasks work (tasksNote)
	// Files first, outside the chat's lock: fetching them from the relay takes a while.
	paths := in.paths
	if len(in.Files) > 0 && paths == nil {
		c.mu.Lock()
		old := c.find("u-" + in.ClientID)
		sent := in.ClientID != "" && old != nil && !failedBefore(old, &in)
		c.mu.Unlock()
		if sent {
			return 200, map[string]any{"ok": true, "id": "u-" + in.ClientID}
		}
		sub := "u-" + in.ClientID // the message's item ID, as for pictures
		if in.ClientID == "" {
			b := make([]byte, 8)
			rand.Read(b)
			sub = fmt.Sprintf("%x", b)
		}
		var err error
		if paths, err = fetchFiles(filepath.Join(filesDir(id), safeName(sub)), in.Files); err != nil {
			log.Printf("chat %s: files: %v", id[:8], err)
			return 502, errBody("Couldn't get the file: " + err.Error())
		}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.deleted {
		return 404, errBody("No such chat")
	}
	itemID := "u-" + in.ClientID
	if in.ClientID == "" {
		itemID = c.newID("u")
	} else if old := c.find(itemID); old != nil && !in.again && !(linkItem(itemID) && old.State == "failed") && !failedBefore(old, &in) {
		return 200, map[string]any{"ok": true, "id": itemID} // sent before
	}
	cut := c.meta.Cut
	if cut != nil {
		defer func() {
			if status != 200 && c.meta.Cut == nil {
				c.meta.Cut = cut // not told of it yet
			}
		}()
	}
	c.takeCut(&in)
	if !in.quiet && !in.byAgent && !appSaid(in.From) {
		c.meta.ByItself, c.newsUpdated = 0, time.Time{} // the user's word
	} else if (in.byAgent || appSaid(in.From)) && !c.isRoom() && !c.busy() && c.newsUpdated.IsZero() {
		c.askedNow, c.newsUpdated = true, c.meta.Updated // the chat keeps its place till something is said (keepsPlace)
		defer func() {
			if status != 200 {
				c.askedNow, c.newsUpdated = false, time.Time{}
			}
		}()
	}
	if len(in.Secrets) > 0 {
		var err error
		if in.secretIDs, err = addSecrets(c.mainDir(), in.Secrets, in.SharedSecrets...); err != nil {
			return 400, errBody("Couldn't keep the secret: " + err.Error())
		}
		in.Secrets = nil
		defer func() {
			if it := c.item(itemID); status != 200 && (it == nil || !slices.Equal(it.Secrets, in.secretIDs)) { // else the failed message keeps them, to be sent again
				dropSecrets(in.secretIDs)
			}
		}()
	}
	if c.meta.Engine != "" && strings.TrimSpace(in.Text) == "/clear" { // Claude Code has it itself
		if c.busy() {
			return 409, coded(whyBusy, errBody("It's working: stop it first"))
		}
		c.put(&Item{ID: itemID, Kind: "user", Text: in.Text, State: "sent", Member: in.Member})
		c.startOver()
		return 200, map[string]any{"ok": true, "id": itemID}
	}
	open, dropped := c.meta.Questions, c.meta.Dropped
	defer func() { delete(c.commenting, itemID) }()
	in.asksForTask()
	answered := c.answersQuestion(&in)
	in.takeable = c.canTake(&in, answered)
	if answered {
		defer func() {
			if status != 200 {
				c.meta.Questions, c.meta.Dropped = open, dropped
			}
			c.scheduleSave()
			c.emitMeta()
		}()
	}
	c.noteComment(itemID, in)
	if in.unnamed {
		c.beginNaming(in.Text)
	}
	first := in.first && c.compacting == nil && c.naming == nil && c.starting == nil
	if c.needsStart() || c.holds() && !first {
		if !c.holds() {
			if err := c.cantStart(); err != nil {
				return 500, errBody(err.Error())
			}
		}
		same := func(a, b []OpenQuestion) bool {
			return slices.EqualFunc(a, b, func(a, b OpenQuestion) bool { return a.ID == b.ID })
		}
		newsUpdated, questions, dropsNow := c.newsUpdated, c.meta.Questions, c.meta.Dropped
		in.undo = func() { // the agent didn't start: what the message was to change stays as it was
			c.meta.Cut = cmp.Or(c.meta.Cut, cut)
			if c.askedNow && c.newsUpdated.Equal(newsUpdated) {
				c.askedNow, c.newsUpdated = false, time.Time{}
			}
			if same(c.meta.Questions, questions) && slices.Equal(c.meta.Dropped, dropsNow) {
				c.meta.Questions, c.meta.Dropped = open, dropped
			}
		}
		c.hold(itemID, in, paths)
		if c.compacting == nil && c.naming == nil && c.needsStart() {
			c.start()
		}
		return 200, map[string]any{"ok": true, "id": itemID}
	}
	return c.dispatch(itemID, in, paths)
}

// dispatch gives a message to the chat's agent. Caller holds c.mu.
func (c *Chat) dispatch(itemID string, in messageIn, paths []string) (int, any) {
	id := c.meta.ID
	if c.meta.Engine == "opencode" {
		return c.ocSend(itemID, in, paths)
	}
	if c.meta.Engine == engineCodex {
		return c.cxSend(itemID, in, paths)
	}
	if c.meta.Engine == engineAntigravity {
		return c.agSend(itemID, in, paths)
	}
	starting := c.proc == nil
	if err := c.ensureProc(); err != nil {
		c.put(&Item{ID: c.newID("n"), Kind: "notice", Text: err.Error(), State: "error"})
		return 500, errBody(err.Error())
	}
	var content []map[string]any
	var thumbs []string
	for _, im := range in.Images {
		mt := im.MediaType
		if mt == "" {
			mt = "image/jpeg"
		}
		content = append(content, map[string]any{"type": "image", "source": map[string]any{"type": "base64", "media_type": mt, "data": im.Data}})
		if im.Thumb != "" {
			thumbs = append(thumbs, im.Thumb)
		}
	}
	saveImages(id, itemID, in.Images)
	var refs []FileRef
	if len(paths) > 0 {
		content = append(content, map[string]any{"type": "text", "text": filesNote(paths, in.Files)})
		for i, f := range in.Files {
			refs = append(refs, FileRef{Name: filepath.Base(paths[i]), Size: f.Size})
		}
	}
	if len(in.secretIDs) > 0 {
		content = append(content, map[string]any{"type": "text", "text": secretsNote(in.secretIDs)})
	}
	command := strings.HasPrefix(strings.TrimSpace(in.Text), "/") // nothing may go before one
	if c.withRules(&in); in.note != "" {
		content = append(content, map[string]any{"type": "text", "text": in.note})
	}
	told := c.meta.Told
	if !command && told != (choices{}) {
		content = append(content, map[string]any{"type": "text", "text": choicesNote(told)})
		told = choices{}
	}
	tasksTold := c.meta.TasksTold
	if !command {
		note, text := c.tasksNote()
		if tasksTold = text; note != "" {
			content = append(content, map[string]any{"type": "text", "text": note})
		}
	}
	moved := c.meta.MovedFrom != "" && !command
	if moved {
		content = append(content, map[string]any{"type": "text", "text": folderMovedNote(c.meta.MovedFrom, c.projectDir())})
	}
	note := c.needsNote() && !command
	if note {
		content = append([]map[string]any{{"type": "text", "text": c.promptNote()}}, content...)
	}
	handoff := c.meta.Handoff != "" && !command
	after := c.meta.AfterCompact != "" && !command
	if after {
		content = append([]map[string]any{{"type": "text", "text": c.meta.AfterCompact}}, content...)
	}
	if handoff { // after a switch from OpenCode: the conversation so far (handoff.go)
		content = append([]map[string]any{{"type": "text", "text": c.meta.Handoff}}, content...)
	}
	if strings.TrimSpace(in.Text) != "" {
		content = append(content, map[string]any{"type": "text", "text": in.Text})
	}
	it := &Item{ID: itemID, Kind: "user", Text: in.Text, Images: thumbs, Files: refs, Secrets: in.secretIDs, From: in.From, Re: in.re, State: "queued", Member: in.Member}
	message := map[string]any{"type": "user", "message": map[string]any{"role": "user", "content": content}}
	if l := c.loosen(itemID, &in); l != nil {
		it.Takeable, message["uuid"] = true, l.uuid
	}
	c.putMessage(it, in.again)
	c.queued = append(c.queued, itemID)
	was := c.meta
	if err := c.proc.tell(message, func(error) {
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.meta.Engine == "" && c.session() == was.session() { // what went with it goes with the next one
			c.meta.Handoff, c.meta.AfterCompact = cmp.Or(c.meta.Handoff, was.Handoff), cmp.Or(c.meta.AfterCompact, was.AfterCompact)
			c.meta.MovedFrom, c.meta.Told, c.meta.TasksTold = cmp.Or(c.meta.MovedFrom, was.MovedFrom), was.Told, was.TasksTold
			c.meta.Heard, c.meta.PromptRev, c.meta.RulesTold, c.meta.RulesIn = was.Heard, was.PromptRev, was.RulesTold, was.RulesIn
		}
	}); err != nil {
		// It has died, or is about to: the message isn't left waiting for it, and what's left of it goes.
		c.queued = c.queued[:len(c.queued)-1]
		cp := *it
		cp.State = "failed"
		c.put(&cp)
		c.proc.end()
		return 500, errBody("couldn't reach Claude: " + err.Error())
	}
	if handoff {
		c.meta.Handoff = ""
	}
	if after {
		c.meta.AfterCompact = ""
	}
	if moved {
		c.meta.MovedFrom = ""
	}
	c.meta.Told, c.meta.TasksTold = told, tasksTold
	c.gaveRules(in, itemID)
	if !c.meta.Started {
		c.meta.Heard = c.promptHeard()
	} else if !command {
		c.meta.Heard = c.hears()
	}
	if note || !c.meta.Started { // told, or a new session, which starts with the prompt as it is
		c.meta.PromptRev = promptRev
	}
	c.meta.Updated = time.Now()
	c.lastUse = time.Now()
	if !c.busy() {
		c.startTurnIfIdle()
		if starting {
			c.setStatus("starting", "Starting Claude")
		} else {
			c.setStatus("thinking", "")
		}
	}
	c.emitState()
	c.emitMeta()
	return 200, map[string]any{"ok": true, "id": itemID}
}

func interrupt(id string) (int, any) {
	c := getChat(id)
	if c == nil {
		return 404, errBody("No such chat")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if of := getChat(c.meta.Of); of != nil && !c.busy() { // a task that waits: for its turn to merge, or after an error
		go of.stopWaiting(c.meta.Task)
	}
	if c.compacting != nil {
		c.compacting.stopped = true
	}
	if !c.busy() {
		c.endWait()
	}
	c.easing = false     // it's the user's now
	if c.naming != nil { // the agent hasn't the message yet: it gets it now, and is stopped
		c.naming.stop()
		return 200, map[string]bool{"ok": true}
	}
	c.stopTurn()
	return 200, map[string]bool{"ok": true}
}

// stopTurn asks the agent to break off what it's doing. Caller holds c.mu.
func (c *Chat) stopTurn() {
	if !c.busy() {
		return
	}
	switch {
	case c.starting != nil:
		c.stopStart()
		return
	case c.meta.Engine == engineOpenCode:
		c.ocInterrupt()
	case c.meta.Engine == engineCodex:
		c.cxInterrupt()
	case c.meta.Engine == engineAntigravity:
		c.agInterrupt()
	case c.proc == nil:
		return
	case c.proc.in.stuck(): // it wouldn't hear of it
		c.proc.stop()
	default:
		c.proc.control(map[string]any{"subtype": "interrupt"})
	}
	c.setStatus(c.state.Status, "Stopping…")
}

func answer(id string, body json.RawMessage) (int, any) {
	c := getChat(id)
	if c == nil {
		return 404, errBody("No such chat")
	}
	var in struct {
		RequestID string            `json:"request_id"`
		Allow     bool              `json:"allow"`
		Answers   map[string]string `json:"answers"`
		Message   string            `json:"message"`
	}
	if err := json.Unmarshal(body, &in); err != nil {
		return 400, errBody("bad request")
	}
	if strings.HasPrefix(in.RequestID, reviewPrefix) && (in.Allow || strings.TrimSpace(in.Message) != "") && c.reviewPending(in.RequestID) {
		if err := c.agentUp(); err != nil {
			return 502, errBody(err.Error())
		}
	}
	c.mu.Lock()
	itemID, ok := c.asks[in.RequestID]
	it := c.item(itemID)
	if !strings.HasPrefix(in.RequestID, reviewPrefix) && (!ok || it == nil || it.State != "pending") { // answered already, the turn ended, or taken back for a talk
		c.mu.Unlock()
		return c.answerHeld(in.RequestID, in.Allow, in.Answers, in.Message)
	}
	defer c.mu.Unlock()
	if strings.HasPrefix(in.RequestID, reviewPrefix) {
		return c.answerReview(in.RequestID, in.Allow, in.Message)
	}
	if err := c.replyAsk(it, in.Allow, in.Answers, in.Message); err != nil {
		return 502, errBody(err.Error())
	}
	cp := *it
	cp.State = "allowed"
	if len(in.Answers) > 0 {
		cp.State, cp.Answer = "answered", strings.Join(answersOnly(in.Answers), ", ")
	}
	if !in.Allow {
		cp.State, cp.Answer = "denied", in.Message
	}
	delete(c.asks, in.RequestID)
	c.put(&cp)
	if len(c.asks) == 0 {
		c.setStatus("working", "")
	}
	return 200, map[string]bool{"ok": true}
}

// replyAsk gives the agent the user's word on a request it waits over. Caller holds c.mu.
func (c *Chat) replyAsk(it *Item, allow bool, answers map[string]string, message string) error {
	req := it.RequestID
	switch {
	case c.meta.Engine == engineCodex:
		return c.cxAnswer(req, allow, answers, message)
	case c.meta.Engine == engineAntigravity:
		return c.agAnswer(req, allow, answers, message)
	case c.meta.Engine != "" && strings.HasPrefix(req, "frm_"):
		if !allow {
			answers = nil
		} else if answers == nil {
			answers = map[string]string{}
		}
		return c.ocAnswer(req, answers, message)
	case c.meta.Engine != "":
		return c.ocReply(req, allow, message)
	case c.proc == nil:
		return errors.New("Claude isn't running any more")
	}
	resp := map[string]any{"behavior": "deny", "message": cmp.Or(message, "The user said no.")}
	if allow {
		input := map[string]any{}
		json.Unmarshal(it.Input, &input)
		if len(answers) > 0 {
			input["answers"] = answers
		}
		resp = map[string]any{"behavior": "allow", "updatedInput": input}
	}
	c.proc.write(map[string]any{"type": "control_response", "response": map[string]any{
		"subtype": "success", "request_id": req, "response": resp}})
	return nil
}

func patchChat(id string, body json.RawMessage) (int, any) {
	c := getChat(id)
	if c == nil {
		return 404, errBody("No such chat")
	}
	var in struct {
		Model  *string `json:"model"`
		Effort *string `json:"effort"` // "" is the model's usual; not given, it stays if another model of the agent has it
		GoOn   bool    `json:"go_on"`  // with Model: it takes up what's under way or broke off (switching.go)
		Title  *string `json:"title"`
	}
	json.Unmarshal(body, &in)
	c.mu.Lock()
	defer c.mu.Unlock()
	if in.Title != nil && strings.TrimSpace(*in.Title) != "" {
		c.meta.Title, c.meta.Titled = clip(oneLine(*in.Title), 80), true
	}
	if in.Model != nil || in.Effort != nil {
		model := c.meta.Model
		if in.Model != nil {
			model = *in.Model
		}
		effort := keepsLevel(c.meta.Effort, c.meta.Model, model)
		if in.Effort != nil {
			effort = *in.Effort
		}
		was := c.meta.Model
		status, resp := c.changeModel(model, effort, in.GoOn)
		if status == 200 {
			noteSwitched(was, model, true)
		}
		return status, resp
	}
	c.emitMeta()
	c.scheduleSave()
	return 200, c.summary().wire()
}

// resetChat starts a new Claude session for the chat: Claude forgets the conversation, the
// history stays on the Mac, folded above a "fresh" item as above a compact (the user asked),
// and the old session's transcript stays on the Mac.
func resetChat(id string) (int, any) {
	c := getChat(id)
	if c == nil {
		return 404, errBody("No such chat")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.busy() {
		return 409, coded(whyBusy, errBody("It's working: stop it first"))
	}
	c.startOver()
	return 200, map[string]bool{"ok": true}
}

// startOver is resetChat's work; the caller holds c.mu, and the chat is idle.
func (c *Chat) startOver() {
	if c.proc != nil {
		c.proc.stop()
		c.proc = nil // it is idle; its exit has nothing to finish
		c.endBackground()
	}
	c.dropReviews()
	c.meta.Session, c.meta.Started = newUUID(), false
	if c.meta.Engine != "" {
		c.letGo()
		c.meta.Session = "" // the next message starts a new one there
	}
	c.meta.Told, c.meta.MovedFrom = choices{}, ""
	c.forgets()
	c.meta.ContextTokens, c.meta.NextCompact, c.meta.AfterCompact = 0, 0, ""
	c.put(&Item{ID: c.newID("n"), Kind: "fresh", Text: freshText, Session: c.meta.Session})
	c.emitMeta()
	c.scheduleSave()
}

// deleteChat takes the chat out of the list: it moves to chats/deleted/, its pictures and files
// stay where they are, and Claude's own transcript stays (`claude --resume`). With trash, its
// folder (an idea's, or a project's in ~/Dev) goes to the Mac's Trash first (archive.go).
func deleteChat(id string, trash bool) (int, any) {
	oneChatMu.Lock()
	defer oneChatMu.Unlock()
	return dropChat(id, trash)
}

// dropChat: caller holds oneChatMu.
func dropChat(id string, trash bool) (int, any) {
	c := getChat(id)
	if c == nil {
		return 200, map[string]bool{"ok": true}
	}
	if trash || c.isTopic() {
		defer c.standStill()()
	}
	landed, ok := c.noLanding()
	if !ok {
		return 409, coded(whyBusy, errBody("It's working: stop it first"))
	}
	defer landed()
	c.mu.Lock()
	if c.proc != nil {
		c.proc.stop()
	}
	c.letGo()
	home := c.savedIn()
	// Where everything goes is written down before and after it does, in the chat where it still is: one that can't be moved to the
	// deleted ones then, or a server that ends in the middle, leaves a chat that can be deleted again and still knows it all.
	gone := c.deleting()
	if p, ok := placeOf(c.meta.Project); ok && trash && !c.isTopic() && isConnected(c.meta.Project) {
		gone.Place = &p
	}
	c.meta.Deleted = gone
	err := c.writeLocked()
	var moved []movedAway
	switch {
	case err != nil:
		err = errors.New("The chat can't be moved to the deleted ones: " + diskTrouble(err)) // nothing has moved, and what does couldn't be noted
	case c.isTopic():
		moved, err = trashTopic(c.projectDir())
	case trash:
		moved, err = removeProject(c.meta.Project, c.projectDir())
	}
	gone.Moved = append(gone.Moved, moved...)
	if err == nil && trash && !c.isTopic() {
		gone.Tasks = moveTasks(c.folderKey(), gone.Tasks)
		dropFolderState(c.folderKey())
	}
	if err != nil {
		if len(gone.Moved) == 0 && gone.Tasks == "" {
			c.meta.Deleted = nil
		}
		c.scheduleSave()
		c.mu.Unlock()
		return 500, errBody(err.Error())
	}
	if err := c.writeLocked(); err != nil {
		log.Printf("chat %s: where its folder went isn't written yet: %v", id, err)
	}
	for _, j := range c.auto().Jobs {
		if i := c.todoAt(j.Task); i >= 0 {
			if r := getChat(c.todos[i].Room); r != nil {
				r.mu.Lock()
				if r.proc != nil {
					r.proc.stop()
				}
				r.letGo()
				r.mu.Unlock()
			}
		}
	}
	c.endWait() // if it's ever brought back
	c.deleted = true
	err = c.writeLocked() // the only one is in chats/
	if err == nil && len(c.pages) > 0 {
		if err = os.Rename(filepath.Join(home, id), filepath.Join(deletedDir(), id)); err == nil {
			for _, p := range c.pages {
				p.path = pagePath(deletedDir(), id, p.Page)
			}
		}
	}
	if err != nil {
		c.deleted = false // Deleted stays: its folder and tasks are gone already
		c.mu.Unlock()
		return 500, errBody("The chat can't be moved to the deleted ones: " + diskTrouble(err))
	}
	c.file.remove(home, false)
	c.mu.Unlock()
	chatsMu.Lock()
	delete(chats, id)
	delete(topics, id)
	goneChats[id] = c
	chatsMu.Unlock()
	listChanged()
	return 200, map[string]bool{"ok": true}
}

// ---- slash commands, as Claude reported them at startup ----

type Command struct {
	Name         string `json:"name"`
	Description  string `json:"description"`
	ArgumentHint string `json:"argumentHint,omitempty"`
}

var (
	cmdMu    sync.Mutex
	commands = map[string][]Command{}
)

func setCommands(project string, cs []Command) {
	cmdMu.Lock()
	defer cmdMu.Unlock()
	if !strings.HasPrefix(project, topicMark) {
		commands[project] = cs
	}
	commands["*"] = cs
}

func commandsFor(project string) []Command {
	cmdMu.Lock()
	defer cmdMu.Unlock()
	if cs, ok := commands[project]; ok {
		return cs
	}
	return commands["*"]
}

// ---- subscription limits, from Claude's rate_limit_event ----

var (
	limitsMu sync.Mutex
	limits   json.RawMessage
)

func setLimits(raw json.RawMessage) {
	if len(raw) == 0 {
		return
	}
	claudeLimitsSeen(raw)
	limitsMu.Lock()
	raw = keepWeeks(limits, raw)
	changed := !bytes.Equal(limits, raw)
	limits = raw
	limitsMu.Unlock()
	if changed {
		os.WriteFile(limitsPath(), raw, 0o600) // a restart keeps showing them
		go listChanged()
	}
}

func limitsPath() string { return filepath.Join(stateDir, "limits.json") }

func loadLimits() {
	if raw, err := os.ReadFile(limitsPath()); err == nil && json.Valid(raw) {
		limits = raw
	}
}

func currentLimits() json.RawMessage {
	limitsMu.Lock()
	defer limitsMu.Unlock()
	return limits
}

// idleFor is how long a Claude nobody uses stays up (the user asked, Dec 17: a day, so a chat
// picked up again the same day answers without a resume; it was 20 minutes).
const idleFor = 24 * time.Hour

// reapIdle stops Claude processes nobody used for a while; the next message resumes the chat.
func reapIdle() {
	for range time.Tick(time.Minute) {
		for _, c := range everyChat() {
			c.mu.Lock()
			if c.proc != nil && !c.busy() && !c.busyInBackground() && time.Since(c.lastUse) > c.idleAfter(idleFor) {
				log.Printf("chat %s: idle, stopping claude", c.meta.ID[:8])
				c.proc.stop()
				c.proc = nil // a message that comes before it has ended starts another
				c.endBackground()
				c.emitState()
				listChanged()
			}
			c.reapAntigravity()
			c.mu.Unlock()
		}
		reapCodex()
		reapOpenCode()
		renamesDue()
	}
}

func newUUID() string {
	b := make([]byte, 16)
	rand.Read(b)
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

func mustJSON(v any) json.RawMessage {
	b, _ := json.Marshal(v)
	return b
}

// ---- images ----

// The chat keeps small thumbnails; the pictures as sent are kept beside it, so the phone can
// open them full size.

func imagesDir(chatID string) string { return filepath.Join(stateDir, "images", safeName(chatID)) }

func imagePath(chatID, itemID string, n int) string {
	return filepath.Join(imagesDir(chatID), fmt.Sprintf("%s-%d", safeName(itemID), n))
}

// safeName keeps an id usable as a file name.
func safeName(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' {
			return r
		}
		return -1
	}, s)
}

func saveImages(chatID, itemID string, images []imageIn) {
	if len(images) == 0 {
		return
	}
	if err := os.MkdirAll(imagesDir(chatID), 0o700); err != nil {
		log.Printf("chat %s: images: %v", chatID[:8], err)
		return
	}
	for n, im := range images {
		data, err := base64.StdEncoding.DecodeString(im.Data)
		if err != nil {
			continue
		}
		if err := os.WriteFile(imagePath(chatID, itemID, n), data, 0o600); err != nil {
			log.Printf("chat %s: images: %v", chatID[:8], err)
		}
	}
}

// smallSide is the longer side of a message's picture as the chat shows it: sharp at 220 points on any screen, some 60 KB.
const smallSide = 800

// chatImage answers GET /api/chats/:id/image?item=&n=&small=1. The small one is made anew each time: a device keeps it, so it's asked for once.
func chatImage(chatID, itemID, nStr string, small bool) (int, any) {
	n, err := strconv.Atoi(nStr)
	if err != nil || n < 0 || itemID == "" {
		return 400, errBody("bad request")
	}
	path := imagePath(chatID, itemID, n)
	if _, err := os.Stat(path); err != nil {
		return 404, errBody("This picture isn't kept on the " + computer)
	}
	data, err := preparePicture(path) // a tool's screenshot can be big
	if err != nil {
		return 404, errBody(err.Error())
	}
	if size, _, err := image.DecodeConfig(bytes.NewReader(data)); small && err == nil && len(data) > smallAsItIs && max(size.Width, size.Height) > smallSide {
		if s := smaller(path, data, size.Width, size.Height, smallSide, smallSide); s != nil && len(s) < len(data) {
			data = s
		}
	}
	return 200, map[string]string{"data": base64.StdEncoding.EncodeToString(data), "media_type": http.DetectContentType(data)}
}

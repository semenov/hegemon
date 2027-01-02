package main

import (
	"cmp"
	"encoding/json"
	"regexp"
	"slices"
	"strings"
	"time"
)

// What goes to an app, in types of its own (docs/protocol.md, Types). What a chat, a task and an item have on disk and in memory is the server's
// matter: a field added there reaches no app until it's here too, and one there may be renamed. Filled in this file alone, as the last thing before
// it's sent; what the server knows better than an app is worked out here as well: whose words an item is, how a task stands, what a question's ready
// answers are, which agent it is, into which card an item folds. Before, each app had these rules once more (docs/protocol-review.md, 7 and 8).
//
// Small types in which all is for the app are the same on both sides (sharedTypes in wire_test.go). A field that apps from before can't read a row
// without stays without `omitempty`: id, kind; text; project, title, status, running; on, task (TestOldAppsNeed).

type wireItem struct {
	ID         string          `json:"id"`
	Kind       string          `json:"kind"`
	Text       string          `json:"text,omitempty"`
	State      string          `json:"state,omitempty"`
	TS         time.Time       `json:"ts"`
	Images     []string        `json:"images,omitempty"`
	Files      []FileRef       `json:"files,omitempty"`
	Secrets    []string        `json:"secrets,omitempty"`
	Takeable   bool            `json:"takeable,omitempty"`
	From       string          `json:"from,omitempty"`
	Re         string          `json:"re,omitempty"`
	Chat       string          `json:"chat,omitempty"`
	Todo       *wireTodo       `json:"todo,omitempty"`
	Tool       string          `json:"tool,omitempty"`
	ToolID     string          `json:"tool_id,omitempty"`
	Input      json.RawMessage `json:"input,omitempty"`
	InputRaw   string          `json:"input_raw,omitempty"`
	Title      string          `json:"title,omitempty"`
	TitleRu    string          `json:"title_ru,omitempty"`
	Result     string          `json:"result,omitempty"`
	Pictures   int             `json:"pictures,omitempty"`
	Parent     string          `json:"parent,omitempty"`
	Bg         *Background     `json:"bg,omitempty"`
	RequestID  string          `json:"request_id,omitempty"`
	Answer     string          `json:"answer,omitempty"`
	Summary    string          `json:"summary,omitempty"`
	Auto       bool            `json:"auto,omitempty"`
	News       []NewsLine      `json:"news,omitempty"`
	Settled    string          `json:"settled,omitempty"`
	Answers    string          `json:"answers,omitempty"`
	By         *Author         `json:"by,omitempty"`
	DurationMS int64           `json:"duration_ms,omitempty"`
	CostUSD    float64         `json:"cost_usd,omitempty"`
	About      string          `json:"about,omitempty"`
	Session    string          `json:"session,omitempty"`
	Turns      int             `json:"turns,omitempty"`
	Member     string          `json:"member,omitempty"`
	Error      string          `json:"error,omitempty"`
	SignIn     string          `json:"signin,omitempty"`
	PayAt      string          `json:"pay,omitempty"` // with Error (payless)
	Until      int64           `json:"until,omitempty"`
	Limit      bool            `json:"limit,omitempty"`
	GoesOn     int64           `json:"goes_on,omitempty"`
	Cut        bool            `json:"cut,omitempty"`

	// Worked out here.
	Role     string   `json:"role,omitempty"`     // user: whose words (roleOf)
	Fold     string   `json:"fold,omitempty"`     // the item whose card it's in (folds)
	Question string   `json:"question,omitempty"` // text, once it's done: the question it ends with
	Replies  []string `json:"replies,omitempty"`  // and the ready answers to it
	Tail     string   `json:"tail,omitempty"`     // with replies: the end of Text that these two are shown instead of
}

// What isn't plain prose at the beginning of a line, trimmed: a heading, a rule, a picture alone, an item of a list. As MD.parse in the app.
var (
	otherThanProse = regexp.MustCompile(`^(#{1,6} |[-*+] |\d{1,3}[.)] |(?:---|\*\*\*|___)$|!\[[^\]]*\]\(.+\)$)`)
	tableRule      = regexp.MustCompile(`^\|[|: -]*-[|: -]*$`)
	keyOnly        = regexp.MustCompile(`^` + keyPattern + `$`)
)

// The roles of a "user" item.
const (
	roleUser     = "user"     // the user's own words
	roleQuestion = "question" // another task's question to the chat
	roleLetter   = "letter"   // another agent's or a program's words
	roleNews     = "news"     // the app's, of the tasks: Item.News
	roleNudge    = "nudge"    // the app has told the agent to go on
)

// roleOf is whose words a "user" item is. The apps from before Dec 31 have the same rules (AgentTalk.swift, NewsCard.swift).
func roleOf(it *Item) string {
	program := func(l NewsLine) bool { return l.What == newsSaid || l.What == newsRefused }
	news := newsItem(it.ID)
	if news && strings.HasPrefix(it.ID, "u-"+newsPrefix+"s") { // a program's message alone
		news = false
		for _, l := range it.News {
			news = news || !program(l)
		}
	}
	switch {
	case news:
		return roleNews
	case it.From == "" || it.From == fromList:
		return roleUser
	case it.From == fromRestart, it.From == fromSwitch, it.From == fromSignIn, it.From == fromLimit, it.From == fromCheck, it.From == "Before the next task": // the last until Dec 23
		return roleNudge
	case it.From == fromTasks: // the task's text, changed by the user while it was done, or the app's own word
		exact, _ := ruTable()
		if key, ok := strings.CutSuffix(it.Text, " is cancelled."); exact[it.Text] != "" || ok && keyOnly.MatchString(key) {
			return roleNudge
		}
		return roleUser
	case it.asksChat():
		return roleQuestion
	}
	return roleLetter
}

// wire is the item as an app gets it: fold as folds has it.
func (it *Item) wire(fold string) *wireItem {
	w := &wireItem{
		ID: it.ID, Kind: it.Kind, Text: it.Text, State: it.State, TS: it.TS, Images: it.Images, Files: it.Files, Secrets: it.Secrets, Takeable: it.Takeable,
		From: it.From, Re: it.Re, Chat: it.Chat, Tool: it.Tool, ToolID: it.ToolID, Input: it.Input, InputRaw: it.InputRaw,
		Title: it.Title, TitleRu: it.TitleRu, Result: it.Result, Pictures: it.Pictures, Parent: it.Parent, Bg: it.Bg,
		RequestID: it.RequestID, Answer: it.Answer, Summary: it.Summary, Auto: it.Auto, News: it.News, Settled: it.Settled,
		Answers: it.Answers, By: it.By, DurationMS: it.DurationMS, CostUSD: it.CostUSD, About: it.About, Session: it.Session,
		Turns: it.Turns, Error: it.Error, SignIn: it.SignIn, Until: it.Until, Limit: it.Limit, GoesOn: it.GoesOn, Cut: it.Cut, Member: it.Member, Fold: fold,
	}
	if it.Todo != nil {
		t := it.Todo.wire()
		w.Todo = &t
	}
	w.Error, w.PayAt = payless(it.Error)
	switch {
	case it.Kind == "user":
		w.Role = roleOf(it)
	case it.Kind == "text" && len(it.Text) < 400 && isLimit(it.Text): // Claude says its limit is used up as an answer, too
		w.Text, _ = payless(it.Text)
	case it.Kind == "text" && it.Parent == "" && it.State != "streaming":
		w.Question, w.Replies, w.Tail = asksWith(it.Text)
	}
	return w
}

// wireItems is a chat's items for an app, in their order; all is the conversation they're the end of, as shown.
func wireItems(items, all []*Item) []*wireItem {
	in := folds(all)
	out := make([]*wireItem, len(items))
	for i, it := range items {
		out[i] = it.wire(in[it.ID])
	}
	return out
}

func wireJSON(items []*Item) []byte { return mustJSON(wireItems(items, items)) }

// asksWith is the question a finished answer ends with, if that's plain prose, its ready answers, and the end of the text that is these two.
// Nothing without ready answers: a question alone stays ordinary text.
func asksWith(text string) (question string, replies []string, tail string) {
	body, replies := splitReplies(text)
	if len(replies) == 0 {
		return "", nil, ""
	}
	if question = proseEnd(body); question != "" {
		return question, replies, text[strings.LastIndex(body, question):]
	}
	return "", replies, text[len(body):]
}

// proseEnd is a text's last paragraph, "" if that's something else than plain prose. As QuickReplies.question in the app.
func proseEnd(body string) string {
	s := strings.TrimSpace(body)
	s = strings.TrimSpace(s[strings.LastIndex(s, "\n\n")+1:])
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		t := strings.TrimSpace(l)
		if t == "" || strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") || strings.HasPrefix(t, ">") || otherThanProse.MatchString(t) ||
			strings.HasPrefix(t, "|") && i+1 < len(lines) && tableRule.MatchString(strings.TrimSpace(lines[i+1])) {
			return ""
		}
	}
	return s
}

// folds is which items stand inside another one's card, by ID: what the chat did for a task's question, or about news of the tasks, up to the turn's
// end. Never what's for the user. items: as the apps are shown them.
func folds(items []*Item) map[string]string {
	in := exchanges(items)
	for i, n := range items {
		if n.Kind != "user" || roleOf(n) != roleNews {
			continue
		}
		said := false
		add := func(it *Item) {
			if in == nil {
				in = map[string]string{}
			}
			if in[it.ID] == "" {
				in[it.ID] = n.ID
			}
		}
	turn:
		for _, it := range items[i+1:] {
			switch {
			case it.Kind == "fresh", it.Kind == "user" && it.State != "queued":
				break turn
			case it.Kind == "turn":
				if !said && it.Error == "" {
					add(it)
				}
				break turn
			case it.Kind == "thinking", it.Kind == "tool", it.Kind == "text" && it.Parent != "":
				add(it)
			case it.Kind == "text", it.Kind == "ask":
				said = true
			}
		}
	}
	for id, card := range in {
		if id == card { // the question itself
			delete(in, id)
		}
	}
	return in
}

// refold is into which card an item goes that is about to be sent, and those of its turn the apps have elsewhere than where they belong with it: the
// end of a turn may say that what came after the user's message was still about the task's question. Caller holds c.mu.
func (c *Chat) refold(it *Item) (fold string, moved []*Item) {
	turn := c.turnAround(it.ID)
	if turn == nil {
		return "", nil
	}
	in := folds(turn)
	if c.folded == nil {
		c.folded = map[string]string{}
	}
	c.folded[it.ID] = in[it.ID]
	for _, x := range turn {
		if was, sent := c.folded[x.ID]; sent && was != in[x.ID] {
			moved = append(moved, x)
		}
	}
	if len(moved) == 0 && it.Kind == "turn" && it.State != "quiet" {
		c.folded = nil
	}
	return in[it.ID], moved
}

// turnAround is the turn an item stands in, as it's shown; nil without a card in it to fold into. Caller holds c.mu.
func (c *Chat) turnAround(id string) (turn []*Item) {
	at, ok := c.index[id]
	if !ok {
		return nil
	}
	over := func(it *Item) bool { return it.Kind == "turn" && it.State != "quiet" || it.Kind == "fresh" }
	from, to := at, at
	for from > 0 && !over(c.items[from-1]) {
		from--
	}
	for to < len(c.items)-1 && !over(c.items[to]) {
		to++
	}
	if !slices.ContainsFunc(c.items[from:to+1], func(it *Item) bool { return it.asksChat() || newsItem(it.ID) }) {
		return nil
	}
	for _, it := range c.items[from : to+1] {
		if !it.Veiled && !it.inThread() {
			turn = append(turn, it)
		}
	}
	return turn
}

// ---- tasks ----

type wireTodo struct {
	ID         string         `json:"id"`
	Key        string         `json:"key,omitempty"`
	Text       string         `json:"text"`
	Title      string         `json:"title,omitempty"`
	Created    int64          `json:"created"`
	Thumb      string         `json:"thumb,omitempty"`
	Pictures   int            `json:"pictures,omitempty"`
	Files      []FileRef      `json:"files,omitempty"`
	Secrets    int            `json:"secrets,omitempty"`
	Auto       bool           `json:"auto"`
	Go         bool           `json:"go,omitempty"`
	ReadOnly   bool           `json:"readonly"`
	Alone      bool           `json:"alone"`
	Model      string         `json:"model"`
	Effort     string         `json:"effort,omitempty"`
	Chosen     bool           `json:"chosen,omitempty"`
	Cost       float64        `json:"cost,omitempty"`
	Room       string         `json:"room,omitempty"`
	Sent       bool           `json:"sent,omitempty"`
	With       []string       `json:"with,omitempty"`
	Running    bool           `json:"running,omitempty"`
	Skipped    string         `json:"skipped,omitempty"`
	Failed     bool           `json:"failed,omitempty"`
	SignIn     string         `json:"signin,omitempty"`
	PayAt      string         `json:"pay,omitempty"` // with Failed (payless)
	Follows    bool           `json:"follows,omitempty"`
	Ready      bool           `json:"ready,omitempty"`
	Place      *wirePlace     `json:"place,omitempty"`
	Continues  *Continued     `json:"continues,omitempty"`
	Steps      []TaskStep     `json:"steps,omitempty"`
	Events     []TaskEvent    `json:"events,omitempty"`
	Until      int64          `json:"until,omitempty"`
	Limit      bool           `json:"limit,omitempty"`
	Spare      int            `json:"spare,omitempty"`
	Cap        int            `json:"cap,omitempty"`
	Pace       *Paced         `json:"pace,omitempty"`
	Merge      string         `json:"merge,omitempty"`
	Background []BgTask       `json:"background,omitempty"`
	Work       *TaskWork      `json:"work,omitempty"`
	Replies    []string       `json:"replies,omitempty"`
	Answer     string         `json:"answer,omitempty"`
	AnswerWith *Attached      `json:"enclosed,omitempty"`
	Waits      string         `json:"waits,omitempty"`
	Result     string         `json:"result,omitempty"`
	Done       int64          `json:"done,omitempty"`
	By         string         `json:"by,omitempty"`
	Member     string         `json:"member,omitempty"`
	Talk       bool           `json:"talk,omitempty"`
	Began      int64          `json:"began,omitempty"`
	Usual      []int          `json:"usual,omitempty"`
	Talking    *wireSince     `json:"talking,omitempty"`
	Thread     []TalkLine     `json:"thread,omitempty"`
	Parked     bool           `json:"parked,omitempty"`
	Relay      string         `json:"relay,omitempty"`
	Long       []LongTask     `json:"long,omitempty"`
	Keeps      string         `json:"keeps,omitempty"`
	Lines      []LineView     `json:"things,omitempty"`
	MergeAt    int64          `json:"finished,omitempty"`
	Cancelled  bool           `json:"cancelled,omitempty"`
	Left       string         `json:"left,omitempty"`
	Lost       *Named         `json:"lost,omitempty"`
	Undoing    *Undoing       `json:"undoing,omitempty"`
	Undone     int64          `json:"undone,omitempty"`
	MergeAfter *Named         `json:"behind,omitempty"`
	Answering  *wireSince     `json:"answering,omitempty"`
	Stands     string         `json:"stands,omitempty"`
	Made       []wireMade     `json:"made,omitempty"`
	Awaits     []Linked       `json:"awaits,omitempty"`
	Next       []Linked       `json:"next,omitempty"`
	Requests   []*wireRequest `json:"requests,omitempty"`

	// Worked out here.
	Stage    string `json:"stage"`              // how it stands (stage)
	Engine   string `json:"engine"`             // whose model Model is: "claude", "codex", "opencode", "antigravity"
	Question string `json:"question,omitempty"` // the end of Skipped, if that's a question in plain prose
}

type wirePlace struct {
	By  string `json:"by,omitempty"`
	To  string `json:"to,omitempty"`
	Why string `json:"why,omitempty"`
}

// wireSince: something goes on since then (unix ms), the rest is the server's.
type wireSince struct {
	At int64 `json:"at"`
}

type wireMade struct {
	Kind    string `json:"kind"`
	ID      string `json:"id"`
	Name    string `json:"name,omitempty"`
	State   string `json:"state,omitempty"`
	Why     string `json:"why,omitempty"`
	Trouble string `json:"trouble,omitempty"`
	At      int64  `json:"at"`
	Ended   int64  `json:"ended,omitempty"`
	Stopped int64  `json:"stopped,omitempty"`
}

// How a task stands, as the lists have it and what it's counted as.
const (
	stageNew       = "new"       // nobody has begun it
	stageRunning   = "running"   // it's being done
	stageWaiting   = "waiting"   // begun, and waits for a long command, for others' work, for its merge
	stageNeedsYou  = "needs_you" // for the person
	stageDone      = "done"
	stageReview    = "review" // done, and its branch is with the reviewers (requests.go)
	stageCancelled = "cancelled"
)

// stage goes by what forApp, short and todoList have filled in. The apps from before Dec 31 have the same rules (Todo.standing).
func (t *Todo) stage() string {
	answered := t.Answer != "" || t.AnswerWith != nil
	switch {
	case t.Done != 0 && t.Cancelled:
		return stageCancelled
	case t.inReview():
		return stageReview
	case t.Done != 0:
		return stageDone
	case t.Skipped != "":
		return stageNeedsYou
	case t.Running:
		// Its place isn't free. One done with others in a session stays with them, on their card.
		if len(t.With) == 0 && (len(t.Long) > 0 && t.Keeps != "" || t.Merge == "waits") {
			return stageWaiting
		}
		return stageRunning
	case t.Sent, t.Parked && !t.Go && !answered, t.MergeAt > 0 && !answered:
		return stageWaiting
	}
	return stageNew
}

// engineName is the agent a model's value belongs to, always by a name.
func engineName(engine string) string { return cmp.Or(engine, agentClaude) }

// wire is the task as an app gets it; t has been through forApp or short.
func (t Todo) wire() wireTodo {
	w := wireTodo{
		ID: t.ID, Key: t.Key, Text: t.Text, Title: t.Title, Created: t.Created, Thumb: t.Thumb, Pictures: t.Pictures, Files: t.Files, Secrets: t.Secrets,
		Auto: t.Auto, Go: t.Go, ReadOnly: t.ReadOnly, Alone: t.Alone, Model: t.Model, Effort: t.Effort, Chosen: t.Chosen, Cost: t.Cost, Room: t.Room,
		Sent: t.Sent, With: t.With, Running: t.Running, Skipped: t.Skipped, Failed: t.Failed, SignIn: t.SignIn, Follows: t.Follows, Ready: t.Ready,
		Continues: t.Continues, Steps: t.Steps, Events: t.Events, Until: t.Until, Limit: t.Limit, Spare: t.Spare, Cap: t.Cap, Pace: t.Pace, Merge: t.Merge,
		Background: t.Background, Work: t.Work, Replies: t.Replies, Answer: t.Answer, AnswerWith: t.AnswerWith, Waits: t.Waits, Result: t.Result,
		Done: t.Done, By: t.By, Talk: t.Talk, Began: t.Began, Usual: t.Usual, Thread: t.Thread, Parked: t.Parked, Relay: t.Relay, Long: t.Long,
		Keeps: t.Keeps, Lines: t.Lines, MergeAt: t.MergeAt, Cancelled: t.Cancelled, Left: t.Left, Undoing: t.Undoing, Undone: t.Undone,
		MergeAfter: t.MergeAfter, Stands: t.Stands, Awaits: t.Awaits, Next: t.Next, Member: t.Member,
		Stage: t.stage(), Engine: engineName(engineOf(t.Model)),
	}
	if t.Failed {
		w.Skipped, w.PayAt = payless(t.Skipped)
	} else if t.Skipped != "" {
		w.Question = proseEnd(t.Skipped)
	}
	if p := t.Place; p != nil {
		w.Place = &wirePlace{p.By, p.To, p.Why}
	}
	if t.Talking != nil {
		w.Talking = &wireSince{t.Talking.At}
	}
	if t.Answering != nil {
		w.Answering = &wireSince{t.Answering.At}
	}
	if t.Lost != nil {
		w.Lost = &Named{t.Lost.Key, t.Lost.Name}
	}
	for _, r := range t.Requests {
		w.Requests = append(w.Requests, r.wire())
	}
	for _, m := range t.Made {
		w.Made = append(w.Made, wireMade{m.Kind, m.ID, m.Name, m.State, m.Why, m.Trouble, m.At, m.Ended, m.Stopped})
	}
	return w
}

func wireTodos(list []Todo) []wireTodo {
	out := make([]wireTodo, len(list))
	for i, t := range list {
		out[i] = t.wire()
	}
	return out
}

// wireTask is a task with whose it is: a row of the list of all, of the history, one found by its key.
type wireTask struct {
	wireTodo
	Chat      string `json:"chat,omitempty"`       // the project's; none if that's deleted
	Project   string `json:"project"`              // the chat's name, as in the list
	ProjectID string `json:"project_id,omitempty"` // permanent (project_ids.go)
	Found     string `json:"found,omitempty"`
	Status    string `json:"status,omitempty"` // one found by its key, or GET /api/tasks: as it's stored
	Updated   int64  `json:"updated,omitempty"`
}

func (r TaskRow) wire() wireTask {
	return wireTask{wireTodo: r.Todo.wire(), Chat: r.Chat, Project: r.Project, ProjectID: r.ProjectID}
}

func wireHistory(rows []historyRow) []wireTask {
	out := make([]wireTask, len(rows))
	for i, r := range rows {
		out[i] = r.TaskRow.wire()
		out[i].Found = r.Found
	}
	return out
}

func (s storedTask) wire(chat string) wireTask {
	return wireTask{wireTodo: s.Todo.wire(), Chat: chat, Project: s.Project, ProjectID: projectID(s.Project), Status: s.Status, Updated: s.Updated}
}

// ---- chats ----

type wireMeta struct {
	ID            string         `json:"id"`
	Project       string         `json:"project"`
	ProjectID     string         `json:"project_id,omitempty"`
	Title         string         `json:"title"`
	Created       time.Time      `json:"created"`
	Updated       time.Time      `json:"updated"`
	Model         string         `json:"model,omitempty"`
	ModelID       string         `json:"model_id,omitempty"`
	Effort        string         `json:"effort,omitempty"`
	Engine        string         `json:"engine"` // always by a name; until Dec 31 none for Claude
	CostUSD       float64        `json:"cost_usd,omitempty"`
	SessionCost   float64        `json:"session_cost,omitempty"`
	SessionTurns  int            `json:"session_turns,omitempty"`
	SessionSince  int64          `json:"session_since,omitempty"`
	ContextTokens int            `json:"context_tokens,omitempty"`
	ContextWindow int            `json:"context_window,omitempty"`
	Archived      bool           `json:"archived,omitempty"`
	Pinned        bool           `json:"pinned,omitempty"`
	AnsweredAt    int64          `json:"answered_at,omitempty"`
	ReadAt        int64          `json:"read_at,omitempty"`
	Auto          *wireAuto      `json:"auto,omitempty"`
	TaskRules     string         `json:"task_rules,omitempty"`
	Questions     []wireQuestion `json:"questions,omitempty"`
	Holds         bool           `json:"holds,omitempty"`
	Of            string         `json:"of,omitempty"`
	Task          string         `json:"task,omitempty"`
	TopicOf       string         `json:"topic_of,omitempty"`
	ReadOnly      bool           `json:"read_only,omitempty"`
}

type wireQuestion struct {
	ID       string    `json:"id"`
	Text     string    `json:"text"`
	Replies  []string  `json:"replies"`
	Brief    *Brief    `json:"brief,omitempty"`
	Pictures []Picture `json:"pictures,omitempty"`
}

type wireAuto struct {
	On     bool      `json:"on"`
	Why    string    `json:"why,omitempty"`
	Until  int64     `json:"until,omitempty"`
	Spare  int       `json:"spare,omitempty"`
	Cap    int       `json:"cap,omitempty"`
	Pace   *Paced    `json:"pace,omitempty"`
	Behind string    `json:"behind,omitempty"`
	Hold   *Hold     `json:"hold,omitempty"`
	AtOnce int       `json:"at_once"`
	Serial string    `json:"serial,omitempty"`
	Few    *Few      `json:"few,omitempty"`
	Jobs   []wireJob `json:"jobs"`
}

type wireJob struct {
	Task string `json:"task"`
}

func (a *Auto) wire() *wireAuto {
	if a == nil {
		return nil
	}
	w := &wireAuto{On: a.On, Why: a.Why, Until: a.Until, Spare: a.Spare, Cap: a.Cap, Pace: a.Pace, Behind: a.Behind, Hold: a.Hold, AtOnce: a.AtOnce,
		Serial: a.Serial, Few: a.Few}
	if a.Jobs != nil {
		w.Jobs = []wireJob{}
	}
	for _, j := range a.Jobs {
		w.Jobs = append(w.Jobs, wireJob{j.Task})
	}
	return w
}

func (m ChatMeta) wire() wireMeta {
	w := wireMeta{ID: m.ID, Project: m.Project, ProjectID: projectID(folderKey(m.Idea, m.Project)), Title: m.Title, Created: m.Created, Updated: m.Updated, Model: m.Model, ModelID: m.ModelID,
		Effort: m.Effort, Engine: engineName(m.Engine), CostUSD: m.CostUSD, SessionCost: m.SessionCost, SessionTurns: m.SessionTurns, SessionSince: m.SessionSince,
		ContextTokens: m.ContextTokens, ContextWindow: m.ContextWindow, Archived: m.Archived, Pinned: m.Pinned, AnsweredAt: m.AnsweredAt, ReadAt: m.ReadAt,
		Auto: m.Auto.wire(), TaskRules: m.TaskRules, Holds: m.Holds, Of: m.Of, Task: m.Task, TopicOf: m.TopicOf, ReadOnly: m.ReadOnly}
	for _, q := range m.Questions {
		w.Questions = append(w.Questions, wireQuestion{q.ID, q.Text, q.Replies, q.Brief.bare(), q.pictures()})
	}
	return w
}

// wireRow is a chat's row in the list.
type wireRow struct {
	wireMeta
	Status     string `json:"status"`
	Activity   string `json:"activity,omitempty"`
	ActivityRu string `json:"activity_ru,omitempty"`
	Preview    string `json:"preview,omitempty"`
	Waiting    bool   `json:"waiting,omitempty"`
	Running    bool   `json:"running"`
	Unread     bool   `json:"unread,omitempty"`
	Background int    `json:"background,omitempty"`
	Todos      int    `json:"todos,omitempty"`
	NeedYou    int    `json:"need_you,omitempty"`
}

func (s Summary) wire() wireRow {
	return wireRow{s.ChatMeta.wire(), s.Status, s.Activity, s.ActivityRu, s.Preview, s.Waiting, s.Running, s.Unread, s.Background, s.Todos, s.NeedYou}
}

func wireRows(list []Summary) []wireRow {
	out := make([]wireRow, len(list))
	for i, s := range list {
		out[i] = s.wire()
	}
	return out
}

// wireStart is what a new chat starts on.
type wireStart struct {
	Model  string `json:"model"`
	Engine string `json:"engine"`
	Effort string `json:"effort,omitempty"`
	Why    string `json:"why,omitempty"`
}

func (s startsOn) wire() wireStart {
	return wireStart{s.Model, engineName(engineOf(s.Model)), s.Effort, s.Why}
}

// ---- a chat's events ----

type wireEvent struct {
	Seq       int64       `json:"seq"`
	Op        string      `json:"op"`
	Item      *wireItem   `json:"item,omitempty"`
	ID        string      `json:"id,omitempty"`
	Field     string      `json:"field,omitempty"`
	S         string      `json:"s,omitempty"`
	State     *ChatState  `json:"state,omitempty"`
	Meta      *wireMeta   `json:"meta,omitempty"`
	Todos     *[]wireTodo `json:"todos,omitempty"`
	DoneTodos *[]wireTodo `json:"done_todos,omitempty"`
	TodosNew  *rowsChange `json:"todos_new,omitempty"`
	DoneNew   *rowsChange `json:"done_new,omitempty"`
}

func (ev Event) wire() wireEvent {
	w := wireEvent{Seq: ev.Seq, Op: ev.Op, ID: ev.ID, Field: ev.Field, S: ev.S, State: ev.State, TodosNew: ev.TodosNew, DoneNew: ev.DoneNew}
	if ev.Item != nil {
		w.Item = ev.Item.wire(ev.Fold)
	}
	if ev.Meta != nil {
		m := ev.Meta.wire()
		w.Meta = &m
	}
	if ev.Todos != nil {
		l := wireTodos(*ev.Todos)
		w.Todos = &l
	}
	if ev.DoneTodos != nil {
		l := wireTodos(*ev.DoneTodos)
		w.DoneTodos = &l
	}
	return w
}

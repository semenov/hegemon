package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// A chat is one Claude Code conversation in a project folder, driven through
// `claude -p --input-format stream-json --output-format stream-json` (claude.go). What Claude
// streams becomes a list of items (messages, thinking, tool calls, questions, turn summaries);
// every change to that list is an event with a sequence number, pushed to subscribed phones.

// Item is what's kept; an app gets a wireItem (wire.go), a chat's meta and row are a wireMeta and a wireRow there.
type Item struct {
	ID    string    `json:"id"`
	Kind  string    `json:"kind"` // user | text | thinking | tool | ask | notice | turn | compact | task
	Text  string    `json:"text,omitempty"`
	State string    `json:"state,omitempty"`
	TS    time.Time `json:"ts"`
	// user: small JPEG previews of attached pictures (base64), and attached files
	Images []string  `json:"images,omitempty"`
	Files  []FileRef `json:"files,omitempty"`
	// user: who of the members wrote it, or whose task it is (members.go); none: not known
	Member string `json:"member,omitempty"`
	// user, while it's queued: the agent can still give it back (take_back.go)
	Takeable bool `json:"takeable,omitempty"`
	// user: the IDs of attached secrets (secrets.go); never their values
	Secrets []string `json:"secrets,omitempty"`
	// user: written by Claude elsewhere, "Moved from lunokod"; notice: the chat it links to (focus.go)
	From string `json:"from,omitempty"`
	Re   string `json:"re,omitempty"` // user: the question it answers, when other words stand between (open_question.go)
	Chat string `json:"chat,omitempty"`
	// task: one Claude added here, as it is now (showTasks, tasks.go)
	Todo *Todo `json:"todo,omitempty"`
	// tool and ask
	Tool     string          `json:"tool,omitempty"`
	ToolID   string          `json:"tool_id,omitempty"`
	Input    json.RawMessage `json:"input,omitempty"`
	InputRaw string          `json:"input_raw,omitempty"` // partial JSON while it streams
	Title    string          `json:"title,omitempty"`     // a command's name when Claude gave it none (command_title.go)
	TitleRu  string          `json:"title_ru,omitempty"`
	Result   string          `json:"result,omitempty"`
	Pictures int             `json:"pictures,omitempty"` // in the result, kept as images/<chat>/<item>-<n>
	Parent   string          `json:"parent,omitempty"`   // tool_use id of the subagent this belongs to
	Bg       *Background     `json:"bg,omitempty"`       // run in the background (background.go)
	// ask
	RequestID string `json:"request_id,omitempty"`
	Answer    string `json:"answer,omitempty"`
	// ask: what Codex's automatic review turned down, for the user to decide (codex_review.go)
	Review *deniedReview `json:"review,omitempty"`
	// compact: what Claude remembers from before (compact.go)
	Summary string `json:"summary,omitempty"`
	Auto    bool   `json:"auto,omitempty"` // the app did it by itself between two answers: the chat isn't folded there
	// Kept from the apps: news of the tasks the agent has said nothing to so far (manager.go)
	Veiled bool `json:"veiled,omitempty"`
	// user: the app's, of what happened to the tasks; which and what (news_shown.go)
	News []NewsLine `json:"news,omitempty"`
	// text: the task in which the user has answered the question it ends with (settled.go)
	Settled string `json:"settled,omitempty"`
	// The question or notice it's a comment on, or part of the answer to one (threads.go); and user: the one it answers, by its button.
	Thread  string `json:"thread,omitempty"`
	Answers string `json:"answers,omitempty"`
	// user, for the app, never saved: who wrote it, if not the user (author.go)
	By *Author `json:"by,omitempty"`
	// turn
	DurationMS int64   `json:"duration_ms,omitempty"`
	CostUSD    float64 `json:"cost_usd,omitempty"`
	About      string  `json:"about,omitempty"`   // the task's question it was about, and nothing else (between.go)
	Session    string  `json:"session,omitempty"` // fresh: Claude's, which begins or goes on here (task_session.go)
	Turns      int     `json:"turns,omitempty"`   // fresh: the answers of the session before it
	Error      string  `json:"error,omitempty"`
	SignIn     string  `json:"signin,omitempty"`  // with Error: the agent that has to be signed in to (signedOutAgent)
	Until      int64   `json:"until,omitempty"`   // with Error: when the limit it ran into resets, unix seconds
	Limit      bool    `json:"limit,omitempty"`   // with Error: a limit is used up, another agent could go on (moves)
	GoesOn     int64   `json:"goes_on,omitempty"` // with Limit: when the chat goes on by itself, unix seconds (limit_wait.go)
	Cut        bool    `json:"cut,omitempty"`     // with Error: the server's end broke it off, and one tap has it go on (crash.go)
}

// Event goes to the apps as a wireEvent (wire.go).
type Event struct {
	Seq   int64      `json:"seq"`
	Op    string     `json:"op"` // put | append | del | state | meta
	Item  *Item      `json:"item,omitempty"`
	Fold  string     `json:"-"` // put: the item whose card Item is in (foldOf)
	ID    string     `json:"id,omitempty"`
	Field string     `json:"field,omitempty"` // append: text | input_raw
	S     string     `json:"s,omitempty"`
	State *ChatState `json:"state,omitempty"`
	Meta  *ChatMeta  `json:"meta,omitempty"`
	Todos *[]Todo    `json:"todos,omitempty"` // op todos: the whole list
	// and the finished ones, the latest first
	DoneTodos *[]Todo `json:"done_todos,omitempty"`
	// op todos+: what changed in them, for an app that takes that (changes.go)
	TodosNew *rowsChange `json:"todos_new,omitempty"`
	DoneNew  *rowsChange `json:"done_new,omitempty"`
}

type ChatState struct {
	// idle | starting | thinking | writing | working | waiting
	Status string `json:"status"`
	// What it is doing, in a few words: "Running npm test", "Editing main.go".
	Activity   string    `json:"activity,omitempty"`
	ActivityRu string    `json:"activity_ru,omitempty"`
	Since      time.Time `json:"since"`
	// Turn started at, for the elapsed timer.
	TurnStart      *time.Time `json:"turn_start,omitempty"`
	ThinkingTokens int        `json:"thinking_tokens,omitempty"`
	OutputTokens   int        `json:"output_tokens,omitempty"`
	Running        bool       `json:"running"` // a claude process is up
	Queued         int        `json:"queued,omitempty"`
	Background     []BgTask   `json:"background,omitempty"` // what runs in the background now
	Compacting     bool       `json:"compacting,omitempty"` // by itself: a message sent now is answered after it
	// The agent works by itself, not for a message of the user's: the open chat stays as it is meanwhile (own_turn.go)
	Own bool `json:"own,omitempty"`
}

type ChatMeta struct {
	ID      string    `json:"id"`
	Project string    `json:"project"`        // folder name under ProjectsDir ("" = ProjectsDir itself, planning.go)
	Idea    bool      `json:"idea,omitempty"` // an old sketch not moved to ProjectsDir yet: Project is under SketchesDir (sketches.go)
	Title   string    `json:"title"`
	Created time.Time `json:"created"`
	Updated time.Time `json:"updated"`
	Model   string    `json:"model,omitempty"`    // what was asked for ("" = default)
	ModelID string    `json:"model_id,omitempty"` // what Claude reported
	// How hard it thinks, if that was chosen (effort.go); Antigravity's is in Model. And that Codex was told a level once.
	Effort     string  `json:"effort,omitempty"`
	EffortSaid bool    `json:"effort_said,omitempty"`
	Started    bool    `json:"started"`          // Claude saved a transcript: start with --resume
	Titled     bool    `json:"titled,omitempty"` // the title was written by Claude
	CostUSD    float64 `json:"cost_usd,omitempty"`
	// The current session's spending (tallySession): from the last Start fresh or /clear, or the
	// chat's start; a compact doesn't end it (the user asked). For Claude it's at API prices.
	SessionCost  float64 `json:"session_cost,omitempty"`
	SessionTurns int     `json:"session_turns,omitempty"`
	SessionSince int64   `json:"session_since,omitempty"` // unix seconds
	// The turns' costs are their own, not running totals (fixTurnCosts did the old ones).
	TurnCosts bool `json:"turn_costs,omitempty"`
	// fixResumedCosts has looked at it.
	ResumedCosts bool `json:"resumed_costs,omitempty"`
	// Claude's session, when it is no longer the chat's ID (after "Start fresh" or /clear).
	Session string `json:"session,omitempty"`
	// How much of the context window the conversation fills, as of Claude's last message.
	ContextTokens int `json:"context_tokens,omitempty"`
	ContextWindow int `json:"context_window,omitempty"`
	// Not compacted by itself before it's this long; -1 after a compact, until its size is known (autocompact.go).
	NextCompact int `json:"next_compact,omitempty"`
	// What goes with the next message after the app compacted the conversation (compactNote).
	AfterCompact string `json:"after_compact,omitempty"`
	// Out of the main list, under "Archived" (archive.go); a message brings it back. Both are
	// copies of the folder's state (projects.go), which is kept per folder, chat or not.
	Archived bool `json:"archived,omitempty"`
	Pinned   bool `json:"pinned,omitempty"` // stays in Recent however old
	// "opencode" for a chat on OpenCode (opencode.go; Session is its opencode
	// session); "codex" for one on Codex (codex.go; Session is its thread); "antigravity" for one on
	// Antigravity (antigravity.go); "" is Claude Code.
	Engine string `json:"engine,omitempty"`
	// When the last answer ended, and when someone last read the chat on any device (unix ms;
	// unread.go): a chat answered after it was read is unread.
	// The conversation so far for the next message, after a switch to the other engine (handoff.go).
	Handoff string `json:"handoff,omitempty"`
	// The sessions of the agents it was on before, by agent, and the notice of the last switch (switching.go).
	Left   map[string]leftSession `json:"left,omitempty"`
	Joined string                 `json:"joined,omitempty"`
	// The revision of our system prompt Claude's session knows (promptRev, replies.go).
	PromptRev int `json:"prompt_rev,omitempty"`
	// Where the chat's folder was when Claude's session last heard of it, if it moved since (moved.go).
	MovedFrom string `json:"moved_from,omitempty"`
	// All the folders it was in before: what links there is looked for in this one (moved.go).
	Was []string `json:"was,omitempty"`
	// The project's name a sketch is getting, while its folder moves (sketches.go).
	MovingTo string `json:"moving_to,omitempty"`
	// The user's settings Claude's session was told of (settings.go).
	Told choices `json:"told,omitzero"`
	// What of the user's its session knows of: other projects, agents (has.go). nil: from before that was counted.
	Heard *having `json:"heard,omitempty"`
	// Codex's: what its thread began with. All it was told since may be gone after a compact (codex_items.go).
	ThreadRev   int     `json:"thread_rev,omitempty"`
	ThreadTold  choices `json:"thread_told,omitzero"`
	ThreadHeard *having `json:"thread_heard,omitempty"`
	AnsweredAt  int64   `json:"answered_at,omitempty"`
	ReadAt      int64   `json:"read_at,omitempty"`
	// The queue of the project's tasks (auto.go).
	Auto *Auto `json:"auto,omitempty"`
	// The project's own rules for them, set in its chat (parallel.go).
	TaskRules string `json:"task_rules,omitempty"`
	// What Claude was last told of them (rooms.go).
	TasksTold string `json:"tasks_told,omitempty"`
	// A task's: which rules its session has (a hash), and the message they came with (room_context.go).
	RulesTold string `json:"rules_told,omitempty"`
	RulesIn   string `json:"rules_in,omitempty"`
	// What happened to the project's tasks and its agent hasn't been told yet; what it's being told now, by which
	// message (manager.go). And how many tasks it has set going since the user's last word.
	News      []TaskNews `json:"news,omitempty"`
	Telling   []TaskNews `json:"telling,omitempty"`
	TellingID string     `json:"telling_id,omitempty"`
	ByItself  int        `json:"by_itself,omitempty"`
	// Reports it has had with nothing noted of what came of them; what it promised or put off, and how many there were (ledger.go).
	Unsorted []Unsorted `json:"unsorted,omitempty"`
	Later    []Later    `json:"later,omitempty"`
	LaterN   int        `json:"later_n,omitempty"`
	// Its questions the user hasn't answered, the one to show first; Holds: this server keeps them, so the app goes by them alone.
	// QuestionN counts them; Dropped are those the user put away, which the agent hasn't heard of yet (open_question.go).
	Questions []OpenQuestion `json:"questions,omitempty"`
	Holds     bool           `json:"holds,omitempty"`
	QuestionN int            `json:"question_n,omitempty"`
	Dropped   []string       `json:"dropped,omitempty"`
	// Steps the user has allowed after a talk about them, and which haven't run yet (threads.go).
	Permits []Permit `json:"permits,omitempty"`
	Authors bool     `json:"authors,omitempty"` // learnAuthors has looked at its tasks
	// What the server's stop cut off, for the next one to take up (cut.go).
	Cut *Cut `json:"cut,omitempty"`
	// As it was saved, an answer was under way: with no Cut beside it the server crashed (crash.go).
	Answering bool `json:"answering,omitempty"`
	// A task's own conversation (rooms.go): the project's chat, and the task.
	Of   string `json:"of,omitempty"`
	Task string `json:"task,omitempty"`
	// A topic's (topics.go), whose Project is "topic/…": the project of the message it was begun from; the project it's about to become.
	TopicOf string `json:"topic_of,omitempty"`
	Becomes string `json:"becomes,omitempty"`
	Twin    bool   `json:"twin,omitempty"` // it was a second chat of that project (one_chat.go)
	// It may write nothing in the project's folder (lanes.go).
	ReadOnly bool `json:"read_only,omitempty"`
	// It works in this copy of the project (copies.go); 0: in the project's folder.
	Copy int `json:"copy,omitempty"`
	// How many pages its old part is in (pages.go).
	Pages int `json:"pages,omitempty"`
	// Of a deleted one: when, and where all that was its went (deleted.go).
	Deleted *deletion `json:"deleted,omitempty"`
}

// session is the Claude session this chat talks to.
func (c *Chat) session() string { return c.meta.session() }

func (m *ChatMeta) session() string {
	if m.Session != "" {
		return m.Session
	}
	return m.ID
}

// Summary is a chat's row in the list.
type Summary struct {
	ChatMeta
	Status     string `json:"status"`
	Activity   string `json:"activity,omitempty"`
	ActivityRu string `json:"activity_ru,omitempty"`
	Preview    string `json:"preview,omitempty"`
	Waiting    bool   `json:"waiting,omitempty"`
	Running    bool   `json:"running"` // a claude process is up for this chat
	Unread     bool   `json:"unread,omitempty"`
	// What runs in the background (background.go)
	Background int `json:"background,omitempty"`
	Todos      int `json:"todos,omitempty"`    // tasks waiting (todos.go)
	NeedYou    int `json:"need_you,omitempty"` // of them, those that wait for the user
}

type Chat struct {
	ocModels  map[string]string
	agLast    amounts
	mu        sync.Mutex
	meta      ChatMeta
	paceShown string  // what the apps have of the waiting tasks' limits (paceMark)
	tooBusy   string  // the task that waits, since the computer is overloaded (load.go)
	items     []*Item // the end of it; what's older is in the pages (pages.go)
	pages     []*page
	index     map[string]int
	seq       int64
	ring      []Event
	state     ChatState
	wentOn    bool       // by itself after a limit, and no answer has ended well since (limit_wait.go)
	turnKnown bool       // state.Own is found for the turn under way,
	turnSeen  *time.Time // which began then (own_turn.go)
	userWaits bool       // a message of the user's has no answer yet
	subs      map[*subscriber]struct{}
	folded    map[string]string // by the items of the turn under way: the card the apps have each in (refold)
	proc      *claudeProc

	commenting map[string]commented // messages on their way that belong to a question (threads.go)
	relisted   bool                 // a report has gone back for its steps in a row (lists.go)
	returned   int                  // how often a question's context has gone back (brief.go)
	did        []didNow             // in the turn under way, that may be about a report (ledger.go)
	context    *Brief               // given in this turn, for the question it will end with (context.go)

	awaiting []talkSay       // messages of the user's to a session at work, and the tasks they're about: the next words answer them (task_talk.go)
	opening  map[string]bool // the tasks whose conversations are being got ready for work (openPlace), their agents started

	// stream parsing
	blocks       map[int]string // content block index → item id, for the message being streamed
	msgID        string
	streamed     map[string]bool      // assistant message ids seen as stream events
	tools        map[string]string    // tool_use id → item id
	asks         map[string]string    // control request id → item id
	bgItems      map[string]string    // background task id → the tool item that started it
	bgOut        map[string]string    // background task id → the file its output goes to
	bgForeground map[string]bool      // tasks that are foreground steps (not shown as background)
	bgList       []BgTask             // what Claude Code lists as running, foreground steps too
	queued       []string             // user item ids not yet picked up by Claude
	lines        int                  // lines read from Claude, to tell whether anything came since
	ocInbox      map[string]string    // opencode: its message id → our user item, until delivered
	loose        map[string]*loose    // queued messages that can be taken back (take_back.go)
	ocCost       float64              // opencode: what the turn has cost so far
	ocForms      map[string][]ocField // opencode: open questions (forms) by id, to map answers back
	oc           ocOwn                // OpenCode: where its session is open (opencode_tasks.go)
	cx           cxChat               // Codex: what the chat's thread has going (codex.go)
	ag           agChat               // Antigravity: the same of its session (antigravity.go)
	agHeld       []string             // what was put aside before it could run by itself; its agent hasn't heard yet (antigravity_held.go)
	file         chatFile             // saving.go
	saveTimer    *time.Timer
	saveFails    *saveTrouble // the disk doesn't take it
	down         bool         // the server stops, and it's saved for the last time
	deleted      bool         // moved to chats/deleted; saves go there
	released     bool         // a room out of memory (restRoom): another Chat has its file, or none
	asked        time.Time    // when a room was last got, with chatsMu
	lastUse      time.Time
	nextLocal    int
	// compacting by itself (autocompact.go)
	compactDue time.Time     // an answer ended then: if the chat is long, it's time soon
	compacting *compaction   // under way
	starting   *starting     // its agent is (starting.go)
	after      []*afterStart // steps of the queue that wait for that
	stepping   bool          // they're being done
	toldAs     *toldAs       // what its session had been told before
	easing     bool          // the turn is being broken off by the app, with little left of the limit (spare.go)
	heldBack   []heldMessage // came meanwhile, or while the project gets its name
	naming     *naming       // its agent is asked for the project's name (naming.go)
	heldWords  []string      // and our own, for Codex (cxTell)
	todos      []Todo
	doneTodos  []Todo // the latest first
	// news of the tasks (manager.go)
	saying      bool           // on their way to the agent
	newsUpdated time.Time      // the chat's place in the list before them
	askedNow    bool           // the same, before a task's question that's being answered (between.go)
	answered    []answeredTask // questions of tasks the user has answered in the tasks, the latest (settled.go)
	newsNext    time.Time      // not before then, after an error
	newsFails   int
	autoMu      sync.Mutex // one autoStep at a time; taken before mu
	landMu      sync.Mutex // a merge, or a copy being given up; between those two
	settleMu    sync.Mutex // the git work put off is being done; taken after autoMu, before mu (git_later.go)
	gitWork     []func()   // that work, the first one under way
	placeAgain  time.Time  // git didn't say where a task could work: not tried before then
	placeTries  int
	clearing    int         // cancelled tasks whose session and copy aren't free yet (cancel.go)
	leaving     bool        // it's being deleted: its tasks don't go on (deleted.go)
	stepDue     atomic.Bool // one waits for its turn (stepSoon)
	looking     atomic.Bool // autoLoop is at it
	lockHeld    atomic.Bool // its lock has been held for a while: whoever goes over all the chats passes it by (chat_lock.go)
	last        sync.Map    // what it was last seen as (seen)
	crashed     bool        // the last server crashed in the middle of its answer, and that isn't shown yet (crash.go)
}

const ringSize = 5000

var (
	chatsMu sync.Mutex
	chats   = map[string]*Chat{}
)

func chatsDir() string { return filepath.Join(stateDir, "chats") }

// Deleted chats move here, out of the list; nothing of theirs is removed from the Mac.
func deletedDir() string { return filepath.Join(chatsDir(), "deleted") }

// loadChats reads saved chats at startup, and brings what older versions left up to date. Nothing runs
// until a message is sent.
func loadChats() {
	readChats()
	foldTails()
	migrateFolderState()
	backfillCompacts()
	backfillFresh()
	backfillSessions()
	backfillRead()
	backfillQuestions()
	fixTurnCosts()
	fixResumedCosts()
	oneChatEach()
	log.Printf("loaded %d chats", len(chats))
}

// readChats only reads them: a new version is tried with it (update.go).
func readChats() {
	loadLimits()
	os.MkdirAll(chatsDir(), 0o755)
	files, _ := filepath.Glob(filepath.Join(chatsDir(), "*.json"))
	var unread []string
	for _, f := range files {
		saved, err := readChat(f)
		if err != nil {
			log.Printf("chat %s can't be read, and stays where it is: %v", f, err)
			unread = append(unread, f)
			continue
		}
		c := newChat(saved.Meta)
		migrateTasks(c, f, saved.Todos, saved.Done) // the chat's file had them before Dec 23
		c.todos, c.doneTodos = projectTasks(c.folderKey())
		for _, j := range c.auto().Jobs {
			if i := c.todoAt(j.Task); i >= 0 {
				c.todos[i].Running = true // it goes on (auto.go)
			}
		}
		c.restore(c.takePages(chatsDir(), saved.Items))
		chatsMu.Lock()
		chats[c.meta.ID] = c
		chatsMu.Unlock()
	}
	if ownsState && len(unread) > 0 {
		tellTrouble("", fmt.Sprintf("Saved chats that can't be read: %d. Their files are kept, and the log says which", len(unread)))
	}
	readTopics()
	// Chats saved before we kept the context: read it from Claude's transcript, and the
	// window from another chat on the same model.
	for _, c := range chats {
		if c.meta.ContextWindow > 0 {
			learnWindow(c.meta.ModelID, c.meta.ContextWindow)
		}
	}
	for _, c := range chats {
		if c.meta.ContextTokens == 0 && c.meta.Started {
			c.meta.ContextTokens = transcriptContext(c.session())
		}
		if c.meta.ContextWindow == 0 {
			c.meta.ContextWindow = knownWindow(c.meta.ModelID)
		}
	}
}

// restore gives the chat its saved items: whatever was in flight when the server stopped is over.
func (c *Chat) restore(items []*Item) {
	items = shownItems(c.restoreNews(items)) // what was veiled in a turn that was cut off goes
	waits := unanswered(items)
	c.crashed = c.meta.Answering && c.meta.Cut == nil
	for _, it := range items {
		it.nameCommand() // again each time: the names get better
		if it.Kind == "text" && strings.HasPrefix(it.ID, cxItemID("")) {
			it.Text = cxShown(it.Text, false) // saved before Dec 24 as Codex wrote it
		}
		// Whatever was in flight when the server stopped is over now.
		switch {
		case it.Kind == "user" && it.State == "queued" && !waits[it.ID]: // taken, its echo missed
			it.State = "sent"
		case it.Kind == "user" && it.State == "queued":
			it.State, it.Error = "failed", serverStopped
		case it.Kind == "tool" && (it.State == "running" || it.State == "streaming"):
			it.State, it.InputRaw = "interrupted", ""
		case it.Kind == "ask" && it.State == "pending" && it.Review == nil: // that one Codex doesn't wait for
			it.State = "cancelled"
		case it.Kind == "tool" && it.Bg != nil && it.Bg.Status == "running":
			it.Bg.Status = "stopped"
		case (it.Kind == "text" || it.Kind == "thinking") && it.State == "streaming":
			it.State = "done"
		}
		c.index[it.ID] = len(c.items)
		c.items = append(c.items, it)
	}
	c.tallySession()
}

// fixTurnCosts turns the running totals saved as turns' costs into each turn's own, once per
// chat: a total that grew is the same Claude, the difference is the turn's; one that dropped is
// a new Claude (a restart, Stop, 20 idle minutes), counting from zero. A new Claude whose first
// turn costs more than the old one's whole total can't be told apart; that turn shows too little.
func fixTurnCosts() {
	for _, c := range chats {
		if c.meta.TurnCosts {
			continue
		}
		prev, sum := 0.0, 0.0
		for _, it := range c.items {
			if it.Kind != "turn" || it.CostUSD == 0 {
				continue
			}
			total := it.CostUSD
			if total >= prev {
				it.CostUSD = total - prev
			}
			prev = total
			sum += it.CostUSD
		}
		c.meta.CostUSD, c.meta.TurnCosts = sum, true
		c.writeLocked()
	}
}

// fixResumedCosts, once: between 0834e57 (a turn's cost as what the total added in this
// process) and model_usage_since_last_result, a Claude resumed in a new process gave its first
// turn the session's whole total (the user saw $28.10 under a $0.15 answer). Such a turn is the
// session's earlier turns plus its own.
func fixResumedCosts() {
	from := time.Date(2026, 12, 5, 19, 43, 0, 0, time.FixedZone("CET", 3600))
	for _, c := range chats {
		if c.meta.ResumedCosts {
			continue
		}
		session, changed := 0.0, false
		for _, it := range c.items {
			if it.Kind == "fresh" {
				session = 0
			}
			if it.Kind != "turn" {
				continue
			}
			if it.TS.After(from) && session > 1 && it.CostUSD >= session && it.CostUSD-session < 0.2*it.CostUSD {
				c.meta.CostUSD -= session
				it.CostUSD -= session
				changed = true
			}
			session += it.CostUSD
		}
		c.meta.ResumedCosts = true
		if changed {
			log.Printf("chat %s: a resumed turn's cost made its own", c.meta.ID)
		}
		c.writeLocked()
	}
}

func newChat(meta ChatMeta) *Chat {
	if leaveRouter(&meta.Model, &meta.Effort) {
		meta.ModelID = ""
	}
	if meta.Of == "" { // tasks go by themselves unless held; off was the default before Dec 23
		a := Auto{}
		if meta.Auto != nil {
			a = *meta.Auto
		}
		a.Hold = nil // the restart is behind us
		a.settle()
		meta.Auto = &a
	}
	c := &Chat{
		meta: meta, seq: firstSeq, file: chatFile{id: meta.ID}, index: map[string]int{}, subs: map[*subscriber]struct{}{},
		streamed: map[string]bool{}, tools: map[string]string{}, asks: map[string]string{}, bgItems: map[string]string{}, bgOut: map[string]string{}, bgForeground: map[string]bool{}, ocInbox: map[string]string{},
		ocForms: map[string][]ocField{},
		state:   ChatState{Status: "idle", Since: time.Now()}, lastUse: time.Now(),
	}
	if chatMade != nil {
		chatMade(c)
	}
	return c
}

func getChat(id string) *Chat {
	chatsMu.Lock()
	defer chatsMu.Unlock()
	if c := chats[id]; c != nil {
		return c
	}
	r := loadTopic(id)
	if r == nil {
		r = loadRoom(id)
	}
	if r != nil {
		r.asked = time.Now()
	}
	return r
}

func allChats() []*Chat {
	chatsMu.Lock()
	defer chatsMu.Unlock()
	out := make([]*Chat, 0, len(chats))
	for _, c := range chats {
		out = append(out, c)
	}
	return out
}

// projectDir is where the chat's Claude works.
func (c *Chat) projectDir() string {
	if c.meta.Copy > 0 {
		return copyDir(c.mainDir(), c.meta.Copy)
	}
	return c.mainDir()
}

// mainDir is the project's own folder, also where the chat works in a copy of it.
func (c *Chat) mainDir() string {
	if c.meta.Idea {
		return filepath.Join(conf().SketchesDir, c.meta.Project)
	}
	if c.meta.Project == "" {
		return conf().ProjectsDir
	}
	if c.isTopic() {
		return filepath.Join(topicsRoot(), strings.TrimPrefix(c.meta.Project, topicMark))
	}
	return dirOf(c.meta.Project)
}

// nameRu is name for a push in Russian.
func (c *Chat) nameRu() string {
	if c.isPlanning() {
		return russian(planningName)
	}
	return c.name()
}

// name is what the chat is called: the project's name, planningName, or a topic's title.
func (c *Chat) name() string {
	if c.isPlanning() {
		return planningName
	}
	if c.isTopic() {
		return c.meta.Title
	}
	return c.meta.Project
}

// ---- events (callers hold c.mu) ----

// firstSeq is where every chat's events are counted from in this run. They aren't kept over a restart, and an app comes back
// with a number from the run before ("all after N"): that has to be one this run never gives out, else the app would be told
// it lacks only what's after N, or nothing. The time is past every number given out before: a chat has far fewer than 1000 events a second.
var firstSeq = time.Now().UnixMilli()

func (c *Chat) emit(ev Event) {
	c.seq++
	ev.Seq = c.seq
	var moved []*Item
	if ev.Op == "put" {
		ev.Fold, moved = c.refold(ev.Item)
	}
	if ev.Op == "todos" { // whole lists: whoever comes back gets them as they are then (subscribeChat)
		c.ring = append(c.ring, Event{Seq: ev.Seq, Op: ev.Op})
	} else {
		c.ring = append(c.ring, ev)
	}
	if len(c.ring) > ringSize {
		c.ring = append([]Event(nil), c.ring[len(c.ring)-ringSize/2:]...)
	}
	for s := range c.subs {
		s.push(ev)
	}
	if ev.Op != "append" && ev.Op != "state" {
		c.scheduleSave()
	}
	for _, it := range moved {
		cp := *it.forApp().signed()
		c.emit(Event{Op: "put", Item: &cp})
	}
}

func (it *Item) nameCommand() {
	t := titleOf(it)
	it.Title, it.TitleRu = t.en, ifRussian(t.en, t.ru)
}

func (c *Chat) put(it *Item) {
	if it.TS.IsZero() {
		it.TS = time.Now()
	}
	it.Takeable = it.Takeable && it.State == "queued"
	it.nameCommand()
	if it.News == nil && it.ID == c.meta.TellingID && newsItem(it.ID) {
		it.News = newsLines(c.meta.Telling)
	}
	if c.item(it.ID) == nil && len(c.pagesWith(it.ID)) > 0 && c.find(it.ID) != nil {
		log.Printf("chat %s: %s is in a page already, and stays as it is there", c.meta.ID, it.ID)
		return
	}
	if it.Kind == "turn" {
		it.SignIn = signedOutAgent(it.Error)
	}
	if it.Kind == "turn" && c.item(it.ID) == nil {
		c.newsTurn(it)
		if it.State != "quiet" && !c.isRoom() {
			it.About = c.aboutAsk()
		}
	}
	c.putThread(it, c.item(it.ID))
	if it.Kind == "turn" && c.item(it.ID) == nil {
		c.beginWait(it)
	}
	c.veil(it, c.item(it.ID))
	i, had := c.index[it.ID]
	fresh := !had
	if had {
		c.items[i] = it
	} else {
		c.index[it.ID] = len(c.items)
		c.items = append(c.items, it)
		if it.Kind == "turn" && it.State != "quiet" && it.Thread == "" && !c.notForUser(it) {
			c.meta.AnsweredAt = it.TS.UnixMilli()
		}
	}
	tally := it.Kind == "turn" || it.Kind == "fresh"
	if tally {
		c.tallySession()
	}
	if it.Veiled || it.inThread() {
		c.scheduleSave()
	} else {
		strict := true
		if it.Kind == "text" && it.State != "streaming" {
			_, strict = c.waits()
		}
		cp := *it.shownAs(strict).signed()
		c.emit(Event{Op: "put", Item: &cp})
	}
	if it.Kind == "turn" && fresh {
		c.openQuestion(it)
		c.settleQuestion()
		c.linkTurn(it)
	}
	if it.Kind == "fresh" && fresh { // the agent knows nothing of them any more
		c.meta.Questions, c.meta.Dropped = nil, nil
	}
	if tally {
		c.emitMeta()
	}
	if it.Kind == "text" && it.State == "done" && strings.Contains(it.Text, "![") {
		go keepAnswerPictures(c.meta.ID, it.ID, it.Text, c.projectDir())
	}
	if len(c.awaiting) > 0 {
		c.replied(it)
	}
	c.noteWord(it, fresh)
	if it.Kind != "tool" || it.Parent == "" {
		listChanged()
	}
}

func (c *Chat) item(id string) *Item {
	if i, ok := c.index[id]; ok {
		return c.items[i]
	}
	return nil
}

func (c *Chat) appendTo(id, field, s string) {
	it := c.item(id)
	if it == nil || s == "" {
		return
	}
	switch field {
	case "text":
		had := len(it.forApp().Text)
		it.Text += s
		if !it.Veiled {
			now := it.forApp().Text
			if len(now) <= had { // it may become the silent word
				return
			}
			s = now[had:]
		}
	case "input_raw":
		it.InputRaw += s
	}
	if it.Veiled {
		if it.Kind == "text" && !maySilent(it.Text) && shownText(it.Text, true) != "" { // it does say something
			c.unveil()
			it.Veiled = false
			if !it.inThread() {
				cp := *it.forApp()
				c.emit(Event{Op: "put", Item: &cp})
			}
		}
		return
	}
	if !it.inThread() {
		c.emit(Event{Op: "append", ID: id, Field: field, S: s})
	}
}

func (c *Chat) del(id string) {
	i, ok := c.index[id]
	if !ok {
		return
	}
	c.items = append(c.items[:i], c.items[i+1:]...)
	delete(c.index, id)
	for j := i; j < len(c.items); j++ {
		c.index[c.items[j].ID] = j
	}
	c.emit(Event{Op: "del", ID: id})
}

func (c *Chat) setStatus(status, activity string) {
	c.setActivity(status, titled{activity, russian(activity)})
}

// setTool: a tool runs.
func (c *Chat) setTool(tool string, input json.RawMessage) {
	c.setActivity("working", toolActivity(tool, input))
}

func (c *Chat) setActivity(status string, what titled) {
	activity := what.en
	if c.state.Status == status && c.state.Activity == activity {
		return
	}
	if c.state.Status != status {
		c.state.Since = time.Now()
	}
	c.state.Status, c.state.Activity, c.state.ActivityRu = status, activity, ifRussian(activity, what.ru)
	if status == "idle" && c.compacting != nil {
		c.compactEnds()
	}
	if c.answering() != c.meta.Answering {
		c.scheduleSave()
	}
	c.emitState()
	listChanged()
}

func (c *Chat) emitState() {
	c.whoseTurn()
	st := c.state
	st.Running = c.proc != nil
	st.Queued = len(c.queued) + len(c.heldBack)
	c.emit(Event{Op: "state", State: &st})
}

// metaForApp is without what only the server needs, and may be long.
func (c *Chat) metaForApp() ChatMeta {
	m := c.meta
	m.Handoff, m.Left, m.TasksTold, m.AfterCompact = "", nil, "", ""
	m.RulesTold, m.RulesIn = "", ""
	m.Becomes = ""
	m.News, m.Telling, m.TellingID, m.Pages = nil, nil, "", 0
	m.Unsorted, m.Later, m.LaterN = nil, nil, 0
	m.Heard, m.ThreadHeard = nil, nil
	m.Holds, m.QuestionN, m.Dropped, m.Permits = !c.isRoom(), 0, nil, nil
	return m
}

func (c *Chat) emitMeta() {
	m := c.metaForApp()
	c.emit(Event{Op: "meta", Meta: &m})
	listChanged()
}

// newID is one no item has. The count begins anew with each start of the server, so within the same millisecond,
// or with the clock set back, it can come to a number given before: put would lay the new item over the old one,
// in its place (TestCutTaskManyTimes, Dec 24). Caller holds c.mu.
func (c *Chat) newID(prefix string) string {
	for {
		c.nextLocal++
		id := fmt.Sprintf("%s-%d-%d", prefix, time.Now().UnixMilli(), c.nextLocal)
		if c.item(id) == nil {
			return id
		}
	}
}

func (c *Chat) busy() bool { return c.state.Status != "idle" }

func (c *Chat) summary() Summary {
	s := Summary{ChatMeta: c.metaForApp(), Status: c.state.Status, Activity: c.state.Activity, ActivityRu: c.state.ActivityRu, Running: c.proc != nil}
	s.Questions, s.Holds = nil, false // the open chat's
	s.Unread = c.state.Status == "idle" && c.meta.AnsweredAt > c.meta.ReadAt
	s.Background = len(c.state.Background)
	s.Todos = len(c.todos)
	s.Updated = c.place()
	for _, t := range c.todos {
		if t.Skipped != "" {
			s.NeedYou++
		}
		if t.Running && !c.busy() && s.Status != "working" { // the row shows the project at work
			if j, _ := c.auto().lead(t.ID); j.Until < time.Now().UnixMilli() {
				s.Status, s.Activity, s.ActivityRu = "working", t.name(), ifRussian(t.name(), t.nameRu())
			}
		}
	}
	theirs := exchanges(c.items)
	for i := len(c.items) - 1; i >= 0; i-- {
		it := c.items[i]
		if it.Veiled || it.inThread() || newsItem(it.ID) || appSaid(it.From) || theirs[it.ID] != "" || strings.HasPrefix(it.ID, "u-"+replyItem) { // nor what other agents wrote: the chat says what came of it
			continue
		}
		if it.Kind == "ask" && it.State == "pending" {
			s.Waiting = true
		}
		if s.Preview == "" && (it.Kind == "text" || it.Kind == "user") && strings.TrimSpace(it.Text) != "" {
			p := it.forApp().Text
			if it.Kind == "text" {
				p, _ = splitReplies(p)
				p = linkNames(p) // a link is its name, not a path
			}
			if it.Kind == "user" && (it.From == "" || it.From == fromList) {
				p = "You: " + afterQuotes(p)
			}
			s.Preview = clip(oneLine(p), 140)
		}
		if s.Preview != "" && i < len(c.items)-40 {
			break
		}
	}
	return s
}

func summaries() []Summary {
	out := []Summary{}
	for _, c := range allChats() {
		if s := seen(c, "row", c.summary); s.ID != "" {
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].Updated.Equal(out[j].Updated) {
			return out[i].Updated.After(out[j].Updated)
		}
		return out[i].ID < out[j].ID // they come from a map, in another order each time
	})
	return out
}

// tallySession counts what the current session has cost: the answers' own costs after the last
// "fresh" item. Each "fresh" item keeps what the session before it cost (its cost and turns).
func (c *Chat) tallySession() {
	cost, turns, since := c.pagedTally()
	if since.IsZero() && len(c.items) > 0 {
		since = c.items[0].TS
	}
	for _, it := range c.items {
		switch it.Kind {
		case "fresh":
			it.CostUSD, it.Turns = cost, turns
			cost, turns, since = 0, 0, it.TS
		case "turn":
			cost += it.CostUSD
			if it.State != "quiet" {
				turns++
			}
		}
	}
	c.meta.SessionCost, c.meta.SessionTurns = cost, turns
	c.meta.SessionSince = 0
	if !since.IsZero() {
		c.meta.SessionSince = since.Unix()
	}
}

// snapshot is what a phone needs to show the chat: from the last compact on (what Claude works
// from; the app shows the rest only when asked, and gets it with earlierItems), trimmed to fit a
// relay frame. "earlier" counts the messages left on the Mac.
func (c *Chat) snapshot() []byte { return c.snapshotFor(true) }

// snapshotFor: packs is whether the device takes messages packed.
func (c *Chat) snapshotFor(packs bool) []byte {
	all := forApps(c.items)
	items := withNews(all[snapshotFrom(all):])
	if items == nil {
		items = []*Item{} // null isn't a list to the app: an empty chat never loaded there
	}
	var data []byte
	fitFrame(items, packs, func(items []*Item) []byte {
		data, _ = json.Marshal(map[string]any{
			"t": "snap", "chat": c.meta.ID, "seq": c.seq, "items": wireItems(items, all),
			"state": c.stateCopy(), "meta": c.metaForApp().wire(), "todos": wireTodos(c.todoList()), "done_todos": wireTodos(c.doneList()),
			"earlier": c.pagedMessages(len(c.pages)) + countMessages(all[:len(all)-len(items)]),
		})
		return data
	})
	return data
}

// compactCut is where the last compact or new session is (0 if there's none): Claude knows
// nothing from before it but the summary.
func compactCut(items []*Item) int {
	for i := len(items) - 1; i >= 0; i-- {
		if items[i].Kind == "compact" && !items[i].Auto || items[i].Kind == "fresh" {
			return i
		}
	}
	return 0
}

// snapshotFrom is where a phone's copy of the chat starts: at the cut, but no further back than some screens above
// the last compact the app did by itself. Those don't fold the chat, and it would only ever grow.
func snapshotFrom(items []*Item) int {
	cut := compactCut(items)
	for i := len(items) - 1; i > cut; i-- {
		if items[i].Kind == "compact" {
			return max(cut, i-snapshotAbove)
		}
	}
	return cut
}

const snapshotAbove = 150

// countMessages counts your messages and the answers' prose, for "Earlier conversation · N".
func countMessages(items []*Item) int {
	n := 0
	for _, it := range items {
		if it.Parent == "" && (it.Kind == "user" || it.Kind == "text") {
			n++
		}
	}
	return n
}

// earlierItems is the chat before an item the phone has, as much as fits a frame.
func earlierItems(id, before string, packs bool) (int, any) {
	c := getChat(id)
	if c == nil {
		return 404, errBody("No such chat")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	var all []*Item
	left := len(c.pages)
	if end, ok := c.index[before]; ok {
		all = forApps(c.items[:end])
	} else {
		for _, p := range c.pagesWith(before) {
			items := p.items()
			if i := slices.IndexFunc(items, func(it *Item) bool { return it.ID == before }); i >= 0 {
				all, left, ok = forApps(items[:i]), p.Page-1, true
				break
			}
		}
		if !ok {
			return 404, errBody("No such message")
		}
	}
	size := 0
	for _, it := range all {
		size += roughSize(it)
	}
	for left > 0 && size < pageLeast() {
		left--
		more := forApps(c.pages[left].items())
		for _, it := range more {
			size += roughSize(it)
		}
		all = append(more, all...)
	}
	items := fitFrame(withNews(all), packs, wireJSON)
	out := make([]*Item, len(items)) // copies: a card is shown as its task is now
	for i, it := range items {
		out[i] = c.cardNow(it)
	}
	return 200, map[string]any{"items": wireItems(out, all), "earlier": c.pagedMessages(left) + countMessages(all[:len(all)-len(items)])}
}

func (c *Chat) stateCopy() ChatState {
	st := c.state
	st.Running = c.proc != nil
	st.Queued = len(c.queued) + len(c.heldBack)
	return st
}

// afterQuotes: the user's own words under the places they answer (lines with "> ", the app's Quotes.swift); all of it if there are none.
func afterQuotes(s string) string {
	rest := s
	for strings.HasPrefix(rest, ">") {
		_, rest, _ = strings.Cut(rest, "\n")
		if after, ok := strings.CutPrefix(rest, "\n"); ok {
			rest = after
		}
	}
	if strings.TrimSpace(rest) == "" {
		return s
	}
	return rest
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

func clip(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for i := range s { // not the whole text as runes: the list clips thousands of long ones each time it's made
		if n == 0 {
			return s[:i] + "…"
		}
		n--
	}
	return s
}

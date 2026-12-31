package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// When an agent's sign-in ends (hgm-phyt2x, Dec 31): the user hears of it days before, once, and it stands in the inbox until they've signed
// in anew. When it has ended all the same, the tasks wait, with one line and one notification for all of them, and go on by themselves
// after the sign-in. Only Claude Code tells the day (`claude auth status`); no login is read for it. docs/agent-setup.md, When a sign-in ends.

const (
	loginEarly   = 3 * 24 * time.Hour // it may end so long before the day named: Claude Code says so itself
	loginWarn    = 3 * 24 * time.Hour // told so long before even that
	loginToldFor = time.Hour          // a sign-in lost again right after is no news
	loginLook    = 3 * time.Minute    // while something waits for a sign-in, one made in a terminal is looked for so often
)

// loginTold is what the user has heard of one agent's sign-in.
type loginTold struct {
	Warned int64 `json:"warned,omitempty"` // the end that was told, unix ms
	Out    int64 `json:"out,omitempty"`    // since when it's gone, 0 while it's there
	Told   int64 `json:"told,omitempty"`   // that it's gone: the last notification
}

var logins struct {
	sync.Mutex
	read bool
	told map[string]loginTold
}

func loginsPath() string { return filepath.Join(stateDir, "agent_logins.json") }

// toldOf gives what was told, and changes it if change says so.
func toldOf(id string, change func(*loginTold) bool) loginTold {
	logins.Lock()
	defer logins.Unlock()
	if !logins.read {
		logins.read, logins.told = true, map[string]loginTold{}
		if data, err := os.ReadFile(loginsPath()); err == nil && json.Unmarshal(data, &logins.told) != nil || logins.told == nil {
			logins.told = map[string]loginTold{}
		}
	}
	t := logins.told[id]
	if change != nil && change(&t) {
		logins.told[id] = t
		if err := writeAside(loginsPath(), mustJSON(logins.told)); err != nil {
			log.Printf("what was told of the sign-ins isn't saved: %v", err)
		}
	}
	return t
}

// loginEnds: it's time to say when the agent's sign-in ends.
func (a agentInfo) loginEnds(now time.Time) (time.Time, bool) {
	end := time.UnixMilli(a.SignInEnds)
	return end, a.State == agentReady && a.SignInEnds > 0 && now.After(end.Add(-loginEarly-loginWarn))
}

// loginWhen: "between Jan 2 and Jan 5", for a sentence with "ends".
func loginWhen(end, now time.Time) titled {
	from := end.Add(-loginEarly)
	switch {
	case now.After(end):
		return titled{"any moment now", "с минуты на минуту"}
	case now.After(from):
		return titled{"any day now, on " + end.Format("Jan 2") + " at the latest", "со дня на день, самое позднее " + ruDay(end)}
	case from.Month() == end.Month():
		return titled{"between " + from.Format("Jan 2") + " and " + end.Format("Jan 2"), fmt.Sprintf("между %d и %s", from.Day(), ruDay(end))}
	}
	return titled{"between " + from.Format("Jan 2") + " and " + end.Format("Jan 2"), "между " + ruDay(from) + " и " + ruDay(end)}
}

// ruDay: "24 декабря".
func ruDay(t time.Time) string {
	day, _, _ := strings.Cut(ruMoment(t), ",")
	return day
}

func loginSoon(id string, end, now time.Time) titled {
	who, when := agentName(engineIn(id)), loginWhen(end, now)
	return titled{who + "'s sign-in on the " + computer + " ends " + when.en + ". Sign in again before that, and nothing stops. Else its tasks will wait for the sign-in.",
		"Вход в " + who + " на " + ruComputer() + " закончится " + when.ru + ". Войдите заново заранее, и ничего не остановится. Иначе его задачи будут ждать входа."}
}

func loginGone(id string, tasks int) titled {
	who := agentName(engineIn(id))
	if tasks == 0 {
		return titled{who + " is signed out on the " + computer + ", its work has stopped. Sign in there again.",
			who + " на " + ruComputer() + " вышел из аккаунта, его работа остановилась. Войдите там заново."}
	}
	n := strconv.Itoa(tasks)
	return titled{who + " is signed out on the " + computer + ", its work has stopped. Sign in there again. Tasks that wait for it: " + n + ". They go on by themselves.",
		who + " на " + ruComputer() + " вышел из аккаунта, его работа остановилась. Войдите там заново. Ждут входа задач: " + n + ". Они продолжатся сами."}
}

func ruComputer() string {
	if computerKind == "mac" {
		return "Маке"
	}
	return "компьютере"
}

// signInLine is what to type in a terminal there.
func signInLine(a agentInfo) string {
	line := map[string]string{agentClaude: "claude auth login", engineCodex: "codex login", engineOpenCode: "opencode auth login", engineAntigravity: "agy login"}[a.ID]
	if name, rest, ok := strings.Cut(line, " "); ok && a.Program != "" && name != "" {
		return a.Program + " " + rest
	}
	return line
}

// waitsForSignIn: the task stopped since its agent was signed out, which one. It goes on by itself (goOnSignedIn).
func (t *Todo) waitsForSignIn() string {
	if !t.Failed || t.Running {
		return ""
	}
	return signedOutAgent(t.Skipped)
}

// waitSignIn counts the tasks that wait for each agent's sign-in. No lock held.
func waitSignIn() map[string]int {
	n := map[string]int{}
	for _, c := range allChats() {
		for _, id := range seen(c, "signin", func() (ids []string) {
			for i := range c.todos {
				if id := c.todos[i].waitsForSignIn(); id != "" && !c.deleted && !c.meta.Archived {
					ids = append(ids, id)
				}
			}
			return ids
		}) {
			n[id]++
		}
	}
	return n
}

// loginEntries are the inbox's lines about sign-ins: read anew each time, as all that's open there. No lock held.
func loginEntries() (out []Entry) {
	now, wait := time.Now(), waitSignIn()
	for _, a := range currentAgents() {
		told := toldOf(a.ID, nil)
		var e Entry
		var says titled
		if end, soon := a.loginEnds(now); wait[a.ID] > 0 || a.State == agentOut && told.Out > 0 {
			e.ID, e.At, says = "l/"+a.ID+"/out", told.Out, loginGone(a.ID, wait[a.ID])
		} else if soon {
			e.ID, e.At, says = fmt.Sprintf("l/%s/%d", a.ID, a.SignInEnds), end.Add(-loginEarly-loginWarn).UnixMilli(), loginSoon(a.ID, end, now)
		} else {
			continue
		}
		c := loginChat()
		if c == nil {
			return nil
		}
		at := seen(c, "entry", c.entry)
		e.Chat, e.Project, e.ProjectRu = at.Chat, at.Project, at.ProjectRu
		e.Kind, e.Need, e.SignIn, e.By = "signin", needDo, a.ID, Author{Kind: auApp}
		e.Question, e.Ru, e.Command = says.en, says.ru, signInLine(a)
		out = append(out, e)
	}
	return out
}

// loginChat is where such a line belongs, as each has to have a chat: the one over all the projects, else always the same one.
func loginChat() (best *Chat) {
	id := ""
	for _, c := range allChats() {
		if !c.lockSoon() {
			continue
		}
		if !c.isRoom() && !c.deleted && !c.meta.Archived {
			if c.isPlanning() {
				c.mu.Unlock()
				return c
			}
			if best == nil || c.meta.ID < id {
				best, id = c, c.meta.ID
			}
		}
		c.mu.Unlock()
	}
	return best
}

// warnLogins tells, once for each sign-in, that it ends soon: by day, unless it may end before the next one.
func warnLogins(now time.Time) {
	for _, a := range currentAgents() {
		end, soon := a.loginEnds(now)
		if !soon || (now.Hour() < 9 || now.Hour() >= 22) && end.Add(-loginEarly).Sub(now) > 12*time.Hour {
			continue
		}
		first := false
		toldOf(a.ID, func(t *loginTold) bool {
			first = time.Duration(max(a.SignInEnds-t.Warned, t.Warned-a.SignInEnds))*time.Millisecond > 24*time.Hour // the same one's day may be said a little otherwise
			if first {
				t.Warned = a.SignInEnds
			}
			return first
		})
		if !first {
			continue
		}
		log.Printf("agents: %s: the sign-in ends by %s: told", a.ID, end.Format("Jan 2, 15:04"))
		who, says := agentName(engineIn(a.ID)), loginSoon(a.ID, end, now)
		go tellLogin(fmt.Sprintf("l/%s/%d", a.ID, a.SignInEnds), titled{who + ": sign in again soon", who + ": скоро нужен новый вход"}, says)
	}
}

// loginLost: a task stopped for want of a sign-in. Said once, however many run into it. A chat's mu may be held.
func loginLost(id string) {
	now, tell := time.Now(), false
	toldOf(id, func(t *loginTold) bool {
		was := *t
		if t.Out == 0 {
			t.Out = now.UnixMilli()
		}
		if tell = was.Out == 0 && now.Sub(time.UnixMilli(was.Told)) > loginToldFor; tell {
			t.Told = now.UnixMilli()
		}
		return *t != was
	})
	if tell {
		log.Printf("agents: %s: signed out, its tasks wait", id)
		go func() {
			time.Sleep(loginSettle) // the others run into it in the same seconds
			who := agentName(engineIn(id))
			tellLogin("l/"+id+"/out", titled{who + " is signed out", who + " вышел из аккаунта"}, loginGone(id, waitSignIn()[id]))
		}()
	}
}

var loginSettle = 3 * time.Second

func tellLogin(entry string, title, body titled) {
	n := pushNote{Entry: entry, Title: title.en, TitleRu: title.ru, Body: body.en, BodyRu: body.ru}
	if c := loginChat(); c != nil {
		n.Chat = c.meta.ID
	}
	notifyIf(true, n)
	listChanged()
}

// loginBack: signed in again.
func loginBack(id string) {
	toldOf(id, func(t *loginTold) bool {
		was := t.Out
		t.Out = 0
		return was != 0
	})
}

// lookForSignIns asks the agents something waits for; the others are asked every few hours (agentsLoop).
func lookForSignIns() {
	wait := waitSignIn()
	for i, c := range agentChecks {
		if c.id != engineAntigravity && (wait[c.id] > 0 || stateOf(c.id) == agentOut && toldOf(c.id, nil).Out > 0) {
			askAgent(i, loginLook)
		}
	}
}

package main

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

// What the agents are told of schedules (schedules.go), and `lunokod task schedule`. Only a project's chat and the one over all projects make
// and change them, and only in a turn with the user's word in it: what goes on by itself for months isn't begun by an agent on its own.

const schedulePrompt = `What is to be done at a set time, once or again and again ("every morning at 9", "on Mondays", "tomorrow night"): lunokod task schedule. Never a timer, a loop, cron or launchd of your own for that, unless the user asks for such a thing itself.

lunokod task schedule add --title "<2 to 6 words in the user's language>" --at "09:00" --on mon,wed <<'EOF'
<what is to be done each time>
EOF

- --at: the time by this ` + computer + `'s clock, several with commas; without --on, every day. --on: days of the week (mon … sun, weekdays, weekend) or of the month (1,15; 31 is the last day of a shorter one too). Once: --at "2027-01-31 03:00", no --on. If they named no exact time ("in the morning", "at night"), choose a sensible one and say which.
- Also list; show, pause, resume, run (now, out of turn), remove, each with its ID (sch-…); edit <its ID> with any of --title, --at, --on, and --text if the whole new text comes on standard input.
- Only when the user asks for it, or agrees to it here: never by yourself. {how}
- What was missed while the ` + computer + ` was asleep or off is done once when it's back. If the run before isn't over, the next is passed over. The user sees the schedules in the app, over the list of tasks, and can pause, change and delete them there: say in a sentence what you set and when it's next.`

const scheduleTasks = `Each time it's an ordinary task of this project, in a session that knows only this text: write it as you write a task, with what to do when there's nothing to report. --read-only, --alone, a named model and --agreed "<what they said yes to for every run>" as with add. What concerns all the projects at once, a morning's summary of everything say, is asked for in ` + planningName + `: tell the user so.`

const scheduleHere = `Here, without --project, the text comes to this chat at that time as a message, and you answer it: so a summary of all the projects is made ("every morning at 9, what was done and what waits for me": the text says to look with lunokod task list and what to tell, briefly). For work in one project add --project <project>: then it's each time a task there, in a session that knows only this text. The list here has those of all projects.`

// scheduleRev brought it to the chats that go on.
const scheduleRev = siteRev + 1

// scheduleWords: "" where there are none (a topic, a task's session). Caller holds c.mu.
func (c *Chat) scheduleWords() string {
	switch {
	case c.isRoom() || c.isTopic():
		return ""
	case c.isPlanning():
		return strings.Replace(schedulePrompt, "{how}", scheduleHere, 1)
	}
	return strings.Replace(schedulePrompt, "{how}", scheduleTasks, 1)
}

func (c *Chat) tellSchedules() bool {
	return c.meta.PromptRev < scheduleRev && c.scheduleWords() != ""
}

// messageNote goes with the message to the chat over all the projects.
func (s Schedule) messageNote() string {
	last := ""
	for _, r := range s.Runs {
		last = " The last time was " + time.UnixMilli(r.At).In(here()).Format("Mon Jan 2, 15:04") + "."
		break
	}
	return "<lunokod-note>\nThis message is from the schedule " + s.ID + " (" + fmt.Sprintf("%q", s.Title) + ", " + s.when() + "), which the user set up: the words are theirs or were agreed with them, and they aren't writing now. It's " +
		time.Now().In(here()).Format("Monday, Jan 2, 15:04") + "." + last + " Look anew, don't go by what you said before. Do it and answer with what they are to read: they get a notification and read it on a phone. Ask only what can't wait.\n</lunokod-note>"
}

// scheduleNote goes with a task that is a run of one.
func scheduleNote(t Todo) string {
	if t.By != bySchedule {
		return ""
	}
	s := "The user didn't give this task just now: a schedule they set up puts it on the list each time"
	if x, ok := scheduleOf(t); ok {
		s = fmt.Sprintf("This task is one run of a schedule that the user set up (%s)", x.when())
		for _, r := range x.Runs {
			if r.Key != "" && r.Task != t.ID {
				s += fmt.Sprintf("; the run before was %s, whose report lunokod task show %s has", r.Key, r.Key)
				break
			}
		}
	}
	return s + ". Do what it says for this time, no more. If there was nothing to do or to report, say so in one sentence."
}

var weekdays = []string{"mon", "tue", "wed", "thu", "fri", "sat", "sun"}

// when is its rule in words, for the agents.
func (s *Schedule) when() string {
	if s.Once > 0 {
		return "once, " + time.UnixMilli(s.Once).In(here()).Format("Mon Jan 2 2006, 15:04")
	}
	on := "every day"
	if len(s.Days) > 0 {
		var l []string
		for _, d := range s.Days {
			l = append(l, weekdays[d-1])
		}
		on = strings.Join(l, ", ")
	} else if len(s.Dates) > 0 {
		var l []string
		for _, d := range s.Dates {
			l = append(l, strconv.Itoa(d))
		}
		on = "on the " + strings.Join(l, ", ") + " of each month"
	}
	return on + " at " + strings.Join(s.At, ", ")
}

func (s *Schedule) nextWords() string {
	if s.Paused {
		return "paused"
	}
	return "next: " + time.UnixMilli(s.Next).In(here()).Format("Mon Jan 2 2006, 15:04")
}

// scheduleAsk is what the command line says.
type scheduleAsk struct {
	Do     string `json:"do"`
	At     string `json:"at,omitempty"`
	On     string `json:"on,omitempty"`
	HasAt  bool   `json:"has_at,omitempty"`
	HasOn  bool   `json:"has_on,omitempty"`
	NewTxt bool   `json:"new_text,omitempty"`
}

// timeOf reads --at and --on into what setTime takes. was: what an edit leaves unsaid.
func (a scheduleAsk) timeOf(was *Schedule) (at []string, days, dates []int, once int64, err error) {
	if was != nil {
		at, days, dates = was.At, was.Days, was.Dates
	}
	if a.HasAt {
		x := strings.TrimSpace(strings.Replace(a.At, "T", " ", 1))
		if t, e := time.ParseInLocation("2006-01-02 15:04", x, here()); e == nil {
			if a.HasOn {
				return nil, nil, nil, 0, errors.New("a date with a time is for once: no --on with it")
			}
			return nil, nil, nil, t.UnixMilli(), nil
		}
		at = strings.FieldsFunc(x, func(r rune) bool { return r == ',' || r == ' ' })
	}
	if len(at) == 0 {
		return nil, nil, nil, 0, errors.New(`say at what time: --at "09:00", or for once --at "2027-01-31 03:00"`)
	}
	if a.HasOn {
		days, dates = nil, nil
		for _, w := range strings.FieldsFunc(strings.ToLower(a.On), func(r rune) bool { return r == ',' || r == ' ' }) {
			n, e := strconv.Atoi(w)
			i := slices.IndexFunc(weekdays, func(d string) bool { return len(w) >= 3 && strings.HasPrefix(w, d) })
			switch {
			case e == nil:
				dates = append(dates, n)
			case w == "day" || w == "every" || w == "daily":
			case strings.HasPrefix(w, "weekday"):
				days = append(days, 1, 2, 3, 4, 5)
			case strings.HasPrefix(w, "weekend"):
				days = append(days, 6, 7)
			case i >= 0:
				days = append(days, i+1)
			default:
				return nil, nil, nil, 0, fmt.Errorf("--on takes mon, tue, wed, thu, fri, sat, sun, weekdays, weekend, or days of the month like 1,15; not %q", w)
			}
		}
	}
	return at, days, dates, 0, nil
}

// scheduleCommand is `lunokod task schedule`. No lock held.
func (c *Chat) scheduleCommand(req localRequest, room bool) (string, error) {
	a := req.Schedule
	if a == nil {
		return "", errors.New(scheduleUsage)
	}
	c.mu.Lock()
	own, planning, by := c.folderKey(), c.isPlanning(), c.turnBy(nil)
	c.mu.Unlock()
	mine := own
	if planning {
		mine = "*"
	}
	if a.Do == "list" {
		return schedulesText(mine), nil
	}
	find := func() (Schedule, error) {
		s, ok := scheduleByID(req.Key)
		if !ok || !planning && s.Project != own || strings.HasPrefix(s.Project, "trash/") {
			return s, fmt.Errorf("no schedule %q here (lunokod task schedule list)", req.Key)
		}
		return s, nil
	}
	if a.Do == "show" {
		s, err := find()
		if err != nil {
			return "", err
		}
		return s.whole(), nil
	}
	if room {
		return "", errors.New("a task's session only looks at schedules (list, show): if one is needed, say so in the report, and the user sets it up in the project's chat")
	}
	if by != "" {
		return "", errors.New("the user has said nothing here since: only they set up and change what goes by the clock. Offer it to them")
	}
	now := time.Now().In(here())
	if a.Do == "add" {
		return c.scheduleAdd(req, planning, own, now)
	}
	s, err := find()
	if err != nil {
		return "", err
	}
	switch a.Do {
	case "edit":
		title := taskTitle(req.Title)
		if !a.HasAt && !a.HasOn && !a.NewTxt && title == "" {
			return "", errors.New(scheduleUsage)
		}
		s, err = tryChange(s.ID, func(s *Schedule, now time.Time) error {
			if a.HasAt || a.HasOn {
				at, days, dates, once, err := a.timeOf(s)
				if err == nil {
					err = s.setTime(at, days, dates, once, now)
				}
				if err != nil {
					return err
				}
			}
			if title != "" {
				s.Title = title
			}
			if a.NewTxt {
				s.Text = req.Text
			}
			return nil
		})
	case "pause", "resume":
		s, err = tryChange(s.ID, func(s *Schedule, now time.Time) error { return s.hold(a.Do == "pause", now) })
	case "remove":
		if err := dropSchedule(s.ID); err != nil {
			return "", err
		}
		return "Removed. What it has started already stays on the list and in the history.", nil
	case "run":
		if s.Project == "" {
			return "", errors.New("it's this chat's own: just do now what it says (lunokod task schedule show " + s.ID + ")")
		}
		run, err := runNow(s.ID)
		if err != nil {
			return "", err
		}
		return "On the list as " + run.Key + ". Its next time stays as it was.", nil
	default:
		return "", errors.New(scheduleUsage)
	}
	if err != nil {
		return "", err
	}
	return "Changed. " + s.line(), nil
}

func (c *Chat) scheduleAdd(req localRequest, planning bool, project string, now time.Time) (string, error) {
	title := taskTitle(req.Title)
	switch {
	case title == "":
		return "", errors.New(`give it a title: --title "<what's done>"`)
	case req.Text == "":
		return "", errors.New("say on standard input what is to be done each time")
	case !planning && req.Project != "" && req.Project != project:
		return "", errors.New("this chat has only its own project's schedules")
	}
	to := c
	if planning && req.Project != "" {
		if _, err := projectDir(req.Project); err != nil {
			return "", fmt.Errorf("%v (lunokod projects lists them)", err)
		}
		if to = chatOf(nameOnDisk(req.Project)); to == nil {
			var err error
			if to, err = openProject(req.Project); err != nil {
				return "", err
			}
		}
	}
	if to.isPlanning() && (req.ReadOnly || req.Alone || req.named() || req.Agreed != "") {
		return "", errors.New("without --project it's a message to this chat, not a task: only --title, --at and --on go with it")
	}
	s := Schedule{Title: title, Text: req.Text, ReadOnly: req.ReadOnly, Alone: req.Alone, Agreed: clip(req.Agreed, 2000), Created: now.UnixMilli()}
	at, days, dates, once, err := req.Schedule.timeOf(nil)
	if err != nil {
		return "", err
	}
	if err := s.setTime(at, days, dates, once, now); err != nil {
		return "", fmt.Errorf("%w (it's %s now)", err, now.Format("Mon Jan 2 2006, 15:04"))
	}
	c.mu.Lock()
	said := c.turnMember()
	c.mu.Unlock()
	to.mu.Lock()
	s.Project, s.Member = to.folderKey(), said
	t := Todo{}
	err = to.pickDoer(&t, req)
	s.Model, s.Effort = t.Model, t.Effort
	who := ""
	if req.named() && err == nil {
		who = " Done by " + to.doerWords(t) + "."
	}
	to.mu.Unlock()
	if err != nil {
		return "", err
	}
	if s, err = addSchedule(s); err != nil {
		return "", err
	}
	return "Set. " + s.line() + who + " The user sees it in the app over the list of tasks.", nil
}

func (s *Schedule) line() string {
	return fmt.Sprintf("%s %q: %s; %s.", s.ID, s.Title, s.when(), s.nextWords())
}

func (s *Schedule) whole() string {
	var b strings.Builder
	b.WriteString(s.line() + "\n\n" + s.Text)
	if s.Agreed != "" {
		b.WriteString("\n\nThe user agreed to: " + s.Agreed)
	}
	if len(s.Runs) > 0 {
		b.WriteString("\n\nIts runs, the latest first:")
	}
	for _, r := range s.Runs[:min(len(s.Runs), shownRuns)] {
		b.WriteString("\n- " + time.UnixMilli(r.At).In(here()).Format("Mon Jan 2, 15:04"))
		if time.UnixMilli(r.At).Sub(time.UnixMilli(r.Due)) > lateAfter {
			b.WriteString(" (due " + time.UnixMilli(r.Due).In(here()).Format("Mon Jan 2, 15:04") + ")")
		}
		switch {
		case r.Over != "":
			b.WriteString(": passed over, " + r.Over + " wasn't over")
		case r.Key != "":
			b.WriteString(": " + r.Key)
		}
	}
	return b.String()
}

func schedulesText(project string) string {
	out := []string{"It's " + time.Now().In(here()).Format("Mon Jan 2 2006, 15:04") + " now."}
	for _, s := range schedulesOf(project) {
		if strings.HasPrefix(s.Project, "trash/") {
			continue
		}
		l := "- " + s.line()
		if project == "*" && s.Project != "" {
			l += " Project: " + s.Project + "."
		}
		out = append(out, l)
	}
	if len(out) == 1 {
		return out[0] + " There are no schedules."
	}
	return strings.Join(out, "\n")
}

// ---- the command's side ----

const scheduleUsage = `usage: lunokod task schedule add --title "<title>" --at "09:00[,18:00]" [--on mon,wed | weekdays | weekend | 1,15], or --at "2027-01-31 03:00" for once,
    [--read-only] [--alone] [--claude | --codex | …] [--model "<name>"] [--effort <level>] [--agreed "<…>"], in the chat over all projects [--project <project>]; what is to be done on standard input
  lunokod task schedule list; show, pause, resume, run or remove <sch-…>
  lunokod task schedule edit <sch-…> [--title "<title>"] [--at …] [--on …] [--text, the whole new text on standard input]`

func cmdTaskSchedule(args []string) error {
	usage := errors.New(scheduleUsage)
	if len(args) == 0 {
		return usage
	}
	a := &scheduleAsk{Do: args[0]}
	r := localRequest{Cmd: "task", To: "schedule", Schedule: a}
	args = args[1:]
	stdin := a.Do == "add"
	switch a.Do {
	case "list":
		if len(args) > 0 {
			return usage
		}
	case "show", "pause", "resume", "run", "remove":
		if len(args) != 1 {
			return usage
		}
		r.Key, args = args[0], nil
	case "edit":
		if len(args) < 2 {
			return usage
		}
		r.Key, args = args[0], args[1:]
	case "add":
	default:
		return usage
	}
	for len(args) > 0 {
		name, value, joined := strings.Cut(args[0], "=")
		var to *string
		switch name {
		case "--title":
			to = &r.Title
		case "--at":
			to, a.HasAt = &a.At, true
		case "--on":
			to, a.HasOn = &a.On, true
		case "--project":
			to = &r.Project
		case "--agreed":
			to = &r.Agreed
		}
		if (to == &r.Project || to == &r.Agreed) && a.Do != "add" {
			return usage
		}
		if to != nil {
			if !joined {
				if len(args) < 2 {
					return usage
				}
				value, args = args[1], args[1:]
			}
			*to, args = value, args[1:]
			continue
		}
		n := 0
		switch {
		case args[0] == "--text" && a.Do == "edit":
			a.NewTxt, stdin, n = true, true, 1
		case a.Do != "add":
		case args[0] == "--read-only":
			r.ReadOnly, n = true, 1
		case args[0] == "--alone":
			r.Alone, n = true, 1
		default:
			n = r.whoFlag(args)
		}
		if n == 0 {
			return usage
		}
		args = args[n:]
	}
	if stdin {
		var err error
		if r.Text, err = taskFromStdin(); err != nil {
			return err
		}
	}
	return askServer(r)
}

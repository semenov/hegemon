package main

import (
	"fmt"
	"log"
	"slices"
	"strings"
)

// Between a task's report and its end lies the rest of the agent's turn. What the user adds meanwhile goes into the session at
// work, and takes the report back (hgm-2up635): the task ended with the old one before, and what was done for the addition stayed
// on its branch with nobody told. And before a task ends as done, the server looks itself whether all of it is in main.

// takenBack is for the note with a word said to the session that does the task: its report isn't in force any more. "" without one.
// Caller holds c.mu.
func (c *Chat) takenBack(id string) string {
	j, _ := c.auto().lead(id)
	again := ""
	switch j.Report {
	case "":
		return ""
	case "done":
		again = "You had reported the task as done already. Do what this message asks, or answer it"
		if j.Copy > 0 {
			again += "; what you change now has to be committed and merged as before (hegemon task merge, hegemon task land)"
		}
		again += ". Then report again, also if nothing had to be changed: hegemon task done, with the whole report, since it replaces the first one."
	case "wait":
		again = "You had said that only waiting is left. If that's still so after this message: hegemon task wait again."
	case putAsideToMerge:
		again = "You had asked to merge, and were to be put aside until it's your turn. Once everything is committed, what this message adds too: hegemon task merge again."
	default:
		again = "You had reported the task already (hegemon task " + j.Report + "). Go on by this message, and report again at the end."
	}
	return "That earlier word of yours isn't in force any more, because of this message. " + again
}

// withTakenBack adds it to a note.
func withTakenBack(note, back string) string {
	if back == "" {
		return note
	}
	return strings.Replace(note, "\n</hegemon-note>", "\n"+back+"\n</hegemon-note>", 1)
}

// saidMore: a word on the task went into the session at work (resp is what send said): what was reported before it is taken
// back. The text of a "done" is kept: the task ends with it if the agent has nothing to add and never says so. Caller holds c.mu.
func (c *Chat) saidMore(id string, resp any) {
	if m, ok := resp.(map[string]any); ok {
		item, _ := m["id"].(string)
		c.setJob(id, func(j *Job) { j.Word = item })
	}
	l, on := c.auto().lead(id)
	if !on || l.Report == "" {
		return
	}
	log.Printf("chat %s: task %s: more to do after its report (%s)", c.meta.ID[:8], l.Task, l.Report)
	c.setJob(l.Task, func(j *Job) {
		j.takeBack()
		j.Nudges, j.Asks = 0, 0
	})
	if i := c.todoAt(l.Task); i >= 0 && l.Report == "blocked" {
		c.todos[i].Need = nil
	}
}

func (j *Job) takeBack() {
	switch j.Report {
	case "done":
		j.Before = j.Said
	case putAsideToMerge: // it asks for its turn again
		j.Merge, j.MergeAt = "", 0
	}
	j.Report, j.Said = "", ""
}

// unread: something was said on the task that its agent hasn't got yet, so its report can't be about that. Caller holds c.mu,
// not r's.
func (c *Chat) unread(r *Chat, id string) bool {
	own, _ := c.auto().job(id)
	lead, _ := c.auto().lead(id)
	r.mu.Lock()
	defer r.mu.Unlock()
	return own.Word != "" && slices.Contains(r.queued, own.Word) || lead.Word != "" && slices.Contains(r.queued, lead.Word)
}

const unreadText = "Not in force: more was written on this task meanwhile, and you get it next. Do what it asks, then report again, with the whole report. If nothing else is left till then, end your turn now with one short sentence."

// leftOut is what of a task about to end as done isn't in main, nil if all is. Takes a while: no lock held.
func leftOut(w workplace) error {
	if !gitOK(w.Dir, "rev-parse", "-q", "--verify", "HEAD") { // the copy is gone: nothing to be learned
		return nil
	}
	return notLanded(w)
}

const leftOutNote = "You had reported this task as done, but not everything of it is in %s: %v\nMerge it (commit, hegemon task merge, hegemon task land), or remove what isn't needed, and report again, with the whole report."

// endsShort: the task ends as done though not all of it could be merged: that's put on its branch, and said in the report.
// The session is over, and c.opening keeps others from it. No lock held but c.autoMu.
func (c *Chat) endsShort(j Job, text string) {
	defer func() {
		c.mu.Lock()
		c.opening = ""
		c.mu.Unlock()
	}()
	c.mu.Lock()
	i := c.todoAt(j.Task)
	if i < 0 {
		c.mu.Unlock()
		return
	}
	t, main := c.todos[i].own(), c.mainDir()
	left := c.groupLeft(t.Group, t.ID)
	c.mu.Unlock()
	at := ownBranch(main, t.branch(), t.Key, left)
	cs := commitsIn(main, "refs/heads/"+j.Base+"..refs/heads/"+at)
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, on := c.auto().job(j.Task); !on || c.todoAt(j.Task) < 0 { // cancelled meanwhile
		return
	}
	say := fmt.Sprintf("Not merged into %s: part of the work stayed on the branch %s.", j.Base, at)
	if inRussian(text + t.Text) {
		say = fmt.Sprintf("Не слито в %s: часть работы осталась в ветке %s.", j.Base, at)
	}
	for _, x := range cs {
		say += "\n- " + x.Subject
	}
	log.Printf("chat %s: task %s: ends with %d commits left on %s", c.meta.ID[:8], t.Key, len(cs), at)
	c.taskOver(j, "done", strings.TrimSpace(text+"\n\n"+say))
	k := slices.IndexFunc(c.doneTodos, func(d Todo) bool { return d.ID == j.Task })
	if k < 0 || len(cs) == 0 || len(c.doneTodos[k].Runs) == 0 {
		return
	}
	r := c.doneTodos[k].lastRun()
	for n := range r.Repos {
		if p := &r.Repos[n]; p.Copy > 0 && p.Path == "." {
			p.Unfinished = []BranchWork{{Name: at, Commits: cs}}
		}
	}
	c.todosChanged()
}

// groupLeft: other tasks still go by the branch several share. Caller holds c.mu.
func (c *Chat) groupLeft(group, but string) bool {
	return group != "" && slices.ContainsFunc(c.todos, func(t Todo) bool { return t.Group == group && t.ID != but })
}

// ownBranch frees the task's copy and puts all that's left in it, committed or not, on the branch named after the task, where
// it's looked for, also when it was done on one shared with others (left: they still go by that, and it stays). It returns the
// branch where the work is: the shared one, if the task's own has something else on it.
func ownBranch(main, shared, key string, left bool) string {
	if _, err := leaveCopies(main, shared); err != nil {
		log.Printf("the branch %s: %v", shared, err)
		return shared
	}
	if key == "" || shared == key || !hasBranch(main, shared) {
		return key
	}
	had, err := isBranch(main, key)
	if err != nil { // taken for "no", what's there would be written over
		log.Printf("the branch %s: %v", key, err)
		return shared
	}
	if had {
		if !gitOK(main, "merge-base", "--is-ancestor", "refs/heads/"+key, "refs/heads/"+shared) {
			return shared
		}
		if _, err := leaveCopies(main, key); err != nil {
			log.Printf("the branch %s: %v", key, err)
			return shared
		}
	}
	if _, err := git(main, "branch", "--no-track", "-f", key, shared); err != nil {
		log.Printf("the branch %s: %v", key, err)
		return shared
	}
	if cut, err := git(main, "rev-parse", "-q", "--verify", cutRef(shared)); err == nil && !left {
		if _, err := git(main, "update-ref", cutRef(key), cut); err == nil {
			git(main, "update-ref", "-d", cutRef(shared))
		}
	}
	if !left {
		git(main, "branch", "-q", "-D", shared)
	}
	return key
}

// sharedLeft is the branch the cancelled task shared with others, if work of it is still only there.
func (t Todo) sharedLeft(main string) string {
	if t.Was == nil || t.Was.Group == "" {
		return ""
	}
	s := t.Was.branch()
	if !hasBranch(main, s) || hasBranch(main, t.Key) && gitOK(main, "merge-base", "--is-ancestor", "refs/heads/"+s, "refs/heads/"+t.Key) {
		return ""
	}
	return s
}

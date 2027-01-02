package main

import (
	"cmp"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// What was deleted comes back (hgm-d2r8zr): a project's chat with its tasks, schedules and folder, or a topic. Deleting writes down where
// everything went, in the chat itself; "Recently deleted" in the app's settings lists them. A chat begun since by the same name is never
// touched: what comes back gets another name or, if it's of the very same folder, becomes a topic. docs/storage.md, Deleted chats.

// deletion is what a deleted chat's file knows of how it went. Those from before Dec 31 have none.
type deletion struct {
	At     int64       `json:"at"`            // unix ms
	Dir    string      `json:"dir,omitempty"` // the folder it had
	Moved  []movedAway `json:"moved,omitempty"`
	Folder uint64      `json:"folder,omitempty"` // the folder's number on its disk: known again wherever it was put back to
	Tasks  string      `json:"tasks,omitempty"`  // what the project's tasks and schedules are kept under now
	Place  *place      `json:"place,omitempty"`  // it was connected from elsewhere, and only forgotten
}

// movedAway is a folder that went to the Trash; To is "" if it isn't known where there.
type movedAway struct {
	From string `json:"from"`
	To   string `json:"to,omitempty"`
}

// folder is where the chat's own folder went; the others are the project's copies.
func (d *deletion) folder(dir string) movedAway {
	at := movedAway{From: dir}
	for _, m := range d.Moved {
		if m.From == dir {
			if at = m; m.inTrash() {
				break // the first: what was there after a deletion that failed halfway is an empty one
			}
		}
	}
	return at
}

// standStill ends all that works in the folders about to go, and waits till it's gone: an agent still at it, or a command, makes a folder anew
// behind the deletion, and what comes back from the Trash finds its place taken. Nothing begins there till what it returns is called.
// No lock held but oneChatMu.
func (c *Chat) standStill() (over func()) {
	c.autoMu.Lock() // whoever was about to start one has done so
	c.mu.Lock()
	c.leaving, c.clearing = true, c.clearing+1
	gone := []func(){c.cutOff()}
	for _, t := range append(slices.Clone(c.todos), c.doneTodos...) {
		if r := getChat(t.Room); r != nil {
			r.mu.Lock()
			gone = append(gone, r.cutOff())
			r.mu.Unlock()
		}
	}
	runs := linksWhere(func(l *Link) bool { return l.Kind == linkRun && l.Run.How == "" && l.From.Chat == c.meta.ID })
	c.mu.Unlock()
	c.autoMu.Unlock()
	for _, l := range runs {
		stopLong(l, "gone")
	}
	for _, f := range gone {
		f()
	}
	runsEnded(runs)
	return func() {
		c.mu.Lock()
		c.leaving, c.clearing = false, c.clearing-1
		c.mu.Unlock()
	}
}

// deleting is what's written down of the chat's deletion that begins now, or goes on from one that failed halfway. Caller holds c.mu.
func (c *Chat) deleting() *deletion {
	d := &deletion{Dir: c.projectDir(), Folder: fileNumber(c.projectDir())}
	if was := c.meta.Deleted; was != nil {
		if was.folder(was.Dir).inTrash() || was.Place != nil && !isConnected(c.meta.Project) { // else its folder has never gone, or is back
			*d = *was
		} else if d.Folder == 0 && was.Dir == d.Dir {
			d.Folder = was.Folder // gone, and the server ended before it could note where: put back by hand, it's known
		}
		d.Moved, d.Tasks = slices.DeleteFunc(slices.Clone(was.Moved), func(m movedAway) bool { return !m.inTrash() }), was.Tasks
	}
	d.At = time.Now().UnixMilli()
	return d
}

// inTrash: it's still there, or can't be looked at.
func (m movedAway) inTrash() bool {
	if m.To == "" {
		return false
	}
	_, err := os.Lstat(m.To)
	return !errors.Is(err, os.ErrNotExist)
}

func (m movedAway) back(to string) error {
	if there(to) {
		return fmt.Errorf("there's a folder %s already", tildePath(to))
	}
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	return takeFromTrash(m.To, to)
}

const inTrashStill = "The folder couldn't be taken out of the Trash. Put it back by hand, then restore the chat: "

// ---- the list ----

type deletedRow struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Topic  bool   `json:"topic,omitempty"`
	At     int64  `json:"at"`              // unix ms
	Tasks  int    `json:"tasks,omitempty"` // that come back with it
	Folder string `json:"folder"`          // "trash", "there", "gone": it begins with an empty one
}

const deletedMost = 100

// goneChats are those deleted since the start, with chatsMu: their agents' last words may still be saved with them.
var goneChats = map[string]*Chat{}

// letGone: the chat deleted a moment ago writes what it has, and nothing from then on: another one is made of its file.
func letGone(id string) error {
	chatsMu.Lock()
	c := goneChats[id]
	chatsMu.Unlock()
	if c == nil {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.writeLocked(); err != nil {
		return err
	}
	c.down = true
	chatsMu.Lock()
	defer chatsMu.Unlock()
	delete(goneChats, id)
	roomSeq[id] = c.seq // it counts on: an app that had it open would take new events for ones it has
	return nil
}

// savedAndGone: the chat's file among the deleted ones, unless the chat is there (the server ended while it was being deleted or restored).
func savedAndGone(id string) (*savedChat, error) {
	chatsMu.Lock()
	_, row := topicRows[id]
	back := row || chats[id] != nil || topics[id] != nil
	chatsMu.Unlock()
	if back || id == "" || safeName(id) != id {
		return nil, os.ErrNotExist
	}
	s, err := readChat(filepath.Join(deletedDir(), id+".json"))
	if err == nil && s.Meta.ID != id {
		err = errors.New("it's another chat's file")
	}
	return s, err
}

func listDeleted() (int, any) {
	files, _ := filepath.Glob(filepath.Join(deletedDir(), "*.json"))
	rows := []deletedRow{}
	for _, f := range files {
		s, err := savedAndGone(strings.TrimSuffix(filepath.Base(f), ".json"))
		if err != nil {
			if !errors.Is(err, os.ErrNotExist) {
				log.Printf("deleted chat %s can't be read, and stays where it is: %v", f, err)
			}
			continue
		}
		if len(s.Items) == 0 && s.Meta.Pages == 0 {
			continue // nothing was ever said there
		}
		c := &Chat{meta: s.Meta}
		r := deletedRow{ID: s.Meta.ID, Name: c.name(), Topic: c.isTopic(), Folder: "gone"}
		if r.Topic {
			r.Name = s.Meta.Title
		}
		d := s.Meta.Deleted
		if d == nil {
			d = &deletion{}
			if fi, err := os.Stat(f); err == nil {
				d.At = fi.ModTime().UnixMilli()
			}
		}
		r.At = d.At
		if d.Tasks != "" {
			open, done := projectTasks(d.Tasks)
			r.Tasks = len(open) + len(done)
		}
		switch was := c.wasIn(d); {
		case d.folder(was).inTrash():
			r.Folder = "trash"
		case r.Topic || s.Meta.Project == "", d.Place != nil, folderNow(was, d) != "": // a topic's folder is nothing the user knows of
			r.Folder = "there"
		}
		rows = append(rows, r)
	}
	slices.SortFunc(rows, func(a, b deletedRow) int { return cmp.Or(cmp.Compare(b.At, a.At), strings.Compare(a.ID, b.ID)) })
	return 200, rows[:min(len(rows), deletedMost)]
}

// wasIn is the folder it had. A project's name may lead to another one by now.
func (c *Chat) wasIn(d *deletion) string {
	switch {
	case d.Dir != "":
		return d.Dir
	case c.meta.Idea:
		return filepath.Join(conf().SketchesDir, c.meta.Project)
	case c.isTopic():
		return c.projectDir()
	}
	return filepath.Join(conf().ProjectsDir, c.meta.Project)
}

// folderNow is the project whose folder is the deleted chat's own, "" if there's none: put back by hand, or never moved.
func folderNow(was string, d *deletion) string {
	for _, p := range allProjects() {
		if d.Folder != 0 && fileNumber(p.Dir) == d.Folder || d.Folder == 0 && p.Dir == was {
			return p.Name
		}
	}
	return ""
}

// ---- back ----

func restoreDeleted(id string) (int, any) {
	oneChatMu.Lock()
	defer oneChatMu.Unlock()
	if c := getChat(id); c != nil { // asked twice
		c.mu.Lock()
		defer c.mu.Unlock()
		return 200, c.summary().wire()
	}
	if err := letGone(id); err != nil {
		return 500, errBody(diskTrouble(err))
	}
	s, err := savedAndGone(id)
	if errors.Is(err, os.ErrNotExist) {
		return 404, errBody("No such chat")
	} else if err != nil {
		return 500, errBody(err.Error())
	}
	c := newChat(s.Meta)
	c.restore(c.takePages(deletedDir(), s.Items))
	d := c.meta.Deleted
	if d == nil {
		d = &deletion{}
	}
	c.meta.Deleted, c.meta.Cut, c.meta.Becomes = nil, nil, ""
	if c.isTopic() {
		err = c.topicBack(d)
	} else {
		err = c.projectBack(d)
	}
	if err != nil {
		log.Printf("chat %s stays deleted: %v", id, err)
		c.mu.Lock()
		c.down = true // it saves nothing
		c.mu.Unlock()
		return 500, errBody(err.Error())
	}
	listChanged()
	c.mu.Lock()
	defer c.mu.Unlock()
	log.Printf("chat %s is back from the deleted ones: %s", id, c.name())
	return 200, c.summary().wire()
}

const isBack = "Restored from the deleted chats"

func (c *Chat) topicBack(d *deletion) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	dir := c.projectDir()
	if m := d.folder(dir); !there(dir) && m.inTrash() {
		if err := m.back(dir); err != nil {
			return errors.New(inTrashStill + err.Error())
		}
	} else if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	return c.comesBack(isBack)
}

// projectBack: caller holds oneChatMu, nobody else has c yet.
func (c *Chat) projectBack(d *deletion) error {
	was, called := c.wasIn(d), c.meta.Project
	words := []string{isBack}
	name, trash := "", d.folder(was)
	switch {
	case called == "": // the one over all the projects
	case d.Place != nil:
		for n, p := range allPlaces() {
			if p.Path == was {
				name = n // connected again
			}
		}
		if name == "" {
			name = freeName(called)
			if err := changePlaces(func(m map[string]place) { m[name] = *d.Place }); err != nil {
				return err
			}
		}
	case trash.inTrash():
		name = freeName(called)
		if err := trash.back(filepath.Join(conf().ProjectsDir, name)); err != nil {
			return errors.New(inTrashStill + err.Error())
		}
	default:
		if name = folderNow(was, d); name != "" {
			break
		}
		name = freeName(called)
		dir := filepath.Join(conf().ProjectsDir, name)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		beginGit(dir)
		words = append(words, "Its folder is no longer in the Trash: it has a new, empty one")
	}

	if name != "" {
		c.foldersBack(name, was, d)
	}
	if d.Tasks != "" { // what was due meanwhile isn't made up for
		for _, s := range schedulesOf(d.Tasks) {
			if !s.Paused {
				editSchedule(s.ID, func(s *Schedule) { s.Next = s.after(time.Now().In(here())) })
			}
		}
	}
	if other := chatOf(name); other != nil {
		return c.besideNew(other, d)
	}
	if d.Tasks != "" {
		moveTasks(d.Tasks, name)
	}
	if name != "" {
		setFolder(name, func(s *folderState) { s.Pinned = c.meta.Pinned })
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	if c.meta.Idea { // a project now, as all of them (sketches.go)
		c.meta.PromptRev, c.meta.ThreadRev = min(c.meta.PromptRev, sketchRev), min(c.meta.ThreadRev, sketchRev)
	}
	c.meta.Project, c.meta.Idea, c.meta.Archived = name, false, false
	c.todos, c.doneTodos = projectTasks(name)
	if now := c.projectDir(); name != called || now != was {
		moveSession(c.session(), was, now) // the others there may be a new project's
		for _, t := range append(slices.Clone(c.todos), c.doneTodos...) {
			if r := getChat(t.Room); r != nil && r.meta.Copy == 0 {
				moveSession(r.session(), was, now)
			}
		}
		c.movedFrom(was)
		c.moveRoomsFrom(was)
	}
	if name != called {
		words = append(words, "There's another project "+called+" by now: this one is called "+name)
	}
	// Nobody wants old work to begin by itself because a chat was restored. Nor what a task did to go: they can ask for that again.
	for i := range c.doneTodos {
		c.doneTodos[i].Undoing = nil
	}
	hold := slices.ContainsFunc(c.todos, func(t Todo) bool { return t.Auto })
	c.setAuto(func(a *Auto) {
		a.Jobs, a.Until, a.Behind = nil, 0, ""
		if hold && !a.Paused {
			a.Paused, a.Why = true, ""
		}
	})
	if hold {
		words = append(words, "Its tasks are paused: they go on when you let them")
	}
	c.meta.Unsorted = slices.Clone(c.meta.Unsorted)
	for i := range c.meta.Unsorted { // old reports don't wake it by themselves, they go along with others (ledger.go)
		c.meta.Unsorted[i].Asked = max(c.meta.Unsorted[i].Asked, 1)
	}
	return c.comesBack(words...)
}

// foldersBack: the project's folder is there again; its copies fit only the one they were of, and one that doesn't come is made anew.
func (c *Chat) foldersBack(name, was string, d *deletion) {
	dir, err := projectDir(name)
	if err != nil {
		log.Printf("project %s: %v", name, err)
		return
	}
	if dir != was {
		for _, repo := range append([]string{dir}, innerRepos(dir)...) {
			if repo != dir {
				repo = repoAt(dir, repo)
			}
			dropLostCopies(repo)
		}
		return
	}
	for _, m := range d.Moved {
		if m.From != was && m.inTrash() && !there(m.From) {
			if err := m.back(m.From); err != nil {
				log.Printf("project %s: its copy %s stays in the Trash: %v", name, m.From, err)
			}
		}
	}
}

// dropLostCopies: the repository, under another name than before, still counts as its own the copies it had, by their paths. Another
// project's may be there now, and git would take them for its own: hold its branches back, or turn them over to it (worktree repair).
// What was in them is on the tasks' branches (park).
func dropLostCopies(repo string) {
	all := filepath.Join(repo, ".git", "worktrees")
	in, _ := os.ReadDir(all)
	for _, e := range in {
		own := filepath.Join(all, e.Name())
		b, err := os.ReadFile(filepath.Join(own, "gitdir"))
		at := strings.TrimSpace(string(b)) // the copy's .git
		if err != nil || !within(at, copiesRoot()) && !within(at, realPath(copiesRoot())) {
			continue
		}
		b, err = os.ReadFile(at)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			continue
		}
		to, _ := strings.CutPrefix(strings.TrimSpace(string(b)), "gitdir: ")
		if err == nil && realPath(to) == realPath(own) {
			continue
		}
		log.Printf("%s: its copy %s isn't there any more", repo, filepath.Dir(at))
		if err := os.RemoveAll(own); err != nil {
			log.Printf("project %s: %v", repo, err)
		}
	}
}

// besideNew: the folder is there with a chat of its own, begun since. That one stays the project's and gets the old tasks, the open ones for
// the user to start; this one can be read and gone on with as a topic.
func (c *Chat) besideNew(other *Chat, d *deletion) error {
	folder := newUUID()[:8]
	if err := os.MkdirAll(filepath.Join(topicsRoot(), folder), 0o700); err != nil {
		return err
	}
	name := other.name()
	c.mu.Lock()
	c.meta.Project, c.meta.Idea, c.meta.TopicOf = topicMark+folder, false, name
	c.meta.Pinned, c.meta.Archived, c.meta.Left, c.meta.Handoff = false, false, nil, ""
	if c.meta.Title != name {
		c.meta.Title = strings.TrimSuffix(name+": "+c.meta.Title, ": ")
	}
	c.heardOf(slices.DeleteFunc(append(slices.Clone(c.meta.Telling), c.meta.News...), func(n TaskNews) bool { return !n.ends() })) // reports nobody has read
	c.meta.Titled, c.meta.TaskRules, c.meta.News, c.meta.Telling, c.meta.TellingID = true, "", nil, nil, ""
	c.setAuto(func(a *Auto) { *a = Auto{} })
	unsorted, later := c.meta.Unsorted, c.meta.Later // go with the tasks
	c.meta.Unsorted, c.meta.Later = nil, nil
	c.startOver() // its session took itself for the project's
	err := c.comesBack(isBack, "The project "+name+" has a new chat, so this one is a topic; its tasks are in the project's chat")
	c.mu.Unlock()
	if err != nil {
		os.Remove(filepath.Join(topicsRoot(), folder))
		return err
	}
	if d.Tasks == "" {
		return nil
	}
	open, done := projectTasks(d.Tasks)
	other.mu.Lock()
	defer other.mu.Unlock()
	dropProjectID(d.Tasks) // that one has its own
	moveTasks(d.Tasks, other.folderKey())
	for i := range open {
		open[i].Auto, open[i].Go = false, false
	}
	other.todos = append(slices.Clone(other.todos), open...)
	other.doneTodos = append(slices.Clone(other.doneTodos), done...)
	slices.SortStableFunc(other.doneTodos, func(a, b Todo) int { return cmp.Compare(b.Done, a.Done) })
	for _, t := range append(open, done...) {
		if r := getChat(t.Room); r != nil {
			r.mu.Lock()
			r.meta.Of, r.meta.Project, r.meta.Idea = other.meta.ID, other.meta.Project, other.meta.Idea
			r.scheduleSave()
			r.mu.Unlock()
		}
	}
	for _, u := range unsorted {
		u.Asked = max(u.Asked, 1) // it isn't woken for them, as in projectBack
		other.meta.Unsorted = append(slices.Clone(other.meta.Unsorted), u)
	}
	for _, l := range later {
		if l.Told == 0 {
			l.Due = 0 // it had come due, and the news of it is gone: due again
		}
		other.meta.LaterN++
		l.N = other.meta.LaterN
		other.meta.Later = append(slices.Clone(other.meta.Later), l)
	}
	other.todosChanged()
	return nil
}

// comesBack saves the chat where it belongs, takes it out of the deleted ones and puts it on the list. Caller holds c.mu.
func (c *Chat) comesBack(words ...string) error {
	c.meta.Updated = time.Now()
	c.put(&Item{ID: c.newID("n"), Kind: "notice", Text: words[0]})
	for _, w := range words[1:] {
		c.put(&Item{ID: c.newID("n"), Kind: "notice", Text: w})
	}
	if err := c.changeHome(deletedDir()); err != nil {
		return errors.New("The chat can't be moved out of the deleted ones: " + diskTrouble(err))
	}
	chatsMu.Lock()
	defer chatsMu.Unlock()
	c.countOn()
	if c.isTopic() {
		topics[c.meta.ID] = c
	} else {
		chats[c.meta.ID] = c
	}
	return nil
}

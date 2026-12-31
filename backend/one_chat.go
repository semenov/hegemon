package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
)

// A project has one chat, and that's its manager: two would keep two lists of the same tasks, save them over each other, and give
// one copy of the project to two agents (hgm-sw8kut). So whoever needs a project's chat gets it from oneChat, which finds or makes it;
// nothing else makes one. docs/projects-list.md, One chat.

// oneChatMu is held while a project's chat is looked for and made, and while a project gets another name, goes away or comes to be out of
// a topic: a chat isn't made for a folder that's just leaving. Taken before any chat's lock, never with one held; not kept while an agent
// starts or a model is asked.
var oneChatMu sync.Mutex

// oneChat is the project's chat ("": the one over all the projects), made as meta and model say if there's none; those are nothing to one that's
// there. Without a model it's the settings', or what can be had (start_model.go); "default" is Claude Code's own. With no lock held.
func oneChat(meta ChatMeta, model string) (c *Chat, status int, err error) {
	meta.Project = nameOnDisk(meta.Project)
	if c := chatOf(meta.Project); c != nil {
		return c, 200, nil
	}
	word := ""
	if model, meta.Effort, word, err = modelToStart(model, meta.Effort); err != nil { // may take seconds
		return nil, 409, err
	}
	oneChatMu.Lock()
	defer oneChatMu.Unlock()
	if c := chatOf(meta.Project); c != nil {
		return c, 200, nil
	}
	if meta.Project != "" {
		if _, err := projectDir(meta.Project); err != nil { // renamed or deleted meanwhile
			return nil, 404, err
		}
	}
	c = makeChat(meta, model)
	c.mu.Lock()
	defer c.mu.Unlock()
	if word != "" {
		c.put(&Item{ID: c.newID("n"), Kind: "notice", Text: word})
	}
	c.emitMeta()
	c.scheduleSave()
	return c, 200, nil
}

// modelToStart is what a new chat starts on, and what's said there of it.
func modelToStart(model, effort string) (string, string, string, error) {
	word := ""
	switch model {
	case "":
		s, err := startingModel()
		if err != nil {
			return "", "", "", err
		}
		model, effort, word = s.Model, s.Effort, s.word()
	case "default":
		model = ""
	}
	model, effort = leveled(model, effort)
	return model, effort, word, nil
}

// nameOnDisk is the project's name as its folder has it: the Mac's disk opens "Shop" as "shop" too, and that's no second project.
func nameOnDisk(name string) string {
	if name == "" || !goodName(name) {
		return name
	}
	if _, placed := placeOf(name); placed {
		return name
	}
	dir := conf().ProjectsDir
	asked, err := os.Stat(filepath.Join(dir, name))
	if err != nil {
		return name
	}
	entries, _ := os.ReadDir(dir)
	if slices.ContainsFunc(entries, func(e os.DirEntry) bool { return e.Name() == name }) {
		return name
	}
	for _, e := range entries {
		if strings.EqualFold(e.Name(), name) {
			if fi, err := os.Stat(filepath.Join(dir, e.Name())); err == nil && os.SameFile(asked, fi) {
				return e.Name()
			}
		}
	}
	return name
}

// ---- two of them on the disk ----

// oneChatEach: servers before Dec 31 could make a project two chats. At the start the one used last stays its chat and has all the tasks; the
// others become topics, where all that was said can be read. Nothing runs yet.
func oneChatEach() {
	of := map[string][]*Chat{}
	for _, c := range allChats() {
		of[c.folderKey()] = append(of[c.folderKey()], c)
	}
	for _, list := range of {
		latest := slices.MaxFunc(list, func(a, b *Chat) int {
			if d := a.meta.Updated.Compare(b.meta.Updated); d != 0 {
				return d
			}
			return strings.Compare(a.meta.ID, b.meta.ID)
		})
		for _, x := range list {
			if x == latest {
				continue
			}
			latest.takeOver(x)
			if err := latest.setApart(x); err != nil { // it stays as it is, without the tasks; the next start tries again
				log.Printf("chat %s: %s has another chat, %s, and it can't become a topic: %v", x.meta.ID, latest.name(), latest.meta.ID, err)
			}
		}
	}
}

// takeOver: both had read the project's tasks from the store. What only x knew of them goes to c: which were being done (they go on in their
// conversations, begun again by c's queue, each in its copy, unless c has given that one to another), the news, what other projects wait for.
func (c *Chat) takeOver(x *Chat) {
	c.mu.Lock()
	defer c.mu.Unlock()
	from, to := x.meta.ID, c.meta.ID
	for _, j := range x.auto().Jobs {
		i := c.todoAt(j.Task)
		if _, on := c.auto().job(j.Task); i >= 0 && !on && j.Copy > 0 && !slices.Contains(c.usedCopies(j.Task), j.Copy) {
			c.todos[i].Holds = j.Copy
		}
	}
	for _, t := range append(slices.Clone(c.todos), c.doneTodos...) {
		if r := getChat(t.Room); r != nil && r.meta.Of == from {
			r.mu.Lock()
			r.meta.Of = to
			r.writeLocked()
			r.mu.Unlock()
		}
	}
	for _, l := range linksWhere(func(l *Link) bool { return l.From.Chat == from || l.To.Chat == from }) {
		editLink(l.ID, func(l *Link) {
			if l.From.Chat == from {
				l.From.Chat = to
			}
			if l.To.Chat != from {
				return
			}
			l.To.Chat = to
			switch {
			case l.Closed != 0:
			case l.Kind == linkAsk:
				l.Sent = false // asked again, there
			case l.Kind == linkHandoff:
				l.Settled = true // the turn it began is over
			}
		})
	}
	c.meta.News = append(append(slices.Clone(c.meta.News), x.meta.Telling...), x.meta.News...)
	c.meta.Unsorted = append(slices.Clone(c.meta.Unsorted), x.meta.Unsorted...)
	for _, l := range x.meta.Later {
		c.meta.LaterN++
		l.N = c.meta.LaterN
		c.meta.Later = append(slices.Clone(c.meta.Later), l)
	}
	if c.meta.TaskRules == "" {
		c.meta.TaskRules = x.meta.TaskRules
	}
	c.saveTasks()
	c.writeLocked()

	x.mu.Lock()
	defer x.mu.Unlock()
	x.todos, x.doneTodos = nil, nil
	x.setAuto(func(a *Auto) { *a = Auto{} })
	x.meta.TaskRules, x.meta.TasksTold, x.meta.News, x.meta.Telling, x.meta.TellingID, x.meta.Cut = "", "", nil, nil, "", nil
	x.meta.Unsorted, x.meta.Later = nil, nil
	x.writeLocked()
}

// setApart makes a topic of x, a second chat of c's project. Its agent begins a new conversation there: the old one took itself for the project's.
func (c *Chat) setApart(x *Chat) error {
	name, folder := c.name(), newUUID()[:8]
	if err := os.MkdirAll(filepath.Join(topicsRoot(), folder), 0o700); err != nil {
		return err
	}
	x.mu.Lock()
	was := x.meta
	x.meta.Project, x.meta.Idea, x.meta.TopicOf, x.meta.Twin = topicMark+folder, false, name, true
	x.meta.Pinned, x.meta.Archived, x.meta.Left, x.meta.Handoff = false, false, nil, ""
	if x.meta.Title != name {
		x.meta.Title = name + ": " + x.meta.Title
	}
	x.meta.Titled = true
	x.startOver()
	if err := x.changeHome(chatsDir()); err != nil {
		x.meta = was
		x.mu.Unlock()
		os.Remove(filepath.Join(topicsRoot(), folder))
		return err
	}
	id := x.meta.ID
	chatsMu.Lock()
	delete(chats, id)
	topics[id] = x
	chatsMu.Unlock()
	x.put(&Item{ID: x.newID("n"), Kind: "notice", Text: "This was a second chat of the project " + name + ", made by mistake. It's a topic now, and the tasks are in the project's chat", Chat: c.meta.ID})
	x.writeLocked()
	x.mu.Unlock()
	c.mu.Lock()
	c.put(&Item{ID: c.newID("n"), Kind: "notice", Text: "This project had a second chat, made by mistake. What was said there is in the topics now; its tasks are here", Chat: id})
	c.writeLocked()
	c.mu.Unlock()
	log.Printf("chat %s: a second one of %s, whose chat is %s: a topic now", id, name, c.meta.ID)
	return nil
}

// twinFirst: c, read from the topics, is there as a project's chat too. Which of the two is it, when the server ended in between? setApart's topic,
// unless that has since become a project itself. Caller holds chatsMu.
func (c *Chat) twinFirst() bool { return c.meta.Twin && !chats[c.meta.ID].meta.Twin }

// linkPages gives the chat's pages a second name in the folder `to`: the old one stays until the chat is saved there. Caller holds c.mu.
func (c *Chat) linkPages(from, to string) error {
	id := c.meta.ID
	if len(c.pages) == 0 {
		return nil
	}
	if err := errors.Join(os.RemoveAll(filepath.Join(to, id)), os.MkdirAll(filepath.Join(to, id), 0o700)); err != nil { // of a try that was cut off
		return err
	}
	for _, p := range c.pages {
		if err := os.Link(pagePath(from, id, p.Page), pagePath(to, id, p.Page)); err != nil {
			os.RemoveAll(filepath.Join(to, id))
			return fmt.Errorf("its old part stays: %w", err)
		}
	}
	return nil
}


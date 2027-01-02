package main

import "strings"

// In what a person reads a task's title stands where its key is written, after a diamond: "◆ The camera for the code" (hgm-nxkxb5; the
// user, Jan 2, 2027). The apps put it there themselves, by the names from here; the text keeps the key, and so does what's copied. A
// notification gets it from the server: the phone shows that with the app closed.

const keyMark = "◆"

// nameRoom: a task without a title is called by its text; a title is 2 to 6 words, whatever somebody has written there.
const nameRoom = 80

// taskNames: GET /api/tasks/names?since=: what the tasks are called, by key. All of them, finished ones too; since: only those changed
// from then on (unix ms), as `at` of the answer before had it, so an app asks for all but once. 1000 of them are some 30 KB packed.
func taskNames(since int64) (int, any) {
	taskStore.Lock()
	defer taskStore.Unlock()
	loadTasks()
	names, at := map[string]string{}, since
	for _, t := range taskStore.byID {
		if t.Updated < since || t.Key == "" {
			continue
		}
		names[t.Key], at = clip(oneLine(t.name()), nameRoom), max(at, t.Updated)
	}
	return 200, map[string]any{"names": names, "at": at}
}

// keysNamed is a text with the title of each task for its key; one nobody knows stays. Caller doesn't hold taskStore.
func keysNamed(s string) string {
	if !strings.Contains(s, "-") {
		return s
	}
	at := keyRe.FindAllStringSubmatchIndex(s, -1)
	if at == nil {
		return s
	}
	names := map[string]string{}
	taskStore.Lock()
	loadTasks()
	for _, t := range taskStore.byID {
		names[t.Key] = clip(oneLine(t.name()), nameRoom)
	}
	taskStore.Unlock()
	var b strings.Builder
	from := 0
	for _, m := range at {
		if name := names[strings.ToLower(s[m[2]:m[3]])]; name != "" {
			b.WriteString(s[from:m[2]] + keyMark + " " + name)
			from = m[3]
		}
	}
	return b.String() + s[from:]
}

// keysOnce: the history has a task as "t-k7f3xq Dark icon"; where the title is shown for the key it would stand there twice. Caller doesn't
// hold taskStore.
func keysOnce(s string) string {
	at := keyRe.FindAllStringSubmatchIndex(s, -1)
	if at == nil {
		return s
	}
	taskStore.Lock()
	defer taskStore.Unlock()
	loadTasks()
	var b strings.Builder
	from := 0
	for _, m := range at {
		if m[3] < from {
			continue // within a title
		}
		b.WriteString(s[from:m[3]])
		from = m[3]
		for _, t := range taskStore.byID {
			if t.Key == strings.ToLower(s[m[2]:m[3]]) {
				if rest, ok := strings.CutPrefix(s[from:], " "+t.name()); ok && t.name() != "" && (rest == "" || strings.HasPrefix(rest, ";")) {
					from = len(s) - len(rest)
				}
				break
			}
		}
	}
	return b.String() + s[from:]
}

// keyNamed: the title already stands where the ID is written, so an agent that writes both says it twice.
const keyNamed = `In what you write to the user, name a task by its ID alone, in the sentence, without its title beside it and without backticks: in its place they see the task's title, and a tap on it opens the task. So not "The gallery (t-k7f3xq) is done", which they'd read as "The gallery (◆ The gallery) is done", but "t-k7f3xq is done". In commits, files and commands it stays an ID.`

const keyNews = "New tasks have IDs like t-k7f3xq now; the older ones, hgm-k7f3xq, stay as they are and work everywhere. "

// keyRev brought it to the chats that go on.
const keyRev = commandRev + 1

func (c *Chat) tellKeys() bool {
	from := c.ownRev() // an older one gets tasksPart, or planningPrompt, which have it
	if c.isPlanning() {
		from = planningRev
	} else if c.meta.Engine == engineCodex {
		from = cxTasksRev
	}
	return c.ofProject() && c.meta.PromptRev >= from && c.meta.PromptRev < keyRev
}

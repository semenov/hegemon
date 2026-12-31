package main

import "strings"

// A new task from the screen of all tasks (hgm-yuhhgv): the user picks a project there and writes or dictates, without opening its chat. It's a
// message to that chat like any other, and its agent makes the task of it. Only two things are different: the agent is told that a task is meant,
// since it can't see where that was written, and the words answer none of its questions, which weren't before the user (answersQuestion).

const newTaskNote = `<hegemon-note>
This is from the app. The user wrote this as a new task for this project, on the screen with the tasks of all projects: this chat isn't open before them, so it's no answer to anything you said here. Add it as a task, as you do with work they ask for here, also if it's small, then say so in a sentence. Only if it plainly isn't one (a question, or a word about a task that's there already) do what it asks instead.
</hegemon-note>`

// asksForTask: a command goes as it is, no note may go with it.
func (in *messageIn) asksForTask() {
	if in.Task && !strings.HasPrefix(strings.TrimSpace(in.Text), "/") {
		in.note = strings.TrimSpace(in.note + "\n\n" + newTaskNote)
	}
}

package main

import "fmt"

// A chat's folder moves when a sketch becomes a project or a chat is renamed (ideas.go). Claude
// Code itself tells the resumed session of its new working directory ("Primary working directory: X
// (was Y)", seen in transcripts, Dec 24), but not that the old folder is gone and that files may
// still have its path in them (a script in mac-mini-nsk did; the user had to say that the project
// had moved). So Claude is told once, with the next message (the user asked, Dec 23).

// movedFrom notes that the folder was at from until now. Several moves in a row are one, from where
// Claude last knew it. A session not started yet has nothing to unlearn. Caller holds c.mu.
func (c *Chat) movedFrom(from string) {
	if !c.meta.Started && c.meta.Handoff == "" {
		return
	}
	if c.meta.MovedFrom == "" {
		c.meta.MovedFrom = from
	}
	if c.meta.MovedFrom == c.projectDir() {
		c.meta.MovedFrom = "" // back where it was
	}
}

func folderMovedNote(from, to string) string {
	return fmt.Sprintf(`<hegemon-note>
The user moved this chat's folder in the app: it was %s, now it's %s, with everything in it. The old path is gone: paths from earlier in this conversation now start with the new one. Files may still have the old path in them (scripts, configs, notes, virtual environments), and so may things set up outside the folder (launchd jobs, symlinks). Keep that in mind: before you run or rely on something that could have it, search for the old path and correct it. Don't bring up this note unless something is broken by the move.
</hegemon-note>`, from, to)
}

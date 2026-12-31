package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A project is deleted while a task's agent, and a long command of it, write in the task's copy: they end first. Else they make the copy's
// folder anew behind it, and what's in the Trash finds its place taken when the project is restored.
func TestSeam2DeleteAtWork(t *testing.T) {
	r := newAutoRig(t)
	main := r.c.projectDir()
	makeRepo(t, main)
	bin, _ := os.ReadFile(claudeBin())
	writes := "d=$PWD; while :; do mkdir -p \"$d/made\"; date > \"$d/made/out\"; sleep 0.05; done"
	os.WriteFile(claudeBin(), []byte(strings.Replace(string(bin), "exec cat", "("+writes+") &\nexec cat", 1)), 0o755)
	r.add("A")
	r.doing("A")
	dir := r.room("A").projectDir()
	if dir == main {
		t.Fatal("not in a copy")
	}
	waitFor(t, "it writes", func() bool { return isFile(filepath.Join(dir, "made", "out")) })
	l := r.run("A", "cd '"+dir+"'; "+strings.Replace(writes, "made", "long", 2), false)
	waitFor(t, "the long one writes", func() bool { return isFile(filepath.Join(dir, "long", "out")) })
	write(t, filepath.Join(dir, "half.txt"), "half\n")

	id := r.c.meta.ID
	if status, resp := deleteChat(id, true); status != 200 {
		t.Fatal(resp)
	}
	time.Sleep(time.Second)
	if there(dir) || there(main) {
		left, _ := filepath.Glob(filepath.Join(dir, "*", "*"))
		t.Log(left)
		t.Errorf("made anew behind the deletion: copy %v, project %v", there(dir), there(main))
	}
	if longAlive(l.Run.Folder) {
		t.Error("its long command still runs")
	}
	restored(t, id)
	if read(filepath.Join(dir, "half.txt")) != "half\n" {
		t.Error("the copy with what's unfinished didn't come back")
	}
}

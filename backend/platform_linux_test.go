package main

import (
	"os"
	"path/filepath"
	"testing"
)

// What isn't there on Linux yet says so, in both languages.
func TestNotYet(t *testing.T) {
	emptyState(t)
	dir := filepath.Join(conf().ProjectsDir, "one")
	os.MkdirAll(dir, 0o755)
	err := trashFolder(dir)
	if err == nil || !isDir(dir) {
		t.Fatal("deleted:", err)
	}
	if want := "не удалось убрать " + tildePath(dir) + " в Корзину: на Linux Hegemon этого пока не умеет"; russian(err.Error()) != want {
		t.Errorf("%q", russian(err.Error()))
	}
	pic := filepath.Join(dir, "a.heic")
	os.WriteFile(pic, []byte("....ftypheic"), 0o644)
	if _, err = preparePicture(pic); err == nil || russian(err.Error()) != "a.heic не показать без преобразования: на Linux Hegemon этого пока не умеет" {
		t.Error(err)
	}
}

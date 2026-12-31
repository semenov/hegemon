package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMemoryAt(t *testing.T) {
	root := t.TempDir()
	put := func(path, text string) {
		os.MkdirAll(filepath.Dir(filepath.Join(root, path)), 0o700)
		os.WriteFile(filepath.Join(root, path), []byte(text), 0o600)
	}
	check := func(what string, total, free int64, pressed bool) {
		t.Helper()
		a, b, p, err := memoryAt(root)
		if err != nil || a != total || b != free || p != pressed {
			t.Errorf("%s: %d %d %v %v", what, a, b, p, err)
		}
	}
	if _, _, _, err := memoryAt(root); err == nil {
		t.Error("read from nothing")
	}
	put("proc/meminfo", "MemTotal: 16777216 kB\nMemFree: 1 kB\nMemAvailable: 8388608 kB\n")
	check("the whole computer", 16*gb, 8*gb, false)
	put("proc/self/cgroup", "0::/a/b\n")
	put("sys/fs/cgroup/a/b/memory.max", "max\n")
	check("no limit", 16*gb, 8*gb, false)
	put("sys/fs/cgroup/a/memory.max", "4294967296\n")
	put("sys/fs/cgroup/a/memory.current", "3221225472\n")
	put("sys/fs/cgroup/a/memory.stat", "anon 1\ninactive_file 1073741824\n")
	check("a limit above", 4*gb, 2*gb, false)
	put("proc/self/cgroup", "5:cpu,cpuacct:/\n4:memory:/not/seen/from/here\n")
	put("sys/fs/cgroup/memory/memory.limit_in_bytes", "2147483648\n")
	put("sys/fs/cgroup/memory/memory.usage_in_bytes", "1073741824\n")
	check("the old kind", 2*gb, gb, false)
	put("proc/pressure/memory", "some avg10=90.00 avg60=1\nfull avg10=25.10 avg60=1 avg300=0 total=1\n")
	check("pressed", 2*gb, gb, true)
	if total, free, _, _, err := memoryNow(); err != nil || total <= 0 || free < 0 || free > total {
		t.Error("this one:", total, free, err)
	}
	if l, err := loadNow(); err != nil || l < 0 {
		t.Error(l, err)
	}
}

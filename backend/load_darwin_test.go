package main

import "testing"

func TestReadMemory(t *testing.T) {
	pages := "Mach Virtual Memory Statistics: (page size of 16384 bytes)\nPages free:   4000.\nPages wired down:   400000.\nPages purgeable:   10000.\nAnonymous pages:   660000.\nPages occupied by compressor:   680000.\n"
	total, free, pressed, err := readMemory("38654705664\n1\n", pages)
	if err != nil || total != 36*gb || free != 36*gb-1730000*16384 || pressed {
		t.Error(total, free, pressed, err)
	}
	if _, _, pressed, _ = readMemory("38654705664\n2\n", pages); !pressed {
		t.Error("not pressed")
	}
	if _, _, _, err = readMemory("", ""); err == nil {
		t.Error("read from nothing")
	}
	if total, free, _, err := memoryNow(); err != nil || total < gb || free < 0 || free >= total {
		t.Error("this one:", total, free, err)
	}
	if l, err := loadNow(); err != nil || l < 0 {
		t.Error(l, err)
	}
}

func TestTrueLoad(t *testing.T) {
	head := "      cpu    load average\n us sy id   1m   5m   15m\n 50 45  5  137.66 105.10 73.05\n"
	for said, want := range map[string]float64{
		head + " 23 14 60  137.66 105.10 73.05\n 20 10 70  137.66 105.10 73.05\n": 3.5, // much waits, little works
		head + " 80 14  6  137.66 105.10 73.05\n 90 10  0  137.66 105.10 73.05\n": 137,
		head: 137, "": 137, "nonsense": 137,
	} {
		if got := trueLoad(137, 10, said); got < want-0.01 || got > want+0.01 {
			t.Errorf("%q: %v, not %v", said, got, want)
		}
	}
}

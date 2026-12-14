package study

import (
	"path/filepath"
	"testing"
)

func TestReading(t *testing.T) {
	p, err := Open(tempCourse(t), filepath.Join(t.TempDir(), "p.db"), func(string) (Deck, error) { return Deck{}, nil })
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()

	if r, err := p.Reading("a"); err != nil || r.Percent() != 0 || r.Done() {
		t.Fatalf("a sheet never opened: %+v %v", r, err)
	}
	mark := func(part, total int) {
		t.Helper()
		if err := p.MarkRead("a", part, total); err != nil {
			t.Fatal(err)
		}
	}
	mark(1, 4)
	mark(1, 4) // seeing a part again changes nothing
	if r, _ := p.Reading("a"); r.Percent() != 25 || r.Count() != 1 {
		t.Errorf("one part of four: %+v", r)
	}
	mark(3, 4) // jumping ahead: the part skipped is not read
	if r, _ := p.Reading("a"); r.Percent() != 50 || r.Read[2] {
		t.Errorf("two parts of four, not the one skipped: %+v", r)
	}
	mark(2, 4)
	mark(4, 4)
	if r, _ := p.Reading("a"); r.Percent() != 100 || !r.Done() {
		t.Errorf("all four: %+v", r)
	}
	// The sheet gets a part: the percentage follows it, and what was read stays read.
	mark(1, 5)
	if r, _ := p.Reading("a"); r.Total != 5 || r.Percent() != 80 || r.Done() {
		t.Errorf("five parts now, four read: %+v", r)
	}
	// The sheet gets shorter: the parts that are gone do not count.
	mark(1, 3)
	if r, _ := p.Reading("a"); r.Total != 3 || r.Count() != 3 || r.Percent() != 100 {
		t.Errorf("three parts now: %+v", r)
	}
	// Rounded to the nearest, and never 100 before the end.
	if got := (Reading{Read: map[int]bool{1: true, 2: true}, Total: 3}).Percent(); got != 67 {
		t.Errorf("two of three: %d", got)
	}
	big := Reading{Read: map[int]bool{}, Total: 300}
	for i := 1; i < 300; i++ {
		big.Read[i] = true
	}
	if big.Percent() != 99 || big.Done() {
		t.Errorf("299 of 300 is not done: %d", big.Percent())
	}
	// Each node has its own.
	if r, _ := p.Reading("b"); r.Percent() != 0 {
		t.Errorf("another node: %+v", r)
	}
	all, err := p.Readings()
	if err != nil || len(all) != 1 || all["a"].Percent() != 100 {
		t.Errorf("readings: %v %v", all, err)
	}
}

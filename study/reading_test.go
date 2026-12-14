package study

import (
	"database/sql"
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

func TestReadingNews(t *testing.T) {
	p, err := Open(tempCourse(t), filepath.Join(t.TempDir(), "p.db"), func(string) (Deck, error) { return Deck{}, nil })
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	if parts, r, err := p.ReadingNews("a"); err != nil || len(parts) != 0 || r.Total != 0 {
		t.Fatalf("nothing opened: %v %+v %v", parts, r, err)
	}
	for _, part := range []int{2, 1, 2} {
		if err := p.MarkRead("a", part, 4); err != nil {
			t.Fatal(err)
		}
	}
	parts, r, err := p.ReadingNews("a")
	if err != nil || len(parts) != 2 || parts[0] != 1 || parts[1] != 2 || r.Percent() != 50 {
		t.Fatalf("what was opened, in order, once: %v %+v %v", parts, r, err)
	}
	// Told once: the tutor does not hear it again, nor the same part opened again.
	_ = p.MarkRead("a", 2, 4)
	if parts, _, _ := p.ReadingNews("a"); len(parts) != 0 {
		t.Errorf("already told: %v", parts)
	}
	_ = p.MarkRead("a", 3, 4)
	if parts, _, _ := p.ReadingNews("a"); len(parts) != 1 || parts[0] != 3 {
		t.Errorf("a new part: %v", parts)
	}
	// Another node has its own.
	_ = p.MarkRead("b", 1, 1)
	if parts, _, _ := p.ReadingNews("a"); len(parts) != 0 {
		t.Errorf("not the other node: %v", parts)
	}
}

// A database made before the tutor was told of the reading has the table without its column.
func TestReadingMigration(t *testing.T) {
	file := filepath.Join(t.TempDir(), "p.db")
	old, err := sql.Open("sqlite", "file:"+file)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := old.Exec(`CREATE TABLE reading (node TEXT NOT NULL, part INTEGER NOT NULL, total INTEGER NOT NULL, at TEXT NOT NULL, PRIMARY KEY (node, part));
		INSERT INTO reading VALUES ('a', 1, 3, '2026-12-14T10:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	old.Close()
	for range 2 { // and opening it twice is fine
		p, err := Open(tempCourse(t), file, func(string) (Deck, error) { return Deck{}, nil })
		if err != nil {
			t.Fatal(err)
		}
		if r, err := p.Reading("a"); err != nil || r.Count() != 1 {
			t.Errorf("what was read stays read: %+v %v", r, err)
		}
		p.Close()
	}
}

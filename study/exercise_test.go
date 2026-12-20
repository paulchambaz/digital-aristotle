package study

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBankOfTestCourse(t *testing.T) {
	g, err := LoadGraph("../testdata/complexes")
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range g.Nodes {
		bank, err := Bank("../testdata/complexes", n.ID)
		if err != nil || len(bank) == 0 {
			t.Fatalf("%s: %v %d", n.ID, err, len(bank))
		}
	}
	if bank, err := Bank("../testdata/complexes", "absent"); err != nil || bank != nil {
		t.Fatalf("no bank: %v %v", bank, err)
	}
}

// TestVerifiedLevel: on a node with a bank, no level of 4 or more before a verified exercise is
// answered right, in the form asked.
func TestVerifiedLevel(t *testing.T) {
	dir := tempCourse(t)
	if err := os.MkdirAll(filepath.Join(dir, "exercices"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "exercices", "a.json"), []byte(`{"exercices":[{"kind":"value","data":{"expr":"1+1"},"answer":"2"}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	p, err := Open(dir, filepath.Join(t.TempDir(), "p.db"), func(string) (Deck, error) { return Deck{}, nil })
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()

	if _, err := p.Save("a", Update{Skills: skills(3)}); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Save("a", Update{Skills: skills(4)}); !errors.Is(err, ErrRefused) || !strings.Contains(err.Error(), "verified") {
		t.Fatalf("level 4 without exercise: %v", err)
	}
	if _, err := p.AddExercise("b", json.RawMessage(`{}`), "x", "tuteur"); !errors.Is(err, ErrRefused) {
		t.Fatalf("exercise on a locked node: %v", err)
	}
	e, err := p.AddExercise("a", json.RawMessage(`{"kind":"value","data":{"expr":"1+1"},"answer":"2"}`), "Calculer $1 + 1$.", "banque:0")
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range []Attempt{
		{Exercise: e.ID, Answer: "3", Verdict: "faux"},
		{Exercise: e.ID, Answer: "4/2", Verdict: "juste", Counts: false, Reason: "forme"},
	} {
		if err := p.Record(a); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := p.Save("a", Update{Skills: skills(4)}); !errors.Is(err, ErrRefused) {
		t.Fatalf("right but not in the form asked should not count: %v", err)
	}
	if err := p.Record(Attempt{Exercise: e.ID, Answer: "2", Verdict: "juste", Counts: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Save("a", Update{Skills: skills(4)}); err != nil {
		t.Fatal(err)
	}
	got, err := p.Exercise(e.ID)
	if err != nil || got.Node != "a" || got.Statement != "Calculer $1 + 1$." || got.Source != "banque:0" {
		t.Fatalf("%+v %v", got, err)
	}
	attempts, err := p.Attempts("a")
	if err != nil || len(attempts) != 3 || attempts[2].Verdict != "juste" || !attempts[2].Counts {
		t.Fatalf("%+v %v", attempts, err)
	}
	if _, err := p.Exercise(999); !errors.Is(err, ErrRefused) {
		t.Fatal(err)
	}
}

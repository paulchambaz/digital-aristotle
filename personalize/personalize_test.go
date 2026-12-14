package personalize_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"digital-aristotle/builder"
	"digital-aristotle/claude"
	. "digital-aristotle/personalize"
)

// agent is Claude: it runs what the test gives it in the folder it is asked to work in.
type agent struct {
	mu    sync.Mutex
	work  func(dir string) error
	reqs  []claude.Request
	block chan struct{}
}

func (a *agent) Ask(_ context.Context, req claude.Request, _ func(string)) (claude.Reply, error) {
	a.mu.Lock()
	a.reqs = append(a.reqs, req)
	a.mu.Unlock()
	if a.block != nil {
		<-a.block
	}
	if err := a.work(req.Dir); err != nil {
		return claude.Reply{}, err
	}
	return claude.Reply{Text: "J'ai changé ton cours.", SessionID: "s"}, nil
}

// world is a small course that everybody reads, and a place for the students.
func world(t *testing.T, a *agent) (*Service, *[]string) {
	t.Helper()
	typst, err := exec.LookPath("typst")
	if err != nil {
		t.Skip("typst is not installed")
	}
	root := t.TempDir()
	shared := filepath.Join(root, "courses", "essai")
	for _, d := range []string{"cours", "typ", "decks"} {
		if err := os.MkdirAll(filepath.Join(shared, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for dst, src := range map[string]string{"cours/00-notions-preliminaires.typ": "../testdata/latin/cours/00-notions-preliminaires.typ", "typ/template.typ": "../testdata/latin/typ/template.typ", "goals.json": "../testdata/latin/goals.json"} {
		data, err := os.ReadFile(src)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(shared, dst), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	graph := `{"nodes":[{"id":"un","title":"Un","source":"00-notions-preliminaires:1-3","requires":[]},{"id":"deux","title":"Deux","source":"00-notions-preliminaires:1-21","requires":[]}]}`
	for name, body := range map[string]string{"course.json": `{"title":"Essai"}`, "graph.json": graph, "consignes.md": "Un cours."} {
		if err := os.WriteFile(filepath.Join(shared, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var applied []string
	s := New(Config{Claude: func(string) Asker { return a }, Check: func(dir string) []string { return builder.Check(dir, typst).Problems },
		Space:   func(user, course string) string { return filepath.Join(root, "users", user, course) },
		Shared:  func(course string) string { return filepath.Join(root, "courses", course) },
		Applied: func(user, course string) { applied = append(applied, user+"/"+course) },
		Catalog: []byte(`["Cartes","Examens","Tu as %d cartes"]`)})
	t.Cleanup(s.Close)
	if err := os.MkdirAll(s.Space("paul", "essai"), 0o700); err != nil {
		t.Fatal(err)
	}
	return s, &applied
}

func wait(t *testing.T, s *Service) State {
	t.Helper()
	for range 600 {
		if st := s.State("paul", "essai"); !st.Running {
			return st
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatal("never ends")
	return State{}
}

func TestCustomize(t *testing.T) {
	a := &agent{work: func(dir string) error {
		return os.WriteFile(filepath.Join(dir, "tuteur.md"), []byte("Sois très strict.\n"), 0o600)
	}}
	s, applied := world(t, a)
	shared := s.Shared("essai")
	if s.Customized("paul", "essai") || s.Dir("paul", "essai") != shared {
		t.Fatal("a copy before any request")
	}
	if err := s.Start("paul", "essai", "  sois plus strict  "); err != nil {
		t.Fatal(err)
	}
	if st := wait(t, s); st.Error != "" {
		t.Fatal(st)
	}
	if !s.Customized("paul", "essai") || s.Dir("paul", "essai") == shared {
		t.Fatal("no copy after the request")
	}
	data, err := os.ReadFile(filepath.Join(s.Dir("paul", "essai"), "tuteur.md"))
	if err != nil || !strings.Contains(string(data), "strict") {
		t.Fatal(string(data), err)
	}
	if _, err := os.Stat(filepath.Join(shared, "tuteur.md")); err == nil {
		t.Fatal("the course of everybody was changed")
	}
	h, err := s.History("paul", "essai")
	if err != nil || len(h) != 1 || h[0].Request != "sois plus strict" || !strings.Contains(strings.Join(h[0].Files, " "), "tuteur.md") || h[0].Before != "" {
		t.Fatal(h, err)
	}
	// What Claude is given: a confined request, in the folder of the copy, and the catalog.
	req := a.reqs[0]
	if !req.Confined || !strings.HasSuffix(req.Dir, "course.next") || !strings.Contains(req.System, "JAMAIS supprimer") {
		t.Fatal(req)
	}
	if _, err := os.Stat(filepath.Join(s.Dir("paul", "essai"), "ui-catalog.json")); err == nil {
		t.Error("the catalog stayed in the course")
	}
	// A second change, then undo twice: the original course is back.
	a.work = func(dir string) error {
		return os.WriteFile(filepath.Join(dir, "consignes.md"), []byte("Un cours en latin.\n"), 0o600)
	}
	if err := s.Start("paul", "essai", "plus de latin"); err != nil {
		t.Fatal(err)
	}
	if st := wait(t, s); st.Error != "" {
		t.Fatal(st)
	}
	if err := s.Undo("paul", "essai"); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(filepath.Join(s.Dir("paul", "essai"), "consignes.md")); !strings.Contains(string(data), "Un cours.") {
		t.Fatal("the second change is still there:", string(data))
	}
	if err := s.Undo("paul", "essai"); err != nil || s.Customized("paul", "essai") {
		t.Fatal("not back to the original course:", err)
	}
	if err := s.Undo("paul", "essai"); !errors.Is(err, Refused) {
		t.Fatal("nothing to undo:", err)
	}
	if len(*applied) < 4 {
		t.Fatal("the space was not told:", *applied)
	}
}

func TestBroken(t *testing.T) {
	// Claude drops a lesson: the progress of the student would be lost, so nothing is applied.
	a := &agent{work: func(dir string) error {
		return os.WriteFile(filepath.Join(dir, "graph.json"), []byte(`{"nodes":[{"id":"un","title":"Un","source":"00-notions-preliminaires:1-3","requires":[]}]}`), 0o600)
	}}
	s, applied := world(t, a)
	if err := s.Start("paul", "essai", "supprime la leçon deux"); err != nil {
		t.Fatal(err)
	}
	st := wait(t, s)
	if st.Error == "" || !strings.Contains(st.Error, "casserait") {
		t.Fatal(st)
	}
	if len(a.reqs) != 2 || !strings.Contains(a.reqs[1].Prompt, "deux") {
		t.Fatalf("the second attempt was not told what was wrong: %+v", a.reqs)
	}
	if s.Customized("paul", "essai") || len(*applied) != 0 {
		t.Fatal("a broken course was applied")
	}
	if _, err := os.Stat(filepath.Join(s.Space("paul", "essai"), "course.next")); err == nil {
		t.Fatal("working copy left behind")
	}
}

func TestNothingChanged(t *testing.T) {
	s, _ := world(t, &agent{work: func(string) error { return nil }})
	if err := s.Start("paul", "essai", "fais quelque chose"); err != nil {
		t.Fatal(err)
	}
	if st := wait(t, s); st.Error != "Claude n'a rien changé." || st.Note == "" {
		t.Fatal(st)
	}
	if s.Customized("paul", "essai") {
		t.Fatal("a copy for nothing")
	}
}

func TestRefusals(t *testing.T) {
	block := make(chan struct{})
	a := &agent{block: block, work: func(dir string) error {
		return os.WriteFile(filepath.Join(dir, "tuteur.md"), []byte("x"), 0o600)
	}}
	s, _ := world(t, a)
	for _, bad := range []string{"", "   ", strings.Repeat("a", MaxRequest+1)} {
		if err := s.Start("paul", "essai", bad); !errors.Is(err, Refused) {
			t.Errorf("accepted %d characters: %v", len(bad), err)
		}
	}
	for _, course := range []string{"../etc", "inconnu", "A B"} {
		if err := s.Start("paul", course, "x"); !errors.Is(err, Refused) {
			t.Errorf("course %q: %v", course, err)
		}
	}
	if err := s.Start("../paul", "essai", "x"); !errors.Is(err, Refused) {
		t.Error("a user that is a path:", err)
	}
	if err := s.Start("paul", "essai", "un"); err != nil {
		t.Fatal(err)
	}
	if err := s.Start("paul", "essai", "deux"); !errors.Is(err, Refused) {
		t.Error("two at once:", err)
	}
	if err := s.Reset("paul", "essai"); !errors.Is(err, Refused) {
		t.Error("reset while working:", err)
	}
	close(block)
	wait(t, s)
	if err := s.Reset("paul", "essai"); err != nil || s.Customized("paul", "essai") {
		t.Fatal(err)
	}
}

func TestStrings(t *testing.T) {
	catalog := []byte(`["Cartes","Tu as %d cartes"]`)
	good, _ := json.Marshal(map[string]string{"Cartes": "Chartae", "Tu as %d cartes": "Habes %d chartas"})
	if p := CheckStrings(good, catalog); len(p) != 0 {
		t.Fatal(p)
	}
	for name, bad := range map[string]string{
		"not json":        `[1,2]`,
		"unknown text":    `{"Autre":"x"}`,
		"lost marker":     `{"Tu as %d cartes":"Habes chartas"}`,
		"empty":           `{"Cartes":"  "}`,
		"too long":        `{"Cartes":"` + strings.Repeat("a", 501) + `"}`,
		"a number inside": `{"Cartes": 3}`,
	} {
		if p := CheckStrings([]byte(bad), catalog); len(p) == 0 {
			t.Errorf("%s accepted", name)
		}
	}
}

func TestNotConnected(t *testing.T) {
	s, _ := world(t, &agent{work: func(string) error { return claude.ErrNotConnected }})
	if err := s.Start("paul", "essai", "mets tout en latin"); err != nil {
		t.Fatal(err)
	}
	st := wait(t, s)
	if st.Error != claude.Explain(claude.ErrNotConnected) || strings.Contains(st.Error, "claude:") {
		t.Fatal(st)
	}
	if s.Customized("paul", "essai") {
		t.Fatal("a copy for nothing")
	}
}

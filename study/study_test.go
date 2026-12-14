package study

import (
	"context"
	"digital-aristotle/web"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"digital-aristotle/claude"
)

const course = "../testdata/latin"

func TestCourse(t *testing.T) {
	g, err := LoadGraph(course)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range g.Nodes {
		text, err := Source(course, n.Source)
		if words := len(strings.Fields(text)); err != nil || words < 10 || words > 7000 {
			t.Errorf("%s (%s): %d words, %v", n.ID, n.Source, words, err)
		}
	}
}

func tempCourse(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for name, text := range map[string]string{
		"graph.json":   `{"nodes":[{"id":"a","title":"A","source":"ch:1-1","requires":[]},{"id":"b","title":"B","source":"ch:2-2","requires":["a"]}]}`,
		"cours/ch.typ": "== Titre\n#sect(1) Un.\n#sect(2) Deux.\n",
	} {
		file := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func skills(level int) []Skill {
	var s []Skill
	for _, name := range []string{"un", "deux", "trois", "quatre"} {
		s = append(s, Skill{Name: name, Level: level, Evidence: "rappel"})
	}
	return s
}

func TestRules(t *testing.T) {
	deck := Deck{}
	p, err := Open(tempCourse(t), filepath.Join(t.TempDir(), "p.db"), func(string) (Deck, error) { return deck, nil })
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	p.now = func() time.Time { return now }
	yes := true

	refused := func(node string, u Update, why string) {
		t.Helper()
		if _, err := p.Save(node, u); !errors.Is(err, ErrRefused) || !strings.Contains(err.Error(), why) {
			t.Fatalf("save %s: %v, want a refusal about %q", node, err, why)
		}
	}
	refused("b", Update{Skills: skills(1)}, "locked")
	refused("nope", Update{Skills: skills(1)}, "not a node")
	refused("a", Update{Skills: skills(1)[:3]}, "4 to 10")
	refused("a", Update{Skills: skills(6)}, "0 to 5")
	refused("a", Update{Skills: skills(3), Mastered: &yes}, "4/5")
	refused("a", Update{Skills: skills(4), Mastered: &yes}, "no deck")
	deck = Deck{Exists: true, Total: 15, Remaining: 2}
	refused("a", Update{Skills: skills(4), Mastered: &yes}, "not validated")

	if _, err := p.Save("a", Update{Skills: skills(2)}); err != nil {
		t.Fatal(err)
	}
	other := skills(5)
	other[0].Name = "renommée"
	refused("a", Update{Skills: other}, "missing")

	deck = Deck{Exists: true, Validated: true, Total: 15}
	v, err := p.Save("a", Update{Skills: skills(4), Mastered: &yes})
	if err != nil || v.Status != Mastered || v.Due || v.State.Percent() != 80 {
		t.Fatalf("%+v %v", v, err)
	}
	if v, _ := p.Show("b"); v.Status != Available {
		t.Fatalf("b is %s, want available", v.Status)
	}
	now = now.Add(reviewAfter)
	if v, _ := p.Show("a"); !v.Due {
		t.Fatal("a should be due")
	}
	// A level that falls takes the mastery away and locks what depends on it.
	if v, err = p.Save("a", Update{Skills: skills(3)}); err != nil || v.Status != Learning {
		t.Fatalf("%+v %v", v, err)
	}
	if v, _ := p.Show("b"); v.Status != Locked {
		t.Fatalf("b is %s, want locked", v.Status)
	}
	if h, err := p.History("a"); err != nil || len(h) != 3 {
		t.Fatalf("history %v %v", h, err)
	}
	if err := p.SetSummary(strings.Repeat("mot ", 129)); !errors.Is(err, ErrRefused) {
		t.Fatal(err)
	}
}

func TestCheckDeck(t *testing.T) {
	cards, problems := CheckDeck("Q ?\n**r**\n\nq ?\nsans gras\n\nseule\n")
	if len(cards) != 2 || len(problems) != 3 {
		t.Fatalf("%v %v", cards, problems)
	}
}

type fakeClaude struct {
	requests []claude.Request
	answers  []string // in turn, the last one repeated; a deck by default
}

func (f *fakeClaude) Ask(_ context.Context, req claude.Request, _ func(string)) (claude.Reply, error) {
	f.requests = append(f.requests, req)
	text := "```\nQ ?\n**r**\n```"
	if len(f.answers) > 0 {
		text = f.answers[min(len(f.requests), len(f.answers))-1]
	}
	return claude.Reply{Text: text, SessionID: "s1"}, nil
}

func TestWriter(t *testing.T) {
	dir := tempCourse(t)
	p, err := Open(dir, filepath.Join(t.TempDir(), "p.db"), func(string) (Deck, error) { return Deck{}, nil })
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	fake := &fakeClaude{}
	w := NewWriter(p, fake, "auteur", "fiches", t.TempDir(), t.TempDir())
	mux := http.NewServeMux()
	Mount(mux, p, w)
	reader := httptest.NewRecorder()
	mux.ServeHTTP(reader, httptest.NewRequest("POST", "/progress/a/write", nil))
	if reader.Code != 403 {
		t.Fatal("anyone writes the course:", reader.Code)
	}
	call := func(method, path string, status int, want string) {
		t.Helper()
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(method, path, strings.NewReader("remark=plus+court"))
		mux.ServeHTTP(rec, req.WithContext(web.With(req.Context(), "", "latin", "admin", true)))
		w.wait.Wait()
		if rec.Code != status || !strings.Contains(rec.Body.String(), want) {
			t.Fatalf("%s %s: %d %s", method, path, rec.Code, rec.Body)
		}
	}
	call("GET", "/progress", 200, `href="/progress/a"`)
	call("GET", "/progress/a", 200, "Faire écrire les cartes")
	call("POST", "/progress/a/approve", 409, "not ready")
	call("POST", "/progress/a/write", 303, "")
	call("GET", "/progress/a", 200, "Approuver")
	if _, err := os.Stat(w.target(DeckKind, "a")); err == nil {
		t.Fatal("a draft counts before approval")
	}
	if err := w.Start(DeckKind, "a", "plus court"); err != nil {
		t.Fatal(err)
	}
	w.wait.Wait()
	if last := fake.requests[1]; last.SessionID != "s1" || !strings.Contains(last.Prompt, "plus court") || !strings.Contains(last.Prompt, "Un.") || strings.Contains(last.Prompt, "Deux.") {
		t.Fatalf("%+v", last)
	}
	call("POST", "/progress/a/approve", 303, "")
	if deck, err := os.ReadFile(w.target(DeckKind, "a")); err != nil || string(deck) != "Q ?\n**r**\n" {
		t.Fatalf("%q %v", deck, err)
	}
	call("POST", "/progress/a/write", 409, "already has a deck")
}

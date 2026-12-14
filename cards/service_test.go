package cards

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/paulchambaz/flash"
)

type fakeGrader struct{ err error }

func (g *fakeGrader) Grade(context.Context, string, string, string) (flash.EvalResult, error) {
	return flash.EvalResult{Correct: true, Accuracy: 1, KeywordsScore: 1}, g.err
}

func TestReview(t *testing.T) {
	course := t.TempDir()
	if err := os.WriteFile(filepath.Join(course, "vocab-001.md"), []byte("rosa, ae, f.\n**rose**\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	decks, err := flash.OpenCollection(t.TempDir(), flash.DefaultParams())
	if err != nil {
		t.Fatal(err)
	}
	defer decks.Close()
	grader := &fakeGrader{}
	mux := http.NewServeMux()
	New(decks, course, grader, 0.7).Mount(mux)
	call := func(method, path string, form url.Values) (int, string) {
		req := httptest.NewRequest(method, path, strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec.Code, rec.Body.String()
	}
	check := func(method, path string, form url.Values, status int, want string) {
		t.Helper()
		if code, body := call(method, path, form); code != status || !strings.Contains(body, want) {
			t.Fatalf("%s %s: %d, want %d with %q:\n%s", method, path, code, status, want, body)
		}
	}

	check("GET", "/cards", nil, 200, `href="/cards/vocab-001"`)
	check("GET", "/cards/unknown", nil, 404, "")
	check("GET", "/cards/vocab-001", nil, 200, "rosa, ae, f.")
	next, err := decks.Next("vocab-001")
	if err != nil {
		t.Fatal(err)
	}
	form := url.Values{"card_id": {"1"}, "reps": {"0"}, "answer": {"rose"}}

	grader.err = errors.New("ollama down")
	check("POST", "/cards/vocab-001", form, 502, "ne répond pas")
	if card, err := decks.Card("vocab-001", next.Card.ID, 0); err != nil {
		t.Fatalf("a failed grading was recorded: %+v %v", card, err)
	}
	grader.err = nil
	check("POST", "/cards/vocab-001", form, 200, "kw-ok")
	check("POST", "/cards/vocab-001", form, http.StatusSeeOther, "") // same question twice
}

// answer answers the first card shown, n times.
func answer(t *testing.T, s *Service, deck string, n int, correct bool) {
	t.Helper()
	if _, err := s.load(deck); err != nil {
		t.Fatal(err)
	}
	for range n {
		next, err := s.decks.Next(deck)
		if err != nil {
			t.Fatal(err)
		}
		result := flash.EvalResult{Correct: correct, Accuracy: 1, KeywordsScore: 1}
		if _, err := s.decks.Record(deck, next.Card.ID, next.Card.Reps, result); err != nil {
			t.Fatal(err)
		}
	}
}

func TestGate(t *testing.T) {
	course := t.TempDir()
	for _, name := range []string{"vocab-001", "vocab-001-fr", "vocab-002", "rare-001", "noun", "locked"} {
		if err := os.WriteFile(filepath.Join(course, name+".md"), []byte("rosa\n**rose**, fleur\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	decks, err := flash.OpenCollection(t.TempDir(), flash.DefaultParams())
	if err != nil {
		t.Fatal(err)
	}
	defer decks.Close()
	s := New(decks, course, &fakeGrader{}, 0.7)
	s.Unlocked = func(deck string) (bool, error) { return deck != "locked", nil }
	mux := http.NewServeMux()
	s.Mount(mux)
	status := func(deck string, want int) {
		t.Helper()
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest("GET", "/cards/"+deck, nil))
		if rec.Code != want {
			t.Errorf("%s: %d, want %d", deck, rec.Code, want)
		}
	}
	gate := func(current string, open bool, known int) {
		t.Helper()
		g, err := s.Gate()
		if err != nil {
			t.Fatal(err)
		}
		if g.Current != current || g.Open() != open || len(g.Known) != known {
			t.Errorf("gate %+v, want current %q, open %v, %d known", g, current, open, known)
		}
	}

	gate("vocab-001", false, 0)
	for deck, want := range map[string]int{"vocab-001-fr": 403, "vocab-002": 403, "noun": 403, "locked": 403, "rare-001": 403} {
		status(deck, want)
	}
	if decks.Exists("noun") {
		t.Error("a refused deck was created")
	}
	// Seen, not yet due: the gate opens, the pack is not validated.
	answer(t, s, "vocab-001", 1, true)
	gate("vocab-001", true, 0)
	status("vocab-001-fr", 403)
	status("noun", 200) // opened but not answered
	status("locked", 403)

	answer(t, s, "vocab-001", 2, true)
	gate("vocab-001", false, 1) // now the reverse sense is to be started
	status("vocab-001-fr", 200)
	status("noun", 403) // opening it did not count as starting it
	status("vocab-002", 403)

	answer(t, s, "vocab-001-fr", 3, true)
	gate("vocab-002", false, 1)
	status("vocab-002", 200)
	answer(t, s, "vocab-002", 1, true)
	gate("vocab-002", true, 1)
	answer(t, s, "noun", 1, false) // failed: due at once
	g, err := s.Gate()
	if err != nil || len(g.Todo) != 1 || g.Todo[0].Deck != "noun" {
		t.Errorf("due card: %+v %v", g, err)
	}
	status("noun", 200) // a started deck stays open to review

	words, err := s.Known()
	if err != nil || len(words) != 1 || words[0] != (Word{"rosa", "rose, fleur"}) {
		t.Errorf("known: %v %v", words, err)
	}
}

// The rare words wait for the whole vocabulary: listed, but closed, until then.
func TestRareWords(t *testing.T) {
	course := t.TempDir()
	for _, name := range []string{"vocab-001", "rare-001", "rare-001-fr"} {
		if err := os.WriteFile(filepath.Join(course, name+".md"), []byte("rosa\n**rose**, fleur\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	decks, err := flash.OpenCollection(t.TempDir(), flash.DefaultParams())
	if err != nil {
		t.Fatal(err)
	}
	defer decks.Close()
	s := New(decks, course, &fakeGrader{}, 0.7)
	mux := http.NewServeMux()
	s.Mount(mux)
	get := func(path string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		return rec
	}
	for _, deck := range []string{"rare-001", "rare-001-fr"} {
		if rec := get("/cards/" + deck); rec.Code != 403 || !strings.Contains(rec.Body.String(), "mots rares") {
			t.Errorf("%s while the vocabulary is not done: %d", deck, rec.Code)
		}
	}
	// Listed, greyed, and not a link.
	if body := get("/cards").Body.String(); strings.Contains(body, `href="/cards/rare-001"`) || !strings.Contains(body, "Mots rares") || !strings.Contains(body, "Les mots rares s&#39;ouvrent") {
		t.Error("the rare words are listed, locked, with the reason")
	}
	answer(t, s, "vocab-001", 1, true)
	answer(t, s, "vocab-001", 2, true)
	if rec := get("/cards/rare-001"); rec.Code != 200 {
		t.Errorf("rare words once the vocabulary is validated: %d", rec.Code)
	}
	if body := get("/cards").Body.String(); !strings.Contains(body, `href="/cards/rare-001"`) || strings.Contains(body, "Les mots rares s&#39;ouvrent") {
		t.Error("the rare words are links once open")
	}
}

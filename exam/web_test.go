package exam

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"digital-aristotle/study"
)

// ready is a service with one subject written on a lesson that was worked on.
func ready(t *testing.T) (*Service, *http.ServeMux, string, *time.Time) {
	t.Helper()
	claude := &fake{answers: []string{"```typst\n" + paper + "```"}}
	s, progress, now := open(t, claude)
	master(t, progress, node)
	id, err := s.Create(plan(Mini, []string{node}))
	if err != nil {
		t.Fatal(err)
	}
	s.wait.Wait()
	mux := http.NewServeMux()
	s.Mount(mux)
	return s, mux, id, now
}

func do(mux *http.ServeMux, method, path string, form url.Values) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(method, path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	mux.ServeHTTP(rec, req)
	return rec
}

func TestAbandon(t *testing.T) {
	s, mux, id, now := ready(t)
	if err := s.Abandon(id); !errors.Is(err, study.ErrRefused) {
		t.Fatal("abandoned a sitting that did not begin:", err)
	}
	if err := s.Begin(id); err != nil {
		t.Fatal(err)
	}
	if rec := do(mux, http.MethodPost, "/exams/"+id+"/abandon", nil); rec.Code != http.StatusSeeOther {
		t.Fatal(rec.Code, rec.Body)
	}
	e, _ := s.Get(id)
	if e.Status != Abandoned {
		t.Fatal(e.Status)
	}
	if current, err := s.Current(); err != nil || current != nil {
		t.Fatal("still waiting:", current, err)
	}
	if profile, err := s.Profile(); err != nil || len(profile.Exams) != 0 || len(profile.Nodes) != 0 {
		t.Fatal("abandoned exam in the profile:", profile, err)
	}
	*now = now.Add(time.Minute)
	if _, err := s.Create(plan(Mini, []string{node})); err != nil {
		t.Fatal("no place freed:", err)
	}
}

func TestRequest(t *testing.T) {
	s, _, _, _ := ready(t)
	if _, err := s.Request("", nil, 0); !errors.Is(err, study.ErrRefused) {
		t.Error("no lesson accepted:", err)
	}
	if _, err := s.Request("", []string{"nope"}, 0); !errors.Is(err, study.ErrRefused) {
		t.Error("unknown lesson accepted:", err)
	}
	var many []string
	for _, n := range s.progress.Graph.Nodes[:bigEvery+1] {
		many = append(many, n.ID)
	}
	if _, err := s.Request("", many, 0); !errors.Is(err, study.ErrRefused) {
		t.Error("too many lessons accepted:", err)
	}
	if _, err := s.Request(Final, []string{node}, 0); !errors.Is(err, study.ErrRefused) {
		t.Error("a final sitting on one lesson:", err)
	}
	if p, err := s.Request("", []string{node, node}, 0); err != nil || p.Kind != Mini || len(p.Nodes) != 1 {
		t.Error(p, err)
	}
}

func TestForms(t *testing.T) {
	_, mux, id, _ := ready(t)
	// The form sent with no lesson ticked is an error, not the proposal.
	rec := do(mux, http.MethodPost, "/exams", url.Values{"composer": {"1"}})
	if loc := rec.Header().Get("Location"); rec.Code != http.StatusSeeOther || !strings.HasPrefix(loc, "/exams?error=") {
		t.Fatal(rec.Code, loc)
	}
	// An exam is waiting: the refusal is told on the list, not on a page of its own.
	rec = do(mux, http.MethodPost, "/exams", url.Values{"composer": {"1"}, "node": {node}})
	if loc := rec.Header().Get("Location"); !strings.HasPrefix(loc, "/exams?error=") {
		t.Fatal(rec.Code, loc)
	}
	rec = do(mux, http.MethodGet, "/exams?error=Choisis+au+moins+une+le%C3%A7on", nil)
	if !strings.Contains(rec.Body.String(), "Choisis au moins une leçon") {
		t.Error("error not shown")
	}
	// Grading before the clock ran is refused on the exam page.
	rec = do(mux, http.MethodPost, "/exams/"+id+"/grade", nil)
	if loc := rec.Header().Get("Location"); !strings.HasPrefix(loc, "/exams/"+id+"?error=") {
		t.Fatal(rec.Code, loc)
	}
}

func TestPages(t *testing.T) {
	s, mux, id, now := ready(t)
	body := func() string {
		rec := do(mux, http.MethodGet, "/exams/"+id, nil)
		if rec.Code != http.StatusOK {
			t.Fatal(rec.Code, rec.Body)
		}
		return rec.Body.String()
	}
	if b := body(); !strings.Contains(b, "Avant de commencer") || !strings.Contains(b, "Lancer le chrono") {
		t.Error("ready:", b)
	}
	if rec := do(mux, http.MethodGet, "/exams/"+id+"/page/1", nil); rec.Code == http.StatusOK {
		t.Error("a page served before the sitting")
	}
	if err := s.Begin(id); err != nil {
		t.Fatal(err)
	}
	if b := body(); !strings.Contains(b, `role="timer"`) || !strings.Contains(b, "Abandonner") {
		t.Error("running:", b)
	}
	*now = now.Add(12 * time.Minute)
	if err := s.Stop(id); err != nil {
		t.Fatal(err)
	}
	if b := body(); !strings.Contains(b, "Il manque : page") || !strings.Contains(b, "needs-blank") || !strings.Contains(b, "Pénalité") {
		t.Error("stopped:", b)
	}
	if rec := do(mux, http.MethodGet, "/exams/"+id+"/page/9", nil); rec.Code != http.StatusNotFound {
		t.Error("missing page:", rec.Code)
	}
}

func TestKinds(t *testing.T) {
	for kind, want := range map[Kind]string{Mini: "mini-examen", Big: "grand examen", Final: "examen final"} {
		if kind.String() != want {
			t.Error(kind, kind.String())
		}
	}
	if tone(80, 70) != "ok" || tone(65, 70) != "gold" || tone(40, 70) != "no" {
		t.Error("tones")
	}
}

func TestRandom(t *testing.T) {
	s, mux, _, now := ready(t)
	p, err := s.Random(5, 20)
	if err != nil || len(p.Nodes) != 1 || p.Nodes[0] != node {
		t.Fatal(p, err) // one lesson worked on: that one
	}
	if p.Minutes != 20 {
		t.Fatal("time not chosen:", p)
	}
	if p, err := s.Request("", []string{node}, 0); err != nil || p.Minutes != 10 {
		t.Fatal("ten minutes a lesson:", p, err)
	}
	if _, err := s.Request("", []string{node}, 3); !errors.Is(err, study.ErrRefused) {
		t.Fatal("3 minutes accepted:", err)
	}
	// With an exam waiting, the draw is refused on the list.
	rec := do(mux, http.MethodPost, "/exams", url.Values{"draw": {"1"}, "count": {"3"}})
	if loc := rec.Header().Get("Location"); !strings.HasPrefix(loc, "/exams?error=") {
		t.Fatal(rec.Code, loc)
	}
	_ = now
}

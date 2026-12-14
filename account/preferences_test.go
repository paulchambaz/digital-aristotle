package account

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"digital-aristotle/claude"
	"digital-aristotle/personalize"
)

func open(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "accounts.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func TestPreferences(t *testing.T) {
	s := open(t)
	if p, err := s.Preferences("nobody"); err != nil || p != Default() {
		t.Fatal(p, err)
	}
	want := Default()
	want.Theme, want.ExamMinutes, want.ExamAlert, want.Tolerance, want.Rhythm = "dark", 15, false, 80, "intense"
	if err := s.SetPreferences("paul", want); err != nil {
		t.Fatal(err)
	}
	if p, _ := s.Preferences("paul"); p != want {
		t.Fatal(p)
	}
	if p, _ := s.Preferences("someone"); p != Default() {
		t.Fatal("settings shared between users:", p)
	}
	for _, bad := range []Preferences{func() Preferences { p := Default(); p.Theme = "neon"; return p }(), func() Preferences { p := Default(); p.ExamMinutes = 7; return p }(), func() Preferences { p := Default(); p.Tolerance = 5; return p }()} {
		if err := s.SetPreferences("paul", bad); err == nil {
			t.Error("accepted", bad)
		}
	}
	if p, _ := s.Preferences("paul"); p != want {
		t.Fatal("a refused change was written:", p)
	}
}

func TestEndOthers(t *testing.T) {
	s := open(t)
	if _, err := s.db.Exec(`INSERT INTO user VALUES ('paul', x'00', x'00', 0)`); err != nil {
		t.Fatal(err)
	}
	keep, _ := s.Start("paul")
	other, _ := s.Start("paul")
	if n, err := s.EndOthers("paul", keep); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	if _, ok, _ := s.Session(keep); !ok {
		t.Error("own session ended")
	}
	if _, ok, _ := s.Session(other); ok {
		t.Error("other session kept")
	}
}

func TestAccountPage(t *testing.T) {
	s := open(t)
	if _, err := s.db.Exec(`INSERT INTO user VALUES ('paul', x'00', x'00', 0)`); err != nil {
		t.Fatal(err)
	}
	token, _ := s.Start("paul")
	a := &Web{Store: s, Courses: func() ([]Course, error) { return []Course{{"latin", "Latin"}}, nil }}
	mux := http.NewServeMux()
	a.Mount(mux)
	do := func(method, path string, form url.Values) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.AddCookie(&http.Cookie{Name: cookie, Value: token})
		rec := httptest.NewRecorder()
		Looked(mux).ServeHTTP(rec, req)
		return rec
	}
	rec := do("GET", "/account", nil)
	if body := rec.Body.String(); rec.Code != 200 || !strings.Contains(body, `class="mx-auto flex max-w-2xl`) || strings.Contains(body, "Connexion à Claude Code") {
		t.Fatal(rec.Code, body)
	}
	rec = do("POST", "/account/preferences", url.Values{"section": {"apparence"}, "theme": {"dark"}})
	if rec.Code != http.StatusSeeOther || !strings.Contains(strings.Join(rec.Header().Values("Set-Cookie"), ";"), "theme=dark") {
		t.Fatal(rec.Code, rec.Header())
	}
	if p, _ := s.Preferences("paul"); p.Theme != "dark" {
		t.Fatal(p)
	}
	if rec = do("POST", "/account/preferences", url.Values{"section": {"apparence"}, "theme": {"neon"}}); rec.Code != http.StatusBadRequest {
		t.Fatal("bad theme:", rec.Code)
	}
	if rec = do("POST", "/account/preferences", url.Values{"section": {"examens"}, "exam_minutes": {"12"}}); rec.Code != http.StatusSeeOther {
		t.Fatal(rec.Code)
	}
	if p, _ := s.Preferences("paul"); p.ExamMinutes != 12 || p.ExamAlert || p.Theme != "dark" {
		t.Fatal(p)
	}
	// An ordinary student has no say on the account of Claude Code.
	if rec = do("POST", "/account/claude/login", nil); rec.Code == http.StatusSeeOther {
		t.Fatal("login reachable")
	}
}

func TestApply(t *testing.T) {
	p := Default()
	form := url.Values{"rhythm": {"calm"}, "working_set": {"6"}, "tolerance": {"80"}, "criterion": {"3"}}
	if err := p.Apply("cartes", form); err != nil {
		t.Fatal(err)
	}
	if p.Rhythm != "calm" || p.WorkingSet != 6 || p.Tolerance != 80 || p.MaxDays != 90 || p.ShowDue {
		t.Fatal(p) // show_due is a box that was not ticked
	}
	for _, bad := range []url.Values{{"criterion": {"1"}}, {"tolerance": {"30"}}, {"max_days": {"1"}}, {"rhythm": {"insane"}}} {
		q := Default()
		if err := q.Apply("cartes", bad); err == nil {
			t.Error("accepted", bad)
		}
	}
	if err := p.Apply("nope", nil); err == nil {
		t.Error("unknown section accepted")
	}
}

type nobody struct{}

func (nobody) Ask(_ context.Context, req claude.Request, _ func(string)) (claude.Reply, error) {
	return claude.Reply{Text: "ok"}, os.WriteFile(filepath.Join(req.Dir, "tuteur.md"), []byte("strict"), 0o600)
}

func TestCustomizeRoutes(t *testing.T) {
	s := open(t)
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "courses", "latin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "courses", "latin", "graph.json"), []byte(`{"nodes":[{"id":"a","title":"A","source":"x:1-2"}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, u := range []string{"paul", "eve"} {
		if _, err := s.db.Exec(`INSERT INTO user VALUES (?, x'00', x'00', 0)`, u); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.SetAccess("paul", []string{"latin"}); err != nil {
		t.Fatal(err)
	}
	svc := personalize.New(personalize.Config{Claude: func(string) personalize.Asker { return nobody{} },
		Space:   func(u, c string) string { return filepath.Join(root, "users", u, c) },
		Shared:  func(c string) string { return filepath.Join(root, "courses", c) },
		Applied: func(string, string) {},
		Check:   func(string) []string { return nil }})
	t.Cleanup(svc.Close)
	a := &Web{Store: s, Courses: func() ([]Course, error) { return []Course{{"latin", "Latin"}}, nil }, Personalize: svc}
	mux := http.NewServeMux()
	a.Mount(mux)
	do := func(user, method, path string, form url.Values) *httptest.ResponseRecorder {
		token, _ := s.Start(user)
		req := httptest.NewRequest(method, path, strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.AddCookie(&http.Cookie{Name: cookie, Value: token})
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec
	}
	ask := url.Values{"request": {"sois plus strict"}}
	// A course that is not theirs is not found.
	if rec := do("eve", "POST", "/account/courses/latin/customize", ask); rec.Code != http.StatusNotFound {
		t.Fatal("a course that is not open:", rec.Code)
	}
	if rec := do("paul", "POST", "/account/courses/latin/customize", ask); rec.Code != http.StatusSeeOther {
		t.Fatal(rec.Code, rec.Body)
	}
	for range 100 {
		if !svc.State("paul", "latin").Running {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if !svc.Customized("paul", "latin") {
		t.Fatal("no copy:", svc.State("paul", "latin"))
	}
	if body := do("paul", "GET", "/account", nil).Body.String(); !strings.Contains(body, "personnalisé") || !strings.Contains(body, `href="/account/courses/latin"`) {
		t.Fatal(body)
	}
	if body := do("paul", "GET", "/account/courses/latin", nil).Body.String(); !strings.Contains(body, "sois plus strict") || !strings.Contains(body, "Remettre le cours d'origine") || !strings.Contains(body, "tuteur.md") {
		t.Fatal(body)
	}
	if rec := do("eve", "GET", "/account/courses/latin", nil); rec.Code != http.StatusNotFound {
		t.Fatal("the page of a course that is not open:", rec.Code)
	}
	if rec := do("paul", "POST", "/account/courses/latin/reset", nil); rec.Code != http.StatusSeeOther || svc.Customized("paul", "latin") {
		t.Fatal(rec.Code)
	}
}

// Every student connects their own Claude and chooses its model: no administrator needed.
func TestOwnClaude(t *testing.T) {
	s := open(t)
	if _, err := s.db.Exec(`INSERT INTO user VALUES ('eve', x'00', x'00', 0)`); err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	a := &Web{Store: s, Courses: func() ([]Course, error) { return nil, nil },
		Claude: &claude.Connections{For: func(user string) claude.Client {
			seen[user] = true
			return claude.Client{Bin: "/nonexistent/claude", Home: t.TempDir()}
		}}}
	mux := http.NewServeMux()
	a.Mount(mux)
	token, _ := s.Start("eve")
	do := func(method, path string, form url.Values) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.AddCookie(&http.Cookie{Name: cookie, Value: token})
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec
	}
	if rec := do("GET", "/account", nil); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Connexion à Claude Code") || !seen["eve"] {
		t.Fatal("no card for a student:", rec.Code)
	}
	if rec := do("POST", "/account/claude/model", url.Values{"model": {"gpt-4"}}); rec.Code != http.StatusBadRequest {
		t.Fatal("unknown model:", rec.Code)
	}
	if rec := do("POST", "/account/claude/model", url.Values{"model": {"claude-haiku-5-5"}}); rec.Code != http.StatusSeeOther {
		t.Fatal(rec.Code, rec.Body)
	}
	if p, _ := s.Preferences("eve"); p.ClaudeModel != "claude-haiku-5-5" {
		t.Fatal(p.ClaudeModel)
	}
	if !strings.Contains(do("GET", "/account", nil).Body.String(), `value="claude-haiku-5-5" selected`) {
		t.Error("model not selected")
	}
}

func TestResetAndDelete(t *testing.T) {
	s := open(t)
	if _, err := s.SignUp("zoe", "motdepasse1", mustInvite(t, s, false)); err != nil {
		t.Fatal(err)
	}
	boss, err := s.SignUp("paul", "motdepasse1", mustInvite(t, s, true))
	if err != nil {
		t.Fatal(err)
	}
	token, _ := s.Login("zoe", "motdepasse1")
	if _, err := s.ResetCode("nobody"); err == nil {
		t.Error("code for nobody")
	}
	code, err := s.ResetCode("zoe")
	if err != nil {
		t.Fatal(err)
	}
	if name, err := s.ResetName(code); err != nil || name != "zoe" {
		t.Fatal(name, err)
	}
	if _, err := s.Reset(code, "court"); err == nil {
		t.Error("short password accepted")
	}
	if name, err := s.Reset(code, "nouveau-mdp-1"); err != nil || name != "zoe" {
		t.Fatal(name, err)
	}
	// Once only, and the sessions are over.
	if _, err := s.Reset(code, "encore-un-mdp"); err == nil {
		t.Fatal("a code works twice")
	}
	if _, ok, _ := s.Session(token); ok {
		t.Fatal("old session still open")
	}
	if _, err := s.Login("zoe", "nouveau-mdp-1"); err != nil {
		t.Fatal(err)
	}
	// A code that ran out.
	code, _ = s.ResetCode("zoe")
	s.now = func() time.Time { return time.Now().Add(25 * time.Hour) }
	if _, err := s.ResetName(code); err == nil {
		t.Fatal("expired code accepted")
	}
	s.now = time.Now

	if err := s.Delete("zoe"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Login("zoe", "nouveau-mdp-1"); err == nil {
		t.Fatal("deleted account signs in")
	}
	if err := s.Delete(boss.Name); err == nil {
		t.Fatal("last administrator deleted")
	}
}

func mustInvite(t *testing.T, s *Store, admin bool) string {
	t.Helper()
	code, err := s.Invite(admin, nil)
	if err != nil {
		t.Fatal(err)
	}
	return code
}

func TestOpenToAll(t *testing.T) {
	s := open(t)
	if _, err := s.SignUp("zoe", "motdepasse1", mustInvite(t, s, false)); err != nil {
		t.Fatal(err)
	}
	if err := s.OpenToAll("italien"); err != nil {
		t.Fatal(err)
	}
	if ok, _ := s.Allowed(User{Name: "zoe"}, "italien"); !ok {
		t.Fatal("not opened to a student")
	}
	if ok, _ := s.Allowed(User{Name: "zoe"}, "latin"); ok {
		t.Fatal("opened another course")
	}
}

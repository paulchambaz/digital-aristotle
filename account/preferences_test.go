package account

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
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
	want := Preferences{Theme: "dark", ExamMinutes: 15, ExamAlert: false}
	if err := s.SetPreferences("paul", want); err != nil {
		t.Fatal(err)
	}
	if p, _ := s.Preferences("paul"); p != want {
		t.Fatal(p)
	}
	if p, _ := s.Preferences("someone"); p != Default() {
		t.Fatal("settings shared between users:", p)
	}
	for _, bad := range []Preferences{{Theme: "neon", ExamMinutes: 10}, {Theme: "auto", ExamMinutes: 7}} {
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
		Themed(mux).ServeHTTP(rec, req)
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

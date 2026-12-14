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
)

// claudeBin is a claude that says whether it is signed in.
func claudeBin(t *testing.T, bin string, signedIn bool) string {
	t.Helper()
	if bin == "" {
		bin = filepath.Join(t.TempDir(), "claude")
	}
	out := `{"loggedIn": false}`
	if signedIn {
		out = `{"loggedIn": true, "authMethod": "claude.ai", "subscriptionType": "pro", "email": "e@v.e"}`
	}
	if err := os.WriteFile(bin, []byte("#!/bin/sh\necho '"+out+"'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin
}

func TestWelcomeTour(t *testing.T) {
	s := open(t)
	if _, err := s.db.Exec(`INSERT INTO user VALUES ('eve', x'00', x'00', 0)`); err != nil {
		t.Fatal(err)
	}
	if err := s.SetAccess("eve", []string{"latin"}); err != nil {
		t.Fatal(err)
	}
	bin := claudeBin(t, "", false)
	a := &Web{Store: s, Onboarding: true, Courses: func() ([]Course, error) { return []Course{{"latin", "Latin"}}, nil },
		Claude: &claude.Connections{For: func(string) claude.Client { return claude.Client{Bin: bin, Home: t.TempDir()} }},
		Connected: func(ctx context.Context, user string) error {
			if st, _ := (claude.Client{Bin: bin, Home: t.TempDir()}).Status(ctx); !st.LoggedIn {
				return claude.ErrNotConnected
			}
			return nil
		}}
	mux := http.NewServeMux()
	a.Mount(mux)
	token, _ := s.Start("eve")
	do := func(method, path string, form url.Values, header ...string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		for i := 0; i+1 < len(header); i += 2 {
			req.Header.Set(header[i], header[i+1])
		}
		req.AddCookie(&http.Cookie{Name: cookie, Value: token})
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec
	}
	// Nothing before the tour.
	if rec := do("GET", "/", nil); rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/bienvenue" {
		t.Fatal(rec.Code, rec.Header())
	}
	if rec := do("GET", "/bienvenue", nil); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Salve") || !strings.Contains(rec.Body.String(), "data-intro") {
		t.Fatal(rec.Code, rec.Body)
	}
	if body := do("GET", "/bienvenue/step/2", nil).Body.String(); !strings.Contains(body, "Comment se passe une leçon") || strings.Contains(body, "<html") {
		t.Fatal("step 2 is a fragment:", body)
	}
	// Claude is not connected: the last step is out of reach, and the tour cannot be ended.
	body := do("GET", "/bienvenue/step/4", nil).Body.String()
	if !strings.Contains(body, "Ton compte Claude") || !strings.Contains(body, "Connecter mon compte Claude") || strings.Contains(body, "Tout est prêt") {
		t.Fatal(body)
	}
	if rec := do("POST", "/bienvenue/done", url.Values{"course": {"latin"}}); rec.Header().Get("Location") != "/bienvenue?step=3" || s.Onboarded("eve") {
		t.Fatal("ended without Claude:", rec.Code, rec.Header())
	}
	if rec := do("GET", "/account/claude/banner", nil, "HX-Current-URL", "http://x/c/latin/"); !strings.Contains(rec.Body.String(), "pas connecté") {
		t.Fatal("no banner:", rec.Body)
	}
	if rec := do("GET", "/account/claude/banner", nil, "HX-Current-URL", "http://x/bienvenue"); strings.Contains(rec.Body.String(), "pas connecté") {
		t.Fatal("banner on the tour:", rec.Body)
	}
	// Connected: the same steps now lead to the end.
	claudeBin(t, bin, true)
	body = do("GET", "/bienvenue/step/4", nil).Body.String()
	if !strings.Contains(body, "Tout est prêt") || !strings.Contains(body, `value="latin"`) {
		t.Fatal(body)
	}
	if rec := do("POST", "/bienvenue/done", url.Values{"course": {"latin"}}); rec.Header().Get("Location") != "/c/latin/" || !s.Onboarded("eve") {
		t.Fatal(rec.Code, rec.Header())
	}
	if rec := do("GET", "/", nil); rec.Code != http.StatusOK {
		t.Fatal("still sent to the tour:", rec.Code)
	}
	// The tour can be seen again.
	if rec := do("GET", "/bienvenue", nil); rec.Code != http.StatusOK {
		t.Fatal(rec.Code)
	}
}

// The box shows the address as soon as Claude Code gave it, and does not touch the page after.
func TestConnectBoxShowsTheAddress(t *testing.T) {
	s := open(t)
	if _, err := s.db.Exec(`INSERT INTO user VALUES ('eve', x'00', x'00', 0)`); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(t.TempDir(), "claude")
	script := `#!/bin/sh
case "$2" in
status) echo '{"loggedIn": false}' ;;
login) printf 'Opening browser\nvisit:\nhttps://claude.ai/oauth/authorize?x=1\nPaste code here > '; read code ;;
esac
`
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	a := &Web{Store: s, Courses: func() ([]Course, error) { return nil, nil },
		Claude: &claude.Connections{For: func(string) claude.Client { return claude.Client{Bin: bin, Home: t.TempDir()} }}}
	mux := http.NewServeMux()
	a.Mount(mux)
	token, _ := s.Start("eve")
	do := func(method, path string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, nil)
		req.Header.Set("HX-Request", "true")
		req.AddCookie(&http.Cookie{Name: cookie, Value: token})
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec
	}
	if rec := do("POST", "/bienvenue/claude/login"); rec.Code != http.StatusOK {
		t.Fatal(rec.Code, rec.Body)
	}
	defer a.Claude.Of("eve").Cancel()
	for range 100 {
		if a.Claude.Of("eve").State().URL != "" {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	// A page that still says "prépare" is told the address.
	rec := do("GET", "/bienvenue/claude?poll=1")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Ouvrir la page de connexion") || !strings.Contains(rec.Body.String(), "shown=1") {
		t.Fatal("the address is not shown:", rec.Code, rec.Body)
	}
	// A page that shows it is left alone, with the code being typed.
	if rec := do("GET", "/bienvenue/claude?poll=1&shown=1"); rec.Code != http.StatusNoContent {
		t.Fatal(rec.Code, rec.Body)
	}
}

func TestSkipForTests(t *testing.T) {
	s := open(t)
	for name, admin := range map[string]int{"paul": 1, "eve": 0} {
		if _, err := s.db.Exec(`INSERT INTO user VALUES (?, x'00', x'00', ?)`, name, admin); err != nil {
			t.Fatal(err)
		}
	}
	bin := claudeBin(t, "", false)
	a := &Web{Store: s, Onboarding: true, Courses: func() ([]Course, error) { return nil, nil },
		Claude:    &claude.Connections{For: func(string) claude.Client { return claude.Client{Bin: bin, Home: t.TempDir()} }},
		Connected: func(context.Context, string) error { return claude.ErrNotConnected }}
	mux := http.NewServeMux()
	a.Mount(mux)
	do := func(user, method, path string) *httptest.ResponseRecorder {
		token, _ := s.Start(user)
		req := httptest.NewRequest(method, path, nil)
		req.AddCookie(&http.Cookie{Name: cookie, Value: token})
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec
	}
	if body := do("paul", "GET", "/bienvenue/step/3").Body.String(); !strings.Contains(body, "Passer, pour tester") {
		t.Fatal("no way to skip for an administrator")
	}
	if body := do("eve", "GET", "/bienvenue/step/3").Body.String(); strings.Contains(body, "Passer, pour tester") {
		t.Fatal("a student may skip")
	}
	if rec := do("eve", "POST", "/bienvenue/skip"); rec.Code != http.StatusForbidden || s.Onboarded("eve") {
		t.Fatal(rec.Code)
	}
	if rec := do("paul", "POST", "/bienvenue/skip"); rec.Code != http.StatusSeeOther || !s.Onboarded("paul") {
		t.Fatal(rec.Code)
	}
	// Past the tour, and the line at the top still says the account is not connected.
	if rec := do("paul", "GET", "/"); rec.Code != http.StatusOK {
		t.Fatal(rec.Code)
	}
	if body := do("paul", "GET", "/account/claude/banner").Body.String(); !strings.Contains(body, "pas connecté") {
		t.Fatal("no banner:", body)
	}
}

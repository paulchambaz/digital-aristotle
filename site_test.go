package main

import (
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"digital-aristotle/account"
	"digital-aristotle/study"
)

type browser struct {
	t    *testing.T
	base string
	c    *http.Client
}

func (b browser) do(method, path string, form url.Values, status int, want ...string) string {
	b.t.Helper()
	req, err := http.NewRequest(method, b.base+path, strings.NewReader(form.Encode()))
	if err != nil {
		b.t.Fatal(err)
	}
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	res, err := b.c.Do(req)
	if err != nil {
		b.t.Fatal(err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		b.t.Fatal(err)
	}
	if res.StatusCode != status {
		b.t.Fatalf("%s %s: %d, want %d: %s", method, path, res.StatusCode, status, body)
	}
	for _, w := range want {
		if !strings.Contains(string(body), w) {
			b.t.Fatalf("%s %s: no %q in %s", method, path, w, body)
		}
	}
	return string(body)
}

func copyCourse(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(filepath.Join(dir, "latin"), os.DirFS("testdata/latin")); err != nil {
		t.Fatal(err)
	}
	return dir
}

func newTestSite(t *testing.T, data string) (*site, func() browser) {
	t.Helper()
	account.Iterations = 10
	s, err := newSite(config{data: data, courses: copyCourse(t), exe: "/bin/true", typst: "typst"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.close)
	server := httptest.NewServer(s.handler())
	t.Cleanup(server.Close)
	return s, func() browser {
		jar, err := cookiejar.New(nil)
		if err != nil {
			t.Fatal(err)
		}
		return browser{t, server.URL, &http.Client{Jar: jar}}
	}
}

func signup(name, code string) url.Values {
	return url.Values{"name": {name}, "code": {code}, "password": {"motdepasse"}, "again": {"motdepasse"}}
}

func TestAccounts(t *testing.T) {
	data := t.TempDir()
	// What was done before there were accounts.
	_, progress, closeAll, err := openState(data, "testdata/latin", nil)
	if err != nil {
		t.Fatal(err)
	}
	progress.Closed = nil
	first := progress.Graph.Nodes[0].ID
	skills := []study.Skill{{Name: "a", Level: 1}, {Name: "b", Level: 1}, {Name: "c", Level: 1}, {Name: "d", Level: 1}}
	for i := range skills {
		skills[i].Evidence = "x"
	}
	if _, err := progress.Save(first, study.Update{Skills: skills}); err != nil {
		t.Fatal(err)
	}
	closeAll()

	s, visit := newTestSite(t, data)
	admin, child, stranger := visit(), visit(), visit()
	invite := func(admin bool, courses ...string) string {
		code, err := s.accounts.Store.Invite(admin, courses)
		if err != nil {
			t.Fatal(err)
		}
		return code
	}

	stranger.do("GET", "/", nil, 200, `action="/login"`)
	stranger.do("GET", "/c/latin/", nil, 200, `action="/login"`)
	stranger.do("GET", "/assets/app.js", nil, 200)
	stranger.do("POST", "/signup", signup("eve", "wrong"), 403, "invitation")

	code := invite(true)
	admin.do("POST", "/signup", signup("paul", code), 200, `href="/c/latin/"`)
	stranger.do("POST", "/signup", signup("eve", code), 403, "invitation")

	// The earlier work is now the admin's.
	admin.do("GET", "/c/latin/progress/"+first, nil, 200, "Parcours", `href="/c/latin/progress/`+first+`/sheet"`)
	admin.do("GET", "/c/latin/lessons", nil, 200, "Toutes les leçons", `href="/c/latin/progress/`+first+`"`, `href="/c/latin/progress/`+first+`/sheet"`, `href="/c/latin/lessons"`)
	if _, err := os.Stat(filepath.Join(data, "backup-before-accounts", "progress.db")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(data, "progress.db")); err == nil {
		t.Fatal("not moved")
	}
	admin.do("GET", "/c/latin", nil, 200, `href="/c/latin/tutor"`)
	// The home page carries the 3D mascot, and its files are served.
	admin.do("GET", "/c/latin/", nil, 200, `data-mascot3d`, `/assets/mascot/boot.js`)
	for _, f := range []string{"boot.js", "stage.js", "celpipeline.js", "mascot3d.js", "three.module.min.js", "GLTFLoader.js", "BufferGeometryUtils.js", "aristotle.glb"} {
		admin.do("GET", "/assets/mascot/"+f, nil, 200)
	}
	// The list of the courses draws the 3D emblem of each.
	admin.do("GET", "/", nil, 200, `data-emblem="/c/latin/icon.glb"`, `/assets/emblem/boot.js`)
	for _, f := range []string{"emblem/boot.js", "emblem/emblem.js"} {
		admin.do("GET", "/assets/"+f, nil, 200)
	}
	admin.do("GET", "/c/latin/icon.glb", nil, 404)
	if err := os.WriteFile(filepath.Join(s.courses, "latin", "icon.glb"), []byte("glTF"), 0o644); err != nil {
		t.Fatal(err)
	}
	admin.do("GET", "/c/latin/icon.glb", nil, 200, "glTF")

	child.do("POST", "/signup", signup("lea", invite(false)), 200, "Aucune matière")
	child.do("GET", "/c/latin/", nil, 404)
	child.do("GET", "/c/latin/icon.glb", nil, 404)
	child.do("GET", "/admin", nil, 403, "Tu n'as pas accès à cette page", "réservée aux administrateurs")
	stranger.do("GET", "/nowhere", nil, 404, "Cette page n'existe pas")
	child.do("GET", "/admin/courses", nil, 403)
	child.do("POST", "/admin/access", url.Values{"user": {"lea"}, "course": {"latin"}}, 403)
	child.do("GET", "/admin/chat/builder/latin/ws", nil, 403)
	admin.do("GET", "/admin", nil, 200, "lea", "Inviter")
	// A new code is shown once it is made, with its link.
	admin.do("POST", "/admin/invite", url.Values{"course": {"latin"}}, 200, "Code créé", "/signup?code=")
	admin.do("GET", "/admin?code=nimporte", nil, 200, "Inviter")
	admin.do("POST", "/admin/access", url.Values{"user": {"lea"}, "course": {"latin"}}, 200)
	// Her own work, empty, and no say in the course.
	child.do("GET", "/c/latin/progress/"+first, nil, 200, "à la première séance")
	child.do("POST", "/c/latin/progress/"+first+"/write", url.Values{}, 403)

	child.do("POST", "/logout", url.Values{}, 200, `action="/login"`)
	child.do("GET", "/c/latin/", nil, 200, `action="/login"`)
	for range 5 {
		child.do("POST", "/login", url.Values{"name": {"lea"}, "password": {"nope-nope"}}, 403, "faux")
	}
	child.do("POST", "/login", url.Values{"name": {"lea"}, "password": {"motdepasse"}}, 403, "trop")

	// A password is typed twice; the page says when it changed.
	change := func(again string) url.Values {
		return url.Values{"old": {"motdepasse"}, "password": {"nouveaumdp1"}, "again": {again}}
	}
	admin.do("POST", "/account/password", change("autrechose1"), 403, "diffèrent")
	admin.do("POST", "/account/password", change("nouveaumdp1"), 200, "Mot de passe changé")

	// Another site cannot post a form.
	req, err := http.NewRequest("POST", admin.base+"/logout", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	res, err := admin.c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 403 {
		t.Fatal("cross-site post:", res.StatusCode)
	}
}

func TestBuilder(t *testing.T) {
	if _, err := exec.LookPath("typst"); err != nil {
		t.Skip("typst absent")
	}
	data := t.TempDir()
	s, visit := newTestSite(t, data)
	admin := visit()
	code, err := s.accounts.Store.Invite(true, nil)
	if err != nil {
		t.Fatal(err)
	}
	admin.do("POST", "/signup", signup("paul", code), 200)
	if err := s.builder.Create("grec", "Grec ancien", false); err != nil {
		t.Fatal(err)
	}
	if err := s.builder.Create("latin", "Latin", false); err == nil {
		t.Fatal("replaces a course")
	}
	admin.do("GET", "/admin/courses", nil, 200, "pas encore de leçons")
	admin.do("GET", "/admin/courses/grec", nil, 200, `ws-connect="/admin/chat/builder/grec/ws"`, "Vérification")
	// The check is there from the start; a course without a graph is not seen.
	admin.do("GET", "/admin/courses/grec/check", nil, 200, "graph.json")
	admin.do("GET", "/c/grec/", nil, 404)

	// What Claude would write: it is the course itself, with no publication.
	matiere := filepath.Join(data, "building", "grec", "matiere")
	for file, text := range map[string]string{
		"goals.json":        `{"goals":[{"title":"G0","detail":"d","theme":"T0","measure":"lessons","target":1},{"title":"G1","detail":"d","theme":"T1","measure":"lessons","target":2},{"title":"G2","detail":"d","theme":"T2","measure":"lessons","target":3},{"title":"G3","detail":"d","theme":"T0","measure":"lessons","target":4},{"title":"G4","detail":"d","theme":"T1","measure":"lessons","target":5},{"title":"G5","detail":"d","theme":"T2","measure":"lessons","target":6},{"title":"G6","detail":"d","theme":"T0","measure":"lessons","target":7},{"title":"G7","detail":"d","theme":"T1","measure":"lessons","target":8},{"title":"G8","detail":"d","theme":"T2","measure":"lessons","target":9},{"title":"G9","detail":"d","theme":"T0","measure":"lessons","target":10}]}`,
		"graph.json":        `{"nodes":[{"id":"alphabet","title":"L'alphabet","source":"01#Alphabet"}]}`,
		"cours/01-a.typ":    "#import \"/typ/template.typ\": *\n\n== Alphabet\n\nAlpha, bêta.\n",
		"decks/alphabet.md": "Première lettre ?\n**alpha**\n",
	} {
		if err := os.WriteFile(filepath.Join(matiere, file), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	admin.do("GET", "/admin/courses/grec/check", nil, 200, "Tout est bon")
	admin.do("GET", "/admin/courses/grec", nil, 200, `href="/c/grec/"`)
	admin.do("GET", "/", nil, 200, "Grec ancien", "Latin")
	admin.do("GET", "/c/grec/progress/alphabet", nil, 200, "L&#39;alphabet")
	admin.do("GET", "/c/grec/progress/alphabet/sheet", nil, 200, "Alpha")
	// Claude changes the course: once it has answered, the site reads it again.
	graph := `{"nodes":[{"id":"alphabet","title":"Les lettres","source":"01#Alphabet"}]}`
	if err := os.WriteFile(filepath.Join(matiere, "graph.json"), []byte(graph), 0o600); err != nil {
		t.Fatal(err)
	}
	s.forget("grec")
	admin.do("GET", "/c/grec/progress/alphabet", nil, 200, "Les lettres")
	// An existing course gets a place to be completed.
	admin.do("GET", "/admin/courses/latin", nil, 200, "builder/latin/ws")
}

func TestCheckLatin(t *testing.T) {
	if _, err := exec.LookPath("typst"); err != nil {
		t.Skip("typst absent")
	}
	if testing.Short() {
		t.Skip("compiles every passage")
	}
	var out strings.Builder
	if err := courseCommand([]string{"check", "testdata/latin"}, &out); err != nil {
		t.Fatal(out.String())
	}
}

func TestTuning(t *testing.T) {
	p := account.Default()
	if tn := tuning(p); tn.Retention != 0.90 || tn.WorkingSet != 4 || tn.Threshold != 0.7 || tn.Difficulty != "medium" || tn.MaxDays != 90 {
		t.Fatal(tn)
	}
	p.Rhythm, p.WorkingSet, p.Tolerance, p.Difficulty = "intense", 2, 60, "hard"
	if tn := tuning(p); tn.Retention != 0.95 || tn.WorkingSet != 2 || tn.Threshold != 0.6 || tn.Difficulty != "hard" {
		t.Fatal(tn)
	}
}

func TestPanicIsAPage(t *testing.T) {
	h := recovering(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("boom") }))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	body := rec.Body.String()
	if rec.Code != 500 || !strings.Contains(body, "Quelque chose s'est mal passé") || strings.Contains(body, "boom") {
		t.Fatal(rec.Code, body)
	}
}

func TestExpiredSessionInHTMX(t *testing.T) {
	_, visit := newTestSite(t, t.TempDir())
	b := visit()
	req, _ := http.NewRequest("POST", b.base+"/account/password", strings.NewReader(""))
	req.Header.Set("HX-Request", "true")
	res, err := b.c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 401 || res.Header.Get("HX-Redirect") != "/login" {
		t.Fatal(res.StatusCode, res.Header)
	}
}

func TestTourBeforeCourses(t *testing.T) {
	s, visit := newTestSite(t, t.TempDir())
	s.accounts.Onboarding = true
	b := visit()
	code, err := s.accounts.Store.Invite(false, []string{"latin"})
	if err != nil {
		t.Fatal(err)
	}
	b.do("POST", "/signup", signup("lea", code), 200, "Bonjour")
	b.do("GET", "/c/latin/", nil, 200, "Bonjour")
	b.do("POST", "/c/latin/progress/x/write", url.Values{}, 403)
}

func TestAdministeredAccounts(t *testing.T) {
	data := t.TempDir()
	s, visit := newTestSite(t, data)
	admin, lea, stranger := visit(), visit(), visit()
	invite := func(isAdmin bool) string {
		code, err := s.accounts.Store.Invite(isAdmin, []string{"latin"})
		if err != nil {
			t.Fatal(err)
		}
		return code
	}
	admin.do("POST", "/signup", signup("paul", invite(true)), 200)
	lea.do("POST", "/signup", signup("lea", invite(false)), 200)
	if err := os.MkdirAll(filepath.Join(data, "users", "lea", "latin"), 0o700); err != nil {
		t.Fatal(err)
	}

	// A link to choose a new password, made for one person.
	body := admin.do("POST", "/admin/reset", url.Values{"user": {"lea"}}, 200, "Lien pour lea")
	code := regexp.MustCompile(`/reset\?code=([0-9a-f]+)`).FindStringSubmatch(body)
	if code == nil {
		t.Fatal("no link:", body)
	}
	// A link not wanted any more is cancelled, as an invitation is.
	admin.do("GET", "/admin", nil, 200, "lien en attente")
	admin.do("POST", "/admin/reset/cancel", url.Values{"user": {"lea"}}, 200)
	stranger.do("GET", "/reset?code="+code[1], nil, 403, "ne marche plus")
	body = admin.do("POST", "/admin/reset", url.Values{"user": {"lea"}}, 200, "Lien pour lea")
	code = regexp.MustCompile(`/reset\?code=([0-9a-f]+)`).FindStringSubmatch(body)
	lea.do("POST", "/admin/reset", url.Values{"user": {"paul"}}, 403)
	lea.do("POST", "/admin/delete", url.Values{"user": {"paul"}, "confirm": {"paul"}}, 403)
	stranger.do("GET", "/reset?code="+code[1], nil, 200, "lea", "Nouveau mot de passe")
	stranger.do("GET", "/reset?code=nope", nil, 403, "ne marche plus")
	stranger.do("POST", "/reset", url.Values{"code": {code[1]}, "password": {"nouveau-mdp-1"}, "again": {"autre-chose-1"}}, 403, "diffèrent")
	stranger.do("POST", "/reset", url.Values{"code": {code[1]}, "password": {"nouveau-mdp-1"}, "again": {"nouveau-mdp-1"}}, 200, "Ton mot de passe est changé")
	stranger.do("POST", "/reset", url.Values{"code": {code[1]}, "password": {"nouveau-mdp-2"}, "again": {"nouveau-mdp-2"}}, 403, "ne marche plus")
	stranger.do("POST", "/login", url.Values{"name": {"lea"}, "password": {"nouveau-mdp-1"}}, 200)

	// Deleting needs the name typed again, never reaches oneself, and takes the data with it.
	admin.do("POST", "/admin/delete", url.Values{"user": {"lea"}}, 400, "retape son nom")
	admin.do("POST", "/admin/delete", url.Values{"user": {"paul"}, "confirm": {"paul"}}, 400, "propre compte")
	admin.do("POST", "/admin/delete", url.Values{"user": {"lea"}, "confirm": {"lea"}}, 200)
	if _, err := os.Stat(filepath.Join(data, "users", "lea")); err == nil {
		t.Fatal("the data of a deleted account is still there")
	}
	stranger.do("POST", "/login", url.Values{"name": {"lea"}, "password": {"nouveau-mdp-1"}}, 403, "faux")
}

func TestHealth(t *testing.T) {
	s, visit := newTestSite(t, t.TempDir())
	b := visit()
	b.do("GET", "/health", nil, 200, "ok")
	_ = s.accounts.Store.Close()
	b.do("GET", "/health", nil, 503)
}

func TestCardsNeedNoClaude(t *testing.T) {
	s, visit := newTestSite(t, t.TempDir())
	s.claude.Bin = "/nonexistent/claude"
	b := visit()
	code, err := s.accounts.Store.Invite(false, []string{"latin"})
	if err != nil {
		t.Fatal(err)
	}
	b.do("POST", "/signup", signup("lea", code), 200)
	b.do("GET", "/c/latin/cards", nil, 200)
	b.do("GET", "/c/latin/", nil, 200)
	b.do("GET", "/c/latin/cards/nothing", nil, 404)
}

func TestStatusPage(t *testing.T) {
	s, visit := newTestSite(t, t.TempDir())
	s.ollama = "http://127.0.0.1:1"
	b, other := visit(), visit()
	code, _ := s.accounts.Store.Invite(true, nil)
	b.do("POST", "/signup", signup("paul", code), 200)
	b.do("GET", "/admin/status", nil, 200, "Correcteur des cartes", "ne répond pas", "Dernière sauvegarde", "Espace disque")
	b.do("POST", "/admin/backup", url.Values{}, 200)
	code, _ = s.accounts.Store.Invite(false, nil)
	other.do("POST", "/signup", signup("lea", code), 200)
	other.do("GET", "/admin/status", nil, 403)
	other.do("POST", "/admin/backup", url.Values{}, 403)
}

func TestPrivacyPage(t *testing.T) {
	s, visit := newTestSite(t, t.TempDir())
	b := visit()
	b.do("GET", "/vie-privee", nil, 200, "Anthropic", "Demande-lui")
	code, _ := s.accounts.Store.Invite(true, nil)
	b.do("POST", "/signup", signup("paul", code), 200)
	b.do("POST", "/account/email", url.Values{"email": {"pas une adresse"}}, 403, "pas valide")
	b.do("POST", "/account/email", url.Values{"email": {"paul@example.org"}}, 200, "Adresse enregistrée")
	b.do("GET", "/vie-privee", nil, 200, " (at) ", " (dot) ", "écris-lui")
	if body := b.do("GET", "/vie-privee", nil, 200); strings.Contains(body, "paul@example.org") || strings.Contains(body, "mailto:") {
		t.Fatal("the address is written whole")
	}
}

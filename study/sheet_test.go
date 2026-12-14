package study

import (
	"digital-aristotle/web"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func needTypst(t *testing.T) {
	if _, err := exec.LookPath("typst"); err != nil {
		t.Skip("typst is not installed")
	}
}

// Every node of the course must compile, without typst dropping any content.
func TestSheets(t *testing.T) {
	needTypst(t)
	p, err := Open("../courses/latin", filepath.Join(t.TempDir(), "p.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	for _, n := range p.Graph.Nodes {
		file, source, err := p.document(n.ID)
		if err != nil {
			t.Fatal(n.ID, err)
		}
		out, warnings, err := p.compile(t.Context(), file, source, "html")
		if err != nil || len(body(out)) < 200 {
			t.Fatalf("%s: %d bytes, %v", n.ID, len(out), err)
		}
		for _, line := range lost(warnings) {
			t.Errorf("%s: %s", n.ID, line)
		}
	}
	html, err := p.Sheet(t.Context(), "prononciation-accent")
	if err != nil || !strings.Contains(html, "<table>") || !strings.Contains(html, "somme") {
		t.Errorf("the paradigms of a sheet are lost: %v %s", err, html)
	}
	if !strings.Contains(html, `class="sect" data-ref="1"`) || !strings.Contains(html, `<div data-ref="1">`) || !strings.Contains(html, "Écriture") {
		t.Errorf("a reference to the book has no text: %s", html)
	}
	for _, id := range []string{"prononciation-accent", "conjugaison-1-actif"} {
		if pdf, err := p.SheetPDF(t.Context(), id); err != nil || !strings.HasPrefix(string(pdf), "%PDF") {
			t.Errorf("%s: %v", id, err)
		}
	}
}

func TestSheetDraft(t *testing.T) {
	needTypst(t)
	dir := tempCourse(t)
	template, err := os.ReadFile("../courses/latin/typ/template.typ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "typ"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "typ", "template.typ"), template, 0o600); err != nil {
		t.Fatal(err)
	}
	p, err := Open(dir, filepath.Join(t.TempDir(), "p.db"), func(string) (Deck, error) { return Deck{}, nil })
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	good := templateImport + "\n#show: report.with(title: [T])\n#regle[Une règle importante.]\n"
	for _, bad := range []string{
		"#regle[sans import]",
		good + "#read(\"/graph.json\")",
		good + "#link(\"javascript:alert(1)\")[x]",
		good + "#import \"@preview/x:1.0.0\": *",
		good + "#inconnu()",
	} {
		if _, problems := p.CheckSheet(t.Context(), bad); len(problems) == 0 {
			t.Errorf("accepted: %s", bad)
		}
	}

	w := NewWriter(p, &fakeClaude{answers: []string{good}}, "decks", "fiches", t.TempDir(), t.TempDir())
	mux := http.NewServeMux()
	Mount(mux, p, w)
	call := func(method, path string, status int, want string) {
		t.Helper()
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(method, path, nil)
		mux.ServeHTTP(rec, req.WithContext(web.With(req.Context(), "", "a", "admin", true)))
		w.wait.Wait()
		if rec.Code != status || !strings.Contains(rec.Body.String(), want) {
			t.Fatalf("%s %s: %d %s", method, path, rec.Code, rec.Body)
		}
	}
	call("GET", "/progress/a/sheet", 200, "Faire écrire la fiche")
	call("POST", "/progress/a/sheet/write", 303, "")
	call("GET", "/progress/a/sheet", 200, "Approuver")
	if written, _ := p.HasSheet("a"); written {
		t.Fatal("a draft counts before approval")
	}
	call("POST", "/progress/a/sheet/approve", 303, "")
	call("GET", "/progress/a/sheet", 200, "Une règle importante.")
	// Reading a sheet is remembered: this one is a single part, and it was shown.
	if r, err := p.Reading("a"); err != nil || !r.Done() || r.Percent() != 100 {
		t.Errorf("reading after the sheet was shown: %+v %v", r, err)
	}
	// Beside the tutor, only the sheet is sent, not a page.
	call("GET", "/progress/a/sheet?fragment=1", 200, "Une règle importante.")
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/progress/a/sheet?fragment=1", nil)
	mux.ServeHTTP(rec, req.WithContext(web.With(req.Context(), "", "a", "admin", true)))
	if body := rec.Body.String(); strings.Contains(body, "<html") || strings.Contains(body, "Tuteur</a>") || !strings.Contains(body, `<article class="sheet`) {
		t.Errorf("a fragment is the article alone: %s", body)
	}
	call("POST", "/progress/a/sheet/write", 409, "already has a sheet")
}

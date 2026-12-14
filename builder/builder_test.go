package builder

import (
	"bytes"
	"context"
	"errors"
	"mime/multipart"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"digital-aristotle/claude"
)

// nobody is a Claude that is never asked.
type nobody struct{}

func (nobody) Ask(context.Context, claude.Request, func(string)) (claude.Reply, error) {
	return claude.Reply{}, errors.New("not asked")
}

// stubTypst is a typst that compiles anything to a page.
func stubTypst(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "typst")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\ncat >/dev/null\necho '<html><body><p>ok</p></body></html>'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin
}

func newService(t *testing.T) (*Service, *[]string) {
	t.Helper()
	root := t.TempDir()
	var published []string
	s, err := New(Config{Claude: nobody{}, Courses: filepath.Join(root, "courses"), Dir: filepath.Join(root, "building"),
		Chats: filepath.Join(root, "chats"), Instructions: "x", Template: []byte("// template\n"),
		Exe: "/bin/true", Typst: stubTypst(t), Published: func(c string) { published = append(published, c) }})
	if err != nil {
		t.Fatal(err)
	}
	return s, &published
}

// write is what Claude would do in matiere: a graph, a book chapter, a deck.
func write(t *testing.T, s *Service, name string) {
	t.Helper()
	dir, err := s.workdir(name)
	if err != nil {
		t.Fatal(err)
	}
	matiere := filepath.Join(dir, "matiere")
	for file, content := range map[string]string{
		"goals.json":         `{"goals":[{"title":"G0","detail":"d","theme":"T0","measure":"lessons","target":1},{"title":"G1","detail":"d","theme":"T1","measure":"lessons","target":2},{"title":"G2","detail":"d","theme":"T2","measure":"lessons","target":3},{"title":"G3","detail":"d","theme":"T0","measure":"lessons","target":4},{"title":"G4","detail":"d","theme":"T1","measure":"lessons","target":5},{"title":"G5","detail":"d","theme":"T2","measure":"lessons","target":6},{"title":"G6","detail":"d","theme":"T0","measure":"lessons","target":7},{"title":"G7","detail":"d","theme":"T1","measure":"lessons","target":8},{"title":"G8","detail":"d","theme":"T2","measure":"lessons","target":9},{"title":"G9","detail":"d","theme":"T0","measure":"lessons","target":10}]}`,
		"graph.json":         `{"nodes":[{"id":"salut","title":"Saluer","source":"01-intro:1-2","requires":[]}]}`,
		"cours/01-intro.typ": "= Introduction\n\n#sect(1) Buongiorno.\n\n#sect(2) Buonasera.\n",
		"decks/salut.md":     "Comment dit-on bonjour ?\nBuon**giorno**\n",
	} {
		path := filepath.Join(matiere, file)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestCreate(t *testing.T) {
	s, _ := newService(t)
	for _, bad := range []string{"", "Italien", "ita lien", "../x", strings.Repeat("a", 33)} {
		if err := s.Create(bad, "T"); !errors.Is(err, ErrRefused) {
			t.Errorf("name %q accepted: %v", bad, err)
		}
	}
	if err := s.Create("italien", " "); !errors.Is(err, ErrRefused) {
		t.Error("no title accepted")
	}
	if err := s.Create("italien", "Italien"); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"TODO.md", "matiere/course.json", "matiere/typ/template.typ", "sources", "matiere/cours", "matiere/decks"} {
		if _, err := os.Stat(filepath.Join(s.Dir, "italien", f)); err != nil {
			t.Error("missing", f)
		}
	}
	if err := s.Create("italien", "Italien"); !errors.Is(err, ErrRefused) {
		t.Error("created twice:", err)
	}
	// Listed before the courses directory even exists.
	got, err := s.list()
	if err != nil || len(got) != 1 || got[0].Name != "italien" || got[0].Published {
		t.Fatal(got, err)
	}
}

func upload(t *testing.T, names ...string) []*multipart.FileHeader {
	t.Helper()
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	for _, n := range names {
		part, err := w.CreateFormFile("sources", n)
		if err != nil {
			t.Fatal(err)
		}
		part.Write([]byte("contenu"))
	}
	w.Close()
	req := httptest.NewRequest("POST", "/", &body)
	req.Header.Set("Content-Type", w.FormDataContentType())
	if err := req.ParseMultipartForm(1 << 20); err != nil {
		t.Fatal(err)
	}
	return req.MultipartForm.File["sources"]
}

func TestSources(t *testing.T) {
	s, _ := newService(t)
	if err := s.Create("italien", "Italien"); err != nil {
		t.Fatal(err)
	}
	if err := s.AddSources("italien", nil); !errors.Is(err, ErrRefused) {
		t.Error("no file accepted")
	}
	if err := s.AddSources("italien", upload(t, "livre.pdf")); err != nil {
		t.Fatal(err)
	}
	if err := s.AddSources("italien", upload(t, "livre.pdf")); !errors.Is(err, ErrRefused) {
		t.Error("replaced a source:", err)
	}
	if err := s.AddSources("italien", upload(t, ".hidden")); !errors.Is(err, ErrRefused) {
		t.Error("hidden file accepted")
	}
	// A path in the name is cut: the file lands in sources, never above.
	if err := s.AddSources("italien", upload(t, "../../evil.txt")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(s.Dir, "italien", "sources", "evil.txt")); err != nil {
		t.Error("kept outside the sources:", err)
	}
	if _, err := os.Stat(filepath.Join(s.Dir, "evil.txt")); err == nil {
		t.Error("escaped the sources")
	}
	if files := s.sources("italien"); len(files) != 2 {
		t.Error(files)
	}
	if err := s.AddSources("nope", upload(t, "a.pdf")); err == nil {
		t.Error("unknown course accepted")
	}
}

func TestCheckAndPublish(t *testing.T) {
	s, published := newService(t)
	if err := s.Create("italien", "Italien"); err != nil {
		t.Fatal(err)
	}
	// Nothing written yet: the graph is missing, nothing is published.
	if err := s.Publish(t.Context(), "italien"); !errors.Is(err, ErrRefused) {
		t.Fatal("published an empty course:", err)
	}
	write(t, s, "italien")
	report, err := s.Check(t.Context(), "italien")
	if err != nil || len(report.Problems) > 0 || report.Nodes != 1 || report.Decks != 1 {
		t.Fatalf("%+v %v", report, err)
	}
	if len(report.NoSheet) != 1 {
		t.Error("the lesson has no sheet yet:", report.NoSheet)
	}
	// A graph that points at nothing is refused.
	dir, _ := s.workdir("italien")
	os.WriteFile(filepath.Join(dir, "matiere", "graph.json"), []byte(`{"nodes":[{"id":"salut","title":"S","source":"99-rien:1-2","requires":[]}]}`), 0o644)
	if report, _ := s.Check(t.Context(), "italien"); len(report.Problems) == 0 {
		t.Fatal("a broken source passes")
	}
	if err := s.Publish(t.Context(), "italien"); !errors.Is(err, ErrRefused) || s.published("italien") {
		t.Fatal("published a broken course:", err)
	}
	write(t, s, "italien")
	if err := s.Publish(t.Context(), "italien"); err != nil {
		t.Fatal(err)
	}
	if !s.published("italien") || len(*published) != 1 || (*published)[0] != "italien" {
		t.Fatal("not published:", *published)
	}
	if _, err := os.Stat(filepath.Join(s.Courses, "italien.publication")); err == nil {
		t.Error("left a half copy beside")
	}
	// The draft is now the course itself: a change made by Claude is seen, and read again.
	if st, err := os.Lstat(filepath.Join(dir, "matiere")); err != nil || st.Mode()&os.ModeSymlink == 0 {
		t.Error("matiere is not a link to the course:", err)
	}
	if err := s.Publish(t.Context(), "italien"); err != nil || len(*published) != 2 {
		t.Fatal("reading again:", err, *published)
	}
	if got, _ := s.list(); len(got) != 1 || !got[0].Published {
		t.Error(got)
	}
	// A cancelled check says so, and does not pass.
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if report, _ := s.Check(ctx, "italien"); len(report.Problems) == 0 {
		t.Error("an interrupted check passed")
	}
}

func TestSystemNamesTheCheck(t *testing.T) {
	s, _ := newService(t)
	text, err := s.system("italien")
	if err != nil || !strings.Contains(text, "course check -typst '"+s.Typst+"' matiere") {
		t.Fatal(text, err)
	}
}

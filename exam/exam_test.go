package exam

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"math"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"digital-aristotle/claude"
	"digital-aristotle/study"
	"digital-aristotle/verify"
)

const node = "prononciation-accent"

// paper has two pages.
const paper = `#import "/typ/template.typ": *

#show: examen.with(title: [Essai], duree: "10 min", total: 20, noeuds: "prononciation-accent")

#exo("Exercice 1 : la prononciation", 20, noeud: "prononciation-accent")[
  #qa(5, lines: 6)[Où tombe l'accent dans un mot de deux syllabes ?][Sur la première.]
  #qa(5, lines: 12)[Qu'est-ce qu'une diphtongue ? Donne deux exemples.][Deux voyelles : ae, oe.]
  #qa(10, lines: 20)[Découpe et accentue #lat[amicus].][a-mi-cus, accent sur mi.]
]
`

type fake struct {
	answers []string
	prompts []string
}

func (f *fake) Ask(_ context.Context, req claude.Request, _ func(string)) (claude.Reply, error) {
	f.prompts = append(f.prompts, req.Prompt)
	if len(f.answers) == 0 {
		return claude.Reply{}, errors.New("nothing to say")
	}
	text := f.answers[0]
	f.answers = f.answers[1:]
	return claude.Reply{Text: text, SessionID: "s"}, nil
}

func open(t *testing.T, claude *fake) (*Service, *study.Progress, *time.Time) {
	t.Helper()
	if _, err := exec.LookPath("typst"); err != nil {
		t.Skip("typst is not installed")
	}
	data := t.TempDir()
	progress, err := study.Open("../testdata/latin", filepath.Join(data, "progress.db"), func(string) (study.Deck, error) {
		return study.Deck{Exists: true, Validated: true}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	s, err := Open(Config{Progress: progress, Claude: claude, Database: filepath.Join(data, "progress.db"),
		Dir: filepath.Join(data, "exams"), Work: data, Known: func() ([]string, error) { return []string{"rosa = rose"}, nil }})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)
	s.now = func() time.Time { return now }
	t.Cleanup(func() { _ = s.Close(); _ = progress.Close() })
	return s, progress, &now
}

func master(t *testing.T, p *study.Progress, id string) {
	t.Helper()
	var skills []study.Skill
	for _, name := range []string{"a", "b", "c", "d"} {
		skills = append(skills, study.Skill{Name: name, Level: 5, Evidence: "x"})
	}
	yes := true
	if _, err := p.Save(id, study.Update{Skills: skills, Mastered: &yes}); err != nil {
		t.Fatal(err)
	}
}

// photo turns a flat page into what a phone would take of it: smaller, tilted,
// in perspective, unevenly lit and noisy, then turned by quarters.
func photo(t *testing.T, page *image.Gray, turns int) []byte {
	t.Helper()
	w, h := float64(page.Rect.Dx()), float64(page.Rect.Dy())
	const W, H = 1500, 2000
	corners := [4]point{{150, 130}, {1330, 190}, {90, 1850}, {1420, 1780}}
	back, err := homography(corners, [4]point{{0, 0}, {w, 0}, {0, h}, {w, h}})
	if err != nil {
		t.Fatal(err)
	}
	out := image.NewGray(image.Rect(0, 0, W, H))
	for y := range H {
		for x := range W {
			X, Y := float64(x), float64(y)
			den := back[6]*X + back[7]*Y + 1
			u, v := (back[0]*X+back[1]*Y+back[2])/den, (back[3]*X+back[4]*Y+back[5])/den
			value := 90.0 // the table
			if u >= 0 && v >= 0 && u < w-1 && v < h-1 {
				value = float64(page.GrayAt(int(u), int(v)).Y)
			}
			value = value*(0.55+0.4*X/W) + rand.Float64()*12
			out.SetGray(x, y, color.Gray{uint8(math.Min(255, value))})
		}
	}
	for range turns {
		r := image.NewGray(image.Rect(0, 0, out.Rect.Dy(), out.Rect.Dx()))
		for y := range out.Rect.Dy() {
			for x := range out.Rect.Dx() {
				r.SetGray(out.Rect.Dy()-1-y, x, out.GrayAt(x, y))
			}
		}
		out = r
	}
	var b bytes.Buffer
	if err := jpeg.Encode(&b, out, &jpeg.Options{Quality: 75}); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestExam(t *testing.T) {
	claude := &fake{answers: []string{
		"#import \"/typ/template.typ\": *\n#read(\"x\")",
		"```typst\n" + paper + "```",
	}}
	s, progress, now := open(t, claude)
	if situation, err := s.Situation(); err != nil || situation.Proposal != nil || situation.Need != miniFrom {
		t.Fatal(situation, err)
	}
	if _, err := s.Create(plan(Mini, []string{node})); !errors.Is(err, study.ErrRefused) {
		t.Fatal("examined a node never studied:", err)
	}
	master(t, progress, node)
	situation, err := s.Situation()
	if err != nil || situation.Due || situation.Proposal.Kind != Mini || situation.Proposal.Minutes != 10 {
		t.Fatal(situation, err)
	}
	if situation.Need != miniFrom-1 { // one lesson worked on, never examined
		t.Errorf("lessons still needed: %d", situation.Need)
	}
	id, err := s.Create(*situation.Proposal)
	if err != nil {
		t.Fatal(err)
	}
	s.wait.Wait()
	e, err := s.Get(id)
	if err != nil || e.Status != Ready {
		t.Fatal(e.Status, e.Error, err)
	}
	if !strings.Contains(claude.prompts[0], "rosa = rose") || !strings.Contains(claude.prompts[1], "refusé") {
		t.Error(claude.prompts)
	}

	mux := http.NewServeMux()
	s.Mount(mux)
	get := func(path string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		return rec
	}
	if get("/exams/"+id+"/correction.pdf").Code != http.StatusForbidden || get("/exams/"+id+"/subject.pdf").Code != http.StatusOK {
		t.Fatal("what is served before the sitting")
	}
	if _, err := s.Add(id, strings.NewReader("")); !errors.Is(err, study.ErrRefused) {
		t.Fatal("a copy before the clock:", err)
	}

	if err := s.Begin(id); err != nil {
		t.Fatal(err)
	}
	if err := s.Discard(id); !errors.Is(err, study.ErrRefused) {
		t.Fatal("discarded a sitting:", err)
	}
	if body := get("/exams/" + id).Body.String(); !strings.Contains(body, "data-deadline") {
		t.Fatal(body)
	}
	*now = now.Add(12*time.Minute + time.Second)

	refs, err := filepath.Glob(s.path(id, "ref-*.png"))
	if err != nil || len(refs) != 2 {
		t.Fatal("pages", refs, err)
	}
	// Print the pages at the resolution of a scan, with ink in the first box.
	source, err := os.ReadFile(s.path(id, "subject.typ"))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := progress.Run(t.Context(), string(source), "compile", "--root", ".", "--format", "png", "--ppi", "200", "-", s.path(id, "print-{p}.png")); err != nil {
		t.Fatal(err)
	}
	// Sent in the wrong order, upside down and sideways.
	for _, send := range []struct{ page, turns int }{{2, 2}, {1, 1}, {1, 0}, {2, 3}} {
		printed, err := loadFile(s.path(id, "print-"+string(rune('0'+send.page))+".png"))
		if err != nil {
			t.Fatal(err)
		}
		got, err := s.Add(id, bytes.NewReader(photo(t, printed, send.turns)))
		if err != nil || got != send.page {
			t.Fatalf("page %d turned %d: recognised as %d, %v", send.page, send.turns, got, err)
		}
		// Flattened, it lies on the page printed.
		flat, err := loadFile(s.pageFile(id, got))
		if err != nil {
			t.Fatal(err)
		}
		found, err := marks(flat)
		if err != nil {
			t.Fatal(err)
		}
		inset := markInset * scanDPI / 72
		if math.Hypot(found[0].x-inset, found[0].y-inset) > 6 || math.Hypot(found[3].x-float64(flat.Rect.Dx())+inset, found[3].y-float64(flat.Rect.Dy())+inset) > 6 {
			t.Errorf("marks at %v", found)
		}
	}
	e, _ = s.Get(id)
	if e.Status != Stopped || e.Penalty != 3 {
		t.Fatal("clock", e.Status, e.Penalty)
	}

	claude.answers = []string{
		`{"questions":[{"n":1,"points":6},{"n":2,"points":0},{"n":3,"points":0}]}`,
		"Voici : " + `{"questions":[{"n":1,"points":5,"read":"première","comment":"juste"},{"n":2,"points":1},{"n":3,"points":2}],"notes":"diphtongues"}`,
	}
	if err := s.Grade(id, false); err != nil {
		t.Fatal(err)
	}
	s.wait.Wait()
	e, _ = s.Get(id)
	if e.Status != Graded || e.Score != (Score{5, 20}) || e.ByNode[node] != (Score{8, 20}) {
		t.Fatalf("%+v", e)
	}
	last := claude.prompts[len(claude.prompts)-2]
	if !strings.Contains(last, "answers/01-1.jpg") || !strings.Contains(last, "answers/03-1.jpg") {
		t.Error(last)
	}
	v, err := progress.Show(node)
	if err != nil || v.State.Mastered || v.State.Skills[0].Level != 3 || !strings.Contains(v.State.Notes, "40 %") {
		t.Fatal("not reopened:", v.State, err)
	}
	if lines, err := s.Lines(node); err != nil || len(lines) != 1 {
		t.Fatal(lines, err)
	}
	for path, want := range map[string]string{"/exams/" + id: "5 / 5", "/exams": "5 / 20", "/profile": "1 examen"} {
		if body := get(path).Body.String(); !strings.Contains(body, want) {
			t.Errorf("%s without %q:\n%s", path, want, body)
		}
	}
	if get("/exams/"+id+"/correction.pdf").Code != http.StatusOK {
		t.Error("correction not served")
	}
}

// A scanner is a scanimage: here a script that gives the file it is told to.
func TestScan(t *testing.T) {
	claude := &fake{answers: []string{paper}}
	s, progress, _ := open(t, claude)
	master(t, progress, node)
	id, err := s.Create(plan(Mini, []string{node}))
	if err != nil {
		t.Fatal(err)
	}
	s.wait.Wait()
	if err := s.Begin(id); err != nil {
		t.Fatal(err)
	}
	if _, _, err := progress.Run(t.Context(), paper, "compile", "--root", ".", "--format", "png", "--ppi", "200", "-", s.path(id, "print-{p}.png")); err != nil {
		t.Fatal(err)
	}
	page, err := loadFile(s.path(id, "print-1.png"))
	if err != nil {
		t.Fatal(err)
	}
	sheet := filepath.Join(t.TempDir(), "sheet.jpg")
	if err := os.WriteFile(sheet, photo(t, page, 0), 0o600); err != nil {
		t.Fatal(err)
	}
	s.Scanner = filepath.Join(t.TempDir(), "scanimage")
	script := "#!/bin/sh\nif [ \"$1\" = -f ]; then echo 'escl:test'; exit; fi\nfor out; do :; done\ncat '" + sheet + "' > \"$out\"\n"
	if err := os.WriteFile(s.Scanner, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	if n, err := s.Scan(t.Context(), id); err != nil || n != 1 || !s.CanScan() {
		t.Fatal(n, err)
	}
	if err := s.Grade(id, false); !errors.Is(err, study.ErrRefused) {
		t.Fatal("graded with a page missing:", err)
	}
}

// A box broken over two pages keeps its lines whole on each side.
func TestParts(t *testing.T) {
	const line = 0.6 / 2.54 * 72
	p := Box{Page: 1, Y: 712.34, H: 5 * line}.parts()
	if len(p) != 2 || math.Abs(p[0].y1-p[0].y0-2*line) > 0.1 || p[1].page != 2 || math.Abs(p[1].y1-p[1].y0-3*line) > 0.1 {
		t.Errorf("%+v", p)
	}
}

// TestVerifiedCorrections: the corrections a subject marks with <verif> are found again by the
// verifier before the exam is kept.
func TestVerifiedCorrections(t *testing.T) {
	s, _, _ := open(t, &fake{})
	v := verify.Checker{Python: verify.Find(cmp.Or(os.Getenv("MATH_PYTHON"), "python3")), Dir: t.TempDir()}
	if err := verify.Install(v.Dir); err != nil {
		t.Fatal(err)
	}
	if ok, why := v.Available(t.Context()); !ok {
		t.Skip("pas de vérificateur : " + why)
	}
	s.Verify = &v
	good := paper + `#metadata((question: 1, exercice: (kind: "value", data: (expr: "2+2"), answer: "4"))) <verif>` + "\n"
	checked, problems := s.verifyCorrections(t.Context(), good, 3)
	if problems != nil || len(checked) != 1 || checked[0].Question != 1 {
		t.Fatal(checked, problems)
	}
	bad := paper + `#metadata((question: 2, exercice: (kind: "solve", vars: (x: "R"), data: (equation: "x^2 = 4"), answer: "{2}"))) <verif>
#metadata((question: 9, exercice: (kind: "value", data: (expr: "1"), answer: "1"))) <verif>
`
	_, problems = s.verifyCorrections(t.Context(), bad, 3)
	if len(problems) != 2 || !strings.Contains(problems[0], "question 2 : corrigé refusé") || !strings.Contains(problems[1], "question 9") {
		t.Fatal(problems)
	}
	// The grader's reading is judged again: a disagreement is said, the mark kept.
	notes := s.crossCheck(t.Context(), checked, []Mark{{N: 1, Points: 5, Max: 5, Read: "5"}, {N: 2}, {N: 3}}, "")
	if !strings.Contains(notes, "Question 1") {
		t.Fatal(notes)
	}
	if notes := s.crossCheck(t.Context(), checked, []Mark{{N: 1, Points: 5, Max: 5, Read: "4"}, {N: 2}, {N: 3}}, "bien"); notes != "bien" {
		t.Fatal(notes)
	}
}

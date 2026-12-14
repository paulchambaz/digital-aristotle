package study

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"digital-aristotle/web"
)

func TestGaps(t *testing.T) {
	views := []View{
		{Node: Node{ID: "a", Title: "Alpha"}, Status: Mastered, Due: true},
		{Node: Node{ID: "b", Title: "Bêta"}, Status: Learning, State: State{
			Sessions: 2,
			Notes:    "## En attente\n- lacune : confond i et ī (2024-05-01)\n- lacune : confond i et ī (2024-05-01)\nautre chose",
			Skills:   []Skill{{Name: "Quantité", Level: 1}, {Name: "Accent", Level: 4}},
		}},
		{Node: Node{ID: "c", Title: "Gamma"}, Status: Learning, State: State{
			Sessions: 1, // a first session: low levels are only where one starts
			Skills:   []Skill{{Name: "Neuf", Level: 0}},
		}},
	}
	got := Gaps(views, []string{"b"})
	want := []struct{ id, kind string }{{"a", GapDue}, {"b", GapExam}, {"b", GapNoted}, {"b", GapWeak}}
	if len(got) != len(want) {
		t.Fatalf("gaps: %+v", got)
	}
	for i, w := range want {
		if got[i].Node.ID != w.id || got[i].Kind != w.kind {
			t.Errorf("gap %d: %s %s, want %s %s", i, got[i].Node.ID, got[i].Kind, w.id, w.kind)
		}
	}
	if got[2].Detail != "confond i et ī (2024-05-01)" {
		t.Errorf("a noted gap keeps its words, once: %q", got[2].Detail)
	}
	if got[3].Detail != "Quantité" {
		t.Errorf("fragile skill: %q", got[3].Detail)
	}
	if len(Gaps(nil, nil)) != 0 {
		t.Error("nothing to say without lessons")
	}
}

func TestGroupMilestones(t *testing.T) {
	list := []Milestone{
		{"Un", "", 1, 1, "Leçons"}, {"Dix", "", 3, 10, "Leçons"}, {"Tout", "", 3, 67, "Leçons"},
		{"Cent", "", 25, 100, "Vocabulaire"},
		{"Copie", "", 1, 1, "Examens"},
	}
	groups := GroupMilestones(list)
	if len(groups) != 3 || groups[0].Theme != "Leçons" || groups[1].Theme != "Vocabulaire" {
		t.Fatalf("groups: %+v", groups)
	}
	if g := groups[0]; g.Done != 1 || g.Next == nil || g.Next.Title != "Dix" || len(g.All) != 3 {
		t.Errorf("the next step is the first not reached: %+v", g)
	}
	if groups[2].Next != nil || groups[2].Done != 1 {
		t.Errorf("a theme with everything reached has nothing next: %+v", groups[2])
	}
}

func TestProgressViews(t *testing.T) {
	p, err := Open(tempCourse(t), filepath.Join(t.TempDir(), "p.db"), func(string) (Deck, error) { return Deck{}, nil })
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	mux := http.NewServeMux()
	Mount(mux, p, nil)
	get := func(path string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest("GET", path, nil)
		mux.ServeHTTP(rec, req.WithContext(web.With(req.Context(), "", "latin", "admin", true)))
		return rec
	}
	for path, want := range map[string]string{
		"/progress":              "data-sky",             // the map comes first
		"/progress?vue=stats":    "Régularité",           // then the figures
		"/progress?vue=lacunes":  "Aucune lacune connue", // and what is fragile
		"/progress?vue=nimporte": "data-sky",             // an unknown view is the map
	} {
		if rec := get(path); rec.Code != 200 || !strings.Contains(rec.Body.String(), want) {
			t.Errorf("%s: %d, want %q", path, rec.Code, want)
		}
	}
	if rec := get("/map"); rec.Code != 303 || rec.Header().Get("Location") != "/progress" {
		t.Errorf("the map is the first view of Progrès: %d %s", rec.Code, rec.Header().Get("Location"))
	}
}

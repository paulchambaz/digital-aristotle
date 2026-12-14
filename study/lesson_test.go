package study

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"

	"digital-aristotle/web"
)

func renderLesson(t *testing.T, d nodePageData, admin bool) string {
	t.Helper()
	if d.State.Key == "" {
		d.State = stateOf(d.View, d.Closed)
	}
	d.Notes = ParseNotes(d.View.State.Notes)
	var b strings.Builder
	ctx := web.At(web.With(context.Background(), "/c/x", "x", "u", admin), "/c/x/progress/"+d.View.Node.ID)
	if err := nodePage(d).Render(ctx, &b); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func someSkills(levels ...int) []Skill {
	var out []Skill
	for i, l := range levels {
		out = append(out, Skill{Name: "Compétence " + itoa(i+1), Level: l, Evidence: "preuve " + itoa(i+1), Checked: time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC)})
	}
	return out
}

func TestLessonPage(t *testing.T) {
	node := Node{ID: "a", Title: "Alpha"}
	tile := templ.Raw(`<a class="dtile new" href="/c/x/cards/a">Paquet</a>`)
	cases := map[string]struct {
		d        nodePageData
		hero     string
		inert    bool   // the main button cannot be pressed
		contains string // a word of the page
	}{
		"locked": {nodePageData{View: View{Node: node, Status: Locked, Missing: []string{"p"}}, Requires: []Node{{ID: "p", Title: "Prérequis"}}}, "l-locked", true, "Commencer par « Prérequis »"},
		"gated":  {nodePageData{View: View{Node: node, Status: Available}, Closed: true}, "l-gated", true, "Faire les cartes"},
		"new":    {nodePageData{View: View{Node: node, Status: Available}, Tile: tile}, "l-available", false, "Lire la fiche"},
		"learning": {nodePageData{View: View{Node: node, Status: Learning, State: State{Skills: someSkills(2, 3, 1, 4), Updated: time.Now()}}, Closed: true, Tile: tile},
			"l-learning", false, "Travailler avec le tuteur"},
		"due":      {nodePageData{View: View{Node: node, Status: Mastered, Due: true, State: State{Skills: someSkills(4, 4, 4, 4), Mastered: true, Updated: time.Now()}}}, "l-due", false, "Réviser avec le tuteur"},
		"mastered": {nodePageData{View: View{Node: node, Status: Mastered, State: State{Skills: someSkills(4, 5, 4, 4), Mastered: true, Updated: time.Now()}}}, "l-mastered", false, "Relire la fiche"},
	}
	for name, c := range cases {
		body := renderLesson(t, c.d, false)
		if !strings.Contains(body, `class="lessonhero `+c.hero+`"`) {
			t.Errorf("%s: the block is of its state %s", name, c.hero)
		}
		if got := strings.Contains(body, `class="cta" disabled`); got != c.inert {
			t.Errorf("%s: main button inert is %v, want %v", name, got, c.inert)
		}
		if !strings.Contains(body, c.contains) {
			t.Errorf("%s: no %q", name, c.contains)
		}
		// Whatever the state, the sheet is one click away: a link to it, in the block at the top.
		top := body[:strings.Index(body, `aria-label="En chiffres"`)]
		if !strings.Contains(top, `href="/c/x/progress/a/sheet`) {
			t.Errorf("%s: the way to the sheet is at the top of the page", name)
		}
	}

	// Where reading stopped.
	d := cases["learning"].d
	d.Written = true
	d.Reading = Reading{Read: map[int]bool{1: true, 2: true}, Total: 5}
	body := renderLesson(t, d, false)
	if !strings.Contains(body, "Reprendre la fiche · partie 3 sur 5") || !strings.Contains(body, `href="/c/x/progress/a/sheet?partie=3"`) {
		t.Error("the sheet is taken up where it was left")
	}
	d.Reading = Reading{Read: map[int]bool{1: true, 2: true, 3: true, 4: true, 5: true}, Total: 5}
	if body = renderLesson(t, d, false); !strings.Contains(body, "Relire la fiche") || !strings.Contains(body, "Fiche lue en entier") {
		t.Error("a sheet read in full is read again")
	}

	// The radar and the cards of the page of the lessons, as in the list of decks.
	body = renderLesson(t, cases["learning"].d, false)
	for _, want := range []string{`class="radar`, `class="dtile new"`, "objectif : 4 sur 5", "1 sur 4", "Compétence 1"} {
		if !strings.Contains(body, want) {
			t.Errorf("a lesson being learnt: no %q", want)
		}
	}
	if body = renderLesson(t, nodePageData{View: View{Node: node, Status: Available}}, false); strings.Contains(body, `class="radar`) || !strings.Contains(body, "Pas encore évaluées") || !strings.Contains(body, "Pas encore de cartes") {
		t.Error("a lesson not begun: no radar, and it says so")
	}
	// Two skills only: no radar, the list is enough.
	if body = renderLesson(t, nodePageData{View: View{Node: node, Status: Learning, State: State{Skills: someSkills(1, 2), Updated: time.Now()}}}, false); strings.Contains(body, `class="radar`) {
		t.Error("a radar needs three skills")
	}

	// Skills the tutor never looked at are folded away, and the trend shows.
	sk := append(someSkills(0, 3), Skill{Name: "Neuve", Level: 0, Evidence: "pas encore évalué"})
	hist := []Point{{Skills: []Skill{{Name: "Compétence 2", Level: 1}}}, {Skills: []Skill{{Name: "Compétence 2", Level: 3}}}}
	body = renderLesson(t, nodePageData{View: View{Node: node, Status: Learning, State: State{Skills: sk, Updated: time.Now()}}, History: hist}, false)
	if !strings.Contains(body, "1 pas encore évaluées") || !strings.Contains(body, "▲") {
		t.Error("what was not evaluated is folded, what rose is marked")
	}

	// The curve is for a lesson with a story.
	few := nodePageData{View: View{Node: node, Status: Learning, State: State{Skills: someSkills(1, 2, 3), Updated: time.Now()}}, History: make([]Point, 4)}
	if strings.Contains(renderLesson(t, few, false), "Évolution") {
		t.Error("no curve under five records")
	}
	few.History = make([]Point, 5)
	for i := range few.History {
		few.History[i] = Point{At: time.Now().Add(time.Duration(i) * time.Hour), Percent: i * 10, Skills: someSkills(1, 2, 3)}
	}
	if !strings.Contains(renderLesson(t, few, false), "Évolution") {
		t.Error("a curve from five records")
	}

	// The notes of the tutor, cut for the student.
	notes := nodePageData{View: View{Node: node, Status: Learning, State: State{Skills: someSkills(1, 2, 3), Updated: time.Now(), Notes: "## Idées fausses\n\nConfond u et ou.\n\n## En attente\n\nlacune : y/z (2026-12-06) retester\n\n## Prochaine étape\n\nAccent tonique."}}}
	body = renderLesson(t, notes, false)
	for _, want := range []string{"À corriger", "Confond u et ou.", "y/z (06/12)", "Prochaine séance", "Accent tonique."} {
		if !strings.Contains(body, want) {
			t.Errorf("notes: no %q", want)
		}
	}
	if strings.Contains(body, "retester") || strings.Contains(body, "En attente") {
		t.Error("what the tutor keeps for itself stays out")
	}

	// Writing the cards is for the administrator, and only when there are none.
	empty := nodePageData{View: View{Node: node, Status: Available}}
	if body = renderLesson(t, empty, false); strings.Contains(body, "Administration") || strings.Contains(body, "Faire écrire") {
		t.Error("a student does not write the cards")
	}
	if body = renderLesson(t, empty, true); !strings.Contains(body, "Administration") || !strings.Contains(body, "Faire écrire les cartes") {
		t.Error("the administrator can have the cards written")
	}
	withDeck := nodePageData{View: View{Node: node, Status: Available}, Deck: Deck{Exists: true, Total: 10, Remaining: 10}}
	if body = renderLesson(t, withDeck, true); strings.Contains(body, "Administration") {
		t.Error("nothing to administer once the deck exists")
	}
}

func TestSkillGroups(t *testing.T) {
	sk := []Skill{{Name: "a", Level: 3}, {Name: "b", Level: 0, Evidence: "bloqué sur y/z"}, {Name: "c", Level: 5}, {Name: "d", Level: 0, Evidence: "pas encore évalué, vu le 06/12"}, {Name: "e"}}
	g := groupSkills(sk, nil)
	if len(g.Work) != 2 || g.Work[0].Name != "b" || g.Work[1].Name != "a" {
		t.Errorf("work, the weakest first: %+v", g.Work)
	}
	if len(g.Done) != 1 || g.Done[0].Name != "c" || len(g.Fresh) != 2 || len(g.Levels) != 5 {
		t.Errorf("done %+v, fresh %+v", g.Done, g.Fresh)
	}
	if atGoal(sk) != 1 {
		t.Error("one skill at the goal")
	}
}

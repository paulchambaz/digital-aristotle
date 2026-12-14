package study

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"digital-aristotle/viz"
)

func TestLessonFilters(t *testing.T) {
	views := []View{
		{Node: Node{ID: "a", Title: "Alpha"}, Status: Mastered, Due: true},
		{Node: Node{ID: "b", Title: "Bêta"}, Status: Learning},
		{Node: Node{ID: "c", Title: "Gamma"}, Status: Available},
		{Node: Node{ID: "d", Title: "Delta"}, Status: Locked, Missing: []string{"c"}},
	}
	chapters := []Chapter{{Label: "Un", Views: views[:2], Mastered: 1}, {Label: "Deux", Views: views[2:]}}

	all := newLessons(views, chapters, "", false, nil)
	if len(all.Chapters) != 2 || all.Counts[""] != 4 || all.Counts["revoir"] != 1 || all.Counts["faire"] != 2 || all.Counts["acquises"] != 1 {
		t.Fatalf("counts: %v, chapters: %d", all.Counts, len(all.Chapters))
	}
	if got := all.after(views[3]); got != "Gamma" {
		t.Errorf("after the locked lesson: %q", got)
	}
	if all.after(views[0]) != "" {
		t.Error("a lesson with nothing missing waits for nothing")
	}

	todo := newLessons(views, chapters, "faire", false, nil)
	if len(todo.Chapters) != 2 || len(todo.Chapters[0].Shown) != 1 || todo.Chapters[0].Shown[0].Node.ID != "b" {
		t.Fatalf("faire: %+v", todo.Chapters)
	}
	if !todo.opens(todo.Chapters[1]) {
		t.Error("a filtered chapter is unfolded")
	}

	review := newLessons(views, chapters, "revoir", false, nil)
	if len(review.Chapters) != 1 || review.Chapters[0].Label != "Un" {
		t.Fatalf("revoir keeps the chapters with a lesson to review: %+v", review.Chapters)
	}
	if got := newLessons(views, chapters, "n'importe quoi", false, nil); got.Filter != "" || len(got.Chapters) != 2 {
		t.Errorf("an unknown filter keeps everything: %q", got.Filter)
	}
}

func TestLessonStates(t *testing.T) {
	mastered := View{Status: Mastered, State: State{Skills: []Skill{{Level: 4}, {Level: 4}}}}
	best := View{Status: Mastered, State: State{Skills: []Skill{{Level: 5}, {Level: 5}}}}
	due := View{Status: Mastered, Due: true}
	learning := View{Status: Learning, State: State{Skills: []Skill{{Level: 1}}}}
	fresh := View{Status: Available}
	locked := View{Status: Locked}

	open := lessonsData{}
	for v, want := range map[string]string{"mastered": "mastered", "due": "due", "learning": "learning", "fresh": "available", "locked": "locked"} {
		got := map[string]View{"mastered": mastered, "due": due, "learning": learning, "fresh": fresh, "locked": locked}[v]
		if s := open.state(got); s.Key != want || s.Inert != (want == "locked") {
			t.Errorf("%s: %+v", v, s)
		}
	}
	// With the cards first, a new lesson waits; one that was begun does not.
	closed := lessonsData{Closed: true, Next: &fresh}
	if s := closed.state(fresh); s.Key != "gated" || !s.Inert || s.Reason == "" {
		t.Errorf("new lesson, gate closed: %+v", s)
	}
	for name, v := range map[string]View{"learning": learning, "mastered": mastered, "due": due} {
		if closed.state(v).Inert {
			t.Errorf("a lesson %s stays open while the cards come first", name)
		}
	}
	if !closed.gated() || open.gated() || (lessonsData{Closed: true, Next: &learning}).gated() {
		t.Error("the next lesson waits only when it is new and the gate is closed")
	}
	if lessonKnown(mastered) != 20 || lessonKnown(best) != 85 || lessonKnown(due) < 20 {
		t.Errorf("a lesson mastered is from 20 to 85: %d %d", lessonKnown(mastered), lessonKnown(best))
	}
	if lessonLevel(learning) != 1 || open.style(mastered) != "--k:20" || open.style(fresh) != "" {
		t.Errorf("level %d, style %q", lessonLevel(learning), open.style(mastered))
	}
}

func TestReadText(t *testing.T) {
	v := View{Node: Node{ID: "a"}}
	d := lessonsData{Readings: map[string]Reading{"a": {Read: map[int]bool{1: true}, Total: 4}, "b": {Read: map[int]bool{1: true, 2: true}, Total: 2}}}
	for id, want := range map[string]string{"a": "Fiche lue à 25 %", "b": "Fiche lue en entier", "c": "Fiche pas encore lue"} {
		if got := d.readText(View{Node: Node{ID: id}}); got != want {
			t.Errorf("%s: %q, want %q", id, got, want)
		}
	}
	if (lessonsData{}).readText(v) != "Fiche pas encore lue" {
		t.Error("nothing known, nothing read")
	}
}

func TestGoals(t *testing.T) {
	dir := t.TempDir()
	if _, ok, err := LoadGoals(dir); ok || err != nil {
		t.Fatal("no goals.json is not an error", ok, err)
	}
	write := func(s string) {
		if err := os.WriteFile(filepath.Join(dir, "goals.json"), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(`{"goals":[{"title":"A","detail":"d","theme":"T","measure":"lessons_percent","target":50},{"title":"B","detail":"d","theme":"T","measure":"nothing","target":1}]}`)
	goals, ok, err := LoadGoals(dir)
	if !ok || err != nil || len(goals) != 2 {
		t.Fatal(goals, ok, err)
	}
	problems := strings.Join(GoalProblems(goals), "\n")
	for _, want := range []string{"il en faut au moins", "mesure inconnue"} {
		if !strings.Contains(problems, want) {
			t.Errorf("no %q in %s", want, problems)
		}
	}
	write(`{"goals": [`)
	if _, _, err := LoadGoals(dir); err == nil {
		t.Error("broken json accepted")
	}
	// A part of the lessons is counted up, and a goal counts what it says.
	views := make([]View, 5)
	for i := range views {
		views[i].Status = Locked
	}
	views[0].Status, views[1].Status = Mastered, Mastered
	list := Milestones([]Goal{{"Moitié", "d", "T", "lessons_percent", 50}, {"Jours", "d", "T", "days", 2}}, views, nil,
		viz.Activity{Days: map[string]int{"2026-01-01": 4, "2026-01-02": 0, "2026-01-03": 1}}, 0, 0)
	if list[0].Goal != 3 || list[0].Have != 2 || list[1].Have != 2 || !list[1].Done() {
		t.Fatalf("%+v", list)
	}
}

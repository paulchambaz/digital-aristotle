package home

import (
	"context"
	"strings"
	"testing"
	"time"

	"digital-aristotle/cards"
	"digital-aristotle/study"
	"digital-aristotle/viz"
	"digital-aristotle/web"
)

func TestGateFigures(t *testing.T) {
	g := cards.Gate{Todo: []cards.Todo{{Text: "25 cartes à revoir", N: 25}, {Text: "25 mots à commencer", N: 25}}}
	if total(g) != 50 || cardMinutes(50) != 25 || cardMinutes(0) != 1 {
		t.Errorf("total %d, minutes %d", total(g), cardMinutes(50))
	}
	if verb(g) != "Réviser" {
		t.Error("the first deck is to review")
	}
	g.Todo = g.Todo[1:]
	if verb(g) != "Apprendre" {
		t.Error("new words are learnt")
	}
}

func TestWeek(t *testing.T) {
	now := time.Date(2026, 12, 14, 10, 0, 0, 0, time.Local) // a Monday
	d := data{Activity: viz.Activity{Days: map[string]int{"2026-12-14": 5, "2026-12-13": 2, "2026-12-01": 9}}}
	week := d.week(now)
	if len(week) != 7 || !week[6].Today || week[6].Letter != "L" || week[5].Letter != "D" {
		t.Fatalf("a week ends today: %+v", week)
	}
	if week[6].N != 5 || week[5].N != 2 || week[0].N != 0 {
		t.Errorf("work of each day: %+v", week)
	}
}

func TestWords(t *testing.T) {
	if word(1, "jour", "jours") != "jour" || word(0, "jour", "jours") != "jours" || word(3, "jour", "jours") != "jours" {
		t.Error("word follows the number, and says only the word")
	}
}

func TestMiniRadar(t *testing.T) {
	skills := []study.Skill{{Name: "a", Level: 2}, {Name: "b", Level: 4}, {Name: "c", Level: 0}}
	three := &study.View{Node: study.Node{ID: "n", Title: "Alpha"}, State: study.State{Skills: skills}}
	render := func(d data) string {
		var b strings.Builder
		ctx := web.At(web.With(context.Background(), "/c/x", "x", "u", false), "/c/x/")
		if err := page(d).Render(ctx, &b); err != nil {
			t.Fatal(err)
		}
		return b.String()
	}
	closed := data{Title: "T", After: three, Gate: cards.Gate{Todo: []cards.Todo{{Deck: "d", Text: "25 cartes à revoir", N: 25}}}}
	body := render(closed)
	if !strings.Contains(body, `class="radar block size-full"`) || strings.Contains(body, "<text") {
		t.Error("the card of the tutor shows the radar, small and with no words")
	}
	closed.After = &study.View{Node: three.Node, State: study.State{Skills: skills[:2]}}
	if strings.Contains(render(closed), `class="radar`) {
		t.Error("a radar needs three skills")
	}
	closed.After = nil
	if strings.Contains(render(closed), `class="radar`) {
		t.Error("no lesson, no radar")
	}
	open := data{Title: "T", Next: three, Why: "En cours", Views: []study.View{*three}}
	if !strings.Contains(render(open), `class="radar block size-full"`) {
		t.Error("the radar of the lesson being worked on, when the tutor is open")
	}
}

func TestTiles(t *testing.T) {
	now := time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC)
	views := []study.View{{Status: study.Mastered}, {Status: study.Learning}, {Status: study.Locked}, {Status: study.Locked}}
	d := data{Views: views, Activity: viz.Activity{Due: 12, Today: 3, Days: map[string]int{"2026-03-10": 4, "2026-03-08": 1, "2026-02-01": 9}},
		Goals: []study.Milestone{{Title: "Cent mots", Have: 25, Goal: 100}}}
	got := d.Tiles(now)
	if got[0].Value != "3 sur 15" || got[0].Bar != 0.2 || got[1].Value != "2 jours sur 7" ||
		got[2].Value != "1 leçon sur 4" || got[2].Detail != "maîtrisées, 1 en cours" || got[3].Value != "Cent mots" || got[3].Bar != 0.25 {
		t.Errorf("%+v", got)
	}
	// Someone who has not begun is told what waits, never "0 of something".
	fresh := data{Views: views[2:], Goals: d.Goals}.Tiles(now)
	if fresh[0].Value != "À jour" || fresh[1].Value != "Ça commence aujourd'hui" || fresh[2].Value != "2 leçons" || fresh[2].Detail != "à découvrir" {
		t.Errorf("%+v", fresh)
	}
}

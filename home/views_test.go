package home

import (
	"testing"
	"time"

	"digital-aristotle/cards"
	"digital-aristotle/viz"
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

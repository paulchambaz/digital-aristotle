package cards

import (
	"testing"

	"github.com/paulchambaz/flash"
)

func TestDeckItem(t *testing.T) {
	for state, want := range map[string]string{stateNew: "à commencer", stateFresh: "en cours", stateDone: "validé", stateLocked: "verrouillé"} {
		if got := (DeckItem{State: state}).detail(); got != want {
			t.Errorf("%s: %q", state, got)
		}
	}
	if got := (DeckItem{State: stateDue, Owed: 20, New: 5}).detail(); got != "25 cartes à voir" {
		t.Errorf("due: %q", got)
	}
	cards, minutes := todo([]DeckItem{{Owed: 25}, {Owed: 25, New: 5}})
	if cards != 55 || minutes != 28 {
		t.Errorf("todo: %d cards, %d minutes", cards, minutes)
	}
	if _, minutes := todo(nil); minutes != 1 {
		t.Error("a session is a minute at least")
	}
}

func TestKnown(t *testing.T) {
	if got := known(flash.DeckStats{}); got != 20 {
		t.Errorf("a deck barely held is pale, not blank: %d", got)
	}
	if got := known(flash.DeckStats{SuccessRate: 1, AvgStability: 90}); got != 85 {
		t.Errorf("a deck held well is green: %d", got)
	}
	low, high := known(flash.DeckStats{SuccessRate: 0.6, AvgStability: 3}), known(flash.DeckStats{SuccessRate: 0.95, AvgStability: 25})
	if low >= high {
		t.Errorf("better known, greener: %d %d", low, high)
	}
	if got := (DeckItem{State: stateDone, Known: 72}).style(); got != "--k:72" {
		t.Errorf("style: %q", got)
	}
	if (DeckItem{State: stateNew, Known: 72}).style() != "" {
		t.Error("only a deck done has a colour of its own")
	}
}

func TestFirstNew(t *testing.T) {
	groups := []group{
		{Tiles: []DeckItem{{Deck: "a", State: stateLocked}, {Deck: "b", State: stateDone}}},
		{Tiles: []DeckItem{{Deck: "c", State: stateNew}, {Deck: "d", State: stateNew}}},
	}
	if got := firstNew(groups); got == nil || got.Deck != "c" {
		t.Errorf("first new: %+v", got)
	}
	if firstNew(groups[:1]) != nil || firstNew(nil) != nil {
		t.Error("nothing open to begin")
	}
}

func TestOverall(t *testing.T) {
	groups := []group{
		{Tiles: []DeckItem{{State: stateDone}, {State: stateLocked}}},
		{Tiles: []DeckItem{{State: stateDone}, {State: stateNew}, {State: stateFresh}}, Small: true},
		{Tiles: []DeckItem{{State: stateDone}, {State: stateDone}}, Fold: true}, // the rare words do not count
	}
	done, total := overall([]DeckItem{{State: stateDue}}, groups)
	if done != 2 || total != 6 {
		t.Errorf("overall: %d of %d", done, total)
	}
	owed, fresh := owedAndNew([]DeckItem{{Owed: 20, New: 5}, {Owed: 5}})
	if owed != 25 || fresh != 5 {
		t.Errorf("owed and new: %d %d", owed, fresh)
	}
	if word(1, "nouvelle", "nouvelles") != "nouvelle" || word(0, "nouvelle", "nouvelles") != "nouvelles" {
		t.Error("word follows the number")
	}
}

func TestMinutes(t *testing.T) {
	for n, want := range map[int]int{0: 1, 1: 1, 2: 1, 3: 2, 50: 25, 55: 28} {
		if got := Minutes(n); got != want {
			t.Errorf("%d cards: %d min, want %d", n, got, want)
		}
	}
}

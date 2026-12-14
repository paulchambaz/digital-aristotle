package cards

import "testing"

func TestEntry(t *testing.T) {
	e := entry{Owed: 25, New: 1, Learning: 4, Total: 25}
	if got := e.detail(); got != "25 cartes à revoir, 1 nouvelle" {
		t.Errorf("detail: %q", got)
	}
	if got := (entry{Total: 10}).detail(); got != "à jour" {
		t.Errorf("a deck with nothing to do is up to date: %q", got)
	}
	n, l, k := e.spread()
	if n+l+k != 100 || n != 4 || l != 16 {
		t.Errorf("spread: %d %d %d", n, l, k)
	}
	if n, l, k := (entry{}).spread(); n+l+k != 0 {
		t.Error("an empty deck has no spread")
	}
	cards, minutes := todo([]entry{{Owed: 25, New: 0}, {Owed: 25, New: 5}})
	if cards != 55 || minutes != 8 {
		t.Errorf("todo: %d cards, %d minutes", cards, minutes)
	}
	if _, minutes := todo(nil); minutes != 1 {
		t.Error("a session is a minute at least")
	}
}

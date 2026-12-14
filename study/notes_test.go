package study

import (
	"slices"
	"strings"
	"testing"
)

func TestParseNotes(t *testing.T) {
	md := `## Idées fausses

Prononce u comme « ou » (pourée) : corrige seul sur relance. em/en devant b,p : a proposé « è-n ».

## Vu

08/12 : toutes les lettres se prononcent : rosis, amat ; e jamais muet : pure. ch = k : pulker (2026-12-08).

## En attente

lacune : Écriture et alphabet — y/z réservés aux mots d'origine grecque (2026-12-06) lacune : Prononciation — em/en = aim/ain (2026-12-08) ; retester sans amorce un autre jour. L'élève a besoin de questions très concrètes.

## Prochaine étape

Accent tonique : domus (2 syllabes → 1re), puis Romani. Rappels sans amorce.
`
	n := ParseNotes(md)
	if n.Raw != "" || n.Empty() {
		t.Fatalf("notes with headings are cut: %+v", n)
	}
	if !slices.Contains(n.Wrong, "Écriture et alphabet — y/z réservés aux mots d'origine grecque (06/12)") ||
		!slices.Contains(n.Wrong, "Prononciation — em/en = aim/ain (08/12)") {
		t.Errorf("the gaps, one by one, with a date as it is written here: %q", n.Wrong)
	}
	for _, line := range n.Wrong {
		if len(line) > 140 || contains(line, "L'élève a besoin") || contains(line, "retester") {
			t.Errorf("what the tutor keeps for itself is not shown: %q", line)
		}
	}
	if len(n.Seen) != 2 || !contains(n.Seen[1], "(08/12)") {
		t.Errorf("seen, cut at the semicolons: %q", n.Seen)
	}
	if n.Next == "" || !contains(n.Next, "domus") {
		t.Errorf("next: %q", n.Next)
	}

	// Without a heading it is shown as it was written.
	if raw := ParseNotes("Une note libre, sans titre."); raw.Raw != "Une note libre, sans titre." || raw.Empty() {
		t.Errorf("free notes: %+v", raw)
	}
	if !ParseNotes("").Empty() {
		t.Error("no notes, nothing to show")
	}
	// Headings the tutor did not use are not taken for notes: they stay as written.
	if other := ParseNotes("## Autre chose\n\ntexte"); other.Raw == "" {
		t.Errorf("unknown headings keep the text: %+v", other)
	}
}

func contains(s, sub string) bool { return strings.Contains(s, sub) }

func TestNextPart(t *testing.T) {
	for _, c := range []struct {
		read  []int
		total int
		want  int
	}{{nil, 0, 1}, {nil, 5, 1}, {[]int{1, 2}, 5, 3}, {[]int{1, 3}, 5, 2}, {[]int{1, 2, 3}, 3, 3}, {[]int{2, 3}, 3, 1}} {
		r := Reading{Read: map[int]bool{}, Total: c.total}
		for _, p := range c.read {
			r.Read[p] = true
		}
		if got := r.NextPart(); got != c.want {
			t.Errorf("read %v of %d: next %d, want %d", c.read, c.total, got, c.want)
		}
	}
}

func TestStateOf(t *testing.T) {
	fresh, learning, locked := View{Status: Available}, View{Status: Learning}, View{Status: Locked}
	if s := stateOf(fresh, true); s.Key != "gated" || !s.Inert {
		t.Errorf("new, gate closed: %+v", s)
	}
	if s := stateOf(fresh, false); s.Key != "available" || s.Inert {
		t.Errorf("new, gate open: %+v", s)
	}
	if s := stateOf(learning, true); s.Inert {
		t.Errorf("begun, gate closed: %+v", s)
	}
	if s := stateOf(locked, false); s.Key != "locked" || !s.Inert {
		t.Errorf("locked: %+v", s)
	}
}

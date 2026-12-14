package study

import (
	"regexp"
	"slices"
	"strings"
)

// Gap kinds, in the order they are shown.
const (
	GapDue    = "À revoir"
	GapExam   = "Raté à l'examen"
	GapNoted  = "Lacune notée"
	GapWeak   = "Encore fragile"
	weakLevel = 2 // a skill at this level or under, after two sessions, is a gap
)

// Gap is something the student does not hold yet, and where it comes from.
type Gap struct {
	Node   Node
	Kind   string
	Detail string
}

var noted = regexp.MustCompile(`(?im)^[\s>*-]*lacune\s*:\s*(.+?)\s*$`)

// Gaps gathers what is fragile: lessons to review, lessons the exams scored under the pass mark,
// the gaps the tutor wrote down, and the skills still low after two sessions. weak are the nodes
// the exams scored badly. They come grouped by kind, each in the order of the book.
func Gaps(views []View, weak []string) []Gap {
	var out []Gap
	for _, v := range views {
		if v.Due {
			out = append(out, Gap{v.Node, GapDue, "Plus d'une semaine sans y toucher."})
		}
		if slices.Contains(weak, v.Node.ID) {
			out = append(out, Gap{v.Node, GapExam, "Moins de 60 % à l'examen."})
		}
		seen := map[string]bool{}
		for _, m := range noted.FindAllStringSubmatch(v.State.Notes, -1) {
			if line := strings.TrimSpace(m[1]); !seen[line] {
				seen[line] = true
				out = append(out, Gap{v.Node, GapNoted, line})
			}
		}
		if v.State.Sessions >= 2 && !v.State.Mastered {
			for _, k := range v.State.Skills {
				if k.Level <= weakLevel {
					out = append(out, Gap{v.Node, GapWeak, k.Name})
				}
			}
		}
	}
	order := []string{GapDue, GapExam, GapNoted, GapWeak}
	slices.SortStableFunc(out, func(a, b Gap) int { return slices.Index(order, a.Kind) - slices.Index(order, b.Kind) })
	return out
}

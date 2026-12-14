package study

import (
	"cmp"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"digital-aristotle/viz"
)

// saveWeight is how many reviews a save of a node counts for on the heat map: a
// lesson takes longer than a card.
const saveWeight = 5

// Activity is the work of each day: cards reviewed and nodes worked on, with
// what the cards say of the days to come.
func (p *Progress) Activity(now time.Time) (viz.Activity, error) {
	a := viz.Activity{Days: map[string]int{}}
	if p.Cards != nil {
		var err error
		if a, err = p.Cards(now); err != nil {
			return a, err
		}
	}
	saves, err := p.store.saves()
	if err != nil {
		return a, err
	}
	for _, t := range saves {
		a.Days[t.Local().Format("2006-01-02")] += saveWeight
	}
	return a, nil
}

// Chapter is a part of the book and how far it is known.
type Chapter struct {
	Stem, Label       string
	Views             []View
	Mastered, Started int
}

// Done is the part mastered, from 0 to 1.
func (c Chapter) Done() float64 { return float64(c.Mastered) / float64(max(len(c.Views), 1)) }

// Seen is the part begun, mastered or not.
func (c Chapter) Seen() float64 { return float64(c.Mastered+c.Started) / float64(max(len(c.Views), 1)) }

// stem is the chapter a source starts in.
func stem(source string) string {
	first, _, _ := strings.Cut(source, ";")
	name, _, _ := strings.Cut(first, ":")
	name, _, _ = strings.Cut(name, "#")
	return name
}

var (
	typTitle  = regexp.MustCompile(`title:\s*\[\s*([^\]]+?)\s*\]`)
	numbering = regexp.MustCompile(`^\d+-`)
)

// label is the title of a chapter file, else its name made readable.
func (p *Progress) label(stem string) string {
	if data, err := os.ReadFile(filepath.Join(p.Course, "cours", stem+".typ")); err == nil {
		if m := typTitle.FindSubmatch(data); m != nil {
			return string(m[1])
		}
	}
	name := strings.ReplaceAll(numbering.ReplaceAllString(stem, ""), "-", " ")
	if name == "" {
		return stem
	}
	return strings.ToUpper(name[:1]) + name[1:]
}

// Chapters groups the nodes by the chapter of the book they come from, in the
// order of the book.
func (p *Progress) Chapters(views []View) []Chapter {
	var out []Chapter
	at := map[string]int{}
	for _, v := range views {
		s := stem(v.Node.Source)
		i, ok := at[s]
		if !ok {
			i = len(out)
			at[s] = i
			out = append(out, Chapter{Stem: s, Label: p.label(s)})
		}
		c := &out[i]
		c.Views = append(c.Views, v)
		switch v.Status {
		case Mastered:
			c.Mastered++
		case Learning:
			c.Started++
		}
	}
	return out
}

// Axes turns the chapters into the parts of a radar: the small ones are
// gathered so that every axis says something.
func Axes(chapters []Chapter, minNodes int) []viz.Axis {
	var out []viz.Axis
	var rest Chapter
	for _, c := range chapters {
		if len(c.Views) >= minNodes {
			out = append(out, viz.Axis{Label: Short(c.Label, 20), Done: c.Done(), Seen: c.Seen()})
			continue
		}
		rest.Views = append(rest.Views, c.Views...)
		rest.Mastered += c.Mastered
		rest.Started += c.Started
	}
	if len(rest.Views) > 0 {
		out = append(out, viz.Axis{Label: "Autres chapitres", Done: rest.Done(), Seen: rest.Seen()})
	}
	return out
}

// Milestone is a step worth marking.
type Milestone struct {
	Title, Detail string
	Have, Goal    int
	Theme         string // what it measures: Leçons, Vocabulaire, Régularité, Examens
}

// Done reports whether it is reached.
func (m Milestone) Done() bool { return m.Have >= m.Goal }

// Ratio is how far along it is, from 0 to 1.
func (m Milestone) Ratio() float64 { return min(1, float64(m.Have)/float64(max(m.Goal, 1))) }

// Milestones lists the goals of the course, with how far each one is. A course with none gets
// the usual ones.
func Milestones(goals []Goal, views []View, chapters []Chapter, a viz.Activity, streak, exams int) []Milestone {
	if len(goals) == 0 {
		goals = defaults()
	}
	list := make([]Milestone, len(goals))
	for i, g := range goals {
		have, target := g.count(views, chapters, a, streak, exams)
		list[i] = Milestone{g.Title, g.Detail, have, target, g.Theme}
	}
	return list
}

// MilestoneGroup is the steps that measure the same thing, the first one not reached being what
// to aim at.
type MilestoneGroup struct {
	Theme string
	Next  *Milestone // nil when all are reached
	Done  int
	All   []Milestone
}

// GroupMilestones gathers the steps by theme, in the order the themes first appear.
func GroupMilestones(list []Milestone) []MilestoneGroup {
	var groups []MilestoneGroup
	at := map[string]int{}
	for _, m := range list {
		i, ok := at[m.Theme]
		if !ok {
			i = len(groups)
			at[m.Theme] = i
			groups = append(groups, MilestoneGroup{Theme: m.Theme})
		}
		g := &groups[i]
		g.All = append(g.All, m)
		if m.Done() {
			g.Done++
		} else if g.Next == nil {
			next := m
			g.Next = &next
		}
	}
	return groups
}

// NextMilestone is the one not reached yet that is the closest.
func NextMilestone(list []Milestone) (Milestone, bool) {
	var best Milestone
	found := false
	for _, m := range list {
		if m.Done() {
			continue
		}
		if !found || cmp.Compare(m.Ratio(), best.Ratio()) > 0 {
			best, found = m, true
		}
	}
	return best, found
}

// Reached counts the steps reached.
func Reached(list []Milestone) (n int) {
	for _, m := range list {
		if m.Done() {
			n++
		}
	}
	return n
}

// Short cuts a long title for a label of a chart.
func Short(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return strings.TrimSpace(string(r[:n-1])) + "…"
}

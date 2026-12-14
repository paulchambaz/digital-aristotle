package study

import (
	"math"
	"slices"
	"strconv"
)

// A lessonFilter keeps some of the lessons of the page Cours.
type lessonFilter struct {
	Key, Label string
	keep       func(View) bool
}

var lessonFilters = []lessonFilter{
	{"", "Toutes", func(View) bool { return true }},
	{"revoir", "À revoir", func(v View) bool { return v.Due }},
	{"faire", "À faire", func(v View) bool { return !v.Due && (v.Status == Available || v.Status == Learning) }},
	{"acquises", "Maîtrisées", func(v View) bool { return v.Status == Mastered }},
}

// lessonChapter is a chapter and the lessons of it to show.
type lessonChapter struct {
	Chapter
	Shown []View
}

// lessonsData is what the page Cours says: where to go next, and every lesson in the order of
// the book, narrowed by a filter.
type lessonsData struct {
	Next     *View
	Why      string
	Filter   string
	Chapters []lessonChapter
	Counts   map[string]int // lessons each filter keeps, by key
	Total    int
	// Closed tells that the gate is closed: no new lesson is started until the cards are done.
	Closed bool
	// Readings is how far each sheet was read, by node.
	Readings map[string]Reading
	titles   map[string]string
}

// newLessons narrows the chapters to the lessons of the filter, by its key. An unknown key keeps all.
func newLessons(views []View, chapters []Chapter, filter string, closed bool, readings map[string]Reading) lessonsData {
	next, why := Next(views)
	d := lessonsData{Next: next, Why: why, Closed: closed, Readings: readings, Total: len(views), Counts: map[string]int{}, titles: map[string]string{}}
	i := slices.IndexFunc(lessonFilters, func(f lessonFilter) bool { return f.Key == filter })
	if i < 0 {
		i = 0
	}
	keep := lessonFilters[i]
	d.Filter = keep.Key
	for _, v := range views {
		d.titles[v.Node.ID] = v.Node.Title
		for _, f := range lessonFilters {
			if f.keep(v) {
				d.Counts[f.Key]++
			}
		}
	}
	for _, c := range chapters {
		shown := slices.DeleteFunc(slices.Clone(c.Views), func(v View) bool { return !keep.keep(v) })
		if len(shown) > 0 {
			d.Chapters = append(d.Chapters, lessonChapter{c, shown})
		}
	}
	return d
}

// after is the title of the lesson to master before v, empty when none is missing.
func (d lessonsData) after(v View) string {
	if len(v.Missing) == 0 {
		return ""
	}
	return Short(d.titles[v.Missing[0]], 48)
}

// opens tells whether the chapter is unfolded: it holds the next lesson, or a filter is on.
func (d lessonsData) opens(c lessonChapter) bool {
	if d.Filter != "" {
		return true
	}
	return d.Next != nil && slices.ContainsFunc(c.Views, func(v View) bool { return v.Node.ID == d.Next.Node.ID })
}

// A lessonState is how a lesson shows in the list. An inert one cannot be opened.
type lessonState struct {
	Key, Reason string
	Inert       bool
}

// gatedReason is what a new lesson says while the cards come first.
const gatedReason = "S'ouvre quand les cartes à faire d'abord sont terminées."

func (d lessonsData) state(v View) lessonState { return stateOf(v, d.Closed) }

// stateOf is how a lesson stands: closed tells that the gate is closed, so that a new lesson waits.
func stateOf(v View, closed bool) lessonState {
	switch {
	case v.Status == Locked:
		return lessonState{"locked", "Ses prérequis ne sont pas tous maîtrisés.", true}
	case closed && v.Status == Available:
		return lessonState{"gated", gatedReason, true}
	case v.Due:
		return lessonState{Key: "due"}
	case v.Status == Mastered:
		return lessonState{Key: "mastered"}
	case v.Status == Learning:
		return lessonState{Key: "learning"}
	}
	return lessonState{Key: "available"}
}

// gated tells that the next lesson is a new one and the cards come first.
func (d lessonsData) gated() bool {
	return d.Closed && d.Next != nil && d.Next.Status == Available
}

// lessonLevel is the mean level of the skills of a lesson, from 0 to 5.
func lessonLevel(v View) int { return int(math.Round(float64(v.State.Percent()) / 20)) }

// lessonKnown is how well a lesson mastered is held, from 20 to 85: a lesson with every skill at 4 is pale
// green, with every skill at 5 it is as green as can be.
func lessonKnown(v View) int {
	return 20 + int(math.Round(65*min(1, max(0, float64(v.State.Percent()-80)/20))))
}

// style gives a lesson mastered its colour, as a deck done has.
func (d lessonsData) style(v View) string {
	if d.state(v).Key == "mastered" {
		return "--k:" + itoa(lessonKnown(v))
	}
	return ""
}

func itoa(n int) string { return strconv.Itoa(n) }

// readText says how far the sheet of a lesson was read.
func (d lessonsData) readText(v View) string {
	r := d.Readings[v.Node.ID]
	switch {
	case r.Done():
		return "Fiche lue en entier"
	case r.Percent() > 0:
		return "Fiche lue à " + itoa(r.Percent()) + " %"
	}
	return "Fiche pas encore lue"
}

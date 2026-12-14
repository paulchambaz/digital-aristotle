package study

import "slices"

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
	titles   map[string]string
}

// newLessons narrows the chapters to the lessons of the filter, by its key. An unknown key keeps all.
func newLessons(views []View, chapters []Chapter, filter string) lessonsData {
	next, why := Next(views)
	d := lessonsData{Next: next, Why: why, Counts: map[string]int{}, titles: map[string]string{}}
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

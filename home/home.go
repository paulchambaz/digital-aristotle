// Package home is the front page: what to do now.
package home

import (
	"digital-aristotle/web"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"time"

	"github.com/a-h/templ"

	"digital-aristotle/cards"
	"digital-aristotle/exam"
	"digital-aristotle/study"
	"digital-aristotle/viz"
)

type data struct {
	Title    string // of the course
	Greeting string // that opens its home page, "" for the usual
	Views    []study.View
	Activity viz.Activity
	Weeks    [][]viz.Cell
	Streak   int
	Fresh    bool // nothing done yet
	Days     int  // days worked
	Goals    []study.Milestone
	Gate     cards.Gate
	Next     *study.View   // node to work on once the gate is open
	After    *study.View   // node to work on after the gate, shown while it is closed
	Reading  study.Reading // how far the sheet of the lesson shown by the card Cours was read
	Why      string
	Deck     study.Deck
	Exam     string // what the written work asks for, if anything
	ExamNeed int    // lessons to work on before an exam is useful
}

// Mastered counts the nodes mastered.
func (d data) Mastered() (n int) {
	for _, v := range d.Views {
		if v.Status == study.Mastered {
			n++
		}
	}
	return n
}

// Tile is one figure of the row of the day: a number, what it counts, and one short line.
type Tile struct{ Value, Label, Detail string }

// Tiles are the four figures under the title: what to review, how far the course is known, how
// much was worked, and the goal closest to being reached. None of them says "0" of something
// the student has not started: it says what is waiting.
func (d data) Tiles(now time.Time) []Tile {
	var tiles []Tile

	due := d.Activity.Due
	review := Tile{fmt.Sprint(due), word(due, "carte à revoir", "cartes à revoir"), ""}
	switch {
	case due == 0 && d.Activity.Today > 0:
		review.Detail = fmt.Sprintf("%d faites aujourd'hui", d.Activity.Today)
	case due == 0:
		review.Detail = "rien à revoir pour l'instant"
	case d.Activity.Today > 0:
		review.Detail = fmt.Sprintf("%d déjà faites, environ %d min", d.Activity.Today, cards.Minutes(due))
	default:
		review.Detail = fmt.Sprintf("environ %d min", cards.Minutes(due))
	}
	tiles = append(tiles, review)

	total, learning, mastered := len(d.Views), 0, d.Mastered()
	for _, v := range d.Views {
		if v.Status == study.Learning {
			learning++
		}
	}
	lessons := Tile{fmt.Sprintf("%d / %d", mastered, total), "leçons maîtrisées", fmt.Sprintf("%d en cours, %d à venir", learning, total-mastered-learning)}
	switch {
	case total > 0 && mastered == total:
		lessons.Detail = "tout le cours est maîtrisé"
	case mastered == 0 && learning == 0:
		lessons = Tile{fmt.Sprint(total), "leçons à découvrir", "on commence par la première"}
	}
	tiles = append(tiles, lessons)

	recent := 0
	for i := range 14 {
		if d.Activity.Days[now.AddDate(0, 0, -i).Format("2006-01-02")] > 0 {
			recent++
		}
	}
	work := Tile{fmt.Sprint(d.Days), word(d.Days, "jour de travail", "jours de travail"), fmt.Sprintf("%d sur les 14 derniers jours", recent)}
	switch {
	case d.Days == 0:
		work = Tile{"Jour 1", "début du cours", "le compteur démarre avec toi"}
	case d.Streak >= 3:
		work.Detail = fmt.Sprintf("%d de suite en ce moment", d.Streak)
	}
	tiles = append(tiles, work)

	if goal, ok := study.NextMilestone(d.Goals); ok {
		tiles = append(tiles, Tile{fmt.Sprintf("%d / %d", goal.Have, goal.Goal), goal.Title, fmt.Sprintf("plus que %d pour l'atteindre", goal.Goal-goal.Have)})
	} else {
		tiles = append(tiles, Tile{fmt.Sprintf("%d / %d", len(d.Goals), len(d.Goals)), "objectifs atteints", "rien d'autre à viser ici"})
	}
	return tiles
}

// Mount adds the front page and the list of known words to mux.
func Mount(mux *http.ServeMux, review *cards.Service, progress *study.Progress, exams *exam.Service) {
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		var d data
		var err error
		now := time.Now()
		if info, err := study.LoadInfo(progress.Course); err == nil {
			d.Title, d.Greeting = info.Title, info.Greeting
		}
		if d.Gate, err = review.Gate(); err != nil {
			fail(w, r, err)
			return
		}
		if d.Views, err = progress.All(); err != nil {
			fail(w, r, err)
			return
		}
		if d.Activity, err = progress.Activity(now); err != nil {
			fail(w, r, err)
			return
		}
		d.Weeks = viz.Weeks(d.Activity.Days, now, 26)
		d.Streak = viz.Streak(d.Activity.Days, now)
		d.Fresh = len(d.Activity.Days) == 0 && d.Mastered() == 0
		for _, n := range d.Activity.Days {
			if n > 0 {
				d.Days++
			}
		}
		goals, _, err := study.LoadGoals(progress.Course)
		if err != nil {
			slog.Warn("goals", "course", progress.Course, "err", err) // the usual goals stand in
		}
		taken := 0
		if progress.Taken != nil {
			if taken, err = progress.Taken(); err != nil {
				fail(w, r, err)
				return
			}
		}
		d.Goals = study.Milestones(goals, d.Views, progress.Chapters(d.Views), d.Activity, d.Streak, taken)
		if !d.Gate.Open() {
			d.After, _ = study.Next(d.Views)
		}
		if d.Gate.Open() {
			views := d.Views
			if d.Next, d.Why = study.Next(views); d.Next != nil {
				if d.Deck, err = progress.Deck(d.Next.Node.ID); err != nil {
					fail(w, r, err)
					return
				}
			}
		}
		shown := d.After // the lesson that the card Cours is about
		if shown == nil {
			shown = d.Next
		}
		if shown != nil {
			if d.Reading, err = progress.Reading(shown.Node.ID); err != nil {
				fail(w, r, err)
				return
			}
		}
		situation, err := exams.Situation()
		if err != nil {
			fail(w, r, err)
			return
		}
		current, err := exams.Current()
		if err != nil {
			fail(w, r, err)
			return
		}
		all, err := exams.All()
		if err != nil {
			fail(w, r, err)
			return
		}
		d.ExamNeed = situation.Need
		unfinished := slices.ContainsFunc(all, func(e exam.Exam) bool { return e.Status == exam.Stopped })
		switch {
		case unfinished:
			d.Exam = "Une copie est à rendre"
		case current != nil:
			d.Exam = "Un examen t'attend"
		case situation.Due:
			d.Exam = "Un examen est à passer"
		}
		render(w, r, page(d))
	})
	mux.HandleFunc("GET /vocab", func(w http.ResponseWriter, r *http.Request) {
		words, err := review.Known()
		if err != nil {
			fail(w, r, err)
			return
		}
		render(w, r, vocabPage(words))
	})
}

func render(w http.ResponseWriter, r *http.Request, c templ.Component) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if err := c.Render(r.Context(), w); err != nil {
		slog.Warn(fmt.Sprintf("home: render: %v", err))
	}
}

func fail(w http.ResponseWriter, r *http.Request, err error) {
	web.Fail(w, r, fmt.Errorf("home: %w", err))
}

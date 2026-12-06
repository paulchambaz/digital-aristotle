// Package home is the front page: what to do now.
package home

import (
	"digital-aristotle/web"
	"fmt"
	"log"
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
	Title     string // of the course
	Views     []study.View
	Activity  viz.Activity
	Weeks     [][]viz.Cell
	Streak    int
	Milestone *study.Milestone
	Fresh     bool // nothing done yet
	Gate      cards.Gate
	Next      *study.View // node to work on once the gate is open
	Why       string
	Deck      study.Deck
	Exam      string // what the written work asks for, if anything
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

// Next picks a node: a review that is due, else one in progress, else a new one.
func Next(views []study.View) (*study.View, string) {
	for _, choice := range []struct {
		why  string
		fits func(study.View) bool
	}{
		{"À revoir", func(v study.View) bool { return v.Due }},
		{"En cours", func(v study.View) bool { return v.Status == study.Learning }},
		{"Nouvelle leçon", func(v study.View) bool { return v.Status == study.Available }},
	} {
		for _, v := range views {
			if choice.fits(v) {
				return &v, choice.why
			}
		}
	}
	return nil, ""
}

// Mount adds the front page and the list of known words to mux.
func Mount(mux *http.ServeMux, review *cards.Service, progress *study.Progress, exams *exam.Service) {
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		var d data
		var err error
		now := time.Now()
		if info, err := study.LoadInfo(progress.Course); err == nil {
			d.Title = info.Title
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
		chapters := progress.Chapters(d.Views)
		taken := 0
		if progress.Taken != nil {
			if taken, err = progress.Taken(); err != nil {
				fail(w, r, err)
				return
			}
		}
		if m, ok := study.NextMilestone(study.Milestones(d.Views, chapters, d.Activity, d.Streak, taken)); ok {
			d.Milestone = &m
		}
		d.Fresh = len(d.Activity.Days) == 0 && d.Mastered() == 0
		if d.Gate.Open() {
			views := d.Views
			if d.Next, d.Why = Next(views); d.Next != nil {
				if d.Deck, err = progress.Deck(d.Next.Node.ID); err != nil {
					fail(w, r, err)
					return
				}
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
		log.Printf("home: render: %v", err)
	}
}

func fail(w http.ResponseWriter, r *http.Request, err error) {
	web.Fail(w, r, fmt.Errorf("home: %w", err))
}

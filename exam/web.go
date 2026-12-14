package exam

import (
	"digital-aristotle/web"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"

	"github.com/a-h/templ"

	"digital-aristotle/study"
)

const maxUpload = 25 << 20

type pageData struct {
	Exam      Exam
	Pages     []Page
	CanScan   bool
	Message   string // about the last image
	Error     string
	Threshold int // percentage that passes a lesson
}

// Mount adds the exam pages to mux.
func (s *Service) Mount(mux *http.ServeMux) {
	mux.HandleFunc("GET /exams", func(w http.ResponseWriter, r *http.Request) {
		situation, err := s.Situation()
		if err != nil {
			fail(w, r, err)
			return
		}
		all, err := s.All()
		if err != nil {
			fail(w, r, err)
			return
		}
		current, err := s.Current()
		if err != nil {
			fail(w, r, err)
			return
		}
		render(w, r, listPage(situation, current, all, s.titles(), r.URL.Query().Get("error")))
	})
	mux.HandleFunc("GET /exams/{id}", func(w http.ResponseWriter, r *http.Request) {
		e, err := s.Get(r.PathValue("id"))
		if err != nil {
			fail(w, r, err)
			return
		}
		d := pageData{Exam: e, CanScan: s.CanScan(), Threshold: s.Threshold(), Error: r.URL.Query().Get("error")}
		if n, err := strconv.Atoi(r.URL.Query().Get("page")); err == nil {
			d.Message = fmt.Sprintf("Page %d reçue.", n)
		}
		if e.Status == Stopped || e.Status == Grading || e.Status == Graded {
			if d.Pages, err = s.Pages(e.ID); err != nil {
				fail(w, r, err)
				return
			}
		}
		render(w, r, examPage(d, s.titles()))
	})
	mux.HandleFunc("GET /profile", func(w http.ResponseWriter, r *http.Request) {
		profile, err := s.Profile()
		if err != nil {
			fail(w, r, err)
			return
		}
		summary, err := s.progress.Summary()
		if err != nil {
			fail(w, r, err)
			return
		}
		views, err := s.progress.All()
		if err != nil {
			fail(w, r, err)
			return
		}
		st := Stats{Total: len(views)}
		for _, v := range views {
			if v.State.Studied() {
				st.Studied++
			}
			if v.Status == study.Mastered {
				st.Mastered++
			}
		}
		due := slices.DeleteFunc(views, func(v study.View) bool { return !v.Due })
		render(w, r, profilePage(profile, summary, due, st, s.Threshold()))
	})

	// The correction is served only once the copy is graded.
	file := func(name func(r *http.Request) string, allowed ...Status) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			e, err := s.Get(r.PathValue("id"))
			if err != nil {
				fail(w, r, err)
				return
			}
			if !slices.Contains(allowed, e.Status) {
				web.Error(w, r, http.StatusForbidden, "Pas encore : ce fichier n'est pas disponible à ce stade de l'examen.")
				return
			}
			path := s.path(e.ID, name(r))
			if _, err := os.Stat(path); err != nil {
				web.NotFound(w, r)
				return
			}
			w.Header().Set("Cache-Control", "no-store")
			http.ServeFile(w, r, path)
		}
	}
	fixed := func(name string) func(*http.Request) string { return func(*http.Request) string { return name } }
	mux.HandleFunc("GET /exams/{id}/subject.pdf", file(fixed("subject.pdf"), Ready, Running, Stopped, Grading, Graded))
	mux.HandleFunc("GET /exams/{id}/correction.pdf", file(fixed("correction.pdf"), Graded))
	mux.HandleFunc("GET /exams/{id}/page/{n}", file(func(r *http.Request) string {
		n, _ := strconv.Atoi(r.PathValue("n"))
		return filepath.Base(s.pageFile(r.PathValue("id"), n))
	}, Stopped, Grading, Graded))

	post := func(pattern string, limit int64, action http.HandlerFunc) {
		mux.Handle(pattern, http.NewCrossOriginProtection().Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r.Body = http.MaxBytesReader(w, r.Body, limit)
			action(w, r)
		})))
	}
	to := func(w http.ResponseWriter, r *http.Request, id string) {
		web.Redirect(w, r, "/exams/"+id)
	}

	post("POST /exams", 64<<10, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			web.Error(w, r, http.StatusBadRequest, "Le formulaire n'a pas pu être lu.")
			return
		}
		var p Plan
		var err error
		minutes, _ := strconv.Atoi(r.PostFormValue("minutes")) // 0 is the usual length
		if r.PostForm.Has("draw") {
			n, _ := strconv.Atoi(r.PostFormValue("count"))
			p, err = s.Random(n, minutes)
		} else if r.PostForm.Has("composer") {
			// The form was sent: the lessons ticked are what is asked for, even none.
			p, err = s.Request(Kind(r.PostFormValue("kind")), r.PostForm["node"], minutes)
		} else {
			var situation Situation
			if situation, err = s.Situation(); err == nil {
				if situation.Proposal == nil {
					err = refuse("rien à examiner pour l'instant")
				} else {
					p = *situation.Proposal
				}
			}
		}
		var id string
		if err == nil {
			id, err = s.Create(p)
		}
		if errors.Is(err, study.ErrRefused) {
			web.Redirect(w, r, "/exams?error="+url.QueryEscape(study.Reason(err)))
			return
		}
		if err != nil {
			fail(w, r, err)
			return
		}
		to(w, r, id)
	})
	act := func(name string, action func(id string, r *http.Request) error) {
		post("POST /exams/{id}/"+name, 4<<10, func(w http.ResponseWriter, r *http.Request) {
			id := r.PathValue("id")
			if err := action(id, r); errors.Is(err, study.ErrRefused) {
				// Told on the exam itself, not on a page of its own.
				web.Redirect(w, r, "/exams/"+id+"?error="+url.QueryEscape(study.Reason(err)))
				return
			} else if err != nil {
				fail(w, r, err)
				return
			}
			if name == "discard" {
				web.Redirect(w, r, "/exams")
				return
			}
			to(w, r, id)
		})
	}
	post("POST /exams/{id}/retry", 4<<10, func(w http.ResponseWriter, r *http.Request) {
		e, err := s.Get(r.PathValue("id"))
		if err == nil && e.Status != Failed {
			err = refuse("cet examen n'a pas échoué")
		}
		if err == nil {
			err = s.Discard(e.ID)
		}
		var id string
		if err == nil {
			id, err = s.Create(e.Plan)
		}
		if err != nil {
			fail(w, r, err)
			return
		}
		to(w, r, id)
	})
	act("begin", func(id string, _ *http.Request) error { return s.Begin(id) })
	act("stop", func(id string, _ *http.Request) error { return s.Stop(id) })
	act("abandon", func(id string, _ *http.Request) error { return s.Abandon(id) })
	act("discard", func(id string, _ *http.Request) error { return s.Discard(id) })
	act("grade", func(id string, r *http.Request) error { return s.Grade(id, r.PostFormValue("blank") != "") })

	// An image refused is told on the page: another one can be sent.
	received := func(w http.ResponseWriter, r *http.Request, id string, page int, err error) {
		switch {
		case errors.Is(err, study.ErrRefused):
			web.Redirect(w, r, "/exams/"+id+"?error="+url.QueryEscape(study.Reason(err)))
		case err != nil:
			fail(w, r, err)
		default:
			web.Redirect(w, r, fmt.Sprintf("/exams/%s?page=%d", id, page))
		}
	}
	post("POST /exams/{id}/scan", 4<<10, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		page, err := s.Scan(r.Context(), id)
		received(w, r, id, page, err)
	})
	post("POST /exams/{id}/upload", maxUpload, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		f, _, err := r.FormFile("image")
		if err != nil {
			received(w, r, id, 0, refuse("image non reçue : %v", err))
			return
		}
		defer f.Close()
		page, err := s.Add(id, f)
		received(w, r, id, page, err)
	})
}

func (s *Service) titles() map[string]string {
	out := map[string]string{}
	for _, n := range s.progress.Graph.Nodes {
		out[n.ID] = n.Title
	}
	return out
}

func render(w http.ResponseWriter, r *http.Request, c templ.Component) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if err := c.Render(r.Context(), w); err != nil {
		slog.Warn(fmt.Sprintf("exam: render: %v", err))
	}
}

func fail(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, errUnknown):
		web.Error(w, r, http.StatusNotFound, "Cet examen n'existe pas.")
	case errors.Is(err, study.ErrRefused):
		web.Error(w, r, http.StatusConflict, study.Reason(err))
	default:
		web.Fail(w, r, fmt.Errorf("exam: %w", err))
	}
}

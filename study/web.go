package study

import (
	"digital-aristotle/viz"
	"digital-aristotle/web"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/a-h/templ"
)

// Mount adds the progress pages to mux.
func Mount(mux *http.ServeMux, p *Progress, w *Writer) {
	h := handlers{p, w}
	mux.HandleFunc("GET /progress", h.list)
	// The map used to be a page of its own: it is now the first view of Progrès.
	mux.HandleFunc("GET /map", func(rw http.ResponseWriter, r *http.Request) { web.Redirect(rw, r, "/progress") })
	mux.HandleFunc("GET /lessons", func(rw http.ResponseWriter, r *http.Request) {
		views, err := p.All()
		if err != nil {
			fail(rw, r, err)
			return
		}
		closed := false
		if p.Closed != nil {
			if closed, err = p.Closed(); err != nil {
				fail(rw, r, err)
				return
			}
		}
		readings, err := p.Readings()
		if err != nil {
			fail(rw, r, err)
			return
		}
		render(rw, r, lessonsPage(newLessons(views, p.Chapters(views), r.URL.Query().Get("f"), closed, readings)))
	})
	mux.HandleFunc("GET /progress/{node}", h.node)
	mux.HandleFunc("GET /progress/{node}/sheet", h.sheet)
	mux.HandleFunc("GET /progress/{node}/sheet.pdf", h.pdf)
	post := func(pattern, back string, action func(node string, r *http.Request) error) {
		mux.Handle(pattern, http.NewCrossOriginProtection().Handler(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			r.Body = http.MaxBytesReader(rw, r.Body, 16<<10)
			// The course is shared: only an admin writes it.
			if !web.Admin(r.Context()) {
				web.Error(rw, r, http.StatusForbidden, "Cette page est réservée aux administrateurs.")
				return
			}
			node := r.PathValue("node")
			if err := action(node, r); err != nil {
				fail(rw, r, err)
				return
			}
			web.Redirect(rw, r, "/progress/"+node+back)
		})))
	}
	// The deck is drafted on the page of the node, the sheet on its own page.
	for kind, base := range map[Kind]string{DeckKind: "", SheetKind: "/sheet"} {
		at := "POST /progress/{node}" + base
		post(at+"/write", base, func(n string, r *http.Request) error { return w.Start(kind, n, r.PostFormValue("remark")) })
		post(at+"/approve", base, func(n string, _ *http.Request) error { return w.Approve(kind, n) })
		post(at+"/discard", base, func(n string, _ *http.Request) error { return w.Discard(kind, n) })
	}
}

type sheetPageData struct {
	Node     Node
	Written  bool
	HTML     string
	Parts    []Part  // the sheet, a part to a page
	Refs     string  // the paragraphs of the book the parts refer to
	Current  int     // the part shown, from 1
	Reading  Reading // how far the sheet was read, this part included
	Error    string
	Job      Job
	Draft    string // compiled draft
	Drafted  bool
	Problems []string
}

func (h handlers) sheet(rw http.ResponseWriter, r *http.Request) {
	n, ok := h.progress.Graph.Node(r.PathValue("node"))
	if !ok {
		web.NotFound(rw, r)
		return
	}
	d := sheetPageData{Node: n}
	var err error
	if d.Written, err = h.progress.HasSheet(n.ID); err != nil {
		fail(rw, r, err)
		return
	}
	if d.HTML, err = h.progress.Sheet(r.Context(), n.ID); err != nil {
		slog.Warn(fmt.Sprintf("study: sheet %s: %v", n.ID, err))
		d.Error = err.Error()
	}
	d.Parts, d.Refs = SplitParts(d.HTML)
	asked, _ := strconv.Atoi(r.URL.Query().Get("partie"))
	d.Current = clampPart(asked, len(d.Parts))
	if d.Written && d.Error == "" { // the book's passage is not the sheet: only the sheet is read
		if err := h.progress.MarkRead(n.ID, d.Current, len(d.Parts)); err != nil {
			fail(rw, r, err)
			return
		}
		if d.Reading, err = h.progress.Reading(n.ID); err != nil {
			fail(rw, r, err)
			return
		}
	}
	if !d.Written {
		draft, job, err := h.writer.Draft(SheetKind, n.ID)
		if err != nil {
			fail(rw, r, err)
			return
		}
		d.Job = job
		if draft != "" {
			d.Drafted = true
			d.Draft, d.Problems = h.progress.CheckSheet(r.Context(), draft)
		}
	}
	// The page holds compiled documents: no script of theirs may run.
	rw.Header().Set("Content-Security-Policy", "script-src 'self'; object-src 'none'; base-uri 'none'")
	if r.URL.Query().Get("fragment") != "" { // the sheet beside the tutor
		render(rw, r, sheetFragment(d))
		return
	}
	render(rw, r, sheetPage(d))
}

func (h handlers) pdf(rw http.ResponseWriter, r *http.Request) {
	id := r.PathValue("node")
	if _, ok := h.progress.Graph.Node(id); !ok {
		web.NotFound(rw, r)
		return
	}
	pdf, err := h.progress.SheetPDF(r.Context(), id)
	if err != nil {
		fail(rw, r, err)
		return
	}
	rw.Header().Set("Content-Type", "application/pdf")
	rw.Header().Set("Content-Disposition", `inline; filename="`+id+`.pdf"`)
	_, _ = rw.Write(pdf)
}

type handlers struct {
	progress *Progress
	writer   *Writer
}

func (h handlers) list(rw http.ResponseWriter, r *http.Request) {
	views, err := h.progress.All()
	if err != nil {
		fail(rw, r, err)
		return
	}
	now := time.Now()
	d := progressData{Vue: vue(r.URL.Query().Get("vue")), Views: views, Chapters: h.progress.Chapters(views)}
	if d.Activity, err = h.progress.Activity(now); err != nil {
		fail(rw, r, err)
		return
	}
	d.Weeks = viz.Weeks(d.Activity.Days, now, 26)
	d.Streak = viz.Streak(d.Activity.Days, now)
	if h.progress.Taken != nil {
		if d.Taken, err = h.progress.Taken(); err != nil {
			fail(rw, r, err)
			return
		}
	}
	var weak []string
	if h.progress.Weak != nil {
		if weak, err = h.progress.Weak(); err != nil {
			fail(rw, r, err)
			return
		}
	}
	d.Gaps = Gaps(views, weak)
	goals, _, err := LoadGoals(h.progress.Course)
	if err != nil {
		slog.Warn("goals", "course", h.progress.Course, "err", err) // the usual goals stand in
	}
	d.Milestones = Milestones(goals, views, d.Chapters, d.Activity, d.Streak, d.Taken)
	d.Groups = GroupMilestones(d.Milestones)
	if d.Vue == "carte" {
		d.Map = NewMap(views)
	}
	render(rw, r, listPage(d))
}

type nodePageData struct {
	View     View
	Requires []Node
	History  []Point
	Deck     Deck
	DeckErr  string
	Job      Job
	Draft    []Card
	Problems []string
	Written  bool // the sheet exists
	Reading  Reading
	Closed   bool // the gate is closed: no new lesson is started
	State    lessonState
	Tile     templ.Component // the deck, as in the list of decks; nil when the lesson has none
	Notes    TutorNotes
	Exams    []string
	Chapter  string
}

func (h handlers) node(rw http.ResponseWriter, r *http.Request) {
	id := r.PathValue("node")
	if _, ok := h.progress.Graph.Node(id); !ok {
		web.NotFound(rw, r)
		return
	}
	var d nodePageData
	var err error
	if d.View, err = h.progress.Show(id); err != nil {
		fail(rw, r, err)
		return
	}
	d.Chapter = h.progress.label(stem(d.View.Node.Source))
	for _, req := range d.View.Node.Requires {
		n, _ := h.progress.Graph.Node(req)
		d.Requires = append(d.Requires, n)
	}
	if d.History, err = h.progress.History(id); err != nil {
		fail(rw, r, err)
		return
	}
	if d.Deck, err = h.progress.Deck(id); err != nil {
		d.DeckErr = err.Error()
	}
	if d.Written, err = h.progress.HasSheet(id); err != nil {
		fail(rw, r, err)
		return
	}
	if d.Reading, err = h.progress.Reading(id); err != nil {
		fail(rw, r, err)
		return
	}
	if h.progress.Closed != nil {
		if d.Closed, err = h.progress.Closed(); err != nil {
			fail(rw, r, err)
			return
		}
	}
	d.State = stateOf(d.View, d.Closed)
	d.Notes = ParseNotes(d.View.State.Notes)
	if h.progress.Tile != nil {
		if d.Tile, err = h.progress.Tile(id); err != nil {
			fail(rw, r, err)
			return
		}
	}
	if h.progress.Exams != nil {
		if d.Exams, err = h.progress.Exams(id); err != nil {
			fail(rw, r, err)
			return
		}
	}
	draft, job, err := h.writer.Draft(DeckKind, id)
	if err != nil {
		fail(rw, r, err)
		return
	}
	d.Job = job
	if draft != "" {
		d.Draft, d.Problems = CheckDeck(draft)
	}
	render(rw, r, nodePage(d))
}

func render(rw http.ResponseWriter, r *http.Request, c templ.Component) {
	rw.Header().Set("Content-Type", "text/html; charset=utf-8")
	rw.Header().Set("Cache-Control", "no-store")
	if err := c.Render(r.Context(), rw); err != nil {
		slog.Warn(fmt.Sprintf("study: render: %v", err))
	}
}

func fail(rw http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, ErrRefused) {
		web.Error(rw, r, http.StatusConflict, Reason(err))
		return
	}
	web.Fail(rw, r, fmt.Errorf("study: %w", err))
}

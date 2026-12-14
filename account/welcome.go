package account

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"digital-aristotle/claude"
	"digital-aristotle/web"
)

// lastStep is the number of steps of the welcome tour.
const lastStep = 4

// welcomeData is what a step of the tour draws.
type welcomeData struct {
	Step    int
	Courses []Course
	Claude  *claudeData // the account of the student, on the third step
	Admin   bool        // may skip the connection, to try the site
}

// Connected reports whether the Claude account of the student is signed in.
func (d welcomeData) Connected() bool {
	return d.Claude != nil && d.Claude.StatusErr == "" && d.Claude.Status.LoggedIn
}

// welcome shows a step of the tour: the whole page, or only the step for htmx.
func (a *Web) welcome(w http.ResponseWriter, r *http.Request, u User, step int, fragment bool) {
	d := welcomeData{Step: min(max(step, 1), lastStep), Admin: u.Admin || a.AllowSkip}
	if a.Claude != nil && d.Step >= 3 {
		d.Claude = a.claudeData(r.Context(), u, accountNotes{})
	}
	// The last step is for those whose Claude is connected: the tour does not end without it.
	if a.Claude != nil && d.Step == lastStep && !d.Connected() {
		d.Step = 3
	}
	var err error
	if d.Courses, err = a.Open(u); err != nil {
		fail(w, r, err)
		return
	}
	if fragment {
		render(w, r, http.StatusOK, welcomeStep(d))
		return
	}
	render(w, r, http.StatusOK, welcomePage(d))
}

// connectBox answers a request about the connection to Claude from the third step.
func (a *Web) connectBox(w http.ResponseWriter, r *http.Request, u User) {
	d := welcomeData{Step: 3, Admin: u.Admin || a.AllowSkip, Claude: a.claudeData(r.Context(), u, accountNotes{})}
	render(w, r, http.StatusOK, connectBox(d))
}

func (a *Web) mountWelcome(mux *http.ServeMux, post func(string, http.HandlerFunc)) {
	if a.Claude == nil {
		return
	}
	mux.HandleFunc("GET /bienvenue", a.Require(func(w http.ResponseWriter, r *http.Request, u User) {
		step, _ := strconv.Atoi(r.URL.Query().Get("step"))
		a.welcome(w, r, u, step, false)
	}))
	mux.HandleFunc("GET /bienvenue/step/{n}", a.Require(func(w http.ResponseWriter, r *http.Request, u User) {
		step, _ := strconv.Atoi(r.PathValue("n"))
		a.welcome(w, r, u, step, true)
	}))
	// The page asks again while the sign-in runs: nothing to change is an empty answer.
	mux.HandleFunc("GET /bienvenue/claude", a.Require(func(w http.ResponseWriter, r *http.Request, u User) {
		conn := a.Claude.Of(u.Name)
		if st := conn.State(); r.URL.Query().Has("shown") && st.Running && st.URL != "" {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		a.connectBox(w, r, u)
	}))
	again := func(w http.ResponseWriter, r *http.Request, u User) {
		if r.Header.Get("HX-Request") == "" {
			http.Redirect(w, r, "/bienvenue?step=3", http.StatusSeeOther)
			return
		}
		a.connectBox(w, r, u)
	}
	post("POST /bienvenue/claude/login", a.Require(func(w http.ResponseWriter, r *http.Request, u User) {
		if err := a.Claude.Of(u.Name).Begin(); err != nil {
			fail(w, r, err)
			return
		}
		again(w, r, u)
	}))
	post("POST /bienvenue/claude/code", a.Require(func(w http.ResponseWriter, r *http.Request, u User) {
		// A wrong code is told by the connection itself, which ends with an error.
		_ = a.Claude.Of(u.Name).Code(r.PostFormValue("code"))
		again(w, r, u)
	}))
	post("POST /bienvenue/claude/cancel", a.Require(func(w http.ResponseWriter, r *http.Request, u User) {
		a.Claude.Of(u.Name).Cancel()
		again(w, r, u)
	}))
	// To try the site without a Claude account: the line at the top of the pages stays.
	post("POST /bienvenue/skip", a.Require(func(w http.ResponseWriter, r *http.Request, u User) {
		if !u.Admin && !a.AllowSkip {
			web.Error(w, r, http.StatusForbidden, "Seuls les administrateurs peuvent passer cette étape.")
			return
		}
		if err := a.Store.SetOnboarded(u.Name); err != nil {
			fail(w, r, err)
			return
		}
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}))
	post("POST /bienvenue/done", a.Require(func(w http.ResponseWriter, r *http.Request, u User) {
		st, err := a.Claude.Of(u.Name).Client.Status(r.Context())
		if err != nil || !st.LoggedIn {
			http.Redirect(w, r, "/bienvenue?step=3", http.StatusSeeOther)
			return
		}
		if err := a.Store.SetOnboarded(u.Name); err != nil {
			fail(w, r, err)
			return
		}
		to := "/"
		if course := r.PostFormValue("course"); course != "" {
			to = "/c/" + url.PathEscape(course) + "/"
		}
		http.Redirect(w, r, to, http.StatusSeeOther)
	}))
	// A line at the top of every page when the account is not signed in any more.
	mux.HandleFunc("GET /account/claude/banner", a.Require(func(w http.ResponseWriter, r *http.Request, u User) {
		here := r.Header.Get("HX-Current-URL")
		quiet := strings.Contains(here, "/bienvenue") || strings.Contains(here, "/account")
		var err error
		if !quiet && a.Connected != nil {
			err = a.Connected(r.Context(), u.Name)
		}
		if err == nil {
			render(w, r, http.StatusOK, claudeBanner(""))
			return
		}
		render(w, r, http.StatusOK, claudeBanner(claude.Explain(err)))
	}))
}

// needsTour reports whether a student has to go through the tour before anything else.
func (a *Web) needsTour(u User) bool {
	return a.Onboarding && a.Claude != nil && !a.Store.Onboarded(u.Name)
}

// Tour sends a student who did not do the tour to it, and reports whether it did.
func (a *Web) Tour(w http.ResponseWriter, r *http.Request, u User) bool {
	if !a.needsTour(u) {
		return false
	}
	if r.Method == http.MethodGet || r.Method == http.MethodHead {
		http.Redirect(w, r, "/bienvenue", http.StatusSeeOther)
	} else {
		web.Error(w, r, http.StatusForbidden, "Fais d'abord la présentation, elle se trouve sur la page de bienvenue.")
	}
	return true
}

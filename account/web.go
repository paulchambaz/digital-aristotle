package account

import (
	"context"
	"errors"
	"log"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/a-h/templ"

	"digital-aristotle/claude"
	"digital-aristotle/personalize"
	"digital-aristotle/web"
)

const cookie = "session"

// Course is one entry of the lists of courses.
type Course struct{ Name, Title string }

// Web serves the pages of the accounts.
type Web struct {
	Store   *Store
	Courses func() ([]Course, error) // every course there is
	// Created, if set, is called with each new account.
	Created func(User) error
	// Claude, if set, is the connection of the server to Claude Code, shown to the administrators.
	Claude *claude.Connection
	// Personalize, if set, lets the students allowed to change their copy of a course.
	Personalize *personalize.Service
}

// User returns who sends the request.
func (a *Web) User(r *http.Request) (User, bool, error) {
	c, err := r.Cookie(cookie)
	if err != nil {
		return User{}, false, nil
	}
	return a.Store.Session(c.Value)
}

// Require serves only who is signed in, the others are sent to /login.
func (a *Web) Require(next func(http.ResponseWriter, *http.Request, User)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, ok, err := a.User(r)
		switch {
		case err != nil:
			fail(w, err)
		case ok:
			r = r.WithContext(web.At(web.With(r.Context(), "", "", u.Name, u.Admin), r.URL.Path))
			next(w, r, u)
		case r.Method == http.MethodGet && r.Header.Get("Upgrade") == "":
			http.Redirect(w, r, "/login", http.StatusSeeOther)
		default:
			http.Error(w, "connexion nécessaire", http.StatusUnauthorized)
		}
	}
}

// Admin serves only an admin.
func (a *Web) Admin(next func(http.ResponseWriter, *http.Request, User)) http.HandlerFunc {
	return a.Require(func(w http.ResponseWriter, r *http.Request, u User) {
		if !u.Admin {
			http.Error(w, "réservé aux administrateurs", http.StatusForbidden)
			return
		}
		next(w, r, u)
	})
}

// Open returns the courses u may open.
func (a *Web) Open(u User) ([]Course, error) {
	all, err := a.Courses()
	if err != nil {
		return nil, err
	}
	var out []Course
	for _, c := range all {
		ok, err := a.Store.Allowed(u, c.Name)
		if err != nil {
			return nil, err
		}
		if ok {
			out = append(out, c)
		}
	}
	return out, nil
}

func setCookie(w http.ResponseWriter, r *http.Request, value string, age int) {
	http.SetCookie(w, &http.Cookie{Name: cookie, Value: value, Path: "/", MaxAge: age, HttpOnly: true,
		SameSite: http.SameSiteLaxMode, Secure: r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https"})
}

func (a *Web) enter(w http.ResponseWriter, r *http.Request, name, token string) {
	setCookie(w, r, token, int(lifetime.Seconds()))
	// The look chosen follows the student to this browser.
	if p, err := a.Store.Preferences(name); err == nil {
		setLook(w, p)
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// Mount adds the list of courses at /, signing in and out, and the admin pages.
func (a *Web) Mount(mux *http.ServeMux) {
	post := func(pattern string, handler http.HandlerFunc) {
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
			if err := r.ParseForm(); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			handler(w, r)
		})
	}

	mux.HandleFunc("GET /{$}", a.Require(func(w http.ResponseWriter, r *http.Request, u User) {
		courses, err := a.Open(u)
		if err != nil {
			fail(w, err)
			return
		}
		render(w, r, http.StatusOK, coursesPage(courses))
	}))

	mux.HandleFunc("GET /login", func(w http.ResponseWriter, r *http.Request) {
		render(w, r, http.StatusOK, loginPage("", ""))
	})
	post("POST /login", func(w http.ResponseWriter, r *http.Request) {
		name := r.PostFormValue("name")
		token, err := a.Store.Login(name, r.PostFormValue("password"))
		switch {
		case errors.Is(err, ErrRefused):
			render(w, r, http.StatusForbidden, loginPage(name, Reason(err)))
		case err != nil:
			fail(w, err)
		default:
			a.enter(w, r, name, token)
		}
	})

	mux.HandleFunc("GET /signup", func(w http.ResponseWriter, r *http.Request) {
		render(w, r, http.StatusOK, signupPage("", r.URL.Query().Get("code"), ""))
	})
	post("POST /signup", func(w http.ResponseWriter, r *http.Request) {
		name, code, password := r.PostFormValue("name"), r.PostFormValue("code"), r.PostFormValue("password")
		var u User
		err := error(nil)
		if password != r.PostFormValue("again") {
			err = refuse("les deux mots de passe diffèrent")
		} else {
			u, err = a.Store.SignUp(name, password, code)
		}
		if errors.Is(err, ErrRefused) {
			render(w, r, http.StatusForbidden, signupPage(name, code, Reason(err)))
			return
		}
		if err == nil && a.Created != nil {
			err = a.Created(u)
		}
		var token string
		if err == nil {
			token, err = a.Store.Start(u.Name)
		}
		if err != nil {
			fail(w, err)
			return
		}
		a.enter(w, r, u.Name, token)
	})

	post("POST /logout", func(w http.ResponseWriter, r *http.Request) {
		if c, err := r.Cookie(cookie); err == nil {
			if err := a.Store.Logout(c.Value); err != nil {
				fail(w, err)
				return
			}
		}
		setCookie(w, r, "", -1)
		http.Redirect(w, r, "/login", http.StatusSeeOther)
	})

	mux.HandleFunc("GET /account", a.Require(func(w http.ResponseWriter, r *http.Request, u User) {
		a.showAccount(w, r, u, accountNotes{Saved: r.URL.Query().Get("saved"), Checking: r.URL.Query().Has("checking")}, http.StatusOK)
	}))
	post("POST /account/password", a.Require(func(w http.ResponseWriter, r *http.Request, u User) {
		var err error
		if r.PostFormValue("password") != r.PostFormValue("again") {
			err = refuse("les deux mots de passe diffèrent")
		} else {
			err = a.Store.SetPassword(u.Name, r.PostFormValue("old"), r.PostFormValue("password"))
		}
		if errors.Is(err, ErrRefused) {
			a.showAccount(w, r, u, accountNotes{Problem: Reason(err)}, http.StatusForbidden)
			return
		}
		var token string
		if err == nil {
			token, err = a.Store.Start(u.Name)
		}
		if err != nil {
			fail(w, err)
			return
		}
		// The password changed, so the session did: the cookie is renewed, and the page says so.
		setCookie(w, r, token, int(lifetime.Seconds()))
		http.Redirect(w, r, "/account?saved=password#securite", http.StatusSeeOther)
	}))
	post("POST /account/preferences", a.Require(func(w http.ResponseWriter, r *http.Request, u User) {
		p, err := a.Store.Preferences(u.Name)
		if err != nil {
			fail(w, err)
			return
		}
		section := r.PostFormValue("section")
		if err := p.Apply(section, r.PostForm); errors.Is(err, ErrRefused) {
			a.showAccount(w, r, u, accountNotes{Problem: Reason(err)}, http.StatusBadRequest)
			return
		}
		if err := a.Store.SetPreferences(u.Name, p); errors.Is(err, ErrRefused) {
			a.showAccount(w, r, u, accountNotes{Problem: Reason(err)}, http.StatusBadRequest)
			return
		} else if err != nil {
			fail(w, err)
			return
		}
		setLook(w, p)
		http.Redirect(w, r, "/account?saved="+section+"#"+section, http.StatusSeeOther)
	}))
	post("POST /account/sessions", a.Require(func(w http.ResponseWriter, r *http.Request, u User) {
		c, err := r.Cookie(cookie)
		if err != nil {
			http.Error(w, "connexion nécessaire", http.StatusUnauthorized)
			return
		}
		if _, err := a.Store.EndOthers(u.Name, c.Value); err != nil {
			fail(w, err)
			return
		}
		http.Redirect(w, r, "/account?saved=sessions#securite", http.StatusSeeOther)
	}))

	if a.Personalize != nil {
		// What the student may change is their own copy of a course they can open.
		course := func(next func(http.ResponseWriter, *http.Request, User, Course)) http.HandlerFunc {
			return a.Require(func(w http.ResponseWriter, r *http.Request, u User) {
				open, err := a.Open(u)
				if err != nil {
					fail(w, err)
					return
				}
				i := slices.IndexFunc(open, func(c Course) bool { return c.Name == r.PathValue("course") })
				if i < 0 {
					http.NotFound(w, r)
					return
				}
				next(w, r, u, open[i])
			})
		}
		// The page of one course: what to ask, what was asked, how to go back.
		showCustom := func(w http.ResponseWriter, r *http.Request, u User, c Course, problem string, status int) {
			allowed, err := a.Store.CanCustomize(u)
			if err == nil {
				var d customData
				if d, err = a.customData(u, c, allowed); err == nil {
					d.Problem = problem
					render(w, r, status, customPage(d))
					return
				}
			}
			fail(w, err)
		}
		customize := func(w http.ResponseWriter, r *http.Request, u User, c Course, do func() error) {
			allowed, err := a.Store.CanCustomize(u)
			if err == nil && !allowed {
				err = personalize.Refused
			}
			if err == nil {
				err = do()
			}
			if errors.Is(err, personalize.Refused) {
				reason := "Un administrateur doit d'abord t'autoriser à personnaliser tes cours."
				if allowed {
					reason = personalize.Reason(err)
				}
				showCustom(w, r, u, c, reason, http.StatusForbidden)
				return
			}
			if err != nil {
				fail(w, err)
				return
			}
			http.Redirect(w, r, "/account/courses/"+c.Name, http.StatusSeeOther)
		}
		mux.HandleFunc("GET /account/courses/{course}", course(func(w http.ResponseWriter, r *http.Request, u User, c Course) {
			showCustom(w, r, u, c, "", http.StatusOK)
		}))
		// The card alone, which the page asks for again while Claude works.
		mux.HandleFunc("GET /account/courses/{course}/card", course(func(w http.ResponseWriter, r *http.Request, u User, c Course) {
			allowed, err := a.Store.CanCustomize(u)
			if err == nil {
				var d customData
				if d, err = a.customData(u, c, allowed); err == nil {
					render(w, r, http.StatusOK, customCard(d))
					return
				}
			}
			fail(w, err)
		}))
		post("POST /account/courses/{course}/customize", course(func(w http.ResponseWriter, r *http.Request, u User, c Course) {
			customize(w, r, u, c, func() error { return a.Personalize.Start(u.Name, c.Name, r.PostFormValue("request")) })
		}))
		post("POST /account/courses/{course}/undo", course(func(w http.ResponseWriter, r *http.Request, u User, c Course) {
			customize(w, r, u, c, func() error { return a.Personalize.Undo(u.Name, c.Name) })
		}))
		post("POST /account/courses/{course}/reset", course(func(w http.ResponseWriter, r *http.Request, u User, c Course) {
			customize(w, r, u, c, func() error { return a.Personalize.Reset(u.Name, c.Name) })
		}))
	}

	// The account of Claude Code is the server's, so only an administrator sees it.
	if a.Claude != nil {
		mux.HandleFunc("GET /account/claude", a.Admin(func(w http.ResponseWriter, r *http.Request, _ User) {
			render(w, r, http.StatusOK, claudeCard(a.claudeData(r.Context(), accountNotes{Checking: r.URL.Query().Has("checking")})))
		}))
		post("POST /account/claude/test", a.Admin(func(w http.ResponseWriter, r *http.Request, u User) {
			notes := accountNotes{Tested: true}
			if err := a.Claude.Client.Check(r.Context()); err != nil {
				log.Printf("account: claude check: %v", err)
				notes.TestError = "Claude Code n'a pas répondu. Reconnecte-le, ou regarde le journal du serveur."
			}
			a.showAccount(w, r, u, notes, http.StatusOK)
		}))
		post("POST /account/claude/login", a.Admin(func(w http.ResponseWriter, r *http.Request, _ User) {
			if err := a.Claude.Begin(); err != nil {
				fail(w, err)
				return
			}
			http.Redirect(w, r, "/account?checking=1#claude", http.StatusSeeOther)
		}))
		post("POST /account/claude/code", a.Admin(func(w http.ResponseWriter, r *http.Request, u User) {
			if err := a.Claude.Code(r.PostFormValue("code")); err != nil {
				a.showAccount(w, r, u, accountNotes{Problem: err.Error()}, http.StatusBadRequest)
				return
			}
			http.Redirect(w, r, "/account?checking=1#claude", http.StatusSeeOther)
		}))
		post("POST /account/claude/model", a.Admin(func(w http.ResponseWriter, r *http.Request, u User) {
			if err := a.Claude.Client.Model.Set(r.PostFormValue("model")); err != nil {
				a.showAccount(w, r, u, accountNotes{Problem: err.Error()}, http.StatusBadRequest)
				return
			}
			http.Redirect(w, r, "/account#claude", http.StatusSeeOther)
		}))
		post("POST /account/claude/cancel", a.Admin(func(w http.ResponseWriter, r *http.Request, _ User) {
			a.Claude.Cancel()
			http.Redirect(w, r, "/account#claude", http.StatusSeeOther)
		}))
	}

	mux.HandleFunc("GET /admin", a.Admin(func(w http.ResponseWriter, r *http.Request, _ User) {
		d, err := a.adminData()
		if err != nil {
			fail(w, err)
			return
		}
		// The code just made is shown once, if it is a pending one.
		if code := r.URL.Query().Get("code"); slices.ContainsFunc(d.Invites, func(i Invite) bool { return i.Code == code }) {
			d.New = code
		}
		render(w, r, http.StatusOK, adminPage(d))
	}))
	post("POST /admin/access", a.Admin(func(w http.ResponseWriter, r *http.Request, _ User) {
		if err := a.Store.SetAccess(r.PostFormValue("user"), r.PostForm["course"]); err != nil {
			fail(w, err)
			return
		}
		if err := a.Store.SetCanCustomize(r.PostFormValue("user"), r.PostForm.Has("customize")); err != nil {
			fail(w, err)
			return
		}
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
	}))
	post("POST /admin/invite", a.Admin(func(w http.ResponseWriter, r *http.Request, _ User) {
		code, err := a.Store.Invite(r.PostFormValue("admin") != "", r.PostForm["course"])
		if err != nil {
			fail(w, err)
			return
		}
		http.Redirect(w, r, "/admin?code="+url.QueryEscape(code), http.StatusSeeOther)
	}))
	post("POST /admin/revoke", a.Admin(func(w http.ResponseWriter, r *http.Request, _ User) {
		if err := a.Store.Revoke(r.PostFormValue("code")); err != nil {
			fail(w, err)
			return
		}
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
	}))
}

type member struct {
	User    User
	Courses map[string]bool
	Custom  bool // may ask Claude to change their courses
}

type adminData struct {
	New     string // the code just made
	Courses []Course
	Members []member
	Invites []Invite
}

func (a *Web) adminData() (adminData, error) {
	var d adminData
	var err error
	if d.Courses, err = a.Courses(); err != nil {
		return d, err
	}
	if d.Invites, err = a.Store.Invites(); err != nil {
		return d, err
	}
	users, err := a.Store.Users()
	if err != nil {
		return d, err
	}
	for _, u := range users {
		open, err := a.Open(u)
		if err != nil {
			return d, err
		}
		m := member{User: u, Courses: map[string]bool{}}
		if m.Custom, err = a.Store.CanCustomize(u); err != nil {
			return d, err
		}
		for _, c := range open {
			m.Courses[c.Name] = true
		}
		d.Members = append(d.Members, m)
	}
	slices.SortFunc(d.Courses, func(x, y Course) int { return strings.Compare(x.Title, y.Title) })
	return d, nil
}

func render(w http.ResponseWriter, r *http.Request, status int, c templ.Component) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := c.Render(r.Context(), w); err != nil {
		log.Printf("account: render: %v", err)
	}
}

func fail(w http.ResponseWriter, err error) {
	log.Printf("account: %v", err)
	http.Error(w, "erreur interne, voir le journal", http.StatusInternalServerError)
}

// accountNotes is what the page of the account has to say besides the settings.
type accountNotes struct {
	Course    string // the course the problem is about
	Saved     string // the section just saved
	Problem   string
	Checking  bool // a sign-in is being followed: the card refreshes itself
	Tested    bool
	TestError string
}

type accountData struct {
	User    User
	Prefs   Preferences
	Courses []Course
	Notes   accountNotes
	Claude  *claudeData // for an administrator
	Custom  []customData
}

// customData is what the student sees of the copy of one course.
type customData struct {
	Course     Course
	Allowed    bool
	Customized bool
	State      personalize.State
	History    []personalize.Entry
	Problem    string
}

func (a *Web) customData(u User, c Course, allowed bool) (customData, error) {
	d := customData{Course: c, Allowed: allowed, Customized: a.Personalize.Customized(u.Name, c.Name), State: a.Personalize.State(u.Name, c.Name)}
	var err error
	d.History, err = a.Personalize.History(u.Name, c.Name)
	return d, err
}

type claudeData struct {
	Model     string
	Status    claude.Status
	StatusErr string
	Login     claude.Login
	Notes     accountNotes
}

func (a *Web) claudeData(ctx context.Context, notes accountNotes) *claudeData {
	d := &claudeData{Login: a.Claude.State(), Notes: notes, Model: a.Claude.Client.Model.ID()}
	status, err := a.Claude.Client.Status(ctx)
	if err != nil {
		log.Printf("account: claude status: %v", err)
		d.StatusErr = "Impossible de lire l'état de Claude Code."
	}
	d.Status = status
	return d
}

func (a *Web) showAccount(w http.ResponseWriter, r *http.Request, u User, notes accountNotes, status int) {
	prefs, err := a.Store.Preferences(u.Name)
	if err != nil {
		fail(w, err)
		return
	}
	courses, err := a.Open(u)
	if err != nil {
		fail(w, err)
		return
	}
	d := accountData{User: u, Prefs: prefs, Courses: courses, Notes: notes}
	if a.Personalize != nil {
		allowed, err := a.Store.CanCustomize(u)
		if err != nil {
			fail(w, err)
			return
		}
		for _, c := range courses {
			cd, err := a.customData(u, c, allowed)
			if err != nil {
				fail(w, err)
				return
			}
			if c.Name == notes.Course {
				cd.Problem = notes.Problem
			}
			d.Custom = append(d.Custom, cd)
		}
	}
	if u.Admin && a.Claude != nil {
		d.Claude = a.claudeData(r.Context(), notes)
	}
	render(w, r, status, accountPage(d))
}

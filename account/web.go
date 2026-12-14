package account

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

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
	// Claude, if set, lets each student connect their own Claude account: they pay for what they ask.
	Claude *claude.Connections
	// Onboarding makes each student go through the welcome tour, which ends with their Claude connected.
	Onboarding bool
	// Removed, if set, is called after an account was deleted, to remove what it did and to close it.
	Removed func(name string) error
	// Status, if set, lists what an administrator should know about the health of the site.
	Status func(ctx context.Context, u User) []StatusLine
	// Backup, if set, writes an archive of the data.
	Backup func(w io.Writer) error
	// Connected, if set, tells whether the Claude account of a student is signed in.
	Connected func(ctx context.Context, user string) error
	// Personalize, if set, lets the students change their copy of a course.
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
			fail(w, r, err)
		case ok:
			r = r.WithContext(web.At(web.With(r.Context(), "", "", u.Name, u.Admin), r.URL.Path))
			next(w, r, u)
		case r.Method == http.MethodGet && r.Header.Get("Upgrade") == "":
			http.Redirect(w, r, "/login", http.StatusSeeOther)
		default:
			web.Error(w, r, http.StatusUnauthorized, "Ta session a expiré. Reconnecte-toi.")
		}
	}
}

// Admin serves only an admin.
func (a *Web) Admin(next func(http.ResponseWriter, *http.Request, User)) http.HandlerFunc {
	return a.Require(func(w http.ResponseWriter, r *http.Request, u User) {
		if !u.Admin {
			web.Error(w, r, http.StatusForbidden, "Cette page est réservée aux administrateurs.")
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

// StatusLine is one thing the status page checks.
type StatusLine struct {
	Name, Detail string
	OK           bool
}

// missed counts a refusal against the address it came from.
func (a *Web) missed(from string, err error) {
	if errors.Is(err, ErrRefused) {
		if merr := a.Store.Missed(from); merr != nil {
			slog.Warn(fmt.Sprintf("account: attempts of %s: %v", from, merr))
		}
	}
}

func setCookie(w http.ResponseWriter, r *http.Request, value string, age int) {
	http.SetCookie(w, &http.Cookie{Name: cookie, Value: value, Path: "/", MaxAge: age, HttpOnly: true,
		SameSite: http.SameSiteLaxMode, Secure: web.Secured(r)})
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
				web.Error(w, r, http.StatusBadRequest, "Le formulaire n'a pas pu être lu.")
				return
			}
			handler(w, r)
		})
	}

	mux.HandleFunc("GET /{$}", a.Require(func(w http.ResponseWriter, r *http.Request, u User) {
		if a.Tour(w, r, u) {
			return
		}
		courses, err := a.Open(u)
		if err != nil {
			fail(w, r, err)
			return
		}
		render(w, r, http.StatusOK, coursesPage(courses))
	}))

	mux.HandleFunc("GET /vie-privee", func(w http.ResponseWriter, r *http.Request) {
		contacts, err := a.Store.Contacts()
		if err != nil {
			fail(w, r, err)
			return
		}
		render(w, r, http.StatusOK, privacyPage(contacts))
	})
	mux.HandleFunc("GET /login", func(w http.ResponseWriter, r *http.Request) {
		render(w, r, http.StatusOK, loginPage("", "", ""))
	})
	post("POST /login", func(w http.ResponseWriter, r *http.Request) {
		name := r.PostFormValue("name")
		from := web.Client(r)
		var token string
		err := a.Store.Tried(from)
		if err == nil {
			token, err = a.Store.Login(name, r.PostFormValue("password"))
			a.missed(from, err)
		}
		switch {
		case errors.Is(err, ErrRefused):
			render(w, r, http.StatusForbidden, loginPage(name, Reason(err), ""))
		case err != nil:
			fail(w, r, err)
		default:
			a.enter(w, r, name, token)
		}
	})

	// The page a person reaches with the link an administrator made for them.
	mux.HandleFunc("GET /reset", func(w http.ResponseWriter, r *http.Request) {
		code := r.URL.Query().Get("code")
		name, err := a.Store.ResetName(code)
		if errors.Is(err, ErrRefused) {
			render(w, r, http.StatusForbidden, resetPage("", code, Reason(err)))
			return
		}
		if err != nil {
			fail(w, r, err)
			return
		}
		render(w, r, http.StatusOK, resetPage(name, code, ""))
	})
	post("POST /reset", func(w http.ResponseWriter, r *http.Request) {
		code, password := r.PostFormValue("code"), r.PostFormValue("password")
		name, _ := a.Store.ResetName(code)
		var err error
		from := web.Client(r)
		if password != r.PostFormValue("again") {
			err = refuse("les deux mots de passe diffèrent")
		} else if err = a.Store.Tried(from); err == nil {
			_, err = a.Store.Reset(code, password)
			a.missed(from, err)
		}
		if errors.Is(err, ErrRefused) {
			render(w, r, http.StatusForbidden, resetPage(name, code, Reason(err)))
			return
		}
		if err != nil {
			fail(w, r, err)
			return
		}
		render(w, r, http.StatusOK, loginPage(name, "", "Ton mot de passe est changé. Connecte-toi avec le nouveau."))
	})

	mux.HandleFunc("GET /signup", func(w http.ResponseWriter, r *http.Request) {
		render(w, r, http.StatusOK, signupPage("", r.URL.Query().Get("code"), ""))
	})
	post("POST /signup", func(w http.ResponseWriter, r *http.Request) {
		name, code, password := r.PostFormValue("name"), r.PostFormValue("code"), r.PostFormValue("password")
		var u User
		err := error(nil)
		from := web.Client(r)
		if password != r.PostFormValue("again") {
			err = refuse("les deux mots de passe diffèrent")
		} else if err = a.Store.Tried(from); err == nil {
			u, err = a.Store.SignUp(name, password, code)
			a.missed(from, err)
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
			fail(w, r, err)
			return
		}
		a.enter(w, r, u.Name, token)
	})

	post("POST /logout", func(w http.ResponseWriter, r *http.Request) {
		if c, err := r.Cookie(cookie); err == nil {
			if err := a.Store.Logout(c.Value); err != nil {
				fail(w, r, err)
				return
			}
		}
		setCookie(w, r, "", -1)
		http.Redirect(w, r, "/login", http.StatusSeeOther)
	})

	mux.HandleFunc("GET /account", a.Require(func(w http.ResponseWriter, r *http.Request, u User) {
		a.showAccount(w, r, u, accountNotes{Saved: r.URL.Query().Get("saved"), Checking: r.URL.Query().Has("checking")}, http.StatusOK)
	}))
	post("POST /account/email", a.Admin(func(w http.ResponseWriter, r *http.Request, u User) {
		err := a.Store.SetEmail(u.Name, r.PostFormValue("email"))
		if errors.Is(err, ErrRefused) {
			a.showAccount(w, r, u, accountNotes{Problem: Reason(err)}, http.StatusForbidden)
			return
		}
		if err != nil {
			fail(w, r, err)
			return
		}
		http.Redirect(w, r, "/account?saved=email#profil", http.StatusSeeOther)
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
			fail(w, r, err)
			return
		}
		// The password changed, so the session did: the cookie is renewed, and the page says so.
		setCookie(w, r, token, int(lifetime.Seconds()))
		http.Redirect(w, r, "/account?saved=password#securite", http.StatusSeeOther)
	}))
	post("POST /account/preferences", a.Require(func(w http.ResponseWriter, r *http.Request, u User) {
		p, err := a.Store.Preferences(u.Name)
		if err != nil {
			fail(w, r, err)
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
			fail(w, r, err)
			return
		}
		setLook(w, p)
		http.Redirect(w, r, "/account?saved="+section+"#"+section, http.StatusSeeOther)
	}))
	post("POST /account/sessions", a.Require(func(w http.ResponseWriter, r *http.Request, u User) {
		c, err := r.Cookie(cookie)
		if err != nil {
			web.Error(w, r, http.StatusUnauthorized, "Ta session a expiré. Reconnecte-toi.")
			return
		}
		if _, err := a.Store.EndOthers(u.Name, c.Value); err != nil {
			fail(w, r, err)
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
					fail(w, r, err)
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
			d, err := a.customData(u, c)
			if err != nil {
				fail(w, r, err)
				return
			}
			d.Problem = problem
			render(w, r, status, customPage(d))
		}
		customize := func(w http.ResponseWriter, r *http.Request, u User, c Course, do func() error) {
			err := do()
			if errors.Is(err, personalize.Refused) {
				showCustom(w, r, u, c, personalize.Reason(err), http.StatusForbidden)
				return
			}
			if err != nil {
				fail(w, r, err)
				return
			}
			http.Redirect(w, r, "/account/courses/"+c.Name, http.StatusSeeOther)
		}
		mux.HandleFunc("GET /account/courses/{course}", course(func(w http.ResponseWriter, r *http.Request, u User, c Course) {
			showCustom(w, r, u, c, "", http.StatusOK)
		}))
		// The card alone, which the page asks for again while Claude works.
		mux.HandleFunc("GET /account/courses/{course}/card", course(func(w http.ResponseWriter, r *http.Request, u User, c Course) {
			d, err := a.customData(u, c)
			if err != nil {
				fail(w, r, err)
				return
			}
			render(w, r, http.StatusOK, customCard(d))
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

	a.mountWelcome(mux, post)
	// Each student connects their own Claude account.
	if a.Claude != nil {
		mux.HandleFunc("GET /account/claude", a.Require(func(w http.ResponseWriter, r *http.Request, u User) {
			render(w, r, http.StatusOK, claudeCard(a.claudeData(r.Context(), u, accountNotes{Checking: r.URL.Query().Has("checking")})))
		}))
		post("POST /account/claude/test", a.Require(func(w http.ResponseWriter, r *http.Request, u User) {
			notes := accountNotes{Tested: true}
			if err := a.Claude.Of(u.Name).Client.Check(r.Context()); err != nil {
				slog.Warn(fmt.Sprintf("account: claude check of %s: %v", u.Name, err))
				notes.TestError = claude.Explain(err)
			}
			a.showAccount(w, r, u, notes, http.StatusOK)
		}))
		post("POST /account/claude/login", a.Require(func(w http.ResponseWriter, r *http.Request, u User) {
			if err := a.Claude.Of(u.Name).Begin(); err != nil {
				fail(w, r, err)
				return
			}
			http.Redirect(w, r, "/account?checking=1#claude", http.StatusSeeOther)
		}))
		post("POST /account/claude/code", a.Require(func(w http.ResponseWriter, r *http.Request, u User) {
			if err := a.Claude.Of(u.Name).Code(r.PostFormValue("code")); err != nil {
				a.showAccount(w, r, u, accountNotes{Problem: err.Error()}, http.StatusBadRequest)
				return
			}
			http.Redirect(w, r, "/account?checking=1#claude", http.StatusSeeOther)
		}))
		post("POST /account/claude/model", a.Require(func(w http.ResponseWriter, r *http.Request, u User) {
			prefs, err := a.Store.Preferences(u.Name)
			if err == nil {
				prefs.ClaudeModel = r.PostFormValue("model")
				err = a.Store.SetPreferences(u.Name, prefs)
			}
			if errors.Is(err, ErrRefused) {
				a.showAccount(w, r, u, accountNotes{Problem: err.Error()}, http.StatusBadRequest)
				return
			}
			if err != nil {
				fail(w, r, err)
				return
			}
			http.Redirect(w, r, "/account#claude", http.StatusSeeOther)
		}))
		post("POST /account/claude/cancel", a.Require(func(w http.ResponseWriter, r *http.Request, u User) {
			a.Claude.Of(u.Name).Cancel()
			http.Redirect(w, r, "/account#claude", http.StatusSeeOther)
		}))
	}

	post("POST /admin/backup", a.Admin(func(w http.ResponseWriter, r *http.Request, _ User) {
		if a.Backup == nil {
			web.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/gzip")
		w.Header().Set("Content-Disposition", `attachment; filename="aristotle-`+time.Now().Format("20060102-150405")+`.tar.gz"`)
		if err := a.Backup(w); err != nil {
			slog.Error("backup", "err", err) // the download is already begun: it ends broken
		}
	}))
	mux.HandleFunc("GET /admin/status", a.Admin(func(w http.ResponseWriter, r *http.Request, u User) {
		var lines []StatusLine
		if a.Status != nil {
			lines = a.Status(r.Context(), u)
		}
		render(w, r, http.StatusOK, statusPage(lines))
	}))
	mux.HandleFunc("GET /admin", a.Admin(func(w http.ResponseWriter, r *http.Request, _ User) {
		d, err := a.adminData()
		if err != nil {
			fail(w, r, err)
			return
		}
		// The code just made is shown once, if it is a pending one.
		if code := r.URL.Query().Get("code"); slices.ContainsFunc(d.Invites, func(i Invite) bool { return i.Code == code }) {
			d.New = code
		}
		// The same for a link to choose a new password, made for one person.
		if code := r.URL.Query().Get("reset"); code != "" {
			if name, err := a.Store.ResetName(code); err == nil {
				d.Reset, d.ResetName = code, name
			}
		}
		render(w, r, http.StatusOK, adminPage(d))
	}))
	post("POST /admin/reset", a.Admin(func(w http.ResponseWriter, r *http.Request, _ User) {
		code, err := a.Store.ResetCode(r.PostFormValue("user"))
		if errors.Is(err, ErrRefused) {
			http.Redirect(w, r, "/admin", http.StatusSeeOther)
			return
		}
		if err != nil {
			fail(w, r, err)
			return
		}
		http.Redirect(w, r, "/admin?reset="+code+"#reset", http.StatusSeeOther)
	}))
	post("POST /admin/reset/cancel", a.Admin(func(w http.ResponseWriter, r *http.Request, _ User) {
		if err := a.Store.CancelReset(r.PostFormValue("user")); err != nil {
			fail(w, r, err)
			return
		}
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
	}))
	post("POST /admin/delete", a.Admin(func(w http.ResponseWriter, r *http.Request, u User) {
		name := r.PostFormValue("user")
		// The name is typed again: a deleted account takes its progress with it.
		switch {
		case name == "" || r.PostFormValue("confirm") != name:
			a.showAdmin(w, r, "Pour supprimer un compte, retape son nom dans la case.", http.StatusBadRequest)
			return
		case name == u.Name:
			a.showAdmin(w, r, "Tu ne peux pas supprimer ton propre compte.", http.StatusBadRequest)
			return
		}
		if err := a.Store.Delete(name); errors.Is(err, ErrRefused) {
			a.showAdmin(w, r, Reason(err), http.StatusBadRequest)
			return
		} else if err != nil {
			fail(w, r, err)
			return
		}
		if a.Removed != nil {
			if err := a.Removed(name); err != nil {
				fail(w, r, err)
				return
			}
		}
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
	}))
	post("POST /admin/access", a.Admin(func(w http.ResponseWriter, r *http.Request, _ User) {
		if err := a.Store.SetAccess(r.PostFormValue("user"), r.PostForm["course"]); err != nil {
			fail(w, r, err)
			return
		}
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
	}))
	post("POST /admin/invite", a.Admin(func(w http.ResponseWriter, r *http.Request, _ User) {
		code, err := a.Store.Invite(r.PostFormValue("admin") != "", r.PostForm["course"])
		if err != nil {
			fail(w, r, err)
			return
		}
		http.Redirect(w, r, "/admin?code="+url.QueryEscape(code), http.StatusSeeOther)
	}))
	post("POST /admin/revoke", a.Admin(func(w http.ResponseWriter, r *http.Request, _ User) {
		if err := a.Store.Revoke(r.PostFormValue("code")); err != nil {
			fail(w, r, err)
			return
		}
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
	}))
}

type member struct {
	ResetPending bool // a link to choose a new password was made and still works
	User         User
	Courses      map[string]bool
}

type adminData struct {
	Problem   string
	Reset     string // the code to choose a new password just made, and for whom
	ResetName string
	New       string // the code just made
	Courses   []Course
	Members   []member
	Invites   []Invite
}

// showAdmin draws the administration page with a problem told at its top.
func (a *Web) showAdmin(w http.ResponseWriter, r *http.Request, problem string, status int) {
	d, err := a.adminData()
	if err != nil {
		fail(w, r, err)
		return
	}
	d.Problem = problem
	render(w, r, status, adminPage(d))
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
		m := member{User: u, Courses: map[string]bool{}, ResetPending: a.Store.ResetPending(u.Name)}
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
		slog.Warn(fmt.Sprintf("account: render: %v", err))
	}
}

func fail(w http.ResponseWriter, r *http.Request, err error) {
	web.Fail(w, r, fmt.Errorf("account: %w", err))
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
	Email   string      // of an administrator
	Claude  *claudeData // for an administrator
	Custom  []customData
}

// customData is what the student sees of the copy of one course.
type customData struct {
	Course     Course
	Customized bool
	State      personalize.State
	History    []personalize.Entry
	Problem    string
}

func (a *Web) customData(u User, c Course) (customData, error) {
	d := customData{Course: c, Customized: a.Personalize.Customized(u.Name, c.Name), State: a.Personalize.State(u.Name, c.Name)}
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

func (a *Web) claudeData(ctx context.Context, u User, notes accountNotes) *claudeData {
	conn := a.Claude.Of(u.Name)
	d := &claudeData{Login: conn.State(), Notes: notes}
	if prefs, err := a.Store.Preferences(u.Name); err == nil {
		d.Model = prefs.ClaudeModel
	}
	status, err := conn.Client.Status(ctx)
	if err != nil {
		slog.Warn(fmt.Sprintf("account: claude status: %v", err))
		d.StatusErr = "Impossible de lire l'état de Claude Code."
	}
	d.Status = status
	return d
}

func (a *Web) showAccount(w http.ResponseWriter, r *http.Request, u User, notes accountNotes, status int) {
	prefs, err := a.Store.Preferences(u.Name)
	if err != nil {
		fail(w, r, err)
		return
	}
	courses, err := a.Open(u)
	if err != nil {
		fail(w, r, err)
		return
	}
	d := accountData{User: u, Prefs: prefs, Courses: courses, Notes: notes, Email: a.Store.Email(u.Name)}
	if a.Personalize != nil {
		for _, c := range courses {
			cd, err := a.customData(u, c)
			if err != nil {
				fail(w, r, err)
				return
			}
			if c.Name == notes.Course {
				cd.Problem = notes.Problem
			}
			d.Custom = append(d.Custom, cd)
		}
	}
	if a.Claude != nil {
		d.Claude = a.claudeData(r.Context(), u, notes)
	}
	render(w, r, status, accountPage(d))
}

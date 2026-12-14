package account

import (
	"errors"
	"log"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/a-h/templ"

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

func (a *Web) enter(w http.ResponseWriter, r *http.Request, token string) {
	setCookie(w, r, token, int(lifetime.Seconds()))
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
			a.enter(w, r, token)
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
		a.enter(w, r, token)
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
		render(w, r, http.StatusOK, accountPage(u, "", r.URL.Query().Get("done") != ""))
	}))
	post("POST /account/password", a.Require(func(w http.ResponseWriter, r *http.Request, u User) {
		var err error
		if r.PostFormValue("password") != r.PostFormValue("again") {
			err = refuse("les deux mots de passe diffèrent")
		} else {
			err = a.Store.SetPassword(u.Name, r.PostFormValue("old"), r.PostFormValue("password"))
		}
		if errors.Is(err, ErrRefused) {
			render(w, r, http.StatusForbidden, accountPage(u, Reason(err), false))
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
		http.Redirect(w, r, "/account?done=1", http.StatusSeeOther)
	}))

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

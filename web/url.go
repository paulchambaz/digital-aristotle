package web

import (
	"context"
	"log"
	"net/http"
	"strings"

	"github.com/a-h/templ"
)

type baseKey struct{}

type session struct {
	base, course, title, user, path string
	admin                           bool
}

// With records where the pages of this request are mounted and who reads them.
func With(ctx context.Context, base, course, user string, admin bool) context.Context {
	return context.WithValue(ctx, baseKey{}, session{base: base, course: course, user: user, admin: admin, path: of(ctx).path})
}

// Titled records the title of the course of the request. Call it after With.
func Titled(ctx context.Context, title string) context.Context {
	s := of(ctx)
	s.title = title
	return context.WithValue(ctx, baseKey{}, s)
}

// Title is the title of the course of the request, empty outside a course.
func Title(ctx context.Context) string { return of(ctx).title }

func of(ctx context.Context) session {
	s, _ := ctx.Value(baseKey{}).(session)
	return s
}

// URL is path under the course of the request: "/c/latin" + path.
func URL(ctx context.Context, path string) string { return of(ctx).base + path }

// Link is URL for an href or an action.
func Link(ctx context.Context, path string) templ.SafeURL { return templ.SafeURL(URL(ctx, path)) }

// Admin reports whether the reader may change the courses.
func Admin(ctx context.Context) bool { return of(ctx).admin }

// Redirect sends a form back to a page of the course.
func Redirect(w http.ResponseWriter, r *http.Request, path string) {
	http.Redirect(w, r, URL(r.Context(), path), http.StatusSeeOther)
}

// At records the path asked for, to mark where the reader is.
func At(ctx context.Context, path string) context.Context {
	s := of(ctx)
	s.path = path
	return context.WithValue(ctx, baseKey{}, s)
}

// current tells whether the page asked for is the one of path, or under it. A lesson and its
// sheet belong to Cours, the tutor of a lesson to Tuteur, and the map and the exam results to
// Progrès.
func current(ctx context.Context, path string) bool {
	s := of(ctx)
	at := s.path
	switch {
	case strings.HasSuffix(at, "/tutor"):
		return strings.HasSuffix(path, "/tutor")
	case strings.HasPrefix(at, s.base+"/progress/"):
		return path == s.base+"/lessons"
	case path == s.base+"/progress":
		return at == path || at == s.base+"/map" || at == s.base+"/profile"
	case path == s.base+"/" || path == "/":
		return at == path
	}
	return at == path || strings.HasPrefix(at, path+"/")
}

// Error answers with a page saying what went wrong.
func Error(w http.ResponseWriter, r *http.Request, status int, message string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = errorPage(status, message).Render(r.Context(), w) // the client may be gone
}

// Fail logs an unexpected error and tells the reader without the detail.
func Fail(w http.ResponseWriter, r *http.Request, err error) {
	log.Print(err)
	Error(w, r, http.StatusInternalServerError, "Quelque chose s'est mal passé. Réessaie ; si cela continue, le détail est dans le journal du serveur.")
}

// NotFound is the page of an address that leads nowhere.
func NotFound(w http.ResponseWriter, r *http.Request) {
	Error(w, r, http.StatusNotFound, "Cette page n'existe pas.")
}

type themeKey struct{}

// WithTheme records the look the student chose: light or dark, anything else follows the system.
func WithTheme(ctx context.Context, theme string) context.Context {
	if theme != "light" && theme != "dark" {
		theme = "auto"
	}
	return context.WithValue(ctx, themeKey{}, theme)
}

// Theme is auto, light or dark.
func Theme(ctx context.Context) string {
	t, _ := ctx.Value(themeKey{}).(string)
	if t == "" {
		return "auto"
	}
	return t
}

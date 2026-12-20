// Package builder is where an admin makes a course with Claude: a conversation
// that writes it, a check, and its publication.
package builder

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/a-h/templ"

	"digital-aristotle/account"
	"digital-aristotle/chat"
	"digital-aristotle/verify"
	"digital-aristotle/web"
)

const agentName = "builder"

const maxUpload = 100 << 20

// Config is what a Service needs.
type Config struct {
	Claude       chat.Asker
	Courses      string // directory of the published courses
	Dir          string // one working directory per course: TODO.md, sources/, matiere/
	Chats        string // conversations
	Instructions string
	Template     []byte // typ/template.typ of a new course
	Exe, Typst   string
	// Verify, when it can run, checks the exercises of the banks; Python is given to the check command.
	Verify verify.Checker
	// Lean, if set, is the Lean project with Mathlib, shared by every course, in the data of the
	// site (Data): the builder installs it there once, then proves statements with it.
	Lean, Data string
	// Published, if set, is called when a course appears or changes.
	Published func(course string)
	// OpenToAll, if set, gives every student access to a course.
	OpenToAll func(course string) error
}

// Service serves the pages under /admin/courses.
type Service struct {
	Config
	chats *chat.Service
}

var validName = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// New prepares the builder.
func New(c Config) (*Service, error) {
	var err error
	if c.Dir, err = filepath.Abs(c.Dir); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(c.Dir, 0o700); err != nil {
		return nil, err
	}
	s := &Service{Config: c}
	s.chats, err = chat.New(c.Claude, c.Chats, "/admin/chat", chat.Agent{
		Name:  agentName,
		Title: "Claude",
		Intro: "Dis-lui ce que tu veux construire ou changer.",
		Quick: []chat.Quick{
			{Label: "Prépare un plan de cours", Draft: "Prépare un plan de cours pour cette matière : "},
			{Label: "Écris la prochaine leçon", Draft: "Écris la prochaine leçon de la liste, avec sa fiche et ses cartes."},
			{Label: "Utilise le PDF que j'ai déposé", Draft: "Utilise le fichier que j'ai déposé dans les ressources pour "},
			{Label: "Relis la dernière fiche", Draft: "Relis la dernière fiche écrite et corrige ce qui ne va pas."},
		}, Instructions: c.Instructions, Dir: c.Dir,
		Allow: func(name string) error {
			_, err := s.workdir(name)
			return err
		},
		Workdir: s.workdir,
		System:  s.system,
	})
	return s, err
}

func valid(name string) bool { return len(name) <= 32 && validName.MatchString(name) }

func (s *Service) published(name string) bool {
	_, err := os.Stat(filepath.Join(s.Courses, name))
	return err == nil
}

// workdir is where Claude works on a course. Its path never changes, so that the
// conversation can be resumed: once published, matiere is a link to the course.
func (s *Service) workdir(name string) (string, error) {
	if !valid(name) {
		return "", fmt.Errorf("builder: bad course name %q", name)
	}
	dir := filepath.Join(s.Dir, name)
	matiere := filepath.Join(dir, "matiere")
	if _, err := os.Lstat(matiere); err == nil {
		return dir, nil
	}
	if !s.published(name) {
		return "", fmt.Errorf("builder: unknown course %q", name)
	}
	// A course made outside the site.
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	target, err := filepath.Abs(filepath.Join(s.Courses, name))
	if err != nil {
		return "", err
	}
	return dir, os.Symlink(target, matiere)
}

func (s *Service) system(name string) (string, error) {
	state := "pas encore publiée"
	if s.published(name) {
		state = "déjà publiée : les élèves la voient"
	}
	python := ""
	if s.Verify.Python != "" {
		python = fmt.Sprintf(" -python '%s'", s.Verify.Python)
	}
	text := fmt.Sprintf("# La matière en cours\n\nNom : %s, %s.\nVérification : `'%s' course check -typst '%s'%s matiere`", name, state, s.Exe, s.Typst, python)
	if s.Verify.Python == "" {
		text += "\nPas de vérificateur sur ce serveur : les banques d'exercices ne sont pas vérifiées, écris-les quand même avec soin."
	}
	// Mathlib compiled in the project: read at each conversation, so that an install counts at once.
	_, err := os.Stat(filepath.Join(s.Lean, ".lake", "packages", "mathlib", ".lake", "build"))
	switch {
	case s.Lean == "":
	case err == nil:
		text += fmt.Sprintf("\nLean et Mathlib : `'%s' lean check -dir '%s' fichier.lean`", s.Exe, s.Lean)
	default:
		text += fmt.Sprintf("\nLean et Mathlib ne sont pas encore installés. Ils sont partagés par toutes les matières : "+
			"installe-les une seule fois, avec exactement `'%s' lean install -data '%s'` (plusieurs Go, quelques minutes), jamais ailleurs.", s.Exe, s.Data)
	}
	return text, nil
}

// Create starts a course that is not published yet.
func (s *Service) Create(name, title string) error {
	switch {
	case !valid(name):
		return refuse("le nom : minuscules sans accent, chiffres et tirets, 32 au plus")
	case strings.TrimSpace(title) == "":
		return refuse("il faut un titre")
	case s.published(name):
		return refuse("la matière %s existe déjà", name)
	}
	dir := filepath.Join(s.Dir, name)
	if _, err := os.Lstat(dir); !errors.Is(err, fs.ErrNotExist) {
		return errors.Join(refuse("la matière %s est déjà en préparation", name), err)
	}
	for _, d := range []string{"sources", "matiere/typ", "matiere/cours", "matiere/decks"} {
		if err := os.MkdirAll(filepath.Join(dir, d), 0o700); err != nil {
			return err
		}
	}
	quoted, err := json.Marshal(title)
	if err != nil {
		return err
	}
	info := fmt.Sprintf("{\n \"title\": %s\n}\n", quoted)
	for file, content := range map[string][]byte{
		"TODO.md":                  []byte(defaultTodo),
		"matiere/course.json":      []byte(info),
		"matiere/typ/template.typ": s.Template,
	} {
		if err := os.WriteFile(filepath.Join(dir, file), content, 0o600); err != nil {
			return err
		}
	}
	return nil
}

// AddSources stores uploaded files in the sources of a course, published or not.
func (s *Service) AddSources(name string, files []*multipart.FileHeader) error {
	dir, err := s.workdir(name)
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return refuse("aucun fichier choisi")
	}
	dir = filepath.Join(dir, "sources")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	for _, h := range files {
		if err := save(h, dir); err != nil {
			return err
		}
	}
	return nil
}

func save(h *multipart.FileHeader, dir string) error {
	name := filepath.Base(h.Filename)
	if strings.HasPrefix(name, ".") || name == string(filepath.Separator) {
		return refuse("nom de fichier refusé : %q", h.Filename)
	}
	from, err := h.Open()
	if err != nil {
		return err
	}
	defer from.Close()
	to, err := os.OpenFile(filepath.Join(dir, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, fs.ErrExist) {
		return refuse("%s existe déjà dans les sources", name)
	}
	if err != nil {
		return err
	}
	_, err = io.Copy(to, from)
	return errors.Join(err, to.Close())
}

// Check checks the course as it is being written.
func (s *Service) Check(ctx context.Context, name string) (Report, error) {
	dir, err := s.workdir(name)
	if err != nil {
		return Report{}, err
	}
	matiere, err := filepath.EvalSymlinks(filepath.Join(dir, "matiere"))
	if err != nil {
		return Report{}, err
	}
	return CheckWith(ctx, matiere, s.Typst, s.Verify), ctx.Err()
}

// Publish makes a checked course available. A course already published is only
// read again; none is ever replaced.
func (s *Service) Publish(ctx context.Context, name string) error {
	report, err := s.Check(ctx, name)
	if err != nil {
		return err
	}
	if len(report.Problems) > 0 {
		return refuse("la vérification ne passe pas")
	}
	matiere := filepath.Join(s.Dir, name, "matiere")
	st, err := os.Lstat(matiere)
	if err != nil {
		return err
	}
	if st.Mode()&fs.ModeSymlink == 0 {
		if s.published(name) {
			return refuse("la matière %s existe déjà", name)
		}
		target, err := filepath.Abs(filepath.Join(s.Courses, name))
		if err != nil {
			return err
		}
		// Copied beside, then renamed: the course is never half there. CopyFS refuses symbolic
		// links out of the tree and never overwrites.
		tmp := target + ".publication"
		if err := os.RemoveAll(tmp); err != nil {
			return err
		}
		if err := os.CopyFS(tmp, os.DirFS(matiere)); err != nil {
			return errors.Join(err, os.RemoveAll(tmp))
		}
		if err := os.Rename(tmp, target); err != nil {
			return errors.Join(err, os.RemoveAll(tmp))
		}
		undo := func(err error) error { return errors.Join(err, os.RemoveAll(target)) }
		if err := os.Rename(matiere, matiere+".avant-publication"); err != nil {
			return undo(err)
		}
		if err := os.Symlink(target, matiere); err != nil {
			return undo(errors.Join(err, os.Rename(matiere+".avant-publication", matiere)))
		}
	}
	if s.Published != nil {
		s.Published(name)
	}
	return nil
}

// file is one source kept for Claude to read.
type file struct {
	Name string
	Size string
}

func size(n int64) string {
	switch {
	case n >= 1<<20:
		return strings.Replace(fmt.Sprintf("%.1f Mo", float64(n)/(1<<20)), ".", ",", 1)
	case n >= 1<<10:
		return fmt.Sprintf("%d Ko", n>>10)
	}
	return fmt.Sprintf("%d o", n)
}

// sources lists the files kept for Claude to read.
func (s *Service) sources(name string) []file {
	dir, err := s.workdir(name)
	if err != nil {
		return nil
	}
	files, _ := os.ReadDir(filepath.Join(dir, "sources"))
	var out []file
	for _, f := range files {
		if f.IsDir() || strings.HasPrefix(f.Name(), ".") {
			continue
		}
		var n int64
		if info, err := f.Info(); err == nil {
			n = info.Size()
		}
		out = append(out, file{f.Name(), size(n)})
	}
	return out
}

type entry struct {
	Name      string
	Published bool
}

// list is every course, published or being written.
func (s *Service) list() ([]entry, error) {
	var out []entry
	for _, dir := range []string{s.Courses, s.Dir} {
		files, err := os.ReadDir(dir)
		if errors.Is(err, fs.ErrNotExist) {
			continue // nothing there yet
		}
		if err != nil {
			return nil, err
		}
		for _, f := range files {
			name := f.Name()
			if f.IsDir() && valid(name) && !slices.ContainsFunc(out, func(e entry) bool { return e.Name == name }) {
				out = append(out, entry{name, s.published(name)})
			}
		}
	}
	slices.SortFunc(out, func(a, b entry) int { return strings.Compare(a.Name, b.Name) })
	return out, nil
}

// ErrRefused wraps what can be told to the admin.
var ErrRefused = errors.New("refused")

func refuse(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrRefused, fmt.Sprintf(format, args...))
}

// Mount adds the pages, for admins only.
func (s *Service) Mount(mux *http.ServeMux, accounts *account.Web) {
	chats := http.NewServeMux()
	s.chats.Mount(chats)
	mux.HandleFunc("/admin/chat/", accounts.Admin(func(w http.ResponseWriter, r *http.Request, _ account.User) {
		chats.ServeHTTP(w, r)
	}))

	listing := func(w http.ResponseWriter, r *http.Request, reason string) {
		courses, err := s.list()
		if err != nil {
			fail(w, r, err)
			return
		}
		status := http.StatusOK
		if reason != "" {
			status = http.StatusBadRequest
		}
		render(w, r, status, listPage(courses, reason))
	}
	mux.HandleFunc("GET /admin/courses", accounts.Admin(func(w http.ResponseWriter, r *http.Request, _ account.User) {
		listing(w, r, "")
	}))
	mux.HandleFunc("POST /admin/courses", accounts.Admin(func(w http.ResponseWriter, r *http.Request, _ account.User) {
		name := r.PostFormValue("name")
		err := s.Create(name, r.PostFormValue("title"))
		switch {
		case errors.Is(err, ErrRefused):
			listing(w, r, strings.TrimPrefix(err.Error(), "refused: "))
		case err != nil:
			fail(w, r, err)
		default:
			http.Redirect(w, r, "/admin/courses/"+name, http.StatusSeeOther)
		}
	}))
	mux.HandleFunc("GET /admin/courses/{name}", accounts.Admin(func(w http.ResponseWriter, r *http.Request, _ account.User) {
		name := r.PathValue("name")
		if _, err := s.workdir(name); err != nil {
			http.NotFound(w, r)
			return
		}
		var report *Report
		if r.URL.Query().Has("check") {
			got, err := s.Check(r.Context(), name)
			if err != nil {
				fail(w, r, err)
				return
			}
			report = &got
		}
		todo, err := s.Todo(name)
		if err != nil {
			fail(w, r, err)
			return
		}
		render(w, r, http.StatusOK, coursePage(name, s.published(name), report, todo, s.sources(name), s.chats.Widget(agentName, name)))
	}))
	// The side column is drawn again whole: by the page after Claude answered, and with a reason
	// when the admin was refused.
	sidePage := func(w http.ResponseWriter, r *http.Request, name, todoErr, filesErr string, only templ.Component) {
		todo, err := s.Todo(name)
		if err != nil {
			fail(w, r, err)
			return
		}
		files := s.sources(name)
		if only == nil {
			only = side(name, todo, files, todoErr, filesErr)
		}
		render(w, r, http.StatusOK, only)
	}
	mux.HandleFunc("GET /admin/courses/{name}/side", accounts.Admin(func(w http.ResponseWriter, r *http.Request, _ account.User) {
		name := r.PathValue("name")
		if _, err := s.workdir(name); err != nil {
			http.NotFound(w, r)
			return
		}
		sidePage(w, r, name, "", "", nil)
	}))
	reason := func(err error) string { return strings.TrimPrefix(err.Error(), "refused: ") }
	mux.HandleFunc("POST /admin/courses/{name}/sources", accounts.Admin(func(w http.ResponseWriter, r *http.Request, _ account.User) {
		name := r.PathValue("name")
		answer := func(problem string) {
			if r.Header.Get("HX-Request") == "" {
				http.Redirect(w, r, "/admin/courses/"+name+"#sources", http.StatusSeeOther)
				return
			}
			files := s.sources(name)
			render(w, r, http.StatusOK, sourcesBox(name, files, problem))
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxUpload)
		if err := r.ParseMultipartForm(8 << 20); err != nil {
			answer(fmt.Sprintf("Fichier trop gros. La limite est de %d Mo.", maxUpload>>20))
			return
		}
		defer r.MultipartForm.RemoveAll()
		err := s.AddSources(name, r.MultipartForm.File["sources"])
		if err != nil && !errors.Is(err, ErrRefused) {
			fail(w, r, err)
			return
		}
		if err != nil {
			answer(reason(err))
			return
		}
		answer("")
	}))
	mux.HandleFunc("POST /admin/courses/{name}/todo", accounts.Admin(func(w http.ResponseWriter, r *http.Request, _ account.User) {
		name := r.PathValue("name")
		index, _ := strconv.Atoi(r.PostFormValue("index"))
		err := s.EditTodo(name, r.PostFormValue("action"), index, r.PostFormValue("text"))
		if err != nil && !errors.Is(err, ErrRefused) {
			fail(w, r, err)
			return
		}
		if r.Header.Get("HX-Request") == "" {
			http.Redirect(w, r, "/admin/courses/"+name+"#todo", http.StatusSeeOther)
			return
		}
		todo, terr := s.Todo(name)
		if terr != nil {
			fail(w, r, terr)
			return
		}
		problem := ""
		if err != nil {
			problem = reason(err)
		}
		render(w, r, http.StatusOK, todoList(name, todo, problem))
	}))
	mux.HandleFunc("POST /admin/courses/{name}/publish", accounts.Admin(func(w http.ResponseWriter, r *http.Request, _ account.User) {
		name := r.PathValue("name")
		first := !s.published(name)
		err := s.Publish(r.Context(), name)
		if err == nil && first && r.PostFormValue("open") != "" && s.OpenToAll != nil {
			err = s.OpenToAll(name)
		}
		switch {
		case errors.Is(err, ErrRefused):
			http.Redirect(w, r, "/admin/courses/"+name+"?check", http.StatusSeeOther)
		case err != nil:
			fail(w, r, err)
		default:
			http.Redirect(w, r, "/admin/courses/"+name, http.StatusSeeOther)
		}
	}))
}

func render(w http.ResponseWriter, r *http.Request, status int, c templ.Component) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := c.Render(r.Context(), w); err != nil {
		slog.Warn(fmt.Sprintf("builder: render: %v", err))
	}
}

func fail(w http.ResponseWriter, r *http.Request, err error) {
	web.Fail(w, r, fmt.Errorf("builder: %w", err))
}

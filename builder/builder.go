// Package builder is where an admin makes a course with Claude: a conversation that writes it
// straight into the courses, where the students see it, and a check of what it holds.
package builder

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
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
	"sync"
	"time"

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
	Courses      string // directory of the courses, where Claude writes
	Dir          string // one working directory per course: TODO.md, sources/, icone/, matiere (a link to the course)
	Chats        string // conversations
	Instructions string
	Template     []byte // typ/template.typ of a new course
	Icons        fs.FS  // the scripts the icon of a course is made with, kept in icone/; optional
	Exe, Typst   string
	// Verify, when it can run, checks the exercises of the banks; Python is given to the check command.
	Verify verify.Checker
	// Lean, if set, is the Lean project with Mathlib, shared by every course, in the data of the
	// site (Data): the builder installs it there once, then proves statements with it.
	Lean, Data string
	// Changed, if set, is called when the files of a course changed, for the site to read it again.
	Changed func(course string)
	// OpenToAll, if set, gives every student access to a course.
	OpenToAll func(course string) error
}

// Service serves the pages under /admin/courses.
type Service struct {
	Config
	chats *chat.Service

	mu    sync.Mutex
	marks map[string]string // course: what its files looked like when last read, see fingerprint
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
	s := &Service{Config: c, marks: map[string]string{}}
	if err := s.migrate(); err != nil {
		return nil, err
	}
	s.chats, err = chat.New(c.Claude, c.Chats, "/admin/chat", chat.Agent{
		Name:  agentName,
		Title: "Claude",
		Intro: "Dis-lui ce que tu veux construire ou changer.",
		// Everything Claude does shows, and a long piece of work is stopped by hand, not by a clock.
		Trace:   true,
		Timeout: 12 * time.Hour,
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
		Workdir: func(name string) (string, error) {
			dir, err := s.workdir(name)
			if err != nil {
				return "", err
			}
			return dir, s.iconTools(dir)
		},
		System: s.system,
		// What Claude wrote reaches the students as soon as it has answered.
		After: func(_ context.Context, name string) (templ.Component, error) {
			s.touched(name)
			return nil, nil
		},
	})
	return s, err
}

func valid(name string) bool { return len(name) <= 32 && validName.MatchString(name) }

func (s *Service) exists(name string) bool {
	st, err := os.Stat(filepath.Join(s.Courses, name))
	return err == nil && st.IsDir()
}

// visible tells whether the students can see the course: it has a graph.
func (s *Service) visible(name string) bool {
	_, err := os.Stat(filepath.Join(s.Courses, name, "graph.json"))
	return err == nil
}

// workdir is where Claude works on a course; matiere in it is a link to the course itself.
func (s *Service) workdir(name string) (string, error) {
	if !valid(name) {
		return "", fmt.Errorf("builder: bad course name %q", name)
	}
	dir := filepath.Join(s.Dir, name)
	matiere := filepath.Join(dir, "matiere")
	if _, err := os.Lstat(matiere); err == nil {
		return dir, nil
	}
	if !s.exists(name) {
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

// iconTools puts the scripts of the icons in the working directory of a course, in their present
// version. What Claude wrote beside them is left alone.
func (s *Service) iconTools(dir string) error {
	if s.Icons == nil {
		return nil
	}
	files, err := fs.Glob(s.Icons, "*.py")
	if err != nil {
		return err
	}
	dir = filepath.Join(dir, "icone")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	for _, name := range files {
		data, err := fs.ReadFile(s.Icons, name)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
			return err
		}
	}
	return nil
}

// migrate moves into the courses the ones that were written apart until published, as was done
// before: matiere becomes a link to the course. Their access is left as it was.
func (s *Service) migrate() error {
	entries, err := os.ReadDir(s.Dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		name := e.Name()
		matiere := filepath.Join(s.Dir, name, "matiere")
		st, err := os.Lstat(matiere)
		if !valid(name) || err != nil || !st.IsDir() {
			continue
		}
		if s.exists(name) {
			slog.Warn(fmt.Sprintf("builder: %s is both written apart and a course: %s left as it is", name, matiere))
			continue
		}
		if err := os.MkdirAll(s.Courses, 0o755); err != nil {
			return err
		}
		target, err := filepath.Abs(filepath.Join(s.Courses, name))
		if err != nil {
			return err
		}
		if err := os.Rename(matiere, target); err != nil {
			// Another file system: copied beside, then renamed, so that the course is never half there.
			tmp := target + ".copie"
			if err := errors.Join(os.RemoveAll(tmp), os.CopyFS(tmp, os.DirFS(matiere)), os.Rename(tmp, target)); err != nil {
				return errors.Join(fmt.Errorf("builder: moving %s: %w", name, err), os.RemoveAll(tmp))
			}
			if err := os.RemoveAll(matiere); err != nil {
				return err
			}
		}
		if err := os.Symlink(target, matiere); err != nil {
			return err
		}
		slog.Info(fmt.Sprintf("builder: %s moved to %s", name, target))
	}
	return nil
}

// fingerprint sums up the files of a course: their names, sizes and times.
func (s *Service) fingerprint(name string) string {
	h := sha256.New()
	_ = filepath.WalkDir(filepath.Join(s.Courses, name), func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if info, err := d.Info(); err == nil {
			fmt.Fprintf(h, "%s %d %d\n", path, info.Size(), info.ModTime().UnixNano())
		}
		return nil
	})
	return hex.EncodeToString(h.Sum(nil))
}

// touched tells the site to read a course again, when its files changed since it last did.
func (s *Service) touched(name string) {
	mark := s.fingerprint(name)
	s.mu.Lock()
	changed := s.marks[name] != mark
	s.marks[name] = mark
	s.mu.Unlock()
	if changed && s.Changed != nil {
		s.Changed(name)
	}
}

func (s *Service) system(name string) (string, error) {
	state := "les élèves la verront dès qu'elle aura un graph.json, et chacune de tes modifications ensuite, à la fin de ta réponse"
	if s.visible(name) {
		state = "les élèves la voient déjà : chacune de tes modifications leur arrive à la fin de ta réponse"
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

// Create starts a course, in the courses at once: the students see it once it has a graph. With
// open, every student may open it.
func (s *Service) Create(name, title string, open bool) error {
	switch {
	case !valid(name):
		return refuse("le nom : minuscules sans accent, chiffres et tirets, 32 au plus")
	case strings.TrimSpace(title) == "":
		return refuse("il faut un titre")
	case s.exists(name):
		return refuse("la matière %s existe déjà", name)
	}
	dir := filepath.Join(s.Dir, name)
	if _, err := os.Lstat(dir); !errors.Is(err, fs.ErrNotExist) {
		return errors.Join(refuse("la matière %s existe déjà", name), err)
	}
	course, err := filepath.Abs(filepath.Join(s.Courses, name))
	if err != nil {
		return err
	}
	for _, d := range []string{filepath.Join(dir, "sources"), filepath.Join(course, "typ"), filepath.Join(course, "cours"), filepath.Join(course, "decks")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return err
		}
	}
	quoted, err := json.Marshal(title)
	if err != nil {
		return err
	}
	info := fmt.Sprintf("{\n \"title\": %s\n}\n", quoted)
	for file, content := range map[string][]byte{
		filepath.Join(dir, "TODO.md"):             []byte(defaultTodo),
		filepath.Join(course, "course.json"):      []byte(info),
		filepath.Join(course, "typ/template.typ"): s.Template,
	} {
		if err := os.WriteFile(file, content, 0o644); err != nil {
			return err
		}
	}
	if err := os.Symlink(course, filepath.Join(dir, "matiere")); err != nil {
		return err
	}
	if open && s.OpenToAll != nil {
		return s.OpenToAll(name)
	}
	return nil
}

// AddSources stores uploaded files in the sources of a course.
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
	Name    string
	Visible bool
}

// list is every course.
func (s *Service) list() ([]entry, error) {
	files, err := os.ReadDir(s.Courses)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil // nothing there yet
	}
	if err != nil {
		return nil, err
	}
	var out []entry
	for _, f := range files {
		if name := f.Name(); f.IsDir() && valid(name) {
			out = append(out, entry{name, s.visible(name)})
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
		err := s.Create(name, r.PostFormValue("title"), r.PostFormValue("open") != "")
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
		todo, err := s.Todo(name)
		if err != nil {
			fail(w, r, err)
			return
		}
		render(w, r, http.StatusOK, coursePage(name, s.visible(name), todo, s.sources(name), s.chats.Widget(agentName, name)))
	}))
	// The check, at any time: it says what the course holds and what is wrong in it.
	mux.HandleFunc("GET /admin/courses/{name}/check", accounts.Admin(func(w http.ResponseWriter, r *http.Request, _ account.User) {
		name := r.PathValue("name")
		if _, err := s.workdir(name); err != nil {
			http.NotFound(w, r)
			return
		}
		report, err := s.Check(r.Context(), name)
		if err != nil {
			fail(w, r, err)
			return
		}
		render(w, r, http.StatusOK, checkCard(name, &report))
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

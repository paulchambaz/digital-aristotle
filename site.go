package main

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/paulchambaz/flash"

	"digital-aristotle/account"
	"digital-aristotle/backup"
	"digital-aristotle/builder"
	"digital-aristotle/cards"
	"digital-aristotle/claude"
	"digital-aristotle/migrate"
	"digital-aristotle/personalize"
	"digital-aristotle/study"
	"digital-aristotle/tutor"
	"digital-aristotle/verify"
	"digital-aristotle/voice"
	"digital-aristotle/web"
)

type config struct {
	data, courses, exe       string
	typst, scanimage, notify string
	whisper                  string        // address of whisper-server, empty without voice
	python                   string        // python with sympy checking the mathematics, empty without
	lean                     string        // the Lean project with Mathlib, shared by every course, see leanCommand
	ollama                   string        // address of the card grader
	claude                   claude.Client // the settings shared by every account, see claudeFor
	sandbox                  bool          // the Claude of a student sees only their folder
	onboarding               bool          // a new student does the welcome tour first
	grader                   flash.Grader
}

// site is every course and every account. What one account does in one course
// is a space: its own directory, services and pages.
type site struct {
	config
	verifier    verify.Checker // checks the mathematics outside the sandboxes: banks, exams
	accounts    *account.Web
	builder     *builder.Service
	personalize *personalize.Service

	mu     sync.Mutex
	spaces map[string]*space // by "account/course"
	tables map[string]uiTable
	signed map[string]signIn // by account, see connected
}

type space struct {
	handler http.Handler
	close   func()
}

func newSite(c config) (*site, error) {
	if err := os.MkdirAll(c.courses, 0o755); err != nil {
		return nil, err
	}
	if err := migrate.Run(c.data); err != nil {
		return nil, err
	}
	store, err := account.Open(filepath.Join(c.data, "accounts.db"))
	if err != nil {
		return nil, err
	}
	s := &site{config: c, spaces: map[string]*space{}, signed: map[string]signIn{}}
	if c.python != "" {
		s.verifier = verify.Checker{Python: c.python, Dir: filepath.Join(c.data, "verify")}
		if err := verify.Install(s.verifier.Dir); err != nil {
			return nil, err
		}
	}
	s.accounts = &account.Web{Store: store, Courses: s.list, Created: s.adopt, Claude: &claude.Connections{For: s.claudeFor}}
	s.personalize = personalize.New(personalize.Config{Claude: func(user string) personalize.Asker { return ofAccount{s, user} },
		Space:   s.dir,
		Shared:  func(course string) string { return filepath.Join(c.courses, course) },
		Applied: s.forgetUser,
		Check:   func(dir string) []string { return builder.CheckWith(context.Background(), dir, c.typst, s.verifier).Problems },
		Catalog: web.UICatalog})
	s.accounts.Personalize = s.personalize
	s.accounts.Connected = s.connected
	s.accounts.Status = s.status
	s.accounts.Backup = func(w io.Writer) error { return backup.Create(s.data, w) }
	s.accounts.Removed = s.removeUser
	s.accounts.Onboarding = c.onboarding
	agent, err := agentFiles.ReadFile("agents/builder/AGENTS.md")
	if err != nil {
		return nil, err
	}
	icons, err := fs.Sub(iconFiles, "web/model/courses")
	if err != nil {
		return nil, err
	}
	s.builder, err = builder.New(builder.Config{Claude: signedIn{s}, Courses: c.courses,
		Dir: filepath.Join(c.data, "building"), Chats: filepath.Join(c.data, "building-chats"),
		Instructions: string(agent), Template: template, Icons: icons, Exe: c.exe, Typst: c.typst, Changed: s.forget,
		Verify: s.verifier, Lean: c.lean, Data: c.data,
		OpenToAll: s.accounts.Store.OpenToAll})
	return s, err
}

// claudeFor is the Claude of one account: its own login and sessions, the model it chose and,
// for a student, a sandbox that shows only their own folder. Everyone pays for their own use.
func (s *site) claudeFor(user string) claude.Client {
	c := s.claude
	own := filepath.Join(s.data, "users", user)
	c.Home = filepath.Join(own, ".account")
	if p, err := s.accounts.Store.Preferences(user); err == nil && p.ClaudeModel != "" {
		c.Model = p.ClaudeModel
	}
	if s.sandbox && !s.accounts.Store.IsAdmin(user) {
		c.Sandbox = &claude.Sandbox{Write: []string{own}, Read: []string{s.courses, s.exe}}
	}
	return c
}

// ofAccount asks the Claude of one account, built again at each message so that a change of
// model counts at once.
type ofAccount struct {
	s    *site
	user string
}

func (a ofAccount) Ask(ctx context.Context, req claude.Request, onText func(string)) (claude.Reply, error) {
	if err := a.s.connected(ctx, a.user); err != nil {
		return claude.Reply{}, err
	}
	return a.s.claudeFor(a.user).Ask(ctx, req, onText)
}

// signedIn asks the Claude of whoever the request belongs to: the builder is shared by the
// administrators, each one with their own account.
type signedIn struct{ s *site }

func (a signedIn) Ask(ctx context.Context, req claude.Request, onText func(string)) (claude.Reply, error) {
	user := web.User(ctx)
	if user == "" {
		return claude.Reply{}, claude.ErrNotConnected
	}
	if err := a.s.connected(ctx, user); err != nil {
		return claude.Reply{}, err
	}
	return a.s.claudeFor(user).Ask(ctx, req, onText)
}

// connected says at once, without starting a conversation, that the account of a student is not
// signed in. A good answer of Claude Code is kept a minute. When it cannot tell, the message is sent.
func (s *site) connected(ctx context.Context, user string) error {
	s.mu.Lock()
	known, ok := s.signed[user]
	s.mu.Unlock()
	if !ok || time.Since(known.at) > time.Minute {
		st, err := s.claudeFor(user).Status(ctx)
		if err != nil {
			return nil
		}
		switch {
		case !st.LoggedIn:
			return claude.ErrNotConnected
		case !st.Expires.IsZero() && st.Expires.Before(time.Now()):
			return claude.ErrExpired
		}
		// Only a good answer is kept: someone who just connected must not wait a minute.
		s.mu.Lock()
		s.signed[user] = signIn{at: time.Now()}
		s.mu.Unlock()
	}
	return nil
}

// signIn is when the account of a student was last found signed in.
type signIn struct{ at time.Time }

// list is every course that can be studied.
func (s *site) list() ([]account.Course, error) {
	entries, err := os.ReadDir(s.courses)
	if err != nil {
		return nil, err
	}
	var out []account.Course
	for _, e := range entries {
		dir := filepath.Join(s.courses, e.Name())
		if _, err := os.Stat(filepath.Join(dir, "graph.json")); errors.Is(err, fs.ErrNotExist) || !e.IsDir() {
			continue
		}
		info, err := study.LoadInfo(dir)
		if err != nil {
			return nil, fmt.Errorf("course %s: %w", e.Name(), err)
		}
		out = append(out, account.Course{Name: e.Name(), Title: info.Title})
	}
	return out, nil
}

func (s *site) dir(user, course string) string {
	return filepath.Join(s.data, "users", user, course)
}

// space opens, once, what user does in course.
func (s *site) space(user, course string) (*space, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := user + "/" + course
	if sp := s.spaces[key]; sp != nil {
		return sp, nil
	}
	sp, err := s.open(user, s.dir(user, course), s.personalize.Dir(user, course))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", key, err)
	}
	s.spaces[key] = sp
	return sp, nil
}

// table is the texts of the interface that a student replaced in their copy of a course, read
// again when the file changes.
func (s *site) table(user, course string) map[string]string {
	if !s.personalize.Customized(user, course) {
		return nil
	}
	file := filepath.Join(s.personalize.Dir(user, course), "ui.json")
	info, err := os.Stat(file)
	if err != nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if hit, ok := s.tables[file]; ok && hit.at.Equal(info.ModTime()) {
		return hit.table
	}
	var table map[string]string
	if data, err := os.ReadFile(file); err == nil {
		if problems := personalize.CheckStrings(data, web.UICatalog); len(problems) > 0 {
			slog.Warn(fmt.Sprintf("ui.json of %s/%s: %s", user, course, problems[0]))
		} else if err := json.Unmarshal(data, &table); err != nil {
			table = nil
		}
	}
	if s.tables == nil {
		s.tables = map[string]uiTable{}
	}
	s.tables[file] = uiTable{info.ModTime(), table}
	return table
}

type uiTable struct {
	at    time.Time
	table map[string]string
}

// forgetUser drops the space of one student, whose copy of a course changed.
func (s *site) forgetUser(user, course string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.spaces, user+"/"+course)
}

// retire is how long a space that was replaced stays open: requests and Claude, whose turn lasts
// ten minutes at most, may still be using it.
const retire = 15 * time.Minute

// forget drops the spaces of a course that changed, to read it again, and closes them once
// nothing can be using them any more. The builder calls it each time Claude changed the course.
func (s *site) forget(course string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for key, sp := range s.spaces {
		if strings.HasSuffix(key, "/"+course) {
			delete(s.spaces, key)
			time.AfterFunc(retire, sp.close)
		}
	}
}

func (s *site) open(user, data, course string) (_ *space, err error) {
	work := filepath.Join(data, "workspace")
	// The author works from its prompt alone, in an empty directory.
	authorDir := filepath.Join(data, "admin")
	for _, dir := range []string{work, authorDir} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return nil, err
		}
	}
	review, progress, closeState, err := openState(data, course, s.grader)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			closeState()
		}
	}()
	// What the student chose is read each time, so that a change counts at once.
	prefs := func() account.Preferences {
		p, err := s.accounts.Store.Preferences(user)
		if err != nil {
			slog.Warn(fmt.Sprintf("preferences of %s: %v", user, err))
			return account.Default()
		}
		return p
	}
	review.Tuning = func() cards.Tuning { return tuning(prefs()) }
	command, err := tutor.WriteCommand(s.exe, data, course, s.python)
	if err != nil {
		return nil, err
	}
	progress.Unverified = s.python == ""
	t := tutor.Tutor{Review: review, Progress: progress, Command: command, Math: s.python != "",
		Style: func() (string, string) { p := prefs(); return p.Length, p.Address }}
	if s.whisper != "" {
		t.Voice = &voice.Client{URL: s.whisper}
	}
	chats, err := newChats(ofAccount{s, user}, data, work, t)
	if err != nil {
		return nil, err
	}
	progress.Typst = s.typst
	exams, err := openExams(progress, review, ofAccount{s, user}, data)
	if err != nil {
		return nil, err
	}
	exams.Notify, exams.Scanner = s.notify, s.scanimage
	if s.verifier.Python != "" {
		v := s.verifier
		exams.Verify = &v
	}
	exams.PerLesson, exams.Warn = func() int { return prefs().ExamMinutes }, func() bool { return prefs().ExamAlert }
	if err := exams.StartTimers(); err != nil {
		return nil, errors.Join(err, exams.Close())
	}
	deckAuthor, err := instructions(course, "agents/admin/AGENTS.md")
	if err != nil {
		return nil, errors.Join(err, exams.Close())
	}
	sheetAuthor, err := instructions(course, "agents/admin/SHEET.md")
	if err != nil {
		return nil, errors.Join(err, exams.Close())
	}
	// A sheet already in the course is the model.
	for _, n := range progress.Graph.Nodes {
		example, err := os.ReadFile(filepath.Join(course, "cours", n.ID+".typ"))
		if err == nil {
			sheetAuthor += "\n## Modèle\n\n" + strings.Replace(string(example), "../typ/", "/typ/", 1)
			break
		}
	}
	writer := study.NewWriter(progress, ofAccount{s, user}, deckAuthor, sheetAuthor, authorDir, filepath.Join(data, "drafts"))
	return &space{handler: routes(chats, t, writer, exams), close: func() { _ = exams.Close(); closeState() }}, nil
}

// resume opens the spaces already used, so that the clocks of the exams run.
func (s *site) resume() error {
	files, err := filepath.Glob(filepath.Join(s.data, "users", "*", "*", "progress.db"))
	if err != nil {
		return err
	}
	for _, f := range files {
		dir := filepath.Dir(f)
		user, course := filepath.Base(filepath.Dir(dir)), filepath.Base(dir)
		if _, err := s.space(user, course); err != nil {
			slog.Warn("failure", "err", err) // one broken course does not stop the site
		}
	}
	return nil
}

// close releases every space.
func (s *site) close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, sp := range s.spaces {
		sp.close()
	}
	_ = s.accounts.Store.Close()
}

// course serves /c/{course}/..., to who may open it.
func (s *site) course(w http.ResponseWriter, r *http.Request, u account.User) {
	if s.accounts.Tour(w, r, u) {
		return
	}
	name := r.PathValue("course")
	courses, err := s.accounts.Open(u)
	if err != nil {
		web.Fail(w, r, err)
		return
	}
	i := slices.IndexFunc(courses, func(c account.Course) bool { return c.Name == name })
	if i < 0 {
		web.NotFound(w, r)
		return
	}
	// The emblem of the course (web/assets/emblem), which the list of the courses draws. The browser
	// asks each time if it changed.
	if r.PathValue("rest") == "icon.glb" {
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Content-Type", "model/gltf-binary")
		http.ServeFile(w, r, filepath.Join(s.courses, name, "icon.glb"))
		return
	}
	sp, err := s.space(u.Name, name)
	if err != nil {
		web.Fail(w, r, err)
		return
	}
	base := "/c/" + name
	ctx := web.With(r.Context(), base, name, u.Name, u.Admin)
	ctx = web.Titled(ctx, courses[i].Title)
	r = r.WithContext(web.At(ctx, r.URL.Path))
	// A student who asked for the texts of the interface to be changed has them in their copy.
	web.Interface(http.StripPrefix(base, sp.handler), func(*http.Request) map[string]string { return s.table(u.Name, name) }).ServeHTTP(w, r)
}

func (s *site) handler() http.Handler {
	mux := http.NewServeMux()
	s.accounts.Mount(mux)
	s.builder.Mount(mux, s.accounts)
	mux.HandleFunc("/c/{course}/{rest...}", s.accounts.Require(s.course))
	mux.Handle("GET /assets/", http.StripPrefix("/assets/", web.AssetHandler()))
	mux.HandleFunc("GET /health", s.health)
	mux.HandleFunc("/", web.NotFound)
	return recovering(web.Logged(web.Secure(http.NewCrossOriginProtection().Handler(account.Looked(mux)))))
}

// health says that the site answers: its accounts are readable and its data can be written.
func (s *site) health(w http.ResponseWriter, r *http.Request) {
	probe := filepath.Join(s.data, ".health")
	err := s.accounts.Store.Ping()
	if err == nil {
		err = os.WriteFile(probe, nil, 0o600)
	}
	if err != nil {
		slog.Error("health", "err", err)
		http.Error(w, "down", http.StatusServiceUnavailable)
		return
	}
	_, _ = io.WriteString(w, "ok\n")
}

// legacy is what the site kept at the root of data before the accounts.
var legacy = []string{"decks", "progress.db", "progress.db-wal", "progress.db-shm", "chats", "exams", "drafts"}

// adopt gives the first admin what was done before there were accounts, as the
// course latin. Claude's sessions stay behind: they belong to another directory.
func (s *site) adopt(u account.User) error {
	if !u.Admin {
		return nil
	}
	if _, err := os.Stat(filepath.Join(s.data, "progress.db")); errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	to := s.dir(u.Name, "latin")
	if err := os.MkdirAll(to, 0o700); err != nil {
		return err
	}
	// A copy first: nothing of it can be rebuilt.
	backup := filepath.Join(s.data, "backup-before-accounts")
	for _, name := range legacy {
		if err := copyAll(filepath.Join(s.data, name), filepath.Join(backup, name)); err != nil {
			return fmt.Errorf("backup: %w", err)
		}
	}
	for _, name := range legacy {
		from := filepath.Join(s.data, name)
		if _, err := os.Stat(from); errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err := os.Rename(from, filepath.Join(to, name)); err != nil {
			return err
		}
	}
	slog.Warn(fmt.Sprintf("data of before the accounts moved to %s", to))
	return nil
}

// copyAll copies a file or a directory, nothing if it does not exist.
func copyAll(from, to string) error {
	st, err := os.Stat(from)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(to), 0o700); err != nil {
		return err
	}
	if st.IsDir() {
		return os.CopyFS(to, os.DirFS(from))
	}
	data, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	return os.WriteFile(to, data, 0o600)
}

// removeUser closes what a deleted account had open and erases what it did, with its Claude account.
func (s *site) removeUser(name string) error {
	if name == "" || strings.ContainsAny(name, `/\.`) {
		return errors.New("nom de compte invalide")
	}
	s.mu.Lock()
	for key, sp := range s.spaces {
		if strings.HasPrefix(key, name+"/") {
			sp.close()
			delete(s.spaces, key)
		}
	}
	delete(s.signed, name)
	s.mu.Unlock()
	return os.RemoveAll(filepath.Join(s.data, "users", name))
}

// inviteCommand prints a code to sign up with.
func inviteCommand(args []string, out io.Writer) error {
	flags := flag.NewFlagSet("invite", flag.ContinueOnError)
	data := flags.String("data", "data", "directory of the accounts")
	admin := flags.Bool("admin", false, "the account will be an administrator")
	courses := flags.String("courses", "", "courses it may open, comma separated")
	address := flags.String("url", "", "address of the site, to print the link to send instead of the code")
	if err := flags.Parse(args); err != nil {
		return err
	}
	store, err := account.Open(filepath.Join(*data, "accounts.db"))
	if err != nil {
		return err
	}
	var list []string
	if *courses != "" {
		list = strings.Split(*courses, ",")
	}
	code, err := store.Invite(*admin, list)
	if err == nil {
		if *address != "" {
			_, err = fmt.Fprintf(out, "%s/signup?code=%s\n", strings.TrimRight(*address, "/"), code)
		} else {
			_, err = fmt.Fprintln(out, code)
		}
	}
	return errors.Join(err, store.Close())
}

// courseCommand checks a course, as the builder page does.
func courseCommand(args []string, out io.Writer) error {
	const usage = "usage: digital-aristotle course check [-typst typst] [-python python] <dir>"
	flags := flag.NewFlagSet("course check", flag.ContinueOnError)
	typst := flags.String("typst", "typst", "typst executable")
	python := flags.String("python", cmp.Or(os.Getenv("MATH_PYTHON"), "python3"), "python with sympy, verifying the exercises (empty: not verified)")
	if len(args) == 0 || args[0] != "check" {
		return errors.New(usage)
	}
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}
	if flags.NArg() != 1 {
		return errors.New(usage)
	}
	checker := verify.Checker{Python: verify.Find(*python)}
	if checker.Python != "" {
		dir, err := os.MkdirTemp("", "verify")
		if err != nil {
			return err
		}
		defer os.RemoveAll(dir)
		if err := verify.Install(dir); err != nil {
			return err
		}
		checker.Dir = dir
	}
	report := builder.CheckWith(context.Background(), flags.Arg(0), *typst, checker)
	fmt.Fprint(out, report)
	if len(report.Problems) > 0 {
		return errors.New("the course is not ready")
	}
	return nil
}

// tuning turns what the student chose for the cards into the settings of the review.
func tuning(p account.Preferences) cards.Tuning {
	t := cards.Tuning{Retention: 0.90, WorkingSet: 4, MaxDays: p.MaxDays, Criterion: p.Criterion,
		Threshold: float64(p.Tolerance) / 100, ShowDue: p.ShowDue,
		Difficulty: map[string]string{"easy": "easy", "hard": "hard"}[p.Difficulty]}
	if t.Difficulty == "" {
		t.Difficulty = "medium"
	}
	switch p.Rhythm {
	case "calm":
		t.Retention, t.WorkingSet = 0.85, 3
	case "intense":
		t.Retention, t.WorkingSet = 0.95, 6
	}
	if p.WorkingSet > 0 {
		t.WorkingSet = p.WorkingSet
	}
	return t
}

// recovering turns a panic of a handler into the page of an error, with the detail in the log,
// instead of a connection closed without a word.
func recovering(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			v := recover()
			if v == nil {
				return
			}
			if v == http.ErrAbortHandler {
				panic(v)
			}
			slog.Error(fmt.Sprintf("panic on %s %s: %v\n%s", r.Method, r.URL.Path, v, debug.Stack()))
			web.Error(w, r, http.StatusInternalServerError, "Quelque chose s'est mal passé. Réessaie ; si cela continue, préviens l'administrateur.")
		}()
		next.ServeHTTP(w, r)
	})
}

// resetCommand prints a link to choose a new password, for someone who lost theirs.
func resetCommand(args []string, out io.Writer) error {
	flags := flag.NewFlagSet("reset", flag.ContinueOnError)
	data := flags.String("data", "data", "directory of the accounts")
	user := flags.String("user", "", "the account")
	address := flags.String("url", "", "address of the site, to print the link instead of the code")
	if err := flags.Parse(args); err != nil {
		return err
	}
	store, err := account.Open(filepath.Join(*data, "accounts.db"))
	if err != nil {
		return err
	}
	code, err := store.ResetCode(*user)
	if err == nil {
		if *address != "" {
			_, err = fmt.Fprintf(out, "%s/reset?code=%s\n", strings.TrimRight(*address, "/"), code)
		} else {
			_, err = fmt.Fprintln(out, code)
		}
	}
	return errors.Join(err, store.Close())
}

// backupCommand writes an archive of the data, while the site runs.
func backupCommand(args []string, out io.Writer) error {
	flags := flag.NewFlagSet("backup", flag.ContinueOnError)
	data := flags.String("data", "data", "directory of the accounts and of what they did")
	to := flags.String("to", "", "file of the archive (default: backups/ in the data directory)")
	if err := flags.Parse(args); err != nil {
		return err
	}
	file := *to
	if file == "" {
		file = filepath.Join(*data, "backups", time.Now().Format("20060102-150405")+".tar.gz")
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(file, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	if err := backup.Create(*data, f); err != nil {
		return errors.Join(err, f.Close(), os.Remove(file))
	}
	if err := f.Close(); err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, file)
	return err
}

// restoreCommand puts an archive back in an empty data directory.
func restoreCommand(args []string, out io.Writer) error {
	flags := flag.NewFlagSet("restore", flag.ContinueOnError)
	data := flags.String("data", "data", "directory to fill, empty or missing")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 1 {
		return errors.New("usage: digital-aristotle restore [-data dir] <archive>")
	}
	f, err := os.Open(flags.Arg(0))
	if err != nil {
		return err
	}
	defer f.Close()
	if err := backup.Restore(f, *data); err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, "restauré dans", *data)
	return err
}

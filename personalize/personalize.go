// Package personalize lets a student change their own copy of a course by asking Claude. The copy
// is worked on beside the current one, checked, and only then put in its place: a request that
// breaks the course changes nothing. The progress of the student is never touched.
package personalize

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"digital-aristotle/claude"
	"digital-aristotle/study"
)

const (
	MaxRequest = 1000             // characters of what the student asks
	versions   = 3                // modifications that can be undone
	timeout    = 20 * time.Minute // for Claude, over both attempts
	maxBytes   = 64 << 20         // size of a copy of a course
	attempts   = 2                // the second one is told what was wrong
)

// Asker is Claude.
type Asker interface {
	Ask(ctx context.Context, req claude.Request, onText func(string)) (claude.Reply, error)
}

// Refused is an error to tell the student as it is.
var Refused = errors.New("refused")

func refuse(format string, args ...any) error {
	return fmt.Errorf("%w: %s", Refused, fmt.Sprintf(format, args...))
}

// Reason is the text of a refusal.
func Reason(err error) string { return strings.TrimPrefix(err.Error(), Refused.Error()+": ") }

// Entry is one modification, as it is kept.
type Entry struct {
	Time    time.Time `json:"time"`
	Request string    `json:"request"`
	Summary string    `json:"summary"`
	Files   []string  `json:"files"`
	Before  string    `json:"before"` // folder of the version it replaced, empty for the original course
}

// State of the work of a student on a course.
type State struct {
	Running bool
	Started time.Time
	Error   string // why the last request changed nothing
	Note    string // what Claude answered when it changed nothing
}

// Config of a Service.
type Config struct {
	Claude Asker
	// Space is the directory of what a student does in a course; Shared the course everybody reads.
	Space  func(user, course string) string
	Shared func(course string) string
	// Applied is told when the course of a student changed, to read it again.
	Applied func(user, course string)
	// Check tells what keeps a course from being studied, as builder.Check does.
	Check func(dir string) []string
	// Catalog is the list of the texts of the site, for a request about the interface.
	Catalog []byte
	// Instructions is what Claude is told about the copy, see DefaultInstructions.
	Instructions string
}

// Service makes the copies.
type Service struct {
	Config

	mu     sync.Mutex
	states map[string]*State
	slots  chan struct{} // Claude is paid by the server: few at a time
	wait   sync.WaitGroup
}

// New returns a Service.
func New(c Config) *Service {
	if c.Instructions == "" {
		c.Instructions = DefaultInstructions
	}
	return &Service{Config: c, states: map[string]*State{}, slots: make(chan struct{}, 2)}
}

// Close waits for the work in progress.
func (s *Service) Close() { s.wait.Wait() }

var name = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

func (s *Service) dirs(user, course string) (space string, err error) {
	if !name.MatchString(course) || !name.MatchString(user) {
		return "", refuse("matière inconnue")
	}
	return s.Space(user, course), nil
}

func key(user, course string) string { return user + "/" + course }

// Customized reports whether the student has a copy of their own.
func (s *Service) Customized(user, course string) bool {
	space, err := s.dirs(user, course)
	if err != nil {
		return false
	}
	_, err = os.Stat(filepath.Join(space, "course"))
	return err == nil
}

// Dir is the course the student reads: their copy, or the course of everybody.
func (s *Service) Dir(user, course string) string {
	if s.Customized(user, course) {
		return filepath.Join(s.Space(user, course), "course")
	}
	return s.Shared(course)
}

// State of the work in progress.
func (s *Service) State(user, course string) State {
	s.mu.Lock()
	defer s.mu.Unlock()
	if st := s.states[key(user, course)]; st != nil {
		return *st
	}
	return State{}
}

// History is what was asked, oldest first.
func (s *Service) History(user, course string) ([]Entry, error) {
	space, err := s.dirs(user, course)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(filepath.Join(space, "customize.json"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []Entry
	return out, json.Unmarshal(data, &out)
}

func (s *Service) saveHistory(space string, h []Entry) error {
	data, err := json.MarshalIndent(h, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(space, "customize.json"), data, 0o600)
}

// Start asks Claude, in the background, to change the course of the student as they say.
func (s *Service) Start(user, course, request string) error {
	space, err := s.dirs(user, course)
	if err != nil {
		return err
	}
	request = strings.TrimSpace(request)
	if request == "" {
		return refuse("écris ce que tu veux changer")
	}
	if n := len([]rune(request)); n > MaxRequest {
		return refuse("%d caractères au plus, tu en as écrit %d", MaxRequest, n)
	}
	if _, err := os.Stat(s.Shared(course)); err != nil {
		return refuse("matière inconnue")
	}
	k := key(user, course)
	s.mu.Lock()
	if st := s.states[k]; st != nil && st.Running {
		s.mu.Unlock()
		return refuse("une modification est déjà en cours")
	}
	select {
	case s.slots <- struct{}{}:
	default:
		s.mu.Unlock()
		return refuse("Claude est occupé avec d'autres élèves : réessaie dans quelques minutes")
	}
	st := &State{Running: true, Started: time.Now()}
	s.states[k] = st
	s.mu.Unlock()
	s.wait.Go(func() {
		defer func() { <-s.slots }()
		entry, note, err := s.run(user, course, space, request)
		s.mu.Lock()
		defer s.mu.Unlock()
		st.Running, st.Note = false, note
		switch {
		case err != nil:
			log.Printf("personalize %s: %v", k, err)
			st.Error = "Ta demande n'a pas pu être appliquée."
			if errors.Is(err, Refused) {
				st.Error = Reason(err)
			}
		case entry == nil:
			st.Error = "Claude n'a rien changé."
		default:
			st.Error = ""
		}
	})
	return nil
}

func (s *Service) run(user, course, space, request string) (*Entry, string, error) {
	next := filepath.Join(space, "course.next")
	if err := os.RemoveAll(next); err != nil {
		return nil, "", err
	}
	defer os.RemoveAll(next)
	current := s.Dir(user, course)
	if err := copyTree(current, next); err != nil {
		return nil, "", err
	}
	original, err := study.LoadGraph(s.Shared(course))
	if err != nil {
		return nil, "", err
	}
	if len(s.Catalog) > 0 {
		if err := os.WriteFile(filepath.Join(next, "ui-catalog.json"), s.Catalog, 0o600); err != nil {
			return nil, "", err
		}
	}
	before, err := snapshot(next)
	if err != nil {
		return nil, "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	req := claude.Request{Dir: next, System: s.Instructions, Confined: true,
		Prompt: "Demande de l'élève :\n\n" + request}
	var summary string
	var problems []string
	for range attempts {
		reply, err := s.Claude.Ask(ctx, req, func(string) {})
		if err != nil {
			return nil, "", err
		}
		summary = strings.TrimSpace(reply.Text)
		if problems, err = s.check(next, original, s.Catalog); err != nil {
			return nil, "", err
		}
		if len(problems) == 0 {
			break
		}
		req.SessionID = reply.SessionID
		req.Prompt = "Ta modification est refusée, rien n'est appliqué. À corriger :\n- " + strings.Join(problems, "\n- ") + "\n\nCorrige dans le dossier, puis résume."
	}
	if len(problems) > 0 {
		return nil, summary, refuse("la modification demandée casserait le cours (%s) : elle n'est pas appliquée", problems[0])
	}
	_ = os.Remove(filepath.Join(next, "ui-catalog.json"))
	delete(before, "ui-catalog.json")
	after, err := snapshot(next)
	if err != nil {
		return nil, "", err
	}
	files := changed(before, after)
	if len(files) == 0 {
		return nil, summary, nil
	}
	entry := Entry{Time: time.Now().UTC(), Request: request, Summary: summary, Files: files}
	if err := s.swap(user, course, space, next, &entry); err != nil {
		return nil, summary, err
	}
	return &entry, summary, nil
}

// check tells what is wrong with a copy. The progress of the student lives by the ids of the
// graph: none may go.
func (s *Service) check(next string, original study.Graph, catalog []byte) ([]string, error) {
	var problems []string
	var size int64
	err := filepath.WalkDir(next, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type()&fs.ModeSymlink != 0 {
			problems = append(problems, "un lien symbolique : "+strings.TrimPrefix(path, next+"/"))
			return nil
		}
		if info, err := d.Info(); err == nil && d.Type().IsRegular() {
			size += info.Size()
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if size > maxBytes {
		problems = append(problems, "le cours est devenu trop gros")
	}
	problems = append(problems, s.Config.Check(next)...)
	if graph, err := study.LoadGraph(next); err == nil {
		for _, n := range original.Nodes {
			if _, ok := graph.Node(n.ID); !ok {
				problems = append(problems, fmt.Sprintf("la leçon %q a disparu du graphe : ne supprime ni ne renomme aucune leçon", n.ID))
			}
		}
	}
	if data, err := os.ReadFile(filepath.Join(next, "ui.json")); err == nil {
		problems = append(problems, CheckStrings(data, catalog)...)
	}
	if data, err := os.ReadFile(filepath.Join(next, "tuteur.md")); err == nil && len(data) > 4000 {
		problems = append(problems, "tuteur.md fait plus de 4000 caractères")
	}
	return problems, nil
}

// swap puts the copy in place of the current course, keeping the current one to undo.
func (s *Service) swap(user, course, space, next string, e *Entry) error {
	history, err := s.History(user, course)
	if err != nil {
		return err
	}
	current := filepath.Join(space, "course")
	if _, err := os.Stat(current); err == nil {
		e.Before = e.Time.Format("20060102-150405")
		if err := os.MkdirAll(filepath.Join(space, "course.versions"), 0o700); err != nil {
			return err
		}
		if err := os.Rename(current, filepath.Join(space, "course.versions", e.Before)); err != nil {
			return err
		}
	}
	if err := os.Rename(next, current); err != nil {
		return err
	}
	history = append(history, *e)
	// Only the last versions are kept: older ones can no longer be undone.
	for len(history) > versions {
		old := history[0]
		if old.Before != "" {
			_ = os.RemoveAll(filepath.Join(space, "course.versions", old.Before))
		}
		history = history[1:]
	}
	if err := s.saveHistory(space, history); err != nil {
		return err
	}
	s.Applied(user, course)
	return nil
}

// Undo takes back the last modification.
func (s *Service) Undo(user, course string) error {
	space, err := s.dirs(user, course)
	if err != nil {
		return err
	}
	if st := s.State(user, course); st.Running {
		return refuse("une modification est en cours")
	}
	history, err := s.History(user, course)
	if err != nil {
		return err
	}
	if len(history) == 0 {
		return refuse("rien à annuler")
	}
	last := history[len(history)-1]
	current := filepath.Join(space, "course")
	if err := os.RemoveAll(current); err != nil {
		return err
	}
	if last.Before != "" {
		from := filepath.Join(space, "course.versions", last.Before)
		if _, err := os.Stat(from); err != nil {
			return refuse("cette version n'existe plus : réinitialise le cours")
		}
		if err := os.Rename(from, current); err != nil {
			return err
		}
	}
	if err := s.saveHistory(space, history[:len(history)-1]); err != nil {
		return err
	}
	s.Applied(user, course)
	return nil
}

// Reset gives the student the course of everybody back. Their progress stays.
func (s *Service) Reset(user, course string) error {
	space, err := s.dirs(user, course)
	if err != nil {
		return err
	}
	if st := s.State(user, course); st.Running {
		return refuse("une modification est en cours")
	}
	for _, d := range []string{"course", "course.versions", "course.next"} {
		if err := os.RemoveAll(filepath.Join(space, d)); err != nil {
			return err
		}
	}
	if err := os.Remove(filepath.Join(space, "customize.json")); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	s.mu.Lock()
	delete(s.states, key(user, course))
	s.mu.Unlock()
	s.Applied(user, course)
	return nil
}

// copyTree copies a course, refusing what is not a plain file or folder.
func copyTree(from, to string) error {
	return filepath.WalkDir(from, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(from, path)
		if err != nil {
			return err
		}
		target := filepath.Join(to, rel)
		switch {
		case d.IsDir():
			return os.MkdirAll(target, 0o700)
		case !d.Type().IsRegular():
			return fmt.Errorf("copy: %s is not a plain file", path)
		}
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err != nil {
			return err
		}
		if _, err := io.Copy(out, in); err != nil {
			out.Close()
			return err
		}
		return out.Close()
	})
}

// snapshot is the hash of every file of a folder, by name.
func snapshot(dir string) (map[string][32]byte, error) {
	out := map[string][32]byte{}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, path)
		out[filepath.ToSlash(rel)] = sha256.Sum256(data)
		return nil
	})
	return out, err
}

// changed lists the files that differ, are new or are gone.
func changed(before, after map[string][32]byte) []string {
	var out []string
	for name, sum := range after {
		if old, ok := before[name]; !ok || old != sum {
			out = append(out, name)
		}
	}
	for name := range before {
		if _, ok := after[name]; !ok {
			out = append(out, name+" (supprimé)")
		}
	}
	slices.Sort(out)
	return out
}

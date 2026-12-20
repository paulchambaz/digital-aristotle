// Package exam is the timed paper work: Claude writes a subject and its
// correction, the student prints it and answers by hand, a scan or photos of
// the sheets are cut down to the answers, and Claude grades them.
package exam

import (
	"cmp"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"digital-aristotle/study"
	"digital-aristotle/verify"
)

// Kind is the size of an exam.
type Kind string

const (
	Mini  Kind = "mini"
	Big   Kind = "grand"
	Final Kind = "final"
)

// Status of an exam, in the order it goes through them.
type Status string

const (
	Writing Status = "writing"
	Failed  Status = "failed" // not written
	Ready   Status = "ready"
	Running Status = "running"
	Stopped Status = "stopped" // waiting for the copy and its grading
	Grading Status = "grading"
	Graded  Status = "graded"
	// Abandoned is a sitting given up after it began. It counts for nothing.
	Abandoned Status = "abandoned"
)

const (
	penaltyPerMinute = 1.0
	weakPercent      = 60 // a lesson scored below is reopened
	bigEvery         = 15 // lessons studied between two big exams, and the most a big exam covers
	minutesPerLesson = 10 // the time of an exam asked for, unless told
	minMinutes       = 5  // the shortest exam asked for, and the longest
	maxMinutes       = 90
	finalSlice       = 12 // lessons of one final sitting
	miniFrom         = 2  // lessons never examined before a mini exam is due
	warning          = 5 * time.Minute
)

// Plan is what an exam is about.
type Plan struct {
	Kind    Kind     `json:"kind"`
	Nodes   []string `json:"nodes"`
	Minutes int      `json:"minutes"`
	Total   int      `json:"total"`
}

// Mark is the grade of one question.
type Mark struct {
	N       int     `json:"n"`
	Points  float64 `json:"points"`
	Max     float64 `json:"max"`
	Node    string  `json:"node"`
	Read    string  `json:"read"`
	Comment string  `json:"comment"`
}

// Score is what was obtained out of what.
type Score struct {
	Points float64 `json:"points"`
	Max    float64 `json:"max"`
}

// Percent of the maximum.
func (s Score) Percent() int {
	if s.Max <= 0 {
		return 0
	}
	return int(math.Round(100 * s.Points / s.Max))
}

// Exam is one sitting.
type Exam struct {
	ID string `json:"id"`
	Plan
	Status  Status    `json:"status"`
	Error   string    `json:"error"` // of the last writing or grading
	Created time.Time `json:"created"`
	Started time.Time `json:"started"`
	Stopped time.Time `json:"stopped"`
	Marked  time.Time `json:"marked"` // when the grade was recorded

	Score   Score            `json:"score"` // penalty taken off
	Penalty float64          `json:"penalty"`
	ByNode  map[string]Score `json:"by_node"`
	Marks   []Mark           `json:"marks"`
	Notes   string           `json:"notes"`
}

// Used is the time spent.
func (e Exam) Used() time.Duration { return e.Stopped.Sub(e.Started) }

// Deadline is when the time is over.
func (e Exam) Deadline() time.Time { return e.Started.Add(time.Duration(e.Minutes) * time.Minute) }

// penalty is one point per started minute over, at most the total.
func (e Exam) penalty() float64 {
	over := e.Stopped.Sub(e.Deadline())
	if over <= 0 {
		return 0
	}
	return min(float64(e.Total), math.Ceil(over.Minutes())*penaltyPerMinute)
}

// Service holds the exams.
type Service struct {
	progress *study.Progress
	claude   study.Asker
	author   string // instructions to write
	grader   string // instructions to grade
	known    func() ([]string, error)
	dir      string // one directory per exam
	work     string // working directory of the author
	store    store
	now      func() time.Time

	// Notify, if set, is a command run with the warnings of the clock as argument.
	Notify string
	// PerLesson, if set, is the minutes a lesson adds to an exam of the usual length, Warn whether
	// the student wants to be told five minutes before the end.
	PerLesson func() int
	Warn      func() bool
	// Scanner is the scanimage executable.
	Scanner string
	// Verify, if set, checks the corrections of the questions that carry a verified exercise.
	Verify *verify.Checker

	mu     sync.Mutex // one change of an exam at a time
	wait   sync.WaitGroup
	timers map[string][]*time.Timer
}

// Config of a Service.
type Config struct {
	Progress *study.Progress
	Claude   study.Asker
	Author   string
	Grader   string
	Known    func() ([]string, error) // the vocabulary the student has learned
	Database string
	Dir      string
	Work     string
}

// Open reads the exams. Those caught writing or grading by a restart go back.
func Open(c Config) (*Service, error) {
	st, err := openStore(c.Database)
	if err != nil {
		return nil, err
	}
	dir, err := filepath.Abs(c.Dir)
	if err != nil {
		return nil, err
	}
	s := &Service{progress: c.Progress, claude: c.Claude, author: c.Author, grader: c.Grader, known: c.Known,
		dir: dir, work: c.Work, store: st, now: time.Now, Scanner: "scanimage", timers: map[string][]*time.Timer{}}
	all, err := st.all()
	if err != nil {
		return nil, err
	}
	for _, e := range all {
		switch e.Status {
		case Writing:
			e.Status, e.Error = Failed, "interrompu par un redémarrage"
		case Grading:
			e.Status, e.Error = Stopped, "correction interrompue par un redémarrage"
		default:
			continue
		}
		if err := st.put(e); err != nil {
			return nil, err
		}
	}
	return s, nil
}

// StartTimers schedules the warnings of the exams still running.
func (s *Service) StartTimers() error {
	all, err := s.store.all()
	if err != nil {
		return err
	}
	for _, e := range all {
		if e.Status == Running {
			s.schedule(e)
		}
	}
	return nil
}

// Close waits for the work in progress and closes the database.
func (s *Service) Close() error {
	s.wait.Wait()
	return s.store.db.Close()
}

// All returns the exams, newest first.
func (s *Service) All() ([]Exam, error) {
	all, err := s.store.all()
	slices.Reverse(all)
	return all, err
}

func refuse(format string, args ...any) error {
	return fmt.Errorf("%w: %s", study.ErrRefused, fmt.Sprintf(format, args...))
}

var errUnknown = errors.New("exam: unknown exam")

// Get returns one exam.
func (s *Service) Get(id string) (Exam, error) {
	all, err := s.store.all()
	if err != nil {
		return Exam{}, err
	}
	i := slices.IndexFunc(all, func(e Exam) bool { return e.ID == id })
	if i < 0 {
		return Exam{}, errUnknown
	}
	return all[i], nil
}

// Current is the exam not sat to its end yet, if any.
func (s *Service) Current() (*Exam, error) {
	all, err := s.store.all()
	if err != nil {
		return nil, err
	}
	for _, e := range all {
		if e.Status == Writing || e.Status == Failed || e.Status == Ready || e.Status == Running {
			return &e, nil
		}
	}
	return nil, nil
}

// update changes an exam under the lock, if it is in one of the given states.
func (s *Service) update(id string, from []Status, change func(*Exam) error) (Exam, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, err := s.Get(id)
	if err != nil {
		return e, err
	}
	if !slices.Contains(from, e.Status) {
		return e, refuse("l'examen est à l'état %q", e.Status)
	}
	if err := change(&e); err != nil {
		return e, err
	}
	return e, s.store.put(e)
}

// Begin starts the clock.
func (s *Service) Begin(id string) error {
	e, err := s.update(id, []Status{Ready}, func(e *Exam) error {
		e.Status, e.Started = Running, s.now().UTC()
		return nil
	})
	if err == nil {
		s.schedule(e)
	}
	return err
}

// Stop stops the clock.
func (s *Service) Stop(id string) error {
	_, err := s.update(id, []Status{Running}, func(e *Exam) error {
		e.Status, e.Stopped = Stopped, s.now().UTC()
		e.Penalty = e.penalty()
		return nil
	})
	if err == nil {
		s.stopTimers(id)
	}
	return err
}

// Discard throws away a subject whose clock never started.
func (s *Service) Discard(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, err := s.Get(id)
	if err != nil {
		return err
	}
	if e.Status != Ready && e.Status != Failed {
		return refuse("un examen commencé ne se jette pas : abandonne-le")
	}
	return errors.Join(s.store.delete(id), os.RemoveAll(s.path(id)))
}

// Abandon gives up a sitting that began. It stays in the list, counts for nothing,
// and frees the place for another exam.
func (s *Service) Abandon(id string) error {
	_, err := s.update(id, []Status{Running, Stopped}, func(e *Exam) error {
		e.Status, e.Error = Abandoned, ""
		return nil
	})
	if err == nil {
		s.stopTimers(id)
	}
	return err
}

func (s *Service) stopTimers(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, t := range s.timers[id] {
		t.Stop()
	}
	delete(s.timers, id)
}

func (s *Service) path(id string, name ...string) string {
	return filepath.Join(append([]string{s.dir, id}, name...)...)
}

func (s *Service) schedule(e Exam) {
	if s.Notify == "" {
		return
	}
	at := func(when time.Time, message string) {
		if wait := when.Sub(s.now()); wait > 0 {
			s.timers[e.ID] = append(s.timers[e.ID], time.AfterFunc(wait, func() {
				if out, err := exec.Command(s.Notify, message).CombinedOutput(); err != nil {
					slog.Warn(fmt.Sprintf("exam: notify: %v: %s", err, out))
				}
			}))
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if e.Minutes >= 10 && (s.Warn == nil || s.Warn()) {
		at(e.Deadline().Add(-warning), "Examen : il reste 5 minutes.")
	}
	at(e.Deadline(), "Examen : TEMPS ÉCOULÉ. Chaque minute de plus coûte 1 point.")
}

// Situation is where the written work stands.
type Situation struct {
	Threshold int          // percentage that passes a lesson
	Studied   []study.View // lessons an exam may cover, weakest first
	Proposal  *Plan        // what to sit next
	Due       bool         // the cadence asks for it now
	Need      int          // lessons to work on, never examined, before the cadence asks for a mini exam
	Complete  bool         // every node mastered and passed in a final sitting
}

// last returns the score of each node at the latest graded exam covering it.
func last(all []Exam) map[string]Score {
	out := map[string]Score{}
	for _, e := range all {
		if e.Status == Graded {
			for node, score := range e.ByNode {
				out[node] = score
			}
		}
	}
	return out
}

// Threshold is the percentage of a final sitting that passes a lesson.
func (s *Service) Threshold() int { return cmp.Or(s.progress.Graph.ExamThreshold, 70) }

// Request is the plan of an exam the student asked for on the lessons chosen. Only the
// final sitting is not told by the number of lessons, and it is the proposed one, as is.
func (s *Service) Request(kind Kind, nodes []string, minutes int) (Plan, error) {
	nodes = slices.Compact(slices.Sorted(slices.Values(nodes)))
	if len(nodes) == 0 {
		return Plan{}, refuse("choisis au moins une leçon")
	}
	known := map[string]bool{}
	for _, n := range s.progress.Graph.Nodes {
		known[n.ID] = true
	}
	for _, id := range nodes {
		if !known[id] {
			return Plan{}, refuse("leçon inconnue : %q", id)
		}
	}
	if kind != Final {
		if len(nodes) > bigEvery {
			return Plan{}, refuse("%d leçons au plus par examen", bigEvery)
		}
		p := plan("", nodes)
		p.Minutes = min(maxMinutes, s.perLesson()*len(nodes))
		if minutes != 0 {
			if minutes < minMinutes || minutes > maxMinutes {
				return Plan{}, refuse("la durée va de %d à %d minutes", minMinutes, maxMinutes)
			}
			p.Minutes = minutes
		}
		return p, nil
	}
	situation, err := s.Situation()
	if err != nil {
		return Plan{}, err
	}
	if situation.Proposal == nil || situation.Proposal.Kind != Final ||
		!slices.Equal(slices.Sorted(slices.Values(situation.Proposal.Nodes)), nodes) {
		return Plan{}, refuse("l'examen final ne se compose pas lui-même")
	}
	return *situation.Proposal, nil
}

func (s *Service) perLesson() int {
	if s.PerLesson != nil {
		if n := s.PerLesson(); n > 0 {
			return n
		}
	}
	return minutesPerLesson
}

// Random is the plan of an exam on n lessons drawn at random among those worked on.
func (s *Service) Random(n, minutes int) (Plan, error) {
	situation, err := s.Situation()
	if err != nil {
		return Plan{}, err
	}
	var ids []string
	for _, v := range situation.Studied {
		ids = append(ids, v.Node.ID)
	}
	if len(ids) == 0 {
		return Plan{}, refuse("aucune leçon travaillée à examiner")
	}
	rand.Shuffle(len(ids), func(i, j int) { ids[i], ids[j] = ids[j], ids[i] })
	return s.Request("", ids[:min(max(n, 1), len(ids), bigEvery)], minutes)
}

// plan sizes an exam on the nodes chosen.
func plan(kind Kind, nodes []string) Plan {
	switch {
	case kind == Final:
		return Plan{Final, nodes, 45, 40}
	case kind == Mini || len(nodes) <= 4:
		minutes := 15
		if len(nodes) <= 2 {
			minutes = 10
		}
		return Plan{Mini, nodes, minutes, 20}
	default:
		return Plan{Big, nodes, min(45, max(30, 3*len(nodes))), 40}
	}
}

// Situation proposes the next exam.
func (s *Service) Situation() (Situation, error) {
	out := Situation{Threshold: s.Threshold()}
	views, err := s.progress.All()
	if err != nil {
		return out, err
	}
	all, err := s.store.all() // oldest first
	if err != nil {
		return out, err
	}
	threshold := s.Threshold()
	scores := last(all)
	passed := map[string]bool{} // in a final sitting
	examined := map[string]bool{}
	inBig := map[string]bool{}         // lessons already covered by a big exam
	gradedAt := map[string]time.Time{} // when each lesson was last marked
	for _, e := range all {
		if e.Status != Graded && e.Status != Stopped && e.Status != Grading {
			continue
		}
		for _, n := range e.Nodes {
			examined[n] = true
			if e.Kind != Mini {
				inBig[n] = true
			}
			if e.Status == Graded {
				gradedAt[n] = e.Marked
			}
			if e.Kind == Final && e.Status == Graded && e.Score.Percent() >= threshold {
				passed[n] = true
			}
		}
	}
	rank := func(v study.View) (int, int) {
		if score, ok := scores[v.Node.ID]; ok && score.Percent() < weakPercent {
			return 0, score.Percent()
		}
		if !examined[v.Node.ID] {
			return 1, v.State.Percent()
		}
		return 2, v.State.Percent()
	}
	mastered := 0
	for _, v := range views {
		if v.State.Studied() {
			out.Studied = append(out.Studied, v)
		}
		if v.Status == study.Mastered {
			mastered++
		}
	}
	slices.SortStableFunc(out.Studied, func(a, b study.View) int {
		ra, pa := rank(a)
		rb, pb := rank(b)
		return cmp.Or(cmp.Compare(ra, rb), cmp.Compare(pa, pb))
	})
	var fresh, notBig, remaining, retaken []string
	for _, v := range out.Studied {
		id := v.Node.ID
		if !examined[id] {
			fresh = append(fresh, id)
		}
		// A weak lesson worked on again since its mark is worth another try.
		if score, ok := scores[id]; ok && score.Percent() < weakPercent && v.State.Updated.After(gradedAt[id].Add(time.Minute)) {
			retaken = append(retaken, id)
		}
		if !inBig[id] {
			notBig = append(notBig, id)
		}
		if !passed[id] {
			remaining = append(remaining, id)
		}
	}
	first := func(ids []string, n int) []string { return ids[:min(n, len(ids))] }
	everything := mastered == len(views) && len(views) > 0
	var p Plan
	switch {
	case everything && len(remaining) == 0:
		out.Complete = true
		return out, nil
	case everything:
		p, out.Due = plan(Final, first(remaining, finalSlice)), true
	case len(notBig) >= bigEvery:
		p, out.Due = plan(Big, first(notBig, bigEvery)), true
	case len(out.Studied) == 0:
		out.Need = miniFrom
		return out, nil
	default:
		// Weak and new nodes first, then whatever is weakest.
		var ids []string
		for _, v := range first3(out.Studied) {
			ids = append(ids, v.Node.ID)
		}
		p, out.Due = plan(Mini, ids), len(fresh) >= miniFrom || len(retaken) > 0
		out.Need = max(0, miniFrom-len(fresh))
	}
	out.Proposal = &p
	return out, nil
}

func first3(v []study.View) []study.View { return v[:min(3, len(v))] }

// Kind names the size of an exam for the student.
func (k Kind) String() string {
	switch k {
	case Mini:
		return "mini-examen"
	case Big:
		return "grand examen"
	}
	return "examen final"
}

// Lines is what the exams say of a node, newest first.
func (s *Service) Lines(node string) ([]string, error) {
	all, err := s.All()
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range all {
		if score, ok := e.ByNode[node]; ok && e.Status == Graded {
			out = append(out, fmt.Sprintf("%s, %s : %s sur %s (%d %%)", e.Started.Local().Format("02/01/2006"), e.Kind, number(score.Points), number(score.Max), score.Percent()))
		}
	}
	return out, nil
}

// number writes points without useless decimals.
func number(v float64) string {
	return strings.Replace(fmt.Sprintf("%g", math.Round(v*100)/100), ".", ",", 1)
}

// weakNodes lists the lessons of a graded exam scored under the reopening line, weakest first.
func weakNodes(e Exam) []string {
	var out []string
	for _, id := range e.Nodes {
		if score, ok := e.ByNode[id]; ok && score.Percent() < weakPercent {
			out = append(out, id)
		}
	}
	slices.SortStableFunc(out, func(a, b string) int { return cmp.Compare(e.ByNode[a].Percent(), e.ByNode[b].Percent()) })
	return out
}

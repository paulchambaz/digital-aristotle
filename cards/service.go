package cards

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"digital-aristotle/web"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"math"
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
	"github.com/paulchambaz/flash"
)

type Service struct {
	decks     *flash.Collection
	course    string // directory of the <deck>.md of the course
	grader    flash.Grader
	threshold float64    // score a keyword needs to count as found
	sync      sync.Mutex // flash does not serialise pushes
	pushed    map[string][sha256.Size]byte
	// Tuning, if set, is what the student chose, read each time it is used.
	Tuning   func() Tuning
	Unlocked func(deck string) (bool, error)
	Title    func(deck string) string
	// After says what to do once a deck is done: a label and a path of the course.
	After func(deck string) (label, path string)
}

var packName = regexp.MustCompile(`^(vocab|rare)-0*(\d+)(-fr)?$`)

func (s *Service) Name(deck string) string {
	if m := packName.FindStringSubmatch(deck); m != nil {
		name := "Vocabulaire, paquet " + m[2]
		if m[1] == "rare" {
			name = "Mots rares, paquet " + m[2]
		}
		if m[3] != "" {
			name += " (sens inverse)"
		}
		return name
	}
	if s.Title != nil {
		return cmp.Or(s.Title(deck), deck)
	}
	return deck
}

// Tuning is how the student wants the cards to be studied.
type Tuning struct {
	Retention  float64 // chance of remembering a card when it comes back
	WorkingSet int     // cards learned at the same time
	MaxDays    int     // longest wait between two reviews
	Criterion  int     // spaced successes that make a card learned
	Threshold  float64 // share of the keywords and of the meaning that makes an answer right
	Difficulty string  // easy, medium or hard
	ShowDue    bool    // say when the card comes back
}

func (s *Service) tuning() (Tuning, bool) {
	if s.Tuning == nil {
		return Tuning{Threshold: s.threshold, ShowDue: true}, false
	}
	return s.Tuning(), true
}

// frontMatter is the settings of flash for a deck, as the head of its file. A deck that has its own
// head keeps it: the author of the course knows the deck.
func frontMatter(t Tuning, body []byte) string {
	if t.Retention == 0 || bytes.HasPrefix(bytes.TrimSpace(body), []byte("---")) {
		return ""
	}
	return fmt.Sprintf("---\nretention: %.2f\nworking_set: %d\nmax_interval: %dd\ncriterion: %d\ndifficulty: %s\n---\n", t.Retention, t.WorkingSet, t.MaxDays, t.Criterion, t.Difficulty)
}

func New(decks *flash.Collection, course string, grader flash.Grader, threshold float64) *Service {
	return &Service{decks: decks, course: course, grader: grader, threshold: threshold,
		pushed: map[string][sha256.Size]byte{}}
}

func (s *Service) Mount(mux *http.ServeMux) {
	mux.HandleFunc("GET /cards", s.list)
	mux.HandleFunc("GET /cards/{deck}", s.study)
	mux.Handle("POST /cards/{deck}", http.NewCrossOriginProtection().Handler(http.HandlerFunc(s.answer)))
	mux.Handle("POST /cards/{deck}/reset", http.NewCrossOriginProtection().Handler(http.HandlerFunc(s.reset)))
}

var (
	validName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)
	vocabPack = regexp.MustCompile(`^vocab-\d+$`)
)

func (s *Service) Progress(deck string) (total, remaining int, err error) {
	body, err := os.ReadFile(filepath.Join(s.course, deck+".md"))
	if errors.Is(err, fs.ErrNotExist) || !validName.MatchString(deck) {
		return 0, 0, nil
	}
	if err != nil {
		return 0, 0, err
	}
	if !s.decks.Exists(deck) {
		cards, err := flash.ParseDeck(filepath.Join(s.course, deck+".md"))
		if err == nil && len(cards) == 0 {
			err = fmt.Errorf("no card in %d bytes of %s.md", len(body), deck)
		}
		return len(cards), len(cards), err
	}
	if _, err := s.load(deck); err != nil {
		return 0, 0, err
	}
	stats, err := s.decks.Stats(deck)
	return stats.Total, stats.New + stats.Learning, err
}

func (s *Service) courseDecks() ([]string, error) {
	entries, err := os.ReadDir(s.course)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	var names []string
	for _, e := range entries {
		if name, ok := strings.CutSuffix(e.Name(), ".md"); ok && validName.MatchString(name) {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names, err
}

// A DeckItem is a deck of the list, or of a lesson. Its state tells where it stands: due (cards to review), new (open,
// not begun), fresh (begun, nothing due), done (every card learnt), locked (not open yet).
type DeckItem struct {
	Deck, Title, Sub string
	State            string
	Reason           string // why it is locked
	Owed, New        int    // cards to review, cards never seen
	Known            int    // how well a deck done is held, 0 to 100
	Detail           string // what the deck asks, when its state does not say it
}

// Tile states.
const (
	stateDue    = "due"
	stateNew    = "new"
	stateFresh  = "fresh"
	stateDone   = "done"
	stateLocked = "locked"
)

// secondsPerCard is the time one card takes, to answer it and to read the verdict. It is a guess, not
// a measure.
const secondsPerCard = 30

// Minutes is the time to go through n cards, to the minute, one at least.
func Minutes(n int) int { return max(1, (n*secondsPerCard+59)/60) }

// known is how well a deck done is held, from 0 to 100: how often its cards were answered right, and
// how long they stay in memory (a month is as good as it gets). A done deck is never under 20.
func known(st flash.DeckStats) int {
	level := 0.5*st.SuccessRate + 0.5*min(st.AvgStability/30, 1)
	return 20 + int(math.Round(65*level))
}

// titles are the name of a deck on its tile, and a few words more.
func (s *Service) titles(deck string) (title, sub string) {
	if m := packName.FindStringSubmatch(deck); m != nil {
		if m[3] != "" {
			return "Paquet " + m[2], "sens inverse"
		}
		return "Paquet " + m[2], ""
	}
	return s.Name(deck), ""
}

// detail says what a tile asks, in a few words.
func (t DeckItem) detail() string {
	if t.Detail != "" {
		return t.Detail
	}
	switch t.State {
	case stateDue:
		return count(t.Owed+t.New, "carte à voir", "cartes à voir")
	case stateNew:
		return "à commencer"
	case stateFresh:
		return "en cours"
	case stateDone:
		return "validé"
	}
	return "verrouillé"
}

// closed says why a deck that was never begun cannot be started, empty if it can. It does not read the
// cards of the packs of vocabulary, of which there are hundreds.
func (s *Service) closed(name string, g Gate, validated map[string]bool) (string, error) {
	switch {
	case strings.HasPrefix(name, "rare-"):
		return s.rareReason(g), nil
	case vocabPack.MatchString(name):
		if g.Current == "" || name == g.Current {
			return "", nil
		}
		return "Valide d'abord le paquet en cours.", nil
	}
	if base, ok := strings.CutSuffix(name, "-fr"); ok && vocabPack.MatchString(base) {
		if validated[base] {
			return "", nil
		}
		return "Ce sens s'ouvre quand le paquet est validé.", nil
	}
	return s.refusal(name, g)
}

// item is where a deck stands: st its statistics if it was begun, due its cards due, validated the packs of
// vocabulary done in the first sense.
func (s *Service) item(name string, st *flash.DeckStats, due int, gate Gate, validated map[string]bool) (DeckItem, error) {
	t := DeckItem{Deck: name}
	t.Title, t.Sub = s.titles(name)
	if st != nil {
		t.Owed, t.New = st.Due-st.New, st.New
		switch {
		case due > 0:
			t.State = stateDue
		case st.New == 0 && st.Learning == 0:
			t.State, t.Known = stateDone, known(*st)
		default:
			t.State = stateFresh
		}
		return t, nil
	}
	reason, err := s.closed(name, gate, validated)
	if err != nil {
		return t, err
	}
	t.State = stateNew
	if reason != "" {
		t.State, t.Reason = stateLocked, reason
	}
	return t, nil
}

// Item is where the deck of a lesson stands, as a tile of the list of decks. ok is false when the course
// has no such deck.
func (s *Service) Item(deck string) (t DeckItem, ok bool, err error) {
	if !validName.MatchString(deck) {
		return t, false, nil
	}
	if _, err := os.Stat(filepath.Join(s.course, deck+".md")); err != nil {
		return t, false, nil
	}
	gate, err := s.Gate()
	if err != nil {
		return t, false, err
	}
	validated := map[string]bool{}
	for _, name := range gate.Known {
		validated[name] = true
	}
	var started *flash.DeckStats
	due := 0
	if s.decks.Exists(deck) {
		st, err := s.decks.Stats(deck)
		if err != nil {
			return t, false, err
		}
		if st.Total > st.New {
			started, due = &st, st.Due
		}
	}
	t, err = s.item(deck, started, due, gate, validated)
	return t, true, err
}

func (s *Service) list(w http.ResponseWriter, r *http.Request) {
	items, err := s.decks.List()
	if err != nil {
		fail(w, r, err)
		return
	}
	course, err := s.courseDecks()
	if err != nil {
		fail(w, r, err)
		return
	}
	gate, err := s.Gate()
	if err != nil {
		fail(w, r, err)
		return
	}
	begun := map[string]flash.DeckStats{}
	due := map[string]int{}
	for _, d := range items {
		st, err := s.decks.Stats(d.Name)
		if err != nil {
			fail(w, r, err)
			return
		}
		if st.Total > st.New {
			begun[d.Name] = st
			due[d.Name] = d.Due
			if !slices.Contains(course, d.Name) {
				course = append(course, d.Name) // a deck that left the course keeps its progress
			}
		}
	}
	slices.Sort(course)
	validated := map[string]bool{}
	for _, name := range gate.Known {
		validated[name] = true
	}
	var toReview []DeckItem
	byKind := map[string][]DeckItem{}
	for _, name := range course {
		var st *flash.DeckStats
		if b, ok := begun[name]; ok {
			st = &b
		}
		t, err := s.item(name, st, due[name], gate, validated)
		if err != nil {
			fail(w, r, err)
			return
		}
		if t.State == stateDue {
			toReview = append(toReview, t)
			continue
		}
		kind := "lecons"
		if m := packName.FindStringSubmatch(name); m != nil {
			kind = map[string]string{"vocab": "vocabulaire", "rare": "rares"}[m[1]]
		}
		byKind[kind] = append(byKind[kind], t)
	}
	var groups []group
	for _, g := range []group{{Key: "lecons", Title: "Leçons"}, {Key: "vocabulaire", Title: "Vocabulaire", Small: true}, {Key: "rares", Title: "Mots rares", Small: true, Fold: true}} {
		if g.Tiles = byKind[g.Key]; len(g.Tiles) > 0 {
			groups = append(groups, g)
		}
	}
	render(w, r, http.StatusOK, listPage(toReview, groups))
}

func (s *Service) allowed(w http.ResponseWriter, r *http.Request, deck string) bool {
	reason, gate, err := s.Refusal(deck)
	if err != nil {
		fail(w, r, err)
		return false
	}
	if reason != "" {
		render(w, r, http.StatusForbidden, refusedPage(s.Name(deck), reason, gate))
	}
	return reason == ""
}

func (s *Service) load(deck string) (bool, error) {
	if !validName.MatchString(deck) {
		return false, nil
	}
	body, err := os.ReadFile(filepath.Join(s.course, deck+".md"))
	if errors.Is(err, fs.ErrNotExist) {
		return s.decks.Exists(deck), nil
	}
	if err != nil {
		return false, err
	}
	s.sync.Lock()
	defer s.sync.Unlock()
	// The settings of the student go in the head of the deck: flash reads them at each card.
	t, _ := s.tuning()
	body = append([]byte(frontMatter(t, body)), body...)
	hash := sha256.Sum256(body)
	if s.pushed[deck] == hash && s.decks.Exists(deck) {
		return true, nil
	}
	if _, err = s.decks.Push(deck, body, true); err == nil {
		s.pushed[deck] = hash
	}
	return true, err
}

func (s *Service) study(w http.ResponseWriter, r *http.Request) {
	deck := r.PathValue("deck")
	if validName.MatchString(deck) {
		if _, err := os.Stat(filepath.Join(s.course, deck+".md")); err == nil && !s.allowed(w, r, deck) {
			return
		}
	}
	found, err := s.load(deck)
	if err != nil {
		fail(w, r, err)
		return
	}
	if !found {
		web.NotFound(w, r)
		return
	}
	st, err := s.decks.Stats(deck)
	if err != nil {
		fail(w, r, err)
		return
	}
	if st.Total > 0 && st.New == 0 && st.Due == 0 {
		render(w, r, http.StatusOK, donePage(s.Name(deck), deck, st.Learning, s.next(deck)))
		return
	}
	next, err := s.decks.Next(deck)
	if err != nil {
		fail(w, r, err)
		return
	}
	if next.Card == nil {
		web.NotFound(w, r)
		return
	}
	render(w, r, http.StatusOK, questionPage(question{Name: s.Name(deck), Deck: deck, Card: *next.Card, Tally: s.withBoard(tallyOf(st, 1), deck, next.Card.ID)}))
}

func (s *Service) reset(w http.ResponseWriter, r *http.Request) {
	deck := r.PathValue("deck")
	if !s.decks.Exists(deck) {
		web.NotFound(w, r)
		return
	}
	if validName.MatchString(deck) && !s.allowed(w, r, deck) {
		return
	}
	if err := s.decks.Reset(deck); err != nil {
		fail(w, r, err)
		return
	}
	web.Redirect(w, r, "/cards/"+deck)
}

func (s *Service) answer(w http.ResponseWriter, r *http.Request) {
	deck := r.PathValue("deck")
	if !s.decks.Exists(deck) {
		web.NotFound(w, r)
		return
	}
	if validName.MatchString(deck) && !s.allowed(w, r, deck) {
		return
	}
	back := func() { web.Redirect(w, r, "/cards/"+deck) }
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	id, errID := strconv.ParseInt(r.PostFormValue("card_id"), 10, 64)
	reps, errReps := strconv.Atoi(r.PostFormValue("reps"))
	answer := strings.TrimSpace(r.PostFormValue("answer"))
	if errID != nil || errReps != nil || answer == "" {
		back()
		return
	}
	card, err := s.decks.Card(deck, id, reps)
	if errors.Is(err, flash.ErrStale) {
		back()
		return
	}
	if err != nil {
		fail(w, r, err)
		return
	}
	ctx, stop := context.WithTimeout(r.Context(), 30*time.Second)
	defer stop()
	grade, err := s.grader.Grade(ctx, card.Concept, card.Reference, answer)
	if err != nil {
		slog.Warn(fmt.Sprintf("cards: grade: %v", err))
		render(w, r, http.StatusBadGateway, questionPage(question{Name: s.Name(deck), Deck: deck, Card: card, Answer: answer, Error: "Le correcteur ne répond pas : rien n'est enregistré, ta réponse est gardée. Réessaie.", Tally: s.withBoard(s.tally(deck, 1), deck, card.ID)}))
		return
	}
	tuning, _ := s.tuning()
	// A threshold the student chose counts, whatever the grader was started with.
	if tuning.Threshold != s.threshold {
		grade.Correct = grade.KeywordsScore >= tuning.Threshold && grade.Accuracy >= tuning.Threshold
	}
	schedule, err := s.decks.Record(deck, id, reps, grade)
	if errors.Is(err, flash.ErrStale) {
		back()
		return
	}
	if err != nil {
		fail(w, r, err)
		return
	}
	reference, err := flash.RenderReference(card.Reference, answer, tuning.Threshold)
	if err != nil {
		fail(w, r, err)
		return
	}
	render(w, r, http.StatusOK, resultPage(result{Name: s.Name(deck), Deck: deck, Concept: card.Concept, Answer: answer,
		Reference: reference, Correct: grade.Correct, Note: due(tuning, schedule),
		Phase: phaseName(schedule.Phase), Days: schedule.IntervalDays, Session: schedule.InSession, Tally: s.withBoard(s.tally(deck, 0), deck, 0)}))
}

func (s *Service) tally(deck string, table int) tally {
	st, err := s.decks.Stats(deck)
	if err != nil {
		return tally{}
	}
	return tallyOf(st, table)
}

func (s *Service) withBoard(t tally, deck string, skip int64) tally {
	db, err := s.decks.DB(deck)
	if err != nil {
		return t
	}
	left, err := db.DueCards(deck)
	if err != nil {
		return t
	}
	t.New, t.Learning, t.Due, t.Left = 0, 0, 0, len(left)
	tuning, _ := s.tuning()
	threshold := tuning.Threshold
	for _, c := range left {
		switch c.Phase {
		case flash.PhaseNew:
			t.New++
		case flash.PhaseLearning, flash.PhaseRelearning:
			t.Learning++
		default:
			t.Due++
		}
		if c.ID == skip {
			t.Left--
			continue
		}
		ref, err := flash.RenderReference(c.Reference, "", threshold)
		if err != nil {
			ref = ""
		}
		col := 2
		switch c.Phase {
		case flash.PhaseNew:
			col = 0
		case flash.PhaseLearning, flash.PhaseRelearning:
			col = 1
		}
		t.Board = append(t.Board, tile{Concept: c.Concept, Reference: ref, Stage: col})
	}
	return t
}

func tallyOf(st flash.DeckStats, table int) tally {
	return tally{New: st.New, Learning: st.Learning, Due: st.Due, Left: max(0, st.New+st.Learning+st.Due-table), Total: st.Total}
}

func phaseName(p flash.Phase) string {
	switch p {
	case flash.PhaseReview:
		return "review"
	case flash.PhaseRelearning:
		return "relearning"
	}
	return "learning"
}

func due(t Tuning, s flash.Schedule) string {
	if !t.ShowDue {
		return ""
	}
	return note(s)
}

func note(s flash.Schedule) string {
	days := s.IntervalDays
	switch {
	case s.InSession:
		return "revient dans la séance"
	case days < 1:
		return "revient dans " + strconv.Itoa(max(1, int(days*24+0.5))) + " h"
	default:
		return "revient dans " + strconv.Itoa(int(days+0.5)) + " j"
	}
}

func render(w http.ResponseWriter, r *http.Request, status int, c templ.Component) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := c.Render(r.Context(), w); err != nil {
		slog.Warn(fmt.Sprintf("cards: render: %v", err))
	}
}

func fail(w http.ResponseWriter, r *http.Request, err error) {
	web.Fail(w, r, fmt.Errorf("cards: %w", err))
}

type way struct{ Label, Path string }

func (s *Service) next(deck string) way {
	if s.After != nil {
		if label, path := s.After(deck); label != "" {
			return way{label, path}
		}
	}
	return way{"Retour à l'accueil", "/"}
}

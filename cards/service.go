package cards

import (
	"cmp"
	"crypto/sha256"
	"digital-aristotle/web"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"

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
	Unlocked  func(deck string) (bool, error)
	Title     func(deck string) string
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
	begun := map[string]bool{}
	stats := map[string]flash.DeckStats{}
	var started []flash.DeckListItem
	for _, d := range items {
		st, err := s.decks.Stats(d.Name)
		if err != nil {
			fail(w, r, err)
			return
		}
		if st.Total > st.New {
			begun[d.Name] = true
			stats[d.Name] = st
			started = append(started, d)
		}
	}
	var available []string
	var later []entry // what is not open yet, and why, for the packs of vocabulary only
	for _, name := range course {
		if begun[name] || strings.HasPrefix(name, "rare-") {
			continue
		}
		if vocabPack.MatchString(name) && name != gate.Current {
			if name == gate.Current+"-fr" {
				if reason, err := s.refusal(name, gate); err == nil && reason != "" {
					later = append(later, entry{Deck: name, Name: s.Name(name), Reason: reason})
				}
			}
			continue
		}
		reason, err := s.refusal(name, gate)
		if err != nil {
			fail(w, r, err)
			return
		}
		if reason == "" {
			available = append(available, name)
		}
	}
	// A pack comes before its reverse, as on the front page.
	slices.SortFunc(started, func(a, b flash.DeckListItem) int { return strings.Compare(a.Name, b.Name) })
	var due, fresh, offered []entry
	for _, d := range started {
		st := stats[d.Name]
		e := entry{Deck: d.Name, Name: s.Name(d.Name), Owed: st.Due - st.New, New: st.New, Learning: st.Learning, Total: st.Total}
		e.Detail = e.detail()
		if d.Due > 0 {
			due = append(due, e)
		} else {
			fresh = append(fresh, e)
		}
	}
	for _, name := range available {
		offered = append(offered, entry{Deck: name, Name: s.Name(name)})
	}
	render(w, r, http.StatusOK, listPage(due, fresh, offered, later))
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
	grade, err := s.grader.Grade(r.Context(), card.Concept, card.Reference, answer)
	if err != nil {
		log.Printf("cards: grade: %v", err)
		render(w, r, http.StatusBadGateway, questionPage(question{Name: s.Name(deck), Deck: deck, Card: card, Answer: answer, Error: "Le correcteur ne répond pas : rien n'est enregistré, ta réponse est gardée. Réessaie.", Tally: s.withBoard(s.tally(deck, 1), deck, card.ID)}))
		return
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
	reference, err := flash.RenderReference(card.Reference, answer, s.threshold)
	if err != nil {
		fail(w, r, err)
		return
	}
	render(w, r, http.StatusOK, resultPage(result{Name: s.Name(deck), Deck: deck, Concept: card.Concept, Answer: answer,
		Reference: reference, Correct: grade.Correct, Note: note(schedule),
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
		ref, err := flash.RenderReference(c.Reference, "", s.threshold)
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
		log.Printf("cards: render: %v", err)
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

// Package cards is the flashcard review of the site, over its own flash
// collection. Course decks are loaded into it when they are first studied.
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

// Service serves the review pages under /cards.
type Service struct {
	decks     *flash.Collection
	course    string // directory of the <deck>.md of the course
	grader    flash.Grader
	threshold float64    // score a keyword needs to count as found
	sync      sync.Mutex // flash does not serialise pushes
	pushed    map[string][sha256.Size]byte
	// Unlocked reports whether the prerequisites of a node deck are met; nil means yes.
	Unlocked func(deck string) (bool, error)
	// Title, if set, names the deck of a node; empty for any other.
	Title func(deck string) string
}

var packName = regexp.MustCompile(`^(vocab|rare)-0*(\d+)(-fr)?$`)

// Name is what a deck is called on the pages.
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

// New reviews the decks found in course, keeping their state in decks.
func New(decks *flash.Collection, course string, grader flash.Grader, threshold float64) *Service {
	return &Service{decks: decks, course: course, grader: grader, threshold: threshold,
		pushed: map[string][sha256.Size]byte{}}
}

// Mount adds the routes of the service to mux.
func (s *Service) Mount(mux *http.ServeMux) {
	mux.HandleFunc("GET /cards", s.list)
	mux.HandleFunc("GET /cards/{deck}", s.study)
	mux.Handle("POST /cards/{deck}", http.NewCrossOriginProtection().Handler(http.HandlerFunc(s.answer)))
}

var (
	validName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)
	vocabPack = regexp.MustCompile(`^vocab-\d+$`)
)

// Progress tells how far the cards of a course deck are: how many it has and how
// many are not learned yet (new or still being acquired). total is 0 for a deck
// that does not exist; a deck never studied has everything remaining.
func (s *Service) Progress(deck string) (total, remaining int, err error) {
	body, err := os.ReadFile(filepath.Join(s.course, deck+".md"))
	if errors.Is(err, fs.ErrNotExist) || !validName.MatchString(deck) {
		return 0, 0, nil
	}
	if err != nil {
		return 0, 0, err
	}
	if !s.decks.Exists(deck) {
		// Counted without creating it, so that it does not appear as started.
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

// list shows the decks already begun, and those that may be started now.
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
	var started []flash.DeckListItem
	for _, d := range items {
		st, err := s.decks.Stats(d.Name)
		if err != nil {
			fail(w, r, err)
			return
		}
		if st.Total > st.New {
			begun[d.Name] = true
			started = append(started, d)
		}
	}
	var available []string
	for _, name := range course {
		// Rare words are not offered.
		if begun[name] || strings.HasPrefix(name, "rare-") {
			continue
		}
		// A pack already validated is begun, so only the current one is left.
		if vocabPack.MatchString(name) && name != gate.Current {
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
	var due, fresh, offered []entry
	for _, d := range started {
		e := entry{d.Name, s.Name(d.Name), fmt.Sprintf("%d à voir sur %d", d.Due, d.Total)}
		if d.Due > 0 {
			due = append(due, e)
		} else {
			fresh = append(fresh, e)
		}
	}
	for _, name := range available {
		offered = append(offered, entry{Deck: name, Name: s.Name(name)})
	}
	render(w, r, http.StatusOK, listPage(due, fresh, offered))
}

// allowed refuses, with the reason, a deck that may not be started yet.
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

// load brings the collection up to date with the course file of a deck. It
// reports whether the deck exists at all.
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
	// true: a file emptied by mistake must not erase the progress.
	if _, err = s.decks.Push(deck, body, true); err == nil {
		s.pushed[deck] = hash
	}
	return true, err
}

func (s *Service) study(w http.ResponseWriter, r *http.Request) {
	deck := r.PathValue("deck")
	// Before load, which would create the deck.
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
	next, err := s.decks.Next(deck)
	if err != nil {
		fail(w, r, err)
		return
	}
	if next.Card == nil {
		web.NotFound(w, r)
		return
	}
	st, err := s.decks.Stats(deck)
	if err != nil {
		fail(w, r, err)
		return
	}
	// flash then serves early reviews without end: say that one may stop.
	done := st.New == 0 && st.Due == 0
	render(w, r, http.StatusOK, questionPage(question{Name: s.Name(deck), Deck: deck, Card: *next.Card, Counts: &next.Counts, Done: done, Learning: st.Learning}))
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
	// A grading failure records nothing and keeps the typed answer.
	grade, err := s.grader.Grade(r.Context(), card.Concept, card.Reference, answer)
	if err != nil {
		log.Printf("cards: grade: %v", err)
		render(w, r, http.StatusBadGateway, questionPage(question{Name: s.Name(deck), Deck: deck, Card: card, Answer: answer, Error: "Le correcteur ne répond pas : rien n'est enregistré, ta réponse est gardée. Réessaie."}))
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
		Reference: reference, Correct: grade.Correct, Note: note(schedule)}))
}

// note says when the card comes back.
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

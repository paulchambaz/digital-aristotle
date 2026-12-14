package cards

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/paulchambaz/flash"
)

// The gate: vocabulary started and nothing due before any new content.

// Todo is one thing to do to open the gate.
type Todo struct {
	Deck, Text string
	Name       string // of the deck
	Title, Sub string // of the deck, as on its tile
	N          int    // cards to review, or to start
}

// Gate is where the day stands.
type Gate struct {
	Todo    []Todo   // empty when the gate is open
	Current string   // vocabulary pack being worked on, empty when all are validated
	Known   []string // packs validated latin to french
}

// Open reports whether new content may be started.
func (g Gate) Open() bool { return len(g.Todo) == 0 }

func (g Gate) String() string {
	if g.Open() {
		return "GATE: OK"
	}
	var b strings.Builder
	b.WriteString("GATE: BLOCKED")
	for _, t := range g.Todo {
		fmt.Fprintf(&b, "\n- %s : %s", t.Deck, t.Text)
	}
	return b.String()
}

// Word is a vocabulary word: its latin forms and french sense.
type Word struct{ Latin, French string }

// state is how far a course deck is.
type state struct {
	seen     bool // at least one card has been answered
	new      int  // cards never answered
	learning int
	owed     int // cards already seen and due
	total    int
}

func (s state) validated() bool { return s.total > 0 && s.new == 0 && s.learning == 0 }

// state reads a course deck without creating it when it was never opened.
func (s *Service) state(deck string) (state, error) {
	if !s.decks.Exists(deck) {
		cards, err := flash.ParseDeck(filepath.Join(s.course, deck+".md"))
		return state{new: len(cards), total: len(cards)}, err
	}
	if _, err := s.load(deck); err != nil {
		return state{}, err
	}
	st, err := s.decks.Stats(deck)
	return state{seen: st.Total > st.New, new: st.New, learning: st.Learning, owed: st.Due - st.New, total: st.Total}, err
}

// Gate computes the gate over the course decks. Rare words stay outside it.
func (s *Service) Gate() (Gate, error) {
	var g Gate
	names, err := s.courseDecks()
	if err != nil {
		return g, err
	}
	exists := map[string]bool{}
	for _, name := range names {
		exists[name] = true
	}
	var vocabulary []Todo
	for _, name := range names {
		pack := vocabPack.MatchString(name)
		// Only the decks that were opened, and the packs up to the current one, are read.
		if strings.HasPrefix(name, "rare-") || (!s.decks.Exists(name) && !(pack && g.Current == "")) {
			continue
		}
		st, err := s.state(name)
		if err != nil {
			return g, fmt.Errorf("deck %s: %w", name, err)
		}
		if st.owed > 0 {
			g.Todo = append(g.Todo, Todo{Deck: name, Text: fmt.Sprintf("%d cartes à revoir", st.owed), N: st.owed})
		}
		if !pack {
			continue
		}
		if st.validated() {
			g.Known = append(g.Known, name)
		}
		if g.Current != "" {
			continue
		}
		reverse := name + "-fr"
		switch {
		case !st.validated():
			g.Current = name
			if st.new > 0 {
				vocabulary = append(vocabulary, Todo{Deck: name, Text: fmt.Sprintf("%d mots à commencer", st.new), N: st.new})
			}
		case exists[reverse]:
			fr, err := s.state(reverse)
			if err != nil {
				return g, fmt.Errorf("deck %s: %w", reverse, err)
			}
			if !fr.validated() {
				g.Current = name
				if fr.new > 0 {
					vocabulary = append(vocabulary, Todo{Deck: reverse, Text: fmt.Sprintf("%d mots à commencer, du français au latin", fr.new), N: fr.new})
				}
			}
		}
	}
	g.Todo = append(g.Todo, vocabulary...)
	for i := range g.Todo {
		g.Todo[i].Name = s.Name(g.Todo[i].Deck)
		g.Todo[i].Title, g.Todo[i].Sub = s.titles(g.Todo[i].Deck)
	}
	return g, nil
}

// rareReason says why the rare words are not open: they wait for the whole vocabulary to be
// validated, in both senses. Empty when they are open.
func (s *Service) rareReason(g Gate) string {
	if g.Current == "" {
		return ""
	}
	return "Les mots rares s'ouvrent quand tout le vocabulaire est validé."
}

// refusal says why a deck may not be started now, empty if it may.
func (s *Service) refusal(deck string, g Gate) (string, error) {
	base, reverse := strings.CutSuffix(deck, "-fr")
	switch {
	case strings.HasPrefix(deck, "rare-"):
		return s.rareReason(g), nil
	case vocabPack.MatchString(deck):
		if deck != g.Current {
			if g.Current == "" {
				return "", nil
			}
			return "Le paquet de vocabulaire en cours est " + g.Current + " : valide-le dans les deux sens d'abord.", nil
		}
		return "", nil
	case reverse && vocabPack.MatchString(base):
		st, err := s.state(base)
		if err != nil || st.validated() {
			return "", err
		}
		return "Ce sens s'ouvre quand " + base + " est validé.", nil
	}
	if s.Unlocked != nil {
		ok, err := s.Unlocked(deck)
		if err != nil {
			return "", err
		}
		if !ok {
			return "Cette leçon est verrouillée : ses prérequis ne sont pas tous maîtrisés.", nil
		}
	}
	if !g.Open() {
		return "Avant d'avancer, fais les révisions dues et le paquet de vocabulaire en cours.", nil
	}
	return "", nil
}

// Refusal says why a deck cannot be studied now, empty if it can: a deck with a
// card already answered can always be reviewed.
func (s *Service) Refusal(deck string) (string, Gate, error) {
	st, err := s.state(deck)
	if err != nil || st.seen {
		return "", Gate{}, err
	}
	g, err := s.Gate()
	if err != nil {
		return "", g, err
	}
	reason, err := s.refusal(deck, g)
	return reason, g, err
}

// Known returns the words of the packs validated latin to french.
func (s *Service) Known() ([]Word, error) {
	g, err := s.Gate()
	if err != nil {
		return nil, err
	}
	var words []Word
	for _, pack := range g.Known {
		cards, err := flash.ParseDeck(filepath.Join(s.course, pack+".md"))
		if err != nil {
			return nil, err
		}
		for _, c := range cards {
			sense, _, _ := strings.Cut(c.Reference, "\n")
			words = append(words, Word{c.Concept, strings.ReplaceAll(sense, "*", "")})
		}
	}
	return words, nil
}

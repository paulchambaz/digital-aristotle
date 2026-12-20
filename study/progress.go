package study

import (
	"digital-aristotle/viz"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/a-h/templ"
)

const (
	target      = 4                  // level every subskill must reach
	reviewAfter = 7 * 24 * time.Hour // a mastered node unseen for this long is due
	minSkills   = 4
	maxSkills   = 10
	summaryMax  = 128 // words
)

// Status of a node.
type Status string

const (
	Locked    Status = "locked"
	Available Status = "available"
	Learning  Status = "learning"
	Mastered  Status = "mastered"
)

// Deck is the state of the cards of a node.
type Deck struct {
	Exists    bool
	Validated bool
	Total     int
	Remaining int    // cards not learned yet
	Blocked   string // why it cannot be started now
}

// ErrRefused wraps every rule a save can break.
var ErrRefused = errors.New("refused")

func refuse(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrRefused, fmt.Sprintf(format, args...))
}

// Progress is the graph of a course and what is saved about it.
type Progress struct {
	Graph  Graph
	Course string
	Typst  string // typst executable
	store  store
	deck   func(node string) (Deck, error)
	now    func() time.Time
	// Unverified says that there is no verifier here: the levels then do not wait for verified exercises.
	Unverified bool
	// Closed, if set, tells whether the gate is closed: no node is started then.
	Closed func() (bool, error)
	// Exams, if set, lists what the written exams say of a node.
	Exams func(node string) ([]string, error)
	// Cards, if set, tells the work and the forecast of the cards.
	Cards func(now time.Time) (viz.Activity, error)
	// Taken, if set, counts the exams graded.
	Taken func() (int, error)
	// Weak, if set, lists the nodes the exams scored badly.
	Weak func() ([]string, error)
	// Tile, if set, draws the deck of a node as the list of decks does; nil when it has none.
	Tile func(node string) (templ.Component, error)
}

// Open reads the graph of course and the states in file; deck tells how far the
// cards of a node are.
func Open(course, file string, deck func(string) (Deck, error)) (*Progress, error) {
	g, err := LoadGraph(course)
	if err != nil {
		return nil, err
	}
	s, err := openStore(file)
	if err != nil {
		return nil, err
	}
	return &Progress{Graph: g, Course: course, Typst: "typst", store: s, deck: deck, now: time.Now}, nil
}

// Close closes the database.
func (p *Progress) Close() error { return p.store.db.Close() }

// View is a node as it stands.
type View struct {
	Node    Node
	State   State
	Status  Status
	Missing []string // prerequisites not mastered
	Due     bool     // mastered, to be reviewed
}

func (p *Progress) view(n Node, all map[string]State) View {
	v := View{Node: n, State: all[n.ID]}
	for _, r := range n.Requires {
		if !all[r].Mastered {
			v.Missing = append(v.Missing, r)
		}
	}
	switch {
	case v.State.Mastered:
		v.Status = Mastered
		v.Due = p.now().Sub(v.State.Updated) >= reviewAfter
	case v.Missing != nil:
		v.Status = Locked
	case v.State.Studied():
		v.Status = Learning
	default:
		v.Status = Available
	}
	return v
}

// All returns every node in the order of the book.
func (p *Progress) All() ([]View, error) {
	all, err := states(p.store.db)
	if err != nil {
		return nil, err
	}
	views := make([]View, len(p.Graph.Nodes))
	for i, n := range p.Graph.Nodes {
		views[i] = p.view(n, all)
	}
	return views, nil
}

// Show returns one node.
func (p *Progress) Show(id string) (View, error) {
	n, ok := p.Graph.Node(id)
	if !ok {
		return View{}, refuse("%q is not a node of the graph", id)
	}
	all, err := states(p.store.db)
	if err != nil {
		return View{}, err
	}
	return p.view(n, all), nil
}

// History returns the changes of a node, oldest first.
func (p *Progress) History(id string) ([]Point, error) { return p.store.history(id) }

// Deck tells how far the cards of a node are.
func (p *Progress) Deck(id string) (Deck, error) { return p.deck(id) }

// Update is one save of a node: it carries every subskill.
type Update struct {
	Skills     []Skill `json:"subskills"`
	Mastered   *bool   `json:"mastered"` // nil keeps it, unless a level fell
	Notes      *string `json:"notes"`    // nil keeps them
	NewSession bool    `json:"new_session"`
}

// Save applies the update if it breaks no rule.
func (p *Progress) Save(id string, u Update) (View, error) {
	n, ok := p.Graph.Node(id)
	if !ok {
		return View{}, refuse("%q is not a node of the graph", id)
	}
	// Outside the transaction: they read another database, or files.
	deck, deckErr := p.deck(id)
	bank, err := Bank(p.Course, id)
	if err != nil {
		return View{}, err
	}
	closed := false
	if p.Closed != nil {
		var err error
		if closed, err = p.Closed(); err != nil {
			return View{}, fmt.Errorf("gate: %w", err)
		}
	}

	tx, err := p.store.db.Begin()
	if err != nil {
		return View{}, err
	}
	defer tx.Rollback()
	all, err := states(tx)
	if err != nil {
		return View{}, err
	}
	before := p.view(n, all)
	if before.Status == Locked {
		return View{}, refuse("node %q is locked, master first: %s", id, strings.Join(before.Missing, ", "))
	}

	if closed && !before.State.Studied() {
		return View{}, refuse("the gate is closed, node %q cannot be started", id)
	}

	now := p.now().UTC().Truncate(time.Second)
	next := before.State
	next.Updated = now
	if u.NewSession || next.Sessions == 0 {
		next.Sessions++
	}
	if u.Notes != nil {
		next.Notes = *u.Notes
	}
	skills, changed, err := merge(before.State.Skills, u.Skills, now)
	if err != nil {
		return View{}, err
	}
	next.Skills = skills
	// A node with verified exercises: no level of 4 or more without one of them answered right.
	if len(bank) > 0 && !p.Unverified && rises(before.State.Skills, skills) {
		ok, err := p.verified(tx, id)
		if err != nil {
			return View{}, err
		}
		if !ok {
			return View{}, refuse("node %q has verified exercises: a level of %d or more needs one of them answered right first (study exercice tirer, then study exercice check)", id, target)
		}
	}
	weak := slices.ContainsFunc(skills, func(k Skill) bool { return k.Level < target })

	switch {
	case u.Mastered != nil && !*u.Mastered:
		next.Mastered = false
	case u.Mastered != nil && !before.State.Mastered:
		switch {
		case weak:
			return View{}, refuse("mastered needs every subskill at %d/5 or more", target)
		case deckErr != nil:
			return View{}, fmt.Errorf("deck of %q: %w", id, deckErr)
		case !deck.Exists:
			return View{}, refuse("node %q has no deck of cards yet", id)
		case !deck.Validated:
			return View{}, refuse("deck %q is not validated, %d of %d cards left to learn", id, deck.Remaining, deck.Total)
		}
		next.Mastered = true
	case weak:
		if u.Mastered != nil {
			return View{}, refuse("mastered needs every subskill at %d/5 or more", target)
		}
		next.Mastered = false
	}

	if err := write(tx, id, next, changed || next.Mastered != before.State.Mastered); err != nil {
		return View{}, err
	}
	if err := tx.Commit(); err != nil {
		return View{}, err
	}
	all[id] = next
	return p.view(n, all), nil
}

// rises says whether a subskill reaches the target level it did not have.
func rises(before, after []Skill) bool {
	old := map[string]int{}
	for _, k := range before {
		old[k.Name] = k.Level
	}
	for _, k := range after {
		if k.Level >= target && old[k.Name] < target {
			return true
		}
	}
	return false
}

// merge checks the subskills of an update against the saved ones. None may
// disappear, which would erase a weakness. A skill keeps its date until its
// level or evidence changes.
func merge(old, update []Skill, now time.Time) (skills []Skill, changed bool, err error) {
	if len(update) < minSkills || len(update) > maxSkills {
		return nil, false, refuse("a node has %d to %d subskills, got %d", minSkills, maxSkills, len(update))
	}
	saved := map[string]Skill{}
	for _, k := range old {
		saved[k.Name] = k
	}
	seen := map[string]bool{}
	for _, k := range update {
		k.Name, k.Evidence = strings.TrimSpace(k.Name), strings.TrimSpace(k.Evidence)
		switch {
		case k.Name == "" || seen[k.Name]:
			return nil, false, refuse("subskill names must be present and distinct (%q)", k.Name)
		case k.Level < 0 || k.Level > 5:
			return nil, false, refuse("%q: level %d is not within 0 to 5", k.Name, k.Level)
		case k.Evidence == "":
			return nil, false, refuse("%q: no evidence given", k.Name)
		}
		seen[k.Name] = true
		prev, known := saved[k.Name]
		changed = changed || !known || prev.Level != k.Level
		k.Checked = now
		if known && prev.Level == k.Level && prev.Evidence == k.Evidence {
			k.Checked = prev.Checked
		}
		skills = append(skills, k)
	}
	for _, k := range old {
		if !seen[k.Name] {
			return nil, false, refuse("subskill %q is missing, a saved subskill cannot be dropped or renamed", k.Name)
		}
	}
	return skills, changed, nil
}

// Summary is the running summary of the whole course.
func (p *Progress) Summary() (string, error) {
	var text string
	err := p.store.db.QueryRow(`SELECT COALESCE((SELECT text FROM summary), '')`).Scan(&text)
	return text, err
}

// SetSummary replaces it.
func (p *Progress) SetSummary(text string) error {
	text = strings.TrimSpace(text)
	if n := len(strings.Fields(text)); n == 0 || n > summaryMax {
		return refuse("the summary has 1 to %d words, got %d", summaryMax, n)
	}
	_, err := p.store.db.Exec(`INSERT INTO summary VALUES (1, ?) ON CONFLICT(id) DO UPDATE SET text = excluded.text`, text)
	return err
}

// Reopen takes back the mastery of a studied node and lowers its levels to 3 at
// most: written work overrides a confident oral session. why goes in the notes.
func (p *Progress) Reopen(id, why string) error {
	tx, err := p.store.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	all, err := states(tx)
	if err != nil {
		return err
	}
	state, ok := all[id]
	if !ok {
		return nil
	}
	state.Mastered, state.Updated = false, p.now().UTC().Truncate(time.Second)
	state.Skills = slices.Clone(state.Skills)
	for i := range state.Skills {
		state.Skills[i].Level = min(state.Skills[i].Level, target-1)
	}
	state.Notes = strings.TrimSpace(state.Notes + "\n\n" + why)
	if err := write(tx, id, state, true); err != nil {
		return err
	}
	return tx.Commit()
}

// Reason is the text of a refusal, for the reader.
func Reason(err error) string { return strings.TrimPrefix(err.Error(), ErrRefused.Error()+": ") }

// Resume is the path of the page where work on a node goes on: the sheet to
// read first, then the tutor, then the cards.
func (p *Progress) Resume(node string) (string, error) {
	v, err := p.Show(node)
	if err != nil {
		return "", err
	}
	d, err := p.Deck(node)
	if err != nil {
		return "", err
	}
	base := "/progress/" + node
	skills := v.State.Skills
	tutored := len(skills) > 0 && !slices.ContainsFunc(skills, func(k Skill) bool { return k.Level < 4 })
	switch {
	case v.Status == Locked:
		return base, nil
	case v.Status == Mastered && !v.Due:
		return base, nil
	case v.Due:
		return base + "/tutor", nil
	case !v.State.Studied() && !(d.Exists && d.Remaining < d.Total):
		return base + "/sheet", nil
	case !tutored:
		return base + "/tutor", nil
	case d.Exists && !d.Validated && d.Blocked == "":
		return "/cards/" + node, nil
	}
	return base + "/tutor", nil
}

// Next picks a node: a review that is due, else one in progress, else a new one.
func Next(views []View) (*View, string) {
	for _, choice := range []struct {
		why  string
		fits func(View) bool
	}{
		{"À revoir", func(v View) bool { return v.Due }},
		{"En cours", func(v View) bool { return v.Status == Learning }},
		{"Nouvelle leçon", func(v View) bool { return v.Status == Available }},
	} {
		for _, v := range views {
			if choice.fits(v) {
				return &v, choice.why
			}
		}
	}
	return nil, ""
}

package study

import (
	"fmt"
	"slices"
	"strings"

	"digital-aristotle/viz"
)

// A step is the one thing to do next on a lesson. A step that is inert cannot be taken yet: the reason is
// in Why, and Alt is the way to what has to come first.
type step struct {
	Label, Why string
	Href       string
	Inert      bool
	Sheet      bool  // the step is to read the sheet
	Alt        *link // another way, when this one is closed
}

type link struct{ Label, Href string }

func (d nodePageData) tutored() bool {
	skills := d.View.State.Skills
	return len(skills) > 0 && !slices.ContainsFunc(skills, func(k Skill) bool { return k.Level < 4 })
}

// sheetLink is the way to the sheet: where reading stopped, and how to say it.
func (d nodePageData) sheetLink(url func(string) string) link {
	href := url("/progress/" + d.View.Node.ID + "/sheet")
	r := d.Reading
	switch {
	case r.Done():
		return link{"Relire la fiche", href}
	case r.Count() > 0:
		part := r.NextPart()
		return link{fmt.Sprintf("Reprendre la fiche · partie %d sur %d", part, r.Total), href + "?partie=" + itoa(part)}
	}
	return link{"Lire la fiche", href}
}

// next is what to do now, with a word on why. Reading the sheet is always offered beside it (see sheetLink).
func (d nodePageData) next(url func(string) string) step {
	id := d.View.Node.ID
	begun := d.Deck.Exists && d.Deck.Remaining < d.Deck.Total
	read := d.sheetLink(url)
	switch {
	case d.State.Key == "locked":
		s := step{Label: "Leçon verrouillée", Why: "Elle s'ouvre quand ses prérequis sont maîtrisés.", Inert: true}
		for _, m := range d.Requires {
			if slices.Contains(d.View.Missing, m.ID) {
				s.Alt = &link{"Commencer par « " + Short(m.Title, 40) + " »", url("/progress/" + m.ID)}
				break
			}
		}
		return s
	case d.State.Key == "gated":
		return step{Label: "Commencer la leçon", Why: gatedReason, Inert: true, Alt: &link{"Faire les cartes", url("/cards")}}
	case d.View.Status == Mastered && d.View.Due:
		return step{Label: "Réviser avec le tuteur", Why: "Plus d'une semaine sans y toucher : un rappel fixe l'acquis.", Href: url("/progress/" + id + "/tutor")}
	case d.View.Status == Mastered:
		return step{Label: "Relire la fiche", Why: "Maîtrisée. Tu peux la relire quand tu veux.", Href: read.Href, Sheet: true}
	case !d.View.State.Studied() && !begun:
		return step{Label: read.Label, Why: "On lit d'abord, on est interrogé ensuite.", Href: read.Href, Sheet: true}
	case !d.tutored():
		return step{Label: "Travailler avec le tuteur", Why: "Le tuteur t'interroge jusqu'à ce que chaque sous-compétence atteigne 4 sur 5.", Href: url("/progress/" + id + "/tutor")}
	case d.Deck.Exists && !d.Deck.Validated && d.Deck.Blocked == "":
		return step{Label: fmt.Sprintf("Apprendre les cartes (%d)", d.Deck.Remaining), Why: "Tu as compris : les cartes fixent maintenant le vocabulaire et les formes.", Href: url("/cards/" + id)}
	}
	return step{Label: "Travailler avec le tuteur", Why: "Le tuteur t'interroge jusqu'à ce que chaque sous-compétence atteigne 4 sur 5.", Href: url("/progress/" + id + "/tutor")}
}

// A skillRow is a skill of the lesson, with how it moved since the last save.
type skillRow struct {
	Skill
	Trend int // +1 up, -1 down, 0 as before
}

// A skillGroups is the skills of a lesson cut by what to do about them.
type skillGroups struct {
	Work   []skillRow // evaluated and under the goal, the weakest first
	Done   []skillRow // at the goal or over
	Fresh  []skillRow // never evaluated
	Levels []int      // every level, for the radar, in the order of the lesson
}

// unevaluated tells that the tutor has not looked at a skill yet.
func unevaluated(k Skill) bool {
	return k.Level == 0 && (strings.TrimSpace(k.Evidence) == "" || strings.Contains(strings.ToLower(k.Evidence), "pas encore évalu"))
}

// groupSkills cuts the skills, and takes the trend of each from the history of the lesson.
func groupSkills(skills []Skill, history []Point) skillGroups {
	trend := map[string]int{}
	for _, t := range traces(history) {
		switch {
		case t.Change > 0:
			trend[t.Name] = 1
		case t.Change < 0:
			trend[t.Name] = -1
		}
	}
	var g skillGroups
	for _, k := range skills {
		row := skillRow{k, trend[k.Name]}
		g.Levels = append(g.Levels, k.Level)
		switch {
		case unevaluated(k):
			g.Fresh = append(g.Fresh, row)
		case k.Level >= target:
			g.Done = append(g.Done, row)
		default:
			g.Work = append(g.Work, row)
		}
	}
	slices.SortStableFunc(g.Work, func(a, b skillRow) int { return a.Level - b.Level })
	return g
}

// atGoal counts the skills at the goal or over.
func atGoal(skills []Skill) (n int) {
	for _, k := range skills {
		if k.Level >= target {
			n++
		}
	}
	return n
}

// conditions are what a lesson needs to be mastered, and whether each is met.
type condition struct {
	Text string
	Met  bool
}

func (d nodePageData) conditions() []condition {
	return []condition{
		{"Chaque sous-compétence à 4 sur 5 au moins", len(d.View.State.Skills) > 0 && atGoal(d.View.State.Skills) == len(d.View.State.Skills)},
		{"Le paquet de cartes validé", d.Deck.Exists && d.Deck.Validated},
		{"Confirmée par le tuteur", d.View.State.Mastered},
	}
}

// chipText names the state of the lesson in a word.
func (d nodePageData) chipText() string {
	switch d.State.Key {
	case "mastered":
		return "maîtrisée"
	case "due":
		return "à revoir"
	case "learning":
		return "en cours"
	case "locked":
		return "verrouillée"
	}
	return "nouvelle"
}

// heroStyle gives a lesson mastered its green, as in the list of lessons.
func (d nodePageData) heroStyle() string {
	if d.State.Key == "mastered" {
		return "--k:" + itoa(lessonKnown(d.View))
	}
	return ""
}

// radarLevels are the skills of the lesson as the radar draws them.
func radarLevels(skills []Skill) []viz.Level {
	out := make([]viz.Level, len(skills))
	for i, k := range skills {
		out[i] = viz.Level{Label: k.Name, Value: k.Level}
	}
	return out
}

// cardsText says in a few words where the cards of the lesson stand, for the step Cartes.
func (d nodePageData) cardsText() string {
	switch {
	case d.DeckErr != "":
		return "Paquet illisible."
	case !d.Deck.Exists:
		return "Pas encore de cartes pour cette leçon."
	case d.Deck.Validated:
		return fmt.Sprintf("%d cartes apprises.", d.Deck.Total)
	}
	return fmt.Sprintf("%d cartes sur %d restent à apprendre.", d.Deck.Remaining, d.Deck.Total)
}

// readText says how far the sheet was read, for the step Fiche.
func (d nodePageData) readText() string {
	switch p := d.Reading.Percent(); {
	case !d.Written:
		return "Le passage du livre, en attendant la fiche."
	case d.Reading.Done():
		return "Fiche lue en entier."
	case p > 0:
		return fmt.Sprintf("Fiche lue à %d %%.", p)
	}
	return "La fiche est écrite : un résumé fait pour retenir."
}

// tutorText says where the work with the tutor stands, for the step Tuteur.
func (d nodePageData) tutorText() string {
	switch {
	case d.View.Status == Mastered:
		return "Maîtrisée : toutes les sous-compétences à 4 sur 5."
	case d.View.State.Studied():
		return fmt.Sprintf("Niveau moyen %d %% : continue jusqu'à 4 sur 5 partout.", d.View.State.Percent())
	}
	return "Une séance de questions jusqu'à la maîtrise."
}

package study

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"digital-aristotle/viz"
)

// Goal is a step a course proposes to its students: what it is called, what it asks, and what is
// counted to know how far each one is. The course says it in goals.json, in its own voice.
type Goal struct {
	Title   string `json:"title"`
	Detail  string `json:"detail"`
	Theme   string `json:"theme"`   // goals of one theme are shown together
	Measure string `json:"measure"` // one of Measures
	Target  int    `json:"target"`
}

// Measures are what a goal can count.
var Measures = []string{
	"lessons",         // lessons mastered
	"lessons_percent", // part of the lessons mastered, target from 1 to 100
	"chapters",        // chapters whose lessons are all mastered
	"words",           // words of the validated vocabulary packs
	"streak",          // days in a row worked
	"days",            // days worked, in a row or not
	"exams",           // exams handed in and graded
}

// MinGoals is how many goals a course must propose.
const MinGoals = 10

// LoadGoals reads <course>/goals.json. ok is false when the course has none.
func LoadGoals(course string) (goals []Goal, ok bool, err error) {
	data, err := os.ReadFile(filepath.Join(course, "goals.json"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	var file struct {
		Goals []Goal `json:"goals"`
	}
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, true, fmt.Errorf("goals.json: %w", err)
	}
	return file.Goals, true, nil
}

// GoalProblems says what is wrong with the goals of a course.
func GoalProblems(goals []Goal) (out []string) {
	if len(goals) < MinGoals {
		out = append(out, fmt.Sprintf("goals.json : %d objectifs, il en faut au moins %d", len(goals), MinGoals))
	}
	themes := map[string]bool{}
	for i, g := range goals {
		at := fmt.Sprintf("goals.json, objectif %d (%q)", i+1, g.Title)
		switch {
		case g.Title == "" || g.Detail == "" || g.Theme == "":
			out = append(out, at+" : titre, détail et thème sont obligatoires")
		case !slices.Contains(Measures, g.Measure):
			out = append(out, fmt.Sprintf("%s : mesure inconnue %q, parmi %v", at, g.Measure, Measures))
		case g.Target < 1 || (g.Measure == "lessons_percent" && g.Target > 100):
			out = append(out, at+" : cible hors limites")
		}
		themes[g.Theme] = true
	}
	if len(goals) >= MinGoals && len(themes) < 3 {
		out = append(out, "goals.json : au moins trois thèmes différents")
	}
	return out
}

// defaults are the goals of a course that gave none.
func defaults() []Goal {
	return []Goal{
		{"Première leçon", "Maîtriser une première leçon", "Leçons", "lessons", 1},
		{"Dix leçons", "Maîtriser 10 leçons", "Leçons", "lessons", 10},
		{"Mi-chemin", "Maîtriser la moitié du cours", "Leçons", "lessons_percent", 50},
		{"Tout le cours", "Maîtriser toutes les leçons", "Leçons", "lessons_percent", 100},
		{"Un chapitre complet", "Maîtriser toutes les leçons d'un chapitre", "Leçons", "chapters", 1},
		{"Cent mots", "Valider 100 mots de vocabulaire", "Vocabulaire", "words", 100},
		{"Cinq cents mots", "Valider 500 mots de vocabulaire", "Vocabulaire", "words", 500},
		{"Trois jours de suite", "Travailler trois jours de suite", "Régularité", "streak", 3},
		{"Une semaine de suite", "Travailler sept jours de suite", "Régularité", "streak", 7},
		{"Un mois de suite", "Travailler trente jours de suite", "Régularité", "streak", 30},
		{"Première copie", "Rendre et faire corriger un premier examen", "Examens", "exams", 1},
	}
}

// count is how much of what the goal measures the student has, and the target in the same unit.
func (g Goal) count(views []View, chapters []Chapter, a viz.Activity, streak, exams int) (have, target int) {
	done := mastered(views)
	switch g.Measure {
	case "lessons":
		return done, g.Target
	case "lessons_percent":
		// A part of the lessons, counted up: 50 % of 67 is 34.
		return done, max(1, (len(views)*g.Target+99)/100)
	case "chapters":
		n := 0
		for _, c := range chapters {
			if len(c.Views) > 1 && c.Mastered == len(c.Views) {
				n++
			}
		}
		return n, g.Target
	case "words":
		return a.Words, g.Target
	case "streak":
		return streak, g.Target
	case "days":
		n := 0
		for _, reviews := range a.Days {
			if reviews > 0 {
				n++
			}
		}
		return n, g.Target
	case "exams":
		return exams, g.Target
	}
	return 0, g.Target
}

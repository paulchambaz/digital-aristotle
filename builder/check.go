package builder

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/paulchambaz/flash"

	"digital-aristotle/study"
	"digital-aristotle/verify"
)

// Report is what a course holds and what keeps it from being studied.
type Report struct {
	Title                string
	Nodes, Sheets, Decks int
	Exercises            int  // templates of the banks of exercises
	Unverified           bool // there are exercises but no verifier to check them here
	Problems             []string
	NoSheet, NoDeck      []string // leçons sans fiche, sans paquet : pas des erreurs
}

func (r Report) String() string {
	s := fmt.Sprintf("%s : %d nœuds, %d fiches, %d paquets", r.Title, r.Nodes, r.Sheets, r.Decks)
	if r.Exercises > 0 {
		s += fmt.Sprintf(", %d exercices", r.Exercises)
	}
	s += "\n"
	if r.Unverified {
		s += "exercices non vérifiés : pas de python avec sympy ici (-python)\n"
	}
	if len(r.NoSheet) > 0 {
		s += "sans fiche : " + strings.Join(r.NoSheet, ", ") + "\n"
	}
	if len(r.NoDeck) > 0 {
		s += "sans paquet : " + strings.Join(r.NoDeck, ", ") + "\n"
	}
	if len(r.Problems) == 0 {
		return s + "OK\n"
	}
	return s + "- " + strings.Join(r.Problems, "\n- ") + "\n"
}

// Check reads a course as the site will: the graph, the passage and sheet of
// every node, the decks, and the banks of exercises (read, not verified).
func Check(course, typst string) Report {
	return CheckContext(context.Background(), course, typst)
}

// CheckContext is Check that stops when ctx ends, the lessons compiled in parallel.
func CheckContext(ctx context.Context, course, typst string) Report {
	return CheckWith(ctx, course, typst, verify.Checker{})
}

// nodeResult is what the check of one lesson found.
type nodeResult struct {
	problems        []string
	noSheet, noDeck bool
	sheet           bool
}

// parallel is how many lessons are compiled at once: typst is the slow part of a check.
const parallel = 4

// CheckWith is CheckContext that also verifies every exercise of the banks, when v can run.
func CheckWith(ctx context.Context, course, typst string, v verify.Checker) (r Report) {
	problem := func(format string, args ...any) { r.Problems = append(r.Problems, fmt.Sprintf(format, args...)) }
	info, err := study.LoadInfo(course)
	if err != nil {
		problem("%v", err)
	}
	if goals, ok, err := study.LoadGoals(course); err != nil {
		problem("%v", err)
	} else if !ok {
		problem("goals.json manque : les objectifs de la matière, au moins %d", study.MinGoals)
	} else {
		r.Problems = append(r.Problems, study.GoalProblems(goals)...)
	}
	r.Title = info.Title
	if _, err := os.Stat(filepath.Join(course, "course.json")); err != nil {
		problem("course.json manque")
	}
	if _, err := os.Stat(filepath.Join(course, "typ", "template.typ")); err != nil {
		problem("typ/template.typ manque")
	}
	graph, err := study.LoadGraph(course)
	if err != nil {
		problem("%v", err)
		return r
	}
	if r.Nodes = len(graph.Nodes); r.Nodes == 0 {
		problem("graph.json n'a aucun nœud")
	}
	progress := &study.Progress{Graph: graph, Course: course, Typst: typst}
	results := make([]nodeResult, len(graph.Nodes))
	var wg sync.WaitGroup
	slots := make(chan struct{}, parallel)
	for i, n := range graph.Nodes {
		slots <- struct{}{}
		wg.Go(func() {
			defer func() { <-slots }()
			results[i] = checkNode(ctx, progress, course, n)
		})
	}
	wg.Wait()
	if err := ctx.Err(); err != nil {
		problem("la vérification a été interrompue : %v", err)
		return r
	}
	for i, n := range graph.Nodes {
		res := results[i]
		r.Problems = append(r.Problems, res.problems...)
		if res.noDeck {
			r.NoDeck = append(r.NoDeck, n.ID)
		}
		if res.noSheet {
			r.NoSheet = append(r.NoSheet, n.ID)
		}
		if res.sheet {
			r.Sheets++
		}
	}
	bankErrs, templates := bankProblems(course, graph)
	r.Problems = append(r.Problems, bankErrs...)
	r.Exercises = templates
	if templates > 0 {
		if v.Python == "" {
			r.Unverified = true
		} else {
			problems := verifyBanks(ctx, course, graph, v)
			slices.Sort(problems)
			r.Problems = append(r.Problems, problems...)
		}
	}
	files, err := filepath.Glob(filepath.Join(course, "decks", "*.md"))
	if err != nil {
		problem("%v", err)
	}
	for _, file := range files {
		r.Decks++
		name := strings.TrimSuffix(filepath.Base(file), ".md")
		if _, node := graph.Node(name); !node {
			if cards, err := flash.ParseDeck(file); err != nil || len(cards) == 0 {
				problem("paquet %s : illisible ou vide", name)
			}
			continue
		}
		text, err := os.ReadFile(file)
		if err != nil {
			problem("paquet %s : %v", name, err)
			continue
		}
		_, problems := study.CheckDeck(string(text))
		for _, p := range problems {
			problem("paquet %s : %s", name, p)
		}
	}
	return r
}

// checkNode checks the source, the sheet (or the passage shown instead) and the deck of one lesson.
func checkNode(ctx context.Context, progress *study.Progress, course string, n study.Node) (res nodeResult) {
	problem := func(format string, args ...any) { res.problems = append(res.problems, fmt.Sprintf(format, args...)) }
	if _, err := study.Source(course, n.Source); err != nil {
		problem("nœud %s : source %q : %v", n.ID, n.Source, err)
		return res
	}
	written, err := progress.HasSheet(n.ID)
	if err != nil {
		problem("nœud %s : %v", n.ID, err)
	}
	if _, err := os.Stat(filepath.Join(course, "decks", n.ID+".md")); err != nil {
		res.noDeck = true
	}
	if !written {
		res.noSheet = true
		// The passage is shown instead: it has to compile.
		if _, err := progress.Sheet(ctx, n.ID); err != nil {
			problem("nœud %s : passage : %v", n.ID, err)
		}
		return res
	}
	res.sheet = true
	source, err := os.ReadFile(filepath.Join(course, "cours", n.ID+".typ"))
	if err != nil {
		problem("nœud %s : %v", n.ID, err)
	} else if _, err := progress.Sheet(ctx, n.ID); err != nil {
		problem("fiche %s : %v", n.ID, err)
	} else if len(source) == 0 {
		problem("fiche %s : vide", n.ID)
	}
	return res
}

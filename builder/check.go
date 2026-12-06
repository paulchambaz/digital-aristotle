package builder

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/paulchambaz/flash"

	"digital-aristotle/study"
)

// Report is what a course holds and what keeps it from being studied.
type Report struct {
	Title                string
	Nodes, Sheets, Decks int
	Problems             []string
	NoSheet, NoDeck      []string // leçons sans fiche, sans paquet : pas des erreurs
}

func (r Report) String() string {
	s := fmt.Sprintf("%s : %d nœuds, %d fiches, %d paquets\n", r.Title, r.Nodes, r.Sheets, r.Decks)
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
// every node, and the decks.
func Check(course, typst string) (r Report) {
	problem := func(format string, args ...any) { r.Problems = append(r.Problems, fmt.Sprintf(format, args...)) }
	info, err := study.LoadInfo(course)
	if err != nil {
		problem("%v", err)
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
	ctx := context.Background()
	for _, n := range graph.Nodes {
		if _, err := study.Source(course, n.Source); err != nil {
			problem("nœud %s : source %q : %v", n.ID, n.Source, err)
			continue
		}
		written, err := progress.HasSheet(n.ID)
		if err != nil {
			problem("nœud %s : %v", n.ID, err)
		}
		if _, err := os.Stat(filepath.Join(course, "decks", n.ID+".md")); err != nil {
			r.NoDeck = append(r.NoDeck, n.ID)
		}
		if !written {
			r.NoSheet = append(r.NoSheet, n.ID)
			// The passage is shown instead: it has to compile.
			if _, err := progress.Sheet(ctx, n.ID); err != nil {
				problem("nœud %s : passage : %v", n.ID, err)
			}
			continue
		}
		r.Sheets++
		source, err := os.ReadFile(filepath.Join(course, "cours", n.ID+".typ"))
		if err != nil {
			problem("nœud %s : %v", n.ID, err)
		} else if _, err := progress.Sheet(ctx, n.ID); err != nil {
			problem("fiche %s : %v", n.ID, err)
		} else if len(source) == 0 {
			problem("fiche %s : vide", n.ID)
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

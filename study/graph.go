// Package study holds the method: the graph of skills, what is known of each,
// and the rules that decide what can be saved and mastered.
package study

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
)

// Node is one testable skill of the book.
type Node struct {
	ID       string   `json:"id"`
	Title    string   `json:"title"`
	Source   string   `json:"source"` // passage of the book, see Source
	Requires []string `json:"requires"`
}

// Graph is the skills of a course, in the order of the book.
type Graph struct {
	Nodes []Node `json:"nodes"`
	// ExamThreshold is the percentage a final exam has to reach, 70 if unset.
	ExamThreshold int `json:"exam_threshold"`
	byID          map[string]int
}

var validID = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// LoadGraph reads <course>/graph.json.
func LoadGraph(course string) (Graph, error) {
	var g Graph
	data, err := os.ReadFile(filepath.Join(course, "graph.json"))
	if err != nil {
		return g, err
	}
	if err := json.Unmarshal(data, &g); err != nil {
		return g, fmt.Errorf("graph.json: %w", err)
	}
	return g, g.check()
}

// check refuses duplicates and prerequisites that do not come earlier: this also
// rules out unknown ids and cycles.
func (g *Graph) check() error {
	g.byID = map[string]int{}
	for i, n := range g.Nodes {
		if !validID.MatchString(n.ID) || n.Title == "" {
			return fmt.Errorf("graph.json: bad node %q", n.ID)
		}
		if _, ok := g.byID[n.ID]; ok {
			return fmt.Errorf("graph.json: duplicate node %q", n.ID)
		}
		for _, r := range n.Requires {
			if _, ok := g.byID[r]; !ok {
				return fmt.Errorf("graph.json: %q requires %q, which does not come before it", n.ID, r)
			}
		}
		g.byID[n.ID] = i
	}
	return nil
}

// Node looks a node up by id.
func (g Graph) Node(id string) (Node, bool) {
	i, ok := g.byID[id]
	if !ok {
		return Node{}, false
	}
	return g.Nodes[i], true
}

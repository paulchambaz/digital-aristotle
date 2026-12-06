package exam

import (
	"cmp"
	"slices"

	"digital-aristotle/study"
)

// NodeRecord is all the written work on a node.
type NodeRecord struct {
	Node  study.Node
	Score Score
	Exams int
}

// Weak reports a node to work on again.
func (n NodeRecord) Weak() bool { return n.Score.Percent() < weakPercent }

// Profile is what the timed paper work says.
type Profile struct {
	Exams []Exam       // graded, newest first
	Nodes []NodeRecord // weakest first
	Late  int          // exams handed in over time
}

// Profile gathers the graded exams.
func (s *Service) Profile() (Profile, error) {
	var out Profile
	all, err := s.All()
	if err != nil {
		return out, err
	}
	records := map[string]NodeRecord{}
	for _, e := range all {
		if e.Status != Graded {
			continue
		}
		out.Exams = append(out.Exams, e)
		if e.Used().Minutes() > float64(e.Minutes) {
			out.Late++
		}
		for id, score := range e.ByNode {
			r := records[id]
			r.Score = Score{r.Score.Points + score.Points, r.Score.Max + score.Max}
			r.Exams++
			records[id] = r
		}
	}
	for _, n := range s.progress.Graph.Nodes {
		if r, ok := records[n.ID]; ok {
			r.Node = n
			out.Nodes = append(out.Nodes, r)
		}
	}
	slices.SortStableFunc(out.Nodes, func(a, b NodeRecord) int { return cmp.Compare(a.Score.Percent(), b.Score.Percent()) })
	return out, nil
}

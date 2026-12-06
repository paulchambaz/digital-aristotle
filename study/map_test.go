package study

import (
	"math"
	"testing"
)

func TestMap(t *testing.T) {
	g, err := LoadGraph(course)
	if err != nil {
		t.Fatal(err)
	}
	views := make([]View, len(g.Nodes))
	for i, n := range g.Nodes {
		views[i] = View{Node: n, Status: Locked}
	}
	views[0].Status = Mastered
	{
		m := NewMap(views)
		at := map[string]MapNode{}
		for i, n := range m.Nodes {
			at[n.View.Node.ID] = n
			if math.Abs(n.X) > -m.MinX+m.Width || n.Y < m.MinY || n.Y > m.MinY+m.Height {
				t.Errorf("%s outside the map", n.View.Node.ID)
			}
			for _, o := range m.Nodes[:i] {
				if math.Hypot(n.X-o.X, n.Y-o.Y) < 3*nodeRadius {
					t.Errorf("%s overlaps %s", n.View.Node.ID, o.View.Node.ID)
				}
			}
		}
		for _, n := range m.Nodes {
			for _, r := range n.View.Node.Requires {
				if at[r].ring > n.ring {
					t.Errorf("%s is not inside %s", r, n.View.Node.ID)
				}
			}
		}
		if len(m.Links) == 0 || m.Mastered != 1 || len(m.Rings) > 6 {
			t.Errorf("%d links, %d rings, %d mastered", len(m.Links), len(m.Rings), m.Mastered)
		}
	}
}

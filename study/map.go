package study

import (
	"cmp"
	"math"
	"math/rand/v2"
	"slices"
	"strings"
	"unicode/utf8"
)

// The map draws the graph as a sky: the first skills at the centre, each ring
// further out needing the ones inside. Lengths are SVG units.

const (
	nodeRadius = 22.0
	ringStep   = 160.0 // between two rings
	minArc     = 180.0 // between two nodes of a ring
	lineHeight = 20.0  // between two lines of a label
)

// MapNode is a node placed on the map.
type MapNode struct {
	View   View
	X, Y   float64
	Done   float64  // 0 to 1
	Label  []string // the title on a few lines
	Anchor string   // text-anchor of the label
	LX, LY float64  // first line of the label
	Here   bool     // the one to work on now
	ring   int
}

// Link goes from a prerequisite to the node needing it, along a curve.
type Link struct {
	From, To string
	Path     string
	Open     bool // the prerequisite is mastered
}

// Star is a speck of the background.
type Star struct{ X, Y, R float64 }

// Map is the graph ready to draw.
type Map struct {
	Nodes                     []MapNode
	Links                     []Link
	Stars                     []Star
	Rings                     []float64 // radii
	MinX, MinY, Width, Height float64
	Mastered, Learning        int
	Done                      float64 // 0 to 1, over the whole graph
}

func done(v View) float64 {
	switch v.Status {
	case Mastered:
		return 1
	case Learning:
		return min(0.99, float64(v.State.Percent())/100)
	}
	return 0
}

// depth is the longest chain of prerequisites under each node.
func depth(views []View) map[string]int {
	out := map[string]int{}
	for _, v := range views { // prerequisites come first
		for _, r := range v.Node.Requires {
			out[v.Node.ID] = max(out[v.Node.ID], out[r]+1)
		}
	}
	return out
}

// NewMap places the nodes, given in the order of the graph.
func NewMap(views []View) Map {
	m := Map{}
	deep := depth(views)
	at := map[string]int{} // index in m.Nodes
	for _, v := range views {
		at[v.Node.ID] = len(m.Nodes)
		m.Nodes = append(m.Nodes, MapNode{View: v, Done: done(v), Label: wrap(v.Node.Title, 16, 3)})
		m.Done += done(v) / float64(len(views))
		switch v.Status {
		case Mastered:
			m.Mastered++
		case Learning:
			m.Learning++
		}
	}
	order := make([]int, len(m.Nodes))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int {
		return cmp.Compare(deep[m.Nodes[a].View.Node.ID], deep[m.Nodes[b].View.Node.ID])
	})
	m.radial(order, at)
	m.here()
	m.stars()
	for _, n := range m.Nodes {
		for _, r := range n.View.Node.Requires {
			from := m.Nodes[at[r]]
			dx, dy := n.X-from.X, n.Y-from.Y
			d := math.Hypot(dx, dy)
			if d <= 2*nodeRadius {
				continue
			}
			ux, uy := dx/d*(nodeRadius+3), dy/d*(nodeRadius+3)
			x1, y1, x2, y2 := from.X+ux, from.Y+uy, n.X-ux, n.Y-uy
			// The curve bends towards the centre, so that lanes do not cross the discs.
			cx, cy := (x1+x2)/2*0.86, (y1+y2)/2*0.86
			path := "M" + f(x1) + " " + f(y1) + " Q" + f(cx) + " " + f(cy) + " " + f(x2) + " " + f(y2)
			m.Links = append(m.Links, Link{from.View.Node.ID, n.View.Node.ID, path, from.View.Status == Mastered})
		}
	}
	return m
}

// radial fills rings from the centre in order of depth, so that few are needed
// and a prerequisite is never outside what needs it. On a ring the nodes are
// evenly spaced, turned towards their prerequisites.
func (m *Map) radial(order []int, at map[string]int) {
	angle := map[int]float64{}
	for ring := 1; len(order) > 0; ring++ {
		radius := float64(ring) * ringStep
		size := min(len(order), max(3, int(2*math.Pi*radius/minArc)))
		ids := order[:size]
		order = order[size:]
		towards := map[int]float64{}
		var known, free []int
		for _, i := range ids {
			x, y, n := 0.0, 0.0, 0
			for _, r := range m.Nodes[i].View.Node.Requires {
				if a, ok := angle[at[r]]; ok {
					x, y, n = x+math.Cos(a), y+math.Sin(a), n+1
				}
			}
			if n == 0 {
				free = append(free, i)
				continue
			}
			towards[i] = math.Mod(math.Atan2(y, x)+2*math.Pi, 2*math.Pi)
			known = append(known, i)
		}
		slices.SortStableFunc(known, func(a, b int) int { return cmp.Compare(towards[a], towards[b]) })
		seq := append(known, free...)
		// The rotation of the ring closest to the directions wanted.
		best, cost := 0.0, math.Inf(1)
		for t := range 72 {
			offset, c := 2*math.Pi*float64(t)/72, 0.0
			for j, i := range seq {
				if want, ok := towards[i]; ok {
					d := math.Remainder(offset+2*math.Pi*float64(j)/float64(size)-want, 2*math.Pi)
					c += d * d
				}
			}
			if c < cost {
				best, cost = offset, c
			}
		}
		for j, i := range seq {
			a := best + 2*math.Pi*float64(j)/float64(size)
			angle[i] = a
			n := &m.Nodes[i]
			cos, sin := math.Cos(a), math.Sin(a)
			n.X, n.Y, n.ring = radius*cos, radius*sin, ring
			// The label goes outwards.
			reach := nodeRadius + 8
			n.LX, n.LY, n.Anchor = n.X+reach*cos, n.Y+reach*sin, "middle"
			lines := float64(len(n.Label))
			switch {
			case cos > 0.35:
				n.Anchor = "start"
				n.LY += 6 - (lines-1)*lineHeight/2
			case cos < -0.35:
				n.Anchor = "end"
				n.LY += 6 - (lines-1)*lineHeight/2
			case sin > 0:
				n.LY += 16
			default:
				n.LY -= (lines - 1) * lineHeight
			}
		}
		m.Rings = append(m.Rings, radius)
	}
	reach := float64(len(m.Rings))*ringStep + 190
	m.MinX, m.MinY, m.Width, m.Height = -reach, -reach, 2*reach, 2*reach
}

// wrap cuts a title into at most n lines of width characters.
func wrap(title string, width, n int) []string {
	var lines []string
	for _, word := range strings.Fields(title) {
		last := len(lines) - 1
		if last >= 0 && utf8.RuneCountInString(lines[last]+" "+word) <= width {
			lines[last] += " " + word
		} else {
			lines = append(lines, word)
		}
	}
	if len(lines) > n {
		lines = lines[:n]
		lines[n-1] = strings.TrimRight(lines[n-1], " ,(:") + "…"
	}
	return lines
}

// here marks the node to work on: a review due, else one in progress, else a new one.
func (m *Map) here() {
	for _, fits := range []func(View) bool{
		func(v View) bool { return v.Due },
		func(v View) bool { return v.Status == Learning },
		func(v View) bool { return v.Status == Available },
	} {
		for i := range m.Nodes {
			if fits(m.Nodes[i].View) {
				m.Nodes[i].Here = true
				return
			}
		}
	}
}

// stars scatters the background over the map, always the same way.
func (m *Map) stars() {
	reach := float64(len(m.Rings))*ringStep + 190
	rng := rand.New(rand.NewPCG(7, 11))
	for range 260 {
		m.Stars = append(m.Stars, Star{(rng.Float64()*2 - 1) * reach * 1.4, (rng.Float64()*2 - 1) * reach * 1.4, 0.6 + rng.Float64()*1.4})
	}
}

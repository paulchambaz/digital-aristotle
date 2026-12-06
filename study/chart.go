package study

import (
	"fmt"
	"slices"
	"strings"
)

// The curve of a node is drawn in a box of chartWidth by chartHeight.
const (
	chartWidth, chartHeight = 460, 180
	plotLeft, plotRight     = 40, 440
	plotTop, plotBottom     = 12, 160
)

type chartPoint struct {
	X, Y  float64
	Title string
}

// curve places the percentage of each checkpoint, evenly spaced.
func curve(history []Point) (points []chartPoint, line string) {
	var coords []string
	for i, h := range history {
		x := float64(plotRight)
		if len(history) > 1 {
			x = plotLeft + float64(i)*(plotRight-plotLeft)/float64(len(history)-1)
		}
		y := level(h.Percent)
		points = append(points, chartPoint{x, y, fmt.Sprintf("%s : %d %%", h.At.Local().Format("02/01 15:04"), h.Percent)})
		coords = append(coords, fmt.Sprintf("%.1f,%.1f", x, y))
	}
	return points, strings.Join(coords, " ")
}

func level(percent int) float64 {
	return plotBottom - float64(percent)*(plotBottom-plotTop)/100
}

// trace is the course of one subskill.
type trace struct {
	Name   string
	Line   string // points in a box of 100 by 24
	Level  int
	Change int // since the checkpoint before
}

// traces follows each subskill over the history, in the order they appeared.
func traces(history []Point) []trace {
	var names []string
	levels := map[string][]int{}
	for _, h := range history {
		for _, k := range h.Skills {
			if !slices.Contains(names, k.Name) {
				names = append(names, k.Name)
			}
			levels[k.Name] = append(levels[k.Name], k.Level)
		}
	}
	var out []trace
	for _, name := range names {
		values := levels[name]
		values = values[max(0, len(values)-30):]
		t := trace{Name: name, Level: values[len(values)-1]}
		if len(values) > 1 {
			t.Change = t.Level - values[len(values)-2]
		} else {
			values = []int{t.Level, t.Level}
		}
		var coords []string
		for i, v := range values {
			coords = append(coords, fmt.Sprintf("%.1f,%.1f", float64(i)*100/float64(len(values)-1), 22-float64(v)*4))
		}
		t.Line = strings.Join(coords, " ")
		out = append(out, t)
	}
	return out
}

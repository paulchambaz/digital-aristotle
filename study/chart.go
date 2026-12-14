package study

import (
	"fmt"
	"strings"
)

// The curve of a node is drawn in a box of chartWidth by chartHeight.
const (
	chartWidth, chartHeight = 464, 120
	plotLeft, plotRight     = 56, 452
	plotTop, plotBottom     = 10, 100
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

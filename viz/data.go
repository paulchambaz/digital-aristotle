// Package viz draws the small charts of the site: rings, heat map, forecast,
// retention curve and radar. It only knows numbers; the pages give them meaning.
package viz

import (
	"fmt"
	"math"
	"strconv"
	"time"
)

// Ring is one arc of the rings, Value from 0 to 1.
type Ring struct {
	Label, Text string
	Value       float64
	Color       string // a css colour
}

// Cell is a day of the heat map.
type Cell struct {
	Date   time.Time
	N      int
	Level  int // 0 to 4
	Today  bool
	Future bool
}

// Title is what the tooltip of the day says.
func (c Cell) Title() string {
	day := c.Date.Format("02/01/2006")
	switch c.N {
	case 0:
		return day + " : rien"
	case 1:
		return day + " : 1 action"
	}
	return day + " : " + strconv.Itoa(c.N) + " actions"
}

func level(n int) int {
	switch {
	case n <= 0:
		return 0
	case n < 5:
		return 1
	case n < 15:
		return 2
	case n < 30:
		return 3
	}
	return 4
}

// Weeks lays the days out in columns of seven, Monday first, ending with the
// week of now. counts is keyed by day, as 2006-01-02.
func Weeks(counts map[string]int, now time.Time, weeks int) [][]Cell {
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	monday := today.AddDate(0, 0, -((int(today.Weekday()) + 6) % 7))
	start := monday.AddDate(0, 0, -7*(weeks-1))
	out := make([][]Cell, weeks)
	for w := range out {
		for d := range 7 {
			day := start.AddDate(0, 0, 7*w+d)
			c := Cell{Date: day, N: counts[day.Format("2006-01-02")], Today: day.Equal(today), Future: day.After(today)}
			if c.Future {
				c.N = 0
			}
			c.Level = level(c.N)
			out[w] = append(out[w], c)
		}
	}
	return out
}

// Streak counts the days in a row with some work, up to today. Today does not
// break it while it is still to be done.
func Streak(counts map[string]int, now time.Time) int {
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	if counts[day.Format("2006-01-02")] == 0 {
		day = day.AddDate(0, 0, -1)
	}
	n := 0
	for counts[day.Format("2006-01-02")] > 0 {
		n++
		day = day.AddDate(0, 0, -1)
	}
	return n
}

// Bar is a column of the forecast.
type Bar struct {
	Label string
	N     int
	Today bool
}

// Retention is how much of the cards would be remembered, day after day, if
// nothing were reviewed.
type Retention struct {
	Cards  int
	Points []float64 // from now, one per day, 0 to 1
}

// At is the retention after a number of days.
func (r Retention) At(day int) float64 {
	if len(r.Points) == 0 {
		return 0
	}
	return r.Points[min(day, len(r.Points)-1)]
}

// Recall is the chance to remember a card of the given stability after elapsed
// days, from the forgetting curve of the cards (FSRS-6, 90 % at one stability).
func Recall(elapsed, stability float64) float64 {
	const decay = 0.1542
	if stability <= 0 {
		return 0
	}
	factor := math.Pow(0.9, -1/decay) - 1
	return math.Pow(1+factor*max(elapsed, 0)/stability, -decay)
}

// Level is the level, from 0 to 5, of one skill.
type Level struct {
	Label string
	Value int
}

// Axis is a part of the radar: how much is mastered and how much is begun.
type Axis struct {
	Label      string
	Done, Seen float64 // 0 to 1
}

func f(v float64) string { return strconv.FormatFloat(v, 'f', 1, 64) }

func pct(v float64) string { return fmt.Sprintf("%d %%", int(math.Round(v*100))) }

func circle(r float64) float64 { return 2 * math.Pi * r }

func dash(r, v float64) string {
	return f(min(max(v, 0), 1)*circle(r)) + " " + f(circle(r)+10)
}

// Activity is what the cards say of the work done and the work to come.
type Activity struct {
	Days      map[string]int // reviews of each day, as 2006-01-02
	Forecast  []Bar          // the cards due, today (with the overdue ones) first
	Retention Retention
	Due       int // cards to review now
	Today     int // reviews done today
	Words     int // words of the validated vocabulary packs
}

// Active tells whether any day of the weeks has work in it.
func Active(weeks [][]Cell) bool {
	for _, w := range weeks {
		for _, c := range w {
			if c.N > 0 {
				return true
			}
		}
	}
	return false
}

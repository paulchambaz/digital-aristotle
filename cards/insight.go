package cards

import (
	"time"

	"digital-aristotle/viz"
)

var weekdays = [...]string{"dim.", "lun.", "mar.", "mer.", "jeu.", "ven.", "sam."}

// Activity gathers the reviews of every deck begun: the days worked, the cards
// due in the days to come and what would be remembered without review.
func (s *Service) Activity(now time.Time) (viz.Activity, error) {
	a := viz.Activity{Days: map[string]int{}}
	items, err := s.decks.List()
	if err != nil {
		return a, err
	}
	const horizon = 14
	forecast := make([]int, horizon)
	var stabilities, elapsed []float64
	today := now.Format("2006-01-02")
	for _, item := range items {
		a.Due += item.Due
		db, err := s.decks.DB(item.Name)
		if err != nil {
			continue
		}
		reviews, err := db.Reviews() // ordered by card, then time
		if err != nil {
			continue
		}
		var last *time.Time
		var interval float64
		card := int64(-1)
		flush := func() {
			if last == nil {
				return
			}
			// The interval is the time to fall to 90 %: the stability of the card.
			due := last.Add(time.Duration(interval * float64(24*time.Hour)))
			day := int(due.Local().Sub(time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())).Hours() / 24)
			if due.Local().Before(time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())) {
				day = 0
			}
			if day >= 0 && day < horizon {
				forecast[day]++
			}
			stabilities = append(stabilities, max(interval, 0.04))
			elapsed = append(elapsed, now.Sub(*last).Hours()/24)
		}
		for _, r := range reviews {
			day := r.ReviewedAt.Local().Format("2006-01-02")
			a.Days[day]++
			if day == today {
				a.Today++
			}
			if r.CardID != card {
				flush()
				card = r.CardID
			}
			t := r.ReviewedAt
			last, interval = &t, r.IntervalDays
		}
		flush()
	}
	for i, n := range forecast {
		label := weekdays[now.AddDate(0, 0, i).Weekday()]
		if i == 0 {
			label = "auj."
		}
		a.Forecast = append(a.Forecast, viz.Bar{Label: label, N: n, Today: i == 0})
	}
	a.Retention = viz.Retention{Cards: len(stabilities)}
	if len(stabilities) > 0 {
		for d := 0; d <= 30; d++ {
			sum := 0.0
			for i, st := range stabilities {
				sum += viz.Recall(elapsed[i]+float64(d), st)
			}
			a.Retention.Points = append(a.Retention.Points, sum/float64(len(stabilities)))
		}
	}
	words, err := s.Known()
	if err != nil {
		return a, err
	}
	a.Words = len(words)
	return a, nil
}

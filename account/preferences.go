package account

import (
	"net/http"
	"slices"
	"strconv"

	"digital-aristotle/web"
)

// Preferences are the settings of one student. Every value is one of a short list, so that
// nothing typed ever reaches a path or a command.
type Preferences struct {
	Theme       string // auto, light or dark
	ExamMinutes int    // minutes a lesson adds to an exam of the usual length
	ExamAlert   bool   // be told five minutes before the end of an exam
}

// Choices of each setting.
var (
	Themes      = []string{"auto", "light", "dark"}
	ExamMinutes = []int{6, 8, 10, 12, 15}
)

// Default is what a student who changed nothing gets.
func Default() Preferences { return Preferences{Theme: "auto", ExamMinutes: 10, ExamAlert: true} }

// Preferences returns the settings of a user; what was never set has its default.
func (s *Store) Preferences(name string) (Preferences, error) {
	p := Default()
	rows, err := s.db.Query(`SELECT key, value FROM preference WHERE user = ?`, name)
	if err != nil {
		return p, err
	}
	defer rows.Close()
	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			return p, err
		}
		switch key {
		case "theme":
			if slices.Contains(Themes, value) {
				p.Theme = value
			}
		case "exam_minutes":
			if n, err := strconv.Atoi(value); err == nil && slices.Contains(ExamMinutes, n) {
				p.ExamMinutes = n
			}
		case "exam_alert":
			p.ExamAlert = value != "no"
		}
	}
	return p, rows.Err()
}

// SetPreferences saves the settings of a user, refusing a value that is not one of the choices.
func (s *Store) SetPreferences(name string, p Preferences) error {
	if !slices.Contains(Themes, p.Theme) {
		return refuse("apparence inconnue")
	}
	if !slices.Contains(ExamMinutes, p.ExamMinutes) {
		return refuse("durée inconnue")
	}
	alert := "yes"
	if !p.ExamAlert {
		alert = "no"
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for key, value := range map[string]string{"theme": p.Theme, "exam_minutes": strconv.Itoa(p.ExamMinutes), "exam_alert": alert} {
		if _, err := tx.Exec(`INSERT INTO preference VALUES (?, ?, ?) ON CONFLICT(user, key) DO UPDATE SET value = excluded.value`, name, key, value); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// EndOthers ends every session of the user but the one of token.
func (s *Store) EndOthers(name, token string) (int, error) {
	res, err := s.db.Exec(`DELETE FROM session WHERE user = ? AND token <> ?`, name, digest(token))
	if err != nil {
		return 0, err
	}
	n, err := res.RowsAffected()
	return int(n), err
}

// themeCookie keeps the look chosen, so that every page is drawn with it from the first byte.
const themeCookie = "theme"

// Themed gives the pages the look found in the cookie of the request.
func Themed(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if c, err := r.Cookie(themeCookie); err == nil && slices.Contains(Themes, c.Value) {
			r = r.WithContext(web.WithTheme(r.Context(), c.Value))
		}
		next.ServeHTTP(w, r)
	})
}

func setTheme(w http.ResponseWriter, theme string) {
	http.SetCookie(w, &http.Cookie{Name: themeCookie, Value: theme, Path: "/", MaxAge: 365 * 24 * 3600, SameSite: http.SameSiteLaxMode})
}

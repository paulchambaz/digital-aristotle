package study

import (
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

// Skill is one subskill of a node and the level it has earned.
type Skill struct {
	Name     string    `json:"name"`
	Level    int       `json:"level"` // 0 to 5
	Evidence string    `json:"evidence"`
	Checked  time.Time `json:"checked"`
}

// State is what is saved about a node. The zero value is a node never studied.
type State struct {
	Skills   []Skill   `json:"subskills"`
	Mastered bool      `json:"mastered"`
	Sessions int       `json:"sessions"`
	Notes    string    `json:"notes"` // markdown: misconceptions, parking lot, next step
	Updated  time.Time `json:"updated"`
}

// Studied reports whether anything was ever saved.
func (s State) Studied() bool { return !s.Updated.IsZero() }

// Percent is the mean level over 5.
func (s State) Percent() int {
	if len(s.Skills) == 0 {
		return 0
	}
	total := 0
	for _, k := range s.Skills {
		total += k.Level
	}
	return (100*total + 5*len(s.Skills)/2) / (5 * len(s.Skills))
}

// Point is a moment where a level or the mastery changed.
type Point struct {
	At       time.Time
	Percent  int
	Mastered bool
	Skills   []Skill
}

type store struct{ db *sql.DB }

const schema = `
CREATE TABLE IF NOT EXISTS node (id TEXT PRIMARY KEY, state TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS history (id INTEGER PRIMARY KEY, node TEXT NOT NULL, at TEXT NOT NULL, state TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS summary (id INTEGER PRIMARY KEY CHECK (id = 1), text TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS reading (node TEXT NOT NULL, part INTEGER NOT NULL, total INTEGER NOT NULL, at TEXT NOT NULL, told INTEGER NOT NULL DEFAULT 0, PRIMARY KEY (node, part));`

// The tutor writes from another process: wait for its transactions, and take the
// write lock at once so that two saves cannot both pass the checks.
func openStore(file string) (store, error) {
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		return store{}, err
	}
	db, err := sql.Open("sqlite", "file:"+file+"?_txlock=immediate&_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)")
	if err != nil {
		return store{}, err
	}
	if _, err := db.Exec(schema + exerciseSchema); err != nil {
		return store{}, errors.Join(err, db.Close())
	}
	// A table made before the tutor was told of the reading has no such column.
	if _, err := db.Exec(`ALTER TABLE reading ADD COLUMN told INTEGER NOT NULL DEFAULT 0`); err != nil && !strings.Contains(err.Error(), "duplicate column") {
		return store{}, errors.Join(err, db.Close())
	}
	return store{db}, nil
}

type queryer interface {
	Query(string, ...any) (*sql.Rows, error)
}

func states(q queryer) (map[string]State, error) {
	rows, err := q.Query(`SELECT id, state FROM node`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]State{}
	for rows.Next() {
		var id, data string
		if err := rows.Scan(&id, &data); err != nil {
			return nil, err
		}
		var s State
		if err := json.Unmarshal([]byte(data), &s); err != nil {
			return nil, err
		}
		out[id] = s
	}
	return out, rows.Err()
}

func write(tx *sql.Tx, id string, s State, point bool) error {
	data, err := json.Marshal(s)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(`INSERT INTO node VALUES (?, ?) ON CONFLICT(id) DO UPDATE SET state = excluded.state`, id, string(data)); err != nil {
		return err
	}
	if point {
		_, err = tx.Exec(`INSERT INTO history (node, at, state) VALUES (?, ?, ?)`, id, s.Updated.Format(time.RFC3339), string(data))
	}
	return err
}

func (s store) history(id string) ([]Point, error) {
	rows, err := s.db.Query(`SELECT state FROM history WHERE node = ? ORDER BY id`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Point
	for rows.Next() {
		var data string
		var st State
		if err := rows.Scan(&data); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(data), &st); err != nil {
			return nil, err
		}
		out = append(out, Point{At: st.Updated, Percent: st.Percent(), Mastered: st.Mastered, Skills: st.Skills})
	}
	return out, rows.Err()
}

// saves returns the day of every save of a node.
func (s store) saves() ([]time.Time, error) {
	rows, err := s.db.Query(`SELECT at FROM history`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []time.Time
	for rows.Next() {
		var at string
		if err := rows.Scan(&at); err != nil {
			return nil, err
		}
		if t, err := time.Parse(time.RFC3339, at); err == nil {
			out = append(out, t)
		}
	}
	return out, rows.Err()
}

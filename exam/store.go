package exam

import (
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

type store struct{ db *sql.DB }

func openStore(file string) (store, error) {
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		return store{}, err
	}
	// The database of the progress, which other processes write.
	db, err := sql.Open("sqlite", "file:"+file+"?_txlock=immediate&_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)")
	if err != nil {
		return store{}, err
	}
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS exam (id TEXT PRIMARY KEY, data TEXT NOT NULL)`); err != nil {
		return store{}, errors.Join(err, db.Close())
	}
	return store{db}, nil
}

// all returns the exams, oldest first.
func (s store) all() ([]Exam, error) {
	rows, err := s.db.Query(`SELECT data FROM exam ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Exam
	for rows.Next() {
		var data string
		var e Exam
		if err := rows.Scan(&data); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(data), &e); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s store) put(e Exam) error {
	data, err := json.Marshal(e)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`INSERT INTO exam VALUES (?, ?) ON CONFLICT(id) DO UPDATE SET data = excluded.data`, e.ID, string(data))
	return err
}

func (s store) delete(id string) error {
	_, err := s.db.Exec(`DELETE FROM exam WHERE id = ?`, id)
	return err
}

// newID names an exam by its creation, so that ids sort in time.
func newID(now time.Time) string { return now.UTC().Format("20060102-150405") }

package study

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Exercise is an exercise the tutor asked, kept once the verifier found its solution again.
type Exercise struct {
	ID        int64
	Node      string
	Data      json.RawMessage // what the verifier checks: kind, variables, formulas, answer
	Statement string          // rendered from Data, what the student reads
	Source    string          // "tuteur" or "banque"
	Created   time.Time
}

// Attempt is one answer of the student to an exercise, as the verifier judged it.
type Attempt struct {
	Exercise int64
	Node     string
	At       time.Time
	Answer   string
	Verdict  string // juste, faux, indetermine
	Counts   bool   // right, and in the form asked
	Reason   string
}

const exerciseSchema = `
CREATE TABLE IF NOT EXISTS exercise (id INTEGER PRIMARY KEY, node TEXT NOT NULL, data TEXT NOT NULL, statement TEXT NOT NULL, source TEXT NOT NULL, created TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS attempt (id INTEGER PRIMARY KEY, exercise INTEGER NOT NULL, at TEXT NOT NULL, answer TEXT NOT NULL, verdict TEXT NOT NULL, counts INTEGER NOT NULL, reason TEXT NOT NULL);`

// AddExercise keeps an exercise already verified.
func (p *Progress) AddExercise(node string, data json.RawMessage, statement, source string) (Exercise, error) {
	if _, ok := p.Graph.Node(node); !ok {
		return Exercise{}, refuse("%q is not a node of the graph", node)
	}
	v, err := p.Show(node)
	if err != nil {
		return Exercise{}, err
	}
	if v.Status == Locked {
		return Exercise{}, refuse("node %q is locked", node)
	}
	e := Exercise{Node: node, Data: data, Statement: statement, Source: source, Created: p.now().UTC().Truncate(time.Second)}
	res, err := p.store.db.Exec(`INSERT INTO exercise (node, data, statement, source, created) VALUES (?, ?, ?, ?, ?)`,
		node, string(data), statement, source, e.Created.Format(time.RFC3339))
	if err != nil {
		return Exercise{}, err
	}
	e.ID, err = res.LastInsertId()
	return e, err
}

// Exercise is one kept exercise.
func (p *Progress) Exercise(id int64) (Exercise, error) {
	rows, err := p.store.db.Query(`SELECT id, node, data, statement, source, created FROM exercise WHERE id = ?`, id)
	if err != nil {
		return Exercise{}, err
	}
	list, err := scanExercises(rows)
	if err != nil {
		return Exercise{}, err
	}
	if len(list) == 0 {
		return Exercise{}, refuse("no exercise %d", id)
	}
	return list[0], nil
}

// Exercises are those of a node, oldest first.
func (p *Progress) Exercises(node string) ([]Exercise, error) {
	rows, err := p.store.db.Query(`SELECT id, node, data, statement, source, created FROM exercise WHERE node = ? ORDER BY id`, node)
	if err != nil {
		return nil, err
	}
	return scanExercises(rows)
}

func scanExercises(rows *sql.Rows) ([]Exercise, error) {
	defer rows.Close()
	var out []Exercise
	for rows.Next() {
		var e Exercise
		var data, created string
		if err := rows.Scan(&e.ID, &e.Node, &data, &e.Statement, &e.Source, &created); err != nil {
			return nil, err
		}
		e.Data = json.RawMessage(data)
		e.Created, _ = time.Parse(time.RFC3339, created)
		out = append(out, e)
	}
	return out, rows.Err()
}

// Record keeps the verdict on an answer.
func (p *Progress) Record(a Attempt) error {
	_, err := p.store.db.Exec(`INSERT INTO attempt (exercise, at, answer, verdict, counts, reason) VALUES (?, ?, ?, ?, ?, ?)`,
		a.Exercise, p.now().UTC().Truncate(time.Second).Format(time.RFC3339), a.Answer, a.Verdict, a.Counts, a.Reason)
	return err
}

// Attempts are the answers on the exercises of a node, oldest first.
func (p *Progress) Attempts(node string) ([]Attempt, error) {
	rows, err := p.store.db.Query(`SELECT a.exercise, e.node, a.at, a.answer, a.verdict, a.counts, a.reason
		FROM attempt a JOIN exercise e ON e.id = a.exercise WHERE e.node = ? ORDER BY a.id`, node)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Attempt
	for rows.Next() {
		var a Attempt
		var at string
		if err := rows.Scan(&a.Exercise, &a.Node, &at, &a.Answer, &a.Verdict, &a.Counts, &a.Reason); err != nil {
			return nil, err
		}
		a.At, _ = time.Parse(time.RFC3339, at)
		out = append(out, a)
	}
	return out, rows.Err()
}

// verified says whether the student answered right one verified exercise of the node.
func (p *Progress) verified(tx queryer, node string) (bool, error) {
	rows, err := tx.Query(`SELECT 1 FROM attempt a JOIN exercise e ON e.id = a.exercise WHERE e.node = ? AND a.counts = 1 LIMIT 1`, node)
	if err != nil {
		return false, err
	}
	defer rows.Close()
	return rows.Next(), rows.Err()
}

// Bank is the exercises written with the course for a node, in exercices/<node>.json:
// {"exercices": [template, …]}, each template an exercise whose texts may hold parameters {a}
// drawn from "params". Nil when the node has none.
func Bank(course, node string) ([]json.RawMessage, error) {
	data, err := os.ReadFile(filepath.Join(course, "exercices", node+".json"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var bank struct {
		Exercises []json.RawMessage `json:"exercices"`
	}
	if err := json.Unmarshal(data, &bank); err != nil {
		return nil, fmt.Errorf("exercices/%s.json: %w", node, err)
	}
	return bank.Exercises, nil
}

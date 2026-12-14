package study

import (
	"time"
)

// Reading is how far a sheet has been read: the parts that were shown, among the parts it has.
type Reading struct {
	Read  map[int]bool // parts shown, counted from 1
	Total int          // parts the sheet has, as last seen
}

// Count is the parts read, among those the sheet has now.
func (r Reading) Count() (n int) {
	for part := range r.Read {
		if part >= 1 && part <= r.Total {
			n++
		}
	}
	return n
}

// Percent is the share of the sheet that was read, from 0 to 100, to the nearest: 100 only when every
// part was read.
func (r Reading) Percent() int {
	if r.Total <= 0 {
		return 0
	}
	n := (r.Count()*100 + r.Total/2) / r.Total
	if n == 100 && !r.Done() {
		return 99 // not all read: never 100
	}
	return n
}

// NextPart is the first part not read yet, counted from 1; the last one when all were read, and 1 when
// nothing is known of the sheet.
func (r Reading) NextPart() int {
	for part := 1; part <= r.Total; part++ {
		if !r.Read[part] {
			return part
		}
	}
	return max(r.Total, 1)
}

// Done tells that every part was read.
func (r Reading) Done() bool { return r.Total > 0 && r.Count() == r.Total }

// MarkRead records that a part of the sheet of a node was shown, among total parts. The total is that of
// the sheet now: if the sheet changes, the percentage follows it.
func (p *Progress) MarkRead(node string, part, total int) error {
	tx, err := p.store.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck // nothing to undo once committed
	if _, err := tx.Exec(`INSERT INTO reading (node, part, total, at) VALUES (?, ?, ?, ?)
		ON CONFLICT(node, part) DO UPDATE SET total = excluded.total, at = excluded.at`, node, part, total, p.now().Format(time.RFC3339)); err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE reading SET total = ? WHERE node = ?`, total, node); err != nil {
		return err
	}
	return tx.Commit()
}

// Reading is how far the sheet of a node was read.
func (p *Progress) Reading(node string) (Reading, error) {
	all, err := p.Readings()
	return all[node], err
}

// Readings is how far each sheet was read, by node; a sheet never opened is not in it.
func (p *Progress) Readings() (map[string]Reading, error) {
	rows, err := p.store.db.Query(`SELECT node, part, total FROM reading`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]Reading{}
	for rows.Next() {
		var node string
		var part, total int
		if err := rows.Scan(&node, &part, &total); err != nil {
			return nil, err
		}
		r := out[node]
		if r.Read == nil {
			r.Read = map[int]bool{}
		}
		r.Read[part], r.Total = true, total
		out[node] = r
	}
	return out, rows.Err()
}

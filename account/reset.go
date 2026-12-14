package account

import (
	"database/sql"
	"errors"
	"strings"
	"time"
)

// resetLife is how long a reset link works. The link is made by an administrator for one person.
const resetLife = 24 * time.Hour

// ResetCode makes a code that lets one person choose a new password, ending the one before. There
// is no mail: an administrator gives the code (or the link) to the person.
func (s *Store) ResetCode(name string) (string, error) {
	var exists bool
	if err := s.db.QueryRow(`SELECT EXISTS (SELECT 1 FROM user WHERE name = ?)`, name).Scan(&exists); err != nil {
		return "", err
	}
	if !exists {
		return "", refuse("compte inconnu")
	}
	tx, err := s.db.Begin()
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM reset WHERE user = ? OR expires <= ?`, name, s.now().Unix()); err != nil {
		return "", err
	}
	code := random()
	if _, err := tx.Exec(`INSERT INTO reset VALUES (?, ?, ?)`, digest(code), name, s.now().Add(resetLife).Unix()); err != nil {
		return "", err
	}
	return code, tx.Commit()
}

// ResetName is the account a code is good for, so that the page can say it.
func (s *Store) ResetName(code string) (string, error) {
	var name string
	err := s.db.QueryRow(`SELECT user FROM reset WHERE code = ? AND expires > ?`, digest(strings.TrimSpace(code)), s.now().Unix()).Scan(&name)
	if errors.Is(err, sql.ErrNoRows) {
		return "", refuse("ce lien ne marche plus, demande-en un nouveau")
	}
	return name, err
}

// Reset sets a new password with a code, which then stops working, and ends every session.
func (s *Store) Reset(code, password string) (string, error) {
	if err := checkPassword(password); err != nil {
		return "", err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	var name string
	err = tx.QueryRow(`DELETE FROM reset WHERE code = ? AND expires > ? RETURNING user`, digest(strings.TrimSpace(code)), s.now().Unix()).Scan(&name)
	if errors.Is(err, sql.ErrNoRows) {
		return "", refuse("ce lien ne marche plus, demande-en un nouveau")
	}
	if err != nil {
		return "", err
	}
	salt := []byte(random())
	key, err := hash(password, salt)
	if err != nil {
		return "", err
	}
	if _, err := tx.Exec(`UPDATE user SET salt = ?, hash = ? WHERE name = ?`, salt, key, name); err != nil {
		return "", err
	}
	if _, err := tx.Exec(`DELETE FROM session WHERE user = ?`, name); err != nil {
		return "", err
	}
	if err := tx.Commit(); err != nil {
		return "", err
	}
	s.mu.Lock()
	delete(s.failed, name)
	s.mu.Unlock()
	return name, nil
}

// Delete removes an account, its sessions, its access and its settings. The last administrator
// stays: nobody could open the site's administration afterwards.
func (s *Store) Delete(name string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var admin bool
	if err := tx.QueryRow(`SELECT admin FROM user WHERE name = ?`, name).Scan(&admin); errors.Is(err, sql.ErrNoRows) {
		return refuse("compte inconnu")
	} else if err != nil {
		return err
	}
	if admin {
		var others int
		if err := tx.QueryRow(`SELECT COUNT(*) FROM user WHERE admin = 1 AND name <> ?`, name).Scan(&others); err != nil {
			return err
		}
		if others == 0 {
			return refuse("c'est le dernier administrateur, il ne peut pas être supprimé")
		}
	}
	for _, q := range []string{`DELETE FROM session WHERE user = ?`, `DELETE FROM access WHERE user = ?`, `DELETE FROM preference WHERE user = ?`, `DELETE FROM reset WHERE user = ?`, `DELETE FROM user WHERE name = ?`} {
		if _, err := tx.Exec(q, name); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ResetPending reports whether a reset link made for the account still works.
func (s *Store) ResetPending(name string) bool {
	var n int
	return s.db.QueryRow(`SELECT COUNT(*) FROM reset WHERE user = ? AND expires > ?`, name, s.now().Unix()).Scan(&n) == nil && n > 0
}

// CancelReset makes the reset link of an account stop working.
func (s *Store) CancelReset(name string) error {
	_, err := s.db.Exec(`DELETE FROM reset WHERE user = ?`, name)
	return err
}

// Package account holds who may come in: accounts made with an invitation, their
// sessions, and the courses each one may open.
package account

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

const (
	minPassword = 8
	maxPassword = 256
	lifetime    = 90 * 24 * time.Hour // of a session
	inviteLife  = 14 * 24 * time.Hour
)

// Iterations of PBKDF2, a variable so that tests are not slow.
var Iterations = 600_000

// ErrRefused wraps what can be told to the person asking.
var ErrRefused = errors.New("refused")

func refuse(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrRefused, fmt.Sprintf(format, args...))
}

// Reason is the text of a refusal.
func Reason(err error) string { return strings.TrimPrefix(err.Error(), ErrRefused.Error()+": ") }

// Names are used as directory names.
var validName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,31}$`)

// User is one account.
type User struct {
	Name  string
	Admin bool
}

// Invite is an unused invitation.
type Invite struct {
	Code    string
	Admin   bool
	Courses []string
	Expires time.Time
}

// Store keeps the accounts in one database.
type Store struct {
	db  *sql.DB
	now func() time.Time

	mu sync.Mutex // one login at a time, so that the count holds
}

const schema = `
CREATE TABLE IF NOT EXISTS user (name TEXT PRIMARY KEY, salt BLOB NOT NULL, hash BLOB NOT NULL, admin INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS session (token TEXT PRIMARY KEY, user TEXT NOT NULL, expires INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS invite (code TEXT PRIMARY KEY, admin INTEGER NOT NULL, courses TEXT NOT NULL, expires INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS reset (code TEXT PRIMARY KEY, user TEXT NOT NULL, expires INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS attempt (key TEXT PRIMARY KEY, count INTEGER NOT NULL, last INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS access (user TEXT NOT NULL, course TEXT NOT NULL, PRIMARY KEY (user, course));
CREATE TABLE IF NOT EXISTS preference (user TEXT NOT NULL, key TEXT NOT NULL, value TEXT NOT NULL, PRIMARY KEY (user, key));`

// Open reads or creates the accounts in file.
func Open(file string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		return nil, err
	}
	// The invite command writes from another process.
	db, err := sql.Open("sqlite", "file:"+file+"?_txlock=immediate&_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)")
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec(schema); err != nil {
		return nil, errors.Join(err, db.Close())
	}
	if _, err := db.Exec(`DELETE FROM attempt WHERE last < ?`, time.Now().Add(-24*time.Hour).Unix()); err != nil {
		return nil, errors.Join(err, db.Close())
	}
	return &Store{db: db, now: time.Now}, os.Chmod(file, 0o600)
}

// Ping says whether the database answers.
func (s *Store) Ping() error { return s.db.Ping() }

// Close closes the database.
func (s *Store) Close() error { return s.db.Close() }

func random() string {
	b := make([]byte, 16)
	rand.Read(b) // never fails
	return hex.EncodeToString(b)
}

func digest(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func hash(password string, salt []byte) ([]byte, error) {
	return pbkdf2.Key(sha256.New, password, salt, Iterations, 32)
}

func checkPassword(password string) error {
	if len(password) < minPassword || len(password) > maxPassword {
		return refuse("le mot de passe fait au moins %d caractères", minPassword)
	}
	return nil
}

// Invite makes a code good for one account, with these courses.
func (s *Store) Invite(admin bool, courses []string) (string, error) {
	code := random()[:12]
	_, err := s.db.Exec(`INSERT INTO invite VALUES (?, ?, ?, ?)`, normal(code), admin,
		strings.Join(courses, ","), s.now().Add(inviteLife).Unix())
	return code, err
}

// Codes are kept readable: the admin page lists those not used yet.
func normal(code string) string { return strings.ToLower(strings.TrimSpace(code)) }

// Invites lists the codes still good.
func (s *Store) Invites() ([]Invite, error) {
	rows, err := s.db.Query(`SELECT code, admin, courses, expires FROM invite WHERE expires > ? ORDER BY expires`, s.now().Unix())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Invite
	for rows.Next() {
		var i Invite
		var courses string
		var expires int64
		if err := rows.Scan(&i.Code, &i.Admin, &courses, &expires); err != nil {
			return nil, err
		}
		i.Courses, i.Expires = split(courses), time.Unix(expires, 0)
		out = append(out, i)
	}
	return out, rows.Err()
}

// Revoke forgets an unused code.
func (s *Store) Revoke(code string) error {
	_, err := s.db.Exec(`DELETE FROM invite WHERE code = ?`, normal(code))
	return err
}

func split(list string) []string {
	if list == "" {
		return nil
	}
	return strings.Split(list, ",")
}

// SignUp makes an account and uses the invitation up.
func (s *Store) SignUp(name, password, code string) (User, error) {
	u := User{Name: strings.ToLower(strings.TrimSpace(name))}
	if !validName.MatchString(u.Name) {
		return u, refuse("le nom fait 2 à 32 caractères : lettres sans accent, chiffres et tirets")
	}
	if err := checkPassword(password); err != nil {
		return u, err
	}
	salt := []byte(random())
	key, err := hash(password, salt)
	if err != nil {
		return u, err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return u, err
	}
	defer tx.Rollback()
	var courses string
	err = tx.QueryRow(`DELETE FROM invite WHERE code = ? AND expires > ? RETURNING admin, courses`,
		normal(code), s.now().Unix()).Scan(&u.Admin, &courses)
	if errors.Is(err, sql.ErrNoRows) {
		return u, refuse("code d'invitation inconnu, expiré ou déjà utilisé")
	}
	if err != nil {
		return u, err
	}
	var taken bool
	if err := tx.QueryRow(`SELECT EXISTS (SELECT 1 FROM user WHERE name = ?)`, u.Name).Scan(&taken); err != nil {
		return u, err
	}
	if taken {
		return u, refuse("ce nom est déjà pris")
	}
	if _, err := tx.Exec(`INSERT INTO user VALUES (?, ?, ?, ?)`, u.Name, salt, key, u.Admin); err != nil {
		return u, err
	}
	for _, c := range split(courses) {
		if _, err := tx.Exec(`INSERT OR IGNORE INTO access VALUES (?, ?)`, u.Name, c); err != nil {
			return u, err
		}
	}
	return u, tx.Commit()
}

func (s *Store) verify(name, password string) (User, error) {
	u := User{Name: name}
	var salt, want []byte
	err := s.db.QueryRow(`SELECT salt, hash, admin FROM user WHERE name = ?`, name).Scan(&salt, &want, &u.Admin)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return u, err
	}
	// Hashed even for an unknown name, which must not answer faster.
	key, herr := hash(password, salt)
	if herr != nil {
		return u, herr
	}
	if err != nil || subtle.ConstantTimeCompare(key, want) != 1 {
		return u, refuse("nom ou mot de passe faux")
	}
	return u, nil
}

// Login checks a password and opens a session, whose token it returns.
func (s *Store) Login(name, password string) (string, error) {
	name = strings.ToLower(strings.TrimSpace(name))
	if !validName.MatchString(name) || len(password) > maxPassword {
		return "", refuse("nom ou mot de passe faux")
	}
	// One attempt at a time, so that the count holds.
	s.mu.Lock()
	defer s.mu.Unlock()
	key := "name:" + name
	if blocked, err := s.blocked(key, nameFailures, nameWindow); err != nil || blocked {
		if err == nil {
			err = errTooMany
		}
		return "", err
	}
	if _, err := s.verify(name, password); err != nil {
		if errors.Is(err, ErrRefused) {
			if merr := s.miss(key, nameWindow); merr != nil {
				return "", merr
			}
		}
		return "", err
	}
	if err := s.forgive(key); err != nil {
		return "", err
	}
	return s.Start(name)
}

// Start opens a session for a user already checked.
func (s *Store) Start(name string) (string, error) {
	token := random()
	if _, err := s.db.Exec(`DELETE FROM session WHERE expires <= ?`, s.now().Unix()); err != nil {
		return "", err
	}
	_, err := s.db.Exec(`INSERT INTO session VALUES (?, ?, ?)`, digest(token), name, s.now().Add(lifetime).Unix())
	return token, err
}

// Session returns the user of a token; ok is false if it is not a live session.
func (s *Store) Session(token string) (u User, ok bool, err error) {
	err = s.db.QueryRow(`SELECT user.name, user.admin FROM session JOIN user ON user.name = session.user
		WHERE token = ? AND expires > ?`, digest(token), s.now().Unix()).Scan(&u.Name, &u.Admin)
	if errors.Is(err, sql.ErrNoRows) {
		return u, false, nil
	}
	return u, err == nil, err
}

// Logout ends a session.
func (s *Store) Logout(token string) error {
	_, err := s.db.Exec(`DELETE FROM session WHERE token = ?`, digest(token))
	return err
}

// SetPassword changes a password and ends every session of the user.
func (s *Store) SetPassword(name, old, password string) error {
	if _, err := s.verify(name, old); err != nil {
		return err
	}
	if err := checkPassword(password); err != nil {
		return err
	}
	salt := []byte(random())
	key, err := hash(password, salt)
	if err != nil {
		return err
	}
	if _, err := s.db.Exec(`UPDATE user SET salt = ?, hash = ? WHERE name = ?`, salt, key, name); err != nil {
		return err
	}
	_, err = s.db.Exec(`DELETE FROM session WHERE user = ?`, name)
	return err
}

// Users lists the accounts by name.
func (s *Store) Users() ([]User, error) {
	rows, err := s.db.Query(`SELECT name, admin FROM user ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.Name, &u.Admin); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

// OpenToAll gives every student access to a course. The administrators open everything anyway.
func (s *Store) OpenToAll(course string) error {
	_, err := s.db.Exec(`INSERT OR IGNORE INTO access SELECT name, ? FROM user WHERE admin = 0`, course)
	return err
}

// IsAdmin reports whether the account exists and is an administrator.
func (s *Store) IsAdmin(name string) bool {
	var admin bool
	return s.db.QueryRow(`SELECT admin FROM user WHERE name = ?`, name).Scan(&admin) == nil && admin
}

// Allowed reports whether u may open a course: an admin may open all of them.
func (s *Store) Allowed(u User, course string) (bool, error) {
	if u.Admin {
		return true, nil
	}
	var ok bool
	err := s.db.QueryRow(`SELECT EXISTS (SELECT 1 FROM access WHERE user = ? AND course = ?)`, u.Name, course).Scan(&ok)
	return ok, err
}

// SetAccess replaces the courses of a user.
func (s *Store) SetAccess(name string, courses []string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM access WHERE user = ?`, name); err != nil {
		return err
	}
	for _, c := range courses {
		if _, err := tx.Exec(`INSERT OR IGNORE INTO access SELECT name, ? FROM user WHERE name = ?`, c, name); err != nil {
			return err
		}
	}
	return tx.Commit()
}

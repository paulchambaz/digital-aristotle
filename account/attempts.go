package account

import "time"

// A name is blocked for a minute after five wrong passwords, an address for a quarter of an hour
// after twenty wrong attempts of any kind. The count is kept in the database, so a restart does
// not give the attempts back.
const (
	nameFailures = 5
	nameWindow   = time.Minute
	addrFailures = 20
	addrWindow   = 15 * time.Minute
)

var errTooMany = refuse("trop d'essais, attends un peu")

// blocked reports whether key has failed limit times within window.
func (s *Store) blocked(key string, limit int, window time.Duration) (bool, error) {
	var count int
	var last int64
	err := s.db.QueryRow(`SELECT count, last FROM attempt WHERE key = ?`, key).Scan(&count, &last)
	if err != nil {
		return false, nil // nothing recorded
	}
	return count >= limit && s.now().Sub(time.Unix(last, 0)) < window, nil
}

// miss counts one more failure of key; a failure after the window starts a new count.
func (s *Store) miss(key string, window time.Duration) error {
	now := s.now().Unix()
	_, err := s.db.Exec(`INSERT INTO attempt VALUES (?, 1, ?)
		ON CONFLICT(key) DO UPDATE SET count = CASE WHEN ? - last >= ? THEN 1 ELSE count + 1 END, last = ?`,
		key, now, now, int64(window.Seconds()), now)
	return err
}

func (s *Store) forgive(key string) error {
	_, err := s.db.Exec(`DELETE FROM attempt WHERE key = ?`, key)
	return err
}

// Tried says whether the address may try again.
func (s *Store) Tried(addr string) error {
	if ok, err := s.blocked("addr:"+addr, addrFailures, addrWindow); err != nil || ok {
		if err == nil {
			err = errTooMany
		}
		return err
	}
	return nil
}

// Missed counts a wrong attempt of the address, on the sign in, the invitation or the reset page.
func (s *Store) Missed(addr string) error { return s.miss("addr:"+addr, addrWindow) }

package account

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAttemptsSurviveARestart(t *testing.T) {
	Iterations = 1
	file := filepath.Join(t.TempDir(), "accounts.db")
	s, err := Open(file)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SignUp("zoe", "motdepasse1", mustInvite(t, s, false)); err != nil {
		t.Fatal(err)
	}
	for range nameFailures {
		if _, err := s.Login("zoe", "faux-mot-de-passe"); !errors.Is(err, ErrRefused) {
			t.Fatal(err)
		}
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err := s.Login("zoe", "motdepasse1"); !errors.Is(err, ErrRefused) {
		t.Fatalf("the right password got in while blocked: %v", err)
	}
	s.now = func() time.Time { return time.Now().Add(2 * time.Minute) }
	if _, err := s.Login("zoe", "motdepasse1"); err != nil {
		t.Fatalf("still blocked after the window: %v", err)
	}
	s.now = time.Now
	if _, err := s.Login("zoe", "faux"); err == nil {
		t.Fatal("wrong password accepted")
	}
	if blocked, _ := s.blocked("name:zoe", nameFailures, nameWindow); blocked {
		t.Fatal("a good login did not clear the count")
	}
}

func TestAttemptsOfAnAddress(t *testing.T) {
	s := open(t)
	for range addrFailures {
		if err := s.Tried("198.51.100.7"); err != nil {
			t.Fatal(err)
		}
		if err := s.Missed("198.51.100.7"); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Tried("198.51.100.7"); !errors.Is(err, ErrRefused) {
		t.Fatalf("not blocked: %v", err)
	}
	if err := s.Tried("198.51.100.8"); err != nil {
		t.Fatalf("another address is blocked: %v", err)
	}
	s.now = func() time.Time { return time.Now().Add(addrWindow + time.Minute) }
	if err := s.Tried("198.51.100.7"); err != nil {
		t.Fatalf("blocked after the window: %v", err)
	}
}

func TestMailPieces(t *testing.T) {
	got := strings.Join(mailPieces("paul.chambaz@tutanota.com"), "|")
	if got != "paul|.|chambaz|@|tutanota|.|com" {
		t.Fatal(got)
	}
}

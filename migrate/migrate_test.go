package migrate

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func version(t *testing.T, data string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(data, "VERSION"))
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(b))
}

func TestFreshDataIsCurrent(t *testing.T) {
	data := filepath.Join(t.TempDir(), "data")
	var ran int
	steps := []Step{func(string) error { ran++; return nil }}
	if err := run(data, steps); err != nil || ran != 0 || version(t, data) != "2" {
		t.Fatal(err, ran, version(t, data))
	}
}

func TestOldDataIsMigratedAfterABackup(t *testing.T) {
	data := t.TempDir()
	if err := os.WriteFile(filepath.Join(data, "chat.json"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(data, "users"), 0o700); err != nil {
		t.Fatal(err)
	}
	var seen []string
	steps := []Step{
		func(d string) error { seen = append(seen, "1>2"); return nil },
		func(d string) error { seen = append(seen, "2>3"); return nil },
	}
	if err := run(data, steps); err != nil || strings.Join(seen, ",") != "1>2,2>3" || version(t, data) != "3" {
		t.Fatal(err, seen, version(t, data))
	}
	if _, err := os.Stat(filepath.Join(data, "backups", "avant-v1.tar.gz")); err != nil {
		t.Fatal(err)
	}
	if err := run(data, steps); err != nil || len(seen) != 2 {
		t.Fatal("ran again", err, seen)
	}
}

func TestFailedStepKeepsTheVersion(t *testing.T) {
	data := t.TempDir()
	if err := os.MkdirAll(filepath.Join(data, "users"), 0o700); err != nil {
		t.Fatal(err)
	}
	boom := errors.New("boom")
	if err := run(data, []Step{func(string) error { return boom }}); !errors.Is(err, boom) {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(data, "VERSION")); err == nil {
		t.Fatal("version written after a failure")
	}
}

func TestNewerDataIsRefused(t *testing.T) {
	data := t.TempDir()
	if err := os.WriteFile(filepath.Join(data, "VERSION"), []byte("9\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := run(data, nil); err == nil {
		t.Fatal("accepted")
	}
}

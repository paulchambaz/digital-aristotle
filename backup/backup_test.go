package backup

import (
	"bytes"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
)

func database(t *testing.T, path string, rows int) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=journal_mode(WAL)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`CREATE TABLE t (n INTEGER)`); err != nil {
		t.Fatal(err)
	}
	for i := range rows {
		if _, err := db.Exec(`INSERT INTO t VALUES (?)`, i); err != nil {
			t.Fatal(err)
		}
	}
}

func count(t *testing.T, path string) int {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var n int
	if err := db.QueryRow(`SELECT count(*) FROM t`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestRoundTrip(t *testing.T) {
	data := filepath.Join(t.TempDir(), "data")
	database(t, filepath.Join(data, "accounts.db"), 5)
	database(t, filepath.Join(data, "users", "zoe", "latin", "progress.db"), 3)
	for path, text := range map[string]string{
		"users/zoe/.account/claude/.credentials.json": "secret",
		"users/zoe/latin/chats/a.json":                "{}",
		"bin/study":                                   "script",
		"backups/old.tar.gz":                          "old",
	} {
		full := filepath.Join(data, path)
		if err := os.MkdirAll(filepath.Dir(full), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var out bytes.Buffer
	if err := Create(data, &out); err != nil {
		t.Fatal(err)
	}
	back := filepath.Join(t.TempDir(), "data")
	if err := Restore(&out, back); err != nil {
		t.Fatal(err)
	}
	if n := count(t, filepath.Join(back, "accounts.db")); n != 5 {
		t.Errorf("accounts: %d rows", n)
	}
	if n := count(t, filepath.Join(back, "users", "zoe", "latin", "progress.db")); n != 3 {
		t.Errorf("progress: %d rows", n)
	}
	if _, err := os.Stat(filepath.Join(back, "users", "zoe", "latin", "chats", "a.json")); err != nil {
		t.Error(err)
	}
	for _, gone := range []string{"users/zoe/.account", "bin", "backups"} {
		if _, err := os.Stat(filepath.Join(back, gone)); err == nil {
			t.Errorf("%s was kept", gone)
		}
	}
	if err := Restore(bytes.NewReader(nil), back); err == nil {
		t.Error("restored over data")
	}
}

func TestRestoreRefusesABadArchive(t *testing.T) {
	data := t.TempDir()
	if err := Restore(bytes.NewReader([]byte("not an archive")), filepath.Join(data, "x")); err == nil {
		t.Fatal("accepted")
	}
	if entries, _ := os.ReadDir(filepath.Join(data, "x")); len(entries) != 0 {
		t.Fatalf("left %v", entries)
	}
}

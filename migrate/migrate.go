// Package migrate brings the data directory to the format the program reads. The format has a
// number, kept in the file VERSION; each change of format is one step, run once, after a backup.
package migrate

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"digital-aristotle/backup"
)

// Step changes the data of the version before it into the data of the next.
type Step func(data string) error

// steps[i] goes from version i+1 to version i+2. Version 1 is the format before there was a number.
var steps = []Step{}

// Latest is the version the program reads.
func Latest() int { return len(steps) + 1 }

// Run migrates data. A directory without number is a fresh one, or the one of an older program.
func Run(data string) error { return run(data, steps) }

func run(data string, steps []Step) error {
	latest := len(steps) + 1
	file := filepath.Join(data, "VERSION")
	version, err := read(file)
	switch {
	case errors.Is(err, os.ErrNotExist):
		if used(data) {
			version = 1
		} else {
			version = latest
		}
	case err != nil:
		return err
	}
	if version > latest {
		return fmt.Errorf("les données sont au format %d, ce programme lit jusqu'au %d : il est trop ancien", version, latest)
	}
	if version < latest {
		if err := save(data, version); err != nil {
			return fmt.Errorf("sauvegarde avant la mise à jour : %w", err)
		}
	}
	for ; version < latest; version++ {
		if err := steps[version-1](data); err != nil {
			return fmt.Errorf("mise à jour des données du format %d au %d : %w", version, version+1, err)
		}
		if err := write(file, version+1); err != nil {
			return err
		}
	}
	return write(file, latest)
}

func read(file string) (int, error) {
	b, err := os.ReadFile(file)
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(strings.TrimSpace(string(b)))
}

func write(file string, version int) error {
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		return err
	}
	return os.WriteFile(file, []byte(strconv.Itoa(version)+"\n"), 0o600)
}

// used reports whether data already holds accounts or work.
func used(data string) bool {
	for _, name := range []string{"accounts.db", "users", "progress.db", "decks"} {
		if _, err := os.Stat(filepath.Join(data, name)); err == nil {
			return true
		}
	}
	return false
}

// save keeps the data as it was before a migration, replacing the one of the migration before.
func save(data string, version int) error {
	dir := filepath.Join(data, "backups")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	old, _ := filepath.Glob(filepath.Join(dir, "avant-v*.tar.gz"))
	file := filepath.Join(dir, fmt.Sprintf("avant-v%d.tar.gz", version))
	f, err := os.OpenFile(file+".part", os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if err := backup.Create(data, f); err != nil {
		return errors.Join(err, f.Close(), os.Remove(f.Name()))
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Rename(f.Name(), file); err != nil {
		return err
	}
	for _, o := range old {
		if o != file {
			_ = os.Remove(o)
		}
	}
	return nil
}

// Package backup copies what the site keeps in its data directory into one archive, and puts it back.
package backup

import (
	"archive/tar"
	"compress/gzip"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"
)

// left out: the Claude accounts of the students (they connect again), the scripts the site writes
// again, the archives themselves, and the files SQLite keeps beside a database.
func skipped(d fs.DirEntry) bool {
	switch d.Name() {
	case ".account", "bin", "backups", ".health":
		return d.IsDir() || d.Name() == ".health"
	}
	n := d.Name()
	return strings.HasSuffix(n, "-wal") || strings.HasSuffix(n, "-shm") || strings.HasSuffix(n, "-journal")
}

// Create writes the archive of data to w. The site may be running: a database is copied by SQLite
// itself, which gives a state that was whole at some moment.
func Create(data string, w io.Writer) error {
	zip := gzip.NewWriter(w)
	archive := tar.NewWriter(zip)
	scratch, err := os.MkdirTemp("", "backup-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(scratch)
	err = filepath.WalkDir(data, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(data, path)
		if err != nil || rel == "." {
			return err
		}
		if skipped(d) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		head, err := tar.FileInfoHeader(info, "")
		if err != nil {
			return err
		}
		head.Name = filepath.ToSlash(rel)
		switch {
		case d.IsDir():
			head.Name += "/"
			return archive.WriteHeader(head)
		case info.Mode()&fs.ModeSymlink != 0:
			target, err := os.Readlink(path)
			if err != nil {
				return err
			}
			if !filepath.IsLocal(target) {
				return nil // points outside data, such as the link of a course made elsewhere
			}
			head.Typeflag, head.Linkname = tar.TypeSymlink, target
			return archive.WriteHeader(head)
		case !info.Mode().IsRegular():
			return nil
		}
		source := path
		if strings.HasSuffix(path, ".db") {
			if source, err = copyDatabase(path, filepath.Join(scratch, fmt.Sprint(len(rel), "-", info.Size(), ".db"))); err != nil {
				return fmt.Errorf("%s: %w", rel, err)
			}
			if info, err = os.Stat(source); err != nil {
				return err
			}
			head.Size = info.Size()
		}
		head.Mode = 0o600
		if err := archive.WriteHeader(head); err != nil {
			return err
		}
		f, err := os.Open(source)
		if err != nil {
			return err
		}
		defer f.Close()
		_, err = io.Copy(archive, f)
		if source != path {
			err = errors.Join(err, os.Remove(source))
		}
		return err
	})
	return errors.Join(err, archive.Close(), zip.Close())
}

// copyDatabase makes a consistent copy of an SQLite file, which may be in use.
func copyDatabase(from, to string) (string, error) {
	_ = os.Remove(to)
	db, err := sql.Open("sqlite", "file:"+from+"?_pragma=busy_timeout(5000)")
	if err != nil {
		return "", err
	}
	defer db.Close()
	_, err = db.Exec(`VACUUM INTO ?`, to)
	return to, err
}

// Restore puts the archive back into data, which must be empty or missing.
func Restore(r io.Reader, data string) error {
	if entries, err := os.ReadDir(data); err == nil && len(entries) > 0 {
		return errors.New("le dossier de données n'est pas vide : déplace-le avant de restaurer")
	}
	if err := os.MkdirAll(data, 0o700); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(data, ".restore-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	zip, err := gzip.NewReader(r)
	if err != nil {
		return err
	}
	archive := tar.NewReader(zip)
	for {
		head, err := archive.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}
		name := strings.TrimSuffix(head.Name, "/")
		if !filepath.IsLocal(name) {
			return fmt.Errorf("archive refusée : %q sort du dossier", head.Name)
		}
		path := filepath.Join(stage, name)
		switch head.Typeflag {
		case tar.TypeDir:
			err = os.MkdirAll(path, 0o700)
		case tar.TypeSymlink:
			if !filepath.IsLocal(head.Linkname) {
				return fmt.Errorf("archive refusée : lien %q", head.Linkname)
			}
			err = os.Symlink(head.Linkname, path)
		case tar.TypeReg:
			if err = os.MkdirAll(filepath.Dir(path), 0o700); err == nil {
				err = write(path, archive)
			}
		}
		if err != nil {
			return err
		}
	}
	entries, err := os.ReadDir(stage)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if err := os.Rename(filepath.Join(stage, e.Name()), filepath.Join(data, e.Name())); err != nil {
			return err
		}
	}
	return nil
}

func write(path string, r io.Reader) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	_, err = io.Copy(f, r)
	return errors.Join(err, f.Close())
}

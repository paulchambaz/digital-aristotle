package main

import (
	"context"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"digital-aristotle/account"
	"digital-aristotle/migrate"
)

// status lists what an administrator looks at to know that the site is well.
func (s *site) status(ctx context.Context, u account.User) []account.StatusLine {
	var lines []account.StatusLine
	add := func(name, detail string, ok bool) { lines = append(lines, account.StatusLine{Name: name, Detail: detail, OK: ok}) }

	if err := s.connected(ctx, u.Name); err != nil {
		add("Ton compte Claude", "n'est pas connecté", false)
	} else {
		add("Ton compte Claude", "connecté", true)
	}
	if users, err := s.accounts.Store.Users(); err == nil {
		linked := 0
		for _, user := range users {
			if s.connected(ctx, user.Name) == nil {
				linked++
			}
		}
		add("Comptes", fmt.Sprintf("%d, dont %d avec Claude connecté", len(users), linked), true)
	}
	s.mu.Lock()
	open := len(s.spaces)
	s.mu.Unlock()
	add("Espaces ouverts", fmt.Sprint(open), true)

	if s.ollama == "" {
		add("Correcteur des cartes", "aucune adresse", false)
	} else {
		add("Correcteur des cartes", reach(ctx, s.ollama), reachable(ctx, s.ollama))
	}
	if s.whisper == "" {
		add("Voix", "désactivée", true)
	} else {
		add("Voix", reach(ctx, s.whisper), reachable(ctx, s.whisper))
	}
	if ok, why := s.verifier.Available(ctx); ok {
		add("Vérificateur des maths", "python et sympy trouvés", true)
	} else {
		add("Vérificateur des maths", why+" : le tuteur juge les calculs lui-même", false)
	}
	if !leanReady(s.data) {
		add("Lean et Mathlib", "non installés (digital-aristotle lean install), facultatifs", true)
	} else {
		add("Lean et Mathlib", s.lean, true)
	}
	if _, err := exec.LookPath("bwrap"); err != nil {
		add("Isolement des élèves", "bubblewrap introuvable", !s.sandbox)
	} else {
		add("Isolement des élèves", "bubblewrap trouvé", true)
	}

	var disk syscall.Statfs_t
	if err := syscall.Statfs(s.data, &disk); err == nil {
		free := int64(disk.Bavail) * int64(disk.Bsize)
		add("Espace disque", fmt.Sprintf("%s libres, données %s", size(free), size(treeSize(s.data))), free > 1<<30)
	}
	last := lastBackup(s.data)
	switch {
	case last.IsZero():
		add("Dernière sauvegarde", "aucune", false)
	default:
		add("Dernière sauvegarde", last.Format("02/01/2006 15:04"), time.Since(last) < 8*24*time.Hour)
	}
	if contacts, err := s.accounts.Store.Contacts(); err == nil {
		if len(contacts) == 0 {
			add("Adresse de contact", "aucun admin n'a donné son adresse (page Compte), la page Vie privée n'a pas de lien", false)
		} else {
			add("Adresse de contact", strings.Join(contacts, ", "), true)
		}
	}
	add("Format des données", fmt.Sprint(migrate.Latest()), true)
	return lines
}

// reachable reports whether something answers at the address, whatever it says.
func reachable(ctx context.Context, addr string) bool {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", addr, nil)
	if err != nil {
		return false
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return false
	}
	return res.Body.Close() == nil
}

func reach(ctx context.Context, addr string) string {
	if reachable(ctx, addr) {
		return "répond"
	}
	return "ne répond pas"
}

func treeSize(dir string) (n int64) {
	_ = filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			if info, err := d.Info(); err == nil {
				n += info.Size()
			}
		}
		return nil
	})
	return n
}

func size(n int64) string {
	switch {
	case n >= 1<<30:
		return fmt.Sprintf("%.1f Go", float64(n)/(1<<30))
	case n >= 1<<20:
		return fmt.Sprintf("%.0f Mo", float64(n)/(1<<20))
	}
	return fmt.Sprintf("%d Ko", n>>10)
}

// lastBackup is the date of the newest archive made with the backup command.
func lastBackup(data string) (last time.Time) {
	files, _ := filepath.Glob(filepath.Join(data, "backups", "*.tar.gz"))
	for _, f := range files {
		if info, err := os.Stat(f); err == nil && info.ModTime().After(last) {
			last = info.ModTime()
		}
	}
	return last
}

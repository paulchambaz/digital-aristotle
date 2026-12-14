package main

import (
	"bytes"
	"net/url"
	"path/filepath"
	"testing"

	"digital-aristotle/backup"
)

// A student's first weeks, from the invitation to the day the server is restored.
func TestStudentJourney(t *testing.T) {
	data := t.TempDir()
	s, visit := newTestSite(t, data)
	s.accounts.Onboarding = true
	lea := visit()

	// An administrator invites; the student signs up with the link and meets the welcome tour.
	code, err := s.accounts.Store.Invite(false, []string{"latin"})
	if err != nil {
		t.Fatal(err)
	}
	lea.do("GET", "/signup?code="+code, nil, 200, code)
	lea.do("POST", "/signup", signup("lea", code), 200, "Bonjour")
	lea.do("POST", "/signup", signup("mallory", code), 403, "invitation")

	// She skips the connection to Claude and reaches her course: the cards need no Claude.
	lea.do("POST", "/bienvenue/skip", url.Values{}, 200)
	lea.do("GET", "/", nil, 200, "Latin")
	lea.do("GET", "/c/latin/", nil, 200)
	lea.do("GET", "/c/latin/cards", nil, 200)
	lea.do("GET", "/c/latin/progress", nil, 200)
	lea.do("GET", "/health", nil, 200, "ok")

	// The server is lost: the archive brings her account back.
	var archive bytes.Buffer
	if err := backup.Create(data, &archive); err != nil {
		t.Fatal(err)
	}
	restored := filepath.Join(t.TempDir(), "data")
	if err := backup.Restore(&archive, restored); err != nil {
		t.Fatal(err)
	}
	_, again := newTestSite(t, restored)
	again().do("POST", "/login", url.Values{"name": {"lea"}, "password": {"motdepasse"}}, 200, "Latin")

	// Someone who guesses is stopped, and so is the right password after the guesses.
	lea.do("POST", "/logout", url.Values{}, 200)
	for range 5 {
		lea.do("POST", "/login", url.Values{"name": {"lea"}, "password": {"pas-le-bon-1"}}, 403, "faux")
	}
	lea.do("POST", "/login", url.Values{"name": {"lea"}, "password": {"motdepasse"}}, 403, "trop d")
}

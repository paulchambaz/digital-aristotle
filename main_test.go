package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"digital-aristotle/chat"
	"digital-aristotle/claude"
	"digital-aristotle/study"
	"digital-aristotle/tutor"
)

func TestHome(t *testing.T) {
	data := t.TempDir()
	review, progress, closeAll, err := openState(data, "testdata/latin", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer closeAll()
	command, err := tutor.WriteCommand("/bin/true", data, "testdata/latin", "")
	if err != nil {
		t.Fatal(err)
	}
	tut := tutor.Tutor{Review: review, Progress: progress, Command: command}
	exams, err := openExams(progress, review, claude.Client{}, data)
	if err != nil {
		t.Fatal(err)
	}
	defer exams.Close()
	chats, err := newChats(claude.Client{}, data, t.TempDir(), tut)
	if err != nil {
		t.Fatal(err)
	}
	get := func(path string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		routes(chats, tut, nil, exams).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		return rec
	}
	first, locked := progress.Graph.Nodes[0], progress.Graph.Nodes[len(progress.Graph.Nodes)-1]
	page := "/progress/" + first.ID + "/tutor"
	if got := get("/tutor").Header().Get("Location"); got != page {
		t.Fatal("tutor leads to", got)
	}
	// Nothing is started yet: the gate is closed, for the page and for a save.
	if rec := get(page); rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), `href="/cards/vocab-001"`) {
		t.Fatal(rec.Code, rec.Body)
	}
	var skills []study.Skill
	for _, name := range []string{"a", "b", "c", "d"} {
		skills = append(skills, study.Skill{Name: name, Level: 1, Evidence: "x"})
	}
	if _, err := progress.Save(first.ID, study.Update{Skills: skills}); !errors.Is(err, study.ErrRefused) {
		t.Fatal("saved with a closed gate:", err)
	}
	// Once studied, a node stays open to its tutor and to saves.
	open := progress.Closed
	progress.Closed = nil
	if _, err := progress.Save(first.ID, study.Update{Skills: skills}); err != nil {
		t.Fatal(err)
	}
	progress.Closed = open
	if _, err := progress.Save(first.ID, study.Update{Skills: skills}); err != nil {
		t.Fatal(err)
	}
	body := get(page).Body.String()
	if !strings.Contains(body, `ws-connect="/chat/aristotle/`+first.ID+`/ws"`) {
		t.Fatal(body)
	}
	// The sheet opens beside the conversation, the skills fold to a line, the shortcuts are there.
	for _, want := range []string{`data-pane-toggle="fiche"`, `id="fiche"`, `data-pane="chat"`, `hx-get="/progress/` + first.ID + `/sheet?fragment=1"`, `id="tutor-skills"`, `data-skill="a"`, `data-say="plus dur"`, `data-draft="Question de côté : "`} {
		if !strings.Contains(body, want) {
			t.Errorf("tutor page without %q", want)
		}
	}
	if rec := get("/progress/" + locked.ID + "/tutor"); rec.Code != http.StatusForbidden || strings.Contains(rec.Body.String(), "ws-connect") {
		t.Fatal(rec.Code, rec.Body)
	}
	// The gate is closed: the cards are to do, the places that wait for them say the same thing, and no
	// course is finished, so no exam either.
	home := get("/").Body.String()
	if !strings.Contains(home, `href="/cards/vocab-001"`) || !strings.Contains(home, "0 % lu") || strings.Count(home, "hub-locked") != 3 || strings.Count(home, "S&#39;ouvre quand les cartes") != 2 || strings.Count(home, "disabled>") < 3 || !strings.Contains(home, "Pas encore d&#39;examen") {
		t.Fatal(home)
	}
	// What Claude is told.
	agent := tut.Chat(chat.Agent{})
	longest := 0
	for _, n := range progress.Graph.Nodes {
		system, err := agent.System(n.ID)
		if err != nil || len(n.ID) > 64 {
			t.Fatal(n.ID, err)
		}
		longest = max(longest, len(system))
	}
	if longest > 100<<10 { // one argument of claude, 128 KiB at most
		t.Error("passage too long for a command line:", longest)
	}
	// The student opened parts of the sheet: the tutor hears of it in the next message, once, hidden.
	for _, part := range []int{1, 2} {
		if err := progress.MarkRead(first.ID, part, 4); err != nil {
			t.Fatal(err)
		}
	}
	now, err := agent.Context(first.ID, true)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(now, "Fiche : lue à 50 %. Depuis ton dernier message, l'élève a ouvert les parties 1 et 2 sur 4.") {
		t.Errorf("the tutor is told of the reading:\n%s", now)
	}
	if again, err := agent.Context(first.ID, false); err != nil || strings.Contains(again, "Depuis ton dernier message") || !strings.Contains(again, "Fiche : lue à 50 %.") {
		t.Errorf("told once, the standing is still said: %v\n%s", err, again)
	}
	for _, want := range []string{"GATE: BLOCKED", command, `"level":1`, "Vocabulaire connu : aucun mot"} {
		if !strings.Contains(now, want) {
			t.Errorf("context without %q:\n%s", want, now)
		}
	}
}

func TestLocalOnly(t *testing.T) {
	h := localOnly([]string{"127.0.0.1"}, http.NotFoundHandler())
	for host, want := range map[string]int{"127.0.0.1:8080": http.StatusNotFound, "evil.example:8080": http.StatusForbidden} {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Host = host
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Errorf("%s: %d", host, rec.Code)
		}
	}
}

// TestTutorMath: the tutor of a scientific course is told of the course and of its verified exercises.
func TestTutorMath(t *testing.T) {
	data := t.TempDir()
	review, progress, closeAll, err := openState(data, "testdata/complexes", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer closeAll()
	command, err := tutor.WriteCommand("/bin/true", data, "testdata/complexes", "/usr/bin/python3")
	if err != nil {
		t.Fatal(err)
	}
	script, err := os.ReadFile(command)
	if err != nil || !strings.Contains(string(script), "-python '/usr/bin/python3'") {
		t.Fatalf("%s %v", script, err)
	}
	if _, err := os.Stat(filepath.Join(data, "bin", "verify", "main.py")); err != nil {
		t.Fatal("the verifier is not next to the command:", err)
	}
	tut := tutor.Tutor{Review: review, Progress: progress, Command: command, Math: true}
	agent := tut.Chat(chat.Agent{})
	system, err := agent.System("forme-algebrique")
	if err != nil || !strings.Contains(system, "# La matière") || !strings.Contains(system, "Toute question à réponse calculable") {
		t.Fatalf("system without the course: %v\n%s", err, system)
	}
	context, err := agent.Context("forme-algebrique", true)
	if err != nil || !strings.Contains(context, "banque de 2 exercices (STUDY exercice tirer forme-algebrique) ; 0 posés") {
		t.Fatalf("context: %v\n%s", err, context)
	}
	tut.Math = false
	if context, _ := tut.Chat(chat.Agent{}).Context("forme-algebrique", false); !strings.Contains(context, "vérificateur indisponible") {
		t.Fatal(context)
	}
}

package main

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"digital-aristotle/study"
	"digital-aristotle/verify"
)

// TestStudyExercise is what the tutor does with the command: draw or write an exercise, have
// the answers of the student judged.
func TestStudyExercise(t *testing.T) {
	python := verify.Find(cmp.Or(os.Getenv("MATH_PYTHON"), "python3"))
	probe := verify.Checker{Python: python, Dir: t.TempDir()}
	if err := verify.Install(probe.Dir); err != nil {
		t.Fatal(err)
	}
	if ok, why := probe.Available(context.Background()); !ok {
		t.Skip("pas de vérificateur : " + why)
	}
	data := t.TempDir()
	run := func(stdin string, args ...string) (string, error) {
		t.Helper()
		var out bytes.Buffer
		all := append([]string{"-data", data, "-course", "testdata/complexes", "-python", python}, args...)
		err := studyCommand(all, strings.NewReader(stdin), &out)
		return out.String(), err
	}

	out, err := run("", "exercice", "tirer", "forme-algebrique")
	if err != nil || !strings.Contains(out, "EXERCICE 1 (vérifié)") || !strings.Contains(out, "forme algébrique") {
		t.Fatalf("tirer: %q %v", out, err)
	}
	if _, err := run("", "exercice", "tirer", "second-degre"); !errors.Is(err, study.ErrRefused) {
		t.Fatalf("a locked node: %v", err)
	}

	_, err = run(`{"kind":"value","data":{"expr":"(1+i)^2"},"answer":"2"}`, "exercice", "add", "forme-algebrique")
	if !errors.Is(err, study.ErrRefused) || !strings.Contains(err.Error(), "ne correspond pas") {
		t.Fatalf("a wrong exercise was kept: %v", err)
	}
	out, err = run(`{"kind":"value","texte":"forme_algebrique","form":"algebrique","data":{"expr":"(1+i)^2"},"answer":"2i"}`, "exercice", "add", "forme-algebrique")
	if err != nil || !strings.Contains(out, "EXERCICE 2") || !strings.Contains(out, `\mathrm{i}`) {
		t.Fatalf("add: %q %v", out, err)
	}
	for answer, want := range map[string]string{
		"2i":           "JUSTE",
		"2 i":          "JUSTE",
		"1 + 2i - 1":   "JUSTE, MAIS PAS SOUS LA FORME DEMANDÉE",
		"2":            "FAUX",
		"i^2 + 2i + 1": "JUSTE, MAIS PAS SOUS LA FORME DEMANDÉE",
		"1/2x":         "INDÉTERMINÉ",
	} {
		out, err := run(answer, "exercice", "check", "2")
		if err != nil || !strings.HasPrefix(strings.TrimSpace(out), want) {
			t.Errorf("check %q: %q %v, want %s", answer, out, err, want)
		}
	}
	out, err = run("", "exercice", "list", "forme-algebrique")
	if err != nil || !strings.Contains(out, "FAUX « 2 »") || strings.Count(out, "\n") != 2 {
		t.Fatalf("list: %q %v", out, err)
	}
	out, err = run("print(expand((1+I)**2))", "calcul")
	if err != nil || !strings.Contains(out, "2*I") || !strings.Contains(out, "non vérifié") {
		t.Fatalf("calcul: %q %v", out, err)
	}
}

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestLean needs Mathlib: LEAN_PROJECT names an installed project (digital-aristotle lean install).
func TestLean(t *testing.T) {
	if leanReady(t.TempDir()) {
		t.Fatal("an empty directory has no Lean")
	}
	project := os.Getenv("LEAN_PROJECT")
	if project == "" {
		t.Skip("LEAN_PROJECT is not set")
	}
	dir := t.TempDir()
	for name, want := range map[string]bool{
		"import Mathlib\n\nexample (x : ℝ) : x ^ 2 ≥ 0 := by positivity\n": true,
		"import Mathlib\n\nexample (x : ℝ) : x ^ 2 ≥ 1 := by sorry\n":      false,
		"import Mathlib\n\nexample (x : ℝ) : x ^ 2 ≥ 1 := by positivity\n": false,
	} {
		file := filepath.Join(dir, "Essai.lean")
		if err := os.WriteFile(file, []byte(name), 0o644); err != nil {
			t.Fatal(err)
		}
		ok, report, err := leanCheck(t.Context(), project, file)
		if err != nil || ok != want {
			t.Errorf("%q: %v %v\n%s", name, ok, err, report)
		}
		if !want && !strings.Contains(report, "error") && !strings.Contains(report, "sorry") {
			t.Errorf("%q: no reason given\n%s", name, report)
		}
	}
}

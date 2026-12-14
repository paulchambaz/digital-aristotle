package cards

import (
	"strings"
	"testing"
)

func TestFrontMatter(t *testing.T) {
	tn := Tuning{Retention: 0.85, WorkingSet: 3, MaxDays: 60, Criterion: 2, Difficulty: "hard", Threshold: 0.8}
	got := frontMatter(tn, []byte("Question ?\nRéponse.\n"))
	for _, want := range []string{"---\n", "retention: 0.85", "working_set: 3", "max_interval: 60d", "criterion: 2", "difficulty: hard"} {
		if !strings.Contains(got, want) {
			t.Errorf("front matter without %q:\n%s", want, got)
		}
	}
	if got := frontMatter(tn, []byte("\n---\nretention: 0.95\n---\nQ\nR\n")); got != "" {
		t.Error("the head of the author was covered:", got)
	}
	if got := frontMatter(Tuning{}, []byte("Q\nR\n")); got != "" {
		t.Error("settings written for a student who chose none:", got)
	}
}

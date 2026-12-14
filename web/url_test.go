package web

import (
	"context"
	"testing"
)

func TestCurrent(t *testing.T) {
	const base = "/c/latin"
	for _, c := range []struct {
		at, item string
		want     bool
	}{
		{base + "/", base + "/", true},
		{base + "/lessons", base + "/", false},
		{base + "/lessons", base + "/lessons", true},
		// a lesson and its sheet belong to Cours, not to Progrès
		{base + "/progress/a", base + "/lessons", true},
		{base + "/progress/a", base + "/progress", false},
		{base + "/progress/a/sheet", base + "/lessons", true},
		// its tutor belongs to Tuteur only
		{base + "/progress/a/tutor", base + "/tutor", true},
		{base + "/progress/a/tutor", base + "/lessons", false},
		{base + "/tutor", base + "/tutor", true},
		// the map and the exam results belong to Progrès
		{base + "/progress", base + "/progress", true},
		{base + "/map", base + "/progress", true},
		{base + "/profile", base + "/progress", true},
		{base + "/profile", base + "/exams", false},
		{base + "/exams/20240101", base + "/exams", true},
	} {
		ctx := At(With(context.Background(), base, "latin", "u", false), c.at)
		if got := current(ctx, c.item); got != c.want {
			t.Errorf("at %s, item %s: got %v, want %v", c.at, c.item, got, c.want)
		}
	}
}

func TestTitled(t *testing.T) {
	ctx := Titled(With(context.Background(), "/c/latin", "latin", "u", false), "Latin", []string{"ā"})
	ctx = At(ctx, "/c/latin/cards")
	if Title(ctx) != "Latin" || len(Keyboard(ctx)) != 1 {
		t.Fatalf("At must keep the title and the keyboard: %q %v", Title(ctx), Keyboard(ctx))
	}
}

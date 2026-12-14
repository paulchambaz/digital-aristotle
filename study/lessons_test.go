package study

import "testing"

func TestLessonFilters(t *testing.T) {
	views := []View{
		{Node: Node{ID: "a", Title: "Alpha"}, Status: Mastered, Due: true},
		{Node: Node{ID: "b", Title: "Bêta"}, Status: Learning},
		{Node: Node{ID: "c", Title: "Gamma"}, Status: Available},
		{Node: Node{ID: "d", Title: "Delta"}, Status: Locked, Missing: []string{"c"}},
	}
	chapters := []Chapter{{Label: "Un", Views: views[:2], Mastered: 1}, {Label: "Deux", Views: views[2:]}}

	all := newLessons(views, chapters, "")
	if len(all.Chapters) != 2 || all.Counts[""] != 4 || all.Counts["revoir"] != 1 || all.Counts["faire"] != 2 || all.Counts["acquises"] != 1 {
		t.Fatalf("counts: %v, chapters: %d", all.Counts, len(all.Chapters))
	}
	if got := all.after(views[3]); got != "Gamma" {
		t.Errorf("after the locked lesson: %q", got)
	}
	if all.after(views[0]) != "" {
		t.Error("a lesson with nothing missing waits for nothing")
	}

	todo := newLessons(views, chapters, "faire")
	if len(todo.Chapters) != 2 || len(todo.Chapters[0].Shown) != 1 || todo.Chapters[0].Shown[0].Node.ID != "b" {
		t.Fatalf("faire: %+v", todo.Chapters)
	}
	if !todo.opens(todo.Chapters[1]) {
		t.Error("a filtered chapter is unfolded")
	}

	review := newLessons(views, chapters, "revoir")
	if len(review.Chapters) != 1 || review.Chapters[0].Label != "Un" {
		t.Fatalf("revoir keeps the chapters with a lesson to review: %+v", review.Chapters)
	}
	if got := newLessons(views, chapters, "n'importe quoi"); got.Filter != "" || len(got.Chapters) != 2 {
		t.Errorf("an unknown filter keeps everything: %q", got.Filter)
	}
}

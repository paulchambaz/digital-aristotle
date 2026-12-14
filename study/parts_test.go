package study

import (
	"context"
	"strings"
	"testing"

	"digital-aristotle/web"
)

const sample = `<p>Avant.</p><h2>Partie 1 : l’écriture</h2><p>Un.</p><h2 id="x">Partie 2 : les <em>voyelles</em> &amp; co</h2><div class="regle">Deux. <span class="sect" data-ref="3">§ 3</span></div><h2>Partie 3</h2><p>Trois.</p><aside class="refs" hidden><div data-ref="3">texte</div></aside>`

func TestSplitParts(t *testing.T) {
	parts, refs := SplitParts(sample)
	if len(parts) != 3 {
		t.Fatalf("parts: %d", len(parts))
	}
	if parts[0].Title != "Partie 1 : l’écriture" || parts[1].Title != "Partie 2 : les voyelles & co" {
		t.Errorf("titles: %q %q", parts[0].Title, parts[1].Title)
	}
	if !strings.HasPrefix(parts[0].HTML, "<p>Avant.</p><h2>") || strings.Contains(parts[0].HTML, "Deux") {
		t.Errorf("what comes before the first heading stays with it, and the parts do not mix: %s", parts[0].HTML)
	}
	if !strings.Contains(parts[1].HTML, "Deux.") || strings.Contains(parts[1].HTML, "Trois") || strings.Contains(parts[1].HTML, "refs") {
		t.Errorf("middle part: %s", parts[1].HTML)
	}
	if !strings.HasPrefix(refs, `<aside class="refs"`) || strings.Contains(parts[2].HTML, "aside") {
		t.Errorf("the book's paragraphs are kept apart: %q", refs)
	}
	if one, _ := SplitParts("<p>Rien</p>"); len(one) != 1 || one[0].Title != "" || one[0].HTML != "<p>Rien</p>" {
		t.Errorf("a sheet with no heading is one part: %+v", one)
	}
	if got, _ := SplitParts(""); len(got) != 1 {
		t.Errorf("an empty sheet is one part: %d", len(got))
	}
}

func TestClampPart(t *testing.T) {
	for _, c := range []struct{ asked, parts, want int }{{0, 5, 1}, {-3, 5, 1}, {3, 5, 3}, {9, 5, 5}, {2, 0, 1}} {
		if got := clampPart(c.asked, c.parts); got != c.want {
			t.Errorf("clampPart(%d, %d) = %d, want %d", c.asked, c.parts, got, c.want)
		}
	}
}

func TestSheetByParts(t *testing.T) {
	parts, refs := SplitParts(sample)
	d := sheetPageData{Node: Node{ID: "a", Title: "A"}, Written: true, HTML: sample, Parts: parts, Refs: refs, Current: 2,
		Reading: Reading{Read: map[int]bool{1: true, 2: true}, Total: 3}}
	ctx := web.With(context.Background(), "/c/x", "x", "u", false)

	var page, frag strings.Builder
	if err := sheetPage(d).Render(ctx, &page); err != nil {
		t.Fatal(err)
	}
	if err := sheetFragment(d).Render(ctx, &frag); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{"page": page.String(), "fragment": frag.String()} {
		if strings.Count(body, "Partie 2 sur 3") != 2 { // at the top, and at the bottom
			t.Errorf("%s: the place in the sheet is said above and below: %d", name, strings.Count(body, "Partie 2 sur 3"))
		}
		if !strings.Contains(body, "Deux.") || strings.Contains(body, "Un.") || strings.Contains(body, "Trois.") {
			t.Errorf("%s: only the part asked for", name)
		}
		if !strings.Contains(body, `data-ref="3"`) || !strings.Contains(body, "Précédent") || !strings.Contains(body, "Suivant") {
			t.Errorf("%s: the paragraphs it quotes, and the way on and back", name)
		}
		if strings.Count(body, "67 % lu") != 2 || strings.Count(body, `class="dot done"`) != 4 {
			t.Errorf("%s: the share read, said above and below, and the parts read in the bar: %d", name, strings.Count(body, "67 % lu"))
		}
		if !strings.Contains(body, `aria-current="step"`) || !strings.Contains(body, "?partie=3") {
			t.Errorf("%s: the bar of parts", name)
		}
	}
	if strings.Contains(page.String(), "fragment=1") || !strings.Contains(frag.String(), `hx-get="/c/x/progress/a/sheet?partie=3&amp;fragment=1"`) {
		t.Error("a part is a page, beside the tutor it is fetched in place")
	}
	if strings.Contains(page.String(), "/progress/a/tutor") {
		t.Error("the way to the tutor comes at the last part only")
	}
	d.Current = 3
	page.Reset()
	if err := sheetPage(d).Render(ctx, &page); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(page.String(), "/c/x/progress/a/tutor") || strings.Contains(page.String(), "Suivant") {
		t.Error("the last part leads to the tutor, and not further")
	}
	// A sheet of one part has no bar.
	one, refs := SplitParts("<p>Rien</p>")
	d = sheetPageData{Node: d.Node, HTML: "<p>Rien</p>", Parts: one, Refs: refs, Current: 1}
	page.Reset()
	if err := sheetPage(d).Render(ctx, &page); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(page.String(), "Parties de la fiche") || !strings.Contains(page.String(), "/progress/a/tutor") {
		t.Error("no bar for one part, and the tutor at once")
	}
}

package web

import (
	"io/fs"
	"strings"
	"testing"
)

func TestMarkdownMath(t *testing.T) {
	for _, c := range []struct {
		in, want, not string
	}{
		{"On a $x^2 = 1$.", "<math", ""},
		{"$$\n\\int_0^1 t \\, dt\n$$", `display="block"`, ""},
		// Still being streamed: the bubble shows something, not nothing.
		{"Soit $\\frac{a}{", "Soit", "<math"},
		{"Ça coûte 5 $ et 6 $.", "5 $ et 6 $", "<math"},
		{"Voici <script>alert(1)</script> et $x$", "<math", "<script>"},
	} {
		got, err := Markdown(c.in)
		if err != nil || !strings.Contains(got, c.want) || (c.not != "" && strings.Contains(got, c.not)) {
			t.Errorf("Markdown(%q) = %q, %v", c.in, got, err)
		}
	}
}

func TestMathText(t *testing.T) {
	got := MathText("Calculer $\\frac{1}{2} + i$ <b>vite</b> pour 5 $ et 6 $")
	if !strings.Contains(got, "<math") || strings.Contains(got, "<b>") || !strings.Contains(got, "pour 5 $ et 6 $") || strings.Contains(got, "<p>") {
		t.Fatal(got)
	}
	if got := MathText("x < 2"); got != "x &lt; 2" {
		t.Fatal(got)
	}
}

func TestMathAssets(t *testing.T) {
	for _, name := range []string{"mathml/temml.css", "mathml/Temml.woff2", "app.js"} {
		if _, err := fs.ReadFile(Assets(), name); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

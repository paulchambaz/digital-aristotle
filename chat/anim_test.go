package chat

import "testing"

func TestSplitAnim(t *testing.T) {
	for _, c := range []struct {
		in, name, rest string
		pending        bool
	}{
		{"<anim=despair>\nBonjour", "despair", "Bonjour", false},
		{"  <anim=\"eureka\"> Oui !", "eureka", "Oui !", false},
		{"Bonjour <anim=x>", "", "Bonjour <anim=x>", false},
		{"<", "", "", true},
		{"<anim", "", "", true},
		{"<anim=desp", "", "", true},
		{"<b>gras</b>", "", "<b>gras</b>", false},
		{"", "", "", false},
	} {
		name, rest, pending := splitAnim(c.in)
		if name != c.name || rest != c.rest || pending != c.pending {
			t.Errorf("splitAnim(%q) = %q, %q, %v; want %q, %q, %v", c.in, name, rest, pending, c.name, c.rest, c.pending)
		}
	}
}

func TestKnown(t *testing.T) {
	a := Agent{Anims: []string{"despair"}}
	if a.known("despair") != "despair" || a.known("eureka") != "" || a.known("") != "" {
		t.Error("known keeps only the listed names")
	}
}

func TestWithoutMarks(t *testing.T) {
	for in, want := range map[string]string{
		"Bien.\n\n[état enregistré]":      "Bien.",
		"Bien.\n\n[état enregistré]\n\nQ": "Bien.\n\n\nQ",
		"Bien.\n\n[état enr":              "Bien.",
		"Un [crochet] ici":                "Un [crochet] ici",
		"Bien.\n\n```\nNœud : Prononciation     total : ░░░░░░░░░░ 3 %\n1. Écriture   ░░░░░  0/5\n5. Accent     █░░░░  1/5  <- en cours\n```\n\nSuite": "Bien.\n\n\nSuite",
		"Bien.\n\n```\nNœud : Pro": "Bien.",
		"Bien.\n\n```\n":           "Bien.",
		"Bien.\n\n```\nNœud : P  total : ░░░░ 3 %\n1. Écri":                      "Bien.",
		"Bien.\n\n    Nœud : P  total : ░░░░ 3 %\n    1. É  ░░░░░  0/5\n\nSuite": "Bien.\n\n\nSuite",
		"```\nrosa, rosae\n```": "```\nrosa, rosae\n```",
		"```\nrosa":             "```\nrosa",
	} {
		if got := withoutMarks(in); got != want {
			t.Errorf("withoutMarks(%q) = %q, want %q", in, got, want)
		}
	}
}

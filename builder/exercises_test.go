package builder

import (
	"cmp"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"digital-aristotle/verify"
)

func copyTree(t *testing.T, from, to string) {
	t.Helper()
	err := filepath.WalkDir(from, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(from, path)
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(to, rel), 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(to, rel), data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
}

// TestBanks: the exercises of a course are verified by the check, each template on several draws.
func TestBanks(t *testing.T) {
	course := t.TempDir()
	copyTree(t, "../testdata/complexes", course)
	if r := Check(course, "typst"); r.Exercises != 6 || !r.Unverified || len(r.Problems) > 0 && !strings.Contains(strings.Join(r.Problems, ""), "typst") {
		t.Fatalf("without verifier: %+v", r)
	}
	v := verify.Checker{Python: verify.Find(cmp.Or(os.Getenv("MATH_PYTHON"), "python3")), Dir: t.TempDir()}
	if err := verify.Install(v.Dir); err != nil {
		t.Fatal(err)
	}
	if ok, why := v.Available(context.Background()); !ok {
		t.Skip("pas de vérificateur : " + why)
	}
	bad := `{"exercices":[{"kind":"value","params":{"a":{"min":2,"max":9}},"data":{"expr":"{a}^2"},"answer":"2*{a}"}]}`
	if err := os.WriteFile(filepath.Join(course, "exercices", "forme-algebrique.json"), []byte(bad), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(course, "exercices", "nulle-part.json"), []byte(`{"exercices":[]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	r := CheckWith(context.Background(), course, "typst", v)
	text := strings.Join(r.Problems, "\n")
	if !strings.Contains(text, "exercices forme-algebrique n° 1") || !strings.Contains(text, "nulle-part") || r.Unverified {
		t.Fatalf("%s", r)
	}
	if strings.Contains(text, "module-argument") || strings.Contains(text, "second-degre") {
		t.Fatalf("right banks refused: %s", text)
	}
	// What passed is not verified again.
	cache, err := os.ReadFile(filepath.Join(course, "exercices", ".verifie"))
	if err != nil || len(strings.Fields(string(cache))) != 4*len(seeds) {
		t.Fatalf("cache %q %v", cache, err)
	}
}

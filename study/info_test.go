package study

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGreeting(t *testing.T) {
	dir := t.TempDir()
	if info, err := LoadInfo(dir); err != nil || info.Greeting != "" {
		t.Fatal(info, err)
	}
	if err := os.WriteFile(filepath.Join(dir, "course.json"), []byte(`{"title":"Italien","greeting":"Ciao !"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if info, err := LoadInfo(dir); err != nil || info.Greeting != "Ciao !" {
		t.Fatal(info, err)
	}
	if info, err := LoadInfo("../testdata/latin"); err != nil || info.Greeting != "Salve !" {
		t.Fatal("the latin greets in latin:", info, err)
	}
}

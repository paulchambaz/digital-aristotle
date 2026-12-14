package web

import (
	"encoding/json"
	"slices"
	"testing"
)

// The catalog is written with `just strings`: it must follow the templates.
func TestCatalogIsCurrent(t *testing.T) {
	want, err := Catalog("..")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	if err := json.Unmarshal(UICatalog, &got); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got, want) {
		t.Fatalf("web/ui-catalog.json is out of date (%d texts, %d in the templates): run `just strings`", len(got), len(want))
	}
	for _, text := range []string{"Examens", "Mes matières", "Changer de mot de passe"} {
		if !slices.Contains(want, text) {
			t.Errorf("%q is not in the catalog", text)
		}
	}
}

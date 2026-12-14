package web

import (
	_ "embed"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// UICatalog is the list of the texts of the site, as a JSON array: what a student may have replaced.
// Run `just strings` to write it again after the templates changed.
//
//go:embed ui-catalog.json
var UICatalog []byte

var (
	inline    = regexp.MustCompile(`>([^<>{}@]+)<`)
	attribute = regexp.MustCompile(`\s(?:title|aria-label|placeholder|alt)="([^"{}]+)"`)
	// A text given to a component: @item(url, "Cartes", "cards"). Capitalised, so that paths and names of icons are left out.
	argument = regexp.MustCompile(`"([A-ZÀ-Ý][^"\\/]{2,})"`)
	skipLine = regexp.MustCompile(`^(//|@|if\b|for\b|switch\b|case\b|default\b|\}|\{\{|package\b|import\b|templ\b|func\b|var\b|const\b|type\b|return\b|<script|<style|<!)`)
)

// Catalog reads the texts written in the templates under root: the text of an element and the
// title, aria-label, placeholder and alt that are not computed. A text with a value in it is not
// one: it cannot be told apart from another by its words.
func Catalog(root string) ([]string, error) {
	seen := map[string]bool{}
	add := func(s string) {
		s = strings.Join(strings.Fields(htmlUnescape(s)), " ")
		if len(s) < 2 || len(s) > 300 || !strings.ContainsAny(s, "aeiouyàâéèêîôùAEIOUY") || strings.ContainsAny(s, "{}$") || strings.HasSuffix(s, "(") || strings.HasPrefix(s, "data-") {
			return
		}
		seen[s] = true
	}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == "node_modules" || d.Name() == "target" || d.Name() == "data" || d.Name() == ".git") {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(path, ".templ") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		inScript, inTempl := false, false
		for _, raw := range strings.Split(string(data), "\n") {
			// Only what is inside a templ is markup: the rest of the file is Go.
			switch {
			case strings.HasPrefix(raw, "templ "):
				inTempl = true
			case strings.HasPrefix(raw, "}") || strings.HasPrefix(raw, "func ") || strings.HasPrefix(raw, "type ") || strings.HasPrefix(raw, "var "):
				inTempl = false
			}
			line := strings.TrimSpace(raw)
			if !inTempl {
				continue
			}
			if strings.HasPrefix(line, "@") {
				for _, m := range argument.FindAllStringSubmatch(line, -1) {
					add(m[1])
				}
				continue
			}
			switch {
			case strings.HasPrefix(line, "<script") || strings.HasPrefix(line, "<style"):
				inScript = !strings.Contains(line, "</")
				continue
			case strings.HasPrefix(line, "</script") || strings.HasPrefix(line, "</style"):
				inScript = false
				continue
			case inScript || line == "" || skipLine.MatchString(line):
				continue
			}
			for _, m := range attribute.FindAllStringSubmatch(line, -1) {
				add(m[1])
			}
			for _, m := range inline.FindAllStringSubmatch(line, -1) {
				add(m[1])
			}
			// A line of plain text inside an element.
			if !strings.ContainsAny(line, "<>=@{}`") && !strings.HasSuffix(line, ",") {
				add(line)
			}
		}
		return nil
	})
	out := make([]string, 0, len(seen))
	for s := range seen {
		out = append(out, s)
	}
	slices.Sort(out)
	return out, err
}

// WriteCatalog writes the catalog of the templates under root to file.
func WriteCatalog(root, file string) (int, error) {
	list, err := Catalog(root)
	if err != nil {
		return 0, err
	}
	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return 0, err
	}
	return len(list), os.WriteFile(file, append(data, '\n'), 0o644)
}

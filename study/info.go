package study

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Info is what a course says of itself.
type Info struct {
	Name  string `json:"-"` // its directory
	Title string `json:"title"`
	Book  string `json:"book"` // author of the source, on the sheets
	// Keyboard is the special characters to offer under the fields where the student types,
	// for the macrons of Latin or the accents of a language the keyboard lacks.
	Keyboard []string `json:"keyboard"`
	// Notes is <course>/consignes.md: what the instructions of Claude say for this
	// course only.
	Notes string `json:"-"`
}

// LoadInfo reads <course>/course.json and consignes.md, both optional.
func LoadInfo(course string) (Info, error) {
	info := Info{Name: filepath.Base(course)}
	read := func(name string) ([]byte, error) {
		data, err := os.ReadFile(filepath.Join(course, name))
		if errors.Is(err, fs.ErrNotExist) {
			err = nil
		}
		return data, err
	}
	data, err := read("course.json")
	if err == nil && data != nil {
		err = json.Unmarshal(data, &info)
	}
	if err != nil {
		return info, fmt.Errorf("course.json: %w", err)
	}
	info.Title = cmp.Or(info.Title, info.Name)
	notes, err := read("consignes.md")
	info.Notes = strings.TrimSpace(string(notes))
	return info, err
}

// About is added to the instructions of every Claude working on the course.
func (i Info) About() string {
	s := fmt.Sprintf("# La matière\n\nTitre : %s", i.Title)
	if i.Book != "" {
		s += "\nLivre : " + i.Book
	}
	if i.Notes != "" {
		s += "\n\n" + i.Notes
	}
	return s
}

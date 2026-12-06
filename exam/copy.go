package exam

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"strings"
	"time"
)

// The copy is one flat image per page of the subject, page-<n>.jpg.

func (s *Service) boxes(id string) ([]Box, error) {
	data, err := os.ReadFile(s.path(id, "boxes.json"))
	if err != nil {
		return nil, err
	}
	var boxes []Box
	return boxes, json.Unmarshal(data, &boxes)
}

// refs are the pages of the subject as printed.
func (s *Service) refs(id string) ([]*image.Gray, error) {
	var out []*image.Gray
	for p := 1; ; p++ {
		img, err := loadFile(s.path(id, fmt.Sprintf("ref-%d.png", p)))
		if errors.Is(err, fs.ErrNotExist) && p > 1 {
			return out, nil
		}
		if err != nil {
			return nil, err
		}
		out = append(out, img)
	}
}

// Page is a page of the subject and whether its copy is in.
type Page struct {
	N     int
	Done  bool
	Boxes int // answers on it
}

// Pages tells how far the copy is.
func (s *Service) Pages(id string) ([]Page, error) {
	refs, err := s.refs(id)
	if err != nil {
		return nil, err
	}
	boxes, err := s.boxes(id)
	if err != nil {
		return nil, err
	}
	pages := make([]Page, len(refs))
	for i := range pages {
		pages[i].N = i + 1
		_, err := os.Stat(s.pageFile(id, i+1))
		pages[i].Done = err == nil
		for _, b := range boxes {
			for _, p := range b.parts() {
				if p.page == i+1 {
					pages[i].Boxes++
				}
			}
		}
	}
	return pages, nil
}

func (s *Service) pageFile(id string, n int) string { return s.path(id, fmt.Sprintf("page-%d.jpg", n)) }

// Add takes a scan or a photo of one sheet, in any order and any way up, and
// returns the page of the subject it is. It stops the clock.
func (s *Service) Add(id string, r io.Reader) (int, error) {
	e, err := s.Get(id)
	if err != nil {
		return 0, err
	}
	if e.Status == Running {
		if err := s.Stop(id); err != nil {
			return 0, err
		}
	} else if e.Status != Stopped {
		return 0, refuse("l'examen n'attend pas de copie")
	}
	img, err := load(r)
	if err != nil {
		return 0, refuse("%v", err)
	}
	flat, err := rectify(img)
	if err != nil {
		return 0, refuse("%v", err)
	}
	refs, err := s.refs(id)
	if err != nil {
		return 0, err
	}
	n := matchPage(flat, refs) + 1
	return n, saveJPEG(s.pageFile(id, n), flat)
}

// CanScan reports whether scanimage is there.
func (s *Service) CanScan() bool {
	_, err := exec.LookPath(s.Scanner)
	return err == nil
}

// Scan takes the sheet on the glass of the network scanner.
func (s *Service) Scan(ctx context.Context, id string) (int, error) {
	// The clock stops when the student asks, not when the scanner is done.
	if e, err := s.Get(id); err != nil {
		return 0, err
	} else if e.Status == Running {
		if err := s.Stop(id); err != nil {
			return 0, err
		}
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	run := func(args ...string) ([]byte, error) {
		cmd := exec.CommandContext(ctx, s.Scanner, args...)
		var stderr strings.Builder
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err != nil {
			return nil, refuse("scanner : %v %s", err, strings.TrimSpace(stderr.String()))
		}
		return out, nil
	}
	list, err := run("-f", "%d%n")
	if err != nil {
		return 0, err
	}
	device := ""
	for _, d := range strings.Fields(string(list)) {
		if l := strings.ToLower(d); strings.Contains(l, "escl") || strings.Contains(l, "brother") {
			device = d
			break
		}
	}
	if device == "" {
		return 0, refuse("aucun scanner réseau trouvé")
	}
	file := s.path(id, "scan.jpg")
	defer os.Remove(file)
	if _, err := run("-d", device, "--format=jpeg", "--mode", "Gray", "--resolution", "200", "-x", "215.9", "-y", "296.9", "-o", file); err != nil {
		return 0, err
	}
	f, err := os.Open(file)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	return s.Add(id, f)
}

package study

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

var (
	heading   = regexp.MustCompile(`^(=+) `)
	paragraph = regexp.MustCompile(`^#sect\((\d+)\)`)
	nonWord   = regexp.MustCompile(`[^a-z0-9 ]+`)
)

// fold lowercases and drops accents and punctuation.
func fold(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		return r
	}, norm.NFKD.String(s))
	return strings.TrimSpace(nonWord.ReplaceAllString(strings.ToLower(s), " "))
}

// Source returns the part of the book in <course>/cours that spec designates:
// "chapter:a-b" for numbered paragraphs, "chapter#title" for the sections whose
// heading contains title, several of them separated by ";".
func Source(course, spec string) (string, error) {
	if strings.Contains(spec, ";") {
		var parts []string
		for _, one := range strings.Split(spec, ";") {
			text, err := Source(course, strings.TrimSpace(one))
			if err != nil {
				return "", err
			}
			parts = append(parts, text)
		}
		return strings.Join(parts, "\n\n"), nil
	}
	if chapter, title, ok := strings.Cut(spec, "#"); ok && !strings.Contains(chapter, ":") {
		lines, err := chapterLines(course, chapter)
		if err != nil {
			return "", err
		}
		return sections(lines, title)
	}
	chapter, span, ok := strings.Cut(spec, ":")
	from, to, ok2 := strings.Cut(span, "-")
	a, errA := strconv.Atoi(from)
	b, errB := strconv.Atoi(to)
	if !ok || !ok2 || errA != nil || errB != nil {
		return "", fmt.Errorf("bad source %q", spec)
	}
	lines, err := chapterLines(course, chapter)
	if err != nil {
		return "", err
	}
	return paragraphs(lines, a, b)
}

// preamble returns the definitions a chapter makes before its text, which its
// passages may use.
func preamble(course, spec string) (string, error) {
	var out []string
	seen := map[string]bool{}
	for _, one := range strings.Split(spec, ";") {
		one = strings.TrimSpace(one)
		chapter := one[:max(0, strings.IndexAny(one, ":#"))]
		if seen[chapter] {
			continue
		}
		seen[chapter] = true
		lines, err := chapterLines(course, chapter)
		if err != nil {
			return "", err
		}
		defining := false
		for _, l := range lines {
			if paragraph.MatchString(l) || heading.MatchString(l) {
				break
			}
			defining = defining || strings.HasPrefix(l, "#let ")
			if defining {
				out = append(out, l)
			}
		}
	}
	return strings.Join(out, "\n"), nil
}

func chapterLines(course, chapter string) ([]string, error) {
	dir := filepath.Join(course, "cours")
	entries, err := os.ReadDir(dir) // sorted
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		name := e.Name()
		if chapter != "" && strings.HasPrefix(name, chapter) && (strings.HasSuffix(name, ".typ") || strings.HasSuffix(name, ".md")) {
			data, err := os.ReadFile(filepath.Join(dir, name))
			if err != nil {
				return nil, err
			}
			return slices.DeleteFunc(strings.Split(string(data), "\n"), func(l string) bool { return strings.HasPrefix(l, "#import") }), nil
		}
	}
	return nil, fmt.Errorf("unknown chapter %q", chapter)
}

func sections(lines []string, title string) (string, error) {
	want := fold(title)
	var out []string
	for i, l := range lines {
		m := heading.FindStringSubmatch(l)
		if m == nil || len(m[1]) < 2 || !strings.Contains(fold(l), want) {
			continue
		}
		end := i + 1
		for end < len(lines) {
			if next := heading.FindStringSubmatch(lines[end]); next != nil && len(next[1]) <= len(m[1]) {
				break
			}
			end++
		}
		out = append(out, lines[i:end]...)
	}
	if out == nil {
		return "", fmt.Errorf("no heading %q", title)
	}
	return strings.TrimSpace(strings.Join(out, "\n")), nil
}

func paragraphs(lines []string, a, b int) (string, error) {
	start, end := -1, len(lines)
	for i, l := range lines {
		m := paragraph.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		n, _ := strconv.Atoi(m[1])
		if n == a {
			start = i
		}
		if n > b {
			end = min(end, i)
		}
	}
	if start < 0 {
		return "", errors.New("no §" + strconv.Itoa(a))
	}
	// Keep the headings just before the first paragraph.
	for start > 0 && (strings.HasPrefix(lines[start-1], "=") ||
		strings.TrimSpace(lines[start-1]) == "" && start > 1 && strings.HasPrefix(lines[start-2], "=")) {
		start--
	}
	return strings.TrimSpace(strings.Join(lines[start:max(start, end)], "\n")), nil
}

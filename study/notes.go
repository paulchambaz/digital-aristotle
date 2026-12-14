package study

import (
	"regexp"
	"strings"
)

// TutorNotes are the notes the tutor keeps on a lesson, cut by their headings, for the student to read:
// what to correct, what is acquired, what comes next. What the tutor keeps for itself is left out.
type TutorNotes struct {
	Wrong []string // wrong ideas, and gaps noted
	Seen  []string // what was covered
	Next  string   // what the next session is about
	Raw   string   // the notes as written, when they have none of the headings
}

// Empty tells that there is nothing to show.
func (n TutorNotes) Empty() bool {
	return len(n.Wrong) == 0 && len(n.Seen) == 0 && n.Next == "" && n.Raw == ""
}

var (
	noteHeading = regexp.MustCompile(`(?m)^\s{0,3}#{1,6}\s*(.+?)\s*#*\s*$`)
	noteDate    = regexp.MustCompile(`\(?(\d{4})-(\d{2})-(\d{2})\)?`)
	noteBullet  = regexp.MustCompile(`^\s*[-*•]\s+`)
	noteSplit   = regexp.MustCompile(`\s*;\s+`)
)

// frenchDates turns 2026-12-06 into 06/12, with or without the brackets around it.
func frenchDates(s string) string {
	return noteDate.ReplaceAllStringFunc(s, func(d string) string {
		m := noteDate.FindStringSubmatch(d)
		out := m[3] + "/" + m[2]
		if strings.HasPrefix(d, "(") {
			return "(" + out + ")"
		}
		return out
	})
}

// points cuts a section into short lines: its bullets, else its sentences separated by « ; ».
func points(text string) []string {
	var out []string
	for _, line := range strings.Split(strings.TrimSpace(text), "\n") {
		line = strings.TrimSpace(noteBullet.ReplaceAllString(line, ""))
		if line == "" {
			continue
		}
		for _, part := range noteSplit.Split(line, -1) {
			if part = strings.TrimSpace(part); part != "" {
				out = append(out, frenchDates(part))
			}
		}
	}
	return out
}

var (
	gapMark = regexp.MustCompile(`(?i)\blacune\s*:`)
	gapDate = regexp.MustCompile(`\(\d{4}-\d{2}-\d{2}\)`)
)

// noteGaps are the gaps written down as « lacune : … (date) », several on a line or one to a line. A gap
// ends with its date; without one, at the next « ; » or the end of the line.
func noteGaps(body string) []string {
	var out []string
	chunks := gapMark.Split(body, -1)
	for _, chunk := range chunks[1:] {
		end := len(chunk)
		if at := gapDate.FindStringIndex(chunk); at != nil {
			end = at[1]
		} else if i := strings.IndexAny(chunk, ";\n"); i >= 0 {
			end = i
		}
		if gap := strings.TrimSpace(chunk[:end]); gap != "" {
			out = append(out, frenchDates(gap))
		}
	}
	return out
}

// ParseNotes cuts the notes of the tutor at their headings: « Idées fausses » and the gaps of « En
// attente » are to correct, « Vu » is acquired, « Prochaine étape » is next. « En attente » is the
// tutor's own; only its lines that start with « lacune » are shown. Notes with none of these headings
// are kept as they are.
func ParseNotes(md string) TutorNotes {
	md = strings.TrimSpace(md)
	var n TutorNotes
	at := noteHeading.FindAllStringSubmatchIndex(md, -1)
	if len(at) == 0 {
		n.Raw = md
		return n
	}
	known := false
	for i, m := range at {
		end := len(md)
		if i+1 < len(at) {
			end = at[i+1][0]
		}
		title := strings.ToLower(md[m[2]:m[3]])
		body := md[m[1]:end]
		switch {
		case strings.Contains(title, "fausse"):
			n.Wrong, known = append(n.Wrong, points(body)...), true
		case strings.HasPrefix(title, "vu"):
			n.Seen, known = append(n.Seen, points(body)...), true
		case strings.Contains(title, "attente"):
			known = true
			n.Wrong = append(n.Wrong, noteGaps(body)...)
		case strings.Contains(title, "prochaine"):
			n.Next, known = strings.Join(points(body), " "), true
		}
	}
	if !known {
		n.Raw = md
	}
	return n
}

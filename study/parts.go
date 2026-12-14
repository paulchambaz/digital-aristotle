package study

import (
	"html"
	"regexp"
	"strings"
)

// Part is one part of a sheet: a level 2 heading and what follows it, up to the next one.
type Part struct {
	Title string
	HTML  string
}

var (
	partHeading = regexp.MustCompile(`(?s)<h2[^>]*>(.*?)</h2>`)
	partMarkup  = regexp.MustCompile(`<[^>]+>`)
)

// SplitParts cuts the HTML of a sheet at its level 2 headings. What comes before the first one stays
// with it. The hidden paragraphs of the book that close the page (see annotate) are returned apart,
// for every page to carry, as the references of any part may be in them. A sheet with no heading is
// one part, with no title.
func SplitParts(page string) (parts []Part, refs string) {
	if i := strings.Index(page, `<aside class="refs"`); i >= 0 {
		page, refs = page[:i], page[i:]
	}
	at := partHeading.FindAllStringSubmatchIndex(page, -1)
	if len(at) == 0 {
		return []Part{{HTML: page}}, refs
	}
	for i, m := range at {
		start, end := m[0], len(page)
		if i == 0 {
			start = 0
		}
		if i+1 < len(at) {
			end = at[i+1][0]
		}
		title := html.UnescapeString(strings.TrimSpace(partMarkup.ReplaceAllString(page[m[2]:m[3]], "")))
		parts = append(parts, Part{Title: title, HTML: page[start:end]})
	}
	return parts, refs
}

// clampPart is the part asked for, counted from 1; a number out of range is the nearest part.
func clampPart(n, parts int) int { return min(max(n, 1), max(parts, 1)) }

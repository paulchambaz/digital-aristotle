package study

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
)

var (
	sectSpan   = regexp.MustCompile(`<span class="sect">§ (\d+)</span>`)
	refSection = regexp.MustCompile(`(?s)<section data-ref="(\d+)">(.*?)</section>`)
	bookFile   = regexp.MustCompile(`^(\d+)-.*\.typ$`)
	bookRefs   sync.Map
)

func refKey(course string, n int) string { return course + "#" + strconv.Itoa(n) }

// annotate makes each reference to a paragraph of the book a link to its text: the
// paragraphs go at the end, hidden, for the page to show on hover.
func (p *Progress) annotate(ctx context.Context, html string) string {
	var nums []int
	for _, m := range sectSpan.FindAllStringSubmatch(html, -1) {
		n, _ := strconv.Atoi(m[1])
		if !slices.Contains(nums, n) {
			nums = append(nums, n)
		}
	}
	if len(nums) == 0 {
		return html
	}
	var missing []int
	for _, n := range nums {
		if _, ok := bookRefs.Load(refKey(p.Course, n)); !ok {
			missing = append(missing, n)
		}
	}
	if len(missing) > 0 {
		if err := p.loadRefs(ctx, missing); err != nil {
			slog.Warn(fmt.Sprintf("study: book paragraphs: %v", err))
		}
	}
	var tips strings.Builder
	have := map[int]bool{}
	for _, n := range nums {
		if text, ok := bookRefs.Load(refKey(p.Course, n)); ok && text.(string) != "" {
			have[n] = true
			fmt.Fprintf(&tips, `<div data-ref="%d"><p class="eyebrow">§ %d du livre</p>%s</div>`, n, n, text)
		}
	}
	html = sectSpan.ReplaceAllStringFunc(html, func(s string) string {
		n, _ := strconv.Atoi(sectSpan.FindStringSubmatch(s)[1])
		if !have[n] {
			return s
		}
		return fmt.Sprintf(`<span class="sect" data-ref="%d" tabindex="0">§ %d</span>`, n, n)
	})
	return html + `<aside class="refs" hidden>` + tips.String() + `</aside>`
}

// loadRefs compiles the paragraphs of the book that are not known yet, one document per chapter.
func (p *Progress) loadRefs(ctx context.Context, nums []int) error {
	dir := filepath.Join(p.Course, "cours")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	want := map[int]bool{}
	for _, n := range nums {
		want[n] = true
	}
	for _, e := range entries {
		m := bookFile.FindStringSubmatch(e.Name())
		if m == nil {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return err
		}
		lines := strings.Split(string(data), "\n")
		found := map[int]string{}
		for i, l := range lines {
			sm := paragraph.FindStringSubmatch(l)
			if sm == nil {
				continue
			}
			n, _ := strconv.Atoi(sm[1])
			if !want[n] {
				continue
			}
			end := i + 1
			for end < len(lines) && !paragraph.MatchString(lines[end]) && !heading.MatchString(lines[end]) {
				end++
			}
			found[n] = strings.TrimSpace(strings.TrimPrefix(strings.Join(lines[i:end], "\n"), sm[0]))
		}
		if len(found) == 0 {
			continue
		}
		defs, err := preamble(p.Course, m[1]+":0-0")
		if err != nil {
			return err
		}
		var src strings.Builder
		src.WriteString(templateImport + "\n" + defs + "\n")
		for n, text := range found {
			fmt.Fprintf(&src, "#html.elem(\"section\", attrs: (data-ref: \"%d\"))[\n%s\n]\n", n, text)
		}
		out, _, err := p.compile(ctx, "", src.String(), "html")
		if err != nil {
			return err
		}
		for _, s := range refSection.FindAllStringSubmatch(body(out), -1) {
			n, _ := strconv.Atoi(s[1])
			bookRefs.Store(refKey(p.Course, n), strings.TrimSpace(s[2]))
			delete(want, n)
		}
	}
	for n := range want {
		bookRefs.Store(refKey(p.Course, n), "")
	}
	return nil
}

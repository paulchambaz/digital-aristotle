package study

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// A sheet is the short course note of a node, <course>/cours/<node>.typ. A node
// without one shows its passage of the book.

const templateImport = `#import "/typ/template.typ": *`

func (p *Progress) sheetFile(node string) string {
	return filepath.Join(p.Course, "cours", node+".typ")
}

// HasSheet reports whether the sheet of a node is written.
func (p *Progress) HasSheet(node string) (bool, error) {
	_, err := os.Stat(p.sheetFile(node))
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

// document is what to compile for a node: its sheet, else its passage. It
// returns either a file relative to the course or a source.
func (p *Progress) document(id string) (file, source string, err error) {
	n, ok := p.Graph.Node(id)
	if !ok {
		return "", "", refuse("%q is not a node of the graph", id)
	}
	written, err := p.HasSheet(id)
	if err != nil || written {
		return filepath.Join("cours", id+".typ"), "", err
	}
	passage, err := Source(p.Course, n.Source)
	if err != nil {
		return "", "", err
	}
	definitions, err := preamble(p.Course, n.Source)
	if err != nil {
		return "", "", err
	}
	info, err := LoadInfo(p.Course)
	if err != nil {
		return "", "", err
	}
	// Go quoting is valid typst for the titles and sources of a graph.
	return "", fmt.Sprintf("%s\n%s\n#show: report.with(title: [#%q], course: [#%q], university: [#%q], reference: [#%q])\n\n%s\n",
		templateImport, definitions, n.Title, info.Title, info.Book, n.Source, passage), nil
}

// compile runs typst in the course directory, on file or else on source read
// from stdin. warnings is what typst reports on success.
func (p *Progress) compile(ctx context.Context, file, source, format string) (out []byte, warnings string, err error) {
	args := []string{"compile", "--root", ".", "--format", format}
	if format == "html" {
		args = append(args, "--features", "html", "--input", "html=1")
	}
	if file == "" {
		file = "-"
	}
	return p.Run(ctx, source, append(args, file, "-")...)
}

// Run runs typst in the course directory, source on stdin.
func (p *Progress) Run(ctx context.Context, source string, args ...string) (out []byte, warnings string, err error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, p.Typst, args...)
	cmd.Dir = p.Course
	cmd.Stdin = strings.NewReader(source)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return nil, "", fmt.Errorf("typst: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return stdout.Bytes(), stderr.String(), nil
}

// body keeps what is inside <body>, and the stylesheets of the head when there is mathematics:
// typst writes the rules of its MathML there (alignments, cases, matrices).
func body(html []byte) string {
	head, rest, _ := strings.Cut(string(html), "<body>")
	inside, _, _ := strings.Cut(rest, "</body>")
	if !strings.Contains(inside, "<math") {
		return inside
	}
	var styles strings.Builder
	for {
		_, after, ok := strings.Cut(head, "<style>")
		if !ok {
			break
		}
		css, tail, _ := strings.Cut(after, "</style>")
		styles.WriteString("<style>" + css + "</style>")
		head = tail
	}
	return styles.String() + inside
}

// Sheet renders the sheet or passage of a node as HTML.
func (p *Progress) Sheet(ctx context.Context, id string) (string, error) {
	file, source, err := p.document(id)
	if err != nil {
		return "", err
	}
	out, _, err := p.compile(ctx, file, source, "html")
	if err != nil {
		return "", err
	}
	return p.annotate(ctx, body(out)), nil
}

// SheetPDF renders it as PDF.
func (p *Progress) SheetPDF(ctx context.Context, id string) ([]byte, error) {
	file, source, err := p.document(id)
	if err != nil {
		return nil, err
	}
	out, _, err := p.compile(ctx, file, source, "pdf")
	return out, err
}

// What a written document has no use for, and could read files or put scripts in the page.
var forbidden = regexp.MustCompile(`html\.|#include\b|\b(read|image|include|plugin|eval|csv|json|yaml|toml|xml|cbor)\(|@preview|@local|(?i:javascript:)`)

var imports = regexp.MustCompile(`\bimport\b`) // not "importante"

// CheckSource reports what no typst source written by Claude may do: it may
// only import the template.
func CheckSource(text string) (problems []string) {
	if found := forbidden.FindString(text); found != "" {
		problems = append(problems, "interdit : "+found)
	}
	if len(imports.FindAllString(text, -1)) != 1 || !strings.Contains(text, templateImport) {
		problems = append(problems, "le template doit être importé, et lui seul : "+templateImport)
	}
	return problems
}

// CheckSheet compiles a drafted sheet and reports what is wrong with it.
func (p *Progress) CheckSheet(ctx context.Context, text string) (html string, problems []string) {
	problems = CheckSource(text)
	if !strings.Contains(text, "#show: report.with(") {
		problems = append(problems, "il manque #show: report.with(…)")
	}
	if problems != nil {
		return "", problems // not compiled
	}
	out, warnings, err := p.compile(ctx, "", text, "html")
	if err != nil {
		return "", []string{err.Error()}
	}
	for _, line := range lost(warnings) {
		problems = append(problems, "contenu perdu à l'affichage : "+line)
	}
	return body(out), problems
}

// Spacing and page setup have no meaning in HTML; anything else typst ignores is
// lost text.
var layoutOnly = regexp.MustCompile(`\b(page set rule|v|h) was ignored`)

func lost(warnings string) (lines []string) {
	for _, line := range strings.Split(warnings, "\n") {
		if strings.Contains(line, "was ignored") && !layoutOnly.MatchString(line) {
			lines = append(lines, line)
		}
	}
	return lines
}

package study

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"digital-aristotle/claude"
)

// Asker runs one turn of Claude.
type Asker interface {
	Ask(ctx context.Context, req claude.Request, onText func(string)) (claude.Reply, error)
}

// Card is a card of a draft.
type Card struct{ Concept, Reference string }

const maxConcept = 110 // characters

var boldWord = regexp.MustCompile(`\*\*.+?\*\*`)

// CheckDeck parses a deck as flash does and reports what is wrong with it.
func CheckDeck(text string) (cards []Card, problems []string) {
	seen := map[string]bool{}
	var block []string
	flush := func() {
		switch {
		case len(block) == 1:
			problems = append(problems, "bloc d'une seule ligne, il serait ignoré : "+block[0])
		case len(block) > 1:
			c := Card{strings.TrimSpace(block[0]), strings.TrimSpace(strings.Join(block[1:], "\n"))}
			cards = append(cards, c)
			if seen[strings.ToLower(c.Concept)] {
				problems = append(problems, "question en double : "+c.Concept)
			}
			seen[strings.ToLower(c.Concept)] = true
			if !boldWord.MatchString(c.Reference) {
				problems = append(problems, "réponse sans mot-clé en gras : "+c.Concept)
			}
			if utf8.RuneCountInString(c.Concept) > maxConcept {
				problems = append(problems, "question trop longue : "+c.Concept)
			}
		}
		block = nil
	}
	for _, line := range strings.Split(text, "\n") {
		if strings.TrimSpace(line) == "" {
			flush()
		} else {
			block = append(block, line)
		}
	}
	flush()
	if len(cards) == 0 {
		problems = append(problems, "aucune carte")
	}
	return cards, problems
}

// Kind is what a Writer writes.
type Kind string

const (
	DeckKind  Kind = "deck"
	SheetKind Kind = "sheet"
)

// Writer has a Claude write the decks and sheets that are missing. What it
// writes is a draft: nothing counts before it is approved.
type Writer struct {
	progress *Progress
	claude   Asker
	systems  map[Kind]string // instructions of the authors
	dir      string          // working directory of claude
	drafts   string

	mu   sync.Mutex
	jobs map[string]*Job // by draft file
	wait sync.WaitGroup
}

// Job is the last request made for a node.
type Job struct {
	Running bool
	Error   string
}

// NewWriter keeps its drafts in drafts.
func NewWriter(p *Progress, c Asker, deckAuthor, sheetAuthor, dir, drafts string) *Writer {
	return &Writer{progress: p, claude: c, systems: map[Kind]string{DeckKind: deckAuthor, SheetKind: sheetAuthor},
		dir: dir, drafts: drafts, jobs: map[string]*Job{}}
}

func (w *Writer) draftFile(kind Kind, node string) string {
	if kind == SheetKind {
		return filepath.Join(w.drafts, node+".typ")
	}
	return filepath.Join(w.drafts, node+".md")
}

// target is the file of the course an approved draft becomes.
func (w *Writer) target(kind Kind, node string) string {
	if kind == SheetKind {
		return w.progress.sheetFile(node)
	}
	return filepath.Join(w.progress.Course, "decks", node+".md")
}

// Draft returns the draft of a node, empty if there is none, and its last job.
func (w *Writer) Draft(kind Kind, node string) (string, Job, error) {
	if _, ok := w.progress.Graph.Node(node); !ok {
		return "", Job{}, refuse("%q is not a node of the graph", node)
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	file := w.draftFile(kind, node)
	var job Job
	if j := w.jobs[file]; j != nil {
		job = *j
	}
	data, err := os.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) {
		err = nil
	}
	return string(data), job, err
}

// prompt asks for the deck or the sheet of a node.
func (w *Writer) prompt(kind Kind, n Node) (string, error) {
	source, err := Source(w.progress.Course, n.Source)
	if err != nil {
		return "", err
	}
	what := "le deck"
	if kind == SheetKind {
		what = "la fiche"
	}
	return fmt.Sprintf("Écris %s du nœud « %s » (%s).\n\nPassage du livre (typst), seule source autorisée :\n\n<passage>\n%s\n</passage>",
		what, n.Title, n.Source, source), nil
}

// Start writes the deck or sheet of a node in the background. A remark asks to
// correct the current draft, in the same conversation.
func (w *Writer) Start(kind Kind, node, remark string) error {
	n, ok := w.progress.Graph.Node(node)
	if !ok {
		return refuse("%q is not a node of the graph", node)
	}
	if _, err := os.Stat(w.target(kind, node)); !errors.Is(err, fs.ErrNotExist) {
		return errors.Join(refuse("node %q already has a %s", node, kind), err)
	}
	prompt, err := w.prompt(kind, n)
	if err != nil {
		return err
	}
	draft, _, err := w.Draft(kind, node)
	if err != nil {
		return err
	}
	file := w.draftFile(kind, node)
	req := claude.Request{Dir: w.dir, System: w.systems[kind], Prompt: prompt}
	if remark = strings.TrimSpace(remark); remark != "" && draft != "" {
		if session, err := os.ReadFile(file + ".session"); err == nil {
			req.SessionID = string(session)
		}
		req.Prompt += fmt.Sprintf("\n\nBrouillon actuel :\n\n<brouillon>\n%s\n</brouillon>\n\nCorrige-le selon cette remarque et rends-le en entier : %s", draft, remark)
	}

	w.mu.Lock()
	defer w.mu.Unlock()
	if j := w.jobs[file]; j != nil && j.Running {
		return nil
	}
	w.jobs[file] = &Job{Running: true}
	w.wait.Go(func() {
		err := w.run(file, req)
		w.mu.Lock()
		defer w.mu.Unlock()
		w.jobs[file] = &Job{}
		if err != nil {
			w.jobs[file].Error = claude.Text(err, err.Error())
		}
	})
	return nil
}

func (w *Writer) run(file string, req claude.Request) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	reply, err := w.claude.Ask(ctx, req, func(string) {})
	if err != nil {
		return err
	}
	if err := os.MkdirAll(w.drafts, 0o700); err != nil {
		return err
	}
	if err := os.WriteFile(file+".session", []byte(reply.SessionID), 0o600); err != nil {
		return err
	}
	return os.WriteFile(file, []byte(unfence(reply.Text)+"\n"), 0o600)
}

// unfence removes a code block around the whole answer.
func unfence(s string) string {
	s = strings.TrimSpace(s)
	if rest, ok := strings.CutPrefix(s, "```"); ok {
		_, rest, _ = strings.Cut(rest, "\n")
		s = strings.TrimSpace(strings.TrimSuffix(rest, "```"))
	}
	return s
}

// Approve makes the draft the deck or sheet of the node.
func (w *Writer) Approve(kind Kind, node string) error {
	draft, job, err := w.Draft(kind, node)
	if err != nil {
		return err
	}
	var problems []string
	switch {
	case job.Running || draft == "":
		problems = []string{"no draft"}
	case kind == SheetKind:
		_, problems = w.progress.CheckSheet(context.Background(), draft)
	default:
		_, problems = CheckDeck(draft)
	}
	if len(problems) > 0 {
		return refuse("the draft of %q is not ready: %s", node, strings.Join(problems, "; "))
	}
	file := w.target(kind, node)
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(file, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644) // never over an existing file
	if err != nil {
		return err
	}
	_, err = f.WriteString(draft)
	if err := errors.Join(err, f.Close()); err != nil {
		return err
	}
	return w.Discard(kind, node)
}

// Discard throws the draft away.
func (w *Writer) Discard(kind Kind, node string) error {
	if _, job, err := w.Draft(kind, node); err != nil || job.Running {
		return errors.Join(err, refuse("the draft of %q is being written", node))
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	file := w.draftFile(kind, node)
	delete(w.jobs, file)
	for _, f := range []string{file, file + ".session"} {
		if err := os.Remove(f); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	return nil
}

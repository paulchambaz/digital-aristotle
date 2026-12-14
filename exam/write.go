package exam

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"os"
	"slices"
	"strings"
	"time"

	"digital-aristotle/claude"
	"digital-aristotle/study"
)

const attempts = 2 // the second one is told what was wrong

// Create asks for a subject on the nodes, of the given kind if it is the
// proposed final, and returns its id. The writing goes on in the background.
func (s *Service) Create(p Plan) (string, error) {
	if len(p.Nodes) == 0 || p.Minutes <= 0 || p.Total <= 0 {
		return "", refuse("choisis au moins une leçon")
	}
	for _, id := range p.Nodes {
		v, err := s.progress.Show(id)
		if err != nil {
			return "", err
		}
		if !v.State.Studied() {
			return "", refuse("la leçon %q n'a jamais été travaillée", id)
		}
	}
	if len(p.Nodes) > bigEvery {
		return "", refuse("%d leçons au plus par examen", bigEvery)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if current, err := s.Current(); err != nil || current != nil {
		return "", errors.Join(err, refuse("un examen est déjà en attente"))
	}
	prompt, err := s.prompt(p)
	if err != nil {
		return "", err
	}
	now := s.now()
	e := Exam{ID: newID(now), Plan: p, Status: Writing, Created: now.UTC()}
	if _, err := s.Get(e.ID); !errors.Is(err, errUnknown) {
		return "", errors.Join(err, refuse("réessaie dans une seconde"))
	}
	if err := s.store.put(e); err != nil {
		return "", err
	}
	s.wait.Go(func() { s.write(e.ID, p, prompt) })
	return e.ID, nil
}

func (s *Service) prompt(p Plan) (string, error) {
	var b strings.Builder
	fmt.Fprintf(&b, "Écris un examen %s : duree: \"%d min\", total: %d, noeuds: %q.\n", string(p.Kind), p.Minutes, p.Total, strings.Join(p.Nodes, ", "))
	all, err := s.store.all()
	if err != nil {
		return "", err
	}
	scores := last(all)
	for _, id := range p.Nodes {
		v, err := s.progress.Show(id)
		if err != nil {
			return "", err
		}
		source, err := study.Source(s.progress.Course, v.Node.Source)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(&b, "\n## Nœud %s : %s\n\n", id, v.Node.Title)
		for _, k := range v.State.Skills {
			fmt.Fprintf(&b, "- %s : %d/5\n", k.Name, k.Level)
		}
		if score, ok := scores[id]; ok {
			fmt.Fprintf(&b, "Dernier examen : %d %%.\n", score.Percent())
		}
		if v.State.Notes != "" {
			fmt.Fprintf(&b, "Notes du tuteur :\n%s\n", v.State.Notes)
		}
		fmt.Fprintf(&b, "\n<passage>\n%s\n</passage>\n", source)
	}
	words, err := s.known()
	if err != nil {
		return "", err
	}
	b.WriteString("\n## Vocabulaire connu\n\n")
	if len(words) == 0 {
		b.WriteString("Aucun : donne tous les mots dans les énoncés.\n")
	} else {
		b.WriteString(strings.Join(words, "\n"))
	}
	return b.String(), nil
}

func (s *Service) write(id string, p Plan, prompt string) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Minute)
	defer cancel()
	err := func() error {
		req := claude.Request{Dir: s.work, System: s.author, Prompt: prompt}
		var problems []string
		for range attempts {
			reply, err := s.claude.Ask(ctx, req, func(string) {})
			if err != nil {
				return err
			}
			if problems = s.build(ctx, id, p, unfence(reply.Text)); problems == nil {
				return nil
			}
			req.SessionID = reply.SessionID
			req.Prompt = "Le fichier est refusé :\n- " + strings.Join(problems, "\n- ") + "\nCorrige et rends le fichier en entier."
		}
		// The problems may quote the correction: they stay in the log.
		slog.Warn(fmt.Sprintf("exam %s: refused: %s", id, strings.Join(problems, "; ")))
		return errors.New("le sujet écrit ne respectait pas les règles (détail dans le journal du serveur)")
	}()
	if _, uerr := s.update(id, []Status{Writing}, func(e *Exam) error {
		e.Status = Ready
		if err != nil {
			e.Status, e.Error = Failed, claude.Text(err, err.Error())
		}
		return nil
	}); uerr != nil {
		slog.Warn(fmt.Sprintf("exam %s: %v", id, uerr))
	}
}

func unfence(s string) string {
	s = strings.TrimSpace(s)
	if rest, ok := strings.CutPrefix(s, "```"); ok {
		_, rest, _ = strings.Cut(rest, "\n")
		s = strings.TrimSpace(strings.TrimSuffix(rest, "```"))
	}
	return s + "\n"
}

// build checks a source and, if it is sound, writes the files of the exam.
func (s *Service) build(ctx context.Context, id string, p Plan, source string) []string {
	problems := study.CheckSource(source)
	if !strings.Contains(source, "#show: examen.with(") {
		problems = append(problems, "il manque #show: examen.with(…)")
	}
	for _, want := range []string{fmt.Sprintf(`duree: "%d min"`, p.Minutes), fmt.Sprintf("total: %d", p.Total)} {
		if !strings.Contains(source, want) {
			problems = append(problems, "il manque "+want)
		}
	}
	if problems != nil {
		return problems // not compiled
	}
	out, _, err := s.progress.Run(ctx, source, "query", "--root", ".", "-", "<answer-box>", "--field", "value")
	if err != nil {
		return []string{err.Error()}
	}
	var boxes []Box
	if err := json.Unmarshal(out, &boxes); err != nil {
		return []string{"cadres de réponse illisibles : " + err.Error()}
	}
	total := 0.0
	covered := map[string]bool{}
	for i, b := range boxes {
		total += b.Points
		covered[b.Node] = true
		if !slices.Contains(p.Nodes, b.Node) {
			problems = append(problems, fmt.Sprintf("question %d : nœud %q non demandé", i+1, b.Node))
		}
		if b.Points <= 0 {
			problems = append(problems, fmt.Sprintf("question %d sans points", i+1))
		}
	}
	if math.Abs(total-float64(p.Total)) > 0.001 {
		problems = append(problems, fmt.Sprintf("les questions font %g points, pas %d", total, p.Total))
	}
	for _, n := range p.Nodes {
		if !covered[n] {
			problems = append(problems, "aucune question sur le nœud "+n)
		}
	}
	if problems != nil {
		return problems
	}

	if err := os.MkdirAll(s.path(id), 0o700); err != nil {
		return []string{err.Error()}
	}
	data, err := json.Marshal(boxes)
	if err != nil {
		return []string{err.Error()}
	}
	if err := errors.Join(
		os.WriteFile(s.path(id, "subject.typ"), []byte(source), 0o600),
		os.WriteFile(s.path(id, "boxes.json"), data, 0o600),
	); err != nil {
		return []string{err.Error()}
	}
	compile := func(file, format string, extra ...string) error {
		args := append([]string{"compile", "--root", ".", "--format", format}, extra...)
		_, _, err := s.progress.Run(ctx, source, append(args, "-", s.path(id, file))...)
		return err
	}
	// ref-1.png, ref-2.png… are what scans are matched against.
	if err := errors.Join(
		compile("subject.pdf", "pdf"),
		compile("correction.pdf", "pdf", "--input", "corrige=true"),
		compile("ref-{p}.png", "png", "--ppi", "60"),
	); err != nil {
		return []string{err.Error()}
	}
	return nil
}

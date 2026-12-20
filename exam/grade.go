package exam

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"strings"
	"time"

	"digital-aristotle/claude"
	"digital-aristotle/verify"
)

// Grade has the copy graded in the background. blank accepts that the pages not
// sent count as left empty.
func (s *Service) Grade(id string, blank bool) error {
	pages, err := s.Pages(id)
	if err != nil {
		return err
	}
	for _, p := range pages {
		if p.Boxes > 0 && !p.Done && !blank {
			return refuse("la page %d manque", p.N)
		}
	}
	e, err := s.update(id, []Status{Stopped}, func(e *Exam) error {
		e.Status, e.Error = Grading, ""
		return nil
	})
	if err != nil {
		return err
	}
	s.wait.Go(func() {
		err := s.grade(e)
		if err == nil {
			return
		}
		slog.Warn(fmt.Sprintf("exam %s: grading: %v", id, err))
		if _, uerr := s.update(id, []Status{Grading}, func(e *Exam) error {
			e.Status, e.Error = Stopped, claude.Text(err, err.Error())
			return nil
		}); uerr != nil {
			slog.Warn(fmt.Sprintf("exam %s: %v", id, uerr))
		}
	})
	return nil
}

// cut writes the answers of the copy, and nothing else, and describes them.
func (s *Service) cut(id string, boxes []Box) (string, error) {
	if err := os.MkdirAll(s.path(id, "answers"), 0o700); err != nil {
		return "", err
	}
	var b strings.Builder
	for i, box := range boxes {
		fmt.Fprintf(&b, "Question %d (%g points) :", i+1, box.Points)
		found := false
		for j, p := range box.parts() {
			flat, err := loadFile(s.pageFile(id, p.page))
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			if err != nil {
				return "", err
			}
			name := fmt.Sprintf("answers/%02d-%d.jpg", i+1, j+1)
			if err := saveJPEG(s.path(id, name), crop(flat, box, p)); err != nil {
				return "", err
			}
			b.WriteString(" " + s.path(id, name))
			found = true
		}
		if !found {
			b.WriteString(" aucune image, laissée vide")
		}
		b.WriteString("\n")
	}
	return b.String(), nil
}

func (s *Service) grade(e Exam) error {
	boxes, err := s.boxes(e.ID)
	if err != nil {
		return err
	}
	if err := os.RemoveAll(s.path(e.ID, "answers")); err != nil {
		return err
	}
	answers, err := s.cut(e.ID, boxes)
	if err != nil {
		return err
	}
	source, err := os.ReadFile(s.path(e.ID, "subject.typ"))
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Minute)
	defer cancel()
	checked := s.checked(e.ID)
	prompt := fmt.Sprintf("Sujet et corrigé :\n\n<sujet>\n%s</sujet>\n\nLes %d questions, dans l'ordre du sujet, et les images de leurs réponses :\n\n%s", source, len(boxes), answers)
	if len(checked) > 0 {
		prompt += "\nRéponses attendues retrouvées par le calcul (sûres) :\n"
		for _, c := range checked {
			var ex struct {
				Answer string `json:"answer"`
			}
			_ = json.Unmarshal(c.Exercise, &ex)
			prompt += fmt.Sprintf("question %d : %s\n", c.Question, ex.Answer)
		}
	}
	req := claude.Request{Dir: s.path(e.ID, "answers"), System: s.grader, Prompt: prompt}
	var refused error
	for range attempts {
		reply, err := s.claude.Ask(ctx, req, func(string) {})
		if err != nil {
			return err
		}
		marks, notes, err := parseGrade(reply.Text, boxes)
		if err == nil {
			return s.record(e.ID, marks, s.crossCheck(ctx, checked, marks, notes))
		}
		refused = err
		req.SessionID = reply.SessionID
		req.Prompt = fmt.Sprintf("La note est refusée : %v. Rends le JSON complet et corrigé.", err)
	}
	return fmt.Errorf("note refusée : %w", refused)
}

// parseGrade reads the answer of the grader: every question once, within its
// points.
func parseGrade(text string, boxes []Box) ([]Mark, string, error) {
	start, end := strings.Index(text, "{"), strings.LastIndex(text, "}")
	if start < 0 || end < start {
		return nil, "", errors.New("pas de JSON")
	}
	var reply struct {
		Questions []Mark `json:"questions"`
		Notes     string `json:"notes"`
	}
	if err := json.Unmarshal([]byte(text[start:end+1]), &reply); err != nil {
		return nil, "", err
	}
	if len(reply.Questions) != len(boxes) {
		return nil, "", fmt.Errorf("%d questions notées sur %d", len(reply.Questions), len(boxes))
	}
	marks := make([]Mark, len(boxes))
	seen := map[int]bool{}
	for _, m := range reply.Questions {
		if m.N < 1 || m.N > len(boxes) || seen[m.N] {
			return nil, "", fmt.Errorf("numéro de question %d inconnu ou répété", m.N)
		}
		seen[m.N] = true
		box := boxes[m.N-1]
		if m.Points < 0 || m.Points > box.Points {
			return nil, "", fmt.Errorf("question %d : %g points hors de 0 à %g", m.N, m.Points, box.Points)
		}
		m.Max, m.Node = box.Points, box.Node
		marks[m.N-1] = m
	}
	return marks, reply.Notes, nil
}

// record saves the grade and reopens the nodes done badly.
func (s *Service) record(id string, marks []Mark, notes string) error {
	byNode := map[string]Score{}
	sum, total := 0.0, 0.0
	for _, m := range marks {
		score := byNode[m.Node]
		byNode[m.Node] = Score{score.Points + m.Points, score.Max + m.Max}
		sum, total = sum+m.Points, total+m.Max
	}
	e, err := s.update(id, []Status{Grading}, func(e *Exam) error {
		e.Status, e.Marks, e.Notes, e.ByNode, e.Marked = Graded, marks, notes, byNode, s.now().UTC()
		e.Score = Score{max(0, sum-e.Penalty), total}
		return nil
	})
	if err != nil {
		return err
	}
	for node, score := range byNode {
		if score.Percent() >= weakPercent {
			continue
		}
		why := fmt.Sprintf("Examen du %s : %d %% sur cette leçon, à retravailler.", e.Started.Local().Format("02/01/2006"), score.Percent())
		if err := s.progress.Reopen(node, why); err != nil {
			slog.Warn(fmt.Sprintf("exam %s: reopen %s: %v", id, node, err))
		}
	}
	return nil
}

// checked are the questions of an exam whose correction was verified.
func (s *Service) checked(id string) []Checked {
	data, err := os.ReadFile(s.path(id, "verif.json"))
	if err != nil {
		return nil
	}
	var out []Checked
	_ = json.Unmarshal(data, &out)
	return out
}

// crossCheck judges again, by computation, what the grader read on the verified questions. The
// marks stay the grader's (a method may earn points), but a disagreement is said in the notes.
func (s *Service) crossCheck(ctx context.Context, checked []Checked, marks []Mark, notes string) string {
	if s.Verify == nil {
		return notes
	}
	for _, c := range checked {
		m := marks[c.Question-1]
		read := strings.TrimSpace(m.Read)
		if read == "" {
			continue
		}
		res, err := s.Verify.Check(ctx, c.Exercise, read)
		if err != nil {
			continue
		}
		switch {
		case res.Verdict == verify.Right && m.Points == 0:
			notes += fmt.Sprintf("\nQuestion %d : la réponse lue (« %s ») est juste d'après le calcul, mais n'a eu aucun point : à revoir.", c.Question, read)
		case res.Verdict == verify.Wrong && m.Points >= m.Max:
			notes += fmt.Sprintf("\nQuestion %d : la réponse lue (« %s ») est fausse d'après le calcul, mais a eu tous les points : à revoir.", c.Question, read)
		}
	}
	return strings.TrimSpace(notes)
}

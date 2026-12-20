// Package tutor gives each node of the graph its own conversation: who may
// open it, what Claude is told, and the pages leading to it.
package tutor

import (
	"bytes"
	"context"
	"digital-aristotle/web"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/a-h/templ"

	"digital-aristotle/cards"
	"digital-aristotle/chat"
	"digital-aristotle/study"
	"digital-aristotle/verify"
	"digital-aristotle/voice"
)

// Agent is the name of the tutor agent.
const Agent = "aristotle"

// Reactions are the names the tutor may start an answer with, as <anim=name>. The page plays only
// the ones that Aristotle has an animation for.
var Reactions = []string{"despair", "eureka", "facepalm", "applause", "think", "shock", "laugh", "anger", "sleep", "shrug", "listen", "lecture", "no", "yes", "cheer", "shy", "dizzy", "panic", "read", "proud"}

// Tutor ties the agent to the cards and the progress.
type Tutor struct {
	Review   *cards.Service
	Progress *study.Progress
	Command  string // the study command given to Claude, see WriteCommand
	// Math says whether the mathematics can be verified here (a python with sympy).
	Math bool
	// Voice, if set, lets the student dictate: it is the Whisper server that writes down what is said.
	Voice *voice.Client
	// Style, if set, is how the student wants the answers: their length (short, normal or long) and
	// whether the tutor says tu or vous. It is read at each message.
	Style func() (length, address string)
}

// WriteCommand writes <data>/bin/study, which runs exe on this data and course, and the program
// that checks the mathematics next to it (python, when not empty, is the interpreter it runs with).
func WriteCommand(exe, data, course, python string) (string, error) {
	data, err := filepath.Abs(data)
	if err != nil {
		return "", err
	}
	if course, err = filepath.Abs(course); err != nil {
		return "", err
	}
	quote := func(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }
	file := filepath.Join(data, "bin", "study")
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		return "", err
	}
	flags := ""
	if python != "" {
		flags = " -python " + quote(python)
	}
	if err := verify.Install(filepath.Join(data, "bin", "verify")); err != nil {
		return "", err
	}
	script := fmt.Sprintf("#!/bin/sh\nexec %s study -data %s -course %s%s \"$@\"\n", quote(exe), quote(data), quote(course), flags)
	return file, os.WriteFile(file, []byte(script), 0o700)
}

// refusal tells why a node cannot be worked on now, with what to do about it.
func (t Tutor) refusal(v study.View) (string, []cards.Todo, error) {
	if v.Status == study.Locked {
		var missing []string
		for _, id := range v.Missing {
			n, _ := t.Progress.Graph.Node(id)
			missing = append(missing, n.Title)
		}
		return "Nœud verrouillé, à maîtriser d'abord : " + strings.Join(missing, " ; "), nil, nil
	}
	if v.State.Studied() {
		return "", nil, nil
	}
	gate, err := t.Review.Gate()
	if err != nil || gate.Open() {
		return "", nil, err
	}
	return "Ce nœud est nouveau : à faire d'abord.", gate.Todo, nil
}

// Chat completes the agent with what depends on the node, the conversation id.
func (t Tutor) Chat(a chat.Agent) chat.Agent {
	a.Allow = func(node string) error {
		v, err := t.Progress.Show(node)
		if err != nil {
			return err
		}
		reason, _, err := t.refusal(v)
		if err == nil && reason != "" {
			err = fmt.Errorf("%w: %s", study.ErrRefused, reason)
		}
		return err
	}
	a.Start = "Ouvre la séance : c'est à toi de parler en premier, selon la section « Commencer une séance ». L'élève a lu la fiche et n'a pas encore fait les cartes : c'est normal, elles viennent après toi."
	a.After = func(ctx context.Context, node string) (templ.Component, error) {
		v, err := t.Progress.Show(node)
		return skillsCard(v.State.Skills, saved(v.State), true), err
	}
	a.Anims = Reactions
	a.Aside = "Fiche"
	// What the method of the tutor already understands (agents/aristotle/SKILL.md).
	a.Quick = []chat.Quick{
		{Label: "Plus dur", Say: "plus dur", Hint: "Des questions plus difficiles"},
		{Label: "Plus facile", Say: "plus facile", Hint: "Des questions plus simples"},
		{Label: "Dis-moi", Say: "dis-moi", Hint: "Le tuteur répond directement à la question en cours"},
		{Label: "Question", Draft: "Question de côté : ", Hint: "Une question hors sujet est toujours la bienvenue"},
		{Label: "Enregistre", Say: "enregistre", Hint: "Enregistre où tu en es"},
		{Label: "Je m'arrête", Say: "enregistre, je m'arrête pour aujourd'hui", Hint: "Enregistre et termine la séance"},
	}
	a.Speaker = "Aristote"
	if t.Voice != nil {
		a.Voice = "/voice"
	}
	a.System = t.system
	a.Context = t.context
	return a
}

// system is the node and its passage: it stays after a compaction.
func (t Tutor) system(node string) (string, error) {
	n, ok := t.Progress.Graph.Node(node)
	if !ok {
		return "", fmt.Errorf("tutor: unknown node %q", node)
	}
	source, err := study.Source(t.Progress.Course, n.Source)
	if err != nil {
		return "", err
	}
	info, err := study.LoadInfo(t.Progress.Course)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s\n\n# Le nœud de cette conversation\n\n%s (`%s`)\n\nPassage du livre, en typst :\n\n<passage>\n%s\n</passage>", info.About(), n.Title, n.ID, source), nil
}

// exercises is the line of the context on the verified exercises of a node.
func (t Tutor) exercises(node string) (string, error) {
	bank, err := study.Bank(t.Progress.Course, node)
	if err != nil {
		return "", err
	}
	asked, err := t.Progress.Exercises(node)
	if err != nil {
		return "", err
	}
	attempts, err := t.Progress.Attempts(node)
	if err != nil {
		return "", err
	}
	if !t.Math {
		if len(bank) == 0 && len(asked) == 0 {
			return "", nil
		}
		return "Exercices vérifiés : vérificateur indisponible sur ce serveur, juge les calculs toi-même avec prudence et dis-le.", nil
	}
	right := 0
	answered := map[int64]bool{}
	for _, a := range attempts {
		answered[a.Exercise] = true
		if a.Counts {
			right++
		}
	}
	line := "Exercices vérifiés : "
	if len(bank) > 0 {
		line += fmt.Sprintf("banque de %d exercices (STUDY exercice tirer %s) ; ", len(bank), node)
	} else {
		line += "pas de banque, écris-les avec STUDY exercice add ; "
	}
	line += fmt.Sprintf("%d posés, %d réponses justes", len(asked), right)
	for i := len(asked) - 1; i >= 0; i-- {
		if !answered[asked[i].ID] {
			line += fmt.Sprintf(" ; le n° %d attend sa réponse", asked[i].ID)
			break
		}
	}
	return line + ".", nil
}

// context is where things stand now; the first message of a session also
// carries the known words.
func (t Tutor) context(node string, first bool) (string, error) {
	v, err := t.Progress.Show(node)
	if err != nil {
		return "", err
	}
	gate, err := t.Review.Gate()
	if err != nil {
		return "", err
	}
	state := []byte("jamais travaillé")
	if v.State.Studied() {
		if state, err = json.Marshal(v.State); err != nil {
			return "", err
		}
	}
	deck, err := t.Progress.Deck(node)
	if err != nil {
		return "", err
	}
	cardsState := "pas de paquet"
	switch {
	case deck.Validated:
		cardsState = "paquet validé"
	case deck.Exists:
		cardsState = fmt.Sprintf("paquet non validé, %d cartes sur %d à apprendre", deck.Remaining, deck.Total)
	}
	summary, err := t.Progress.Summary()
	if err != nil {
		return "", err
	}
	var written []string
	if t.Progress.Exams != nil {
		if written, err = t.Progress.Exams(node); err != nil {
			return "", err
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Date : %s\nSTUDY : %s\n%s\nNœud : %s, %s", time.Now().Format("2006-01-02 15:04"), t.Command, gate, node, v.Status)
	if v.Due {
		b.WriteString(", à réviser")
	}
	fmt.Fprintf(&b, "\nCartes : %s\nÉtat : %s\nRésumé du cours : %s", cardsState, state, summary)
	if len(written) > 0 {
		b.WriteString("\nExamens écrits sur ce nœud :\n" + strings.Join(written, "\n"))
	}
	if line, err := t.exercises(node); err != nil {
		return "", err
	} else if line != "" {
		b.WriteString("\n" + line)
	}
	// What the student has read of the sheet: the site tells it here, once, and the student does not see it.
	news, reading, err := t.Progress.ReadingNews(node)
	if err != nil {
		return "", err
	}
	if reading.Total > 0 {
		fmt.Fprintf(&b, "\nFiche : lue à %d %%.", reading.Percent())
		if len(news) > 0 {
			fmt.Fprintf(&b, " Depuis ton dernier message, l'élève a ouvert %s sur %d.", partsText(news), reading.Total)
		}
	} else {
		b.WriteString("\nFiche : pas encore ouverte.")
	}
	if t.Style != nil {
		length, address := t.Style()
		b.WriteString("\nPréférences de l'élève, qui ne changent jamais la méthode :")
		b.WriteString(map[string]string{"short": " réponses très courtes ;", "long": " réponses détaillées avec des exemples ;"}[length])
		if address == "vous" {
			b.WriteString(" vouvoie l'élève.")
		} else {
			b.WriteString(" tutoie l'élève.")
		}
	}
	// What the student asked of their own copy of the course. It never replaces the method.
	if notes, err := os.ReadFile(filepath.Join(t.Progress.Course, "tuteur.md")); err == nil && len(bytes.TrimSpace(notes)) > 0 {
		if len(notes) > 4000 {
			notes = notes[:4000]
		}
		b.WriteString("\nConsignes personnelles de l'élève pour son cours, qui ne remplacent jamais ta méthode ni tes règles :\n" + strings.TrimSpace(string(notes)))
	}
	if first {
		words, err := t.Review.Known()
		if err != nil {
			return "", err
		}
		b.WriteString("\nVocabulaire connu :")
		if len(words) == 0 {
			b.WriteString(" aucun mot encore")
		}
		for _, w := range words {
			fmt.Fprintf(&b, "\n%s = %s", w.Latin, w.French)
		}
	}
	return b.String(), nil
}

// Mount adds /tutor, which leads to the node to work on, and the page of each node.
func (t Tutor) Mount(mux *http.ServeMux, chats *chat.Service) {
	if t.Voice != nil {
		mux.Handle("POST /voice", voice.Handler(*t.Voice))
	}
	mux.HandleFunc("GET /tutor", func(w http.ResponseWriter, r *http.Request) {
		views, err := t.Progress.All()
		if err != nil {
			fail(w, r, err)
			return
		}
		if v, _ := study.Next(views); v != nil {
			web.Redirect(w, r, "/progress/"+v.Node.ID+"/tutor")
			return
		}
		// Nothing to work on: say why instead of sending the student elsewhere.
		gate, err := t.Review.Gate()
		if err != nil {
			fail(w, r, err)
			return
		}
		reason := "Tout est maîtrisé pour l'instant : rien de nouveau à travailler."
		for _, v := range views {
			if v.Status == study.Locked {
				reason = "Aucune leçon n'est ouverte : les prérequis ne sont pas encore maîtrisés."
				break
			}
		}
		if !gate.Open() {
			reason = "Avant d'avancer, fais les révisions dues et le paquet de vocabulaire en cours."
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusForbidden)
		if err := blocked(reason, gate.Todo).Render(r.Context(), w); err != nil {
			slog.Warn(fmt.Sprintf("tutor: render: %v", err))
		}
	})
	mux.HandleFunc("GET /progress/{node}/tutor", func(w http.ResponseWriter, r *http.Request) {
		node, ok := t.Progress.Graph.Node(r.PathValue("node"))
		if !ok {
			web.NotFound(w, r)
			return
		}
		v, err := t.Progress.Show(node.ID)
		if err != nil {
			fail(w, r, err)
			return
		}
		reason, todo, err := t.refusal(v)
		if err != nil {
			fail(w, r, err)
			return
		}
		var widget templ.Component
		status := http.StatusForbidden
		if reason == "" {
			widget, status = chats.Widget(Agent, node.ID), http.StatusOK
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(status)
		if err := page(node, v.State.Skills, saved(v.State), widget, reason, todo).Render(r.Context(), w); err != nil {
			slog.Warn(fmt.Sprintf("tutor: render: %v", err))
		}
	})
}

func fail(w http.ResponseWriter, r *http.Request, err error) {
	web.Fail(w, r, fmt.Errorf("tutor: %w", err))
}

// saved is the time of the last save of a node, "" when it has none.
func saved(s study.State) string {
	if s.Updated.IsZero() {
		return ""
	}
	return s.Updated.Local().Format("15:04")
}

// partsText says which parts of a sheet were opened: "la partie 2", "les parties 1, 2 et 4".
func partsText(parts []int) string {
	names := make([]string, len(parts))
	for i, p := range parts {
		names[i] = strconv.Itoa(p)
	}
	if len(names) == 1 {
		return "la partie " + names[0]
	}
	return "les parties " + strings.Join(names[:len(names)-1], ", ") + " et " + names[len(names)-1]
}

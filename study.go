package main

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"digital-aristotle/study"
	"digital-aristotle/verify"
)

const studyUsage = `usage: digital-aristotle study [-data dir] [-course dir] <command>
  status           every node and its status
  show <node>      what is saved about a node, and its passage of the book
  save <node>      save a node, JSON on stdin:
                   {"subskills":[{"name","level","evidence"}],"mastered":bool,"notes":"","new_session":bool}
  gate             what must be done before anything new, fails while closed
  vocab            the words of the validated packs
  summary [save]   the summary of the course, "save" reads it from stdin
  exercice add <node>     keep an exercise once verified, JSON on stdin:
                          {"kind","vars":{"x":"R"},"data":{…},"answer":"…","form","texte","intro"}
  exercice tirer <node>   draw an exercise of the bank of the node, verified
  exercice check <id>     judge the answer of the student, on stdin: JUSTE, FAUX or INDÉTERMINÉ
  exercice list <node>    the exercises of a node and their answers
  calcul                  free sympy on stdin, to explore: never a verdict
`

// studyCommand is how the tutor reads and writes the progress.
func studyCommand(args []string, in io.Reader, out io.Writer) error {
	flags := flag.NewFlagSet("study", flag.ContinueOnError)
	data := flags.String("data", "data", "directory of the state")
	course := flags.String("course", "courses/latin", "directory of the course")
	python := flags.String("python", cmp.Or(os.Getenv("MATH_PYTHON"), "python3"), "python with sympy, checking the mathematics")
	if err := flags.Parse(args); err != nil {
		return err
	}
	cmd, node := flags.Arg(0), flags.Arg(1)
	if cmd == "" || ((cmd == "show" || cmd == "save") && node == "") || (cmd == "exercice" && flags.Arg(2) == "") {
		return errors.New(studyUsage)
	}
	dir, err := filepath.Abs(*data)
	if err != nil {
		return err
	}
	checker := verify.Checker{Python: verify.Find(*python), Dir: filepath.Join(dir, "bin", "verify")}
	if cmd == "calcul" {
		return calcul(checker, in, out)
	}
	review, progress, closeAll, err := openState(dir, *course, nil)
	if err != nil {
		return err
	}
	defer closeAll()
	progress.Unverified = checker.Python == ""

	switch cmd {
	case "gate":
		gate, err := review.Gate()
		if err != nil {
			return err
		}
		fmt.Fprintln(out, gate)
		if !gate.Open() {
			return errors.New("the gate is closed")
		}
	case "vocab":
		words, err := review.Known()
		if err != nil {
			return err
		}
		if len(words) == 0 {
			fmt.Fprintln(out, "NO_KNOWN_WORDS (no pack validated yet)")
		}
		for _, w := range words {
			fmt.Fprintf(out, "%s\t%s\n", w.Latin, w.French)
		}
	case "status":
		views, err := progress.All()
		if err != nil {
			return err
		}
		for _, v := range views {
			due := ""
			if v.Due {
				due = " due"
			}
			fmt.Fprintf(out, "%-10s %3d%% %s%s\n", v.Status, v.State.Percent(), v.Node.ID, due)
		}
	case "show":
		v, err := progress.Show(node)
		if err != nil {
			return err
		}
		source, err := study.Source(*course, v.Node.Source)
		if err != nil {
			return err
		}
		return printJSON(out, map[string]any{"node": v.Node, "status": v.Status, "missing": v.Missing, "due": v.Due, "state": v.State, "source": source})
	case "save":
		var update study.Update
		decoder := json.NewDecoder(in)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&update); err != nil {
			return fmt.Errorf("stdin: %w", err)
		}
		v, err := progress.Save(node, update)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "SAVED %s: %s, %d%%\n", node, v.Status, v.State.Percent())
	case "summary":
		if node == "save" {
			text, err := io.ReadAll(in)
			if err != nil {
				return err
			}
			if err := progress.SetSummary(string(text)); err != nil {
				return err
			}
			fmt.Fprintln(out, "SAVED summary")
			return nil
		}
		text, err := progress.Summary()
		if err != nil {
			return err
		}
		fmt.Fprintln(out, text)
	case "exercice":
		return exercise(progress, checker, *course, node, flags.Arg(2), in, out)
	default:
		fmt.Fprint(os.Stderr, studyUsage)
		return fmt.Errorf("unknown command %q", cmd)
	}
	return nil
}

// exercise is how the tutor asks verified exercises and has the answers judged.
func exercise(progress *study.Progress, checker verify.Checker, course, sub, arg string, in io.Reader, out io.Writer) error {
	if err := verify.Install(checker.Dir); err != nil {
		return err
	}
	ctx := context.Background()
	switch sub {
	case "add":
		data, err := io.ReadAll(in)
		if err != nil {
			return err
		}
		if !json.Valid(data) {
			return fmt.Errorf("%w: stdin is not JSON", study.ErrRefused)
		}
		res, err := checker.Register(ctx, data)
		if err != nil {
			return err
		}
		if !res.OK {
			return fmt.Errorf("%w: exercice refusé : %s", study.ErrRefused, res.Reason)
		}
		e, err := progress.AddExercise(arg, data, res.Statement, "tuteur")
		if err != nil {
			return err
		}
		printExercise(out, e)
	case "tirer":
		bank, err := study.Bank(course, arg)
		if err != nil {
			return err
		}
		if len(bank) == 0 {
			return fmt.Errorf("%w: node %q has no bank of exercises: write one yourself with study exercice add", study.ErrRefused, arg)
		}
		// The template least asked first, then by chance.
		done, err := progress.Exercises(arg)
		if err != nil {
			return err
		}
		order := rand.Perm(len(bank))
		uses := func(j int) int { return countDrawn(done, j) }
		best := order[0]
		for _, j := range order {
			if uses(j) < uses(best) {
				best = j
			}
		}
		res, err := checker.Draw(ctx, bank[best], rand.IntN(1<<30))
		if err != nil {
			return err
		}
		if !res.OK {
			return fmt.Errorf("%w: exercice %d de la banque refusé : %s", study.ErrRefused, best+1, res.Reason)
		}
		e, err := progress.AddExercise(arg, res.Exercise, res.Statement, "banque:"+strconv.Itoa(best))
		if err != nil {
			return err
		}
		printExercise(out, e)
	case "check":
		id, err := strconv.ParseInt(arg, 10, 64)
		if err != nil {
			return fmt.Errorf("%w: %q is not the number of an exercise", study.ErrRefused, arg)
		}
		e, err := progress.Exercise(id)
		if err != nil {
			return err
		}
		answer, err := io.ReadAll(in)
		if err != nil {
			return err
		}
		text := strings.TrimSpace(string(answer))
		if text == "" {
			return fmt.Errorf("%w: write the answer of the student on stdin, as they wrote it", study.ErrRefused)
		}
		res, err := checker.Check(ctx, e.Data, text)
		if err != nil {
			return err
		}
		if err := progress.Record(study.Attempt{Exercise: id, Answer: text, Verdict: res.Verdict, Counts: res.Counts(), Reason: res.Reason}); err != nil {
			return err
		}
		fmt.Fprintln(out, verdictLine(res))
	case "list":
		list, err := progress.Exercises(arg)
		if err != nil {
			return err
		}
		attempts, err := progress.Attempts(arg)
		if err != nil {
			return err
		}
		if len(list) == 0 {
			fmt.Fprintln(out, "NO_EXERCISE")
		}
		for _, e := range list {
			var tries []string
			for _, a := range attempts {
				if a.Exercise == e.ID {
					tries = append(tries, fmt.Sprintf("%s « %s »", strings.ToUpper(a.Verdict), a.Answer))
				}
			}
			fmt.Fprintf(out, "%d\t%s\t%s\t%s\n", e.ID, e.Created.Format("2006-01-02"), e.Statement, strings.Join(tries, " ; "))
		}
	default:
		return errors.New(studyUsage)
	}
	return nil
}

func countDrawn(done []study.Exercise, template int) int {
	n := 0
	for _, e := range done {
		if e.Source == "banque:"+strconv.Itoa(template) {
			n++
		}
	}
	return n
}

func printExercise(out io.Writer, e study.Exercise) {
	fmt.Fprintf(out, "EXERCICE %d (vérifié)\nÉnoncé à recopier tel quel :\n%s\n", e.ID, e.Statement)
}

// verdictLine is what the tutor reads of a verdict.
func verdictLine(res verify.Response) string {
	reason := ""
	if res.Reason != "" {
		reason = " : " + res.Reason
	}
	switch {
	case res.Verdict == verify.Right && res.Counts():
		return "JUSTE"
	case res.Verdict == verify.Right:
		return "JUSTE, MAIS PAS SOUS LA FORME DEMANDÉE" + reason
	case res.Verdict == verify.Wrong:
		return "FAUX" + reason
	default:
		return "INDÉTERMINÉ" + reason
	}
}

// calcul runs free sympy for the tutor to explore. What it prints proves nothing.
func calcul(checker verify.Checker, in io.Reader, out io.Writer) error {
	if err := verify.Install(checker.Dir); err != nil {
		return err
	}
	code, err := io.ReadAll(in)
	if err != nil {
		return err
	}
	res, err := checker.Run(context.Background(), verify.Request{Op: "calc", Code: string(code)})
	if err != nil {
		return err
	}
	if res.Note != "" || res.Reason != "" {
		return fmt.Errorf("calcul : %s", res.Reason)
	}
	fmt.Fprintln(out, "(calcul libre, non vérifié : ne vaut pas verdict)")
	fmt.Fprint(out, res.Output)
	return nil
}

func printJSON(out io.Writer, v any) error {
	encoder := json.NewEncoder(out)
	encoder.SetIndent("", " ")
	encoder.SetEscapeHTML(false)
	return encoder.Encode(v)
}

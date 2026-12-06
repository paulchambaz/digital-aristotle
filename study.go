package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"digital-aristotle/study"
)

const studyUsage = `usage: digital-aristotle study [-data dir] [-course dir] <command>
  status           every node and its status
  show <node>      what is saved about a node, and its passage of the book
  save <node>      save a node, JSON on stdin:
                   {"subskills":[{"name","level","evidence"}],"mastered":bool,"notes":"","new_session":bool}
  gate             what must be done before anything new, fails while closed
  vocab            the words of the validated packs
  summary [save]   the summary of the course, "save" reads it from stdin
`

// studyCommand is how the tutor reads and writes the progress.
func studyCommand(args []string, in io.Reader, out io.Writer) error {
	flags := flag.NewFlagSet("study", flag.ContinueOnError)
	data := flags.String("data", "data", "directory of the state")
	course := flags.String("course", "courses/latin", "directory of the course")
	if err := flags.Parse(args); err != nil {
		return err
	}
	cmd, node := flags.Arg(0), flags.Arg(1)
	if cmd == "" || ((cmd == "show" || cmd == "save") && node == "") {
		return errors.New(studyUsage)
	}
	dir, err := filepath.Abs(*data)
	if err != nil {
		return err
	}
	review, progress, closeAll, err := openState(dir, *course, nil)
	if err != nil {
		return err
	}
	defer closeAll()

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
	default:
		fmt.Fprint(os.Stderr, studyUsage)
		return fmt.Errorf("unknown command %q", cmd)
	}
	return nil
}

func printJSON(out io.Writer, v any) error {
	encoder := json.NewEncoder(out)
	encoder.SetIndent("", " ")
	encoder.SetEscapeHTML(false)
	return encoder.Encode(v)
}

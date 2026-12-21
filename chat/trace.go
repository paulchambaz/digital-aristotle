package chat

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"digital-aristotle/claude"
	"digital-aristotle/web"
)

// An agent with Trace shows what Claude does as the terminal of Claude Code would: each thing it
// writes, each tool it calls with what the tool answered, and the work of its sub-agents inside the
// call that started them. Nothing is translated: whoever reads it knows the tools.

// node is a step as the page shows it: a call with its answer, a sub-agent with its own steps.
type node struct {
	claude.Step
	Result   *claude.Step // what the tool answered
	Done     *claude.Step // how a sub-agent ended
	Progress string       // what a sub-agent is doing now
	Children []*node
}

// tree puts the steps of a turn in order: the steps of a sub-agent go under the call that started it.
func tree(steps []claude.Step) []*node {
	var top []*node
	calls := map[string]*node{}
	for _, s := range steps {
		switch s.Kind {
		case claude.StepResult:
			if n := calls[s.ID]; n != nil {
				r := s
				n.Result = &r
			}
		case claude.StepDone:
			if n := calls[s.ID]; n != nil {
				d := s
				n.Done = &d
			}
		case claude.StepProgress:
			if n := calls[s.ID]; n != nil {
				n.Progress = s.Text
			}
		default:
			n := &node{Step: s}
			if s.Kind == claude.StepTool {
				calls[s.ID] = n
			}
			if p := calls[s.Parent]; s.Parent != "" && p != nil {
				p.Children = append(p.Children, n)
			} else {
				top = append(top, n)
			}
		}
	}
	return top
}

// agentTool tells whether a tool starts a sub-agent.
func agentTool(name string) bool { return name == "Agent" || name == "Task" }

// launched tells whether a result only says that a sub-agent was started in the background: it
// ends later, with a claude.StepDone.
func launched(s *claude.Step) bool {
	return s != nil && !s.Error && strings.HasPrefix(s.Text, "Async agent launched")
}

// state is where a call stands: running, ok or error.
func (n *node) state() string {
	switch {
	case agentTool(n.Tool) && n.Done != nil:
		if n.Done.Status == "completed" {
			return "ok"
		}
		return "error"
	case n.Result == nil || (agentTool(n.Tool) && launched(n.Result)):
		return "running"
	case n.Result.Error:
		return "error"
	}
	return "ok"
}

var domUnsafe = regexp.MustCompile(`[^A-Za-z0-9_-]`)

// callID is the element of a call on the page.
func callID(answer, id string) string { return answer + "-t-" + domUnsafe.ReplaceAllString(id, "") }

// params are the parameters of a call.
func params(raw json.RawMessage) map[string]any {
	var p map[string]any
	_ = json.Unmarshal(raw, &p)
	return p
}

func str(p map[string]any, key string) string {
	s, _ := p[key].(string)
	return s
}

// rel shows a path from the working directory of the conversation.
func rel(path, dir string) string {
	if dir != "" && strings.HasPrefix(path, strings.TrimSuffix(dir, "/")+"/") {
		return strings.TrimPrefix(path, strings.TrimSuffix(dir, "/")+"/")
	}
	return path
}

func firstLine(s string, n int) string {
	s, _, _ = strings.Cut(strings.TrimSpace(s), "\n")
	return clip(s, n)
}

func clip(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n]) + "…"
	}
	return s
}

// summary is what follows the name of a tool on its line, as Claude Code writes it.
func summary(tool string, raw json.RawMessage, dir string) string {
	p := params(raw)
	switch tool {
	case "Read":
		s := rel(str(p, "file_path"), dir)
		if off, ok := p["offset"].(float64); ok {
			s += fmt.Sprintf(" (à partir de la ligne %d)", int(off))
		}
		return s
	case "Write", "Edit", "MultiEdit", "NotebookEdit":
		return rel(str(p, "file_path")+str(p, "notebook_path"), dir)
	case "Bash":
		return firstLine(str(p, "command"), 200)
	case "Glob":
		if path := str(p, "path"); path != "" {
			return str(p, "pattern") + " dans " + rel(path, dir)
		}
		return str(p, "pattern")
	case "Grep":
		s := str(p, "pattern")
		if path := str(p, "path"); path != "" {
			s += " dans " + rel(path, dir)
		}
		if g := str(p, "glob"); g != "" {
			s += " (" + g + ")"
		}
		return s
	case "Agent", "Task":
		return str(p, "description")
	case "WebFetch":
		return str(p, "url")
	case "WebSearch":
		return str(p, "query")
	case "Skill":
		return str(p, "skill")
	case "TodoWrite":
		return ""
	}
	if len(raw) == 0 {
		return ""
	}
	return clip(string(raw), 200)
}

// detail is the line under the call, when Claude gave one: what a command is for.
func detail(tool string, raw json.RawMessage) string {
	p := params(raw)
	switch tool {
	case "Bash":
		return str(p, "description")
	case "Agent", "Task":
		if t := str(p, "subagent_type"); t != "" {
			return t
		}
	}
	return ""
}

// diffLine is a line of an edit: "-" removed, "+" added, " " kept around them.
type diffLine struct {
	Op, Text string
}

// diff shows an edit as Claude Code does: the lines that change, the same lines at both ends left out.
func diff(before, after string) []diffLine {
	a, b := strings.Split(before, "\n"), strings.Split(after, "\n")
	start := 0
	for start < len(a) && start < len(b) && a[start] == b[start] {
		start++
	}
	ea, eb := len(a), len(b)
	for ea > start && eb > start && a[ea-1] == b[eb-1] {
		ea--
		eb--
	}
	var out []diffLine
	for _, l := range a[start:ea] {
		out = append(out, diffLine{"-", l})
	}
	for _, l := range b[start:eb] {
		out = append(out, diffLine{"+", l})
	}
	return out
}

// edits are the changes a call makes to a file, if it is an edit.
func edits(tool string, raw json.RawMessage) []diffLine {
	p := params(raw)
	switch tool {
	case "Edit":
		return diff(str(p, "old_string"), str(p, "new_string"))
	case "MultiEdit":
		list, _ := p["edits"].([]any)
		var out []diffLine
		for i, e := range list {
			m, _ := e.(map[string]any)
			if i > 0 {
				out = append(out, diffLine{" ", "…"})
			}
			out = append(out, diff(str(m, "old_string"), str(m, "new_string"))...)
		}
		return out
	}
	return nil
}

// todo is an item of the list Claude keeps with TodoWrite.
type todo struct {
	Content, Status string
}

func todos(tool string, raw json.RawMessage) []todo {
	if tool != "TodoWrite" {
		return nil
	}
	var p struct {
		Todos []todo `json:"todos"`
	}
	_ = json.Unmarshal(raw, &p)
	return p.Todos
}

func todoMark(status string) string {
	switch status {
	case "completed":
		return "☑"
	case "in_progress":
		return "◐"
	}
	return "☐"
}

// written is the content of a file written whole.
func written(tool string, raw json.RawMessage) string {
	if tool != "Write" {
		return ""
	}
	return str(params(raw), "content")
}

func lines(s string) int { return strings.Count(strings.TrimRight(s, "\n"), "\n") + 1 }

// outline is the line a result shows folded: its start and its length.
func outline(text string) string {
	first := firstLine(text, 120)
	if n := lines(text); n > 1 {
		return first + " · " + strconv.Itoa(n) + " lignes"
	}
	return first
}

func md(text string) string {
	html, err := web.Markdown(text)
	if err != nil {
		return ""
	}
	return html
}

// stats is what a turn took.
type stats struct {
	Seconds float64 `json:"seconds"`
	Cost    float64 `json:"cost"`
	Turns   int     `json:"turns"`
	Tokens  int     `json:"tokens"`
}

func (s stats) String() string {
	d := time.Duration(s.Seconds * float64(time.Second))
	var parts []string
	switch {
	case d >= time.Minute:
		parts = append(parts, fmt.Sprintf("%d min %02d s", int(d.Minutes()), int(d.Seconds())%60))
	default:
		parts = append(parts, fmt.Sprintf("%d s", int(math.Round(d.Seconds()))))
	}
	if s.Cost > 0 {
		parts = append(parts, strings.Replace(fmt.Sprintf("%.2f $", s.Cost), ".", ",", 1))
	}
	if s.Tokens >= 1000 {
		parts = append(parts, fmt.Sprintf("%d k tokens", int(math.Round(float64(s.Tokens)/1000))))
	} else if s.Tokens > 0 {
		parts = append(parts, fmt.Sprintf("%d tokens", s.Tokens))
	}
	if s.Turns > 0 {
		parts = append(parts, fmt.Sprintf("%d tours", s.Turns))
	}
	return strings.Join(parts, " · ")
}

// agentStatus says where a sub-agent stands.
func agentStatus(n *node) string {
	switch n.state() {
	case "running":
		if n.Progress != "" {
			return n.Progress
		}
		return "en cours"
	case "ok":
		return "terminé"
	}
	if n.Done != nil && n.Done.Status != "" {
		return "échoué (" + n.Done.Status + ")"
	}
	return "échoué"
}

// report is what a sub-agent said when it ended: in its result when it worked in the foreground,
// in its end when it worked in the background.
func report(n *node) string {
	switch {
	case n.Done != nil:
		return n.Done.Text
	case n.Result != nil && !launched(n.Result):
		return n.Result.Text
	}
	return ""
}

// stepTarget is where a new step goes: in the work of its sub-agent, or in the turn.
func stepTarget(answer string, s claude.Step) string {
	if s.Parent != "" {
		return callID(answer, s.Parent) + "-sub"
	}
	return answer + "-steps"
}

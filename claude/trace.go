package claude

import (
	"encoding/json"
	"strings"
	"unicode/utf8"
)

// Step is one thing Claude did during a turn, as the terminal of Claude Code shows it: what it
// wrote, a tool it called, what the tool answered. A sub-agent's steps carry the id of the tool
// call that started it (Parent).
type Step struct {
	Kind string `json:"kind"` // see the Step* constants
	// ID is the tool call: of a StepTool, of the call a StepResult answers, of the sub-agent a
	// StepDone or StepProgress is about.
	ID     string          `json:"id,omitempty"`
	Parent string          `json:"parent,omitempty"`
	Tool   string          `json:"tool,omitempty"`  // name of the tool, for a StepTool
	Input  json.RawMessage `json:"input,omitempty"` // its parameters, as Claude wrote them
	Text   string          `json:"text,omitempty"`
	Error  bool            `json:"error,omitempty"`  // a tool that failed
	Status string          `json:"status,omitempty"` // how a sub-agent ended, for a StepDone
}

const (
	StepText     = "text"
	StepThinking = "thinking"
	StepTool     = "tool"
	StepResult   = "result"
	StepDone     = "done"     // a sub-agent ended; Text is its summary
	StepProgress = "progress" // what a sub-agent is doing now; not worth keeping
)

const (
	maxResult = 4 << 10  // of the answer of a tool
	maxInput  = 16 << 10 // of the parameters of a call; longer strings in them are cut
	maxField  = 8 << 10
)

// clip cuts s to about n bytes, on a character boundary.
func clip(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n] + "\n…"
}

// shortInput keeps the parameters of a call small enough to be kept with the conversation: a file
// written whole is cut.
func shortInput(raw json.RawMessage) json.RawMessage {
	if len(raw) <= maxInput {
		return raw
	}
	var fields map[string]any
	if json.Unmarshal(raw, &fields) != nil {
		return nil
	}
	for k, v := range fields {
		if s, ok := v.(string); ok {
			fields[k] = clip(s, maxField)
		}
	}
	out, err := json.Marshal(fields)
	if err != nil {
		return nil
	}
	return out
}

// block is one part of a message in the stream.
type block struct {
	Type      string          `json:"type"`
	Text      string          `json:"text"`
	Thinking  string          `json:"thinking"`
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Input     json.RawMessage `json:"input"`
	ToolUseID string          `json:"tool_use_id"`
	Content   json.RawMessage `json:"content"` // of a tool result: a string or blocks
	IsError   bool            `json:"is_error"`
}

// resultText is what a tool answered, as text.
func resultText(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	var parts []block
	if json.Unmarshal(raw, &parts) != nil {
		return ""
	}
	var out []string
	for _, p := range parts {
		switch p.Type {
		case "text":
			out = append(out, p.Text)
		case "image":
			out = append(out, "[image]")
		}
	}
	return strings.Join(out, "\n")
}

// steps are the steps a whole message of the stream holds.
func (e event) steps() []Step {
	var parts []block
	if json.Unmarshal(e.Message.Content, &parts) != nil {
		return nil
	}
	var out []Step
	for _, b := range parts {
		s := Step{Parent: e.Parent}
		switch {
		case e.Type == "assistant" && b.Type == "text" && strings.TrimSpace(b.Text) != "":
			s.Kind, s.Text = StepText, b.Text
		case e.Type == "assistant" && b.Type == "thinking" && strings.TrimSpace(b.Thinking) != "":
			s.Kind, s.Text = StepThinking, b.Thinking
		case e.Type == "assistant" && b.Type == "tool_use":
			s.Kind, s.ID, s.Tool, s.Input = StepTool, b.ID, b.Name, shortInput(b.Input)
		case e.Type == "user" && b.Type == "tool_result":
			s.Kind, s.ID, s.Text, s.Error = StepResult, b.ToolUseID, clip(resultText(b.Content), maxResult), b.IsError
		default:
			continue
		}
		out = append(out, s)
	}
	return out
}

// task is the step a system event about a sub-agent makes, if it is one.
func (e event) task() (Step, bool) {
	switch {
	case e.Subtype == "task_notification" && e.ToolUseID != "":
		return Step{Kind: StepDone, ID: e.ToolUseID, Text: clip(e.Summary, maxResult), Status: e.Status}, true
	case e.Subtype == "task_progress" && e.ToolUseID != "" && e.Description != "":
		return Step{Kind: StepProgress, ID: e.ToolUseID, Text: e.Description}, true
	}
	return Step{}, false
}

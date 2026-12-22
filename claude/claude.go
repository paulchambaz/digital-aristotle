// Package claude drives the Claude Code CLI headlessly and keeps only the answer text.
package claude

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"syscall"
	"time"
)

// Client runs one `claude --print` process per message.
type Client struct {
	Bin   string // executable, found in PATH
	Model string // empty for the CLI default
	// Home is the folder of one student's Claude account (login, sessions). Empty: the account of
	// the user the server runs as.
	Home string
	// Sandbox, when set, runs every message in bubblewrap: see Sandbox.
	Sandbox *Sandbox
}

// Models are the choices offered to a student, with the name the CLI wants.
var Models = []struct{ ID, Label, Note string }{
	{"", "Celui de Claude Code", "le choix par défaut du programme"},
	{"claude-fable-5-2", "Fable 5.2", "le plus capable, le plus lent"},
	{"claude-opus-5-6", "Opus 5.6", "très capable"},
	{"claude-opus-5-5", "Opus 5.5", "la version précédente d'Opus"},
	{"claude-sonnet-5-6", "Sonnet 5.6", "bon équilibre entre qualité et vitesse"},
	{"claude-sonnet-5-5", "Sonnet 5.5", "la version précédente de Sonnet"},
	{"claude-haiku-5-6", "Haiku 5.6", "le plus rapide, le moins précis"},
	{"claude-haiku-5-5", "Haiku 5.5", "la version précédente de Haiku"},
}

// ModelIDs are the names a setting may hold.
func ModelIDs() []string {
	var ids []string
	for _, m := range Models {
		ids = append(ids, m.ID)
	}
	return ids
}

// Request is one message of a conversation.
type Request struct {
	Prompt    string
	SessionID string // empty to start a conversation
	// ResumeAt, with SessionID, takes the session back to the answer of this id (Reply.Last): what
	// came after is forgotten, and the session goes on from there.
	ResumeAt string
	Dir      string // working directory: sessions are resumed from the same one
	System   string // added to Claude Code's system prompt, recorded when the session starts
	// Images go with the prompt, as Claude sees a picture pasted in its own interface.
	Images []Image
	// Trace, if set, receives each step of the turn as it happens: what Claude wrote, the tools it
	// called and what they answered, the work of its sub-agents.
	Trace func(Step)
	// Visible tells Claude that its tool calls are shown, so it may speak of what it does.
	Visible bool
	// Confined keeps Claude to Dir: only the tools that read and write files, and no access to
	// anything outside Dir. It is for work that a student asks for, whose result is checked afterwards.
	Confined bool
}

// Image is a picture sent with a prompt: image/png, image/jpeg, image/gif or image/webp.
type Image struct {
	MediaType string
	Data      []byte
}

// input is what goes on the standard input of the CLI: the prompt as it is, or, with images, one
// user message of stream-json.
func (req Request) input() (string, error) {
	if len(req.Images) == 0 {
		return req.Prompt, nil
	}
	type source struct {
		Type      string `json:"type"`
		MediaType string `json:"media_type"`
		Data      []byte `json:"data"` // base64, as JSON writes bytes
	}
	type block struct {
		Type   string  `json:"type"`
		Text   string  `json:"text,omitempty"`
		Source *source `json:"source,omitempty"`
	}
	var content []block
	for _, img := range req.Images {
		content = append(content, block{Type: "image", Source: &source{"base64", img.MediaType, img.Data}})
	}
	if strings.TrimSpace(req.Prompt) != "" {
		content = append(content, block{Type: "text", Text: req.Prompt})
	}
	line, err := json.Marshal(map[string]any{"type": "user", "message": map[string]any{"role": "user", "content": content}})
	return string(line) + "\n", err
}

// Reply is the final answer of one turn.
type Reply struct {
	Text      string
	SessionID string
	Last      string // id of the last message of the answer in the session, for Request.ResumeAt
	// What the turn took. A turn whose sub-agents work in the background answers several times:
	// Text joins the answers, the counts add them up.
	Cost   float64 // dollars, as the API would bill them
	Turns  int
	Tokens int // written by Claude
}

// The interface only shows answers, so there is nothing to narrate.
const systemPrompt = "Your tool calls are invisible to the user. Never announce or narrate them: " +
	"call tools without any text, then write only the answer. Never write a tool call as text."

// args is the command line of one message.
func (c Client) args(req Request) []string {
	// Every tool, without permission prompts: whoever reaches the server controls this account.
	// The user's own settings and customizations stay out.
	args := []string{"--print", "--output-format", "stream-json", "--verbose", "--include-partial-messages",
		"--safe-mode", "--setting-sources", "", "--strict-mcp-config"}
	if req.Confined {
		// No shell, no network. The file tools may touch Dir only: what is outside is refused,
		// whatever the path or the tool (checked by hand with Read, Write, Edit, Grep and Glob).
		args = append(args, "--permission-mode", "acceptEdits", "--tools", "Read,Edit,Write,Glob,Grep")
	} else {
		args = append(args, "--dangerously-skip-permissions")
	}
	system := systemPrompt
	if req.Visible {
		system = ""
	}
	args = append(args, "--append-system-prompt", strings.TrimSpace(system+"\n\n"+req.System))
	if c.Model != "" {
		args = append(args, "--model", c.Model)
	}
	if req.SessionID != "" {
		args = append(args, "--resume", req.SessionID)
		if req.ResumeAt != "" {
			args = append(args, "--resume-session-at", req.ResumeAt)
		}
	}
	if len(req.Images) > 0 {
		args = append(args, "--input-format", "stream-json")
	}
	return args
}

// Ask sends the prompt on stdin. onText is called with the whole text of the
// answer so far each time it changes; it gets an empty string when what was
// streamed turns out not to be the answer.
func (c Client) Ask(ctx context.Context, req Request, onText func(string)) (Reply, error) {
	reply, err := c.ask(ctx, req, onText)
	if err != nil && req.SessionID != "" && noSession.MatchString(err.Error()) {
		// The conversation was kept by another account: start again, the page keeps what it showed.
		req.SessionID, req.ResumeAt = "", ""
		return c.ask(ctx, req, onText)
	}
	return reply, err
}

func (c Client) ask(ctx context.Context, req Request, onText func(string)) (Reply, error) {
	env, err := c.env()
	if err != nil {
		return Reply{}, err
	}
	cmd, err := c.command(ctx, req.Dir, env, c.args(req)...)
	if err != nil {
		return Reply{}, err
	}
	input, err := req.input()
	if err != nil {
		return Reply{}, err
	}
	// Stopping a turn stops what it started too: the commands Claude left running in the
	// background would otherwise go on, and may keep the output open.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return kill(cmd.Process.Pid) }
	cmd.WaitDelay = 5 * time.Second
	cmd.Stdin = strings.NewReader(input)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.StdoutPipe()
	if err != nil {
		return Reply{}, err
	}
	if err := cmd.Start(); err != nil {
		return Reply{}, err
	}
	reply, parseErr := parse(out, onText, req.Trace)
	_, _ = io.Copy(io.Discard, out)
	waitErr := cmd.Wait()
	if ctx.Err() != nil {
		// Stopped or out of time: what was done so far, and the session to go on with.
		return reply, &Failure{Kind: ErrTimeout, Text: ctx.Err().Error()}
	}
	if errors.Is(parseErr, errNoResult) {
		// The process died before answering: stderr says why.
		text := strings.TrimSpace(stderr.String())
		if kind := classify(text); kind != nil {
			return reply, errors.Join(&Failure{Kind: kind, Text: text}, parseErr)
		}
		return reply, &Failure{Text: errors.Join(parseErr, waitErr, errors.New(text)).Error()}
	}
	return reply, parseErr
}

var errNoResult = errors.New("claude: no result")

// environ drops the variables that would take precedence over the subscription
// login, and the marker of an enclosing Claude Code session.
func environ(env []string) []string {
	return slices.DeleteFunc(env, func(kv string) bool {
		name, _, _ := strings.Cut(kv, "=")
		return name == "OLLAMA_PASSWORD" || name == "ANTHROPIC_API_KEY" || name == "ANTHROPIC_AUTH_TOKEN" || name == "CLAUDECODE"
	})
}

type event struct {
	Type      string   `json:"type"`
	Result    string   `json:"result"`
	IsError   bool     `json:"is_error"`
	Subtype   string   `json:"subtype"`
	Errors    []string `json:"errors"` // what Claude Code says when the run itself failed
	SessionID string   `json:"session_id"`
	UUID      string   `json:"uuid"`
	Parent    string   `json:"parent_tool_use_id"`
	Cost      float64  `json:"total_cost_usd"` // since the process started
	NumTurns  int      `json:"num_turns"`
	Usage     struct {
		Output int `json:"output_tokens"`
	} `json:"usage"`
	Message struct {
		Content json.RawMessage `json:"content"`
	} `json:"message"`
	// Of a sub-agent (system events task_progress and task_notification).
	ToolUseID   string `json:"tool_use_id"`
	Description string `json:"description"`
	Summary     string `json:"summary"`
	Status      string `json:"status"`
	Event       struct {
		Type         string `json:"type"`
		ContentBlock struct {
			Type string `json:"type"`
		} `json:"content_block"`
		Delta struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"delta"`
	} `json:"event"`
}

// parse reads the JSONL events until the process ends, streams the text blocks and returns the
// "result". A turn whose sub-agents work in the background has several: Claude answers once they
// are launched, then again as each one ends. Without trace, thinking and tool events are ignored
// and the text of a message that calls a tool is withdrawn; with it, every step goes to trace and
// the text of a step, once whole, leaves the stream.
func parse(r io.Reader, onText func(string), trace func(Step)) (Reply, error) {
	br := bufio.NewReader(r)
	var text strings.Builder
	var reply Reply
	var answers []string
	var failed error
	seen := false
	clear := func() {
		if text.Len() > 0 {
			text.Reset()
			onText("")
		}
	}
	for {
		line, err := br.ReadBytes('\n')
		var e event
		if json.Unmarshal(line, &e) == nil {
			if e.SessionID != "" && reply.SessionID == "" {
				reply.SessionID = e.SessionID // known from the start, to go on with a turn cut short
			}
			switch {
			case e.Type == "assistant" || e.Type == "user":
				if e.Type == "assistant" && e.Parent == "" && e.UUID != "" {
					reply.Last = e.UUID
				}
				if trace != nil {
					for _, s := range e.steps() {
						if s.Kind == StepText && s.Parent == "" {
							clear()
						}
						trace(s)
					}
				}
			case e.Type == "system" && trace != nil:
				if s, ok := e.task(); ok {
					trace(s)
				}
			case e.Type == "stream_event" && e.Parent == "":
				switch {
				case e.Event.Type == "message_start":
					clear()
				case e.Event.Type == "content_block_start" && e.Event.ContentBlock.Type == "tool_use":
					clear()
				case e.Event.Type == "content_block_delta" && e.Event.Delta.Type == "text_delta":
					text.WriteString(e.Event.Delta.Text)
					onText(text.String())
				}
			case e.Type == "result":
				seen = true
				reply.Cost = max(reply.Cost, e.Cost)
				reply.Turns += e.NumTurns
				reply.Tokens += e.Usage.Output
				if e.SessionID != "" {
					reply.SessionID = e.SessionID
				}
				if e.IsError || e.Subtype != "success" {
					msg := strings.TrimSpace(e.Result + "\n" + strings.Join(e.Errors, "\n"))
					if msg == "" {
						msg = e.Subtype
					}
					failed = failure(msg)
					break
				}
				failed = nil
				if t := strings.TrimSpace(e.Result); t != "" {
					answers = append(answers, t)
				}
				reply.Text = strings.Join(answers, "\n\n")
			}
		}
		if err != nil {
			switch {
			case failed != nil:
				return reply, failed
			case !seen:
				return reply, fmt.Errorf("%w: %w", errNoResult, err)
			}
			return reply, nil
		}
	}
}

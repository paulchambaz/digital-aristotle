// Package claude drives the Claude Code CLI headlessly and keeps only the answer text.
package claude

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"sync"
)

// Client runs one `claude --print` process per message.
type Client struct {
	Bin   string // executable, found in PATH
	Model *Model // nil for the CLI default
	// Home is the folder of one student's Claude account (login, sessions). Empty: the account of
	// the user the server runs as.
	Home string
	// Sandbox, when set, runs every message in bubblewrap: see Sandbox.
	Sandbox *Sandbox
}

// Models are the choices offered to the administrator, with the name the CLI wants.
var Models = []struct{ ID, Label, Note string }{
	{"", "Celui de Claude Code", "le choix par défaut du programme"},
	{"claude-fable-5-2", "Fable 5.2", "le plus capable, le plus lent"},
	{"claude-opus-5-5", "Opus 5.5", "très capable"},
	{"claude-sonnet-5-5", "Sonnet 5.5", "bon équilibre entre qualité et vitesse"},
	{"claude-haiku-5-5", "Haiku 5.5", "le plus rapide, le moins précis"},
}

// Model is the model every message is sent to. It is shared by the copies of Client, so changing
// it applies to the next message everywhere. A file keeps the choice across restarts.
type Model struct {
	mu   sync.RWMutex
	id   string
	path string
}

// NewModel reads the choice kept in path, or starts from initial when there is none.
func NewModel(path, initial string) *Model {
	m := &Model{id: initial, path: path}
	if b, err := os.ReadFile(path); err == nil {
		m.id = strings.TrimSpace(string(b))
	}
	return m
}

// ID is the model to ask for, empty for the CLI default.
func (m *Model) ID() string {
	if m == nil {
		return ""
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.id
}

// Set changes the model. Only the listed ones are accepted.
func (m *Model) Set(id string) error {
	if !slices.ContainsFunc(Models, func(c struct{ ID, Label, Note string }) bool { return c.ID == id }) {
		return errors.New("modèle inconnu")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.path != "" {
		if err := os.WriteFile(m.path, []byte(id+"\n"), 0o600); err != nil {
			return err
		}
	}
	m.id = id
	return nil
}

// Request is one message of a conversation.
type Request struct {
	Prompt    string
	SessionID string // empty to start a conversation
	Dir       string // working directory: sessions are resumed from the same one
	System    string // added to Claude Code's system prompt, recorded when the session starts
	// Confined keeps Claude to Dir: only the tools that read and write files, and no access to
	// anything outside Dir. It is for work that a student asks for, whose result is checked afterwards.
	Confined bool
}

// Reply is the final answer of one turn.
type Reply struct {
	Text      string
	SessionID string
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
	args = append(args, "--append-system-prompt", strings.TrimSpace(systemPrompt+"\n\n"+req.System))
	if id := c.Model.ID(); id != "" {
		args = append(args, "--model", id)
	}
	if req.SessionID != "" {
		args = append(args, "--resume", req.SessionID)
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
		req.SessionID = ""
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
	cmd.Stdin = strings.NewReader(req.Prompt)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.StdoutPipe()
	if err != nil {
		return Reply{}, err
	}
	if err := cmd.Start(); err != nil {
		return Reply{}, err
	}
	reply, parseErr := parse(out, onText)
	_, _ = io.Copy(io.Discard, out)
	waitErr := cmd.Wait()
	if errors.Is(parseErr, errNoResult) {
		// The process died before answering: stderr says why.
		text := strings.TrimSpace(stderr.String())
		if ctx.Err() != nil {
			return reply, errors.Join(&Failure{Kind: ErrTimeout, Text: ctx.Err().Error()}, parseErr)
		}
		if kind := classify(text); kind != nil {
			return reply, errors.Join(&Failure{Kind: kind, Text: text}, parseErr)
		}
		return reply, errors.Join(parseErr, waitErr, errors.New(text))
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
	Type      string `json:"type"`
	Result    string `json:"result"`
	IsError   bool   `json:"is_error"`
	Subtype   string `json:"subtype"`
	SessionID string `json:"session_id"`
	Parent    string `json:"parent_tool_use_id"`
	Event     struct {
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

// parse reads the JSONL events, streams the text blocks and returns the final
// "result". Thinking and tool events are ignored; the text of a message that
// calls a tool is withdrawn.
func parse(r io.Reader, onText func(string)) (Reply, error) {
	br := bufio.NewReader(r)
	var text strings.Builder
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
			switch {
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
				if e.IsError || e.Subtype != "success" {
					msg := e.Result
					if msg == "" {
						msg = e.Subtype
					}
					return Reply{}, failure(msg)
				}
				return Reply{Text: e.Result, SessionID: e.SessionID}, nil
			}
		}
		if err != nil {
			return Reply{}, fmt.Errorf("%w: %w", errNoResult, err)
		}
	}
}

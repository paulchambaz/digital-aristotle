// Package chat puts a Claude Code conversation anywhere in a web interface.
//
// Build a Service with the agents it may run, Mount it on a mux, then place
// Widget(agent, id) in any page. The page must load htmx, its ws extension and
// the stylesheet and script of package web.
package chat

import (
	"context"
	"digital-aristotle/web"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/a-h/templ"

	"digital-aristotle/claude"
)

// Asker runs one turn; claude.Client is the real one.
type Asker interface {
	Ask(ctx context.Context, req claude.Request, onText func(string)) (claude.Reply, error)
}

// Service holds the conversations, one JSON file each in <dir>/<agent>/<id>.json.
type Service struct {
	claude Asker
	dir    string
	prefix string
	agents map[string]Agent

	mu            sync.Mutex
	conversations map[string]*conversation
}

// New serves the given agents under prefix, such as "/chat".
func New(c Asker, dir, prefix string, agents ...Agent) (*Service, error) {
	s := &Service{claude: c, dir: dir, prefix: strings.TrimSuffix(prefix, "/"),
		agents: map[string]Agent{}, conversations: map[string]*conversation{}}
	for _, a := range agents {
		if !validName.MatchString(a.Name) {
			return nil, fmt.Errorf("chat: invalid agent name %q", a.Name)
		}
		if a.Dir == "" {
			return nil, fmt.Errorf("chat: agent %s has no working directory", a.Name)
		}
		s.agents[a.Name] = a
	}
	return s, nil
}

// Mount adds the routes of the service to mux.
func (s *Service) Mount(mux *http.ServeMux) {
	mux.HandleFunc("GET "+s.prefix+"/{agent}/{id}/ws", s.socket)
	mux.Handle("POST "+s.prefix+"/{agent}/{id}/reset",
		http.NewCrossOriginProtection().Handler(http.HandlerFunc(s.reset)))
	mux.Handle("POST "+s.prefix+"/{agent}/{id}/image",
		http.NewCrossOriginProtection().Handler(http.HandlerFunc(s.upload)))
	mux.HandleFunc("GET "+s.prefix+"/{agent}/{id}/image/{name}", s.image)
}

// Widget is the whole conversation id with an agent: history, input and reset.
// A page may hold several widgets, but each conversation only once.
func (s *Service) Widget(agent, id string) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		c, err := s.conversation(agent, id)
		if err != nil {
			return err
		}
		voice := ""
		if c.agent.Voice != "" {
			voice = web.URL(ctx, c.agent.Voice+"?node="+url.QueryEscape(id))
		}
		base := web.URL(ctx, s.prefix+"/"+agent+"/"+id)
		busy := c.busy()
		var going templ.Component
		if c.agent.Trace {
			going = c.current(false)
			busy = busy || c.pending.Load() > 0
		}
		return widget(base, c.dom, c.agent.speaker(), c.history(base), busy, going, c.agent.Trace, c.agent.Start != "" && c.empty() && !c.busy(), c.agent.Quick, c.agent.Aside, voice, c.agent.Title, c.agent.Intro).Render(ctx, w)
	})
}

var validName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`) // also safe as file and DOM names

var errUnknown = errors.New("chat: unknown agent or invalid conversation id")

func (s *Service) conversation(agent, id string) (*conversation, error) {
	a, ok := s.agents[agent]
	if !ok || !validName.MatchString(id) {
		return nil, errUnknown
	}
	if a.Allow != nil {
		if err := a.Allow(id); err != nil {
			return nil, fmt.Errorf("%w: %w", errUnknown, err)
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	key := agent + "/" + id
	if c := s.conversations[key]; c != nil {
		return c, nil
	}
	c := &conversation{agent: a, id: id, dom: "chat-" + agent + "-" + id, file: filepath.Join(s.dir, agent, id+".json")}
	data, err := os.ReadFile(c.file)
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return nil, err
	default:
		if err := json.Unmarshal(data, c); err != nil {
			return nil, fmt.Errorf("chat: %s: %w", c.file, err)
		}
	}
	s.conversations[key] = c
	return c, nil
}

func (s *Service) request(w http.ResponseWriter, r *http.Request) *conversation {
	c, err := s.conversation(r.PathValue("agent"), r.PathValue("id"))
	switch {
	case errors.Is(err, errUnknown):
		web.NotFound(w, r)
	case err != nil:
		web.Fail(w, r, err)
	}
	return c
}

type conversation struct {
	agent Agent
	id    string
	dom   string // prefix of the element ids
	file  string

	turn sync.Mutex // one turn at a time
	mu   sync.Mutex // guards the fields below

	SessionID string    `json:"session_id"`
	Messages  []message `json:"messages"`
	// Compacted is how many messages there were when Claude last summarised the session.
	Compacted int `json:"compacted"`
	// Restarted says the messages start after a summary of the session: the first question cannot
	// be gone back to, as a new session would lose what came before.
	Restarted bool `json:"restarted,omitempty"`
	// Resume, after going back, is the answer the session of Claude resumes at with the next turn.
	Resume string `json:"resume,omitempty"`

	compacting atomic.Bool // a summary is being made, which is not a question waiting for its answer

	pages   pages        // the pages open on the conversation, which see every turn
	live    *live        // the turn going on, guarded by mu
	pending atomic.Int32 // turns asked for and not over, the one going on included
}

func (c *conversation) save() error {
	data, err := json.Marshal(c)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(c.file), 0o700); err != nil {
		return err
	}
	if err := os.WriteFile(c.file+".tmp", data, 0o600); err != nil {
		return err
	}
	return os.Rename(c.file+".tmp", c.file)
}

const (
	roleUser      = "user"
	roleAssistant = "assistant"
	roleError     = "error"
)

type message struct {
	Role string `json:"role"`
	Text string `json:"text"`
	HTML string `json:"-"`              // rendered markdown of an assistant message
	Anim string `json:"anim,omitempty"` // the reaction it started with
	// Images are the pictures pasted with a question, kept beside the conversation.
	Images []string `json:"images,omitempty"`
	// ID names a question, for the page to go back to it.
	ID string `json:"id,omitempty"`
	// Mark and Session are where the session of Claude stood after an answer (claude.Reply.Last).
	Mark    string `json:"mark,omitempty"`
	Session string `json:"session,omitempty"`

	// With Agent.Trace, what Claude did during the turn, what it took, and whether it was stopped.
	Steps   []claude.Step `json:"steps,omitempty"`
	Stats   *stats        `json:"stats,omitempty"`
	Stopped bool          `json:"stopped,omitempty"`

	Base     string `json:"-"` // where the pictures are served, for the page
	Editable bool   `json:"-"` // a question the page may go back to
	Dir      string `json:"-"` // the working directory, that paths are shown from
	Queued   bool   `json:"-"` // a question waiting for the turn before it
}

const savedMark = "[état enregistré]"

// skillMap matches the lines of the skill map the tutor prints (« Nœud : … total : ██░░ 40 % »):
// the page already shows that progress.
var skillMap = regexp.MustCompile(`^\s*Nœud\s*:|[█░]{3,}\s*\d+\s*(/\s*5|%)`)

// withoutMarks drops what the tutor prints for the log rather than for the student: the
// "[état enregistré]" lines and the skill map, fenced or not. Their start, still streaming, is
// hidden too.
func withoutMarks(text string) string {
	lines := strings.Split(text, "\n")
	var out []string
	for i := 0; i < len(lines); i++ {
		l, t := lines[i], strings.TrimSpace(lines[i])
		last := i == len(lines)-1
		if strings.HasPrefix(t, "```") {
			j := i + 1
			for j < len(lines) && !strings.HasPrefix(strings.TrimSpace(lines[j]), "```") {
				j++
			}
			if mapBlock(lines[i+1:min(j, len(lines))], j == len(lines)) {
				i = j
				continue
			}
			out = append(out, lines[i:min(j+1, len(lines))]...)
			i = j
			continue
		}
		if t == savedMark || skillMap.MatchString(l) || (last && t != "" && (strings.HasPrefix(savedMark, t) || strings.HasPrefix("Nœud", t))) {
			continue
		}
		out = append(out, l)
	}
	return strings.TrimRight(strings.Join(out, "\n"), " \n")
}

// mapBlock tells whether the content of a fenced block is a skill map. An open block, still
// streaming, is one as long as nothing in it says otherwise.
func mapBlock(content []string, open bool) bool {
	seen := false
	for i, l := range content {
		t := strings.TrimSpace(l)
		switch {
		case t == "":
		case skillMap.MatchString(l):
			seen = true
		case open && i == len(content)-1 && (seen || strings.HasPrefix("Nœud", t)):
		default:
			return false
		}
	}
	return seen || open
}

func view(m message) message {
	if m.Role == roleAssistant {
		if html, err := web.Markdown(withoutMarks(m.Text)); err == nil {
			m.HTML = html
		}
	}
	return m
}

// busy reports whether a question is still waiting for its answer.
func (c *conversation) empty() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.Messages) == 0
}

func (c *conversation) busy() bool {
	if c.compacting.Load() {
		return false
	}
	if c.turn.TryLock() {
		c.turn.Unlock()
		return false
	}
	return true
}

func (c *conversation) history(base string) []message {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.views(c.Messages, base)
}

// Idle is the widget without a conversation, to show greyed out when none may start.
func Idle() templ.Component { return idle() }

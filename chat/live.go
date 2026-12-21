package chat

import (
	"bytes"
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/a-h/templ"
	"github.com/coder/websocket"

	"digital-aristotle/claude"
)

// Every page open on a conversation sees its turns: a page opened, or reloaded, while Claude works
// gets the turn as it stands, then what follows.

// pages are the connections open on a conversation.
type pages struct {
	mu    sync.Mutex
	conns map[*websocket.Conn]struct{}
}

func (p *pages) add(conn *websocket.Conn) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.conns == nil {
		p.conns = map[*websocket.Conn]struct{}{}
	}
	p.conns[conn] = struct{}{}
}

func (p *pages) remove(conn *websocket.Conn) {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.conns, conn)
}

// send gives a fragment to every page.
func (p *pages) send(ctx context.Context, fragment templ.Component) {
	var buf bytes.Buffer
	if err := fragment.Render(ctx, &buf); err != nil {
		slog.Warn("failure", "err", err)
		return
	}
	p.mu.Lock()
	conns := make([]*websocket.Conn, 0, len(p.conns))
	for c := range p.conns {
		conns = append(conns, c)
	}
	p.mu.Unlock()
	for _, conn := range conns {
		write, cancel := context.WithTimeout(ctx, 10*time.Second)
		_ = conn.Write(write, websocket.MessageText, buf.Bytes()) // the page may be gone
		cancel()
	}
}

// live is the turn going on, as a page opened now must show it. It is guarded by conversation.mu.
type live struct {
	answer  string // element of the answer
	dir     string
	steps   []claude.Step
	calls   map[string]*node // the calls so far, by id, to show them change
	text    string           // what Claude is writing
	cancel  context.CancelFunc
	stopped bool
}

// add keeps a step and tells how the page shows it.
func (l *live) add(s claude.Step) templ.Component {
	if s.Kind != claude.StepProgress {
		l.steps = append(l.steps, s)
	}
	switch s.Kind {
	case claude.StepTool:
		l.calls[s.ID] = &node{Step: s}
	case claude.StepResult, claude.StepDone, claude.StepProgress:
		n := l.calls[s.ID]
		if n == nil {
			return nil
		}
		switch s.Kind {
		case claude.StepResult:
			n.Result = &s
		case claude.StepDone:
			n.Done = &s
		default:
			n.Progress = s.Text
		}
		return callChanged(l.answer, n)
	}
	return stepAdded(l.answer, l.dir, s)
}

// stop ends the turn going on, if there is one, and tells whether there was.
func (c *conversation) stop() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.live == nil || c.live.cancel == nil {
		return false
	}
	c.live.stopped = true
	c.live.cancel()
	return true
}

// current is the turn going on, for a page that opens during it; oob replaces what the page shows.
func (c *conversation) current(oob bool) templ.Component {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.live == nil {
		return nil
	}
	return liveAnswer(c.live.answer, c.live.dir, c.agent.speaker(), append([]claude.Step(nil), c.live.steps...), c.live.text, oob)
}

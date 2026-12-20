package chat

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/a-h/templ"
	"github.com/coder/websocket"

	"digital-aristotle/claude"
	"digital-aristotle/web"
)

// socket answers each message of the htmx ws extension with HTML fragments.
// Accept refuses other origins.
func (s *Service) socket(w http.ResponseWriter, r *http.Request) {
	c := s.request(w, r)
	if c == nil {
		return
	}
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		slog.Warn("failure", "err", err)
		return
	}
	defer conn.CloseNow()
	conn.SetReadLimit(1 << 20)
	// A turn outlives its connection: closing the tab must not lose the answer.
	ctx := context.WithoutCancel(r.Context())
	send := func(fragment templ.Component) {
		var buf bytes.Buffer
		if err := fragment.Render(ctx, &buf); err != nil {
			slog.Warn("failure", "err", err)
			return
		}
		write, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		_ = conn.Write(write, websocket.MessageText, buf.Bytes()) // the client may be gone
	}
	// The page shows each question as soon as it arrives; the turns are taken one after the other.
	turns := make(chan func(), 32)
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		for run := range turns {
			run()
		}
	}()
	defer func() {
		close(turns)
		<-finished
	}()
	base := web.URL(r.Context(), s.prefix+"/"+c.agent.Name+"/"+c.id)
	later := func(prompt string, hidden bool, images []string, rewind string) {
		id := c.dom + "-answer-" + strconv.FormatInt(time.Now().UnixNano(), 36)
		question := message{Role: roleUser, Text: prompt, Images: images, ID: newID()}
		c.mu.Lock()
		at := len(c.Messages)
		if rewind != "" {
			at = c.find(rewind)
			if _, ok := c.rewindable(at); !ok {
				at = -1
			}
		}
		var kept []message
		if at >= 0 {
			kept = c.views(c.Messages[:at], base)
			_, question.Editable = c.resumeBefore(at)
		}
		c.mu.Unlock()
		if at < 0 {
			send(notice(c.dom, cannotRewind))
			return
		}
		if rewind != "" {
			send(rewound(c.dom, kept))
		}
		shown := question
		shown.Base = base
		send(turn(c.dom, shown, id, c.agent.speaker(), hidden))
		turns <- func() { s.ask(ctx, c, question, hidden, rewind, id, send) }
	}
	compactLater := func() {
		id := c.dom + "-answer-" + strconv.FormatInt(time.Now().UnixNano(), 36)
		send(turn(c.dom, message{}, id, c.agent.speaker(), true))
		turns <- func() { s.compactTurn(ctx, c, id, send) }
	}
	for {
		_, data, err := conn.Read(r.Context())
		if err != nil {
			return
		}
		var form struct {
			Prompt  string `json:"prompt"`
			Start   string `json:"start"`
			Compact string `json:"compact"`
			Images  string `json:"images"` // names of pasted pictures, separated by commas
			Rewind  string `json:"rewind"` // the question this one replaces, and what came after it
		}
		if json.Unmarshal(data, &form) != nil {
			continue
		}
		if form.Start != "" {
			if c.agent.Start != "" && c.empty() {
				later(c.agent.Start, true, nil, "")
			}
			continue
		}
		if form.Compact != "" || strings.TrimSpace(form.Prompt) == "/compact" {
			compactLater()
			continue
		}
		images := c.attached(form.Images)
		if strings.TrimSpace(form.Prompt) == "" && len(images) == 0 {
			continue
		}
		later(strings.TrimSpace(form.Prompt), false, images, form.Rewind)
	}
}

const refresh = 60 * time.Millisecond // between two renderings of a streamed answer

const cannotRewind = "Ce message ne peut plus être modifié : commence une nouvelle conversation."

// ask runs one turn; a hidden prompt is sent to Claude but never shown nor kept. With rewind, the
// question of that id and what came after it are forgotten first.
func (s *Service) ask(ctx context.Context, c *conversation, question message, hidden bool, rewind, id string, send func(templ.Component)) {
	c.turn.Lock()
	defer c.turn.Unlock()
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	prompt := question.Text

	c.mu.Lock()
	if rewind != "" {
		i := c.find(rewind)
		back, ok := c.rewindable(i)
		if !ok {
			c.mu.Unlock()
			send(update(id, message{Role: roleError, Text: cannotRewind}, false))
			return
		}
		c.Messages = c.Messages[:i]
		c.Compacted = min(c.Compacted, i)
		c.SessionID, c.Resume = back.session, back.at
	}
	session, resumeAt := c.SessionID, c.Resume
	c.mu.Unlock()

	if !hidden {
		// Saved at once: leaving the page must not lose it.
		c.mu.Lock()
		c.Messages = append(c.Messages, question)
		if err := c.save(); err != nil {
			slog.Warn("failure", "err", err)
		}
		c.mu.Unlock()
	}
	fail := func(err error) {
		slog.Warn("failure", "err", err)
		text := claude.Text(err, c.agent.speaker()+" n'a pas pu répondre. Renvoie ton message ; si cela continue, préviens un administrateur.")
		send(update(id, message{Role: roleError, Text: text}, false))
	}
	sent, system, err := c.compose(prompt, session == "")
	if err != nil {
		fail(err)
		return
	}
	pictures, err := c.load(question.Images)
	if err != nil {
		fail(err)
		return
	}
	dir := c.agent.Dir
	if c.agent.Workdir != nil {
		if dir, err = c.agent.Workdir(c.id); err != nil {
			fail(err)
			return
		}
	}
	var last time.Time
	began := time.Now()
	var reaction string // sent to the page as soon as the answer shows
	tagged := len(c.agent.Anims) > 0
	reply, err := s.claude.Ask(ctx, claude.Request{Prompt: sent, SessionID: session, ResumeAt: resumeAt, Dir: dir, System: system, Images: pictures}, func(text string) {
		if tagged {
			name, rest, pending := splitAnim(text)
			if pending {
				return
			}
			if name = c.agent.known(name); name != "" && reaction == "" {
				reaction = name
				send(animSlot(c.dom, name))
				slog.Warn(fmt.Sprintf("chat %s: anim=%q sent after %s", c.id, name, time.Since(began).Round(time.Millisecond)))
			}
			text = rest
		}
		if text != "" && time.Since(last) < refresh {
			return
		}
		last = time.Now()
		send(update(id, view(message{Role: roleAssistant, Text: text}), true))
	})
	if err != nil {
		fail(err)
		return
	}
	answer := message{Role: roleAssistant, Text: reply.Text, Mark: reply.Last, Session: reply.SessionID}
	if tagged {
		name, rest, _ := splitAnim(reply.Text)
		answer.Text, answer.Anim = rest, c.agent.known(name)
		if name != "" {
			slog.Warn(fmt.Sprintf("chat %s: anim=%q played=%q", c.id, name, answer.Anim))
		}
		if answer.Anim != reaction {
			reaction = answer.Anim
			send(animSlot(c.dom, reaction))
		}
	}
	send(update(id, view(answer), false))

	c.mu.Lock()
	c.SessionID, c.Resume = reply.SessionID, ""
	c.Messages = append(c.Messages, answer)
	if err := c.save(); err != nil {
		slog.Warn("failure", "err", err)
	}
	if c.agent.After != nil {
		if fragment, err := c.agent.After(ctx, c.id); err != nil {
			slog.Warn("failure", "err", err)
		} else if fragment != nil {
			send(fragment)
		}
	}
	due := c.compactionDue()
	c.mu.Unlock()
	if due && s.compact(ctx, c) {
		s.restart(c, send)
	}
}

// compactTurn is a compaction the student asked for: Claude compacts its session, then the
// conversation starts again, empty. The summary Claude writes is not shown.
func (s *Service) compactTurn(ctx context.Context, c *conversation, id string, send func(templ.Component)) {
	c.turn.Lock()
	defer c.turn.Unlock()
	c.mu.Lock()
	fresh := c.SessionID == ""
	c.mu.Unlock()
	if !fresh && !s.compact(ctx, c) {
		send(update(id, message{Role: roleError, Text: "La conversation n'a pas pu être compactée. Réessaie dans un instant."}, false))
		return
	}
	s.restart(c, send)
}

// restart forgets the messages of a conversation whose session was just compacted, and empties the
// page. Claude keeps what mattered in its summary. The caller holds c.turn.
func (s *Service) restart(c *conversation, send func(templ.Component)) {
	c.mu.Lock()
	c.Messages, c.Compacted, c.Restarted = nil, 0, true
	if err := c.save(); err != nil {
		slog.Warn("failure", "err", err)
	}
	c.mu.Unlock()
	send(restart(c.dom, c.agent.Start != ""))
}

// systemText is the instructions of the agent, and what the conversation is about.
func (c *conversation) systemText() (string, error) {
	system := c.agent.system()
	if c.agent.System != nil {
		about, err := c.agent.System(c.id)
		if err != nil {
			return "", err
		}
		system += "\n\n" + about
	}
	return system, nil
}

// compose is what Claude receives for a prompt. The context is asked for here and nowhere else: it may
// tell things only once, and they must go with a message.
func (c *conversation) compose(prompt string, first bool) (sent, system string, err error) {
	if system, err = c.systemText(); err != nil {
		return "", "", err
	}
	sent = prompt
	if c.agent.Context != nil {
		now, err := c.agent.Context(c.id, first)
		if err != nil {
			return "", "", err
		}
		sent = "<contexte-site>\n" + now + "\n</contexte-site>\n\n" + prompt
	}
	return sent, system, nil
}

// reset forgets the conversation; the empty answer clears the message list.
func (s *Service) reset(w http.ResponseWriter, r *http.Request) {
	c := s.request(w, r)
	if c == nil {
		return
	}
	c.turn.Lock()
	defer c.turn.Unlock()
	c.mu.Lock()
	defer c.mu.Unlock()
	c.SessionID, c.Messages, c.Compacted, c.Restarted, c.Resume = "", nil, 0, false, ""
	if err := errors.Join(c.save(), os.RemoveAll(c.images())); err != nil {
		web.Fail(w, r, err)
	}
}

// compactEvery is how many exchanges a session may grow by before Claude summarises it. The
// student never asks for it and never sees it: it happens after an answer, while it is read.
const compactEvery = 10

// compactionDue tells whether enough has been said since the last compaction. The caller holds c.mu.
func (c *conversation) compactionDue() bool {
	if c.SessionID == "" || c.Compacted > len(c.Messages) {
		return false
	}
	exchanges := 0
	for _, m := range c.Messages[c.Compacted:] {
		if m.Role == roleUser {
			exchanges++
		}
	}
	return exchanges >= compactEvery
}

// compact has Claude compact the session so far, to free its context, and tells whether it did. The
// caller holds c.turn, so that no turn goes on a session being rewritten.
func (s *Service) compact(ctx context.Context, c *conversation) bool {
	c.mu.Lock()
	session, resumeAt, dir := c.SessionID, c.Resume, c.agent.Dir
	// Whatever happens, the next try is a whole span of exchanges away.
	c.Compacted = len(c.Messages)
	c.mu.Unlock()
	if session == "" {
		return false
	}
	c.compacting.Store(true)
	defer c.compacting.Store(false)
	if c.agent.Workdir != nil {
		var err error
		if dir, err = c.agent.Workdir(c.id); err != nil {
			slog.Warn(fmt.Sprintf("chat %s: compaction: %v", c.id, err))
			return false
		}
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	system, err := c.systemText()
	if err != nil {
		slog.Warn(fmt.Sprintf("chat %s: compaction: %v", c.id, err))
		return false
	}
	reply, err := s.claude.Ask(ctx, claude.Request{Prompt: "/compact", SessionID: session, ResumeAt: resumeAt, Dir: dir, System: system}, func(string) {})
	if err != nil {
		slog.Warn(fmt.Sprintf("chat %s: compaction: %v", c.id, err))
		return false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if reply.SessionID != "" {
		c.SessionID = reply.SessionID
	}
	c.Resume = ""
	if err := c.save(); err != nil {
		slog.Warn("failure", "err", err)
	}
	return true
}

package chat

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/a-h/templ"
	"github.com/coder/websocket"

	"digital-aristotle/claude"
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
		log.Print(err)
		return
	}
	defer conn.CloseNow()
	conn.SetReadLimit(1 << 20)
	// A turn outlives its connection: closing the tab must not lose the answer.
	ctx := context.WithoutCancel(r.Context())
	send := func(fragment templ.Component) {
		var buf bytes.Buffer
		if err := fragment.Render(ctx, &buf); err != nil {
			log.Print(err)
			return
		}
		write, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		_ = conn.Write(write, websocket.MessageText, buf.Bytes()) // the client may be gone
	}
	for {
		_, data, err := conn.Read(r.Context())
		if err != nil {
			return
		}
		var form struct {
			Prompt string `json:"prompt"`
		}
		if json.Unmarshal(data, &form) != nil || strings.TrimSpace(form.Prompt) == "" {
			continue
		}
		s.ask(ctx, c, strings.TrimSpace(form.Prompt), send)
	}
}

const refresh = 60 * time.Millisecond // between two renderings of a streamed answer

func (s *Service) ask(ctx context.Context, c *conversation, prompt string, send func(templ.Component)) {
	c.turn.Lock()
	defer c.turn.Unlock()
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()

	c.mu.Lock()
	session, id := c.SessionID, c.dom+"-answer-"+strconv.FormatInt(time.Now().UnixNano(), 36)
	c.mu.Unlock()

	question := message{Role: roleUser, Text: prompt}
	// Saved at once: leaving the page must not lose it.
	c.mu.Lock()
	c.Messages = append(c.Messages, question)
	if err := c.save(); err != nil {
		log.Print(err)
	}
	c.mu.Unlock()
	send(turn(c.dom, question, id))
	fail := func(err error) {
		log.Print(err)
		send(update(id, message{Role: roleError, Text: "Claude n'a pas pu répondre. Renvoie ton message ; si cela continue, préviens un administrateur. (" + err.Error() + ")"}, false))
	}
	sent, system, err := c.compose(prompt, session == "")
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
	reply, err := s.claude.Ask(ctx, claude.Request{Prompt: sent, SessionID: session, Dir: dir, System: system}, func(text string) {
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
	answer := message{Role: roleAssistant, Text: reply.Text}
	send(update(id, view(answer), false))

	c.mu.Lock()
	defer c.mu.Unlock()
	c.SessionID = reply.SessionID
	c.Messages = append(c.Messages, answer)
	if err := c.save(); err != nil {
		log.Print(err)
	}
}

// compose is what Claude receives for a prompt.
func (c *conversation) compose(prompt string, first bool) (sent, system string, err error) {
	sent, system = prompt, c.agent.system()
	if c.agent.System != nil {
		about, err := c.agent.System(c.id)
		if err != nil {
			return "", "", err
		}
		system += "\n\n" + about
	}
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
	c.SessionID, c.Messages = "", nil
	if err := c.save(); err != nil {
		log.Print(err)
		http.Error(w, "conversation not saved", http.StatusInternalServerError)
	}
}

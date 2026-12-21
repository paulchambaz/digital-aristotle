package chat

import (
	"strconv"
	"sync/atomic"
	"time"
)

// A question already answered can be changed: the conversation goes back to just before it, on the
// page and in the session of Claude (claude.Request.ResumeAt), then the new version is asked. What
// the agent did in the meantime (a level saved, a file written) stays done.

var questions atomic.Int64

// newID names a question, so that the page can say which one to go back to.
func newID() string {
	return strconv.FormatInt(time.Now().UnixNano(), 36) + "-" + strconv.FormatInt(questions.Add(1), 36)
}

// point is where the session of Claude goes back to so that the question i is asked again.
type point struct {
	session, at string // "" for a new session
}

// rewindable tells where to go back to for the question at index i, if one can. The caller holds c.mu.
func (c *conversation) rewindable(i int) (point, bool) {
	if i < 0 || i >= len(c.Messages) || c.Messages[i].Role != roleUser || c.Messages[i].ID == "" {
		return point{}, false
	}
	return c.resumeBefore(i)
}

// resumeBefore is the state of the session after the messages before index i. The caller holds c.mu.
func (c *conversation) resumeBefore(i int) (point, bool) {
	for j := i - 1; j >= 0; j-- {
		if m := c.Messages[j]; m.Role == roleAssistant {
			// An answer of another session, or kept before answers were marked, cannot be gone back to.
			if m.Mark == "" || m.Session != c.SessionID {
				return point{}, false
			}
			return point{c.SessionID, m.Mark}, true
		}
	}
	// Nothing answered before: a new session, unless a summary of what came before stands in it.
	return point{}, !c.Restarted
}

// find is the index of the question id, -1 if there is none. The caller holds c.mu.
func (c *conversation) find(id string) int {
	for i, m := range c.Messages {
		if id != "" && m.ID == id && m.Role == roleUser {
			return i
		}
	}
	return -1
}

// views are the messages as the page shows them, the questions that can be changed marked.
// The caller holds c.mu.
func (c *conversation) views(messages []message, base string) []message {
	out := make([]message, len(messages))
	dir := ""
	if c.agent.Trace {
		dir = c.workdir()
	}
	for i, m := range messages {
		out[i] = view(m)
		out[i].Base, out[i].Dir = base, dir
		if m.Role == roleUser {
			_, out[i].Editable = c.rewindable(i)
		}
	}
	return out
}

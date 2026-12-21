package chat

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"
	"time"

	"github.com/a-h/templ"
)

// Agent is a Claude with its own instructions, skill and working directory.
type Agent struct {
	Name         string
	Instructions string // AGENTS.md
	Skill        string // SKILL.md, active from the first message
	Dir          string // working directory of claude
	// Workdir, if set, gives a conversation its own working directory instead.
	Workdir func(id string) (string, error)
	// The functions below are optional and receive the id of the conversation.

	// Allow refuses a conversation.
	Allow func(id string) error
	// System is added to the instructions: what the conversation is about.
	System func(id string) (string, error)
	// Context is joined to every message sent, without showing in the
	// conversation: what may change after the session has started. first is set
	// until the session exists.
	Context func(id string, first bool) (string, error)
	// Start, if set, makes the agent speak first: it is sent as a hidden
	// message when an empty conversation opens.
	Start string
	// Speaker is how the page calls the agent while it answers; "Claude" by default.
	Speaker string
	// Anims, if set, are the reactions an answer may start with, as <anim=name>.
	Anims []string
	// After, if set, gives a fragment sent to the page after each turn, to
	// refresh what the turn may have changed.
	After func(ctx context.Context, id string) (templ.Component, error)
	// Aside, if set, is the label of a button beside Send, for the page to open what stands beside the
	// conversation (the sheet of the lesson): it carries data-pane-toggle for the script of the page.
	Aside string
	// Voice, if set, is the path of the page that writes down what the student says: the field
	// gets a button to dictate, and holding the space bar dictates too.
	Voice string
	// Quick are shortcuts under the field, for what the student says often.
	Quick []Quick
	// Title, if set, heads the conversation, with Intro under it.
	Title, Intro string
	// Trace shows everything Claude does, as the terminal of Claude Code would: what it writes, the
	// tools it calls and what they answer, the work of its sub-agents. Claude is told that it is
	// seen. A question sent during a turn shows as waiting, and the turn can be stopped.
	Trace bool
	// Timeout is how long a turn may last; ten minutes when zero.
	Timeout time.Duration
}

// workdir is the working directory of a conversation, "" if it cannot be had.
func (c *conversation) workdir() string {
	if c.agent.Workdir == nil {
		return c.agent.Dir
	}
	dir, err := c.agent.Workdir(c.id)
	if err != nil {
		return ""
	}
	return dir
}

// Quick is a button under the field of the conversation: one click sends Say, or puts Draft in
// the field to be completed.
type Quick struct {
	Label string
	Say   string
	Draft string
	Hint  string // what it does, as a tooltip
}

func (a Agent) speaker() string {
	if a.Speaker == "" {
		return "Claude"
	}
	return a.Speaker
}

// LoadAgent reads <name>/AGENTS.md and the optional <name>/SKILL.md. Dir is left
// to the caller.
func LoadAgent(fsys fs.FS, name string) (Agent, error) {
	read := func(file string) (string, error) {
		data, err := fs.ReadFile(fsys, path.Join(name, file))
		return strings.TrimSpace(string(data)), err
	}
	a := Agent{Name: name}
	var err error
	if a.Instructions, err = read("AGENTS.md"); err != nil {
		return a, fmt.Errorf("agent %s: %w", name, err)
	}
	if a.Skill, err = read("SKILL.md"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return a, fmt.Errorf("agent %s: %w", name, err)
	}
	return a, nil
}

// system is what the agent adds to the system prompt. Claude Code would only
// load a skill on demand, so it is given in full instead.
func (a Agent) system() string {
	s := a.Instructions
	if a.Skill != "" {
		s += "\n\n# Active skill\n\nFollow this skill for the whole conversation.\n\n" + a.Skill
	}
	return s
}

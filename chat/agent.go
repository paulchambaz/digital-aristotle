package chat

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"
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

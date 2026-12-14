package chat

import (
	"regexp"
	"slices"
	"strings"
)

// An answer may start with <anim=name>: the reaction Aristotle plays while it is read. The tag
// never reaches the page; the name is checked against the agent's list.
var animTag = regexp.MustCompile(`^\s*<anim\s*=\s*"?([a-z_]+)"?\s*/?>\s*`)

const animOpen = "<anim="

// splitAnim returns the reaction at the start of text and the text without its tag. pending is
// set while the start of text may still become a tag, so that nothing of it is shown yet.
func splitAnim(text string) (name, rest string, pending bool) {
	if m := animTag.FindStringSubmatch(text); m != nil {
		return m[1], text[len(m[0]):], false
	}
	t := strings.TrimLeft(text, " \t\r\n")
	if t == "" {
		return "", text, false
	}
	if strings.HasPrefix(animOpen, t) || (strings.HasPrefix(t, animOpen) && !strings.Contains(t, ">") && len(t) < 40) {
		return "", "", true
	}
	return "", text, false
}

// known keeps the name only if the agent lists it.
func (a Agent) known(name string) string {
	if slices.Contains(a.Anims, name) {
		return name
	}
	return ""
}

// lastAnim is the reaction of the latest answer, which the page replays when it opens.
func lastAnim(messages []message) string {
	for i := len(messages) - 1; i >= 0; i-- {
		if messages[i].Role == roleAssistant {
			return messages[i].Anim
		}
	}
	return ""
}

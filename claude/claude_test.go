package claude

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	delta := func(kind, text string) string {
		return `{"type":"stream_event","event":{"type":"content_block_delta","delta":{"type":"` + kind + `","text":"` + text + `"}}}` + "\n"
	}
	ok := `{"type":"system","subtype":"init"}
` + delta("thinking_delta", "hmm") + delta("text_delta", "je cherche") +
		`{"type":"stream_event","event":{"type":"content_block_start","content_block":{"type":"tool_use"}}}
` + delta("input_json_delta", "ls") + delta("text_delta", "sal") + delta("text_delta", "ve") + `{"type":"assistant","message":{}}
{"type":"result","subtype":"success","result":"salve","session_id":"abc"}
`
	var seen []string
	got, err := parse(strings.NewReader(ok), func(s string) { seen = append(seen, s) })
	if err != nil || got != (Reply{Text: "salve", SessionID: "abc"}) {
		t.Fatalf("got %+v, %v", got, err)
	}
	if want := []string{"je cherche", "", "sal", "salve"}; !slices.Equal(seen, want) {
		t.Errorf("streamed %q, want %q", seen, want)
	}
	for _, bad := range []string{"", "noise\n", `{"type":"result","subtype":"success","is_error":true,"result":"Not logged in"}`} {
		if _, err := parse(strings.NewReader(bad), func(string) {}); err == nil {
			t.Errorf("%q: no error", bad)
		}
	}
}

func TestEnviron(t *testing.T) {
	got := environ([]string{"HOME=/h", "ANTHROPIC_API_KEY=x", "CLAUDECODE=1", "ANTHROPIC_AUTH_TOKEN=y"})
	if len(got) != 1 || got[0] != "HOME=/h" {
		t.Fatal(got)
	}
}

func TestConfinedArgs(t *testing.T) {
	c := Client{Bin: "claude"}
	free := strings.Join(c.args(Request{}), " ")
	if !strings.Contains(free, "--dangerously-skip-permissions") {
		t.Error("the usual tutor lost its tools:", free)
	}
	shut := strings.Join(c.args(Request{Confined: true}), " ")
	if strings.Contains(shut, "dangerously") || !strings.Contains(shut, "--tools Read,Edit,Write,Glob,Grep") || !strings.Contains(shut, "acceptEdits") {
		t.Error("a confined request is not confined:", shut)
	}
	if strings.Contains(shut, "Bash") {
		t.Error("a shell for a confined request:", shut)
	}
}

func TestModelChoice(t *testing.T) {
	path := filepath.Join(t.TempDir(), "model")
	m := NewModel(path, "")
	if err := m.Set("gpt-4"); err == nil {
		t.Fatal("unknown model accepted")
	}
	if err := m.Set("claude-haiku-5-5"); err != nil {
		t.Fatal(err)
	}
	if got := NewModel(path, "").ID(); got != "claude-haiku-5-5" {
		t.Fatal("not kept:", got)
	}
	args := Client{Model: m}.args(Request{})
	if !slices.Contains(args, "claude-haiku-5-5") {
		t.Fatal(args)
	}
	if slices.Contains((Client{}).args(Request{}), "--model") {
		t.Fatal("model asked without a choice")
	}
}

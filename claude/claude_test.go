package claude

import (
	"os"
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
` + delta("input_json_delta", "ls") + delta("text_delta", "sal") + delta("text_delta", "ve") + `{"type":"assistant","uuid":"u1","message":{}}
{"type":"assistant","uuid":"sub","parent_tool_use_id":"t1","message":{}}
{"type":"assistant","uuid":"u2","message":{}}
{"type":"result","subtype":"success","result":"salve","session_id":"abc"}
`
	var seen []string
	got, err := parse(strings.NewReader(ok), func(s string) { seen = append(seen, s) }, nil)
	if err != nil || got != (Reply{Text: "salve", SessionID: "abc", Last: "u2"}) {
		t.Fatalf("got %+v, %v", got, err)
	}
	if want := []string{"je cherche", "", "sal", "salve"}; !slices.Equal(seen, want) {
		t.Errorf("streamed %q, want %q", seen, want)
	}
	for _, bad := range []string{"", "noise\n", `{"type":"result","subtype":"success","is_error":true,"result":"Not logged in"}`} {
		if _, err := parse(strings.NewReader(bad), func(string) {}, nil); err == nil {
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

func TestModelArgument(t *testing.T) {
	if !slices.Contains(Client{Model: "claude-haiku-5-5"}.args(Request{}), "claude-haiku-5-5") {
		t.Fatal("model not asked")
	}
	if slices.Contains((Client{}).args(Request{}), "--model") {
		t.Fatal("model asked without a choice")
	}
}

func TestImages(t *testing.T) {
	req := Request{Prompt: "Que vois-tu ?", Images: []Image{{MediaType: "image/png", Data: []byte{1, 2, 3}}}}
	if !slices.Contains((Client{}).args(req), "stream-json") || slices.Contains((Client{}).args(Request{}), "--input-format") {
		t.Fatal("input format")
	}
	in, err := req.input()
	if err != nil {
		t.Fatal(err)
	}
	want := `{"message":{"content":[{"type":"image","source":{"type":"base64","media_type":"image/png","data":"AQID"}},{"type":"text","text":"Que vois-tu ?"}],"role":"user"},"type":"user"}` + "\n"
	if in != want {
		t.Fatalf("got %s", in)
	}
	if plain, _ := (Request{Prompt: "ave"}).input(); plain != "ave" {
		t.Fatal(plain)
	}
}

func TestResumeAt(t *testing.T) {
	args := strings.Join((Client{}).args(Request{SessionID: "s", ResumeAt: "u"}), " ")
	if !strings.Contains(args, "--resume s --resume-session-at u") {
		t.Fatal(args)
	}
	if strings.Contains(strings.Join((Client{}).args(Request{ResumeAt: "u"}), " "), "resume") {
		t.Fatal("a point to go back to without a session")
	}
}

// TestTrace reads a real turn whose sub-agent worked in the background: Claude answered once it was
// launched, then again when it ended. Both answers are kept, and every step is traced.
func TestTrace(t *testing.T) {
	f, err := os.Open("testdata/trace.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var steps []Step
	var streamed []string
	got, err := parse(f, func(s string) { streamed = append(streamed, s) }, func(s Step) { steps = append(steps, s) })
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got.Text, "en arrière-plan") || !strings.Contains(got.Text, "contient « bonjour »") {
		t.Errorf("text %q: an answer is missing", got.Text)
	}
	if got.SessionID != "d055e908-967f-4709-a40a-a68d8485f734" || got.Last == "" || got.Turns != 4 || got.Tokens != 658 || got.Cost < 0.004 {
		t.Errorf("reply %+v", got)
	}
	kinds := ""
	for _, s := range steps {
		kinds += s.Kind[:2] + "/" + s.Tool + " "
	}
	const agent = "toolu_016HUHV1gpVc7pWeo5ncp7th"
	var sub, done, write bool
	for _, s := range steps {
		switch {
		case s.Kind == StepTool && s.Tool == "Read":
			sub = s.Parent == agent && strings.Contains(string(s.Input), "a.txt")
		case s.Kind == StepDone:
			done = s.ID == agent && s.Status == "completed" && s.Text == "bonjour"
		case s.Kind == StepResult && strings.HasPrefix(s.Text, "File created"):
			write = s.Parent == ""
		}
	}
	if !sub || !done || !write {
		t.Errorf("steps %s: sub-agent read %v, its end %v, the write answered %v", kinds, sub, done, write)
	}
	if steps[0].Kind != StepTool || steps[0].Tool != "Agent" || steps[0].ID != agent {
		t.Errorf("first step %+v", steps[0])
	}
	// The text of the last answer was streamed, then left the stream once it was a whole step.
	if len(streamed) < 2 || streamed[len(streamed)-1] != "" || !strings.Contains(streamed[len(streamed)-2], "bonjour") {
		t.Errorf("streamed %q", streamed)
	}
}

func TestClip(t *testing.T) {
	if got := clip("ééé", 3); got != "é\n…" {
		t.Errorf("clip = %q", got)
	}
	big := `{"file_path":"x","content":"` + strings.Repeat("a", maxInput) + `"}`
	if got := shortInput([]byte(big)); len(got) > maxField+100 || !strings.Contains(string(got), `"file_path":"x"`) {
		t.Errorf("shortInput kept %d bytes", len(got))
	}
}

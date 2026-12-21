package chat

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"

	"digital-aristotle/claude"
)

// tracing does what Claude does with a sub-agent working in the background, and stops on a
// "long" prompt until it is cancelled.
type tracing struct {
	mu       sync.Mutex
	requests []claude.Request
}

func (f *tracing) Ask(ctx context.Context, req claude.Request, onText func(string)) (claude.Reply, error) {
	f.mu.Lock()
	f.requests = append(f.requests, req)
	f.mu.Unlock()
	step := func(s claude.Step) {
		if req.Trace != nil {
			req.Trace(s)
		}
	}
	input := func(v any) json.RawMessage {
		data, _ := json.Marshal(v)
		return data
	}
	if strings.Contains(req.Prompt, "long") {
		step(claude.Step{Kind: claude.StepTool, ID: "b1", Tool: "Bash", Input: input(map[string]string{"command": "sleep 99", "description": "Attend"})})
		<-ctx.Done()
		return claude.Reply{SessionID: "s-long", Last: "m-long"}, ctx.Err()
	}
	step(claude.Step{Kind: claude.StepTool, ID: "a1", Tool: "Agent", Input: input(map[string]string{"description": "Lire la leçon", "subagent_type": "general-purpose"})})
	step(claude.Step{Kind: claude.StepResult, ID: "a1", Text: "Async agent launched successfully."})
	step(claude.Step{Kind: claude.StepTool, ID: "r1", Parent: "a1", Tool: "Read", Input: input(map[string]string{"file_path": "/w/cours/a.typ"})})
	step(claude.Step{Kind: claude.StepResult, ID: "r1", Parent: "a1", Text: "1\tLa première déclinaison"})
	step(claude.Step{Kind: claude.StepProgress, ID: "a1", Text: "Lit a.typ"})
	step(claude.Step{Kind: claude.StepDone, ID: "a1", Status: "completed", Text: "La leçon parle de *rosa*."})
	step(claude.Step{Kind: claude.StepTool, ID: "e1", Tool: "Edit", Input: input(map[string]string{"file_path": "/w/TODO.md", "old_string": "- [ ] lire", "new_string": "- [x] lire"})})
	step(claude.Step{Kind: claude.StepResult, ID: "e1", Text: "ok"})
	onText("C'est lu")
	onText("")
	step(claude.Step{Kind: claude.StepText, Text: "C'est lu."})
	return claude.Reply{Text: "C'est lu.", SessionID: "s", Last: "m", Cost: 0.84, Turns: 3, Tokens: 41200}, nil
}

func traced(t *testing.T) (*Service, *tracing) {
	t.Helper()
	f := &tracing{}
	s, err := New(f, t.TempDir(), "/chat",
		Agent{Name: "builder", Instructions: "x", Dir: "/w", Trace: true},
		Agent{Name: "tutor", Instructions: "x", Dir: "/w"})
	if err != nil {
		t.Fatal(err)
	}
	return s, f
}

func TestTraceShown(t *testing.T) {
	s, f := traced(t)
	page := talk(t, s, "/chat/builder/one/ws", "lis")
	for _, want := range []string{
		`class="trace-agent"`, "Lire la leçon", "general-purpose", // the sub-agent
		"cours/a.typ", "La première déclinaison", // its work, from the working directory
		"Lit a.typ", "terminé", "<em>rosa</em>", // where it stands, then its report
		`data-op="-"`, "- [x] lire", // the edit
		"C'est lu.", "0,84 $", "41 k tokens", "3 tours",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %q", want)
		}
	}
	if strings.Contains(page, "Async agent launched") {
		t.Error("the launch of the sub-agent shows as its report")
	}
	if r := f.requests[0]; !r.Visible || r.Trace == nil {
		t.Errorf("Claude is not told it is seen: %+v", r)
	}

	// Kept: a page opened later shows the same turn.
	c, _ := s.conversation("builder", "one")
	c.mu.Lock()
	kept := c.Messages[1]
	c.mu.Unlock()
	if len(kept.Steps) != 8 || kept.Stats == nil || kept.Stats.Turns != 3 {
		t.Fatalf("kept %+v", kept)
	}
	html := render(t, s, "builder", "one")
	if !strings.Contains(html, "cours/a.typ") || !strings.Contains(html, "<em>rosa</em>") || !strings.Contains(html, `data-state="ok"`) {
		t.Fatal(html)
	}

	// A student sees answers only, and Claude is not told otherwise.
	talk(t, s, "/chat/tutor/one/ws", "lis")
	if r := f.requests[1]; r.Visible || r.Trace != nil {
		t.Errorf("a student's Claude is traced: %+v", r)
	}
}

// page is a page open on a conversation.
type page struct {
	t    *testing.T
	conn *websocket.Conn
	seen strings.Builder
}

func open(t *testing.T, server *httptest.Server, path string) *page {
	t.Helper()
	conn, _, err := websocket.Dial(t.Context(), server.URL+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.CloseNow() })
	return &page{t: t, conn: conn}
}

func (p *page) say(payload string) {
	p.t.Helper()
	if err := p.conn.Write(p.t.Context(), websocket.MessageText, []byte(payload)); err != nil {
		p.t.Fatal(err)
	}
}

// until reads until the page has received want, and gives what it received.
func (p *page) until(want string) string {
	p.t.Helper()
	ctx, cancel := context.WithTimeout(p.t.Context(), 5*time.Second)
	defer cancel()
	for !strings.Contains(p.seen.String(), want) {
		_, data, err := p.conn.Read(ctx)
		if err != nil {
			p.t.Fatalf("waiting for %q: %v\n%s", want, err, p.seen.String())
		}
		p.seen.Write(data)
	}
	return p.seen.String()
}

func TestStopAndQueue(t *testing.T) {
	s, f := traced(t)
	mux := http.NewServeMux()
	s.Mount(mux)
	server := httptest.NewServer(mux)
	defer server.Close()
	const path = "/chat/builder/one/ws"

	first := open(t, server, path)
	first.say(`{"prompt":"un long travail"}`)
	first.until("sleep 99")

	// Opened during the turn: the page shows it, and can stop it.
	html := render(t, s, "builder", "one")
	if !strings.Contains(html, "sleep 99") || !strings.Contains(html, "data-stop") {
		t.Fatal("a page opened now does not show the turn:", html)
	}
	second := open(t, server, path)
	second.until("sleep 99")

	// A question asked meanwhile waits its turn, on every page.
	first.say(`{"prompt":"et après"}`)
	second.until("En attente")

	second.say(`{"stop":"1"}`)
	got := first.until("Interrompu")
	if !strings.Contains(got, "sleep 99") {
		t.Fatal(got)
	}
	first.until("C'est lu.") // then the question that waited

	c, _ := s.conversation("builder", "one")
	c.turn.Lock()
	defer c.turn.Unlock()
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.Messages) != 4 || !c.Messages[1].Stopped || len(c.Messages[1].Steps) != 1 || c.Messages[1].Mark != "m-long" {
		t.Fatalf("messages %+v", c.Messages)
	}
	// The question that waited went on with the session of the turn that was stopped.
	if r := f.requests[1]; r.SessionID != "s-long" || r.ResumeAt != "" {
		t.Fatalf("asked %+v", r)
	}
}

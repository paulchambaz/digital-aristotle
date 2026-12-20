package chat

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/coder/websocket"

	"digital-aristotle/claude"
)

type fake struct{ requests []claude.Request }

func (f *fake) Ask(_ context.Context, req claude.Request, onText func(string)) (claude.Reply, error) {
	f.requests = append(f.requests, req)
	onText("**sal")
	return claude.Reply{Text: "**salve** <script>x</script>", SessionID: "s-" + req.Dir}, nil
}

// talk sends a prompt on the socket and reads until the answer is complete.
func talk(t *testing.T, s *Service, path, prompt string) string {
	t.Helper()
	return send(t, s, path, `{"prompt":"`+prompt+`","HEADERS":{}}`)
}

// send is talk with the whole message of the page, as JSON.
func send(t *testing.T, s *Service, path, payload string) string {
	t.Helper()
	mux := http.NewServeMux()
	s.Mount(mux)
	server := httptest.NewServer(mux)
	defer server.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	conn, _, err := websocket.Dial(ctx, server.URL+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.CloseNow()
	if err := conn.Write(ctx, websocket.MessageText, []byte(payload)); err != nil {
		t.Fatal(err)
	}
	var all strings.Builder
	for !strings.Contains(all.String(), "data-done") {
		_, data, err := conn.Read(ctx)
		if err != nil {
			t.Fatal(err)
		}
		all.Write(data)
	}
	parts := strings.Split(path, "/")
	c, err := s.conversation(parts[2], parts[3])
	if err != nil {
		t.Fatal(err)
	}
	c.turn.Lock() // wait for the history to be written
	defer c.turn.Unlock()
	return all.String()
}

func render(t *testing.T, s *Service, agent, id string) string {
	t.Helper()
	var b strings.Builder
	if err := s.Widget(agent, id).Render(t.Context(), &b); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestService(t *testing.T) {
	files := fstest.MapFS{
		"tutor/AGENTS.md": {Data: []byte("Be strict.")},
		"tutor/SKILL.md":  {Data: []byte("Ask questions.")},
		"bare/AGENTS.md":  {Data: []byte("Be brief.")},
	}
	var agents []Agent
	for _, name := range []string{"tutor", "bare"} {
		a, err := LoadAgent(files, name)
		if err != nil {
			t.Fatal(err)
		}
		a.Dir = name
		agents = append(agents, a)
	}
	dir, f := t.TempDir(), &fake{}
	s, err := New(f, dir, "/chat", agents...)
	if err != nil {
		t.Fatal(err)
	}

	body := talk(t, s, "/chat/tutor/one/ws", "ave")
	if !strings.Contains(body, "**sal") || !strings.Contains(body, "<strong>salve</strong>") || strings.Contains(body, "<script>x") {
		t.Fatal(body)
	}
	talk(t, s, "/chat/tutor/one/ws", "iterum")
	talk(t, s, "/chat/bare/one/ws", "alibi")
	r := f.requests
	if r[0].SessionID != "" || r[1].SessionID != "s-tutor" || r[2].SessionID != "" || r[2].Dir != "bare" {
		t.Fatalf("sessions mixed up: %+v", r)
	}
	if !strings.Contains(r[0].System, "Be strict.") || !strings.Contains(r[0].System, "Ask questions.") || strings.Contains(r[2].System, "skill") {
		t.Fatalf("wrong instructions: %q / %q", r[0].System, r[2].System)
	}

	again, err := New(f, dir, "/chat", agents...)
	if err != nil {
		t.Fatal(err)
	}
	if html := render(t, again, "tutor", "one"); !strings.Contains(html, "iterum") || strings.Contains(html, "alibi") {
		t.Fatal(html)
	}
	mux := http.NewServeMux()
	again.Mount(mux)
	post := func(path string) int {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, path, nil))
		return rec.Code
	}
	if code := post("/chat/tutor/one/reset"); code != http.StatusOK || strings.Contains(render(t, again, "tutor", "one"), "iterum") {
		t.Fatal("not reset", code)
	}
	for _, path := range []string{"/chat/nobody/one/reset", "/chat/tutor/Bad.Id/reset"} {
		if code := post(path); code != http.StatusNotFound {
			t.Errorf("%s: %d", path, code)
		}
	}
}

func TestContext(t *testing.T) {
	f := &fake{}
	s, err := New(f, t.TempDir(), "/chat", Agent{Name: "tutor", Dir: "d",
		Allow: func(id string) error {
			if id == "no" {
				return errors.New("refused")
			}
			return nil
		},
		System:  func(id string) (string, error) { return "about " + id, nil },
		Context: func(id string, first bool) (string, error) { return fmt.Sprint("GATE: BLOCKED ", first), nil }})
	if err != nil {
		t.Fatal(err)
	}
	talk(t, s, "/chat/tutor/one/ws", "ave")
	if got := f.requests[0].Prompt; !strings.Contains(got, "GATE: BLOCKED") || !strings.HasSuffix(got, "ave") {
		t.Errorf("prompt %q", got)
	}
	talk(t, s, "/chat/tutor/one/ws", "iterum")
	r := f.requests
	if !strings.Contains(r[0].System, "about one") || !strings.Contains(r[0].Prompt, "true") || !strings.Contains(r[1].Prompt, "false") {
		t.Errorf("requests %+v", r)
	}
	if _, err := s.conversation("tutor", "no"); !errors.Is(err, errUnknown) {
		t.Errorf("not refused: %v", err)
	}
	if body := render(t, s, "tutor", "one"); strings.Contains(body, "GATE") {
		t.Errorf("the context shows in the conversation: %s", body)
	}
}

// A long session is compacted by itself, after an answer: the old messages leave the page, and no
// summary shows.
func TestAutoCompaction(t *testing.T) {
	files := fstest.MapFS{"tutor/AGENTS.md": {Data: []byte("Be strict.")}}
	a, err := LoadAgent(files, "tutor")
	if err != nil {
		t.Fatal(err)
	}
	a.Dir = "tutor"
	f := &fake{}
	s, err := New(f, t.TempDir(), "/chat", a)
	if err != nil {
		t.Fatal(err)
	}
	compactions := func() (n int) {
		for _, r := range f.requests {
			if r.Prompt == "/compact" {
				n++
			}
		}
		return n
	}
	for i := 1; i < compactEvery; i++ {
		body := talk(t, s, "/chat/tutor/one/ws", fmt.Sprintf("q%d", i))
		if compactions() != 0 || strings.Contains(strings.ToLower(body), "compact") {
			t.Fatalf("compacted after %d exchanges, or told the page", i)
		}
	}
	body := talk(t, s, "/chat/tutor/one/ws", "dernière")
	if compactions() != 1 {
		t.Fatalf("one compaction after %d exchanges, got %d", compactEvery, compactions())
	}
	if strings.Contains(strings.ToLower(body), "compact") || strings.Contains(render(t, s, "tutor", "one"), "q1") {
		t.Error("the old messages are gone, and the page does not mention the summary")
	}
	// The count starts again from there, and the session goes on from the summary.
	talk(t, s, "/chat/tutor/one/ws", "encore")
	if compactions() != 1 {
		t.Fatal("compacted again at once")
	}
	last := f.requests[len(f.requests)-1]
	if last.SessionID == "" {
		t.Error("the conversation went on without its session")
	}
	// A conversation that is wiped counts from zero.
	c, _ := s.conversation("tutor", "one")
	c.turn.Lock()
	c.mu.Lock()
	c.SessionID, c.Messages, c.Compacted = "", nil, 0
	due := c.compactionDue()
	c.mu.Unlock()
	c.turn.Unlock()
	if due {
		t.Error("nothing to compact in an empty conversation")
	}
}

func TestVoiceButton(t *testing.T) {
	for _, tc := range []struct {
		voice string
		want  bool
	}{{"", false}, {"/voice", true}} {
		s, err := New(&fake{}, t.TempDir(), "/chat", Agent{Name: "tutor", Dir: "d", Voice: tc.voice})
		if err != nil {
			t.Fatal(err)
		}
		html := render(t, s, "tutor", "lecon-1")
		if got := strings.Contains(html, "data-voice-toggle"); got != tc.want {
			t.Errorf("Voice %q: button %v, want %v", tc.voice, got, tc.want)
		}
		if got := strings.Contains(html, `data-voice-url="/voice?node=lecon-1"`); got != tc.want {
			t.Errorf("Voice %q: url %v, want %v\n%s", tc.voice, got, tc.want, html)
		}
	}
}

type slow struct{ release chan struct{} }

func (f slow) Ask(_ context.Context, req claude.Request, _ func(string)) (claude.Reply, error) {
	if strings.Contains(req.Prompt, "premier") {
		<-f.release
	}
	return claude.Reply{Text: "re: " + req.Prompt}, nil
}

// A question sent while the tutor answers is shown at once, and answered after the first one.
func TestQueuedQuestion(t *testing.T) {
	files := fstest.MapFS{"tutor/AGENTS.md": {Data: []byte("Be strict.")}}
	a, err := LoadAgent(files, "tutor")
	if err != nil {
		t.Fatal(err)
	}
	a.Dir = "tutor"
	f := slow{release: make(chan struct{})}
	s, err := New(f, t.TempDir(), "/chat", a)
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	s.Mount(mux)
	server := httptest.NewServer(mux)
	defer server.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	conn, _, err := websocket.Dial(ctx, server.URL+"/chat/tutor/one/ws", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.CloseNow()
	for _, p := range []string{"premier", "second"} {
		if err := conn.Write(ctx, websocket.MessageText, []byte(`{"prompt":"`+p+`"}`)); err != nil {
			t.Fatal(err)
		}
	}
	var all strings.Builder
	read := func(until string) {
		for !strings.Contains(all.String(), until) {
			_, data, err := conn.Read(ctx)
			if err != nil {
				t.Fatalf("%v\n%s", err, all.String())
			}
			all.Write(data)
		}
	}
	read("second") // shown while the first answer is still awaited
	if strings.Contains(all.String(), "re: premier") {
		t.Fatal("answered before it was released")
	}
	close(f.release)
	read("re: second")
	if strings.Index(all.String(), "re: premier") > strings.Index(all.String(), "re: second") {
		t.Fatal("answers out of order")
	}
}

// The student may ask for a compaction with the button or with /compact.
func TestAskedCompaction(t *testing.T) {
	files := fstest.MapFS{"tutor/AGENTS.md": {Data: []byte("Be strict.")}}
	a, err := LoadAgent(files, "tutor")
	if err != nil {
		t.Fatal(err)
	}
	a.Dir = "tutor"
	f := &fake{}
	s, err := New(f, t.TempDir(), "/chat", a)
	if err != nil {
		t.Fatal(err)
	}
	talk(t, s, "/chat/tutor/one/ws", "bonjour")
	for _, message := range []string{`{"prompt":"/compact"}`, `{"compact":"1"}`} {
		mux := http.NewServeMux()
		s.Mount(mux)
		server := httptest.NewServer(mux)
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		conn, _, err := websocket.Dial(ctx, server.URL+"/chat/tutor/one/ws", nil)
		if err != nil {
			t.Fatal(err)
		}
		if err := conn.Write(ctx, websocket.MessageText, []byte(message)); err != nil {
			t.Fatal(err)
		}
		var all strings.Builder
		for !strings.Contains(all.String(), `hx-swap-oob="innerHTML"`) {
			_, data, err := conn.Read(ctx)
			if err != nil {
				t.Fatalf("%s: %v (%s)", message, err, all.String())
			}
			all.Write(data)
		}
		conn.CloseNow()
		server.Close()
		cancel()
		if body := render(t, s, "tutor", "one"); strings.Contains(body, "bonjour") {
			t.Errorf("%s: the old messages stay", message)
		}
		talk(t, s, "/chat/tutor/one/ws", "bonjour")
	}
	n := 0
	for _, r := range f.requests {
		if r.Prompt == "/compact" {
			n++
		}
	}
	if n != 2 {
		t.Errorf("%d compactions, want 2", n)
	}
}

func TestPastedImage(t *testing.T) {
	a := Agent{Name: "tutor", Instructions: "Be strict.", Dir: "tutor"}
	dir, f := t.TempDir(), &fake{}
	s, err := New(f, dir, "/chat", a)
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	s.Mount(mux)
	upload := func(data []byte) (int, string) {
		var body bytes.Buffer
		form := multipart.NewWriter(&body)
		w, _ := form.CreateFormFile("image", "image")
		w.Write(data)
		form.Close()
		req := httptest.NewRequest(http.MethodPost, "/chat/tutor/one/image", &body)
		req.Header.Set("Content-Type", form.FormDataContentType())
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		var got struct{ Name string }
		_ = json.Unmarshal(rec.Body.Bytes(), &got)
		return rec.Code, got.Name
	}
	png := append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 64)...)
	code, name := upload(png)
	if code != http.StatusOK || !imageName.MatchString(name) || !strings.HasSuffix(name, ".png") {
		t.Fatalf("upload: %d %q", code, name)
	}
	if code, _ := upload([]byte("#!/bin/sh\necho no")); code != http.StatusUnsupportedMediaType {
		t.Fatalf("a script was taken as a picture: %d", code)
	}

	// Only the pictures of this conversation go; a forged name is dropped.
	page := send(t, s, "/chat/tutor/one/ws", `{"prompt":"","images":"`+name+`,../../secret.png,`+strings.Repeat("0", 32)+`.png"}`)
	if !strings.Contains(page, "/chat/tutor/one/image/"+name) {
		t.Fatal("the picture is not in the question:", page)
	}
	req := f.requests[0]
	if len(req.Images) != 1 || req.Images[0].MediaType != "image/png" || !bytes.Equal(req.Images[0].Data, png) {
		t.Fatalf("Claude did not get the picture: %+v", req.Images)
	}
	if html := render(t, s, "tutor", "one"); !strings.Contains(html, "/chat/tutor/one/image/"+name) {
		t.Fatal("the picture is not kept in the history")
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/chat/tutor/one/image/"+name, nil))
	if rec.Code != http.StatusOK || !bytes.Equal(rec.Body.Bytes(), png) {
		t.Fatalf("served: %d", rec.Code)
	}

	// A new conversation forgets the pictures.
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/chat/tutor/one/reset", nil))
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/chat/tutor/one/image/"+name, nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("picture kept after a reset: %d", rec.Code)
	}
}

// marking answers like Claude: each with the id of its last message, and fails on "panne".
type marking struct {
	requests []claude.Request
}

func (f *marking) Ask(_ context.Context, req claude.Request, onText func(string)) (claude.Reply, error) {
	f.requests = append(f.requests, req)
	if strings.Contains(req.Prompt, "panne") {
		return claude.Reply{}, errors.New("down")
	}
	n := fmt.Sprint(len(f.requests))
	return claude.Reply{Text: "r" + n, SessionID: "s", Last: "m" + n}, nil
}

func TestRewind(t *testing.T) {
	f := &marking{}
	s, err := New(f, t.TempDir(), "/chat", Agent{Name: "tutor", Instructions: "x", Dir: "d"})
	if err != nil {
		t.Fatal(err)
	}
	const path = "/chat/tutor/one/ws"
	for _, p := range []string{"un", "deux", "trois"} {
		talk(t, s, path, p)
	}
	c, _ := s.conversation("tutor", "one")
	texts := func() string {
		c.mu.Lock()
		defer c.mu.Unlock()
		var out []string
		for _, m := range c.Messages {
			out = append(out, m.Text)
		}
		return strings.Join(out, " ")
	}
	id := func(i int) string {
		c.mu.Lock()
		defer c.mu.Unlock()
		return c.Messages[i].ID
	}
	last := func() claude.Request { return f.requests[len(f.requests)-1] }

	// Back to "deux": Claude resumes after the answer to "un".
	page := send(t, s, path, `{"prompt":"deux bis","rewind":"`+id(2)+`"}`)
	if got := last(); got.SessionID != "s" || got.ResumeAt != "m1" {
		t.Fatalf("resumed at %+v", got)
	}
	if texts() != "un r1 deux bis r4" {
		t.Fatal(texts())
	}
	if strings.Contains(page, "trois") || !strings.Contains(page, `data-id="`+id(0)+`"`) {
		t.Fatal("the page still shows what was forgotten:", page)
	}

	// Back to the first question: a new session.
	send(t, s, path, `{"prompt":"un bis","rewind":"`+id(0)+`"}`)
	if got := last(); got.SessionID != "" || got.ResumeAt != "" {
		t.Fatalf("not a new session: %+v", got)
	}
	if texts() != "un bis r5" {
		t.Fatal(texts())
	}

	// A question that does not exist is refused, and nothing is asked.
	asked := len(f.requests)
	if page := send(t, s, path, `{"prompt":"x","rewind":"nope"}`); !strings.Contains(page, cannotRewind) || len(f.requests) != asked {
		t.Fatal("rewound to nothing:", page)
	}

	// A failed answer after going back keeps the point to resume at for the next turn.
	talk(t, s, path, "deux")
	send(t, s, path, `{"prompt":"panne","rewind":"`+id(2)+`"}`)
	talk(t, s, path, "encore")
	if got := last(); got.ResumeAt != "m5" {
		t.Fatalf("the session went on from the forgotten answer: %+v", got)
	}
	talk(t, s, path, "puis")
	if got := last(); got.ResumeAt != "" {
		t.Fatalf("still going back: %+v", got)
	}
}

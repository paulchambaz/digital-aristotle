package voice

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func wav() []byte {
	b := make([]byte, 64)
	copy(b, "RIFF")
	copy(b[8:], "WAVE")
	return b
}

func fake(t *testing.T, text, want string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/inference" {
			t.Errorf("path %q", r.URL.Path)
		}
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Error(err)
		}
		if r.FormValue("language") != want || r.FormValue("prompt") != "" {
			t.Errorf("fields %v", r.MultipartForm.Value)
		}
		if _, _, err := r.FormFile("file"); err != nil {
			t.Error(err)
		}
		io.WriteString(w, `{"text":"`+text+`"}`)
	}))
}

func TestTranscribe(t *testing.T) {
	srv := fake(t, " [BLANK_AUDIO] Bonjour   le monde (musique) ", "la")
	defer srv.Close()
	got, err := Client{URL: srv.URL}.Transcribe(t.Context(), wav(), "la")
	if err != nil || got != "Bonjour le monde" {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestClean(t *testing.T) {
	for in, want := range map[string]string{
		"[BLANK_AUDIO]":    "",
		" ♪ la la ♪ salut": "salut",
		"Sous-titres réalisés par la communauté d'Amara.org": "",
		"l'ablatif de rosa": "l'ablatif de rosa",
	} {
		if got := Clean(in); got != want {
			t.Errorf("Clean(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestHandler(t *testing.T) {
	srv := fake(t, "salut", "fr")
	defer srv.Close()
	h := Handler(Client{URL: srv.URL})

	post := func(body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "/voice", strings.NewReader(body))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	if w := post(string(wav())); w.Code != 200 || !strings.Contains(w.Body.String(), `"salut"`) {
		t.Errorf("valid: %d %s", w.Code, w.Body)
	}
	if w := post("pas du son"); w.Code != http.StatusBadRequest {
		t.Errorf("not a wav: %d", w.Code)
	}
	r := httptest.NewRequest("POST", "/voice?lang=klingon", strings.NewReader(string(wav())))
	if w := httptest.NewRecorder(); func() int { h.ServeHTTP(w, r); return w.Code }() != http.StatusBadRequest {
		t.Error("unknown language accepted")
	}
}

func TestHandlerDown(t *testing.T) {
	srv := fake(t, "x", "fr")
	srv.Close()
	w := httptest.NewRecorder()
	Handler(Client{URL: srv.URL}).ServeHTTP(w, httptest.NewRequest("POST", "/voice", strings.NewReader(string(wav()))))
	if w.Code != http.StatusBadGateway || !strings.Contains(w.Body.String(), "just whisper") {
		t.Errorf("down: %d %s", w.Code, w.Body)
	}
}

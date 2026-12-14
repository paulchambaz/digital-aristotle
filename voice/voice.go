// Package voice turns what the student says into text, with a Whisper server that runs on this machine
// (whisper.cpp's whisper-server): the sound never leaves it.
package voice

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"
)

const (
	maxBody = 4 << 20 // bytes of one segment: about two minutes of 16 kHz mono
	timeout = 60 * time.Second
)

// Language is what the student may speak, by the code Whisper knows it with.
type Language struct{ Code, Name string }

// Languages are the choices of the page; the first one is the default.
var Languages = []Language{{"fr", "Français"}, {"en", "English"}, {"la", "Latin"}, {"es", "Español"}, {"de", "Deutsch"}, {"it", "Italiano"}}

// Valid tells whether code is one of Languages.
func Valid(code string) bool {
	return slices.ContainsFunc(Languages, func(l Language) bool { return l.Code == code })
}

// Client talks to a whisper-server.
type Client struct {
	URL  string       // of the server, without the path: http://127.0.0.1:8178
	HTTP *http.Client // http.DefaultClient with a timeout when nil
}

// ErrDown is returned when the server does not answer.
var ErrDown = errors.New("Whisper ne répond pas : lance « just whisper »")

// Transcribe returns the text of a WAV file spoken in lang, one of Languages. Whisper is given nothing
// else: a hint, which it reads as what was said before, made it complete short sounds with its words.
func (c Client) Transcribe(ctx context.Context, wav []byte, lang string) (string, error) {
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	file, err := w.CreateFormFile("file", "voice.wav")
	if err != nil {
		return "", err
	}
	if _, err := file.Write(wav); err != nil {
		return "", err
	}
	for k, v := range map[string]string{"response_format": "json", "language": lang, "temperature": "0"} {
		if err := w.WriteField(k, v); err != nil {
			return "", err
		}
	}
	if err := w.Close(); err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(c.URL, "/")+"/inference", &body)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", w.FormDataContentType())
	client := c.HTTP
	if client == nil {
		client = http.DefaultClient
	}
	res, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("%w (%v)", ErrDown, err)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return "", err
	}
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("whisper: %s: %s", res.Status, strings.TrimSpace(string(data)))
	}
	var out struct {
		Text  string `json:"text"`
		Error string `json:"error"`
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return "", fmt.Errorf("whisper: unreadable answer: %w", err)
	}
	if out.Error != "" {
		return "", fmt.Errorf("whisper: %s", out.Error)
	}
	return Clean(out.Text), nil
}

// Whisper writes sounds and silences between brackets, and invents a few phrases over silence.
var marks = regexp.MustCompile(`\[[^\]]*\]|\([^)]*\)|♪[^♪]*♪|\*[^*]*\*`)

var invented = []string{"sous-titres réalisés par la communauté d'amara.org", "sous-titrage st' 501", "merci d'avoir regardé cette vidéo"}

// Clean removes what Whisper writes that was not said.
func Clean(text string) string {
	text = strings.Join(strings.Fields(marks.ReplaceAllString(text, " ")), " ")
	low := strings.ToLower(strings.TrimRight(text, " .!"))
	for _, s := range invented {
		if low == s {
			return ""
		}
	}
	return text
}

// Handler answers POST with the WAV of a segment, in the body, by {"text": …}. The language is the
// "lang" parameter, one of Languages.
func Handler(c Client) http.Handler {
	return http.NewCrossOriginProtection().Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reply := func(status int, v any) {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Cache-Control", "no-store")
			w.WriteHeader(status)
			_ = json.NewEncoder(w).Encode(v)
		}
		wav, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
		if err != nil {
			reply(http.StatusRequestEntityTooLarge, map[string]string{"error": "Enregistrement trop long."})
			return
		}
		if len(wav) < 44 || string(wav[:4]) != "RIFF" || string(wav[8:12]) != "WAVE" {
			reply(http.StatusBadRequest, map[string]string{"error": "Ce n'est pas un fichier WAV."})
			return
		}
		lang := r.URL.Query().Get("lang")
		if lang == "" {
			lang = Languages[0].Code
		}
		if !Valid(lang) {
			reply(http.StatusBadRequest, map[string]string{"error": "Langue inconnue."})
			return
		}
		text, err := c.Transcribe(r.Context(), wav, lang)
		if err != nil {
			slog.Warn(fmt.Sprintf("voice: %v", err))
			msg := "La transcription a échoué."
			if errors.Is(err, ErrDown) {
				msg = ErrDown.Error() + "."
			}
			reply(http.StatusBadGateway, map[string]string{"error": msg})
			return
		}
		reply(http.StatusOK, map[string]string{"text": text})
	}))
}

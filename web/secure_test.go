package web

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func get(remote, proto, forwarded string) *http.Request {
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = remote
	if proto != "" {
		r.Header.Set("X-Forwarded-Proto", proto)
	}
	if forwarded != "" {
		r.Header.Set("X-Forwarded-For", forwarded)
	}
	return r
}

func TestSecureHeaders(t *testing.T) {
	h := Secure(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	for _, c := range []struct {
		name string
		r    *http.Request
		hsts bool
	}{
		{"local", get("127.0.0.1:1", "", ""), false},
		{"proxy", get("10.0.0.2:1", "https", ""), true},
		{"forged", get("203.0.113.9:1", "https", ""), false},
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, c.r)
		if got := w.Header().Get("Strict-Transport-Security") != ""; got != c.hsts {
			t.Errorf("%s: hsts = %v", c.name, got)
		}
		for _, k := range []string{"Content-Security-Policy", "X-Frame-Options", "X-Content-Type-Options"} {
			if w.Header().Get(k) == "" {
				t.Errorf("%s: no %s", c.name, k)
			}
		}
	}
}

func TestClient(t *testing.T) {
	for _, c := range []struct {
		r    *http.Request
		want string
	}{
		{get("127.0.0.1:1", "", "198.51.100.7"), "198.51.100.7"},
		{get("127.0.0.1:1", "", "1.1.1.1, 198.51.100.7"), "198.51.100.7"},
		{get("203.0.113.9:1", "", "198.51.100.7"), "203.0.113.9"},
		{get("127.0.0.1:1", "", ""), "127.0.0.1"},
	} {
		if got := Client(c.r); got != c.want {
			t.Errorf("Client = %q, want %q", got, c.want)
		}
	}
}

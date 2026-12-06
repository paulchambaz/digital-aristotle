package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRoutes(t *testing.T) {
	for path, want := range map[string]int{
		"/":                   http.StatusOK,
		"/assets/app.css":     http.StatusOK,
		"/assets/htmx.min.js": http.StatusOK,
		"/missing":            http.StatusNotFound,
	} {
		rec := httptest.NewRecorder()
		routes().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != want {
			t.Errorf("%s: got %d, want %d", path, rec.Code, want)
		}
	}
}

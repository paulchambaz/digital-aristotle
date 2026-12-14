package web

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAssetCaching(t *testing.T) {
	h := AssetHandler()
	get := func(path, etag string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		if etag != "" {
			req.Header.Set("If-None-Match", etag)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	for path, want := range map[string]string{
		"/mascot/aristotle.glb": "public, max-age=31536000",
		"/app.js":               "no-cache",
	} {
		rec := get(path, "")
		if rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != want || rec.Header().Get("ETag") == "" {
			t.Fatal(path, rec.Code, rec.Header())
		}
		if again := get(path, rec.Header().Get("ETag")); again.Code != http.StatusNotModified || again.Body.Len() != 0 {
			t.Fatal(path, "sent again:", again.Code, again.Body.Len())
		}
	}
	if get("/nope.js", "").Code != http.StatusNotFound || get("/../site.go", "").Code != http.StatusNotFound {
		t.Fatal("missing file served")
	}
}

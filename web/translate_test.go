package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTranslate(t *testing.T) {
	table := map[string]string{"Cartes": "Chartae", "Mes matières": "Disciplinae meae", "Tu as l'air <bien>": "Salve & vale", "Chercher": "Quaere", "Fermer": "Claude"}
	page := `<!doctype html><html><body><a href="/cards" title="Cartes">
		Mes matières</a> <p>Cartes <b>Cartes</b></p><input placeholder="Chercher" value="Cartes"><button aria-label="Fermer">x</button>
		<script>var x = "Cartes"</script><textarea>Cartes</textarea><!-- Cartes --><p>Tu as l'air &lt;bien&gt;</p><p>Cartes de vocabulaire</p></body></html>`
	got := string(Translate(table, []byte(page)))
	for _, want := range []string{`title="Chartae"`, "\n\t\tDisciplinae meae</a>", "<p>Chartae <b>Chartae</b></p>", `placeholder="Quaere" value="Cartes"`, `aria-label="Claude"`, `var x = "Cartes"`, "<textarea>Cartes</textarea>", "<!-- Cartes -->", "<p>Salve &amp; vale</p>", "<p>Cartes de vocabulaire</p>"} {
		if !strings.Contains(got, want) {
			t.Errorf("without %q:\n%s", want, got)
		}
	}
	if string(Translate(nil, []byte(page))) != page {
		t.Error("an empty table changes the page")
	}
}

func TestInterface(t *testing.T) {
	page := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/data" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"a":"Cartes"}`))
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Content-Length", "99")
		w.WriteHeader(http.StatusTeapot)
		_, _ = w.Write([]byte(`<p>Cartes</p>`))
	})
	h := Interface(page, func(*http.Request) map[string]string { return map[string]string{"Cartes": "Chartae"} })
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != http.StatusTeapot || rec.Body.String() != "<p>Chartae</p>" || rec.Header().Get("Content-Length") != "" {
		t.Fatal(rec.Code, rec.Body, rec.Header())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/data", nil))
	if rec.Body.String() != `{"a":"Cartes"}` {
		t.Fatal("not a page, translated:", rec.Body)
	}
}

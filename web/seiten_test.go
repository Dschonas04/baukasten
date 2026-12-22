package web

import (
	"html/template"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

var probe = fstest.MapFS{
	"web/layout.html":          {Data: []byte(`{{template "nav" .}}{{template "inhalt" .}}`)},
	"web/nav.html":             {Data: []byte(`{{define "nav"}}{{kuerzel .Name}}|{{end}}`)},
	"web/seiten/start.html":    {Data: []byte(`{{define "inhalt"}}{{mehrzahl .Zahl "Seite" "Seiten"}} {{eigen}}{{end}}`)},
	"web/statisch/zeichen.svg": {Data: []byte(`<svg/>`)},
}

func TestVorlagen(t *testing.T) {
	v := LadeVorlagen(probe, template.FuncMap{"eigen": func() string { return "ja" }})
	w := httptest.NewRecorder()
	v.Ausgeben(w, "start", map[string]any{"Name": "Ada Lovelace Byron", "Zahl": 3})
	if w.Body.String() != "AL|3 Seiten ja" {
		t.Errorf("Seite: %q", w.Body)
	}
	w = httptest.NewRecorder()
	v.Ausgeben(w, "fehlt", nil)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("fehlende Seite: %d", w.Code)
	}
}

func TestSeit(t *testing.T) {
	for d, soll := range map[time.Duration]string{
		time.Second: "gerade eben", 5 * time.Minute: "vor 5 min", 3 * time.Hour: "vor 3 h",
		25 * time.Hour: "vor 1 Tag", 49 * time.Hour: "vor 2 Tagen",
	} {
		if ist := Seit(time.Now().Add(-d)); ist != soll {
			t.Errorf("%v: %q, erwartet %q", d, ist, soll)
		}
	}
}

func TestStatischUndLogo(t *testing.T) {
	for pfad, h := range map[string]http.Handler{"/statisch/zeichen.svg": Statisch(probe), "/favicon.ico": Logo(probe)} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", pfad, nil))
		if w.Code != 200 || w.Body.String() != "<svg/>" || !strings.HasPrefix(w.Header().Get("Content-Type"), "image/svg") || w.Header().Get("Cache-Control") != "no-cache" {
			t.Errorf("%s: %d %q %v", pfad, w.Code, w.Body, w.Header())
		}
	}
}

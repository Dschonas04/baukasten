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

func TestRahmenAusDemBaukasten(t *testing.T) {
	app := fstest.MapFS{
		"web/nav.html":          {Data: []byte(`{{define "start"}}/admin{{end}}{{define "nav"}}<a href="/x">X</a>{{end}}`)},
		"web/seiten/start.html": {Data: []byte(`{{define "inhalt"}}Hallo{{end}}`)},
		"web/statisch/stil.css": {Data: []byte(`a{}`)},
	}
	type nutzer struct{ Name, Nutzer string }
	w := httptest.NewRecorder()
	LadeVorlagen(app, nil).Ausgeben(w, "start", map[string]any{"App": "Probe", "Titel": "Start", "Nutzer": nutzer{"Ada L", "ada"}, "Hinweis": "", "Fehler": ""})
	for _, soll := range []string{"<title>Start · Probe</title>", `class="marke" href="/admin"`, "Hallo", `href="/statisch/basis.css"`, `<a href="/x">X</a>`} {
		if !strings.Contains(w.Body.String(), soll) {
			t.Errorf("%q fehlt", soll)
		}
	}
	h := Statisch(app)
	for pfad, soll := range map[string]string{"basis.css": "--kopf", "darstellung.js": "data-grundton", "stil.css": "a{}"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/statisch/"+pfad, nil))
		if w.Code != 200 || !strings.Contains(w.Body.String(), soll) {
			t.Errorf("%s: %d", pfad, w.Code)
		}
	}
}

func TestSymbol(t *testing.T) {
	s, err := Symbol("menu")
	if err != nil || !strings.HasPrefix(string(s), "<svg") {
		t.Fatalf("Symbol menu: %q, %v", s, err)
	}
	if _, err := Symbol("gibtesnicht"); err == nil {
		t.Fatal("unbekanntes Symbol muss ein Fehler sein")
	}
}

package web

import (
	"embed"
	"encoding/json"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Funktionen für die Seitenvorlagen: Datum, Zeitabstand, Mehrzahl, Kürzel, Symbole, JSON.
func Funktionen() template.FuncMap {
	return template.FuncMap{
		"datum": func(t any) string {
			switch v := t.(type) {
			case time.Time:
				if !v.IsZero() {
					return v.Local().Format("02.01.2006 15:04")
				}
			case *time.Time:
				if v != nil {
					return v.Local().Format("02.01.2006 15:04")
				}
			}
			return ""
		},
		"tag": func(t time.Time) string { return t.Local().Format("02.01.2006") },
		// feld: Wert für ein datetime-local-Feld.
		"feld": func(t *time.Time) string {
			if t == nil {
				return ""
			}
			return t.Local().Format("2006-01-02T15:04")
		},
		"seit":     Seit,
		"gleich":   func(a, b any) bool { return a == b },
		"mehrzahl": Mehrzahl,
		"kuerzel":  Kuerzel,
		"symbol":   Symbol,
		"json": func(v any) template.JS {
			b, _ := json.Marshal(v)
			return template.JS(b)
		},
		"mehrzeilig": func(s string) template.HTML {
			return template.HTML(strings.ReplaceAll(template.HTMLEscapeString(s), "\n", "<br>"))
		},
	}
}

// Seit sagt, wie lange etwas her ist: „vor 5 min“, „vor 2 Tagen“.
func Seit(t time.Time) string {
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "gerade eben"
	case d < time.Hour:
		return "vor " + strconv.Itoa(int(d.Minutes())) + " min"
	case d < 24*time.Hour:
		return "vor " + strconv.Itoa(int(d.Hours())) + " h"
	}
	return "vor " + Mehrzahl(int(d.Hours()/24), "Tag", "Tagen")
}

// Mehrzahl schreibt die Zahl mit dem passenden Wort: „1 Seite“, „3 Seiten“.
func Mehrzahl(n int, eins, viele string) string {
	if n == 1 {
		return "1 " + eins
	}
	return strconv.Itoa(n) + " " + viele
}

// Kuerzel nimmt bis zu zwei Anfangsbuchstaben für das runde Namenszeichen.
func Kuerzel(name string) string {
	var k []rune
	for _, wort := range strings.Fields(name) {
		if len(k) < 2 {
			k = append(k, []rune(wort)[0])
		}
	}
	return strings.ToUpper(string(k))
}

// symbole sind Linien-Symbole von Lucide (ISC, siehe symbole/LICENSE).
//
//go:embed symbole
var symbole embed.FS

// Symbol gibt ein Symbol aus web/symbole als SVG in der Schriftfarbe zurück:
// {{symbol "download"}}. Ein falscher Name ist ein Fehler in der Vorlage.
func Symbol(name string) (template.HTML, error) {
	b, err := symbole.ReadFile("symbole/" + name + ".svg")
	return template.HTML(strings.TrimSpace(string(b))), err
}

// basis ist das gemeinsame Aussehen: Rahmen, Stil und das Skript für Hell/Dunkel,
// Akzent und Seitenleiste. Die Apps bringen nur noch mit, was sie davon unterscheidet.
//
//go:embed basis
var basis embed.FS

// Vorlagen hält je Seite ein Template aus dem Rahmen, web/nav.html und der Seite
// selbst aus web/seiten.
type Vorlagen map[string]*template.Template

// LadeVorlagen liest alle Seiten aus dem eingebetteten Ordner. mehr ergänzt
// oder ersetzt Funktionen und darf nil sein. Der Rahmen kommt aus dem Baukasten,
// außer die App hat ein eigenes web/layout.html. Führt die Startseite nicht auf
// „/“, legt nav.html das mit {{define "start"}} fest.
func LadeVorlagen(dateien fs.FS, mehr template.FuncMap) Vorlagen {
	seiten, err := fs.Glob(dateien, "web/seiten/*.html")
	if err != nil {
		log.Fatal(err)
	}
	rahmen, ort := fs.FS(basis), "basis/layout.html"
	if _, err := fs.Stat(dateien, "web/layout.html"); err == nil {
		rahmen, ort = dateien, "web/layout.html"
	}
	v := Vorlagen{}
	for _, s := range seiten {
		name := strings.TrimSuffix(strings.TrimPrefix(s, "web/seiten/"), ".html")
		t := template.Must(template.New("layout.html").Funcs(Funktionen()).Funcs(mehr).ParseFS(rahmen, ort))
		v[name] = template.Must(t.ParseFS(dateien, "web/nav.html", s))
	}
	return v
}

// Ausgeben schreibt eine Seite mit ihren Daten.
func (v Vorlagen) Ausgeben(w http.ResponseWriter, seite string, daten any) {
	t, ok := v[seite]
	if !ok {
		http.Error(w, "Seite fehlt: "+seite, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := t.Execute(w, daten); err != nil {
		log.Printf("Vorlage %s: %v", seite, err)
	}
}

// Statisch liefert web/statisch unter /statisch/ aus, dazu basis.css und
// darstellung.js aus dem Baukasten. Der Browser fragt jedes
// Mal nach, ob sich etwas geändert hat: nach einem Update passt alles zusammen.
func Statisch(dateien fs.FS) http.Handler {
	sub, err := fs.Sub(dateien, "web/statisch")
	if err != nil {
		log.Fatal(err)
	}
	auslieferung := http.StripPrefix("/statisch/", http.FileServerFS(sub))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		if n := strings.TrimPrefix(r.URL.Path, "/statisch/"); n == "basis.css" || n == "darstellung.js" {
			http.ServeFileFS(w, r, basis, "basis/"+n)
			return
		}
		auslieferung.ServeHTTP(w, r)
	})
}

// Logo liefert web/statisch/zeichen.svg, für /favicon.svg und /favicon.ico.
func Logo(dateien fs.FS) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		b, err := fs.ReadFile(dateien, "web/statisch/zeichen.svg")
		if err != nil {
			http.Error(w, "Zeichen fehlt", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "image/svg+xml")
		w.Header().Set("Cache-Control", "no-cache")
		_, _ = w.Write(b)
	}
}

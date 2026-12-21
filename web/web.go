// Package web enthält, was jede Web-App des Baukastens neben der Anmeldung
// braucht: Formularschutz, Sicherheitskopfzeilen, JSON-Antworten und den
// Zugangsschutz vor der Einrichtung. Nur Standardbibliothek.
package web

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/Dschonas04/baukasten/sso"
)

// Umgebung liest eine Umgebungsvariable, leer ergibt die Vorgabe.
func Umgebung(name, vorgabe string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return vorgabe
}

// ---------- Formularschutz ----------

const formularKeks = "formular"

// FormToken: Double-Submit-Keks. Jedes Formular trägt den Wert als
// verstecktes Feld „token“, PruefeFormular vergleicht und prüft die Herkunft.
func FormToken(w http.ResponseWriter, r *http.Request) string {
	if k, err := r.Cookie(formularKeks); err == nil && len(k.Value) == 32 {
		return k.Value
	}
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	t := hex.EncodeToString(b)
	http.SetCookie(w, &http.Cookie{Name: formularKeks, Value: t, Path: "/", HttpOnly: true,
		Secure: sso.Sicher(r), SameSite: http.SameSiteLaxMode})
	return t
}

// PruefeFormular begrenzt den Inhalt auf 32 MiB und lehnt Formulare ohne
// passenden Token oder von fremder Herkunft mit 403 ab.
func PruefeFormular(w http.ResponseWriter, r *http.Request) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 32<<20)
	k, err := r.Cookie(formularKeks)
	if !sso.GleicheHerkunft(r) || err != nil || k.Value == "" || r.FormValue("token") != k.Value {
		http.Error(w, "Das Formular ist abgelaufen. Bitte die Seite neu laden.", http.StatusForbidden)
		return false
	}
	return true
}

// Zurueck leitet nach einem Formular weiter, mit kurzer Meldung im Parameter „hinweis“.
func Zurueck(w http.ResponseWriter, r *http.Request, ziel, hinweis string) {
	if hinweis != "" {
		if strings.Contains(ziel, "?") {
			ziel += "&"
		} else {
			ziel += "?"
		}
		ziel += "hinweis=" + url.QueryEscape(hinweis)
	}
	http.Redirect(w, r, ziel, http.StatusSeeOther)
}

// AlsJSON schreibt v als JSON mit Statuscode.
func AlsJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

// InhaltZuerst liest die ganze Anfrage (höchstens 64 KiB), bevor Rechte
// geprüft werden. Sonst könnte ein langsam geschicktes Formular den Entzug
// seiner Rechte überdauern.
func InhaltZuerst(w http.ResponseWriter, r *http.Request) bool {
	if r.Method == http.MethodGet || r.Method == http.MethodHead || r.Body == nil {
		return true
	}
	b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<16))
	if err != nil {
		http.Error(w, "Die Anfrage ist unvollständig oder zu groß", http.StatusBadRequest)
		return false
	}
	r.Body = io.NopCloser(bytes.NewReader(b))
	return true
}

// ---------- Kopfzeilen ----------

// CSPStandard gilt, wenn ein Handler keine eigene Content-Security-Policy setzt.
var CSPStandard = "default-src 'self'; img-src 'self' data: https:; style-src 'self' 'unsafe-inline'; script-src 'self'; frame-ancestors 'self'"

// Sicherheitskopf setzt nosniff, Referrer-Policy, X-Frame-Options und eine
// CSP. Vom Handler schon gesetzte Werte für Frame-Optionen und CSP bleiben.
func Sicherheitskopf(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		k := w.Header()
		k.Set("X-Content-Type-Options", "nosniff")
		k.Set("Referrer-Policy", "same-origin")
		if k.Get("X-Frame-Options") == "" {
			k.Set("X-Frame-Options", "SAMEORIGIN")
		}
		if k.Get("Content-Security-Policy") == "" {
			k.Set("Content-Security-Policy", CSPStandard)
		}
		next.ServeHTTP(w, r)
	})
}

// NurAngemeldet schützt die App. Solange weder SSO noch ein Konto
// eingerichtet ist, führt jeder Weg zur Einrichtung des ersten Kontos: eine
// frisch gestartete App ist nie offen.
func NurAngemeldet(s *sso.SSO, n http.Handler) http.Handler {
	geschuetzt := s.Schutz(n)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.Geschuetzt() && !s.Notaus() && !s.IstFrei(r.URL.Path) {
			if strings.HasPrefix(r.URL.Path, "/api/") {
				AlsJSON(w, http.StatusUnauthorized, map[string]string{"fehler": "Anmeldung noch nicht eingerichtet"})
				return
			}
			http.Redirect(w, r, "/sso/konten?"+r.URL.RawQuery, http.StatusFound)
			return
		}
		geschuetzt.ServeHTTP(w, r)
	})
}

// Gesund antwortet „ok“, für Docker-Healthchecks.
func Gesund(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok\n")) }

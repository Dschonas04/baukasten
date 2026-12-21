package web

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Dschonas04/baukasten/sso"
)

func TestFormular(t *testing.T) {
	w := httptest.NewRecorder()
	tok := FormToken(w, httptest.NewRequest("GET", "/", nil))
	if len(tok) != 32 {
		t.Fatalf("Token: %q", tok)
	}
	keks := w.Result().Cookies()[0]
	senden := func(wert string, herkunft string) int {
		r := httptest.NewRequest("POST", "http://app.test/x", strings.NewReader(url.Values{"token": {wert}}.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("Origin", herkunft)
		r.AddCookie(keks)
		w := httptest.NewRecorder()
		if PruefeFormular(w, r) {
			return 200
		}
		return w.Code
	}
	if c := senden(tok, "http://app.test"); c != 200 {
		t.Fatalf("gültig abgelehnt: %d", c)
	}
	if c := senden("falsch", "http://app.test"); c != 403 {
		t.Fatalf("falscher Token: %d", c)
	}
	if c := senden(tok, "http://boese.test"); c != 403 {
		t.Fatalf("fremde Herkunft: %d", c)
	}
}

func TestKopfUndZurueck(t *testing.T) {
	w := httptest.NewRecorder()
	Sicherheitskopf(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'none'")
	})).ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	if w.Header().Get("X-Content-Type-Options") != "nosniff" || w.Header().Get("Content-Security-Policy") != "default-src 'none'" {
		t.Fatalf("Kopf: %v", w.Header())
	}
	w = httptest.NewRecorder()
	Zurueck(w, httptest.NewRequest("POST", "/", nil), "/liste?a=1", "Gespeichert & fertig")
	if w.Header().Get("Location") != "/liste?a=1&hinweis=Gespeichert+%26+fertig" {
		t.Fatalf("Ziel: %s", w.Header().Get("Location"))
	}
}

func TestNurAngemeldetOhneEinrichtung(t *testing.T) {
	s := sso.NeuesSSO("Test", filepath.Join(t.TempDir(), "sso.json"), "TEST_SSO_AUS")
	h := NurAngemeldet(s, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("drin")) }))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/api/x", nil))
	if w.Code != 401 {
		t.Fatalf("API offen: %d", w.Code)
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/seite", nil))
	if w.Code != 302 || !strings.HasPrefix(w.Header().Get("Location"), "/sso/konten") {
		t.Fatalf("Seite: %d %s", w.Code, w.Header().Get("Location"))
	}
}

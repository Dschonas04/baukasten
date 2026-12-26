package sso

import (
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// RFC 6238, Anhang B: Geheimnis "12345678901234567890", SHA1.
func TestTOTPVektoren(t *testing.T) {
	g := totpBase32.EncodeToString([]byte("12345678901234567890"))
	for _, f := range []struct {
		zeit int64
		soll string
	}{{59, "287082"}, {1111111109, "081804"}, {1234567890, "005924"}, {2000000000, "279037"}} {
		if ist, _ := totpCode(g, f.zeit/30); ist != f.soll {
			t.Fatalf("Zeit %d: %s, erwartet %s", f.zeit, ist, f.soll)
		}
	}
	jetzt := time.Unix(1111111109, 0)
	s := totpPruefen(g, "081804", 0, jetzt)
	if s == 0 || totpPruefen(g, "081804", s, jetzt) != 0 {
		t.Fatal("Code angenommen und Wiederholung abgelehnt erwartet")
	}
	if totpPruefen(g, "000000", 0, jetzt) != 0 || totpPruefen(g, "08180", 0, jetzt) != 0 {
		t.Fatal("falscher Code angenommen")
	}
}

func TestArgon2idUndAltePBKDF2(t *testing.T) {
	h := PasswortHash("geheim123")
	if !strings.HasPrefix(h, "$argon2id$v=19$") || PasswortVeraltet(h) {
		t.Fatalf("kein aktueller Argon2id-Hash: %s", h)
	}
	if !PasswortPruefen(h, "geheim123") || PasswortPruefen(h, "geheim124") {
		t.Fatal("Argon2id prüft falsch")
	}
	alt := "pbkdf2-sha256$1000$c2FsenNhbHpzYWx6$" + "x"
	if !PasswortVeraltet(alt) || PasswortPruefen(alt, "egal") {
		t.Fatal("kaputter alter Hash")
	}
	if PasswortPruefen("$argon2id$v=19$m=999999999,t=2,p=1$YQ$YQ", "x") {
		t.Fatal("unsinnige Werte angenommen")
	}
}

func TestAnmeldungMitTOTP(t *testing.T) {
	s := NeuesSSO("Test", filepath.Join(t.TempDir(), "sso.json"), "TEST_SSO_AUS")
	m := http.NewServeMux()
	s.Wege(m, ohneSchutz)
	m.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("drin")) })
	app := httptest.NewServer(s.Schutz(m))
	defer app.Close()
	jar, _ := cookiejar.New(nil)
	c := &http.Client{Jar: jar}
	konto := url.Values{"name": {"jonas"}, "passwort": {"geheim123"}, "wiederholung": {"geheim123"}}
	if res, err := c.PostForm(app.URL+"/sso/konten?code="+s.einrichtcode, konto); err != nil || res.StatusCode != 200 {
		t.Fatalf("anlegen: %v", err)
	}
	// Einrichten: Entwurf, dann Code bestätigen.
	if res, _ := c.PostForm(app.URL+"/sso/konten/totp", url.Values{"tun": {"neu"}}); res.StatusCode != 200 {
		t.Fatalf("neu: %d", res.StatusCode)
	}
	g := s.totpNeu["jonas"].geheimnis
	res, _ := c.Get(app.URL + "/sso/konten")
	buf := new(strings.Builder)
	_, _ = bufKopie(buf, res)
	if !strings.Contains(buf.String(), "<svg") {
		t.Fatal("kein QR-Code")
	}
	code, _ := totpCode(g, time.Now().Unix()/30)
	_, _ = c.PostForm(app.URL+"/sso/konten/totp", url.Values{"tun": {"an"}, "code": {code}})
	if k, _ := s.Konto("jonas"); k.TOTP != g {
		t.Fatal("TOTP nicht eingeschaltet")
	}
	if res, _ := c.Get(app.URL + "/"); res.Request.URL.Path != "/" {
		t.Fatal("der einrichtende Browser muss angemeldet bleiben")
	}
	// Neue Anmeldung: Passwort allein reicht nicht.
	jar2, _ := cookiejar.New(nil)
	c2 := &http.Client{Jar: jar2}
	res, _ = c2.PostForm(app.URL+"/sso/passwort", url.Values{"name": {"jonas"}, "passwort": {"geheim123"}})
	buf.Reset()
	_, _ = bufKopie(buf, res)
	if !strings.Contains(buf.String(), `name="code"`) {
		t.Fatal("keine Codeseite nach dem Passwort")
	}
	if res, _ := c2.Get(app.URL + "/"); res.Request.URL.Path != "/sso/seite" {
		t.Fatal("ohne Code angemeldet")
	}
	// Derselbe Code wie beim Einrichten gilt nicht noch einmal.
	_, _ = c2.PostForm(app.URL+"/sso/code", url.Values{"code": {code}})
	if res, _ := c2.Get(app.URL + "/"); res.Request.URL.Path != "/sso/seite" {
		t.Fatal("wiederholter Code angenommen")
	}
	neu, _ := totpCode(g, time.Now().Unix()/30+1)
	_, _ = c2.PostForm(app.URL+"/sso/code", url.Values{"code": {neu}})
	res, _ = c2.Get(app.URL + "/")
	buf.Reset()
	_, _ = bufKopie(buf, res)
	if buf.String() != "drin" {
		t.Fatal("mit richtigem Code nicht angemeldet")
	}
	// Neues Passwort behält den zweiten Faktor.
	_, _ = c2.PostForm(app.URL+"/sso/konten", url.Values{"name": {"jonas"}, "passwort": {"anderes123"}, "wiederholung": {"anderes123"}})
	if k, _ := s.Konto("jonas"); k.TOTP != g {
		t.Fatal("TOTP nach Passwortwechsel weg")
	}
}

func TestTOTPBremseNachPasswort(t *testing.T) {
	s := NeuesSSO("Test", filepath.Join(t.TempDir(), "sso.json"), "TEST_SSO_AUS")
	adresse := "192.0.2.1"
	for i := 0; i < ssoFehlJeAdresse-1; i++ {
		ok, _ := s.versuch("jonas", adresse) // falsche Codes
		if !ok {
			t.Fatal("zu früh gebremst")
		}
	}
	ok, gelungen := s.versuch("jonas", adresse) // richtiges Passwort
	if !ok {
		t.Fatal("Passwort gebremst")
	}
	gelungen()
	if ok, _ := s.versuch("jonas", adresse); !ok {
		t.Fatal("fünfter Versuch muss noch gehen")
	}
	if ok, _ := s.versuch("jonas", adresse); ok {
		t.Fatal("richtiges Passwort darf die Codefehler nicht löschen")
	}
	s.angemeldet("jonas", adresse)
	if ok, _ := s.versuch("jonas", adresse); !ok {
		t.Fatal("nach ganzer Anmeldung wieder frei")
	}
}

func TestTOTPAlteSitzungBleibtUngueltig(t *testing.T) {
	s := NeuesSSO("Test", filepath.Join(t.TempDir(), "sso.json"), "TEST_SSO_AUS")
	s.konten = []Konto{{Name: "jonas", Hash: PasswortHash("geheim123")}}
	k, _ := s.Konto("jonas")
	vorher := kontoStand(k)
	if !s.kontoStandPasst("jonas", vorher) {
		t.Fatal("Prüfung greift nicht: aktuelle Sitzung muss gelten")
	}
	for _, g := range []string{totpNeuesGeheimnis(), ""} { // an, dann aus
		if err := s.totpSetzen("jonas", g); err != nil {
			t.Fatal(err)
		}
		if s.kontoStandPasst("jonas", vorher) {
			t.Fatalf("alte Sitzung gilt wieder (TOTP %q)", g)
		}
	}
}

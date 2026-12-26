package sso

// Zweiter Faktor für eigene Konten: TOTP nach RFC 6238 (HMAC-SHA1, 6 Ziffern,
// 30 Sekunden), wie ihn jede Authenticator-App kennt. Eingerichtet wird er
// auf /sso/konten vom Konto selbst; beim Anmelden folgt nach dem Passwort
// eine zweite Seite für den Code.

import (
	"crypto/hmac"
	"crypto/sha1"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"rsc.io/qr"
)

const (
	totpSchrittDauer = 30
	totpZwischenKeks = "sso_zweiter_faktor"
	totpZwischenZeit = 5 * time.Minute
)

var totpBase32 = base32.StdEncoding.WithPadding(base32.NoPadding)

type totpEntwurf struct {
	geheimnis string
	bis       time.Time
}

// totpZwischen steht im Keks zwischen Passwort und Code.
type totpZwischen struct {
	Name  string `json:"n"`
	Stand string `json:"s"`
	Ziel  string `json:"z"`
	Bis   int64  `json:"b"`
}

func totpNeuesGeheimnis() string { return totpBase32.EncodeToString(ssoZufallsBytes(20)) }

func totpCode(geheimnis string, schritt int64) (string, bool) {
	schl, err := totpBase32.DecodeString(strings.ToUpper(geheimnis))
	if err != nil || len(schl) < 10 {
		return "", false
	}
	var b [8]byte
	binary.BigEndian.PutUint64(b[:], uint64(schritt))
	m := hmac.New(sha1.New, schl)
	m.Write(b[:])
	h := m.Sum(nil)
	o := h[len(h)-1] & 0x0f
	z := binary.BigEndian.Uint32(h[o:o+4]) & 0x7fffffff
	return fmt.Sprintf("%06d", z%1_000_000), true
}

// totpPruefen nimmt den Code für jetzt oder einen Schritt davor oder danach
// an, aber keinen Schritt zweimal. Ergebnis: angenommener Schritt, 0 = nein.
func totpPruefen(geheimnis, code string, letzter int64, jetzt time.Time) int64 {
	code = strings.ReplaceAll(strings.TrimSpace(code), " ", "")
	if len(code) != 6 {
		return 0
	}
	t := jetzt.Unix() / totpSchrittDauer
	var gefunden int64
	for _, d := range []int64{-1, 0, 1} {
		soll, ok := totpCode(geheimnis, t+d)
		if ok && subtle.ConstantTimeCompare([]byte(soll), []byte(code)) == 1 && t+d > letzter {
			gefunden = t + d
		}
	}
	return gefunden
}

func totpLink(app, name, geheimnis string) string {
	etikett := url.PathEscape(app + ":" + name)
	return "otpauth://totp/" + etikett + "?secret=" + geheimnis + "&issuer=" + url.QueryEscape(app) +
		"&algorithm=SHA1&digits=6&period=" + strconv.Itoa(totpSchrittDauer)
}

// totpQR zeichnet den Link als SVG: die Seite lädt keine fremden Bilder.
func totpQR(text string) string {
	c, err := qr.Encode(text, qr.M)
	if err != nil {
		return ""
	}
	n := c.Size
	var b strings.Builder
	fmt.Fprintf(&b, `<svg class="qr" xmlns="http://www.w3.org/2000/svg" viewBox="-4 -4 %d %d" width="200" height="200" shape-rendering="crispEdges" role="img" aria-label="QR-Code"><rect x="-4" y="-4" width="%d" height="%d" fill="#fff"/><path fill="#000" d="`, n+8, n+8, n+8, n+8)
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			if c.Black(x, y) {
				fmt.Fprintf(&b, "M%d %dh1v1h-1z", x, y)
			}
		}
	}
	b.WriteString(`"/></svg>`)
	return b.String()
}

// ---------- Anmelden: zweiter Schritt ----------

func (s *SSO) codeSeite(w http.ResponseWriter, code int, meldung string) {
	s.seite(w, ssoSeitenInhalt{Code: code, Unterzeile: "Code aus der Authenticator-App", Meldung: meldung,
		Roh: `<form method="post" action="/sso/code">` +
			`<label for="code">Bestätigungscode</label><input id="code" name="code" inputmode="numeric" pattern="[0-9 ]{6,7}" autocomplete="one-time-code" required autofocus>` +
			`<button class="knopf" type="submit">Bestätigen</button></form>` +
			`<p class="fuss"><a href="/sso/seite">Abbrechen</a></p>`})
}

// codeAnmelden: POST /sso/code nach dem Passwort.
func (s *SSO) codeAnmelden(w http.ResponseWriter, r *http.Request) {
	if !GleicheHerkunft(r) {
		s.fehlerSeite(w, "Die Anfrage kam nicht von dieser Seite.")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<12)
	if err := r.ParseForm(); err != nil {
		s.fehlerSeite(w, "Ungültige Angaben.")
		return
	}
	var z totpZwischen
	if !s.lesen(r, totpZwischenKeks, &z) || time.Now().Unix() > z.Bis {
		http.Redirect(w, r, "/sso/seite?ziel="+url.QueryEscape(z.Ziel), http.StatusFound)
		return
	}
	adresse := Adresse(r)
	erlaubt, gelungen := s.versuch(z.Name, adresse)
	if !erlaubt {
		log.Printf("sso: Code für %q von %s gebremst", z.Name, adresse)
		s.codeSeite(w, http.StatusTooManyRequests, "Zu viele Fehlversuche. Bitte in einer Viertelstunde noch einmal.")
		return
	}
	s.mu.Lock()
	var k Konto
	gut := false
	for i := range s.konten {
		if s.konten[i].Name != z.Name || s.konten[i].TOTP == "" ||
			subtle.ConstantTimeCompare([]byte(kontoStand(s.konten[i])), []byte(z.Stand)) != 1 {
			continue
		}
		if t := totpPruefen(s.konten[i].TOTP, r.PostForm.Get("code"), s.konten[i].TOTPSchritt, time.Now()); t > 0 {
			s.konten[i].TOTPSchritt = t
			k, gut = s.konten[i], true
		}
	}
	var err error
	if gut {
		err = s.sichern()
	}
	s.mu.Unlock()
	if !gut {
		log.Printf("sso: falscher Code für %q von %s", z.Name, adresse)
		s.codeSeite(w, http.StatusUnauthorized, "Der Code stimmt nicht.")
		return
	}
	if err != nil {
		// Ohne gespeicherten Schritt ließe sich der Code wiederholen.
		s.codeSeite(w, http.StatusInternalServerError, "Nicht gespeichert: "+err.Error())
		return
	}
	gelungen()
	s.angemeldet(z.Name, adresse)
	ssoLoeschen(w, r, s.keksName(totpZwischenKeks))
	s.LokalAnmelden(w, r, k)
	ziel := z.Ziel
	if ziel == "" {
		ziel = s.Startseite
	}
	http.Redirect(w, r, ziel, http.StatusFound)
}

// ---------- Einrichten auf der Kontenseite ----------

// totpAbschnitt: HTML für das eigene Konto auf /sso/konten.
func (s *SSO) totpAbschnitt(name string) string {
	k, ok := s.Konto(name)
	if !ok {
		return ""
	}
	var b strings.Builder
	b.WriteString(`<h3>Zweiter Faktor (TOTP)</h3>`)
	if k.TOTP != "" {
		b.WriteString(`<p class="sub"><span class="marke an">an</span> Zum Ausschalten den aktuellen Code aus der App eingeben.</p>` +
			`<form method="post" action="/sso/konten/totp"><input type="hidden" name="tun" value="aus">` +
			`<label for="totp-aus">Bestätigungscode</label><input id="totp-aus" name="code" inputmode="numeric" autocomplete="one-time-code" required>` +
			`<button class="knopf zweit schmal" type="submit">Ausschalten</button></form>`)
		return b.String()
	}
	s.totpMu.Lock()
	e, da := s.totpNeu[name]
	s.totpMu.Unlock()
	if !da || time.Now().After(e.bis) {
		b.WriteString(`<p class="sub">Aus. Mit einer Authenticator-App (z. B. Aegis, 2FAS, Google oder Microsoft Authenticator) fragt die Anmeldung nach dem Passwort noch einen Code ab.</p>` +
			`<form method="post" action="/sso/konten/totp"><input type="hidden" name="tun" value="neu"><button class="knopf zweit schmal" type="submit">Einrichten</button></form>`)
		return b.String()
	}
	link := totpLink(s.App, name, e.geheimnis)
	b.WriteString(`<p class="sub">QR-Code mit der App scannen oder den Schlüssel eintippen, dann den angezeigten Code bestätigen.</p>` +
		`<div class="qr-feld">` + totpQR(link) + `</div><p class="sub">Schlüssel zum Eintippen: <code>` + ssoHTML(strings.TrimSpace(totpGruppen(e.geheimnis))) + `</code></p>` +
		`<form method="post" action="/sso/konten/totp"><input type="hidden" name="tun" value="an">` +
		`<label for="totp-an">Bestätigungscode</label><input id="totp-an" name="code" inputmode="numeric" autocomplete="one-time-code" required autofocus>` +
		`<button class="knopf schmal" type="submit">Einschalten</button></form>`)
	return b.String()
}

func totpGruppen(g string) string {
	var b strings.Builder
	for i, z := range g {
		if i > 0 && i%4 == 0 {
			b.WriteByte(' ')
		}
		b.WriteRune(z)
	}
	return b.String()
}

// totpAendern: POST /sso/konten/totp, nur für das eigene Konto, oder
// tun=zuruecksetzen für ein fremdes (wer Konten verwalten darf).
func (s *SSO) totpAendern(w http.ResponseWriter, r *http.Request) {
	if !GleicheHerkunft(r) {
		s.fehlerSeite(w, "Die Anfrage kam nicht von dieser Seite.")
		return
	}
	if !s.kontenZugang(w, r) {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<12)
	_ = r.ParseForm()
	ich, ok := s.Wer(r)
	tun := r.PostForm.Get("tun")
	zurueck := func(text string, gut bool) {
		v := "/sso/konten?meldung=" + url.QueryEscape(text)
		if gut {
			v += "&gut=1"
		}
		http.Redirect(w, r, v, http.StatusSeeOther)
	}
	if tun == "zuruecksetzen" {
		name := strings.ToLower(strings.TrimSpace(r.PostForm.Get("name")))
		if !ok {
			zurueck("Bitte erst anmelden.", false)
			return
		}
		if ich.Kennung == "konto:"+name {
			zurueck("Den eigenen zweiten Faktor nur mit Code ausschalten.", false)
			return
		}
		if err := s.totpSetzen(name, ""); err != nil {
			zurueck("Nicht gespeichert: "+err.Error(), false)
			return
		}
		log.Printf("sso: zweiter Faktor von %q durch %s entfernt", name, ich.Nutzer)
		zurueck("Zweiter Faktor für "+name+" entfernt.", true)
		return
	}
	name, eigen := strings.CutPrefix(ich.Kennung, "konto:")
	if !ok || !eigen {
		zurueck("Den zweiten Faktor richtet nur das angemeldete Konto selbst ein.", false)
		return
	}
	adresse := Adresse(r)
	if k, _ := s.Konto(name); k.TOTP != "" && tun != "aus" {
		zurueck("Der zweite Faktor ist schon eingeschaltet.", false)
		return
	}
	switch tun {
	case "neu":
		s.totpMu.Lock()
		if s.totpNeu == nil {
			s.totpNeu = map[string]totpEntwurf{}
		}
		s.totpNeu[name] = totpEntwurf{geheimnis: totpNeuesGeheimnis(), bis: time.Now().Add(10 * time.Minute)}
		s.totpMu.Unlock()
		http.Redirect(w, r, "/sso/konten", http.StatusSeeOther)
	case "an":
		s.totpMu.Lock()
		e, da := s.totpNeu[name]
		s.totpMu.Unlock()
		if !da || time.Now().After(e.bis) {
			zurueck("Die Einrichtung ist abgelaufen. Bitte neu beginnen.", false)
			return
		}
		erlaubt, gelungen := s.versuch(name, adresse)
		if !erlaubt {
			zurueck("Zu viele Fehlversuche. Bitte in einer Viertelstunde noch einmal.", false)
			return
		}
		t := totpPruefen(e.geheimnis, r.PostForm.Get("code"), 0, time.Now())
		if t == 0 {
			zurueck("Der Code stimmt nicht. Uhrzeit am Handy prüfen und noch einmal.", false)
			return
		}
		gelungen()
		if err := s.totpSetzen(name, e.geheimnis, t); err != nil {
			zurueck("Nicht gespeichert: "+err.Error(), false)
			return
		}
		s.totpMu.Lock()
		delete(s.totpNeu, name)
		s.totpMu.Unlock()
		if k, da := s.Konto(name); da {
			s.LokalAnmelden(w, r, k) // nur dieser Browser bleibt angemeldet
		}
		log.Printf("sso: zweiter Faktor für %q eingeschaltet", name)
		zurueck("Zweiter Faktor eingeschaltet.", true)
	case "aus":
		k, _ := s.Konto(name)
		erlaubt, gelungen := s.versuch(name, adresse)
		if !erlaubt {
			zurueck("Zu viele Fehlversuche. Bitte in einer Viertelstunde noch einmal.", false)
			return
		}
		if k.TOTP == "" || totpPruefen(k.TOTP, r.PostForm.Get("code"), k.TOTPSchritt, time.Now()) == 0 {
			zurueck("Der Code stimmt nicht.", false)
			return
		}
		gelungen()
		if err := s.totpSetzen(name, ""); err != nil {
			zurueck("Nicht gespeichert: "+err.Error(), false)
			return
		}
		if k, da := s.Konto(name); da {
			s.LokalAnmelden(w, r, k)
		}
		log.Printf("sso: zweiter Faktor für %q ausgeschaltet", name)
		zurueck("Zweiter Faktor ausgeschaltet.", true)
	default:
		zurueck("Unbekannte Aktion.", false)
	}
}

func (s *SSO) totpSetzen(name, geheimnis string, schritt ...int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.konten {
		if s.konten[i].Name == name {
			s.konten[i].TOTP = geheimnis
			s.konten[i].TOTPSchritt = 0
			s.konten[i].Generation++
			if len(schritt) > 0 {
				s.konten[i].TOTPSchritt = schritt[0]
			}
			return s.sichern()
		}
	}
	return fmt.Errorf("kein Konto %q", name)
}

// Eigene Konten mit Benutzername und Passwort, neben SSO.
//
// Gehört zum SSO-Baustein (sso.go) und ist wie er in allen eigenen Apps
// derselbe. Die Konten stehen in derselben JSON-Datei wie die SSO-Einstellung,
// das Passwort als Argon2id mit eigenem Salz je Konto (alte PBKDF2-Hashes
// gelten weiter und werden beim Anmelden ersetzt). Optional mit TOTP (totp.go).
//
// Verwaltet werden sie unter /sso/konten, einer schlichten Seite im Stil der
// Anmeldeseite. Solange es weder Konto noch SSO gibt, ist die App offen wie
// bisher; das erste Konto schaltet die Anmeldung ein und meldet gleich damit an.
package sso

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"golang.org/x/crypto/argon2"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	ssoRunden        = 600000 // OWASP-Empfehlung für PBKDF2-HMAC-SHA256
	ssoFehlFenster   = 15 * time.Minute
	ssoFehlJeAdresse = 5
	ssoFehlJeName    = 20
	ssoMinPasswort   = 8
)

var ssoNamensMuster = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,39}$`)

// ssoAttrappe wird geprüft, wenn es den Namen nicht gibt: Die Antwort dauert
// dann genauso lang, und an der Zeit lässt sich nicht ablesen, welche Namen es gibt.
var ssoAttrappe = PasswortHash("attrappe-ohne-konto")

// ssoAttrappeAlt hat die Kosten eines alten PBKDF2-Hashes.
var ssoAttrappeAlt = func() string {
	salz := ssoZufallsBytes(16)
	return fmt.Sprintf("pbkdf2-sha256$%d$%s$%s", ssoRunden, base64.RawStdEncoding.EncodeToString(salz),
		base64.RawStdEncoding.EncodeToString(ssoPBKDF2([]byte("attrappe-ohne-konto"), salz, ssoRunden)))
}()

func (s *SSO) hatAlteHashes() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, k := range s.konten {
		if PasswortVeraltet(k.Hash) {
			return true
		}
	}
	return false
}

// ---------- Passwort ----------

func ssoPBKDF2(passwort, salz []byte, runden int) []byte {
	prf := hmac.New(sha256.New, passwort)
	prf.Write(salz)
	prf.Write([]byte{0, 0, 0, 1})
	u := prf.Sum(nil)
	t := append([]byte(nil), u...)
	for i := 1; i < runden; i++ {
		prf.Reset()
		prf.Write(u)
		u = prf.Sum(u[:0])
		for j := range t {
			t[j] ^= u[j]
		}
	}
	return t
}

// Argon2id nach OWASP: 19 MiB, 2 Durchläufe, 1 Faden, 32 Byte.
const (
	argonSpeicher = 19 * 1024
	argonZeit     = 2
	argonFaeden   = 1
	argonLaenge   = 32
)

// PasswortHash: Argon2id im PHC-Format ($argon2id$v=19$m=…,t=…,p=…$Salz$Hash).
func PasswortHash(passwort string) string {
	salz := ssoZufallsBytes(16)
	h := argon2.IDKey([]byte(passwort), salz, argonZeit, argonSpeicher, argonFaeden, argonLaenge)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version, argonSpeicher, argonZeit, argonFaeden,
		base64.RawStdEncoding.EncodeToString(salz), base64.RawStdEncoding.EncodeToString(h))
}

// PasswortVeraltet: Hash nicht mit den heutigen Werten, beim Anmelden neu bilden.
func PasswortVeraltet(hash string) bool {
	return !strings.HasPrefix(hash, fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$", argon2.Version, argonSpeicher, argonZeit, argonFaeden))
}

func argonPruefen(hash, passwort string) bool {
	teile := strings.Split(hash, "$")
	if len(teile) != 6 || teile[1] != "argon2id" || teile[2] != fmt.Sprintf("v=%d", argon2.Version) {
		return false
	}
	var m, t uint32
	var p uint8
	if _, err := fmt.Sscanf(teile[3], "m=%d,t=%d,p=%d", &m, &t, &p); err != nil ||
		m < 8 || m > 1<<20 || t < 1 || t > 20 || p < 1 || p > 16 {
		return false
	}
	salz, err1 := base64.RawStdEncoding.DecodeString(teile[4])
	soll, err2 := base64.RawStdEncoding.DecodeString(teile[5])
	if err1 != nil || err2 != nil || len(soll) < 16 || len(soll) > 64 {
		return false
	}
	return subtle.ConstantTimeCompare(argon2.IDKey([]byte(passwort), salz, t, m, p, uint32(len(soll))), soll) == 1
}

func PasswortPruefen(hash, passwort string) bool {
	if strings.HasPrefix(hash, "$argon2id$") {
		return argonPruefen(hash, passwort)
	}
	teile := strings.Split(hash, "$")
	if len(teile) != 4 || teile[0] != "pbkdf2-sha256" {
		return false
	}
	runden, err := strconv.Atoi(teile[1])
	if err != nil || runden < 1 || runden > 10_000_000 {
		return false
	}
	salz, err1 := base64.RawStdEncoding.DecodeString(teile[2])
	soll, err2 := base64.RawStdEncoding.DecodeString(teile[3])
	if err1 != nil || err2 != nil || len(soll) != sha256.Size {
		return false
	}
	return subtle.ConstantTimeCompare(ssoPBKDF2([]byte(passwort), salz, runden), soll) == 1
}

// ssoStand ist ein Fingerabdruck des Hashes für die Sitzung: Ein neues
// Passwort ergibt einen neuen Stand, alte Sitzungen gelten dann nicht mehr.
func ssoStand(hash string) string {
	h := sha256.Sum256([]byte(hash))
	return base64.RawURLEncoding.EncodeToString(h[:12])
}

// kontoStand: Passwort und zweiter Faktor. Wer TOTP ein- oder ausschaltet,
// beendet damit auch alle anderen Sitzungen des Kontos.
// Ohne TOTP wie bisher: bestehende Sitzungen überleben das Update.
func kontoStand(k Konto) string {
	if k.TOTP == "" && k.Generation == 0 {
		return ssoStand(k.Hash)
	}
	return ssoStand(k.Hash + "|" + k.TOTP + "|" + strconv.FormatInt(k.Generation, 10))
}

func (s *SSO) Konto(name string) (Konto, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, k := range s.konten {
		if k.Name == name {
			return k, true
		}
	}
	return Konto{}, false
}

func (s *SSO) kontoStandPasst(name, stand string) bool {
	if !s.hatKonten() {
		return false
	}
	k, ok := s.Konto(name)
	return ok && subtle.ConstantTimeCompare([]byte(kontoStand(k)), []byte(stand)) == 1
}

// ---------- Bremse ----------

// Adresse ist die Adresse des Browsers für die Bremse. Die Apps stehen
// hinter Caddy (und Costr zusätzlich hinter nginx im Container), direkt sieht
// das Backend also nur 127.0.0.1 oder ein Docker-Netz. Dann zählt der
// rechteste Eintrag in X-Forwarded-For, der kein solcher Zwischenhalt ist: Ihn
// hat der erste eigene Proxy angehängt, einen vom Browser mitgeschickten
// Eintrag weiter links kann der nicht vorschieben.
func Adresse(r *http.Request) string {
	h, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		h = r.RemoteAddr
	}
	if !ssoZwischenhalt(h) {
		return h
	}
	kette := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
	for i := len(kette) - 1; i >= 0; i-- {
		a := strings.TrimSpace(kette[i])
		if net.ParseIP(a) != nil && !ssoZwischenhalt(a) {
			return a
		}
	}
	return h
}

// ssoZwischenhalt: Loopback und Docker-Netze (172.16.0.0/12), also die
// eigenen Proxys auf dem Rechner.
func ssoZwischenhalt(adresse string) bool {
	ip := net.ParseIP(adresse)
	if ip == nil {
		return false
	}
	_, docker, _ := net.ParseCIDR("172.16.0.0/12")
	return ip.IsLoopback() || docker.Contains(ip)
}

// zaehlen räumt alte Einträge weg und zählt die übrigen. Aufruf unter fehlMu.
func (s *SSO) zaehlen(schluessel string) int {
	grenze := time.Now().Add(-ssoFehlFenster)
	liste := s.fehl[schluessel]
	frisch := liste[:0]
	for _, t := range liste {
		if t.After(grenze) {
			frisch = append(frisch, t)
		}
	}
	if len(frisch) == 0 {
		delete(s.fehl, schluessel)
	} else {
		s.fehl[schluessel] = frisch
	}
	return len(frisch)
}

// versuch prüft die Bremse und zählt den Versuch in einem Zug: Gleichzeitige
// Anfragen kommen so nicht gemeinsam unter der Grenze durch. Gelingt der
// Versuch, nimmt gelungen ihn wieder heraus.
func (s *SSO) versuch(name, adresse string) (erlaubt bool, gelungen func()) {
	s.fehlMu.Lock()
	defer s.fehlMu.Unlock()
	if s.zaehlen("n|"+name) >= ssoFehlJeName || s.zaehlen("a|"+name+"|"+adresse) >= ssoFehlJeAdresse {
		return false, func() {}
	}
	if s.fehl == nil {
		s.fehl = map[string][]time.Time{}
	}
	jetzt := time.Now()
	s.fehl["n|"+name] = append(s.fehl["n|"+name], jetzt)
	s.fehl["a|"+name+"|"+adresse] = append(s.fehl["a|"+name+"|"+adresse], jetzt)
	return true, func() {
		s.fehlMu.Lock()
		defer s.fehlMu.Unlock()
		for _, sch := range []string{"n|" + name, "a|" + name + "|" + adresse} {
			liste := s.fehl[sch]
			for i := len(liste) - 1; i >= 0; i-- {
				if liste[i].Equal(jetzt) {
					s.fehl[sch] = append(liste[:i:i], liste[i+1:]...)
					break
				}
			}
		}
	}
}

// angemeldet: Erst die ganz gelungene Anmeldung löscht die Fehlversuche
// dieser Adresse, ein richtiges Passwort vor dem Code noch nicht.
func (s *SSO) angemeldet(name, adresse string) {
	s.fehlMu.Lock()
	defer s.fehlMu.Unlock()
	delete(s.fehl, "a|"+name+"|"+adresse)
}

// gleicheHerkunft: Formulare dieser Seiten nimmt die App nur von sich selbst an.
func GleicheHerkunft(r *http.Request) bool {
	if o := r.Header.Get("Origin"); o != "" {
		u, err := url.Parse(o)
		return err == nil && strings.EqualFold(u.Host, r.Host)
	}
	switch r.Header.Get("Sec-Fetch-Site") {
	case "", "same-origin", "none":
		return true
	}
	return false
}

// ---------- Anmelden ----------

// passwortAnmelden: POST /sso/passwort aus der Maske der Anmeldeseite.
func (s *SSO) passwortAnmelden(w http.ResponseWriter, r *http.Request) {
	if !GleicheHerkunft(r) {
		s.fehlerSeite(w, "Die Anfrage kam nicht von dieser Seite.")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<14)
	if err := r.ParseForm(); err != nil {
		s.fehlerSeite(w, "Ungültige Angaben.")
		return
	}
	name := strings.ToLower(strings.TrimSpace(r.PostForm.Get("name")))
	passwort := r.PostForm.Get("passwort")
	ziel := ssoZiel(r.PostForm.Get("ziel"))
	if !s.hatKonten() {
		http.Redirect(w, r, "/sso/seite", http.StatusFound)
		return
	}
	adresse := Adresse(r)
	abgelehnt := func(code int, text string) {
		i := s.anmeldeInhalt(ziel)
		i.Code, i.Meldung, i.Name = code, text, name
		s.seite(w, i)
	}
	erlaubt, gelungen := s.versuch(name, adresse)
	if !erlaubt {
		log.Printf("sso: Anmeldung als %q von %s gebremst", name, adresse)
		abgelehnt(http.StatusTooManyRequests, "Zu viele Fehlversuche. Bitte in einer Viertelstunde noch einmal.")
		return
	}
	k, da := s.Konto(name)
	hash := ssoAttrappe
	if da {
		hash = k.Hash
	}
	stimmt := PasswortPruefen(hash, passwort)
	// Solange es alte PBKDF2-Hashes gibt, rechnet jede Prüfung beide Verfahren:
	// An der Dauer lässt sich dann nicht ablesen, ob und wie ein Name existiert.
	if s.hatAlteHashes() {
		if PasswortVeraltet(hash) {
			PasswortPruefen(ssoAttrappe, passwort)
		} else {
			PasswortPruefen(ssoAttrappeAlt, passwort)
		}
	}
	if !stimmt || !da {
		log.Printf("sso: Passwort-Anmeldung als %q von %s abgelehnt", name, adresse)
		abgelehnt(http.StatusUnauthorized, "Benutzername oder Passwort stimmt nicht.")
		return
	}
	gelungen()
	if PasswortVeraltet(k.Hash) {
		neu := PasswortHash(passwort)
		s.mu.Lock()
		for i := range s.konten {
			if s.konten[i].Name == name && s.konten[i].Hash == k.Hash {
				s.konten[i].Hash = neu
				if s.sichern() == nil {
					k.Hash = neu
				} else {
					s.konten[i].Hash = k.Hash
				}
			}
		}
		s.mu.Unlock()
	}
	if k.TOTP != "" {
		// Der Code zählt zur Bremse: erst nach ihm ist die Anmeldung gelungen.
		s.Setzen(w, r, totpZwischenKeks, totpZwischen{Name: name, Stand: kontoStand(k), Ziel: ziel,
			Bis: time.Now().Add(totpZwischenZeit).Unix()}, totpZwischenZeit)
		s.codeSeite(w, http.StatusOK, "")
		return
	}
	s.angemeldet(name, adresse)
	s.LokalAnmelden(w, r, k)
	if ziel == "" {
		ziel = s.Startseite
	}
	http.Redirect(w, r, ziel, http.StatusFound)
}

func (s *SSO) LokalAnmelden(w http.ResponseWriter, r *http.Request, k Konto) {
	s.Setzen(w, r, Keks, Sitzung{
		SSONutzer: SSONutzer{Kennung: "konto:" + k.Name, Name: k.Name, Nutzer: k.Name},
		Lokal:     true, Stand: kontoStand(k), Bis: time.Now().Add(ssoDauer).Unix(),
	}, ssoDauer)
}

// ---------- Verwaltung ----------

// kontenZugang: Ist die App gesperrt, verwaltet nur, wer angemeldet ist.
func (s *SSO) kontenZugang(w http.ResponseWriter, r *http.Request) bool {
	if !s.Geschuetzt() {
		if s.EinrichtungErlaubt(w, r) {
			return true
		}
		s.fehlerSeite(w, "Noch keine Anmeldung eingerichtet. Den Link mit Einrichtungscode steht im Log der App.")
		return false
	}
	if _, ok := s.Wer(r); ok {
		return true
	}
	if r.Method == http.MethodGet {
		http.Redirect(w, r, "/sso/seite?ziel="+url.QueryEscape("/sso/konten"), http.StatusFound)
	} else {
		s.fehlerSeite(w, "Bitte erst anmelden.")
	}
	return false
}

// kontenSeite: GET /sso/konten.
func (s *SSO) kontenSeite(w http.ResponseWriter, r *http.Request) {
	if !s.kontenZugang(w, r) {
		return
	}
	s.kontenZeigen(w, r, r.URL.Query().Get("meldung"), r.URL.Query().Has("gut"))
}

func (s *SSO) kontenZeigen(w http.ResponseWriter, r *http.Request, meldung string, gut bool) {
	s.mu.RLock()
	konten := append([]Konto(nil), s.konten...)
	s.mu.RUnlock()
	ich, _ := s.Wer(r)
	eigenerName, eigen := strings.CutPrefix(ich.Kennung, "konto:")
	minimum := strconv.Itoa(ssoMinPasswort)
	passwortFelder := func(id string) string {
		return `<div class="reihe"><div><label for="` + id + `-pw">Passwort</label><input id="` + id + `-pw" name="passwort" type="password" autocomplete="new-password" required minlength="` + minimum + `"></div>` +
			`<div><label for="` + id + `-wh">Wiederholen</label><input id="` + id + `-wh" name="wiederholung" type="password" autocomplete="new-password" required></div></div>` +
			`<p class="hinweis">Mindestens ` + minimum + ` Zeichen.</p>`
	}

	var b strings.Builder
	// 1. Das eigene Konto: Passwort und zweiter Faktor.
	switch {
	case eigen:
		b.WriteString(`<section class="abschnitt erst"><h2>Dein Konto <span class="marke">` + ssoHTML(eigenerName) + `</span></h2>`)
		b.WriteString(`<h3>Passwort ändern</h3><form method="post" action="/sso/konten"><input type="hidden" name="name" value="` + ssoHTML(eigenerName) + `">` +
			passwortFelder("eigen") + `<button class="knopf schmal" type="submit">Passwort speichern</button></form>`)
		b.WriteString(s.totpAbschnitt(eigenerName))
		b.WriteString(`</section>`)
	case ich.Kennung != "":
		b.WriteString(`<section class="abschnitt erst"><h2>Dein Konto</h2><p class="sub">Angemeldet über SSO als ` + ssoHTML(ich.Name) +
			`. Passwort und zweiter Faktor gelten nur für eigene Konten dieser App.</p></section>`)
	}

	// 2. Alle Konten.
	klasse := "abschnitt"
	if ich.Kennung == "" {
		klasse += " erst"
	}
	b.WriteString(`<section class="` + klasse + `"><h2>Konten</h2>`)
	if len(konten) == 0 {
		b.WriteString(`<p class="sub">Noch kein Konto. Bis es eins gibt oder SSO an ist, kommt nur hinein, wer den Einrichtungscode hat. Das erste Konto schaltet die Anmeldung ein und meldet dich gleich damit an.</p>`)
	} else {
		b.WriteString(`<table><thead><tr><th>Benutzername</th><th>Zweiter Faktor</th><th></th></tr></thead><tbody>`)
		for _, k := range konten {
			du := eigen && k.Name == eigenerName
			b.WriteString(`<tr><td>` + ssoHTML(k.Name))
			if du {
				b.WriteString(` <span class="sub">(du)</span>`)
			}
			b.WriteString(`</td><td>`)
			if k.TOTP != "" {
				b.WriteString(`<span class="marke an">an</span>`)
			} else {
				b.WriteString(`<span class="marke">aus</span>`)
			}
			b.WriteString(`</td><td><div class="aktionen">`)
			if k.TOTP != "" && !du {
				b.WriteString(`<form method="post" action="/sso/konten/totp"><input type="hidden" name="tun" value="zuruecksetzen"><input type="hidden" name="name" value="` +
					ssoHTML(k.Name) + `"><button class="klein leise" type="submit">TOTP entfernen</button></form>`)
			}
			b.WriteString(`<form method="post" action="/sso/konten/loeschen"><input type="hidden" name="name" value="` +
				ssoHTML(k.Name) + `"><button class="klein" type="submit">Löschen</button></form></div></td></tr>`)
		}
		b.WriteString(`</tbody></table>`)
	}
	b.WriteString(`</section>`)

	// 3. Neues Konto.
	b.WriteString(`<section class="abschnitt"><h2>Neues Konto</h2><form method="post" action="/sso/konten">` +
		`<label for="neu-name">Benutzername</label><input id="neu-name" name="name" autocomplete="off" autocapitalize="none" spellcheck="false" required pattern="[A-Za-z0-9][A-Za-z0-9._\-]{0,39}">` +
		`<p class="hinweis">Kleinbuchstaben, Ziffern, Punkt, Strich und Unterstrich, höchstens 40 Zeichen. Gibt es den Namen schon, bekommt das Konto dieses Passwort.</p>` +
		passwortFelder("neu") + `<button class="knopf schmal" type="submit">Konto anlegen</button></form>` +
		`<p class="hinweis nach">Den zweiten Faktor richtet jedes Konto nach der ersten Anmeldung selbst hier ein.</p></section>`)

	b.WriteString(`<p class="fuss"><a href="` + ssoHTML(s.Startseite) + `">Zurück zu ` + ssoHTML(s.App) + `</a></p>`)
	s.seite(w, ssoSeitenInhalt{Unterzeile: "Konten und Anmeldung", Meldung: meldung, Gut: gut, Roh: b.String(), Breit: true})
}

// kontoSpeichern: POST /sso/konten legt an oder setzt ein neues Passwort.
func (s *SSO) kontoSpeichern(w http.ResponseWriter, r *http.Request) {
	if !GleicheHerkunft(r) {
		s.fehlerSeite(w, "Die Anfrage kam nicht von dieser Seite.")
		return
	}
	if !s.kontenZugang(w, r) {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<14)
	if err := r.ParseForm(); err != nil {
		s.kontenZeigen(w, r, "Ungültige Angaben.", false)
		return
	}
	name := strings.ToLower(strings.TrimSpace(r.PostForm.Get("name")))
	passwort := r.PostForm.Get("passwort")
	switch {
	case !ssoNamensMuster.MatchString(name):
		s.kontenZeigen(w, r, "Der Benutzername darf nur Buchstaben, Ziffern, Punkt, Strich und Unterstrich enthalten (höchstens 40).", false)
		return
	case len([]rune(passwort)) < ssoMinPasswort:
		s.kontenZeigen(w, r, fmt.Sprintf("Das Passwort braucht mindestens %d Zeichen.", ssoMinPasswort), false)
		return
	case passwort != r.PostForm.Get("wiederholung"):
		s.kontenZeigen(w, r, "Die beiden Passwörter sind verschieden.", false)
		return
	}
	neu := Konto{Name: name, Hash: PasswortHash(passwort)}
	if _, da := s.Konto(name); !da && s.KontoWeg != nil {
		// Reste eines früheren Kontos mit diesem Namen, erst nach der Prüfung unten.
		if _, angemeldet := s.Wer(r); angemeldet || s.notaus || (!s.Geschuetzt() && s.hatEinrichtcode(r)) {
			if err := s.KontoWeg(r.Context(), "konto:"+name); err != nil {
				log.Printf("sso: alte Rechte von %q: %v", name, err)
				s.kontenZeigen(w, r, "Nicht gespeichert: Die Datenbank antwortet nicht.", false)
				return
			}
		}
	}
	// Das Hashen dauert: wer fragt, zählt so, wie es jetzt ist.
	ich, vorher := s.Wer(r)
	s.mu.Lock()
	// Einrichten heißt: die App ist noch offen und der Code aus dem Log liegt vor.
	einrichtung := !s.notaus && len(s.konten) == 0 &&
		!(s.k.Aktiv && s.k.Aussteller != "" && s.k.ClientID != "") && s.hatEinrichtcode(r)
	if !einrichtung && !vorher && !s.notaus {
		s.mu.Unlock()
		s.fehlerSeite(w, "Die Anmeldung gilt nicht mehr. Bitte neu anmelden.")
		return
	}
	ersetzt := false
	for i := range s.konten {
		if s.konten[i].Name == name {
			neu.TOTP, neu.TOTPSchritt, neu.Generation = s.konten[i].TOTP, s.konten[i].TOTPSchritt, s.konten[i].Generation
			s.konten[i] = neu
			ersetzt = true
		}
	}
	if !ersetzt {
		s.konten = append(s.konten, neu)
	}
	err := s.sichern()
	s.mu.Unlock()
	if err != nil {
		s.kontenZeigen(w, r, "Nicht gespeichert: "+err.Error(), false)
		return
	}
	if einrichtung && s.ErstesKonto != nil {
		if err := s.ErstesKonto(r.Context(), "konto:"+name, name); err != nil {
			log.Printf("sso: erstes Konto ohne Verwaltungsrecht: %v", err)
		}
	}
	log.Printf("sso: Konto %q %s", name, map[bool]string{true: "neues Passwort", false: "angelegt"}[ersetzt])
	// Wer bisher ohne Anmeldung hier war (erstes Konto) oder sein eigenes
	// Passwort ändert, bleibt angemeldet.
	if einrichtung || (s.notaus && !vorher) || ich.Kennung == "konto:"+name {
		s.LokalAnmelden(w, r, neu)
	}
	text := "Konto " + name + " angelegt."
	if ersetzt {
		text = "Neues Passwort für " + name + " gespeichert."
	}
	http.Redirect(w, r, "/sso/konten?gut=1&meldung="+url.QueryEscape(text), http.StatusSeeOther)
}

// kontoLoeschen: POST /sso/konten/loeschen.
func (s *SSO) kontoLoeschen(w http.ResponseWriter, r *http.Request) {
	if !GleicheHerkunft(r) {
		s.fehlerSeite(w, "Die Anfrage kam nicht von dieser Seite.")
		return
	}
	if !s.kontenZugang(w, r) {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<14)
	_ = r.ParseForm()
	name := strings.ToLower(strings.TrimSpace(r.PostForm.Get("name")))
	if _, da := s.Konto(name); da && s.KontoWeg != nil {
		if err := s.KontoWeg(r.Context(), "konto:"+name); err != nil {
			log.Printf("sso: Rechte von %q entziehen: %v", name, err)
			s.kontenZeigen(w, r, "Nicht gelöscht: Die Rechte ließen sich nicht entziehen.", false)
			return
		}
	}
	s.mu.Lock()
	rest := s.konten[:0:0]
	for _, k := range s.konten {
		if k.Name != name {
			rest = append(rest, k)
		}
	}
	weg := len(rest) != len(s.konten)
	s.konten = rest
	err := s.sichern()
	s.mu.Unlock()
	if err != nil {
		s.kontenZeigen(w, r, "Nicht gespeichert: "+err.Error(), false)
		return
	}
	if !weg {
		http.Redirect(w, r, "/sso/konten", http.StatusSeeOther)
		return
	}
	log.Printf("sso: Konto %q gelöscht", name)
	text := "Konto " + name + " gelöscht."
	if !s.Geschuetzt() {
		text += " Es gibt kein Konto mehr und SSO ist aus: Der Einrichtungscode steht nach einem Neustart im Log."
	}
	http.Redirect(w, r, "/sso/konten?gut=1&meldung="+url.QueryEscape(text), http.StatusSeeOther)
}

// EinrichtungErlaubt: solange weder SSO noch ein Konto eingerichtet ist,
// darf nur einrichten, wer den Code aus dem Log kennt. Der Code kommt einmal
// als ?code= und wird dann als Keks gehalten.
func (s *SSO) EinrichtungErlaubt(w http.ResponseWriter, r *http.Request) bool {
	if s.notaus {
		return true
	}
	if c := r.URL.Query().Get("code"); c != "" && subtle.ConstantTimeCompare([]byte(c), []byte(s.einrichtcode)) == 1 {
		http.SetCookie(w, &http.Cookie{Name: "sso_einrichten", Value: c, Path: "/", HttpOnly: true,
			Secure: Sicher(r), SameSite: http.SameSiteStrictMode, MaxAge: 3600})
		return true
	}
	k, err := r.Cookie("sso_einrichten")
	return err == nil && subtle.ConstantTimeCompare([]byte(k.Value), []byte(s.einrichtcode)) == 1
}

// hatEinrichtcode: der Code aus dem Log, aus der Adresse oder dem Keks.
func (s *SSO) hatEinrichtcode(r *http.Request) bool {
	c := r.URL.Query().Get("code")
	if k, err := r.Cookie("sso_einrichten"); err == nil && c == "" {
		c = k.Value
	}
	return c != "" && subtle.ConstantTimeCompare([]byte(c), []byte(s.einrichtcode)) == 1
}

// Konfig gibt die gespeicherte Einstellung zurück, das Geheimnis eingeschlossen.
// Für Apps, die beim Anmelden eigene Konten anlegen (Freigabeliste, Aussteller).
func (s *SSO) Konfig() SSOKonfig { return s.konfig() }

// AdminAnlegen: ohne SSO und ohne Konto wäre die App offen. Beim ersten Start
// deshalb ein Konto „admin“ mit Zufallspasswort anlegen. Das Passwort steht nur
// in erstes-passwort.txt (0600) im Ordner, nicht im Protokoll. Ist die
// Umgebungsvariable aus gleich „aus“, passiert nichts.
func (s *SSO) AdminAnlegen(ordner, aus string) {
	if s.Geschuetzt() || (aus != "" && os.Getenv(aus) == "aus") {
		return
	}
	passwort := base64.RawURLEncoding.EncodeToString(ssoZufallsBytes(15))
	s.mu.Lock()
	s.konten = append(s.konten, Konto{Name: "admin", Hash: PasswortHash(passwort)})
	err := s.sichern()
	s.mu.Unlock()
	if err != nil {
		log.Printf("sso: erstes Konto nicht gespeichert: %v", err)
		return
	}
	datei := filepath.Join(ordner, "erstes-passwort.txt")
	_ = os.WriteFile(datei, []byte("Benutzer: admin\nPasswort: "+passwort+"\n"), 0o600)
	log.Printf("sso: erstes Konto „admin“ angelegt, Passwort in %s (nach dem Anmelden ändern)", datei)
}

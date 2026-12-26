# Änderungen

Versionen der Go-Bausteine. Die Rust-Crate hat eigene Tags (`rust-v*`).

## 0.14.1 (2026-12-26)

- web: Kennzahlen auf dem Telefon ohne leeres Feld, Feldreihen ohne doppelten Abstand, Dialogtitel im Formular ohne Leerraum oben

## 0.14.0 (2026-12-26)

- web, sso: Labels sind normaler Text mit kleinem farbigen Zeichen statt bunter Blasen; Meldungen neutral mit Strich links; keine bunte Schrift mehr

## 0.13.0 (2026-12-26)

- web: Designsystem mit Tokens für Abstände, Schrift, Höhen und Bewegung (docs/design), einheitliche Zustände für Knöpfe und Felder, neu: Reiter, Schalter, Ladeanzeige, Dialog, Erfolgsmeldung; Nebentext mit mehr Kontrast
- sso: Anmeldeseiten in denselben Tönen wie die Apps

## 0.12.0 (2026-12-26)

- sso: Kontenseite neu gegliedert: „Dein Konto“ (Passwort, zweiter Faktor), Tabelle aller Konten mit Status, „Neues Konto“; Passwortfelder nebeneinander, Hinweise unter den Feldern

## 0.11.0 (2026-12-26)

- sso: `MaskeZuerst`: mit eigenen Konten zeigt die Anmeldeseite zuerst die Maske, SSO als Knopf darunter

## 0.10.4 (2026-12-26)

- sso: Zähler je Konto für Änderungen am zweiten Faktor, alte Sitzungen gelten auch nach dem Ausschalten nicht wieder

## 0.10.3 (2026-12-26)

- sso: Ein richtiges Passwort löscht die Fehlversuche beim Code nicht mehr, erst die ganze Anmeldung

## 0.10.2 (2026-12-26)

- sso: TOTP ein- oder ausschalten beendet die anderen Sitzungen des Kontos

## 0.10.1 (2026-12-26)

- sso: Nachbesserungen aus der Sicherheitsprüfung, siehe 0.10.0

## 0.10.0 (2026-12-26)

- sso: Passwörter eigener Konten mit Argon2id (OWASP: 19 MiB, t=2, p=1); alte PBKDF2-Hashes gelten weiter und werden beim Anmelden ersetzt
- sso: optionaler zweiter Faktor TOTP (RFC 6238) für eigene Konten: Einrichten mit QR-Code auf /sso/konten, Code-Seite nach dem Passwort, kein Code zweimal, Bremse wie beim Passwort, „TOTP entfernen“ für fremde Konten
- Bremse zählt den Versuch vor der Prüfung (keine gleichzeitigen Versuche an der Grenze vorbei), eigener zweiter Faktor nur mit Code abschaltbar, gleiche Prüfdauer solange alte Hashes da sind
- Abhängigkeiten: golang.org/x/crypto (Argon2), rsc.io/qr (QR-Code als SVG)

## 0.9.1 (2026-12-25)

- sso: Verwalter nur per sub (genau) oder bestätigter Adresse, Liste gilt nur für denselben Anbieter und Client

## 0.9.0 (2026-12-25)

- sso: Verwalter-Liste (`verwalter` in sso.json): genannte SSO-Nutzer dürfen Anmeldung und Konten ändern, `DarfVerwalten` für eigene Regeln der Apps

## 0.8.0 (2026-12-23)

- web: Töne und helle Leiste wie in Nexora, Akzent schwarz; sso: Anmeldeseiten passend

## 0.7.0 (2026-12-23)

- web: Schwarz und Weiß als Vorgabe, Linien-Symbole ({{symbol}}); sso: Anmeldeseiten passend

## 0.6.1 (2026-12-22)

- sso: Einrichtung ohne eigene Regel der App wieder möglich

## 0.6.0 (2026-12-22)

- web: Trennlinien der Kennzahlen, Fokus sichtbar
- web: gemeinsames Aussehen im Baukasten, neuer Stil; sso: Anmeldeseiten passend dazu
- Umstell-Skript entfernt: alle Apps nutzen das Modul

## 0.5.0 (2026-12-22)

- web: Seitenvorlagen, statische Dateien und Logo aus kit.go der Apps

## 0.4.0 (2026-12-21)

- web: Formularschutz, Kopfzeilen und Zugangsschutz aus kit.go der Apps
- Rust-Baukasten 0.1.1: Zwischendatei 0600 mit create_new, kein Temp-Ordner als Ersatz
- Rust-Baukasten: Crate baukasten für Storr und Spreadr

## 0.3.1 (2026-12-21)

- SSO: Konfig und AdminAnlegen für Apps mit eigenen Konten

## 0.3.0 (2026-12-21)

- SSO: Anmeldung beginnt unter der eingestellten Adresse
- SSO: eigene Keks-Namen je App
- README: Android-Bausteine und Repos zusammenlegen
- Werkzeug: repo-vereinen.sh übernimmt die Geschichte eines Repos
- Android: Bau-Abbild, Compose-Bausteine (Thema, Zeile, Abschnitt, Linie) und Übernahme-Skript

## 0.2.0 (2026-12-13)

- Gemeinsamer Prüf-Workflow für die Go-Apps

## 0.1.4 (2026-12-13)

- sso: TestPasswortSetzen für App-Tests

## 0.1.3 (2026-12-13)

- sso: PasswortPruefen exportiert

## 0.1.2 (2026-12-13)

- sso: ohne Schutzfunktion bleiben Einstellungen und Test gesperrt

## 0.1.1 (2026-12-13)

- sso: Adresse exportiert (Besucheradresse hinter dem Proxy)

## 0.1.0 (2026-12-13)

- Baukasten: gemeinsamer SSO-Baustein für die Apps

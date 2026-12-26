# Baukasten

Gemeinsame Bausteine für die eigenen Apps: Go für die Web-Apps (Blankr, Boardr, Captr, Costr, Foodr, Forgr, Loadr, Meetr, Pagr, Planr, Spreadr-Zentrale, Ticketr, Trailr; Standardbibliothek plus golang.org/x/crypto und rsc.io/qr), Rust für Storr und Spreadr, Android-Bau und Compose-Bausteine (Bondr).

## sso

`github.com/Dschonas04/baukasten/sso` ist die Anmeldung der Apps:

- OpenID Connect (Code-Flow mit PKCE) gegen Keycloak oder einen anderen Anbieter, eingestellt in der App selbst, gespeichert als JSON-Datei im Datenordner
- eigene Konten mit Benutzername und Passwort unter `/sso/konten`, das erste Konto nur mit dem Einrichtungscode aus dem Log
- Notausgang: `<APP>_SSO_AUS=1` schaltet die Sperre ab
- `Sperre`: Änderungen an Konten, Rollen und Anmeldung laufen nacheinander, mit Zeitlimit

Kennungen tragen ihre Herkunft: `konto:<name>` für eigene Konten, `oidc:<aussteller>|<sub>` für den Anbieter.

```go
s := sso.NeuesSSO("Boardr", "/daten/sso.json", "BOARDR_SSO_AUS")
s.Wege(mux, nurAdmins)
http.ListenAndServe(":8390", s.Schutz(mux))
```

## web

`github.com/Dschonas04/baukasten/web` ist der Rest, den jede Web-App neben der Anmeldung braucht: `FormToken` und `PruefeFormular` (Double-Submit-Keks plus Herkunftsprüfung), `Sicherheitskopf` mit `CSPStandard`, `NurAngemeldet` (vor der Einrichtung führt jeder Weg zu `/sso/konten`), `AlsJSON`, `Zurueck`, `InhaltZuerst`, `Umgebung` und `Gesund` für den Healthcheck. Das Aussehen aller Apps liegt in `web/basis`: `basis.css`, `darstellung.js` (Grundton, Akzent, Seitenleiste) und der Rahmen `layout.html`. Die Töne sind die von Nexora, der Akzent ist Schwarz. Symbole für Menü und Knöpfe liefert `{{symbol "download"}}`, die SVG liegen in `web/symbole` und stammen von [Lucide](https://lucide.dev) (ISC, Lizenz im Ordner). `Statisch` liefert die ersten beiden unter `/statisch/` mit aus, die App ergänzt nur ihre eigene `stil.css`. Für die Seiten gibt es `LadeVorlagen` (web/nav.html, web/seiten/*.html, auf Wunsch ein eigenes web/layout.html) mit den `Funktionen` für Datum, Zeitabstand, Mehrzahl und Kürzel, dazu `Statisch` und `Logo`. Boardr, Forgr, Meetr, Pagr, Ticketr und Trailr hatten das vorher als gleiche Kopie in `kit.go`.

## Gemeinsame Prüfung

`.github/workflows/go-app.yml` ist der Prüf-Workflow der Apps (gofmt, vet, Tests mit `-race`, Docker-Abbild, govulncheck). Eine App ruft ihn mit `uses: Dschonas04/baukasten/.github/workflows/go-app.yml@<commit>` und `with: name: <app>` auf.

## Rust

`rust/` ist die Crate `baukasten` für Storr und Spreadr: Zufall, HMAC-SHA256, Vergleich in konstanter Zeit, atomares Schreiben, Versionsvergleich, Ordner je Betriebssystem und die Abfrage neuer Releases. Einbinden per `git`-Abhängigkeit mit Tag `rust-v*`, Einzelheiten in [rust/README.md](rust/README.md). Die Rust-Crate wurde mit KI geschrieben.

## Android

- `android/abbild/Dockerfile`: Bau-Abbild mit JDK 21, Android SDK 36 und Build-Tools 34 bis 36 (`docker build -t android-bau:1 android/abbild`).
- `android/oberflaeche/`: Compose-Bausteine im Nexora-Look: `NexoraThema` (nur der Akzent ist je App verschieden), `Zeile`, `Abschnitt`, `Linie`. `werkzeug/android-uebernehmen.sh <src/main/java> <paket>` kopiert sie in eine App und schreibt den Stand des Baukastens in den Dateikopf.

## Repos zusammenlegen

`werkzeug/repo-vereinen.sh <ziel> <quelle> [zweig]` holt die Geschichte eines Repos in ein anderes (Merge mit `-s ours`), nachdem der Code schon umgezogen ist. So ist Spotr in Bondr aufgegangen.

## Lizenz

MIT

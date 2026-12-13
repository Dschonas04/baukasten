# Baukasten

Gemeinsame Go-Bausteine für die eigenen Web-Apps (Boardr, Forgr, Meetr, Pagr, Ticketr, Trailr). Nur Standardbibliothek.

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

## Gemeinsame Prüfung

`.github/workflows/go-app.yml` ist der Prüf-Workflow der Apps (gofmt, vet, Tests mit `-race`, Docker-Abbild, govulncheck). Eine App ruft ihn mit `uses: Dschonas04/baukasten/.github/workflows/go-app.yml@<commit>` und `with: name: <app>` auf.

## Umstellen einer App

`werkzeug/umstellen.sh` im Paketordner der App ersetzt die eingebetteten Dateien `sso*.go` und `sperre.go` durch `sso_baustein.go` mit Typ-Aliasen, danach `go get github.com/Dschonas04/baukasten@latest`.

## Lizenz

MIT

#!/bin/bash
# Stellt eine App vom eingebetteten sso.go auf github.com/Dschonas04/baukasten/sso um.
# Aufruf im Paketordner der App (dort, wo sso.go liegt).
set -e
rm -f sso.go sso_konten.go sso_test.go sso_konten_test.go sperre.go
cat > sso_baustein.go <<'G'
package main

// Anmeldung, lokale Konten und Sperre kommen aus dem gemeinsamen Baustein.

import "github.com/Dschonas04/baukasten/sso"

type (
	SSO        = sso.SSO
	SSONutzer  = sso.SSONutzer
	SSOKonfig  = sso.SSOKonfig
	Sperre     = sso.Sperre
	ssoKonto   = sso.Konto
	ssoSitzung = sso.Sitzung
)

const ssoKeks = sso.Keks

var (
	NeuesSSO           = sso.NeuesSSO
	ssoJSON            = sso.JSON
	ssoSicher          = sso.Sicher
	ssoGleicheHerkunft = sso.GleicheHerkunft
	ssoPasswortHash    = sso.PasswortHash
	ssoAdresse         = sso.Adresse
	ssoPasswortPruefen = sso.PasswortPruefen
)
G
perl -0pi -e '
s/\.lokalAnmelden\(/.LokalAnmelden(/g;
s/\.ausstellerVorab\(/.AusstellerVorab(/g;
s/\.einstellungenSchreiben\(/.EinstellungenSchreiben(/g;
s/\.fuehreAus\(/.FuehreAus(/g;
s/\.sso\.konto\(/.sso.Konto(/g;
s/\.sso\.setzen\(/.sso.Setzen(/g;
s/\.sso\.notaus\b/.sso.Notaus()/g;
s/!s\.notaus && !s\.frei\(/!s.Notaus() && !s.IstFrei(/g;
s/\.sso\.einrichtcode\b/.sso.Einrichtcode()/g;
s/^(\s*)(\w+)\.sso\.k = (.*)$/$1$2.sso.TestKonfig($3)/mg;
s/(\w+)\.sso\.konten = append\(\1\.sso\.konten, (\w+)\)/$1.sso.TestKontoDazu($2)/g;
s/^(\s*)(\w+)\.sso\.mu\.Lock\(\)\n\s*\2\.sso\.konten = nil\n\s*\2\.sso\.mu\.Unlock\(\)/$1$2.sso.TestKontenLeeren()/mg;
' *.go

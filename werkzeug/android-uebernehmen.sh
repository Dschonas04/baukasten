#!/usr/bin/env bash
# Kopiert die Compose-Bausteine aus android/oberflaeche in eine App.
#   werkzeug/android-uebernehmen.sh <Quellordner der App> <Paket>
#   werkzeug/android-uebernehmen.sh ~/bondr/android/app/src/main/java io.github.dschonas04.bondr.baukasten
# Die Dateien tragen den Commit des Baukastens im Kopf; geändert wird nur hier, dann neu übernehmen.
set -euo pipefail
QUELLE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
ZIEL="${1:?Quellordner der App (…/src/main/java)}"
PAKET="${2:?Paket, z. B. io.github.dschonas04.bondr.baukasten}"
STAND="$(git -C "$QUELLE" rev-parse --short HEAD 2>/dev/null || echo unbekannt)"
ORDNER="$ZIEL/${PAKET//.//}"
mkdir -p "$ORDNER"
for f in "$QUELLE"/android/oberflaeche/*.kt; do
  {
    echo "// Aus Dschonas04/baukasten android/oberflaeche/$(basename "$f"), Stand $STAND."
    echo "// Nicht hier ändern: im Baukasten ändern und mit werkzeug/android-uebernehmen.sh neu übernehmen."
    sed "s/^package baukasten$/package $PAKET/" "$f"
  } > "$ORDNER/$(basename "$f")"
  echo "$ORDNER/$(basename "$f")"
done

#!/bin/sh
# Baut docs/design/vorschau.html aus der Vorlage und web/basis/basis.css (eine Datei, ohne Abhängigkeiten).
set -e
cd "$(dirname "$0")/.."
python3 - <<'PY'
v = open("docs/design/vorlage.html").read()
css = open("web/basis/basis.css").read()
open("docs/design/vorschau.html", "w").write(v.replace("/*BASIS*/", css))
PY
echo docs/design/vorschau.html

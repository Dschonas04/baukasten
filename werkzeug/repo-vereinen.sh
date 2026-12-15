#!/usr/bin/env bash
# Holt die Geschichte eines Repos in ein anderes, ohne dessen Dateien zu übernehmen
# (der Code ist vorher schon umgezogen). Danach zeigt `git log` im Ziel beide Geschichten,
# `git log -- <alter Pfad>` im alten Zweig bleibt erreichbar.
#   werkzeug/repo-vereinen.sh <Ziel-Repo-Ordner> <Quell-Repo-Ordner> [Zweig]
#   werkzeug/repo-vereinen.sh ~/bondr ~/spotr main
set -euo pipefail
ZIEL="${1:?Ziel-Repo}"; QUELLE="${2:?Quell-Repo}"; ZWEIG="${3:-main}"
NAME="$(basename "$(cd "$QUELLE" && pwd)")"
cd "$ZIEL"
git diff --quiet && git diff --cached --quiet || { echo "Ziel hat offene Änderungen, erst committen." >&2; exit 1; }
git fetch -q "$QUELLE" "$ZWEIG"
# "ours": Inhalt bleibt wie im Ziel, nur die Geschichte kommt dazu.
git merge -q -s ours --allow-unrelated-histories FETCH_HEAD -m "Geschichte von $NAME übernommen (Code liegt schon hier)"
git log --oneline -1

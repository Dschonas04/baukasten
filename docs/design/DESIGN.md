# Designsystem

Gemeinsames Aussehen der eigenen Web-Apps. Quelle ist `web/basis/basis.css`; `design-tokens.json`
und `vorschau.html` (alle Bausteine auf einer Seite, hell, weiß, dunkel) entstehen daraus.
Vorschau neu bauen: `werkzeug/design-vorschau.sh`.

## Grundsätze

- Ruhig und dicht: warmes Hellgrau, weiße Flächen mit dünnem Rand, keine Schatten auf Karten.
- Schwarz ist der Akzent. Farbe zeigt nur Zustände (gut, Warnung, Fehler), nie Schmuck. Kein Blau, keine Verläufe.
- Labels (`.pille`) sind normaler Text. Den Zustand zeigt nur ein kleines farbiges Quadrat davor: keine bunte Schrift, keine Fläche, kein Rahmen, keine Rundung um den Text. Ohne Zustand steht der Text allein.
- Meldungen sind neutral mit einem farbigen Strich links. Auch „Löschen“ ist normaler Text, Rot füllt nur den Knopf im Bestätigungsdialog.
- Pro Ansicht höchstens ein schwarzer Knopf (`.primaer`), alles andere mit Rand oder `.leise`.
- Text erreicht überall mindestens 4,5:1 Kontrast.

## Tokens

| Bereich | Werte |
|---|---|
| Abstände | `--a1` 4, `--a2` 8, `--a3` 12, `--a4` 16, `--a5` 20, `--a6` 24, `--a8` 32, `--a10` 40 |
| Schrift | `--t-xs` 11, `--t-s` 12, `--t-m` 13, `--t-b` 14, `--t-l` 16, `--t-xl` 20, `--t-2xl` 24 |
| Ecken | `--radius3` 4 (Meldungen), `--radius2` 6 (Knöpfe, Felder), `--radius` 8 (Flächen), `--rund` |
| Höhen | `--h-steuer` 32 für Knöpfe und Felder, `--h-klein` 26 |
| Flächen | `--bg` Grund, `--flaeche` Karte, `--kopf` Leiste, `--hover` überfahren, `--auswahl` gewählt |
| Bewegung | `--dauer` 120 ms, `--kurve`; bei „weniger Bewegung“ aus |

App-Stile (`stil.css`) benutzen nur diese Werte, keine eigenen Farben, Größen oder Abstände.

## Bausteine

Knöpfe (`.primaer`, `.leise`, `.gefahr`, `.gefahr.voll`, `.klein`, `.knopfgruppe`), Felder (`.feld-hilfe`,
`.feld-reihe`, `aria-invalid`), `.schalter`, `.reiter`, Tabellen (`.zeile`, `.zahl-spalte`), `.pille`,
`.hinweis` / `.erfolg` / `.fehler`, `.zahlen`, `.karte`, `.leer`, `.laden`, `.skelett`, `dialog.dialog`.

## Regeln für Seiten

1. Kopf mit `.leiste`: Titel links, Aktionen rechts.
2. Zusammengehöriges in eine `.karte`, Abschnitte mit `h2`.
3. Formulare einspaltig, höchstens 560 px; kurze Felder nebeneinander in `.feld-reihe`.
4. Leere Listen zeigen `.leer` mit einem Satz und der passenden Aktion.
5. Löschen ist nie der auffälligste Knopf, außer im Bestätigungsdialog.

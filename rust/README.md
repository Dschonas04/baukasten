# Baukasten für Rust

Dieser Inhalt wurde mit KI geschrieben (Code, Tests und diese Beschreibung).

Gemeinsame Bausteine für die eigenen Rust-Apps Storr und Spreadr. Die Funktionen standen vorher doppelt in beiden Repos (`signatur.rs` und `speicher.rs` in Storr, `beitritt.rs`, `einstellungen.rs` und `aktualisierung.rs` in Spreadr).

| Modul | Inhalt |
|---|---|
| `sicher` | `zufall_bytes`, `zufall_hex`, `neuer_schluessel`, `hmac_sha256`, `hmac_hex`, `gleich` und `gleich_text` (konstante Zeit) |
| `datei` | `schreibe_atomar`: Zwischendatei, fsync, rename |
| `version` | `zahlen`, `neuer_als` (1.2.10 ist neuer als 1.2.9) |
| `ordner` | `daten_ordner`, `konfig_ordner` je Betriebssystem, Feature `ordner` (Standard) |
| `github` | `neuere_version("Dschonas04/spreadr", "Spreadr", env!("CARGO_PKG_VERSION"))`, Feature `github` |

## Einbinden

```toml
[dependencies]
baukasten = { git = "https://github.com/Dschonas04/baukasten", tag = "rust-v0.1.1" }
# mit Abfrage neuer Versionen:
# baukasten = { git = "https://github.com/Dschonas04/baukasten", tag = "rust-v0.1.1", features = ["github"] }
```

Cargo findet die Crate im Unterordner `rust/` über ihren Namen. Tags für die Rust-Crate beginnen mit `rust-v`, die Tags `v*` gehören zum Go-Modul.

```rust
use baukasten::{datei, sicher};

let schluessel = sicher::neuer_schluessel();
let unterschrift = sicher::hmac_hex(schluessel.as_bytes(), b"GET /eimer");
assert!(sicher::gleich_text(&unterschrift, &unterschrift));
datei::schreibe_atomar(std::path::Path::new("eimer.json"), b"{}")?;
```

## Prüfen

```bash
cargo fmt --check
cargo clippy --all-features --all-targets -- -D warnings
cargo test --all-features
```

Abhängigkeiten: hmac 0.13, sha2 0.11, hex 0.4, subtle 2, getrandom 0.4, dazu dirs 7 (Feature `ordner`) und ureq 2 mit serde (Feature `github`). Edition 2024.

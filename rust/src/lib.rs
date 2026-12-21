//! Gemeinsame Bausteine für die eigenen Rust-Apps.
//!
//! Dieser Inhalt wurde mit KI geschrieben.
//!
//! - [`sicher`]: Zufall, HMAC-SHA256, Vergleich in konstanter Zeit
//! - [`datei`]: Dateien atomar schreiben
//! - [`version`]: Versionsnummern vergleichen
//! - [`ordner`]: Daten- und Einstellungsordner je Betriebssystem (Feature `ordner`)
//! - [`github`]: neueste Version eines Repos abfragen (Feature `github`)

pub mod datei;
pub mod sicher;
pub mod version;

#[cfg(feature = "ordner")]
pub mod ordner;

#[cfg(feature = "github")]
pub mod github;

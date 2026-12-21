//! Daten- und Einstellungsordner je Betriebssystem.
//!
//! Dieser Inhalt wurde mit KI geschrieben.
//!
//! | System  | daten_ordner                         | konfig_ordner                       |
//! |---------|--------------------------------------|-------------------------------------|
//! | Linux   | `~/.local/share/<App>`               | `~/.config/<App>`                   |
//! | macOS   | `~/Library/Application Support/<App>`| `~/Library/Application Support/<App>` |
//! | Windows | `%LOCALAPPDATA%\<App>`               | `%APPDATA%\<App>`                   |

use std::path::PathBuf;

/// Ordner für Daten der App (Downloads, Protokoll). Fällt auf den
/// Temp-Ordner zurück, wenn das System keinen meldet.
pub fn daten_ordner(app: &str) -> PathBuf {
    dirs::data_local_dir()
        .unwrap_or_else(std::env::temp_dir)
        .join(app)
}

/// Ordner für Einstellungen der App.
pub fn konfig_ordner(app: &str) -> PathBuf {
    dirs::config_dir()
        .unwrap_or_else(std::env::temp_dir)
        .join(app)
}

#[cfg(test)]
mod tests {
    #[test]
    fn endet_mit_app() {
        assert!(super::daten_ordner("Testapp").ends_with("Testapp"));
        assert!(super::konfig_ordner("Testapp").ends_with("Testapp"));
    }
}

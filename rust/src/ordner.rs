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

/// Ordner für Daten der App (Downloads, Protokoll).
pub fn daten_ordner(app: &str) -> PathBuf {
    dirs::data_local_dir().map_or_else(|| ersatz(app), |d| d.join(app))
}

/// Ordner für Einstellungen der App.
pub fn konfig_ordner(app: &str) -> PathBuf {
    dirs::config_dir().map_or_else(|| ersatz(app), |d| d.join(app))
}

/// Meldet das System keinen Ordner, dann `~/.<app>`. Der gemeinsame
/// Temp-Ordner kommt nicht in Frage, dort könnte ein anderer Nutzer den
/// Ordner vorher anlegen. Ohne Home-Verzeichnis bleibt `./.<app>`.
fn ersatz(app: &str) -> PathBuf {
    dirs::home_dir()
        .unwrap_or_else(|| PathBuf::from("."))
        .join(format!(".{}", app.to_lowercase()))
}

#[cfg(test)]
mod tests {
    #[test]
    fn endet_mit_app() {
        assert!(super::daten_ordner("Testapp").ends_with("Testapp"));
        assert!(super::konfig_ordner("Testapp").ends_with("Testapp"));
    }
}

//! Dateien so schreiben, dass Leser nur den alten oder den neuen Inhalt sehen.
//!
//! Dieser Inhalt wurde mit KI geschrieben.

use std::fs::{self, OpenOptions};
use std::io::{self, Write};
use std::path::Path;

/// Schreibt `inhalt` erst in eine Zwischendatei neben `ziel`, ruft fsync auf
/// und benennt sie dann über `ziel` um. Bricht etwas ab, bleibt die alte Datei.
/// Die Zwischendatei entsteht neu (`create_new`, keine untergeschobene Datei)
/// und unter Unix nur für den Besitzer lesbar (0600).
pub fn schreibe_atomar(ziel: &Path, inhalt: &[u8]) -> io::Result<()> {
    let ordner = ziel
        .parent()
        .filter(|p| !p.as_os_str().is_empty())
        .unwrap_or(Path::new("."));
    let name = ziel.file_name().and_then(|n| n.to_str()).unwrap_or("datei");
    let tmp = ordner.join(format!(".{name}.{}.tmp", crate::sicher::zufall_hex(8)));
    let erg = (|| {
        let mut o = OpenOptions::new();
        o.write(true).create_new(true);
        #[cfg(unix)]
        std::os::unix::fs::OpenOptionsExt::mode(&mut o, 0o600);
        let mut f = o.open(&tmp)?;
        f.write_all(inhalt)?;
        f.sync_all()?;
        fs::rename(&tmp, ziel)
    })();
    if erg.is_err() {
        let _ = fs::remove_file(&tmp);
    }
    erg
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn ersetzt_und_raeumt_auf() {
        let d = std::env::temp_dir().join(format!("baukasten-{}", crate::sicher::zufall_hex(6)));
        fs::create_dir_all(&d).unwrap();
        let z = d.join("a.json");
        schreibe_atomar(&z, b"alt").unwrap();
        schreibe_atomar(&z, b"neu").unwrap();
        assert_eq!(fs::read(&z).unwrap(), b"neu");
        assert_eq!(fs::read_dir(&d).unwrap().count(), 1);
        #[cfg(unix)]
        {
            use std::os::unix::fs::PermissionsExt;
            assert_eq!(
                fs::metadata(&z).unwrap().permissions().mode() & 0o777,
                0o600
            );
        }
        fs::remove_dir_all(&d).unwrap();
    }
}

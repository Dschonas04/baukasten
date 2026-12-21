//! Versionsnummern wie `v1.2.10` vergleichen.
//!
//! Dieser Inhalt wurde mit KI geschrieben.

/// Zahlenteile einer Version. Ein führendes `v` fällt weg, nach dem ersten
/// Teil, der keine Zahl ist (etwa `rc1`), ist Schluss.
pub fn zahlen(v: &str) -> Vec<u64> {
    v.trim()
        .trim_start_matches('v')
        .split(['.', '-', '+'])
        .map_while(|t| t.parse().ok())
        .collect()
}

/// Ist `kandidat` neuer als `aktuell`? (1.2.10 ist neuer als 1.2.9)
pub fn neuer_als(kandidat: &str, aktuell: &str) -> bool {
    zahlen(kandidat) > zahlen(aktuell)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn vergleichen() {
        assert!(neuer_als("v1.0.10", "1.0.9"));
        assert!(neuer_als("v2.0.0", "1.9.9"));
        assert!(neuer_als("1.2.1", "1.2"));
        assert!(!neuer_als("v1.0.0", "1.0.0"));
        assert!(!neuer_als("1.0.0-rc1", "1.0.0"));
        assert_eq!(zahlen("v3.4.1-beta"), vec![3, 4, 1]);
    }
}

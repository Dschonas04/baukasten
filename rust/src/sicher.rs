//! Zufall, HMAC-SHA256 und Vergleich in konstanter Zeit.
//!
//! Dieser Inhalt wurde mit KI geschrieben.

use hmac::{Hmac, KeyInit, Mac};
use sha2::Sha256;
use subtle::ConstantTimeEq;

/// `n` Bytes aus dem Zufallsgenerator des Systems.
pub fn zufall_bytes(n: usize) -> Vec<u8> {
    let mut b = vec![0u8; n];
    getrandom::fill(&mut b).expect("Zufallsgenerator des Systems");
    b
}

/// `n` Zufallsbytes als Hex-Text (doppelt so viele Zeichen).
pub fn zufall_hex(n: usize) -> String {
    hex::encode(zufall_bytes(n))
}

/// Neuer Schlüssel: 32 Zufallsbytes als Hex.
pub fn neuer_schluessel() -> String {
    zufall_hex(32)
}

/// HMAC-SHA256 über `nachricht`.
pub fn hmac_sha256(schluessel: &[u8], nachricht: &[u8]) -> [u8; 32] {
    let mut m = <Hmac<Sha256> as KeyInit>::new_from_slice(schluessel)
        .expect("HMAC nimmt jede Schlüssellänge");
    m.update(nachricht);
    m.finalize().into_bytes().into()
}

/// HMAC-SHA256 als Hex-Text.
pub fn hmac_hex(schluessel: &[u8], nachricht: &[u8]) -> String {
    hex::encode(hmac_sha256(schluessel, nachricht))
}

/// Vergleich in konstanter Zeit, damit Unterschriften und Tokens nicht über
/// Antwortzeiten zu erraten sind. Die Länge selbst ist nicht geheim.
pub fn gleich(a: &[u8], b: &[u8]) -> bool {
    a.len() == b.len() && bool::from(a.ct_eq(b))
}

/// Wie [`gleich`], für Text.
pub fn gleich_text(a: &str, b: &str) -> bool {
    gleich(a.as_bytes(), b.as_bytes())
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn hmac_rfc4231_fall_2() {
        // RFC 4231, Testfall 2
        assert_eq!(
            hmac_hex(b"Jefe", b"what do ya want for nothing?"),
            "5bdcc146bf60754e6a042426089575c75a003f089d2739839dec58b964ec3843"
        );
    }

    #[test]
    fn zufall_und_vergleich() {
        let a = zufall_hex(16);
        assert_eq!(a.len(), 32);
        assert_ne!(a, zufall_hex(16));
        assert_eq!(neuer_schluessel().len(), 64);
        assert!(gleich_text(&a, &a.clone()));
        assert!(!gleich_text(&a, &a[..31]));
        assert!(!gleich(b"abc", b"abd"));
    }
}

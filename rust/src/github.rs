//! Neueste Version eines GitHub-Repos abfragen (Feature `github`).
//!
//! Dieser Inhalt wurde mit KI geschrieben.

use crate::version::neuer_als;
use serde::Deserialize;
use std::time::Duration;

/// Eine neuere Version, als gerade läuft.
#[derive(Clone, Debug, PartialEq, Eq)]
pub struct Neuer {
    /// Versionsnummer ohne führendes `v`
    pub version: String,
    /// Seite des Releases auf GitHub
    pub adresse: String,
}

#[derive(Deserialize)]
struct Release {
    tag_name: String,
    html_url: String,
}

/// Fragt `https://api.github.com/repos/<repo>/releases/latest` ab und meldet
/// das Release, wenn es neuer als `aktuell` ist. `repo` ist `Besitzer/Name`,
/// `app` steht im User-Agent. Fehler im Netz ergeben `None`.
pub fn neuere_version(repo: &str, app: &str, aktuell: &str) -> Option<Neuer> {
    let agent = ureq::AgentBuilder::new()
        .user_agent(&format!("{app}/{aktuell}"))
        .timeout(Duration::from_secs(15))
        .build();
    let r: Release = agent
        .get(&format!(
            "https://api.github.com/repos/{repo}/releases/latest"
        ))
        .call()
        .ok()?
        .into_json()
        .ok()?;
    neuer_als(&r.tag_name, aktuell).then(|| Neuer {
        version: r.tag_name.trim_start_matches('v').to_string(),
        adresse: r.html_url,
    })
}

package sso

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// Ohne eigene Regel der App: Code aus dem Log, danach nur eigene Konten.
func TestEinstellenOhneRegel(t *testing.T) {
	s := NeuesSSO("Probe", t.TempDir()+"/sso.json", "PROBE_SSO_AUS")
	m := http.NewServeMux()
	s.Wege(m, nil)
	ruf := func(pfad string, n *Sitzung) int {
		r := httptest.NewRequest("GET", pfad, nil)
		if n != nil {
			w := httptest.NewRecorder()
			if n.Lokal {
				k, _ := s.Konto(n.Nutzer)
				s.LokalAnmelden(w, r, k)
			} else {
				s.Setzen(w, r, Keks, *n, ssoDauer)
			}
			for _, c := range w.Result().Cookies() {
				r.AddCookie(c)
			}
		}
		w := httptest.NewRecorder()
		m.ServeHTTP(w, r)
		return w.Code
	}
	if c := ruf("/sso/konten", nil); c != 403 {
		t.Errorf("ohne Code: %d", c)
	}
	if c := ruf("/sso/konten?code=falsch", nil); c != 403 {
		t.Errorf("falscher Code: %d", c)
	}
	if c := ruf("/sso/konten?code="+s.Einrichtcode(), nil); c != 200 {
		t.Errorf("mit Code: %d", c)
	}
	s.TestKontoDazu(Konto{Name: "ada", Hash: PasswortHash("Test-Kennwort-2026")})
	s.TestKonfig(SSOKonfig{Aktiv: true, Aussteller: "https://a.test", ClientID: "probe"})
	if c := ruf("/sso/konten?code="+s.Einrichtcode(), nil); c != 403 {
		t.Errorf("Code nach der Einrichtung: %d", c)
	}
	if c := ruf("/sso/konten", &Sitzung{SSONutzer: SSONutzer{Nutzer: "ada"}, Lokal: true}); c != 200 {
		t.Errorf("eigenes Konto: %d", c)
	}
	fremd := &Sitzung{SSONutzer: SSONutzer{Kennung: "konto:ada", Nutzer: "ada"}, Aussteller: "https://a.test", ClientID: "probe", Bis: 1 << 40}
	if c := ruf("/api/sso/einstellungen", fremd); c != 403 {
		t.Errorf("Nutzer vom Anbieter: %d", c)
	}
}

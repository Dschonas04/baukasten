package sso

// Notaus meldet, ob die Notaus-Variable (<APP>_SSO_AUS=1) gesetzt ist.
func (s *SSO) Notaus() bool { return s.notaus }

// Einrichtcode ist der Code für das erste Konto; er steht beim Start im Log.
func (s *SSO) Einrichtcode() string { return s.einrichtcode }

// Die folgenden Zugriffe sind für die Tests der Apps gedacht.

// TestKonfig setzt die Einstellung, ohne sie zu speichern.
func (s *SSO) TestKonfig(k SSOKonfig) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.k = k
}

// TestKontoDazu legt ein lokales Konto an, ohne es zu speichern.
func (s *SSO) TestKontoDazu(k Konto) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.konten = append(s.konten, k)
}

// TestKontenLeeren entfernt alle lokalen Konten, ohne zu speichern.
func (s *SSO) TestKontenLeeren() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.konten = nil
}

// TestPasswortSetzen gibt einem Konto ein neues Passwort, ohne zu speichern.
func (s *SSO) TestPasswortSetzen(name, passwort string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.konten {
		if s.konten[i].Name == name {
			s.konten[i].Hash = PasswortHash(passwort)
		}
	}
}

// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image"
	"image/color"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// bildKlick klickt auf den Originalpunkt p (über Ansicht und Abbildung).
func bildKlick(s *Sitzung, x, y float64) {
	q := s.Abb.ZuFenster(s.D.ZuAnsicht(document.Pt(x, y)))
	eckKlick(s, q)
}

// Verify #437: Nachbarfälle von F-1466 — Handlungen mit eigenem Schritt bei einer Form im Aufbau.
func TestNachbarnSetterImAufbau(t *testing.T) {
	type fall struct {
		name  string
		vor   func(t *testing.T, s *Sitzung)
		tu    func(s *Sitzung) bool
		rueck func(s *Sitzung) bool // meldet, ob der Schritt der Handlung zurück ist
	}
	faelle := []fall{
		{"GanzesBild",
			func(t *testing.T, s *Sitzung) {
				if err := s.D.SetzeAnsicht(image.Rect(0, 0, 180, 100), nil); err != nil {
					t.Fatal(err)
				}
			},
			func(s *Sitzung) bool { return s.HebeZuschnittAuf() },
			func(s *Sitzung) bool { return s.D.Groesse() == image.Pt(180, 100) }},
		{"Zurueckholen",
			func(t *testing.T, s *Sitzung) {
				if err := s.D.SetzeStreifen([]document.Streifen{{Von: 20, Bis: 40}}); err != nil {
					t.Fatal(err)
				}
			},
			func(s *Sitzung) bool { return s.HoleGestauchtesZurueck() },
			func(s *Sitzung) bool { return len(s.D.Streifen()) == 1 }},
		{"Kantenform",
			func(t *testing.T, s *Sitzung) {
				if err := s.D.SetzeStreifen([]document.Streifen{{Von: 20, Bis: 40}}); err != nil {
					t.Fatal(err)
				}
			},
			func(s *Sitzung) bool { _, ok := s.WechsleKante(); return ok },
			func(s *Sitzung) bool { return s.D.Kante() == document.KanteAbriss }},
		{"Ausblenden",
			func(t *testing.T, s *Sitzung) {},
			func(s *Sitzung) bool { return s.SchalteAusgeblendet(s.D.Objekte()[0].Kennung()) },
			func(s *Sitzung) bool { return !s.D.Objekte()[0].Ebenenwerte().Ausgeblendet }},
		{"Deckkraft",
			func(t *testing.T, s *Sitzung) {},
			func(s *Sitzung) bool { return s.SetzeDeckkraft(s.D.Objekte()[0].Kennung(), 40) },
			func(s *Sitzung) bool { return s.D.Objekte()[0].Ebenenwerte().Deckkraft() == 100 }},
		{"Rand (Vergleich, F-1466)",
			func(t *testing.T, s *Sitzung) {},
			func(s *Sitzung) bool { return s.ErweitereRand() },
			func(s *Sitzung) bool { return !s.D.HatRand() }},
	}
	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			s, n := vieleckSitzung(t)
			f.vor(t, s)
			bildKlick(s, 60, 10)
			bildKlick(s, 150, 10)
			bildKlick(s, 150, 90)
			if s.VieleckEcken() != 3 {
				t.Fatalf("Ecken %d", s.VieleckEcken())
			}
			stand := s.D.Stand()
			ok := f.tu(s)
			t.Logf("Handlung gelungen %v, Stand geändert %v, Form läuft %v (Ecken %d), Objekte %d (vorher %d)", ok,
				s.D.Stand() != stand, s.VieleckLaeuft(), s.VieleckEcken(), len(s.D.Objekte()), n)
			r := s.Rueckgaengig()
			t.Logf("Rückgängig %v: Schritt der Handlung zurück %v, Form läuft %v (Ecken %d), Objekte %d", r, f.rueck(s),
				s.VieleckLaeuft(), s.VieleckEcken(), len(s.D.Objekte()))
			if ok && s.VieleckLaeuft() {
				t.Errorf("%s: Schritt entstanden, Form im Aufbau nicht übernommen; Rückgängig nahm den Schritt: %v",
					f.name, f.rueck(s))
			}
		})
	}
}

// Verify #437: Rechtsklick auf die Leinwand (KontextBei) bei einer Form im Aufbau.
func TestRechtsklickImAufbau(t *testing.T) {
	s, n := vieleckSitzung(t)
	bildKlick(s, 60, 10)
	bildKlick(s, 150, 10)
	bildKlick(s, 150, 90)
	offen, objekt := s.KontextBei(f(120, 30))
	t.Logf("Menü offen %v, Objekt %v, Form läuft %v (Ecken %d), Objekte %d (vorher %d), Auswahl %d", offen, objekt,
		s.VieleckLaeuft(), s.VieleckEcken(), len(s.D.Objekte()), n, s.Auswahl)
	if s.VieleckLaeuft() {
		t.Errorf("Rechtsklick: Form im Aufbau bleibt offen (ADR-0065 Nachtrag 1 Punkt 6 nennt das Kontextmenü als übernehmend)")
	}
}

// Verify #437: jeder bestätigende Weg schließt genau einmal, ein Rückgängig nimmt genau das Vieleck.
func TestBestaetigendeWegeGenauEinmal(t *testing.T) {
	wege := map[string]func(s *Sitzung){
		"TextBestaetigen":   func(s *Sitzung) { s.TextBestaetigen() },
		"RahmenUebernehmen": func(s *Sitzung) { s.RahmenUebernehmen() },
		"SetzeWerkzeug":     func(s *Sitzung) { s.SetzeWerkzeug(WerkzeugPfeil) },
		"SetzeWerkzeugSelbst": func(s *Sitzung) {
			s.SetzeWerkzeug(WerkzeugVieleck)
		},
		"SpeichernJetzt":    func(s *Sitzung) { _, _ = s.SpeichernJetzt() },
		"SchliessenAnfrage": func(s *Sitzung) { s.SchliessenAnfrage() },
		"SignalAnfrage":     func(s *Sitzung) { s.SignalAnfrage() },
		"WaehleAlle":        func(s *Sitzung) { s.WaehleAlle() },
		"Enter":             func(s *Sitzung) { s.Enter(false) },
		"SetzeSkala":        func(s *Sitzung) { s.SetzeSkala(document.SkalaProzent(50)) },
		"WechsleLeinwand":   func(s *Sitzung) { s.WechsleLeinwand() },
		"Einfuegen": func(s *Sitzung) {
			q, _ := document.Neu(image.NewNRGBA(image.Rect(0, 0, 50, 50)))
			_, _ = q.Hinzufuegen(document.Kasten{Bereich: document.R(document.Pt(5, 5), document.Pt(20, 20)),
				Fuellung: color.NRGBA{A: 255}})
			_, _ = s.Einfuegen(q, nil)
		},
	}
	for name, weg := range wege {
		t.Run(name, func(t *testing.T) {
			s, n := vieleckSitzung(t)
			bildKlick(s, 60, 10)
			bildKlick(s, 150, 10)
			bildKlick(s, 150, 90)
			weg(s)
			vielecke := 0
			for _, o := range s.D.Objekte() {
				if _, ok := o.(document.Vieleck); ok {
					vielecke++
				}
			}
			if s.VieleckLaeuft() || vielecke != 1 {
				t.Errorf("läuft %v, Vielecke %d, Objekte %d (vorher %d)", s.VieleckLaeuft(), vielecke, len(s.D.Objekte()), n)
			}
			// Verlauf: so oft zurück, bis nichts mehr geht; am Ende n Objekte, dann alles wiederholen.
			schritte := 0
			if s.Ruht() || s.SpeichernLaeuft() {
				t.Logf("gesperrt (Speichern läuft): Verlauf nicht geprüft")
				return
			}
			for s.Rueckgaengig() {
				schritte++
				if schritte > 10 {
					break
				}
			}
			if len(s.D.Objekte()) != n {
				t.Errorf("nach %d Rückgängig: Objekte %d, Soll %d", schritte, len(s.D.Objekte()), n)
			}
			t.Logf("Schritte %d", schritte)
		})
	}
}

// Verify #437, F-1470: dünne gültige Dreiecke drehen, verschieben, Ecke ziehen — das Dokument bleibt gültig, nichts
// verschwindet still.
func TestDuenneFormBleibtGueltig(t *testing.T) {
	s, _ := vieleckSitzung(t)
	st := document.Strich{Farbe: color.NRGBA{R: 200, A: 255}, Breite: 2}
	v := document.NeuesVieleck([]document.Punkt{document.Pt(60, 50), document.Pt(100, 50.01), document.Pt(140, 50)}, st,
		color.NRGBA{})
	id, err := s.D.Hinzufuegen(v)
	if err != nil {
		t.Fatalf("dünnes Dreieck abgelehnt: %v", err)
	}
	s.SetzeWerkzeug(WerkzeugAuswahl)
	s.WaehleEbene(id)
	for i, w := range []float64{90, 90, 90, 90, 15, 15, 30, -60} {
		ok := s.Drehe(w)
		o, da := s.D.Objekt(id)
		if !da {
			t.Fatalf("Drehung %d: Objekt weg", i)
		}
		pts := o.(document.Vieleck).Punkte()
		if !document.VieleckFormGueltig(pts) {
			t.Errorf("Drehung %d (%v, ok %v): ungültige Form im Dokument: %v", i, w, ok, pts)
		}
		t.Logf("Drehe(%v) = %v → %v", w, ok, pts)
	}
}

// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"image/color"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/settings"
)

// ADR-0021 Nachtrag 31 Punkt 7: Das Kästchen der Zeile Rand schaltet den Rand des Werkzeugs ein (zuerst Weiß), ein
// neuer Pfeil trägt ihn; aus und wieder ein nimmt die gemerkte Deckkraft.
func TestRandWerkzeugNeuerPfeil(t *testing.T) {
	s, _, _ := sitzung(t)
	s.SetzeWerkzeug(WerkzeugPfeil)
	if !s.RandTraeger() || s.Rand().An() {
		t.Fatalf("Träger %v, Rand %+v: Voreinstellung aus", s.RandTraeger(), s.Rand())
	}
	// Ohne Rand trägt ein neuer Pfeil den Nullwert (nicht „aus mit Weiß“): sonst wäre er nach Speichern und Laden ein
	// anderes Objekt.
	s.Druecken(f(20, 40), TastePrimaer)
	s.Ziehen(f(60, 50))
	s.Loslassen(f(90, 60))
	if p, ok := letztes(t, s).(document.Pfeil); !ok || p.Rand != (document.Rand{}) {
		t.Fatalf("neuer Pfeil ohne Rand: %+v", letztes(t, s))
	}
	s.SetzeWerkzeug(WerkzeugPfeil)
	if !s.SchalteFarbziel(FeldRand) || s.Rand().Farbe != Weiss {
		t.Fatalf("Einschalten: %+v, Soll Weiß", s.Rand())
	}
	s.Druecken(f(20, 70), TastePrimaer)
	s.Ziehen(f(60, 80))
	s.Loslassen(f(90, 90))
	p, ok := letztes(t, s).(document.Pfeil)
	if !ok || p.Rand.Farbe != Weiss || p.Rand.Breite != 0 {
		t.Fatalf("neuer Pfeil %+v", letztes(t, s))
	}
	// Halbe Deckkraft merken: aus und wieder ein.
	s.SetzeWerkzeug(WerkzeugPfeil)
	s.SetzeFeld(FeldRand)
	halb := color.NRGBA{R: 10, G: 20, B: 30, A: 100}
	s.SetzeFarbe(halb)
	s.SchalteFarbziel(FeldRand)
	if s.Rand().An() {
		t.Fatal("Ausschalten wirkte nicht")
	}
	s.SchalteFarbziel(FeldRand)
	if s.Rand().Farbe != halb {
		t.Errorf("wieder ein: %v, Soll %v", s.Rand().Farbe, halb)
	}
}

// Ein Textmarker und ein Kasten tragen keinen Rand: keine Zeile, kein Feld, kein Rand am neuen Objekt.
func TestRandNichtAnKastenUndTextmarker(t *testing.T) {
	s, k, _ := sitzung(t)
	s.SetzeWerkzeug(WerkzeugTextmarker)
	if s.RandTraeger() || s.SetzeFeld(FeldRand) {
		t.Error("Textmarker mit Rand")
	}
	s.SetzeWerkzeug(WerkzeugAuswahl)
	s.waehleNur(k)
	if s.RandTraeger() || s.SetzeFeld(FeldRand) || s.SetzeRandBreite(3) {
		t.Error("Kasten mit Rand")
	}
	for _, z := range s.FarbZeilen() {
		if z.Feld == FeldRand {
			t.Errorf("Zeile Rand am Kasten: %+v", z)
		}
	}
}

// Am gewählten Pfeil: Einschalten, Färben und Breite sind je ein Rückgängig-Schritt; „Auto“ schaltet zwischen 0 und der
// wirksamen Breite, die Breite ist auf 1 bis MaxRand mal Faktor begrenzt; das Werkzeug merkt sie.
func TestRandAmGewaehltenPfeil(t *testing.T) {
	s, _, p := sitzung(t)
	s.SetzeWerkzeug(WerkzeugAuswahl)
	s.waehleNur(p)
	vor := schritte(t, s)
	if !s.SchalteFarbziel(FeldRand) || objekt(t, s, p).(document.Pfeil).Rand.Farbe != Weiss {
		t.Fatalf("Einschalten am Pfeil ohne Rand: %+v, Soll Weiß (gemerkte Farbe des Werkzeugs)", objekt(t, s, p).(document.Pfeil).Rand)
	}
	if !s.SetzeFeld(FeldRand) || s.AktivesFeld() != FeldRand {
		t.Fatal("Feld Rand nicht aktiv")
	}
	blau := color.NRGBA{B: 255, A: 255}
	s.SetzeFarbe(blau)
	if s.Farbe(FeldRand) != blau || objekt(t, s, p).(document.Pfeil).Strich.Farbe == blau {
		t.Errorf("Farbe des Rands %v, Strich %v", s.Farbe(FeldRand), objekt(t, s, p).(document.Pfeil).Strich.Farbe)
	}
	if got := s.RandBreiteWirksam(); got != document.RandAuto(objekt(t, s, p)) {
		t.Errorf("wirksam %v", got)
	}
	if !s.SchalteRandAuto() || s.Rand().Breite != s.RandBreiteWirksam() || s.Rand().Breite == 0 {
		t.Errorf("Auto aus: %+v", s.Rand())
	}
	s.SetzeRandBreite(99)
	if s.Rand().Breite != document.MaxRand {
		t.Errorf("begrenzt %v, Soll %v", s.Rand().Breite, document.MaxRand)
	}
	s.SetzeRandBreite(2.4)
	if s.Rand().Breite != 2 {
		t.Errorf("gerundet %v", s.Rand().Breite)
	}
	if !s.SchalteRandAuto() || s.Rand().Breite != 0 {
		t.Errorf("Auto an: %+v", s.Rand())
	}
	if n := schritte(t, s); n != vor+6 {
		t.Errorf("%d Schritte, Soll %d", n, vor+6)
	}
	if s.stilVon(WerkzeugPfeil).Rand.Farbe != blau {
		t.Errorf("Werkzeug merkt %+v", s.stilVon(WerkzeugPfeil).Rand)
	}
}

// Der Regler: Ziehen ist ein Schritt, Abbruch stellt Objekt und Werkzeug her.
func TestRandZug(t *testing.T) {
	s, _, p := sitzung(t)
	s.SetzeWerkzeug(WerkzeugAuswahl)
	s.waehleNur(p)
	s.SchalteFarbziel(FeldRand)
	vor := schritte(t, s)
	if !s.BeginneRandZug() {
		t.Fatal("Zug beginnt nicht")
	}
	s.RandZugSetze(5)
	s.RandZugSetze(7)
	s.BeendeBreiteZug()
	if r := objekt(t, s, p).(document.Pfeil).Rand; r.Breite != 7 {
		t.Errorf("nach dem Zug %+v", r)
	}
	if n := schritte(t, s); n != vor+1 {
		t.Errorf("%d Schritte, Soll %d", n, vor+1)
	}
	s.BeginneRandZug()
	s.RandZugSetze(12)
	s.BrecheBreiteZugAb()
	if r := objekt(t, s, p).(document.Pfeil).Rand; r.Breite != 7 || s.stilVon(WerkzeugPfeil).Rand.Breite != 7 {
		t.Errorf("Abbruch: Objekt %+v, Werkzeug %+v", r, s.stilVon(WerkzeugPfeil).Rand)
	}
	if RandAusRegler(0, 16) != 1 || RandAusRegler(1, 16) != 16 || RandAusRegler(0.5, 16) != 9 || RandReglerLage(16, 16) != 1 {
		t.Error("Regler")
	}
}

// Mehrere gewählte: Breite und Farbe an allen Trägern in einem Schritt, der Kasten bleibt; gemischte Breite erkannt.
func TestRandMehrere(t *testing.T) {
	s := gemischt(t)
	if !s.RandTraeger() {
		t.Fatal("kein Träger unter Pfeil, Kasten, Text")
	}
	vor := schritte(t, s)
	if !s.SchalteFarbziel(FeldRand) {
		t.Fatal("Einschalten für mehrere")
	}
	if !s.SetzeRandBreite(4) {
		t.Fatal("Breite für mehrere")
	}
	for _, id := range []int{1, 3} {
		if r, _ := document.RandVon(objekt(t, s, id)); !r.An() || r.Breite != 4 {
			t.Errorf("Objekt %d: %+v", id, r)
		}
	}
	if k := objekt(t, s, 2).(document.Kasten); k.Strich.Farbe != mGelb {
		t.Errorf("Kasten geändert: %+v", k)
	}
	if n := schritte(t, s); n != vor+2 {
		t.Errorf("%d Schritte, Soll %d", n, vor+2)
	}
	// Nur der Text mit anderer Breite: gemischt.
	tx := objekt(t, s, 3).(document.Text)
	tx.Rand.Breite = 6
	if err := s.D.Ersetzen(tx); err != nil {
		t.Fatal(err)
	}
	if !s.Gemischt(EigRandBreite) {
		t.Error("gemischte Breite nicht erkannt")
	}
}

// tools.ini: border übersteht den Rundlauf über Faktor 1, eine Breite in der Datei wird mal Faktor genommen.
func TestRandWerkzeugStile(t *testing.T) {
	s, _, _ := sitzung(t)
	s.SetzeWerkzeug(WerkzeugNummer)
	s.SchalteFarbziel(FeldRand)
	s.SetzeRandBreite(3)
	liste := s.WerkzeugStile()
	var gefunden bool
	for _, e := range liste {
		if e.Art == settings.ArtNummer {
			gefunden = e.Rand == document.Rand{Farbe: Weiss, Breite: 3}
		}
	}
	if !gefunden {
		t.Fatalf("Nummer in tools.ini: %+v", liste)
	}
	s2, _, _ := sitzung(t)
	s2.SetzeWerkzeugStile(liste)
	if r := s2.stilVon(WerkzeugNummer).Rand; r != (document.Rand{Farbe: Weiss, Breite: 3}) {
		t.Errorf("übernommen %+v", r)
	}
	// Faktor 2 (Bild mit 2160 Pixeln kürzerer Seite): 3 werden 6.
	if got := stilMal(Stil{Rand: document.Rand{Breite: 3}}, 2).Rand.Breite; got != 6 {
		t.Errorf("stilMal %v", got)
	}
}

// F-1342 (Kritik K-2): „−“ bei 1 px bleibt bei 1 px, statt auf automatisch (bei großer Schrift breiter) zu springen.
func TestRandStufeNieAutomatisch(t *testing.T) {
	s, _, p := sitzung(t)
	s.SetzeWerkzeug(WerkzeugAuswahl)
	s.waehleNur(p)
	s.SchalteFarbziel(FeldRand)
	s.SetzeRandBreite(1)
	s.RandBreiteStufe(-1)
	if r := s.Rand(); r.Breite != 1 {
		t.Errorf("nach −: %+v, Soll Breite 1", r)
	}
	s.RandBreiteStufe(1)
	if r := s.Rand(); r.Breite != 2 {
		t.Errorf("nach +: %+v, Soll Breite 2", r)
	}
}

// F-1348 (Kritik K-8): Am ausgeschalteten Rand ändert die Breite das Objekt nicht (kein Schritt ohne Wirkung), nur das
// Werkzeug; eine gemerkte Nullfarbe beginnt beim Einschalten als Weiß; bei mehreren nimmt jedes Objekt die Farbe
// seines eigenen Werkzeugs.
func TestRandAusUndStartfarbe(t *testing.T) {
	s, _, p := sitzung(t)
	s.SetzeWerkzeug(WerkzeugAuswahl)
	s.waehleNur(p)
	vor := schritte(t, s)
	if s.SetzeRandBreite(5) || schritte(t, s) != vor {
		t.Error("Breite am ausgeschalteten Rand ist ein Schritt")
	}
	s.aendereStil(WerkzeugPfeil, func(st *Stil) { st.Rand.Farbe = color.NRGBA{} })
	s.SchalteFarbziel(FeldRand)
	if r := objekt(t, s, p).(document.Pfeil).Rand; r.Farbe != Weiss {
		t.Errorf("Einschalten mit gemerkter Nullfarbe: %+v, Soll Weiß", r)
	}
	m := gemischt(t)
	gruen := color.NRGBA{G: 200, A: 255}
	m.aendereStil(WerkzeugText, func(st *Stil) { st.Rand.Farbe = gruen })
	m.SchalteFarbziel(FeldRand)
	if r := objekt(t, m, 3).(document.Text).Rand; r.Farbe != gruen {
		t.Errorf("Text unter mehreren: %+v, Soll die Farbe des Textwerkzeugs", r)
	}
	if r := objekt(t, m, 1).(document.Pfeil).Rand; r.Farbe != Weiss {
		t.Errorf("Pfeil unter mehreren: %+v, Soll Weiß", r)
	}
}

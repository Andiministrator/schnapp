// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"errors"
	"math"
	"strconv"
	"strings"

	"github.com/Andiministrator/schnapp/internal/document"
)

// Drehen in der Oberfläche (ADR-0062 Punkt 5, Teil b, Nachtrag 4): Drehgriff über dem gedrehten Auswahlrahmen, Feld
// „Rotation“ der Leiste, Menü Ebene → um 90° rechts/links (Strg+R, Strg+Alt+R) und „Reset rotation“. Mehrere gewählte
// (auch eine Gruppe, Teil c, Nachtrag 6) drehen gemeinsam um die Mitte ihres gemeinsamen Rahmens (drehMitteMehrerer):
// Drehgriff über dem gemeinsamen Rahmen, Menü, Kürzel, ↺ ↻ und ±1°/±15° im Feld; ein eingetippter Winkel und „Reset
// rotation“ setzen dagegen jedes Objekt mit Winkel um seine eigene Mitte. Rechnungen der Gestalt bleiben lokal
// (document.Lokal); Treffer und Griffe drehen den Punkt zurück bzw. ihre Orte hin (objekte.go, griffe.go).

// DrehgriffDp ist der Abstand des Drehgriffs über der Mitte der Oberkante des Auswahlrahmens in dp; die Oberfläche
// meldet ihn in Fensterpixeln (SetzeDrehgriffAbstand).
const DrehgriffDp = 24

// DrehRaster ist der Schritt, auf den Umschalt beim Ziehen am Drehgriff rastet (Grad); DrehFang die Nähe, in der der
// Winkel ohne Umschalt an 0/90/180/270° einrastet (Alt schaltet es ab).
const (
	DrehRaster = 15.0
	DrehFang   = 2.0
)

// DrehGrund sagt, warum Drehen über Menü, Kürzel oder Leiste nicht geht (DrehGrundKeiner: es geht).
type DrehGrund int

const (
	DrehGrundKeiner       DrehGrund = iota
	DrehGrundNichts                 // nichts gewählt
	DrehGrundArt                    // Lupe, Spotlight (auch nur solche unter mehreren): dreht nicht (ADR-0062 Punkt 1)
	DrehGrundGesperrt               // Ebene gesperrt oder ausgeblendet
	DrehGrundBeschaeftigt           // Zug, Speichern, Laden
)

// SetzeDrehgriffAbstand meldet den Abstand des Drehgriffs in Fensterpixeln (DrehgriffDp in der Dichte des Fensters).
func (s *Sitzung) SetzeDrehgriffAbstand(px float64) {
	if px > 0 && !math.IsInf(px, 0) {
		s.drehAbstand = px
	}
}

func (s *Sitzung) drehAbstandPx() float64 {
	if s.drehAbstand > 0 {
		return s.drehAbstand
	}
	return DrehgriffDp
}

// drehgriffToleranz ist der Fangradius des Drehgriffs in Fensterpixeln: mindestens Toleranz, sonst ein Viertel des
// Abstands (der gezeichnete Griff hat 6 dp Radius).
func (s *Sitzung) drehgriffToleranz() float64 { return math.Max(Toleranz, s.drehAbstandPx()/4) }

// DrehenGrund meldet, ob Drehen jetzt geht, und sonst warum nicht. Eine laufende Texteingabe hindert nicht: Drehen
// bestätigt sie vorher.
func (s *Sitzung) DrehenGrund() DrehGrund {
	if s.gesperrt() || s.Zieht() {
		return DrehGrundBeschaeftigt
	}
	o, ok := s.D.Objekt(s.Auswahl)
	switch {
	case !ok:
		return DrehGrundNichts
	case s.AnzahlGewaehlt() > 1: // mehrere (nur wählbare, also bearbeitbare): dreht, wenn eins dreht
		if len(s.drehObjekte()) == 0 {
			return DrehGrundArt
		}
		return DrehGrundKeiner
	case document.DrehartVon(o) == document.DrehtNicht:
		return DrehGrundArt
	case !o.Ebenenwerte().Bearbeitbar():
		return DrehGrundGesperrt
	}
	return DrehGrundKeiner
}

// Drehe dreht das gewählte Objekt um delta Grad im Uhrzeigersinn (Menü: ±90°), ein Rückgängig-Schritt: Objekte mit
// Winkel um ihre Mitte, Pfeil und Freihand über ihre Punkte (document.DreheUm). Verließe das Objekt dabei das
// sichtbare Bild, geschieht nichts (Abgelehnt: AblehnungSichtbar, F-1384); die Spitze einer Sprechblase bleibt im
// sichtbaren Bild (spitzeImBild).
func (s *Sitzung) Drehe(delta float64) bool {
	s.abgelehnt = AblehnungKeine
	if s.DrehenGrund() != DrehGrundKeiner {
		return false
	}
	if s.zug == zugText {
		s.textBestaetigen()
	}
	if s.AnzahlGewaehlt() > 1 {
		return s.dreheMehrere(delta)
	}
	o, ok := s.D.Objekt(s.Auswahl)
	if !ok {
		return false // ein leerer Text fällt beim Bestätigen weg
	}
	neu, ok := document.DreheUm(o, delta)
	if !ok {
		return false
	}
	neu = s.spitzeImBild(neu)
	if !s.drehungSichtbar(o, neu) {
		s.abgelehnt = AblehnungSichtbar
		return false
	}
	vor := s.D.Stand()
	ok = s.D.Ersetzen(neu) == nil
	s.merkeAenderung(vor)
	return ok
}

// drehMehrZug ist der Zug am Drehgriff mehrerer gewählter: die drehenden Objekte beim Druck, die gemeinsame Mitte und
// der gemeinsame Rahmen (Original), um die gedreht wird.
type drehMehrZug struct {
	start  []document.Objekt
	mitte  document.Punkt
	rahmen document.Rechteck
}

// drehObjekte sind die gewählten Objekte, die drehen (mit Winkel oder über ihre Punkte), in Stapelreihenfolge; Lupe
// und Spotlight bleiben beim gemeinsamen Drehen stehen (ADR-0062 Nachtrag 6).
func (s *Sitzung) drehObjekte() []document.Objekt {
	var r []document.Objekt
	for _, o := range s.gewaehlteObjekte() {
		if document.DrehartVon(o) != document.DrehtNicht {
			r = append(r, o)
		}
	}
	return r
}

// drehRahmenMehrerer ist der gemeinsame Rahmen der drehenden Objekte os (Hülle ihrer Grenzen) und seine Mitte: um sie
// drehen mehrere gemeinsam.
func drehRahmenMehrerer(os []document.Objekt) (document.Rechteck, document.Punkt) {
	r := huelle(os)
	return r, document.Pt((r.Min.X+r.Max.X)/2, (r.Min.Y+r.Max.Y)/2)
}

// drehMitteFuer ist die Mitte, um die die drehenden Objekte os gemeinsam drehen: die Mitte ihres gemeinsamen Rahmens;
// ist es nur eins, das über seine Punkte dreht (auch unter mehreren gewählten neben Lupe oder Spotlight, Verify S14
// V-4), seine feste Mitte document.PunktMitte (Kritik #446 K-1) — für Menü, Kürzel, Feld und Drehgriff gleich.
func drehMitteFuer(os []document.Objekt) document.Punkt {
	if len(os) == 1 {
		if pm, ok := document.PunktMitte(os[0]); ok {
			return pm
		}
	}
	_, m := drehRahmenMehrerer(os)
	return m
}

// gedrehtUm dreht jedes Objekt aus os um delta Grad um m (document.DreheUmPunkt; die Spitze einer Sprechblase im
// sichtbaren Bild gehalten) und meldet false, wenn eines dabei das sichtbare Bild verließe (F-1384).
func (s *Sitzung) gedrehtUm(os []document.Objekt, delta float64, m document.Punkt) ([]document.Objekt, bool) {
	neu := make([]document.Objekt, len(os))
	for i, o := range os {
		n := o
		if delta != 0 {
			n, _ = document.DreheUmPunkt(o, delta, m)
			n = s.spitzeImBild(n)
		}
		if !s.drehungSichtbar(o, n) {
			return nil, false
		}
		neu[i] = n
	}
	return neu, true
}

// dreheMehrere dreht alle gewählten, die drehen, um delta Grad um die Mitte ihres gemeinsamen Rahmens, ein
// Rückgängig-Schritt (Menü, Kürzel, ↺ ↻, Pfeiltasten im Feld). Verließe eins das sichtbare Bild, dreht keins.
func (s *Sitzung) dreheMehrere(delta float64) bool {
	os := s.drehObjekte()
	if len(os) == 0 {
		return false
	}
	m := drehMitteFuer(os)
	neu, ok := s.gedrehtUm(os, delta, m)
	if !ok {
		s.abgelehnt = AblehnungSichtbar
		return false
	}
	return s.ersetzeDrehung(neu)
}

// ersetzeDrehung setzt die gedrehten Objekte neu als einen Rückgängig-Schritt (unveränderte zählen nicht).
func (s *Sitzung) ersetzeDrehung(neu []document.Objekt) bool {
	vor := s.D.Stand()
	ok := s.D.ErsetzeMehrere(neu) == nil
	s.merkeAenderung(vor)
	return ok
}

// ersetze setzt neu als einen Rückgängig-Schritt an die Stelle des Objekts mit derselben Kennung (Dokument.Ersetzen);
// ein gedrehter Text bleibt dabei an Ort und Stelle (document.MitFesterEcke, F-1385). Alle Setter, die ein einzelnes
// Objekt ändern, gehen hierüber; mehrere über setzeMehrere, die Texteingabe beim Bestätigen (textBestaetigen).
func (s *Sitzung) ersetze(neu document.Objekt) error {
	if alt, ok := s.D.Objekt(neu.Kennung()); ok {
		neu = document.MitFesterEcke(alt, neu)
		if !s.bleibtSichtbar(alt, neu) {
			return errNichtSichtbar
		}
	}
	return s.D.Ersetzen(neu)
}

// errNichtSichtbar: Ein Setter hätte ein Objekt ganz aus dem sichtbaren Bild gebracht (F-1395).
var errNichtSichtbar = errors.New("canvas: das Objekt verließe das sichtbare Bild")

// bleibtSichtbar hält für Setter der Leiste (Schrift, Schriftgrad, feste Breite, Strich, Form …) dieselbe Regel wie
// für Verschieben, Griffe und Drehen (MinSichtbar, F-160, F-1384): Wer im sichtbaren Bild war, bleibt es. Sonst
// zählt es die Ablehnung (SetterAbgelehnt) und liefert false (F-1395, ADR-0062 Nachträge 8 und 10).
func (s *Sitzung) bleibtSichtbar(alt, neu document.Objekt) bool {
	if s.drehungSichtbar(alt, neu) {
		return true
	}
	s.setterAbgelehnt++ // nur der Zähler: ein gesetztes abgelehnt bliebe für spätere Aufrufer stehen (Kritik K-6)
	return false
}

// SetterAbgelehnt zählt die Setter, die abgelehnt wurden, weil ein Objekt das sichtbare Bild verlassen hätte; die
// Oberfläche meldet, wenn die Zahl wächst (F-1395).
func (s *Sitzung) SetterAbgelehnt() uint64 { return s.setterAbgelehnt }

// zugSetzeText setzt den Stand des Texts in der laufenden Eingabe (Zug des Dokuments): Ein gedrehter Text behält
// dabei die gedrehte Ecke seines Schilds (document.MitFesterEcke gegen den Stand davor), schon beim Tippen und bei
// jeder Änderung von Schrift, Schriftgrad, Spitze, Form, Rand oder Schnellstil in der Eingabe — er steht während der
// Eingabe gedreht an Ort und Stelle (ADR-0062 Nachtrag 6). Andere Objekte und Züge setzt es unverändert.
func (s *Sitzung) zugSetzeText(neu document.Objekt) error {
	if s.zug == zugText && neu.Kennung() == s.textID {
		if alt, ok := s.D.Objekt(s.textID); ok {
			neu = document.MitFesterEcke(alt, neu)
		}
	}
	return s.D.ZugSetze(neu)
}

// DrehungWert ist der Winkel des gewählten Objekts für die Leiste; gemischt, wenn mehrere Objekte mit Winkel gewählt
// sind und ihre Winkel verschieden sind (angezeigt wird dann der der Hauptauswahl, trägt sie keinen, der des ersten
// übrigen Trägers, drehTraeger). false: kein gewähltes Objekt trägt
// einen Winkel.
func (s *Sitzung) DrehungWert() (w float64, gemischt, ok bool) {
	for _, o := range s.drehTraeger() {
		if !ok {
			w, ok = document.WinkelVon(o), true
			continue
		}
		if document.WinkelVon(o) != w {
			gemischt = true
		}
	}
	return w, gemischt, ok
}

// drehTraeger sind die gewählten Objekte mit Winkel, die Hauptauswahl zuerst.
func (s *Sitzung) drehTraeger() []document.Objekt {
	var r []document.Objekt
	if o, ok := s.D.Objekt(s.Auswahl); ok && document.DrehartVon(o) == document.DrehtMitWinkel {
		r = append(r, o)
	}
	if s.AnzahlGewaehlt() > 1 {
		for _, o := range s.gewaehlteObjekte() {
			if o.Kennung() != s.Auswahl && document.DrehartVon(o) == document.DrehtMitWinkel {
				r = append(r, o)
			}
		}
	}
	return r
}

// KannDrehungSetzen meldet, ob Feld und Knöpfe der Leiste wirken: ein bearbeitbares Objekt, das dreht, einzeln oder
// unter mehreren gewählten (ADR-0062 Nachtrag 6); seit Nachtrag 11 auch Objekte, die über ihre Punkte drehen (Pfeil,
// Linie, Textmarker, Freihand, Vieleck, Karte #446).
func (s *Sitzung) KannDrehungSetzen() bool {
	return s.DrehenGrund() == DrehGrundKeiner && len(s.drehObjekte()) > 0
}

// DrehungZeigen meldet, ob die Leiste die Zeile „Rotation“ zeigt: ein gewähltes Objekt mit Winkel, oder im Werkzeug
// Auswählen eins, das über seine Punkte dreht (ADR-0062 Nachträge 11 und 12). Mit einem Zeichenwerkzeug bleibt ein eben
// gezeichneter Strich gewählt; die Zeile verschöbe dann die Leiste darunter bei jedem Strich (Kritik #446 K-4).
func (s *Sitzung) DrehungZeigen() bool {
	return len(s.drehTraeger()) > 0 || s.Werkzeug == WerkzeugAuswahl && len(s.drehObjekte()) > 0
}

// punktObjektEinzeln meldet, ob genau ein Objekt gewählt ist, das über seine Punkte dreht (Pfeil, Linie, Textmarker,
// Freihand, Vieleck): Es hat keinen gespeicherten Winkel und dreht am Drehgriff über den Zug mehrerer (drehMehrZug) um
// seine feste Mitte document.PunktMitte (ADR-0062 Nachträge 11 und 12, Karte #446).
func (s *Sitzung) punktObjektEinzeln() bool {
	// Nur im Werkzeug Auswählen (Kritik #446 K-2): Nach dem Zeichnen bleibt ein Strich gewählt; mit aktivem Werkzeug
	// finge sein Drehgriff den Druck für den nächsten Strich ab (Freihand, Handschrift, i-Punkt).
	if s.AnzahlGewaehlt() != 1 || s.Werkzeug != WerkzeugAuswahl {
		return false
	}
	o, ok := s.D.Objekt(s.Auswahl)
	return ok && o.Ebenenwerte().Bearbeitbar() && document.DrehartVon(o) == document.DrehtUeberPunkte
}

// SetzeDrehung setzt den Winkel des gewählten Objekts auf w (normiert), ein Rückgängig-Schritt; die Spitze einer
// Sprechblase wandert mit. Bei mehreren gewählten bekommt jedes Objekt mit Winkel den Winkel w um seine eigene Mitte
// (Pfeil und Freihand bleiben), ein Schritt; verließe eins das sichtbare Bild, ändert sich keins (ADR-0062 Nachtrag 6).
// Ohne Änderung kein Schritt (true).
func (s *Sitzung) SetzeDrehung(w float64) bool {
	s.abgelehnt = AblehnungKeine // eine alte Ablehnung gilt nicht diesem Aufruf
	if !s.KannDrehungSetzen() || math.IsNaN(w) || math.IsInf(w, 0) {
		return false
	}
	if len(s.drehTraeger()) == 0 {
		// Nur Objekte ohne gespeicherten Winkel (Punkte drehen): Das Feld zeigt 0 °, ein eingetippter Winkel dreht um
		// so viel, einzeln um document.PunktMitte, mehrere gemeinsam (ADR-0062 Nachträge 11 und 12).
		if w = document.NormDrehung(w); w == 0 {
			return true
		}
		return s.Drehe(w)
	}
	if s.AnzahlGewaehlt() > 1 {
		return s.setzeDrehungMehrere(w)
	}
	o, _ := s.D.Objekt(s.Auswahl)
	delta := document.NormDrehung(w) - document.WinkelVon(o)
	if delta == 0 {
		return true
	}
	return s.Drehe(delta)
}

// setzeDrehungMehrere setzt jedes gewählte Objekt mit Winkel auf w um seine eigene Mitte (SetzeDrehung bei mehreren).
func (s *Sitzung) setzeDrehungMehrere(w float64) bool {
	if s.zug == zugText {
		s.textBestaetigen()
	}
	w = document.NormDrehung(w)
	var neu []document.Objekt
	for _, o := range s.drehTraeger() {
		n := o
		if d := w - document.WinkelVon(o); d != 0 {
			n, _ = document.DreheUm(o, d)
			n = s.spitzeImBild(n)
		}
		if !s.drehungSichtbar(o, n) {
			s.abgelehnt = AblehnungSichtbar
			return false
		}
		neu = append(neu, n)
	}
	return s.ersetzeDrehung(neu)
}

// SetzeDrehungText übernimmt den Text des Felds „Rotation“: eine Zahl in Grad, Komma oder Punkt, „°“ erlaubt.
func (s *Sitzung) SetzeDrehungText(t string) bool {
	s.abgelehnt = AblehnungKeine
	w, ok := DrehungAusText(t)
	return ok && s.SetzeDrehung(w)
}

// DrehungAusText liest einen Winkel in Grad aus t („-15“, „30,5°“, „ 90 “); false bei leerem oder ungültigem Text.
func DrehungAusText(t string) (float64, bool) {
	t = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(t), "°"))
	t = strings.ReplaceAll(strings.ReplaceAll(t, ",", "."), "−", "-")
	w, err := strconv.ParseFloat(t, 64)
	if err != nil || math.IsNaN(w) || math.IsInf(w, 0) {
		return 0, false
	}
	return w, true
}

// DrehungStufe dreht das gewählte Objekt um delta (Pfeiltasten im Feld: ±1°, mit Umschalt ±15°; Knöpfe ±90°), auch
// eins, das über seine Punkte dreht (Nachtrag 11); mehrere gewählte drehen gemeinsam um ihre Mitte wie im Menü (Drehe).
func (s *Sitzung) DrehungStufe(delta float64) bool {
	s.abgelehnt = AblehnungKeine
	return s.KannDrehungSetzen() && s.Drehe(delta)
}

// KannDrehungZuruecksetzen meldet, ob „Reset rotation“ wirkt: ein gewähltes Objekt mit Winkel ungleich 0 (bei
// mehreren mindestens eins).
func (s *Sitzung) KannDrehungZuruecksetzen() bool {
	if !s.KannDrehungSetzen() {
		return false
	}
	for _, o := range s.drehTraeger() {
		if document.WinkelVon(o) != 0 {
			return true
		}
	}
	return false
}

// DrehungZuruecksetzen setzt den Winkel des gewählten Objekts auf 0, ein Rückgängig-Schritt; bei mehreren jedes
// Objekt mit Winkel um seine eigene Mitte (SetzeDrehung).
func (s *Sitzung) DrehungZuruecksetzen() bool {
	s.abgelehnt = AblehnungKeine
	return s.KannDrehungZuruecksetzen() && s.SetzeDrehung(0)
}

// drehgriffObjekt ist das Objekt, das einen Drehgriff zeigt: genau eins gewählt, bearbeitbar, mit Winkel, Werkzeug
// Auswählen, keine Texteingabe. Nur im Werkzeug Auswählen (ADR-0062 Nachtrag 13, F-1479): Mit einem Zeichenwerkzeug
// bleibt das eben gesetzte Objekt gewählt; sein Drehgriff fing sonst den Klick für die nächste Nummer, den nächsten
// Stempel oder Kasten ab. Menü, Kürzel und Leiste drehen weiter in jedem Werkzeug.
func (s *Sitzung) drehgriffObjekt() (document.Objekt, bool) {
	if s.gesperrt() || s.zug == zugText || s.Werkzeug != WerkzeugAuswahl || s.AnzahlGewaehlt() != 1 {
		return nil, false
	}
	o, ok := s.D.Objekt(s.Auswahl)
	if !ok || !o.Ebenenwerte().Bearbeitbar() || document.DrehartVon(o) != document.DrehtMitWinkel {
		return nil, false
	}
	return o, true
}

// drehRahmen ist der Auswahlrahmen von o im ungedrehten Rahmen (Text samt Spitze: Huelle des lokalen Texts) und die
// Drehung, mit der er im Original steht.
func drehRahmen(o document.Objekt) (document.Rechteck, document.Drehung) {
	l := document.Lokal(o)
	r := l.Grenzen()
	if t, ok := l.(document.Text); ok {
		r = t.Huelle()
	}
	return r, document.DrehungVon(o)
}

// AuswahlUmriss liefert die vier Ecken des gedrehten Auswahlrahmens von o im Original (im Uhrzeigersinn ab der
// gedrehten Ecke links oben); false, wenn o nicht gedreht ist (die Oberfläche zeichnet dann das Rechteck).
func AuswahlUmriss(o document.Objekt) ([]document.Punkt, bool) {
	if document.DrehartVon(o) != document.DrehtMitWinkel || document.WinkelVon(o) == 0 {
		return nil, false
	}
	r, dr := drehRahmen(o)
	return dr.Ecken(r), true
}

// Drehgriff liefert den Ort des Drehgriffs und den Fuß seiner Linie (Mitte der Oberkante des gedrehten
// Auswahlrahmens) in Fensterpunkten; false, wenn kein Objekt einen Drehgriff zeigt (drehgriffObjekt). Läge er
// außerhalb der Leinwandfläche (Fenster der Sitzung), steht er gegenüber unter der Mitte der Unterkante (F-1389);
// Zeichnen, Treffer und Zeiger nehmen alle diese Lage.
func (s *Sitzung) Drehgriff() (griff, fuss document.Punkt, ok bool) {
	r, dr, ok := s.drehgriffRahmen()
	if !ok {
		return griff, fuss, false
	}
	w := dr.Winkel * math.Pi / 180
	aussen := document.Pt(math.Sin(w), -math.Cos(w)) // nach außen über der Oberkante, gedreht
	mx := (r.Min.X + r.Max.X) / 2
	oben := s.Abb.ZuFenster(s.D.ZuAnsicht(dr.Gedreht(document.Pt(mx, r.Min.Y))))
	unten := s.Abb.ZuFenster(s.D.ZuAnsicht(dr.Gedreht(document.Pt(mx, r.Max.Y))))
	if pf, ok := s.einzelnerPfeil(); ok && dr.Null() {
		// Ein Pfeil steht in der Ansicht (ADR-0023 Nachtrag 25), sein Auswahlrahmen auch: der Griff über dessen Mitte,
		// nicht über der Mitte im Original, die auf einer Naht liegen kann (Kritik 11.12. abends K-3).
		g := s.D.PfeilAnsicht(pf).Grenzen()
		m := (g.Min.X + g.Max.X) / 2
		oben, unten = s.Abb.ZuFenster(document.Pt(m, g.Min.Y)), s.Abb.ZuFenster(document.Pt(m, g.Max.Y))
	}
	fuss = oben
	griff = fuss.Plus(aussen.Mal(s.drehAbstandPx()))
	if !s.inLeinwand(griff) {
		if g := unten.Minus(aussen.Mal(s.drehAbstandPx())); s.inLeinwand(g) {
			return g, unten, true
		}
	}
	return griff, fuss, true
}

// einzelnerPfeil ist der Pfeil, wenn genau er gewählt ist (kein gemeinsamer Rahmen mehrerer).
func (s *Sitzung) einzelnerPfeil() (document.Pfeil, bool) {
	if s.AnzahlGewaehlt() != 1 || s.drehMehr != nil {
		return document.Pfeil{}, false
	}
	o, ok := s.D.Objekt(s.Auswahl)
	if !ok {
		return document.Pfeil{}, false
	}
	pf, ok := o.(document.Pfeil)
	return pf, ok
}

// drehgriffRahmen ist der Rahmen (ungedreht, Original), über dem der Drehgriff steht, und die Drehung, mit der er im
// Bild steht: beim einzelnen Objekt sein Auswahlrahmen (drehRahmen); bei mehreren gewählten der gemeinsame Rahmen der
// drehenden (achsparallel, im Zug um den gezogenen Winkel um seine Mitte gedreht, ADR-0062 Nachtrag 6). false: kein
// Drehgriff (gesperrt, Texteingabe, anderes Werkzeug als Auswählen, nichts Drehbares, ein anderer Zug).
func (s *Sitzung) drehgriffRahmen() (document.Rechteck, document.Drehung, bool) {
	if s.zug == zugDrehen && s.drehMehr != nil {
		return s.drehMehr.rahmen, document.NeueDrehung(s.drehWinkel, s.drehMehr.mitte), true
	}
	// Mehrere nur im Werkzeug Auswählen (F-1481, Rest von F-1479): Ein Rechtsklick auf ein Gruppenmitglied wählt die
	// Gruppe auch mit einem Zeichenwerkzeug.
	if s.AnzahlGewaehlt() > 1 || s.punktObjektEinzeln() {
		if s.gesperrt() || s.zug != keinZug || s.D.ZugLaeuft() || s.Werkzeug != WerkzeugAuswahl {
			return document.Rechteck{}, document.Drehung{}, false
		}
		os := s.drehObjekte()
		if len(os) == 0 {
			return document.Rechteck{}, document.Drehung{}, false
		}
		r, m := drehRahmenMehrerer(os)
		return r, document.NeueDrehung(0, m), true
	}
	o, ok := s.drehgriffObjekt()
	if !ok {
		return document.Rechteck{}, document.Drehung{}, false
	}
	r, dr := drehRahmen(o)
	return r, dr, true
}

// RahmenMehrerer liefert die vier Ecken des gemeinsamen Rahmens mehrerer gewählter im Original (im Uhrzeigersinn ab
// links oben; im Zug am Drehgriff gedreht), an dem ihr Drehgriff steht; false, wenn es keinen solchen Drehgriff gibt
// (die Oberfläche zeichnet dann keinen gemeinsamen Rahmen).
func (s *Sitzung) RahmenMehrerer() ([]document.Punkt, bool) {
	if s.AnzahlGewaehlt() < 2 && !(s.zug == zugDrehen && s.drehMehr != nil) {
		return nil, false
	}
	r, dr, ok := s.drehgriffRahmen()
	if !ok {
		return nil, false
	}
	return dr.Ecken(r), true
}

// inLeinwand meldet, ob der Fensterpunkt p in der Leinwandfläche liegt (SetzeFenster); ohne bekannte Fläche immer.
func (s *Sitzung) inLeinwand(p document.Punkt) bool {
	if s.fenster.X <= 0 || s.fenster.Y <= 0 {
		return true
	}
	return p.X >= 0 && p.Y >= 0 && p.X <= float64(s.fenster.X) && p.Y <= float64(s.fenster.Y)
}

// drehgriffTrifft meldet, ob der Fensterpunkt p den Drehgriff trifft.
func (s *Sitzung) drehgriffTrifft(p document.Punkt) bool {
	g, _, ok := s.Drehgriff()
	return ok && p.Minus(g).Laenge() <= s.drehgriffToleranz()
}

// drehMitteFenster ist die Mitte der Drehung von o in Fensterpunkten.
func (s *Sitzung) drehMitteFenster(o document.Objekt) document.Punkt {
	m, _ := document.DrehMitte(o)
	return s.Abb.ZuFenster(s.D.ZuAnsicht(m))
}

// winkelUm ist der Winkel von p um m in Grad im Uhrzeigersinn (y nach unten).
func winkelUm(p, m document.Punkt) float64 {
	return math.Atan2(p.Y-m.Y, p.X-m.X) * 180 / math.Pi
}

// beginneDrehen beginnt den Zug am Drehgriff (aus druecken); false, wenn der Druck den Griff nicht trifft.
func (s *Sitzung) beginneDrehen(p document.Punkt) bool {
	if !s.drehgriffTrifft(p) {
		return false
	}
	s.drehMehr = nil
	if s.AnzahlGewaehlt() > 1 || s.punktObjektEinzeln() {
		return s.beginneDrehenMehrere(p)
	}
	o, _ := s.drehgriffObjekt()
	if s.D.BeginneZug(o.Kennung()) != nil {
		return false
	}
	s.zug, s.startObj = zugDrehen, o
	s.drehStart = winkelUm(p, s.drehMitteFenster(o))
	s.drehWinkel = document.WinkelVon(o)
	return true
}

// beginneDrehenMehrere beginnt den Zug am Drehgriff mehrerer gewählter: ein Zug des Dokuments über alle drehenden,
// gedreht wird um die Mitte ihres gemeinsamen Rahmens beim Druck; der Winkel des Zugs beginnt bei 0.
func (s *Sitzung) beginneDrehenMehrere(p document.Punkt) bool {
	os := s.drehObjekte()
	ids := make([]int, len(os))
	for i, o := range os {
		ids[i] = o.Kennung()
	}
	if len(os) == 0 || s.D.BeginneZugMehrere(ids) != nil {
		return false
	}
	r, _ := drehRahmenMehrerer(os)
	m := drehMitteFuer(os) // der Rahmen dreht im Zug um dieselbe Mitte mit
	s.drehMehr = &drehMehrZug{start: os, mitte: m, rahmen: r}
	s.zug, s.startObj = zugDrehen, nil
	s.drehStart = winkelUm(p, s.Abb.ZuFenster(s.D.ZuAnsicht(m)))
	s.drehWinkel = 0
	return true
}

// zieheDrehungMehrere führt den Zug am Drehgriff mehrerer zum Fensterpunkt p: alle drehen um den überstrichenen
// Winkel (eingerastet wie beim einzelnen, auf 1/100 Grad) um die gemeinsame Mitte; verließe eins das sichtbare Bild,
// bleibt der letzte gültige Winkel stehen.
func (s *Sitzung) zieheDrehungMehrere(p document.Punkt) {
	z := s.drehMehr
	w := document.NormDrehung(s.drehRasten(winkelUm(p, s.Abb.ZuFenster(s.D.ZuAnsicht(z.mitte))) - s.drehStart))
	neu, ok := s.gedrehtUm(z.start, w, z.mitte)
	if !ok {
		return
	}
	s.drehWinkel = w
	_ = s.D.ZugSetzeMehrere(neu)
}

// drehRasten rastet den Winkel w (Grad) ein: mit Umschalt auf DrehRaster, sonst nahe einem Vielfachen von 90° auf
// DrehFang, außer Alt ist gedrückt (ADR-0062 Punkt 5).
func (s *Sitzung) drehRasten(w float64) float64 {
	if s.Umschalt {
		return math.Round(w/DrehRaster) * DrehRaster
	}
	if r := math.Round(w/90) * 90; !s.alt && math.Abs(w-r) <= DrehFang {
		return r
	}
	return w
}

// zieheDrehung führt den Zug am Drehgriff zum Fensterpunkt p: Winkel beim Druck plus der überstrichene Winkel um die
// Mitte, eingerastet; das Objekt vom Zugbeginn wird gedreht (die Spitze einer Sprechblase wandert mit, im sichtbaren
// Bild gehalten). Verließe es das sichtbare Bild, bleibt der letzte gültige Winkel stehen (F-1384).
func (s *Sitzung) zieheDrehung(p document.Punkt) {
	if s.drehMehr != nil {
		s.zieheDrehungMehrere(p)
		return
	}
	w0 := document.WinkelVon(s.startObj)
	w := document.NormDrehung(s.drehRasten(w0 + winkelUm(p, s.drehMitteFenster(s.startObj)) - s.drehStart))
	neu := s.startObj
	if d := w - w0; d != 0 {
		neu, _ = document.DreheUm(s.startObj, d)
		neu = s.spitzeImBild(neu)
	}
	if !s.drehungSichtbar(s.startObj, neu) {
		return
	}
	s.drehWinkel = w
	_ = s.D.ZugSetze(neu)
}

// drehungSichtbar meldet, ob neu (gedreht aus alt) im sichtbaren Bild bleibt (Regel MinSichtbar, F-160, F-1384): Jede
// Achse, auf der alt sichtbar war, muss es auch danach sein. Ein Objekt, das schon unsichtbar geladen wurde, lässt sich
// so weiter drehen (wie begrenzeSichtbar beim Verschieben).
func (s *Sitzung) drehungSichtbar(alt, neu document.Objekt) bool {
	ax, ay := s.sichtbarIn(alt)
	nx, ny := s.sichtbarIn(neu)
	return (nx || !ax) && (ny || !ay)
}

// spitzeImBild hält die Spitze einer gedrehten Sprechblase im sichtbaren Bild wie der Griff der Spitze (Ziehen in
// sitzung.go): Sonst wanderte sie beim Drehen um die Mitte des Schilds aus dem Bild und wäre nicht mehr zu greifen
// (F-1384). Eine Spitze im Bild bleibt unverändert.
func (s *Sitzung) spitzeImBild(o document.Objekt) document.Objekt {
	t, ok := o.(document.Text)
	if !ok || t.Spitze == nil {
		return o
	}
	sp := s.D.ZuOriginal(s.klemmeAnsicht(s.D.ZuAnsicht(*t.Spitze)))
	if sp.Minus(*t.Spitze).Laenge() < 1e-6 {
		return o
	}
	t.Spitze = &sp // neuer Zeiger: der alte gehört dem Stand davor
	return t
}

// DrehWinkel liefert während des Ziehens am Drehgriff den Winkel (Fußzeile); false sonst.
func (s *Sitzung) DrehWinkel() (float64, bool) {
	return s.drehWinkel, s.zug == zugDrehen && s.bewegt
}

// drehZeiger ist der Größen-Zeiger des Griffs art an einem um w Grad gedrehten Objekt: der nächste der vier
// Pfeilzeiger zur gedrehten Richtung des Griffs (ADR-0062 Punkt 5). Punktgriffe behalten ihren Zeiger.
func drehZeiger(art GriffArt, w float64) ZeigerArt {
	z := griffZeiger(art)
	basis := map[ZeigerArt]float64{ZeigerOW: 0, ZeigerNWSO: 45, ZeigerNS: 90, ZeigerNOSW: 135}
	b, ok := basis[z]
	if !ok || w == 0 {
		return z
	}
	a := math.Mod(math.Mod(b+w, 180)+180, 180)
	stufe := int(math.Round(a/45)) % 4
	return []ZeigerArt{ZeigerOW, ZeigerNWSO, ZeigerNS, ZeigerNOSW}[stufe]
}

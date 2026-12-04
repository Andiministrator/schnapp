// SPDX-License-Identifier: GPL-3.0-or-later

package document

import (
	"fmt"
	"image/color"
	"math"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/Andiministrator/schnapp/internal/fonts"
)

// Objekt ist eine Beschriftung über dem Bild. Objekte sind Werte: Ändern heißt, ein geändertes Objekt mit derselben
// Kennung einsetzen (Ersetzen, Zug).
type Objekt interface {
	// Kennung ist eindeutig im Dokument und bleibt über Änderungen gleich; 0 heißt „noch nicht eingefügt“.
	Kennung() int
	// Grenzen umfasst das Objekt (für Treffer und Neuzeichnen; darf großzügig sein).
	Grenzen() Rechteck
	// mitKennung liefert eine Kopie mit gesetzter Kennung.
	mitKennung(int) Objekt
	// pruefe meldet ungültige Werte (NaN, negative Größen).
	pruefe() error
	// Ebenenwerte liefert Name, Sichtbarkeit, Sperre und Deckkraft der Ebene (ADR-0032; über die Einbettung von Ebene).
	Ebenenwerte() Ebene
	// mitEbene liefert eine Kopie mit den Angaben e.
	mitEbene(e Ebene) Objekt
}

// Strich beschreibt Linienfarbe und -breite in Pixeln des Originals und das Muster (ADR-0021 Nachtrag 25; Nullwert
// voll).
type Strich struct {
	Farbe  color.NRGBA
	Breite float64
	Art    Strichart
}

func (s Strich) pruefe() error {
	if !groesse(s.Breite) {
		return fmt.Errorf("document: Strichbreite ungültig: %v", s.Breite)
	}
	if int(s.Art) >= len(strichartNamen) {
		return fmt.Errorf("document: Strichart ungültig: %d", s.Art)
	}
	return nil
}

// Pfeil ist eine quadratische Bézier-Kurve von A nach B mit Kontrollpunkt K; je Ende eine Spitzenart, Ende bei B
// (Nullwert Dreieck), Anfang bei A (Nullwert keine), beide KopfKeine ist eine Linie (ADR-0021 Nachträge 19 und 20;
// Gestalt über Form). Gerade ist er, wenn K auf der Mitte liegt. Der Nutzer zieht am Griff (Kurvenpunkt bei t = 0,5),
// nicht an K.
type Pfeil struct {
	Ebene
	ID      int
	A, B, K Punkt
	Strich  Strich
	Ende    Kopfart
	Anfang  Anfangskopf
	Rand    Rand // Umrandung um Schaft und Köpfe (ADR-0021 Nachtrag 31)
}

// GeraderPfeil liefert einen ungebogenen Pfeil von a nach b.
func GeraderPfeil(a, b Punkt, s Strich) Pfeil {
	return Pfeil{A: a, B: b, K: a.Plus(b).Mal(0.5), Strich: s}
}

// Punkt liefert den Kurvenpunkt bei t ∈ [0,1].
func (p Pfeil) Punkt(t float64) Punkt {
	u := 1 - t
	return p.A.Mal(u * u).Plus(p.K.Mal(2 * u * t)).Plus(p.B.Mal(t * t))
}

// Griff ist der Kurvenpunkt bei t = 0,5: (A + 2K + B) / 4.
func (p Pfeil) Griff() Punkt { return p.Punkt(0.5) }

// MitGriff liefert den Pfeil, dessen Kurve durch h läuft: K = 2h − (A+B)/2.
func (p Pfeil) MitGriff(h Punkt) Pfeil {
	p.K = h.Mal(2).Minus(p.A.Plus(p.B).Mal(0.5))
	return p
}

// RichtungAmEnde ist die normierte Tangente bei B (Richtung der Spitze); fallen Punkte zusammen, (1,0).
func (p Pfeil) RichtungAmEnde() Punkt {
	d := p.B.Minus(p.K)
	if d.Laenge() < 1e-9 {
		d = p.B.Minus(p.A)
	}
	if l := d.Laenge(); l >= 1e-9 {
		return d.Mal(1 / l)
	}
	return Punkt{1, 0}
}

func (p Pfeil) Kennung() int { return p.ID }
func (p Pfeil) Grenzen() Rechteck {
	r := R(p.A, p.B).Vereint(R(p.K, p.K))
	return aufgeweitet(r, p.Strich.Breite)
}
func (p Pfeil) mitKennung(id int) Objekt { p.ID = id; return p }
func (p Pfeil) pruefe() error {
	if !endlich(p.A.X, p.A.Y, p.B.X, p.B.Y, p.K.X, p.K.Y) {
		return fmt.Errorf("document: Pfeil mit ungültigen Koordinaten")
	}
	if err := p.Ebene.pruefe(); err != nil {
		return err
	}
	if err := p.pruefeForm(); err != nil {
		return err
	}
	if err := p.Rand.pruefe(); err != nil {
		return err
	}
	return p.Strich.pruefe()
}

// Kasten ist ein Rechteck mit Rand, wahlweise gefüllt (Fuellung.A > 0) und mit runden Ecken, oder mit Form FormEllipse
// die Ellipse in Bereich (ADR-0047; Eckradius gilt dann nicht).
type Kasten struct {
	Ebene
	ID        int
	Bereich   Rechteck
	Strich    Strich
	Fuellung  color.NRGBA
	Eckradius float64
	Form      Kastenform
	// Aussen macht den Kasten zum Spotlight (ADR-0053): die Füllung liegt außerhalb des Umrisses bis an den Rand des
	// Bilds, innen bleibt das Bild unberührt.
	Aussen bool
	// Drehung in Grad im Uhrzeigersinn um die Mitte des Bereichs, in (−180, 180] (ADR-0062); am Spotlight immer 0.
	Drehung float64
}

// WirksamerEckradius ist der Radius, mit dem Renderer, Editor und SVG-Export eine Ecke wirklich runden: höchstens die
// halbe kürzere Seite (in beiden Achsen gleich, nie elliptisch), unter einem halben Pixel gar nicht (F-108).
func WirksamerEckradius(radius, breite, hoehe float64) float64 {
	radius = max(0, min(radius, min(breite, hoehe)/2))
	if radius < 0.5 {
		return 0
	}
	return radius
}

// RundesRechteck liefert den Umriss des Rechtecks r mit dem Eckradius radius (WirksamerEckradius), je Ecke 13 Punkte auf
// dem Viertelkreis, ohne Rundung die vier Ecken. Der Renderer zeichnet damit Füllung und Strich eines Kastens, der Editor
// sucht damit die Bereiche, die der Strich eines runden Kastens berührt (StreckenStuecke, F-765, ADR-0023 Nachtrag 18).
func RundesRechteck(r Rechteck, radius float64) []Punkt {
	radius = WirksamerEckradius(radius, r.Breite(), r.Hoehe())
	if radius == 0 {
		return []Punkt{r.Min, Pt(r.Max.X, r.Min.Y), r.Max, Pt(r.Min.X, r.Max.Y)}
	}
	ecken := []struct {
		m Punkt
		w float64
	}{
		{Pt(r.Max.X-radius, r.Min.Y+radius), -math.Pi / 2},
		{Pt(r.Max.X-radius, r.Max.Y-radius), 0},
		{Pt(r.Min.X+radius, r.Max.Y-radius), math.Pi / 2},
		{Pt(r.Min.X+radius, r.Min.Y+radius), math.Pi},
	}
	const schritte = 12
	pts := make([]Punkt, 0, 4*(schritte+1))
	for _, e := range ecken {
		for i := 0; i <= schritte; i++ {
			w := e.w + math.Pi/2*float64(i)/schritte
			pts = append(pts, Pt(e.m.X+radius*math.Cos(w), e.m.Y+radius*math.Sin(w)))
		}
	}
	return pts
}

// EckigerRahmen zerlegt den Strich eines Kastens ohne Rundung (WirksamerEckradius = 0) in überlappungsfreie
// Rechtecke mit spitzen Außenecken (Gehrung, F-498): oben und unten über die ganze Breite, links und rechts dazwischen.
// Ist der Innenraum durch den Strich verschwunden (Breite oder Höhe höchstens eine Strichbreite), bleibt ein einziges
// Rechteck. Renderer und Editor zeichnen genau diese Rechtecke; das SVG sagt dasselbe mit stroke-linejoin="miter".
func EckigerRahmen(r Rechteck, strichBreite float64) []Rechteck {
	h := strichBreite / 2
	a, b := r.Min.Minus(Punkt{h, h}), r.Max.Plus(Punkt{h, h})
	ia, ib := r.Min.Plus(Punkt{h, h}), r.Max.Minus(Punkt{h, h})
	if ia.X >= ib.X || ia.Y >= ib.Y {
		return []Rechteck{{a, b}}
	}
	return []Rechteck{
		{a, Punkt{b.X, ia.Y}},
		{Punkt{a.X, ib.Y}, b},
		{Punkt{a.X, ia.Y}, Punkt{ia.X, ib.Y}},
		{Punkt{ib.X, ia.Y}, Punkt{b.X, ib.Y}},
	}
}

func (k Kasten) Kennung() int { return k.ID }

// Grenzen umfasst Bereich und Strich; gedreht das achsparallele Rechteck um die gedrehte Gestalt (ADR-0062 Punkt 2,
// bei der Ellipse um die gedrehte Ellipse).
func (k Kasten) Grenzen() Rechteck {
	g := aufgeweitet(k.Bereich, k.Strich.Breite)
	dr := DrehungVon(k)
	if dr.Null() {
		return g
	}
	if k.Ellipse() {
		return ellipsenHuelle(R(k.Bereich.Min, k.Bereich.Max), k.Strich.Breite/2, dr)
	}
	return dr.Huelle(g)
}
func (k Kasten) mitKennung(id int) Objekt { k.ID = id; return k }
func (k Kasten) pruefe() error {
	b := k.Bereich
	if !endlich(b.Min.X, b.Min.Y, b.Max.X, b.Max.Y) || !groesse(k.Eckradius) || b.Max.X < b.Min.X || b.Max.Y < b.Min.Y ||
		k.Form > FormEllipse || k.Aussen && k.Drehung != 0 {
		return fmt.Errorf("document: Kasten mit ungültigen Werten")
	}
	if err := pruefeDrehung(k.Drehung); err != nil {
		return err
	}
	if err := k.Ebene.pruefe(); err != nil {
		return err
	}
	return k.Strich.pruefe()
}

// Text ist ein Textfeld; Ort ist die linke obere Ecke, Hintergrund mit A = 0 heißt „ohne“.
type Text struct {
	Ebene
	ID           int
	Ort          Punkt
	Inhalt       string
	Schriftgrad  float64 // in Pixeln des Originals
	Farbe        color.NRGBA
	Hintergrund  color.NRGBA
	BreiteGrenze float64 // feste Breite des Textfelds, Umbruch darin (ADR-0021 Nachtrag 30); 0 = freier Text
	// Schrift ist der Familienname (leer = Go); fehlt die Familie, setzen alle in Go, der Name bleibt (ADR-0021
	// Nachtrag 10).
	Schrift         string
	Fett, Kursiv    bool
	Unterstrichen   bool
	Durchgestrichen bool
	Ausrichtung     Ausrichtung
	// Spitze macht den Text zur Sprechblase (ADR-0021 Nachtrag 13): die Stelle, auf die die Blase zeigt, in Pixeln des
	// Originals; nil = keine Spitze. Objekte sind Werte: Wer die Spitze ändert, setzt einen neuen Zeiger, schreibt nie
	// durch den alten.
	Spitze *Punkt
	// Blasenform ist die Form des Körpers einer Sprechblase (ADR-0051); sie wirkt nur mit Spitze.
	Blasenform Blasenform
	// Rand um das Schild, mit Spitze um Körper und Spitze (ADR-0021 Nachtrag 31).
	Rand Rand
	// Drehung in Grad im Uhrzeigersinn um die Mitte des Schilds, in (−180, 180] (ADR-0062). Die Spitze bleibt ein
	// Punkt im Original; die Gestalt (Zeilen, Schild, Körper, Dreieck) rechnet im ungedrehten Rahmen.
	Drehung float64
}

// Gleich meldet, ob a und b dasselbe Objekt mit denselben Werten sind. Anders als a == b vergleicht es die Spitze einer
// Sprechblase dem Wert nach, nicht ihre Adresse: Wer die Spitze ändert, setzt einen neuen Zeiger (auch bei gleichem
// Punkt), und das darf nicht als Änderung zählen (F-694). Wer Objekte auf Gleichheit prüft, nimmt diese Funktion.
func Gleich(a, b Objekt) bool {
	if va, ok := a.(Vieleck); ok { // Ecken dem Wert nach (ADR-0065 Punkt 1)
		vb, ok := b.(Vieleck)
		return ok && gleichesVieleck(va, vb)
	}
	if fa, ok := a.(Freihand); ok { // Punkte dem Wert nach (ADR-0049 Punkt 1)
		fb, ok := b.(Freihand)
		return ok && gleicheFreihand(fa, fb)
	}
	ta, okA := a.(Text)
	tb, okB := b.(Text)
	if !okA || !okB {
		return a == b
	}
	if (ta.Spitze == nil) != (tb.Spitze == nil) || ta.Spitze != nil && *ta.Spitze != *tb.Spitze {
		return false
	}
	ta.Spitze, tb.Spitze = nil, nil // nur die Kopien, nie durch den Zeiger schreiben
	return ta == tb
}

// Ausrichtung ist die Lage jeder Zeile in der Breite des Textblocks (der längsten Zeile).
type Ausrichtung uint8

const (
	AusrichtungLinks Ausrichtung = iota
	AusrichtungMitte
	AusrichtungRechts
)

func (t Text) Kennung() int { return t.ID }

// Grenzen ist das Schild des Textes: die gemessene Tinte der Glyphen (Schriftdatei, textFlaeche) mit
// TextInnenabstand Schriftgraden Rand. Renderer, Editor und SVG füllen den Hintergrund genau hier, Treffer,
// Auswahlrahmen und Verschieben nutzen dieselbe Fläche (F-108, F-149, F-172). Ein Textfeld (BreiteGrenze > 0) bricht um
// und reicht waagerecht über die ganze feste Breite (ADR-0021 Nachtrag 30 Punkt 6). Nur wenn die Schrift nicht zu laden ist, gilt die grobe Schätzung: je Zeile
// Schriftgrad × 1,3, je Zeichen Schriftgrad × 0,6, mit demselben Rand.
//
// Bei einer Sprechblase mit runder Form (ADR-0051 Punkt 2) ist es der Rahmen des Körpers, der das Schild einschließt.
//
// Gedreht (ADR-0062) ist es das achsparallele Rechteck um den gedrehten Rahmen.
func (t Text) Grenzen() Rechteck {
	if t.Drehung != 0 {
		return DrehungVon(t).Huelle(t.lokal().lokalGrenzen())
	}
	return t.lokalGrenzen()
}

// lokalGrenzen ist Grenzen ohne Drehung: das Schild bzw. der Rahmen des runden Körpers im ungedrehten Rahmen.
func (t Text) lokalGrenzen() Rechteck {
	g := t.schild()
	if t.rundeForm() {
		return koerperRahmen(t.Blasenform, g, t.Schriftgrad)
	}
	return g
}

// schild ist das Schild des Textes ohne Rücksicht auf die Form der Blase (siehe Grenzen).
func (t Text) schild() Rechteck {
	if r, ok := textFlaeche(t); ok {
		return r
	}
	zeilen, laengste, akt := 1, 0, 0
	for _, r := range t.Inhalt {
		if r == '\n' {
			zeilen++
			akt = 0
			continue
		}
		akt++
		laengste = max(laengste, akt)
	}
	d := Pt(TextInnenabstand*t.Schriftgrad, TextInnenabstand*t.Schriftgrad)
	b := float64(laengste) * t.Schriftgrad * 0.6
	return Rechteck{t.Ort.Minus(d), t.Ort.Plus(Punkt{b, float64(zeilen) * t.Schriftgrad * Zeilenabstand}).Plus(d)}
}
func (t Text) mitKennung(id int) Objekt { t.ID = id; return t }
func (t Text) pruefe() error {
	if !endlich(t.Ort.X, t.Ort.Y) || !groesse(t.Schriftgrad, t.BreiteGrenze) || t.Schriftgrad <= 0 || t.Schriftgrad > MaxSchrift {
		return fmt.Errorf("document: Text mit ungültigen Werten")
	}
	if t.Spitze != nil && !endlich(t.Spitze.X, t.Spitze.Y) {
		return fmt.Errorf("document: Text mit ungültiger Spitze")
	}
	if int(t.Blasenform) >= len(Blasenformen) {
		return fmt.Errorf("document: Text mit unbekannter Form der Sprechblase")
	}
	if (t.Schrift != "" && !fonts.NameGueltig(t.Schrift)) || t.Ausrichtung > AusrichtungRechts {
		return fmt.Errorf("document: Text mit ungültiger Schrift oder Ausrichtung")
	}
	if err := pruefeDrehung(t.Drehung); err != nil {
		return err
	}
	if err := t.Ebene.pruefe(); err != nil {
		return err
	}
	if err := t.Rand.pruefe(); err != nil {
		return err
	}
	// Zeichen, die XML nicht tragen kann, überstehen das Speichern nicht unverändert (F-62): ungültiges UTF-8 und
	// Steuerzeichen unter U+0020 außer Tabulator, Zeilenumbruch und Wagenrücklauf sowie U+FFFE/U+FFFF. Alles, was
	// XML 1.0 erlaubt, bleibt erlaubt — sonst würden Texte (etwa mit CRLF) beim Lesen strenger behandelt als beim
	// Schreiben (F-68).
	if !utf8.ValidString(t.Inhalt) {
		return fmt.Errorf("document: Text ist kein gültiges UTF-8")
	}
	if utf8.RuneCountInString(t.Inhalt) > MaxTextZeichen {
		return fmt.Errorf("document: Text hat mehr als %d Zeichen", MaxTextZeichen)
	}
	for _, r := range t.Inhalt {
		if (r < 0x20 && r != '\n' && r != '\t' && r != '\r') || r == 0xfffe || r == 0xffff {
			return fmt.Errorf("document: Text enthält das Steuerzeichen U+%04X", r)
		}
	}
	return nil
}

// Nummer ist eine Schritt-Nummer im Kreis.
type Nummer struct {
	Ebene
	ID     int
	Mitte  Punkt
	Wert   int
	Radius float64
	Farbe  color.NRGBA
	Rand   Rand // um den Kreis (ADR-0021 Nachtrag 31)
	// Drehung in Grad im Uhrzeigersinn um die Mitte, in (−180, 180] (ADR-0062): die Ziffern drehen mit.
	Drehung float64
}

func (n Nummer) Kennung() int { return n.ID }

// Grenzen umfasst den Kreis und die Ziffern: Bei drei und mehr Stellen ragen sie über den Kreis hinaus (F-172).
// Gedreht (ADR-0062) zählen die gedrehten Ziffern; der Kreis dreht in sich.
func (n Nummer) Grenzen() Rechteck {
	r := Rechteck{n.Mitte.Minus(Punkt{n.Radius, n.Radius}), n.Mitte.Plus(Punkt{n.Radius, n.Radius})}
	if z, ok, _ := nummerTinte(n); ok {
		r = r.Vereint(DrehungVon(n).Huelle(z))
	}
	return r
}
func (n Nummer) mitKennung(id int) Objekt { n.ID = id; return n }
func (n Nummer) pruefe() error {
	if !endlich(n.Mitte.X, n.Mitte.Y) || !groesse(n.Radius) || n.Radius <= 0 || n.Radius > MaxSchrift ||
		n.Wert < 0 || n.Wert > MaxNummer {
		return fmt.Errorf("document: Nummer mit ungültigen Werten")
	}
	if err := pruefeDrehung(n.Drehung); err != nil {
		return err
	}
	if err := n.Rand.pruefe(); err != nil {
		return err
	}
	return n.Ebene.pruefe()
}

func aufgeweitet(r Rechteck, um float64) Rechteck {
	h := um / 2
	return Rechteck{r.Min.Minus(Punkt{h, h}), r.Max.Plus(Punkt{h, h})}
}

// Zeichenbar liefert eine Textzeile so, wie Renderer und Editor sie zeichnen: Tabulator als vier Leerzeichen,
// andere Steuerzeichen (Wagenrücklauf, DEL, C1) weg — die Schrift hat für sie keine Glyphe und zeigte Ersatzkästchen
// (Kritik A-3, Verify V-3). Der gespeicherte Text bleibt unverändert.
func Zeichenbar(zeile string) string {
	zeile = strings.ReplaceAll(zeile, "\t", "    ")
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, zeile)
}

// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

// Werkzeug „Bereich“ (ADR-0063, Karte #325 Teil a): Ein gezogener Bereich der Ansicht — Rechteck oder Ellipse — ist
// Zustand der Sitzung, kein Objekt: nicht gespeichert, kein Rückgängig-Schritt, nicht in der Rettungskopie (Punkt 2).
// Die Handlungen damit (Schwärzen, Zuschneiden, Abdecken) sind Schritte im Verlauf; Kopieren und Texterkennung macht die
// Oberfläche mit Bereich und BereichPixel.

import (
	"errors"
	"image"
	"image/color"
	"math"
	"slices"

	"github.com/Andiministrator/schnapp/internal/document"
)

// BereichForm ist die Form eines Bereichs (ADR-0063 Punkt 1; Lasso seit Teil b, Nachtrag 4).
type BereichForm int

const (
	BereichRechteck BereichForm = iota // Voreinstellung
	BereichEllipse
	BereichLasso // frei gezogen, beim Loslassen geschlossen (Teil b)
)

// BereichFormen sind die Formen in der Reihenfolge der Leiste.
var BereichFormen = []BereichForm{BereichRechteck, BereichEllipse, BereichLasso}

// Bereich ist ein gewählter Bereich: Form und umgebender Rahmen in Ansichtspunkten (normiert, Min oben links); beim
// Lasso dazu der geschlossene Linienzug (Rahmen ist dessen Hülle). Punkte werden nie durchgeschrieben, nur ersetzt.
type Bereich struct {
	Form   BereichForm
	Rahmen document.Rechteck
	Punkte []document.Punkt // nur Lasso: Ansichtspunkte, geschlossen gedacht (Windungszahl)
	// Teile: Ab zwei Teilen ist der Bereich ihre Vereinigung (Teil c, Strg beim Aufziehen; ADR-0063 Nachtrag 7). Jeder
	// Teil ist ein einfacher Bereich ohne Teile; Rahmen ist dann die Hülle aller Teile, Form die des zuletzt
	// hinzugefügten Teils (ohne Bedeutung), Punkte nil. Wer Form oder Punkte liest, fragt vorher Mehrteilig.
	Teile []Bereich
}

// Gleich meldet, ob b und o derselbe Bereich sind (Form, Rahmen, Punkte und Teile dem Wert nach).
func (b Bereich) Gleich(o Bereich) bool {
	return b.Form == o.Form && b.Rahmen == o.Rahmen && slices.Equal(b.Punkte, o.Punkte) &&
		slices.EqualFunc(b.Teile, o.Teile, Bereich.Gleich)
}

// Mehrteilig meldet, ob der Bereich aus mehreren Teilen besteht (Teil c).
func (b Bereich) Mehrteilig() bool { return len(b.Teile) > 1 }

// Einzelteile sind die Teile des Bereichs: bei einem mehrteiligen seine Teile, sonst er selbst.
func (b Bereich) Einzelteile() []Bereich {
	if b.Mehrteilig() {
		return b.Teile
	}
	return []Bereich{b}
}

// Umriss ist der Umriss des Bereichs als geschlossenes Vieleck in Ansichtspunkten: beim Lasso seine Punkte, bei der
// Ellipse Punkte auf ihr (document.EllipsenUmriss), beim Rechteck die vier Ecken. Schwärzen in Form nimmt für die
// Ellipse das umschriebene Vieleck (formImOriginal).
func (b Bereich) Umriss() []document.Punkt {
	r := b.Rahmen
	switch b.Form {
	case BereichLasso:
		return b.Punkte
	case BereichEllipse:
		return document.EllipsenUmriss(r)
	}
	return []document.Punkt{r.Min, document.Pt(r.Max.X, r.Min.Y), r.Max, document.Pt(r.Min.X, r.Max.Y)}
}

// Enthaelt meldet, ob der Ansichtspunkt p im Bereich liegt (Rand eingeschlossen).
func (b Bereich) Enthaelt(p document.Punkt) bool {
	if b.Mehrteilig() {
		return slices.ContainsFunc(b.Teile, func(t Bereich) bool { return t.Enthaelt(p) })
	}
	r := b.Rahmen
	if p.X < r.Min.X || p.Y < r.Min.Y || p.X > r.Max.X || p.Y > r.Max.Y {
		return false
	}
	if b.Form == BereichLasso {
		return document.VieleckEnthaelt(b.Punkte, p)
	}
	if b.Form != BereichEllipse {
		return true
	}
	rx, ry := r.Breite()/2, r.Hoehe()/2
	if rx <= 0 || ry <= 0 {
		return false
	}
	dx, dy := (p.X-(r.Min.X+rx))/rx, (p.Y-(r.Min.Y+ry))/ry
	return dx*dx+dy*dy <= 1
}

// Pixel ist der Rahmen des Bereichs in ganzen Pixeln eines Bilds der Größe g (nach außen gerundet, aufs Bild begrenzt;
// SichtPixel). ok ist false, wenn nichts davon im Bild liegt.
func (b Bereich) Pixel(g image.Point) (image.Rectangle, bool) {
	return SichtPixel(b.Rahmen.Min, b.Rahmen.Max, g)
}

// PixelDrin meldet, ob die Mitte des Pixels (x, y) im Bereich liegt (Maske der Kopie: außerhalb einer Ellipse
// durchsichtig, ADR-0063 Punkt 3).
func (b Bereich) PixelDrin(x, y int) bool {
	return b.Enthaelt(document.Pt(float64(x)+0.5, float64(y)+0.5))
}

// PixelMaske meldet je Pixel von px (zeilenweise), ob seine Mitte im Bereich liegt (Kopie, ADR-0063 Punkt 3): beim
// Rechteck alle, bei der Ellipse wie PixelDrin, beim Lasso über die Zeilen des Vielecks (ein Test je Pixel kostete bei
// 4096 Punkten zu viel).
func (b Bereich) PixelMaske(px image.Rectangle) []bool {
	m := make([]bool, px.Dx()*px.Dy())
	if b.Mehrteilig() {
		// Vereinigung (Teil c): je Teil seine Maske über seinen nach außen gerundeten Rahmen (beim Rechteck jedes
		// angeschnittene Pixel wie beim einfachen Bereich), dann oder-verknüpft.
		for _, t := range b.Teile {
			tp := ganzePixel(t.Rahmen).Intersect(px)
			if tp.Empty() {
				continue
			}
			tm := t.PixelMaske(tp)
			for y := tp.Min.Y; y < tp.Max.Y; y++ {
				for x := tp.Min.X; x < tp.Max.X; x++ {
					if tm[(y-tp.Min.Y)*tp.Dx()+x-tp.Min.X] {
						m[(y-px.Min.Y)*px.Dx()+x-px.Min.X] = true
					}
				}
			}
		}
		return m
	}
	switch b.Form {
	case BereichLasso:
		document.VieleckZeilen(b.Punkte, px, func(y, x0, x1 int) {
			i := (y-px.Min.Y)*px.Dx() + x0 - px.Min.X
			for k := range x1 - x0 {
				m[i+k] = true
			}
		})
	default:
		for y := px.Min.Y; y < px.Max.Y; y++ {
			for x := px.Min.X; x < px.Max.X; x++ {
				m[(y-px.Min.Y)*px.Dx()+x-px.Min.X] = b.Form == BereichRechteck || b.PixelDrin(x, y)
			}
		}
	}
	return m
}

// bereichZugArt ist die Art eines Zugs mit dem Werkzeug Bereich.
type bereichZugArt int

const (
	bereichAufziehen   bereichZugArt = iota // neuer Bereich vom Druckpunkt aus
	bereichGriffZug                         // Ecke oder Kante des stehenden Bereichs
	bereichVerschieben                      // Ziehen im stehenden Bereich verschiebt ihn (ADR-0063 Nachtrag 1)
)

// bereichZustand ist der Bereich der Sitzung und der laufende Zug daran.
type bereichZustand struct {
	steht bool
	b     Bereich
	// Zug (nur gültig, solange zug == zugBereich): Art, Griff, Anfang des Aufziehens (Ansicht) und der Stand davor,
	// den ein Abbruch herstellt.
	art      bereichZugArt
	griff    GriffArt
	a        document.Punkt
	vor      Bereich
	vorSteht bool
	// Aufziehen: hinzu, wenn Strg beim Druck einen Teil zum stehenden Bereich hinzufügt (Teil c); neu ist der Teil, der
	// gerade entsteht (b ist dann die Vereinigung von vor und neu).
	hinzu bool
	neu   Bereich
	getan []bereichGetan // Handlungen, die das Dokument am stehenden Bereich änderten, jüngste zuletzt (F-1406, F-1413)
	// Lasso im Zug (ADR-0063 Nachtrag 4): feste Punkte (Ansicht), ob der letzte Zeigerpunkt eine gerade Strecke mit
	// Umschalt war, und dieser Punkt (wird beim Loslassen von Umschalt zur Ecke).
	roh    []document.Punkt
	gerade bool
	zeiger document.Punkt
}

// bereichGetan ist eine Handlung am Bereich, die das Dokument geändert hat: Art, Bereich und der Stand danach. Dieselbe
// Handlung am selben Bereich bei diesem Stand wird nicht wiederholt (ADR-0063 Nachtrag 2 Punkt 1): sonst legt jede
// Tastenwiederholung von Entf eine weitere deckungsgleiche Abdeckung und jede von B/P/U einen weiteren Schwärz-Schritt
// an. Ein anderer Bereich, eine andere Art, Rückgängig oder jede andere Änderung geben sie wieder frei.
type bereichGetan struct {
	art   bereichHandlung
	auch  bereichHandlung // gewollte Art, wenn statt ihrer geschwärzt wurde (zu schmal, F-1411); sonst bereichKeine
	b     Bereich
	stand uint64
}

// bereichHandlung ist die Art einer Handlung am Bereich, die das Dokument ändert.
type bereichHandlung int

const (
	bereichKeine     bereichHandlung = iota
	bereichAbdeckt                   // Löschen bzw. Ausschneiden als Abdeckung
	bereichSchwaerzt                 // + SchwaerzArt: Schwärzen, Verpixeln, Weichzeichnen
)

// bereichSpotlicht ist die Handlung „Spotlight aus dem Bereich“ (Teil b), abseits der Schwärz-Arten.
const bereichSpotlicht = bereichSchwaerzt + 16

// schwaerzHandlung ist die Handlung „Schwärzen in der Art art“.
func schwaerzHandlung(art SchwaerzArt) bereichHandlung {
	return bereichSchwaerzt + bereichHandlung(art)
}

// bereichSchonGetan meldet, ob h an b geschah und das Dokument jetzt genau den Stand danach hat (auch nach Rückgängig
// über eine andere Handlung hinweg, F-1413).
func (s *Sitzung) bereichSchonGetan(h bereichHandlung, b Bereich) bool {
	if h == bereichKeine {
		return false
	}
	st := s.D.Stand()
	for _, g := range s.ber.getan {
		if (g.art == h || g.auch == h) && g.b.Gleich(b) && g.stand == st {
			return true
		}
	}
	return false
}

// bereichGetanGrenze begrenzt die gemerkten Handlungen; die ältesten fallen weg. Jede trägt den Stand, nach dem sie
// geschah: Nach Rückgängig über eine andere Handlung hinweg gilt die frühere wieder (F-1413).
const bereichGetanGrenze = 32

// merkeBereichGetan merkt h an b mit dem jetzigen Stand, wenn b der stehende Bereich ist (beim Ausschneiden kann er
// inzwischen ein anderer sein).
func (s *Sitzung) merkeBereichGetan(h bereichHandlung, b Bereich) {
	s.merkeBereichGetanAuch(h, bereichKeine, b)
}

// merkeBereichGetanAuch merkt wie merkeBereichGetan die ausgeführte Handlung h und dazu die gewollte auch, an deren
// Stelle h trat (Ersatz-Schwärzung, F-1411): Beide wiederholen sich am selben Bereich und Stand nicht.
func (s *Sitzung) merkeBereichGetanAuch(h, auch bereichHandlung, b Bereich) {
	if s.ber.steht && s.ber.b.Gleich(b) {
		s.ber.getan = append(s.ber.getan, bereichGetan{art: h, auch: auch, b: b, stand: s.D.Stand()})
		if n := len(s.ber.getan); n > bereichGetanGrenze {
			s.ber.getan = append([]bereichGetan(nil), s.ber.getan[n-bereichGetanGrenze:]...)
		}
	}
}

// BereichGrund sagt, warum eine Handlung am Bereich nicht geht.
type BereichGrund int

const (
	BereichGeht            BereichGrund = iota // die Handlung geht
	BereichFehlt                               // kein Bereich steht (oder ein Zug der Leinwand läuft)
	BereichKeinLasso                           // Spotlight aus dem Bereich nur mit Rechteck oder Ellipse (Teil b, Punkt 3)
	BereichOhneBild                            // der Bereich liegt ganz im Rand der Leinwand, nichts vom Bild darin
	BereichVoll                                // das Dokument hat document.MaxObjekte Objekte (Abdecken)
	BereichGesperrt                            // Speichern, Laden oder ein Zug am Dokument läuft (F-1409)
	BereichSchonGetan                          // dieselbe Handlung ist an diesem Bereich schon geschehen (F-1406)
	BereichZuKomplex                           // die Form trüge im Original zu viele Punkte (Nähte, Freihand-Grenze; Teil b)
	BereichFormLeer                            // keine Pixelmitte des Bilds liegt in der Form (Ellipse, Lasso; F-1441)
	BereichMehrteilig                          // Spotlight und Ausschnitt nur aus einem einfachen Bereich (Teil c)
	BereichAusschnittLasso                     // Ausschnitt nur aus Rechteck oder Ellipse (Teil c, Nachtrag 7)
)

// SetzeBereichFormNeu setzt nur die Form neuer Bereiche und Teile; ein stehender Bereich bleibt, wie er ist (Strg+Klick
// auf einen Knopf „Shape“, Teil c, Nachtrag 7: so lassen sich Formen mischen, ohne den ersten Teil umzuformen).
func (s *Sitzung) SetzeBereichFormNeu(f BereichForm) bool {
	if s.Zieht() || f < BereichRechteck || f > BereichLasso {
		return false
	}
	s.berForm = f
	return true
}

// BereichFormJetzt ist die Form neuer Bereiche (Leiste „Shape“).
func (s *Sitzung) BereichFormJetzt() BereichForm { return s.berForm }

// SetzeBereichForm setzt die Form neuer Bereiche; ein stehender Bereich nimmt sie mit seinem Rahmen an (ADR-0063
// Nachtrag 1). Während eines Zugs geschieht nichts.
func (s *Sitzung) SetzeBereichForm(f BereichForm) bool {
	if s.Zieht() || f < BereichRechteck || f > BereichLasso {
		return false
	}
	s.berForm = f
	if s.ber.steht && !s.ber.b.Mehrteilig() { // ein mehrteiliger behält seine Teile; die Form gilt dem nächsten Teil
		// Zum Lasso wird der Umriss der alten Form der Linienzug; vom Lasso bleibt der umgebende Rahmen (Nachtrag 4).
		if f == BereichLasso && s.ber.b.Form != BereichLasso {
			s.ber.b.Punkte = slices.Clone(s.ber.b.Umriss())
		} else if f != BereichLasso {
			s.ber.b.Punkte = nil
		}
		s.ber.b.Form = f
	}
	return true
}

// Bereich liefert den stehenden Bereich, auf den Handlungen wirken: nur mit dem Werkzeug Bereich, ohne laufenden Zug.
func (s *Sitzung) Bereich() (Bereich, bool) {
	if !s.ber.steht || s.Werkzeug != WerkzeugBereich || s.zug != keinZug {
		return Bereich{}, false
	}
	return s.ber.b, true
}

// BereichSteht meldet, ob ein Bereich steht, auf den Tasten und Menü wirken (ADR-0063 Konsequenzen).
func (s *Sitzung) BereichSteht() bool { _, ok := s.Bereich(); return ok }

// BereichZeigen liefert den Bereich, den die Leinwand mit Ameisenlinie zeigt, auch während des Ziehens, mit seinem
// Rahmen in Fensterpunkten.
func (s *Sitzung) BereichZeigen() (b Bereich, a, c document.Punkt, ok bool) {
	if !s.ber.steht || s.Werkzeug != WerkzeugBereich {
		return Bereich{}, document.Punkt{}, document.Punkt{}, false
	}
	b = s.ber.b
	return b, s.Abb.ZuFenster(b.Rahmen.Min), s.Abb.ZuFenster(b.Rahmen.Max), true
}

// BereichGriffe meldet, ob die Leinwand Griffe am Bereich zeigt (nicht während des Aufziehens).
func (s *Sitzung) BereichGriffe() bool {
	return s.ber.steht && s.Werkzeug == WerkzeugBereich && !(s.zug == zugBereich && s.ber.art == bereichAufziehen) &&
		s.ber.b.Form != BereichLasso && // Lasso: keine Griffe, neu ziehen (ADR-0063 Punkt 2)
		!s.ber.b.Mehrteilig() // mehrteilig: keine Griffe, nur Verschieben (Teil c, Nachtrag 7)
}

// BereichVerwerfen hebt den Bereich auf (Esc, Klick daneben); während eines Zugs nicht.
func (s *Sitzung) BereichVerwerfen() bool {
	if !s.ber.steht || s.zug == zugBereich {
		return false
	}
	s.ber = bereichZustand{}
	return true
}

// bereichGriffPunkte sind die acht Griffe des Bereichs (Ecken und Kantenmitten des Rahmens) in Fensterpunkten.
func (s *Sitzung) bereichGriffPunkte() map[GriffArt]document.Punkt {
	a, b := s.Abb.ZuFenster(s.ber.b.Rahmen.Min), s.Abb.ZuFenster(s.ber.b.Rahmen.Max)
	mx, my := (a.X+b.X)/2, (a.Y+b.Y)/2
	return map[GriffArt]document.Punkt{
		GriffNW: a, GriffN: document.Pt(mx, a.Y), GriffNO: document.Pt(b.X, a.Y), GriffO: document.Pt(b.X, my),
		GriffSO: b, GriffS: document.Pt(mx, b.Y), GriffSW: document.Pt(a.X, b.Y), GriffW: document.Pt(a.X, my),
	}
}

// bereichGriff liefert den Griff des stehenden Bereichs am Fensterpunkt p (innerhalb Toleranz); bei mehreren der
// nächste, bei Gleichstand eine Ecke vor einer Kante.
func (s *Sitzung) bereichGriff(p document.Punkt) (GriffArt, bool) {
	if !s.ber.steht || s.ber.b.Form == BereichLasso || s.ber.b.Mehrteilig() {
		return 0, false
	}
	beste, bestD := GriffArt(0), math.Inf(1)
	for _, g := range []GriffArt{GriffNW, GriffNO, GriffSO, GriffSW, GriffN, GriffO, GriffS, GriffW} {
		d := p.Minus(s.bereichGriffPunkte()[g]).Laenge()
		if d <= Toleranz && d < bestD {
			beste, bestD = g, d
		}
	}
	return beste, beste != 0
}

// BereichTeileGrenze begrenzt die Teile eines Bereichs (Teil c): Strg-Aufziehen über der Grenze fügt nichts hinzu.
const BereichTeileGrenze = 64

// vereinigt ist der Bereich a mit dem einfachen Teil n dazu (Teil c): Teile neu (nie in die Kapazität von a), Rahmen
// die Hülle.
func vereinigt(a, n Bereich) Bereich {
	teile := append(slices.Clip(a.Einzelteile()), n)
	r := teile[0].Rahmen
	for _, t := range teile[1:] {
		r = r.Vereint(t.Rahmen)
	}
	return Bereich{Form: n.Form, Rahmen: r, Teile: teile}
}

// verschoben ist b um d verschoben (Ansicht), samt Linienzug und Teilen; neue Punkte, nie durchgeschrieben.
func (b Bereich) verschoben(d document.Punkt) Bereich {
	b.Rahmen = document.Rechteck{Min: b.Rahmen.Min.Plus(d), Max: b.Rahmen.Max.Plus(d)}
	if b.Punkte != nil {
		pts := make([]document.Punkt, len(b.Punkte))
		for i, q := range b.Punkte {
			pts[i] = q.Plus(d)
		}
		// Auf Hundertstel wie in lassoFertig; der Rahmen bleibt die Hülle.
		b.Punkte = document.Gerundet(pts)
		b.Rahmen = document.VieleckHuelle(b.Punkte)
	}
	if b.Teile != nil {
		teile := make([]Bereich, len(b.Teile))
		for i, t := range b.Teile {
			teile[i] = t.verschoben(d)
		}
		b.Teile = teile
	}
	return b
}

// mitNeuem ist der Bereich während des Aufziehens: der neue Teil n, mit Strg vereint mit dem Bereich vor dem Zug.
func (s *Sitzung) mitNeuem(n Bereich) Bereich {
	if s.ber.hinzu {
		return vereinigt(s.ber.vor, n)
	}
	return n
}

// bereichDruck beginnt einen Zug mit dem Werkzeug Bereich am Fensterpunkt p: an einem Griff, im Bereich (verschieben)
// oder im Bild (neu aufziehen; ersetzt den alten erst, wenn gezogen wird). Ein Druck neben das Bild verwirft ihn. Mit
// Strg zieht jeder Druck im Bild einen weiteren Teil auf, auch an einem Griff oder im Bereich (Teil c); ein Strg-Klick
// daneben lässt den Bereich stehen.
func (s *Sitzung) bereichDruck(p document.Punkt) {
	s.ber.vor, s.ber.vorSteht = s.ber.b, s.ber.steht
	s.ber.hinzu, s.ber.neu = s.Strg && s.ber.steht, Bereich{}
	if !s.ber.hinzu {
		if g, ok := s.bereichGriff(p); ok {
			s.zug, s.ber.art, s.ber.griff = zugBereich, bereichGriffZug, g
			return
		}
		if s.ber.steht && s.ber.b.Enthaelt(s.Abb.ZuAnsicht(p)) {
			s.zug, s.ber.art = zugBereich, bereichVerschieben
			return
		}
	}
	if !s.imBild(p) || s.ber.hinzu && len(s.ber.b.Einzelteile()) >= BereichTeileGrenze {
		if !s.ber.hinzu {
			s.ber = bereichZustand{} // Klick daneben (ADR-0063 Punkt 2)
		}
		return
	}
	s.zug, s.ber.art, s.ber.a = zugBereich, bereichAufziehen, s.klemmeAnsicht(s.Abb.ZuAnsicht(p))
	s.ber.roh, s.ber.gerade = []document.Punkt{s.ber.a}, false // Lasso: der Druckpunkt ist der erste Punkt
}

// zieheBereich führt den Zug zum Fensterpunkt p; der Bereich bleibt im gezeigten Bild.
func (s *Sitzung) zieheBereich(p document.Punkt) {
	q := s.klemmeAnsicht(s.Abb.ZuAnsicht(p))
	switch s.ber.art {
	case bereichAufziehen:
		if s.berForm == BereichLasso {
			s.ber.neu = s.zieheLasso(q)
		} else {
			e := q
			if s.Umschalt { // Quadrat bzw. Kreis (ADR-0063 Punkt 1)
				e = s.quadratImBild(s.ber.a, q)
			}
			s.ber.neu = Bereich{Form: s.berForm, Rahmen: document.R(s.ber.a, e)}
		}
		s.ber.steht, s.ber.b = true, s.mitNeuem(s.ber.neu)
	case bereichGriffZug:
		a, b := s.ber.vor.Rahmen.Min, s.ber.vor.Rahmen.Max
		switch s.ber.griff {
		case GriffNW, GriffW, GriffSW:
			a.X = q.X
		case GriffNO, GriffO, GriffSO:
			b.X = q.X
		}
		switch s.ber.griff {
		case GriffNW, GriffN, GriffNO:
			a.Y = q.Y
		case GriffSW, GriffS, GriffSO:
			b.Y = q.Y
		}
		s.ber.b.Rahmen = document.R(a, b) // über die Gegenkante gezogen, klappt er um
	case bereichVerschieben:
		d := s.Abb.ZuAnsicht(p).Minus(s.Abb.ZuAnsicht(s.start))
		r, f := s.ber.vor.Rahmen, s.Bildflaeche()
		d.X = math.Max(float64(f.Min.X)-r.Min.X, math.Min(float64(f.Max.X)-r.Max.X, d.X))
		d.Y = math.Max(float64(f.Min.Y)-r.Min.Y, math.Min(float64(f.Max.Y)-r.Max.Y, d.Y))
		// Lasso: der Linienzug wandert mit, mehrteilig alle Teile zusammen (neue Punkte, nie durchschreiben)
		s.ber.b = s.ber.vor.verschoben(d)
	}
}

// lassoGrenze ist die Zahl der Rohpunkte, ab der ein Lasso im Zug verdichtet wird (wie Freihand, rohVerdichtet).
const lassoGrenze = document.MaxFreihandPunkte

// zieheLasso führt das Lasso zum Ansichtspunkt q (ADR-0063 Punkt 1, Nachtrag 4): ohne Umschalt ein neuer Punkt ab
// freiAbstand Fensterpixeln zum letzten festen; mit Umschalt eine gerade Strecke vom letzten festen Punkt zum Zeiger,
// deren Ende beim Loslassen von Umschalt zur Ecke wird. Der Zeiger gehört immer dazu; geschlossen wird beim Loslassen.
// Liefert den Teil, der entsteht.
func (s *Sitzung) zieheLasso(q document.Punkt) Bereich {
	if len(s.ber.roh) == 0 {
		s.ber.roh = []document.Punkt{s.ber.a}
	}
	if s.Umschalt {
		s.ber.gerade = true
	} else {
		if s.ber.gerade { // Umschalt losgelassen: das Ende der Strecke ist eine Ecke
			s.ber.roh = append(s.ber.roh, s.ber.zeiger)
			s.ber.gerade = false
		}
		if q.Minus(s.ber.roh[len(s.ber.roh)-1]).Laenge()*s.Abb.Zoom >= freiAbstand {
			if len(s.ber.roh) >= lassoGrenze {
				s.ber.roh = rohVerdichtet(s.ber.roh, freiToleranz/4/s.Abb.Zoom)
			}
			s.ber.roh = append(s.ber.roh, q)
		}
	}
	s.ber.zeiger = q
	pts := s.ber.roh
	if pts[len(pts)-1] != q {
		pts = append(slices.Clip(pts), q)
	}
	return Bereich{Form: BereichLasso, Rahmen: document.VieleckHuelle(pts), Punkte: pts}
}

// lassoFertig schließt das Lasso beim Loslassen: vereinfacht mit freiToleranz Fensterpixeln (wie Freihand), höchstens
// MaxFreihandPunkte Punkte (ADR-0063 Punkt 4). false: weniger als drei Punkte, der Teil verfällt.
func (s *Sitzung) lassoFertig() bool {
	pts := document.Vereinfacht(s.ber.neu.Punkte, freiToleranz/s.Abb.Zoom)
	for len(pts) > 1 && pts[len(pts)-1] == pts[0] {
		pts = pts[:len(pts)-1] // geschlossen gedacht: der Endpunkt am Anfang ist doppelt
	}
	// Auf Hundertstel wie die Form einer Schwärzung im Original (Schwaerzen rundet sie): Sonst fiele eine Pixelmitte
	// knapp innerhalb einer Kante beim Schwärzen heraus, die Kopie und Ameisenlinie zur Form zählen (Nachtrag 7).
	pts = document.Gerundet(document.Ausgeduennt(pts, document.MaxFreihandPunkte))
	if len(pts) < 3 {
		return false
	}
	s.ber.neu = Bereich{Form: BereichLasso, Rahmen: document.VieleckHuelle(pts), Punkte: pts}
	s.ber.b = s.mitNeuem(s.ber.neu)
	s.ber.roh, s.ber.gerade = nil, false
	return true
}

// quadratImBild ist die Ecke gegenüber a eines Quadrats in Richtung q, so groß, wie das gezeigte Bild es zulässt.
func (s *Sitzung) quadratImBild(a, q document.Punkt) document.Punkt {
	f := s.Bildflaeche()
	d := Quadrat(a, q).Minus(a)
	if d.X == 0 || d.Y == 0 {
		return a
	}
	seite := math.Abs(d.X)
	px := platzAchse(d.X, a.X-float64(f.Min.X), float64(f.Dx())) * math.Abs(d.X)
	py := platzAchse(d.Y, a.Y-float64(f.Min.Y), float64(f.Dy())) * math.Abs(d.Y)
	seite = math.Min(seite, math.Min(px, py))
	return a.Plus(document.Pt(math.Copysign(seite, d.X), math.Copysign(seite, d.Y)))
}

// bereichLoslassen beendet den Zug: Ein Klick ohne Ziehen in den Bereich lässt ihn stehen, ein Klick daneben verwirft
// ihn; ein Bereich unter MinObjekt Fensterpixeln verfällt (ADR-0063 Punkt 4).
func (s *Sitzung) bereichLoslassen() {
	if !s.bewegt {
		if s.ber.art == bereichAufziehen && !s.ber.hinzu { // ein Strg-Klick lässt den Bereich stehen (Teil c)
			s.ber = bereichZustand{}
		}
		return
	}
	if s.ber.art == bereichAufziehen && s.ber.neu.Form == BereichLasso && !s.lassoFertig() {
		s.bereichVerfaellt()
		return
	}
	r := s.ber.b.Rahmen
	if s.ber.art == bereichAufziehen {
		r = s.ber.neu.Rahmen // gemessen wird der neue Teil, nicht die Vereinigung (Teil c)
	}
	if grenze := MinObjekt / s.Abb.Zoom; r.Breite() < grenze || r.Hoehe() < grenze {
		s.bereichVerfaellt()
	}
}

// bereichVerfaellt verwirft den Bereich nach einem zu kleinen Zug; ein zu kleiner hinzugefügter Teil verfällt allein,
// der Bereich davor bleibt (Teil c).
func (s *Sitzung) bereichVerfaellt() {
	if s.ber.art == bereichAufziehen && s.ber.hinzu {
		s.ber.b, s.ber.steht = s.ber.vor, s.ber.vorSteht
		return
	}
	s.ber = bereichZustand{}
}

// bereichAbbrechen stellt den Bereich vor dem Zug wieder her (Esc im Zug, Zeiger-Cancel).
func (s *Sitzung) bereichAbbrechen() {
	s.ber.b, s.ber.steht = s.ber.vor, s.ber.vorSteht
}

// bereichZeiger ist der Zeiger über dem Werkzeug Bereich: am Griff die Richtung, im Bereich Verschieben.
func (s *Sitzung) bereichZeiger(p document.Punkt) (ZeigerArt, bool) {
	if s.Strg && s.ber.steht { // Strg: ein Druck zieht einen weiteren Teil auf (Teil c), Fadenkreuz
		return 0, false
	}
	if g, ok := s.bereichGriff(p); ok {
		return griffZeiger(g), true
	}
	if s.ber.steht && s.ber.b.Enthaelt(s.Abb.ZuAnsicht(p)) {
		return ZeigerVerschieben, true
	}
	return 0, false
}

// BereichEnthaelt meldet, ob der Fensterpunkt p im stehenden Bereich liegt (Rechtsklick öffnet dann sein Menü).
func (s *Sitzung) BereichEnthaelt(p document.Punkt) bool {
	b, ok := s.Bereich()
	return ok && b.Enthaelt(s.Abb.ZuAnsicht(p))
}

// KontextBereich bereitet das Kontextmenü des Bereichs am Fensterpunkt p vor (ADR-0063 Punkt 3): true, wenn p im
// stehenden Bereich liegt und das Menü aufgehen darf.
func (s *Sitzung) KontextBereich(p document.Punkt) bool {
	return s.BereichEnthaelt(p) && s.kontextVorbereiten()
}

// BereichAnker ist die Mitte des stehenden Bereichs in Fensterpunkten (Umschalt+F10).
func (s *Sitzung) BereichAnker() (document.Punkt, bool) {
	b, ok := s.Bereich()
	if !ok {
		return document.Punkt{}, false
	}
	m := document.Pt((b.Rahmen.Min.X+b.Rahmen.Max.X)/2, (b.Rahmen.Min.Y+b.Rahmen.Max.Y)/2)
	return s.Abb.ZuFenster(m), true
}

// BereichPixel ist der stehende Bereich in Pixeln des sichtbaren Bilds (Kopieren, Text aus dem Bereich).
func (s *Sitzung) BereichPixel() (image.Rectangle, bool) {
	b, ok := s.Bereich()
	if !ok {
		return image.Rectangle{}, false
	}
	return b.Pixel(s.D.Groesse())
}

// bereichBereit meldet, ob eine Handlung am Bereich jetzt gehen darf: BereichFehlt ohne stehenden Bereich (auch im Zug
// der Leinwand), BereichGesperrt während Speichern, Laden oder eines Zugs am Dokument (F-1409: die Oberfläche sagt es).
func (s *Sitzung) bereichBereit() (Bereich, BereichGrund) {
	b, ok := s.Bereich()
	switch {
	case !ok:
		return b, BereichFehlt
	case s.gesperrt() || s.D.ZugLaeuft():
		return b, BereichGesperrt
	}
	return b, BereichGeht
}

// BereichSchwaerzenGrund sagt, ob Schwärzen in der Art art (Schwärzen, Verpixeln, Weichzeichnen) am Bereich geht
// (Leiste, Menüs grau, Meldung).
func (s *Sitzung) BereichSchwaerzenGrund(art SchwaerzArt) BereichGrund {
	return s.bereichSchwaerzenGrund(art, true)
}

// bereichSchwaerzenGrund ist BereichSchwaerzenGrund; mitForm = false lässt die Grenze der Formpunkte aus, die
// SchwaerzForm beim Schwärzen ohnehin prüft (die Form im Original nur einmal rechnen, F-1443).
func (s *Sitzung) bereichSchwaerzenGrund(art SchwaerzArt, mitForm bool) BereichGrund {
	b, g := s.bereichBereit()
	switch {
	case g != BereichGeht:
		return g
	case b.Rahmen.Breite() <= 0 || !s.bereichImBild(b):
		return BereichOhneBild
	case mitForm && !s.formPasst(b):
		return BereichZuKomplex
	case s.bereichSchonGetan(schwaerzHandlung(art), b):
		return BereichSchonGetan
	}
	return BereichGeht
}

// bereichImBild meldet, ob Pixel des Bilds (nicht nur des Rands) im Bereich liegen.
func (s *Sitzung) bereichImBild(b Bereich) bool {
	px, ok := b.Pixel(s.D.Groesse())
	return ok && px.Overlaps(s.D.BildInAnsicht())
}

// formImOriginal ist die Form des Bereichs b als Vieleck im Original (ADR-0063 Nachtrag 4): nil beim Rechteck (ganzes
// Rechteck), bei der Ellipse das umschriebene Vieleck (nie weniger als die Pixel, deren Mitte in der Ellipse liegt),
// beim Lasso sein Linienzug; über Nähte mit den Lagen vor und nach jedem Streifen (document.VieleckZuOriginal).
// Ein mehrteiliger Bereich ist die Vereinigung als Vieleck aus Rechtecken im Original (Teil c, bereich_teile.go); die
// Sitzung merkt sie sich (Leiste und Menüs fragen in jedem Bild).
func (s *Sitzung) formImOriginal(b Bereich) []document.Punkt {
	if b.Mehrteilig() {
		return s.vereinigungImOriginal(b)
	}
	return formImOriginal(s.D, b)
}

// FormImOriginal ist die Form, die SchwaerzForm für b im Original nimmt, vor der Rundung auf Hundertstel (nil beim
// Rechteck). --annotate zählt damit den Aufwand aller Formen einer Liste, bevor die erste gefahren wird (F-1453).
func FormImOriginal(d *document.Dokument, b Bereich) []document.Punkt { return formImOriginal(d, b) }

// formImOriginal ist Sitzung.formImOriginal für ein Dokument d (auch für --annotate, ADR-0030 Nachtrag 17), ohne
// Merker.
func formImOriginal(d *document.Dokument, b Bereich) []document.Punkt {
	if b.Mehrteilig() {
		return VereinigungImOriginal(d, b)
	}
	switch b.Form {
	case BereichEllipse:
		return d.VieleckZuOriginal(document.EllipsenVieleck(b.Rahmen))
	case BereichLasso:
		return d.VieleckZuOriginal(b.Punkte)
	}
	return nil
}

// formPasst meldet, ob die Form von b im Original höchstens document.MaxFormPunkte Punkte trägt.
func (s *Sitzung) formPasst(b Bereich) bool {
	return len(s.formImOriginal(b)) <= document.MaxFormPunkte
}

// SchwaerzForm ist die Schwärzung des Bereichs b (Ansichtspunkte) in der Art art auf d, wie sie der Editor anlegt und
// --annotate/MCP übernehmen (ADR-0063 Nachtrag 4, ADR-0030 Nachtrag 17): Rahmen und Art über SchwaerzBereich
// (Mindestgröße am Sichtbaren, zu schmal: geschwärzt, ersatz), bei Ellipse und Lasso dazu die Form im Original
// (formImOriginal, über Nähte mit den Lagen vor und nach jedem Streifen), deren Pixelrahmen den Bereich erweitert. g ist
// BereichOhneBild, wenn kein Pixel des Bilds im Rahmen liegt, BereichFormLeer, wenn keine Pixelmitte des Bilds in der
// Form liegt, BereichZuKomplex über document.MaxFormPunkte, sonst BereichGeht; dann gehören px und sw an d.Schwaerzen.
// Die Form im Original ist schon auf Hundertstel gerundet (document.FormAufHundertstel), wie Schwaerzen sie speichert:
// Prüfung und Anwenden sehen dieselbe Form, und „Pixelmitte in der Form“ gilt für die gerundete (F-1440).
func SchwaerzForm(d *document.Dokument, b Bereich, art SchwaerzArt) (px image.Rectangle, sw document.Schwaerzung,
	ersatz bool, g BereichGrund) {
	px, sw, ersatz, ok := SchwaerzBereich(d, b.Rahmen, art)
	if !ok {
		return px, sw, false, BereichOhneBild
	}
	f := formImOriginal(d, b)
	if f != nil {
		if len(f) > document.MaxFormPunkte {
			return px, sw, false, BereichZuKomplex
		}
		f = document.FormAufHundertstel(f)
		// Der Rahmen der Form, vereint mit dem des Rechtecks: Kein Pixel der Form fällt aus dem Bereich heraus.
		px = px.Union(document.VieleckPixel(f)).Intersect(image.Rectangle{Max: d.OriginalGroesse()})
		// Erst „leer?“ (als Schwärzen geprüft, ohne Mindestgröße), dann die Mindestgröße an der Form: formStaerke kostet
		// die Hüllfläche, eine leere Form soll sie nicht kosten (F-1459).
		if _, err := d.PruefeSchwaerzung(px, document.Schwaerzung{Farbe: Schwaerzfarbe, Form: &f}); err != nil {
			// Die Form enthält keine Pixelmitte des Bilds (entartet, kleiner als ein Pixel, ganz im Rand; F-1441).
			return px, sw, false, BereichFormLeer
		}
	}
	if b.Form != BereichRechteck || b.Mehrteilig() {
		// Mindestgröße an der Form statt am Rahmen (F-1415, ADR-0063 Nachtrag 7): ein dünnes Lasso wird geschwärzt.
		sw, ersatz = formStaerke(d, b, sw, ersatz)
	}
	if f != nil {
		sw.Form = &f
		if _, err := d.PruefeSchwaerzung(px, sw); err != nil && !ersatz {
			// Nicht leer, aber zu schmal für Blöcke bzw. Weichzeichnen an der gerundeten Hülle (F-1454): schwärzen.
			sw, ersatz = document.Schwaerzung{Farbe: Schwaerzfarbe, Form: &f}, true
		}
	}
	return px, sw, ersatz, BereichGeht
}

// BereichSchwaerzen macht den stehenden Bereich unkenntlich, wie die Werkzeuge Schwärzen, Verpixeln und
// Weichzeichnen ihren Rahmen (ADR-0063 Punkt 3, endgültig; ein Schritt); bei Ellipse und Lasso nur die Pixel, deren
// Mitte in der Form liegt (Teil b, Nachtrag 4). Ist er dafür zu schmal, wird geschwärzt und NimmErsetzt meldet es.
// Liefert den Grund, wenn nichts geschah.
func (s *Sitzung) BereichSchwaerzen(art SchwaerzArt) BereichGrund {
	if g := s.bereichSchwaerzenGrund(art, false); g != BereichGeht {
		return g
	}
	b, _ := s.Bereich()
	px, sw, ersatz, g := SchwaerzForm(s.D, b, art)
	if g != BereichGeht {
		return g
	}
	if ersatz {
		s.ersatzArt = art
	}
	vor := s.D.Stand()
	if s.D.Schwaerzen(px, sw) == nil {
		s.bildAenderung++
	}
	s.merkeAenderung(vor)
	if s.D.Stand() != vor {
		// Gemerkt wird die ausgeführte Art: Wurde statt Verpixeln oder Weichzeichnen geschwärzt (zu schmal), ist ein
		// folgendes Schwärzen dieselbe Handlung (F-1411); die gewollte Art bleibt ebenso gesperrt.
		if ersatz {
			s.merkeBereichGetanAuch(schwaerzHandlung(SchwaerzSchwarz), schwaerzHandlung(art), b)
		} else {
			s.merkeBereichGetan(schwaerzHandlung(art), b)
		}
	}
	return BereichGeht
}

// KannBereichZuschneiden meldet, ob Zuschneiden auf den Bereich etwas ändern würde.
func (s *Sitzung) KannBereichZuschneiden() bool {
	b, g := s.bereichBereit()
	if g != BereichGeht || !s.bereichImBild(b) {
		return false
	}
	a := s.ganzzahlig(b.Rahmen)
	return !a.Empty() && a != (image.Rectangle{Max: s.D.Groesse()})
}

// BereichZuschneiden schneidet auf den umgebenden Rahmen des Bereichs zu (ADR-0063 Punkt 3, ein Schritt wie ein
// übernommener Rahmen des Zuschneidens). Danach ist die Ansicht eine andere: Der Bereich endet (ansichtGeaendert).
func (s *Sitzung) BereichZuschneiden() bool {
	if !s.KannBereichZuschneiden() {
		return false
	}
	b, _ := s.Bereich()
	vor := s.D.Stand()
	s.zuschneidenAnwenden(b.Rahmen)
	s.merkeAenderung(vor)
	return s.D.Stand() != vor
}

// BereichAbdeckenGrund sagt, ob Löschen als Abdeckung geht (ADR-0063 Punkt 3a).
func (s *Sitzung) BereichAbdeckenGrund() BereichGrund {
	b, g := s.bereichBereit()
	if g != BereichGeht {
		return g
	}
	teile := b.Einzelteile()
	if len(s.D.Objekte())+len(teile) > document.MaxObjekte { // je Teil eine Abdeckung (Teil c)
		return BereichVoll
	}
	summe := 0
	for _, t := range teile {
		if t.Form != BereichLasso {
			continue
		}
		n := len(s.D.VieleckZuOriginal(t.Punkte))
		if summe += n; n > document.MaxFreihandPunkte || summe > s.D.FreihandPlatz() {
			return BereichZuKomplex // die Fläche ist ein Freihand-Objekt mit dessen Grenzen (Nachtrag 4)
		}
	}
	if s.bereichSchonGetan(bereichAbdeckt, b) {
		return BereichSchonGetan
	}
	return BereichGeht
}

// BereichAbdecken legt eine Abdeckung in Form des Bereichs b an (ADR-0063 Punkt 3a): einen Kasten bzw. eine Ellipse
// ohne Rand, gefüllt mit der Farbe, die am Rand des Bereichs im Bild am häufigsten vorkommt (RandFarbe). Das Original
// bleibt (Prinzip 1); ein Schritt. name ist der Name der Ebene (die Oberfläche übersetzt ihn). Liefert die Kennung.
// b ist der Bereich beim Auslösen; beim Ausschneiden der Bereich, als das Kopieren begann (die Oberfläche prüft, dass
// sich der Stand seither nicht geändert hat).
func (s *Sitzung) BereichAbdecken(b Bereich, name string) (int, BereichGrund) {
	if s.zug != keinZug || s.gesperrt() || s.D.ZugLaeuft() {
		return 0, BereichGesperrt // der Bereich selbst muss nicht mehr stehen (Ausschneiden nach dem Kopieren)
	}
	teile := b.Einzelteile()
	if len(s.D.Objekte())+len(teile) > document.MaxObjekte {
		return 0, BereichVoll
	}
	if s.bereichSchonGetan(bereichAbdeckt, b) {
		return 0, BereichSchonGetan
	}
	farbe := RandFarbe(s.D.Ansichtsbild(), b) // eine Farbe für alle Teile (Teil c: gezählt am Rand jedes Teils)
	os := make([]document.Objekt, 0, len(teile))
	for _, t := range teile {
		// Auch ein Teil ganz im Rand der Leinwand bekommt seine Abdeckung, wie der einfache Bereich dort (F-1462).
		o, g := s.abdeckung(t, farbe, name)
		if g != BereichGeht {
			return 0, g
		}
		os = append(os, o)
	}
	if len(os) > 1 { // mehrteilig: eine Gruppe, die sich zusammen verschieben und löschen lässt (Teil c, Nachtrag 7)
		g := s.freieGruppe(nil)
		for i, o := range os {
			os[i] = mitGruppe(o, g)
		}
	}
	vor := s.D.Stand()
	ids, err := s.D.HinzufuegenMehrere(os)
	s.merkeAenderung(vor)
	if errors.Is(err, document.ErrFreihandVoll) {
		return 0, BereichZuKomplex
	}
	if err != nil || len(ids) == 0 {
		return 0, BereichVoll
	}
	s.merkeBereichGetan(bereichAbdeckt, b)
	return ids[0], BereichGeht
}

// abdeckung ist die Abdeckung des einfachen Bereichs t in der Farbe farbe (ADR-0063 Punkt 3a): ein Kasten bzw. eine
// Ellipse ohne Rand, beim Lasso eine Freihand-Fläche.
func (s *Sitzung) abdeckung(t Bereich, farbe color.NRGBA, name string) (document.Objekt, BereichGrund) {
	r := t.Rahmen
	if t.Form == BereichRechteck {
		// Auf ganze Ansichtspixel nach außen: Die Abdeckung deckt jedes angeschnittene Pixel ganz, ohne geglättete Kante.
		px, ok := t.Pixel(s.D.Groesse())
		if !ok {
			return nil, BereichOhneBild
		}
		r = document.Rechteck{Min: document.Pt(float64(px.Min.X), float64(px.Min.Y)),
			Max: document.Pt(float64(px.Max.X), float64(px.Max.Y))}
	}
	k := document.Kasten{Bereich: document.R(s.D.ZuOriginal(r.Min), s.D.ZuOriginal(r.Max)), Fuellung: farbe}
	if t.Form == BereichEllipse {
		k.Form = document.FormEllipse
	}
	k.Name = name
	if t.Form != BereichLasso {
		return k, BereichGeht
	}
	// Lasso: eine geschlossene Freihand-Fläche in der Farbe, ohne Strich (Nachtrag 4); über Nähte wie die Form beim
	// Schwärzen umgerechnet, so deckt sie genau, was man sieht.
	pts := s.D.VieleckZuOriginal(t.Punkte)
	if len(pts) > document.MaxFreihandPunkte {
		return nil, BereichZuKomplex
	}
	f := document.NeuerFreihand(pts, document.Strich{Farbe: farbe})
	f.Flaeche, f.Name = true, name
	return f, BereichGeht
}

// BereichSpotlightGrund sagt, ob ein Spotlight aus dem Bereich geht (ADR-0063 Punkt 3, Teil b): nur Rechteck und
// Ellipse (ein Spotlight hat keine freie Form).
func (s *Sitzung) BereichSpotlightGrund() BereichGrund {
	b, g := s.bereichBereit()
	switch {
	case g != BereichGeht:
		return g
	case b.Mehrteilig(): // mehrere Spotlights verdunkelten einander die hellen Teile (Teil c, Nachtrag 7)
		return BereichMehrteilig
	case b.Form == BereichLasso:
		return BereichKeinLasso
	case len(s.D.Objekte()) >= document.MaxObjekte:
		return BereichVoll
	case s.bereichSchonGetan(bereichSpotlicht, b):
		return BereichSchonGetan
	}
	return BereichGeht
}

// BereichSpotlight legt ein Spotlight in Form des stehenden Bereichs an (ADR-0063 Punkt 3, ADR-0053): Rahmen ins
// Original umgerechnet wie die Abdeckung, Füllung und Rand aus dem Stil des Werkzeugs Spotlight, Ellipse bzw. Rechteck
// ohne Rundung; ein Schritt. Der Bereich bleibt stehen. Liefert die Kennung.
func (s *Sitzung) BereichSpotlight() (int, BereichGrund) {
	if g := s.BereichSpotlightGrund(); g != BereichGeht {
		return 0, g
	}
	b, _ := s.Bereich()
	st := s.stilVon(WerkzeugSpotlight)
	k := document.Kasten{Bereich: document.R(s.D.ZuOriginal(b.Rahmen.Min), s.D.ZuOriginal(b.Rahmen.Max)),
		Strich: st.strich(), Fuellung: st.Fuellung, Aussen: true}
	if b.Form == BereichEllipse {
		k.Form = document.FormEllipse
	}
	vor := s.D.Stand()
	id, err := s.D.Hinzufuegen(k)
	s.merkeAenderung(vor)
	if err != nil {
		return 0, BereichVoll
	}
	s.merkeBereichGetan(bereichSpotlicht, b)
	return id, BereichGeht
}

// RandFarbe ist die Farbe, die am Rand des Bereichs b im Bild bild (Ansichtspixel, ohne Objekte) am häufigsten
// vorkommt (ADR-0063 Punkt 3a): bei Bildschirmfotos der Hintergrund. Gezählt werden die Pixel, die die Umrisslinie
// innen berühren; ganz durchsichtige (Rand der Leinwand) zählen nicht. Gibt es keine, ist sie Weiß. Bei Gleichstand
// gewinnt der kleinere Farbwert (gleiches Ergebnis bei jedem Lauf). Die Abdeckung ist immer deckend.
// Bei einem mehrteiligen Bereich zählen die Ränder aller Teile zusammen (Teil c).
func RandFarbe(bild *image.NRGBA, b Bereich) color.NRGBA {
	zahl := map[color.NRGBA]int{}
	for _, t := range b.Einzelteile() {
		randZaehlen(bild, t, zahl)
	}
	beste, bestN := color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF}, 0
	wert := func(c color.NRGBA) uint32 { return uint32(c.R)<<16 | uint32(c.G)<<8 | uint32(c.B) }
	for c, n := range zahl {
		if n > bestN || n == bestN && wert(c) < wert(beste) {
			beste, bestN = c, n
		}
	}
	return beste
}

// randZaehlen zählt die Farben am Rand des einfachen Bereichs b in zahl (RandFarbe).
func randZaehlen(bild *image.NRGBA, b Bereich, zahl map[color.NRGBA]int) {
	gr := bild.Bounds()
	nimm := func(x, y int) {
		if !(image.Point{X: x, Y: y}).In(gr) {
			return
		}
		c := bild.NRGBAAt(x, y)
		if c.A == 0 {
			return
		}
		c.A = 0xFF
		zahl[c]++
	}
	px, ok := b.Pixel(gr.Max)
	if ok && b.Form == BereichRechteck {
		for x := px.Min.X; x < px.Max.X; x++ {
			nimm(x, px.Min.Y)
			if px.Dy() > 1 {
				nimm(x, px.Max.Y-1)
			}
		}
		for y := px.Min.Y + 1; y < px.Max.Y-1; y++ {
			nimm(px.Min.X, y)
			if px.Dx() > 1 {
				nimm(px.Max.X-1, y)
			}
		}
	} else if ok && b.Form == BereichLasso {
		// Punkte auf dem Linienzug im Abstand von höchstens einem halben Pixel; je Pixel nur einmal (Nachtrag 4).
		gesehen := map[image.Point]bool{}
		pts := b.Punkte
		for i := range pts {
			a, c := pts[i], pts[(i+1)%len(pts)]
			n := max(1, int(math.Ceil(2*c.Minus(a).Laenge())))
			for k := range n {
				q := a.Plus(c.Minus(a).Mal(float64(k) / float64(n)))
				p := image.Pt(int(math.Floor(q.X)), int(math.Floor(q.Y)))
				if !gesehen[p] {
					gesehen[p] = true
					nimm(p.X, p.Y)
				}
			}
		}
	} else if ok {
		// Punkte auf der Ellipse, ein halbes Pixel nach innen; je Pixel nur einmal.
		r := b.Rahmen
		rx, ry := math.Max(0, r.Breite()/2-0.5), math.Max(0, r.Hoehe()/2-0.5)
		cx, cy := r.Min.X+r.Breite()/2, r.Min.Y+r.Hoehe()/2
		n := max(64, int(math.Ceil(2*math.Pi*math.Max(rx, ry)))*2)
		gesehen := map[image.Point]bool{}
		for i := range n {
			t := 2 * math.Pi * float64(i) / float64(n)
			q := image.Pt(int(math.Floor(cx+rx*math.Cos(t))), int(math.Floor(cy+ry*math.Sin(t))))
			if !gesehen[q] {
				gesehen[q] = true
				nimm(q.X, q.Y)
			}
		}
	}
}

// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"math"

	"github.com/Andiministrator/schnapp/internal/document"
)

// MinSichtbar ist, wie weit ein Objekt beim Verschieben oder Ziehen an einem Griff mindestens ins sichtbare Bild
// ragen muss, in Fensterpixeln (F-160, ADR-0021 Nachtrag 2): Es lässt sich nie ganz aus dem Bild schieben, bleibt also
// greifbar. Ein Objekt, das kleiner ist, muss ganz im Bild bleiben.
const MinSichtbar = 8.0

// sichtbarIn meldet je Achse, ob die Gestalt von o das sichtbare Bild (Ansicht) um mindestens MinSichtbar Fensterpixel
// schneidet (bei kleineren Objekten: um ihre ganze Ausdehnung). Sagt die achsparallele Hülle eines gedrehten Objekts
// „auf beiden Achsen sichtbar“, muss außerdem sein gedrehtes Viereck einen sichtbaren Bereich schneiden
// (document.ObjektSichtbar, F-1393): Ragt nur eine leere Ecke der Hülle ins Bild, ist es auf keiner Achse sichtbar.
func (s *Sitzung) sichtbarIn(o document.Objekt) (x, y bool) {
	x, y = s.gestaltSichtbar(gestalt(o))
	if x && y && document.WinkelVon(o) != 0 && !s.D.ObjektSichtbar(o) {
		return false, false
	}
	return x, y
}

// gestaltSichtbar ist sichtbarIn für die Gestalt g (Original).
func (s *Sitzung) gestaltSichtbar(g document.Rechteck) (x, y bool) {
	gr := s.D.Groesse()
	lo, hi := s.D.ZuAnsicht(g.Min), s.D.ZuAnsicht(g.Max)
	mind := MinSichtbar / s.Abb.Zoom
	ok := func(lo, hi, max float64) bool {
		need := math.Min(mind, hi-lo)
		return math.Min(hi, max)-math.Max(lo, 0) >= need-1e-9
	}
	return ok(lo.X, hi.X, float64(gr.X)), ok(lo.Y, hi.Y, float64(gr.Y))
}

// gestalt ist das Rechteck um das Sichtbare von o: beim Pfeil samt Köpfen und ohne Kontrollpunkt (Pfeil.Gestalt,
// F-829), sonst die Grenzen.
func gestalt(o document.Objekt) document.Rechteck {
	if p, ok := o.(document.Pfeil); ok {
		return p.Gestalt()
	}
	return o.Grenzen()
}

// begrenzeSichtbar liefert den größten Faktor t in [0, 1] (Bisektion), für den ok(t) gilt: ok(0) ist der Ausgangsstand,
// ok(1) das Ziel. Gilt schon ok(1), ist t = 1; ist auch der Ausgang ungültig (etwa eine Datei, die so geladen wurde),
// bleibt es bei t = 0.
func begrenzeSichtbar(ok func(t float64) bool) float64 {
	if ok(1) {
		return 1
	}
	lo, hi := 0.0, 1.0
	for i := 0; i < 40; i++ {
		m := (lo + hi) / 2
		if ok(m) {
			lo = m
		} else {
			hi = m
		}
	}
	return lo
}

// begrenzeVerschieben kürzt die Verschiebung d (Original) des Objekts o je Achse so, dass es im Bild sichtbar bleibt.
// Verschieben verschiebt die Gestalt mit: Sie wird einmal gerechnet und je Versuch der Bisektion nur das Rechteck
// verschoben, nicht das Objekt (F-1038: ein Freihand-Strich kopierte sonst bis zu 80-mal je Ereignis seine Punkte).
func (s *Sitzung) begrenzeVerschieben(o document.Objekt, d document.Punkt) document.Punkt {
	if document.WinkelVon(o) != 0 {
		// Gedreht zählt das gedrehte Viereck (sichtbarIn, F-1393): je Versuch das verschobene Objekt selbst (nur
		// Objekte mit Winkel, keine Freihand-Punkte). Ist das ganze Ziel gültig, gilt es, auch wenn eine Achse allein
		// das Objekt aus dem Bild trüge (Balken schräg an der Bildecke, F-1399).
		if s.drehungSichtbar(o, Verschiebe(o, d)) {
			return d
		}
		tx := begrenzeSichtbar(func(t float64) bool {
			x, _ := s.sichtbarIn(Verschiebe(o, document.Pt(d.X*t, 0)))
			return x
		})
		ty := begrenzeSichtbar(func(t float64) bool {
			_, y := s.sichtbarIn(Verschiebe(o, document.Pt(0, d.Y*t)))
			return y
		})
		e := document.Pt(d.X*tx, d.Y*ty)
		// Jede Achse für sich kann gelten, beide zusammen nicht (das Viereck verlässt das Bild über eine Ecke): dann
		// beide gemeinsam zurücknehmen.
		t := begrenzeSichtbar(func(t float64) bool { return s.drehungSichtbar(o, Verschiebe(o, e.Mal(t))) })
		return e.Mal(t)
	}
	g := gestalt(o)
	um := func(v document.Punkt) document.Rechteck {
		return document.Rechteck{Min: g.Min.Plus(v), Max: g.Max.Plus(v)}
	}
	tx := begrenzeSichtbar(func(t float64) bool {
		x, _ := s.gestaltSichtbar(um(document.Pt(d.X*t, 0)))
		return x
	})
	ty := begrenzeSichtbar(func(t float64) bool {
		_, y := s.gestaltSichtbar(um(document.Pt(0, d.Y*t)))
		return y
	})
	return document.Pt(d.X*tx, d.Y*ty)
}

// begrenzeGriff liefert o mit dem Griff art an q (Original), wobei q je Achse so weit zum Ausgangsort des Griffs
// zurückgenommen wird, dass o im Bild sichtbar bleibt.
func (s *Sitzung) begrenzeGriff(o document.Objekt, art GriffArt, q document.Punkt) document.Objekt {
	h := q
	for _, g := range Griffe(o) {
		if g.Art == art {
			h = g.Ort
		}
	}
	if document.WinkelVon(o) != 0 {
		// Gedreht: ein als Ganzes gültiges Ziel nicht je Achse kürzen (F-1399, wie begrenzeVerschieben).
		if z := s.zieheGriff(o, art, q); s.drehungSichtbar(o, z) {
			return z
		}
	}
	tx := begrenzeSichtbar(func(t float64) bool {
		x, _ := s.sichtbarIn(s.zieheGriff(o, art, document.Pt(h.X+(q.X-h.X)*t, h.Y)))
		return x
	})
	ty := begrenzeSichtbar(func(t float64) bool {
		_, y := s.sichtbarIn(s.zieheGriff(o, art, document.Pt(h.X, h.Y+(q.Y-h.Y)*t)))
		return y
	})
	z := document.Pt(h.X+(q.X-h.X)*tx, h.Y+(q.Y-h.Y)*ty)
	if document.WinkelVon(o) != 0 {
		// Gedreht kann jede Achse für sich gelten, beide zusammen nicht (F-1393): dann gemeinsam zurücknehmen.
		t := begrenzeSichtbar(func(t float64) bool {
			return s.drehungSichtbar(o, s.zieheGriff(o, art, h.Plus(z.Minus(h).Mal(t))))
		})
		z = h.Plus(z.Minus(h).Mal(t))
	}
	return s.zieheGriff(o, art, z)
}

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
// (document.ObjektSichtbarMin, F-1393, F-1397), und zwar um mindestens MinSichtbar auf beiden Achsen: Ragt nur eine
// leere Ecke der Hülle oder ein Splitter des Vierecks ins Bild, ist es auf keiner Achse sichtbar.
func (s *Sitzung) sichtbarIn(o document.Objekt) (x, y bool) {
	x, y = s.gestaltSichtbar(gestalt(o))
	if x && y && document.WinkelVon(o) != 0 && !s.D.ObjektSichtbarMin(o, MinSichtbar/s.Abb.Zoom) {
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

// gestaltIn ist gestalt im Dokument d: Ein Pfeil steht in der Ansicht (ADR-0023 Nachtrag 25), seine Gestalt dort
// zurück ins Original gerechnet, damit die Abbildung der Ecken wieder genau sie trifft (Verify 85a9d74f W-5).
func gestaltIn(d *document.Dokument, o document.Objekt) document.Rechteck {
	if p, ok := o.(document.Pfeil); ok && d != nil {
		g := d.PfeilAnsicht(p).Gestalt()
		return document.R(d.ZuOriginal(g.Min), d.ZuOriginal(g.Max))
	}
	return gestalt(o)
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

// begrenzeStetig ist begrenzeSichtbar für Wege, auf denen die Gültigkeit nicht nur einmal wechselt (gedrehte Objekte;
// ein Griff zieht ein Objekt über die Gegenkante, es klappt um und wird wieder sichtbar): Vom Start aus in 64 Schritten
// zur ersten ungültigen Stelle, erst darin halbieren. So endet der Weg an der ersten Grenze und springt nicht (F-1401).
func begrenzeStetig(ok func(t float64) bool) float64 {
	// Ohne Abkürzung über ok(1): ein gültiges Ende hinter einer ungültigen Strecke wäre ein Sprung.
	const schritte = 64
	lo := 0.0
	for i := 1; i <= schritte; i++ {
		t := float64(i) / schritte
		if !ok(t) {
			hi := t
			for k := 0; k < 30; k++ {
				m := (lo + hi) / 2
				if ok(m) {
					lo = m
				} else {
					hi = m
				}
			}
			return lo
		}
		lo = t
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
		// Sonst stetig: erst entlang der Geraden 0 → d bis zur letzten gültigen Lage, dann von dort je Achse weiter
		// (gleitet an der Bildkante entlang). Neu je Achse ab 0 zu kürzen sprang an der Grenze des ganzen Ziels quer
		// zur Zugrichtung (F-1401).
		t := begrenzeStetig(func(t float64) bool { return s.drehungSichtbar(o, Verschiebe(o, d.Mal(t))) })
		e := d.Mal(t)
		ux := begrenzeStetig(func(u float64) bool {
			return s.drehungSichtbar(o, Verschiebe(o, document.Pt(e.X+(d.X-e.X)*u, e.Y)))
		})
		e.X += (d.X - e.X) * ux
		uy := begrenzeStetig(func(u float64) bool {
			return s.drehungSichtbar(o, Verschiebe(o, document.Pt(e.X, e.Y+(d.Y-e.Y)*u)))
		})
		e.Y += (d.Y - e.Y) * uy
		return e
	}
	g := gestaltIn(s.D, o)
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
	for _, g := range GriffeIn(s.D, o) {
		if g.Art == art {
			h = g.Ort
		}
	}
	if document.WinkelVon(o) != 0 {
		// Gedreht: ein als Ganzes gültiges Ziel nicht je Achse kürzen (F-1399); sonst stetig erst entlang der Geraden
		// h → q, dann von dort je Achse weiter (wie begrenzeVerschieben, F-1401).
		gilt := func(z document.Punkt) bool { return s.drehungSichtbar(o, s.zieheGriff(o, art, z)) }
		if gilt(q) {
			return s.zieheGriff(o, art, q)
		}
		t := begrenzeStetig(func(t float64) bool { return gilt(h.Plus(q.Minus(h).Mal(t))) })
		z := h.Plus(q.Minus(h).Mal(t))
		ux := begrenzeStetig(func(u float64) bool { return gilt(document.Pt(z.X+(q.X-z.X)*u, z.Y)) })
		z.X += (q.X - z.X) * ux
		uy := begrenzeStetig(func(u float64) bool { return gilt(document.Pt(z.X, z.Y+(q.Y-z.Y)*u)) })
		z.Y += (q.Y - z.Y) * uy
		return s.zieheGriff(o, art, z)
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
	return s.zieheGriff(o, art, z)
}

// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"math"

	"github.com/Andiministrator/schnapp/internal/document"
)

// Doppeln und Einfügen halten die Regel MinSichtbar wie Verschieben, Griffe, Drehen und Setter (F-1482, Kritik A des
// Sprint-Abschlusses 14): Eine Kopie verlässt das sichtbare Bild nicht. Rechts unten ist der gewohnte Versatz; geht
// das nicht, nimmt sie die nächste Ecke (links unten, rechts oben, links oben), zuletzt keinen Versatz.

// doppelRichtungen sind die Richtungen des Versatzes in der Reihenfolge, in der Doppeln und Einfügen sie versuchen.
var doppelRichtungen = []document.Punkt{document.Pt(1, 1), document.Pt(-1, 1), document.Pt(1, -1), document.Pt(-1, -1)}

// sichtbarWie meldet, ob jedes Objekt aus neu auf jeder Achse sichtbar bleibt, auf der sein Gegenstück aus alt
// sichtbar war (drehungSichtbar je Paar).
func (s *Sitzung) sichtbarWie(alt, neu []document.Objekt) bool {
	for i := range alt {
		if !s.drehungSichtbar(alt[i], neu[i]) {
			return false
		}
	}
	return true
}

// verschobenAlle verschiebt jedes Objekt aus os um d.
func verschobenAlle(os []document.Objekt, d document.Punkt) []document.Objekt {
	out := make([]document.Objekt, len(os))
	for i, o := range os {
		out[i] = Verschiebe(o, d)
	}
	return out
}

// doppelVersatz ist der Versatz der Kopien von os beim Doppeln: DoppelVersatz Fensterpixel in die erste Richtung aus
// doppelRichtungen, in der alle Kopien so sichtbar bleiben wie ihre Vorlagen; sonst kein Versatz.
func (s *Sitzung) doppelVersatz(os []document.Objekt) document.Punkt {
	v := DoppelVersatz / s.Abb.Zoom
	for _, r := range doppelRichtungen {
		d := r.Mal(v)
		if s.sichtbarWie(os, verschobenAlle(os, d)) {
			return d
		}
	}
	return document.Punkt{}
}

// insBild schiebt jedes Objekt aus os, das im sichtbaren Bild auf einer Achse nicht sichtbar ist, einzeln ins Bild:
// so weit, dass es dort ganz liegt, ist es größer, an den Anfang des Bilds. Bleibt es auch dann unsichtbar (etwa im
// Streifen einer Naht), bleibt es, wo es war. Für Einfügen, wenn das Ganze größer ist als das Ziel (F-1482).
func (s *Sitzung) insBild(os []document.Objekt) []document.Objekt {
	g := s.D.Groesse()
	out := make([]document.Objekt, len(os))
	for i, o := range os {
		out[i] = o
		if x, y := s.sichtbarIn(o); x && y {
			continue
		}
		b := gestaltIn(s.D, o)
		lo, hi := s.D.ZuAnsicht(b.Min), s.D.ZuAnsicht(b.Max)
		ziel := document.Pt(insIntervall(lo.X, hi.X, float64(g.X)), insIntervall(lo.Y, hi.Y, float64(g.Y)))
		d := s.D.ZuOriginal(ziel).Minus(b.Min)
		if n := Verschiebe(o, d); func() bool { x, y := s.sichtbarIn(n); return x && y }() {
			out[i] = n
		}
	}
	return out
}

// insIntervall ist der neue Anfang einer Strecke [lo, hi] im Bereich [0, max]: unverändert, wenn sie darin liegt,
// sonst an den nächsten Rand geschoben; ist sie länger als der Bereich, beginnt sie bei 0.
func insIntervall(lo, hi, max float64) float64 {
	if hi-lo >= max {
		return 0
	}
	return math.Min(math.Max(lo, 0), max-(hi-lo))
}

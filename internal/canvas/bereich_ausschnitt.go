// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

// Ausschnitt aus dem Bereich (ADR-0063 Punkt 3, Teil c, Nachtrag 7): Ein „Ausschnitt“ ist eine Lupe mit Faktor 1 ohne
// Linie und ohne Rahmen (Strich der Breite 0) — kein neues Objekt, kein neues Format. Sie zeigt wie jede Lupe die Ansicht
// unter der Quelle aus den Pixeln des Originals samt aller Schwärzungen (document.LupenQuelle): Was geschwärzt ist,
// bleibt im Ausschnitt geschwärzt, weggestauchte Streifen fallen heraus, Beschriftungen sind nicht darin.

import (
	"math"

	"github.com/Andiministrator/schnapp/internal/document"
)

// BereichAusschnittGrund sagt, ob ein Ausschnitt aus dem Bereich geht: nur aus einem einfachen Rechteck oder einer
// Ellipse (eine Lupe hat keine freie Form; ein umgebendes Rechteck zeigte mehr als gewählt), mit Pixeln des Bilds.
func (s *Sitzung) BereichAusschnittGrund() BereichGrund {
	b, g := s.bereichBereit()
	switch {
	case g != BereichGeht:
		return g
	case b.Mehrteilig():
		return BereichMehrteilig
	case b.Form == BereichLasso:
		return BereichAusschnittLasso
	case !s.bereichImBild(b):
		return BereichOhneBild
	case len(s.D.Objekte()) >= document.MaxObjekte:
		return BereichVoll
	}
	return BereichGeht
}

// BereichAusschnitt legt aus dem stehenden Bereich einen Ausschnitt an (Teil c): Quelle sind die ganzen Ansichtspixel
// unter dem Bereich (nach außen gerundet wie das Kopieren), ins Original umgerechnet; das Ziel ist gleich groß in der
// Ansicht (Faktor 1) und liegt neben der Quelle nach ZielPlatz, auf ganzen Ansichtspixeln. Form Rechteck bzw. Ellipse,
// Strich 0 (keine Linie, kein Rahmen); name ist der Name der Ebene. Ein Schritt; danach ist das Werkzeug Auswählen
// und der Ausschnitt gewählt, verschiebbar wie jede Lupe — der Bereich endet mit dem Werkzeugwechsel. Liefert die
// Kennung.
func (s *Sitzung) BereichAusschnitt(name string) (int, BereichGrund) {
	if g := s.BereichAusschnittGrund(); g != BereichGeht {
		return 0, g
	}
	b, _ := s.Bereich()
	px, ok := b.Pixel(s.D.Groesse())
	if !ok {
		return 0, BereichOhneBild
	}
	qv := document.R(document.Pt(float64(px.Min.X), float64(px.Min.Y)), document.Pt(float64(px.Max.X), float64(px.Max.Y)))
	g := document.Pt(float64(px.Dx()), float64(px.Dy()))
	zv := ZielPlatz(qv, g, LupenAbstand*float64(s.D.KantenFaktor()), s.D.Groesse(), s.D.Naehte())
	zmin := s.D.ZuOriginal(document.Pt(math.Round(zv.Min.X), math.Round(zv.Min.Y)))
	l := document.Lupe{Quelle: document.R(s.D.ZuOriginal(qv.Min), s.D.ZuOriginal(qv.Max)),
		Ziel: document.Rechteck{Min: zmin, Max: zmin.Plus(g)}}
	if b.Form == BereichEllipse {
		l.Form = document.LupeEllipse
	}
	l.Name = name
	vor := s.D.Stand()
	id, err := s.D.Hinzufuegen(l)
	s.merkeAenderung(vor)
	if err != nil {
		return 0, BereichVoll
	}
	s.SetzeWerkzeug(WerkzeugAuswahl) // verwirft den Bereich (ADR-0063 Punkt 2)
	s.waehleNur(id)
	return id, BereichGeht
}

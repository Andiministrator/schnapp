// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"strings"

	"github.com/Andiministrator/schnapp/internal/document"
)

// GriffArt bezeichnet einen Griff eines ausgewählten Objekts.
type GriffArt int

// Griffe: Pfeilenden und Bogen; beim Kasten Ecken und Kanten im Uhrzeigersinn ab links oben.
const (
	GriffAnfang GriffArt = iota + 1 // Pfeil: A
	GriffEnde                       // Pfeil: B (Spitze)
	GriffBogen                      // Pfeil: Kurvenpunkt bei t = 0,5
	GriffNW
	GriffN
	GriffNO
	GriffO
	GriffSO
	GriffS
	GriffSW
	GriffW
	// Lupe (ADR-0033 Punkt 8): Ecken der Quelle und des Ziels, je ab links oben im Uhrzeigersinn (lupenGriffe).
	GriffQuelleNW
	GriffQuelleNO
	GriffQuelleSO
	GriffQuelleSW
	GriffZielNW
	GriffZielNO
	GriffZielSO
	GriffZielSW
	// Sprechblase (ADR-0021 Nachtrag 13 Punkt 6): die Spitze allein.
	GriffSpitze
)

// GriffEcke ist der Griff der ersten Ecke eines Vielecks; die Ecke i hat GriffEcke + i (ADR-0065 Punkt 4).
const GriffEcke GriffArt = 1000

// EckeVon liefert die Nummer der Ecke eines Vieleck-Griffs (false für andere Griffe).
func EckeVon(a GriffArt) (int, bool) { return int(a - GriffEcke), a >= GriffEcke }

// Griff ist ein Griff mit seinem Ort im Original.
type Griff struct {
	Art GriffArt
	Ort document.Punkt
}

// Griffe liefert die Griffe eines Objekts; die Nummer hat keine (sie wird nur verschoben). Ein Text hat links und
// rechts in der Mitte seines Schilds je einen Griff für die feste Breite (ADR-0021 Nachtrag 30 Punkt 4), eine
// Sprechblase (Text mit Spitze) dazu den an der Spitze.
func Griffe(o document.Objekt) []Griff {
	if dr := document.DrehungVon(o); !dr.Null() {
		// Gedreht (ADR-0062 Punkt 5): die Griffe des ungedrehten Objekts an die gedrehten Orte; die Spitze einer
		// Sprechblase liegt im lokalen Text zurückgedreht und kommt so wieder an ihren Ort im Original.
		gs := Griffe(document.Lokal(o))
		for i := range gs {
			gs[i].Ort = dr.Gedreht(gs[i].Ort)
		}
		return gs
	}
	switch v := o.(type) {
	case document.Text:
		var r []Griff
		if strings.TrimSpace(v.Inhalt) != "" { // ein leerer Text (eben gesetzt) hat keine: sie lägen auf der Einfügemarke (F-1302)
			links, rechts := textKanten(v)
			g := v.Grenzen()
			my := (g.Min.Y + g.Max.Y) / 2
			r = []Griff{{GriffW, document.Pt(links, my)}, {GriffO, document.Pt(rechts, my)}}
		}
		if v.Spitze != nil {
			r = append([]Griff{{GriffSpitze, *v.Spitze}}, r...)
		}
		return r
	case document.Pfeil:
		return []Griff{{GriffAnfang, v.A}, {GriffEnde, v.B}, {GriffBogen, v.Griff()}}
	case document.Kasten:
		r := v.Bereich
		mx, my := (r.Min.X+r.Max.X)/2, (r.Min.Y+r.Max.Y)/2
		return []Griff{
			{GriffNW, r.Min}, {GriffN, document.Pt(mx, r.Min.Y)}, {GriffNO, document.Pt(r.Max.X, r.Min.Y)},
			{GriffO, document.Pt(r.Max.X, my)}, {GriffSO, r.Max}, {GriffS, document.Pt(mx, r.Max.Y)},
			{GriffSW, document.Pt(r.Min.X, r.Max.Y)}, {GriffW, document.Pt(r.Min.X, my)},
		}
	case document.Vieleck: // ein Punktgriff je Ecke (ADR-0065 Punkt 4)
		pts := v.Punkte()
		r := make([]Griff, len(pts))
		for i, p := range pts {
			r[i] = Griff{GriffEcke + GriffArt(i), p}
		}
		return r
	case document.Lupe:
		return lupenGriffe(v)
	case document.Stempel:
		return stempelGriffe(v)
	}
	return nil
}

// GriffeIn ist Griffe im Dokument d: Der Bogengriff eines Pfeils sitzt auf der Kurve, die in der Ansicht gezeichnet ist
// (ADR-0023 Nachtrag 25, F-1742), als Originalpunkt. Ohne Naht unter dem Pfeil ist das dieselbe Stelle wie in Griffe.
func GriffeIn(d *document.Dokument, o document.Objekt) []Griff {
	gs := Griffe(o)
	if pf, ok := o.(document.Pfeil); ok && d != nil {
		for i := range gs {
			if gs[i].Art == GriffBogen {
				gs[i].Ort = d.ZuOriginal(d.PfeilAnsicht(pf).Griff())
			}
		}
	}
	return gs
}

// GriffTreffer liefert den Griff von o, der p (Original) innerhalb von toleranz trifft; liegen mehrere gleich nah,
// gewinnt der zuerst genannte.
func GriffTreffer(o document.Objekt, p document.Punkt, toleranz float64) (GriffArt, bool) {
	return griffTrefferIn(nil, o, p, toleranz)
}

// griffTrefferIn ist GriffTreffer mit den Griffen im Dokument d (GriffeIn).
func griffTrefferIn(d *document.Dokument, o document.Objekt, p document.Punkt, toleranz float64) (GriffArt, bool) {
	var best GriffArt
	bestAbstand := toleranz
	for _, g := range GriffeIn(d, o) {
		if a := p.Minus(g.Ort).Laenge(); a <= bestAbstand && (best == 0 || a < bestAbstand) {
			best, bestAbstand = g.Art, a
		}
	}
	return best, best != 0
}

// ZieheGriff liefert o mit dem Griff art an p (Original). Beim Pfeil behält das Verschieben eines Endes die Biegung
// (Abstand des Bogengriffs zur Mitte der Sehne); beim Kasten bewegen Ecken zwei Seiten, Kanten eine, und der Bereich
// wird wieder geordnet, wenn eine Seite über die andere gezogen wurde.
// Die Oberfläche wendet ZieheGriff während eines Zugs immer auf das Objekt vom Zugbeginn an, nicht auf das Zwischen-
// ergebnis — so bleibt ein Griff derselbe, auch wenn der Kasten beim Überziehen umklappt.
func ZieheGriff(o document.Objekt, art GriffArt, p document.Punkt) document.Objekt {
	if dr := document.DrehungVon(o); !dr.Null() {
		return zieheGriffGedreht(o, dr, art, p)
	}
	switch v := o.(type) {
	case document.Text:
		switch {
		case art == GriffSpitze && v.Spitze != nil:
			sp := p // neuer Zeiger: der alte gehört dem Stand vor dem Zug
			v.Spitze = &sp
			return v
		case art == GriffO: // feste Breite; die linke Kante bleibt (ADR-0021 Nachtrag 30 Punkt 4)
			links, _ := textKanten(v)
			return v.MitFeldKanten(links, p.X, false)
		case art == GriffW: // die rechte Kante bleibt
			_, rechts := textKanten(v)
			return v.MitFeldKanten(p.X, rechts, true)
		}
	case document.Pfeil:
		switch art {
		case GriffBogen:
			return v.MitGriff(p)
		case GriffAnfang, GriffEnde:
			biegung := v.Griff().Minus(v.A.Plus(v.B).Mal(0.5))
			if art == GriffAnfang {
				v.A = p
			} else {
				v.B = p
			}
			return v.MitGriff(v.A.Plus(v.B).Mal(0.5).Plus(biegung))
		}
	case document.Kasten:
		r := v.Bereich
		switch art {
		case GriffNW:
			r.Min = p
		case GriffN:
			r.Min.Y = p.Y
		case GriffNO:
			r.Max.X, r.Min.Y = p.X, p.Y
		case GriffO:
			r.Max.X = p.X
		case GriffSO:
			r.Max = p
		case GriffS:
			r.Max.Y = p.Y
		case GriffSW:
			r.Min.X, r.Max.Y = p.X, p.Y
		case GriffW:
			r.Min.X = p.X
		default:
			return o
		}
		if v.Aussen { // ein Spotlight ohne Fläche hätte keinen hellen Bereich (F-1109): 1 px vor der Gegenkante halten (F-1114)
			r = spotlightNichtFlach(r, art)
		}
		v.Bereich = document.R(r.Min, r.Max)
		return v
	case document.Vieleck:
		if i, ok := EckeVon(art); ok {
			return v.MitEcke(i, p)
		}
	case document.Lupe:
		return zieheLupenGriff(v, art, p, groesseImOriginal)
	case document.Stempel:
		return zieheStempelGriff(v, art, p)
	}
	return o
}

// zieheGriffGedreht ist ZieheGriff an einem um dr gedrehten Objekt (ADR-0062 Punkt 5): Die Größe ändert sich im
// ungedrehten Rahmen (der Punkt wird zurückgedreht), und danach wird das Objekt so verschoben, dass sein lokaler Rahmen
// im Bild starr bleibt — mit der neuen Größe wandert die Mitte, um die es dreht; was der Griff nicht bewegt (die
// Gegenecke bzw. Gegenseite), bleibt stehen. Die Spitze einer Sprechblase ist ein Punkt im Original und wird direkt
// gesetzt.
func zieheGriffGedreht(o document.Objekt, dr document.Drehung, art GriffArt, p document.Punkt) document.Objekt {
	if t, ok := o.(document.Text); ok && art == GriffSpitze && t.Spitze != nil {
		sp := p // neuer Zeiger: der alte gehört dem Stand vor dem Zug
		t.Spitze = &sp
		return t
	}
	neuL := ZieheGriff(document.Lokal(o), art, dr.Lokal(p))
	neu, ok := document.MitDrehung(neuL, dr.Winkel)
	if !ok {
		return o
	}
	if t, ist := neu.(document.Text); ist && t.Spitze != nil {
		sp := *o.(document.Text).Spitze // die Spitze bleibt im Original, wo sie war
		t.Spitze = &sp
		neu = t
	}
	// Der lokale Rahmen bleibt starr: Jeder lokale Punkt soll nach der Änderung um die neue Mitte M′ dort im Bild
	// stehen, wo er um die alte Mitte M stand. Für jeden Punkt q ist das dieselbe Verschiebung
	// R(q−M)+M − (R(q−M′)+M′) = R(M′−M) − (M′−M) = dr.Gedreht(M′) − M′; der Gegengriff (und jede Ecke, die der Griff
	// nicht bewegt) bleibt damit stehen (ADR-0062 Nachtrag 5 Punkt 7, F-1390).
	m, _ := document.DrehMitte(neuL)
	d := dr.Gedreht(m).Minus(m)
	if t, ist := neu.(document.Text); ist && t.Spitze != nil {
		sp := *t.Spitze // Verschiebe nähme die Spitze mit; sie bleibt
		v := Verschiebe(t, d).(document.Text)
		v.Spitze = &sp
		return v
	}
	return Verschiebe(neu, d)
}

// zieheGriff ist ZieheGriff in der Ansicht der Sitzung: Bei der Lupe folgen Größe und Seitenverhältnis der Quelle in
// der Ansicht (ADR-0033 Nachtrag 2 Punkt 2); ZieheGriff allein kennt keine Ansicht und nimmt die Quelle im Original.
func (s *Sitzung) zieheGriff(o document.Objekt, art GriffArt, p document.Punkt) document.Objekt {
	if pf, ok := o.(document.Pfeil); ok && art == GriffBogen {
		// Der Bogengriff liegt auf der Kurve in der Ansicht (ADR-0023 Nachtrag 25): dort durch den Zeiger legen und den
		// Kontrollpunkt zurückrechnen; Anfang und Ende bleiben.
		va := s.D.PfeilAnsicht(pf).MitGriff(s.D.ZuAnsicht(p))
		return s.D.PfeilBogenAusAnsicht(pf, va.K)
	}
	if l, ok := o.(document.Lupe); ok {
		return zieheLupenGriff(l, art, p, s.quellGroesse)
	}
	return ZieheGriff(o, art, p)
}

// spotlightNichtFlach hält die gezogene Kante eines Spotlights 1 px vor der Gegenkante, wenn sie genau auf ihr läge
// (F-1109, F-1114): Ein Bereich ohne Fläche hätte keinen hellen Bereich; früher sprang der Griff dort auf die
// Ausgangsgröße zurück.
func spotlightNichtFlach(r document.Rechteck, art GriffArt) document.Rechteck {
	if r.Min.X == r.Max.X {
		switch art {
		case GriffNW, GriffW, GriffSW:
			r.Min.X = r.Max.X - 1
		default:
			r.Max.X = r.Min.X + 1
		}
	}
	if r.Min.Y == r.Max.Y {
		switch art {
		case GriffNW, GriffN, GriffNO:
			r.Min.Y = r.Max.Y - 1
		default:
			r.Max.Y = r.Min.Y + 1
		}
	}
	return r
}

// textKanten sind die linke und rechte Kante des Felds eines Texts samt Innenabstand (Original): dort sitzen die
// Seitengriffe.
func textKanten(t document.Text) (links, rechts float64) {
	d := document.TextInnenabstand * t.Schriftgrad
	return t.Ort.X - d, t.Ort.X + t.FeldBreite() + d
}

// seitengriffGilt meldet, ob ein Druck bei q den Seitengriff art von sel greifen darf (F-1297): Liegt q im Schild eines
// Texts, gehört der Druck dem Text (Verschieben, im Textwerkzeug Bearbeiten), wenn das Schild schmal ist (unter vier
// Toleranzen in Fensterpixeln — dort deckten die Griffe sonst das ganze Schild) oder das Textwerkzeug gewählt ist.
// Außerhalb des Schilds und für alle anderen Griffe gilt der Griff wie bisher.
func (s *Sitzung) seitengriffGilt(sel document.Objekt, art GriffArt, q document.Punkt) bool {
	t, ok := sel.(document.Text)
	if !ok || (art != GriffW && art != GriffO) {
		return true
	}
	if dr := document.DrehungVon(t); !dr.Null() { // im ungedrehten Rahmen (ADR-0062 Punkt 5)
		t, q = document.Lokal(t).(document.Text), dr.Lokal(q)
	}
	g := t.Grenzen()
	if q.X <= g.Min.X || q.X >= g.Max.X || q.Y <= g.Min.Y || q.Y >= g.Max.Y {
		return true
	}
	if s.Werkzeug == WerkzeugText || s.Werkzeug == WerkzeugSprechblase {
		return false
	}
	return g.Breite()*s.Abb.Zoom >= 4*Toleranz
}

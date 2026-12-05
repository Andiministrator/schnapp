// SPDX-License-Identifier: GPL-3.0-or-later

package document

import (
	"fmt"
	"math"
)

// Drehen (ADR-0062): Kasten (auch Ellipse, nicht das Spotlight), Text (auch Sprechblase und Textfeld), Nummer und
// Stempel tragen einen Winkel; Pfeil, Linie, Textmarker und Freihand drehen über ihre Punkte; Schwärzungen, Lupe und
// Spotlight drehen nicht. Ort, Größe und alle Rechnungen der Gestalt (Umriss, Strich, Zeilen, Spitzendreieck) bleiben
// im ungedrehten Rahmen („lokal“); Grenzen, Reichweite, Huelle, Treffer und Sichtbarkeit rechnen gedreht. Renderer und
// Export zerlegen lokal und drehen danach jeden Punkt (Drehung.Gedreht).

// Drehung ist die Drehung eines Objekts um Winkel Grad im Uhrzeigersinn (y nach unten, wie SVG rotate) um Mitte.
// Der Nullwert dreht nicht.
type Drehung struct {
	Winkel   float64
	Mitte    Punkt
	sin, cos float64
}

// NeueDrehung baut die Drehung um winkel Grad um mitte. Vielfache von 90° rechnen mit genauen Werten (0, ±1), damit
// eine Drehung um 90° keine Rundungsreste in die Punkte trägt.
func NeueDrehung(winkel float64, mitte Punkt) Drehung {
	d := Drehung{Winkel: winkel, Mitte: mitte, cos: 1}
	if winkel == 0 {
		return d
	}
	if q := winkel / 90; q == math.Trunc(q) {
		switch int(math.Mod(math.Mod(q, 4)+4, 4)) {
		case 1:
			d.sin, d.cos = 1, 0
		case 2:
			d.sin, d.cos = 0, -1
		case 3:
			d.sin, d.cos = -1, 0
		}
		return d
	}
	d.sin, d.cos = math.Sincos(winkel * math.Pi / 180)
	return d
}

// Null meldet, ob die Drehung nichts dreht.
func (d Drehung) Null() bool { return d.Winkel == 0 }

// Gedreht dreht p (lokal) um die Mitte: der Punkt im Original. Ohne Drehung ist es p selbst.
func (d Drehung) Gedreht(p Punkt) Punkt {
	if d.Winkel == 0 {
		return p
	}
	x, y := p.X-d.Mitte.X, p.Y-d.Mitte.Y
	return Punkt{d.Mitte.X + x*d.cos - y*d.sin, d.Mitte.Y + x*d.sin + y*d.cos}
}

// Lokal dreht p (Original) zurück in den ungedrehten Rahmen: die Umkehrung von Gedreht.
func (d Drehung) Lokal(p Punkt) Punkt {
	if d.Winkel == 0 {
		return p
	}
	x, y := p.X-d.Mitte.X, p.Y-d.Mitte.Y
	return Punkt{d.Mitte.X + x*d.cos + y*d.sin, d.Mitte.Y - x*d.sin + y*d.cos}
}

// Vieleck liefert die gedrehten Punkte von v als neues Vieleck; ohne Drehung v selbst (nicht kopiert, nur lesen).
func (d Drehung) Vieleck(v []Punkt) []Punkt {
	if d.Winkel == 0 {
		return v
	}
	aus := make([]Punkt, len(v))
	for i, p := range v {
		aus[i] = d.Gedreht(p)
	}
	return aus
}

// Vielecke ist Vieleck für mehrere.
func (d Drehung) Vielecke(vs [][]Punkt) [][]Punkt {
	if d.Winkel == 0 {
		return vs
	}
	aus := make([][]Punkt, len(vs))
	for i, v := range vs {
		aus[i] = d.Vieleck(v)
	}
	return aus
}

// Ecken sind die vier Ecken von r gedreht, im Uhrzeigersinn ab links oben (lokal).
func (d Drehung) Ecken(r Rechteck) []Punkt {
	return []Punkt{d.Gedreht(r.Min), d.Gedreht(Pt(r.Max.X, r.Min.Y)), d.Gedreht(r.Max), d.Gedreht(Pt(r.Min.X, r.Max.Y))}
}

// Huelle ist das achsparallele Rechteck um das gedrehte Rechteck r; ohne Drehung r.
func (d Drehung) Huelle(r Rechteck) Rechteck {
	if d.Winkel == 0 {
		return r
	}
	return huelleDer(d.Ecken(r))
}

// huelleDer ist das achsparallele Rechteck um die Punkte (mindestens einer).
func huelleDer(pts []Punkt) Rechteck {
	r := Rechteck{Min: pts[0], Max: pts[0]}
	for _, p := range pts[1:] {
		r = r.Vereint(Rechteck{Min: p, Max: p})
	}
	return r
}

// NormDrehung bringt einen Winkel in Grad in den gespeicherten Bereich (−180, 180] und rundet ihn auf 1/100 Grad
// (ADR-0062 Punkt 2). Ein nicht endlicher Winkel ergibt 0.
func NormDrehung(w float64) float64 {
	if math.IsNaN(w) || math.IsInf(w, 0) {
		return 0
	}
	h := math.Round(math.Mod(w, 360) * 100) // ganze Hundertstel, |h| ≤ 36000
	if h <= -18000 {
		h += 36000
	} else if h > 18000 {
		h -= 36000
	}
	if h == 0 {
		return 0 // auch −0
	}
	return h / 100
}

// DrehungGueltig meldet, ob w als gespeicherter Winkel zulässig ist: endlich und in (−180, 180].
func DrehungGueltig(w float64) bool { return !math.IsNaN(w) && w > -180 && w <= 180 }

func pruefeDrehung(w float64) error {
	if !DrehungGueltig(w) {
		return fmt.Errorf("document: Drehung ungültig: %v", w)
	}
	return nil
}

// Drehart sagt, wie sich eine Objektart dreht (ADR-0062 Punkt 1).
type Drehart uint8

const (
	// DrehtNicht: Schwärzungen (keine Objekte), Lupe, Spotlight.
	DrehtNicht Drehart = iota
	// DrehtMitWinkel: Kasten, Ellipse, Text, Sprechblase, Nummer, Stempel (Feld Drehung).
	DrehtMitWinkel
	// DrehtUeberPunkte: Pfeil, Linie, Textmarker, Freihand, Vieleck (Drehen rechnet die Punkte neu, ohne Feld).
	DrehtUeberPunkte
)

// DrehartVon sagt, wie o sich dreht. Jede neue Objektart muss hier eingetragen werden (TestJedeObjektartHatDrehart).
func DrehartVon(o Objekt) Drehart {
	switch v := o.(type) {
	case Kasten:
		if v.Aussen {
			return DrehtNicht
		}
		return DrehtMitWinkel
	case Text, Nummer, Stempel:
		return DrehtMitWinkel
	case Pfeil, Freihand, Vieleck:
		return DrehtUeberPunkte
	case Lupe:
		return DrehtNicht
	}
	return DrehtNicht
}

// DrehungVon liefert die Drehung von o: Winkel und Mitte des ungedrehten Rahmens (Kasten und Stempel: Mitte des
// Bereichs; Text: Mitte des Schilds ohne Rücksicht auf die Form der Blase; Nummer: Mitte des Kreises). Objekte ohne
// Winkel und das Spotlight drehen nicht (Nullwert).
func DrehungVon(o Objekt) Drehung {
	switch v := o.(type) {
	case Kasten:
		if v.Drehung != 0 && !v.Aussen {
			b := R(v.Bereich.Min, v.Bereich.Max)
			return NeueDrehung(v.Drehung, mitteVon(b))
		}
	case Text:
		if v.Drehung != 0 {
			return NeueDrehung(v.Drehung, mitteVon(v.schild()))
		}
	case Nummer:
		if v.Drehung != 0 {
			return NeueDrehung(v.Drehung, v.Mitte)
		}
	case Stempel:
		if v.Drehung != 0 {
			return NeueDrehung(v.Drehung, mitteVon(v.Bereich))
		}
	}
	return Drehung{cos: 1}
}

func mitteVon(r Rechteck) Punkt { return Pt((r.Min.X+r.Max.X)/2, (r.Min.Y+r.Max.Y)/2) }

// DrehMitte ist der Punkt, um den o mit Winkel dreht (wie DrehungVon, auch bei Drehung 0): Mitte des Bereichs (Kasten,
// Stempel), des Kreises (Nummer) bzw. des Schilds (Text). false für Objekte ohne Winkel (Pfeil, Freihand, Lupe,
// Spotlight). Der Drehgriff der Oberfläche dreht um diesen Punkt (ADR-0062 Punkt 5).
func DrehMitte(o Objekt) (Punkt, bool) {
	switch v := o.(type) {
	case Kasten:
		if !v.Aussen {
			return mitteVon(R(v.Bereich.Min, v.Bereich.Max)), true
		}
	case Text:
		return mitteVon(v.schild()), true
	case Nummer:
		return v.Mitte, true
	case Stempel:
		return mitteVon(v.Bereich), true
	}
	return Punkt{}, false
}

// PunktMitte ist die Mitte, um die ein Objekt dreht, das über seine Punkte dreht (ADR-0062 Nachtrag 12, Kritik #446
// K-1): beim Pfeil (auch Linie, Textmarker) die Mitte von A und B, bei Freihand der Schwerpunkt der Linie (nach
// Bogenlänge), beim Vieleck der Schwerpunkt der Ecken. Sie bleibt beim Drehen an ihrem Ort (anders als die Mitte der Grenzen, die mit Biegung, Gehrung und
// Form wandert): Hin- und Zurückdrehen bringt das Objekt an seinen Ort, 45 Schritte zu 1° sind ein Schritt zu 45°.
// false für andere Objekte.
func PunktMitte(o Objekt) (Punkt, bool) {
	schwer := func(ps []Punkt) Punkt {
		var s Punkt
		for _, p := range ps {
			s = s.Plus(p)
		}
		return s.Mal(1 / float64(max(1, len(ps))))
	}
	switch v := o.(type) {
	case Pfeil:
		return Pt((v.A.X+v.B.X)/2, (v.A.Y+v.B.Y)/2), true
	case Freihand:
		// nach Bogenlänge gewichtet (Verify S14 V-5): Die Punkte stehen nach Vereinfachen und Glätten dicht in Kurven
		// und dünn auf Geraden; ihr bloßes Mittel läge bei einem Knäuel mit langem Auslauf im Knäuel. Die Mitte der
		// Linie liegt in der sichtbaren Mitte und dreht ebenso starr mit.
		ps := v.Punkte()
		if v.Flaeche && len(ps) > 2 {
			// Flächen-Freihand ist geschlossen: die Schlussstrecke zählt mit (Kritik orch3 K-3)
			ps = append(append([]Punkt(nil), ps...), ps[0])
		}
		var summe Punkt
		var laenge float64
		for i := 1; i < len(ps); i++ {
			l := ps[i].Minus(ps[i-1]).Laenge()
			summe = summe.Plus(ps[i].Plus(ps[i-1]).Mal(l / 2))
			laenge += l
		}
		if laenge == 0 {
			return schwer(ps), true
		}
		return summe.Mal(1 / laenge), true
	case Vieleck:
		return schwer(v.Punkte()), true
	}
	return Punkt{}, false
}

// DreheUm liefert o um delta Grad im Uhrzeigersinn gedreht (ADR-0062 Punkte 1 und 5): Objekte mit Winkel bekommen den
// Winkel w+delta (normiert, NormDrehung) um ihre Mitte, die Spitze einer Sprechblase wandert um dieselbe Mitte mit
// (neuer Zeiger); um den tatsächlich gespeicherten Unterschied, damit Körper und Spitze gleich weit drehen. Pfeil,
// Linie, Textmarker, Freihand und Vieleck drehen ihre Punkte (beim Pfeil auch den Biegepunkt) um PunktMitte,
// Freihand auf 1/100 px gerundet (MitPunkten). false für Objekte, die nicht drehen (Lupe, Spotlight), und bei delta 0.
func DreheUm(o Objekt, delta float64) (Objekt, bool) {
	if delta == 0 || math.IsNaN(delta) || math.IsInf(delta, 0) {
		return o, false
	}
	switch DrehartVon(o) {
	case DrehtMitWinkel:
		alt := WinkelVon(o)
		neu, ok := MitDrehung(o, alt+delta)
		if !ok {
			return o, false
		}
		if t, ist := neu.(Text); ist && t.Spitze != nil {
			m, _ := DrehMitte(t)
			sp := NeueDrehung(NormDrehung(t.Drehung-alt), m).Gedreht(*t.Spitze)
			t.Spitze = &sp
			neu = t
		}
		return neu, true
	case DrehtUeberPunkte:
		m, _ := PunktMitte(o)
		dr := NeueDrehung(delta, m)
		switch v := o.(type) {
		case Pfeil:
			v.A, v.B, v.K = dr.Gedreht(v.A), dr.Gedreht(v.B), dr.Gedreht(v.K)
			return v, true
		case Freihand:
			return v.MitPunkten(dr.Vieleck(v.Punkte())), true
		case Vieleck:
			return v.MitEcken(dr.Vieleck(v.Punkte())), true
		}
	}
	return o, false
}

// DreheUmPunkt liefert o um delta Grad im Uhrzeigersinn um den Punkt m gedreht (Drehen mehrerer und von Gruppen um
// die gemeinsame Mitte, ADR-0062 Punkt 5 und Nachtrag 6): Objekte mit Winkel bekommen den Winkel w+delta (normiert)
// und eine neue Lage — ihre eigene Mitte (DrehMitte) wandert um m, um den tatsächlich gespeicherten Unterschied, die
// Spitze einer Sprechblase mit; Pfeil, Linie, Textmarker und Freihand drehen ihre Punkte um m (Freihand auf 1/100 px).
// false für Objekte, die nicht drehen (Lupe, Spotlight), und bei delta 0.
func DreheUmPunkt(o Objekt, delta float64, m Punkt) (Objekt, bool) {
	if delta == 0 || math.IsNaN(delta) || math.IsInf(delta, 0) || math.IsNaN(m.X) || math.IsNaN(m.Y) {
		return o, false
	}
	switch DrehartVon(o) {
	case DrehtMitWinkel:
		neu, ok := DreheUm(o, delta)
		if !ok {
			return o, false
		}
		c, _ := DrehMitte(o)
		d := NeueDrehung(NormDrehung(WinkelVon(neu)-WinkelVon(o)), m).Gedreht(c).Minus(c)
		return verschobenMitWinkel(neu, d), true
	case DrehtUeberPunkte:
		dr := NeueDrehung(delta, m)
		switch v := o.(type) {
		case Pfeil:
			v.A, v.B, v.K = dr.Gedreht(v.A), dr.Gedreht(v.B), dr.Gedreht(v.K)
			return v, true
		case Freihand:
			return v.MitPunkten(dr.Vieleck(v.Punkte())), true
		case Vieleck: // ADR-0065 Punkt 4
			return v.MitEcken(dr.Vieleck(v.Punkte())), true
		}
	}
	return o, false
}

// verschobenMitWinkel liefert das Objekt mit Winkel o um d verschoben (Bereich, Ort samt Spitze als neuer Zeiger,
// Mitte); wie canvas.Verschiebe für diese Arten. Andere Arten bleiben.
func verschobenMitWinkel(o Objekt, d Punkt) Objekt {
	switch v := o.(type) {
	case Kasten:
		v.Bereich = Rechteck{Min: v.Bereich.Min.Plus(d), Max: v.Bereich.Max.Plus(d)}
		return v
	case Text:
		v.Ort = v.Ort.Plus(d)
		if v.Spitze != nil { // Schild und Spitze gemeinsam; ein neuer Zeiger, der alte gehört dem Rückgängig-Stand
			sp := v.Spitze.Plus(d)
			v.Spitze = &sp
		}
		return v
	case Nummer:
		v.Mitte = v.Mitte.Plus(d)
		return v
	case Stempel:
		return v.Verschoben(d)
	}
	return o
}

// Lokal liefert o ungedreht im eigenen Rahmen: Drehung 0, bei einer Sprechblase die Spitze in den Rahmen
// zurückgedreht. Wer o ohne Drehung zerlegt (Renderer, Export), dreht die Teile danach mit DrehungVon(o).Gedreht.
// Ohne Drehung ist es o.
func Lokal(o Objekt) Objekt {
	switch v := o.(type) {
	case Kasten:
		if v.Drehung != 0 && !v.Aussen {
			v.Drehung = 0
			return v
		}
	case Text:
		if v.Drehung != 0 {
			return v.lokal()
		}
	case Nummer:
		v.Drehung = 0
		return v
	case Stempel:
		v.Drehung = 0
		return v
	}
	return o
}

// lokal ist Lokal für einen Text: Drehung 0, Spitze (neuer Zeiger) zurückgedreht.
func (t Text) lokal() Text {
	if t.Drehung == 0 {
		return t
	}
	dr := DrehungVon(t)
	t.Drehung = 0
	if t.Spitze != nil {
		s := dr.Lokal(*t.Spitze)
		t.Spitze = &s
	}
	return t
}

// MitDrehung liefert o mit dem Winkel w (normiert, NormDrehung); false, wenn o keinen Winkel trägt (Pfeil, Freihand,
// Lupe, Spotlight). Eine Sprechblase behält ihre Spitze im Original (ADR-0062 Punkt 2: die Spitze wandert nur beim
// Drehen in der Oberfläche mit).
func MitDrehung(o Objekt, w float64) (Objekt, bool) {
	w = NormDrehung(w)
	switch v := o.(type) {
	case Kasten:
		if v.Aussen {
			return o, false
		}
		v.Drehung = w
		return v, true
	case Text:
		v.Drehung = w
		return v, true
	case Nummer:
		v.Drehung = w
		return v, true
	case Stempel:
		v.Drehung = w
		return v, true
	}
	return o, false
}

// SchildEcke ist die gedrehte obere linke Ecke des Schilds von t im Original (ohne Drehung die Ecke selbst): der Ort,
// an dem ein gedrehter Text stehen bleibt, wenn sich sein Schild ändert (MitFesterEcke).
func SchildEcke(t Text) Punkt { return DrehungVon(t).Gedreht(t.schild().Min) }

// MitFesterEcke liefert neu so verschoben, dass die gedrehte obere linke Ecke seines Schilds dort steht, wo sie bei alt
// stand (ADR-0062 Nachtrag 5 Punkt 2, F-1385): Die Drehmitte ist die Mitte des Schilds; wächst oder schrumpft es
// (Texteingabe, Schriftgrad, Schrift, Schnitt, feste Breite, Schnellstil), wanderte der gedrehte Text sonst mit der
// Mitte. Gilt nur, wenn alt und neu Texte mit demselben Winkel ≠ 0 sind, sonst ist es neu selbst. Die Spitze einer
// Sprechblase ist ein Punkt im Original und bleibt, wo sie ist.
func MitFesterEcke(alt, neu Objekt) Objekt {
	a, ok := alt.(Text)
	n, ist := neu.(Text)
	if !ok || !ist || a.Drehung == 0 || n.Drehung != a.Drehung {
		return neu
	}
	d := SchildEcke(a).Minus(SchildEcke(n))
	if d == (Punkt{}) {
		return neu
	}
	n.Ort = n.Ort.Plus(d) // Schild und Mitte wandern mit dem Ort, die Ecke also um genau d
	return n
}

// WinkelVon liefert den gespeicherten Winkel von o (0 für Objekte ohne Winkel).
func WinkelVon(o Objekt) float64 { return DrehungVon(o).Winkel }

// ellipsenHuelle ist das achsparallele Rechteck um die gedrehte Ellipse in b, um h geweitet (Halbachsen + h).
func ellipsenHuelle(b Rechteck, h float64, dr Drehung) Rechteck {
	a, c := b.Breite()/2+h, b.Hoehe()/2+h
	m := dr.Gedreht(mitteVon(b))
	hx := math.Sqrt(a*a*dr.cos*dr.cos + c*c*dr.sin*dr.sin)
	hy := math.Sqrt(a*a*dr.sin*dr.sin + c*c*dr.cos*dr.cos)
	return Rechteck{Min: m.Minus(Pt(hx, hy)), Max: m.Plus(Pt(hx, hy))}
}

// konvexSichtbar meldet, ob eines der konvexen Vielecke teile (Original) einen sichtbaren Bereich mit positiver Fläche
// schneidet: je senkrechtem sichtbaren Abschnitt die Ausdehnung des Vielecks in y gegen die waagerechten Abschnitte
// (wie koerperSichtbar, F-1075). k umschließt alle teile.
func (d *Dokument) konvexSichtbar(teile [][]Punkt, k Rechteck) bool {
	ys := d.abbY.abschnitte(k.Min.Y, k.Max.Y)
	if len(ys) == 0 {
		return false
	}
	for _, x := range d.abbX.abschnitte(k.Min.X, k.Max.X) {
		for _, u := range teile {
			lo, hi, ok := ausdehnungInStreifen(u, float64(x.a), float64(x.b))
			if !ok {
				continue
			}
			for _, y := range ys {
				if lo < float64(y.b) && hi > float64(y.a) {
					return true
				}
			}
		}
	}
	return false
}

// rechteckSichtbar meldet, ob das Rechteck r im Rahmen der Drehung dr (lokal) gedreht einen sichtbaren Bereich mit
// positiver Fläche schneidet (ADR-0062 Punkt 3); ohne Drehung ist das Sichtbar(r).
func (d *Dokument) rechteckSichtbar(r Rechteck, dr Drehung) bool {
	if dr.Null() {
		return d.Sichtbar(r)
	}
	e := dr.Ecken(r)
	return d.konvexSichtbar([][]Punkt{e}, huelleDer(e))
}

// ellipsenRingSichtbarGedreht ist EllipsenRingSichtbar für die Ellipse in b, gedreht mit dr: false nur, wenn r die
// gedrehte, um hw geweitete Hülle verfehlt oder ganz in der um hw verkleinerten Ellipse liegt (alle vier Ecken von r
// zurückgedreht darin; die Ellipse ist konvex).
func ellipsenRingSichtbarGedreht(b Rechteck, hw float64, r Rechteck, dr Drehung) bool {
	h := ellipsenHuelle(b, hw, dr)
	if r.Max.X < h.Min.X || r.Min.X > h.Max.X || r.Max.Y < h.Min.Y || r.Min.Y > h.Max.Y {
		return false
	}
	innen := Rechteck{Min: b.Min.Plus(Pt(hw, hw)), Max: b.Max.Minus(Pt(hw, hw))}
	if innen.Breite() <= 0 || innen.Hoehe() <= 0 {
		return true
	}
	for _, p := range []Punkt{r.Min, Pt(r.Max.X, r.Min.Y), r.Max, Pt(r.Min.X, r.Max.Y)} {
		if !EllipseEnthaelt(innen, dr.Lokal(p)) {
			return true
		}
	}
	return false
}

// ObjektSichtbarMin ist ObjektSichtbar mit Mindestmaß (F-1397): Das gedrehte Viereck von o muss einen sichtbaren
// Bereich auf beiden Achsen um mindestens min(mind, eigene Ausdehnung) schneiden — ein Splitter unter mind (etwa eine
// Spitze unter MinSichtbar Fensterpixeln, mind im Original) genügt nicht. Ungedreht ist es ObjektSichtbar; die
// Mindestmaße der Hülle prüft der Aufrufer achsweise.
func (d *Dokument) ObjektSichtbarMin(o Objekt, mind float64) bool {
	dr := DrehungVon(o)
	if dr.Null() {
		return d.ObjektSichtbar(o)
	}
	e := dr.Ecken(Reichweite(Lokal(o)))
	k := huelleDer(e)
	needX, needY := math.Min(mind, k.Breite()), math.Min(mind, k.Hoehe())
	ys := d.abbY.abschnitte(k.Min.Y, k.Max.Y)
	for _, x := range d.abbX.abschnitte(k.Min.X, k.Max.X) {
		for _, y := range ys {
			c := clipVieleck(e, Rechteck{Min: Pt(float64(x.a), float64(y.a)), Max: Pt(float64(x.b), float64(y.b))})
			if len(c) < 3 {
				continue
			}
			// Je Abschnitt höchstens dessen eigene Ausdehnung verlangen: Ein Abschnitt schmaler als mind (Nähte bei
			// kleinem Zoom) ist ganz gedeckt genug (Kritik K-4).
			nx, ny := math.Min(needX, float64(x.b-x.a)), math.Min(needY, float64(y.b-y.a))
			if b := huelleDer(c); b.Breite() >= nx-1e-9 && b.Hoehe() >= ny-1e-9 {
				return true
			}
		}
	}
	return false
}

// clipVieleck schneidet das konvexe Vieleck p an r (Sutherland–Hodgman); leer, wenn nichts bleibt.
func clipVieleck(p []Punkt, r Rechteck) []Punkt {
	kante := func(in []Punkt, drin func(Punkt) bool, schnitt func(a, b Punkt) Punkt) []Punkt {
		var aus []Punkt
		for i, b := range in {
			a := in[(i+len(in)-1)%len(in)]
			switch da, db := drin(a), drin(b); {
			case da && db:
				aus = append(aus, b)
			case da && !db:
				aus = append(aus, schnitt(a, b))
			case !da && db:
				aus = append(aus, schnitt(a, b), b)
			}
		}
		return aus
	}
	beiX := func(x float64) func(a, b Punkt) Punkt {
		return func(a, b Punkt) Punkt { t := (x - a.X) / (b.X - a.X); return Pt(x, a.Y+t*(b.Y-a.Y)) }
	}
	beiY := func(y float64) func(a, b Punkt) Punkt {
		return func(a, b Punkt) Punkt { t := (y - a.Y) / (b.Y - a.Y); return Pt(a.X+t*(b.X-a.X), y) }
	}
	out := p
	out = kante(out, func(q Punkt) bool { return q.X >= r.Min.X }, beiX(r.Min.X))
	out = kante(out, func(q Punkt) bool { return q.X <= r.Max.X }, beiX(r.Max.X))
	out = kante(out, func(q Punkt) bool { return q.Y >= r.Min.Y }, beiY(r.Min.Y))
	out = kante(out, func(q Punkt) bool { return q.Y <= r.Max.Y }, beiY(r.Max.Y))
	return out
}

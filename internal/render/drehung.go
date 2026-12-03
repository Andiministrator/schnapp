// SPDX-License-Identifier: GPL-3.0-or-later

package render

import (
	"image"
	"image/color"
	"math"
	"strconv"

	"golang.org/x/image/font"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/fonts"
	"github.com/Andiministrator/schnapp/internal/saveprogress"
)

// Gedrehte Objekte (ADR-0062 Punkt 3): Die Teile entstehen im ungedrehten Rahmen (document.Lokal) wie bei einem
// ungedrehten Objekt — Strich, Strichart, Ecken, Umbruch, Rand bleiben dort gleich —, danach geht jeder Punkt durch
// document.Drehung.Gedreht. Gefüllt wird je sichtbarem Bereich und darauf beschnitten (jeStueck, strichJeStueckMit,
// kastenStrich), wie schräge Kanten eines ungedrehten Objekts: Die Abbildung Original → Ansicht ist je Bereich eine
// reine Verschiebung. Text und Ziffern werden aus den Glyphenumrissen gefüllt (nicht aus der Glyphenmaske), damit sie
// drehen können; ungedrehte Objekte zeichnen unverändert wie bisher.

// gedreht liefert den Linienstrich mit gedrehten Punkten und Teilen (die Zuordnung der Teile bleibt).
func (ls linienStrich) gedreht(dr document.Drehung) linienStrich {
	if dr.Null() {
		return ls
	}
	ls.pts = dr.Vieleck(ls.pts)
	ls.teile = dr.Vielecke(ls.teile)
	return ls
}

// gedreht liefert den Strich eines runden Kastens mit gedrehtem Umriss und gedrehten Teilen; Abstände bleiben (die
// Drehung ist starr), also auch Rand.
func kastenStrichGedreht(ks document.KastenStrich, dr document.Drehung) document.KastenStrich {
	if dr.Null() {
		return ks
	}
	ks.Umriss = dr.Vieleck(ks.Umriss)
	ks.Teile = dr.Vielecke(ks.Teile)
	ks.Grenzen = nil // gilt für die ungedrehten Teile; kastenStrich liest sie nicht
	return ks
}

// gedreht liefert die Zerlegung des Rands mit gedrehten Teilen und Kreismitten.
func (r RandZerlegung) gedreht(dr document.Drehung) RandZerlegung {
	if dr.Null() || r.Leer() {
		return r
	}
	r.Teile = dr.Vielecke(r.Teile)
	r.ls = r.ls.gedreht(dr)
	if len(r.ls.teile) > 0 {
		r.Teile = r.ls.teile
	}
	kreise := make([]document.Kreis, len(r.Kreise))
	for i, k := range r.Kreise {
		kreise[i] = document.Kreis{Mitte: dr.Gedreht(k.Mitte), Radius: k.Radius}
	}
	r.Kreise = kreise
	r.Huelle = randHuelle(r)
	return r
}

// fuelleJeStueck füllt die Vielecke polys (Original) je sichtbarem Bereich ihrer Hülle, verschoben und auf ihn
// beschnitten. gerichtet behält die Richtung der Vielecke (Glyphen mit Löchern, Füllregel nonzero); ohneZaehlen zählt
// die Füllung nicht (Glyphen zählen als Glyphen, wie ungedreht).
func (z zeichner) fuelleJeStueck(polys [][]document.Punkt, farbe color.NRGBA, gerichtet, ohneZaehlen bool) {
	if farbe.A == 0 {
		return
	}
	var h document.Rechteck
	erst := true
	for _, p := range polys {
		for _, q := range p {
			if erst {
				h, erst = document.Rechteck{Min: q, Max: q}, false
				continue
			}
			h = h.Vereint(document.Rechteck{Min: q, Max: q})
		}
	}
	if erst {
		return
	}
	h = document.Rechteck{Min: h.Min.Minus(document.Pt(1, 1)), Max: h.Max.Plus(document.Pt(1, 1))}
	z.jeStueck(h, func(zs zeichner, abb func(document.Punkt) document.Punkt) {
		if zs.abgebrochen() {
			return
		}
		aus := make([][]document.Punkt, len(polys))
		for i, p := range polys {
			aus[i] = make([]document.Punkt, len(p))
			for k, q := range p {
				aus[i][k] = abb(q)
			}
		}
		zs.gerichtet = gerichtet
		zs.ohneZaehlen = zs.ohneZaehlen || ohneZaehlen
		zs.fuelle(aus, nil, farbe)
	})
}

// kastenGedreht zeichnet den gedrehten Kasten v (nicht das Spotlight): Füllung und Strich wie ungedreht, je Punkt
// gedreht. Eckige Kästen laufen hier ebenfalls je Bereich (ungedreht bildet objekt ihre Ecken ab).
func (z zeichner) kastenGedreht(v document.Kasten, dr document.Drehung) {
	b := document.R(v.Bereich.Min, v.Bereich.Max)
	strich := v.Strich.Breite > 0 && v.Strich.Farbe.A > 0
	switch {
	case v.Ellipse():
		if !document.EllipseSichtbar(v, z.leinwandRahmen()) {
			return // Ring und Füllung berühren das Bild nicht: nicht abtasten (F-1023)
		}
		umriss := document.EllipsenUmriss(b)
		z.ellipsenKosten(len(umriss))
		if v.Fuellung.A > 0 {
			z.fuelleJeStueck([][]document.Punkt{dr.Vieleck(umriss)}, v.Fuellung, false, false)
		}
		if strich {
			sz := ZerlegeEllipse(b, v.Strich)
			z.ellipsenKosten(len(sz.Teile))
			z.strichJeStueckMit(sz.ls.gedreht(dr), v.Strich, sz.Suche)
		}
	case document.WirksamerEckradius(v.Eckradius, b.Breite(), b.Hoehe()) > 0:
		if v.Fuellung.A > 0 {
			z.fuelleJeStueck([][]document.Punkt{dr.Vieleck(rundesRechteck(b, v.Eckradius))}, v.Fuellung, false, false)
		}
		if strich {
			if v.Strich.Art != document.StrichVoll {
				sz := ZerlegeRundenRahmen(b, v.Eckradius, v.Strich)
				z.musterKosten(v.Strich, len(sz.Teile))
				z.strichJeStueckMit(sz.ls.gedreht(dr), v.Strich, sz.Suche)
			} else {
				ks := document.NeuerKastenStrich(b, v.Eckradius, v.Strich.Breite/2)
				z.kastenStrich(kastenStrichGedreht(ks, dr), v.Strich.Farbe)
			}
		}
	default:
		if v.Fuellung.A > 0 {
			z.fuelleJeStueck([][]document.Punkt{dr.Ecken(b)}, v.Fuellung, false, false)
		}
		if strich {
			teile := RahmenTeile(b, v.Strich)
			z.musterKosten(v.Strich, len(teile))
			z.fuelleJeStueck(dr.Vielecke(teile), v.Strich.Farbe, false, false)
		}
	}
}

// textGedreht zeichnet Zeilen und Striche des gedrehten Texts v (l = document.Lokal(v)) aus den Glyphenumrissen. Eine
// Zeile, deren gedrehte Hülle (Vorschub plus seitliche Hülle der Schrift, Ober- und Unterlänge) keinen sichtbaren Teil
// der Ansicht berührt, kostet nichts; sonst zählen ihre Glyphen wie ungedreht (glyphKostenIn), dazu jeder weitere
// Bereich, den eine Glyphe berührt (glyphBereichKosten). Gefüllt wird je Glyphe nur in den Bereichen ihrer gedrehten
// Hülle (glyphenGedreht), nicht die ganze Zeile je Bereich der Zeilenhülle: Die ist bei 45° fast das ganze Bild, über
// vielen Nähten kostete das ein Vielfaches der gezählten Zeit (F-1375, Kritik #324 B-1).
func (z zeichner) textGedreht(v, l document.Text, dr document.Drehung) error {
	sch := v.Schriftdatei()
	grad := v.Schriftgrad
	oben, unten, seitlich := sch.Huelle()
	var face font.Face
	for _, zeile := range l.Zeilen() {
		r := document.Rechteck{Min: document.Pt(zeile.X-seitlich*grad, zeile.Grundlinie-oben*grad),
			Max: document.Pt(zeile.X+zeile.Vorschub+seitlich*grad, zeile.Grundlinie+unten*grad)}
		if zeile.Text == "" || !z.d.Sichtbar(dr.Huelle(r)) {
			continue
		}
		spalten, reihen := z.gedrehteBaender(dr.Huelle(r))
		z.auf.glyph += glyphKostenIn(sch, zeichenzahl(zeile.Text), grad)
		z.glyphBereichKosten(sch, zeile.Text, zeile.X, zeile.Grundlinie, grad, dr, spalten, reihen)
		if z.trocken() {
			continue
		}
		if face == nil {
			var err error
			if face, err = z.schrift(sch, grad); err != nil {
				return err
			}
		}
		z.glyphenGedreht(face, sch, zeile.Text, zeile.X, zeile.Grundlinie, grad, dr, v.Farbe, spalten, reihen)
	}
	// Unter- und Durchstrich (ADR-0021 Nachtrag 10 Punkt 7): Rechtecke in der Textfarbe, gedreht.
	for _, st := range l.Striche() {
		z.fuelleJeStueck([][]document.Punkt{dr.Ecken(st)}, v.Farbe, false, false)
	}
	return nil
}

// gedrehteBaender sind die Abschnitte je Achse, die h (Original) berühren, auf den Rand des Zeichners beschnitten.
func (z zeichner) gedrehteBaender(h document.Rechteck) (spalten, reihen []band) {
	xs, ys := z.d.Abschnitte(document.Rechteck{Min: h.Min.Minus(document.Pt(1, 1)), Max: h.Max.Plus(document.Pt(1, 1))})
	return baender(xs, z.rand.Min.X, z.rand.Max.X), baender(ys, z.rand.Min.Y, z.rand.Max.Y)
}

// glyphBereichKosten zählt für die Zeile s (lokal ab x auf der Grundlinie) die Bereiche, die ihre Glyphen gedreht
// berühren: Jeder Bereich über den ersten hinaus rastert die Glyphe noch einmal (glyphKostenIn einer Glyphe) und ist
// ein eigener Aufruf (aufrufGewicht). Die Lage je Glyphe kommt aus dem Vorschub der Schrift samt Unterschneidung
// (sfnt, ohne Umrisse und ohne font.Face, also auch im Trockenlauf), die Zelle ist Ursprung bis Ursprung plus Vorschub,
// seitlich um die Hülle der Schrift geweitet. Gleich breite Zellen über den Vorschub der Zeile (bis zum Verify zu
// F-1375) ließen sich mit gestapelten Zeichen ohne Vorschub um das 265-Fache unterlaufen (F-1382).
func (z zeichner) glyphBereichKosten(sch *fonts.Schrift, s string, x, grundlinie, grad float64, dr document.Drehung,
	spalten, reihen []band) {
	if s == "" || len(spalten) == 0 || len(reihen) == 0 {
		return
	}
	oben, unten, seitlich := sch.Huelle()
	eine := glyphKostenIn(sch, 1, grad)
	var puffer sfnt.Buffer
	sf := sch.Font
	ppem := fixed.Int26_6(math.Round(grad * 64))
	dot := fixed.Int26_6(math.Round(x * 64))
	vorher := rune(-1)
	for _, c := range s {
		if vorher >= 0 {
			dot += document.KernPaar(sf, &puffer, vorher, c, grad)
		}
		vorher = c
		var adv fixed.Int26_6
		if gi, err := sf.GlyphIndex(&puffer, c); err == nil {
			adv, _ = sf.GlyphAdvance(&puffer, gi, ppem, font.HintingNone)
		}
		ox, aw := float64(dot)/64, math.Max(0, float64(adv)/64)
		zelle := document.Rechteck{Min: document.Pt(ox-seitlich*grad, grundlinie-oben*grad),
			Max: document.Pt(ox+aw+seitlich*grad, grundlinie+unten*grad)}
		h := dr.Huelle(zelle)
		k := len(baenderIn(spalten, h.Min.X-1, h.Max.X+1)) * len(baenderIn(reihen, h.Min.Y-1, h.Max.Y+1))
		if k > 1 {
			z.auf.glyph += float64(k-1) * eine
			z.auf.kanten += float64(k-1) * aufrufGewicht
		}
		dot += adv
	}
}

// glyphenGedreht füllt die Glyphen der Zeile s (lokal ab x auf der Grundlinie) gedreht, jede nur in den Bereichen
// spalten × reihen, die ihre gedrehte Hülle berührt, dort um den Versatz verschoben und auf den Bereich beschnitten.
// Die Kosten zählt der Aufrufer (glyphKostenIn, glyphBereichKosten).
func (z zeichner) glyphenGedreht(face font.Face, sch *fonts.Schrift, s string, x, grundlinie, grad float64,
	dr document.Drehung, farbe color.NRGBA, spalten, reihen []band) {
	if farbe.A == 0 || len(spalten) == 0 || len(reihen) == 0 {
		return
	}
	glyphUmrisseJe(face, sch, s, x, grundlinie, grad, func(g [][]document.Punkt) {
		if z.abgebrochen() {
			return
		}
		polys := dr.Vielecke(g)
		var h document.Rechteck
		erst := true
		for _, p := range polys {
			for _, q := range p {
				if erst {
					h, erst = document.Rechteck{Min: q, Max: q}, false
				} else {
					h = h.Vereint(document.Rechteck{Min: q, Max: q})
				}
			}
		}
		if erst {
			return
		}
		for _, sp := range baenderIn(spalten, h.Min.X-1, h.Max.X+1) {
			for _, ze := range baenderIn(reihen, h.Min.Y-1, h.Max.Y+1) {
				zs := z
				zs.rand = image.Rect(sp.A+sp.Versatz, ze.A+ze.Versatz, sp.B+sp.Versatz, ze.B+ze.Versatz).Intersect(z.rand)
				if zs.rand.Empty() {
					continue
				}
				v := document.Pt(float64(sp.Versatz), float64(ze.Versatz))
				aus := make([][]document.Punkt, len(polys))
				for i, p := range polys {
					aus[i] = make([]document.Punkt, len(p))
					for k, q := range p {
						aus[i][k] = q.Plus(v)
					}
				}
				zs.gerichtet, zs.ohneZaehlen = true, true
				z.auf.glyphen++ // je Glyphe und Bereich (Zählnahtstelle für Tests)
				zs.fuelle(aus, nil, farbe)
			}
		}
	})
}

// nummerGedreht zeichnet die Ziffern der gedrehten Nummer v aus den Glyphenumrissen (Go Fett, gesetzt wie nummer).
func (z zeichner) nummerGedreht(v document.Nummer, dr document.Drehung) error {
	s := strconv.Itoa(v.Wert)
	grad := v.Radius * 1.2
	halb := grad * (0.4*float64(len(s)) + 1)
	m := v.Mitte
	if !z.d.Sichtbar(dr.Huelle(document.Rechteck{Min: m.Minus(document.Pt(halb, grad)), Max: m.Plus(document.Pt(halb, grad))})) {
		return nil
	}
	z.auf.glyph += glyphKosten(len(s), grad)
	sch := fonts.Laden(fonts.Go, fonts.Fett)
	box := document.Rechteck{Min: m.Minus(document.Pt(halb, grad)), Max: m.Plus(document.Pt(halb, grad))}
	spalten, reihen := z.gedrehteBaender(dr.Huelle(box))
	z.glyphBereichKosten(sch, s, m.X-halb, m.Y, grad, dr, spalten, reihen) // wie beim Text (F-1375); Ursprung großzügig links
	if z.trocken() {
		return nil
	}
	face, err := z.schrift(sch, grad)
	if err != nil {
		return err
	}
	breite := zeilenBreite(face, sch, s, grad)
	hoehe := float64(face.Metrics().CapHeight) / 64
	weiss := color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	z.glyphenGedreht(face, sch, s, m.X-breite/2, m.Y+hoehe/2, grad, dr, weiss, spalten, reihen)
	return nil
}

// NummerSchrift ist die Schrift der Ziffern einer Schritt-Nummer (Go Fett, im Grad Radius × 1,2).
func NummerSchrift() *fonts.Schrift { return fonts.Laden(fonts.Go, fonts.Fett) }

// NummerZiffern liefert die Umrisse der Ziffern der Nummer v im ungedrehten Rahmen (gerichtet, Löcher gegenläufig),
// mittig um die Mitte gesetzt wie nummerGedreht (dieselbe Rechnung, dort mit dem Merker der Faces); face ist
// NummerSchrift im Grad v.Radius·1,2. Der Editor füllt dieselben Umrisse gedreht (ADR-0062 Punkt 3).
func NummerZiffern(face font.Face, v document.Nummer) [][]document.Punkt {
	s := strconv.Itoa(v.Wert)
	grad := v.Radius * 1.2
	sch := NummerSchrift()
	breite := zeilenBreite(face, sch, s, grad)
	hoehe := float64(face.Metrics().CapHeight) / 64
	return glyphUmrisse(face, sch, s, v.Mitte.X-breite/2, v.Mitte.Y+hoehe/2, grad)
}

// GlyphUmrisse ist glyphUmrisse für den Editor: die Umrisse der Glyphen von s ab (x, grundlinie) im Grad, gesetzt wie
// der Renderer, gerichtet (Löcher gegenläufig, Füllregel nonzero).
func GlyphUmrisse(face font.Face, sch *fonts.Schrift, s string, x, grundlinie, grad float64) [][]document.Punkt {
	return glyphUmrisse(face, sch, s, x, grundlinie, grad)
}

// glyphUmrisse liefert die Umrisse der Glyphen der Zeile s ab (x, grundlinie) als Vielecke (Original, y nach unten),
// gesetzt wie textBaender: Ursprung auf 1/64 Pixel gerundet, Paarunterschneidung im Grad (document.KernPaar), Vorschub
// aus face.GlyphAdvance. Kurven werden in Strecken zerlegt (flach). Jeder Umriss behält seine Richtung (Löcher).
func glyphUmrisse(face font.Face, sch *fonts.Schrift, s string, x, grundlinie, grad float64) [][]document.Punkt {
	var aus [][]document.Punkt
	glyphUmrisseJe(face, sch, s, x, grundlinie, grad, func(g [][]document.Punkt) { aus = append(aus, g...) })
	return aus
}

// glyphUmrisseJe ist glyphUmrisse je Glyphe: f bekommt die Vielecke jeder Glyphe mit Umriss einzeln.
func glyphUmrisseJe(face font.Face, sch *fonts.Schrift, s string, x, grundlinie, grad float64, f func([][]document.Punkt)) {
	var puffer sfnt.Buffer
	sf := sch.Font
	ppem := fixed.Int26_6(math.Round(grad * 64))
	dot := fixed.Point26_6{X: fixed.Int26_6(math.Round(x * 64)), Y: fixed.Int26_6(math.Round(grundlinie * 64))}
	vorher := rune(-1)
	for _, c := range s {
		saveprogress.Puls()
		if vorher >= 0 {
			dot.X += document.KernPaar(sf, &puffer, vorher, c, grad)
		}
		vorher = c
		adv, _ := face.GlyphAdvance(c)
		if gi, err := sf.GlyphIndex(&puffer, c); err == nil { // auch .notdef, wie face.Glyph
			if seg, err := sf.LoadGlyph(&puffer, gi, ppem, nil); err == nil {
				ox, oy := float64(dot.X)/64, float64(dot.Y)/64
				if g := flach(seg, ox, oy); len(g) > 0 {
					f(g)
				}
			}
		}
		dot.X += adv
	}
}

// kurvenToleranz ist die größte Abweichung einer zerlegten Kurve vom Bogen in Pixeln.
const kurvenToleranz = 0.05

// flach zerlegt die Segmente eines Glyphenumrisses (26.6, relativ zum Ursprung ox, oy) in geschlossene Vielecke.
func flach(seg []sfnt.Segment, ox, oy float64) [][]document.Punkt {
	pt := func(a fixed.Point26_6) document.Punkt {
		return document.Pt(ox+float64(a.X)/64, oy+float64(a.Y)/64)
	}
	var aus [][]document.Punkt
	var akt []document.Punkt
	schliesse := func() {
		if len(akt) >= 3 {
			aus = append(aus, akt)
		}
		akt = nil
	}
	for _, s := range seg {
		switch s.Op {
		case sfnt.SegmentOpMoveTo:
			schliesse()
			akt = []document.Punkt{pt(s.Args[0])}
		case sfnt.SegmentOpLineTo:
			akt = append(akt, pt(s.Args[0]))
		case sfnt.SegmentOpQuadTo:
			if len(akt) == 0 {
				continue
			}
			p0, p1, p2 := akt[len(akt)-1], pt(s.Args[0]), pt(s.Args[1])
			n := kurvenSchritte(p0.Minus(p1.Mal(2)).Plus(p2).Laenge() / 4)
			for i := 1; i <= n; i++ {
				t := float64(i) / float64(n)
				u := 1 - t
				akt = append(akt, p0.Mal(u*u).Plus(p1.Mal(2*u*t)).Plus(p2.Mal(t*t)))
			}
		case sfnt.SegmentOpCubeTo:
			if len(akt) == 0 {
				continue
			}
			p0, p1, p2, p3 := akt[len(akt)-1], pt(s.Args[0]), pt(s.Args[1]), pt(s.Args[2])
			d := math.Max(p0.Minus(p1.Mal(2)).Plus(p2).Laenge(), p1.Minus(p2.Mal(2)).Plus(p3).Laenge()) * 3 / 4
			n := kurvenSchritte(d)
			for i := 1; i <= n; i++ {
				t := float64(i) / float64(n)
				u := 1 - t
				akt = append(akt, p0.Mal(u*u*u).Plus(p1.Mal(3*u*u*t)).Plus(p2.Mal(3*u*t*t)).Plus(p3.Mal(t*t*t)))
			}
		}
	}
	schliesse()
	return aus
}

// kurvenSchritte ist die Zahl der Strecken für eine Kurve, deren zweite Differenz (Abweichung der Sehne) d beträgt:
// die Abweichung fällt mit dem Quadrat der Schritte, höchstens 64.
func kurvenSchritte(d float64) int {
	if !(d > kurvenToleranz) {
		return 1
	}
	return min(64, int(math.Ceil(math.Sqrt(d/kurvenToleranz))))
}

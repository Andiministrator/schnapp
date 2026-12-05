// SPDX-License-Identifier: GPL-3.0-or-later

package ui

// Drehen im Editor (ADR-0062 Punkte 3 und 5, Teil b, Nachtrag 4): Gedrehte Objekte zeichnet der Editor aus denselben
// Teilen wie der Renderer — im ungedrehten Rahmen zerlegt (document.Lokal), jeder Punkt danach gedreht
// (document.Drehung.Gedreht), je sichtbarem Bereich gefüllt; kein op.Affine über einer anderen Geometrie. Dazu der
// gedrehte Auswahlrahmen, der Drehgriff mit eigenem Zeiger und das Feld „Rotation“ der rechten Leiste.

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strconv"
	"strings"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/widget"
	"golang.org/x/image/font/sfnt"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/icons"
	"github.com/Andiministrator/schnapp/internal/render"
)

// drehLeiste ist das Feld „Rotation“ der rechten Leiste mit den Knöpfen ↺ ↻ (90°) und „0°“ (ADR-0062 Punkt 5); dazu
// die gemerkten Glyphenumrisse gedrehter Texte.
type drehLeiste struct {
	feld    eingabe
	knoepfe [3]widget.Clickable // ↺ −90°, ↻ +90°, 0°
	rahmen  [3]image.Rectangle  // Lage beim letzten Zeichnen (Inhaltskoordinaten der Leiste), leer: nicht gezeigt
	hinweis string
	// merk hält die Umrisse je Zeile gedrehter Texte (Schrift, Zeile, Ort, Grad): Ohne ihn zerlegte jedes Bild alle
	// Glyphen neu in Strecken.
	merk map[glyphZeile][][]document.Punkt
}

// glyphZeile ist der Schlüssel der gemerkten Umrisse einer Zeile.
type glyphZeile struct {
	f          *sfnt.Font
	text       string
	x, y, grad float64
}

// glyphMerkGrenze ist die Zahl gemerkter Zeilen; darüber fängt der Merker leer an.
const glyphMerkGrenze = 512

func (k *drehLeiste) alle() []*widget.Clickable {
	return []*widget.Clickable{&k.knoepfe[0], &k.knoepfe[1], &k.knoepfe[2]}
}

func (k *drehLeiste) leeren() {
	k.feld.rahmen, k.rahmen, k.hinweis = image.Rectangle{}, [3]image.Rectangle{}, ""
}

// drehStufen sind die Wirkungen der drei Knöpfe: −90°, +90°, zurück auf 0.
var drehStufen = [3]float64{-90, 90, 0}

// drehungAuswerten verarbeitet die Knöpfe ↺ ↻ und 0° (aus seiteAuswerten).
func (e *editor) drehungAuswerten(gtx layout.Context) {
	k := &e.drehL
	for i := range k.knoepfe {
		if !k.knoepfe[i].Clicked(gtx) || !e.seiteAn() {
			continue
		}
		if i == 2 && !e.s.DrehungZuruecksetzen() || i < 2 && !e.s.DrehungStufe(drehStufen[i]) {
			e.drehungAbgelehnt()
		}
	}
}

// drehFeldWert ist der Text des Felds ohne Eingabe: der Winkel mit Grad, „Mixed“ bei mehreren verschiedenen, „0 °“
// bei Objekten, die über ihre Punkte drehen (sie haben keinen gespeicherten Winkel, ADR-0062 Nachtrag 11), sonst „–“.
func (e *editor) drehFeldWert() string {
	w, gemischt, ok := e.s.DrehungWert()
	switch {
	case !ok && e.s.DrehungZeigen():
		return drehText(0) + " °"
	case !ok:
		return "–"
	case gemischt:
		return gemischtText()
	}
	return drehText(w) + " °"
}

// drehText setzt einen Winkel ohne überflüssige Nachkommastellen (höchstens zwei, ADR-0062 Punkt 2), mit dem
// Dezimaltrenner der Sprache (deutsch „37,42“, F-1391); das Feld nimmt Komma und Punkt (canvas.DrehungAusText).
func drehText(w float64) string {
	return strings.Replace(strconv.FormatFloat(w, 'f', -1, 64), ".", i18n.TK("decimal separator", "."), 1)
}

// drehFeldPfeil verarbeitet Pfeil hoch/runter im Feld: ±1°, mit Umschalt ±15° (ADR-0062 Punkt 5). Eine angefangene
// Eingabe wird erst übernommen.
func (e *editor) drehFeldPfeil(hoch, umschalt bool) {
	f := &e.drehL.feld
	if !f.neu {
		e.feldUebernehmen(f)
		if !f.neu {
			return // ungültig: das Feld zeigt den Fehler
		}
	}
	d := 1.0
	if umschalt {
		d = canvas.DrehRaster
	}
	if !hoch {
		d = -d
	}
	if !e.s.DrehungStufe(d) {
		e.drehungAbgelehnt()
	}
}

// zeichneDrehleiste zeichnet die Zeile „Rotation [−20 °] ↺ ↻ 0°“ bei y und liefert das neue y. Bei mehreren gewählten
// oder gesperrter Ebene ist sie grau (Teil b, ADR-0062 Nachtrag 4).
func (e *editor) zeichneDrehleiste(gtx layout.Context, x, y, breite, spalte int, an bool) int {
	k := &e.drehL
	hoch, kb, abstand := gtx.Dp(26), gtx.Dp(30), gtx.Dp(4)
	e.seiteText(gtx, i18n.T("Rotation"), 13, farbeNebentext, image.Pt(x, y+gtx.Dp(4)), spalte-gtx.Dp(4), 1)
	feldB := breite - spalte - 3*(kb+abstand)
	k.feld.rahmen = image.Rect(x+spalte, y, x+spalte+feldB, y+hoch)
	if an {
		e.zeichneEingabe(gtx, &k.feld)
	} else {
		k.feld.gezeigt = e.drehFeldWert()
		paint.FillShape(gtx.Ops, farbeGrund, clip.Rect(k.feld.rahmen).Op())
		paint.FillShape(gtx.Ops, farbeLinie, clip.Stroke{Path: clip.Rect(k.feld.rahmen).Path(), Width: float32(gtx.Dp(1))}.Op())
		e.seiteText(gtx, k.feld.gezeigt, 13, farbeNebentext, k.feld.rahmen.Min.Add(image.Pt(gtx.Dp(6), gtx.Dp(5))),
			feldB-gtx.Dp(10), 1)
		k.feld.rahmen = image.Rectangle{} // kein Fokusziel: feldTasten gibt einen verlorenen Fokus der Leinwand
	}
	hinweise := [3]string{i18n.T("Rotate 90° left"), i18n.T("Rotate 90° right"), i18n.T("Reset rotation")}
	for i := range k.knoepfe {
		bx := x + spalte + feldB + abstand + i*(kb+abstand)
		r := image.Rect(bx, y, bx+kb, y+hoch)
		k.rahmen[i] = r
		wirkt := an && (i < 2 || e.s.KannDrehungZuruecksetzen())
		rnd, vorn := farbeLinie, farbeText
		switch {
		case !wirkt:
			vorn = farbeNebentext
		case k.knoepfe[i].Hovered():
			rnd = farbeNebentext
		}
		paint.FillShape(gtx.Ops, farbeGrund, clip.Rect(r).Op())
		paint.FillShape(gtx.Ops, rnd, clip.Stroke{Path: clip.Rect(r).Path(), Width: float32(gtx.Dp(1))}.Op())
		if i == 2 {
			e.textMittig(gtx, "0°", 12, vorn, r)
		} else {
			s := gtx.Dp(18)
			sym := icons.DrehenLinks
			if i == 1 {
				sym = icons.DrehenRechts
			}
			zeichneSymbol(gtx, sym, r.Min.Add(r.Size().Sub(image.Pt(s, s)).Div(2)), s, vorn, vorn)
		}
		// Auch grau angemeldet wie die Stufenknöpfe der Strichstärke: der Fokus fällt nicht ins Leere.
		e.knopfAn(gtx, &k.knoepfe[i], r)
		if k.knoepfe[i].Hovered() || gtx.Focused(&k.knoepfe[i]) {
			k.hinweis = hinweise[i]
			if t := kuerzelText([3]aktion{aktDrehenLinks, aktDrehenRechts, aktDrehungZuruecksetzen}[i]); t != "" {
				k.hinweis += " (" + t + ")"
			}
		}
	}
	if an && gtx.Focused(&k.feld) {
		k.hinweis = i18n.T("↑/↓: ±1°, Shift: ±15°. Enter applies.")
	}
	return y + hoch + gtx.Dp(10)
}

// drehGrundText erklärt, warum Drehen grau ist (Menü Ebene, ADR-0026 Nachtrag 8); leer, wenn es geht oder eine
// Erklärung nichts hilft (Zug, Speichern).
func drehGrundText(g canvas.DrehGrund) string {
	switch g {
	case canvas.DrehGrundNichts:
		return i18n.T("Select an object to rotate it.")
	case canvas.DrehGrundArt:
		return i18n.T("Magnifiers and spotlights cannot be rotated.")
	case canvas.DrehGrundGesperrt:
		return i18n.T("The layer is locked or hidden.")
	}
	return ""
}

// --- Zeichnen ---

// zeichneGedreht zeichnet das gedrehte Objekt o (dr nicht null) aus denselben gedrehten Teilen wie der Renderer
// (render/drehung.go); false für Arten, die hier nicht drehen (sie zeichnet zeichneObjekt).
func (e *editor) zeichneGedreht(gtx layout.Context, o document.Objekt, dr document.Drehung,
	an func(document.Punkt) f32.Point, vorschau bool) bool {
	switch v := o.(type) {
	case document.Kasten:
		if v.Aussen {
			return false
		}
		e.kastenGedreht(gtx, v, dr, an, vorschau)
	case document.Text:
		e.textGedreht(gtx, v, dr, an, vorschau)
	case document.Stempel:
		var grund, zeichen [][]document.Punkt
		for _, t := range document.StempelTeile(v) {
			if t.Grund {
				grund = append(grund, t.Punkte)
			} else {
				zeichen = append(zeichen, t.Punkte)
			}
		}
		e.fuelleGedreht(gtx, grund, dr, v.Grund, an, vorschau, true)
		e.fuelleGedreht(gtx, zeichen, dr, v.Farbe, an, vorschau, true)
	default:
		return false
	}
	return true
}

// nummerZiffernGedreht zeichnet die Ziffern der gedrehten Nummer v aus denselben Glyphenumrissen wie der Renderer
// (render.NummerZiffern), weiß; den Kreis zeichnet zeichneObjekt wie ungedreht.
func (e *editor) nummerZiffernGedreht(gtx layout.Context, v document.Nummer, dr document.Drehung,
	an func(document.Punkt) f32.Point, vorschau bool) {
	face := e.satz.face(render.NummerSchrift(), v.Radius*1.2)
	if face == nil {
		return
	}
	weiss := color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	e.fuelleGedreht(gtx, render.NummerZiffern(face, document.Lokal(v).(document.Nummer)), dr, weiss, an, vorschau, true)
}

// fuelleGedreht füllt die Vielecke teile (ungedreht, Original) gedreht mit dr in farbe, je sichtbarem Bereich ihrer
// Hülle und darauf beschnitten (jeStueck). gerichtet behält die Richtung der Vielecke (Glyphen mit Löchern, Gio füllt
// nach der Windungszahl), sonst laufen alle gleich herum (fuelleTeile).
func (e *editor) fuelleGedreht(gtx layout.Context, teile [][]document.Punkt, dr document.Drehung, farbe color.NRGBA,
	an func(document.Punkt) f32.Point, vorschau, gerichtet bool) {
	if farbe.A == 0 {
		return
	}
	g := dr.Vielecke(teile)
	h, ok := huelleVon(g)
	if !ok {
		return
	}
	e.jeStueck(gtx, h, 1, an, vorschau, func(abb func(document.Punkt) f32.Point) {
		if gerichtet {
			fuelleGerichtet(gtx, g, farbe, abb)
		} else {
			fuelleTeile(gtx, g, farbe, abb)
		}
	})
}

// huelleVon ist das achsparallele Rechteck um alle Punkte; false ohne Punkte.
func huelleVon(teile [][]document.Punkt) (document.Rechteck, bool) {
	var h document.Rechteck
	da := false
	for _, t := range teile {
		for _, p := range t {
			if !da {
				h, da = document.Rechteck{Min: p, Max: p}, true
				continue
			}
			h = h.Vereint(document.Rechteck{Min: p, Max: p})
		}
	}
	return h, da
}

// fuelleGerichtet füllt die Vielecke teile als einen Pfad in ihrer eigenen Richtung (nonzero): Löcher von Glyphen
// laufen gegen den Umriss und bleiben leer.
func fuelleGerichtet(gtx layout.Context, teile [][]document.Punkt, farbe color.NRGBA, abb func(document.Punkt) f32.Point) {
	var pfad clip.Path
	pfad.Begin(gtx.Ops)
	for _, t := range teile {
		if len(t) < 3 {
			continue
		}
		pfad.MoveTo(abb(t[0]))
		for _, q := range t[1:] {
			pfad.LineTo(abb(q))
		}
		pfad.Close()
	}
	paint.FillShape(gtx.Ops, farbe, clip.Outline{Path: pfad.End()}.Op())
}

// kastenGedreht zeichnet den gedrehten Kasten oder die gedrehte Ellipse v wie render.kastenGedreht: Füllung und Strich
// aus den ungedrehten Teilen, jeder Punkt gedreht.
func (e *editor) kastenGedreht(gtx layout.Context, v document.Kasten, dr document.Drehung,
	an func(document.Punkt) f32.Point, vorschau bool) {
	b := document.R(v.Bereich.Min, v.Bereich.Max)
	strich := v.Strich.Breite > 0 && v.Strich.Farbe.A > 0
	var flaeche [][]document.Punkt
	var striche [][]document.Punkt
	switch {
	case v.Ellipse():
		if !vorschau && !document.EllipseSichtbar(v, e.s.D.LeinwandFlaeche()) {
			return // berührt das Bild nicht: nicht abtasten (F-1023, wie der Renderer)
		}
		flaeche = [][]document.Punkt{document.EllipsenUmriss(b)}
		if strich {
			striche = render.ZerlegeEllipse(b, v.Strich).Teile
		}
	case document.WirksamerEckradius(v.Eckradius, b.Breite(), b.Hoehe()) > 0:
		flaeche = [][]document.Punkt{document.RundesRechteck(b, v.Eckradius)}
		if strich {
			if v.Strich.Art != document.StrichVoll {
				striche = render.ZerlegeRundenRahmen(b, v.Eckradius, v.Strich).Teile
			} else {
				striche = document.NeuerKastenStrich(b, v.Eckradius, v.Strich.Breite/2).Teile
			}
		}
	default:
		flaeche = [][]document.Punkt{{b.Min, document.Pt(b.Max.X, b.Min.Y), b.Max, document.Pt(b.Min.X, b.Max.Y)}}
		if strich {
			striche = render.RahmenTeile(b, v.Strich)
		}
	}
	e.fuelleGedreht(gtx, flaeche, dr, v.Fuellung, an, vorschau, false)
	if strich {
		e.fuelleGedreht(gtx, striche, dr, v.Strich.Farbe, an, vorschau, false)
	}
}

// textGedreht zeichnet den gedrehten Text oder die gedrehte Sprechblase v wie der Renderer (render.go, Fall Text, und
// render.textGedreht): Dreieck, Körper, Schild und Kreise der Gedankenblase rechnet document im ungedrehten Rahmen, die
// Glyphen kommen aus denselben Umrissen (render.GlyphUmrisse).
func (e *editor) textGedreht(gtx layout.Context, v document.Text, dr document.Drehung,
	an func(document.Punkt) f32.Point, vorschau bool) {
	nurSpitze := !vorschau && e.s.D.NurSpitzeSichtbar(v)
	if sa, sp, sb, ok := v.Spitzendreieck(); ok {
		umriss := document.Sprechblase(v)
		if nurSpitze || v.Hintergrund.A == 0 {
			umriss = []document.Punkt{sa, sp, sb}
		}
		if v.Hintergrund.A > 0 {
			e.fuelleGedreht(gtx, [][]document.Punkt{umriss}, dr, v.Hintergrund, an, vorschau, false)
		} else {
			e.schenkelGedreht(gtx, dr.Vieleck(umriss), false, v, an, vorschau)
		}
	} else if v.Hintergrund.A > 0 && !nurSpitze && v.Spitze != nil && v.Blasenform != document.BlaseEckig {
		e.fuelleGedreht(gtx, [][]document.Punkt{document.Blasenkoerper(v)}, dr, v.Hintergrund, an, vorschau, false)
	} else if v.Hintergrund.A > 0 && !nurSpitze {
		g := document.Lokal(v).Grenzen()
		e.fuelleGedreht(gtx, [][]document.Punkt{{g.Min, document.Pt(g.Max.X, g.Min.Y), g.Max, document.Pt(g.Min.X, g.Max.Y)}},
			dr, v.Hintergrund, an, vorschau, false)
	}
	_, kreise := v.Gedankenkreise()
	for _, u := range kreise {
		if v.Hintergrund.A > 0 {
			e.fuelleGedreht(gtx, [][]document.Punkt{u}, dr, v.Hintergrund, an, vorschau, false)
		} else {
			e.schenkelGedreht(gtx, dr.Vieleck(u), true, v, an, vorschau)
		}
	}
	if nurSpitze {
		return
	}
	l := document.Lokal(v).(document.Text)
	sch := v.Schriftdatei()
	face := e.satz.face(sch, v.Schriftgrad)
	if face != nil {
		for _, zeile := range l.Zeilen() {
			if zeile.Text == "" {
				continue
			}
			k := glyphZeile{f: sch.Font, text: zeile.Text, x: zeile.X, y: zeile.Grundlinie, grad: v.Schriftgrad}
			polys, ok := e.drehL.merk[k]
			if !ok {
				if e.drehL.merk == nil || len(e.drehL.merk) >= glyphMerkGrenze {
					e.drehL.merk = map[glyphZeile][][]document.Punkt{}
				}
				polys = render.GlyphUmrisse(face, sch, zeile.Text, zeile.X, zeile.Grundlinie, v.Schriftgrad)
				e.drehL.merk[k] = polys
			}
			e.fuelleGedreht(gtx, polys, dr, v.Farbe, an, vorschau, true)
		}
	}
	for _, st := range l.Striche() { // Unter- und Durchstrich als Rechtecke in der Textfarbe, gedreht
		e.fuelleGedreht(gtx, [][]document.Punkt{{st.Min, document.Pt(st.Max.X, st.Min.Y), st.Max, document.Pt(st.Min.X, st.Max.Y)}},
			dr, v.Farbe, an, vorschau, false)
	}
}

// schenkelGedreht zieht die schon gedrehten Punkte pts als Linie in der Schriftfarbe mit der Breite der Schenkel
// (Sprechblase ohne Füllung), zu: geschlossen (Kreise der Gedankenblase).
func (e *editor) schenkelGedreht(gtx layout.Context, pts []document.Punkt, zu bool, v document.Text,
	an func(document.Punkt) f32.Point, vorschau bool) {
	h, ok := huelleVon([][]document.Punkt{pts})
	if !ok {
		return
	}
	e.jeStueck(gtx, h, v.SchenkelBreite()/2+1, an, vorschau, func(abb func(document.Punkt) f32.Point) {
		var pfad clip.Path
		pfad.Begin(gtx.Ops)
		for i, p := range pts {
			if i == 0 {
				pfad.MoveTo(abb(p))
			} else {
				pfad.LineTo(abb(p))
			}
		}
		if zu {
			pfad.Close()
		}
		paint.FillShape(gtx.Ops, v.Farbe, clip.Stroke{Path: pfad.End(), Width: float32(v.SchenkelBreite())}.Op())
	})
}

// --- Auswahl, Drehgriff, Zeiger ---

// zeichneUmriss zieht den geschlossenen Linienzug pts (Fensterpunkte) als Auswahlrahmen: dunkle Kontur, darauf die
// grüne Linie (wie auswahlLinie).
func zeichneUmriss(gtx layout.Context, pts []document.Punkt) {
	umrissLinie(gtx, pts, gtx.Dp(1)*3, farbeAuswahlKontur)
	umrissLinie(gtx, pts, gtx.Dp(1), farbeAuswahl)
}

// umrissLinie zieht den geschlossenen Linienzug pts (Fensterpunkte) in farbe mit der Breite breite (Pixel).
func umrissLinie(gtx layout.Context, pts []document.Punkt, breite int, farbe color.NRGBA) {
	var pfad clip.Path
	pfad.Begin(gtx.Ops)
	for i, p := range pts {
		q := f32.Pt(float32(p.X), float32(p.Y))
		if i == 0 {
			pfad.MoveTo(q)
		} else {
			pfad.LineTo(q)
		}
	}
	pfad.Close()
	paint.FillShape(gtx.Ops, farbe, clip.Stroke{Path: pfad.End(), Width: float32(breite)}.Op())
}

// gedrehteEcken liefert die Ecken des gedrehten Auswahlrahmens von o in Fensterpunkten, jede um rand nach außen; false,
// wenn o nicht gedreht ist. Ein gedrehter Text in der Eingabe steht gedreht wie gezeichnet (ADR-0062 Nachtrag 6).
func (e *editor) gedrehteEcken(o document.Objekt, rand float64) ([]document.Punkt, bool) {
	ecken, ok := canvas.AuswahlUmriss(o)
	if !ok {
		return nil, false
	}
	return e.eckenNachAussen(ecken, rand), true
}

// eckenNachAussen bildet die Ecken eines (gedrehten) Vierecks im Original ins Fenster ab, jede um rand nach außen.
func (e *editor) eckenNachAussen(ecken []document.Punkt, rand float64) []document.Punkt {
	fe := func(p document.Punkt) document.Punkt { return e.s.Abb.ZuFenster(e.s.D.ZuAnsicht(p)) }
	pts := make([]document.Punkt, len(ecken))
	for i, p := range ecken {
		q := fe(p)
		// Die Ecke um rand nach außen, entlang beider Kanten: so steht der Rahmen wie ungedreht rand vom Objekt ab.
		a, b := fe(ecken[(i+len(ecken)-1)%len(ecken)]), fe(ecken[(i+1)%len(ecken)])
		pts[i] = q.Plus(einheit(q.Minus(a)).Plus(einheit(q.Minus(b))).Mal(rand))
	}
	return pts
}

// zeichneRahmenMehrerer zeichnet den gemeinsamen Rahmen mehrerer gewählter, an dem ihr Drehgriff steht (im Zug am
// Drehgriff gedreht), 4 dp außen um die Rahmen der einzelnen (ADR-0062 Nachtrag 6).
func (e *editor) zeichneRahmenMehrerer(gtx layout.Context) {
	if ecken, ok := e.s.RahmenMehrerer(); ok {
		umrissLinie(gtx, e.eckenNachAussen(ecken, float64(gtx.Dp(4))), gtx.Dp(1), farbeAuswahl)
	}
}

// gedrehterRahmen zeichnet den Auswahlrahmen des gedrehten Objekts o (true) im Abstand von 2 dp; false, wenn o nicht
// gedreht ist (gedrehteEcken).
func (e *editor) gedrehterRahmen(gtx layout.Context, o document.Objekt) bool {
	pts, ok := e.gedrehteEcken(o, float64(gtx.Dp(2)))
	if ok {
		zeichneUmriss(gtx, pts)
	}
	return ok
}

// einheit ist der Einheitsvektor in Richtung v (0 für den Nullvektor).
func einheit(v document.Punkt) document.Punkt {
	if l := v.Laenge(); l > 0 {
		return v.Mal(1 / l)
	}
	return document.Punkt{}
}

// zeichneDrehgriff zeichnet den Drehgriff mit seiner Linie, wenn die Auswahl einen hat (canvas.Sitzung.Drehgriff).
func (e *editor) zeichneDrehgriff(gtx layout.Context) {
	g, fuss, ok := e.s.Drehgriff()
	if !ok {
		return
	}
	var pfad clip.Path
	pfad.Begin(gtx.Ops)
	pfad.MoveTo(f32.Pt(float32(fuss.X), float32(fuss.Y)))
	pfad.LineTo(f32.Pt(float32(g.X), float32(g.Y)))
	paint.FillShape(gtx.Ops, farbeAuswahl, clip.Stroke{Path: pfad.End(), Width: float32(gtx.Dp(1))}.Op())
	r := gtx.Dp(6)
	m := image.Pt(int(math.Round(g.X)), int(math.Round(g.Y)))
	kreis := image.Rect(m.X-r, m.Y-r, m.X+r, m.Y+r)
	paint.FillShape(gtx.Ops, farbeText, clip.Ellipse(kreis).Op(gtx.Ops))
	paint.FillShape(gtx.Ops, farbeAuswahl, clip.Stroke{Path: clip.Ellipse(kreis).Path(gtx.Ops), Width: float32(gtx.Dp(2))}.Op())
}

// zeichneDrehzeiger zeichnet den eigenen Zeiger des Drehgriffs (Drehpfeil) am Zeiger: Gio kennt keinen Drehzeiger und
// Breeze keinen Namen dafür; der Systemzeiger ist dort ausgeblendet (systemZeiger, ADR-0062 Nachtrag 4).
func (e *editor) zeichneDrehzeiger(gtx layout.Context) {
	if e.zeigerForm != canvas.ZeigerDrehen || e.zeigerFenster == nil {
		return
	}
	p := e.zeigerFenster
	s := gtx.Dp(22)
	ecke := image.Pt(int(math.Round(p.X))-s/2, int(math.Round(p.Y))-s/2)
	for _, d := range []image.Point{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} { // dunkle Kontur, damit er auf hellem Grund steht
		zeichneSymbol(gtx, icons.DrehenRechts, ecke.Add(d.Mul(gtx.Dp(1))), s, farbeAuswahlKontur, farbeAuswahlKontur)
	}
	zeichneSymbol(gtx, icons.DrehenRechts, ecke, s, farbeText, farbeText)
}

// drehMeldung ist der Text der Fußzeile nach einem Drehen per Menü (der neue Winkel).
func drehMeldung(w float64) string { return fmt.Sprintf(i18n.T("Rotation %s°"), drehText(w)) }

// drehungAbgelehnt sagt in der Fußzeile, warum Menü, Kürzel, Feld oder Knöpfe nicht gedreht haben, wenn das Objekt
// das sichtbare Bild verlassen hätte (canvas.AblehnungSichtbar, F-1384); andere Gründe zeigt das Menü grau.
func (e *editor) drehungAbgelehnt() {
	if e.s.Abgelehnt() == canvas.AblehnungSichtbar {
		e.melde(i18n.T("Not rotated: the object would leave the visible image."), false)
	}
}

// drehungMelden nennt nach einem Drehen per Menü oder Kürzel den Winkel des Objekts in der Fußzeile; Pfeil und
// Freihand haben keinen (ihre Punkte drehen).
func (e *editor) drehungMelden() {
	if w, _, ok := e.s.DrehungWert(); ok {
		e.melde(drehMeldung(w), false)
	}
}

// SPDX-License-Identifier: GPL-3.0-or-later

package ui

// Paletten unter Hex und Deckkraft (ADR-0021 Nachtrag 29 Punkt 3, Karte #317; vorher eine Liste eigener Farbfelder,
// Nachtrag 24): die Auswahl „Palette“ mit „⋯“ daneben und darunter eine Reihe ihrer Farben. Ein Klick setzt die Farbe;
// an eigenen Paletten nimmt „+“ die aktuelle Farbe auf, Entf entfernt ein Feld, Rechtsklick zeigt Ersetzen, Verschieben
// und Entfernen. Gespeichert in colors.ini (settings.AenderePaletten); eingebaute Paletten stehen in canvas.

import (
	"fmt"
	"image"
	"image/color"
	"slices"
	"strings"

	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/widget"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/settings"
)

// Nähte für Tests (TestMain setzt XDG_CONFIG_HOME, Tests können sie ersetzen).
var (
	ladePaletten    = settings.LadePaletten
	aenderePaletten = settings.AenderePaletten
)

// Maße der Farbfelder in dp.
const (
	farbfeldDp          = 20
	farbfeldAbstDp      = 6
	farbfelderAbstandDp = 8  // zwischen Hex/Deckkraft und der Zeile „Palette“
	paletteZeileDp      = 28 // Höhe der Zeile „Palette“
	paletteReiheAbstDp  = 8  // zwischen der Zeile „Palette“ und den Farben
)

// farbfeldLeiste ist der Zustand der Paletten; die Rahmen halten die Lage beim letzten Zeichnen (Inhaltskoordinaten).
type farbfeldLeiste struct {
	datei      settings.Farbdatei // Stand von colors.ini, nur gültig mit geladen
	geladen    bool
	knoepfe    [settings.MaxPalettenFarben]widget.Clickable
	rechts     [settings.MaxPalettenFarben]bool // Ziele der Rechtsklicks (nur die Adresse zählt)
	plus       widget.Clickable
	rahmen     [settings.MaxPalettenFarben]image.Rectangle
	plusRahmen image.Rectangle
	feld       widget.Clickable // Auswahl der Palette
	feldRahmen image.Rectangle
	mehr       widget.Clickable // „⋯“: Verwaltung der Paletten
	mehrRahmen image.Rectangle
	hinweis    string // Text der Statuszeile zum Feld mit Fokus oder Zeiger
	// gezeigt sind die Farben der Felder beim letzten Zeichnen: Ein Klick gilt der Farbe, die an seiner Stelle stand,
	// auch wenn Entf (tasten läuft vor der Leiste) im selben Bild ein Feld entfernt hat (F-836).
	gezeigt     []color.NRGBA
	gezeigtName string // Palette dazu, wenn eine eigene

	// Menü an einem Farbfeld (Rechtsklick): die Farbe und die Palette, für die es geöffnet wurde. zielFeld false: das
	// Menü „⋯“.
	ziel        color.NRGBA
	zielPalette string
	zielFeld    bool
	zielRahmen  image.Rectangle

	// Umbenennen: Name der eigenen Palette, deren Name im Feld steht ("" kein Feld); Fokus wie beim Namen einer Ebene.
	name           eingabe
	umbenennen     string
	nameFokus      bool
	nameHatteFokus bool

	// Bereich „Erweitert“ (ADR-0021 Nachtrag 29 Punkt 5): Kopf zum Auf- und Zuklappen, gut sichtbare Farben und die
	// Farben aus dem Bild als schnelle Reihen.
	erwKopf    widget.Clickable
	erwRahmen  image.Rectangle // Kopf beim letzten Zeichnen
	erwUnten   int             // Unterkante des Bereichs beim letzten Zeichnen (Tests)
	sichtbar   [3]widget.Clickable
	sichtRahm  [3]image.Rectangle
	bildKn     [canvas.BildFarbenGrenze]widget.Clickable
	bildRahmen [canvas.BildFarbenGrenze]image.Rectangle
}

func (f *farbfeldLeiste) alle() []*widget.Clickable {
	a := []*widget.Clickable{}
	if f.umbenennen == "" {
		a = append(a, &f.feld)
	}
	a = append(a, &f.mehr)
	for i := range f.rahmen {
		if !f.rahmen[i].Empty() {
			a = append(a, &f.knoepfe[i])
		}
	}
	a = append(a, &f.plus, &f.erwKopf)
	for i := range f.sichtRahm {
		if !f.sichtRahm[i].Empty() {
			a = append(a, &f.sichtbar[i])
		}
	}
	for i := range f.bildRahmen {
		if !f.bildRahmen[i].Empty() {
			a = append(a, &f.bildKn[i])
		}
	}
	return a
}

// eigeneBasis ist der Name, unter dem Paletten aus dem alten Format und neue Kopien heißen.
func eigeneBasis() string { return i18n.TK("palette", "Custom") }

// farbfelderLaden liest colors.ini beim Öffnen des Editors; Warnungen gehen auf die Fehlerausgabe wie bei styles.ini.
func (e *editor) farbfelderLaden() {
	f, _, warn := ladePaletten(eigeneBasis())
	for _, w := range warn {
		fmt.Fprintln(fehlerAusgabe, w)
	}
	e.seite.ff.datei, e.seite.ff.geladen = f, true
}

// paletteWahl ist die gezeigte Palette: der Schlüssel einer eingebauten (auch canvas.PaletteBild) oder, mit eigen ≥ 0,
// die Stelle einer eigenen. Fehlt die gemerkte, gilt Standard.
func (f *farbfeldLeiste) paletteWahl() (schluessel string, eigen int) {
	g := f.datei.Gewaehlt
	if n, ok := strings.CutPrefix(g, settings.GewaehltEigen); ok {
		if i := f.datei.Index(n); i >= 0 {
			return "", i
		}
	}
	if k, ok := strings.CutPrefix(g, settings.GewaehltEingebaut); ok {
		if _, gibt := canvas.EingebautePaletteVon(k); gibt || k == canvas.PaletteBild {
			return k, -1
		}
	}
	return canvas.PaletteStandard, -1
}

// eigenePalette ist der Name der gezeigten Palette, wenn sie eine eigene ist.
func (f *farbfeldLeiste) eigenePalette() (string, bool) {
	if _, i := f.paletteWahl(); i >= 0 {
		return f.datei.Paletten[i].Name, true
	}
	return "", false
}

// paletteFarben sind die Farben der gezeigten Palette.
func (e *editor) paletteFarben() []color.NRGBA {
	k, i := e.seite.ff.paletteWahl()
	switch {
	case i >= 0:
		return e.seite.ff.datei.Paletten[i].Farben
	case k == canvas.PaletteBild:
		return e.s.BildFarben()
	}
	p, _ := canvas.EingebautePaletteVon(k)
	return p.Farben
}

// eingebauteName ist der Name einer eingebauten Palette.
func eingebauteName(schluessel string) string {
	switch schluessel {
	case canvas.PaletteKontrastreich:
		return i18n.TK("palette", "High contrast")
	case canvas.PaletteGedeckt:
		return i18n.TK("palette", "Muted")
	case canvas.PalettePastell:
		return i18n.TK("palette", "Pastel")
	case canvas.PaletteGraustufen:
		return i18n.TK("palette", "Grayscale")
	case canvas.PaletteBild:
		return i18n.TK("palette", "From image")
	}
	return i18n.TK("palette", "Standard")
}

// paletteName ist der Name der gezeigten Palette.
func (f *farbfeldLeiste) paletteName() string {
	k, i := f.paletteWahl()
	if i >= 0 {
		return f.datei.Paletten[i].Name
	}
	return eingebauteName(k)
}

// farbfelderAendern ändert colors.ini um genau die eigene Änderung (unter einer Sperre neu gelesen, damit ein zweites
// Fenster nichts verliert). aend meldet, ob sich auf dem frisch gelesenen Stand etwas änderte; sonst (ein zweites
// Fenster hat die Palette umbenannt, gelöscht oder den Namen vergeben) sagt die Statuszeile es und die Änderung gilt
// als gescheitert (Kritik #317 K-4). Danach gilt der Stand der Datei — bis auf Wahl und „Erweitert“ dieses Fensters:
// Die übernimmt es nur, wenn die eigene Änderung sie betraf (K-5); ein zweites Fenster wählt nicht für dieses.
func (e *editor) farbfelderAendern(erfolg string, aend func(settings.Farbdatei) (settings.Farbdatei, bool)) bool {
	f := &e.seite.ff
	lokalG, lokalE := f.datei.Gewaehlt, f.datei.Erweitert
	geaendert, wahlNeu, erwNeu := false, false, false
	neu, err := aenderePaletten(eigeneBasis(), func(alt settings.Farbdatei, _ bool) settings.Farbdatei {
		n, ok := aend(alt)
		if !ok {
			return alt
		}
		geaendert, wahlNeu, erwNeu = true, n.Gewaehlt != alt.Gewaehlt, n.Erweitert != alt.Erweitert
		return n
	})
	if err != nil {
		e.melde(fmt.Sprintf(i18n.T("Could not save the color palettes: %v"), fehlerGrund(err)), true)
		return false
	}
	if !wahlNeu {
		neu.Gewaehlt = lokalG
	}
	if !erwNeu {
		neu.Erweitert = lokalE
	}
	f.datei, f.geladen = neu, true
	if !geaendert {
		e.melde(i18n.T("The palettes were changed in another window; nothing was changed."), true)
		return false
	}
	if erfolg != "" {
		e.melde(erfolg, false)
	}
	return true
}

// paletteWaehlen zeigt die Palette g („builtin:…“ oder „own:…“) und merkt sie in colors.ini.
func (e *editor) paletteWaehlen(g string) {
	e.seite.ff.datei.Gewaehlt = g // sofort, auch wenn das Merken scheitert
	e.farbfelderAendern("", func(alt settings.Farbdatei) (settings.Farbdatei, bool) {
		alt.Gewaehlt = g
		return alt, true
	})
}

// paletteListe sind die Einträge der Auswahl (listePalette): eingebaute, „Aus dem Bild“, dann die eigenen.
func (e *editor) paletteListe() []menueEintrag {
	f := &e.seite.ff
	k, i := f.paletteWahl()
	var en []menueEintrag
	waehle := func(g string) func(layout.Context) { return func(layout.Context) { e.paletteWaehlen(g) } }
	for _, p := range canvas.EingebautePaletten {
		en = append(en, menueEintrag{text: eingebauteName(p.Schluessel), an: true, aktiv: i < 0 && k == p.Schluessel,
			tu: waehle(settings.GewaehltEingebaut + p.Schluessel)})
	}
	en = append(en, menueEintrag{text: eingebauteName(canvas.PaletteBild), an: true, aktiv: i < 0 && k == canvas.PaletteBild,
		tu: waehle(settings.GewaehltEingebaut + canvas.PaletteBild)})
	for j, p := range f.datei.Paletten {
		en = append(en, menueEintrag{text: p.Name, an: true, aktiv: j == i, gruppe: j == 0,
			tu: waehle(settings.GewaehltEigen + p.Name)})
	}
	return en
}

// eingebautGrau ist die Erklärung der grauen Bearbeiten-Einträge an einer eingebauten Palette.
func eingebautGrau() string {
	return i18n.T("Built-in palette – “Save as new palette” makes a copy you can change.")
}

// palettenMenue sind die Einträge des Menüs „⋯“ bzw. des Rechtsklicks an einem Farbfeld (listePalettenMenue).
func (e *editor) palettenMenue() []menueEintrag {
	f := &e.seite.ff
	name, eigen := f.eigenePalette()
	grau := ""
	if !eigen {
		grau = eingebautGrau()
	}
	if f.zielFeld {
		c, p := f.ziel, f.zielPalette
		farben := e.paletteFarben()
		j := -1
		for i, x := range farben {
			if x == c {
				j = i
			}
		}
		an := eigen && p == name && j >= 0
		aktuell := e.s.AktuelleFarbe()
		ersetzenGrau := grau
		if ersetzenGrau == "" && aktuell.A == 0 {
			ersetzenGrau = i18n.T("A fully transparent color cannot be a swatch.")
		}
		aendere := func(erfolg string, a func(settings.Farbdatei) (settings.Farbdatei, bool)) func(layout.Context) {
			return func(layout.Context) { e.farbfelderAendern(erfolg, a) }
		}
		return []menueEintrag{
			{text: i18n.T("Replace with current color"), an: an && aktuell.A > 0 && aktuell != c, erklaerung: ersetzenGrau,
				tu: aendere(i18n.T("Color swatch replaced"), func(d settings.Farbdatei) (settings.Farbdatei, bool) {
					return d.FarbeErsetzt(p, c, aktuell)
				})},
			{text: i18n.T("Move left"), an: an && j > 0, erklaerung: grau,
				tu: aendere("", func(d settings.Farbdatei) (settings.Farbdatei, bool) { return d.FarbeVerschoben(p, c, -1) })},
			{text: i18n.T("Move right"), an: an && j < len(farben)-1, erklaerung: grau,
				tu: aendere("", func(d settings.Farbdatei) (settings.Farbdatei, bool) { return d.FarbeVerschoben(p, c, 1) })},
			{text: i18n.T("Remove"), an: an, erklaerung: grau, gruppe: true,
				tu: aendere(i18n.T("Color swatch removed"), func(d settings.Farbdatei) (settings.Farbdatei, bool) {
					return d.FarbeEntfernt(p, c)
				})},
		}
	}
	voll := ""
	if len(f.datei.Paletten) >= settings.MaxPaletten {
		voll = fmt.Sprintf(i18n.T("At most %d palettes. Delete one first."), settings.MaxPaletten)
	}
	return []menueEintrag{
		{text: i18n.T("Save as new palette…"), an: voll == "", erklaerung: voll, tu: func(layout.Context) {
			e.paletteNeu(f.paletteName(), e.paletteFarben())
		}},
		{text: i18n.T("New empty palette…"), an: voll == "", erklaerung: voll, tu: func(layout.Context) {
			e.paletteNeu(i18n.TK("palette", "Palette"), nil)
		}},
		{text: i18n.T("Rename…"), an: eigen, erklaerung: grau, gruppe: true, tu: func(layout.Context) {
			e.paletteUmbenennenBeginnen(name)
		}},
		{text: i18n.T("Delete"), an: eigen, erklaerung: grau, tu: func(layout.Context) {
			e.farbfelderAendern(fmt.Sprintf(i18n.T("Palette “%s” deleted"), name), func(d settings.Farbdatei) (settings.Farbdatei, bool) {
				return d.Geloescht(name)
			})
		}},
	}
}

// paletteNeu legt eine eigene Palette mit farben an, wählt sie und öffnet ihr Namensfeld.
func (e *editor) paletteNeu(basis string, farben []color.NRGBA) {
	var name string
	ok := e.farbfelderAendern("", func(d settings.Farbdatei) (settings.Farbdatei, bool) {
		n, nm, gut := d.PaletteNeu(basis, farben)
		name = nm
		return n, gut
	})
	if ok && name != "" {
		e.melde(fmt.Sprintf(i18n.T("Palette “%s” created. Type a name, Enter keeps it."), name), false)
		e.paletteUmbenennenBeginnen(name)
	}
}

// paletteUmbenennenBeginnen ersetzt die Auswahl durch ein Namensfeld für die eigene Palette name.
func (e *editor) paletteUmbenennenBeginnen(name string) {
	f := &e.seite.ff
	if f.datei.Index(name) < 0 || !e.seiteAn() {
		return
	}
	e.seiteZu = false
	f.umbenennen, f.nameFokus, f.nameHatteFokus = name, true, false
	f.name.neu, f.name.text, f.name.fehler = true, "", false
}

// paletteUmbenennenEnde schließt das Namensfeld der Palette.
func (f *farbfeldLeiste) umbenennenEnde() {
	f.umbenennen, f.nameFokus, f.nameHatteFokus = "", false, false
}

// paletteNameUebernehmen übernimmt den getippten Namen; gleicher Name gilt als übernommen.
func (e *editor) paletteNameUebernehmen(text string) bool {
	f := &e.seite.ff
	alt := f.umbenennen
	neu, ok := settings.PalettenName(text)
	if !ok || alt == "" {
		return false
	}
	if neu == alt {
		return true
	}
	if f.datei.Index(neu) >= 0 {
		e.melde(fmt.Sprintf(i18n.T("A palette named “%s” already exists."), neu), true)
		return false
	}
	if !e.farbfelderAendern("", func(d settings.Farbdatei) (settings.Farbdatei, bool) { return d.Umbenannt(alt, neu) }) {
		return false
	}
	if f.datei.Gewaehlt == settings.GewaehltEigen+alt { // die Wahl dieses Fensters folgt dem Namen (K-5)
		f.datei.Gewaehlt = settings.GewaehltEigen + neu
	}
	return true
}

// farbfelderAuswerten verarbeitet Klicks, Rechtsklicks, „+“, Auswahl und „⋯“ (aus seiteAuswerten).
func (e *editor) farbfelderAuswerten(gtx layout.Context) {
	f := &e.seite.ff
	name, eigen := f.eigenePalette()
	// Klicks gelten den Farben, wie sie beim letzten Zeichnen standen (gezeigt): Entf läuft in tasten vor der Leiste und
	// kann im selben Bild ein Feld entfernt haben; sonst träfe ein Klick den nachgerückten Nachbarn (F-836).
	for j := 0; j < min(len(f.gezeigt), len(f.knoepfe)); j++ {
		if f.knoepfe[j].Clicked(gtx) && e.seiteAn() {
			e.s.SetzeFarbe(f.gezeigt[j])
		}
		for {
			ev, ok := gtx.Event(pointer.Filter{Target: &f.rechts[j], Kinds: pointer.Press})
			if !ok {
				break
			}
			if pe, ok := ev.(pointer.Event); ok && pe.Buttons == pointer.ButtonSecondary && e.seiteAn() {
				f.ziel, f.zielPalette, f.zielFeld, f.zielRahmen = f.gezeigt[j], f.gezeigtName, true, f.rahmen[j]
				gtx.Execute(key.FocusCmd{Tag: &f.knoepfe[j]})
				e.menueOeffne(listePalettenMenue, false)
			}
		}
	}
	if f.plus.Clicked(gtx) && e.seiteAn() && eigen && e.kannFarbfeldHinzu() {
		c := e.s.AktuelleFarbe()
		e.farbfelderAendern(i18n.T("Color swatch added"), func(d settings.Farbdatei) (settings.Farbdatei, bool) {
			return d.FarbeHinzu(name, c)
		})
	}
	if f.feld.Clicked(gtx) && e.seiteAn() {
		e.paletteListeOeffnen(false)
	}
	if f.mehr.Clicked(gtx) && e.seiteAn() {
		e.palettenMenueOeffnen(false)
	}
	if f.erwKopf.Clicked(gtx) && e.seiteAn() {
		zu := !f.datei.Erweitert
		f.datei.Erweitert = zu // sofort, auch wenn das Merken scheitert
		e.farbfelderAendern("", func(d settings.Farbdatei) (settings.Farbdatei, bool) {
			d.Erweitert = zu
			return d, true
		})
	}
	if !f.datei.Erweitert {
		return
	}
	sicht := e.s.SichtbareFarben()
	for i := range f.sichtbar {
		if f.sichtbar[i].Clicked(gtx) && e.seiteAn() && i < len(sicht) {
			e.s.SetzeFarbe(sicht[i])
		}
	}
	bild := e.s.BildFarben()
	for i := range f.bildKn {
		if f.bildKn[i].Clicked(gtx) && e.seiteAn() && i < len(bild) {
			e.s.SetzeFarbe(bild[i])
		}
	}
}

// Maße des Bereichs „Erweitert“ in dp.
const (
	erwAbstDp  = 8 // über dem Kopf
	erwKopfDp  = 18
	erwTitelDp = 18 // Überschrift einer Reihe
	erwReiheDp = 6  // Abstand zwischen zwei Reihen
)

// sichtbarNamen sind die Namen der gut sichtbaren Farben (Reihenfolge von canvas.Sitzung.SichtbareFarben).
func sichtbarNamen() [3]string {
	return [3]string{i18n.TK("visible color", "Contrasting color"), i18n.TK("visible color", "Light"),
		i18n.TK("visible color", "Dark")}
}

// zeichneErweitert zeichnet ab y den Kopf „Erweitert“ und, aufgeklappt, „Gut sichtbar hier“ und „Aus dem Bild“ als
// Reihen (ADR-0021 Nachtrag 29 Punkt 5); liefert das neue y.
func (e *editor) zeichneErweitert(gtx layout.Context, x, y, breite int) int {
	f := &e.seite.ff
	f.sichtRahm, f.bildRahmen = [3]image.Rectangle{}, [canvas.BildFarbenGrenze]image.Rectangle{}
	y += gtx.Dp(erwAbstDp)
	h := gtx.Dp(erwKopfDp)
	f.erwRahmen = image.Rect(x, y, x+breite, y+h)
	e.abschnittKopf(gtx, &f.erwKopf, i18n.T("Advanced"), !f.datei.Erweitert, x, y, breite)
	if f.erwKopf.Hovered() || gtx.Focused(&f.erwKopf) {
		f.hinweis = i18n.T("More ways to pick a color: contrasting colors and colors from the image")
	}
	y += h
	if !f.datei.Erweitert {
		f.erwUnten = y
		return y
	}
	q, abst := gtx.Dp(farbfeldDp), gtx.Dp(farbfeldAbstDp)
	aktuell := e.s.AktuelleFarbe()
	reihe := func(titel string, farben []color.NRGBA, kn []widget.Clickable, rahmen []image.Rectangle, name func(int, color.NRGBA) string) {
		y += gtx.Dp(erwReiheDp)
		e.seiteText(gtx, titel, 12, farbeNebentext, image.Pt(x, y), breite, 1)
		y += gtx.Dp(erwTitelDp)
		if len(farben) == 0 {
			e.seiteText(gtx, i18n.T("No colors"), 12, farbeNebentext, image.Pt(x, y+gtx.Dp(2)), breite, 1)
		}
		for i, c := range farben {
			if i >= len(kn) {
				break
			}
			r := image.Rect(x+i*(q+abst), y, x+i*(q+abst)+q, y+q)
			rahmen[i] = r
			e.farbFeld(gtx, c, r, c == aktuell, kn[i].Hovered())
			e.knopfAn(gtx, &kn[i], r)
			if kn[i].Hovered() || gtx.Focused(&kn[i]) {
				f.hinweis = name(i, c)
			}
		}
		y += q
	}
	namen := sichtbarNamen()
	reihe(i18n.T("Clearly visible here"), e.s.SichtbareFarben(), f.sichtbar[:], f.sichtRahm[:], func(i int, c color.NRGBA) string {
		return fmt.Sprintf(i18n.T("%s %s: stands out against the image under the selection"), namen[i], canvas.HexText(c))
	})
	reihe(eingebauteName(canvas.PaletteBild), e.s.BildFarben(), f.bildKn[:], f.bildRahmen[:], func(_ int, c color.NRGBA) string {
		return fmt.Sprintf(i18n.T("Color %s from the image"), canvas.HexText(c))
	})
	f.erwUnten = y
	return y
}

// erweitertHoehe ist die Höhe des Bereichs „Erweitert“ in Pixeln (wie zeichneErweitert).
func (e *editor) erweitertHoehe(gtx layout.Context, _ int) int {
	h := gtx.Dp(erwAbstDp) + gtx.Dp(erwKopfDp)
	if e.seite.ff.datei.Erweitert {
		h += 2 * (gtx.Dp(erwReiheDp) + gtx.Dp(erwTitelDp) + gtx.Dp(farbfeldDp))
	}
	return h
}

// paletteListeOeffnen öffnet die Auswahl der Paletten; per Tastatur steht der Fokus auf der gezeigten.
func (e *editor) paletteListeOeffnen(perTaste bool) {
	e.menueOeffne(listePalette, perTaste)
	if !perTaste || !e.menue.offen {
		return
	}
	for i, en := range e.menueEintraege() {
		if en.aktiv {
			e.menue.cursor, e.menue.fokusNach = i, &e.menue.eintraege[i]
		}
	}
}

// palettenMenueOeffnen öffnet das Menü „⋯“.
func (e *editor) palettenMenueOeffnen(perTaste bool) {
	e.seite.ff.zielFeld = false
	e.menueOeffne(listePalettenMenue, perTaste)
}

// kannFarbfeldHinzu meldet, ob „+“ etwas täte: eine eigene Palette mit Platz, die aktuelle Farbe ist sichtbar und
// steht noch nicht darin.
func (e *editor) kannFarbfeldHinzu() bool {
	f := &e.seite.ff
	name, eigen := f.eigenePalette()
	if !eigen {
		return false
	}
	_, ok := f.datei.FarbeHinzu(name, e.s.AktuelleFarbe())
	return ok
}

// farbfeldEntferne entfernt das Feld j einer eigenen Palette (Entf). Der Fokus bleibt an der Stelle, beim letzten Feld
// rückt er auf „+“.
func (e *editor) farbfeldEntferne(gtx layout.Context, j int) {
	f := &e.seite.ff
	name, eigen := f.eigenePalette()
	farben := e.paletteFarben()
	if !eigen || j < 0 || j >= len(farben) {
		return
	}
	weg := farben[j]
	if gtx.Focused(&f.knoepfe[j]) && j == len(farben)-1 {
		gtx.Execute(key.FocusCmd{Tag: &f.plus})
	}
	e.farbfelderAendern(i18n.T("Color swatch removed"), func(d settings.Farbdatei) (settings.Farbdatei, bool) {
		return d.FarbeEntfernt(name, weg)
	})
}

// farbfeldTaste behandelt Entf, solange ein Farbfeld einer eigenen Palette den Fokus hat; liefert, ob die Taste
// verbraucht ist. Entf gehört dem Feld: sonst löschte es das gewählte Objekt.
func (e *editor) farbfeldTaste(gtx layout.Context, taste key.Event) bool {
	f := &e.seite.ff
	if taste.Name != key.NameDeleteForward || taste.Modifiers != 0 {
		return false
	}
	for j := range e.paletteFarben() {
		if j < len(f.knoepfe) && gtx.Focused(&f.knoepfe[j]) {
			if _, eigen := f.eigenePalette(); eigen {
				e.farbfeldEntferne(gtx, j)
			}
			return true
		}
	}
	// Auch an den übrigen Knöpfen des Abschnitts gehört Entf dem Abschnitt: Gehaltenes Entf rückt nach dem letzten Feld
	// auf „+“ und löschte sonst das gewählte Objekt (Kritik #317 K-2).
	for _, c := range f.alle() {
		if gtx.Focused(c) {
			return true
		}
	}
	return false
}

// zeichneFarbfelder zeichnet die Zeile „Palette“ (Auswahl oder Namensfeld, „⋯“) und darunter die Farben in Reihen
// über die Breite, bei eigenen „+“ am Ende; liefert das neue y.
func (e *editor) zeichneFarbfelder(gtx layout.Context, x, y, breite int) int {
	f := &e.seite.ff
	f.rahmen, f.plusRahmen, f.hinweis = [settings.MaxPalettenFarben]image.Rectangle{}, image.Rectangle{}, ""
	f.feldRahmen, f.mehrRahmen, f.name.rahmen = image.Rectangle{}, image.Rectangle{}, image.Rectangle{}
	h := gtx.Dp(paletteZeileDp) // der Abstand darüber (farbfelderAbstandDp) steht schon in y
	label := i18n.T("Palette")
	lb := e.feldTextBreite(gtx, label, 13) + gtx.Dp(10)
	e.seiteText(gtx, label, 13, farbeNebentext, image.Pt(x, y+gtx.Dp(5)), lb, 1)
	f.mehrRahmen = image.Rect(x+breite-h, y, x+breite, y+h)
	feld := image.Rect(x+lb, y, f.mehrRahmen.Min.X-gtx.Dp(6), y+h)
	if f.umbenennen != "" && f.datei.Index(f.umbenennen) < 0 { // die Palette verschwand (zweites Fenster)
		f.umbenennenEnde()
	}
	if f.umbenennen != "" {
		f.name.rahmen = feld
		e.zeichneEingabe(gtx, &f.name)
	} else {
		f.feldRahmen = feld
		rnd := farbeLinie
		switch {
		case e.menue.offen && e.menue.welches == listePalette:
			rnd = farbeAuswahl
		case f.feld.Hovered():
			rnd = farbeNebentext
		}
		paint.FillShape(gtx.Ops, farbeGrund, clip.Rect(feld).Op())
		paint.FillShape(gtx.Ops, rnd, clip.Stroke{Path: clip.Rect(feld).Path(), Width: float32(gtx.Dp(1))}.Op())
		tx := feld.Min.X + gtx.Dp(8)
		e.seiteText(gtx, f.paletteName(), 13, farbeText, image.Pt(tx, y+gtx.Dp(5)), feld.Max.X-tx-gtx.Dp(18), 1)
		zeichneAufklappPfeil(gtx, image.Pt(feld.Max.X-gtx.Dp(10), (feld.Min.Y+feld.Max.Y)/2), farbeNebentext)
		e.knopfAn(gtx, &f.feld, feld)
		if f.feld.Hovered() || gtx.Focused(&f.feld) {
			f.hinweis = i18n.T("Palette") + ": " + f.paletteName()
		}
	}
	e.zeichneMehrKnopf(gtx, &f.mehr, f.mehrRahmen)
	if f.mehr.Hovered() || gtx.Focused(&f.mehr) {
		f.hinweis = i18n.T("Manage palettes")
	}
	y += h + gtx.Dp(paletteReiheAbstDp)

	q, abst := gtx.Dp(farbfeldDp), gtx.Dp(farbfeldAbstDp)
	je := max(1, (breite+abst)/(q+abst))
	platz := func(i int) image.Rectangle {
		px, py := x+(i%je)*(q+abst), y+(i/je)*(q+abst)
		return image.Rect(px, py, px+q, py+q)
	}
	aktuell := e.s.AktuelleFarbe()
	// „Keine“ vorn, solange die Füllung das Ziel ist (ADR-0031 Nachtrag 13; vorher in der Zeile des Farbpaars) oder der
	// Rand eines Spotlights (ADR-0053 Nachtrag 4): weiß mit rotem Schrägstrich wie Inkscape/Photoshop, ein Klick macht
	// das Feld durchsichtig.
	vorn := 0
	if e.keineZeigen() {
		k := &e.seite
		rk, c := platz(0), &k.paar[paarKeine]
		k.paarRahmen[paarKeine] = rk
		e.farbFeld(gtx, farbeText, rk, aktuell.A == 0, c.Hovered())
		zeichneKeine(gtx, rk)
		e.knopfAn(gtx, c, rk)
		if c.Hovered() || gtx.Focused(c) {
			f.hinweis = i18n.T("No fill")
			if e.s.AktivesFeld() == canvas.FeldVordergrund {
				f.hinweis = i18n.T("No outline") // Rand des Spotlights; „Border“ ist der Rahmen der Bildeffekte (ADR-0060 Nachtrag 7 Punkt 6)
			}
		}
		vorn = 1
	}
	gname, eigen := f.eigenePalette()
	farben := e.paletteFarben()
	f.gezeigt, f.gezeigtName = slices.Clone(farben[:min(len(farben), len(f.knoepfe))]), gname
	for j, c := range farben {
		if j >= len(f.knoepfe) {
			break
		}
		r := platz(j + vorn)
		f.rahmen[j] = r
		e.farbFeld(gtx, c, r, c == aktuell, f.knoepfe[j].Hovered())
		e.knopfAn(gtx, &f.knoepfe[j], r)
		rechtsAnmelden(gtx, &f.rechts[j], r)
		if f.knoepfe[j].Hovered() || gtx.Focused(&f.knoepfe[j]) {
			f.hinweis = fmt.Sprintf(i18n.T("Color %s"), canvas.HexText(c))
			if eigen {
				f.hinweis = fmt.Sprintf(i18n.T("Color swatch %s. Right-click for more; Del removes it."), canvas.HexText(c))
				if len(farben) >= settings.MaxPalettenFarben { // ohne „+“ sagt es das Feld (Kritik #317 K-3)
					f.hinweis += " " + fmt.Sprintf(i18n.T("Palette full (%d colors)"), settings.MaxPalettenFarben)
				}
			}
		}
	}
	ende := y
	if n := len(farben) + vorn; n > 0 {
		ende = platz(n - 1).Max.Y
	}
	if !eigen {
		if len(farben) == 0 { // „Aus dem Bild“ ohne Farben (durchsichtiges Bild)
			e.seiteText(gtx, i18n.T("No colors"), 12, farbeNebentext, image.Pt(x+vorn*(q+abst), y+gtx.Dp(2)), breite, 1)
			ende = max(ende, y+q)
		}
		return e.zeichneErweitert(gtx, x, ende, breite)
	}
	if len(farben) >= settings.MaxPalettenFarben { // keine „+“ bei voller Palette (ADR-0021 Nachtrag 29 Punkt 3)
		return e.zeichneErweitert(gtx, x, ende, breite)
	}
	pr := platz(len(farben) + vorn)
	f.plusRahmen = pr
	zeichnePlus(gtx, pr, e.kannFarbfeldHinzu(), f.plus.Hovered())
	e.knopfAn(gtx, &f.plus, pr)
	if f.plus.Hovered() || gtx.Focused(&f.plus) {
		f.hinweis = e.farbfeldPlusText()
	}
	return e.zeichneErweitert(gtx, x, pr.Max.Y, breite)
}

// zeichneMehrKnopf zeichnet den Knopf „⋯“ (drei Punkte) in r und meldet ihn an.
func (e *editor) zeichneMehrKnopf(gtx layout.Context, c *widget.Clickable, r image.Rectangle) {
	rnd := farbeLinie
	switch {
	case e.menue.offen && e.menue.welches == listePalettenMenue && !e.seite.ff.zielFeld:
		rnd = farbeAuswahl
	case c.Hovered():
		rnd = farbeNebentext
	}
	paint.FillShape(gtx.Ops, farbeGrund, clip.Rect(r).Op())
	paint.FillShape(gtx.Ops, rnd, clip.Stroke{Path: clip.Rect(r).Path(), Width: float32(gtx.Dp(1))}.Op())
	d := max(2, gtx.Dp(3))
	m := image.Pt((r.Min.X+r.Max.X)/2, (r.Min.Y+r.Max.Y)/2)
	for _, dx := range []int{-2, 0, 2} {
		p := m.Add(image.Pt(dx*d*3/2, 0))
		paint.FillShape(gtx.Ops, farbeText, clip.Rect(image.Rect(p.X-d/2, p.Y-d/2, p.X-d/2+d, p.Y-d/2+d)).Op())
	}
	e.knopfAn(gtx, c, r)
}

// farbfelderHoehe ist die Höhe, die Zeile „Palette“ und Farben unter Hex und Deckkraft dem Farbwähler hinzufügen, in
// Pixeln bei der Breite breite: Die Schwelle für das Einklappen der Ebenen rechnet damit (ADR-0021 Nachtrag 24 Punkt 7).
func (e *editor) farbfelderHoehe(gtx layout.Context, breite int) int {
	q, abst := gtx.Dp(farbfeldDp), gtx.Dp(farbfeldAbstDp)
	je := max(1, (breite+abst)/(q+abst))
	n := len(e.paletteFarben())
	if e.keineZeigen() {
		n++
	}
	if name, eigen := e.seite.ff.eigenePalette(); eigen && len(e.seite.ff.datei.Paletten[e.seite.ff.datei.Index(name)].Farben) < settings.MaxPalettenFarben {
		n++
	}
	reihen := max(1, (n+je-1)/je)
	return gtx.Dp(farbfelderAbstandDp) + gtx.Dp(paletteZeileDp) + gtx.Dp(paletteReiheAbstDp) + reihen*(q+abst) - abst +
		e.erweitertHoehe(gtx, breite)
}

// keineZeigen meldet, ob vorn in den Farbfeldern „Keine“ steht: wenn die Füllung das Ziel des Farbwählers ist oder
// der Rand eines Spotlights (canvas.Sitzung.KeineMoeglich, ADR-0053 Nachtrag 4 Punkt 3).
func (e *editor) keineZeigen() bool { return e.s.KeineMoeglich() }

// farbfeldPlusText ist der Hinweis zu „+“.
func (e *editor) farbfeldPlusText() string {
	f := &e.seite.ff
	c := e.s.AktuelleFarbe()
	name, _ := f.eigenePalette()
	i := f.datei.Index(name)
	switch {
	case i < 0:
		return ""
	case len(f.datei.Paletten[i].Farben) >= settings.MaxPalettenFarben:
		return fmt.Sprintf(i18n.T("Palette full (%d colors)"), settings.MaxPalettenFarben)
	case c.A == 0:
		return i18n.T("A fully transparent color cannot be a swatch.")
	}
	if _, ok := f.datei.FarbeHinzu(name, c); !ok {
		return i18n.T("The current color is already in this palette.")
	}
	return i18n.T("Adds the current color to this palette.")
}

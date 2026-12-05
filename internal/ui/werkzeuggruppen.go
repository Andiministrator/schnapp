// SPDX-License-Identifier: GPL-3.0-or-later

package ui

// Werkzeugleiste mit Gruppen (ADR-0031 Nachträge 19 und 20, Karte #223): eingeklappt neun Gruppenknöpfe, die die
// zuletzt gewählte Variante zeigen (langer Druck oder Rechtsklick öffnet die Varianten über die Menü-Mechanik),
// ausgeklappt mit Namen und Kürzeln, jede Gruppe einzeln auf- und zuklappbar. Zustand und Auswertung stehen hier, die
// Lage der Knöpfe in werkzeugRahmen (oberflaeche.go).

import (
	"fmt"
	"image"
	"image/color"
	"strings"
	"time"

	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/settings"
)

// werkzeugGruppe ist ein Knopf der eingeklappten Leiste bzw. eine Gruppe der ausgeklappten.
type werkzeugGruppe struct {
	// schluessel ist der Name in [toolbar] open-NAME (settings.WerkzeugGruppen); leer bei Gruppen mit einem Werkzeug,
	// die ausgeklappt ohne Überschrift stehen.
	schluessel string
	werkzeuge  []canvas.Werkzeug
	// handlungen: Unter einem Strich folgen in der Liste der Varianten „Image size …“ und „Add margin“ (Menü Bild).
	handlungen bool
	// abstand: Vor dem Knopf steht ein größerer Abstand (eingeklappt, ADR-0031 Punkt 2).
	abstand bool
}

// Gruppen der Leiste (ADR-0031 Nachtrag 19 Punkt 2) in Reihenfolge; die erste Variante ist die Voreinstellung.
const (
	gruppeAuswahl = iota
	gruppeLinie
	gruppeForm
	gruppeText
	gruppeNummer
	gruppeStempel
	gruppeLupe
	gruppeUnkenntlich
	gruppeZuschneiden
	gruppenAnzahl
)

var werkzeugGruppen = [gruppenAnzahl]werkzeugGruppe{
	{schluessel: "select", werkzeuge: []canvas.Werkzeug{canvas.WerkzeugAuswahl, canvas.WerkzeugBereich}},
	{schluessel: "lines", werkzeuge: []canvas.Werkzeug{canvas.WerkzeugPfeil, canvas.WerkzeugLinie, canvas.WerkzeugFreihand},
		abstand: true},
	{schluessel: "shapes", werkzeuge: []canvas.Werkzeug{canvas.WerkzeugKasten, canvas.WerkzeugEllipse, canvas.WerkzeugVieleck}},
	{schluessel: "text", werkzeuge: []canvas.Werkzeug{canvas.WerkzeugText, canvas.WerkzeugSprechblase, canvas.WerkzeugTextmarker}},
	{werkzeuge: []canvas.Werkzeug{canvas.WerkzeugNummer}},
	{werkzeuge: []canvas.Werkzeug{canvas.WerkzeugStempel}},
	{schluessel: "magnifier", werkzeuge: []canvas.Werkzeug{canvas.WerkzeugLupe, canvas.WerkzeugSpotlight}},
	// Schwärzen ist die Voreinstellung: Verpixeltes lässt sich bei bekannter Schrift teils zurückraten (Nachtrag 19).
	{schluessel: "redact", werkzeuge: []canvas.Werkzeug{canvas.WerkzeugSchwaerzen, canvas.WerkzeugVerpixeln,
		canvas.WerkzeugWeichzeichnen}, abstand: true},
	{schluessel: "crop", werkzeuge: []canvas.Werkzeug{canvas.WerkzeugZuschneiden, canvas.WerkzeugStauchen}, handlungen: true,
		abstand: true},
}

// werkzeugAnzahl ist die Zahl der Werkzeuge (Größe der Felder je Werkzeug).
const werkzeugAnzahl = int(canvas.WerkzeugVieleck) + 1

// variantenDruckZeit: So lange gedrückt öffnet ein Gruppenknopf seine Varianten (Nachtrag 19 Punkt 2).
const variantenDruckZeit = 400 * time.Millisecond

// Maße in dp: Breite der ausgeklappten Leiste, Höhe des Umschalters «/» unten, Zeilen der ausgeklappten Leiste.
const (
	werkzeugeBreitDp  = 164
	umschalterDp      = 22
	namenZeileDp      = 26
	namenZeileMinDp   = 18
	namenEinzugDp     = 22 // Werkzeugzeilen unter einer Überschrift
	variantenSymbolDp = 28 // Spalte des Symbols in Menü und Varianten
)

// gruppenTitel ist die Überschrift einer Gruppe (ausgeklappt) bzw. ihr Name im Hinweis.
func gruppenTitel(g int) string {
	switch g {
	case gruppeAuswahl:
		return i18n.T("Select")
	case gruppeLinie:
		return i18n.T("Line / arrow")
	case gruppeForm:
		return i18n.T("Shape")
	case gruppeText:
		return i18n.T("Text")
	case gruppeLupe:
		return i18n.T("Magnifier")
	case gruppeUnkenntlich:
		return i18n.T("Obscure")
	case gruppeZuschneiden:
		return i18n.T("Crop")
	}
	return werkzeugText(werkzeugGruppen[g].werkzeuge[0])
}

// werkzeugText ist der Name eines Werkzeugs (Knopf, Hinweis, Menü, Kopf der Leiste, Ebenenliste).
func werkzeugText(w canvas.Werkzeug) string {
	switch w {
	case canvas.WerkzeugAuswahl:
		return i18n.T("Select")
	case canvas.WerkzeugBereich:
		return i18n.T("Area")
	case canvas.WerkzeugPfeil:
		return i18n.T("Arrow")
	case canvas.WerkzeugLinie:
		return i18n.T("Line")
	case canvas.WerkzeugTextmarker:
		return i18n.T("Highlighter")
	case canvas.WerkzeugFreihand:
		return i18n.T("Freehand")
	case canvas.WerkzeugKasten:
		return i18n.T("Rectangle")
	case canvas.WerkzeugEllipse:
		return i18n.T("Ellipse")
	case canvas.WerkzeugVieleck:
		return i18n.T("Polygon")
	case canvas.WerkzeugText:
		return i18n.T("Text")
	case canvas.WerkzeugSprechblase:
		return i18n.T("Speech bubble")
	case canvas.WerkzeugNummer:
		return i18n.T("Step")
	case canvas.WerkzeugStempel:
		return i18n.T("Stamp")
	case canvas.WerkzeugLupe:
		return i18n.T("Magnifier")
	case canvas.WerkzeugSpotlight:
		return i18n.T("Spotlight")
	case canvas.WerkzeugSchwaerzen:
		return i18n.T("Redact")
	case canvas.WerkzeugVerpixeln:
		return i18n.T("Pixelate")
	case canvas.WerkzeugWeichzeichnen:
		return i18n.T("Blur")
	case canvas.WerkzeugZuschneiden:
		return i18n.T("Crop")
	case canvas.WerkzeugStauchen:
		return i18n.T("Cut out")
	}
	return ""
}

// gruppeVon ist die Gruppe des Werkzeugs w.
func gruppeVon(w canvas.Werkzeug) (int, bool) {
	for g, gr := range werkzeugGruppen {
		for _, x := range gr.werkzeuge {
			if x == w {
				return g, true
			}
		}
	}
	return 0, false
}

// mehrereVarianten meldet, ob die Gruppe g eine Liste der Varianten hat (Dreieck am Knopf).
func mehrereVarianten(g int) bool {
	return len(werkzeugGruppen[g].werkzeuge) > 1 || werkzeugGruppen[g].handlungen
}

// werkzeugLeiste ist der Zustand der Gruppen (eingeklappt wie ausgeklappt).
type werkzeugLeiste struct {
	// gezeigt ist die zuletzt gewählte Variante je Gruppe (nur im Fenster, nicht gespeichert; Nachtrag 20 Punkt 1).
	gezeigt [gruppenAnzahl]canvas.Werkzeug
	// namen: ausgeklappt mit Namen und Kürzeln; zu: Gruppen, die dort zugeklappt sind ([toolbar] open-NAME = no,
	// Punkt 5; Nullwert offen).
	namen bool
	zu    [gruppenAnzahl]bool
	// rechts sind die Ziele des Rechtsklicks je Gruppenknopf (nur die Adresse zählt).
	rechts [gruppenAnzahl]byte
	// langStart ist der Beginn des Drucks, der die Liste geöffnet hat: Der Klick beim Loslassen wählt dann nichts.
	langStart [gruppenAnzahl]time.Time
	// variante ist die Gruppe der offenen Liste der Varianten, anker die Lage ihres Knopfs (Fenster).
	variante int
	anker    image.Rectangle
	// Ausgeklappt: je Werkzeug eine Zeile, je Gruppe eine Überschrift, unten der Umschalter «/».
	zeile      [werkzeugAnzahl]widget.Clickable
	kopf       [gruppenAnzahl]widget.Clickable
	umschalter widget.Clickable
	// Rollen der ausgeklappten Leiste, wenn auch die kleinsten Zeilen nicht passen (Nachtrag 20 Punkt 6).
	rad     byte
	rollen  int
	rest    float32
	rollMax int
	// Ins Bild rollen (Nachtrag 21 Punkt 3): fokusZuletzt ist die Zeile mit Fokus im letzten Bild, aktivZuletzt das
	// Werkzeug, dessen Zeile zuletzt gezeigt wurde (aktivGezeigt false: beim nächsten Bild zeigen, etwa nach dem
	// Ausklappen).
	fokusZuletzt *widget.Clickable
	aktivZuletzt canvas.Werkzeug
	aktivGezeigt bool
	// sichtZuletzt ist die Höhe der Sicht im letzten Bild der ausgeklappten Leiste: Ändert sie sich (Fenster höher oder
	// niedriger), wird das aktive Werkzeug wieder gezeigt (Nachtrag 22 Punkt 8, F-1455). Das Rad ändert sie nicht.
	sichtZuletzt int
	// Lagen beim letzten Zeichnen (Fenster; Tests und Drehbücher); leer, wenn nicht gezeichnet.
	knopfRahmen      [gruppenAnzahl]image.Rectangle
	zeileRahmen      [werkzeugAnzahl]image.Rectangle
	kopfRahmen       [gruppenAnzahl]image.Rectangle
	umschalterRahmen image.Rectangle
}

// grundstellung setzt die Varianten auf die Voreinstellung, Namen und zugeklappte Gruppen aus t.
func (l *werkzeugLeiste) grundstellung(t settings.Werkzeugleiste) {
	for g, gr := range werkzeugGruppen {
		l.gezeigt[g] = gr.werkzeuge[0]
		l.zu[g] = false
		if i := gruppeSchluessel(g); i >= 0 {
			l.zu[g] = !t.Offen[i]
		}
	}
	l.namen = t.Namen
}

// gruppeSchluessel ist die Stelle der Gruppe g in settings.WerkzeugGruppen (-1: ohne Schlüssel).
func gruppeSchluessel(g int) int {
	for i, n := range settings.WerkzeugGruppen {
		if n == werkzeugGruppen[g].schluessel {
			return i
		}
	}
	return -1
}

// folge merkt das aktive Werkzeug als gezeigte Variante seiner Gruppe: Kürzel, Menü und Liste machen es zur gezeigten.
func (l *werkzeugLeiste) folge(w canvas.Werkzeug) {
	if g, ok := gruppeVon(w); ok {
		l.gezeigt[g] = w
	}
}

// ladeWerkzeugleiste liest [toolbar] beim Öffnen des Editors; Naht für Tests.
var ladeWerkzeugleiste = func() settings.Werkzeugleiste {
	w, _ := settings.Lade() // Warnungen hat der Start schon ausgegeben
	return w.Werkzeugleiste
}

// werkzeugleisteLaden setzt den Zustand beim Öffnen des Editors aus settings.ini; im Drehbuch-Lauf die Voreinstellung
// (wie die Leiste unten).
func (e *editor) werkzeugleisteLaden() {
	t := settings.Voreinstellungen().Werkzeugleiste
	if !probeLeisteAus {
		t = ladeWerkzeugleiste()
	}
	e.wl.grundstellung(t)
}

// werkzeugleisteUebernehmen setzt Namen und offene Gruppen aus t, wenn die Tafel oder ein Import sie geändert hat;
// die gezeigten Varianten bleiben. Klappt das die Leiste aus oder ein, beginnt sie oben und zeigt das aktive Werkzeug
// wie der Umschalter «/» (ADR-0031 Nachtrag 22 Punkt 3, F-1446).
func (e *editor) werkzeugleisteUebernehmen(t settings.Werkzeugleiste) {
	gezeigt, namen := e.wl.gezeigt, e.wl.namen
	e.wl.grundstellung(t)
	e.wl.gezeigt = gezeigt
	if e.wl.namen != namen {
		e.wl.rollen, e.wl.rest = 0, 0
		e.wl.aktivGezeigt = false
	}
}

// merkeWerkzeugleiste schreibt einen Schlüssel von [toolbar] (Nachtrag 20 Punkt 5); im Drehbuch-Lauf nichts, sonst
// erbte jeder spätere Lauf die Leiste (Lehre F-539). Scheitert es, bleibt die Ansicht und die Fußzeile sagt es.
func (e *editor) merkeWerkzeugleiste(schluessel string, an bool) {
	if probeLeisteAus {
		return
	}
	wert := "no"
	if an {
		wert = "yes"
	}
	if err := merkeEinstellung(settings.Aenderung{Abschnitt: "toolbar", Schluessel: schluessel, Wert: wert}); err != nil {
		e.meldeNebenbei(fmt.Sprintf(i18n.T("Could not remember the setting: %v"), fehlerGrund(err)), true)
	}
}

// schalteWerkzeugnamen klappt die Leiste aus bzw. ein («/», Menü Ansicht → „Tool names“).
func (e *editor) schalteWerkzeugnamen() {
	e.wl.namen = !e.wl.namen
	e.wl.rollen, e.wl.rest = 0, 0
	e.wl.aktivGezeigt = false // ausgeklappt: das aktive Werkzeug ins Bild (Nachtrag 21 Punkt 3)
	e.merkeWerkzeugleiste("names", e.wl.namen)
}

// schalteGruppe klappt die Gruppe g der ausgeklappten Leiste auf bzw. zu.
func (e *editor) schalteGruppe(g int) {
	i := gruppeSchluessel(g)
	if i < 0 {
		return
	}
	e.wl.zu[g] = !e.wl.zu[g]
	e.merkeWerkzeugleiste("open-"+settings.WerkzeugGruppen[i], !e.wl.zu[g])
}

// gruppenKnopf ist der Knopf der Gruppe g (eingeklappt). Die Felder tragen den Namen der ersten Variante.
func (e *editor) gruppenKnopf(g int) *widget.Clickable {
	k := &e.knoepfe
	return [gruppenAnzahl]*widget.Clickable{&k.auswahl, &k.pfeil, &k.kasten, &k.text, &k.nummer, &k.stempel, &k.lupe,
		&k.schwaerzen, &k.zuschneiden}[g]
}

// gezeigteVariante ist das Werkzeug, das der Knopf der Gruppe g zeigt: das aktive, wenn es dazugehört, sonst das
// zuletzt gewählte.
func (e *editor) gezeigteVariante(g int) canvas.Werkzeug {
	if gg, ok := gruppeVon(e.s.Werkzeug); ok && gg == g {
		return e.s.Werkzeug
	}
	if gg, ok := gruppeVon(e.wl.gezeigt[g]); ok && gg == g {
		return e.wl.gezeigt[g]
	}
	return werkzeugGruppen[g].werkzeuge[0] // noch nichts gemerkt (Nullwert): die Voreinstellung
}

// werkzeugKnoepfe sind die Gruppenknöpfe der eingeklappten Leiste in Reihenfolge, je mit der gezeigten Variante.
func (e *editor) werkzeugKnoepfe() []werkzeugKnopf {
	r := make([]werkzeugKnopf, gruppenAnzahl)
	for g := range werkzeugGruppen {
		w := e.gezeigteVariante(g)
		r[g] = werkzeugKnopf{c: e.gruppenKnopf(g), w: w, text: werkzeugText(w), g: g}
	}
	return r
}

// leistenKnoepfe sind alle Knöpfe der Werkzeugleiste beider Ansichten (Fokus, Sperren).
func (e *editor) leistenKnoepfe() []*widget.Clickable {
	var r []*widget.Clickable
	for g := range werkzeugGruppen {
		r = append(r, e.gruppenKnopf(g), &e.wl.kopf[g])
	}
	for i := range e.wl.zeile {
		r = append(r, &e.wl.zeile[i])
	}
	return append(r, &e.wl.umschalter)
}

// werkzeugHinweis ist der Text des Hinweises am Gruppenknopf: die gezeigte Variante mit Kürzel, dann die übrigen
// (ADR-0031 Punkt 2, Nachtrag 20 Punkt 1).
func werkzeugHinweis(w werkzeugKnopf) string {
	teile := []string{werkzeugText(w.w) + " (" + werkzeugKuerzel(w.w) + ")"}
	for _, x := range werkzeugGruppen[w.g].werkzeuge {
		if x != w.w {
			teile = append(teile, werkzeugText(x)+" ("+werkzeugKuerzel(x)+")")
		}
	}
	return strings.Join(teile, " · ")
}

// werkzeugWaehlen wählt w über die Leiste (Knopf, Zeile).
func (e *editor) werkzeugWaehlen(w canvas.Werkzeug) {
	e.s.SetzeWerkzeug(w)
	e.wl.folge(w)
	e.meldeAnsicht() // ein offener Rahmen wurde übernommen (ADR-0023 Nachtrag 23)
}

// werkzeugleisteAuswerten verarbeitet Klicks, langen Druck und Rechtsklick der Leiste (aus knoepfeAuswerten).
func (e *editor) werkzeugleisteAuswerten(gtx layout.Context, an func() bool) {
	l := &e.wl
	l.folge(e.s.Werkzeug)
	for g := range werkzeugGruppen {
		c := e.gruppenKnopf(g)
		if c.Clicked(gtx) && an() {
			if h := c.History(); len(h) > 0 && !l.langStart[g].IsZero() && h[len(h)-1].Start.Equal(l.langStart[g]) {
				l.langStart[g] = time.Time{} // der Druck hat die Liste geöffnet; Loslassen wählt nichts
			} else {
				e.werkzeugWaehlen(e.gezeigteVariante(g))
			}
		}
		e.langerGruppenDruck(gtx, g, an)
		for {
			ev, ok := gtx.Event(pointer.Filter{Target: &l.rechts[g], Kinds: pointer.Press})
			if !ok {
				break
			}
			if p, ok := ev.(pointer.Event); ok && p.Buttons == pointer.ButtonSecondary && an() { // angemeldet nur an Knöpfen mit Varianten
				e.variantenOeffnen(g, false)
			}
		}
	}
	for i := range l.zeile {
		if l.zeile[i].Clicked(gtx) && an() {
			e.werkzeugWaehlen(canvas.Werkzeug(i))
		}
	}
	for g := range l.kopf {
		if l.kopf[g].Clicked(gtx) && an() {
			e.schalteGruppe(g)
		}
	}
	if l.umschalter.Clicked(gtx) && !e.hilfeOffen && !e.tafelOffen() {
		e.schalteWerkzeugnamen()
	}
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: &l.rad, Kinds: pointer.Scroll,
			ScrollY: pointer.ScrollRange{Min: -1 << 20, Max: 1 << 20}})
		if !ok {
			break
		}
		if p, ok := ev.(pointer.Event); ok && p.Kind == pointer.Scroll {
			l.rollen, l.rest = rollRad(l.rollen, l.rest, p.Scroll.Y, l.rollMax)
		}
	}
}

// langerGruppenDruck öffnet die Varianten, sobald ein Gruppenknopf variantenDruckZeit gedrückt ist, und weckt das
// Fenster bis dahin.
func (e *editor) langerGruppenDruck(gtx layout.Context, g int, an func() bool) {
	c := e.gruppenKnopf(g)
	h := c.History()
	if !mehrereVarianten(g) || !c.Pressed() || len(h) == 0 {
		return
	}
	p := h[len(h)-1]
	// Ein beendeter oder abgebrochener Druck ist nicht mehr Pressed(); der letzte Eintrag ist also der laufende (die
	// Prüfung auf End/Cancelled ist mit der Kritik #223 V-1 M11 gestrichen, sie war unerreichbar).
	if p.Start.Equal(e.wl.langStart[g]) {
		return
	}
	if gtx.Now.Sub(p.Start) < variantenDruckZeit {
		gtx.Execute(op.InvalidateCmd{At: p.Start.Add(variantenDruckZeit)})
		return
	}
	// Nur solange der Zeiger auf dem Knopf steht: Gio hält den Druck am Knopf, auch wenn der Zeiger ihn verlassen hat
	// (Nachtrag 21 Punkt 5, F-1436). Kehrt er gedrückt zurück, öffnet die Liste dann.
	if c.Hovered() && an() {
		e.wl.langStart[g] = p.Start
		e.variantenOeffnen(g, false)
	}
}

// gruppenKnopfBei liefert den Gruppenknopf mit Varianten unter q (Fenster; eingeklappte Leiste, letztes Bild).
// Hinter der Bibliothek, der Tafel und der Übersicht liegt keiner (die Lagen stammen dann von früher). Steht die rechte
// Leiste als Überlagerung, schließt ein Klick daneben nur sie, auch auf einem Gruppenknopf; ein Rechtsklick dort öffnet
// dann auch aus einer offenen Liste keine Varianten (ADR-0031 Nachtrag 22 Punkt 4, F-1447).
func (e *editor) gruppenKnopfBei(q image.Point) (int, bool) {
	if e.bibl.offen || e.tafelOffen() || e.hilfeOffen || e.wl.namen || e.seiteUeber {
		return 0, false
	}
	for g, r := range e.wl.knopfRahmen {
		if mehrereVarianten(g) && q.In(r) {
			return g, true
		}
	}
	return 0, false
}

// variantenPerTaste öffnet per Umschalt+F10 die Varianten des Gruppenknopfs mit Fokus, wie das Kontextmenü per Taste
// (ADR-0031 Nachtrag 22 Punkt 6, F-1422); Esc gibt den Fokus an den Knopf zurück. Liefert, ob ein Gruppenknopf mit
// Varianten den Fokus hatte (ohne Varianten gilt Umschalt+F10 dort wie sonst dem Kontextmenü). Ausgeklappt sind die
// Gruppenknöpfe nicht gezeichnet und haben nie den Fokus (F-1458). Steht die rechte Leiste als Überlagerung, schließt
// die Taste wie der Rechtsklick nur sie, ohne Varianten; der Fokus bleibt am Knopf (Nachtrag 22 Punkt 7, F-1456).
func (e *editor) variantenPerTaste(gtx layout.Context) bool {
	for g := range werkzeugGruppen {
		if mehrereVarianten(g) && gtx.Focused(e.gruppenKnopf(g)) {
			if e.seiteUeber {
				e.seiteUeber = false
				return true
			}
			e.variantenOeffnen(g, true)
			return true
		}
	}
	return false
}

// variantenOeffnen öffnet die Liste der Varianten der Gruppe g rechts neben ihrem Knopf.
func (e *editor) variantenOeffnen(g int, perTaste bool) {
	if e.menue.offen && e.menue.welches == listeVarianten && e.wl.variante != g {
		e.menue.offen = false
	}
	e.wl.variante, e.wl.anker = g, e.wl.knopfRahmen[g]
	e.menueOeffne(listeVarianten, perTaste)
}

// variantenListe sind die Einträge der Liste der Varianten: Symbol, Name, Kürzel; beim Zuschneiden unter einem Strich
// „Image size …“ und „Add margin“ (Nachtrag 19 Punkt 2).
func (e *editor) variantenListe() []menueEintrag {
	g := e.wl.variante
	var en []menueEintrag
	for _, w := range werkzeugGruppen[g].werkzeuge {
		en = append(en, menueEintrag{werkzeug: w, hatWerkzeug: true, text: werkzeugText(w), an: true,
			aktiv: e.s.Werkzeug == w})
	}
	if werkzeugGruppen[g].handlungen {
		en = append(en,
			menueEintrag{text: i18n.T("Image size …"), an: true, gruppe: true,
				// Per Taste geöffnet bleibt die Unterliste im Tastenmodus: erster Eintrag mit Fokus, Esc zurück an den
				// Knopf (Nachtrag 22 Punkt 7, F-1457); menueSchliesse lässt perTasteOffen stehen.
				tu: func(layout.Context) { e.menueOeffne(listeBildgroesse, e.menue.perTasteOffen) }},
			menueEintrag{akt: aktRandErweitern, text: i18n.T("Add margin"), an: e.s.KannRandErweitern()})
	}
	return en
}

// bildgroesseListe ist die Liste hinter „Image size …“ der Werkzeuggruppe und am Feld Bild der Fußzeile: „Original
// size“, die gängigen Größen und der Dialog (ADR-0059 Nachtrag 6 Punkt 6). Grau ist, was außerhalb 10 bis 400 % läge;
// aktiv, was zur jetzigen Ausgabe passt.
func (e *editor) bildgroesseListe() []menueEintrag {
	s := e.s
	an := s.KannSkalieren()
	jetzt := s.D.Skala()
	en := []menueEintrag{{akt: aktOriginalgroesse, text: i18n.T("Original size"), an: an && !jetzt.Eins(),
		aktiv: jetzt.Eins()}}
	for i, v := range canvas.GaengigeGroessen {
		sk, ok := s.SkalaVon(v)
		text := fmt.Sprintf(i18n.T("%d px wide"), v.Breite)
		if v.Breite == 0 {
			text = fmt.Sprintf(i18n.TK("status bar", "%d%%"), v.Prozent)
		}
		en = append(en, menueEintrag{text: text, an: an && ok, aktiv: ok && sk == jetzt, gruppe: i == 0,
			erklaerung: groessenGrau(ok), tu: func(layout.Context) {
				if s.SetzeSkala(sk) {
					e.melde(skalaMeldung(s.Ausgabe()), false)
				}
			}})
	}
	return append(en, menueEintrag{akt: aktBildgroesse, text: i18n.T("Image size…"), an: an, gruppe: true})
}

// groessenGrau erklärt einen grauen Vorschlag: außerhalb 10 bis 400 %.
func groessenGrau(ok bool) string {
	if ok {
		return ""
	}
	return fmt.Sprintf(i18n.T("Outside %d to %d %% of this image."), document.MinSkala, document.MaxSkala)
}

// werkzeugMenue sind die Einträge des Menüs „Werkzeuge“: die Gruppen mit Trennstrichen (Nachtrag 19 Punkt 5).
func (e *editor) werkzeugMenue() []menueEintrag {
	var en []menueEintrag
	for g, gr := range werkzeugGruppen {
		for i, w := range gr.werkzeuge {
			en = append(en, menueEintrag{werkzeug: w, hatWerkzeug: true, text: werkzeugText(w), an: true,
				aktiv: e.s.Werkzeug == w, gruppe: i == 0 && g > 0})
		}
	}
	return en
}

// werkzeugBreite ist die Breite der Werkzeugleiste in Pixeln: schmal mit Gruppenknöpfen, ausgeklappt mit Namen.
func (e *editor) werkzeugBreite(gtx layout.Context) int {
	if e.wl.namen {
		return gtx.Dp(werkzeugeBreitDp)
	}
	return gtx.Dp(werkzeugeDp)
}

// umschalterRahmenIn ist die Lage des Umschalters «/» unten in der Leiste der Breite b.
func umschalterRahmenIn(gtx layout.Context, b int) image.Rectangle {
	unten := gtx.Constraints.Max.Y - gtx.Dp(fusszeileDp)
	return image.Rect(0, max(gtx.Dp(menuezeileDp), unten-gtx.Dp(umschalterDp)), b-gtx.Dp(1), unten)
}

// zeichneUmschalter zeichnet «/» unten in der Leiste und meldet ihn an; Hinweis bei Zeiger oder Fokus.
func (e *editor) zeichneUmschalter(gtx layout.Context, b int) {
	l := &e.wl
	r := umschalterRahmenIn(gtx, b)
	l.umschalterRahmen = r
	paint.FillShape(gtx.Ops, farbeLinie, clip.Rect(image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+gtx.Dp(1))).Op())
	f := farbeNebentext
	if l.umschalter.Hovered() {
		f = farbeText
	}
	zeichneDoppelwinkel(gtx, r, l.namen, f)
	seiteKnopf(gtx, &l.umschalter, r)
	if !e.menue.offen && (l.umschalter.Hovered() || gtx.Focused(&l.umschalter)) {
		t := i18n.T("Show tool names")
		if l.namen {
			t = i18n.T("Hide tool names")
		}
		e.zeichneHinweis(gtx, t, image.Pt(r.Max.X+gtx.Dp(8), r.Min.Y-gtx.Dp(4)))
	}
}

// zeichneDoppelwinkel zeichnet » (links: «) mitten in r.
func zeichneDoppelwinkel(gtx layout.Context, r image.Rectangle, links bool, f color.NRGBA) {
	m := f32.Pt(float32(r.Min.X+r.Dx()/2), float32(r.Min.Y+r.Dy()/2))
	s := float32(gtx.Dp(4))
	d := float32(1)
	if links {
		d = -1
	}
	for _, dx := range []float32{-s * 0.8, s * 0.8} {
		var p clip.Path
		p.Begin(gtx.Ops)
		p.MoveTo(m.Add(f32.Pt(dx-d*s/2, -s)))
		p.LineTo(m.Add(f32.Pt(dx+d*s/2, 0)))
		p.LineTo(m.Add(f32.Pt(dx-d*s/2, s)))
		paint.FillShape(gtx.Ops, f, clip.Stroke{Path: p.End(), Width: float32(max(1, gtx.Dp(1))) * 1.5}.Op())
	}
}

// zeichneVariantenDreieck setzt das kleine Dreieck unten rechts in einen Gruppenknopf mit mehreren Varianten.
func zeichneVariantenDreieck(gtx layout.Context, r image.Rectangle, f color.NRGBA) {
	s := float32(max(3, min(gtx.Dp(6), r.Dx()/6)))
	e := f32.Pt(float32(r.Max.X-max(1, gtx.Dp(2))), float32(r.Max.Y-max(1, gtx.Dp(2))))
	var p clip.Path
	p.Begin(gtx.Ops)
	p.MoveTo(e)
	p.LineTo(e.Add(f32.Pt(-s, 0)))
	p.LineTo(e.Add(f32.Pt(0, -s)))
	p.Close()
	paint.FillShape(gtx.Ops, f, clip.Outline{Path: p.End()}.Op())
}

// namenZeile ist eine Zeile der ausgeklappten Leiste: Überschrift einer Gruppe oder ein Werkzeug.
type namenZeile struct {
	kopf   bool
	g      int
	w      canvas.Werkzeug
	einzug bool
}

// namenZeilen sind die Zeilen der ausgeklappten Leiste: je Gruppe mit mehreren Werkzeugen eine Überschrift, darunter
// bei offener Gruppe ihre Werkzeuge; Gruppen mit einem Werkzeug stehen ohne Überschrift (Nachtrag 19 Punkt 3).
func (l *werkzeugLeiste) namenZeilen() []namenZeile {
	var z []namenZeile
	for g, gr := range werkzeugGruppen {
		if len(gr.werkzeuge) == 1 {
			z = append(z, namenZeile{g: g, w: gr.werkzeuge[0]})
			continue
		}
		z = append(z, namenZeile{kopf: true, g: g})
		if !l.zu[g] {
			for _, w := range gr.werkzeuge {
				z = append(z, namenZeile{g: g, w: w, einzug: true})
			}
		}
	}
	return z
}

// zeichneWerkzeugNamen zeichnet die ausgeklappte Leiste: Zeilen mit Symbol, Name und Kürzel. Passen sie nicht in die
// Höhe, werden sie niedriger bis namenZeileMinDp, darunter rollt die Leiste mit dem Rad (Nachtrag 20 Punkt 6).
func (e *editor) zeichneWerkzeugNamen(gtx layout.Context, b int) {
	l := &e.wl
	l.knopfRahmen = [gruppenAnzahl]image.Rectangle{}
	l.zeileRahmen = [werkzeugAnzahl]image.Rectangle{}
	l.kopfRahmen = [gruppenAnzahl]image.Rectangle{}
	oben, unten := gtx.Dp(menuezeileDp), umschalterRahmenIn(gtx, b).Min.Y
	zeilen := l.namenZeilen()
	rand, abstand := gtx.Dp(6), gtx.Dp(4)
	farbeH := 0
	e.farbKnopfRahmen = image.Rectangle{}
	farbeZeigen := !e.seiteAngedockt(gtx) && e.s.Seitenleiste().Farbe
	if farbeZeigen {
		farbeH = gtx.Dp(12) + gtx.Dp(werkzeugKnopfDp)
	}
	frei := unten - oben - 2*rand - farbeH
	zh := gtx.Dp(namenZeileDp)
	gruppenAbstaende := 0
	for i, z := range zeilen {
		if i > 0 && (z.kopf || !z.einzug && zeilen[i-1].einzug) {
			gruppenAbstaende++
		}
	}
	if bedarf := len(zeilen)*zh + gruppenAbstaende*abstand; bedarf > frei && len(zeilen) > 0 {
		zh = max(gtx.Dp(namenZeileMinDp), (frei-gruppenAbstaende*abstand)/len(zeilen))
	}
	inhalt := 2*rand + len(zeilen)*zh + gruppenAbstaende*abstand + farbeH
	l.rollMax = max(0, inhalt-(unten-oben))
	// Lagen der Zeilen im Inhalt (0 = Oberkante der Sicht ohne Rollen).
	lagen := make([]image.Rectangle, len(zeilen))
	ly := rand
	for i, z := range zeilen {
		if i > 0 && (z.kopf || !z.einzug && zeilen[i-1].einzug) {
			ly += abstand
		}
		lagen[i] = image.Rect(0, ly, b-gtx.Dp(1), ly+zh)
		ly += zh
	}
	if h := unten - oben; h != l.sichtZuletzt {
		l.sichtZuletzt, l.aktivGezeigt = h, false
	}
	l.rollen = rollBegrenze(e.werkzeugNamenZeigen(gtx, zeilen, lagen, unten-oben), l.rollMax)
	sicht := image.Rect(0, oben, b-gtx.Dp(1), unten)
	cl := clip.Rect(sicht).Push(gtx.Ops)
	event.Op(gtx.Ops, &l.rad) // im Ausschnitt vor dem Inhalt, damit das Rad auch über den Zeilen ankommt (wie seitenrollen.go)
	y := oben + rand - l.rollen
	for i, z := range zeilen {
		r := lagen[i].Add(image.Pt(0, oben-l.rollen))
		y = r.Max.Y
		// Weggerollte Zeilen bleiben angemeldet (im Ausschnitt ohne Fläche, also ohne Klick), damit Tab sie erreicht;
		// ihr Rahmen bleibt leer (Nachtrag 21 Punkt 3, F-1434, wie die Menülisten).
		weg := r.Max.Y <= oben || r.Min.Y >= unten
		if z.kopf {
			e.zeichneLeistenKopf(gtx, z.g, r)
		} else {
			e.zeichneWerkzeugZeile(gtx, z.w, r, z.einzug)
		}
		if weg {
			if z.kopf {
				l.kopfRahmen[z.g] = image.Rectangle{}
				if l.zu[z.g] {
					l.zeileRahmen[e.gezeigteVariante(z.g)] = image.Rectangle{}
				}
			} else {
				l.zeileRahmen[z.w] = image.Rectangle{}
			}
		}
	}
	cl.Pop()
	// Vorschau der Farbe unter den Zeilen, nur ganz sichtbar und außerhalb des Ausschnitts gezeichnet: Ihr Hinweis steht
	// rechts neben der Leiste.
	if k := gtx.Dp(werkzeugKnopfDp); farbeZeigen {
		fr := image.Rect(gtx.Dp(8), y+gtx.Dp(12), gtx.Dp(8)+k, y+gtx.Dp(12)+k)
		if fr.Min.Y >= oben && fr.Max.Y <= unten {
			e.farbKnopfRahmen = fr
			e.farbKnopf(gtx, fr)
		}
	}
	if l.rollMax > 0 {
		oben2, laenge := rollDaumen(unten-oben, unten-oben, inhalt, l.rollen)
		paint.FillShape(gtx.Ops, farbeNebentext, clip.Rect(image.Rect(b-gtx.Dp(4), oben+oben2, b-gtx.Dp(1),
			oben+oben2+laenge)).Op())
	}
}

// werkzeugNamenZeigen liefert den Versatz der ausgeklappten Leiste, bei dem eine Zeile, die eben den Tastaturfokus
// bekommen hat, bzw. nach einem Werkzeugwechsel (oder dem Ausklappen) die Zeile des aktiven Werkzeugs im Bild liegt
// (Nachtrag 21 Punkt 3, F-1434; Vorbild `menue.aktivZeigen`, Fokus rollt mit). Sonst bleibt der Versatz, damit das Rad
// nicht gegen einen stehenden Fokus kämpft. lagen sind die Zeilen im Inhalt, hoehe die Höhe der Sicht.
func (e *editor) werkzeugNamenZeigen(gtx layout.Context, zeilen []namenZeile, lagen []image.Rectangle, hoehe int) int {
	l := &e.wl
	rollen := l.rollen
	zeige := func(i int) {
		r := lagen[i]
		if i == 0 {
			r.Min.Y = 0
		}
		rollen = rollZeige(rollen, r, 0, hoehe, 0, l.rollMax)
	}
	var fokus *widget.Clickable
	for i, z := range zeilen {
		var c *widget.Clickable
		switch {
		case z.kopf && gtx.Focused(&l.kopf[z.g]):
			c = &l.kopf[z.g]
		case z.kopf && l.zu[z.g] && gtx.Focused(&l.zeile[e.gezeigteVariante(z.g)]):
			c = &l.zeile[e.gezeigteVariante(z.g)]
		case !z.kopf && gtx.Focused(&l.zeile[z.w]):
			c = &l.zeile[z.w]
		}
		if c != nil {
			fokus = c
			if c != l.fokusZuletzt {
				zeige(i)
			}
		}
	}
	l.fokusZuletzt = fokus
	if w := e.s.Werkzeug; !l.aktivGezeigt || l.aktivZuletzt != w {
		for i, z := range zeilen {
			if (!z.kopf && z.w == w) || (z.kopf && l.zu[z.g] && e.gezeigteVariante(z.g) == w) {
				zeige(i)
			}
		}
		l.aktivZuletzt, l.aktivGezeigt = w, true
	}
	return rollen
}

// zeichneLeistenKopf zeichnet die Überschrift der Gruppe g: Dreieck ▾/▸ und Titel; zugeklappt rechts die gezeigte
// Variante mit Symbol und Kürzel, als eigener Knopf, der sie wählt.
func (e *editor) zeichneLeistenKopf(gtx layout.Context, g int, r image.Rectangle) {
	l := &e.wl
	zu := l.zu[g]
	w := e.gezeigteVariante(g)
	aktiv := zu && e.s.Werkzeug == w
	kopfR := r
	if zu {
		kopfR.Max.X = r.Max.X - gtx.Dp(52)
	}
	if aktiv {
		paint.FillShape(gtx.Ops, farbeAuswahl, clip.Rect(r).Op())
	} else if l.kopf[g].Hovered() {
		paint.FillShape(gtx.Ops, farbeGrund, clip.Rect(kopfR).Op())
	}
	e.leistenText(gtx, strings.ToUpper(gruppenTitel(g)), 11, farbeNebentext, image.Pt(r.Min.X+gtx.Dp(20), r.Min.Y), r.Dy(),
		kopfR.Dx()-gtx.Dp(20))
	zeichneKlappDreieck(gtx, image.Pt(r.Min.X+gtx.Dp(10), r.Min.Y+r.Dy()/2), zu)
	l.kopfRahmen[g] = kopfR
	seiteKnopf(gtx, &l.kopf[g], kopfR)
	if zu {
		vr := image.Rect(kopfR.Max.X, r.Min.Y, r.Max.X, r.Max.Y)
		if !aktiv && l.zeile[w].Hovered() {
			paint.FillShape(gtx.Ops, farbeGrund, clip.Rect(vr).Op())
		}
		seite := min(gtx.Dp(16), r.Dy()-gtx.Dp(4))
		zeichneSymbol(gtx, werkzeugSymbol(w), image.Pt(vr.Min.X+gtx.Dp(4), r.Min.Y+(r.Dy()-seite)/2), seite, farbeText,
			farbeAkzent)
		e.leistenTextRechts(gtx, werkzeugKuerzel(w), farbeNebentext, vr, gtx.Dp(8))
		l.zeileRahmen[w] = vr
		seiteKnopf(gtx, &l.zeile[w], vr)
	}
}

// zeichneWerkzeugZeile zeichnet die Zeile eines Werkzeugs: Symbol, Name, Kürzel rechts; das aktive grün.
func (e *editor) zeichneWerkzeugZeile(gtx layout.Context, w canvas.Werkzeug, r image.Rectangle, einzug bool) {
	l := &e.wl
	c := &l.zeile[w]
	switch {
	case e.s.Werkzeug == w:
		paint.FillShape(gtx.Ops, farbeAuswahl, clip.Rect(r).Op())
	case c.Hovered():
		paint.FillShape(gtx.Ops, farbeGrund, clip.Rect(r).Op())
	}
	x := r.Min.X + gtx.Dp(8)
	if einzug {
		x = r.Min.X + gtx.Dp(namenEinzugDp)
	}
	seite := min(gtx.Dp(16), r.Dy()-gtx.Dp(4))
	zeichneSymbol(gtx, werkzeugSymbol(w), image.Pt(x, r.Min.Y+(r.Dy()-seite)/2), seite, farbeText, farbeAkzent)
	kb := e.leistenTextRechts(gtx, werkzeugKuerzel(w), farbeNebentext, r, gtx.Dp(8))
	tx := x + seite + gtx.Dp(8)
	e.leistenText(gtx, werkzeugText(w), 13, farbeText, image.Pt(tx, r.Min.Y), r.Dy(), r.Max.X-tx-kb-gtx.Dp(12))
	l.zeileRahmen[w] = r
	seiteKnopf(gtx, c, r)
}

// leistenText setzt text in sp senkrecht mittig in die Zeile ab p (Höhe h), höchstens breite breit.
func (e *editor) leistenText(gtx layout.Context, text string, sp float32, c color.NRGBA, p image.Point, h, breite int) {
	r := op.Record(gtx.Ops)
	hoehe := e.seiteText(gtx, text, sp, c, image.Point{}, breite, 1)
	call := r.Stop()
	t := op.Offset(image.Pt(p.X, p.Y+(h-hoehe)/2)).Push(gtx.Ops)
	call.Add(gtx.Ops)
	t.Pop()
}

// leistenTextRechts setzt text (12 sp) rechtsbündig mit Abstand rand in r und liefert seine Breite.
func (e *editor) leistenTextRechts(gtx layout.Context, text string, c color.NRGBA, r image.Rectangle, rand int) int {
	if text == "" {
		return 0
	}
	rec := op.Record(gtx.Ops)
	g := gtx
	g.Constraints.Min = image.Point{}
	lbl := material.Label(e.thema, unit.Sp(12), text)
	lbl.Color = c
	d := lbl.Layout(g)
	call := rec.Stop()
	t := op.Offset(image.Pt(r.Max.X-rand-d.Size.X, r.Min.Y+(r.Dy()-d.Size.Y)/2)).Push(gtx.Ops)
	call.Add(gtx.Ops)
	t.Pop()
	return d.Size.X
}

// zeichneKlappDreieck zeichnet ▾ (offen) bzw. ▸ (zu) um m.
func zeichneKlappDreieck(gtx layout.Context, m image.Point, zu bool) {
	var pf clip.Path
	pf.Begin(gtx.Ops)
	s := float32(gtx.Dp(4))
	mf := f32.Pt(float32(m.X), float32(m.Y))
	if zu { // ▸
		pf.MoveTo(mf.Add(f32.Pt(-s/2, -s)))
		pf.LineTo(mf.Add(f32.Pt(s/2+1, 0)))
		pf.LineTo(mf.Add(f32.Pt(-s/2, s)))
	} else { // ▾
		pf.MoveTo(mf.Add(f32.Pt(-s, -s/2)))
		pf.LineTo(mf.Add(f32.Pt(s, -s/2)))
		pf.LineTo(mf.Add(f32.Pt(0, s/2+1)))
	}
	pf.Close()
	paint.FillShape(gtx.Ops, farbeNebentext, clip.Outline{Path: pf.End()}.Op())
}

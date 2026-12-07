// SPDX-License-Identifier: GPL-3.0-or-later

package ui

// Volle Ansicht der Bibliothek im Editor-Fenster (ADR-0036 Punkte 3 und 4): Menü Datei → „Library“, Strg+Umschalt+L
// oder der Knopf links in der Leiste der letzten Aufnahmen. Sie ersetzt Werkzeugleiste, Leinwand, rechte Leiste und die
// Leiste unten; Menüzeile und Fußzeile bleiben. Kopf: Suchfeld (Schlagwort), Zeitraum, Schalter für Agenten-Aufnahmen,
// „Back to image“. Darunter das Raster nach Monaten, neueste zuerst.
//
// Wie die Einstellungstafel hält die Ansicht den Tastaturfokus selbst (Gio-Fokus auf &e.bibl, die Stelle im Kopf oder
// im Raster in bibAnsicht.ziel): Tab bleibt in der Ansicht, getippter Text gehört dem Such- bzw. Schlagwortfeld.
// bibliothekAuswerten läuft im Bild vor feldTasten und tasten; tasten lässt von den übrigen Tasten nur F10 und die
// Kürzel der Menüeinträge durch, die in der Ansicht bedienbar sind (bibliothekErlaubt). Werkzeugtasten, Leinwand-Kürzel,
// Leinwand und Leisten wirken nicht, solange sie offen ist. Raster, Monate, Fokus, Blättern, Zeitraum und das Zerlegen
// der Schlagworte stehen ohne Gio in internal/libview.

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/icons"
	"github.com/Andiministrator/schnapp/internal/library"
	"github.com/Andiministrator/schnapp/internal/libview"
)

// Maße der Ansicht in dp (Muster 174 b).
const (
	bibKopfDp       = 62  // Kopf in einer Zeile
	bibKopfZweiDp   = 104 // Kopf in zwei Zeilen (schmales Fenster)
	bibKopfEinzeilg = 920 // ab dieser Fensterbreite passt der Kopf in eine Zeile
	bibRandDp       = 24
	bibObenDp       = 12
	bibKachelB      = 206
	bibBildH        = 128 // Vorschau; darunter zwei Textzeilen
	bibTextH        = 44
	bibLueckeX      = 16
	bibLueckeY      = 24
	bibMonatDp      = 34 // Monatsüberschrift samt Abstand
	bibSucheDp      = 350
	bibZeitraumDp   = 200
)

// Stellen im Kopf und das Raster für die Tastatur (Tab-Reihenfolge).
const (
	bibZielSuche = iota
	bibZielZeitraum
	bibZielAgenten
	bibZielZurueck
	bibZielRaster
	bibZiele
)

// bibAnsicht ist der Zustand der vollen Ansicht.
type bibAnsicht struct {
	abgleich bool // das nächste Lesen gleicht den Index vorher ab (F-672), wie untenLeiste.abgleich
	offen    bool
	r        *libview.Raster
	suche    string
	zeitraum libview.Zeitraum
	agenten  bool // Agenten-Aufnahmen zeigen; bei jedem Öffnen aus, nicht gemerkt (ADR-0036 Punkt 3)
	ziel     int  // Stelle mit Tastaturfokus (bibZiel…)
	// fokusAnfang: Nach dem Öffnen bekommt die offene Aufnahme (sonst die neueste) den Fokus, sobald der Index da ist.
	fokusAnfang bool
	// fokusLeinwand: Die Ansicht wurde ohne Bild-Kontext geschlossen (Wechsel); das nächste Bild gibt den Fokus an die
	// Leinwand.
	fokusLeinwand bool

	// Schlagworte bearbeiten (F2): Pfad der Aufnahme relativ zur Ablage (leer: keine Bearbeitung) und die Eingabe.
	bearbeite string
	worte     string
	// mehrere: das Feld gilt diesen markierten Aufnahmen (ADR-0036 Zusatz Karte #373 Teil c; nil: nur bearbeite), samt
	// einer offenen: ausgenommen wird sie erst beim Enter nach dem Stand von dann (F-1150 V-5.2).
	mehrere []string

	// Index im Hintergrund: höchstens ein Lesen zugleich; nochmal heißt, das laufende ist veraltet (Suche, Zeitraum oder
	// Schalter haben sich geändert) und wird verworfen, ein neues folgt.
	index        chan indexErgebnis
	indexLaeuft  bool
	indexNochmal bool
	indexFehler  bool

	// Papierkorb und Schlagworte schreiben die Bibliothek im Hintergrund; währenddessen ruht die Bedienung des Rasters.
	arbeit       chan bibArbeit
	arbeitLaeuft bool
	// rueckfrage ist die gemerkte Menge einer Rückfrage des Papierkorbs vieler (papierkorbBestaetigt, F-889) und bis
	// wann ein zweites Auslösen sie bestätigt; gilt für Leiste und Ansicht.
	rueckfrage struct {
		rels    []string
		ab, bis time.Time // Bestätigung gilt ab ab (Sperre gegen Tastenwiederholung) bis bis
		// worte: Rückfrage der Schlagworte vieler mit dieser Eingabe (F-1142), sonst Papierkorb.
		worte   bool
		eingabe string
		// vorher ist die haltende Meldung, die die Rückfrage verdrängt hat (Fenster hält die Kopie, Hinweis beim
		// Speichern); endet die Rückfrage, kommt sie zurück, solange sie noch gilt (F-1147 V-4).
		vorher     canvas.Meldung
		vorherHalt haltArt
	}
	// abbruch hält Schlagworte vieler zwischen zwei Aufnahmen an (Esc, F-1142); nil ohne laufende Arbeit dieser Art.
	abbruch *atomic.Bool

	sucheKnopf, zeitraumKnopf, agentenKnopf, zurueckKnopf widget.Clickable
	flaeche                                               int // Zeigerziel des Rasters (Klick, Mausrad, Zeiger)

	// Stand beim letzten Zeichnen (Fensterpixel): Klicks und Treffer beziehen sich auf das, was zu sehen war.
	masse                        libview.RasterMasse
	sicht                        image.Rectangle // Raster
	suchRahmen, zeitRahmen       image.Rectangle
	agentenRahmen, zurueckRahmen image.Rectangle
	kacheln                      []image.Rectangle // Vorschauen der gezeichneten Stellen von bis bis (Tests)
	von, bis                     int
	ueber                        int               // Kachel unter dem Zeiger; -1: keine
	zeiger                       image.Point       // letzte Lage des Zeigers über dem Raster (Hinweis am ✕)
	loesch                       []image.Rectangle // ✕ je gezeichneter Stelle von bis bis, leer ohne ✕ (Karte #312)
	langDruck                    int               // Stelle, deren ✕ ein langer Druck zeigt; -1: keine
	druckStelle                  int               // Stelle des laufenden Drucks (langer Druck)
	zdruck                       ziehDruck         // Druck, der zum Ziehen nach außen werden kann (ADR-0061)
	druckZeit                    time.Duration
	// loeschRuheBis: Nach einem ✕ (oder Entf) rückt die nächste Aufnahme an dieselbe Stelle; bis dahin gilt kein ✕,
	// sonst legte der zweite Klick eines Doppelklicks sie gleich mit in den Papierkorb (Kritik K-2). Gilt für Leiste und
	// Ansicht.
	loeschRuheBis                    time.Time
	ops                              map[string]leisteBild
	letzterKlick                     time.Duration // Zeit des letzten Drucks (Doppelklick)
	letzteKachel                     int
	hinweis                          string // Text für die Statuszeile
	leerText                         string // was das leere Raster sagt (Tests)
	gezeigteWorte, gezeigteSuche     string // Text der Felder beim letzten Zeichnen (Tests)
	feldRahmen                       image.Rectangle
	zeitraumListeAnker, kopfZweiZeil bool
}

// bibArbeit ist das Ergebnis einer Arbeit im Hintergrund.
type bibArbeit struct {
	papierkorb bool // sonst Schlagworte
	rel        string
	err        error // bei mehreren: der erste Fehler
	// Papierkorb mehrerer markierter Aufnahmen (ADR-0036 Zusatz Karte #361): rels die Aufnahmen, anzahl die verschobenen,
	// index: mindestens eine ist verschoben, aber der Index nicht nachgeführt; offenBleibt: die offene war markiert und
	// bleibt.
	rels        []string
	anzahl      int
	index       bool
	offenBleibt bool
	// worteMehrere: Schlagworte für die markierten rels (Karte #373 Teil c), offenBleibt dann: die offene war ausgenommen;
	// unveraendert: so viele trugen schon, was die Eingabe verlangt (nicht neu geschrieben); abgebrochen: Esc hat
	// angehalten, die übrigen sind unberührt (F-1142).
	// fehlgeschlagen: so viele scheiterten (F-1150 V-5.1: sie zählen nicht als gespeichert).
	worteMehrere   bool
	unveraendert   int
	fehlgeschlagen int
	abgebrochen    bool
}

// bibliothekStart legt den Zustand an (mit der Leiste, nur mit Bibliothek).
func (e *editor) bibliothekStart() {
	e.bibl.r = libview.NeuesRaster(leisteUhr().Location())
	e.bibl.ueber, e.bibl.letzteKachel = -1, -1
}

// bibliothekGrau ist die Erklärung am grauen Menüeintrag ohne Bibliothek (wie die Leiste, ADR-0026 Nachtrag 8).
func (e *editor) bibliothekGrau() string { return e.leisteGrau() }

// offenRel ist der Pfad der offenen Aufnahme relativ zur Ablage; leer bei einer Datei von außen.
func (e *editor) offenRel() string {
	if e.pfad == nil || e.bib == nil || e.bib.Bibliothek == nil {
		return ""
	}
	if r, ok := e.bib.Bibliothek.Relativ(e.pfad()); ok {
		return r
	}
	return ""
}

// bibliothekOeffnen öffnet die Ansicht: Filter zurückgesetzt, der Schalter für Agenten-Aufnahmen aus, Index neu gelesen
// (ADR-0036 Punkte 3 und 7). Eine laufende Texteingabe wird bestätigt, ein Eingabefeld der Leiste verworfen; während
// eines Zugs öffnet sie nicht.
func (e *editor) bibliothekOeffnen(gtx layout.Context) {
	b := &e.bibl
	if e.unten.l == nil || b.r == nil || b.offen || e.s.Zieht() {
		return
	}
	if e.wechsel.laedt {
		// Die übernommene Aufnahme schlösse die Ansicht gleich wieder (bibliothekNachWechsel); erst nach dem Laden
		// öffnen (F-678 Punkt 4).
		e.melde(i18n.T("Opening another capture. Open the library afterwards."), false)
		return
	}
	e.s.TextBestaetigen()
	if f := e.fokusFeld(gtx); f != nil {
		f.neu, f.text, f.fehler = true, "", false
		e.umbenennenEnde(f)
	}
	e.seite.fw.hatteFokus = nil
	e.seite.sw.offen = false
	e.seiteUeber = false // die Ansicht ersetzt die Leinwand, die Überlagerung gehört zu ihr (F-1320)
	e.hilfeOffen = false
	e.zeigerFenster = nil
	b.offen = true
	b.suche, b.zeitraum, b.agenten = "", libview.ZeitraumAlle, false
	b.ziel, b.bearbeite, b.worte, b.hinweis = bibZielRaster, "", "", ""
	b.ueber, b.letzteKachel, b.langDruck, b.druckStelle = -1, -1, -1, -1 // Kritik K-3: 0 wäre Kachel 0
	b.r.SetzeFokus(-1)
	b.r.Markierung().SetzeAnker("") // ohne Markierung beginnt sie, weil bibliothekSchliessen sie leert (Karte #361 Punkt 1)
	b.r.SetzeRollen(0)
	b.r.SetzeAktuell(e.offenRel())
	b.fokusAnfang = true
	gtx.Execute(key.FocusCmd{Tag: b})
	b.abgleich = true
	e.bibliothekNeuLesen()
	if e.unten.v != nil {
		e.unten.v.Pruefe() // fremd geänderte Vorschauen nicht weiter zeigen (F-677)
	}
}

// bibliothekSchliessen schließt die Ansicht; der Fokus geht an die Leinwand (ohne gtx im nächsten Bild).
func (e *editor) bibliothekSchliessen(gtx *layout.Context) {
	b := &e.bibl
	if !b.offen {
		return
	}
	if b.abbruch != nil && b.arbeitLaeuft {
		// Schlagworte vieler laufen: Esc hält sie nur in der Ansicht an, die deshalb offen bleibt (Kritik F-1142 Befund 1).
		e.meldeNebenbei(i18n.T("Keywords are still being saved. Press Esc to stop, then close the library."), false)
		return
	}
	e.feldSchliessen()
	b.offen, b.hinweis, b.ueber, b.langDruck, b.druckStelle = false, "", -1, -1, -1
	b.kacheln, b.von, b.bis = nil, 0, 0
	if b.r != nil {
		b.r.Markierung().Leere() // das nächste Öffnen beginnt ohne Markierung (Karte #361 Punkt 1)
	}
	if e.menue.offen && e.menue.welches == listeZeitraum {
		e.menue.offen, e.menue.fokusNach = false, nil
	}
	if gtx != nil {
		gtx.Execute(key.FocusCmd{Tag: e})
		return
	}
	b.fokusLeinwand = true
}

// bibliothekNachWechsel: Eine Aufnahme aus der Ansicht ist geöffnet; die Ansicht schließt (ADR-0036 Punkt 4).
func (e *editor) bibliothekNachWechsel() {
	e.bibliothekAktuell()
	e.bibliothekSchliessen(nil)
}

// bibliothekAktuell setzt den grünen Rand der Ansicht auf die offene Aufnahme.
func (e *editor) bibliothekAktuell() {
	if e.bibl.r != nil {
		e.bibl.r.SetzeAktuell(e.offenRel())
	}
}

// bibliothekNachSpeichern: Nach einem eigenen Speichern kann die offene Aufnahme eine neue sein (grüner Rand).
func (e *editor) bibliothekNachSpeichern() {
	if e.bibl.r == nil {
		return
	}
	e.bibl.r.SetzeAktuell(e.offenRel())
	if e.bibl.offen {
		e.bibliothekNeuLesen()
	}
}

// bibliothekNeuLesen liest den Index mit der Anfrage der Ansicht im Hintergrund; läuft schon ein Lesen, wird es
// verworfen und danach neu gelesen.
func (e *editor) bibliothekNeuLesen() {
	b := &e.bibl
	if b.r == nil {
		return
	}
	if b.indexLaeuft {
		b.indexNochmal = true
		return
	}
	b.indexLaeuft = true
	if b.index == nil {
		b.index = make(chan indexErgebnis, 1)
	}
	a := libview.Anfrage(b.suche, b.zeitraum, b.agenten, leisteUhr())
	bib, ch, wecker, abgleich := e.bib.Bibliothek, b.index, e.wecker, b.abgleich
	b.abgleich = false
	go func() {
		if abgleich {
			gleicheAb(bib)
		}
		es, err := bib.Suchen(a)
		ch <- indexErgebnis{es, err}
		if wecker != nil {
			wecker.Anfordern()
		}
	}()
}

// bibliothekAbholen nimmt einen gelesenen Index und das Ende einer Arbeit an (Ereignisschleife); liefert, ob etwas da
// war.
func (e *editor) bibliothekAbholen() bool {
	b := &e.bibl
	da := false
	if b.indexLaeuft {
		select {
		case r := <-b.index:
			da = true
			b.indexLaeuft = false
			switch {
			case b.indexNochmal: // veraltet: die Anfrage hat sich inzwischen geändert
				b.indexNochmal = false
				e.bibliothekNeuLesen()
			case r.err != nil:
				b.indexFehler = true
				diagnoseEditor("Index der Ansicht: %v", r.err)
			default:
				b.indexFehler = false
				b.r.Setze(r.es)
				b.langDruck = -1 // die Stelle zeigt nach dem Neulesen womöglich eine andere Aufnahme (K-3)
				if b.bearbeite != "" && b.r.Stelle(b.bearbeite) < 0 {
					e.feldSchliessen() // die bearbeitete Aufnahme ist nicht mehr da
				}
				if b.fokusAnfang {
					b.fokusAnfang = false
					i := b.r.Stelle(b.r.Aktuell())
					if i < 0 && len(r.es) > 0 {
						i = 0
					}
					b.r.SetzeFokus(i)
					if b.masse.Hoehe > 0 {
						b.r.Zeige(i, b.masse)
					}
				}
			}
		default:
		}
	}
	if b.arbeitLaeuft {
		select {
		case r := <-b.arbeit:
			da = true
			b.arbeitLaeuft = false
			e.bibliothekArbeitFertig(r)
		default:
		}
	}
	return da
}

// bibliothekArbeitFertig meldet das Ende von Papierkorb bzw. Schlagworten und liest Ansicht und Leiste neu.
func (e *editor) bibliothekArbeitFertig(r bibArbeit) {
	switch {
	case r.worteMehrere:
		e.schlagworteMehrereFertig(r)
	case len(r.rels) > 0:
		e.papierkorbMehrereFertig(r)
	case r.papierkorb && errors.Is(r.err, library.ErrIndex):
		// Die Datei liegt im Papierkorb, nur der Index ist nicht nachgeführt (ADR-0016 Nachtrag 6, F-678 Punkt 2): Erfolg
		// melden, beim nächsten Lesen abgleichen.
		e.melde(i18n.T("Moved to the trash. It can be restored from there."), false)
		e.abgleichAnfordern()
	case r.papierkorb && r.err != nil:
		e.melde(fmt.Sprintf(i18n.T("Could not move the capture to the trash: %v"), fehlerGrund(r.err)), true)
		e.abgleichAnfordern() // die Datei fehlt womöglich (F-672)
	case r.papierkorb:
		e.melde(i18n.T("Moved to the trash. It can be restored from there."), false)
	case errors.Is(r.err, library.ErrIndex):
		// Schlagworte geschrieben, nur der Index nicht (wie der Mehrfachweg und der Papierkorb, F-678; die Rettungskopie
		// ist nachgezogen, F-1151): Erfolg melden und abgleichen (F-1153); der Abgleich erneuert die veraltete Indexzeile
		// aus der jüngeren Datei (F-1154).
		e.melde(i18n.T("Keywords saved."), false)
		e.abgleichAnfordern()
	case r.err != nil:
		e.melde(fmt.Sprintf(i18n.T("Could not save the keywords: %v"), fehlerGrund(r.err)), true)
	default:
		e.melde(i18n.T("Keywords saved."), false)
	}
	if e.unten.v != nil {
		e.unten.v.Vergiss(r.rel)
	}
	e.bibliothekNeuLesen()
	e.leisteNeuLesen()
}

// bibliothekFrei meldet, ob Öffnen, Papierkorb und Schlagworte gerade gehen: nicht während des Speicherns, eines
// Wechsels oder einer laufenden Arbeit der Ansicht.
func (e *editor) bibliothekFrei() bool {
	return !e.s.SpeichernLaeuft() && !e.wechsel.laedt && !e.bibl.arbeitLaeuft
}

// bibAbs ist der absolute Pfad der Aufnahme an der Stelle i.
func (e *editor) bibAbs(i int) string {
	return filepath.Join(e.bib.Bibliothek.Orte.Ablage, filepath.FromSlash(e.bibl.r.Eintraege()[i].Pfad))
}

// bibIstOffen meldet, ob die Stelle i die offene Aufnahme ist (grüner Rand oder derselbe Ort über einen Verweis).
func (e *editor) bibIstOffen(i int) bool { return e.bibl.r.IstAktuell(i) || e.istOffen(e.bibAbs(i)) }

// bibOeffne öffnet die Aufnahme an der Stelle i im selben Fenster (Enter, Doppelklick; über wechselAnfrage wie die
// Leiste). Die offene Aufnahme schließt nur die Ansicht. Die Ansicht schließt, sobald die neue Aufnahme übernommen ist
// (uebernimm); scheitert das Speichern oder Laden, bleibt sie offen, und die Statuszeile sagt warum.
func (e *editor) bibOeffne(gtx layout.Context, i int) {
	b := &e.bibl
	if i < 0 || i >= len(b.r.Eintraege()) || !e.bibliothekFrei() {
		return
	}
	if e.bibIstOffen(i) {
		e.bibliothekSchliessen(&gtx)
		return
	}
	e.wechselAnfrage(e.bibAbs(i))
}

// bibPapierkorb legt die Aufnahme mit Fokus in den Papierkorb (Entf); an der offenen wechselt der Editor vorher zu
// einer Nachbarin (papierkorbAnfrage). Ist sie markiert und sind es mehrere, gehen alle markierten (Karte #361).
func (e *editor) bibPapierkorb() {
	b := &e.bibl
	i := b.r.Fokus()
	if i < 0 || i >= len(b.r.Eintraege()) {
		return
	}
	if mehrereMarkiert(b.r.Markierung(), b.r.Eintraege(), b.r.Eintraege()[i].Pfad) != nil {
		e.papierkorbMarkiert(false)
		return
	}
	e.bibPapierkorbEine()
}

// bibPapierkorbEine legt nur die Aufnahme mit Fokus in den Papierkorb (das ✕ gilt immer nur seiner Vorschau).
func (e *editor) bibPapierkorbEine() {
	b := &e.bibl
	i := b.r.Fokus()
	if i < 0 || i >= len(b.r.Eintraege()) {
		return
	}
	offen := e.bibIstOffen(i)
	var nachbarn []string
	if offen {
		nachbarn = e.bibNachbarn(i)
	}
	e.papierkorbAnfrage(b.r.Eintraege()[i].Pfad, offen, nachbarn)
}

// bibNachbarn sind die Aufnahmen, zu denen der Editor wechseln kann, bevor die offene an der Stelle i der vollen Ansicht
// in den Papierkorb geht: die Nachbarinnen in der Ansicht, nach Abstand (nachbarStellen). Zeigt die Ansicht wegen Suche
// oder Zeitraum keine andere, die der Leiste der letzten Aufnahmen (ungefiltert, F-827).
func (e *editor) bibNachbarn(i int) []string {
	b := &e.bibl
	es := b.r.Eintraege()
	rels := make([]string, len(es))
	for j, eintrag := range es {
		rels[j] = eintrag.Pfad
	}
	if n := e.nachbarnIn(rels, i); len(n) > 0 || !e.bibGefiltert() {
		return n
	}
	if e.unten.l == nil {
		return nil
	}
	alle := e.unten.l.Eintraege()
	rels = rels[:0]
	k := -1
	for j, eintrag := range alle {
		rels = append(rels, eintrag.Pfad)
		if e.istOffen(filepath.Join(e.bib.Bibliothek.Orte.Ablage, filepath.FromSlash(eintrag.Pfad))) {
			k = j
		}
	}
	if k < 0 {
		return nil
	}
	return e.nachbarnIn(rels, k)
}

// einzigText sagt, warum die offene Aufnahme nicht in den Papierkorb geht: Es gibt keine andere — oder die volle
// Ansicht zeigt wegen Suche oder Zeitraum keine, und die Leiste kennt keine (F-827).
func (e *editor) einzigText() string {
	if e.bibl.offen && e.bibGefiltert() {
		return i18n.T("No other capture to switch to: clear the search and choose “All dates”, then try again.")
	}
	return i18n.T("This is the only capture: it stays open and is not moved to the trash.")
}

// bibGefiltert meldet, ob Suche oder Zeitraum die volle Ansicht einschränken.
func (e *editor) bibGefiltert() bool {
	return strings.TrimSpace(e.bibl.suche) != "" || e.bibl.zeitraum != libview.ZeitraumAlle
}

// nachbarGrenze ist, wie viele Nachbarinnen der Editor nacheinander zu laden versucht, bevor er die offene Aufnahme
// in den Papierkorb legt (F-827: eine beschädigte oder zu große Nachbarin hält das Wegwerfen sonst auf).
const nachbarGrenze = 8

// nachbarStellen sind die Stellen, die nach dem Wegwerfen der Stelle i von n gezeigt werden können, in dieser
// Reihenfolge: die nächst ältere (rechts davon), dann die nächst neuere, dann die übernächsten, höchstens nachbarGrenze.
func nachbarStellen(i, n int) []int {
	var aus []int
	for d := 1; len(aus) < nachbarGrenze && (i+d < n || i-d >= 0); d++ {
		if i+d < n {
			aus = append(aus, i+d)
		}
		if i-d >= 0 && len(aus) < nachbarGrenze {
			aus = append(aus, i-d)
		}
	}
	return aus
}

// nachbarnIn liefert die absoluten Pfade der Nachbarinnen der Stelle i in rels (relativ zur Ablage, leer: keine
// Aufnahme), ohne die offene.
func (e *editor) nachbarnIn(rels []string, i int) []string {
	var aus []string
	for _, j := range nachbarStellen(i, len(rels)) {
		if rels[j] == "" {
			continue
		}
		abs := filepath.Join(e.bib.Bibliothek.Orte.Ablage, filepath.FromSlash(rels[j]))
		if !e.istOffen(abs) {
			aus = append(aus, abs)
		}
	}
	return aus
}

// papierkorbAnfrage legt die Aufnahme rel (relativ zur Ablage) im Hintergrund in den freedesktop-Papierkorb — für die
// volle Ansicht und die Leiste (Entf und ✕, Karte #312). Während Speichern, Wechsel oder einer anderen Arbeit der
// Ansicht geschieht nichts, die Fußzeile sagt warum.
//
// Die offene Aufnahme (offen) geht den Weg eines Wechsels zur Aufnahme nachbar (absolut): erst Speichern wie Strg+S,
// dann Laden und Übernehmen, erst danach in den Papierkorb (wechselAbholen). So liegt der letzte Stand samt
// Beschriftungen im Papierkorb, und das Fenster zeigt nie eine weggeworfene Datei. Die Zwischenablage berührt das
// nicht: Der Halter (wlclip) und das Fenster halten die kopierten Bytes, nicht die Datei (ADR-0036 Zusatz Karte #347).
// Ohne Nachbarn bleibt die einzige Aufnahme offen.
func (e *editor) papierkorbAnfrage(rel string, offen bool, nachbarn []string) {
	if rel == "" {
		return
	}
	if offen {
		if len(nachbarn) == 0 {
			e.melde(e.einzigText(), false)
			return
		}
		if e.wechselAnfrage(nachbarn[0]) {
			e.wechsel.papierkorb, e.wechsel.weitere = true, nachbarn[1:]
			e.bibl.loeschRuheBis = leisteUhr().Add(loeschRuhe)
		}
		return
	}
	switch {
	case e.s.SpeichernLaeuft():
		e.meldeNebenbei(i18n.T("Saving is still running. Please wait a moment, then try again."), false)
		return
	case e.wechsel.laedt:
		e.meldeNebenbei(i18n.T("Another capture is still loading. Please wait a moment, then try again."), false)
		return
	case e.bibl.arbeitLaeuft:
		e.meldeNebenbei(i18n.T("The library is still working. Please wait a moment, then try again."), false)
		return
	}
	e.bibl.loeschRuheBis = leisteUhr().Add(loeschRuhe)
	// Ein gemerkter Verlauf dieser Aufnahme hielte sonst bis zu 512 MiB für eine Datei im Papierkorb (F-838); scheitert
	// das Verschieben, ist nur der Verlauf weg, die Aufnahme bleibt.
	abs := filepath.Join(e.bib.Bibliothek.Orte.Ablage, filepath.FromSlash(rel))
	e.verlaeufe.vergiss(abs)
	e.ziehKopienVerwerfen(abs) // gezogene Kopien gehen mit in den Papierkorb (F-1283), auch wenn das Verschieben scheitert
	e.bibArbeiten(bibArbeit{papierkorb: true, rel: rel}, func() error {
		_, err := e.bib.Bibliothek.InPapierkorb(rel, leisteUhr())
		return err
	})
}

// langDruckZeit: So lange gedrückt (Finger oder Maus) zeigt eine Vorschau ihr ✕, statt sie zu öffnen (Karte #312).
const langDruckZeit = 500 * time.Millisecond

// loeschRuhe ist die Zeit nach einem Löschen, in der kein ✕ gilt: länger als ein Doppelklick (Kritik K-2).
const loeschRuhe = doppelklickZeit + 200*time.Millisecond

// loeschRuht meldet, ob ein ✕ gerade nicht gilt (kurz nach einem Löschen).
func (e *editor) loeschRuht() bool { return leisteUhr().Before(e.bibl.loeschRuheBis) }

// loeschRuheWecken bestellt ein Bild für das Ende der Ruhe: Sonst erschiene das ✕ der nachgerückten Aufnahme unter dem
// stehenden Zeiger erst mit der nächsten Mausbewegung (Andi, 26.11.2026, Karte #347).
func (e *editor) loeschRuheWecken(gtx layout.Context) {
	if e.loeschRuht() {
		gtx.Execute(op.InvalidateCmd{At: e.bibl.loeschRuheBis})
	}
}

// loeschRahmen ist das ✕ oben rechts in der Vorschau br.
func loeschRahmen(gtx layout.Context, br image.Rectangle) image.Rectangle {
	s, rand := gtx.Dp(20), gtx.Dp(4)
	return image.Rect(br.Max.X-rand-s, br.Min.Y+rand, br.Max.X-rand, br.Min.Y+rand+s)
}

// zeichneLoeschX zeichnet das ✕ in r: dunkles Feld mit Rand, rot unter dem Zeiger.
func zeichneLoeschX(gtx layout.Context, r image.Rectangle, heiss bool) {
	grund := farbeGrund
	if heiss {
		grund = farbeRot
	}
	paint.FillShape(gtx.Ops, farbeNebentext, clip.Rect(r).Op())
	paint.FillShape(gtx.Ops, grund, clip.Rect(r.Inset(gtx.Dp(1))).Op())
	seite := r.Dx() - 2*gtx.Dp(3)
	zeichneSymbol(gtx, icons.Schliessen, r.Min.Add(image.Pt(gtx.Dp(3), gtx.Dp(3))), seite, farbeText, farbeAkzent)
}

// loeschHinweis ist der Hinweis am ✕.
func loeschHinweis() string { return i18n.T("Move to trash (Del)") }

// bibSchlagworteBeginnen öffnet das Feld unter der Kachel mit Fokus (F2); die offene Aufnahme ist ausgenommen: Ihre
// Datei schreibt der Editor beim Speichern selbst, ein zweiter Schreiber dazwischen machte daraus eine neue Aufnahme.
func (e *editor) bibSchlagworteBeginnen() {
	b := &e.bibl
	if b.bearbeite != "" { // das Feld ist schon offen (Menü Bearbeiten): die Eingabe bleibt (F-1147 K-6.7)
		b.ziel = bibZielRaster
		e.bibFeldZeigen()
		return
	}
	i := b.r.Fokus()
	if i < 0 || i >= len(b.r.Eintraege()) || !e.bibliothekFrei() {
		return
	}
	es := b.r.Eintraege()[i]
	if rels := mehrereMarkiert(b.r.Markierung(), b.r.Eintraege(), es.Pfad); rels != nil {
		e.bibSchlagworteMehrereBeginnen(i, rels) // markiert: für alle markierten (Karte #373 Teil c)
		return
	}
	if e.bibIstOffen(i) {
		e.melde(i18n.T("The keywords of the open capture cannot be changed here. Open another one first."), false)
		return
	}
	b.ziel, b.bearbeite, b.worte, b.mehrere = bibZielRaster, es.Pfad, libview.SchlagwortText(es.Schlagworte), nil
}

// bibSchlagworteUebernehmen schreibt die Schlagworte des offenen Felds (Enter) im Hintergrund.
func (e *editor) bibSchlagworteUebernehmen() {
	b := &e.bibl
	rel, worte := b.bearbeite, libview.ZerlegeSchlagworte(b.worte)
	if rel == "" {
		return
	}
	if !e.bibliothekFrei() {
		// Speichern, Wechsel oder eine andere Arbeit läuft: das Feld bleibt offen mit der Eingabe, statt sie still zu
		// verwerfen (F-678 Punkt 1); Enter danach übernimmt.
		e.melde(i18n.T("Please wait a moment, then press Enter again."), false)
		return
	}
	if b.mehrere != nil {
		e.bibSchlagworteMehrereUebernehmen()
		return
	}
	b.bearbeite = ""
	e.bibArbeiten(bibArbeit{rel: rel}, func() error {
		setze := func() error {
			_, err := e.bib.Bibliothek.SetzeSchlagworte(rel, worte)
			return err
		}
		if um := e.bib.UmDatei; um != nil {
			// Die Rettungskopie dieser Aufnahme bleibt anwendbar, obwohl die Datei neu geschrieben wird (F-703).
			return um(filepath.Join(e.bib.Bibliothek.Orte.Ablage, filepath.FromSlash(rel)), setze)
		}
		return setze()
	})
}

// bibArbeiten führt f in einer Goroutine aus; das Ergebnis holt bibliothekAbholen.
func (e *editor) bibArbeiten(a bibArbeit, f func() error) {
	e.bibArbeitenMit(a, func(a *bibArbeit) { a.err = f() })
}

// bibArbeitenMit führt f in einer Goroutine aus; f trägt sein Ergebnis in a ein (Papierkorb mehrerer, Karte #361).
func (e *editor) bibArbeitenMit(a bibArbeit, f func(*bibArbeit)) {
	b := &e.bibl
	if b.arbeit == nil {
		b.arbeit = make(chan bibArbeit, 1)
	}
	b.arbeitLaeuft = true
	ch, wecker := b.arbeit, e.wecker
	go func() {
		f(&a)
		ch <- a
		if wecker != nil {
			wecker.Anfordern()
		}
	}()
}

// bibliothekArbeitAbwarten wartet beim Zerstören höchstens frist auf eine laufende Arbeit der Ansicht (Schlagworte,
// Papierkorb), damit das Schreiben nicht mit dem Prozessende abreißt (F-708). Das Ergebnis zählt nicht mehr: Das Fenster
// ist zu, es gibt nichts mehr zu melden.
func (e *editor) bibliothekArbeitAbwarten(frist time.Duration) {
	b := &e.bibl
	if !b.arbeitLaeuft {
		return
	}
	if b.abbruch != nil { // Schlagworte vieler: nach der laufenden Aufnahme anhalten, statt mitten in einer abzureißen
		b.abbruch.Store(true)
	}
	t := time.NewTimer(frist)
	defer t.Stop()
	select {
	case <-b.arbeit:
		b.arbeitLaeuft = false
	case <-t.C:
	}
}

// bibZeitraumListe öffnet die Auswahl des Zeitraums über die Liste des Menüs (wie die Felder der Fußzeile); per
// Tastatur steht der Fokus auf dem gewählten Zeitraum.
func (e *editor) bibZeitraumListe(perTaste bool) {
	e.menueOeffne(listeZeitraum, perTaste)
	if !perTaste || !e.menue.offen {
		return
	}
	for j, z := range libview.Zeitraeume {
		if z == e.bibl.zeitraum {
			e.menue.cursor, e.menue.fokusNach = j, &e.menue.eintraege[j]
		}
	}
}

// zeitraumListe sind die Einträge der Auswahl des Zeitraums (menueEintraegeVon).
func (e *editor) zeitraumListe() []menueEintrag {
	var en []menueEintrag
	for _, z := range libview.Zeitraeume {
		en = append(en, menueEintrag{hatZeitraum: true, zeitraum: z, text: z.Text(), an: true, aktiv: z == e.bibl.zeitraum})
	}
	return en
}

// bibSetzeZeitraum übernimmt einen Zeitraum aus der Liste.
func (e *editor) bibSetzeZeitraum(z libview.Zeitraum) {
	if e.bibl.zeitraum != z {
		e.bibl.zeitraum = z
		e.bibliothekNeuLesen()
	}
}

// bibliothekErlaubt meldet, ob die Handlung a bei offener Ansicht wirkt (Menü und Kürzel). Alles, was das Bild oder die
// Leisten darunter ändert, wirkt nicht (ADR-0036 Punkt 4).
func bibliothekErlaubt(a aktion) bool {
	switch a {
	case aktSpeichern, aktSpeichernUnter, aktNeueAufnahme, aktNeueAufnahme3, aktNeueAufnahme5, aktNeueAufnahme10, aktNeueLangeSeite, aktEinstellungen, aktSchliessen, aktBibliothek, aktTastenkuerzel, aktUeber, aktNeuAusZwischenablage, aktMauszeiger,
		aktBibOeffnen, aktBibSchlagworte, aktBibPapierkorb, aktBibSuchen, aktBibExport:
		return true
	}
	return false
}

// bibliothekMenue passt die Einträge des Menüs i an die offene Ansicht an: Bearbeiten bedient das Raster, alles
// übrige, was das Bild ändert, ist grau mit Erklärung (ADR-0026 Nachtrag 8).
func (e *editor) bibliothekMenue(i int, en []menueEintrag) []menueEintrag {
	if i == menueBearbeiten {
		return e.bibliothekBearbeiten()
	}
	for j := range en {
		if en[j].hatWerkzeug || !bibliothekErlaubt(en[j].akt) {
			en[j].an = false
			en[j].erklaerung = i18n.T("Not available in the library. Esc returns to the image.")
		}
	}
	return en
}

// bibliothekBearbeiten ist das Menü Bearbeiten bei offener Ansicht: Öffnen, Schlagworte, Papierkorb, Suchen.
func (e *editor) bibliothekBearbeiten() []menueEintrag {
	b := &e.bibl
	i := b.r.Fokus()
	da := i >= 0 && i < len(b.r.Eintraege()) && e.bibliothekFrei()
	offen := da && e.bibIstOffen(i)
	grau := ""
	if offen {
		grau = i18n.T("This is the open capture. Open another one first.")
	}
	einzigGrau := ""
	papierkorb, offenPK := i18n.T("Move to trash"), offen
	if da {
		if mehrere := mehrereMarkiert(b.r.Markierung(), b.r.Eintraege(), b.r.Eintraege()[i].Pfad); mehrere != nil {
			// Die Markierung geht als Ganzes (Karte #361 Punkt 5); bleibt die offene als einzige, gehen die übrigen.
			papierkorb = fmt.Sprintf(i18n.N("Move %d capture to trash", "Move %d captures to trash", len(mehrere)), len(mehrere))
			offenPK = false
		}
	}
	if offenPK && len(e.bibNachbarn(i)) == 0 {
		einzigGrau = e.einzigText()
	}
	return []menueEintrag{
		{akt: aktBibOeffnen, text: i18n.T("Open"), an: da, kuerzel: tastenName(key.Filter{Name: key.NameReturn})},
		{akt: aktBibSchlagworte, text: i18n.T("Edit keywords"), an: da && !offen, erklaerung: grau,
			kuerzel: tastenName(key.Filter{Name: key.NameF2}), gruppe: true},
		// Die offene geht mit Wechsel zur Nachbarin in den Papierkorb (Karte #347); nur die einzige bleibt.
		{akt: aktBibPapierkorb, text: papierkorb, an: da && (!offenPK || einzigGrau == ""), erklaerung: einzigGrau,
			kuerzel: tastenName(key.Filter{Name: key.NameDeleteForward})},
		e.bibExportEintrag(),
		{akt: aktBibSuchen, text: i18n.T("Search by keyword"), an: true,
			kuerzel: tastenName(key.Filter{Name: "F", Required: key.ModShortcut}), gruppe: true},
	}
}

// bibliothekFilter sind die Tasten der Ansicht. Sie gelten ohne Fokusbindung wie die der Einstellungstafel, damit keine
// in die Leinwand gerät; was hier fehlt, filtert tasten (nur F10 und erlaubte Kürzel).
func (e *editor) bibliothekFilter() []event.Filter {
	f := []event.Filter{key.FocusFilter{Target: &e.bibl}}
	for _, n := range []key.Name{key.NameEscape, key.NameReturn, key.NameEnter, key.NameTab} {
		f = append(f, key.Filter{Name: n, Optional: key.ModShift})
	}
	// Pfeile, Pos1, Ende und Bild↑/↓ auch mit Umschalt: Bereich markieren (Karte #361 Punkt 3).
	for _, n := range []key.Name{key.NameUpArrow, key.NameDownArrow, key.NameLeftArrow, key.NameRightArrow,
		key.NameHome, key.NameEnd, key.NamePageUp, key.NamePageDown} {
		f = append(f, key.Filter{Name: n, Optional: key.ModShift})
	}
	for _, n := range []key.Name{key.NameDeleteForward, key.NameDeleteBackward, key.NameF2} {
		f = append(f, key.Filter{Name: n})
	}
	return append(f, key.Filter{Name: "F", Required: key.ModShortcut},
		key.Filter{Name: key.NameSpace, Required: key.ModShortcut}, key.Filter{Name: "A", Required: key.ModShortcut})
}

// bibliothekAuswerten verarbeitet Klicks, Mausrad und Tasten der offenen Ansicht; läuft im Bild vor feldTasten und
// tasten.
func (e *editor) bibliothekAuswerten(gtx layout.Context) {
	b := &e.bibl
	if b.fokusLeinwand {
		b.fokusLeinwand = false
		if !b.offen {
			gtx.Execute(key.FocusCmd{Tag: e})
		}
	}
	if !b.offen {
		return
	}
	e.bibliothekZeiger(gtx)
	if b.sucheKnopf.Clicked(gtx) {
		b.ziel, b.bearbeite = bibZielSuche, ""
	}
	if b.zeitraumKnopf.Clicked(gtx) {
		b.ziel, b.bearbeite = bibZielZeitraum, ""
		e.bibZeitraumListe(false)
	}
	if b.agentenKnopf.Clicked(gtx) {
		b.ziel, b.bearbeite = bibZielAgenten, ""
		b.agenten = !b.agenten
		e.bibliothekNeuLesen()
	}
	if b.zurueckKnopf.Clicked(gtx) {
		e.bibliothekSchliessen(&gtx)
		return
	}
	if e.tafelOffen() || e.hilfeOffen || e.menue.offen {
		// Tafel, Hilfe oder Menü darüber bedienen ihre Tasten selbst (einstellungenAuswerten, tasten). Das Fokusziel der
		// Ansicht bleibt angemeldet, damit der Fokus nach dem Schließen hierher zurückkann.
		for {
			if _, ok := gtx.Event(key.FocusFilter{Target: b}); !ok {
				return
			}
		}
	}
	if !gtx.Focused(b) {
		gtx.Execute(key.FocusCmd{Tag: b})
	}
	filter := e.bibliothekFilter()
	for {
		ev, ok := gtx.Event(filter...)
		if !ok {
			return
		}
		switch ev := ev.(type) {
		case key.EditEvent:
			e.bibliothekTippe(ev.Text)
		case key.Event:
			if ev.State == key.Press {
				e.bibliothekTaste(gtx, ev)
				if !b.offen || e.menue.offen {
					return // geschlossen bzw. die Liste des Zeitraums bedient tasten
				}
			}
		}
		gtx.Execute(op.InvalidateCmd{})
	}
}

// bibliothekZeiger: Mausrad rollt, ein Klick setzt den Fokus auf die Kachel, ein Doppelklick öffnet sie; der Zeiger
// über einer Kachel zeigt ihren Hinweis.
func (e *editor) bibliothekZeiger(gtx layout.Context) {
	b := &e.bibl
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: &b.flaeche, Kinds: pointer.Press | pointer.Release | pointer.Scroll |
			pointer.Move | pointer.Enter | pointer.Leave | pointer.Drag | pointer.Cancel,
			ScrollY: pointer.ScrollRange{Min: -1 << 20, Max: 1 << 20}})
		if !ok {
			return
		}
		pe, ok := ev.(pointer.Event)
		if !ok {
			continue
		}
		stelle := b.r.Treffer(pe.Position.Round().Sub(b.sicht.Min), b.masse)
		switch pe.Kind {
		case pointer.Scroll:
			b.r.Rad(pe.Scroll.Y, b.masse)
		case pointer.Move, pointer.Enter:
			b.ueber, b.zeiger = stelle, pe.Position.Round()
			if stelle != b.langDruck {
				b.langDruck = -1
			}
		case pointer.Leave:
			b.ueber = -1
		case pointer.Drag:
			if b.zdruck.ueberSchwelle(pe.Position, float32(gtx.Dp(ziehSchwelleDp))) {
				z := b.zdruck
				b.zdruck, b.druckStelle, b.letzteKachel = ziehDruck{}, -1, -1
				if z.stelle < len(b.r.Eintraege()) && b.r.Eintraege()[z.stelle].Pfad == z.pfad {
					e.ziehenVorschauen(e.bibZiehPfade(z.stelle))
				}
			}
		case pointer.Cancel:
			b.zdruck, b.druckStelle = ziehDruck{}, -1
		case pointer.Release:
			if z := b.zdruck; z.leeren && z.stelle < len(b.r.Eintraege()) && b.r.Eintraege()[z.stelle].Pfad == z.pfad {
				b.r.Markierung().Leere() // Klick ohne Ziehen auf eine markierte Kachel
				b.r.Markierung().SetzeAnker(b.r.Eintraege()[z.stelle].Pfad)
			}
			b.zdruck = ziehDruck{}
			// Langer Druck auf derselben Kachel zeigt ihr ✕ (Finger: kein Zeiger, der darüber steht; Karte #312).
			if stelle >= 0 && stelle == b.druckStelle && pe.Time-b.druckZeit >= langDruckZeit {
				b.langDruck = stelle
			}
			b.druckStelle = -1
		case pointer.Press:
			if pe.Buttons == pointer.ButtonSecondary && stelle >= 0 { // Kontextmenü der Vorschau (ADR-0038 Punkt 3)
				e.bibKontext(gtx, stelle, pe.Position.Round(), false)
				continue
			}
			if pe.Buttons != pointer.ButtonPrimary {
				continue
			}
			if stelle >= 0 && e.bibLoeschTreffer(stelle, pe.Position.Round()) && !e.loeschRuht() {
				b.r.SetzeFokus(stelle)
				b.langDruck, b.letzteKachel = -1, -1
				e.bibPapierkorbEine() // das ✕ gilt nur seiner Vorschau, auch wenn sie markiert ist (Karte #361 Punkt 5)
				continue
			}
			b.druckStelle, b.druckZeit = stelle, pe.Time
			if stelle >= 0 && b.bearbeite == "" && pe.Modifiers&(key.ModShortcut|key.ModShift) == 0 {
				b.zdruck = ziehDruck{an: true, stelle: stelle, pfad: b.r.Eintraege()[stelle].Pfad, start: pe.Position}
			}
			if b.bearbeite != "" && stelle >= 0 && b.r.Eintraege()[stelle].Pfad == b.bearbeite &&
				pe.Modifiers&(key.ModShortcut|key.ModShift) == 0 {
				// Klick auf die Kachel mit dem Feld (auch ins Feld): Fokus, sonst nichts — die Markierung, für die das
				// Feld gilt, bleibt stehen, und ein zweiter Klick öffnet nicht (F-1150 V-3).
				b.ziel = bibZielRaster
				gtx.Execute(key.FocusCmd{Tag: b})
				b.letzteKachel = -1
				b.r.SetzeFokus(stelle)
				continue
			}
			if b.bearbeite != "" && (stelle < 0 || b.r.Eintraege()[stelle].Pfad != b.bearbeite) {
				e.feldSchliessen() // Klick woanders bricht die Bearbeitung ab
			}
			b.ziel = bibZielRaster
			gtx.Execute(key.FocusCmd{Tag: b})
			if stelle < 0 {
				if pe.Modifiers&(key.ModShortcut|key.ModShift) == 0 {
					b.r.Markierung().Leere() // Klick ins Leere hebt die Markierung auf
				}
				continue
			}
			if rel := b.r.Eintraege()[stelle].Pfad; b.zdruck.an && b.r.Markierung().Enthaelt(rel) {
				b.zdruck.leeren = true // die Markierung bleibt bis zum Loslassen (ADR-0061 Punkt 2)
			} else if markiereKlick(b.r.Markierung(), b.r.Eintraege(), rel, pe.Modifiers) {
				// Strg/Umschalt markiert und öffnet nie, auch nicht als zweiter Druck (Karte #361 Punkt 2).
				b.r.SetzeFokus(stelle)
				b.letzteKachel = -1
				continue
			}
			b.r.SetzeFokus(stelle)
			// Doppelklick wie auf der Leinwand: zweiter Druck auf dieselbe Kachel innerhalb der Doppelklick-Zeit.
			doppel := stelle == b.letzteKachel && pe.Time-b.letzterKlick <= doppelklickZeit
			b.letzteKachel, b.letzterKlick = stelle, pe.Time
			if doppel {
				b.letzteKachel = -1
				e.bibOeffne(gtx, stelle)
			}
		}
	}
}

// bibLoeschTreffer meldet, ob p (Fensterpixel) auf dem ✕ der Stelle i liegt, wie es beim letzten Zeichnen stand.
func (e *editor) bibLoeschTreffer(i int, p image.Point) bool {
	b := &e.bibl
	j := i - b.von
	return j >= 0 && j < len(b.loesch) && p.In(b.loesch[j])
}

// bibliothekTippe nimmt getippten Text an: ins Schlagwortfeld, sonst ins Suchfeld, wenn es den Fokus hat.
func (e *editor) bibliothekTippe(text string) {
	b := &e.bibl
	switch {
	case b.bearbeite != "":
		b.worte = libview.Tippe(b.worte, text)
		e.bibFeldZeigen()
	case b.ziel == bibZielSuche:
		if neu := libview.Tippe(b.suche, text); neu != b.suche {
			b.suche = neu
			e.bibliothekNeuLesen()
		}
	}
}

// bibliothekTaste behandelt eine gedrückte Taste der Ansicht (ADR-0036 Punkt 4).
func (e *editor) bibliothekTaste(gtx layout.Context, k key.Event) {
	b := &e.bibl
	enter := k.Name == key.NameReturn || k.Name == key.NameEnter
	// Export mehrerer anhalten (ADR-0055 Punkt 5); Esc im Schlagwort- oder Suchfeld gehört dem Feld (Kritik 7eb99f1 K-6).
	if k.Name == key.NameEscape && b.bearbeite == "" && b.ziel != bibZielSuche && e.exportMehrereEsc() {
		return
	}
	if k.Name == key.NameEscape && b.abbruch != nil && b.arbeitLaeuft { // Schlagworte vieler anhalten (F-1142)
		b.abbruch.Store(true)
		e.meldeNebenbei(i18n.T("Stopping after the current capture…"), false) // haltend bleibt (Kritik 7eb99f1 K-2)
		return
	}
	if b.bearbeite != "" { // Schlagwortfeld offen: Enter übernimmt, Esc bricht ab, sonst wirkt nichts
		e.bibFeldZeigen() // weggerollt: jede Taste holt das Feld zurück ins Bild (F-1147 K-5)
		switch {
		case enter:
			e.bibSchlagworteUebernehmen()
		case k.Name == key.NameEscape:
			e.feldSchliessen()
		case k.Name == key.NameDeleteBackward:
			b.worte = libview.Zurueck(b.worte)
		}
		return
	}
	switch {
	case k.Name == "F" && k.Modifiers.Contain(key.ModShortcut):
		b.ziel = bibZielSuche
		return
	case k.Name == key.NameTab:
		schritt := 1
		if k.Modifiers.Contain(key.ModShift) {
			schritt = bibZiele - 1
		}
		b.ziel = (b.ziel + schritt) % bibZiele
		if b.ziel == bibZielRaster && b.r.Fokus() < 0 {
			b.r.SetzeFokus(b.r.Bewege(-1, libview.SchrittAnfang, b.masse))
		}
		return
	case k.Name == key.NameEscape:
		if b.r.Markierung().Anzahl() > 0 { // erst die Markierung, ein weiteres Esc schließt (Karte #361 Punkt 3)
			b.r.Markierung().Leere()
			return
		}
		e.bibliothekSchliessen(&gtx)
		return
	}
	switch b.ziel {
	case bibZielSuche:
		switch {
		case k.Name == key.NameDeleteBackward:
			if b.suche != "" {
				b.suche = libview.Zurueck(b.suche)
				e.bibliothekNeuLesen()
			}
		case enter, k.Name == key.NameDownArrow:
			b.ziel = bibZielRaster
			if b.r.Fokus() < 0 {
				b.r.SetzeFokus(b.r.Bewege(-1, libview.SchrittAnfang, b.masse))
			}
		}
	case bibZielZeitraum:
		if enter || k.Name == key.NameDownArrow {
			e.bibZeitraumListe(true)
		}
	case bibZielAgenten:
		if enter {
			b.agenten = !b.agenten
			e.bibliothekNeuLesen()
		}
	case bibZielZurueck:
		if enter {
			e.bibliothekSchliessen(&gtx)
		}
	case bibZielRaster:
		e.bibliothekRasterTaste(gtx, k)
	}
}

// bibliothekRasterTaste: Pfeile, Pos1, Ende, Bild↑/↓ wandern; Enter öffnet, Entf legt in den Papierkorb, F2 bearbeitet
// die Schlagworte.
func (e *editor) bibliothekRasterTaste(gtx layout.Context, k key.Event) {
	b := &e.bibl
	if e.bibMarkierTaste(k) {
		return
	}
	var s libview.Schritt
	switch k.Name {
	case key.NameReturn, key.NameEnter:
		e.bibOeffne(gtx, b.r.Fokus())
		return
	case key.NameDeleteForward:
		e.bibPapierkorb()
		return
	case key.NameF2:
		e.bibSchlagworteBeginnen()
		return
	case key.NameLeftArrow:
		s = libview.SchrittLinks
	case key.NameRightArrow:
		s = libview.SchrittRechts
	case key.NameUpArrow:
		s = libview.SchrittHoch
	case key.NameDownArrow:
		s = libview.SchrittRunter
	case key.NameHome:
		s = libview.SchrittAnfang
	case key.NameEnd:
		s = libview.SchrittEnde
	case key.NamePageUp:
		s = libview.SchrittSeiteHoch
	case key.NamePageDown:
		s = libview.SchrittSeiteRunter
	default:
		return
	}
	if ziel := b.r.Bewege(b.r.Fokus(), s, b.masse); ziel >= 0 {
		m, es := b.r.Markierung(), b.r.Eintraege()
		if k.Modifiers == key.ModShift { // Umschalt+Pfeil markiert vom Anker bis zum Fokus (Karte #361 Punkt 3)
			if m.Anker() == "" && b.r.Fokus() >= 0 {
				m.SetzeAnker(es[b.r.Fokus()].Pfad)
			}
			m.Bereich(es, es[ziel].Pfad, false)
		} else {
			m.SetzeAnker(es[ziel].Pfad)
		}
		b.r.SetzeFokus(ziel)
		b.r.Zeige(ziel, b.masse)
	}
}

// bibMarkierTaste: Strg+Leertaste schaltet die Kachel mit Fokus, Strg+A markiert alle gezeigten (Karte #361 Punkt 3).
func (e *editor) bibMarkierTaste(k key.Event) bool {
	b := &e.bibl
	es := b.r.Eintraege()
	switch {
	case k.Name == key.NameSpace && k.Modifiers == key.ModShortcut:
		if i := b.r.Fokus(); i >= 0 && i < len(es) {
			b.r.Markierung().Umschalte(es[i].Pfad)
		}
	case k.Name == "A" && k.Modifiers == key.ModShortcut:
		b.r.Markierung().Alle(es)
	default:
		return false
	}
	return true
}

// --- Zeichnen ---

// bibText misst s (eine Zeile, höchstens breite Pixel) und liefert den gemessenen Text.
func (e *editor) bibText(gtx layout.Context, s string, sp unit.Sp, c color.NRGBA, breite int, fett bool) schreiber {
	return e.tafelText(gtx, s, sp, c, max(1, breite), 1, fett)
}

// ring zeichnet den Tastaturfokus: 2 dp orange außen (corporate-design.md §6).
func bibRing(gtx layout.Context, r image.Rectangle) {
	paint.FillShape(gtx.Ops, farbeAkzent, clip.Stroke{Path: clip.Rect(r.Inset(-gtx.Dp(3))).Path(), Width: float32(gtx.Dp(2))}.Op())
}

// bibKopfHoehe ist die Höhe des Kopfs für die Fensterbreite.
func bibKopfHoehe(gtx layout.Context) int {
	if gtx.Constraints.Max.X >= gtx.Dp(bibKopfEinzeilg) {
		return gtx.Dp(bibKopfDp)
	}
	return gtx.Dp(bibKopfZweiDp)
}

// zeichneBibliothek zeichnet die Ansicht in r (zwischen Menüzeile und Fußzeile, Fensterpixel).
func (e *editor) zeichneBibliothek(gtx layout.Context, r image.Rectangle) {
	b := &e.bibl
	paint.FillShape(gtx.Ops, farbeFenster, clip.Rect(r).Op())
	// Zuunterst das Ziel der Ansicht selbst: Gio gibt den Tastaturfokus nur einem Ziel, das im Bild steht; darüber
	// liegende Knöpfe und das Raster bekommen ihre Zeigerereignisse weiter.
	ganz := clip.Rect(r).Push(gtx.Ops)
	event.Op(gtx.Ops, b)
	ganz.Pop()
	kopf := bibKopfHoehe(gtx)
	e.zeichneBibliothekKopf(gtx, image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+kopf))
	paint.FillShape(gtx.Ops, farbeLinie, clip.Rect(image.Rect(r.Min.X, r.Min.Y+kopf-gtx.Dp(1), r.Max.X, r.Min.Y+kopf)).Op())
	sicht := image.Rect(r.Min.X, r.Min.Y+kopf, r.Max.X, max(r.Min.Y+kopf, r.Max.Y))
	b.sicht = sicht
	b.masse = libview.RasterMasse{Rand: gtx.Dp(bibRandDp), Oben: gtx.Dp(bibObenDp), KachelB: gtx.Dp(bibKachelB),
		KachelH: gtx.Dp(bibBildH + bibTextH), LueckeX: gtx.Dp(bibLueckeX), LueckeY: gtx.Dp(bibLueckeY),
		Kopf: gtx.Dp(bibMonatDp), Breite: sicht.Dx(), Hoehe: sicht.Dy()}
	e.zeichneBibliothekRaster(gtx)
	b.hinweis = e.bibliothekHinweis()
}

// zeichneBibliothekKopf zeichnet Titel, Suchfeld, Zeitraum, Schalter und „Back to image“; in schmalen Fenstern in zwei
// Zeilen ohne Titel.
func (e *editor) zeichneBibliothekKopf(gtx layout.Context, r image.Rectangle) {
	b := &e.bibl
	dp := gtx.Dp
	fh := dp(30)
	zweiZeilen := r.Dx() < dp(bibKopfEinzeilg)
	b.kopfZweiZeil = zweiZeilen
	y1 := r.Min.Y + (dp(bibKopfDp)-fh)/2
	y2 := y1
	if zweiZeilen {
		y1 = r.Min.Y + dp(10)
		y2 = y1 + fh + dp(12)
	}
	// Zurück rechts in der ersten Zeile.
	zt := e.bibText(gtx, i18n.T("Back to image"), unit.Sp(14), farbeText, r.Dx()/3, false)
	zb := zt.groesse.X + dp(32)
	zr := image.Rect(r.Max.X-dp(bibRandDp)-zb, y1-dp(2), r.Max.X-dp(bibRandDp), y1+fh+dp(2))
	g := farbeLinie
	if b.zurueckKnopf.Hovered() {
		g = farbeGrund
	}
	paint.FillShape(gtx.Ops, g, clip.Rect(zr).Op())
	zt.setze(gtx, zr.Min.Add(zr.Size().Sub(zt.groesse).Div(2)))
	if b.ziel == bibZielZurueck {
		bibRing(gtx, zr)
	}
	tafelKnopf(gtx, &b.zurueckKnopf, zr)
	b.zurueckRahmen = zr

	x := r.Min.X + dp(bibRandDp)
	if !zweiZeilen {
		ti := e.bibText(gtx, i18n.T("Library"), unit.Sp(17), farbeText, dp(130), true)
		ti.setze(gtx, image.Pt(x, r.Min.Y+(dp(bibKopfDp)-ti.groesse.Y)/2))
		x += dp(146)
	}
	// Suchfeld
	sb := dp(bibSucheDp)
	if zweiZeilen {
		sb = max(dp(80), zr.Min.X-dp(16)-x)
	}
	sr := image.Rect(x, y1, x+sb, y1+fh)
	paint.FillShape(gtx.Ops, farbeGrund, clip.Rect(sr).Op())
	rand := farbeLinie
	if b.ziel == bibZielSuche {
		rand = farbeAkzent
	}
	paint.FillShape(gtx.Ops, rand, clip.Stroke{Path: clip.Rect(sr).Path(), Width: float32(dp(1))}.Op())
	b.gezeigteSuche = b.suche
	if b.suche == "" {
		ph := e.bibText(gtx, i18n.T("Search by keyword …"), unit.Sp(14), farbeNebentext, sr.Dx()-dp(20), false)
		ph.setze(gtx, image.Pt(sr.Min.X+dp(10), sr.Min.Y+(fh-ph.groesse.Y)/2))
		if b.ziel == bibZielSuche {
			e.bibMarke(gtx, image.Pt(sr.Min.X+dp(10), sr.Min.Y+dp(7)), fh-dp(14))
		}
	} else {
		st := e.bibText(gtx, b.suche, unit.Sp(14), farbeText, sr.Dx()-dp(24), false)
		st.setze(gtx, image.Pt(sr.Min.X+dp(10), sr.Min.Y+(fh-st.groesse.Y)/2))
		if b.ziel == bibZielSuche {
			e.bibMarke(gtx, image.Pt(sr.Min.X+dp(11)+st.groesse.X, sr.Min.Y+dp(7)), fh-dp(14))
		}
	}
	tafelKnopf(gtx, &b.sucheKnopf, sr)
	b.suchRahmen = sr
	// Zeitraum
	x2 := sr.Max.X + dp(16)
	if zweiZeilen {
		x2 = r.Min.X + dp(bibRandDp)
	}
	tr := image.Rect(x2, y2, x2+dp(bibZeitraumDp), y2+fh)
	paint.FillShape(gtx.Ops, farbeGrund, clip.Rect(tr).Op())
	paint.FillShape(gtx.Ops, farbeLinie, clip.Stroke{Path: clip.Rect(tr).Path(), Width: float32(dp(1))}.Op())
	zz := e.bibText(gtx, b.zeitraum.Text(), unit.Sp(14), farbeText, tr.Dx()-dp(40), false)
	zz.setze(gtx, image.Pt(tr.Min.X+dp(10), tr.Min.Y+(fh-zz.groesse.Y)/2))
	zeichneAufklappPfeil(gtx, image.Pt(tr.Max.X-dp(15), tr.Min.Y+fh/2), farbeText)
	if b.ziel == bibZielZeitraum {
		bibRing(gtx, tr)
	}
	tafelKnopf(gtx, &b.zeitraumKnopf, tr)
	b.zeitRahmen = tr
	// Schalter
	q := dp(20)
	kx := tr.Max.X + dp(20)
	kr := image.Rect(kx, y2+(fh-q)/2, kx+q, y2+(fh-q)/2+q)
	at := e.bibText(gtx, i18n.T("Show agent captures"), unit.Sp(14), farbeText, max(dp(40), r.Max.X-kr.Max.X-dp(24)), false)
	if !zweiZeilen {
		at = e.bibText(gtx, i18n.T("Show agent captures"), unit.Sp(14), farbeText, max(dp(40), zr.Min.X-kr.Max.X-dp(24)), false)
	}
	zeichneKaestchen(gtx, kr, b.agenten)
	at.setze(gtx, image.Pt(kr.Max.X+dp(10), y2+(fh-at.groesse.Y)/2))
	ar := image.Rect(kr.Min.X, y2, kr.Max.X+dp(10)+at.groesse.X+dp(4), y2+fh)
	if b.ziel == bibZielAgenten {
		bibRing(gtx, kr)
	}
	tafelKnopf(gtx, &b.agentenKnopf, ar)
	b.agentenRahmen = ar
}

// bibMarke zeichnet die Einfügemarke eines Eingabefelds (2 dp breit) ab p, h hoch.
func (e *editor) bibMarke(gtx layout.Context, p image.Point, h int) {
	paint.FillShape(gtx.Ops, farbeText, clip.Rect(image.Rect(p.X, p.Y, p.X+gtx.Dp(2), p.Y+h)).Op())
}

// zeichneBibliothekRaster zeichnet Monatsüberschriften, Kacheln und den Rollbalken im Raster b.sicht.
func (e *editor) zeichneBibliothekRaster(gtx layout.Context) {
	b := &e.bibl
	dp := gtx.Dp
	sicht, m := b.sicht, b.masse
	b.kacheln, b.von, b.bis, b.feldRahmen, b.gezeigteWorte = nil, 0, 0, image.Rectangle{}, ""
	// Das Zeigerziel steht im Ausschnitt des Rasters vor den Kacheln (wie die Leiste, Lehre aus F-598).
	c := clip.Rect(sicht).Push(gtx.Ops)
	event.Op(gtx.Ops, &b.flaeche)
	pointer.CursorDefault.Add(gtx.Ops)
	es := b.r.Eintraege()
	b.leerText = ""
	if len(es) == 0 {
		switch {
		case b.indexLaeuft:
		case b.indexFehler:
			b.leerText = i18n.T("The library index could not be read.")
		case b.suche != "" || b.zeitraum != libview.ZeitraumAlle:
			b.leerText = i18n.T("No captures match the search.")
		default:
			b.leerText = i18n.T("No captures in the library yet.")
		}
		if b.leerText != "" {
			t := e.bibText(gtx, b.leerText, unit.Sp(14), farbeNebentext, sicht.Dx()-2*m.Rand, false)
			t.setze(gtx, image.Pt(sicht.Min.X+m.Rand, sicht.Min.Y+m.Oben+dp(8)))
		}
		c.Pop()
		b.ops = nil
		return
	}
	gv, gb := b.r.SichtbareGruppen(m)
	for g := gv; g < gb; g++ {
		gr := b.r.Gruppen()[g]
		t := e.bibText(gtx, libview.MonatTitel(gr), unit.Sp(12), farbeNebentext, sicht.Dx()-2*m.Rand, true)
		t.setze(gtx, image.Pt(sicht.Min.X+m.Rand, sicht.Min.Y+b.r.KopfLage(g, m)+dp(6)))
	}
	b.von, b.bis = b.r.Sichtbar(m)
	jetzt := leisteUhr()
	neueOps := map[string]leisteBild{}
	if e.unten.v != nil {
		e.unten.v.Runde() // Aufträge weggerollter Vorschauen verfallen (F-669)
	}
	fokus := b.r.Fokus()
	b.loesch = b.loesch[:0]
	e.loeschRuheWecken(gtx)
	for i := b.von; i < b.bis; i++ {
		kr := b.r.Lage(i, m).Add(sicht.Min)
		br := image.Rect(kr.Min.X, kr.Min.Y, kr.Max.X, kr.Min.Y+dp(bibBildH))
		b.kacheln = append(b.kacheln, br)
		eintrag := es[i]
		zeichneVorschau(gtx, e.unten.v, b.ops, eintrag.Pfad, br, neueOps)
		aktuell := b.r.IstAktuell(i)
		switch {
		case aktuell:
			paint.FillShape(gtx.Ops, farbeAuswahl, clip.Stroke{Path: clip.Rect(br.Inset(dp(1))).Path(),
				Width: float32(dp(2))}.Op())
		case i == b.ueber:
			paint.FillShape(gtx.Ops, farbeNebentext, clip.Stroke{Path: clip.Rect(br).Path(), Width: float32(dp(1))}.Op())
		}
		if b.r.Markierung().Enthaelt(eintrag.Pfad) {
			zeichneMarkiert(gtx, br)
		}
		if i == fokus && b.ziel == bibZielRaster {
			bibRing(gtx, br)
		}
		// ✕ oben rechts unter dem Zeiger oder nach langem Druck, auch an der offenen Aufnahme (Karten #312, #347).
		var lr image.Rectangle
		if (i == b.ueber || i == b.langDruck) && b.bearbeite != eintrag.Pfad && !e.loeschRuht() {
			lr = loeschRahmen(gtx, br)
			zeichneLoeschX(gtx, lr, b.zeiger.In(lr))
		}
		b.loesch = append(b.loesch, lr)
		z := e.bibText(gtx, libview.KachelZeit(eintrag.Erstellt, jetzt), unit.Sp(12), farbeText, kr.Dx(), false)
		z.setze(gtx, image.Pt(kr.Min.X, br.Max.Y+dp(6)))
		zeile2 := image.Pt(kr.Min.X, br.Max.Y+dp(24))
		if b.bearbeite == eintrag.Pfad {
			fr := image.Rect(kr.Min.X, br.Max.Y+dp(21), kr.Max.X, br.Max.Y+dp(43))
			paint.FillShape(gtx.Ops, farbeGrund, clip.Rect(fr).Op())
			paint.FillShape(gtx.Ops, farbeAkzent, clip.Stroke{Path: clip.Rect(fr).Path(), Width: float32(dp(1))}.Op())
			w := e.bibText(gtx, b.worte, unit.Sp(12), farbeText, fr.Dx()-dp(12), false)
			w.setze(gtx, image.Pt(fr.Min.X+dp(5), fr.Min.Y+(fr.Dy()-w.groesse.Y)/2))
			e.bibMarke(gtx, image.Pt(min(fr.Max.X-dp(4), fr.Min.X+dp(6)+w.groesse.X), fr.Min.Y+dp(4)), fr.Dy()-dp(8))
			b.feldRahmen, b.gezeigteWorte = fr, b.worte
		} else {
			a := e.bibText(gtx, libview.KachelAngaben(eintrag), unit.Sp(12), farbeNebentext, kr.Dx(), false)
			a.setze(gtx, zeile2)
		}
	}
	c.Pop()
	b.ops = neueOps
	// Rollbalken rechts, eckig wie die rechte Leiste (seitenrollen.go).
	if rmax := b.r.RollMax(m); rmax > 0 {
		oben, laenge := rollDaumen(sicht.Dy(), sicht.Dy(), sicht.Dy()+rmax, b.r.Rollen(m))
		rr := image.Rect(sicht.Max.X-dp(6), sicht.Min.Y+oben, sicht.Max.X-dp(2), sicht.Min.Y+oben+laenge)
		paint.FillShape(gtx.Ops, farbeNebentext, clip.Rect(rr).Op())
	}
}

// bibliothekHinweis ist der Text der Statuszeile: zur Kachel unter dem Zeiger, sonst zur Kachel mit Fokus, sonst die
// Bedienung des Felds.
func (e *editor) bibliothekHinweis() string {
	b := &e.bibl
	es := b.r.Eintraege()
	switch {
	case b.bearbeite != "" && b.mehrere != nil:
		n := len(e.bibOhneOffene(b.mehrere))
		return fmt.Sprintf(i18n.N("Keywords for %d capture: “word” adds, “-word” removes, separated by commas. Enter saves, Esc cancels.",
			"Keywords for %d captures: “word” adds, “-word” removes, separated by commas. Enter saves, Esc cancels.", n), n)
	case b.bearbeite != "":
		return i18n.T("Keywords, separated by commas. Enter saves, Esc cancels.")
	case b.ziel == bibZielSuche:
		return i18n.T("Type a keyword to show only captures with it. Down or Enter goes to the captures.")
	}
	i := b.ueber
	if i >= 0 && e.bibLoeschTreffer(i, b.zeiger) {
		return loeschHinweis()
	}
	if i < 0 && b.ziel == bibZielRaster {
		i = b.r.Fokus()
	}
	if i < 0 || i >= len(es) {
		return ""
	}
	if m := b.r.Markierung(); m.Enthaelt(es[i].Pfad) {
		// Entf gilt der Kachel mit Fokus, nicht der unter dem Zeiger (F-891).
		return markHinweis(m.Anzahl(), b.ziel == bibZielRaster && i == b.r.Fokus())
	}
	zeit := es[i].Erstellt.Local().Format(i18n.TK("date format", "2006-01-02 15:04"))
	if b.r.IstAktuell(i) {
		return fmt.Sprintf(i18n.T("Capture of %s, %d × %d px — open now. Enter or Esc returns to it."), zeit, es[i].Breite, es[i].Hoehe)
	}
	return fmt.Sprintf(i18n.T("Capture of %s, %d × %d px — Enter or double-click opens it, Del moves it to the trash, F2 edits keywords"),
		zeit, es[i].Breite, es[i].Hoehe)
}

// --- Knopf „Library“ in der Leiste der letzten Aufnahmen ---

// leisteKnopfB ist die Breite des Knopfs „Library“ links in der Leiste; die Vorschauen beginnen dahinter. Seit Karte
// #311 ein schmaler Knopf mit Symbol, so hoch wie eine Vorschau (vorher 100 dp mit Stapel und Namen, Muster 174 a).
const (
	leisteKnopfB    = 40
	leisteKnopfRand = 10
)

// zeichneLeisteKnopf zeichnet den Knopf „Library“ in r (Fensterpixel): das Symbol der Bibliothek; den Namen und das
// Kürzel nennt der Hinweis in der Statuszeile.
func (e *editor) zeichneLeisteKnopf(gtx layout.Context, r image.Rectangle) {
	k := &e.unten
	g, rand := farbeLeisteVoll, farbeLinie
	if k.bibKnopf.Hovered() {
		g, rand = farbeGrund, farbeNebentext
	}
	paint.FillShape(gtx.Ops, rand, clip.Rect(r).Op())
	paint.FillShape(gtx.Ops, g, clip.Rect(r.Inset(gtx.Dp(1))).Op())
	if gtx.Focused(&k.bibKnopf) {
		paint.FillShape(gtx.Ops, farbeAkzent, clip.Stroke{Path: clip.Rect(r.Inset(-gtx.Dp(3))).Path(),
			Width: float32(gtx.Dp(2))}.Op())
	}
	seite := min(gtx.Dp(24), r.Dx()-gtx.Dp(8))
	zeichneSymbol(gtx, icons.Bibliothek, image.Pt((r.Min.X+r.Max.X-seite)/2, (r.Min.Y+r.Max.Y-seite)/2), seite,
		farbeText, farbeAkzent)
	seiteKnopf(gtx, &k.bibKnopf, r)
	if k.bibKnopf.Hovered() || gtx.Focused(&k.bibKnopf) {
		k.hinweis = fmt.Sprintf(i18n.T("Open the library (%s)"), kuerzelText(aktBibliothek))
	}
}

// zeichneVorschau zeichnet das Vorschaubild von rel aus v eingepasst in r, bis es geladen ist ein graues Feld
// (ADR-0036 Punkt 6). alt sind die Bild-Ops vom letzten Bild (Gio lädt die Textur sonst je Bild neu), neu sammelt die
// dieses Bilds.
func zeichneVorschau(gtx layout.Context, v *libview.Vorschauen, alt map[string]leisteBild, rel string, r image.Rectangle,
	neu map[string]leisteBild) {
	paint.FillShape(gtx.Ops, farbeGrund, clip.Rect(r).Op())
	bild, z := v.Bild(rel)
	if z != libview.Da || bild == nil || bild.Rect.Dx() == 0 || bild.Rect.Dy() == 0 {
		paint.FillShape(gtx.Ops, farbeLinie, clip.Rect(r).Op()) // Platzhalter (ADR-0036 Punkt 6)
		return
	}
	lb, ok := alt[rel]
	if !ok || lb.bild != bild {
		lb = leisteBild{bild: bild, op: paint.NewImageOp(bild)}
	}
	neu[rel] = lb
	bw, bh := float32(bild.Rect.Dx()), float32(bild.Rect.Dy())
	s := min(float32(r.Dx())/bw, float32(r.Dy())/bh)
	w, h := bw*s, bh*s
	ecke := f32.Pt(float32(r.Min.X)+(float32(r.Dx())-w)/2, float32(r.Min.Y)+(float32(r.Dy())-h)/2)
	cl := clip.Rect(r).Push(gtx.Ops)
	t := op.Affine(f32.Affine2D{}.Scale(f32.Point{}, f32.Pt(s, s)).Offset(ecke)).Push(gtx.Ops)
	lb.op.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
	t.Pop()
	cl.Pop()
}

// bibFeldZeigen rollt die Kachel mit dem offenen Schlagwortfeld ins Bild (F-1147 K-5): Das Rad rollt die Ansicht
// weiter, auch bei offenem Feld; wer danach tippt oder Enter drückt, sieht, wofür.
func (e *editor) bibFeldZeigen() {
	b := &e.bibl
	if j := b.r.Stelle(b.bearbeite); b.bearbeite != "" && j >= 0 {
		b.r.Zeige(j, b.masse)
	}
}

// feldSchliessen schließt das Schlagwortfeld ohne zu schreiben und vergisst eine Rückfrage der Schlagworte vieler, die
// sonst bis zu 10 s weiter zum zweiten Enter aufforderte (Kritik F-1142 Befund 4).
func (e *editor) feldSchliessen() {
	b := &e.bibl
	b.bearbeite, b.mehrere = "", nil
	if b.rueckfrage.worte {
		e.rueckfrageVergessen()
	}
}

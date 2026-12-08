// SPDX-License-Identifier: GPL-3.0-or-later

package ui

// Öffnen einer anderen Aufnahme im selben Fenster (ADR-0036 Punkt 5): Ein Klick oder Enter auf eine Vorschau der Leiste
// speichert zuerst die offene Aufnahme wie Strg+S im Hintergrund. Scheitert das, bleibt sie offen und die Statuszeile
// sagt es; bringt es einen Hinweis (etwa „als neue Aufnahme gespeichert“), bleibt sie für diesen einen Hinweis offen wie
// beim Schließen, ein weiterer Klick wechselt. Danach lädt die Ladefunktion von cmd/schnapp die Datei in einer
// Goroutine wie `schnapp DATEI` (Budget, Rettungskopie, Kantenvorgabe), und der Editor übernimmt sie mit neuer Sitzung
// und neuem Verlauf — oder mit dem gemerkten Dokument samt Verlauf, wenn sie früher in diesem Fenster offen war und die
// Datei unverändert ist (verlaufmerker.go, ADR-0036 Zusatz Karte #356); Fenster, Leisten und die Schalter der Ansicht
// bleiben.

import (
	"errors"
	"fmt"
	"time"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/library"
	"github.com/Andiministrator/schnapp/internal/render"
)

// Geoeffnet ist ein Dokument samt allem, was der Editor zum Speichern braucht: beim Start und nach jedem Wechsel.
type Geoeffnet struct {
	Titel     string             // Dateiname für die Titelleiste
	Dokument  *document.Dokument // das geladene Dokument
	Speichern Speichern          // Speicherfunktion (führt Zustand: je Dokument eine eigene)
	Rettung   Rettung            // Rettungskopie (ADR-0029); nil: keine
	// Pfad liefert den absoluten Pfad der Datei, die gerade den Stand trägt (nach einem Speichern als neue Aufnahme die
	// neue); nil: unbekannt. Darf aus jeder Goroutine gerufen werden.
	Pfad func() string
	// OhneGrenze: mit --ignore-limit geöffnet; der Export prüft das Budget dann nicht (ADR-0033 Nachtrag 4). Ein Wechsel
	// öffnet immer mit Budget.
	OhneGrenze bool
	// Aussen: eine Datei außerhalb der Bibliothek, die der Editor bei der ersten Änderung speichert und damit als neue
	// Aufnahme ablegt (ADR-0016 Nachtrag 11); bis dahin kommt nichts in die Bibliothek.
	Aussen bool
	// Fortgesetzt: Dokument ist das gemerkte einer früher verlassenen Aufnahme, mit Verlauf (Anbindung.Fortsetzen).
	Fortgesetzt bool
	// Stand liefert den Dateistand, den die Speicherfunktion vom Laden bzw. letzten eigenen Schreiben kennt (F-834): Nur
	// wenn die Datei beim Wechsel genau diesen Stand trägt, wird das Dokument gemerkt. nil: unbekannt, nie merken. Darf
	// aus jeder Goroutine gerufen werden.
	Stand func() library.Stand
}

// Oeffnen lädt die Datei pfad für den Wechsel (cmd/schnapp: ladeFuerEditor, Rettungskopie, Kantenvorgabe). Läuft in
// einer Goroutine; der Fehlertext ist übersetzt und erscheint in der Statuszeile.
type Oeffnen func(pfad string) (Geoeffnet, error)

// Anbindung verbindet den Editor mit der Bibliothek: die Leiste der letzten Aufnahmen (ADR-0036) liest ihren Index und
// ihre Vorschaubilder, Oeffnen lädt eine gewählte Aufnahme. nil: keine Leiste (Tests, die das Fenster prüfen).
type Anbindung struct {
	Bibliothek *library.Bibliothek
	Oeffnen    Oeffnen
	// UmDatei führt aendere aus, das nur Metadaten der Datei pfad (absolut) ändert (Schlagworte der Ansicht), und hält
	// dabei eine liegende Rettungskopie dieser Datei anwendbar (rescue.UmDatei, F-703). nil: aendere läuft unverändert.
	UmDatei func(pfad string, aendere func() error) error
	// Zuordnen bildet eine in Datei → Öffnen… gewählte Datei auf die Aufnahme ab, die Oeffnen laden würde (eine früher
	// übernommene Datei von außen auf ihre Aufnahme, F-828). Läuft in der Goroutine des Dialogs. nil: der Pfad selbst.
	Zuordnen func(pfad string) string
	// Fortsetzen lädt eine früher verlassene Aufnahme mit ihrem gemerkten Dokument samt Verlauf, wenn die Datei
	// unverändert ist (ADR-0036 Zusatz Karte #356). nil: Ein Wechsel lädt immer neu, der Verlauf beginnt leer.
	Fortsetzen Fortsetzen
	// Ablegen legt ein Dokument (Bild aus der Zwischenablage) als neue Aufnahme in der Bibliothek ab und liefert ihren
	// absoluten Pfad (ADR-0045 Punkt 4). Läuft in einer Goroutine. nil: „New from clipboard“ ist grau.
	Ablegen func(d *document.Dokument) (string, error)
}

// wechselZustand ist ein laufender Wechsel.
type wechselZustand struct {
	ziel string // absoluter Pfad der gewählten Aufnahme; leer: kein Wechsel angefragt
	// ausDialog: Das Ziel kam aus Datei → Öffnen… Hält ein Speicher-Hinweis den Wechsel auf, sagt die Meldung, dass die
	// gewählte Datei nicht geöffnet ist (Kritik K-4): Anders als in der Leiste gibt es keinen zweiten Klick auf dasselbe.
	ausDialog bool
	// ausZwischenablage: Das Ziel ist eine eben aus der Zwischenablage angelegte Aufnahme (ADR-0045 Punkt 4). Hält ein
	// Speicher-Hinweis den Wechsel auf, sagt die Meldung, wo sie liegt; ein zweites Strg+Umschalt+V legte sonst eine
	// zweite an.
	ausZwischenablage bool
	laedt             bool // die Ladefunktion läuft
	// papierkorb: Die bisher offene Aufnahme geht nach der Übernahme des Ziels in den Papierkorb (✕ oder Entf an der
	// offenen, Karte #347). Scheitert Speichern oder Laden, bleibt sie offen und liegt nicht im Papierkorb.
	papierkorb bool
	// weitere: Aufnahmen, die nach einem gescheiterten Laden des Ziels der Reihe nach versucht werden, solange papierkorb
	// gilt (F-827: eine beschädigte Nachbarin hält das Wegwerfen der offenen sonst auf).
	weitere []string
	// mitnehmen: weitere markierte Aufnahmen (relativ zur Ablage), die nach der Übernahme mit der bisher offenen in den
	// Papierkorb gehen (ADR-0036 Zusatz Karte #361 Punkt 7). Scheitert der Wechsel, geht keine.
	mitnehmen []string
	// ausLeiste: Die Markierung, aus der mitnehmen stammt, ist die der Leiste (sonst die der vollen Ansicht). Vor dem
	// Papierkorb gehen nur die mit, die dort dann noch gezeigt und markiert sind (F-887).
	ausLeiste bool
	antwort   chan wechselErgebnis
}

type wechselErgebnis struct {
	g   Geoeffnet
	err error
}

// wechselAnfrage nimmt einen Klick oder Enter auf die Vorschau mit dem absoluten Pfad abs an und liefert, ob der Wechsel
// angenommen ist (Speichern oder Laden begonnen). Aufrufer, die einen Merker setzen (Papierkorb, Dialog), richten sich
// danach, nicht nach wechsel.ziel (Kritik 26.11. K-6).
func (e *editor) wechselAnfrage(abs string) bool {
	switch {
	case e.bib == nil || e.bib.Oeffnen == nil || abs == "":
		return false
	case e.istOffen(abs):
		return false // die offene Aufnahme: nichts zu wechseln, also auch keine Sperrmeldung (F-774)
	case e.erzwungen || e.s.SignalVorgemerkt():
		return false // das Fenster schließt
	case e.dt.offen || e.ex.offen || e.web.offen:
		return false // hinter einer Druck-, Export- oder Web-Tafel (ADR-0069 Punkt 1) kein Wechsel (Sitzungs-Kritik B-1); die Tafel ist modal
	case e.wechsel.laedt:
		e.meldeNebenbei(i18n.T("Another capture is still loading. Please wait a moment, then try again."), false)
		return false
	case e.s.SpeichernLaeuft():
		e.meldeNebenbei(i18n.T("Saving is still running. Please wait a moment, then try again."), false)
		return false
	case e.kopierLaeuft:
		// Die Antwort des Kopierens gehörte sonst zur vorigen Aufnahme, verglichen würde sie mit dem Stand der neuen:
		// „Copied to clipboard“ stünde unter der falschen Aufnahme (F-710). Der Klick gilt nicht, die Fußzeile sagt es
		// (F-759); eine haltende Meldung bleibt stehen (meldeNebenbei).
		e.meldeNebenbei(i18n.T("Copying is still running. Please wait a moment, then try again."), false)
		return false
	case e.einf.laeuft:
		// Die Antwort eines Strg+V träfe sonst die neue Aufnahme (F-991).
		e.meldeNebenbei(i18n.T("Reading the clipboard is still running. Please wait a moment, then try again."), false)
		return false
	case e.bibl.arbeitLaeuft:
		// Die Ansicht schreibt gerade Schlagworte oder verschiebt in den Papierkorb: erst danach laden, sonst hielte der
		// Editor einen veralteten Stand oder eine Datei im Papierkorb (F-676); der Klick sagt es (F-775).
		e.meldeNebenbei(i18n.T("The library is still working. Please wait a moment, then try again."), false)
		return false
	case e.exportOffen:
		e.melde(i18n.T("Finish the export first."), false)
		return false
	case e.unter.offen || e.unter.laeuft:
		// Die Kopie gehört der offenen Aufnahme; ihre Antwort stünde sonst unter der neuen (wie F-710, Kritik K-5).
		e.meldeNebenbei(i18n.T("Saving a copy is still running. Please wait a moment, then try again."), false)
		return false
	case e.ocr.laeuft:
		e.melde(i18n.T("Text recognition is running. Press Esc to cancel it first."), false)
		return false
	}
	e.wechsel = wechselZustand{ziel: abs}
	abzug, err := e.s.SpeichernJetzt()
	switch {
	case errors.Is(err, canvas.ErrNichtsZuSpeichern):
		e.wechselLaden()
	case err != nil:
		e.wechsel = wechselZustand{} // Ziehen läuft: der Klick gilt nicht
		return false
	default:
		e.speichernStarten(abzug)
	}
	return true
}

// wechselNachSpeichern läuft nach der Antwort des Speicherns (speichernFertig): Wartet ein Wechsel, lädt er nach einem
// gelungenen Speichern ohne Hinweis die gewählte Aufnahme; sonst bleibt die offene, und die Statuszeile sagt warum.
// Schließt das Fenster (Signal, Schließen-Anfrage), entfällt der Wechsel. Jeder Abbruch leert danach alle Merker des
// Wechsels (Papierkorb, weitere, mitnehmen, Dialog; F-893), damit kein späterer Wechsel sie erbt.
func (e *editor) wechselNachSpeichern(r speicherErgebnis, ende canvas.Ende) {
	if e.wechsel.ziel == "" || e.wechsel.laedt {
		return
	}
	switch {
	case ende.Schliessen || ende.Erneut != nil || ende.Schluss != canvas.SchlussZu || e.s.SignalVorgemerkt():
		e.wechsel.ziel = ""
	case r.err != nil:
		e.wechsel.ziel = ""
		e.melde(fmt.Sprintf(i18n.T("Could not save: %v. The other capture was not opened."), ohnePaketpraefix(r.err.Error())), true)
		if e.wechsel.papierkorb {
			e.meldung.Text += " " + nichtWeggeworfen(e.wechsel.mitnehmen)
		}
	case r.g.HaeltOffen():
		e.wechsel.ziel = "" // der Hinweis bleibt stehen; ein weiterer Klick wechselt (gespeichert ist nichts mehr offen)
		if e.wechsel.ausDialog {
			e.meldung.Text += " " + i18n.T("The chosen file was not opened yet: open it again with Ctrl+O.")
		}
		if e.wechsel.ausZwischenablage {
			e.meldung.Text += " " + i18n.T("The image from the clipboard is saved as a new capture; open it from the library.")
		}
		if e.wechsel.papierkorb {
			e.meldung.Text += " " + nichtWeggeworfen(e.wechsel.mitnehmen)
		}
	default:
		e.wechselLaden()
	}
	if e.wechsel.ziel == "" { // abgebrochen: auch die übrigen Merker (F-893)
		e.wechsel = wechselZustand{}
	}
}

// wechselLaden startet die Ladefunktion in einer Goroutine.
//
// Solange ruht das Bearbeiten wie beim Speichern (F-652, F-653): Ein Export-Dialog, eine Texterkennung, eine Texteingabe
// oder ein Zug, die jetzt begännen, gehörten zur alten Aufnahme und gingen mit dem Wechsel verloren oder träfen die neue.
// Den Export und die Texterkennung hält exportStarten bzw. die Sitzung (BeginneTextBereich) an.
func (e *editor) wechselLaden() {
	e.wechsel.laedt = true
	e.s.SetzeRuhe(true)
	e.melde(i18n.T("Opening…"), false)
	ch := make(chan wechselErgebnis, 1)
	e.wechsel.antwort = ch
	oeffnen, ziel, wecker, enden := e.bib.Oeffnen, e.wechsel.ziel, e.wecker, e.rettungEnden
	// Früher verlassen und gemerkt: mit dem gemerkten Dokument fortsetzen, wenn die Datei unverändert ist (Karte #356).
	// Der Eintrag bleibt gemerkt, bis uebernimm die Aufnahme zeigt (F-838): Scheitert das Laden oder lehnt wechselAbholen
	// die Übernahme ab, ist der Verlauf nicht verloren. Das Dokument fasst bis dahin niemand an.
	if m, ok := e.verlaeufe.hole(ziel); ok && e.bib.Fortsetzen != nil {
		fortsetzen := e.bib.Fortsetzen
		oeffnen = func(p string) (Geoeffnet, error) { return fortsetzen(p, m.d, m.stand) }
	}
	go func() {
		// Erst die Rettungskopien früherer Wechsel freigeben: Führt der Wechsel zurück zu einer davon, fände die neue
		// Sicherung deren Sperre sonst noch belegt und liefe als fremd (F-637). Ende selbst ist auf 5 s begrenzt.
		if enden != nil {
			<-enden
		}
		g, err := oeffnen(ziel)
		ch <- wechselErgebnis{g, err}
		if wecker != nil {
			wecker.Anfordern()
		}
	}()
}

// wechselAbholen nimmt das Ergebnis der Ladefunktion an (Ereignisschleife) und liefert, ob eins da war.
func (e *editor) wechselAbholen() bool {
	if !e.wechsel.laedt {
		return false
	}
	var r wechselErgebnis
	select {
	case r = <-e.wechsel.antwort:
	default:
		return false
	}
	papierkorb, weitere, mitnehmen, ausLeiste := e.wechsel.papierkorb, e.wechsel.weitere, e.wechsel.mitnehmen, e.wechsel.ausLeiste
	e.wechsel = wechselZustand{}
	e.s.SetzeRuhe(false)
	if r.err != nil && papierkorb && !e.erzwungen && !e.s.SignalVorgemerkt() && !e.s.Geaendert() {
		// Die Nachbarin lässt sich nicht laden: die nächste versuchen, die offene ist schon gespeichert (F-827).
		for len(weitere) > 0 && e.istOffen(weitere[0]) {
			weitere = weitere[1:]
		}
		if len(weitere) > 0 {
			// Fehlt die Datei der gescheiterten (im Dateimanager gelöscht), fällt ihr Eintrag nach dem Abgleich weg, auch
			// wenn eine spätere Nachbarin lädt (F-672; Kritik 26.11. K-5).
			diagnoseEditor("Wechsel: Nachbarin nicht geladen (%v), nächste", r.err)
			e.abgleichAnfordern()
			e.wechsel = wechselZustand{ziel: weitere[0], papierkorb: true, weitere: weitere[1:], mitnehmen: mitnehmen,
				ausLeiste: ausLeiste}
			e.wechselLaden()
			return true
		}
	}
	switch {
	case r.err != nil:
		// Die Ladefunktion übersetzt bekannte Fehler; was sie nicht kennt, verliert hier Paketpräfix und Pfad (F-663).
		e.melde(fmt.Sprintf(i18n.T("Could not open the capture: %v"), fehlerGrund(r.err)), true)
		if papierkorb {
			e.meldung.Text += " " + nichtWeggeworfen(mitnehmen)
		}
		// Fehlt die Datei (im Dateimanager gelöscht, verschoben), verschwindet ihr Eintrag nach dem Abgleich aus Leiste
		// und Ansicht (F-672); bei anderen Fehlern ändert der Abgleich nichts.
		e.abgleichAnfordern()
		e.leisteNeuLesen()
		if e.bibl.offen {
			e.bibliothekNeuLesen()
		}
	case e.s.Geaendert() || e.s.SpeichernLaeuft() || e.erzwungen || e.s.SignalVorgemerkt() ||
		e.exportOffen || e.unter.offen || e.s.TextLaeuft() || e.s.Zieht():
		// Während des Ladens bearbeitet, gespeichert oder zum Schließen freigegeben, oder ein Export-Dialog, eine
		// Texteingabe oder ein Zug ist offen (an der Ruhe vorbei, F-652, F-653): die offene Aufnahme nicht verlassen.
		// Die geladene gibt ihre Rettungskopie frei.
		if r.g.Rettung != nil {
			e.rettungEndeImHintergrund(r.g.Rettung)
		}
		switch {
		case e.erzwungen || e.s.SignalVorgemerkt():
		case e.exportOffen:
			e.melde(i18n.T("The other capture was not opened: the export is still open."), false)
		case e.unter.offen:
			e.melde(i18n.T("The other capture was not opened: the Save As dialog is still open."), false)
		default:
			e.melde(i18n.T("The other capture was not opened: this one was changed meanwhile."), false)
		}
		if papierkorb && e.meldung.Text != "" { // Kritik K-9: auch hier sagen, dass nichts weggeworfen wurde
			e.meldung.Text += " " + nichtWeggeworfen(mitnehmen)
		}
	case papierkorb:
		// Die bisher offene ist gespeichert und nicht mehr offen: jetzt in den Papierkorb, die volle Ansicht bleibt offen
		// (Karte #347). Der Pfad ist der der Datei, die den Stand trägt (nach einem Speichern als neue Aufnahme die neue).
		alt := ""
		if e.pfad != nil {
			alt = e.pfad()
		}
		// Nur, was jetzt noch gezeigt und markiert ist: Esc, Strg+Klick oder eine andere Suche während Speichern und
		// Laden nehmen eine Aufnahme wieder heraus (F-887).
		mitnehmen = e.nochMarkiert(mitnehmen, ausLeiste)
		e.wechselBehaeltAnsicht = true
		e.uebernimm(r.g)
		e.wechselBehaeltAnsicht = false
		var rels []string
		if rel, ok := e.bib.Bibliothek.Relativ(alt); ok && alt != "" {
			rels = append(rels, rel)
		}
		switch {
		case len(mitnehmen) > 0: // mit den übrigen markierten in einer Arbeit (Karte #361)
			e.papierkorbArbeit(append(rels, mitnehmen...), false)
		case len(rels) == 1:
			e.papierkorbAnfrage(rels[0], false, nil)
		}
	default:
		e.uebernimm(r.g)
	}
	return true
}

// uebernimm zeigt das Dokument g im Fenster statt des bisherigen (gespeichert, unverändert): neue Sitzung, neuer
// Verlauf, Rettungskopie des neuen; die Rettungskopie des alten endet. Fenster, Leisten, Zoom-Voreinstellung (eingepasst)
// und die Schalter der Ansicht (Einrasten, Navigator) bleiben.
func (e *editor) uebernimm(g Geoeffnet) {
	e.ocrAbbrechen()
	e.merkeVerlassene() // Verlauf der alten Aufnahme für einen späteren Wechsel zurück (Karte #356)
	if g.Pfad != nil {
		e.verlaeufe.vergiss(g.Pfad()) // jetzt offen: der Eintrag ist verbraucht oder veraltet (F-838)
	}
	e.seiteUeber = false        // eine neue Aufnahme beginnt ohne Überlagerung der Leiste (F-1320)
	e.et = eigenschaftenTafel{} // die Angaben gehörten zur alten Aufnahme
	e.gt = groessenTafel{}      // die Größentafel rechnete mit der alten Aufnahme (ADR-0059 Nachtrag 7 Punkt 2, Kritik B-2)
	e.tafelWahlZu()             // auch eine offene Liste der Formate (F-1566)
	e.dt.schliesseOhneFokus()   // ebenso Druck- und Exporttafel (Sitzungs-Kritik B-1)
	e.ex.schliesseOhneFokus()
	e.web.schliesseOhneFokus() // die Web-Tafel ebenso (ADR-0069 Punkt 1)
	e.exAuftrag = nil
	// Die alte Aufnahme ist gespeichert: Kopie verwerfen, Sperre freigeben — im Hintergrund, Ende wartet bis zu 5 s auf
	// die Schreibkette (F-637).
	if e.rettung != nil {
		if !e.s.Geaendert() {
			e.rettung.Verwirf()
		}
		e.rettungEndeImHintergrund(e.rettung)
	}
	einrasten, navigator := e.s.EinrastenAn(), e.s.NavigatorAn()
	alt := e.s
	e.s = canvas.NeueSitzung(g.Dokument)
	e.setterAbgelehnt = 0 // die neue Sitzung zählt von vorn (F-1395)
	e.s.EffektePassen = render.EffekteAnnehmbar
	e.werkzeugStileMitnehmen(alt) // Stil je Werkzeug bleibt beim Wechsel (ADR-0041 Punkt 4)
	// Die neue Aufnahme hat den Tastaturfokus (F-907), außer der Wechsel kam per Taste aus der Leiste: dort bleibt er
	// (F-912, F-918). Die volle Ansicht hält ihn, solange sie offen ist.
	e.fokusHolen, e.fokusBleibt = !e.fokusBleibt, false
	if einrasten != e.s.EinrastenAn() {
		e.s.SchalteEinrasten()
	}
	if navigator != e.s.NavigatorAn() {
		e.s.SchalteNavigator()
	}
	e.titel, e.speichern, e.rettung, e.pfad, e.stand = g.Titel, g.Speichern, g.Rettung, g.Pfad, g.Stand
	e.ohneGrenze = g.OhneGrenze
	exportOhneGrenze.Store(g.OhneGrenze)
	// Zustand, der am Dokument hängt.
	e.meldung, e.meldungHaelt = canvas.Meldung{}, keinHalt
	e.aussenSetzen(g.Aussen)
	e.schliessenNachSpeichern = false
	e.lupe.bilder = nil
	e.naht.gueltig = false
	// Die Schattenbilder gehören der alten Aufnahme (F-843).
	e.schatten, e.schattenBytes = nil, 0
	// Ebenso die gemerkten Freihand-Striche (F-1038).
	e.freihand, e.freihandBytes = nil, 0
	// Ebenso die gemerkten Vielecke (F-1471).
	e.vieleck, e.vieleckBytes = nil, 0
	e.objEbene.frei() // die Objektebene gehört der alten Aufnahme (F-799)
	e.ebenen.umbenennen, e.ebenen.umbenennenFokus, e.ebenen.nameHatteFokus = 0, false, false
	e.seite.ff.umbenennenEnde() // auch das Namensfeld einer Palette (Kritik #317 K-9)
	e.hatDruck, e.letzterDruck = false, 0
	e.ebenen.druck = ebenenDruck{}                       // ein Zug in der Ebenenliste gehört der alten Aufnahme (F-706)
	e.ebenen.eingeklappt, e.ebenen.ueberHat = nil, false // Gruppenkennungen gelten je Datei (Kritik #314 B-6)
	e.nav = navigatorZustand{}
	e.rett = rettungZustand{}
	e.stileLaden() // eigene Schnellstile gehören der Sitzung (ADR-0037)
	e.rettungStart()
	e.bildStand = e.s.BildAenderung()
	e.bildNeu()
	e.leisteNachWechsel()
	if e.wechselBehaeltAnsicht {
		e.bibliothekAktuell() // die offene aus der Ansicht weggeworfen: die Ansicht bleibt (Karte #347)
	} else {
		e.bibliothekNachWechsel() // aus der vollen Ansicht geöffnet: sie schließt (ADR-0036 Punkt 4)
	}
	diagnoseEditor("Wechsel zu %s", g.Titel)
	if e.w != nil {
		e.w.Invalidate()
	}
}

// abgleichAnfordern lässt das nächste Lesen von Leiste und Ansicht den Index vorher mit der Ablage abgleichen (F-672).
func (e *editor) abgleichAnfordern() {
	e.unten.abgleich, e.bibl.abgleich = true, true
}

// gleicheAb gleicht den Index mit der Ablage ab (library.Abgleich: Einträge, deren Datei fehlt, fallen weg). Läuft in
// der Lese-Goroutine; ein Fehler geht nur an die Diagnose, gelesen wird trotzdem.
// Als Variable, damit Tests zählen können, wann abgeglichen wird (F-688).
var gleicheAb = func(b *library.Bibliothek) {
	if n, err := b.Abgleich(); err != nil || n > 0 {
		diagnoseEditor("Abgleich des Index: %d entfernt, %v", n, err)
	}
}

// rettungEndeImHintergrund ruft r.Ende in einer Goroutine (F-637): Ende wartet bis zu 5 s auf die Schreibkette der
// Rettungskopie (F-417), in der Ereignisschleife zeichnete das Fenster so lange nicht. Die Aufrufe laufen
// nacheinander; rettungEnden schließt nach dem letzten.
func (e *editor) rettungEndeImHintergrund(r Rettung) {
	vorher, fertig := e.rettungEnden, make(chan struct{})
	e.rettungEnden = fertig
	go func() {
		if vorher != nil {
			<-vorher
		}
		r.Ende()
		close(fertig)
	}()
}

// rettungEndenAbwarten wartet beim Zerstören höchstens frist auf die Enden im Hintergrund, damit Löschen und Freigeben
// der Sperren vor dem Prozessende fertig werden.
func (e *editor) rettungEndenAbwarten(frist time.Duration) {
	if e.rettungEnden == nil {
		return
	}
	select {
	case <-e.rettungEnden:
	case <-time.After(frist):
		diagnoseEditor("Rettungskopien früherer Aufnahmen nach %v nicht freigegeben", frist)
	}
}

// wechselFrist: So lange wartet das Zerstören des Fensters höchstens auf eine laufende Ladefunktion, damit ihre
// Rettungskopie die Sperre freigibt (sonst bliebe sie bis zum Ende des Prozesses).
var wechselFrist = 5 * time.Second

// wechselAbbrechen räumt beim Zerstören einen laufenden Wechsel ab.
func (e *editor) wechselAbbrechen() {
	if !e.wechsel.laedt {
		return
	}
	select {
	case r := <-e.wechsel.antwort:
		if r.g.Rettung != nil {
			r.g.Rettung.Ende()
		}
	case <-time.After(wechselFrist):
	}
	e.wechsel = wechselZustand{}
	e.s.SetzeRuhe(false)
}

// istOffen meldet, ob abs die offene Aufnahme ist, auch wenn einer der beiden Pfade über einen Verweis führt
// (Bilderordner als Symlink, „Öffnen mit“; F-657): wie der grüne Rand (leisteAktuell) über library.Relativ.
func (e *editor) istOffen(abs string) bool {
	if e.pfad == nil {
		return false
	}
	offen := e.pfad()
	switch {
	case offen == "":
		return false
	case abs == offen:
		return true
	case e.bib == nil || e.bib.Bibliothek == nil:
		return false
	}
	a, okA := e.bib.Bibliothek.Relativ(abs)
	o, okO := e.bib.Bibliothek.Relativ(offen)
	return okA && okO && a == o
}

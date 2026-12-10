// SPDX-License-Identifier: GPL-3.0-or-later

package ui

// Rahmen des Editors nach ADR-0031: Menüzeile oben, Werkzeugleiste links, Fußzeile unten; dazwischen die Leinwand.

import (
	"fmt"
	"image"
	"image/color"
	"math"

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
	"github.com/Andiministrator/schnapp/internal/icons"
)

// Maße des Rahmens in dp (ADR-0031 Punkte 1, 2 und 4).
const (
	menuezeileDp    = 30
	werkzeugeDp     = 52 // Breite der Werkzeugleiste
	werkzeugKnopfDp = 40 // Kantenlänge eines Werkzeugknopfs
	// werkzeugKnopfMinDp: kleinste Kantenlänge, wenn die Leiste in niedrigen Fenstern schrumpft (F-516).
	werkzeugKnopfMinDp = 12 // 20 bis zur Lupe, 18 ab der Sprechblase, 16 ab der Ellipse, 14 ab dem Stempel, 13 ab dem Spotlight (ADR-0053); mit dem Weichzeichnen (ADR-0058) passen siebzehn Werkzeuge und das Farbfeld nur mit 12 in 480 × 320; seit #320 hat die Sprechblase keinen Knopf (sechzehn), mit dem Bereich (ADR-0063) wieder siebzehn Knöpfe (244 von 260 px, F-1410); seit #223 neun Gruppenknöpfe (ADR-0031 Nachtrag 19, F-1034), voll groß ab rund 570 dp Fensterhöhe
	fusszeileDp        = 30
	seiteDp            = 300 // Breite der rechten Leiste (ADR-0031 Punkt 3)
	// minLeinwandDp: Die rechte Leiste erscheint nur, wenn daneben mindestens so viel Leinwand bleibt (ADR-0031
	// Nachtrag 3); sonst bleibt sie eingeklappt, die Einstellung bleibt erhalten.
	minLeinwandDp = 400
)

var farbeRot = color.NRGBA{R: 0xE6, G: 0x78, B: 0x73, A: 0xFF} // rot-500

// Menüs der Menüzeile in Reihenfolge (ADR-0031 Punkt 1).
const (
	menueDatei = iota
	menueBearbeiten
	menueAnsicht
	menueBild
	menueWerkzeuge
	menueEbene // ADR-0032 Punkt 8
	menueHilfe
	menueAnzahl
)

// Aufklapplisten der Fußzeile (ADR-0031 Punkt 4, Nachtrag 3). Sie laufen über dieselbe Liste wie die Menüs (Tastatur,
// Klick daneben, Sperre beim Speichern), haben aber keinen Titel in der Menüzeile: menue.welches trägt dann eine
// dieser Nummern hinter den Menüs.
const (
	listeZoom          = menueAnzahl + iota // (die Farbliste am Farbpaar entfiel mit ADR-0031 Nachtrag 17 Punkt 8)
	listeEinstellung                        // Auswahl in der Einstellungstafel (ADR-0034), Anker am Feld der Tafel
	listeZeitraum                           // Zeitraum in der vollen Ansicht der Bibliothek (ADR-0036 Punkt 3), Anker am Feld im Kopf
	listeKopfAnfang                         // Spitze am Anfang des Pfeils (ADR-0021 Nachtrag 20), Anker am Feld der rechten Leiste
	listeKopfEnde                           // Spitze am Ende des Pfeils
	listeStrichart                          // Strichart (ADR-0021 Nachtrag 25), Anker am Feld der rechten Leiste
	listeKontext                            // Kontextmenü der Leinwand (ADR-0038), Anker am Punkt des Rechtsklicks
	listePalette                            // Auswahl der Palette (ADR-0021 Nachtrag 29), Anker am Feld der rechten Leiste
	listePalettenMenue                      // Menü „⋯“ bzw. Rechtsklick an einem Farbfeld der Palette
	listeVarianten                          // Varianten eines Gruppenknopfs der Werkzeugleiste (ADR-0031 Nachtrag 19), rechts am Knopf
	listeBildgroesse                        // „Image size …“ aus den Varianten des Zuschneidens (Nachtrag 19 Punkt 2)
	listeGroessen                           // gängige Größen am Feld Bild der Fußzeile (ADR-0059 Nachtrag 6 Punkt 6)
	listeTafelWahl                          // Format der Export- bzw. Web-Tafel (ADR-0025 Nachtrag 8), Anker am Feld der Tafel
)

// istListe meldet, ob i eine Aufklappliste der Fußzeile ist (kein Menü der Zeile).
func istListe(i int) bool { return i >= menueAnzahl }

// menueTitel ist der Text eines Menüs der Zeile.
func menueTitel(i int) string {
	switch i {
	case menueDatei:
		return i18n.T("File")
	case menueBearbeiten:
		return i18n.T("Edit")
	case menueAnsicht:
		return i18n.T("View")
	case menueBild:
		return i18n.T("Image")
	case menueWerkzeuge:
		return i18n.T("Tools")
	case menueEbene:
		return i18n.T("Layer")
	case menueHilfe:
		return i18n.T("Help")
	}
	return ""
}

// menueEintraegeVon liefert die Einträge des Menüs i mit dem Zustand der Sitzung (an oder grau); bei offener Ansicht der
// Bibliothek angepasst (bibliothekMenue, ADR-0036 Punkt 4).
func (e *editor) menueEintraegeVon(i int) []menueEintrag {
	en := e.menueEintraegeRoh(i)
	if e.bibl.offen && !istListe(i) {
		return e.bibliothekMenue(i, en)
	}
	return en
}

// menueEintraegeRoh liefert die Einträge des Menüs i ohne Rücksicht auf die Ansicht der Bibliothek.
func (e *editor) menueEintraegeRoh(i int) []menueEintrag {
	s := e.s
	switch i {
	case menueDatei:
		return []menueEintrag{
			{akt: aktOeffnen, text: i18n.T("Open…"), an: e.oeffnenGrau() == "" && !e.dateidialogOffen(),
				erklaerung: e.oeffnenGrau()},
			{akt: aktNeueAufnahme, text: i18n.T("New capture"), an: neueAufnahmeGrau() == "", erklaerung: neueAufnahmeGrau()},
			{akt: aktNeueAufnahme3, text: fmt.Sprintf(i18n.T("New capture in %d s"), neueAufnahmeStufen[0]),
				an: neueAufnahmeGrau() == "", erklaerung: neueAufnahmeGrau()},
			{akt: aktNeueAufnahme5, text: fmt.Sprintf(i18n.T("New capture in %d s"), neueAufnahmeStufen[1]),
				an: neueAufnahmeGrau() == "", erklaerung: neueAufnahmeGrau()},
			{akt: aktNeueAufnahme10, text: fmt.Sprintf(i18n.T("New capture in %d s"), neueAufnahmeStufen[2]),
				an: neueAufnahmeGrau() == "", erklaerung: neueAufnahmeGrau()},
			// Wie die Desktop-Aktion „Scrolling Capture“ (ADR-0046 Nachtrag 5); nicht in F1 (F-705).
			{akt: aktNeueLangeSeite, text: i18n.T("Scrolling capture"), an: langeSeiteGrau() == "", erklaerung: langeSeiteGrau(),
				nichtInHilfe: true},
			// Gilt für jede nächste Aufnahme, auch die per Tastenkürzel des Systems (ADR-0043 Nachtrag 1); grau nur, wenn die
			// Schicht den Mauszeiger dem Dialog des Desktops überlässt (ADR-0079 Punkt 4).
			{akt: aktMauszeiger, text: i18n.T("Include mouse pointer"), an: mauszeigerGrau() == "", aktiv: e.mauszeiger,
				erklaerung: mauszeigerGrau()},
			{akt: aktNeuAusZwischenablage, text: i18n.T("New from clipboard"), an: e.neuGrau() == "" && !e.einf.laeuft,
				erklaerung: e.neuGrau()},
			{akt: aktSpeichern, text: i18n.T("Save"), an: true, gruppe: true},
			{akt: aktSpeichernUnter, text: i18n.T("Save As…"), an: !e.unter.laeuft && !e.dateidialogOffen()},
			// Angaben zum Bild (ADR-0077 Punkt 4); nicht in F1, wie „Export for web…“ (F-705).
			{akt: aktEigenschaften, text: i18n.T("Properties…"), an: s.KannEigenschaftenSetzen(), nichtInHilfe: true},
			{akt: aktExport, text: i18n.T("Export…"), an: !e.dateidialogOffen(), gruppe: true},
			// Die Übersicht F1 übergeht den Eintrag: eine Zeile mehr rollte sie im Startfenster (F-705); das Kürzel steht im Menü.
			{akt: aktWebExport, text: i18n.T("Export for web…"), an: e.exportGrau() == "", erklaerung: e.exportGrau(), nichtInHilfe: true},
			{akt: aktDrucken, text: i18n.T("Print…"), an: e.druckGrau() == "", erklaerung: e.druckGrau()},
			{akt: aktBildKopieren, text: i18n.T("Copy image"), an: true},
			{akt: aktEinstellungen, text: i18n.T("Settings…"), an: true, gruppe: true},
			{akt: aktBibliothek, text: i18n.T("Library"), aktiv: e.bibl.offen, an: e.unten.l != nil,
				erklaerung: e.bibliothekGrau()},
			{akt: aktSchliessen, text: i18n.T("Close"), an: true, gruppe: true},
		}
	case menueBearbeiten:
		return []menueEintrag{
			{akt: aktRueckgaengig, text: i18n.T("Undo"), an: s.D.KannRueckgaengig() || s.RahmenOffen()},
			{akt: aktWiederholen, text: i18n.T("Redo"), an: s.D.KannWiederholen()},
			e.bereichOder(menueEintrag{akt: aktAusschneiden, text: i18n.T("Cut"), an: s.KannAusschneiden(), gruppe: true}),
			e.bereichOder(menueEintrag{akt: aktKopieren, text: i18n.T("Copy"), an: s.KopierenErlaubt()}),
			{akt: aktEinfuegen, text: i18n.T("Paste"), an: s.KannEinfuegen() && !s.TextLaeuft() && !e.einf.laeuft},
			{akt: aktTextBearbeiten, text: i18n.T("Edit text"), an: s.KannTextBearbeiten(), gruppe: true},
			e.bereichOder(menueEintrag{akt: aktLoeschen, text: i18n.T("Delete"), an: s.KannLoeschen()}),
			e.bereichEintrag(aktBereichSpotlight), // ADR-0063 Punkt 3 (Teil b); ohne Bereich grau ohne Erklärung
			e.ausschnittEintrag(),                 // Ausschnitt, Strg+D (Teil c); ohne Bereich grau ohne Erklärung
			{akt: aktAllesWaehlen, text: i18n.T("Select all"), an: s.KannAlleWaehlen()},
			{akt: aktFarbenTauschen, text: i18n.T("Swap colors"), an: s.KannTauschen(), gruppe: true},
			{akt: aktBildschirmFarbe, text: i18n.T("Pick color from screen"), an: !e.bfarbe.laeuft && farbeGrau() == "",
				erklaerung: farbeGrau()},
			e.bereichOder(menueEintrag{akt: aktTextKopieren, text: i18n.T("Copy text from image"), an: e.ocrGrau() == "",
				erklaerung: e.ocrGrau(), gruppe: true}),
		}
	case menueAnsicht:
		return []menueEintrag{
			{akt: aktEinpassen, text: i18n.T("Fit"), an: true},
			{akt: aktEins, text: "1:1", an: true},
			{akt: aktSeitenleiste, text: i18n.T("Sidebar"), an: true, aktiv: e.seiteGezeigt(), gruppe: true},
			{akt: aktEinrasten, text: i18n.T("Snap to objects"), an: true, aktiv: s.EinrastenAn()},
			{akt: aktNavigator, text: i18n.T("Navigator"), an: true, aktiv: s.NavigatorAn()},
			{akt: aktLeiste, text: i18n.T("Recent captures"), an: e.unten.l != nil, aktiv: e.unten.l != nil && e.unten.an,
				erklaerung: e.leisteGrau(), gruppe: true},
			{akt: aktWerkzeugnamen, text: i18n.T("Tool names"), an: true, aktiv: e.wl.namen}, // ADR-0031 Nachtrag 19 Punkt 3
		}
	case menueBild:
		return []menueEintrag{
			{akt: aktGanzesBild, text: i18n.T("Whole image"), an: s.KannGanzesBild()},
			{akt: aktZurueckholen, text: i18n.T("Restore cut-out areas"), an: s.KannZurueckholen()},
			{akt: aktKantenform, text: kantenMeldung(s.D.Kante()), an: s.KannKanteWechseln(), gruppe: true},
			// Leinwand erweitern (ADR-0059 Punkt 3)
			{akt: aktRandErweitern, text: i18n.T("Add margin"), an: s.KannRandErweitern(), gruppe: true},
			{akt: aktRandDialog, text: i18n.T("Margin…"), an: s.KannRandSetzen()}, // ADR-0059 Nachtrag 6 Punkt 7
			{akt: aktLeinwand, text: leinwandMeldung(s.D.Leinwand()), an: s.KannLeinwandWechseln()},
			// Bildgröße ändern (ADR-0059 Nachtrag 3 Punkt 5, Nachtrag 6 Punkt 5)
			{akt: aktBildgroesse, text: i18n.T("Image size…"), an: s.KannSkalieren(), gruppe: true},
			{akt: aktOriginalgroesse, text: i18n.T("Original size"), an: s.KannSkalaSetzen(document.Skala{})},
			// Bildeffekte (ADR-0060 Punkt 10)
			{akt: aktBildRahmen, text: i18n.T("Border"), an: s.KannBildeffekt(), aktiv: s.BildeffektAn(canvas.EffektRahmen),
				gruppe: true},
			{akt: aktBildEcken, text: i18n.T("Rounded corners"), an: s.KannBildeffekt(),
				aktiv: s.BildeffektAn(canvas.EffektEcken)},
			{akt: aktBildSchatten, text: i18n.T("Drop shadow"), an: s.KannBildeffekt(),
				aktiv: s.BildeffektAn(canvas.EffektSchatten)},
		}
	case menueWerkzeuge:
		return e.werkzeugMenue() // die Gruppen der Leiste mit Trennstrichen (ADR-0031 Nachtrag 19 Punkt 5)
	case menueEbene:
		eb, _ := s.GewaehlteEbene()
		an := s.KannEbene()
		aus, sperr := ebenenSchalterTexte(s, eb)
		drehAn := s.DrehenGrund() == canvas.DrehGrundKeiner
		drehGrau := drehGrundText(s.DrehenGrund())
		zuruecksetzenGrau := drehGrau
		if drehAn && !s.KannDrehungZuruecksetzen() {
			zuruecksetzenGrau = i18n.T("The object is not rotated.")
			if _, _, mitWinkel := s.DrehungWert(); !mitWinkel {
				// Pfeil, Linie, Freihand, Vieleck drehen ihre Punkte und tragen keinen Winkel (Kritik #446 K-3).
				zuruecksetzenGrau = i18n.T("This object has no stored angle; undo turns it back.")
			}
		}
		return []menueEintrag{
			e.bereichOder(menueEintrag{akt: aktDoppeln, text: i18n.T("Duplicate"), an: an}), // Strg+D: Ausschnitt mit Bereich (Teil c)
			{akt: aktUmbenennen, text: i18n.T("Rename…"), an: an},
			{akt: aktAusblenden, text: aus, an: an},
			{akt: aktSperren, text: sperr, an: an},
			// Gruppen (ADR-0044 Punkt 2)
			{akt: aktGruppieren, text: i18n.T("Group"), an: s.KannGruppieren(), gruppe: true},
			{akt: aktGruppierungAufheben, text: i18n.T("Ungroup"), an: s.KannGruppierungAufheben()},
			{akt: aktEbeneVor, text: i18n.T("Bring forward"), an: s.KannEbeneSchritt(1), gruppe: true},
			{akt: aktEbeneZurueck, text: i18n.T("Send backward"), an: s.KannEbeneSchritt(-1)},
			// Drehen (ADR-0062 Punkt 5; einzeln und mehrere, Nachtrag 6; grau mit Erklärung)
			{akt: aktDrehenRechts, text: i18n.T("Rotate 90° right"), an: drehAn, erklaerung: drehGrau, gruppe: true},
			{akt: aktDrehenLinks, text: i18n.T("Rotate 90° left"), an: drehAn, erklaerung: drehGrau},
			{akt: aktDrehungZuruecksetzen, text: i18n.T("Reset rotation"), an: s.KannDrehungZuruecksetzen(),
				erklaerung: zuruecksetzenGrau},
			{akt: aktEbeneDarueber, text: i18n.T("Select layer above"), an: len(s.D.Objekte()) > 0, gruppe: true},
			{akt: aktEbeneDarunter, text: i18n.T("Select layer below"), an: len(s.D.Objekte()) > 0},
			// Ausrichten und Verteilen der Mehrfachauswahl (ADR-0039 Punkt 3)
			{akt: aktAusrichtenLinks, text: i18n.T("Align left"), an: s.KannAusrichten(), gruppe: true},
			{akt: aktAusrichtenMitteWaagerecht, text: i18n.T("Align centers horizontally"), an: s.KannAusrichten()},
			{akt: aktAusrichtenRechts, text: i18n.T("Align right"), an: s.KannAusrichten()},
			{akt: aktAusrichtenOben, text: i18n.T("Align top"), an: s.KannAusrichten()},
			{akt: aktAusrichtenMitteSenkrecht, text: i18n.T("Align centers vertically"), an: s.KannAusrichten()},
			{akt: aktAusrichtenUnten, text: i18n.T("Align bottom"), an: s.KannAusrichten()},
			{akt: aktVerteilenWaagerecht, text: i18n.T("Distribute horizontally"), an: s.KannVerteilen(), gruppe: true},
			{akt: aktVerteilenSenkrecht, text: i18n.T("Distribute vertically"), an: s.KannVerteilen()},
		}
	case menueHilfe:
		return []menueEintrag{
			{akt: aktTastenkuerzel, text: i18n.T("Keyboard shortcuts"), an: true},
			{akt: aktUeber, text: i18n.T("About Schnapp"), an: true},
		}
	case listeZoom:
		en := []menueEintrag{{hatZoom: true, text: i18n.T("Fit"), an: true, aktiv: s.Eingepasst()}}
		jetzt := int(math.Round(s.Abb.Zoom * 100))
		for _, z := range canvas.ZoomStufen {
			en = append(en, menueEintrag{hatZoom: true, zoom: z, text: fmt.Sprintf(i18n.TK("status bar", "%d%%"), z),
				an: true, aktiv: !s.Eingepasst() && jetzt == z})
		}
		return en
	case listeEinstellung:
		return e.einstellungsListe()
	case listeZeitraum:
		return e.zeitraumListe()
	case listeKopfAnfang, listeKopfEnde:
		return e.kopfListe(i == listeKopfAnfang)
	case listeStrichart:
		return e.strichartListe()
	case listeKontext:
		return e.kontextEintraege()
	case listePalette:
		return e.paletteListe()
	case listePalettenMenue:
		return e.palettenMenue()
	case listeVarianten:
		return e.variantenListe()
	case listeBildgroesse, listeGroessen:
		return e.bildgroesseListe()
	case listeTafelWahl:
		return e.tafelWahlListe()
	}
	return nil
}

// seiteSichtbar meldet, ob die rechte Leiste gezeigt wird: eingeblendet (Ansicht → Seitenleiste, Strg+Umschalt+B) und
// breit genug für sie und die Mindest-Leinwand (ADR-0031 Nachtrag 3).
// Als Überlagerung (seiteUeber, ADR-0031 Nachtrag 17 Punkt 8) steht sie auch in schmalen Fenstern, nimmt der Leinwand
// aber keinen Platz (seiteAngedockt).
func (e *editor) seiteSichtbar(gtx layout.Context) bool {
	return e.seiteAngedockt(gtx) || (e.seiteUeber && !seitePasst(gtx))
}

// seiteGezeigt meldet ohne gtx, ob die Leiste zu sehen ist: angedockt im breiten, überlagert im schmalen Fenster
// (Breite des letzten Bilds, seiteBreit). Der Haken des Menüs Ansicht folgt dem (F-1320).
func (e *editor) seiteGezeigt() bool {
	if e.seiteBreit {
		return !e.seiteZu
	}
	return e.seiteUeber
}

// seiteAngedockt meldet, ob die Leiste rechts neben der Leinwand steht (eingeblendet und Platz genug).
func (e *editor) seiteAngedockt(gtx layout.Context) bool {
	return !e.seiteZu && seitePasst(gtx)
}

// seitePasst meldet, ob das Fenster breit genug für die rechte Leiste ist.
func seitePasst(gtx layout.Context) bool {
	return gtx.Constraints.Max.X >= gtx.Dp(werkzeugeDp+seiteDp+minLeinwandDp)
}

// leinwandFlaeche ist die Fläche der Leinwand im Fenster (Pixel): zwischen Menüzeile, Werkzeugleiste, Fußzeile und,
// wenn sichtbar, der rechten Leiste.
func (e *editor) leinwandFlaeche(gtx layout.Context) image.Rectangle {
	mx := gtx.Constraints.Max
	rechts := mx.X
	if e.seiteAngedockt(gtx) {
		rechts -= gtx.Dp(seiteDp)
	}
	r := image.Rect(e.werkzeugBreite(gtx), gtx.Dp(menuezeileDp), rechts, mx.Y-gtx.Dp(fusszeileDp))
	if e.leisteSichtbar(gtx) {
		r.Max.Y -= gtx.Dp(leisteUntenDp) // Leiste der letzten Aufnahmen darunter (ADR-0036 Punkt 1)
	}
	if r.Dx() < 1 {
		r.Max.X = r.Min.X + 1
	}
	if r.Dy() < 1 {
		r.Max.Y = r.Min.Y + 1
	}
	return r
}

// --- Menüzeile ---

// zeichneMenuezeile zeichnet die Zeile mit dem „s“, den Menütiteln und dem Dateinamen; die Lage der Titel steht danach
// in e.menue.titelRahmen.
func (e *editor) zeichneMenuezeile(gtx layout.Context) {
	mx := gtx.Constraints.Max
	h := gtx.Dp(menuezeileDp)
	paint.FillShape(gtx.Ops, farbeLeisteVoll, clip.Rect(image.Rect(0, 0, mx.X, h)).Op())
	paint.FillShape(gtx.Ops, farbeLinie, clip.Rect(image.Rect(0, h-gtx.Dp(1), mx.X, h)).Op())
	// Die Zeile fängt Klicks ab, die keinen Titel treffen (schließt eine offene Liste); die Titel darüber, weil sie
	// danach angemeldet werden.
	za := clip.Rect(image.Rect(0, 0, mx.X, h)).Push(gtx.Ops)
	event.Op(gtx.Ops, &e.menue.zeile)
	za.Pop()
	x := gtx.Dp(8)
	x += zeichneLogoS(gtx, image.Pt(x, gtx.Dp(4)), h-gtx.Dp(8)) + gtx.Dp(10)
	for i := 0; i < menueAnzahl; i++ {
		t := menueTitel(i)
		lbl := material.Label(e.thema, unit.Sp(14), t)
		lbl.Color = farbeText
		g := gtx
		g.Constraints.Min = image.Point{}
		m := op.Record(gtx.Ops)
		d := lbl.Layout(g)
		call := m.Stop()
		r := image.Rect(x, 0, x+d.Size.X+gtx.Dp(20), h-gtx.Dp(1))
		e.menue.titelRahmen[i] = r
		c := &e.menue.titel[i]
		if (e.menue.offen && e.menue.welches == i) || c.Hovered() {
			paint.FillShape(gtx.Ops, farbeGrund, clip.Rect(r).Op())
		}
		if gtx.Focused(c) {
			paint.FillShape(gtx.Ops, farbeAkzent, clip.Stroke{Path: clip.Rect(r.Inset(gtx.Dp(2))).Path(),
				Width: float32(gtx.Dp(2))}.Op())
		}
		tt := op.Offset(image.Pt(x+gtx.Dp(10), (h-d.Size.Y)/2)).Push(gtx.Ops)
		call.Add(gtx.Ops)
		tt.Pop()
		ft := op.Offset(r.Min).Push(gtx.Ops)
		g.Constraints = layout.Exact(r.Size())
		c.Layout(g, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: r.Size()} })
		handZeiger(gtx, r.Size())
		ft.Pop()
		x = r.Max.X
	}
	// Dateiname rechts, gekürzt.
	if e.titel != "" {
		lbl := material.Label(e.thema, unit.Sp(12), e.titel)
		lbl.Color = farbeNebentext
		lbl.MaxLines = 1
		g := gtx
		g.Constraints.Min = image.Point{}
		g.Constraints.Max.X = max(0, mx.X-x-gtx.Dp(24))
		m := op.Record(gtx.Ops)
		d := lbl.Layout(g)
		call := m.Stop()
		tt := op.Offset(image.Pt(mx.X-gtx.Dp(12)-d.Size.X, (h-d.Size.Y)/2)).Push(gtx.Ops)
		call.Add(gtx.Ops)
		tt.Pop()
	}
}

// zeichneLogoS zeichnet das „s“ des Logos (Maße aus internal/icons, dort gegen brand/ geprüft) in der Höhe hoehe bei
// ecke und liefert die Breite.
func zeichneLogoS(gtx layout.Context, ecke image.Point, hoehe int) int {
	box := icons.LogoSBox
	k := float32(hoehe) / float32(box[3])
	breite := int(float32(box[2]) * k)
	zu := func(p icons.Punkt) f32.Point {
		return f32.Pt(float32(ecke.X)+float32(p.X-box[0])*k, float32(ecke.Y)+float32(p.Y-box[1])*k)
	}
	linie := icons.LogoSLinie(12)
	var p clip.Path
	p.Begin(gtx.Ops)
	p.MoveTo(zu(linie[0]))
	for _, q := range linie[1:] {
		p.LineTo(zu(q))
	}
	w := float32(icons.LogoSStrich) * k
	paint.FillShape(gtx.Ops, farbeAkzent, clip.Stroke{Path: p.End(), Width: w}.Op())
	kreis := func(m icons.Punkt, r float32, c color.NRGBA) {
		z := zu(m)
		var k clip.Path
		k.Begin(gtx.Ops)
		k.MoveTo(f32.Pt(z.X+r, z.Y))
		k.Arc(f32.Pt(-r, 0), f32.Pt(-r, 0), 2*math.Pi)
		k.Close()
		paint.FillShape(gtx.Ops, c, clip.Outline{Path: k.End()}.Op())
	}
	kreis(linie[0], w/2, farbeAkzent) // runde Enden
	kreis(linie[len(linie)-1], w/2, farbeAkzent)
	a, pu := icons.LogoSAugapfel, icons.LogoSPupille
	kreis(icons.Punkt{X: a[0], Y: a[1]}, float32(a[2]+1)*k, farbeAkzent) // Rand 2 um den Augapfel
	kreis(icons.Punkt{X: a[0], Y: a[1]}, float32(a[2]-1)*k, color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF})
	kreis(icons.Punkt{X: pu[0], Y: pu[1]}, float32(pu[2])*k, farbeFenster)
	return breite
}

// --- Werkzeugleiste ---

// werkzeugSymbol ist das Symbol eines Werkzeugs (Karte #188).
func werkzeugSymbol(w canvas.Werkzeug) icons.Symbol {
	switch w {
	case canvas.WerkzeugBereich:
		return icons.Bereich
	case canvas.WerkzeugPfeil:
		return icons.Pfeil
	case canvas.WerkzeugLinie:
		return icons.Linie
	case canvas.WerkzeugKasten:
		return icons.Kasten
	case canvas.WerkzeugEllipse:
		return icons.Ellipse
	case canvas.WerkzeugVieleck:
		return icons.Vieleck
	case canvas.WerkzeugTextmarker:
		return icons.Textmarker
	case canvas.WerkzeugFreihand:
		return icons.Freihand
	case canvas.WerkzeugText:
		return icons.Text
	case canvas.WerkzeugSprechblase:
		return icons.Sprechblase
	case canvas.WerkzeugNummer:
		return icons.Nummer
	case canvas.WerkzeugStempel:
		return icons.StempelWerkzeug
	case canvas.WerkzeugSpotlight:
		return icons.Spotlight
	case canvas.WerkzeugLupe:
		return icons.LupeWerkzeug
	case canvas.WerkzeugSchwaerzen:
		return icons.Schwaerzen
	case canvas.WerkzeugVerpixeln:
		return icons.Verpixeln
	case canvas.WerkzeugWeichzeichnen:
		return icons.Weichzeichnen
	case canvas.WerkzeugZuschneiden:
		return icons.Zuschneiden
	case canvas.WerkzeugStauchen:
		return icons.Stauchen
	}
	return icons.Auswahl
}

// werkzeugRahmen liefert die Lage der Gruppenknöpfe und des Farbfelds (Fensterpixel); unten bleibt der Umschalter «/».
// Passt die Leiste nicht in die Höhe zwischen Menüzeile und Umschalter, werden Knöpfe und Abstände gleichmäßig kleiner,
// bis zur Kantenlänge werkzeugKnopfMinDp; erst darunter schneidet die Leiste unten ab, und Werkzeuge und Farbe bleiben
// über das Menü „Werkzeuge“, die Buchstaben und die Fußzeile erreichbar (F-516, ADR-0031 Nachtrag 3; mit neun Gruppen
// erst unter rund 400 dp Fensterhöhe, Nachtrag 19 Punkt 6).
func werkzeugRahmen(gtx layout.Context, ws []werkzeugKnopf) (knoepfe []image.Rectangle, farbe image.Rectangle) {
	oben, unten := gtx.Dp(menuezeileDp), umschalterRahmenIn(gtx, gtx.Dp(werkzeugeDp)).Min.Y
	k, rand, gruppe, abstand, vorFarbe := gtx.Dp(werkzeugKnopfDp), gtx.Dp(8), gtx.Dp(8), gtx.Dp(4), gtx.Dp(16)
	gruppen := 0
	for _, w := range ws {
		if werkzeugGruppen[w.g].abstand {
			gruppen++
		}
	}
	// Bedarf von oben: Rand, Knöpfe mit Abständen, Gruppenabstände, Abstand vor dem Farbfeld, Farbfeld, Rand.
	bedarf := 2*rand + (len(ws)+1)*k + (len(ws)-1)*abstand + gruppen*gruppe + vorFarbe
	if frei := unten - oben; bedarf > frei && frei > 0 {
		f := float64(frei) / float64(bedarf)
		skal := func(v int) int { return int(float64(v) * f) }
		k = max(gtx.Dp(werkzeugKnopfMinDp), skal(k))
		rand, gruppe, abstand, vorFarbe = skal(rand), skal(gruppe), skal(abstand), skal(vorFarbe)
	}
	x := (gtx.Dp(werkzeugeDp) - k) / 2
	y := oben + rand
	for i, w := range ws {
		if werkzeugGruppen[w.g].abstand {
			y += gruppe
		}
		knoepfe = append(knoepfe, image.Rect(x, y, x+k, y+k))
		y += k
		if i < len(ws)-1 {
			y += abstand
		}
	}
	y += vorFarbe
	return knoepfe, image.Rect(x, y, x+k, y+k)
}

// zeichneWerkzeugleiste zeichnet die Leiste links: Werkzeuge mit Rand und Grund, das aktive grün, darunter das
// Farbfeld; Hinweis mit Name und Kürzel rechts neben dem Knopf (ADR-0031 Punkt 2).
func (e *editor) zeichneWerkzeugleiste(gtx layout.Context) {
	mx := gtx.Constraints.Max
	b := e.werkzeugBreite(gtx)
	oben, unten := gtx.Dp(menuezeileDp), mx.Y-gtx.Dp(fusszeileDp)
	paint.FillShape(gtx.Ops, farbeLeisteVoll, clip.Rect(image.Rect(0, oben, b, unten)).Op())
	paint.FillShape(gtx.Ops, farbeLinie, clip.Rect(image.Rect(b-gtx.Dp(1), oben, b, unten)).Op())
	e.wl.folge(e.s.Werkzeug)
	if e.wl.namen { // ausgeklappt mit Namen und Kürzeln (ADR-0031 Nachtrag 19 Punkt 3)
		e.zeichneWerkzeugNamen(gtx, b)
		e.zeichneUmschalter(gtx, b)
		return
	}
	e.wl.zeileRahmen = [werkzeugAnzahl]image.Rectangle{}
	e.wl.kopfRahmen = [gruppenAnzahl]image.Rectangle{}
	ws := e.werkzeugKnoepfe()
	rahmen, farbe := werkzeugRahmen(gtx, ws)
	for i, w := range ws {
		e.wl.knopfRahmen[w.g] = rahmen[i]
		e.werkzeugKnopfZeichnen(gtx, w.c, rahmen[i], werkzeugSymbol(w.w), e.s.Werkzeug == w.w)
		if mehrereVarianten(w.g) {
			f := farbeNebentext
			if e.s.Werkzeug == w.w {
				f = farbeText
			}
			zeichneVariantenDreieck(gtx, rahmen[i], f)
			rechtsAnmelden(gtx, &e.wl.rechts[w.g], rahmen[i]) // über dem Knopf, lässt ihm Zeiger und Linksklick (PassOp)
		}
	}
	e.farbKnopfRahmen = image.Rectangle{}
	if !e.seiteAngedockt(gtx) && e.s.Seitenleiste().Farbe { // nur bei eingeklappter Leiste (Nachtrag 17 Punkt 8)
		e.farbKnopfRahmen = farbe
		e.farbKnopf(gtx, farbe)
	}
	e.zeichneUmschalter(gtx, b) // nach den Knöpfen: Tab erreicht ihn nach dem letzten Werkzeug
	if e.menue.offen {
		return
	}
	for _, w := range e.hinweisKnoepfe(gtx) {
		for i, x := range ws {
			if x.c == w.c {
				e.zeichneHinweis(gtx, werkzeugHinweis(w), image.Pt(rahmen[i].Max.X+gtx.Dp(8),
					rahmen[i].Min.Y+gtx.Dp(8)))
			}
		}
	}
}

// werkzeugKnopfZeichnen: eckiger Knopf mit Rand, Grund und Symbol; aktiv grün gefüllt; Fokusring 2 px orange.
func (e *editor) werkzeugKnopfZeichnen(gtx layout.Context, c *widget.Clickable, r image.Rectangle, s icons.Symbol, aktiv bool) {
	grund, rand := farbeGrund, farbeLinie
	switch {
	case aktiv:
		grund, rand = farbeAuswahl, farbeAuswahl
	case c.Hovered():
		rand = farbeNebentext
	}
	paint.FillShape(gtx.Ops, grund, clip.Rect(r).Op())
	paint.FillShape(gtx.Ops, rand, clip.Stroke{Path: clip.Rect(r).Path(), Width: float32(gtx.Dp(1))}.Op())
	if gtx.Focused(c) {
		paint.FillShape(gtx.Ops, farbeAkzent, clip.Stroke{Path: clip.Rect(r.Inset(-gtx.Dp(3))).Path(),
			Width: float32(gtx.Dp(2))}.Op())
	}
	seite := min(gtx.Dp(24), r.Dx()*3/5) // schrumpft mit dem Knopf (F-516)
	ecke := r.Min.Add(image.Pt((r.Dx()-seite)/2, (r.Dy()-seite)/2))
	zeichneSymbol(gtx, s, ecke, seite, farbeText, farbeAkzent)
	t := op.Offset(r.Min).Push(gtx.Ops)
	g := gtx
	g.Constraints = layout.Exact(r.Size())
	c.Layout(g, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: r.Size()} })
	handZeiger(gtx, r.Size())
	t.Pop()
}

// farbKnopf ist die Vorschau der Farbe unten in der Werkzeugleiste, solange die rechte Leiste eingeklappt ist (ADR-0031
// Nachtrag 17 Punkt 8; vorher das Farbpaar aus Ring und Quadrat, ADR-0021 Nachträge 11 und 29): dieselbe Vorschau wie im
// Kopf der Farbe. Ein Klick zeigt den Abschnitt Farbe der Leiste (editor.farbKnopfGeklickt).
func (e *editor) farbKnopf(gtx layout.Context, r image.Rectangle) {
	c := &e.knoepfe.farbe
	e.zeichneFarbVorschau(gtx, r)
	if c.Hovered() {
		paint.FillShape(gtx.Ops, farbeNebentext, clip.Stroke{Path: clip.Rect(r).Path(), Width: float32(gtx.Dp(1))}.Op())
	}
	seiteKnopf(gtx, c, r)
	if !e.menue.offen && (c.Hovered() || gtx.Focused(c)) {
		e.zeichneHinweis(gtx, i18n.T("Color: show in the sidebar"), image.Pt(r.Max.X+gtx.Dp(8), r.Min.Y+gtx.Dp(4)))
	}
}

// zeichneKeine legt den roten Schrägstrich „keine Füllung“ über r.
func zeichneKeine(gtx layout.Context, r image.Rectangle) {
	var p clip.Path
	p.Begin(gtx.Ops)
	p.MoveTo(f32.Pt(float32(r.Min.X+gtx.Dp(2)), float32(r.Max.Y-gtx.Dp(2))))
	p.LineTo(f32.Pt(float32(r.Max.X-gtx.Dp(2)), float32(r.Min.Y+gtx.Dp(2))))
	paint.FillShape(gtx.Ops, farbeRot, clip.Stroke{Path: p.End(), Width: float32(gtx.Dp(2))}.Op())
}

// tauschKnopf zeichnet den Knopf ⇄ (zwei gegenläufige Pfeile) in r und meldet ihn an; grau ohne Füllung.
func (e *editor) tauschKnopf(gtx layout.Context, c *widget.Clickable, r image.Rectangle) {
	farbe := farbeText
	switch {
	case !e.s.KannTauschen():
		farbe = farbeLinie
	case c.Hovered():
		farbe = farbeAkzent
	}
	zeichneTausch(gtx, r.Inset(max(1, r.Dx()/8)), farbe)
	seiteKnopf(gtx, c, r)
}

// zeichneTausch zeichnet ⇄ in r: oben ein Pfeil nach rechts, unten einer nach links.
func zeichneTausch(gtx layout.Context, r image.Rectangle, c color.NRGBA) {
	w, h := float32(r.Dx()), float32(r.Dy())
	o := f32.Pt(float32(r.Min.X), float32(r.Min.Y))
	pt := func(x, y float32) f32.Point { return o.Add(f32.Pt(x*w, y*h)) }
	strich := float32(max(1, gtx.Dp(1)))
	pfeil := func(y, von, bis float32) {
		var p clip.Path
		p.Begin(gtx.Ops)
		p.MoveTo(pt(von, y))
		p.LineTo(pt(bis, y))
		paint.FillShape(gtx.Ops, c, clip.Stroke{Path: p.End(), Width: strich * 1.5}.Op())
		d := float32(0.3)
		if bis < von {
			d = -d
		}
		var s clip.Path
		s.Begin(gtx.Ops)
		s.MoveTo(pt(bis, y))
		s.LineTo(pt(bis-d, y-0.22))
		s.LineTo(pt(bis-d, y+0.22))
		s.Close()
		paint.FillShape(gtx.Ops, c, clip.Outline{Path: s.End()}.Op())
	}
	pfeil(0.28, 0.05, 0.95)
	pfeil(0.72, 0.95, 0.05)
}

// zeichneSymbol zeichnet ein Symbol aus internal/icons als gefüllte Vielecke im Quadrat (ecke, seite).
func zeichneSymbol(gtx layout.Context, s icons.Symbol, ecke image.Point, seite int, vorn, akzent color.NRGBA) {
	k := float32(seite) / icons.Raster
	for _, t := range s.Teile {
		var p clip.Path
		p.Begin(gtx.Ops)
		for i, q := range t.Punkte {
			pt := f32.Pt(float32(ecke.X)+float32(q.X)*k, float32(ecke.Y)+float32(q.Y)*k)
			if i == 0 {
				p.MoveTo(pt)
			} else {
				p.LineTo(pt)
			}
		}
		p.Close()
		c := vorn
		if t.Akzent {
			c = akzent
		}
		paint.FillShape(gtx.Ops, c, clip.Outline{Path: p.End()}.Op())
	}
}

// zeichneHinweis zeichnet ein eckiges Schild mit text, links oben bei ecke (im Fenster gehalten).
func (e *editor) zeichneHinweis(gtx layout.Context, text string, ecke image.Point) {
	r := op.Record(gtx.Ops)
	g := gtx
	g.Constraints.Min = image.Point{}
	lbl := material.Label(e.thema, unit.Sp(12), text)
	lbl.Color = farbeText
	d := lbl.Layout(g)
	call := r.Stop()
	rand := gtx.Dp(6)
	fl := image.Rectangle{Max: d.Size.Add(image.Pt(2*rand, rand))}
	ecke.X = max(0, min(ecke.X, gtx.Constraints.Max.X-fl.Dx()))
	t := op.Offset(ecke).Push(gtx.Ops)
	paint.FillShape(gtx.Ops, farbeLeisteVoll, clip.Rect(fl).Op())
	paint.FillShape(gtx.Ops, farbeLinie, clip.Stroke{Path: clip.Rect(fl).Path(), Width: float32(gtx.Dp(1))}.Op())
	tt := op.Offset(image.Pt(rand, rand/2)).Push(gtx.Ops)
	call.Add(gtx.Ops)
	tt.Pop()
	t.Pop()
}

// --- Fußzeile ---

// fussText ist der Text eines Felds der Fußzeile in der Sprache (ADR-0014; Zahlenformat über den Kontext); Schalter
// haben keinen Text, nur ein Symbol.
func fussText(f canvas.FussFeld) string {
	switch f.Art {
	case canvas.FeldAuswahl:
		if f.Dreht { // während des Ziehens am Drehgriff der Winkel (ADR-0062 Punkt 5)
			return drehMeldung(f.Drehung)
		}
		return fmt.Sprintf(i18n.TK("status bar", "Selection %d × %d px"), f.Groesse.X, f.Groesse.Y)
	case canvas.FeldZeiger:
		return fmt.Sprintf(i18n.TK("status bar", "at %d, %d"), f.Ort.X, f.Ort.Y)
	case canvas.FeldBild:
		t := fmt.Sprintf(i18n.TK("status bar", "Image %d × %d"), f.Groesse.X, f.Groesse.Y)
		if f.Gestaucht {
			t = fmt.Sprintf(i18n.TK("status bar", "Image %d × %d (cut out)"), f.Groesse.X, f.Groesse.Y)
		}
		if f.Ausgabe != (image.Point{}) { // Ausgabeskala (ADR-0059 Nachtrag 3 Punkt 5)
			t = fmt.Sprintf(i18n.TK("status bar", "%s → %d × %d"), t, f.Ausgabe.X, f.Ausgabe.Y)
		}
		return t
	case canvas.FeldZoom:
		return fmt.Sprintf(i18n.TK("status bar", "%d%%"), f.Zoom)
	case canvas.FeldStand:
		if f.Ungesichert {
			return i18n.T("unsaved")
		}
		return i18n.T("saved")
	}
	return ""
}

// fussKnopf ist das Clickable eines anklickbaren Felds (nil: nur Anzeige).
func (e *editor) fussKnopf(a canvas.FeldArt) *widget.Clickable {
	switch a {
	case canvas.FeldZoom:
		return &e.knoepfe.fussZoom
	case canvas.FeldEinrasten:
		return &e.knoepfe.fussEinrasten
	case canvas.FeldNavigator:
		return &e.knoepfe.fussNavigator
	case canvas.FeldLeiste:
		return &e.knoepfe.fussLeiste
	}
	return nil
}

// fussSchalter liefert zum Schalter a die Aktion des Menüs Ansicht und sein Symbol (ADR-0031 Nachtrag 14).
func fussSchalter(a canvas.FeldArt) (aktion, icons.Symbol) {
	switch a {
	case canvas.FeldEinrasten:
		return aktEinrasten, icons.Einrasten
	case canvas.FeldNavigator:
		return aktNavigator, icons.Navigator
	case canvas.FeldLeiste:
		return aktLeiste, icons.LeisteUnten
	}
	return aktKeine, icons.Symbol{}
}

// fussFelder sind die Felder der Fußzeile: die der Sitzung und, vor dem Zoom, der Schalter der Leiste der letzten
// Aufnahmen, die nur die Oberfläche kennt; Zustand und Bedienbarkeit der Schalter kommen aus dem Menü Ansicht.
func (e *editor) fussFelder() []canvas.FussFeld {
	ff := e.s.FussFelder(e.zeigerAnsicht())
	if n := len(ff); n > 0 && ff[n-1].Art == canvas.FeldZoom {
		ff = append(ff[:n-1:n-1], canvas.FussFeld{Art: canvas.FeldLeiste, Schalter: true}, ff[n-1])
	}
	for i := range ff {
		if !ff[i].Schalter {
			continue
		}
		akt, _ := fussSchalter(ff[i].Art)
		en, _ := e.ansichtEintrag(akt)
		ff[i].An = en.aktiv
	}
	return ff
}

// ansichtEintrag ist der Eintrag des Menüs Ansicht zur Aktion a.
func (e *editor) ansichtEintrag(a aktion) (menueEintrag, bool) {
	for _, en := range e.menueEintraegeVon(menueAnsicht) {
		if en.akt == a {
			return en, true
		}
	}
	return menueEintrag{}, false
}

// fussSchalterText ist der Text der linken Seite, solange ein Schalter unter dem Zeiger liegt oder den Fokus hat:
// Name, Zustand und Kürzel, bei einem grauen Schalter die Erklärung seines Menüeintrags (ADR-0031 Nachtrag 14 Punkt 3,
// Kritik #319 K-3); der Schalter unter dem Zeiger geht dem mit Fokus vor (K-4). Leer sonst.
func (e *editor) fussSchalterText(gtx layout.Context) string {
	schalter := []canvas.FeldArt{canvas.FeldEinrasten, canvas.FeldNavigator, canvas.FeldLeiste}
	for _, zeiger := range []bool{true, false} {
		for _, a := range schalter {
			k := e.fussKnopf(a)
			if _, da := e.fussFeldRahmen[a]; !da || (zeiger && !k.Hovered()) || (!zeiger && !gtx.Focused(k)) {
				continue
			}
			akt, _ := fussSchalter(a)
			en, _ := e.ansichtEintrag(akt)
			if !e.schalterBedienbar(en) {
				return en.erklaerung
			}
			t := fmt.Sprintf(i18n.TK("status bar", "%s: off"), en.text)
			if en.aktiv {
				t = fmt.Sprintf(i18n.TK("status bar", "%s: on"), en.text)
			}
			if kz := kuerzelText(akt); kz != "" {
				t += " (" + kz + ")"
			}
			return t
		}
	}
	return ""
}

// schalterBedienbar meldet, ob ein Schalter der Fußzeile wirken darf: sein Menüeintrag ist bedienbar, und es gelten
// dieselben Sperren wie für das Menü (kein Speichern) und für modale Tafeln (Übersicht F1, Einstellungen, volle Ansicht
// der Bibliothek) — Kritik #319 K-1, K-2.
// !e.bibl.offen ist doppelte Sicherung: In der vollen Ansicht ist der Menüeintrag ohnehin grau.
func (e *editor) schalterBedienbar(en menueEintrag) bool {
	return en.an && !e.s.SpeichernLaeuft() && !e.hilfeOffen && !e.tafelOffen() && !e.bibl.offen
}

// fussLinks ist der Text der linken Seite der Fußzeile: Meldung bzw. Hinweis des Werkzeugs, die Erklärung eines grauen
// Menüeintrags oder der Hinweis eines Schalters; eine Meldung oder ein Fehler weicht dem Schalterhinweis nicht.
func (e *editor) fussLinks(gtx layout.Context) (links string, fehler, meldung bool) {
	links, fehler, meldung = canvas.StatusZeile(&e.meldung, e.s.D.Stand(), e.s.Werkzeug, e.hinweis(), e.s.TextLaeuft())
	if t := e.menueErklaerung(gtx); t != "" { // grauer Menüeintrag unter Zeiger oder Fokus (ADR-0026 Nachtrag 8)
		return t, false, false
	}
	if t := e.fussSchalterText(gtx); t != "" && !meldung && !fehler { // Schalter unter Zeiger oder Fokus
		links = t
	}
	if e.griff.ueber && !meldung && !fehler { // Griff „Bild“ (ADR-0061 Teil c)
		links = i18n.T("Drag the image size field into another program to hand over the image.")
	}
	return links, fehler, meldung
}

// zeichneFusszeile: links die Meldung bzw. der Hinweis des Werkzeugs (canvas.StatusZeile), rechts die Felder
// (ADR-0031 Punkt 4).
func (e *editor) zeichneFusszeile(gtx layout.Context) {
	mx := gtx.Constraints.Max
	h := gtx.Dp(fusszeileDp)
	y0 := mx.Y - h
	paint.FillShape(gtx.Ops, farbeLeisteVoll, clip.Rect(image.Rect(0, y0, mx.X, mx.Y)).Op())
	paint.FillShape(gtx.Ops, farbeLinie, clip.Rect(image.Rect(0, y0, mx.X, y0+gtx.Dp(1))).Op())
	// Meldung zuerst (Sitzungs-QA B-1): Eine Meldung (Speichern, Warnung, Fehler) behält ihren ganzen Text, solange
	// zwei Drittel der Breite reichen; die Felder weichen von links her. Der bloße Bedienhinweis des Werkzeugs weicht
	// dagegen den Feldern (mindestens ein Drittel bleibt ihm).
	links, fehler, meldung := e.fussLinks(gtx)
	grenze := mx.X / 3
	if (meldung || fehler) && links != "" {
		lbl := material.Label(e.thema, unit.Sp(12), links)
		g := gtx
		g.Constraints.Min = image.Point{}
		g.Constraints.Max.X = mx.X
		m := op.Record(gtx.Ops)
		d := lbl.Layout(g)
		m.Stop()
		grenze = max(grenze, min(mx.X*2/3, d.Size.X+gtx.Dp(36)))
	}
	felder := e.fussFelder()
	e.fussRahmen = e.fussRahmen[:0]
	clear(e.fussFeldRahmen)
	if e.fussFeldRahmen == nil {
		e.fussFeldRahmen = map[canvas.FeldArt]image.Rectangle{}
	}
	// Die Felder werden von rechts her gelegt (links weichen sie der Meldung); die Klickflächen kommen danach von
	// links nach rechts an die Reihe, damit Tab sie in der Reihenfolge des Bildschirms besucht (F-515).
	type fussKlick struct {
		r image.Rectangle
		k *widget.Clickable
	}
	var klicks []fussKlick
	x := mx.X
	for i := len(felder) - 1; i >= 0; i-- {
		f := felder[i]
		innen := gtx.Dp(10)
		k := e.fussKnopf(f.Art)
		if f.Schalter { // Symbolknopf (ADR-0031 Nachtrag 14)
			akt, sym := fussSchalter(f.Art)
			en, _ := e.ansichtEintrag(akt)
			seite := gtx.Dp(16)
			breite := seite + 2*gtx.Dp(7)
			r := image.Rect(x-breite, y0+gtx.Dp(1), x, mx.Y)
			if x-breite < grenze {
				break
			}
			e.fussRahmen = append(e.fussRahmen, r)
			e.fussFeldRahmen[f.Art] = r
			knopf := image.Rect(r.Min.X+gtx.Dp(3), y0+gtx.Dp(4), r.Max.X-gtx.Dp(3), mx.Y-gtx.Dp(3))
			bedienbar := e.schalterBedienbar(en)
			switch {
			case f.An && bedienbar:
				paint.FillShape(gtx.Ops, farbeAuswahl, clip.Rect(knopf).Op())
			case bedienbar && k.Hovered():
				paint.FillShape(gtx.Ops, farbeGrund, clip.Rect(knopf).Op())
			}
			if gtx.Focused(k) {
				paint.FillShape(gtx.Ops, farbeAkzent, clip.Stroke{Path: clip.Rect(knopf).Path(),
					Width: float32(gtx.Dp(2))}.Op())
			}
			vorn, akz := farbeText, farbeAkzent
			if !bedienbar {
				vorn, akz = farbeNebentext, farbeNebentext
			}
			zeichneSymbol(gtx, sym, image.Pt(r.Min.X+(breite-seite)/2, y0+(h-seite)/2), seite, vorn, akz)
			// Immer angemeldet (Verify 0066146a V-1): Ein grauer Schalter behält so den Tastaturfokus über F1 und das
			// Speichern hinweg und zeigt seine Erklärung; wirken lässt ihn nur fussAuswerten (schalterBedienbar).
			klicks = append(klicks, fussKlick{r, k})
			x = r.Min.X
			continue
		}
		text := fussText(f)
		c := farbeNebentext
		if f.Art == canvas.FeldStand {
			c = farbeGruenText
			if f.Ungesichert {
				c = farbeAkzent
			}
		}
		lbl := material.Label(e.thema, unit.Sp(12), text)
		lbl.Color = c
		lbl.MaxLines = 1
		g := gtx
		g.Constraints.Min = image.Point{}
		m := op.Record(gtx.Ops)
		d := lbl.Layout(g)
		call := m.Stop()
		pfeil := 0 // ▾ hinter dem Text: das Feld klappt eine Liste auf (Muster v2)
		if f.Klickbar {
			pfeil = gtx.Dp(14)
		}
		breite := d.Size.X + 2*innen + pfeil
		r := image.Rect(x-breite, y0+gtx.Dp(1), x, mx.Y)
		if x-breite < grenze { // links bleibt Platz für die Meldung; überzählige Felder fallen weg
			break
		}
		e.fussRahmen = append(e.fussRahmen, r)
		e.fussFeldRahmen[f.Art] = r
		if k != nil && f.Klickbar && k.Hovered() || f.Art == canvas.FeldBild && e.griff.ueber {
			paint.FillShape(gtx.Ops, farbeGrund, clip.Rect(r).Op())
		}
		if f.Art == canvas.FeldBild { // Griff: das Bild an ein anderes Programm ziehen (ADR-0061 Teil c)
			e.griff.rahmen = r
			ft := op.Offset(r.Min).Push(gtx.Ops)
			c := clip.Rect(image.Rectangle{Max: r.Size()}).Push(gtx.Ops)
			pointer.CursorGrab.Add(gtx.Ops)
			event.Op(gtx.Ops, &e.griff)
			c.Pop()
			ft.Pop()
		}
		if k != nil && gtx.Focused(k) {
			paint.FillShape(gtx.Ops, farbeAkzent, clip.Stroke{Path: clip.Rect(r.Inset(gtx.Dp(2))).Path(),
				Width: float32(gtx.Dp(2))}.Op())
		}
		paint.FillShape(gtx.Ops, farbeLinie, clip.Rect(image.Rect(r.Min.X, r.Min.Y+gtx.Dp(6), r.Min.X+gtx.Dp(1),
			r.Max.Y-gtx.Dp(6))).Op())
		tt := op.Offset(image.Pt(r.Min.X+innen, y0+(h-d.Size.Y)/2)).Push(gtx.Ops)
		call.Add(gtx.Ops)
		tt.Pop()
		if pfeil > 0 {
			zeichneAufklappPfeil(gtx, image.Pt(r.Max.X-innen-gtx.Dp(8), y0+h/2), c)
		}
		if k != nil && f.Klickbar {
			klicks = append(klicks, fussKlick{r, k})
		}
		x = r.Min.X
	}
	for i := len(klicks) - 1; i >= 0; i-- {
		r, k := klicks[i].r, klicks[i].k
		ft := op.Offset(r.Min).Push(gtx.Ops)
		g := gtx
		g.Constraints = layout.Exact(r.Size())
		k.Layout(g, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: r.Size()} })
		handZeiger(gtx, r.Size())
		ft.Pop()
	}
	// Meldung bzw. Hinweis links, bis vor die Felder (gekürzt).
	if links == "" {
		return
	}
	c := farbeNebentext
	switch {
	case fehler:
		c = farbeRot
	case meldung:
		c = farbeGruenText
	}
	lbl := material.Label(e.thema, unit.Sp(12), links)
	lbl.Color = c
	lbl.MaxLines = 1
	g := gtx
	g.Constraints.Min = image.Point{}
	g.Constraints.Max.X = max(0, x-gtx.Dp(24))
	m := op.Record(gtx.Ops)
	d := lbl.Layout(g)
	call := m.Stop()
	tt := op.Offset(image.Pt(gtx.Dp(12), y0+(h-d.Size.Y)/2)).Push(gtx.Ops)
	call.Add(gtx.Ops)
	tt.Pop()
}

// zeichneAufklappPfeil zeichnet ein kleines ▾ (8 × 4 dp) mit der Mitte der Oberkante bei m.
func zeichneAufklappPfeil(gtx layout.Context, m image.Point, c color.NRGBA) {
	b, h := float32(gtx.Dp(4)), float32(gtx.Dp(4))
	o := f32.Pt(float32(m.X), float32(m.Y)-h/2)
	var p clip.Path
	p.Begin(gtx.Ops)
	p.MoveTo(o.Add(f32.Pt(-b, 0)))
	p.LineTo(o.Add(f32.Pt(b, 0)))
	p.LineTo(o.Add(f32.Pt(0, h)))
	p.Close()
	paint.FillShape(gtx.Ops, c, clip.Outline{Path: p.End()}.Op())
}

// fussAuswerten: Ein Klick auf das Feld Zoom klappt dessen Liste auf (ADR-0031 Punkt 4, Nachtrag 3), Enter auf dem
// fokussierten Feld öffnet sie mit Fokus auf dem ersten Eintrag (knopfPerTaste); ein Schalter wirkt wie sein Eintrag im
// Menü Ansicht und nur, wenn er bedienbar ist (Nachtrag 14, schalterBedienbar; auch die Leertaste, die Gio am Knopf
// selbst bedient, landet hier).
func (e *editor) fussAuswerten(gtx layout.Context) {
	an := func() bool { return !e.s.SpeichernLaeuft() && !e.bibl.offen }
	e.griffAuswerten(gtx)
	if e.knoepfe.fussZoom.Clicked(gtx) && an() {
		e.menueOeffne(listeZoom, false)
	}
	for _, a := range []canvas.FeldArt{canvas.FeldEinrasten, canvas.FeldNavigator, canvas.FeldLeiste} {
		if !e.fussKnopf(a).Clicked(gtx) {
			continue
		}
		akt, _ := fussSchalter(a)
		if en, ok := e.ansichtEintrag(akt); ok && e.schalterBedienbar(en) {
			e.fuehreAus(gtx, akt, true)
		}
	}
}

// listenAnker ist das Rechteck, an dem die Liste i aufklappt: die Farbe am Farbfeld der Werkzeugleiste, der Zoom am
// Feld der Fußzeile; fehlt es (schmales Fenster), die rechte untere Ecke über der Fußzeile.
func (e *editor) listenAnker(i int) image.Rectangle {
	if i == listeVarianten || i == listeBildgroesse { // Varianten: rechts am Gruppenknopf (ADR-0031 Nachtrag 19)
		return e.wl.anker
	}
	if i == listeKontext { // Kontextmenü: am Punkt des Rechtsklicks (ADR-0038)
		return e.kontext.anker
	}
	if i == listeZeitraum { // Zeitraum der Ansicht der Bibliothek: am Feld im Kopf (ADR-0036)
		return e.bibl.zeitRahmen
	}
	if i == listeKopfAnfang || i == listeKopfEnde { // Spitze des Pfeils: am Feld der rechten Leiste (Inhaltskoordinaten)
		r := e.pfeilform.rahm[i-listeKopfAnfang]
		if r.Empty() {
			return image.Rectangle{}
		}
		return r.Sub(image.Pt(0, e.seite.roll.rollen))
	}
	if i == listePalette || i == listePalettenMenue { // Paletten: am Feld, an „⋯“ bzw. am Farbfeld (Inhaltskoordinaten)
		ff := &e.seite.ff
		r := ff.feldRahmen
		if i == listePalettenMenue {
			r = ff.mehrRahmen
			if ff.zielFeld {
				r = ff.zielRahmen
			}
		}
		if r.Empty() {
			return image.Rectangle{}
		}
		return r.Sub(image.Pt(0, e.seite.roll.rollen))
	}
	if i == listeStrichart { // Strichart: am Feld der rechten Leiste (Inhaltskoordinaten)
		if e.strichart.rahm.Empty() {
			return image.Rectangle{}
		}
		return e.strichart.rahm.Sub(image.Pt(0, e.seite.roll.rollen))
	}
	if i == listeGroessen { // gängige Größen: am Feld Bild der Fußzeile (ADR-0059 Nachtrag 6 Punkt 6)
		return e.fussFeldRahmen[canvas.FeldBild]
	}
	if i == listeTafelWahl { // Format der Export- bzw. Web-Tafel: am Feld (ADR-0025 Nachtrag 8)
		return e.tafelWahlAnker()
	}
	if i == listeEinstellung { // Auswahl der Einstellungstafel: am Feld (ADR-0034)
		if z := e.einst.listeZeile; z >= 0 && z < len(tafelZeilen) {
			return e.einst.rahmen.feld[z]
		}
		return image.Rectangle{}
	}
	if r, ok := e.fussFeldRahmen[canvas.FeldZoom]; ok {
		return r
	}
	return image.Rectangle{}
}

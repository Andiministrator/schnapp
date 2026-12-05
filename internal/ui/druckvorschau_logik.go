// SPDX-License-Identifier: GPL-3.0-or-later

package ui

// Logik der Drucktafel (ADR-0057 Nachtrag 2) ohne Zeichnen: Papier, Ausrichtung, Größe und Rand, Fokus und Tasten,
// die Seite aus Tafel und Antwort des Druckdialogs. Zeichnen und Ereignisse in druckvorschau.go.

import (
	"image"
	"strconv"
	"strings"

	"gioui.org/io/key"
	"gioui.org/widget"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/pdf"
	"github.com/Andiministrator/schnapp/internal/portal"
)

// druckPapiere sind die Papierformate der Tafel (Maße hochkant in mm).
var druckPapiere = []portal.Papier{
	{Name: "iso_a4", PPD: "A4", BreiteMM: 210, HoeheMM: 297},
	{Name: "iso_a5", PPD: "A5", BreiteMM: 148, HoeheMM: 210},
	{Name: "iso_a3", PPD: "A3", BreiteMM: 297, HoeheMM: 420},
	{Name: "na_letter", PPD: "Letter", BreiteMM: 215.9, HoeheMM: 279.4},
	{Name: "na_legal", PPD: "Legal", BreiteMM: 215.9, HoeheMM: 355.6},
}

// Stellen in druckPapiere.
const (
	papierA4     = 0
	papierLetter = 3
)

// letterLaender sind die Länder, in denen Letter üblich ist (glibc LC_PAPER: Amerika außer den A4-Ländern, Philippinen).
var letterLaender = map[string]bool{"US": true, "CA": true, "MX": true, "PH": true, "CL": true, "CO": true,
	"VE": true, "PR": true, "CR": true, "GT": true, "PA": true, "SV": true, "DO": true, "NI": true}

// papierVorgabe wählt Letter, wenn das Land der Sprache ein Letter-Land ist (LC_ALL, sonst LC_PAPER, sonst LANG, wie
// POSIX), sonst A4 (ADR-0057 Nachtrag 2 Punkt 1, Nachtrag 3).
func papierVorgabe(getenv func(string) string) int {
	for _, k := range []string{"LC_ALL", "LC_PAPER", "LANG"} {
		w := getenv(k)
		if w == "" {
			continue
		}
		w, _, _ = strings.Cut(w, ".")
		w, _, _ = strings.Cut(w, "@")
		if _, land, ok := strings.Cut(w, "_"); ok && letterLaender[land] {
			return papierLetter
		}
		return papierA4
	}
	return papierA4
}

// druckAusrichtung ist die Wahl der Ausrichtung.
type druckAusrichtung int

const (
	druckAuto druckAusrichtung = iota // quer, wenn das Bild breiter als hoch ist
	druckHoch
	druckQuer
	druckAusrichtungen
)

// Grenzen des Rands in mm.
const (
	druckRandMax     = 50
	druckRandVorgabe = 10
	druckRandStellen = 2
)

// druckVorgabe ist die Wahl der Tafel; das Fenster merkt sie bis zum Schließen (Punkt 4).
type druckVorgabe struct {
	papier      int
	ausrichtung druckAusrichtung
	fuellen     bool // „Fit to page“ statt „Shrink to fit“
	randMM      int
}

// quer meldet die Ausrichtung für ein Bild der Größe bild.
func (v druckVorgabe) quer(bild image.Point) bool {
	switch v.ausrichtung {
	case druckHoch:
		return false
	case druckQuer:
		return true
	}
	return bild.X > bild.Y
}

// portal ist die Vorbelegung des Druckdialogs (Punkt 3).
func (v druckVorgabe) portal(bild image.Point) portal.Druckvorgabe {
	return portal.Druckvorgabe{Quer: v.quer(bild), Papier: druckPapiere[v.papier], RandMM: float64(v.randMM)}
}

// druckSeiteMit macht die Seite aus der Antwort des Dialogs w und der Wahl v (Punkt 3): Papier und Ausrichtung aus der
// Antwort, sonst aus der Wahl; Rand der größere aus beiden; Bild bei 96 dpi mal faktor höchstens, mit „Fit to page“ so
// groß, wie die bedruckbare Fläche es zulässt. bild ist die Größe des gedruckten Bilds in Pixeln.
func druckSeiteMit(w portal.Druckwahl, v druckVorgabe, bild image.Point, faktor float64) pdf.Seite {
	b, h, quer := mmZuPt(w.BreiteMM), mmZuPt(w.HoeheMM), w.Quer
	if b <= 0 || h <= 0 {
		p := druckPapiere[v.papier]
		b, h, quer = mmZuPt(p.BreiteMM), mmZuPt(p.HoeheMM), v.quer(bild)
	}
	if quer && b < h {
		b, h = h, b
	}
	b, h = min(b, pdf.MaxSeite), min(h, pdf.MaxSeite)
	rand := mmZuPt(w.RandMM)
	if 2*rand >= min(b, h) { // ein Rand ohne Fläche (unsinnige Angabe) gilt nicht
		rand = 0
	}
	// Der Rand der Tafel gilt, wenn er größer ist, höchstens ein Viertel der kürzeren Seite (Sitzungs-Kritik B-4: vorher
	// fiel ein zu großer Rand ganz weg und es wurde randlos gedruckt).
	rand = max(rand, min(mmZuPt(float64(v.randMM)), min(b, h)/4))
	dpi := 96 * faktor
	if v.fuellen && bild.X > 0 && bild.Y > 0 {
		dpi = max(float64(bild.X)*72/(b-2*rand), float64(bild.Y)*72/(h-2*rand))
	}
	return pdf.Seite{Breite: b, Hoehe: h, Rand: rand, DPI: dpi}
}

// druckSeite ist die Seite ohne Tafel (bisheriges Verhalten, ADR-0057 Punkt 3): ohne Papier A4 nach dem Bild mit
// 10 mm Rand, sonst der Rand des Dialogs.
func druckSeite(w portal.Druckwahl, bildQuer bool, faktor float64) pdf.Seite {
	v := druckVorgabe{papier: papierA4}
	if w.BreiteMM <= 0 || w.HoeheMM <= 0 {
		v.randMM = druckRandVorgabe
	}
	bild := image.Pt(1, 2)
	if bildQuer {
		bild = image.Pt(2, 1)
	}
	return druckSeiteMit(w, v, bild, faktor)
}

// Ziele der Drucktafel (Tab-Folge).
const (
	dzPapier = iota
	dzAusrichtung
	dzGroesse
	dzRand
	dzAbbrechen
	dzDrucken
	dzAnzahl
)

// druckVorschau ist ein gerendertes Bild für die Tafel: das ganze Bild für den Druck und eine kleine Fassung zum
// Zeigen. Fehler: nicht druckbar.
type druckVorschau struct {
	bild, klein image.Image
	err         error
}

// schliesseOhneFokus schließt die Tafel ohne Fokusbefehl (auch beim Wechsel der Aufnahme); ein laufendes Rendern
// gehört dem Fenster und fällt ungelesen weg. Die Wahl bleibt.
func (t *druckTafel) schliesseOhneFokus() {
	t.offen, t.d, t.vorlage, t.vv = false, nil, nil, tafelVorschau{}
	t.fokusAuf(dzDrucken)
}

// druckTafel ist der Zustand der Tafel „Print“.
type druckTafel struct {
	offen    bool
	v        druckVorgabe
	gesetzt  bool // v ist belegt (sonst beim ersten Öffnen die Voreinstellung)
	ziel     int
	randText string
	randNeu  bool // der erste Tastendruck ersetzt den Rand
	knopf    [dzAnzahl]widget.Clickable
	kreuz    widget.Clickable

	d       *document.Dokument        // Abzug beim Öffnen
	gr      image.Point               // Größe des gedruckten Bilds (Effektgröße, für Automatic)
	faktor  float64                   // druckFaktor
	vorlage *druckVorschau            // fertig gerendert, sonst nil
	vv      tafelVorschau             // wartet auf das Rendern des Fensters (editor.vl)
	rahmen  [dzAnzahl]image.Rectangle // Fensterpixel beim letzten Zeichnen (Tests)
	kreuzR  image.Rectangle           // ✕ im Kopf, Fensterpixel (Tests)
	tafelR  image.Rectangle
}

// oeffne belegt die Tafel mit dem Abzug d; die Wahl des Fensters bleibt.
func (t *druckTafel) oeffne(d *document.Dokument, getenv func(string) string) {
	if !t.gesetzt {
		t.v = druckVorgabe{papier: papierVorgabe(getenv), randMM: druckRandVorgabe}
		t.gesetzt = true
	}
	t.offen, t.ziel, t.d, t.vorlage = true, dzDrucken, d, nil
	t.gr, t.faktor = d.AusgabeGroesse(), druckFaktor(d) // eine Größe für Automatic überall (Sitzungs-Kritik B-3)
	t.randText, t.randNeu = strconv.Itoa(t.v.randMM), true
}

// bereit meldet, ob gedruckt werden kann: Bild da, Rand gültig.
func (t *druckTafel) bereit() bool {
	return t.vorlage != nil && t.vorlage.err == nil && t.randGueltig()
}

func (t *druckTafel) randGueltig() bool {
	n, err := strconv.Atoi(t.randText)
	return err == nil && n >= 0 && n <= druckRandMax
}

// bildPx ist die Pixelgröße des gedruckten Bilds (fertig gerendert), sonst die Effektgröße mal Skala.
func (t *druckTafel) bildPx() image.Point {
	if t.vorlage != nil && t.vorlage.bild != nil {
		return t.vorlage.bild.Bounds().Size()
	}
	if t.d != nil {
		return t.d.AusgabeGroesse()
	}
	return t.gr
}

// seite ist die Seite, die die Tafel zeigt (ohne Antwort des Dialogs).
func (t *druckTafel) seite() pdf.Seite {
	return druckSeiteMit(portal.Druckwahl{}, t.v, t.bildPx(), t.faktor)
}

// wechsle schaltet das Wahlfeld z um d weiter (reihum).
func (t *druckTafel) wechsle(z, d int) {
	reihum := func(i, n int) int { return ((i+d)%n + n) % n }
	switch z {
	case dzPapier:
		t.v.papier = reihum(t.v.papier, len(druckPapiere))
	case dzAusrichtung:
		t.v.ausrichtung = druckAusrichtung(reihum(int(t.v.ausrichtung), int(druckAusrichtungen)))
	case dzGroesse:
		t.v.fuellen = !t.v.fuellen
	}
}

// setzeRand übernimmt den Text des Rands, wenn er gilt.
func (t *druckTafel) setzeRand(s string) {
	t.randText = s
	if t.randGueltig() {
		t.v.randMM, _ = strconv.Atoi(s)
	}
}

// tippe nimmt Ziffern ins Randfeld; der erste Tastendruck ersetzt den Wert.
func (t *druckTafel) tippe(s string) {
	if t.ziel != dzRand {
		return
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return
		}
	}
	alt := t.randText
	if t.randNeu {
		alt, t.randNeu = "", false
	}
	if len(alt)+len(s) > druckRandStellen {
		return
	}
	t.setzeRand(alt + s)
}

// fokusAuf setzt den Fokus; das verlassene Randfeld zeigt wieder den geltenden Wert.
func (t *druckTafel) fokusAuf(z int) {
	if t.ziel == dzRand && z != dzRand {
		t.randText = strconv.Itoa(t.v.randMM)
	}
	t.ziel, t.randNeu = z, true
}

// druckFolge sagt, was eine Taste über die Tafel hinaus auslöst.
type druckFolge int

const (
	dfNichts druckFolge = iota
	dfSchliessen
	dfDrucken
)

// taste verarbeitet eine gedrückte Taste.
func (t *druckTafel) taste(n key.Name, m key.Modifiers) druckFolge {
	switch n {
	case key.NameEscape:
		return dfSchliessen
	case key.NameReturn, key.NameEnter:
		if t.ziel == dzAbbrechen {
			return dfSchliessen
		}
		return dfDrucken // Enter druckt überall in der Tafel; auf einem Wahlfeld schaltet die Leertaste
	case key.NameTab:
		d := 1
		if m.Contain(key.ModShift) {
			d = -1
		}
		t.fokusAuf(((t.ziel+d)%dzAnzahl + dzAnzahl) % dzAnzahl)
	case key.NameSpace:
		switch {
		case t.ziel <= dzGroesse:
			t.wechsle(t.ziel, 1)
		case t.ziel == dzAbbrechen:
			return dfSchliessen
		case t.ziel == dzDrucken:
			return dfDrucken
		}
	case key.NameLeftArrow, key.NameRightArrow:
		if t.ziel <= dzGroesse {
			d := 1
			if n == key.NameLeftArrow {
				d = -1
			}
			t.wechsle(t.ziel, d)
		}
	case key.NameUpArrow, key.NameDownArrow:
		if t.ziel == dzRand {
			d := 1
			if m.Contain(key.ModShift) {
				d = 10
			}
			if n == key.NameDownArrow {
				d = -d
			}
			t.setzeRand(strconv.Itoa(min(druckRandMax, max(0, t.v.randMM+d))))
			t.randNeu = true
		} else if t.ziel <= dzGroesse {
			d := 1
			if n == key.NameUpArrow {
				d = -1
			}
			t.wechsle(t.ziel, d)
		}
	case key.NameDeleteBackward:
		if t.ziel == dzRand {
			s := t.randText
			if t.randNeu {
				s, t.randNeu = "", false
			} else if s != "" {
				s = s[:len(s)-1]
			}
			t.setzeRand(s)
		}
	}
	return dfNichts
}

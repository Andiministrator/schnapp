// SPDX-License-Identifier: GPL-3.0-or-later

package ui

// Logik der Dialoge „Image size…“ und „Margin…“ (ADR-0059 Nachtrag 6 Punkte 5 und 7) ohne Zeichnen: Felder, Fokus,
// Tasten. Die Rechnungen stehen in canvas (groesse_dialog.go), Zeichnen und Ereignisse in groessentafel.go.

import (
	"fmt"
	"image"
	"image/color"
	"strconv"
	"strings"

	"gioui.org/io/key"
	"gioui.org/widget"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/i18n"
)

// gtArt ist die Art der Größentafel.
type gtArt int

const (
	gtBild gtArt = iota // „Image size…“
	gtRand              // „Margin…“
)

// Ziele der Tafel (Tab-Folge); welche es gibt, hängt von der Art ab (gtZiele).
const (
	gzBreite = iota
	gzHoehe
	gzProzent
	gzRegler
	gzSeite     // gzSeite + canvas.SeiteOben … SeiteLinks
	gzKette     = gzSeite + canvas.Seiten
	gzFarbe     = gzKette + 1 // gzFarbe + Stelle in gtFarben
	gzAbbrechen = gzFarbe + gtFarbenMax
	gzOK        = gzAbbrechen + 1
	gzAnzahl    = gzOK + 1
)

// gtFarbenMax ist die höchste Zahl der Farbwahlen: die drei der Leinwand und eine aus der Datei.
const gtFarbenMax = 4

// gtFeld ist ein Zahlfeld: Solange neu gilt, zeigt es den Wert des Modells, und der erste Tastendruck ersetzt ihn
// (wie das Zahlfeld der Einstellungen); fehler: der getippte Text gilt nicht (rot, „Apply“ gesperrt).
type gtFeld struct {
	text   string
	neu    bool
	fehler bool
}

// groessenTafel ist der Zustand der offenen Tafel.
type groessenTafel struct {
	offen bool
	art   gtArt
	ziel  int // eines der gz…-Ziele

	// Bildgröße
	bild canvas.Bildgroesse
	// Rand
	rand   [canvas.Seiten]int
	frei   [canvas.Seiten]bool
	kette  bool
	farbe  color.NRGBA
	farben []color.NRGBA // Wahl der Leinwandfarbe: canvas.Leinwandfarben, dazu die aus der Datei

	felder [gtFelder]gtFeld

	// Knöpfe und Lagen (Fensterpixel, zuletzt gezeichnet; Tests und Drehbücher)
	knopf  [gzAnzahl]widget.Clickable
	kreuz  widget.Clickable
	rahmen gtRahmen
	regler gtRegler
}

// Felder mit Text (Stelle in groessenTafel.felder): Breite, Höhe, Prozent, dann die vier Seiten.
const (
	gfBreite = iota
	gfHoehe
	gfProzent
	gfSeite
	gtFelder = gfSeite + canvas.Seiten
)

// feldVon ist das Textfeld eines Ziels (−1: keins).
func feldVon(z int) int {
	switch {
	case z == gzBreite:
		return gfBreite
	case z == gzHoehe:
		return gfHoehe
	case z == gzProzent:
		return gfProzent
	case z >= gzSeite && z < gzSeite+canvas.Seiten:
		return gfSeite + z - gzSeite
	}
	return -1
}

// oeffneBild öffnet „Image size…“ mit dem Stand der Sitzung.
func (t *groessenTafel) oeffneBild(s *canvas.Sitzung) {
	*t = groessenTafel{offen: true, art: gtBild, bild: s.NeueBildgroesse(), ziel: gzBreite}
	t.alleNeu()
}

// oeffneRand öffnet „Margin…“ mit dem Rand der Sitzung; die Kette ist an, wenn alle freien Seiten gleich sind.
func (t *groessenTafel) oeffneRand(s *canvas.Sitzung) {
	j := s.RandJetzt()
	*t = groessenTafel{offen: true, art: gtRand, rand: j.Breite, frei: j.Frei, farbe: j.Farbe, kette: true}
	t.farben = append([]color.NRGBA(nil), canvas.Leinwandfarben...)
	if !gtEnthaelt(t.farben, j.Farbe) {
		t.farben = append(t.farben, j.Farbe) // Farbe aus einer Datei bleibt wählbar
	}
	erste := -1
	for i := range canvas.Seiten {
		if !t.frei[i] {
			continue
		}
		if erste < 0 {
			erste = i
		} else if t.rand[i] != t.rand[erste] {
			t.kette = false
		}
	}
	t.ziel = gzSeite + max(0, erste)
	t.alleNeu()
}

func gtEnthaelt(fs []color.NRGBA, c color.NRGBA) bool {
	for _, f := range fs {
		if f == c {
			return true
		}
	}
	return false
}

// alleNeu zeigt in allen Feldern wieder den Wert des Modells.
func (t *groessenTafel) alleNeu() {
	for i := range t.felder {
		t.felder[i] = gtFeld{neu: true}
	}
}

// ziele sind die Ziele der Tab-Folge in dieser Reihenfolge.
func (t *groessenTafel) ziele() []int {
	var z []int
	if t.art == gtBild {
		z = append(z, gzBreite, gzHoehe, gzProzent, gzRegler)
	} else {
		for i := range canvas.Seiten {
			if t.frei[i] {
				z = append(z, gzSeite+i)
			}
		}
		z = append(z, gzKette)
		for i := range t.farben {
			z = append(z, gzFarbe+i)
		}
	}
	return append(z, gzAbbrechen, gzOK)
}

// fokusAuf setzt den Fokus auf z; eine angefangene gültige Eingabe im verlassenen Feld endet (ihr Wert gilt schon). Eine
// ungültige bleibt rot stehen, damit „Apply“ gesperrt bleibt und nicht still den Wert davor übernimmt.
func (t *groessenTafel) fokusAuf(z int) {
	if f := feldVon(t.ziel); f >= 0 && z != t.ziel && !t.felder[f].fehler {
		t.felder[f] = gtFeld{neu: true}
	}
	t.ziel = z
}

// tab wandert um d in der Folge.
func (t *groessenTafel) tab(d int) {
	zs := t.ziele()
	i := 0
	for j, z := range zs {
		if z == t.ziel {
			i = j
		}
	}
	t.fokusAuf(zs[((i+d)%len(zs)+len(zs))%len(zs)])
}

// --- Anzeige ---

// feldText ist der Text eines Felds: getippt oder der Wert des Modells.
func (t *groessenTafel) feldText(f int) string {
	if !t.felder[f].neu {
		return t.felder[f].text
	}
	switch {
	case f == gfBreite:
		return strconv.Itoa(t.bild.Ausgabe().X)
	case f == gfHoehe:
		return strconv.Itoa(t.bild.Ausgabe().Y)
	case f == gfProzent:
		return hundertstelText(t.bild.Hundertstel())
	default:
		return strconv.Itoa(t.rand[f-gfSeite])
	}
}

// hundertstelText setzt p Hundertstel Prozent ohne überflüssige Nullen mit dem Dezimaltrenner der Sprache (66,65).
func hundertstelText(p int) string {
	s := strconv.Itoa(p / 100)
	if r := p % 100; r != 0 {
		s += i18n.TK("decimal separator", ".") + strings.TrimRight(fmt.Sprintf("%02d", r), "0")
	}
	return s
}

// skalaText ist eine Skala für Meldungen: Prozent mit höchstens zwei Nachkommastellen (hundertstelText).
func skalaText(s document.Skala) string {
	b := canvas.Bildgroesse{Skala: s}
	return hundertstelText(b.Hundertstel())
}

// fehlerhaft meldet, ob ein Feld einen ungültigen Text trägt.
func (t *groessenTafel) fehlerhaft() bool {
	for _, f := range t.felder {
		if f.fehler {
			return true
		}
	}
	return false
}

// okAn meldet, ob „Apply“ wirkt: kein Feld rot, beim Rand ein Rand in den Grenzen.
func (t *groessenTafel) okAn(s *canvas.Sitzung) bool {
	if t.fehlerhaft() {
		return false
	}
	if t.art == gtRand {
		return s.RandMoeglich(t.rand)
	}
	return true
}

// erklaerung ist der Satz unter den Feldern: was die Tafel bewirkt.
func (t *groessenTafel) erklaerung() string {
	if t.art == gtBild {
		return i18n.T("Applies to saving, export, copying and printing; the canvas keeps its size.")
	}
	return i18n.T("Margins in pixels of the image; 0 removes the margin on that side.")
}

// fussText ist der Satz im Fuß: was nicht geht oder begrenzt ist, sonst nichts.
func (t *groessenTafel) fussText(s *canvas.Sitzung) (text string, fehler bool) {
	if t.art == gtBild {
		if t.fehlerhaft() {
			lo := document.AusgabeGroesseVon(t.bild.Grund, document.SkalaProzent(document.MinSkala))
			hi := document.AusgabeGroesseVon(t.bild.Grund, document.SkalaProzent(document.MaxSkala))
			return fmt.Sprintf(i18n.T("Allowed: %d to %d %% (%d to %d px wide)."), document.MinSkala, document.MaxSkala,
				lo.X, hi.X), true
		}
		if t.bild.Begrenzt() {
			a := t.bild.Ausgabe()
			return fmt.Sprintf(i18n.T("Limited to %d × %d px, the largest image Schnapp writes."), a.X, a.Y), false
		}
		return "", false
	}
	if t.fehlerhaft() || !s.RandMoeglich(t.rand) {
		return i18n.T("The image would become too large."), true
	}
	return "", false
}

// --- Eingabe ---

// gtMaxStellen begrenzt die Ziffern eines Pixelfelds (MaxSeite hat fünf).
const gtMaxStellen = 5

// tippe nimmt Text ins fokussierte Feld; der erste Tastendruck ersetzt den Wert. Ziffern, im Prozentfeld auch ein
// Komma oder Punkt mit höchstens zwei Ziffern dahinter.
func (t *groessenTafel) tippe(s string) {
	f := feldVon(t.ziel)
	if f < 0 {
		return
	}
	fe := &t.felder[f]
	if fe.neu {
		*fe = gtFeld{}
	}
	for _, r := range s {
		switch {
		case r >= '0' && r <= '9':
			if vor, nach, punkt := strings.Cut(fe.text, "."); punkt && len(nach) >= 2 || !punkt && len(vor) >= gtMaxStellen {
				continue
			}
			fe.text += string(r)
		case (r == '.' || r == ',') && f == gfProzent && !strings.Contains(fe.text, "."):
			if fe.text == "" {
				fe.text = "0"
			}
			fe.text += "."
		}
	}
	t.uebernimm(f)
}

// zurueck löscht das letzte Zeichen (vom angezeigten Wert aus).
func (t *groessenTafel) zurueck() {
	f := feldVon(t.ziel)
	if f < 0 {
		return
	}
	fe := &t.felder[f]
	if fe.neu {
		*fe = gtFeld{text: strings.Replace(t.feldText(f), i18n.TK("decimal separator", "."), ".", 1)}
	}
	if n := len(fe.text); n > 0 {
		fe.text = fe.text[:n-1]
	}
	t.uebernimm(f)
}

// uebernimm wendet den Text von Feld f auf das Modell an, wenn er gilt; sonst wird das Feld rot und das Modell bleibt.
// Die anderen Felder zeigen danach wieder den Wert des Modells.
func (t *groessenTafel) uebernimm(f int) {
	fe := &t.felder[f]
	ok := false
	switch {
	case f == gfBreite || f == gfHoehe:
		if n, err := strconv.Atoi(fe.text); err == nil {
			if f == gfBreite {
				ok = t.bild.MitBreite(n)
			} else {
				ok = t.bild.MitHoehe(n)
			}
		}
	case f == gfProzent:
		if p, gut := hundertstelAus(fe.text); gut {
			ok = t.bild.MitHundertstel(p)
		}
	default:
		if n, err := strconv.Atoi(fe.text); err == nil && n >= 0 && n <= document.MaxSeite {
			ok = true
			t.setzeSeite(f-gfSeite, n)
		}
	}
	fe.fehler = !ok
	for i := range t.felder {
		if i != f {
			t.felder[i] = gtFeld{neu: true}
		}
	}
}

// setzeSeite setzt den Rand der Seite i; mit Kette alle freien Seiten.
func (t *groessenTafel) setzeSeite(i, n int) {
	if !t.kette {
		t.rand[i] = n
		return
	}
	for j := range canvas.Seiten {
		if t.frei[j] {
			t.rand[j] = n
		}
	}
}

// hundertstelAus liest „66.65“ (Punkt statt Komma, wie tippe ihn ablegt) als Hundertstel Prozent.
func hundertstelAus(s string) (int, bool) {
	vor, nach, _ := strings.Cut(s, ".")
	if vor == "" || len(nach) > 2 {
		return 0, false
	}
	p, err := strconv.Atoi(vor)
	if err != nil {
		return 0, false
	}
	h := 0
	if nach != "" {
		h, err = strconv.Atoi(nach + strings.Repeat("0", 2-len(nach)))
		if err != nil {
			return 0, false
		}
	}
	return p*100 + h, true
}

// schritt ändert das fokussierte Feld bzw. den Regler um d (Pfeil hoch/runter, mit Umschalt ×10); eine angefangene
// Eingabe endet.
func (t *groessenTafel) schritt(d int) {
	switch t.ziel {
	case gzBreite:
		t.bild.MitBreite(t.bild.Ausgabe().X + d)
	case gzHoehe:
		t.bild.MitHoehe(t.bild.Ausgabe().Y + d)
	case gzProzent, gzRegler:
		// auf das nächste ganze Prozent in der Richtung (66,65 → 67 bzw. 66)
		// aus den Millionsteln, nicht den gerundeten Hundertsteln: 67,0049 % ↓ ist 67 % (Kritik B-4)
		m := t.bild.Skala.Millionstel()
		g := m / 10_000
		if m%10_000 != 0 && d < 0 {
			g++
		}
		t.bild.MitHundertstel(min(document.MaxSkala, max(document.MinSkala, g+d)) * 100)
	default:
		f := feldVon(t.ziel)
		if f < gfSeite {
			return
		}
		t.setzeSeite(f-gfSeite, min(document.MaxSeite, max(0, t.rand[f-gfSeite]+d)))
	}
	t.alleNeu()
}

// gtFolge sagt, was eine Taste über die Tafel hinaus auslöst.
type gtFolge int

const (
	gtNichts gtFolge = iota
	gtSchliessen
	gtAnwenden
)

// taste verarbeitet eine gedrückte Taste.
func (t *groessenTafel) taste(n key.Name, m key.Modifiers) gtFolge {
	viel := 1
	if m.Contain(key.ModShift) {
		viel = 10
	}
	switch n {
	case key.NameEscape:
		return gtSchliessen
	case key.NameTab:
		if m.Contain(key.ModShift) {
			t.tab(-1)
		} else {
			t.tab(1)
		}
	case key.NameUpArrow, key.NameRightArrow:
		if n == key.NameRightArrow && t.ziel != gzRegler {
			return gtNichts
		}
		t.schritt(viel)
	case key.NameDownArrow, key.NameLeftArrow:
		if n == key.NameLeftArrow && t.ziel != gzRegler {
			return gtNichts
		}
		t.schritt(-viel)
	case key.NameDeleteBackward:
		t.zurueck()
	case key.NameSpace:
		switch {
		case t.ziel == gzKette:
			t.kette = !t.kette
		case t.ziel >= gzFarbe && t.ziel < gzFarbe+len(t.farben):
			t.farbe = t.farben[t.ziel-gzFarbe]
		case t.ziel == gzAbbrechen:
			return gtSchliessen
		case t.ziel == gzOK:
			return gtAnwenden
		}
	case key.NameReturn, key.NameEnter:
		switch {
		case t.ziel == gzAbbrechen:
			return gtSchliessen
		case t.ziel >= gzFarbe && t.ziel < gzFarbe+len(t.farben):
			t.farbe = t.farben[t.ziel-gzFarbe]
		}
		return gtAnwenden
	}
	return gtNichts
}

// anwenden setzt den Stand der Tafel in die Sitzung; zurück kommt, ob sich etwas geändert hat. Ein gesperrtes
// „Apply“ (okAn) ändert nichts.
func (t *groessenTafel) anwenden(s *canvas.Sitzung) bool {
	if !t.okAn(s) {
		return false
	}
	if t.art == gtBild {
		return s.SetzeSkala(t.bild.Skala)
	}
	return s.SetzeRand(t.rand, t.farbe)
}

// gtRahmen sind die Lagen der Teile beim letzten Zeichnen (Fensterpixel; Tests und Drehbücher).
type gtRahmen struct {
	tafel, kreuz image.Rectangle
	ziel         [gzAnzahl]image.Rectangle
}

// gtRegler ist der Zustand des Reglers der Bildgröße beim Ziehen.
type gtRegler struct {
	zieht   bool
	schiene image.Rectangle // Fensterpixel
}

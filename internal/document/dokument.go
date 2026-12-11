// SPDX-License-Identifier: GPL-3.0-or-later

package document

import (
	"crypto/rand"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"math/big"
	"sort"
)

// MaxSeite begrenzt Breite und Höhe des Originals, MaxPixel die Fläche: größer als jede Bildschirmaufnahme
// (drei 4K-Monitore haben rund 25 Mio. Pixel), klein genug, dass eine kleine fremde Datei nicht viele GiB Speicher
// anfordert (F-59; 1<<28 Pixel × 4 Byte = 1 GiB, wie die Grenze der Aufnahmeschicht).
const (
	MaxSeite = 1 << 15
	MaxPixel = 1 << 28
)

// Streifen ist ein herausgeschnittener Bereich beim Stauchen: Zeilen [Von, Bis) bei Zeilen = true (das Bild wird
// niedriger), sonst Spalten [Von, Bis) (das Bild wird schmaler). Angaben in Pixeln des Originals.
type Streifen struct {
	Zeilen   bool
	Von, Bis int
}

// Dokument ist eine Aufnahme mit Beschriftungen. Der Nullwert ist nicht nutzbar; Neu legt eins an.
type Dokument struct {
	original   *image.NRGBA
	objekte    []Objekt
	naechsteID int
	zuschnitt  image.Rectangle // im Original; immer gesetzt, ganzes Bild = keine Beschneidung
	streifen   []Streifen
	abbX, abbY abbildung   // aus zuschnitt und streifen abgeleitet, nur über setzeAnsicht ändern
	kante      Kante       // Form der Stauch-Kante (ADR-0023 Nachtrag 6)
	leinwand   color.NRGBA // Farbe des Rands, Nullwert durchsichtig (ADR-0059 Punkt 2)
	skala      Skala       // Ausgabeskala, Nullwert 100 % (ADR-0059 Nachtrag 3, Millionstel seit Nachtrag 6)
	effekte    Bildeffekte // Rahmen, Ecken, Schatten um das ganze Bild (ADR-0060)
	// eigenschaften: Titel, Autor, Copyright, Beschreibung (ADR-0077 Punkt 1)
	eigenschaften Eigenschaften
	verlauf       verlauf
	zug           *zug
	// geschwaerzt zählt die wirksamen Schwärzungen seit Neu bzw. dem Laden (Rückgängig zieht ab); VergissVerlauf
	// lässt ihn stehen (ADR-0022 Punkt 4).
	geschwaerzt int
	// schwaerzStand ist die Kennung der zuletzt wirksamen Schwärzung (0: keine seit Neu bzw. Laden), schwaerzKennungen
	// die zuletzt vergebene Kennung (SchwaerzStand, F-187).
	schwaerzStand, schwaerzKennungen uint64
	// schwaerzVerworfen: Die Grenze des Verlaufs hat seit dem letzten VergissVerlauf eine Schwärzung verworfen
	// (SchwaerzungenImVerlauf ist dann unvollständig, ADR-0029).
	schwaerzVerworfen bool
	// linien merkt die Mittellinien der Kante je Achse für LupenQuelle (F-693); prüft bei jedem Abruf Form, Länge und
	// Faktor, braucht also keine Pflege bei Änderungen.
	linien kantenMerker
}

// Fehler der Änderungen.
var (
	ErrZugLaeuft   = errors.New("document: während eines Zugs nicht möglich")
	ErrKeinZug     = errors.New("document: kein Zug aktiv")
	ErrUnbekannt   = errors.New("document: Objekt unbekannt")
	ErrNichtsDa    = errors.New("document: nichts rückgängig zu machen oder zu wiederholen")
	ErrBildGroesse = errors.New("document: Bildgröße ungültig")
	// ErrObjekteVoll: Das Dokument hätte mehr als MaxObjekte Objekte (F-1059: Doppeln meldet es).
	ErrObjekteVoll = errors.New("document: Grenze der Objekte erreicht")
)

// Neu legt ein Dokument mit einer Kopie von bild als Original an. Die Kopie schützt davor, dass der Aufrufer die Pixel
// später ändert oder mit einem anderen Dokument teilt.
func Neu(bild image.Image) (*Dokument, error) {
	b := bild.Bounds()
	if err := pruefeGroesse(b); err != nil {
		return nil, err
	}
	o := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(o, o.Bounds(), bild, b.Min, draw.Src)
	return mitOriginal(o), nil
}

// NeuAus legt ein Dokument an, das o als Original übernimmt, ohne es zu kopieren (F-334): für ein Bild, das der
// Aufrufer eben erst erzeugt hat (Decoder, Ausrichten) und danach nicht mehr verwendet oder weitergibt — sonst teilten
// zwei Stellen die Pixel, und eine Schwärzung oder ein Rückgängig wirkte auf beide. Ein o, das nicht genau ein
// geschlossenes Bild ab (0, 0) ist (Teilbild, anderer Zeilenabstand), wird wie bei Neu kopiert.
func NeuAus(o *image.NRGBA) (*Dokument, error) {
	if o == nil {
		return nil, fmt.Errorf("%w: kein Bild", ErrBildGroesse)
	}
	r := o.Rect
	if r.Min != (image.Point{}) || o.Stride != 4*r.Dx() || len(o.Pix) != o.Stride*r.Dy() {
		return Neu(o)
	}
	if err := pruefeGroesse(r); err != nil {
		return nil, err
	}
	return mitOriginal(o), nil
}

// pruefeGroesse prüft die Maße eines neuen Originals gegen MaxSeite und MaxPixel.
func pruefeGroesse(b image.Rectangle) error {
	if b.Dx() < 1 || b.Dy() < 1 || b.Dx() > MaxSeite || b.Dy() > MaxSeite || b.Dx()*b.Dy() > MaxPixel {
		return fmt.Errorf("%w: %dx%d", ErrBildGroesse, b.Dx(), b.Dy())
	}
	return nil
}

// mitOriginal legt das Dokument an. Die Kantenform ist der Abriss, die Voreinstellung von `[capture] seam` (ADR-0023
// Nachtrag 6): Ein Weg, der ein neues Dokument anlegt und die Einstellung nicht kennt (Tests, künftige Aufrufer),
// zeichnet so wie ein Nutzer ohne Einstellungsdatei. Wer eine andere Form braucht, setzt sie gleich danach mit
// VorgabeKante — die Arbeitsdatei die gespeicherte (fehlt sie, KanteZacken), Aufnahme und Öffnen eines einfachen Bilds
// die eingestellte.
func mitOriginal(o *image.NRGBA) *Dokument {
	d := &Dokument{original: o, naechsteID: 1, kante: KanteAbriss}
	d.setzeAnsicht(o.Bounds(), nil)
	return d
}

// Original liefert eine Kopie des unbeschnittenen Originals (mit allen Schwärzungen).
func (d *Dokument) Original() *image.NRGBA {
	k := image.NewNRGBA(d.original.Rect)
	copy(k.Pix, d.original.Pix)
	return k
}

// OriginalBild liefert das Original ohne Kopie, nur zum Lesen (Kodieren, Ausschnitte): Wer es verändert oder
// festhält, während das Dokument sich ändert, verfälscht den Stand. Für alles, was ändert oder aufbewahrt, gilt Original.
func (d *Dokument) OriginalBild() *image.NRGBA { return d.original }

// Objekte liefert die Objekte in Zeichenreihenfolge (unten zuerst).
func (d *Dokument) Objekte() []Objekt { return append([]Objekt(nil), d.objekte...) }

// Objekt liefert das Objekt mit der Kennung id.
func (d *Dokument) Objekt(id int) (Objekt, bool) {
	if i := d.index(id); i >= 0 {
		return d.objekte[i], true
	}
	return nil, false
}

// Zuschnitt liefert den sichtbaren Ausschnitt im Original.
func (d *Dokument) Zuschnitt() image.Rectangle { return d.zuschnitt }

// Streifen liefert die Stauch-Streifen, sortiert nach Achse und Lage.
func (d *Dokument) Streifen() []Streifen { return append([]Streifen(nil), d.streifen...) }

// NaechsteNummer ist der Wert für eine neue Schritt-Nummer: größter vorhandener Wert + 1, sonst 1.
func (d *Dokument) NaechsteNummer() int {
	m := 0
	for _, o := range d.objekte {
		if n, ok := o.(Nummer); ok {
			m = max(m, n.Wert)
		}
	}
	return m + 1
}

func (d *Dokument) index(id int) int {
	for i, o := range d.objekte {
		if o.Kennung() == id {
			return i
		}
	}
	return -1
}

// --- Ansicht: Zuschnitt und Stauchen ---

// abbildung ist die fertig berechnete Umrechnung einer Achse (F-136): die entfernten Bereiche, auf den Zuschnitt
// begrenzt, und ihre Präfixsummen. Sie wird beim Ändern von Zuschnitt oder Streifen einmal aufgebaut (setzeAnsicht)
// und danach nur gelesen — so bleibt das Dokument auch bei nebenläufigem Lesen frei von Schreibzugriffen, und jede
// Umrechnung kostet O(log n) ohne Allokation.
type abbildung struct {
	von, bis int
	weg      [][2]int // sortiert, überlappungsfrei, nicht leer
	kum      []int    // kum[i] = Summe der Längen von weg[0..i-1]; len(kum) = len(weg)+1
}

func baueAbbildung(z image.Rectangle, st []Streifen, zeilen bool) abbildung {
	m := abbildung{von: z.Min.X, bis: z.Max.X}
	if zeilen {
		m.von, m.bis = z.Min.Y, z.Max.Y
	}
	m.kum = []int{0}
	for _, s := range st {
		if s.Zeilen != zeilen {
			continue
		}
		a, b := max(s.Von, m.von), min(s.Bis, m.bis)
		if a < b {
			m.weg = append(m.weg, [2]int{a, b}) // st ist sortiert, also auch weg
			m.kum = append(m.kum, m.kum[len(m.kum)-1]+b-a)
		}
	}
	return m
}

func (m abbildung) groesse() int {
	if len(m.kum) == 0 {
		return 0 // Nullwert Dokument{}: keine Ansicht (nur Neu liefert ein nutzbares Dokument)
	}
	return m.bis - m.von - m.kum[len(m.weg)]
}

// zuAnsicht: Punkte in einem Streifen fallen auf dessen Kante.
func (m abbildung) zuAnsicht(v float64) float64 {
	// k = Anzahl der Streifen, die v ganz hinter sich hat (Ende <= v)
	k := sort.Search(len(m.weg), func(i int) bool { return float64(m.weg[i][1]) > v })
	r := v - float64(m.von) - float64(m.kum[k])
	if k < len(m.weg) && v > float64(m.weg[k][0]) {
		r -= v - float64(m.weg[k][0])
	}
	return r
}

// zuOriginal: Eine Schnittkante gehört zum Bereich nach dem Streifen.
//
// Festgelegtes Verhalten an der Kante (F-142): Der Vergleich rechnet exakt — v wird gegen die ganzzahlige Kante
// weg[i][0]-kum[i]-von verglichen, nicht erst mit von verrechnet (diese Addition rundete einen Wert ein ulp vor der
// Kante auf die Kante). Ein Ansichtswert genau auf der Kante ergibt das Streifenende (den Bereich danach), jeder
// kleinere — auch ein ulp davor — den Streifenanfang (linksseitiger Grenzwert, nie ein Wert im Streifen). Die
// frühere Rechnung addierte die Längen vorher in Gleitkomma und lieferte knapp vor der Kante das Streifenende; das
// ist bewusst nicht mehr so.
func (m abbildung) zuOriginal(v float64) float64 {
	// Streifen i wirkt, wenn v + von + kum[i] >= weg[i][0]; a_i - kum[i] - von wächst mit i, die Bedingung gilt also
	// für ein Präfix.
	k := sort.Search(len(m.weg), func(i int) bool { return v < float64(m.weg[i][0]-m.kum[i]-m.von) })
	return v + float64(m.von) + float64(m.kum[k])
}

// setzeAnsicht setzt Zuschnitt und Streifen und baut die Abbildungen neu auf. Jede Stelle, die einen der beiden
// ändert (Verlauf, Rückgängig, Wiederholen, Laden über SetzeStreifen), geht hierüber (F-136).
func (d *Dokument) setzeAnsicht(z image.Rectangle, st []Streifen) {
	d.zuschnitt, d.streifen = z, st
	d.abbX, d.abbY = baueAbbildung(z, st, false), baueAbbildung(z, st, true)
}

// Groesse ist die Größe der Ansicht in Pixeln.
func (d *Dokument) Groesse() image.Point { return image.Pt(d.abbX.groesse(), d.abbY.groesse()) }

// ZuAnsicht rechnet einen Punkt des Originals in die Ansicht um. Punkte in einem Streifen fallen auf dessen Kante.
func (d *Dokument) ZuAnsicht(p Punkt) Punkt {
	return Punkt{d.abbX.zuAnsicht(p.X), d.abbY.zuAnsicht(p.Y)}
}

// ZuOriginal rechnet einen Punkt der Ansicht ins Original um. Eine Schnittkante gehört zum Bereich nach dem Streifen.
func (d *Dokument) ZuOriginal(p Punkt) Punkt {
	return Punkt{d.abbX.zuOriginal(p.X), d.abbY.zuOriginal(p.Y)}
}

// PfeilAnsicht ist der Pfeil p, wie er in der Ansicht steht (ADR-0023 Nachtrag 25, F-1742): Anfang und Ende abgebildet,
// der Kontrollpunkt starr zur Mitte der Sehne. Ein gerader Pfeil bleibt gerade, ein gebogener behält seine Biegung;
// über einer Naht verbindet er seine Enden, statt abgeschnitten zu werden.
func (d *Dokument) PfeilAnsicht(p Pfeil) Pfeil {
	a, b := d.ZuAnsicht(p.A), d.ZuAnsicht(p.B)
	p.K = a.Plus(b).Mal(0.5).Plus(p.K.Minus(p.A.Plus(p.B).Mal(0.5)))
	p.A, p.B = a, b
	return p
}

// PfeilUeberNaht meldet, ob die Reichweite von p einen Streifen berührt, der im Zuschnitt liegt (auch am Rand des
// Zuschnitts). Sonst ist PfeilAnsicht dort eine reine Verschiebung, und ein Ausgang, der in Kacheln abschneidet
// (SVG-Export), zeigt dasselbe wie der Pfeil in der Ansicht. Streifen ganz außerhalb des Zuschnitts zählen nicht
// (Verify 85a9d74f W-1).
func (d *Dokument) PfeilUeberNaht(p Pfeil) bool {
	r := Reichweite(p)
	beruehrt := func(m abbildung, lo, hi float64) bool {
		for _, w := range m.weg {
			if hi >= float64(w[0]) && lo <= float64(w[1]) {
				return true
			}
		}
		return false
	}
	return beruehrt(d.abbX, r.Min.X, r.Max.X) || beruehrt(d.abbY, r.Min.Y, r.Max.Y)
}

// PfeilBogenAusAnsicht liefert p mit dem Kontrollpunkt, der in der Ansicht kAnsicht ist (Umkehrung von PfeilAnsicht für
// K; Anfang und Ende bleiben, wie sie sind).
func (d *Dokument) PfeilBogenAusAnsicht(p Pfeil, kAnsicht Punkt) Pfeil {
	a, b := d.ZuAnsicht(p.A), d.ZuAnsicht(p.B)
	p.K = p.A.Plus(p.B).Mal(0.5).Plus(kAnsicht.Minus(a.Plus(b).Mal(0.5)))
	return p
}

// Ansichtsbild liefert die Pixel der Ansicht: Original, beschnitten und gestaucht, ohne Objekte.
func (d *Dokument) Ansichtsbild() *image.NRGBA { return d.bildAus(d.abbX, d.abbY) }

// --- Vollansicht: das ganze Original mit denselben Streifen, ohne Zuschnitt (Werkzeug Zuschneiden, ADR-0023
// Nachtrag 5). Die Ansicht ist ein verschobener Ausschnitt davon: Ansichtspunkt v liegt in der Vollansicht bei
// v + VollVersatz, denn die Streifen vor dem Zuschnittsanfang verschieben nur. ---

func (d *Dokument) vollAbb(zeilen bool) abbildung {
	return baueAbbildung(d.LeinwandRahmen(), d.streifen, zeilen) // mit Rand: Original und Zuschnitt (ADR-0059 Punkt 3)
}

// VollGroesse ist die Größe der Vollansicht in Pixeln.
func (d *Dokument) VollGroesse() image.Point {
	return image.Pt(d.vollAbb(false).groesse(), d.vollAbb(true).groesse())
}

// VollVersatz ist die Lage des Ansichtsursprungs (Zuschnittsanfang) in der Vollansicht, in ganzen Pixeln.
func (d *Dokument) VollVersatz() image.Point {
	x := d.vollAbb(false).zuAnsicht(float64(d.zuschnitt.Min.X))
	y := d.vollAbb(true).zuAnsicht(float64(d.zuschnitt.Min.Y))
	return image.Pt(int(math.Round(x)), int(math.Round(y)))
}

// VollZuOriginal rechnet einen Punkt der Vollansicht ins Original um (Kanten wie ZuOriginal).
func (d *Dokument) VollZuOriginal(p Punkt) Punkt {
	return Punkt{d.vollAbb(false).zuOriginal(p.X), d.vollAbb(true).zuOriginal(p.Y)}
}

// VollAnsichtsbild liefert die Pixel der Vollansicht, ohne Objekte.
func (d *Dokument) VollAnsichtsbild() *image.NRGBA {
	return d.bildAus(d.vollAbb(false), d.vollAbb(true))
}

// bildAus kopiert die Pixel des Originals, die die Abbildungen mx und my behalten; Pixel außerhalb des Originals (Rand,
// ADR-0059) bekommen die Leinwandfarbe.
func (d *Dokument) bildAus(mx, my abbildung) *image.NRGBA {
	behalten := func(zeilen bool) []int {
		m := mx
		if zeilen {
			m = my
		}
		von, bis, weg := m.von, m.bis, m.weg
		var res []int
		j := 0
		for v := von; v < bis; v++ {
			for j < len(weg) && v >= weg[j][1] {
				j++
			}
			if j < len(weg) && v >= weg[j][0] {
				continue
			}
			res = append(res, v)
		}
		return res
	}
	spalten, zeilen := behalten(false), behalten(true)
	ziel := image.NewNRGBA(image.Rect(0, 0, len(spalten), len(zeilen)))
	o := d.original.Rect
	lw := []byte{d.leinwand.R, d.leinwand.G, d.leinwand.B, d.leinwand.A}
	for y, oy := range zeilen {
		innenY := oy >= o.Min.Y && oy < o.Max.Y
		for x, ox := range spalten {
			z := ziel.PixOffset(x, y)
			if !innenY || ox < o.Min.X || ox >= o.Max.X {
				if lw[3] > 0 {
					copy(ziel.Pix[z:z+4], lw)
				}
				continue
			}
			q := d.original.PixOffset(ox, oy)
			copy(ziel.Pix[z:z+4], d.original.Pix[q:q+4])
		}
	}
	return ziel
}

// pruefeAnsicht prüft Zuschnitt und Streifen gegen das Original.
func (d *Dokument) pruefeAnsicht(z image.Rectangle, st []Streifen) error {
	if z.Empty() {
		return fmt.Errorf("document: Zuschnitt %v leer", z)
	}
	if err := d.pruefeRand(z); err != nil { // darf über das Original hinausreichen (ADR-0059 Punkt 1)
		return err
	}
	if len(st) > MaxStreifen {
		return fmt.Errorf("document: mehr als %d Streifen", MaxStreifen)
	}
	zeilen := 0
	for _, s := range st {
		if s.Zeilen {
			zeilen++
		}
	}
	if (zeilen+1)*(len(st)-zeilen+1) > MaxKacheln {
		return fmt.Errorf("document: Streifen ergeben mehr als %d Kacheln", MaxKacheln)
	}
	grenze := map[bool]int{false: d.original.Rect.Dx(), true: d.original.Rect.Dy()}
	for i, s := range st {
		if s.Von < 0 || s.Bis > grenze[s.Zeilen] || s.Von >= s.Bis {
			return fmt.Errorf("document: Streifen %v ungültig", s)
		}
		if i > 0 && st[i-1].Zeilen == s.Zeilen && st[i-1].Bis > s.Von {
			return fmt.Errorf("document: Streifen %v und %v überlappen", st[i-1], s)
		}
	}
	// Die Ansicht darf nicht leer werden und nicht größer als ein Original (ADR-0059 Punkt 1).
	gx, gy := baueAbbildung(z, st, false).groesse(), baueAbbildung(z, st, true).groesse()
	if gx < 1 || gy < 1 {
		return fmt.Errorf("document: Ansicht wäre leer")
	}
	// Mit Rand bliebe die Ansicht auch dann nicht leer, wenn Streifen das ganze Original herausnehmen: Ein Bild ohne Bild
	// gibt es nicht (ADR-0059 Punkt 1, Kritik K-3, F-1219).
	if b := z.Intersect(d.original.Rect); baueAbbildung(b, st, false).groesse() < 1 || baueAbbildung(b, st, true).groesse() < 1 {
		return fmt.Errorf("document: Ansicht ohne Pixel des Bilds")
	}
	if err := pruefeAnsichtsGroesse(gx, gy); err != nil {
		return err
	}
	return d.pruefeVollansicht(z, st)
}

func sortiert(st []Streifen) []Streifen {
	st = append([]Streifen(nil), st...)
	sort.Slice(st, func(i, j int) bool {
		if st[i].Zeilen != st[j].Zeilen {
			return !st[i].Zeilen
		}
		return st[i].Von < st[j].Von
	})
	return st
}

// --- Schwärzen ---

// Schwaerzung legt fest, wie ein Bereich unkenntlich gemacht wird.
type Schwaerzung struct {
	// Block > 0 verpixelt mit Blöcken dieser Kantenlänge (Mittelwert je Block); sonst wird mit Farbe gefüllt.
	Block int
	Farbe color.NRGBA
	// Mosaik > 0 verpixelt ohne Bezug zum Inhalt (ADR-0022 Nachtrag 1): Jeder Block bekommt das Mittel des ganzen
	// Bereichs, verschoben um einen Zufallswert in [-Mosaik, Mosaik] (für R, G und B derselbe, damit es nach Mosaik
	// aussieht und nicht nach Konfetti). Das Blockmittel je Block (Mosaik = 0) lässt sich bei mittlerer Schriftgröße
	// zurückrechnen, auch mit Rauschen je Block (Kritik Fable zu Karte #37, F-163).
	Mosaik int
	// Weich > 0 zeichnet weich mit σ = Weich Pixeln (ADR-0058); Block muss dann 0 sein. Weichzeichnen ist endgültig,
	// aber keine sichere Unkenntlichmachung: Vermuteter Text lässt sich durch Vergleich manchmal zurückraten.
	Weich int
	// Form begrenzt die Schwärzung auf die Pixel des Bereichs, deren Mitte im geschlossenen Vieleck liegt (Punkte im
	// Original, auf Hundertsteln, Windungszahl; ADR-0063 Nachtrag 4); nil: das ganze Rechteck. Nur diese Pixel werden
	// überschrieben, und Mittel (Mosaik, Block) und Weichzeichnen lesen nur sie: Nichts von außen wirkt hinein, nichts
	// von innen hinaus. Ein Zeiger, damit Schwaerzung ein Wert bleibt; nie durchschreiben (Schwaerzen kopiert).
	Form *[]Punkt
}

// MaxMosaik begrenzt Schwaerzung.Mosaik.
const MaxMosaik = 64

// zufall liefert eine gleichverteilte Zahl in [0, n); Tests ersetzen ihn.
var zufall = func(n int) int {
	v, err := rand.Int(rand.Reader, big.NewInt(int64(n)))
	if err != nil {
		panic(err) // crypto/rand scheitert unter Linux nicht (getrandom); ohne Zufall kein sicheres Mosaik
	}
	return int(v.Int64())
}

// MinBlock ist die kleinste Blockgröße beim Verpixeln; kleinere Blöcke lassen Text lesbar.
const MinBlock = 8

// schwaerze überschreibt die Pixel im Bereich r des Originals (r liegt schon im Bild); mit Form nur die Pixel, deren
// Mitte im Vieleck liegt (ADR-0063 Nachtrag 4).
func (d *Dokument) schwaerze(r image.Rectangle, s Schwaerzung) {
	o := d.original
	m := formMaske(s.Form, r)
	if s.Weich > 0 {
		d.weichzeichneIn(r, s.Weich, m)
		return
	}
	if s.Block <= 0 {
		fuelleIn(o, r, s.Farbe, m)
		return
	}
	var gesamt color.NRGBA
	if s.Mosaik > 0 {
		gesamt, _ = d.mittelSichtbarIn(r, m)
		// Auch das Gesamtmittel trägt etwas Information (Tintenmenge); einmal verschieben (Schritt 2 unten je Block).
		gesamt = verschoben(gesamt, zufall(2*s.Mosaik+1)-s.Mosaik)
	}
	for _, ys := range bloecke(r.Min.Y, r.Max.Y, s.Block) {
		for _, xs := range bloecke(r.Min.X, r.Max.X, s.Block) {
			blk := image.Rect(xs[0], ys[0], xs[1], ys[1])
			if s.Mosaik > 0 {
				c := verschoben(gesamt, zufall(2*s.Mosaik+1)-s.Mosaik)
				fuelleIn(o, blk, c, m)
				continue
			}
			// Blockmittel nur aus dem Sichtbaren des Blocks (F-1216, wie das Mosaik, F-1212), mit Form nur aus ihr.
			if c, ok := d.mittelSichtbarIn(blk, m); ok {
				fuelleIn(o, blk, c, m)
			}
		}
	}
}

// maske hält je Pixel des Rechtecks r, ob es zur Form gehört (ADR-0063 Nachtrag 4). Ein nil-Zeiger ist das ganze
// Rechteck.
type maske struct {
	r  image.Rectangle
	an []bool
}

// formMaske ist die Maske der Form f über r (nil ohne Form).
func formMaske(f *[]Punkt, r image.Rectangle) *maske {
	if f == nil {
		return nil
	}
	m := &maske{r: r, an: make([]bool, r.Dx()*r.Dy())}
	VieleckZeilen(*f, r, func(y, x0, x1 int) {
		i := (y-r.Min.Y)*r.Dx() + x0 - r.Min.X
		for k := range x1 - x0 {
			m.an[i+k] = true
		}
	})
	return m
}

// drin meldet, ob das Pixel (x, y) zur Form gehört; ohne Form (nil) jedes. (x, y) liegt in m.r.
func (m *maske) drin(x, y int) bool {
	return m == nil || m.an[(y-m.r.Min.Y)*m.r.Dx()+x-m.r.Min.X]
}

// mittelSichtbar liefert die mittlere Farbe der sichtbaren Teile von r: ohne die Pixel verborgener Stauch-Streifen,
// damit das Mosaik über einer Naht nichts vom Herausgestauchten trägt (F-1212, wie das Weichzeichnen, ADR-0058
// Nachtrag 2). Liegt r ganz in Streifen, das Mittel des ganzen Bereichs.
func (d *Dokument) mittelSichtbar(r image.Rectangle) color.NRGBA {
	c, _ := d.mittelSichtbarIn(r, nil)
	return c
}

// mittelSichtbarIn ist mittelSichtbar über die Pixel der Maske m (nil: alle): Pixel außerhalb der Form gehen nicht ein
// (ADR-0063 Nachtrag 4). Liegen alle Pixel der Form in Streifen, das Mittel der Form. false: r enthält kein Pixel der
// Form.
func (d *Dokument) mittelSichtbarIn(r image.Rectangle, m *maske) (color.NRGBA, bool) {
	var sum, alle [4]int
	n, nAlle := 0, 0
	for _, ys := range streifenTeile(r.Min.Y, r.Max.Y, d.streifen, true) {
		vy := !imStreifen(ys[0], d.streifen, true)
		for _, xs := range streifenTeile(r.Min.X, r.Max.X, d.streifen, false) {
			sichtbar := vy && !imStreifen(xs[0], d.streifen, false)
			for y := ys[0]; y < ys[1]; y++ {
				for x := xs[0]; x < xs[1]; x++ {
					if !m.drin(x, y) {
						continue
					}
					i := d.original.PixOffset(x, y)
					for k := 0; k < 4; k++ {
						alle[k] += int(d.original.Pix[i+k])
						if sichtbar {
							sum[k] += int(d.original.Pix[i+k])
						}
					}
					nAlle++
					if sichtbar {
						n++
					}
				}
			}
		}
	}
	if n == 0 {
		if nAlle == 0 {
			return color.NRGBA{}, false
		}
		sum, n = alle, nAlle
	}
	return color.NRGBA{uint8(sum[0] / n), uint8(sum[1] / n), uint8(sum[2] / n), uint8(sum[3] / n)}, true
}

// imStreifen meldet, ob v in einem Streifen der Achse liegt.
func imStreifen(v int, st []Streifen, zeilen bool) bool {
	for _, s := range st {
		if s.Zeilen == zeilen && v >= s.Von && v < s.Bis {
			return true
		}
	}
	return false
}

// mittel liefert die mittlere Farbe von r in o.
func mittel(o *image.NRGBA, r image.Rectangle) color.NRGBA {
	var sum [4]int
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			i := o.PixOffset(x, y)
			for k := 0; k < 4; k++ {
				sum[k] += int(o.Pix[i+k])
			}
		}
	}
	n := r.Dx() * r.Dy()
	return color.NRGBA{uint8(sum[0] / n), uint8(sum[1] / n), uint8(sum[2] / n), uint8(sum[3] / n)}
}

// fuelle setzt alle Pixel von r in o auf c.
func fuelle(o *image.NRGBA, r image.Rectangle, c color.NRGBA) { fuelleIn(o, r, c, nil) }

// fuelleIn setzt die Pixel von r in o, die zur Maske m gehören (nil: alle), auf c.
func fuelleIn(o *image.NRGBA, r image.Rectangle, c color.NRGBA, m *maske) {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if m.drin(x, y) {
				o.SetNRGBA(x, y, c)
			}
		}
	}
}

// verschoben addiert v zu R, G und B von c, begrenzt auf 0..255 (Alpha bleibt).
func verschoben(c color.NRGBA, v int) color.NRGBA {
	for _, p := range []*uint8{&c.R, &c.G, &c.B} {
		*p = uint8(max(0, min(255, int(*p)+v)))
	}
	return c
}

// bloecke teilt [von, bis) in Blöcke der Länge block; ein Rest kürzer als MinBlock wird dem letzten Block
// zugeschlagen, damit kein schmaler Streifen nur in einer Richtung gemittelt wird (F-61). Der Bereich ist
// mindestens MinBlock lang (geprüft in Schwaerzen).
func bloecke(von, bis, block int) [][2]int {
	var res [][2]int
	for a := von; a < bis; a += block {
		res = append(res, [2]int{a, min(a+block, bis)})
	}
	if n := len(res); n > 1 && res[n-1][1]-res[n-1][0] < MinBlock {
		res[n-2][1] = res[n-1][1]
		res = res[:n-1]
	}
	return res
}

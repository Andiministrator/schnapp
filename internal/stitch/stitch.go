// SPDX-License-Identifier: GPL-3.0-or-later

// Package stitch setzt die Einzelbilder einer Scroll-Aufnahme zu einem langen Bild zusammen (ADR-0073 Punkt 6).
// Ohne Gio und ohne Fremdpaket: Jede Bildzeile wird in acht senkrechte Bänder geteilt und je Band gehasht. Zwischen zwei
// aufeinanderfolgenden Bildern zählen nur Bänder, in denen sich ein merklicher Teil der Zeilen geändert hat (feste
// Seitenleisten, ein Hover-Pixel oder eine blinkende Textmarke fallen heraus). Oben und unten gleich bleibende Zeilen
// sind Kopf und Fußzeile dieses Paars und begrenzen nur dessen Abgleich; das Ergebnis nimmt den Kopf aus dem ersten
// Bild und die Fußzeile des jüngsten Paars aus dem letzten — Leerraum, der in einem Paar wie ein Rand aussieht, sperrt
// so keine späteren Schritte.
// Eine Zeile passt, wenn die Mehrheit der bewegten Bänder übereinstimmt (Rollbalken, einzelne geänderte Pixel). Der
// Versatz ist der mit der längsten zusammenhängenden Übereinstimmung (mindestens MinUeberlappung Zeilen und
// mindestens AnteilLauf Prozent der Überlappung; ein später erscheinender Kopf oder eine wechselnde Fußzeile stören so
// nicht). Unter den passenden Versätzen entscheiden die Fehlzeilen (ein fehlerfreier vor einem mit Fehlzeilen
// außerhalb des Zeigerbands), dann die abweichenden Bänder je passender Zeile, dann Inhalt vor reinem Leerraum, dann
// die Vermutung, dann die Wertung (siehe versatz). Zeilen unter dem Zeiger (Ausblenden) brechen die Folge nicht.
// Angehängt werden nur die neuen Zeilen. Gerollt wird nur senkrecht und nur nach unten.
package stitch

import (
	"errors"
	"hash/fnv"
	"image"
	"image/draw"
)

// Baender ist die Zahl der senkrechten Bänder je Zeile (Vorbild wayscrollshot, Modus „band“).
const Baender = 8

// MinUeberlappung ist die kleinste Zahl übereinstimmender Zeilen, die als Überlappung gilt. Weniger lässt bei
// gleichförmigem Inhalt (leere Flächen, Tabellenzeilen) zu viele falsche Versätze zu.
const MinUeberlappung = 24

// AnteilLauf ist der kleinste Anteil (Prozent) der Überlappung, den die längste zusammenhängende Übereinstimmung decken
// muss. Mismatches oben (ein später erscheinender Kopf) und unten (eine wechselnde Fußzeile) bleiben so erlaubt, eine
// zufällige Übereinstimmung in einem kleinen Teil der Überlappung (Leerraum, Tabellenzeilen) nicht.
const AnteilLauf = 50

// AnteilBewegt ist der kleinste Anteil (Prozent der Bildhöhe) geänderter Zeilen, ab dem ein Band als bewegt gilt. Ein
// Hover-Pixel oder eine blinkende Textmarke ändert weniger Zeilen und zählt weder für den Abgleich noch gegen das Ende.
const AnteilBewegt = 5

// Fehler beim Anhängen.
var (
	// ErrGroesse: Das Bild hat eine andere Größe als das erste.
	ErrGroesse = errors.New("stitch: frame size differs from the first frame")
	// ErrKeineUeberlappung: Bei keinem Versatz stimmen mindestens MinUeberlappung Zeilen am Stück und AnteilLauf
	// Prozent der Überlappung überein.
	ErrKeineUeberlappung = errors.New("stitch: no overlap with the previous frame")
	// ErrZuGross: Das Ergebnis würde die Grenzen überschreiten; das bisherige Bild bleibt.
	ErrZuGross = errors.New("stitch: result would exceed the size limit")
)

// Grenzen begrenzen das Ergebnis (Höhe in Pixeln, Pixel insgesamt). Null heißt ohne Grenze.
type Grenzen struct {
	Hoehe int
	Pixel int
}

// Schritt beschreibt das Ergebnis eines Anhängens.
type Schritt struct {
	// Versatz ist die gemessene Rollweite in Pixeln zwischen dem vorigen und diesem Bild (0 bei Ende).
	Versatz int
	// Neu ist der Zuwachs des Ergebnisses in Zeilen (gleich Versatz; 0 bei Ende).
	Neu int
	// Ende: Zwischen Kopf und Fußzeile ist das Bild gleich dem vorigen — der Inhalt rollt nicht mehr (Seitenende).
	Ende bool
}

// Zusammensetzer hält das bisherige Ergebnis. Der Nullwert ist nicht nutzbar; Neu legt einen an.
type Zusammensetzer struct {
	grenzen Grenzen
	breite  int
	hoehe   int // Höhe der Einzelbilder

	erstes  *image.RGBA // erstes Bild (liefert den Kopf)
	letztes *image.RGBA // letztes Bild (liefert die Fußzeile)
	letzteH [][Baender]uint64

	// Nach dem ersten Paar gilt: Das Ergebnis ist erstes[0, kopf) + koerper + letztes[hoehe-fuss, hoehe), und der Körper
	// endet genau dort, wo im letzten Bild Zeile hoehe-fuss beginnt.
	// ausVon, ausBis: Zeilen unter dem Zeiger; eine abweichende bricht die Folge nicht (Ausblenden).
	ausVon, ausBis int

	gepaart bool
	kopf    int      // Kopf aus dem ersten Bild (Kopf des ersten Paars; Körper und Kopf sind dort beide das erste Bild)
	fuss    int      // Fußzeile aus dem letzten Bild
	koerper [][]byte // Zeilen zwischen Kopf und Fußzeile, je Zeile breite*4 Byte
}

// Neu beginnt mit dem ersten Bild. Das Bild wird kopiert.
func Neu(erstes image.Image, g Grenzen) *Zusammensetzer {
	b := kopie(erstes)
	z := &Zusammensetzer{grenzen: g, breite: b.Rect.Dx(), hoehe: b.Rect.Dy(), erstes: b, letztes: b}
	z.letzteH = zeilenHashes(b)
	return z
}

// Ausblenden nennt die Bildzeilen [von, bis) unter dem Zeiger (ADR-0073 Nachtrag 5, F-1620): Was er hervorhebt (die
// Zeile einer Liste, ein Tooltip), steht in jedem Bild an derselben Stelle, gehört aber nicht zum Inhalt. Weicht eine
// dieser Zeilen beim Abgleich ab (im neuen Bild oder im vorigen), bricht sie die zusammenhängende Folge nicht, zählt
// aber als Fehlzeile; passt sie, zählt sie wie jede andere. Für bewegte Bänder und das Seitenende zählen die Zeilen
// wie alle. Die Zeilen bleiben im Ergebnis. Ein leerer Bereich blendet nichts aus. Grenze: Die nachsichtige Zone ist
// bis zu zweimal das Band breit; ein falscher Versatz kann so die Hälfte der Überlappung erreichen (Verify #520 V-2,
// F-1625). Die Zeilen nur in einem zweiten Durchgang auszublenden (wenn ohne sie kein Versatz passt), war in der Probe
// schlechter, über Folgen aus mehreren Schritten 67 Rückschritte gegen 40 Gewinne (Karte #522); sie gelten darum
// immer.
func (z *Zusammensetzer) Ausblenden(von, bis int) {
	z.ausVon, z.ausBis = max(0, von), min(z.hoehe, bis)
	if z.ausBis <= z.ausVon {
		z.ausVon, z.ausBis = 0, 0
	}
}

// Hoehe ist die Höhe des bisherigen Ergebnisses.
func (z *Zusammensetzer) Hoehe() int {
	if !z.gepaart {
		return z.hoehe
	}
	return z.kopf + len(z.koerper) + z.fuss
}

// Haenge hängt das nächste Bild an. erwartet ist die vermutete Rollweite in Pixeln (0 = unbekannt); passen mehrere
// Versätze gleich gut (sich wiederholender Inhalt, Leerraum), gilt der ihr nächste; vorher zählen aber Fehlzeilen,
// abweichende Bänder und Inhalt vor Leerraum (siehe versatz). Bei einem Fehler bleibt das bisherige Ergebnis
// unverändert.
func (z *Zusammensetzer) Haenge(bild image.Image, erwartet int) (Schritt, error) {
	n := kopie(bild)
	if n.Rect.Dx() != z.breite || n.Rect.Dy() != z.hoehe {
		return Schritt{}, ErrGroesse
	}
	h := z.hoehe
	nh := zeilenHashes(n)
	ph := z.letzteH

	// Ränder dieses Paars; zwischen ihnen wird verglichen. Bewegt heißt: merklich geändert zwischen Kopf und Fußzeile.
	// Eine Fußzeile, die sich am Ende ändert („Seite zu Ende“), macht sonst die feste Seitenleiste zum bewegten Band.
	pk, pf := festeRaender(ph, nh, erwartet)
	aus := ausblendung{z.ausVon, z.ausBis}
	bewegt := bewegteBaender(ph, nh, pk, h-pf)
	if !hatEins(bewegt) {
		return Schritt{Ende: true}, nil
	}
	d, ok := versatz(ph, nh, bewegt, pk, h-pf, erwartet, aus)
	if !ok {
		return Schritt{}, ErrKeineUeberlappung
	}
	// Das Ergebnis wächst immer um d: Zeilen, die von Kopf oder Fußzeile in den Körper wandern, zählten schon mit.
	neueHoehe := z.Hoehe() + d
	if z.grenzen.Hoehe > 0 && neueHoehe > z.grenzen.Hoehe ||
		z.grenzen.Pixel > 0 && neueHoehe*z.breite > z.grenzen.Pixel {
		return Schritt{}, ErrZuGross
	}

	if !z.gepaart {
		z.kopf, z.fuss, z.gepaart = pk, pf, true
		for y := pk; y < h-pf; y++ {
			z.koerper = append(z.koerper, zeile(z.erstes, y))
		}
	}
	// Fußzeile wächst (sie erscheint erst jetzt): Die letzten Zeilen des Körpers sind die Zeilen [h-pf, h-fuss) des
	// letzten Bilds — gleich im neuen Bild, also Fußzeile, kein Inhalt. Sie gehen aus dem Körper in die Fußzeile.
	if pf > z.fuss {
		k := min(pf-z.fuss, len(z.koerper))
		z.koerper = z.koerper[:len(z.koerper)-k]
		z.fuss += k
	}
	// Der Körper endet im letzten Bild bei Zeile h-fuss, im neuen also bei e. Liegt das über dem neuen Bild, kommen die
	// Zeilen bis zu dessen Anfang aus dem letzten Bild (die Fußzeile ist geschrumpft); dann die neuen Zeilen bis zur
	// Fußzeile dieses Paars.
	e := h - z.fuss - d
	// Bis zum Kopf dieses Paars (und höchstens bis zu seiner Fußzeile) aus dem letzten Bild: Im neuen Bild stünde
	// dort der feste Kopf, nicht der Inhalt (Kritik K-B1).
	for y := h - z.fuss; e < min(pk, h-pf); y, e = y+1, e+1 {
		z.koerper = append(z.koerper, zeile(z.letztes, y))
	}
	for ; e < h-pf; e++ {
		z.koerper = append(z.koerper, zeile(n, e))
	}
	z.fuss = h - e
	z.letztes, z.letzteH = n, nh
	return Schritt{Versatz: d, Neu: d}, nil
}

// Bild liefert das bisherige Ergebnis: Kopf aus dem ersten Bild, Körper, Fußzeile aus dem letzten Bild.
func (z *Zusammensetzer) Bild() *image.RGBA {
	if !z.gepaart {
		return kopie(z.erstes)
	}
	out := image.NewRGBA(image.Rect(0, 0, z.breite, z.Hoehe()))
	y := 0
	for r := 0; r < z.kopf; r++ {
		copy(out.Pix[y*out.Stride:], zeile(z.erstes, r))
		y++
	}
	for _, r := range z.koerper {
		copy(out.Pix[y*out.Stride:], r)
		y++
	}
	for r := z.hoehe - z.fuss; r < z.hoehe; r++ {
		copy(out.Pix[y*out.Stride:], zeile(z.letztes, r))
		y++
	}
	return out
}

// kopie bringt ein Bild als RGBA mit Ursprung 0,0 (eigene Kopie, auch bei *image.RGBA).
func kopie(src image.Image) *image.RGBA {
	b := src.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(out, out.Rect, src, b.Min, draw.Src)
	return out
}

// zeile kopiert Zeile y.
func zeile(b *image.RGBA, y int) []byte {
	z := make([]byte, b.Rect.Dx()*4)
	copy(z, b.Pix[y*b.Stride:y*b.Stride+len(z)])
	return z
}

// bandGrenzen teilt die Breite w in Baender Abschnitte (in Pixeln); schmale Bilder haben leere Bänder.
func bandGrenzen(w int) [Baender + 1]int {
	var g [Baender + 1]int
	for i := 0; i <= Baender; i++ {
		g[i] = w * i / Baender
	}
	return g
}

// zeilenHashes hasht jede Zeile je Band (FNV-1a 64).
func zeilenHashes(b *image.RGBA) [][Baender]uint64 {
	w, h := b.Rect.Dx(), b.Rect.Dy()
	g := bandGrenzen(w)
	out := make([][Baender]uint64, h)
	for y := 0; y < h; y++ {
		row := b.Pix[y*b.Stride : y*b.Stride+w*4]
		for i := 0; i < Baender; i++ {
			f := fnv.New64a()
			f.Write(row[g[i]*4 : g[i+1]*4])
			out[y][i] = f.Sum64()
		}
	}
	return out
}

// ausblendung sind die Zeilen [von, bis) unter dem Zeiger (Ausblenden); von == bis blendet nichts aus.
type ausblendung struct{ von, bis int }

func (a ausblendung) trifft(y int) bool { return y >= a.von && y < a.bis }

// bewegteBaender: Bänder, in denen sich in [oben, unten) zwischen p und n mindestens AnteilBewegt Prozent der Bildhöhe
// (wenigstens eine Zeile) geändert haben. Die Zeilen unter dem Zeiger zählen mit: Bewegt sich nur dort Inhalt, rollt
// die Seite noch (sonst endete die Aufnahme zu früh).
func bewegteBaender(p, n [][Baender]uint64, oben, unten int) [Baender]bool {
	var zahl [Baender]int
	for y := oben; y < unten; y++ {
		for i := 0; i < Baender; i++ {
			if p[y][i] != n[y][i] {
				zahl[i]++
			}
		}
	}
	schwelle := max(1, (len(p)*AnteilBewegt+99)/100)
	var b [Baender]bool
	for i := range b {
		b[i] = zahl[i] >= schwelle
	}
	return b
}

func hatEins(b [Baender]bool) bool {
	for _, x := range b {
		if x {
			return true
		}
	}
	return false
}

// festeRaender zählt die von oben und von unten durchgehend gleichen Zeilen (alle Bänder). Dazwischen bleibt Platz für
// MinUeberlappung Zeilen plus die vermutete Rollweite (mindestens eine Zeile); sonst gäbe es keinen Versatz zu prüfen,
// etwa wenn sich zwischen zwei Bildern nur ein schmaler Streifen auf leerer Seite bewegt.
func festeRaender(p, n [][Baender]uint64, erwartet int) (kopf, fuss int) {
	h := len(p)
	for kopf < h && p[kopf] == n[kopf] {
		kopf++
	}
	for fuss < h-kopf && p[h-1-fuss] == n[h-1-fuss] {
		fuss++
	}
	platz := MinUeberlappung + max(1, erwartet)
	for kopf+fuss > h-platz && (kopf > 0 || fuss > 0) {
		if kopf >= fuss {
			kopf--
		} else {
			fuss--
		}
	}
	return kopf, fuss
}

// passt: Die Mehrheit der bewegten Bänder stimmt überein (ein Rollbalken, ein geändertes Pixel kippt die Zeile nicht).
// ab ist die Zahl der bewegten Bänder, die abweichen.
func passt(a, b *[Baender]uint64, bewegt *[Baender]bool) (ok bool, ab int) {
	alle, gleich := 0, 0
	for i := 0; i < Baender; i++ {
		if bewegt[i] {
			alle++
			if a[i] == b[i] {
				gleich++
			}
		}
	}
	return 2*gleich > alle, alle - gleich
}

// versatz sucht d in 1..(unten-oben-MinUeberlappung): n[oben+i] gegen p[oben+i+d] über die Überlappung. Ein Versatz
// passt, wenn die längste zusammenhängende Folge passender Zeilen mindestens MinUeberlappung Zeilen und AnteilLauf
// Prozent der Überlappung lang ist. Unter den passenden entscheidet zuerst die Güte (weniger Fehlzeilen; gleich gut
// innerhalb der Toleranz von gleichGut; Leerraum passt bei vielen Versätzen lange, aber nur beim richtigen ohne
// Bruch), dann der fehlerfreie vor einem mit Fehlzeilen außerhalb des Zeigerbands (F-1632), dann die abweichenden
// Bänder je passender Zeile (mehrBaender, F-1621), dann Inhalt vor reinem Leerraum (alle passenden Zeilen gleich in der
// Mehrheit der bewegten Bänder, F-1623), dann die Vermutung (die ihr nächste; am Seitenende rollt der letzte Schritt
// weniger als vermutet, Kritik K-B4), dann die Wertung (Folge minus zehn je Fehlzeile), dann der kleinere Versatz.
// Alles gilt nur gegen den jeweils laufenden Besten; der Vergleich ist nicht transitiv und hängt von der Reihenfolge
// d = 1… ab (Verify W-2, F-1623).
//
// Die Regel „fehlerfrei vor Fehlzeilen“ geht dem Schutz aus Karte #522 vor (nur Leerraum mit Fehlzeilen gegen einen
// fehlerfreien Besten, F-1626), der für Fehlzeilen nur unter dem Zeiger bleibt. Sie ist einseitig: Beim laufenden
// Besten zählt jede Fehlzeile, auch unter dem Zeiger (er ist nur geschützt, wenn er ganz fehlerfrei ist); beim
// Kandidaten zählen nur die außerhalb. Probe Karte #523 gegen die Fassung davor (je 3 × 20 000 Paare im eigenen, fremden und
// Gegen-Generator, dazu je 3 × 3000 Folgen im Gegen- und 3 × 3000 im fremden Generator): eigener 19 Gewinne/0
// Rückschritte, fremder 444/6, Gegen-Generator 91/4, Folgen 177/0. Die Rückschritte sind vor allem kleine Bereiche
// mit einem Hover über das Zeigerband hinaus (F-1625), die Gewinne meist letzte Schritte mit zu großer Vermutung. Nur
// gegen eine mehr als doppelt so lange Folge: fremder 59/0, Gegen-Generator 31/1. Fehlzeilen unter dem Zeiger
// mitzuzählen bricht die Liste mit hervorgehobenem Eintrag (Verify #522 V-1). Der alte Schutz bleibt daneben: Leerraum
// mit Fehlzeilen nur unter dem Zeiger (Verify #523 V-1). „Fehlerfrei“ heißt Mehrheit der bewegten Bänder je Zeile;
// ein im Raster verschobener Versatz auf einer Wiederholseite kann so fehlerfrei sein, während der wahre an einer
// schmalen, wechselnden Stelle mit Rollbalken kippt — dann verliert der wahre auch bei genauer Vermutung (F-1633,
// Verify #523 V-2: im Generator des Verify 7 Rückschritte gegen 299 Gewinne je 60 000).
func versatz(p, n [][Baender]uint64, bewegt [Baender]bool, oben, unten, erwartet int, aus ausblendung) (int, bool) {
	h := unten - oben
	best, bestLauf, bestFalsch, bestUeber, bestWert, bestBand := 0, 0, 0, 0, 0, 0
	bestPasst, bestLeer := 0, false
	for d := 1; d <= h-MinUeberlappung; d++ {
		ueber := h - d
		// bruch: Fehlzeilen außerhalb des Zeigerbands
		lauf, l, falsch, band, bruch := 0, 0, 0, 0, 0
		leer := true // alle passenden Zeilen gleich (Leerraum): die Überlappung sagt nichts über den Versatz
		var erste *[Baender]uint64
		for i := 0; i < ueber; i++ {
			ok, ab := passt(&n[oben+i], &p[oben+i+d], &bewegt)
			switch {
			case ok:
				l++
				lauf = max(lauf, l)
				band += ab
				if erste == nil {
					erste = &n[oben+i]
				} else if g, _ := passt(erste, &n[oben+i], &bewegt); !g {
					// „Gleich“ heißt wie beim Abgleich: Mehrheit der bewegten Bänder. Eine Rollbalken-Daumenkante oder eine
					// kurze Zeile in wenigen Bändern macht Leerraum nicht zu Inhalt (Verify #520 V-1).
					leer = false
				}
			case aus.trifft(oben+i) || aus.trifft(oben+i+d):
				// Unter dem Zeiger: Eine abweichende Zeile ist ein Fehler, bricht die Folge aber nicht (F-1620).
				falsch++
			default:
				l = 0
				falsch++
				bruch++
			}
		}
		if lauf < MinUeberlappung || lauf*100 < AnteilLauf*ueber {
			continue
		}
		// Wertung bei gleicher Güte: lange Folge, jede Fehlzeile kostet zehn — eine kurze Überlappung aus Leerraum
		// verliert gegen den wahren Versatz mit einer gestörten Zeile (K-B6), ein knapp daneben liegender Versatz mit
		// Fehlzeilen gegen den fehlerfreien (K-B1).
		wert := lauf - 10*falsch
		if bestLauf > 0 {
			mb := mehrBaender(band, ueber-falsch, bestBand, bestPasst)
			switch {
			case !gleichGut(falsch, ueber, bestFalsch, bestUeber):
				if falsch > bestFalsch {
					continue
				}
			case bestFalsch == 0 && bruch > 0:
				// Gleich gut nur dank der Toleranz: Ein Versatz mit Fehlzeilen außerhalb des Zeigerbands schlägt einen
				// fehlerfreien laufenden Besten weder über die Bänder noch über Leerraum oder Vermutung (F-1632: Leiste
				// mit Inhalt in der kurzen Überlappung; allgemein am Seitenende, wenn die Vermutung über dem wahren
				// Versatz liegt und ein falscher nahe der Vermutung Fehlzeilen hat). Fehlzeilen unter dem Zeiger zählen
				// nicht: Dort weicht auch der wahre ab (hervorgehobener Eintrag, Verify #522 V-1).
				continue
			case mb > 0, mb < 0 && (bestFalsch > 0 || falsch == 0 || !leer):
				// Gleich gut, aber in den passenden Zeilen weichen merklich mehr Bänder ab: Ein Wiederholmuster in der
				// Mehrheit der Bänder passt auch beim falschen Versatz, die übrigen Bänder nicht (F-1621). Über weniger
				// Bandfehler gewinnt ein Versatz aus Leerraum mit Fehlzeilen aber nicht gegen einen fehlerfreien laufenden
				// Besten (F-1626). Der Fall davor (F-1632) deckt Fehlzeilen außerhalb des Zeigerbands; dieser Schutz
				// bleibt für Leerraum, dessen Fehlzeilen alle unter dem Zeiger liegen (Verify #523 V-1). Ein Versatz mit
				// Inhalt gewinnt weiter über die Bänder (Liste mit hervorgehobenem Eintrag, Verify #522 V-1). Fällt der
				// Leerraum-Versatz hier durch, entscheiden Leerraum, Vermutung und Wertung.
				if mb > 0 {
					continue
				}
			case leer != bestLeer:
				// Gleich gut, aber nur einer trägt Inhalt: Eine Überlappung aus Leerraum passt bei vielen Versätzen, auch
				// nahe einer zu großen Vermutung am Seitenende (F-1623).
				if leer {
					continue
				}
			case erwartet > 0 && abs(d-erwartet) != abs(best-erwartet):
				if abs(d-erwartet) > abs(best-erwartet) {
					continue
				}
			case wert <= bestWert:
				continue
			}
		}
		best, bestLauf, bestFalsch, bestUeber, bestWert, bestBand = d, lauf, falsch, ueber, wert, band
		bestPasst, bestLeer = ueber-falsch, leer
	}
	return best, bestLauf > 0
}

// mehrBaender vergleicht die abweichenden Bänder je passender Zeile (b1 in z1 Zeilen gegen b2 in z2): 1, wenn der
// erste im Mittel um mindestens BaenderMehr Bänder je Zeile mehr hat, -1 umgekehrt, sonst 0. Ein Rollbalken (ein Band
// in jeder Zeile, auch beim wahren Versatz) oder einzelne Pixel unterscheiden die Versätze so nicht, ein
// Wiederholmuster, das nur einen Teil der Bänder füllt, schon (F-1621).
func mehrBaender(b1, z1, b2, z2 int) int {
	if z1 <= 0 || z2 <= 0 {
		return 0
	}
	switch u := b1*z2 - b2*z1; {
	case u >= BaenderMehr*z1*z2:
		return 1
	case -u >= BaenderMehr*z1*z2:
		return -1
	}
	return 0
}

// BaenderMehr: So viele abweichende Bänder je passender Zeile mehr machen einen Versatz schlechter (mehrBaender).
const BaenderMehr = 2

// gleichGut: Zwei Versätze sind gleich gut, wenn ihre Fehlzeilen (abweichende Zeilen der Überlappung) sich um
// höchstens AnteilFehlGleich Prozent der größeren Überlappung unterscheiden, mindestens um zwei Zeilen. Absolut, nicht
// relativ zur eigenen Überlappung: Ein spät erscheinender Kopf kostet jeden Versatz gleich viele Zeilen, und bei
// Wiederholmustern muss dann die Vermutung entscheiden (Verify V-1, V-2); eine kurze Überlappung aus Leerraum ohne
// Fehlzeile ist gleich gut wie der wahre Versatz mit wenigen gestörten Zeilen, dort entscheidet die Wertung (K-B6).
func gleichGut(f1, u1, f2, u2 int) bool {
	tol := max(2, max(u1, u2)*AnteilFehlGleich/100)
	return abs(f1-f2) <= tol
}

// AnteilFehlGleich: Unterschied der Fehlzeilen (Prozent der größeren Überlappung), bis zu dem zwei Versätze gleich gut
// gelten.
const AnteilFehlGleich = 5

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

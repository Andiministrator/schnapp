// SPDX-License-Identifier: GPL-3.0-or-later

package render

import (
	"image"
	"math"
	"runtime"
	"sync"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/saveprogress"
)

// Schatten der Bildeffekte (ADR-0060 Nachtrag 3, F-1240, F-1241): dieselbe Unschärfe wie schattenUnter (drei
// Kastenfilter, unter σ = 2 ein Gaußkern), aber ganzzahlig. Eine Summe ganzer Zahlen hängt nicht von der Reihenfolge
// ab; jedes Stück der Fläche lässt sich deshalb für sich rechnen und ergibt dieselben Bits wie die ganze Fläche. Der
// Renderer rechnet so in Kacheln mit begrenztem Speicher und lässt die Fläche unter deckenden Bildpixeln aus, der
// Editor rechnet nur den Ring um die Ansicht. Die Ebenenschatten (schattenUnter) bleiben bei Gleitkomma.

// gaussSkala ist die Summe, auf die ein Gaußkern unter σ = 2 ganzzahlig gerundet wird.
const gaussSkala = 4096

// achsPass ist ein Durchgang je Achse: ein Kasten mit Radius r (kern nil) oder ein ganzzahliger Kern (Länge 2r+1).
type achsPass struct {
	r    int
	kern []uint32
}

// effektSchatten beschreibt die Unschärfe eines Bildschattens auf der Fläche ziel (außerhalb gilt 0, wie bei
// schattenUnter).
type effektSchatten struct {
	ziel    image.Rectangle
	versatz image.Point
	a       uint64 // Deckkraft der Schattenfarbe
	pass    []achsPass
	reich   int    // Reichweite aller Durchgänge einer Achse
	nenner  uint64 // 255 · (Gewicht aller Durchgänge einer Achse)²
	// puls: meldet Fortschritt an saveprogress (Rendern fürs Speichern). Die Vorschau des Editors läuft daneben in einer
	// Goroutine und meldet nichts, sonst hielte sie die Frist eines gleichzeitigen Speicherns am Leben (F-1273).
	puls bool
}

// neuerEffektSchatten bereitet den Schatten s auf der Fläche ziel vor.
func neuerEffektSchatten(s document.Schatten, ziel image.Rectangle) effektSchatten {
	es := effektSchatten{ziel: ziel, versatz: schattenVersatz(s), a: uint64(s.Farbe.A)}
	gewicht := uint64(1)
	sigma := s.Weich / 2
	switch {
	case sigma < 0.25:
	case sigma < 2: // wie weichzeichnen (F-846): drei Kästen der Breite 1 täten nichts
		k := gaussKern(sigma)
		kern := make([]uint32, len(k))
		summe := uint64(0)
		for i, v := range k {
			kern[i] = uint32(math.Round(float64(v) * gaussSkala))
			summe += uint64(kern[i])
		}
		es.pass = []achsPass{{r: len(k) / 2, kern: kern}}
		gewicht = summe
	default:
		for _, b := range kastenBreiten(sigma) {
			if r := b / 2; r > 0 {
				es.pass = append(es.pass, achsPass{r: r})
				gewicht *= uint64(2*r + 1)
			}
		}
	}
	for _, p := range es.pass {
		es.reich += p.r
	}
	es.nenner = 255 * gewicht * gewicht
	return es
}

// deckung rechnet aus der gefalteten Summe v die Deckkraft des Schattenpixels: v/nenner · Deckkraft der Farbe,
// gerundet. Höchstwert: nenner · 255 · 2 < 2⁶⁴ (Weich 200: Kästen 199, 199, 201).
func (es effektSchatten) deckung(v uint64) uint8 {
	return uint8(min(255, (2*v*es.a+es.nenner)/(2*es.nenner)))
}

// kachelPuffer sind die Zwischenspeicher einer Kachel; jeder Kern nutzt seine eigenen wieder.
type kachelPuffer struct {
	quer     []uint32
	zeile    []uint8
	z32, p32 []uint32
	spalte   []uint64
	p64      []uint64
	aus      []uint8
}

// laenge liefert b mit Länge n, nur wenn nötig neu angelegt (Inhalt beliebig).
func laenge[T any](b []T, n int) []T {
	if cap(b) < n {
		return make([]T, n)
	}
	return b[:n]
}

// stueck rechnet die Deckkraft des Schattens im Rechteck st (innerhalb von ziel). form füllt zeile mit der Deckung der
// Form (0 bis 255) in der Zeile y ab x0, unversetzt; zeile kommt genullt. schreibe bekommt je Zeile von st die
// Deckkräfte ab st.Min.X. Das Ergebnis hängt nicht davon ab, wie die Fläche in Stücke geteilt wird. Nur Tests rufen
// stueck; die Kacheln gehen über stueckIn.
func (es effektSchatten) stueck(st image.Rectangle, form func(y, x0 int, zeile []uint8), schreibe func(y int, a []uint8)) {
	es.stueckIn(st, form, schreibe, nil)
}

// stueckIn ist stueck mit den Zwischenspeichern pu (nil: neu angelegt).
func (es effektSchatten) stueckIn(st image.Rectangle, form func(y, x0 int, zeile []uint8), schreibe func(y int, a []uint8),
	pu *kachelPuffer) {
	st = st.Intersect(es.ziel)
	if st.Empty() {
		return
	}
	if pu == nil {
		pu = &kachelPuffer{}
	}
	// Die Unschärfe reicht es.reich weit; was am Rand von e (nicht an ziel) falsch abgeschnitten wird, erreicht st
	// nicht.
	e := st.Inset(-es.reich).Intersect(es.ziel)
	w, h := e.Dx(), e.Dy()
	sw := st.Dx()
	pu.quer = laenge(pu.quer, h*sw) // nach den waagerechten Durchgängen, nur die Spalten von st
	quer := pu.quer
	clear(quer)
	pu.zeile, pu.z32, pu.p32 = laenge(pu.zeile, w), laenge(pu.z32, w), laenge(pu.p32, w)
	zeile, z32, puffer32 := pu.zeile, pu.z32, pu.p32
	for y := e.Min.Y; y < e.Max.Y; y++ {
		clear(zeile)
		form(y-es.versatz.Y, e.Min.X-es.versatz.X, zeile)
		leer := true
		for i, m := range zeile {
			z32[i] = uint32(m)
			if m != 0 {
				leer = false
			}
		}
		if leer {
			continue // quer bleibt 0
		}
		for _, p := range es.pass {
			falte32(z32, p, puffer32)
		}
		copy(quer[(y-e.Min.Y)*sw:(y-e.Min.Y+1)*sw], z32[st.Min.X-e.Min.X:st.Max.X-e.Min.X])
	}
	if es.puls {
		saveprogress.Puls()
	}
	pu.spalte, pu.p64 = laenge(pu.spalte, h), laenge(pu.p64, h)
	spalte, puffer64 := pu.spalte, pu.p64
	pu.aus = laenge(pu.aus, st.Dy()*sw) // Ergebnis spaltenweise gesammelt, zeilenweise ausgegeben
	aus := pu.aus
	clear(aus)
	for x := range sw {
		leer := true
		for y := range h {
			spalte[y] = uint64(quer[y*sw+x])
			if spalte[y] != 0 {
				leer = false
			}
		}
		if leer {
			continue
		}
		for _, p := range es.pass {
			falte64(spalte, p, puffer64)
		}
		for y := st.Min.Y; y < st.Max.Y; y++ {
			aus[(y-st.Min.Y)*sw+x] = es.deckung(spalte[y-e.Min.Y])
		}
	}
	for y := st.Min.Y; y < st.Max.Y; y++ {
		schreibe(y, aus[(y-st.Min.Y)*sw:(y-st.Min.Y+1)*sw])
	}
}

// falte32 und falte64 wenden einen Durchgang auf z an, außerhalb 0: Kasten als laufende Summe (ohne Teilen) oder
// Faltung mit dem ganzzahligen Kern. falte32 trägt die waagerechten Durchgänge: höchstens 255 · 199 · 199 · 201 ≈ 2,03e9
// bei Weich 200 (47 % von 2³²); ab Weich 257 liefe es über — wer MaxSchattenWeich anhebt, rechnet waagerecht in uint64
// (TestEffektSchattenGroessteUnschaerfe hängt an der Grenze).
func falte32(z []uint32, p achsPass, puffer []uint32) {
	n := len(z)
	copy(puffer, z)
	if p.kern != nil {
		for i := range n {
			var v uint32
			for j := max(0, i-p.r); j <= min(n-1, i+p.r); j++ {
				v += puffer[j] * p.kern[j-i+p.r]
			}
			z[i] = v
		}
		return
	}
	var summe uint32
	for i := 0; i <= min(p.r, n-1); i++ {
		summe += puffer[i]
	}
	for i := range n {
		z[i] = summe
		if j := i + p.r + 1; j < n {
			summe += puffer[j]
		}
		if j := i - p.r; j >= 0 {
			summe -= puffer[j]
		}
	}
}

func falte64(z []uint64, p achsPass, puffer []uint64) {
	n := len(z)
	copy(puffer, z)
	if p.kern != nil {
		for i := range n {
			var v uint64
			for j := max(0, i-p.r); j <= min(n-1, i+p.r); j++ {
				v += puffer[j] * uint64(p.kern[j-i+p.r])
			}
			z[i] = v
		}
		return
	}
	var summe uint64
	for i := 0; i <= min(p.r, n-1); i++ {
		summe += puffer[i]
	}
	for i := range n {
		z[i] = summe
		if j := i + p.r + 1; j < n {
			summe += puffer[j]
		}
		if j := i - p.r; j >= 0 {
			summe -= puffer[j]
		}
	}
}

// Kacheln: höchstens kachelHoehe Zeilen und so viele Spalten, dass der Zwischenspeicher quer einer Kachel samt
// Reichweite rund kachelSpeicher Bytes hat; bis zu kachelKerne Kacheln zugleich. Variablen, damit Tests kleine Kacheln
// erzwingen.
var (
	kachelHoehe    = 1024
	kachelSpeicher = 8 << 20
	kachelKerne    = 8
	kachelMin      = 64 // kleinste Kachelbreite
)

// kacheln rechnet die Rechtecke rs in Kacheln auf bis zu kachelKerne Kernen; schreibe wird je Zeile einer Kachel
// aufgerufen, nebenläufig für verschiedene Kacheln (die Zeilenstücke überlappen sich nie). Eine Kachel, für die
// auslassen (nil: keine) wahr meldet, bleibt ungerechnet.
func (es effektSchatten) kacheln(rs []image.Rectangle, auslassen func(image.Rectangle) bool, form func(y, x0 int, zeile []uint8),
	schreibe func(y, x0 int, a []uint8)) {
	var ks []image.Rectangle
	breite := max(kachelMin, kachelSpeicher/4/(kachelHoehe+2*es.reich))
	for _, r := range rs {
		r = r.Intersect(es.ziel)
		for y := r.Min.Y; y < r.Max.Y; y += kachelHoehe {
			for x := r.Min.X; x < r.Max.X; x += breite {
				k := image.Rect(x, y, min(x+breite, r.Max.X), min(y+kachelHoehe, r.Max.Y))
				if auslassen == nil || !auslassen(k) {
					ks = append(ks, k)
				}
			}
		}
	}
	kerne := min(kachelKerne, runtime.GOMAXPROCS(0), len(ks))
	if kerne <= 1 {
		pu := &kachelPuffer{}
		for _, k := range ks {
			es.stueckIn(k, form, func(y int, a []uint8) { schreibe(y, k.Min.X, a) }, pu)
		}
		return
	}
	auftrag := make(chan image.Rectangle)
	var wg sync.WaitGroup
	for range kerne {
		wg.Add(1)
		go func() {
			defer wg.Done()
			pu := &kachelPuffer{}
			for k := range auftrag {
				es.stueckIn(k, form, func(y int, a []uint8) { schreibe(y, k.Min.X, a) }, pu)
			}
		}()
	}
	for _, k := range ks {
		auftrag <- k
	}
	close(auftrag)
	wg.Wait()
}

// ohne zerlegt r ohne das Rechteck loch in höchstens vier Rechtecke (oben, unten, links, rechts).
func ohne(r, loch image.Rectangle) []image.Rectangle {
	loch = loch.Intersect(r)
	if loch.Empty() {
		return []image.Rectangle{r}
	}
	var rs []image.Rectangle
	for _, t := range []image.Rectangle{
		image.Rect(r.Min.X, r.Min.Y, r.Max.X, loch.Min.Y),
		image.Rect(r.Min.X, loch.Max.Y, r.Max.X, r.Max.Y),
		image.Rect(r.Min.X, loch.Min.Y, loch.Min.X, loch.Max.Y),
		image.Rect(loch.Max.X, loch.Min.Y, r.Max.X, loch.Max.Y),
	} {
		if !t.Empty() {
			rs = append(rs, t)
		}
	}
	return rs
}

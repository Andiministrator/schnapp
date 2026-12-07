// SPDX-License-Identifier: GPL-3.0-or-later

package countdown

import (
	"bytes"
	"errors"
	"image"
	"image/draw"
	"image/png"
	"io"
	"math"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/Andiministrator/schnapp/internal/scroll"
	"github.com/Andiministrator/schnapp/internal/wlwire"
)

// Die Scroll-Anzeige erfüllt die Schnittstelle des Takts (internal/scroll).
var _ scroll.Anzeige = (*Anzeige)(nil)

// logischerBereich rechnet wie Lage: physisch → logisch, nach außen gerundet.
func logischerBereich(b image.Rectangle, s float64) image.Rectangle {
	return image.Rect(int(math.Floor(float64(b.Min.X)/s)), int(math.Floor(float64(b.Min.Y)/s)),
		int(math.Ceil(float64(b.Max.X)/s)), int(math.Ceil(float64(b.Max.Y)/s)))
}

// ADR-0073 Punkt 7: Die Plakette der Scroll-Aufnahme liegt nie im Bereich; Reihenfolge rechts, links, darunter, darüber,
// zuerst groß mit 16 dp Abstand, dann mit 2 dp, dann kleiner; ohne Platz die kleinste in der Ecke mit dem geringsten
// Überlapp, als überlappend gemeldet.
func TestLageScrollNieImBereich(t *testing.T) {
	aus := image.Pt(1920, 1080)
	for _, f := range []struct {
		name       string
		bereich    image.Rectangle
		skala      float64
		ausgang    image.Point
		soll       image.Rectangle
		ueberlappt bool
	}{
		{"klein mittig: rechts", image.Rect(900, 400, 1000, 480), 1, aus, image.Rect(1016, 368, 1160, 512), false},
		{"mittig groß: rechts", image.Rect(160, 90, 1760, 990), 1, aus, image.Rect(1776, 468, 1920, 612), false},
		{"links am Rand: rechts", image.Rect(0, 0, 1000, 1080), 1, aus, image.Rect(1016, 468, 1160, 612), false},
		{"rechts am Rand: links", image.Rect(920, 0, 1920, 1080), 1, aus, image.Rect(760, 468, 904, 612), false},
		{"nur oben Platz: darüber", image.Rect(0, 200, 1920, 1080), 1, aus, image.Rect(888, 40, 1032, 184), false},
		{"rechts 120 frei: mittlere Größe", image.Rect(0, 0, 1800, 1000), 1, aus, image.Rect(1816, 452, 1912, 548), false},
		{"unten 100 frei: mittlere, 2 dp Abstand", image.Rect(0, 0, 1920, 980), 1, aus, image.Rect(912, 982, 1008, 1078), false},
		{"unten 70 frei: kleinste", image.Rect(0, 0, 1920, 1010), 1, aus, image.Rect(928, 1012, 992, 1076), false},
		{"Skala 1,25", image.Rect(0, 0, 2000, 1440), 1.25, image.Pt(2048, 1152), image.Rect(1616, 504, 1760, 648), false},
		{"fast ganzer Monitor: Ecke unten rechts", image.Rect(0, 0, 1920, 1040), 1, aus, image.Rect(1856, 1016, 1920, 1080), true},
		{"ganzer Monitor", image.Rect(0, 0, 1920, 1080), 1, aus, image.Rect(1856, 1016, 1920, 1080), true},
		{"ohne Bereich", image.Rectangle{}, 1, aus, image.Rect(1856, 1016, 1920, 1080), true},
		{"Ecke mit dem geringsten Überlapp: oben links", image.Rect(20, 20, 1920, 1080), 1, aus, image.Rect(0, 0, 64, 64), true},
	} {
		l := LageScroll(f.bereich, f.skala, f.ausgang)
		if l.Plakette != f.soll || l.Ueberlappt != f.ueberlappt {
			t.Errorf("%s: %v überlappt %v, Soll %v überlappt %v", f.name, l.Plakette, l.Ueberlappt, f.soll, f.ueberlappt)
		}
		if !l.Plakette.In(image.Rectangle{Max: f.ausgang}) || l.Plakette.Dx() != l.Plakette.Dy() ||
			!slices.Contains(scrollSeiten, l.Plakette.Dx()) {
			t.Errorf("%s: Plakette %v nicht quadratisch im Ausgang", f.name, l.Plakette)
		}
		lb := logischerBereich(f.bereich, f.skala)
		if f.bereich.Empty() {
			lb = image.Rectangle{Max: f.ausgang}
		}
		if !l.Ueberlappt && l.Plakette.Overlaps(lb.Inset(-mindestAbstandDp)) {
			t.Errorf("%s: Plakette %v im Bereich %v", f.name, l.Plakette, lb)
		}
	}
}

// Ziffern ohne Grenze nach oben; der Countdown behält seine zwei Stellen.
func TestZiffernVon(t *testing.T) {
	for n, soll := range map[int][]int{0: {0}, 7: {7}, 32768: {3, 2, 7, 6, 8}, -5: {0}, 100: {1, 0, 0}} {
		if got := ziffernVon(n); !slices.Equal(got, soll) {
			t.Errorf("%d: %v, Soll %v", n, got, soll)
		}
	}
	if _, b := zahlZuege(123); b != 2*zifferBreite+zifferAbstand {
		t.Errorf("Countdown 123: Breite %v, Soll zwei Ziffern", b)
	}
}

// Die Zahl passt auch mit fünf Stellen in die kleinste Plakette; verschiedene Höhen ergeben verschiedene Bilder; der
// Pfeil ist orange.
func TestScrollPlakette(t *testing.T) {
	for _, seite := range []int{64, 144, 180} {
		img := ScrollPlakette(seite, 32768)
		r := image.Rectangle{}
		for y := 0; y < seite; y++ {
			for x := 0; x < seite; x++ {
				if img.RGBAAt(x, y).R > 0xc0 && img.RGBAAt(x, y).B > 0xc0 { // grau-100 (Ziffern)
					r = r.Union(image.Rect(x, y, x+1, y+1))
				}
			}
		}
		if r.Empty() || r.Min.X < seite/10 || r.Max.X > seite-seite/10 || r.Max.Y > seite*6/10 {
			t.Errorf("Seite %d: Ziffern in %v", seite, r)
		}
		if c := img.RGBAAt(seite/2, seite*7/10); c != orange500 {
			t.Errorf("Seite %d: Pfeil %v, Soll orange", seite, c)
		}
	}
	if bytes.Equal(ScrollPlakette(144, 1234).Pix, ScrollPlakette(144, 1235).Pix) {
		t.Error("1234 und 1235 gleich")
	}
}

// layerAlle liefert alle Layer-Flächen.
func (n *nachbau) layerAlle() []uint32 {
	n.mu.Lock()
	defer n.mu.Unlock()
	var ls []uint32
	for l := range n.layerZu {
		ls = append(ls, l)
	}
	return ls
}

// keymapGeschlossen wartet, bis kein Schreibende der Pipe mehr offen ist (der Client hat den Deskriptor geschlossen).
func keymapGeschlossen(t *testing.T, r *os.File) {
	t.Helper()
	if err := r.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Read(make([]byte, 1)); !errors.Is(err, io.EOF) {
		t.Errorf("Keymap-Deskriptor nicht geschlossen: %v", err)
	}
}

// ADR-0073 Punkt 7: eine Fläche (kein Rahmen), außerhalb des Bereichs, Tastatur exklusiv, get_keyboard am Sitz, die
// Keymap wird geschlossen (im Aufbau und danach); der Countdown fragt keine Tastatur an.
func TestZeigeScrollAufbau(t *testing.T) {
	n := starte(t, "")
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	n.mu.Lock()
	n.keymap = w
	n.mu.Unlock()
	a, err := ZeigeScroll(Ziel{Monitor: "DP-1", Bereich: image.Rect(0, 0, 2000, 1440)}, Optionen{})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	ls := n.layerAlle()
	if len(ls) != 1 {
		t.Fatalf("%d Flächen, Soll nur die Plakette", len(ls))
	}
	n.mu.Lock()
	p := ls[0]
	if n.margin[p] != [4]int32{504, 0, 0, 1616} || n.groesse[p] != [2]uint32{PlaketteDp, PlaketteDp} {
		t.Errorf("Plakette an %v, Größe %v", n.margin[p], n.groesse[p])
	}
	if n.tastatur[p] != 1 || n.exklusiv[p] != -1 {
		t.Errorf("Tastatur %d (Soll 1 exklusiv), Exklusiv %d", n.tastatur[p], n.exklusiv[p])
	}
	if n.eingabe[n.layerZu[p]] {
		t.Error("Plakette mit leerer Eingaberegion (nicht klickbar)")
	}
	kb, ps := n.tastaturID, n.layerZu[p]
	n.mu.Unlock()
	if kb == 0 || a.tastatur != kb {
		t.Errorf("get_keyboard %d, Client %d", kb, a.tastatur)
	}
	if g := n.zuletzt(ps); g != [2]uint32{180, 180} {
		t.Errorf("Puffer %v, Soll 180×180", g)
	}
	if a.Ueberlappt() {
		t.Error("überlappt")
	}
	keymapGeschlossen(t, r)

	// Eine neue Keymap im Lauf (Tastaturbelegung gewechselt): die Lese-Goroutine schließt sie.
	r2, w2, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r2.Close()
	n.mu.Lock()
	n.s.Sende(kb, 0, new(wlwire.Nachricht).U32(1).FD(int(w2.Fd())).U32(4))
	n.mu.Unlock()
	w2.Close()
	keymapGeschlossen(t, r2)
	if bisBeendet(t, a, 20*time.Millisecond) {
		t.Error("Keymap beendet")
	}

	n = starte(t, "")
	b, err := Zeige(Ziel{Monitor: "DP-1", Bereich: image.Rect(1000, 500, 1500, 900)}, 1, Optionen{})
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	n.mu.Lock()
	ohne := n.tastaturID
	n.mu.Unlock()
	if ohne != 0 || b.tastatur != 0 {
		t.Errorf("Countdown fragt die Tastatur an (%d)", ohne)
	}
}

// bisBeendet ruft Beendet bis zur Frist; jeder Aufruf muss sofort zurückkehren.
func bisBeendet(t *testing.T, a *Anzeige, d time.Duration) bool {
	t.Helper()
	ende := time.Now().Add(d)
	for time.Now().Before(ende) {
		fertig := make(chan bool, 1)
		go func() { fertig <- a.Beendet() }()
		select {
		case b := <-fertig:
			if b {
				return true
			}
		case <-time.After(time.Second):
			t.Fatal("Beendet blockiert")
		}
		time.Sleep(5 * time.Millisecond)
	}
	return false
}

// ADR-0073 Punkt 5: Esc gedrückt beendet (losgelassen nicht, eine andere Taste nicht), ebenso ein Klick auf die
// Plakette; danach bleibt Beendet true. Beendet blockiert nicht.
func TestScrollBeendet(t *testing.T) {
	n := starte(t, "")
	a, err := ZeigeScroll(Ziel{Monitor: "HDMI-1", Bereich: image.Rect(100, 100, 700, 500)}, Optionen{})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	taste := func(code, zustand uint32) {
		n.mu.Lock()
		n.s.Sende(n.tastaturID, evKeyboardKey, new(wlwire.Nachricht).U32(5).U32(0).U32(code).U32(zustand))
		n.mu.Unlock()
	}
	if bisBeendet(t, a, 50*time.Millisecond) {
		t.Fatal("ohne Eingabe beendet")
	}
	taste(1, 0)  // Esc losgelassen
	taste(28, 1) // Enter gedrückt
	taste(57, 1) // Leertaste
	if bisBeendet(t, a, 200*time.Millisecond) {
		t.Fatal("andere Taste oder losgelassenes Esc beendet")
	}
	taste(1, 1)
	if !bisBeendet(t, a, 2*time.Second) {
		t.Fatal("Esc beendet nicht")
	}
	for range 3 {
		if !a.Beendet() {
			t.Fatal("Beendet nicht dauerhaft")
		}
	}

	n = starte(t, "")
	b, err := ZeigeScroll(Ziel{Monitor: "HDMI-1", Bereich: image.Rect(100, 100, 700, 500)}, Optionen{})
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	ps := plaketteVon2(n)
	n.mu.Lock()
	n.s.Sende(n.zeiger, evPointerEnter, new(wlwire.Nachricht).U32(1).U32(ps).U32(0).U32(0))
	n.s.Sende(n.zeiger, evPointerButton, new(wlwire.Nachricht).U32(2).U32(0).U32(0x110).U32(tasteGedrueckt))
	n.mu.Unlock()
	if !bisBeendet(t, b, 2*time.Second) {
		t.Fatal("Klick beendet nicht")
	}
}

// plaketteVon2 ist die wl_surface der einzigen Layer-Fläche (Scroll-Anzeige; die Größe hängt von der Lage ab).
func plaketteVon2(n *nachbau) uint32 {
	ls := n.layerAlle()
	n.mu.Lock()
	defer n.mu.Unlock()
	if len(ls) != 1 {
		n.t.Fatalf("%d Flächen", len(ls))
	}
	return n.layerZu[ls[0]]
}

// inhalt ist der Inhalt des Puffers i im gemeinsamen Speicher.
func inhalt(a *Anzeige, i int) []byte {
	g := a.seite * a.seite * 4
	return a.plakette.speicher[a.puffer[i].offset : a.puffer[i].offset+g]
}

func sollInhalt(seite, px int) []byte {
	b := make([]byte, seite*seite*4)
	inShm(b, ScrollPlakette(seite, px))
	return b
}

// zuletztID ist der zuletzt an die Fläche gehängte Puffer.
func (n *nachbau) zuletztID(surf uint32) uint32 {
	n.mu.Lock()
	defer n.mu.Unlock()
	p := n.angehaengt[surf]
	if len(p) == 0 {
		return 0
	}
	return p[len(p)-1]
}

// Hoehe zeichnet die neue Zahl; ist kein Puffer frei, holt Beendet das Bild nach, sobald einer frei wird.
func TestScrollHoehe(t *testing.T) {
	n := starte(t, "") // gibt Puffer nicht von selbst frei
	a, err := ZeigeScroll(Ziel{Monitor: "HDMI-1", Bereich: image.Rect(100, 100, 700, 500)}, Optionen{})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	ps := plaketteVon2(n)
	if !bytes.Equal(inhalt(a, 0), sollInhalt(a.seite, 0)) {
		t.Error("erstes Bild nicht 0")
	}
	a.Hoehe(1234)
	if !bytes.Equal(inhalt(a, 1), sollInhalt(a.seite, 1234)) {
		t.Error("Hoehe zeichnet 1234 nicht")
	}
	time.Sleep(50 * time.Millisecond)
	if id := n.zuletztID(ps); id != a.puffer[1].id {
		t.Errorf("zuletzt Puffer %d, Soll %d", id, a.puffer[1].id)
	}
	a.Hoehe(32768) // beide Puffer beim Compositor: wartet
	time.Sleep(50 * time.Millisecond)
	if id := n.zuletztID(ps); id != a.puffer[1].id {
		t.Errorf("ohne freien Puffer gezeichnet (%d)", id)
	}
	n.mu.Lock()
	n.s.Sende(a.puffer[0].id, evBufferRelease, nil)
	n.mu.Unlock()
	ende := time.Now().Add(2 * time.Second)
	for n.zuletztID(ps) != a.puffer[0].id {
		if time.Now().After(ende) {
			t.Fatal("Bild nach der Freigabe nicht nachgeholt")
		}
		a.Beendet()
		time.Sleep(5 * time.Millisecond)
	}
	if !bytes.Equal(inhalt(a, 0), sollInhalt(a.seite, 32768)) {
		t.Error("nachgeholtes Bild nicht 32768")
	}
}

// Überlappt die Plakette (ganzer Monitor), meldet die Anzeige es; Verbirg macht sie durchsichtig und nicht klickbar,
// Hoehe zeichnet dann nicht, Zeig stellt Eingaberegion und Bild wieder her (auch ohne freien Puffer), die neue Höhe
// folgt nach der Freigabe.
func TestScrollVerbirgZeig(t *testing.T) {
	n := starte(t, "")
	a, err := ZeigeScroll(Ziel{Monitor: "HDMI-1", Bereich: image.Rect(0, 0, 1920, 1080)}, Optionen{})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	ps := plaketteVon2(n)
	if !a.Ueberlappt() || a.seite != KleinsteDp {
		t.Fatalf("überlappt %v, Seite %d", a.Ueberlappt(), a.seite)
	}
	a.Hoehe(100) // Puffer 1; beide jetzt beim Compositor
	a.Verbirg()
	if g := n.zuletzt(ps); g != [2]uint32{1, 1} {
		t.Fatalf("nach Verbirg %v", g)
	}
	n.mu.Lock()
	leer := n.region[ps]
	vorher := len(n.angehaengt[ps])
	n.mu.Unlock()
	if leer == 0 {
		t.Error("nach Verbirg noch klickbar")
	}
	a.Hoehe(500)
	a.Beendet()
	n.mu.Lock()
	nachher := len(n.angehaengt[ps])
	n.mu.Unlock()
	if nachher != vorher {
		t.Error("Hoehe zeichnet auf die verborgene Plakette")
	}
	a.Zeig()
	time.Sleep(50 * time.Millisecond)
	n.mu.Lock()
	region := n.region[ps]
	n.mu.Unlock()
	if region != 0 {
		t.Error("nach Zeig nicht klickbar")
	}
	if id := n.zuletztID(ps); id != a.puffer[1].id {
		t.Errorf("nach Zeig Puffer %d, Soll das letzte Bild %d", id, a.puffer[1].id)
	}
	n.mu.Lock()
	n.s.Sende(a.puffer[0].id, evBufferRelease, nil)
	n.mu.Unlock()
	ende := time.Now().Add(2 * time.Second)
	for n.zuletztID(ps) != a.puffer[0].id {
		if time.Now().After(ende) {
			t.Fatal("neue Höhe nach Zeig nicht nachgeholt")
		}
		a.Beendet()
		time.Sleep(5 * time.Millisecond)
	}
	if !bytes.Equal(inhalt(a, 0), sollInhalt(a.seite, 500)) {
		t.Error("nach Zeig nicht 500")
	}
}

// Ohne Viewporter (ganzzahlige Pufferskala 2 auf DP-1): Zeig stellt die Skala wieder her, die Verbirg für den
// 1×1-Puffer auf 1 setzte; mit freiem Puffer zeichnet Zeig sofort neu.
func TestScrollZeigOhneViewporter(t *testing.T) {
	n := starte(t, "wp_viewporter")
	n.mu.Lock()
	n.freigeben = true
	n.mu.Unlock()
	a, err := ZeigeScroll(Ziel{Monitor: "DP-1", Bereich: image.Rect(0, 0, 2560, 1440)}, Optionen{})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	ps := plaketteVon2(n)
	if a.ganzzahlig != 2 || a.seite != 2*KleinsteDp {
		t.Fatalf("Skala %d, Seite %d", a.ganzzahlig, a.seite)
	}
	a.Verbirg()
	n.mu.Lock()
	s := n.skala[ps]
	n.mu.Unlock()
	if s != 1 {
		t.Fatalf("Skala nach Verbirg %d", s)
	}
	for !a.pufferFrei() { // die Freigabe des Nachbaus abholen
		a.Beendet()
		time.Sleep(5 * time.Millisecond)
	}
	a.Hoehe(777)
	time.Sleep(50 * time.Millisecond)
	if g := n.zuletzt(ps); g != [2]uint32{1, 1} {
		t.Errorf("Hoehe zeichnet auf die verborgene Plakette (%v), obwohl ein Puffer frei ist", g)
	}
	a.Zeig()
	time.Sleep(50 * time.Millisecond)
	n.mu.Lock()
	s = n.skala[ps]
	n.mu.Unlock()
	if s != 2 {
		t.Errorf("Skala nach Zeig %d, Soll 2", s)
	}
	if g := n.zuletzt(ps); g != [2]uint32{2 * KleinsteDp, 2 * KleinsteDp} {
		t.Errorf("nach Zeig %v", g)
	}
	if !bytes.Equal(inhalt(a, a.letzter), sollInhalt(a.seite, 777)) {
		t.Error("nach Zeig nicht 777")
	}
}

// ADR-0073 Nachtrag 6: Rollt der Nutzer selbst, zeigt die Plakette eine Maus statt des Pfeils — dieselben Ziffern,
// unten anders, in orange; die Anzeige mit Optionen.Selbst zeichnet diese Fassung.
func TestScrollPlaketteSelbst(t *testing.T) {
	for _, seite := range []int{64, 144} {
		p, s := ScrollPlakette(seite, 1234), ScrollPlaketteSelbst(seite, 1234)
		oben := seite * 4 * seite * 55 / 100 // bis 55 % der Höhe: Grund und Ziffern
		if !bytes.Equal(p.Pix[:oben], s.Pix[:oben]) {
			t.Errorf("Seite %d: Ziffern unterscheiden sich", seite)
		}
		if bytes.Equal(p.Pix, s.Pix) {
			t.Errorf("Seite %d: Maus gleich Pfeil", seite)
		}
		orange := 0
		for y := seite * 55 / 100; y < seite; y++ {
			for x := 0; x < seite; x++ {
				if s.RGBAAt(x, y) == orange500 {
					orange++
				}
			}
		}
		if orange == 0 {
			t.Errorf("Seite %d: Maus nicht orange", seite)
		}
	}
	if d := os.Getenv("SCHNAPP_PLAKETTE_PNG"); d != "" { // Sichtprobe: beide Fassungen nebeneinander
		bild := image.NewRGBA(image.Rect(0, 0, 2*144, 144))
		draw.Draw(bild, image.Rect(0, 0, 144, 144), ScrollPlakette(144, 4321), image.Point{}, draw.Src)
		draw.Draw(bild, image.Rect(144, 0, 288, 144), ScrollPlaketteSelbst(144, 4321), image.Point{}, draw.Src)
		f, err := os.Create(d)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, bild); err != nil {
			t.Fatal(err)
		}
	}
	a := &Anzeige{seite: 64, selbst: true}
	if !bytes.Equal(a.scrollBild(7).Pix, ScrollPlaketteSelbst(64, 7).Pix) {
		t.Error("Anzeige mit Selbst zeichnet den Pfeil")
	}
	a.selbst = false
	if !bytes.Equal(a.scrollBild(7).Pix, ScrollPlakette(64, 7).Pix) {
		t.Error("Anzeige ohne Selbst zeichnet die Maus")
	}
}

// Kritik K-3 (KM3): ZeigeScroll mit Optionen.Selbst zeichnet schon das erste Bild und jede Höhe in der Maus-Fassung.
func TestScrollSelbstOption(t *testing.T) {
	starte(t, "")
	a, err := ZeigeScroll(Ziel{Monitor: "HDMI-1", Bereich: image.Rect(100, 100, 700, 500)}, Optionen{Selbst: true})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	g := a.seite * a.seite * 4
	soll := make([]byte, g)
	inShm(soll, ScrollPlaketteSelbst(a.seite, 0))
	if !bytes.Equal(inhalt(a, 0), soll) {
		t.Error("erstes Bild nicht die Maus-Fassung")
	}
	a.Hoehe(77)
	inShm(soll, ScrollPlaketteSelbst(a.seite, 77))
	if !bytes.Equal(inhalt(a, 1), soll) {
		t.Error("Hoehe zeichnet nicht die Maus-Fassung")
	}
}

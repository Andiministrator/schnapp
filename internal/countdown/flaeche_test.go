// SPDX-License-Identifier: GPL-3.0-or-later

package countdown

import (
	"errors"
	"image"
	"math"
	"net"
	"os"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/Andiministrator/schnapp/internal/wlwire"
)

// nachbau ist ein nachgebauter Compositor: Globale, Ausgänge mit Modus, Namen und logischer Größe, Layer-Flächen mit
// Konfiguration, Rückrufe und ein Zeiger. Er merkt sich, was der Client verlangt.
type nachbau struct {
	t          *testing.T
	s          *wlwire.Verbindung
	ohne       string // Schnittstelle, die er nicht anbietet
	ohneZeiger bool   // Sitz ohne Zeiger (capabilities)
	freigeben  bool   // gibt den vorigen Puffer frei, sobald ein neuer an der Fläche hängt (wie KWin)
	mu         sync.Mutex
	gebunden   map[uint32]string // Objekt -> Schnittstelle bzw. Name des Ausgangs ("wl_output DP-1")
	layerZu    map[uint32]uint32 // Layer-Fläche -> wl_surface
	ausgangVon map[uint32]uint32 // Layer-Fläche -> gebundener Ausgang
	margin     map[uint32][4]int32
	groesse    map[uint32][2]uint32
	tastatur   map[uint32]uint32
	exklusiv   map[uint32]int32
	eingabe    map[uint32]bool // wl_surface mit gesetzter Eingaberegion
	angehaengt map[uint32][]uint32
	puffer     map[uint32][2]uint32 // Puffer -> Breite, Höhe
	frames     map[uint32][]uint32
	zeiger     uint32
	konfig     map[uint32]bool
	formGeraet uint32            // wp_cursor_shape_device_v1, den der Client angelegt hat
	formZeiger uint32            // wl_pointer, für den er ihn anlegte
	formen     [][2]uint32       // set_shape: Serial, Form
	tastaturID uint32            // wl_keyboard, den der Client angelegt hat (nur Scroll-Anzeige)
	keymap     *os.File          // schickt ihn als Keymap nach get_keyboard (beim nächsten Rundlauf)
	region     map[uint32]uint32 // wl_surface -> zuletzt gesetzte Eingaberegion (0: null, ganze Fläche)
	skala      map[uint32]uint32 // wl_surface -> zuletzt gesetzte Pufferskala
}

type ausgangDef struct {
	name             string
	b, h, logB, logH uint32
}

var ausgaenge = []ausgangDef{{"HDMI-1", 1920, 1080, 1920, 1080}, {"DP-1", 2560, 1440, 2048, 1152}}

func paar(t *testing.T) (client, server *wlwire.Verbindung) {
	t.Helper()
	fds, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM|syscall.SOCK_CLOEXEC, 0)
	if err != nil {
		t.Fatal(err)
	}
	ende := func(fd int) *net.UnixConn {
		f := os.NewFile(uintptr(fd), "paar")
		defer f.Close()
		c, err := net.FileConn(f)
		if err != nil {
			t.Fatal(err)
		}
		return c.(*net.UnixConn)
	}
	return wlwire.Neue(ende(fds[0])), wlwire.Neue(ende(fds[1]))
}

// starte setzt verbinde auf einen neuen Nachbau.
func starte(t *testing.T, ohne string) *nachbau {
	t.Helper()
	c, s := paar(t)
	n := &nachbau{t: t, s: s, ohne: ohne, gebunden: map[uint32]string{}, layerZu: map[uint32]uint32{},
		ausgangVon: map[uint32]uint32{}, margin: map[uint32][4]int32{}, groesse: map[uint32][2]uint32{},
		tastatur: map[uint32]uint32{}, exklusiv: map[uint32]int32{}, eingabe: map[uint32]bool{},
		angehaengt: map[uint32][]uint32{}, puffer: map[uint32][2]uint32{}, frames: map[uint32][]uint32{},
		konfig: map[uint32]bool{}, region: map[uint32]uint32{}, skala: map[uint32]uint32{}}
	alt := verbinde
	verbinde = func() (*wlwire.Verbindung, error) { return c, nil }
	fertig := make(chan struct{})
	// Erst die Lese-Goroutine beenden (Lese- und Schreibfrist sofort, die Verbindung ist dafür nebenläufig sicher), dann schließen:
	// Close liest die Liste der empfangenen Deskriptoren, die lauf über NimmFD schreibt (Wettlauf unter -race in der
	// CI, TestScrollSelbstOption, 07.12.2026).
	t.Cleanup(func() {
		verbinde = alt
		_ = s.SetReadDeadline(time.Now())
		_ = s.SetWriteDeadline(time.Now()) // auch ein blockiertes Sende löst sich (Kritik A-4)
		<-fertig
		s.Close()
	})
	go func() { defer close(fertig); n.lauf() }()
	return n
}

func (n *nachbau) lauf() {
	var registry uint32
	var offen []func()
	msg := func() *wlwire.Nachricht { return new(wlwire.Nachricht) }
	for {
		e, err := n.s.Lies()
		if err != nil {
			return
		}
		l := wlwire.Leser{B: e.Args}
		n.mu.Lock()
		art := n.gebunden[e.Obj]
		switch {
		case e.Obj == wlwire.IDDisplay && e.Op == wlwire.OpDisplaySync:
			cb := l.U32()
			for _, f := range offen {
				f()
			}
			offen = nil
			n.s.Sende(cb, wlwire.EvCallbackDone, msg().U32(0))
		case e.Obj == wlwire.IDDisplay && e.Op == wlwire.OpDisplayGetRegistry:
			registry = l.U32()
			for i, g := range []string{"wl_compositor", "wl_shm", "wl_seat", "zwlr_layer_shell_v1", "zxdg_output_manager_v1", "wp_viewporter", "wp_cursor_shape_manager_v1"} {
				if g != n.ohne {
					n.s.Sende(registry, wlwire.EvRegistryGlobal, msg().U32(uint32(i+1)).Str(g).U32(4))
				}
			}
			for i := range ausgaenge {
				n.s.Sende(registry, wlwire.EvRegistryGlobal, msg().U32(uint32(10+i)).Str("wl_output").U32(4))
			}
		case e.Obj == registry && e.Op == wlwire.OpRegistryBind:
			name, schnitt, _, id := l.U32(), l.Str(), l.U32(), l.U32()
			n.gebunden[id] = schnitt
			if schnitt == "wl_seat" && !n.ohneZeiger {
				offen = append(offen, func() { n.s.Sende(id, evSeatFaehigkeiten, msg().U32(seatZeiger|2)) })
			}
			if schnitt == "wl_output" {
				a := ausgaenge[name-10]
				n.gebunden[id] = "wl_output " + a.name
				offen = append(offen, func() {
					n.s.Sende(id, evOutputMode, msg().U32(modusAktuell).U32(a.b).U32(a.h).U32(60000))
					n.s.Sende(id, evOutputName, msg().Str(a.name))
				})
			}
		case art == "zxdg_output_manager_v1" && e.Op == opXdgManagerGetXdgOutput:
			xdg, out := l.U32(), l.U32()
			var a ausgangDef
			for _, d := range ausgaenge {
				if n.gebunden[out] == "wl_output "+d.name {
					a = d
				}
			}
			offen = append(offen, func() { n.s.Sende(xdg, evXdgLogicalSize, msg().U32(a.logB).U32(a.logH)) })
		case art == "wl_compositor" && e.Op == opCompositorCreateSurface:
			n.gebunden[l.U32()] = "wl_surface"
		case art == "wl_compositor" && e.Op == opCompositorCreateRegion:
			n.gebunden[l.U32()] = "wl_region"
		case art == "zwlr_layer_shell_v1" && e.Op == opLayerShellGetSurface:
			ls, surf, out := l.U32(), l.U32(), l.U32()
			n.gebunden[ls] = "layer"
			n.layerZu[ls] = surf
			n.ausgangVon[ls] = out
		case art == "layer" && e.Op == opLayerSurfaceSetSize:
			n.groesse[e.Obj] = [2]uint32{l.U32(), l.U32()}
		case art == "layer" && e.Op == opLayerSurfaceSetMargin:
			n.margin[e.Obj] = [4]int32{int32(l.U32()), int32(l.U32()), int32(l.U32()), int32(l.U32())}
		case art == "layer" && e.Op == opLayerSurfaceSetTastatur:
			n.tastatur[e.Obj] = l.U32()
		case art == "layer" && e.Op == opLayerSurfaceSetExklusiv:
			n.exklusiv[e.Obj] = int32(l.U32())
		case art == "wl_surface" && e.Op == opSurfaceSetInputRegion:
			n.eingabe[e.Obj] = true
			n.region[e.Obj] = l.U32()
		case art == "wl_surface" && e.Op == opSurfaceAttach:
			if alt := n.angehaengt[e.Obj]; n.freigeben && len(alt) > 0 {
				n.s.Sende(alt[len(alt)-1], evBufferRelease, nil)
			}
			n.angehaengt[e.Obj] = append(n.angehaengt[e.Obj], l.U32())
		case art == "wl_surface" && e.Op == opSurfaceSetBufferScale:
			n.skala[e.Obj] = l.U32()
		case art == "wl_surface" && e.Op == opSurfaceFrame:
			n.frames[e.Obj] = append(n.frames[e.Obj], l.U32())
		case art == "wl_surface" && e.Op == opSurfaceCommit:
			for ls, surf := range n.layerZu {
				if surf == e.Obj && !n.konfig[ls] {
					n.konfig[ls] = true
					g := n.groesse[ls]
					n.s.Sende(ls, evLayerSurfaceConfigure, msg().U32(7).U32(g[0]).U32(g[1]))
				}
			}
			for _, cb := range n.frames[e.Obj] {
				n.s.Sende(cb, wlwire.EvCallbackDone, msg().U32(1))
			}
			n.frames[e.Obj] = nil
		case art == "wl_shm" && e.Op == opShmCreatePool:
			n.gebunden[l.U32()] = "pool"
			if fd, err := n.s.NimmFD(); err == nil {
				syscall.Close(fd)
			}
		case art == "pool" && e.Op == opPoolCreateBuffer:
			id, _, b, h := l.U32(), l.U32(), l.U32(), l.U32()
			n.gebunden[id] = "wl_buffer"
			n.puffer[id] = [2]uint32{b, h}
		case art == "wl_seat" && e.Op == opSeatGetPointer:
			n.zeiger = l.U32()
		case art == "wl_seat" && e.Op == 1: // get_keyboard (Literal: prüft die Konstante)
			n.tastaturID = l.U32()
			if km, id := n.keymap, n.tastaturID; km != nil {
				offen = append(offen, func() {
					n.s.Sende(id, 0, msg().U32(1).FD(int(km.Fd())).U32(4)) // keymap: xkb_v1, fd, Größe
					km.Close()
				})
			}
		case art == "wp_cursor_shape_manager_v1" && e.Op == 1: // get_pointer (Literal: prüft die Konstante, F-1536)
			n.formGeraet, n.formZeiger = l.U32(), l.U32()
			n.gebunden[n.formGeraet] = "wp_cursor_shape_device_v1"
		case art == "wp_cursor_shape_device_v1" && e.Op == 1: // set_shape
			n.formen = append(n.formen, [2]uint32{l.U32(), l.U32()})
		}
		n.mu.Unlock()
	}
}

// layer liefert die Layer-Fläche mit der Größe g (Plakette: 144×144).
func (n *nachbau) layer(g [2]uint32) uint32 {
	n.mu.Lock()
	defer n.mu.Unlock()
	for ls, gg := range n.groesse {
		if gg == g {
			return ls
		}
	}
	return 0
}

// zuletzt ist der zuletzt an die Fläche gehängte Puffer samt Größe.
func (n *nachbau) zuletzt(surf uint32) [2]uint32 {
	n.mu.Lock()
	defer n.mu.Unlock()
	p := n.angehaengt[surf]
	if len(p) == 0 {
		return [2]uint32{}
	}
	return n.puffer[p[len(p)-1]]
}

// ADR-0042 Nachtrag 3 Punkt 2: Plakette in der Mitte des Bereichs auf dem richtigen Ausgang, Rahmen außen herum mit
// leerer Eingaberegion, beide ohne Tastaturfokus und mit Exklusivzone −1; Puffer in physischen Pixeln (1,25).
func TestZeigeAufbau(t *testing.T) {
	n := starte(t, "")
	a, err := Zeige(Ziel{Monitor: "DP-1", Bereich: image.Rect(1000, 500, 1500, 900)}, 5, Optionen{})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	p := n.layer([2]uint32{PlaketteDp, PlaketteDp})
	r := n.layer([2]uint32{2048, 1152}) // Rahmen-Fläche deckt den ganzen Ausgang (ADR-0042 Nachtrag 6)
	if p == 0 || r == 0 {
		t.Fatalf("Flächen fehlen: %v", n.groesse)
	}
	n.mu.Lock()
	if got := n.margin[p]; got != [4]int32{488, 0, 0, 928} {
		t.Errorf("Plakette an %v", got)
	}
	if got := n.margin[r]; got != [4]int32{0, 0, 0, 0} {
		t.Errorf("Rahmen an %v", got)
	}
	for _, ls := range []uint32{p, r} {
		if n.gebunden[n.ausgangVon[ls]] != "wl_output DP-1" {
			t.Errorf("Ausgang %q", n.gebunden[n.ausgangVon[ls]])
		}
		if n.tastatur[ls] != 0 || n.exklusiv[ls] != -1 {
			t.Errorf("Tastatur %d, Exklusiv %d", n.tastatur[ls], n.exklusiv[ls])
		}
	}
	if n.eingabe[n.layerZu[p]] || !n.eingabe[n.layerZu[r]] {
		t.Errorf("Eingaberegion Plakette %v, Rahmen %v (Soll: nur Rahmen leer)", n.eingabe[n.layerZu[p]], n.eingabe[n.layerZu[r]])
	}
	ps, rs := n.layerZu[p], n.layerZu[r]
	n.mu.Unlock()
	if g := n.zuletzt(ps); g != [2]uint32{180, 180} {
		t.Errorf("Puffer der Plakette %v, Soll 180×180", g)
	}
	if g := n.zuletzt(rs); g != [2]uint32{2560, 1440} {
		t.Errorf("Puffer des Rahmens %v", g)
	}
}

// ADR-0042 Nachtrag 3 Punkte 3 und 4: Ein Klick auf die Plakette bricht ab; vorher werden beide Flächen durchsichtig
// (1×1). Ohne Klick endet der Lauf nach sek Sekunden, ebenfalls durchsichtig.
func TestLaufeKlickUndEnde(t *testing.T) {
	n := starte(t, "")
	a, err := Zeige(Ziel{Monitor: "DP-1", Bereich: image.Rect(0, 0, 400, 300)}, 3, Optionen{})
	if err != nil {
		t.Fatal(err)
	}
	pl := n.layer([2]uint32{PlaketteDp, PlaketteDp})
	n.mu.Lock()
	ps := n.layerZu[pl]
	n.mu.Unlock()
	go func() {
		time.Sleep(150 * time.Millisecond)
		n.mu.Lock()
		z := n.zeiger
		n.s.Sende(z, evPointerEnter, new(wlwire.Nachricht).U32(1).U32(ps).U32(0).U32(0))
		n.s.Sende(z, evPointerButton, new(wlwire.Nachricht).U32(2).U32(0).U32(0x110).U32(tasteGedrueckt))
		n.mu.Unlock()
	}()
	start := time.Now()
	if !a.Laufe(3) {
		t.Error("Klick bricht nicht ab")
	}
	if d := time.Since(start); d > 2*time.Second {
		t.Errorf("Abbruch erst nach %v", d)
	}
	n.mu.Lock()
	for ls, surf := range n.layerZu {
		p := n.angehaengt[surf]
		if g := n.puffer[p[len(p)-1]]; g != [2]uint32{1, 1} {
			t.Errorf("Fläche %d zuletzt %v, Soll durchsichtig 1×1", ls, g)
		}
	}
	n.mu.Unlock()
	a.Close()

	// Ohne Klick: rund eine Sekunde, am Ende durchsichtig; Klicks auf den Rahmen zählen nicht.
	n = starte(t, "")
	a, err = Zeige(Ziel{Monitor: "HDMI-1"}, 1, Optionen{Reduziert: true})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	n.mu.Lock()
	flaechen := len(n.layerZu)
	var surfs []uint32
	for _, s := range n.layerZu {
		surfs = append(surfs, s)
	}
	n.mu.Unlock()
	if flaechen != 1 {
		t.Errorf("ohne Bereich %d Flächen, Soll nur die Plakette", flaechen)
	}
	start = time.Now()
	if a.Laufe(1) {
		t.Error("ohne Klick abgebrochen")
	}
	if d := time.Since(start); d < time.Second || d > 2*time.Second {
		t.Errorf("Lauf %v", d)
	}
	for _, surf := range surfs {
		if g := n.zuletzt(surf); g != [2]uint32{1, 1} {
			t.Errorf("am Ende %v", g)
		}
	}
}

// ADR-0042 Nachtrag 3 Punkt 5: Fehlt eine Schnittstelle oder der Ausgang, liefert Zeige einen Fehler (der Aufrufer
// zählt dann über die Benachrichtigung herunter).
func TestZeigeFehler(t *testing.T) {
	starte(t, "zwlr_layer_shell_v1")
	if _, err := Zeige(Ziel{Monitor: "DP-1"}, 3, Optionen{}); !errors.Is(err, ErrFehlt) {
		t.Errorf("ohne Layer-Shell: %v", err)
	}
	starte(t, "")
	if _, err := Zeige(Ziel{Monitor: "eDP-9"}, 3, Optionen{}); !errors.Is(err, ErrKeinAusgang) {
		t.Errorf("fremder Monitor: %v", err)
	}
}

// Lage: Plakette an den Ausgang geklemmt, Rahmen am Rand innen, ganzer Monitor ohne Rahmen.
func TestLage(t *testing.T) {
	aus := image.Pt(1920, 1080)
	l := Lage(image.Rect(0, 0, 100, 80), 1, aus)
	if l.Plakette != image.Rect(0, 98, 144, 242) { // kleiner Bereich: darunter, an den Rand geklemmt (F-1520)
		t.Errorf("Plakette in der Ecke %v", l.Plakette)
	}
	if l.Rahmen != image.Rect(0, 0, 1920, 1080) || l.Linie != image.Rect(0, 0, 102, 82) {
		t.Errorf("Rahmen am Rand %v, Linie %v", l.Rahmen, l.Linie)
	}
	l = Lage(image.Rect(1880, 1000, 1920, 1080), 1, aus)
	if l.Plakette != image.Rect(1776, 838, 1920, 982) { // unten kein Platz: darüber
		t.Errorf("Plakette unten rechts %v", l.Plakette)
	}
	if l.Linie != image.Rect(1878, 998, 1920, 1080) {
		t.Errorf("Linie unten rechts %v", l.Linie)
	}
	// Skala 1,25: Linie in logischen Pixeln um den Bereich, Fläche über dem ganzen Ausgang.
	l = Lage(image.Rect(1000, 500, 1500, 900), 1.25, image.Pt(2048, 1152))
	if l.Rahmen != image.Rect(0, 0, 2048, 1152) || l.Linie != image.Rect(798, 398, 1202, 722) {
		t.Errorf("Skala 1,25: Rahmen %v, Linie %v", l.Rahmen, l.Linie)
	}
	l = Lage(image.Rect(0, 0, 1920, 1080), 1, aus)
	if !l.Rahmen.Empty() || l.Plakette != image.Rect(888, 468, 1032, 612) {
		t.Errorf("ganzer Monitor %+v", l)
	}
	l = Lage(image.Rectangle{}, 1.5, aus)
	if !l.Rahmen.Empty() || l.Plakette.Min != image.Pt(888, 468) {
		t.Errorf("ohne Bereich %+v", l)
	}
}

// StandZu: Ring gleitet, die erste Zahl steht sofort, eine neue wächst 200 ms; reduziert springt der Ring je Sekunde.
func TestStandZu(t *testing.T) {
	s := StandZu(2500*time.Millisecond, 5*time.Second, 100*time.Millisecond, 3, false)
	if s.Rest != 0.5 || s.Auftritt != 0.5 || s.Zahl != 3 {
		t.Errorf("gleitend %+v", s)
	}
	if s := StandZu(5*time.Second, 5*time.Second, 0, 5, false); s.Auftritt != 1 {
		t.Errorf("erste Zahl %+v", s)
	}
	if s := StandZu(2500*time.Millisecond, 5*time.Second, 0, 3, true); s.Rest != 0.6 || s.Auftritt != 1 {
		t.Errorf("reduziert %+v", s)
	}
}

func TestReduziertIn(t *testing.T) {
	for text, soll := range map[string]bool{
		"[KDE]\nAnimationDurationFactor=0\n":            true,
		"[KDE]\nAnimationDurationFactor=0.5\n":          false,
		"[General]\nAnimationDurationFactor=0\n[KDE]\n": false,
		"[KDE]\nSingleClick=false\n":                    false,
		"":                                              false,
	} {
		if reduziertIn(text) != soll {
			t.Errorf("%q: Soll %v", text, soll)
		}
	}
}

// ADR-0042 Nachtrag 3 Punkt 3: Nur die Plakette nimmt Klicks an; ein Klick, während der Zeiger über dem Rahmen steht
// (er hätte keine Eingaberegion, der Nachbau meldet es trotzdem), bricht nicht ab.
func TestKlickAufRahmenZaehltNicht(t *testing.T) {
	n := starte(t, "")
	a, err := Zeige(Ziel{Monitor: "HDMI-1", Bereich: image.Rect(100, 100, 700, 500)}, 1, Optionen{Reduziert: true})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	r := n.layer([2]uint32{1920, 1080}) // Rahmen-Fläche deckt den Ausgang (Nachtrag 6)
	n.mu.Lock()
	rs, z := n.layerZu[r], n.zeiger
	n.mu.Unlock()
	if r == 0 {
		t.Fatal("kein Rahmen")
	}
	go func() {
		time.Sleep(100 * time.Millisecond)
		n.mu.Lock()
		n.s.Sende(z, evPointerEnter, new(wlwire.Nachricht).U32(1).U32(rs).U32(0).U32(0))
		n.s.Sende(z, evPointerButton, new(wlwire.Nachricht).U32(2).U32(0).U32(0x110).U32(tasteGedrueckt))
		n.mu.Unlock()
	}()
	if a.Laufe(1) {
		t.Error("Klick auf den Rahmen bricht ab")
	}
}

// Kritik A-1: Auch nach langer Zeit ohne neues Bild (kein Puffer frei) wird die Plakette am Ende durchsichtig; die
// Frist des letzten Bilds lässt Verbirg nicht scheitern.
func TestVerbirgNachLangerPause(t *testing.T) {
	n := starte(t, "")
	a, err := Zeige(Ziel{Monitor: "HDMI-1"}, 2, Optionen{})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	ps := plaketteVon(n)
	if a.Laufe(2) || a.weg {
		t.Fatalf("Lauf: weg %v", a.weg)
	}
	if g := n.zuletzt(ps); g != [2]uint32{1, 1} {
		t.Errorf("Plakette am Ende %v, Soll durchsichtig 1×1", g)
	}
}

// Kritik A-2: Schließt der Compositor eine Fläche, gibt die Anzeige sofort auf und schließt die Verbindung (der
// Compositor räumt die Flächen ab); der Lauf wartet trotzdem bis zum Ende.
func TestVerlorenSchliesstVerbindung(t *testing.T) {
	n := starte(t, "")
	a, err := Zeige(Ziel{Monitor: "HDMI-1", Bereich: image.Rect(100, 100, 700, 500)}, 1, Optionen{})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	r := n.layer([2]uint32{1920, 1080}) // Rahmen-Fläche deckt den Ausgang (Nachtrag 6)
	go func() {
		time.Sleep(100 * time.Millisecond)
		n.mu.Lock()
		n.s.Sende(r, evLayerSurfaceClosed, nil)
		n.mu.Unlock()
	}()
	start := time.Now()
	if a.Laufe(1) {
		t.Error("abgebrochen")
	}
	if d := time.Since(start); d < time.Second {
		t.Errorf("Lauf nur %v", d)
	}
	if !a.weg {
		t.Fatal("nicht aufgegeben")
	}
	if err := a.v.Sende(wlwire.IDDisplay, wlwire.OpDisplaySync, new(wlwire.Nachricht).U32(99)); err == nil {
		t.Error("Verbindung nach dem Aufgeben noch offen")
	}
}

// Kritik A-3/A-5: Mit freigebendem Compositor wird über die ganze Zeit gezeichnet (Ring gleitet, Zahl wechselt);
// ohne Viewporter mit ganzzahliger Pufferskala (DP-1 1,25 → 2); am Ende durchsichtig.
func TestLaufeMitFreigabeOhneViewporter(t *testing.T) {
	n := starte(t, "wp_viewporter")
	n.mu.Lock()
	n.freigeben = true
	n.mu.Unlock()
	a, err := Zeige(Ziel{Monitor: "DP-1", Bereich: image.Rect(1000, 500, 1500, 900)}, 2, Optionen{})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	ps := plaketteVon(n)
	if g := n.zuletzt(ps); a.ganzzahlig != 2 || g != [2]uint32{288, 288} {
		t.Fatalf("Pufferskala %d, Puffer %v", a.ganzzahlig, g)
	}
	a.Laufe(2)
	n.mu.Lock()
	bilder := len(n.angehaengt[ps])
	n.mu.Unlock()
	if bilder < mindestBilder {
		t.Errorf("nur %d Bilder in 2 s", bilder)
	}
	if g := n.zuletzt(ps); g != [2]uint32{1, 1} {
		t.Errorf("am Ende %v", g)
	}
}

// Kritik A-4: Beim Verschwinden bekommen die Flächen eine leere Eingaberegion (die Plakette fängt den Zeiger nicht
// mehr); Kritik A-8: ohne Zeiger am Sitz kein get_pointer.
func TestVerbirgEingabeUndSitzOhneZeiger(t *testing.T) {
	n := starte(t, "")
	a, err := Zeige(Ziel{Monitor: "HDMI-1"}, 1, Optionen{})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	ps := plaketteVon(n)
	n.mu.Lock()
	vorher := n.eingabe[ps]
	n.mu.Unlock()
	a.Verbirg()
	n.mu.Lock()
	nachher := n.eingabe[ps]
	n.mu.Unlock()
	if vorher || !nachher {
		t.Errorf("Eingaberegion der Plakette vorher %v, nachher %v", vorher, nachher)
	}

	n = starte(t, "")
	n.mu.Lock()
	n.ohneZeiger = true
	n.mu.Unlock()
	b, err := Zeige(Ziel{Monitor: "HDMI-1"}, 1, Optionen{})
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	n.mu.Lock()
	z := n.zeiger
	n.mu.Unlock()
	if z != 0 || b.zeiger != 0 {
		t.Errorf("get_pointer ohne Zeiger am Sitz (%d)", z)
	}
}

func plaketteVon(n *nachbau) uint32 {
	pl := n.layer([2]uint32{PlaketteDp, PlaketteDp})
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.layerZu[pl]
}

// F-1520: Ist der Bereich kleiner als die Plakette mit Luft, steht sie außerhalb des Rahmens (darunter, darüber, rechts,
// links) und berührt den Bereich nicht; ein großer Bereich behält sie in der Mitte, ein ganz enger Ausgang auch.
func TestLageNebenKleinemBereich(t *testing.T) {
	aus := image.Pt(1920, 1080)
	for _, f := range []struct {
		name    string
		bereich image.Rectangle
		soll    image.Rectangle
	}{
		{"darunter", image.Rect(900, 400, 1000, 480), image.Rect(878, 498, 1022, 642)},
		{"darüber", image.Rect(900, 1000, 1000, 1070), image.Rect(878, 838, 1022, 982)},
		{"rechts (hoch und schmal)", image.Rect(100, 0, 160, 1080), image.Rect(178, 468, 322, 612)},
		{"links", image.Rect(1800, 0, 1900, 1080), image.Rect(1638, 468, 1782, 612)},
		{"flach, aber breit", image.Rect(0, 500, 1920, 560), image.Rect(888, 578, 1032, 722)},
		{"groß genug: Mitte", image.Rect(800, 300, 1000, 500), image.Rect(828, 328, 972, 472)},
	} {
		l := Lage(f.bereich, 1, aus)
		if l.Plakette != f.soll {
			t.Errorf("%s: %v, Soll %v", f.name, l.Plakette, f.soll)
		}
		if f.name != "groß genug: Mitte" && l.Plakette.Overlaps(f.bereich.Inset(-RahmenDp)) {
			t.Errorf("%s: Plakette %v verdeckt den Bereich", f.name, l.Plakette)
		}
	}
	// Kein Platz außen (Ausgang kaum größer als der Bereich): Mitte, an den Ausgang geklemmt.
	if l := Lage(image.Rect(10, 10, 110, 90), 1, image.Pt(200, 160)); l.Plakette != image.Rect(0, 0, 144, 144) {
		t.Errorf("ohne Platz %v", l.Plakette)
	}
	if l := Lage(image.Rect(90, 70, 190, 150), 1, image.Pt(200, 160)); l.Plakette != image.Rect(56, 16, 200, 160) {
		t.Errorf("ohne Platz unten rechts %v", l.Plakette)
	}
}

// F-1520: Betritt der Zeiger die Plakette, setzt der Client mit dem Serial des Betretens die Hand
// (wp_cursor_shape_device_v1.set_shape, pointer); ohne wp_cursor_shape_manager_v1 legt er kein Gerät an.
func TestZeigerFormUeberPlakette(t *testing.T) {
	n := starte(t, "")
	a, err := Zeige(Ziel{Monitor: "DP-1", Bereich: image.Rect(1000, 500, 1500, 900)}, 2, Optionen{})
	if err != nil {
		t.Fatal(err)
	}
	ps := plaketteVon(n)
	n.mu.Lock()
	z, geraet, fuer := n.zeiger, n.formGeraet, n.formZeiger
	n.s.Sende(z, evPointerEnter, new(wlwire.Nachricht).U32(77).U32(ps).U32(0).U32(0))
	n.mu.Unlock()
	if geraet == 0 || fuer != z {
		t.Fatalf("Formgerät %d für Zeiger %d (Soll %d)", geraet, fuer, z)
	}
	ende := time.Now().Add(2 * time.Second)
	for {
		a.abholen(20 * time.Millisecond)
		n.mu.Lock()
		formen := append([][2]uint32(nil), n.formen...)
		n.mu.Unlock()
		if len(formen) > 0 {
			if formen[0] != [2]uint32{77, 4} { // shape.pointer = 4 (cursor-shape-v1)
				t.Errorf("set_shape %v, Soll Serial 77, Hand", formen[0])
			}
			break
		}
		if time.Now().After(ende) {
			t.Fatal("kein set_shape nach dem Betreten der Plakette")
		}
	}
	a.Close()

	n = starte(t, "wp_cursor_shape_manager_v1")
	b, err := Zeige(Ziel{Monitor: "DP-1"}, 1, Optionen{})
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	n.mu.Lock()
	ohne := n.formGeraet
	n.mu.Unlock()
	if ohne != 0 || b.zeigerForm != 0 {
		t.Errorf("Formgerät ohne Manager: %d", ohne)
	}
}

// F-1537: Steht der Zeiger beim Verbergen über der Plakette, setzt der Client vorher den Pfeil (default) mit dem Serial
// des Betretens; ohne Zeiger über der Plakette sendet er keine Form.
func TestVerbirgSetztPfeilUeberPlakette(t *testing.T) {
	for _, ueber := range []bool{true, false} {
		n := starte(t, "")
		a, err := Zeige(Ziel{Monitor: "DP-1", Bereich: image.Rect(1000, 500, 1500, 900)}, 2, Optionen{})
		if err != nil {
			t.Fatal(err)
		}
		ps := plaketteVon(n)
		if ueber {
			n.mu.Lock()
			n.s.Sende(n.zeiger, evPointerEnter, new(wlwire.Nachricht).U32(88).U32(ps).U32(0).U32(0))
			n.mu.Unlock()
			for i := 0; i < 50 && a.ueber == 0; i++ {
				a.abholen(20 * time.Millisecond)
			}
			if a.ueber == 0 {
				t.Fatal("Betreten nicht angekommen")
			}
			a.abholen(100 * time.Millisecond) // die Hand
		}
		n.mu.Lock()
		vorher := len(n.formen)
		n.mu.Unlock()
		a.Verbirg()
		n.mu.Lock()
		neu := append([][2]uint32(nil), n.formen[vorher:]...)
		n.mu.Unlock()
		if ueber && (len(neu) != 1 || neu[0] != [2]uint32{88, 1}) {
			t.Errorf("über der Plakette: %v, Soll genau ein set_shape {88, 1}", neu)
		}
		if !ueber && len(neu) != 0 {
			t.Errorf("ohne Zeiger über der Plakette: %v, Soll keines", neu)
		}
		a.Close()
	}
}

// F-1519 (Mutant CP20): Ist im reduzierten Modus kein Puffer frei, wenn die Zahl wechselt, wird das Bild nachgeholt,
// sobald der Compositor einen Puffer freigibt — die Plakette zeigt nicht die alte Zahl weiter.
func TestReduziertHoltAusgelassenesBildNach(t *testing.T) {
	n := starte(t, "") // gibt Puffer nicht von selbst frei
	a, err := Zeige(Ziel{Monitor: "HDMI-1"}, 3, Optionen{Reduziert: true})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	ps := plaketteVon(n)
	n.mu.Lock()
	erster := n.angehaengt[ps][0] // Zahl 3 (Puffer 0); Zahl 2 kommt in Puffer 1, Zahl 1 findet keinen freien
	n.mu.Unlock()
	go func() {
		time.Sleep(2300 * time.Millisecond)
		n.mu.Lock()
		n.s.Sende(erster, evBufferRelease, nil)
		n.mu.Unlock()
	}()
	a.Laufe(3)
	n.mu.Lock()
	gross := 0
	for _, p := range n.angehaengt[ps] {
		if n.puffer[p] != [2]uint32{1, 1} {
			gross++
		}
	}
	n.mu.Unlock()
	if gross != 3 {
		t.Errorf("%d Bilder der Plakette, Soll 3 (3, 2 und die nachgeholte 1)", gross)
	}
}

// F-1536 (Kritik sk2-a A-6): Bei gebrochener Skala rechnet Lage in logischen Pixeln; die Plakette steht neben einem
// kleinen Bereich und berührt ihn nicht.
func TestLageNebenGebrocheneSkala(t *testing.T) {
	for _, s := range []float64{1.25, 1.5} {
		aus := image.Pt(int(1920/s), int(1080/s)) // 1920×1080 physisch
		b := image.Rect(900, 400, 1000, 480)      // physisch
		l := Lage(b, s, aus)
		lb := image.Rect(int(900/s), int(400/s), int(math.Ceil(1000/s)), int(math.Ceil(480/s)))
		if l.Plakette.Overlaps(lb.Inset(-RahmenDp)) || !l.Plakette.In(image.Rectangle{Max: aus}) {
			t.Errorf("Skala %v: Plakette %v, Bereich %v", s, l.Plakette, lb)
		}
		if l.Plakette.Dx() != PlaketteDp || l.Plakette.Min.Y != lb.Max.Y+RahmenDp+NebenDp {
			t.Errorf("Skala %v: Plakette %v nicht 16 dp unter dem Rahmen von %v", s, l.Plakette, lb)
		}
	}
}

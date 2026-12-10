// SPDX-License-Identifier: GPL-3.0-or-later

package capture

import (
	"context"
	"errors"
	"image"
	"image/color"
	"net"
	"os"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/Andiministrator/schnapp/internal/wlwire"
)

// Nachbau eines wlroots-Compositors über ein Socketpaar (ADR-0080 Punkt 7): Registry, wl_output samt xdg_output,
// wl_shm mit Pool und Puffer über den empfangenen memfd, ext-image-copy-capture und wlr-screencopy.

func wlPaar(t *testing.T) (client, server *wlwire.Verbindung) {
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
	client, server = wlwire.Neue(ende(fds[0])), wlwire.Neue(ende(fds[1]))
	t.Cleanup(func() { client.Close(); server.Close() })
	return client, server
}

// wlMonitor ist ein Ausgang des Nachbaus: Pufferpixel (bx, by) tragen R = bx, G = by, B = kennung.
type wlMonitor struct {
	name          string
	breite, hoehe uint32 // physisch (Puffer)
	x, y, lb, lh  int32  // logisch
	drehung       uint32 // wl_output.transform in geometry (screencopy)
	kennung       uint8
}

// wlNachbau steuert, was der Compositor anbietet und wie er antwortet.
type wlNachbau struct {
	monitore     []wlMonitor
	ext, wlr     bool
	extOhneQuell bool     // ext_image_copy_capture_manager_v1 ohne Quelle je Ausgang
	wlrVersion   uint32   // 0 = 3
	formate      []uint32 // angebotene shm-Formate; leer = XRGB8888
	extDrehung   uint32   // transform-Ereignis bei ext
	yUmgekehrt   bool     // flags y_invert bei screencopy
	scheitern    int      // so viele Aufnahmen enden mit failed
	grund        uint32   // failure_reason bei ext
	gestoppt     bool     // ext: Sitzung meldet stopped statt der Bedingungen
	stumm        bool     // antwortet nicht auf capture/copy
	riesig       bool     // buffer_size jenseits von MaxSeite
	protokoll    []string // gesehene Anfragen (Kurzform)
	mitZeiger    []uint32 // options bzw. overlay_cursor je Aufnahme
}

func (n *wlNachbau) lauf(t *testing.T, s *wlwire.Verbindung) {
	var registry uint32
	ifaces := map[uint32]string{} // Objekt -> Schnittstelle
	ausgang := map[uint32]int{}   // wl_output- oder xdg-Objekt -> Index
	quelle := map[uint32]int{}    // ext-Quelle -> Index
	sitzung := map[uint32]int{}   // ext-Sitzung -> Index
	frame := map[uint32]int{}     // ext-Frame oder wlr-Frame -> Index
	pool := map[uint32][2]int{}   // Pool -> fd, Größe
	type puf struct {
		fd, offset, b, h, zeile int
		format                  uint32
	}
	puffer := map[uint32]puf{}
	angehaengt := map[uint32]uint32{} // Frame -> Puffer
	var offen []func()
	formate := n.formate
	if len(formate) == 0 {
		formate = []uint32{shmXRGB8888}
	}
	wlrVer := n.wlrVersion
	if wlrVer == 0 {
		wlrVer = 3
	}
	fuelle := func(p puf, m wlMonitor) {
		b := make([]byte, p.zeile*p.h)
		for y := range p.h {
			for x := range p.b {
				o := y*p.zeile + x*4
				r, g, bl := byte(x), byte(y), m.kennung
				if p.format == shmXBGR8888 || p.format == shmABGR8888 {
					b[o], b[o+1], b[o+2], b[o+3] = r, g, bl, 0x80
				} else {
					b[o], b[o+1], b[o+2], b[o+3] = bl, g, r, 0x80
				}
			}
		}
		// Direkt auf den Deskriptor: ein os.File hier schlösse ihn per Finalizer irgendwann, wenn die Nummer schon
		// einem anderen Socket gehört (gelegentlicher Hänger im Mutanten-Grundlauf, „bad file descriptor“).
		if _, err := syscall.Pwrite(p.fd, b, int64(p.offset)); err != nil {
			t.Errorf("Puffer schreiben: %v", err)
		}
	}
	for {
		e, err := s.Lies()
		if err != nil {
			return
		}
		l := wlwire.Leser{B: e.Args}
		art := ifaces[e.Obj]
		switch {
		case e.Obj == wlwire.IDDisplay && e.Op == wlwire.OpDisplayGetRegistry:
			registry = l.U32()
			glob := func(name uint32, schnitt string, v uint32) {
				s.Sende(registry, wlwire.EvRegistryGlobal, new(wlwire.Nachricht).U32(name).Str(schnitt).U32(v))
			}
			for i := range n.monitore {
				glob(uint32(10+i), "wl_output", 4)
			}
			glob(90, "zxdg_output_manager_v1", 3)
			glob(91, "wl_shm", 1)
			if n.ext {
				glob(92, globalExtKopie, 1)
				if !n.extOhneQuell {
					glob(93, globalExtQuelle, 1)
				}
			}
			if n.wlr {
				glob(94, globalWlrKopie, wlrVer)
			}
		case e.Obj == registry && e.Op == wlwire.OpRegistryBind:
			name, schnitt, _, id := l.U32(), l.Str(), l.U32(), l.U32()
			ifaces[id] = schnitt
			if schnitt == "wl_output" {
				i := int(name - 10)
				ausgang[id] = i
				m := n.monitore[i]
				offen = append(offen, func() {
					s.Sende(id, 0, new(wlwire.Nachricht).U32(0).U32(0).U32(300).U32(200).U32(0).Str("H").Str("M").U32(m.drehung))
					s.Sende(id, 1, new(wlwire.Nachricht).U32(1).U32(m.breite).U32(m.hoehe).U32(60000))
					s.Sende(id, 4, new(wlwire.Nachricht).Str(m.name))
				})
			}
		case art == "zxdg_output_manager_v1" && e.Op == 1:
			id, out := l.U32(), l.U32()
			m := n.monitore[ausgang[out]]
			offen = append(offen, func() {
				s.Sende(id, 0, new(wlwire.Nachricht).U32(uint32(m.x)).U32(uint32(m.y)))
				s.Sende(id, 1, new(wlwire.Nachricht).U32(uint32(m.lb)).U32(uint32(m.lh)))
			})
		case e.Obj == wlwire.IDDisplay && e.Op == wlwire.OpDisplaySync:
			cb := l.U32()
			for _, f := range offen {
				f()
			}
			offen = nil
			s.Sende(cb, wlwire.EvCallbackDone, new(wlwire.Nachricht).U32(1))
		case art == "wl_shm" && e.Op == opShmCreatePool:
			id := l.U32()
			fd, err := s.NimmFD()
			if err != nil {
				t.Errorf("create_pool ohne fd: %v", err)
				return
			}
			pool[id] = [2]int{fd, int(l.U32())}
			ifaces[id] = "wl_shm_pool"
			n.protokoll = append(n.protokoll, "pool")
		case art == "wl_shm_pool" && e.Op == opPoolCreateBuffer:
			id := l.U32()
			p := puf{fd: pool[e.Obj][0], offset: int(l.U32()), b: int(l.U32()), h: int(l.U32()), zeile: int(l.U32()), format: l.U32()}
			if p.offset+p.zeile*p.h > pool[e.Obj][1] {
				t.Errorf("Puffer größer als der Pool")
			}
			puffer[id] = p
			ifaces[id] = "wl_buffer"
		case art == "wl_shm_pool" && e.Op == opPoolDestroy:
			n.protokoll = append(n.protokoll, "pool weg")
		case art == "wl_buffer" && e.Op == opBufferDestroy:
			n.protokoll = append(n.protokoll, "puffer weg")
			syscall.Close(puffer[e.Obj].fd)
		case art == globalExtQuelle && e.Op == opExtQuelleErzeuge:
			id, out := l.U32(), l.U32()
			quelle[id] = ausgang[out]
			ifaces[id] = "quelle"
		case art == "quelle" && e.Op == opExtQuelleZerstoer:
			n.protokoll = append(n.protokoll, "quelle weg")
		case art == globalExtKopie && e.Op == opExtSitzung:
			id, q, opt := l.U32(), l.U32(), l.U32()
			n.mitZeiger = append(n.mitZeiger, opt)
			i := quelle[q]
			sitzung[id] = i
			ifaces[id] = "sitzung"
			if n.gestoppt {
				s.Sende(id, evSitzungGestoppt, nil)
				break
			}
			m := n.monitore[i]
			b, h := m.breite, m.hoehe
			if n.riesig {
				b = MaxSeite + 1
			}
			s.Sende(id, evSitzungGroesse, new(wlwire.Nachricht).U32(b).U32(h))
			for _, f := range formate {
				s.Sende(id, evSitzungFormat, new(wlwire.Nachricht).U32(f))
			}
			s.Sende(id, 2 /* dmabuf_device */, new(wlwire.Nachricht).U32(0))
			s.Sende(id, evSitzungFertig, nil)
		case art == "sitzung" && e.Op == opSitzungFrame:
			id := l.U32()
			frame[id] = sitzung[e.Obj]
			ifaces[id] = "frame"
		case art == "sitzung" && e.Op == opSitzungZerstoer:
			n.protokoll = append(n.protokoll, "sitzung weg")
		case art == "frame" && e.Op == opFramePuffer:
			angehaengt[e.Obj] = l.U32()
		case art == "frame" && e.Op == opFrameAufnehmen:
			n.protokoll = append(n.protokoll, "capture")
			if n.stumm {
				break
			}
			if n.scheitern > 0 {
				n.scheitern--
				s.Sende(e.Obj, evFrameGescheitert, new(wlwire.Nachricht).U32(n.grund))
				break
			}
			fuelle(puffer[angehaengt[e.Obj]], n.monitore[frame[e.Obj]])
			s.Sende(e.Obj, evFrameDrehung, new(wlwire.Nachricht).U32(n.extDrehung))
			s.Sende(e.Obj, 1 /* damage */, new(wlwire.Nachricht).U32(0).U32(0).U32(1).U32(1))
			s.Sende(e.Obj, evFrameBereit, nil)
		case art == "frame" && e.Op == opFrameZerstoer:
			n.protokoll = append(n.protokoll, "frame weg")
		case art == globalWlrKopie && e.Op == opWlrAufnahme:
			id, zeiger, out := l.U32(), l.U32(), l.U32()
			n.mitZeiger = append(n.mitZeiger, zeiger)
			i := ausgang[out]
			frame[id] = i
			ifaces[id] = "wlrframe"
			m := n.monitore[i]
			for _, f := range formate {
				s.Sende(id, evWlrPuffer, new(wlwire.Nachricht).U32(f).U32(m.breite).U32(m.hoehe).U32(m.breite*4+8))
			}
			s.Sende(id, 5 /* linux_dmabuf */, new(wlwire.Nachricht).U32(0).U32(m.breite).U32(m.hoehe))
			if wlrVer >= 3 {
				s.Sende(id, evWlrPufferFertig, nil)
			}
		case art == "wlrframe" && e.Op == opWlrKopiere:
			n.protokoll = append(n.protokoll, "copy")
			if n.stumm {
				break
			}
			if n.scheitern > 0 {
				n.scheitern--
				s.Sende(e.Obj, evWlrGescheitert, nil)
				break
			}
			fuelle(puffer[l.U32()], n.monitore[frame[e.Obj]])
			flags := uint32(0)
			if n.yUmgekehrt {
				flags = wlrYUmgekehrt
			}
			s.Sende(e.Obj, evWlrFlags, new(wlwire.Nachricht).U32(flags))
			s.Sende(e.Obj, evWlrBereit, new(wlwire.Nachricht).U32(0).U32(1).U32(2))
		case art == "wlrframe" && e.Op == opWlrZerstoer:
			n.protokoll = append(n.protokoll, "frame weg")
		}
	}
}

// starteNachbau verbindet eine Quelle wlroots mit dem Nachbau n.
func starteNachbau(t *testing.T, n *wlNachbau) *Wlroots {
	w, _ := starteNachbauMitEnde(t, n)
	return w
}

// starteNachbauMitEnde liefert dazu ende: schließt die Verbindung und wartet, bis der Nachbau fertig ist; erst danach
// liest der Test dessen Aufzeichnungen.
func starteNachbauMitEnde(t *testing.T, n *wlNachbau) (*Wlroots, func()) {
	t.Helper()
	c, s := wlPaar(t)
	fertig := make(chan struct{})
	go func() { defer close(fertig); n.lauf(t, s) }()
	var einmal sync.Once
	ende := func() { einmal.Do(func() { c.Close(); <-fertig; s.Close() }) } // erst die Client-Seite: der Nachbau liest EOF
	t.Cleanup(ende)
	w, err := oeffneWlroots(c, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	return w, ende
}

var zweiWl = []wlMonitor{
	{name: "DP-1", breite: 8, hoehe: 6, x: 0, y: 0, lb: 4, lh: 3, kennung: 1},     // Skala 2
	{name: "HDMI-A-1", breite: 5, hoehe: 4, x: 4, y: 0, lb: 5, lh: 4, kennung: 2}, // Skala 1
}

// pruefePixel: Pixel (x, y) trägt R = x, G = y, B = kennung, deckend.
func pruefePixel(t *testing.T, b *image.NRGBA, kennung uint8) {
	t.Helper()
	for _, p := range []image.Point{{0, 0}, {b.Rect.Dx() - 1, 0}, {0, b.Rect.Dy() - 1}, {b.Rect.Dx() - 1, b.Rect.Dy() - 1}} {
		want := color.NRGBA{R: uint8(p.X), G: uint8(p.Y), B: kennung, A: 0xff}
		if c := b.NRGBAAt(p.X, p.Y); c != want {
			t.Errorf("Pixel %v: %v, erwartet %v", p, c, want)
		}
	}
}

// ADR-0080 Punkt 1: ext zuerst; Bildschirm nimmt genau den Ausgang auf, mit seiner Skala, und räumt alle Objekte ab.
func TestWlrootsExt(t *testing.T) {
	for _, f := range []uint32{shmXRGB8888, shmARGB8888, shmXBGR8888, shmABGR8888} {
		n := &wlNachbau{monitore: zweiWl, ext: true, wlr: true, formate: []uint32{0x7777, f}}
		w := starteNachbau(t, n)
		if !w.ext {
			t.Fatal("ext nicht gewählt")
		}
		b, err := w.Bildschirm(context.Background(), "HDMI-A-1", Optionen{Mauszeiger: true})
		if err != nil {
			t.Fatalf("Format %#x: %v", f, err)
		}
		if b.Bildschirm != "HDMI-A-1" || b.Skala != 1 || b.Pixel.Rect != image.Rect(0, 0, 5, 4) {
			t.Errorf("Format %#x: %+v", f, b)
		}
		pruefePixel(t, b.Pixel, 2)
		b, err = w.Bildschirm(context.Background(), "DP-1", Optionen{})
		if err != nil || b.Skala != 2 || b.Pixel.Rect != image.Rect(0, 0, 8, 6) {
			t.Fatalf("DP-1: %+v, %v", b, err)
		}
		pruefePixel(t, b.Pixel, 1)
		w.Close()
	}
}

// Optionen: paint_cursors folgt dem Mauszeiger-Schalter; nach der Aufnahme sind Frame, Sitzung, Quelle und Puffer weg.
func TestWlrootsExtAbbau(t *testing.T) {
	n := &wlNachbau{monitore: zweiWl[:1], ext: true}
	w, ende := starteNachbauMitEnde(t, n)
	if _, err := w.Bildschirm(context.Background(), "DP-1", Optionen{Mauszeiger: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Bildschirm(context.Background(), "DP-1", Optionen{}); err != nil {
		t.Fatal(err)
	}
	ende()
	if len(n.mitZeiger) != 2 || n.mitZeiger[0] != extMitZeiger || n.mitZeiger[1] != 0 {
		t.Errorf("Optionen %v", n.mitZeiger)
	}
	zaehle := func(was string) int {
		k := 0
		for _, p := range n.protokoll {
			if p == was {
				k++
			}
		}
		return k
	}
	for _, was := range []string{"pool", "pool weg", "puffer weg", "frame weg", "sitzung weg", "quelle weg", "capture"} {
		if zaehle(was) != 2 {
			t.Errorf("%q %d-mal, erwartet 2 (Protokoll %v)", was, zaehle(was), n.protokoll)
		}
	}
}

// ADR-0080 Punkt 1: ohne Quelle je Ausgang gilt ext nicht, dann wlr-screencopy; mit Zeilenpolster, y_invert und
// Drehung aus wl_output.geometry.
func TestWlrootsScreencopy(t *testing.T) {
	n := &wlNachbau{monitore: zweiWl, ext: true, extOhneQuell: true, wlr: true, formate: []uint32{shmABGR8888, shmXBGR8888}}
	w, ende := starteNachbauMitEnde(t, n)
	if w.ext {
		t.Fatal("ext ohne Quelle gewählt")
	}
	b, err := w.Bildschirm(context.Background(), "HDMI-A-1", Optionen{Mauszeiger: true})
	if err != nil {
		t.Fatal(err)
	}
	pruefePixel(t, b.Pixel, 2)
	ende()
	if len(n.mitZeiger) != 1 || n.mitZeiger[0] != 1 {
		t.Errorf("overlay_cursor %v", n.mitZeiger)
	}

	n2 := &wlNachbau{monitore: zweiWl, wlr: true, yUmgekehrt: true, wlrVersion: 2}
	w2 := starteNachbau(t, n2)
	b, err = w2.Bildschirm(context.Background(), "HDMI-A-1", Optionen{})
	if err != nil {
		t.Fatal(err)
	}
	if c := b.Pixel.NRGBAAt(0, 0); c.G != 3 { // oberste Zeile kommt aus der untersten Pufferzeile
		t.Errorf("y_invert nicht angewandt: %v", c)
	}

	gedreht := []wlMonitor{{name: "eDP-1", breite: 5, hoehe: 4, lb: 4, lh: 5, drehung: 1, kennung: 3}}
	w3 := starteNachbau(t, &wlNachbau{monitore: gedreht, wlr: true})
	b, err = w3.Bildschirm(context.Background(), "eDP-1", Optionen{})
	if err != nil {
		t.Fatal(err)
	}
	if b.Pixel.Rect != image.Rect(0, 0, 4, 5) {
		t.Errorf("gedreht: %v, erwartet 4×5", b.Pixel.Rect)
	}
	// Logisch (0, 0) liegt bei Drehung 90 im Puffer bei (0, lb-1) = (0, 3).
	if c := b.Pixel.NRGBAAt(0, 0); c.R != 0 || c.G != 3 {
		t.Errorf("gedreht, Ecke: %v", c)
	}
}

// ext: Das transform-Ereignis des Frames wird angewandt (90°: Breite und Höhe getauscht).
func TestWlrootsExtDrehung(t *testing.T) {
	w := starteNachbau(t, &wlNachbau{monitore: zweiWl[1:], ext: true, extDrehung: 1})
	b, err := w.Bildschirm(context.Background(), "HDMI-A-1", Optionen{})
	if err != nil {
		t.Fatal(err)
	}
	if b.Pixel.Rect != image.Rect(0, 0, 4, 5) {
		t.Errorf("ext gedreht: %v, erwartet 4×5", b.Pixel.Rect)
	}
}

// Oeffne öffnet wlroots über die Naht verbindeWayland.
func TestOeffneWlroots(t *testing.T) {
	alt := verbindeWayland
	t.Cleanup(func() { verbindeWayland = alt })
	gerufen := 0
	verbindeWayland = func() (*wlwire.Verbindung, error) { gerufen++; return nil, errors.New("kein Compositor") }
	if _, err := Oeffne(Erkannt{Schicht: SchichtWlroots}); err == nil || errors.Is(err, ErrSchichtNichtGebaut) || gerufen != 1 {
		t.Errorf("Oeffne(wlroots): %v, Naht %d-mal", err, gerufen)
	}
}

// Drehungen nach wl_output.transform: ein 3×2-Bild „abc/def“ im Puffer, wie es der Compositor ablegt.
func TestRichteDrehungen(t *testing.T) {
	// Logisch:  a b c / d e f. Werte a..f als R.
	logisch := [][]byte{{'a', 'b', 'c'}, {'d', 'e', 'f'}}
	for _, f := range []struct {
		t      uint32
		puffer [][]byte // so liegt es im Puffer
	}{
		{0, [][]byte{{'a', 'b', 'c'}, {'d', 'e', 'f'}}},
		{1, [][]byte{{'c', 'f'}, {'b', 'e'}, {'a', 'd'}}}, // 90° gegen den Uhrzeigersinn
		{2, [][]byte{{'f', 'e', 'd'}, {'c', 'b', 'a'}}},
		{3, [][]byte{{'d', 'a'}, {'e', 'b'}, {'f', 'c'}}},
		{4, [][]byte{{'c', 'b', 'a'}, {'f', 'e', 'd'}}}, // gespiegelt
		{5, [][]byte{{'a', 'd'}, {'b', 'e'}, {'c', 'f'}}},
		{6, [][]byte{{'d', 'e', 'f'}, {'a', 'b', 'c'}}},
		{7, [][]byte{{'f', 'c'}, {'e', 'b'}, {'d', 'a'}}},
	} {
		h, b := len(f.puffer), len(f.puffer[0])
		roh := make([]byte, b*h*4)
		for y := range h {
			for x := range b {
				roh[(y*b+x)*4+2] = f.puffer[y][x] // XRGB little-endian: B, G, R, X
			}
		}
		img := richte(roh, b, h, b*4, shmXRGB8888, false, f.t)
		if img.Rect != image.Rect(0, 0, 3, 2) {
			t.Fatalf("t=%d: %v", f.t, img.Rect)
		}
		for y := range 2 {
			for x := range 3 {
				if c := img.NRGBAAt(x, y); c.R != logisch[y][x] {
					t.Errorf("t=%d (%d,%d): %c, erwartet %c", f.t, x, y, c.R, logisch[y][x])
				}
			}
		}
	}
}

// ADR-0080 Punkt 4: Alle setzt die Ausgänge an ihrer logischen Lage in der größten Skala zusammen.
func TestWlrootsAlle(t *testing.T) {
	w := starteNachbau(t, &wlNachbau{monitore: zweiWl, ext: true})
	b, err := w.Alle(context.Background(), Optionen{})
	if err != nil {
		t.Fatal(err)
	}
	// Hülle 9×4 logisch, Skala 2 → 18×8; DP-1 bei (0, 0) unverändert, HDMI-A-1 bei (8, 0) hochgerechnet auf 10×8.
	if b.Skala != 2 || b.Pixel.Rect != image.Rect(0, 0, 18, 8) || b.Bildschirm != "" {
		t.Fatalf("Alle: Skala %v, %v", b.Skala, b.Pixel.Rect)
	}
	if c := b.Pixel.NRGBAAt(7, 5); c != (color.NRGBA{R: 7, G: 5, B: 1, A: 255}) {
		t.Errorf("DP-1 unten rechts: %v", c)
	}
	if c := b.Pixel.NRGBAAt(12, 3); c.B != 2 || c.A != 255 {
		t.Errorf("HDMI-A-1: %v", c)
	}
	if c := b.Pixel.NRGBAAt(17, 7); c.B != 2 || c.A != 255 { // hochgerechnet bis in die Ecke
		t.Errorf("HDMI-A-1 unten rechts: %v", c)
	}
	if c := b.Pixel.NRGBAAt(3, 7); c.A != 0 { // unter DP-1 (logisch 3 hoch) liegt nichts
		t.Errorf("unter DP-1: %v, erwartet leer", c)
	}
	// Ein Monitor: wie Bildschirm. Doppelte Namen: keine Gesamtaufnahme.
	w1 := starteNachbau(t, &wlNachbau{monitore: zweiWl[1:], ext: true})
	if b, err := w1.Alle(context.Background(), Optionen{}); err != nil || b.Pixel.Rect != image.Rect(0, 0, 5, 4) {
		t.Errorf("ein Monitor: %v, %v", b, err)
	}
	doppelt := []wlMonitor{zweiWl[0], zweiWl[1]}
	doppelt[1].name = "DP-1"
	wd := starteNachbau(t, &wlNachbau{monitore: doppelt, ext: true})
	if _, err := wd.Alle(context.Background(), Optionen{}); !errors.Is(err, ErrLageUnpassend) {
		t.Errorf("doppelte Namen, Alle: %v", err)
	}
	if _, err := wd.Bildschirm(context.Background(), "DP-1", Optionen{}); !errors.Is(err, ErrUnbekannterBildschirm) {
		t.Errorf("doppelte Namen, Bildschirm: %v", err)
	}
}

// AktiverBildschirm: bei einem Monitor dieser, sonst Meldung; Fenster gibt es nicht; unbekannter Name.
func TestWlrootsAuswahlFehler(t *testing.T) {
	w := starteNachbau(t, &wlNachbau{monitore: zweiWl, ext: true})
	if _, err := w.AktiverBildschirm(context.Background(), Optionen{}); !errors.Is(err, ErrKeinAktiverBildschirm) {
		t.Errorf("zwei Monitore: %v", err)
	}
	if _, err := w.Bildschirm(context.Background(), "DP-9", Optionen{}); !errors.Is(err, ErrUnbekannterBildschirm) {
		t.Errorf("unbekannt: %v", err)
	}
	if _, err := w.Fenster(context.Background(), Optionen{}); err == nil {
		t.Error("Fenster ohne Fehler")
	}
	w1 := starteNachbau(t, &wlNachbau{monitore: zweiWl[1:], ext: true})
	if b, err := w1.AktiverBildschirm(context.Background(), Optionen{}); err != nil || b.Bildschirm != "HDMI-A-1" {
		t.Errorf("ein Monitor: %+v, %v", b, err)
	}
}

// ADR-0080 Punkte 2 und 3: Fehlerwege. failed mit buffer_constraints einmal wiederholt, sonst Fehler; kein passendes
// Format; Sitzung gestoppt; zu großer Puffer; keine Antwort → Frist, danach ist die Quelle unbrauchbar.
func TestWlrootsFehlerwege(t *testing.T) {
	m := zweiWl[1:]
	w := starteNachbau(t, &wlNachbau{monitore: m, ext: true, scheitern: 1, grund: extGrundPuffer})
	if _, err := w.Bildschirm(context.Background(), "HDMI-A-1", Optionen{}); err != nil {
		t.Errorf("einmal buffer_constraints: %v", err)
	}
	w = starteNachbau(t, &wlNachbau{monitore: m, ext: true, scheitern: 2, grund: extGrundPuffer})
	if _, err := w.Bildschirm(context.Background(), "HDMI-A-1", Optionen{}); !errors.Is(err, ErrWlrootsAufnahme) {
		t.Errorf("zweimal buffer_constraints: %v", err)
	}
	n := &wlNachbau{monitore: m, ext: true, scheitern: 1}
	w = starteNachbau(t, n)
	if _, err := w.Bildschirm(context.Background(), "HDMI-A-1", Optionen{}); !errors.Is(err, ErrWlrootsAufnahme) {
		t.Errorf("failed unknown: %v", err)
	}
	if _, err := w.Bildschirm(context.Background(), "HDMI-A-1", Optionen{}); err != nil {
		t.Errorf("nach failed weiter nutzbar: %v", err)
	}
	w = starteNachbau(t, &wlNachbau{monitore: m, wlr: true, scheitern: 1})
	if _, err := w.Bildschirm(context.Background(), "HDMI-A-1", Optionen{}); !errors.Is(err, ErrWlrootsAufnahme) {
		t.Errorf("screencopy failed: %v", err)
	}
	for _, nb := range []*wlNachbau{{monitore: m, ext: true, formate: []uint32{0x7777}}, {monitore: m, wlr: true, formate: []uint32{0x7777}}} {
		w = starteNachbau(t, nb)
		_, err := w.Bildschirm(context.Background(), "HDMI-A-1", Optionen{})
		if !errors.Is(err, ErrWlrootsFormat) || err.Error() == "" {
			t.Errorf("kein Format: %v", err)
		}
	}
	w = starteNachbau(t, &wlNachbau{monitore: m, ext: true, gestoppt: true})
	if _, err := w.Bildschirm(context.Background(), "HDMI-A-1", Optionen{}); !errors.Is(err, ErrWlrootsAufnahme) {
		t.Errorf("gestoppt: %v", err)
	}
	n = &wlNachbau{monitore: m, ext: true, riesig: true}
	w, ende := starteNachbauMitEnde(t, n)
	if _, err := w.Bildschirm(context.Background(), "HDMI-A-1", Optionen{}); !errors.Is(err, ErrWlrootsAufnahme) {
		t.Errorf("riesig: %v", err)
	}
	ende()
	for _, p := range n.protokoll {
		if p == "pool" {
			t.Error("riesig: Pool trotzdem angelegt")
		}
	}
	w = starteNachbau(t, &wlNachbau{monitore: m, ext: true, stumm: true})
	ctx, abbruch := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer abbruch()
	start := time.Now()
	if _, err := w.Bildschirm(ctx, "HDMI-A-1", Optionen{}); err == nil || time.Since(start) > 5*time.Second {
		t.Errorf("stumm: %v nach %v", err, time.Since(start))
	}
	start = time.Now()
	if _, err := w.Bildschirm(context.Background(), "HDMI-A-1", Optionen{}); err == nil || time.Since(start) > time.Second {
		t.Errorf("nach abgebrochener Aufnahme: %v nach %v, erwartet sofort einen Fehler", err, time.Since(start))
	}
	// Abbruch ohne Frist (nur cancel): wirkt über AfterFunc, nicht erst nach zeitgrenze.
	w = starteNachbau(t, &wlNachbau{monitore: m, wlr: true, stumm: true})
	ctx2, abbruch2 := context.WithCancel(context.Background())
	time.AfterFunc(100*time.Millisecond, abbruch2)
	start = time.Now()
	if _, err := w.Bildschirm(ctx2, "HDMI-A-1", Optionen{}); !errors.Is(err, context.Canceled) || time.Since(start) > 3*time.Second {
		t.Errorf("abgebrochen: %v nach %v", err, time.Since(start))
	}
}

// Ohne Aufnahmeprotokoll oder ohne wl_shm öffnet die Quelle nicht.
func TestWlrootsOhneProtokoll(t *testing.T) {
	c, s := wlPaar(t)
	n := &wlNachbau{monitore: zweiWl}
	fertig := make(chan struct{})
	go func() { defer close(fertig); n.lauf(t, s) }()
	t.Cleanup(func() { c.Close(); <-fertig; s.Close() })
	if _, err := oeffneWlroots(c, time.Second); !errors.Is(err, ErrSchichtFehlt) {
		t.Errorf("ohne Protokoll: %v", err)
	}
}

// Kritik 10.12. K-2: Bei gleicher, gebrochener Skala liegt jeder Monitor 1:1 im Gesamtbild, ohne Umrechnung (logisch
// 135 bei Skala 1,5 ergäbe gerundet 203 statt der 202 Pufferpixel).
func TestWlrootsAlleGebrocheneSkala(t *testing.T) {
	m := []wlMonitor{
		{name: "A", breite: 202, hoehe: 8, x: 0, y: 0, lb: 135, lh: 5, kennung: 1},
		{name: "B", breite: 202, hoehe: 8, x: 135, y: 0, lb: 135, lh: 5, kennung: 2},
	}
	w := starteNachbau(t, &wlNachbau{monitore: m, ext: true})
	b, err := w.Alle(context.Background(), Optionen{})
	if err != nil {
		t.Fatal(err)
	}
	if b.Skala != 1.5 {
		t.Fatalf("Skala %v", b.Skala)
	}
	for x := range 202 { // jede Spalte von A unverändert: R = x
		if c := b.Pixel.NRGBAAt(x, 3); c.R != uint8(x) || c.B != 1 {
			t.Fatalf("A Spalte %d: %v (umgerechnet?)", x, c)
		}
	}
	// B beginnt bei abgerundet 202,5 → 202, direkt hinter A, und trägt ebenfalls unverändert R = x. Gerundet (203) bliebe
	// Spalte 202 durchsichtig (Kritik Abschluss S19 K-3, F-1675).
	if c := b.Pixel.NRGBAAt(202+10, 3); c.R != 10 || c.B != 2 {
		t.Errorf("B Spalte 10: %v", c)
	}
	if w := b.Pixel.Rect.Dx(); w != 404 {
		t.Errorf("Breite %d, erwartet 404 (zwei Puffer zu 202)", w)
	}
	for x := range b.Pixel.Rect.Dx() {
		for y := range b.Pixel.Rect.Dy() {
			if c := b.Pixel.NRGBAAt(x, y); c.A != 255 {
				t.Fatalf("durchsichtiges Pixel bei %d,%d: %v", x, y, c)
			}
		}
	}
}

// Kritik 10.12. K-5: Ein schon abgebrochener Context sendet nichts und lässt die Quelle brauchbar.
func TestWlrootsAbgebrochenVorher(t *testing.T) {
	w := starteNachbau(t, &wlNachbau{monitore: zweiWl[1:], ext: true})
	ctx, abbruch := context.WithCancel(context.Background())
	abbruch()
	if _, err := w.Bildschirm(ctx, "HDMI-A-1", Optionen{}); !errors.Is(err, context.Canceled) {
		t.Errorf("abgebrochen: %v", err)
	}
	if _, err := w.Bildschirm(context.Background(), "HDMI-A-1", Optionen{}); err != nil {
		t.Errorf("danach: %v", err)
	}
}

// Kritik 10.12. K-10: Ein einzelner Ausgang ohne Namen ist für den aktiven Bildschirm und Alle trotzdem aufnehmbar.
func TestWlrootsEinzigerOhneNamen(t *testing.T) {
	m := []wlMonitor{zweiWl[1]} // Kopie: zweiWl teilen sich alle Tests
	m[0].name = ""
	w := starteNachbau(t, &wlNachbau{monitore: m, ext: true})
	for name, f := range map[string]func() (*Bild, error){
		"aktiv": func() (*Bild, error) { return w.AktiverBildschirm(context.Background(), Optionen{}) },
		"alle":  func() (*Bild, error) { return w.Alle(context.Background(), Optionen{}) },
	} {
		if b, err := f(); err != nil || b.Pixel.Rect != image.Rect(0, 0, 5, 4) {
			t.Errorf("%s: %v, %v", name, b, err)
		}
	}
}

// SPDX-License-Identifier: GPL-3.0-or-later

//go:build probe

package main

// Empfänger für Ziehen und Ablegen (ADR-0061 Punkt 8, Karte #340): Der Drehbuchbefehl „empfaenger X Y B H“ stellt im
// virtuellen KWin eine Fläche B×H an X, Y auf (zwlr_layer_shell_v1, Ebene overlay, damit die Lage feststeht), die
// text/uri-list und image/png annimmt. Was abgelegt wird, landet in $FOTOS als empfangen-N.uri bzw. empfangen-N.png,
// und eine Zeile „empfangen: …“ geht ins Protokoll. Eigene Verbindung über internal/wlwire, nur im Probe-Build.

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"golang.org/x/sys/unix"

	"github.com/Andiministrator/schnapp/internal/wlwire"
)

// Opcodes der benutzten Schnittstellen (wayland.xml, wlr-layer-shell-unstable-v1.xml).
const (
	opCompositorCreateSurface = 0
	opSurfaceAttach           = 1
	opSurfaceDamage           = 2
	opSurfaceCommit           = 6
	opShmCreatePool           = 0
	opPoolCreateBuffer        = 0
	opSeatGetPointer          = 0
	opDDMGetDataDevice        = 1
	opLayerShellGetSurface    = 0
	opLayerSurfaceSetSize     = 0
	opLayerSurfaceSetAnchor   = 1
	opLayerSurfaceSetMargin   = 3
	opLayerSurfaceAck         = 6
	evLayerSurfaceConfigure   = 0
	evDeviceDataOffer         = 0
	evDeviceEnter             = 1
	evDeviceLeave             = 2
	evDeviceDrop              = 4
	evOfferOffer              = 0
	opOfferAccept             = 0
	opOfferReceive            = 1
	opOfferDestroy            = 2
	opOfferFinish             = 3
	opOfferSetActions         = 4
	formatXRGB8888            = 1
	ebeneOverlay              = 3
	ankerObenLinks            = 1 | 4
	aktionKopieren            = 1
)

// angenommen sind die Typen, die der Empfänger liest, in dieser Reihenfolge.
var angenommen = []string{"text/uri-list", "image/png"}

// empfaenger hält die Verbindung und zählt die Ablagen.
type empfaenger struct {
	v      *wlwire.Verbindung
	geraet uint32
	ordner string
	aus    io.Writer
	mu     *sync.Mutex // gemeinsame Sperre der Meldungen (abspieler.meldeMu)

	offers  map[uint32][]string
	aktuell uint32
	n       int
}

// starteEmpfaenger stellt die Fläche auf und liest danach in einer Goroutine bis zum Ende des Programms.
func starteEmpfaenger(x, y, b, h int, ordner string, aus io.Writer, mu *sync.Mutex) error {
	if ordner == "" {
		return fmt.Errorf("empfaenger: $FOTOS fehlt")
	}
	if b < 1 || h < 1 || x < 0 || y < 0 {
		return fmt.Errorf("empfaenger: ungültige Fläche %d %d %d %d", x, y, b, h)
	}
	if err := nurVirtuell(os.Getenv); err != nil {
		return err
	}
	v, err := wlwire.Verbinde()
	if err != nil {
		return err
	}
	e := &empfaenger{v: v, ordner: ordner, aus: aus, mu: mu, offers: map[uint32][]string{}}
	if err := e.aufstellen(x, y, b, h); err != nil {
		v.Close()
		return err
	}
	go e.lies()
	return nil
}

func (e *empfaenger) aufstellen(x, y, b, h int) error {
	v := e.v
	reg, g, err := v.Globale(2 * time.Second)
	if err != nil {
		return err
	}
	bind := func(name string, version uint32) (uint32, error) {
		gl, ok := g[name]
		if !ok {
			return 0, fmt.Errorf("empfaenger: %s fehlt", name)
		}
		return v.Bind(reg, gl, name, min(version, gl.Version))
	}
	comp, err := bind("wl_compositor", 4)
	if err != nil {
		return err
	}
	shm, err := bind("wl_shm", 1)
	if err != nil {
		return err
	}
	seat, err := bind("wl_seat", 5)
	if err != nil {
		return err
	}
	ddm, err := bind("wl_data_device_manager", 3)
	if err != nil {
		return err
	}
	ls, err := bind("zwlr_layer_shell_v1", 1)
	if err != nil {
		return err
	}
	n := func() *wlwire.Nachricht { return new(wlwire.Nachricht) }
	surf := v.NeueID()
	lsurf := v.NeueID()
	zeiger := v.NeueID()
	e.geraet = v.NeueID()
	for _, s := range []struct {
		obj uint32
		op  uint16
		m   *wlwire.Nachricht
	}{
		{comp, opCompositorCreateSurface, n().U32(surf)},
		{ls, opLayerShellGetSurface, n().U32(lsurf).U32(surf).U32(0).U32(ebeneOverlay).Str("schnapp-probe-empfaenger")},
		{lsurf, opLayerSurfaceSetSize, n().U32(uint32(b)).U32(uint32(h))},
		{lsurf, opLayerSurfaceSetAnchor, n().U32(ankerObenLinks)},
		{lsurf, opLayerSurfaceSetMargin, n().U32(uint32(y)).U32(0).U32(0).U32(uint32(x))},
		{surf, opSurfaceCommit, nil},
		{seat, opSeatGetPointer, n().U32(zeiger)},
		{ddm, opDDMGetDataDevice, n().U32(e.geraet).U32(seat)},
	} {
		if err := v.Sende(s.obj, s.op, s.m); err != nil {
			return err
		}
	}
	konfiguriert := false
	ende := time.Now().Add(3 * time.Second)
	for !konfiguriert {
		if time.Now().After(ende) {
			return fmt.Errorf("empfaenger: keine Konfiguration der Fläche")
		}
		if err := v.Rundlauf(time.Second, func(ev wlwire.Ereignis) error {
			if ev.Obj == lsurf && ev.Op == evLayerSurfaceConfigure {
				l := wlwire.Leser{B: ev.Args}
				serial := l.U32()
				konfiguriert = true
				return v.Sende(lsurf, opLayerSurfaceAck, n().U32(serial))
			}
			e.ereignis(ev)
			return nil
		}); err != nil {
			return err
		}
	}
	// Ein heller Puffer, damit das Foto die Fläche zeigt.
	groesse := b * h * 4
	fd, err := unix.MemfdCreate("schnapp-probe-empfaenger", unix.MFD_CLOEXEC)
	if err != nil {
		return err
	}
	f := os.NewFile(uintptr(fd), "empfaenger")
	defer f.Close()
	pix := make([]byte, groesse)
	for i := 0; i < groesse; i += 4 {
		pix[i], pix[i+1], pix[i+2], pix[i+3] = 0x80, 0xd0, 0x80, 0xff // BGRX: hellgrün
	}
	if _, err := f.Write(pix); err != nil {
		return err
	}
	pool, puffer := v.NeueID(), v.NeueID()
	for _, s := range []struct {
		obj uint32
		op  uint16
		m   *wlwire.Nachricht
	}{
		{shm, opShmCreatePool, n().U32(pool).FD(fd).U32(uint32(groesse))},
		{pool, opPoolCreateBuffer, n().U32(puffer).U32(0).U32(uint32(b)).U32(uint32(h)).U32(uint32(b * 4)).U32(formatXRGB8888)},
		{surf, opSurfaceAttach, n().U32(puffer).U32(0).U32(0)},
		{surf, opSurfaceDamage, n().U32(0).U32(0).U32(uint32(b)).U32(uint32(h))},
		{surf, opSurfaceCommit, nil},
	} {
		if err := v.Sende(s.obj, s.op, s.m); err != nil {
			return err
		}
	}
	return v.Rundlauf(time.Second, func(ev wlwire.Ereignis) error { e.ereignis(ev); return nil })
}

// lies verarbeitet Ereignisse, bis die Verbindung endet.
func (e *empfaenger) lies() {
	for {
		ev, err := e.v.Lies()
		if err != nil {
			e.melde("empfaenger: %v", err)
			return
		}
		if err := wlwire.PruefeDisplay(ev); err != nil {
			e.melde("empfaenger: %v", err)
			return
		}
		e.ereignis(ev)
	}
}

// ereignis führt Buch über Angebote und nimmt beim Ablegen an.
func (e *empfaenger) ereignis(ev wlwire.Ereignis) {
	l := wlwire.Leser{B: ev.Args}
	if _, ok := e.offers[ev.Obj]; ok && ev.Op == evOfferOffer {
		e.offers[ev.Obj] = append(e.offers[ev.Obj], l.Str())
		return
	}
	if ev.Obj != e.geraet || e.geraet == 0 {
		return
	}
	switch ev.Op {
	case evDeviceDataOffer:
		e.offers[l.U32()] = nil
	case evDeviceEnter:
		serial, _, _, _, offer := l.U32(), l.U32(), l.U32(), l.U32(), l.U32()
		e.aktuell = offer
		mime := ""
		for _, m := range angenommen {
			if slices.Contains(e.offers[offer], m) {
				mime = m
				break
			}
		}
		if offer == 0 || mime == "" {
			_ = e.v.Sende(offer, opOfferAccept, new(wlwire.Nachricht).U32(serial).U32(0))
			return
		}
		_ = e.v.Sende(offer, opOfferAccept, new(wlwire.Nachricht).U32(serial).Str(mime))
		_ = e.v.Sende(offer, opOfferSetActions, new(wlwire.Nachricht).U32(aktionKopieren).U32(aktionKopieren))
	case evDeviceLeave:
		e.aktuell = 0
	case evDeviceDrop:
		e.ablegen(e.aktuell)
	}
}

// ablegen liest jeden angenommenen Typ des Angebots offer und schreibt ihn nach $FOTOS.
func (e *empfaenger) ablegen(offer uint32) {
	if offer == 0 {
		e.melde("empfaenger: Ablegen ohne Angebot")
		return
	}
	e.n++
	for _, m := range angenommen {
		if !slices.Contains(e.offers[offer], m) {
			continue
		}
		inhalt, err := e.empfange(offer, m)
		if err != nil {
			e.melde("empfaenger: %s: %v", m, err)
			continue
		}
		endung := ".uri"
		if m == "image/png" {
			endung = ".png"
		}
		ziel := filepath.Join(e.ordner, fmt.Sprintf("empfangen-%d%s", e.n, endung))
		if err := os.MkdirAll(e.ordner, 0o700); err == nil {
			err = os.WriteFile(ziel, inhalt, 0o600)
		}
		e.melde("empfangen: %s %d Bytes → %s", m, len(inhalt), filepath.Base(ziel))
	}
	_ = e.v.Sende(offer, opOfferFinish, nil)
	_ = e.v.Sende(offer, opOfferDestroy, nil)
	delete(e.offers, offer)
	e.aktuell = 0
}

// empfange fordert mime über eine Pipe an und liest bis zum Ende, höchstens 30 s.
func (e *empfaenger) empfange(offer uint32, mime string) ([]byte, error) {
	var p [2]int
	if err := unix.Pipe2(p[:], unix.O_CLOEXEC); err != nil {
		return nil, err
	}
	r := os.NewFile(uintptr(p[0]), "lesen")
	defer r.Close()
	err := e.v.Sende(offer, opOfferReceive, new(wlwire.Nachricht).Str(mime).FD(p[1]))
	unix.Close(p[1])
	if err != nil {
		return nil, err
	}
	_ = r.SetReadDeadline(time.Now().Add(30 * time.Second))
	return io.ReadAll(r)
}

func (e *empfaenger) melde(format string, a ...any) {
	e.mu.Lock()
	defer e.mu.Unlock()
	fmt.Fprintf(e.aus, format+"\n", a...)
}

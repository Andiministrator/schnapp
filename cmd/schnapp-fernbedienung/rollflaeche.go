// SPDX-License-Identifier: GPL-3.0-or-later

//go:build probe

package main

// Rollfläche für die Probe der Scroll-Aufnahme (ADR-0073 Punkt 8, Karte #504): Der Drehbuchbefehl
// „rollflaeche X Y B H SEITE“ stellt im virtuellen KWin eine Fläche B×H an X, Y auf (zwlr_layer_shell_v1, Ebene top:
// unter Overlay und Plakette von Schnapp), die eine synthetische Seite von SEITE Zeilen zeigt und mit dem Mausrad rollt
// (wl_pointer.axis, senkrecht; je Einheit pixelJeRadEinheit Zeilen, eine Raste von 15 also 30 Zeilen). Die ganze Seite
// liegt als $FOTOS/rollflaeche-seite.png bereit, damit das Skript das Ergebnis der Aufnahme mit ihr vergleichen kann;
// jede Änderung des Versatzes geht als Zeile „rollflaeche: versatz N“ ins Protokoll. Nur im Probe-Build.

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	"golang.org/x/sys/unix"

	"github.com/Andiministrator/schnapp/internal/wlwire"
)

const (
	opPoolDestroy     = 1
	evPointerAxis     = 4
	opSeatGetKeyboard = 1
	opLayerSurfaceKbd = 4 // set_keyboard_interactivity (Wert 2 = on_demand erst ab Version 4)
	kbdAufAnfrage     = 2 // on_demand: Fokus nach Klick, wie ein gewöhnliches Fenster
	evKeyboardKeymap  = 0
	evKeyboardEnter   = 1
	evKeyboardLeave   = 2
	ebeneTop          = 2
	pixelJeRadEinheit = 2
	maxRollSeite      = 20000
	maxRollBreite     = 4096
	evBufferRelease   = 0
	opBufferDestroy   = 0
)

// rollflaeche hält Verbindung, Seite und Versatz.
type rollflaeche struct {
	v           *wlwire.Verbindung
	shm, surf   uint32
	lsurf, zeig uint32
	tast        uint32
	puffer      map[uint32]bool // eigene wl_buffer, bis der Compositor sie freigibt (release → destroy, Kritik A-5)
	b, h        int
	seite       *image.NRGBA
	versatz     int
	rest        float64 // Bruchteile der Radeinheiten
	aus         io.Writer
	mu          *sync.Mutex
}

// rollSeite ist die synthetische Seite: weißer Grund, Zeilen aus „Wörtern“ (dunkle Kästchen) in festem Abstand, jede
// Zeile mit eigener Wortfolge, dazu alle 600 Zeilen ein farbiger Kasten als Abschnitt — wie Text auf einer Webseite,
// mit leeren Zeilen dazwischen. Deterministisch aus der Zeilennummer.
func rollSeite(b, h int) *image.NRGBA {
	s := image.NewNRGBA(image.Rect(0, 0, b, h))
	for i := range s.Pix {
		s.Pix[i] = 0xff
	}
	const zeile, schrift = 22, 12
	for y0 := 8; y0+schrift < h; y0 += zeile {
		n := uint32(y0/zeile)*2654435761 + 12345
		x := 10 + int(n%30)
		for x < b-10 {
			n = n*1103515245 + 12345
			wort := 12 + int(n>>16)%60
			if x+wort > b-10 {
				break
			}
			grau := uint8(30 + (n>>8)%60)
			for y := y0; y < y0+schrift; y++ {
				for xx := x; xx < x+wort; xx++ {
					s.SetNRGBA(xx, y, color.NRGBA{grau, grau, grau, 0xff})
				}
			}
			x += wort + 8
		}
	}
	for y0 := 300; y0+120 < h; y0 += 600 {
		farbe := color.NRGBA{uint8(60 + y0/600*40), 120, uint8(200 - y0/600*30), 0xff}
		for y := y0; y < y0+120; y++ {
			for x := 20; x < b/2; x++ {
				s.SetNRGBA(x, y, farbe)
			}
		}
	}
	return s
}

// starteRollflaeche stellt die Fläche auf, legt die Seite als PNG ab und liest danach in einer Goroutine.
func starteRollflaeche(x, y, b, h, seite int, ordner string, aus io.Writer, mu *sync.Mutex) error {
	if ordner == "" {
		return fmt.Errorf("rollflaeche: $FOTOS fehlt")
	}
	if b < 1 || b > maxRollBreite || h < 1 || x < 0 || y < 0 || seite < h || seite > maxRollSeite {
		return fmt.Errorf("rollflaeche: ungültige Fläche %d %d %d %d %d", x, y, b, h, seite)
	}
	if err := nurVirtuell(os.Getenv); err != nil {
		return err
	}
	r := &rollflaeche{b: b, h: h, seite: rollSeite(b, seite), aus: aus, mu: mu, puffer: map[uint32]bool{}}
	if err := os.MkdirAll(ordner, 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(filepath.Join(ordner, "rollflaeche-seite.png"), os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	err = png.Encode(f, r.seite)
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	v, err := wlwire.Verbinde()
	if err != nil {
		return err
	}
	r.v = v
	if err := r.aufstellen(x, y); err != nil {
		v.Close()
		return err
	}
	go r.lies()
	return nil
}

func (r *rollflaeche) aufstellen(x, y int) error {
	v := r.v
	reg, g, err := v.Globale(2 * time.Second)
	if err != nil {
		return err
	}
	bind := func(name string, version uint32) (uint32, error) {
		gl, ok := g[name]
		if !ok {
			return 0, fmt.Errorf("rollflaeche: %s fehlt", name)
		}
		return v.Bind(reg, gl, name, min(version, gl.Version))
	}
	comp, err := bind("wl_compositor", 4)
	if err != nil {
		return err
	}
	if r.shm, err = bind("wl_shm", 1); err != nil {
		return err
	}
	seat, err := bind("wl_seat", 5)
	if err != nil {
		return err
	}
	ls, err := bind("zwlr_layer_shell_v1", 4)
	if err != nil {
		return err
	}
	n := func() *wlwire.Nachricht { return new(wlwire.Nachricht) }
	r.surf, r.lsurf, r.zeig, r.tast = v.NeueID(), v.NeueID(), v.NeueID(), v.NeueID()
	kbd := n().U32(0) // vor Version 4: keine Tastatur, nur Rad
	if g["zwlr_layer_shell_v1"].Version >= 4 {
		kbd = n().U32(kbdAufAnfrage)
	}
	for _, s := range []struct {
		obj uint32
		op  uint16
		m   *wlwire.Nachricht
	}{
		{comp, opCompositorCreateSurface, n().U32(r.surf)},
		{ls, opLayerShellGetSurface, n().U32(r.lsurf).U32(r.surf).U32(0).U32(ebeneTop).Str("schnapp-probe-rollflaeche")},
		{r.lsurf, opLayerSurfaceSetSize, n().U32(uint32(r.b)).U32(uint32(r.h))},
		{r.lsurf, opLayerSurfaceSetAnchor, n().U32(ankerObenLinks)},
		{r.lsurf, opLayerSurfaceSetMargin, n().U32(uint32(y)).U32(0).U32(0).U32(uint32(x))},
		{r.lsurf, opLayerSurfaceKbd, kbd},
		{r.surf, opSurfaceCommit, nil},
		{seat, opSeatGetPointer, n().U32(r.zeig)},
		{seat, opSeatGetKeyboard, n().U32(r.tast)},
	} {
		if err := v.Sende(s.obj, s.op, s.m); err != nil {
			return err
		}
	}
	konfiguriert := false
	ende := time.Now().Add(3 * time.Second)
	for !konfiguriert {
		if time.Now().After(ende) {
			return fmt.Errorf("rollflaeche: keine Konfiguration der Fläche")
		}
		if err := v.Rundlauf(time.Second, func(ev wlwire.Ereignis) error {
			if ev.Obj == r.lsurf && ev.Op == evLayerSurfaceConfigure {
				l := wlwire.Leser{B: ev.Args}
				konfiguriert = true
				return v.Sende(r.lsurf, opLayerSurfaceAck, n().U32(l.U32()))
			}
			return nil
		}); err != nil {
			return err
		}
	}
	if err := r.zeichne(); err != nil {
		return err
	}
	return v.Rundlauf(time.Second, func(ev wlwire.Ereignis) error { return r.ereignis(ev) })
}

// zeichne legt den sichtbaren Ausschnitt ab Versatz in einen neuen Puffer (ein Pool je Bild; der Pool wird gleich
// wieder freigegeben, der Puffer bleibt gültig).
func (r *rollflaeche) zeichne() error {
	groesse := r.b * r.h * 4
	fd, err := unix.MemfdCreate("schnapp-probe-rollflaeche", unix.MFD_CLOEXEC)
	if err != nil {
		return err
	}
	f := os.NewFile(uintptr(fd), "rollflaeche")
	defer f.Close()
	pix := make([]byte, groesse)
	for y := 0; y < r.h; y++ {
		quelle := r.seite.Pix[(r.versatz+y)*r.seite.Stride:]
		ziel := pix[y*r.b*4:]
		for x := 0; x < r.b; x++ {
			ziel[x*4], ziel[x*4+1], ziel[x*4+2], ziel[x*4+3] = quelle[x*4+2], quelle[x*4+1], quelle[x*4], 0xff // BGRX
		}
	}
	if _, err := f.Write(pix); err != nil {
		return err
	}
	n := func() *wlwire.Nachricht { return new(wlwire.Nachricht) }
	pool, puffer := r.v.NeueID(), r.v.NeueID()
	r.puffer[puffer] = true
	for _, s := range []struct {
		obj uint32
		op  uint16
		m   *wlwire.Nachricht
	}{
		{r.shm, opShmCreatePool, n().U32(pool).FD(fd).U32(uint32(groesse))},
		{pool, opPoolCreateBuffer, n().U32(puffer).U32(0).U32(uint32(r.b)).U32(uint32(r.h)).U32(uint32(r.b * 4)).U32(formatXRGB8888)},
		{pool, opPoolDestroy, nil},
		{r.surf, opSurfaceAttach, n().U32(puffer).U32(0).U32(0)},
		{r.surf, opSurfaceDamage, n().U32(0).U32(0).U32(uint32(r.b)).U32(uint32(r.h))},
		{r.surf, opSurfaceCommit, nil},
	} {
		if err := r.v.Sende(s.obj, s.op, s.m); err != nil {
			return err
		}
	}
	return nil
}

// ereignis rollt bei einem senkrechten Rad-Ereignis über der Fläche und meldet den Tastaturfokus („rollflaeche:
// tastatur an/weg“, F-1618: nimmt die Plakette der Seite den Fokus?).
func (r *rollflaeche) ereignis(ev wlwire.Ereignis) error {
	if r.puffer[ev.Obj] && ev.Op == evBufferRelease { // der Compositor braucht den Puffer nicht mehr
		delete(r.puffer, ev.Obj)
		return r.v.Sende(ev.Obj, opBufferDestroy, nil)
	}
	if ev.Obj == r.tast {
		switch ev.Op {
		case evKeyboardKeymap:
			if fd, err := r.v.NimmFD(); err == nil {
				unix.Close(fd)
			}
		case evKeyboardEnter:
			r.melde("rollflaeche: tastatur an")
		case evKeyboardLeave:
			r.melde("rollflaeche: tastatur weg")
		}
		return nil
	}
	if ev.Obj != r.zeig || ev.Op != evPointerAxis {
		return nil
	}
	l := wlwire.Leser{B: ev.Args}
	_, achse, wert := l.U32(), l.U32(), int32(l.U32())
	if l.Err != nil || achse != 0 {
		return nil
	}
	r.rest += float64(wert) / 256 * pixelJeRadEinheit
	schritt := int(r.rest)
	r.rest -= float64(schritt)
	neu := min(max(r.versatz+schritt, 0), r.seite.Rect.Dy()-r.h)
	if neu == r.versatz {
		return nil
	}
	r.versatz = neu
	r.melde("rollflaeche: versatz %d", neu)
	return r.zeichne()
}

// lies verarbeitet Ereignisse, bis die Verbindung endet.
func (r *rollflaeche) lies() {
	for {
		ev, err := r.v.Lies()
		if err == nil {
			err = wlwire.PruefeDisplay(ev)
		}
		if err == nil {
			err = r.ereignis(ev)
		}
		if err != nil {
			r.melde("rollflaeche: %v", err)
			return
		}
	}
}

func (r *rollflaeche) melde(format string, a ...any) {
	r.mu.Lock()
	defer r.mu.Unlock()
	fmt.Fprintf(r.aus, format+"\n", a...)
}

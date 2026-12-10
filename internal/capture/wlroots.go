// SPDX-License-Identifier: GPL-3.0-or-later

package capture

import (
	"context"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"math"
	"os"
	"time"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/sys/unix"

	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/wloutputs"
	"github.com/Andiministrator/schnapp/internal/wlwire"
)

// Quelle wlroots (ADR-0080): Aufnahme über die Wayland-Protokolle ext-image-copy-capture-v1 (zuerst) oder
// wlr-screencopy-unstable-v1, in reinem Go über internal/wlwire, Puffer über wl_shm mit einem memfd.

// Schnittstellen der Registry.
const (
	globalExtQuelle = "ext_output_image_capture_source_manager_v1"
	globalShm       = "wl_shm"
)

// Opcodes und Ereignisse (Reihenfolge der Deklaration in den XML-Dateien; ext aus wayland-protocols 1.4x,
// wlr-screencopy v3 aus wlr-protocols, knowledge/sources-visited.md).
const (
	opShmCreatePool     = 0 // wl_shm.create_pool(new_id, fd, size)
	opPoolCreateBuffer  = 0 // wl_shm_pool.create_buffer(new_id, offset, width, height, stride, format)
	opPoolDestroy       = 1
	opBufferDestroy     = 0
	opExtQuelleErzeuge  = 0 // ext_output_image_capture_source_manager_v1.create_source(new_id, output)
	opExtQuelleZerstoer = 0 // ext_image_capture_source_v1.destroy
	opExtSitzung        = 0 // ext_image_copy_capture_manager_v1.create_session(new_id, source, options)
	opSitzungFrame      = 0 // ext_image_copy_capture_session_v1.create_frame(new_id)
	opSitzungZerstoer   = 1
	opFrameZerstoer     = 0 // ext_image_copy_capture_frame_v1.destroy
	opFramePuffer       = 1 // attach_buffer(buffer)
	opFrameSchaden      = 2 // damage_buffer(x, y, width, height)
	opFrameAufnehmen    = 3 // capture
	evSitzungGroesse    = 0 // buffer_size(width, height)
	evSitzungFormat     = 1 // shm_format(format)
	evSitzungFertig     = 4 // done
	evSitzungGestoppt   = 5 // stopped
	evFrameDrehung      = 0 // transform(transform)
	evFrameBereit       = 3 // ready
	evFrameGescheitert  = 4 // failed(reason)
	extMitZeiger        = 1 // options: paint_cursors
	extGrundPuffer      = 1 // failure_reason: buffer_constraints

	opWlrAufnahme       = 0 // zwlr_screencopy_manager_v1.capture_output(new_id frame, int overlay_cursor, output)
	opWlrKopiere        = 0 // zwlr_screencopy_frame_v1.copy(buffer)
	opWlrZerstoer       = 1 // zwlr_screencopy_frame_v1.destroy
	evWlrPuffer         = 0 // buffer(format, width, height, stride)
	evWlrFlags          = 1 // flags(flags)
	evWlrBereit         = 2 // ready(tv_sec_hi, tv_sec_lo, tv_nsec)
	evWlrGescheitert    = 3 // failed
	evWlrPufferFertig   = 6 // buffer_done, ab Version 3
	wlrYUmgekehrt       = 1 // flags: y_invert
	wlrVersionPufferEnd = 3
)

// wl_shm-Formate (little-endian, ADR-0080 Punkt 2), in der Reihenfolge der Vorliebe.
const (
	shmXRGB8888 = 1
	shmARGB8888 = 0
	shmXBGR8888 = 0x34324258
	shmABGR8888 = 0x34324241
)

var shmVorliebe = []uint32{shmXRGB8888, shmARGB8888, shmXBGR8888, shmABGR8888}

// Erkennbare Fehler der Quelle wlroots.
var (
	// ErrWlrootsFormat: Der Compositor bietet keines der vier Pixelformate an.
	ErrWlrootsFormat = errors.New("capture: no supported pixel format")
	// ErrWlrootsAufnahme: Der Compositor meldet ein Scheitern der Aufnahme oder einen ungültigen Puffer.
	ErrWlrootsAufnahme = errors.New("capture: compositor failed to capture")
)

// wlrootsFehler trägt eine übersetzte Meldung und gilt für errors.Is als sentinel.
type wlrootsFehler struct {
	sentinel error
	ursache  error
}

func (f *wlrootsFehler) Error() string {
	switch f.sentinel {
	case ErrWlrootsFormat:
		return i18n.T("The compositor offers no pixel format Schnapp can read.")
	case ErrKeinAktiverBildschirm:
		return i18n.T("This desktop does not tell which screen is active. Name a screen or capture all screens.")
	case ErrUnbekannterBildschirm:
		return i18n.T("The desktop does not report this screen.")
	case ErrLageUnpassend:
		return i18n.T("Not every monitor reports a unique name and position, so the screens cannot be put together. Capture a single screen instead.")
	default:
		return i18n.T("The compositor could not capture the screen.")
	}
}

func (f *wlrootsFehler) Is(ziel error) bool { return ziel == f.sentinel }
func (f *wlrootsFehler) Unwrap() error      { return f.ursache }

// Wlroots ist die Aufnahmeschicht über die Wayland-Protokolle (ADR-0080). Eine Verbindung je Quelle; Aufrufe laufen
// nacheinander.
type Wlroots struct {
	v        *wlwire.Verbindung
	shm      uint32
	ext      bool
	extKopie uint32 // ext_image_copy_capture_manager_v1
	extQuell uint32 // ext_output_image_capture_source_manager_v1
	wlr      uint32 // zwlr_screencopy_manager_v1
	wlrVer   uint32
	ausgaben []wloutputs.Ausgabe
	lageErr  error // nicht nil: nicht jeder Monitor hat eine eindeutige Lage (für Alle)
	kaputt   error // die Verbindung ist mitten in einer Nachricht abgebrochen: jeder weitere Aufruf scheitert
}

// verbindeWayland ist die Naht zum Compositor (Tests geben ein Socketpaar).
var verbindeWayland = wlwire.Verbinde

// NeuWlroots verbindet mit dem Compositor und bindet wl_shm, die Ausgänge und das Aufnahmeprotokoll.
func NeuWlroots() (*Wlroots, error) {
	v, err := verbindeWayland()
	if err != nil {
		return nil, fmt.Errorf("capture: %w", err)
	}
	w, err := oeffneWlroots(v, ErkennFrist)
	if err != nil {
		v.Close()
		return nil, err
	}
	return w, nil
}

func oeffneWlroots(v *wlwire.Verbindung, frist time.Duration) (*Wlroots, error) {
	if err := v.SetWriteDeadline(time.Now().Add(3 * frist)); err != nil {
		return nil, err
	}
	defer v.SetWriteDeadline(time.Time{})
	registry, gl, as, err := wloutputs.LiesAusgaben(v, frist)
	if err != nil {
		return nil, fmt.Errorf("capture: %w", err)
	}
	// LiesAusgaben setzt die Schreibfrist am Ende zurück; Binds und Rundlauf hier brauchen sie wieder (Kritik K-10).
	if err := v.SetWriteDeadline(time.Now().Add(3 * frist)); err != nil {
		return nil, err
	}
	finde := func(schnitt string) *wloutputs.Global {
		for i := range gl {
			if gl[i].Schnitt == schnitt {
				return &gl[i]
			}
		}
		return nil
	}
	bind := func(g *wloutputs.Global, version uint32) (uint32, error) {
		return v.Bind(registry, wlwire.Global{Name: g.Name, Version: g.Version}, g.Schnitt, min(g.Version, version))
	}
	w := &Wlroots{v: v, ausgaben: as}
	shm := finde(globalShm)
	if shm == nil {
		return nil, &wlrootsFehler{sentinel: ErrWlrootsAufnahme, ursache: errors.New("wl_shm fehlt")}
	}
	if w.shm, err = bind(shm, 1); err != nil {
		return nil, err
	}
	// ext nur mit der Quelle je Ausgang (ADR-0080 Punkt 1), sonst wlr-screencopy.
	if k, q := finde(globalExtKopie), finde(globalExtQuelle); k != nil && q != nil && !nurScreencopy {
		w.ext = true
		if w.extKopie, err = bind(k, 1); err != nil {
			return nil, err
		}
		if w.extQuell, err = bind(q, 1); err != nil {
			return nil, err
		}
	} else if m := finde(globalWlrKopie); m != nil {
		w.wlrVer = min(m.Version, 3)
		if w.wlr, err = bind(m, 3); err != nil {
			return nil, err
		}
	} else {
		return nil, &schichtFehler{sentinel: ErrSchichtFehlt, schicht: SchichtWlroots}
	}
	// Ein Rundlauf: Bind-Fehler (Protokollfehler) kommen hier, nicht mitten in der ersten Aufnahme.
	if err := v.Rundlauf(frist, func(wlwire.Ereignis) error { return nil }); err != nil {
		return nil, fmt.Errorf("capture: %w", err)
	}
	if _, err := lagenVon(as); err != nil {
		w.lageErr = err
	}
	return w, nil
}

// nurScreencopy erzwingt wlr-screencopy auch dort, wo ext da ist (Probe beider Wege im selben Compositor; Tests).
var nurScreencopy = os.Getenv("SCHNAPP_WLR_SCREENCOPY") == "1"

// Close gibt die Verbindung frei.
func (w *Wlroots) Close() error { return w.v.Close() }

// ausgabe sucht den Monitor name; doppelt benannte gelten als unbekannt.
func (w *Wlroots) ausgabe(name string) (wloutputs.Ausgabe, bool) {
	var treffer []wloutputs.Ausgabe
	for _, a := range w.ausgaben {
		if a.Name == name && name != "" {
			treffer = append(treffer, a)
		}
	}
	if len(treffer) != 1 {
		return wloutputs.Ausgabe{}, false
	}
	return treffer[0], true
}

// Bildschirm nimmt den Ausgang name in Originalauflösung auf (ADR-0080 Punkt 4).
func (w *Wlroots) Bildschirm(ctx context.Context, name string, opt Optionen) (*Bild, error) {
	a, ok := w.ausgabe(name)
	if !ok {
		return nil, &wlrootsFehler{sentinel: ErrUnbekannterBildschirm}
	}
	b, err := w.nimm(ctx, a, opt)
	if err != nil {
		return nil, err
	}
	skala := a.Skala
	if skala <= 0 {
		skala = 1
	}
	return &Bild{Pixel: b, Skala: skala, Bildschirm: a.Name}, nil
}

// AktiverBildschirm: bei einem Monitor dieser; bei mehreren verrät das Protokoll nicht, welcher aktiv ist (Punkt 4).
func (w *Wlroots) AktiverBildschirm(ctx context.Context, opt Optionen) (*Bild, error) {
	if len(w.ausgaben) != 1 {
		return nil, &wlrootsFehler{sentinel: ErrKeinAktiverBildschirm}
	}
	return w.einziger(ctx, opt)
}

// einziger nimmt den einzigen Ausgang über sein Objekt auf, auch ohne Namen (Kritik 10.12. K-10).
func (w *Wlroots) einziger(ctx context.Context, opt Optionen) (*Bild, error) {
	a := w.ausgaben[0]
	b, err := w.nimm(ctx, a, opt)
	if err != nil {
		return nil, err
	}
	skala := a.Skala
	if skala <= 0 {
		skala = 1
	}
	return &Bild{Pixel: b, Skala: skala, Bildschirm: a.Name}, nil
}

// Fenster gibt es über diese Schicht nicht (ADR-0080 Punkt 5); die Aufrufer grauen den Eintrag vorher aus.
func (w *Wlroots) Fenster(context.Context, Optionen) (*Bild, error) {
	return nil, errors.New(Erkannt{Schicht: SchichtWlroots}.OhneFenster())
}

// Alle setzt alle Ausgänge an ihrer logischen Lage zusammen, in der größten Skala (wie KWins CaptureWorkspace).
func (w *Wlroots) Alle(ctx context.Context, opt Optionen) (*Bild, error) {
	if len(w.ausgaben) == 1 {
		return w.einziger(ctx, opt)
	}
	if w.lageErr != nil || len(w.ausgaben) == 0 {
		return nil, &wlrootsFehler{sentinel: ErrLageUnpassend, ursache: w.lageErr}
	}
	huelle := w.ausgaben[0].Bereich
	skala := 1.0
	for _, a := range w.ausgaben {
		huelle = huelle.Union(a.Bereich)
		skala = max(skala, a.Skala)
	}
	pix := func(v int) int { return int(math.Round(float64(v) * skala)) }
	if int64(pix(huelle.Dx()))*int64(pix(huelle.Dy()))*4 > MaxBytes || pix(huelle.Dx()) > MaxSeite || pix(huelle.Dy()) > MaxSeite {
		return nil, &wlrootsFehler{sentinel: ErrWlrootsAufnahme, ursache: errors.New("Gesamtbild zu groß")}
	}
	// Erst alle aufnehmen, dann setzen: Die Größe des Gesamtbilds folgt aus den echten Puffern. Der Anfang jedes Monitors
	// wird abgerundet, nicht gerundet: Bei gebrochener Skala (logisch 1707 bei 1,5 für 2560 Pixel) läge B sonst bei 2561
	// und Spalte 2560 bliebe durchsichtig (Kritik Abschluss S19 K-3, F-1675). Abgerundet stoßen die Monitore lückenlos
	// aneinander; ein Überlappen um ein Pixel überdeckt höchstens eine Randspalte.
	anfang := func(v int) int { return int(math.Floor(float64(v)*skala + 1e-9)) }
	type teil struct {
		b      *image.NRGBA
		dort   image.Rectangle
		gleich bool // 1:1 setzen
	}
	var teile []teil
	var groesse image.Rectangle
	for _, a := range w.ausgaben {
		b, err := w.nimm(ctx, a, opt)
		if err != nil {
			return nil, err
		}
		r := a.Bereich.Sub(huelle.Min)
		ecke := image.Pt(anfang(r.Min.X), anfang(r.Min.Y))
		gerechnet := image.Rect(pix(r.Min.X), pix(r.Min.Y), pix(r.Max.X), pix(r.Max.Y))
		// Gleiche Skala: 1:1 an seinen Platz, auch wenn die gerundete logische Größe mal Skala um ein Pixel abweicht
		// (gebrochene Skala, Kritik 10.12. K-2); nur eine kleinere Skala wird hochgerechnet.
		t := teil{b: b, gleich: a.Skala == skala || gerechnet.Size() == b.Rect.Size()}
		if t.gleich {
			t.dort = image.Rectangle{Min: ecke, Max: ecke.Add(b.Rect.Size())}
		} else {
			t.dort = image.Rectangle{Min: ecke, Max: ecke.Add(gerechnet.Size())}
		}
		teile = append(teile, t)
		groesse = groesse.Union(t.dort)
	}
	if int64(groesse.Max.X)*int64(groesse.Max.Y)*4 > MaxBytes || groesse.Max.X > MaxSeite || groesse.Max.Y > MaxSeite {
		return nil, &wlrootsFehler{sentinel: ErrWlrootsAufnahme, ursache: errors.New("Gesamtbild zu groß")}
	}
	ziel := image.NewNRGBA(image.Rect(0, 0, groesse.Max.X, groesse.Max.Y))
	for _, t := range teile {
		if t.gleich {
			draw.Draw(ziel, t.dort, t.b, image.Point{}, draw.Src)
		} else { // kleinere Skala: hochrechnen wie KWin
			xdraw.CatmullRom.Scale(ziel, t.dort, t.b, t.b.Rect, xdraw.Src, nil)
		}
	}
	return &Bild{Pixel: ziel, Skala: skala}, nil
}

// lagenVon prüft, ob jeder Ausgang einen eindeutigen Namen und eine logische Größe hat.
func lagenVon(as []wloutputs.Ausgabe) ([]wloutputs.Ausgabe, error) {
	anzahl := map[string]int{}
	for _, a := range as {
		anzahl[a.Name]++
	}
	for _, a := range as {
		if a.Name == "" || anzahl[a.Name] > 1 || a.Bereich.Empty() {
			return nil, wloutputs.ErrLagenUnvollstaendig
		}
	}
	return as, nil
}

// nimm nimmt einen Ausgang auf: Frist wie bei KWin, Abbruch über ctx; ein abgebrochener Aufruf hinterlässt eine
// Verbindung mitten im Protokoll, danach scheitert jeder weitere.
func (w *Wlroots) nimm(ctx context.Context, a wloutputs.Ausgabe, opt Optionen) (*image.NRGBA, error) {
	if w.kaputt != nil {
		return nil, w.kaputt
	}
	if err := ctx.Err(); err != nil { // schon abgebrochen: nichts gesendet, die Verbindung bleibt brauchbar (K-5)
		return nil, err
	}
	frist := time.Now().Add(zeitgrenze)
	if d, ok := ctx.Deadline(); ok && d.Before(frist) {
		frist = d
	}
	if err := w.v.SetDeadline(frist); err != nil {
		return nil, err
	}
	gelaufen := make(chan struct{})
	stopp := context.AfterFunc(ctx, func() { _ = w.v.SetDeadline(time.Unix(1, 0)); close(gelaufen) })
	defer func() {
		// Läuft die AfterFunc schon, erst auf sie warten: sonst setzte sie die Frist nach dem Zurücksetzen und träfe
		// den nächsten Aufruf (Kritik 10.12. K-5).
		if !stopp() {
			<-gelaufen
		}
		_ = w.v.SetDeadline(time.Time{})
	}()
	var b *image.NRGBA
	var err error
	if w.ext {
		b, err = w.nimmExt(a, opt)
		if errors.Is(err, errPufferNeu) { // buffer_constraints: einmal mit neuem Puffer (ADR-0080 Punkt 3)
			b, err = w.nimmExt(a, opt)
		}
	} else {
		b, err = w.nimmWlr(a, opt)
	}
	if err != nil {
		var wf *wlrootsFehler
		if !errors.As(err, &wf) { // Leitungs- oder Fristfehler: Protokollstand unbekannt
			if ctx.Err() != nil {
				err = ctx.Err()
			}
			w.kaputt = fmt.Errorf("capture: %w", err)
			return nil, w.kaputt
		}
		if errors.Is(err, errPufferNeu) {
			return nil, &wlrootsFehler{sentinel: ErrWlrootsAufnahme, ursache: err}
		}
		return nil, err
	}
	return b, nil
}

// errPufferNeu: ext meldet failed mit buffer_constraints.
var errPufferNeu = &wlrootsFehler{sentinel: ErrWlrootsAufnahme, ursache: errors.New("buffer_constraints")}

// warte liest Ereignisse, bis je fertig meldet; wl_display.error beendet mit Fehler.
func (w *Wlroots) warte(je func(e wlwire.Ereignis, l *wlwire.Leser) (bool, error)) error {
	for {
		e, err := w.v.Lies()
		if err != nil {
			return err
		}
		if err := wlwire.PruefeDisplay(e); err != nil {
			return err
		}
		l := &wlwire.Leser{B: e.Args}
		fertig, err := je(e, l)
		if err == nil && l.Err != nil {
			err = l.Err
		}
		if err != nil || fertig {
			return err
		}
	}
}

// nimmExt: Quelle, Sitzung, Bedingungen bis done, Puffer, Frame, capture, transform und ready oder failed.
func (w *Wlroots) nimmExt(a wloutputs.Ausgabe, opt Optionen) (*image.NRGBA, error) {
	v := w.v
	quelle, sitzung := v.NeueID(), v.NeueID()
	optionen := uint32(0)
	if opt.Mauszeiger {
		optionen = extMitZeiger
	}
	if err := v.Sende(w.extQuell, opExtQuelleErzeuge, new(wlwire.Nachricht).U32(quelle).U32(a.ID)); err != nil {
		return nil, err
	}
	defer v.Sende(quelle, opExtQuelleZerstoer, nil)
	if err := v.Sende(w.extKopie, opExtSitzung, new(wlwire.Nachricht).U32(sitzung).U32(quelle).U32(optionen)); err != nil {
		return nil, err
	}
	defer v.Sende(sitzung, opSitzungZerstoer, nil)
	var breite, hoehe uint32
	var formate []uint32
	err := w.warte(func(e wlwire.Ereignis, l *wlwire.Leser) (bool, error) {
		if e.Obj != sitzung {
			return false, nil
		}
		switch e.Op {
		case evSitzungGroesse:
			breite, hoehe = l.U32(), l.U32()
		case evSitzungFormat:
			formate = append(formate, l.U32())
		case evSitzungFertig:
			return true, nil
		case evSitzungGestoppt:
			return false, &wlrootsFehler{sentinel: ErrWlrootsAufnahme, ursache: errors.New("Sitzung gestoppt")}
		}
		return false, nil
	})
	if err != nil {
		return nil, err
	}
	format, ok := waehleFormat(formate)
	if !ok {
		return nil, &wlrootsFehler{sentinel: ErrWlrootsFormat, ursache: fmt.Errorf("Formate %#x", formate)}
	}
	p, err := w.puffer(int(breite), int(hoehe), int(breite)*4, format)
	if err != nil {
		return nil, err
	}
	defer p.zu(v)
	frame := v.NeueID()
	if err := v.Sende(sitzung, opSitzungFrame, new(wlwire.Nachricht).U32(frame)); err != nil {
		return nil, err
	}
	defer v.Sende(frame, opFrameZerstoer, nil)
	for _, n := range []struct {
		op uint16
		m  *wlwire.Nachricht
	}{
		{opFramePuffer, new(wlwire.Nachricht).U32(p.id)},
		{opFrameSchaden, new(wlwire.Nachricht).U32(0).U32(0).U32(breite).U32(hoehe)},
		{opFrameAufnehmen, nil},
	} {
		if err := v.Sende(frame, n.op, n.m); err != nil {
			return nil, err
		}
	}
	drehung := uint32(0)
	err = w.warte(func(e wlwire.Ereignis, l *wlwire.Leser) (bool, error) {
		if e.Obj != frame {
			return false, nil
		}
		switch e.Op {
		case evFrameDrehung:
			drehung = l.U32()
		case evFrameBereit:
			return true, nil
		case evFrameGescheitert:
			if l.U32() == extGrundPuffer {
				return false, errPufferNeu
			}
			return false, &wlrootsFehler{sentinel: ErrWlrootsAufnahme, ursache: errors.New("failed")}
		}
		return false, nil
	})
	if err != nil {
		return nil, err
	}
	roh, err := p.lies()
	if err != nil {
		return nil, err
	}
	return richte(roh, int(breite), int(hoehe), int(breite)*4, format, false, drehung), nil
}

// nimmWlr: capture_output, buffer (bis buffer_done ab v3), Puffer, copy, flags und ready oder failed. Die Drehung
// kommt aus wl_output.geometry: Der Puffer steht wie der Bildspeicher des Ausgangs.
func (w *Wlroots) nimmWlr(a wloutputs.Ausgabe, opt Optionen) (*image.NRGBA, error) {
	v := w.v
	frame := v.NeueID()
	zeiger := uint32(0)
	if opt.Mauszeiger {
		zeiger = 1
	}
	if err := v.Sende(w.wlr, opWlrAufnahme, new(wlwire.Nachricht).U32(frame).U32(zeiger).U32(a.ID)); err != nil {
		return nil, err
	}
	defer v.Sende(frame, opWlrZerstoer, nil)
	type angebot struct{ format, breite, hoehe, zeile uint32 }
	var angebote []angebot
	err := w.warte(func(e wlwire.Ereignis, l *wlwire.Leser) (bool, error) {
		if e.Obj != frame {
			return false, nil
		}
		switch e.Op {
		case evWlrPuffer:
			angebote = append(angebote, angebot{l.U32(), l.U32(), l.U32(), l.U32()})
			return w.wlrVer < wlrVersionPufferEnd, nil // vor v3 kommt genau ein buffer
		case evWlrPufferFertig:
			return true, nil
		case evWlrGescheitert:
			return false, &wlrootsFehler{sentinel: ErrWlrootsAufnahme, ursache: errors.New("failed")}
		}
		return false, nil
	})
	if err != nil {
		return nil, err
	}
	var formate []uint32
	for _, an := range angebote {
		formate = append(formate, an.format)
	}
	format, ok := waehleFormat(formate)
	if !ok {
		return nil, &wlrootsFehler{sentinel: ErrWlrootsFormat, ursache: fmt.Errorf("Formate %#x", formate)}
	}
	var gew angebot
	for _, an := range angebote {
		if an.format == format {
			gew = an
			break
		}
	}
	p, err := w.puffer(int(gew.breite), int(gew.hoehe), int(gew.zeile), format)
	if err != nil {
		return nil, err
	}
	defer p.zu(v)
	if err := v.Sende(frame, opWlrKopiere, new(wlwire.Nachricht).U32(p.id)); err != nil {
		return nil, err
	}
	flags := uint32(0)
	err = w.warte(func(e wlwire.Ereignis, l *wlwire.Leser) (bool, error) {
		if e.Obj != frame {
			return false, nil
		}
		switch e.Op {
		case evWlrFlags:
			flags = l.U32()
		case evWlrBereit:
			return true, nil
		case evWlrGescheitert:
			return false, &wlrootsFehler{sentinel: ErrWlrootsAufnahme, ursache: errors.New("failed")}
		}
		return false, nil
	})
	if err != nil {
		return nil, err
	}
	roh, err := p.lies()
	if err != nil {
		return nil, err
	}
	return richte(roh, int(gew.breite), int(gew.hoehe), int(gew.zeile), format, flags&wlrYUmgekehrt != 0, a.Drehung), nil
}

// waehleFormat nimmt das erste Format aus shmVorliebe, das angeboten ist.
func waehleFormat(angeboten []uint32) (uint32, bool) {
	for _, f := range shmVorliebe {
		for _, a := range angeboten {
			if a == f {
				return f, true
			}
		}
	}
	return 0, false
}

// shmPuffer ist ein wl_buffer über einem memfd.
type shmPuffer struct {
	id      uint32
	datei   *os.File
	groesse int
}

// puffer legt einen memfd an und daraus einen wl_buffer; prüft Größe und Zeilenlänge (ADR-0080 Punkt 3).
func (w *Wlroots) puffer(breite, hoehe, zeile int, format uint32) (*shmPuffer, error) {
	if breite <= 0 || hoehe <= 0 || breite > MaxSeite || hoehe > MaxSeite || zeile < breite*4 ||
		int64(zeile)*int64(hoehe) > MaxBytes {
		return nil, &wlrootsFehler{sentinel: ErrWlrootsAufnahme,
			ursache: fmt.Errorf("Puffer %d×%d, Zeile %d", breite, hoehe, zeile)}
	}
	groesse := zeile * hoehe
	fd, err := unix.MemfdCreate("schnapp-aufnahme", unix.MFD_CLOEXEC)
	if err != nil {
		return nil, err
	}
	datei := os.NewFile(uintptr(fd), "memfd")
	if err := datei.Truncate(int64(groesse)); err != nil {
		datei.Close()
		return nil, err
	}
	v := w.v
	pool, puffer := v.NeueID(), v.NeueID()
	if err := v.Sende(w.shm, opShmCreatePool, new(wlwire.Nachricht).U32(pool).FD(fd).U32(uint32(groesse))); err != nil {
		datei.Close()
		return nil, err
	}
	err = v.Sende(pool, opPoolCreateBuffer, new(wlwire.Nachricht).U32(puffer).U32(0).U32(uint32(breite)).
		U32(uint32(hoehe)).U32(uint32(zeile)).U32(format))
	_ = v.Sende(pool, opPoolDestroy, nil) // der Puffer hält den Speicher
	if err != nil {
		datei.Close()
		return nil, err
	}
	return &shmPuffer{id: puffer, datei: datei, groesse: groesse}, nil
}

func (p *shmPuffer) lies() ([]byte, error) {
	b := make([]byte, p.groesse)
	if _, err := p.datei.ReadAt(b, 0); err != nil {
		return nil, fmt.Errorf("capture: memfd lesen: %w", err)
	}
	return b, nil
}

func (p *shmPuffer) zu(v *wlwire.Verbindung) {
	_ = v.Sende(p.id, opBufferDestroy, nil)
	p.datei.Close()
}

// richte wandelt den Puffer in ein deckendes NRGBA, wie es auf dem Monitor steht: erst y_invert (screencopy), dann
// die Umkehrung von drehung (wl_output.transform, die der Compositor auf den Puffer angewandt hat). Die Pixel sind
// deckend (Bildschirm); ein Alphakanal im Format zählt nicht. Bytes little-endian: XRGB/ARGB als B, G, R, X;
// XBGR/ABGR als R, G, B, X.
func richte(roh []byte, breite, hoehe, zeile int, format uint32, yUmgekehrt bool, drehung uint32) *image.NRGBA {
	rgb := format == shmXBGR8888 || format == shmABGR8888
	drehung &= 7
	lb, lh := breite, hoehe // logische Größe
	if drehung&1 == 1 {
		lb, lh = hoehe, breite
	}
	ziel := image.NewNRGBA(image.Rect(0, 0, lb, lh))
	for y := range lh {
		for x := range lb {
			px, py := pufferOrt(x, y, lb, lh, drehung)
			if yUmgekehrt {
				py = hoehe - 1 - py
			}
			q := roh[py*zeile+px*4:]
			o := ziel.PixOffset(x, y)
			if rgb {
				ziel.Pix[o], ziel.Pix[o+1], ziel.Pix[o+2] = q[0], q[1], q[2]
			} else {
				ziel.Pix[o], ziel.Pix[o+1], ziel.Pix[o+2] = q[2], q[1], q[0]
			}
			ziel.Pix[o+3] = 0xff
		}
	}
	return ziel
}

// pufferOrt ist der Ort im Puffer zum logischen Punkt (x, y) eines Bilds der Größe lb × lh unter wl_output.transform
// t: erst spiegeln (4 bis 7, an der senkrechten Achse), dann um t&3 mal 90° gegen den Uhrzeigersinn drehen.
func pufferOrt(x, y, lb, lh int, t uint32) (int, int) {
	if t >= 4 {
		x = lb - 1 - x
	}
	switch t & 3 {
	case 1:
		return y, lb - 1 - x
	case 2:
		return lb - 1 - x, lh - 1 - y
	case 3:
		return lh - 1 - y, x
	}
	return x, y
}

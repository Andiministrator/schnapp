// SPDX-License-Identifier: GPL-3.0-or-later

// Package countdown zeigt den Countdown einer verzögerten Aufnahme sichtbar über dem gewählten Ziel (ADR-0042
// Nachtrag 3): eine Plakette mit Ring und herunterzählenden Sekunden, dazu ein Rahmen um den Bereich. Beides sind
// Flächen von zwlr_layer_shell_v1 auf der Ebene overlay, ohne Tastaturfokus, in reinem Go über internal/wlwire (wie
// wlclip), ohne Gio und ohne Fenster im Fenstermanager. Vor der Aufnahme werden die Flächen durchsichtig, erst danach
// zerstört (Close).
//
// Dieselbe Plakette zeigt bei der Scroll-Aufnahme (ADR-0073 Punkte 5 und 7) die bisherige Höhe in Pixeln
// (ZeigeScroll): immer außerhalb des aufgenommenen Bereichs, ohne Rahmen, mit exklusiver Tastatur für Esc.
package countdown

import (
	"errors"
	"fmt"
	"image"
	"math"
	"os"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/unix"

	"github.com/Andiministrator/schnapp/internal/wloutputs"
	"github.com/Andiministrator/schnapp/internal/wlwire"
)

// Opcodes und Ereignisse der benutzten Schnittstellen (wayland.xml, wlr-layer-shell-unstable-v1.xml,
// xdg-output-unstable-v1.xml, viewporter.xml).
const (
	opCompositorCreateSurface = 0
	opCompositorCreateRegion  = 1
	opRegionDestroy           = 0
	opSurfaceAttach           = 1
	opSurfaceDamage           = 2
	opSurfaceFrame            = 3
	opSurfaceSetInputRegion   = 5
	opSurfaceCommit           = 6
	opSurfaceSetBufferScale   = 8
	opShmCreatePool           = 0
	opPoolCreateBuffer        = 0
	opSeatGetPointer          = 0
	opSeatGetKeyboard         = 1
	opViewporterGetViewport   = 1
	opViewportSetDestination  = 2
	opLayerShellGetSurface    = 0
	opLayerSurfaceSetSize     = 0
	opLayerSurfaceSetAnchor   = 1
	opLayerSurfaceSetExklusiv = 2
	opLayerSurfaceSetMargin   = 3
	opLayerSurfaceSetTastatur = 4
	opLayerSurfaceAck         = 6
	opXdgManagerGetXdgOutput  = 1
	opFormManagerGetPointer   = 1 // wp_cursor_shape_manager_v1.get_pointer
	opFormGeraetSetShape      = 1 // wp_cursor_shape_device_v1.set_shape
	formZeiger                = 4 // wp_cursor_shape_device_v1.shape: pointer (Hand: die Plakette ist ein Knopf)
	formStandard              = 1 // wp_cursor_shape_device_v1.shape: default (Pfeil)

	evOutputMode            = 1
	evOutputName            = 4
	evXdgLogicalSize        = 1
	evXdgName               = 3
	evLayerSurfaceConfigure = 0
	evLayerSurfaceClosed    = 1
	evBufferRelease         = 0
	evSeatFaehigkeiten      = 0
	seatZeiger              = 1
	seatTastatur            = 2
	evPointerEnter          = 0
	evPointerLeave          = 1
	evPointerButton         = 3
	evKeyboardKeymap        = 0
	evKeyboardKey           = 3
	tasteEsc                = 1 // evdev KEY_ESC
	tastaturExklusiv        = 1 // zwlr_layer_surface_v1.keyboard_interactivity: exclusive

	formatARGB8888 = 0
	ebeneOverlay   = 3
	ankerObenLinks = 1 | 4
	modusAktuell   = 1
	tasteGedrueckt = 1
)

// verbinde öffnet die Verbindung zum Compositor; Tests setzen einen nachgebauten ein.
var verbinde = wlwire.Verbinde

// aufbauFrist ist die längste Zeit für den ganzen Aufbau (alle Rundläufe zusammen); danach zählt der Aufrufer über
// die Benachrichtigung herunter (ADR-0042 Nachtrag 3 Punkt 5, Kritik A-6).
const aufbauFrist = 2 * time.Second

// Fristen beim Verschwinden (ADR-0042 Nachtrag 3 Punkt 4): höchstens so lange auf das Zeichnen des durchsichtigen
// Stands warten, danach noch nachlauf.
const (
	verschwindenFrist = 250 * time.Millisecond
	nachlauf          = 50 * time.Millisecond
)

// Grenzen gegen einen fehlerhaften Compositor.
const (
	maxGlobale  = 4096
	maxAusgaben = 64
)

// Fehler des Aufbaus; der Aufrufer zählt dann über die Benachrichtigung herunter (ADR-0042 Nachtrag 3 Punkt 5).
var (
	ErrFehlt       = errors.New("countdown: der Compositor bietet eine nötige Schnittstelle nicht an")
	ErrKeinAusgang = errors.New("countdown: Ausgang des Ziels nicht gefunden")
	ErrGeschlossen = errors.New("countdown: der Compositor hat die Fläche geschlossen")
	ErrUnpassend   = errors.New("countdown: Größe des Ausgangs unbekannt")
)

// Ziel ist, worüber der Countdown steht.
type Ziel struct {
	Monitor string // Name des Ausgangs (wl_output.name), wie KWin ihn bei der Aufnahme nennt
	// Bereich in physischen Pixeln des Monitorbilds; leer heißt: der ganze Monitor, dann ohne Rahmen.
	Bereich image.Rectangle
}

// Anzeige ist ein laufender Countdown auf dem Bildschirm. Alle Methoden laufen in einer Goroutine.
type Anzeige struct {
	v   *wlwire.Verbindung
	ein chan wlwire.Ereignis
	tot chan error // bekommt den Lesefehler, einmal
	// fertig schließt anhalten; die Lese-Goroutine endet dann, auch wenn niemand mehr abholt.
	fertig chan struct{}
	// liesEnde schließt die Lese-Goroutine, wenn sie endet; angehalten: anhalten lief schon.
	liesEnde   chan struct{}
	angehalten bool

	compositor, shm, viewporter uint32
	faktor                      float64 // physische Pixel je logischem Pixel beim Zeichnen
	ganzzahlig                  int     // Pufferskala ohne Viewporter, sonst 0

	plakette, rahmen flaeche
	seite            int // Seite der Plakette in physischen Pixeln
	puffer           [2]puffer
	zeiger           uint32 // wl_pointer
	zeigerForm       uint32 // wp_cursor_shape_device_v1 am Zeiger; 0: der Compositor bietet keine Zeigerformen
	ueber            uint32 // Fläche unter dem Zeiger
	ueberSerial      uint32 // Serial des Betretens von ueber (für set_shape)
	klick            bool
	weg              bool      // Verbindung verloren und geschlossen: nur noch warten
	wegSeit          time.Time // seit wann
	reduziert        bool
	diagnose         func(string, ...any)

	// Nur bei der Scroll-Anzeige (ZeigeScroll):
	scroll     bool
	selbst     bool   // Scroll-Plakette mit Maus statt Pfeil (Optionen.Selbst)
	tastatur   uint32 // wl_keyboard; 0: keine Tastatur am Sitz oder Countdown
	esc        bool   // Esc gedrückt
	ueberlappt bool   // die Plakette fand keinen Platz außerhalb des Bereichs
	verborgen  bool   // seit Verbirg durchsichtig; Hoehe zeichnet dann nicht
	hoehe      int    // zuletzt gemeldete Höhe
	gezeigt    int    // Höhe auf dem zuletzt gezeichneten Bild
	letzter    int    // Index des Puffers mit dem zuletzt gezeichneten Bild
}

type flaeche struct {
	surface, layer, viewport uint32
	logisch                  image.Point // Größe in logischen Pixeln
	durchsichtig             uint32      // Puffer 1×1, ganz durchsichtig
	speicher                 []byte      // mmap des Pools
}

type puffer struct {
	id     uint32
	offset int
	frei   bool
}

// Optionen steuern die Anzeige.
type Optionen struct {
	// Reduziert: keine Bewegung (Wachsen, Einblenden, gleitender Ring), siehe BewegungReduziert.
	Reduziert bool
	// Diagnose schreibt mit SCHNAPP_DEBUG; nil = still.
	Diagnose func(format string, a ...any)
	// Selbst: Scroll-Plakette, wenn der Nutzer selbst rollt (Maus statt Pfeil; nur ZeigeScroll).
	Selbst bool
}

// Zeige baut die Flächen über dem Ziel auf und zeichnet den ersten Stand (volle Zahl sek, voller Ring). Ein Fehler
// heißt: nichts ist zu sehen, der Aufrufer zählt anders herunter.
func Zeige(z Ziel, sek int, opt Optionen) (*Anzeige, error) {
	v, err := verbinde()
	if err != nil {
		return nil, err
	}
	a := &Anzeige{v: v, reduziert: opt.Reduziert, diagnose: opt.Diagnose}
	if a.diagnose == nil {
		a.diagnose = func(string, ...any) {}
	}
	if err := a.aufbauen(z, sek); err != nil {
		a.Close()
		return nil, err
	}
	return a, nil
}

type global struct {
	name, version uint32
	schnitt       string
}

type ausgabe struct {
	id, xdg             uint32
	name, xdgName       string
	breite, hoehe       int32
	logBreite, logHoehe int32
}

func (a *Anzeige) aufbauen(z Ziel, sek int) error {
	v := a.v
	// Eine Gesamtfrist über alle Rundläufe (Kritik A-6): Antwortet der Compositor träge, soll der Rückfall auf die
	// Benachrichtigung bald kommen, nicht nach vier vollen Fristen.
	ende := time.Now().Add(aufbauFrist)
	rest := func() time.Duration { return max(time.Millisecond, time.Until(ende)) }
	if err := v.SetWriteDeadline(ende); err != nil {
		return err
	}
	registry := v.NeueID()
	if err := v.Sende(wlwire.IDDisplay, wlwire.OpDisplayGetRegistry, new(wlwire.Nachricht).U32(registry)); err != nil {
		return err
	}
	var globale []global
	if err := v.Rundlauf(rest(), func(e wlwire.Ereignis) error {
		if e.Obj != registry || e.Op != wlwire.EvRegistryGlobal {
			return nil
		}
		l := wlwire.Leser{B: e.Args}
		g := global{name: l.U32(), schnitt: l.Str(), version: l.U32()}
		if l.Err != nil {
			return l.Err
		}
		if len(globale) >= maxGlobale {
			return fmt.Errorf("countdown: zu viele Globale")
		}
		globale = append(globale, g)
		return nil
	}); err != nil {
		return err
	}
	erstes := func(schnitt string) *global {
		for i := range globale {
			if globale[i].schnitt == schnitt {
				return &globale[i]
			}
		}
		return nil
	}
	bind := func(g *global, version uint32) (uint32, error) {
		return v.Bind(registry, wlwire.Global{Name: g.name, Version: g.version}, g.schnitt, min(version, g.version))
	}
	var fehlt []string
	for _, s := range []string{"wl_compositor", "wl_shm", "wl_seat", "zwlr_layer_shell_v1", "zxdg_output_manager_v1"} {
		if erstes(s) == nil {
			fehlt = append(fehlt, s)
		}
	}
	if len(fehlt) > 0 {
		return fmt.Errorf("%w: %v", ErrFehlt, fehlt)
	}
	var err error
	if a.compositor, err = bind(erstes("wl_compositor"), 4); err != nil {
		return err
	}
	if a.shm, err = bind(erstes("wl_shm"), 1); err != nil {
		return err
	}
	seat, err := bind(erstes("wl_seat"), 5)
	if err != nil {
		return err
	}
	shell, err := bind(erstes("zwlr_layer_shell_v1"), 3)
	if err != nil {
		return err
	}
	xdgm, err := bind(erstes("zxdg_output_manager_v1"), 3)
	if err != nil {
		return err
	}
	var formen uint32 // wp_cursor_shape_manager_v1 (F-1520): ohne ihn bleibt die Form des Compositors
	if g := erstes("wp_cursor_shape_manager_v1"); g != nil {
		if formen, err = bind(g, 1); err != nil {
			return err
		}
	}
	if g := erstes("wp_viewporter"); g != nil {
		if a.viewporter, err = bind(g, 1); err != nil {
			return err
		}
	}
	var ausgaben []*ausgabe
	for i := range globale {
		if globale[i].schnitt != "wl_output" {
			continue
		}
		if len(ausgaben) >= maxAusgaben {
			return fmt.Errorf("countdown: zu viele Ausgänge")
		}
		o := &ausgabe{}
		if o.id, err = bind(&globale[i], 4); err != nil {
			return err
		}
		o.xdg = v.NeueID()
		if err := v.Sende(xdgm, opXdgManagerGetXdgOutput, new(wlwire.Nachricht).U32(o.xdg).U32(o.id)); err != nil {
			return err
		}
		ausgaben = append(ausgaben, o)
	}
	zeigerDa := false // wl_seat.capabilities: Zeiger vorhanden (Kritik A-8; get_pointer ohne ist ein Protokollfehler)
	tastaturDa := false
	if err := v.Rundlauf(rest(), func(e wlwire.Ereignis) error {
		if e.Obj == seat && e.Op == evSeatFaehigkeiten {
			l := wlwire.Leser{B: e.Args}
			if f := l.U32(); l.Err == nil {
				zeigerDa = f&seatZeiger != 0
				tastaturDa = f&seatTastatur != 0
			}
		}
		for _, o := range ausgaben {
			l := wlwire.Leser{B: e.Args}
			switch {
			case e.Obj == o.id && e.Op == evOutputMode:
				flags, b, h := l.U32(), int32(l.U32()), int32(l.U32())
				if l.Err == nil && flags&modusAktuell != 0 {
					o.breite, o.hoehe = b, h
				}
			case e.Obj == o.id && e.Op == evOutputName:
				if s := l.Str(); l.Err == nil {
					o.name = s
				}
			case e.Obj == o.xdg && e.Op == evXdgLogicalSize:
				b, h := int32(l.U32()), int32(l.U32())
				if l.Err == nil {
					o.logBreite, o.logHoehe = b, h
				}
			case e.Obj == o.xdg && e.Op == evXdgName:
				if s := l.Str(); l.Err == nil {
					o.xdgName = s
				}
			}
		}
		return nil
	}); err != nil {
		return err
	}
	var ziel *ausgabe
	for _, o := range ausgaben {
		n := o.name
		if n == "" {
			n = o.xdgName
		}
		if n != z.Monitor {
			continue
		}
		if ziel != nil { // zwei gleichen Namens: unklar, welcher gemeint ist
			return fmt.Errorf("%w: %q doppelt", ErrKeinAusgang, z.Monitor)
		}
		ziel = o
	}
	if ziel == nil {
		return fmt.Errorf("%w: %q", ErrKeinAusgang, z.Monitor)
	}
	skala, ok := wloutputs.Skala(ziel.breite, ziel.hoehe, ziel.logBreite, ziel.logHoehe)
	if !ok {
		return ErrUnpassend
	}
	logGroesse := image.Pt(int(ziel.logBreite), int(ziel.logHoehe))
	a.faktor = skala
	if a.viewporter == 0 {
		a.ganzzahlig = max(1, int(math.Ceil(skala-0.001)))
		a.faktor = float64(a.ganzzahlig)
	}
	var l Lagen
	dp := PlaketteDp
	var tastatur uint32 // keyboard_interactivity der Plakette: Countdown ohne (Punkt 3), Scroll exklusiv für Esc
	if a.scroll {
		// Immer außerhalb des Bereichs und ohne Rahmen: Der Bereich wird bei jedem Schritt aufgenommen, und das Band
		// läge an den Kanten des Ausgangs innen, also im Bild (ADR-0073 Punkt 7).
		ls := LageScroll(z.Bereich, skala, logGroesse)
		l = Lagen{Plakette: ls.Plakette}
		a.ueberlappt = ls.Ueberlappt
		dp = ls.Plakette.Dx()
		tastatur = tastaturExklusiv
	} else {
		l = Lage(z.Bereich, skala, logGroesse)
	}

	// Rahmen zuerst: Flächen derselben Ebene stapeln in der Reihenfolge des Anlegens, die Plakette liegt oben.
	if !l.Rahmen.Empty() {
		if a.rahmen, err = a.neueFlaeche(shell, ziel.id, l.Rahmen, false, 0); err != nil {
			return err
		}
	}
	if a.plakette, err = a.neueFlaeche(shell, ziel.id, l.Plakette, true, tastatur); err != nil {
		return err
	}
	if zeigerDa { // ohne Zeiger kein Abbruch per Klick; Strg+C bleibt
		a.zeiger = v.NeueID()
		if err := v.Sende(seat, opSeatGetPointer, new(wlwire.Nachricht).U32(a.zeiger)); err != nil {
			return err
		}
		if formen != 0 {
			a.zeigerForm = v.NeueID()
			if err := v.Sende(formen, opFormManagerGetPointer, new(wlwire.Nachricht).U32(a.zeigerForm).U32(a.zeiger)); err != nil {
				return err
			}
		}
	}
	// Konfigurieren abwarten und bestätigen.
	offen := map[uint32]bool{a.plakette.layer: true}
	if a.rahmen.layer != 0 {
		offen[a.rahmen.layer] = true
	}
	for tries := 0; len(offen) > 0; tries++ {
		if tries > 3 {
			return fmt.Errorf("countdown: keine Konfiguration der Fläche")
		}
		if err := v.Rundlauf(rest(), func(e wlwire.Ereignis) error {
			if e.Obj != a.plakette.layer && (a.rahmen.layer == 0 || e.Obj != a.rahmen.layer) {
				return nil
			}
			switch e.Op {
			case evLayerSurfaceConfigure:
				l := wlwire.Leser{B: e.Args}
				serial := l.U32()
				delete(offen, e.Obj)
				return v.Sende(e.Obj, opLayerSurfaceAck, new(wlwire.Nachricht).U32(serial))
			case evLayerSurfaceClosed:
				return ErrGeschlossen
			}
			return nil
		}); err != nil {
			return err
		}
	}

	// Erst nach der Konfiguration: Die Keymap (mit Dateideskriptor) kommt dann im letzten Rundlauf, den ereignis
	// verarbeitet, nicht in der Schleife oben, die nur die Konfiguration liest.
	if a.scroll && tastaturDa {
		a.tastatur = v.NeueID()
		if err := v.Sende(seat, opSeatGetKeyboard, new(wlwire.Nachricht).U32(a.tastatur)); err != nil {
			return err
		}
	}

	// Puffer: Plakette zweifach (abwechselnd), dazu je Fläche ein durchsichtiger 1×1.
	a.seite = int(math.Round(float64(dp) * a.faktor))
	if a.ganzzahlig > 0 {
		a.seite = dp * a.ganzzahlig
	}
	bytes := a.seite * a.seite * 4
	pool, speicher, err := a.pool(2*bytes + 4)
	if err != nil {
		return err
	}
	a.plakette.speicher = speicher
	for i := range a.puffer {
		a.puffer[i] = puffer{id: v.NeueID(), offset: i * bytes, frei: true}
		if err := a.erzeugePuffer(pool, a.puffer[i].id, a.puffer[i].offset, a.seite, a.seite); err != nil {
			return err
		}
	}
	a.plakette.durchsichtig = v.NeueID()
	if err := a.erzeugePuffer(pool, a.plakette.durchsichtig, 2*bytes, 1, 1); err != nil {
		return err
	}
	if a.rahmen.surface != 0 {
		if err := a.zeichneRahmen(l); err != nil {
			return err
		}
	}
	if a.scroll {
		if _, err := a.zeichneBild(a.scrollBild(0)); err != nil {
			return err
		}
	} else if _, err := a.zeichne(Stand{Zahl: sek, Rest: 1, Auftritt: 1}); err != nil {
		return err
	}
	if err := v.Rundlauf(rest(), func(e wlwire.Ereignis) error { return a.ereignis(e) }); err != nil {
		return err
	}
	if err := v.SetWriteDeadline(time.Time{}); err != nil {
		return err
	}
	a.ein = make(chan wlwire.Ereignis, 64)
	a.tot = make(chan error, 1)
	a.fertig = make(chan struct{})
	a.liesEnde = make(chan struct{})
	go a.lies(a.v)
	return nil
}

// Lagen der Flächen in logischen Pixeln des Ausgangs.
type Lagen struct {
	Plakette image.Rectangle
	// Rahmen ist die Fläche mit Rahmen und Abdunklung: der ganze Ausgang; leer = kein Rahmen (ganzer Monitor, kein
	// Bereich).
	Rahmen image.Rectangle
	// Linie ist das Rechteck, an dessen Kanten der Rahmen innen sein Band zieht, relativ zur Fläche Rahmen; außerhalb
	// ist abgedunkelt.
	Linie image.Rectangle
}

// Lage rechnet den Bereich (physische Pixel) mit der Skala in logische Pixel des Ausgangs der Größe ausgang um: Die
// Plakette steht in der Mitte des Bereichs (ohne Bereich in der Mitte des Ausgangs), an den Ausgang geklemmt; die
// Rahmen-Fläche deckt den Ausgang, ihr Band (Linie) liegt RahmenDp außen um den Bereich, an den Kanten des Ausgangs
// innen. Ist der Bereich in einer Richtung
// kleiner als die Plakette mit NebenDp Luft je Seite, steht sie NebenDp außerhalb des Rahmens (darunter, sonst
// darüber, rechts, links), damit sie den Bereich nicht verdeckt (F-1520); passt sie nirgends, bleibt sie in der Mitte.
func Lage(bereich image.Rectangle, skala float64, ausgang image.Point) Lagen {
	voll := image.Rectangle{Max: ausgang}
	mitte := image.Pt(ausgang.X/2, ausgang.Y/2)
	var l Lagen
	if !bereich.Empty() && skala > 0 {
		lb := image.Rect(
			int(math.Floor(float64(bereich.Min.X)/skala)), int(math.Floor(float64(bereich.Min.Y)/skala)),
			int(math.Ceil(float64(bereich.Max.X)/skala)), int(math.Ceil(float64(bereich.Max.Y)/skala)),
		).Intersect(voll)
		if !lb.Empty() {
			mitte = image.Pt((lb.Min.X+lb.Max.X)/2, (lb.Min.Y+lb.Max.Y)/2)
			if lb != voll {
				// Die Rahmen-Fläche deckt den ganzen Ausgang: außerhalb des Rahmens abgedunkelt wie im Overlay
				// (ADR-0042 Nachtrag 6, Wunsch Andi 06.12.2026); Linie ist das Band um den Bereich.
				l.Rahmen = voll
				l.Linie = lb.Inset(-RahmenDp).Intersect(voll)
			}
		}
		if !lb.Empty() && (lb.Dx() < PlaketteDp+2*NebenDp || lb.Dy() < PlaketteDp+2*NebenDp) {
			if p, ok := neben(lb.Inset(-RahmenDp), mitte, voll); ok {
				l.Plakette = p
				return l
			}
		}
	}
	p := image.Rect(mitte.X-PlaketteDp/2, mitte.Y-PlaketteDp/2, mitte.X+PlaketteDp/2, mitte.Y+PlaketteDp/2)
	if d := voll.Max.X - p.Max.X; d < 0 {
		p = p.Add(image.Pt(d, 0))
	}
	if d := voll.Max.Y - p.Max.Y; d < 0 {
		p = p.Add(image.Pt(0, d))
	}
	if d := voll.Min.X - p.Min.X; d > 0 {
		p = p.Add(image.Pt(d, 0))
	}
	if d := voll.Min.Y - p.Min.Y; d > 0 {
		p = p.Add(image.Pt(0, d))
	}
	l.Plakette = p
	return l
}

// NebenDp ist der Abstand der Plakette vom Rahmen, wenn sie neben einem kleinen Bereich steht (F-1520).
const NebenDp = 16

// neben sucht der Plakette einen Platz außerhalb des Rahmens r (darunter, darüber, rechts, links), an mitte
// ausgerichtet und an den Ausgang voll geklemmt, ohne r zu berühren.
func neben(r image.Rectangle, mitte image.Point, voll image.Rectangle) (image.Rectangle, bool) {
	h := PlaketteDp / 2
	klemme := func(a, lo, hi int) int { return max(lo, min(a, hi)) }
	x := klemme(mitte.X-h, voll.Min.X, voll.Max.X-PlaketteDp)
	y := klemme(mitte.Y-h, voll.Min.Y, voll.Max.Y-PlaketteDp)
	for _, p := range []image.Point{
		{x, r.Max.Y + NebenDp},              // darunter
		{x, r.Min.Y - NebenDp - PlaketteDp}, // darüber
		{r.Max.X + NebenDp, y},              // rechts
		{r.Min.X - NebenDp - PlaketteDp, y}, // links
	} {
		q := image.Rectangle{Min: p, Max: p.Add(image.Pt(PlaketteDp, PlaketteDp))}
		if q.In(voll) && !q.Overlaps(r) {
			return q, true
		}
	}
	return image.Rectangle{}, false
}

// neueFlaeche legt eine Layer-Fläche an r (logisch) auf dem Ausgang an; ohne klickbar bekommt sie eine leere
// Eingaberegion (Klicks gehen an das Programm darunter). tastatur ist keyboard_interactivity (0 ohne Fokus).
func (a *Anzeige) neueFlaeche(shell, ausgang uint32, r image.Rectangle, klickbar bool, tastatur uint32) (flaeche, error) {
	v := a.v
	n := func() *wlwire.Nachricht { return new(wlwire.Nachricht) }
	f := flaeche{surface: v.NeueID(), layer: v.NeueID(), logisch: r.Size()}
	schritte := []struct {
		obj uint32
		op  uint16
		m   *wlwire.Nachricht
	}{
		{a.compositor, opCompositorCreateSurface, n().U32(f.surface)},
		{shell, opLayerShellGetSurface, n().U32(f.layer).U32(f.surface).U32(ausgang).U32(ebeneOverlay).Str("schnapp-countdown")},
		{f.layer, opLayerSurfaceSetSize, n().U32(uint32(r.Dx())).U32(uint32(r.Dy()))},
		{f.layer, opLayerSurfaceSetAnchor, n().U32(ankerObenLinks)},
		{f.layer, opLayerSurfaceSetExklusiv, n().U32(uint32(0xffffffff))}, // −1: Leisten verschieben die Fläche nicht
		{f.layer, opLayerSurfaceSetMargin, n().U32(uint32(int32(r.Min.Y))).U32(0).U32(0).U32(uint32(int32(r.Min.X)))},
		{f.layer, opLayerSurfaceSetTastatur, n().U32(tastatur)}, // Countdown: kein Tastaturfokus (Punkt 3)
	}
	for _, s := range schritte {
		if err := v.Sende(s.obj, s.op, s.m); err != nil {
			return f, err
		}
	}
	if !klickbar {
		region := v.NeueID()
		if err := v.Sende(a.compositor, opCompositorCreateRegion, n().U32(region)); err != nil {
			return f, err
		}
		if err := v.Sende(f.surface, opSurfaceSetInputRegion, n().U32(region)); err != nil {
			return f, err
		}
		if err := v.Sende(region, opRegionDestroy, nil); err != nil {
			return f, err
		}
	}
	if a.viewporter != 0 {
		f.viewport = v.NeueID()
		if err := v.Sende(a.viewporter, opViewporterGetViewport, n().U32(f.viewport).U32(f.surface)); err != nil {
			return f, err
		}
		if err := v.Sende(f.viewport, opViewportSetDestination, n().U32(uint32(r.Dx())).U32(uint32(r.Dy()))); err != nil {
			return f, err
		}
	} else if err := v.Sende(f.surface, opSurfaceSetBufferScale, n().U32(uint32(a.ganzzahlig))); err != nil {
		return f, err
	}
	return f, v.Sende(f.surface, opSurfaceCommit, nil)
}

// pool legt einen gemeinsamen Speicher der Größe groesse an.
func (a *Anzeige) pool(groesse int) (uint32, []byte, error) {
	fd, err := unix.MemfdCreate("schnapp-countdown", unix.MFD_CLOEXEC)
	if err != nil {
		return 0, nil, err
	}
	defer unix.Close(fd)
	if err := unix.Ftruncate(fd, int64(groesse)); err != nil {
		return 0, nil, err
	}
	speicher, err := unix.Mmap(fd, 0, groesse, unix.PROT_READ|unix.PROT_WRITE, unix.MAP_SHARED)
	if err != nil {
		return 0, nil, err
	}
	id := a.v.NeueID()
	if err := a.v.Sende(a.shm, opShmCreatePool, new(wlwire.Nachricht).U32(id).FD(fd).U32(uint32(groesse))); err != nil {
		unix.Munmap(speicher)
		return 0, nil, err
	}
	return id, speicher, nil
}

func (a *Anzeige) erzeugePuffer(pool, id uint32, offset, b, h int) error {
	return a.v.Sende(pool, opPoolCreateBuffer, new(wlwire.Nachricht).U32(id).U32(uint32(offset)).U32(uint32(b)).
		U32(uint32(h)).U32(uint32(b*4)).U32(formatARGB8888))
}

// zeichneRahmen zeichnet den Rahmen einmal in einen eigenen Pool.
// rahmenBild zeichnet das Bild der Rahmen-Fläche in physischen Pixeln (phys rechnet logische Pixel um): Band um den
// Bereich, außerhalb abgedunkelt (ADR-0042 Nachtrag 6). Reine Funktion, damit Tests das Abdunkeln sehen (Kritik B-10).
func rahmenBild(l Lagen, phys func(int) int) *image.RGBA {
	g := image.Pt(phys(l.Rahmen.Dx()), phys(l.Rahmen.Dy()))
	linie := image.Rect(phys(l.Linie.Min.X), phys(l.Linie.Min.Y), phys(l.Linie.Max.X), phys(l.Linie.Max.Y))
	img := Rahmen(g, linie, max(1, phys(RahmenDp)), phys(EckeDp))
	Abdunkeln(img, linie)
	return img
}

func (a *Anzeige) zeichneRahmen(l Lagen) error {
	phys := func(x int) int {
		if a.ganzzahlig > 0 {
			return x * a.ganzzahlig
		}
		return int(math.Round(float64(x) * a.faktor))
	}
	img := rahmenBild(l, phys)
	g := img.Rect.Size()
	bytes := g.X * g.Y * 4
	pool, speicher, err := a.pool(bytes + 4)
	if err != nil {
		return err
	}
	a.rahmen.speicher = speicher
	inShm(speicher, img)
	id := a.v.NeueID()
	if err := a.erzeugePuffer(pool, id, 0, g.X, g.Y); err != nil {
		return err
	}
	a.rahmen.durchsichtig = a.v.NeueID()
	if err := a.erzeugePuffer(pool, a.rahmen.durchsichtig, bytes, 1, 1); err != nil {
		return err
	}
	return a.zeige(a.rahmen.surface, id, g, 0)
}

// zeige hängt puffer an die Fläche und schickt sie ab; frame > 0 fordert zugleich einen Rückruf an.
func (a *Anzeige) zeige(surface, puffer uint32, g image.Point, frame uint32) error {
	n := func() *wlwire.Nachricht { return new(wlwire.Nachricht) }
	if err := a.v.Sende(surface, opSurfaceAttach, n().U32(puffer).U32(0).U32(0)); err != nil {
		return err
	}
	if err := a.v.Sende(surface, opSurfaceDamage, n().U32(0).U32(0).U32(0x7fffffff).U32(0x7fffffff)); err != nil {
		return err
	}
	if frame != 0 {
		if err := a.v.Sende(surface, opSurfaceFrame, n().U32(frame)); err != nil {
			return err
		}
	}
	return a.v.Sende(surface, opSurfaceCommit, nil)
}

// zeichne zeigt s auf der Plakette, wenn ein Puffer frei ist; gezeichnet sagt, ob es geschah (sonst fällt das Bild aus
// und der Aufrufer versucht es im nächsten Takt wieder, Kritik A-5).
func (a *Anzeige) zeichne(s Stand) (gezeichnet bool, err error) {
	return a.zeichneBild(Plakette(a.seite, s))
}

// zeichneBild zeigt img (a.seite × a.seite) auf der Plakette, wenn ein Puffer frei ist (wie zeichne).
func (a *Anzeige) zeichneBild(img *image.RGBA) (gezeichnet bool, err error) {
	for i := range a.puffer {
		p := &a.puffer[i]
		if !p.frei {
			continue
		}
		inShm(a.plakette.speicher[p.offset:], img)
		p.frei = false
		a.letzter = i
		return true, a.mitFrist(time.Second, func() error {
			return a.zeige(a.plakette.surface, p.id, image.Pt(a.seite, a.seite), 0)
		})
	}
	return false, nil
}

// mitFrist sendet mit einer Schreibfrist d und hebt sie danach wieder auf: Eine alte Frist darf ein späteres Senden
// nicht scheitern lassen (Kritik A-1, Verbirg nach langer Pause).
func (a *Anzeige) mitFrist(d time.Duration, senden func() error) error {
	if err := a.v.SetWriteDeadline(time.Now().Add(d)); err != nil {
		return err
	}
	err := senden()
	if e := a.v.SetWriteDeadline(time.Time{}); err == nil {
		err = e
	}
	return err
}

// ereignis verarbeitet ein Ereignis des Compositors.
func (a *Anzeige) ereignis(e wlwire.Ereignis) error {
	if err := wlwire.PruefeDisplay(e); err != nil {
		return err
	}
	l := wlwire.Leser{B: e.Args}
	switch {
	case e.Op == evBufferRelease && (e.Obj == a.puffer[0].id || e.Obj == a.puffer[1].id):
		for i := range a.puffer {
			if a.puffer[i].id == e.Obj {
				a.puffer[i].frei = true
			}
		}
	case e.Obj == a.plakette.layer || (a.rahmen.layer != 0 && e.Obj == a.rahmen.layer):
		switch e.Op {
		case evLayerSurfaceConfigure:
			serial := l.U32()
			return a.v.Sende(e.Obj, opLayerSurfaceAck, new(wlwire.Nachricht).U32(serial))
		case evLayerSurfaceClosed:
			return ErrGeschlossen
		}
	case e.Obj == a.zeiger && a.zeiger != 0:
		switch e.Op {
		case evPointerEnter:
			serial, surf := l.U32(), l.U32()
			if l.Err != nil {
				return nil
			}
			a.ueber, a.ueberSerial = surf, serial
			// Ohne eigene Form zeigte der Zeiger über der Plakette, was zuletzt galt (F-1520): über der Plakette die
			// Hand, denn ein Klick bricht ab. Der Rahmen hat keine Eingaberegion, der Zeiger betritt ihn nie.
			if a.zeigerForm != 0 && surf == a.plakette.surface {
				return a.v.Sende(a.zeigerForm, opFormGeraetSetShape, new(wlwire.Nachricht).U32(serial).U32(formZeiger))
			}
		case evPointerLeave:
			_, surf := l.U32(), l.U32()
			if l.Err == nil && surf == a.ueber {
				a.ueber = 0
			}
		case evPointerButton:
			_, _, _, zustand := l.U32(), l.U32(), l.U32(), l.U32()
			if l.Err == nil && zustand == tasteGedrueckt && a.ueber == a.plakette.surface && a.ueber != 0 {
				a.klick = true
			}
		}
	case e.Obj == a.tastatur && a.tastatur != 0:
		switch e.Op {
		case evKeyboardKeymap: // nur im Aufbau; danach nimmt lies den Deskriptor (eine Goroutine je Verbindung)
			schliesseKeymap(a.v)
		case evKeyboardKey: // exklusiv: Die Tasten gehen an die Plakette, eine Keymap braucht Esc nicht
			_, _, taste, zustand := l.U32(), l.U32(), l.U32(), l.U32()
			if l.Err == nil && taste == tasteEsc && zustand == tasteGedrueckt {
				a.esc = true
			}
		}
	}
	return nil
}

// schliesseKeymap schließt den Dateideskriptor der Keymap (wl_keyboard.keymap); Esc kommt als evdev-Code.
func schliesseKeymap(v *wlwire.Verbindung) {
	if fd, err := v.NimmFD(); err == nil {
		unix.Close(fd)
	}
}

// lies liest in einer eigenen Goroutine, bis die Verbindung endet.
func (a *Anzeige) lies(v *wlwire.Verbindung) {
	defer close(a.liesEnde)
	for {
		e, err := v.Lies()
		if err != nil {
			a.tot <- err
			return
		}
		// Der Deskriptor der Keymap liegt in der Verbindung, die nur diese Goroutine liest: hier schließen, nicht in
		// ereignis (sonst griffen zwei Goroutinen auf die Deskriptoren der Verbindung zu).
		if a.tastatur != 0 && e.Obj == a.tastatur && e.Op == evKeyboardKeymap {
			schliesseKeymap(v)
			continue
		}
		select {
		case a.ein <- e:
		case <-a.fertig: // nach Close liest niemand mehr
			return
		}
	}
}

// abholen verarbeitet bis zur Frist d Ereignisse; kehrt früher zurück, wenn geklickt wurde.
func (a *Anzeige) abholen(d time.Duration) {
	t := time.NewTimer(d)
	defer t.Stop()
	for !a.klick {
		if a.weg {
			<-t.C
			return
		}
		select {
		case e := <-a.ein:
			if err := a.ereignis(e); err != nil {
				a.verloren(err)
			}
		case err := <-a.tot:
			a.verloren(err)
		case <-t.C:
			return
		}
	}
}

// verloren gibt die Anzeige auf: Die Verbindung wird sofort geschlossen, der Compositor entfernt damit die Flächen
// (Kritik A-2: sonst stünde eine Plakette nach einem Fehler bis nach der Aufnahme da). Der Lauf wartet ohne Anzeige
// weiter; Verbirg hält danach Abstand bis zur Aufnahme.
func (a *Anzeige) verloren(err error) {
	if a.weg {
		return
	}
	a.diagnose("Countdown-Anzeige verloren, warte ohne Anzeige weiter: %v", err)
	a.weg, a.wegSeit = true, time.Now()
	a.anhalten()
	_ = a.v.Close()
}

// anhalten beendet die Lese-Goroutine und wartet auf sie, bevor die Verbindung geschlossen wird: Sie allein liest die
// Verbindung samt empfangener Deskriptoren (Keymap der Scroll-Anzeige), die das Schließen freigibt.
func (a *Anzeige) anhalten() {
	if a.liesEnde == nil || a.angehalten {
		return
	}
	a.angehalten = true
	close(a.fertig)
	_ = a.v.SetReadDeadline(time.Now()) // weckt Lies
	<-a.liesEnde
}

// Laufe zählt sek Sekunden herunter (ab jetzt) und lässt die Flächen zum Schluss durchsichtig werden. true heißt: Ein
// Klick auf die Plakette hat abgebrochen (die Flächen sind dann ebenfalls durchsichtig). Geht die Verbindung verloren,
// wartet Laufe ohne Anzeige bis zum Ende (ADR-0042 Nachtrag 3 Punkt 5).
func (a *Anzeige) Laufe(sek int) (abgebrochen bool) {
	start := time.Now()
	gesamt := time.Duration(sek) * time.Second
	ende := start.Add(gesamt)
	gezeigt, wechsel := sek, start
	var letzter Stand
	for {
		jetzt := time.Now()
		rest := ende.Sub(jetzt)
		if rest <= 0 {
			break
		}
		zahl := int((rest + time.Second - 1) / time.Second)
		if zahl != gezeigt {
			gezeigt, wechsel = zahl, jetzt
		}
		s := StandZu(rest, gesamt, jetzt.Sub(wechsel), zahl, a.reduziert)
		if s != letzter && !a.weg {
			gezeichnet, err := a.zeichne(s)
			if err != nil {
				a.verloren(err)
			}
			if gezeichnet {
				letzter = s
			}
		}
		a.abholen(min(rest, bildTakt))
		if a.klick {
			a.Verbirg()
			return true
		}
	}
	a.Verbirg()
	return false
}

// bildTakt ist der Abstand der Bilder, rund 30 je Sekunde.
const bildTakt = 33 * time.Millisecond

// auftrittDauer ist die Zeit, in der eine neue Zahl wächst und einblendet (Marke: Bewegung unter 300 ms).
const auftrittDauer = 200 * time.Millisecond

// StandZu rechnet den Stand der Plakette: Restzeit rest von gesamt, seit dem Wechsel der Zahl seit vergangen.
// Reduziert springt der Ring je Sekunde, und die Zahl steht sofort.
func StandZu(rest, gesamt, seit time.Duration, zahl int, reduziert bool) Stand {
	if gesamt <= 0 {
		return Stand{Zahl: zahl, Auftritt: 1}
	}
	if reduziert {
		return Stand{Zahl: zahl, Rest: float64(time.Duration(zahl)*time.Second) / float64(gesamt), Auftritt: 1}
	}
	// Ring gleitet; auf 1/1000 gerundet, damit gleiche Bilder nicht neu gezeichnet werden.
	r := math.Round(float64(rest)/float64(gesamt)*1000) / 1000
	t := 1.0
	if seit < auftrittDauer && zahl != int(gesamt/time.Second) {
		t = math.Round(float64(seit)/float64(auftrittDauer)*100) / 100
	}
	return Stand{Zahl: zahl, Rest: r, Auftritt: t}
}

// Verbirg macht beide Flächen ganz durchsichtig und wartet, bis der Compositor das gezeichnet hat (höchstens
// verschwindenFrist), danach nachlauf (ADR-0042 Nachtrag 3 Punkt 4). Zerstört wird erst mit Close.
func (a *Anzeige) Verbirg() {
	a.verborgen = true
	if a.weg { // geschlossen: dem Compositor Zeit lassen, die Flächen abzuräumen (Kritik A-2)
		if d := time.Until(a.wegSeit.Add(verschwindenFrist + nachlauf)); d > 0 {
			time.Sleep(d)
		}
		return
	}
	// Eigene Schreibfrist: Die des letzten Bilds kann längst abgelaufen sein (Kritik A-1).
	if err := a.v.SetWriteDeadline(time.Now().Add(verschwindenFrist)); err != nil {
		a.verloren(err)
		a.Verbirg()
		return
	}
	// F-1537: Steht der Zeiger noch über der Plakette, gilt nach dem Verschwinden ihre Hand, bis das Programm darunter
	// eine Form setzt; die Aufnahme mit Mauszeiger zeigte sie. Vorher auf den Pfeil zurück.
	if a.zeigerForm != 0 && a.ueber != 0 && a.ueber == a.plakette.surface {
		if err := a.v.Sende(a.zeigerForm, opFormGeraetSetShape, new(wlwire.Nachricht).U32(a.ueberSerial).U32(formStandard)); err != nil {
			a.verloren(err)
			a.Verbirg()
			return
		}
	}
	warten := map[uint32]bool{}
	for _, f := range []*flaeche{&a.plakette, &a.rahmen} {
		if f.surface == 0 {
			continue
		}
		// Die unsichtbare Fläche nimmt keine Klicks und keinen Zeiger mehr (Kritik A-4: sonst fehlt dem Programm
		// darunter im Moment der Aufnahme der Hover-Zustand).
		region := a.v.NeueID()
		for _, st := range []struct {
			obj uint32
			op  uint16
			m   *wlwire.Nachricht
		}{
			{a.compositor, opCompositorCreateRegion, new(wlwire.Nachricht).U32(region)},
			{f.surface, opSurfaceSetInputRegion, new(wlwire.Nachricht).U32(region)},
			{region, opRegionDestroy, nil},
		} {
			if err := a.v.Sende(st.obj, st.op, st.m); err != nil {
				a.verloren(err)
				a.Verbirg()
				return
			}
		}
		if a.ganzzahlig > 0 {
			if err := a.v.Sende(f.surface, opSurfaceSetBufferScale, new(wlwire.Nachricht).U32(1)); err != nil {
				a.verloren(err)
				a.Verbirg()
				return
			}
		}
		cb := a.v.NeueID()
		warten[cb] = true
		if err := a.zeige(f.surface, f.durchsichtig, image.Pt(1, 1), cb); err != nil {
			a.verloren(err)
			a.Verbirg()
			return
		}
	}
	frist := time.NewTimer(verschwindenFrist)
	defer frist.Stop()
	for len(warten) > 0 && !a.weg {
		select {
		case e := <-a.ein:
			if warten[e.Obj] && e.Op == wlwire.EvCallbackDone {
				delete(warten, e.Obj)
				continue
			}
			if err := a.ereignis(e); err != nil {
				a.verloren(err)
			}
		case err := <-a.tot:
			a.verloren(err)
		case <-frist.C:
			a.diagnose("Countdown: Compositor zeichnete den durchsichtigen Stand nicht in %v", verschwindenFrist)
			warten = nil
		}
	}
	if a.weg { // im Warten verloren: Abstand wie oben
		a.Verbirg()
		return
	}
	_ = a.v.SetWriteDeadline(time.Time{})
	time.Sleep(nachlauf)
}

// Close zerstört die Flächen (Verbindung zu) und gibt den Speicher frei.
func (a *Anzeige) Close() {
	if a == nil || a.v == nil {
		return
	}
	a.anhalten()
	a.v.Close()
	for _, f := range []*flaeche{&a.plakette, &a.rahmen} {
		if f.speicher != nil {
			unix.Munmap(f.speicher)
			f.speicher = nil
		}
	}
	a.v = nil
}

// BewegungReduziert liest, ob das System Bewegung abgeschaltet hat: KDE schreibt dann
// [KDE] AnimationDurationFactor=0 in kdeglobals (ADR-0042 Nachtrag 3 Punkt 2).
func BewegungReduziert(getenv func(string) string) bool {
	ordner := getenv("XDG_CONFIG_HOME")
	if ordner == "" {
		heim := getenv("HOME")
		if heim == "" {
			return false
		}
		ordner = heim + "/.config"
	}
	f, err := os.Open(ordner + "/kdeglobals")
	if err != nil {
		return false
	}
	defer f.Close()
	b := make([]byte, 256<<10)
	n, _ := f.Read(b)
	return reduziertIn(string(b[:n]))
}

// reduziertIn sucht im Text einer kdeglobals [KDE] AnimationDurationFactor und meldet den Wert 0.
func reduziertIn(text string) bool {
	abschnitt := ""
	for _, z := range strings.Split(text, "\n") {
		z = strings.TrimSpace(z)
		if strings.HasPrefix(z, "[") && strings.HasSuffix(z, "]") {
			abschnitt = z
			continue
		}
		if abschnitt != "[KDE]" {
			continue
		}
		k, w, ok := strings.Cut(z, "=")
		if !ok || strings.TrimSpace(k) != "AnimationDurationFactor" {
			continue
		}
		f, err := strconv.ParseFloat(strings.TrimSpace(w), 64)
		return err == nil && f == 0
	}
	return false
}

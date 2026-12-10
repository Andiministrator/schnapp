// SPDX-License-Identifier: GPL-3.0-or-later

package capture

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/godbus/dbus/v5"

	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/wlwire"
)

// Schicht ist eine Aufnahmeschicht (ADR-0078 Punkt 1). Der Wert ist zugleich der Wert von [capture] backend.
type Schicht string

// Die Aufnahmeschichten und die automatische Wahl (ADR-0078 Punkte 1 und 3).
const (
	SchichtAuto    Schicht = "auto"
	SchichtKWin    Schicht = "kwin"
	SchichtWlroots Schicht = "wlroots"
	SchichtPortal  Schicht = "portal"
)

// Schichten sind alle gültigen Werte von [capture] backend, in der Reihenfolge der Tafel (ADR-0078 Nachtrag 1 Punkt
// 3). Einstellungen und Oberfläche lesen nur diese Liste.
var Schichten = []Schicht{SchichtAuto, SchichtKWin, SchichtWlroots, SchichtPortal}

// erkennReihenfolge ist die Reihenfolge der automatischen Wahl (ADR-0078 Punkt 2).
var erkennReihenfolge = []Schicht{SchichtKWin, SchichtWlroots, SchichtPortal}

// Gebaut sagt, ob diese Fassung über die Schicht aufnehmen kann (kwin; portal seit ADR-0079; wlroots seit ADR-0080).
func Gebaut(s Schicht) bool { return gebaut[s] }

// gebaut sind die Schichten dieser Fassung; Tests nehmen eine heraus, um den Weg „erkannt, nicht gebaut“ zu prüfen.
var gebaut = map[Schicht]bool{SchichtKWin: true, SchichtWlroots: true, SchichtPortal: true}

// GueltigeSchicht prüft einen Wert von [capture] backend.
func GueltigeSchicht(w string) (Schicht, bool) {
	for _, s := range Schichten {
		if string(s) == w {
			return s, true
		}
	}
	return "", false
}

// Faehigkeiten sagt, was die gewählte Schicht und der Compositor können (ADR-0078 Punkt 5). Oberfläche und
// Kommandozeile fragen nur sie ab, nie den Namen der Schicht.
type Faehigkeiten struct {
	Still      bool // Aufnahme ohne Dialog, Blitz oder Ton des Desktops, auch im Takt
	Fenster    bool // Fenster per Klick wählen
	Alle       bool // alle Monitore als ein Bild
	Mauszeiger bool // Mauszeiger wählbar
	Farbe      bool // Farbwähler des Compositors
	Ebenen     bool // layer-shell: Overlay, Countdown und Plakette über allen Fenstern (Compositor, nicht Schicht)
}

// Erkannt ist das Ergebnis der Erkennung.
type Erkannt struct {
	Schicht   Schicht
	Erzwungen bool // [capture] backend nannte die Schicht
	Kann      Faehigkeiten
	// Unsicher: eine Prüfung vor dieser Schicht lief in ihre Frist. Ein Editor ohne Aufnahme übernimmt das Ergebnis
	// dann nicht (ADR-0078 Nachtrag 1 Punkt 5).
	Unsicher bool
}

// faehigkeitenJe sind die Werte der Tabelle in ADR-0078 Punkt 5 (ohne Ebenen, das der Compositor meldet); portal
// bestätigt mit ADR-0079 Punkt 4, wlroots mit ADR-0080 Punkt 5.
var faehigkeitenJe = map[Schicht]Faehigkeiten{
	SchichtKWin:    {Still: true, Fenster: true, Alle: true, Mauszeiger: true, Farbe: true},
	SchichtWlroots: {Still: true, Alle: true, Mauszeiger: true},
	SchichtPortal:  {Fenster: true, Alle: true, Farbe: true}, // ADR-0079 Punkt 4: Fenster und Bereich im Dialog des Desktops
}

// Erkennbare Fehler der Erkennung (mit errors.Is prüfen); ihre Meldungen sind für Nutzer.
var (
	// ErrKeineSchicht: keine der drei Schichten ist da (ADR-0078 Punkt 4).
	ErrKeineSchicht = errors.New("capture: no capture backend")
	// ErrSchichtFehlt: [capture] backend erzwingt eine Schicht, die nicht da ist (ADR-0078 Punkt 3).
	ErrSchichtFehlt = errors.New("capture: forced backend not available")
	// ErrSchichtNichtGebaut: die Schicht ist erkannt, in dieser Fassung aber noch nicht gebaut (ADR-0078 Punkt 4).
	ErrSchichtNichtGebaut = errors.New("capture: backend not implemented yet")
)

// schichtFehler trägt die betroffene Schicht in die Meldung.
type schichtFehler struct {
	sentinel  error
	schicht   Schicht
	erzwungen bool // [capture] backend nennt die Schicht: die Meldung nennt die Einstellung
}

func (f *schichtFehler) Error() string {
	switch f.sentinel {
	case ErrSchichtFehlt:
		return fmt.Sprintf(i18n.T("The capture backend %q set in settings.ini ([capture] backend) is not available on this desktop."), string(f.schicht))
	case ErrSchichtNichtGebaut:
		if f.erzwungen {
			return fmt.Sprintf(i18n.T("The capture backend %q set in settings.ini ([capture] backend) is not supported by this version of Schnapp yet. Set it to auto (Settings → Capture)."), string(f.schicht))
		}
		return fmt.Sprintf(i18n.T("This desktop offers the capture backend %q, which this version of Schnapp does not support yet. Set [capture] backend to portal if the desktop offers a screenshot portal (Settings → Capture)."), string(f.schicht))
	default:
		return i18n.T("No supported way to take screenshots on this desktop (KWin, wlroots protocols or desktop portal).")
	}
}

func (f *schichtFehler) Is(ziel error) bool { return ziel == f.sentinel }

// ErkennFrist ist die längste Wartezeit je Prüfung (ADR-0078 Punkt 7).
const ErkennFrist = 2 * time.Second

// PortalFrist ist die Frist der Prüfung portal: Der Dienst startet womöglich erst per D-Bus-Aktivierung, was auf einem
// kalten Desktop länger als ErkennFrist dauern kann (ADR-0078 Nachtrag 1 Punkt 8). Läuft er nicht und kann nicht
// starten, antwortet die Prüfung sofort.
const PortalFrist = 10 * time.Second

// erkennFrist und portalFrist sind die Fristen, die erkenne anwendet (Tests kürzen sie).
var (
	erkennFrist = ErkennFrist
	portalFrist = PortalFrist
)

// pruefer ist die Naht zu D-Bus und Wayland; Tests setzen eine Attrappe ein. Jede Prüfung antwortet nur mit ja oder
// nein: Ein Fehler oder eine abgelaufene Frist heißt „nicht da“ (ADR-0078 Punkt 7).
type pruefer interface {
	kwin(ctx context.Context) bool
	portal(ctx context.Context) bool
	// globale liefert die Schnittstellen der Wayland-Registry; nil, wenn sie nicht lesbar ist.
	globale() map[string]bool
}

// Wayland-Schnittstellen, an denen die Erkennung hängt.
const (
	globalExtKopie   = "ext_image_copy_capture_manager_v1"
	globalWlrKopie   = "zwlr_screencopy_manager_v1"
	globalLayerShell = "zwlr_layer_shell_v1"
)

// Erkenne wählt die Aufnahmeschicht nach wahl ([capture] backend; leer oder unbekannt gilt als auto).
func Erkenne(ctx context.Context, wahl Schicht) (Erkannt, error) {
	return erkenne(ctx, wahl, echterPruefer{})
}

func erkenne(ctx context.Context, wahl Schicht, p pruefer) (Erkannt, error) {
	gl := p.globale()
	unsicher := false // eine Prüfung lief in ihre Frist (ADR-0078 Nachtrag 1 Punkt 5)
	da := func(s Schicht) bool {
		frist := erkennFrist
		if s == SchichtPortal {
			frist = portalFrist
		}
		c, abbruch := context.WithTimeout(ctx, frist)
		defer abbruch()
		ja := false
		switch s {
		case SchichtKWin:
			ja = p.kwin(c)
		case SchichtWlroots:
			ja = gl[globalExtKopie] && gl[globalExtQuelle] || gl[globalWlrKopie] // ext nur mit Quelle je Ausgang (ADR-0080 Punkt 1)
			// Unlesbare Registry (Compositor antwortet nicht in der Frist) heißt „unbekannt“, nicht „kein wlroots“: Sonst
			// übernähme der Editor das Portal samt seiner grauen Einträge für die ganze Sitzung (Kritik Abschluss S19 K-5,
			// F-1677; ADR-0078 Nachtrag 1 Punkt 5).
			if gl == nil {
				unsicher = true
			}
		case SchichtPortal:
			ja = p.portal(c)
		}
		if !ja && c.Err() != nil { // Frist abgelaufen oder Erkennung abgebrochen: unbekannt, nicht nein
			unsicher = true
		}
		return ja
	}
	ergebnis := func(s Schicht, erzwungen bool) (Erkannt, error) {
		k := faehigkeitenJe[s]
		// Unlesbare Registry heißt „unbekannt“, nicht „kein layer-shell“: dann nichts sperren, was bis v0.11.0 lief
		// (Kritik Abschluss S18 K-3 b). Fehlt layer-shell wirklich, scheitert das Overlay selbst mit Meldung.
		k.Ebenen = gl == nil || gl[globalLayerShell]
		e := Erkannt{Schicht: s, Erzwungen: erzwungen, Kann: k, Unsicher: unsicher}
		if !Gebaut(s) {
			return e, &schichtFehler{sentinel: ErrSchichtNichtGebaut, schicht: s, erzwungen: erzwungen}
		}
		return e, nil
	}
	if s, ok := GueltigeSchicht(string(wahl)); ok && s != SchichtAuto {
		if !da(s) {
			return Erkannt{Schicht: s, Erzwungen: true, Unsicher: unsicher}, &schichtFehler{sentinel: ErrSchichtFehlt, schicht: s}
		}
		return ergebnis(s, true)
	}
	// Eine erkannte, aber nicht gebaute Schicht (wlroots bis ADR-0080) hält die automatische Wahl nicht auf: Ist
	// danach eine gebaute da (das Portal), gilt sie; sonst meldet Schnapp die erste nicht gebaute (ADR-0078 Nachtrag 2).
	var zuerst *Schicht
	for _, s := range erkennReihenfolge {
		if !da(s) {
			continue
		}
		if Gebaut(s) {
			return ergebnis(s, false)
		}
		if zuerst == nil {
			zuerst = &s
		}
	}
	if zuerst != nil {
		return ergebnis(*zuerst, false)
	}
	return Erkannt{Unsicher: unsicher}, &schichtFehler{sentinel: ErrKeineSchicht}
}

// Oeffne öffnet die Quelle der erkannten Schicht (ADR-0078 Nachtrag 1 Punkt 2). Der Nullwert von Erkannt (keine
// Erkennung gelaufen) öffnet KWin wie bis v0.11.0.
func Oeffne(e Erkannt) (Quelle, error) {
	if e.Schicht != "" && !Gebaut(e.Schicht) {
		return nil, &schichtFehler{sentinel: ErrSchichtNichtGebaut, schicht: e.Schicht, erzwungen: e.Erzwungen}
	}
	switch e.Schicht {
	case "", SchichtKWin:
		return NeuKWin()
	case SchichtPortal:
		return NeuPortal()
	case SchichtWlroots:
		return NeuWlroots()
	}
	return nil, &schichtFehler{sentinel: ErrSchichtNichtGebaut, schicht: e.Schicht, erzwungen: e.Erzwungen}
}

// OhneScroll sagt, warum die Scroll-Aufnahme hier nicht geht; leer, wenn sie geht (ADR-0073 Nachtrag 12: sie braucht
// Still und Ebenen).
func (e Erkannt) OhneScroll() string {
	switch {
	case !e.Kann.Still:
		return fmt.Sprintf(i18n.T("Not available: the capture backend %q cannot take screenshots without asking, which a scrolling capture needs."), string(e.Schicht))
	case !e.Kann.Ebenen:
		return i18n.T("Not available: this desktop cannot show the badge above all windows (no layer-shell), which a scrolling capture needs.")
	}
	return ""
}

// OhneFenster sagt, warum „Fenster aufnehmen“ hier nicht geht; leer, wenn es geht.
func (e Erkannt) OhneFenster() string {
	if e.Kann.Fenster {
		return ""
	}
	return fmt.Sprintf(i18n.T("Not available: the capture backend %q cannot pick a window."), string(e.Schicht))
}

// OhneAlle sagt, warum „alle Monitore als ein Bild“ hier nicht geht; leer, wenn es geht (ADR-0078 Nachtrag 1 Punkt 4).
func (e Erkannt) OhneAlle() string {
	if e.Kann.Alle {
		return ""
	}
	return fmt.Sprintf(i18n.T("Not available: the capture backend %q cannot capture all screens as one image."), string(e.Schicht))
}

// echterPruefer fragt den Sitzungsbus und den Compositor, je mit eigener kurzer Verbindung.
type echterPruefer struct{}

func (echterPruefer) kwin(ctx context.Context) bool {
	// Über dieselbe Naht wie die Aufnahme; auch der Verbindungsaufbau (Auth, Hello) steht unter der Frist (Kritik
	// Abschluss S18 K-4, F-1662).
	t, err := verbindeTransport(ctx)
	if err != nil {
		return false
	}
	defer t.Close()
	for _, s := range []schnittstelle{schnittstelle3, schnittstelle2} {
		if _, err := t.version(ctx, s); err == nil {
			return true
		}
	}
	return false
}

// Dienst und Objekt des Desktop-Portals.
const (
	portalDienst = "org.freedesktop.portal.Desktop"
	portalPfad   = "/org/freedesktop/portal/desktop"
)

func (echterPruefer) portal(ctx context.Context) bool {
	c, err := verbindeBus(ctx)
	if err != nil {
		return false
	}
	defer c.Close()
	// Läuft der Dienst nicht und kann er nicht starten, ist das sofort „nicht da“; nur eine Aktivierung darf die lange
	// Frist brauchen (ADR-0078 Nachtrag 1 Punkt 8).
	if !dienstDa(ctx, c, portalDienst) {
		return false
	}
	var v dbus.Variant
	err = c.Object(portalDienst, portalPfad).
		CallWithContext(ctx, "org.freedesktop.DBus.Properties.Get", 0, "org.freedesktop.portal.Screenshot", "version").Store(&v)
	return err == nil
}

// dienstDa fragt den Bus, ob name einen Besitzer hat oder per Aktivierung starten kann.
func dienstDa(ctx context.Context, c *dbus.Conn, name string) bool {
	bus := c.BusObject()
	var hat bool
	if err := bus.CallWithContext(ctx, "org.freedesktop.DBus.NameHasOwner", 0, name).Store(&hat); err != nil {
		return false
	}
	if hat {
		return true
	}
	var startbar []string
	if err := bus.CallWithContext(ctx, "org.freedesktop.DBus.ListActivatableNames", 0).Store(&startbar); err != nil {
		return false
	}
	return slices.Contains(startbar, name)
}

func (echterPruefer) globale() map[string]bool {
	v, err := wlwire.Verbinde()
	if err != nil {
		return nil
	}
	defer v.Close()
	if err := v.SetWriteDeadline(time.Now().Add(ErkennFrist)); err != nil {
		return nil
	}
	_, gl, err := v.Globale(ErkennFrist)
	if err != nil {
		return nil
	}
	r := make(map[string]bool, len(gl))
	for name := range gl {
		r[name] = true
	}
	return r
}

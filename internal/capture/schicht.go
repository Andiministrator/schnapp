// SPDX-License-Identifier: GPL-3.0-or-later

package capture

import (
	"context"
	"errors"
	"fmt"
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
}

// faehigkeitenJe sind die Werte der Tabelle in ADR-0078 Punkt 5 (ohne Ebenen, das der Compositor meldet). Die Spalten
// wlroots und portal sind Annahmen, bis #461 bzw. #460 sie bestätigen.
var faehigkeitenJe = map[Schicht]Faehigkeiten{
	SchichtKWin:    {Still: true, Fenster: true, Alle: true, Mauszeiger: true, Farbe: true},
	SchichtWlroots: {Still: true, Alle: true, Mauszeiger: true},
	SchichtPortal:  {Alle: true, Farbe: true},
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
			return fmt.Sprintf(i18n.T("The capture backend %q set in settings.ini ([capture] backend) is not supported by this version of Schnapp yet. Set it to auto or kwin (Settings → Capture)."), string(f.schicht))
		}
		return fmt.Sprintf(i18n.T("This desktop offers the capture backend %q, which this version of Schnapp does not support yet. It needs KDE Plasma on Wayland."), string(f.schicht))
	default:
		return i18n.T("No supported way to take screenshots on this desktop (KWin, wlroots protocols or desktop portal).")
	}
}

func (f *schichtFehler) Is(ziel error) bool { return ziel == f.sentinel }

// ErkennFrist ist die längste Wartezeit je Prüfung (ADR-0078 Punkt 7).
const ErkennFrist = 2 * time.Second

// erkennFrist ist die Frist, die erkenne anwendet (Tests kürzen sie).
var erkennFrist = ErkennFrist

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
	da := func(s Schicht) bool {
		c, abbruch := context.WithTimeout(ctx, erkennFrist)
		defer abbruch()
		switch s {
		case SchichtKWin:
			return p.kwin(c)
		case SchichtWlroots:
			return gl[globalExtKopie] || gl[globalWlrKopie]
		case SchichtPortal:
			return p.portal(c)
		}
		return false
	}
	ergebnis := func(s Schicht, erzwungen bool) (Erkannt, error) {
		k := faehigkeitenJe[s]
		// Unlesbare Registry heißt „unbekannt“, nicht „kein layer-shell“: dann nichts sperren, was bis v0.11.0 lief
		// (Kritik Abschluss S18 K-3 b). Fehlt layer-shell wirklich, scheitert das Overlay selbst mit Meldung.
		k.Ebenen = gl == nil || gl[globalLayerShell]
		e := Erkannt{Schicht: s, Erzwungen: erzwungen, Kann: k}
		if s != SchichtKWin {
			return e, &schichtFehler{sentinel: ErrSchichtNichtGebaut, schicht: s, erzwungen: erzwungen}
		}
		return e, nil
	}
	switch wahl {
	case SchichtKWin, SchichtWlroots, SchichtPortal:
		if !da(wahl) {
			return Erkannt{Schicht: wahl, Erzwungen: true}, &schichtFehler{sentinel: ErrSchichtFehlt, schicht: wahl}
		}
		return ergebnis(wahl, true)
	}
	for _, s := range []Schicht{SchichtKWin, SchichtWlroots, SchichtPortal} {
		if da(s) {
			return ergebnis(s, false)
		}
	}
	return Erkannt{}, &schichtFehler{sentinel: ErrKeineSchicht}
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

// echterPruefer fragt den Sitzungsbus und den Compositor, je mit eigener kurzer Verbindung.
type echterPruefer struct{}

func (echterPruefer) kwin(ctx context.Context) bool {
	// Auch der Verbindungsaufbau (Auth, Hello) steht unter der Frist (Kritik Abschluss S18 K-4).
	c, err := dbus.ConnectSessionBus(dbus.WithContext(ctx))
	if err != nil {
		return false
	}
	t := &dbusTransport{conn: c}
	defer t.Close()
	for _, s := range []schnittstelle{schnittstelle3, schnittstelle2} {
		if _, err := t.version(ctx, s); err == nil {
			return true
		}
	}
	return false
}

func (echterPruefer) portal(ctx context.Context) bool {
	c, err := dbus.ConnectSessionBus(dbus.WithContext(ctx))
	if err != nil {
		return false
	}
	defer c.Close()
	var v dbus.Variant
	err = c.Object("org.freedesktop.portal.Desktop", "/org/freedesktop/portal/desktop").
		CallWithContext(ctx, "org.freedesktop.DBus.Properties.Get", 0, "org.freedesktop.portal.Screenshot", "version").Store(&v)
	return err == nil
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

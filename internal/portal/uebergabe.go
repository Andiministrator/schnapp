// SPDX-License-Identifier: GPL-3.0-or-later

package portal

// Dateiübergabe an Programme in einer Sandbox (ADR-0061 Nachtrag 5): org.freedesktop.portal.FileTransfer des
// Dokumenten-Portals. Ein Flatpak-Programm (etwa ein Browser) darf die Kopien unter ~/.cache nicht lesen; statt einer
// Datei-Adresse bekommt es beim Ablegen einen Schlüssel und holt die Dateien mit RetrieveFiles, das Portal blendet sie
// ihm ein. Der Sender reicht die Dateien als Deskriptoren (O_PATH) ein, nur lesbar, und hält seine Verbindung, bis
// das Ziel sie geholt hat: Das Portal beendet die Übergabe, wenn der Sender den Bus verlässt.

import (
	"context"
	"errors"
	"fmt"

	"github.com/godbus/dbus/v5"
	"golang.org/x/sys/unix"
)

const (
	uebergabeDienst  = "org.freedesktop.portal.Documents"
	uebergabeObjekt  = dbus.ObjectPath("/org/freedesktop/portal/documents")
	uebergabeSchnitt = "org.freedesktop.portal.FileTransfer"
	// uebergabeStueck: AddFiles je höchstens so viele Deskriptoren, wie GTK es tut (Grenze je Nachricht des Busses).
	uebergabeStueck = 16
)

// ErrKeineUebergabe: kein Sitzungsbus oder kein Dokumenten-Portal mit FileTransfer.
var ErrKeineUebergabe = errors.New("portal: keine Dateiübergabe (org.freedesktop.portal.FileTransfer) verfügbar")

// Uebergabe ist eine laufende Dateiübergabe. Schluessel geht an das Ziel; Schliesse beendet sie (auch die Verbindung).
type Uebergabe struct {
	Schluessel string
	schliesse  func()
}

// Schliesse beendet die Übergabe; mehrfach und auf nil erlaubt.
func (u *Uebergabe) Schliesse() {
	if u != nil && u.schliesse != nil {
		u.schliesse()
		u.schliesse = nil
	}
}

// uebergabeBus ist der Teil des Busses, den die Übergabe braucht; Naht für Tests.
type uebergabeBus interface {
	Rufe(ctx context.Context, methode string, args ...any) ([]any, error)
	Close() error
}

type echterUebergabeBus struct{ c *dbus.Conn }

func (b echterUebergabeBus) Rufe(ctx context.Context, methode string, args ...any) ([]any, error) {
	call := b.c.Object(uebergabeDienst, uebergabeObjekt).CallWithContext(ctx, uebergabeSchnitt+"."+methode, 0, args...)
	return call.Body, call.Err
}

func (b echterUebergabeBus) Close() error { return b.c.Close() }

// uebergabeVerbinde öffnet eine eigene Verbindung zum Sitzungsbus; Naht für Tests.
var uebergabeVerbinde = func() (uebergabeBus, error) {
	c, err := dbus.ConnectSessionBus()
	if err != nil {
		return nil, err
	}
	return echterUebergabeBus{c}, nil
}

// oeffnePfad öffnet eine Datei als Verweis ohne Lese- oder Schreibrecht (O_PATH); Naht für Tests.
var oeffnePfad = func(pfad string) (int, error) {
	return unix.Open(pfad, unix.O_PATH|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0) // nie einen Verweis anmelden (Kritik A-4)
}

// StarteUebergabe meldet die Dateien pfade (absolut) beim Portal an, nur lesbar und mit autostop (nach dem ersten
// Abholen endet die Übergabe). Die Verbindung bleibt offen, bis Schliesse sie beendet.
func StarteUebergabe(ctx context.Context, pfade []string) (*Uebergabe, error) {
	if len(pfade) == 0 {
		return nil, ErrKeineDatei
	}
	bus, err := uebergabeVerbinde()
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrKeineUebergabe, err)
	}
	fehler := func(err error) (*Uebergabe, error) {
		_ = bus.Close()
		if keinDienst(err) {
			return nil, fmt.Errorf("%w: %v", ErrKeineUebergabe, err)
		}
		return nil, fmt.Errorf("portal: Dateiübergabe: %w", err)
	}
	antwort, err := bus.Rufe(ctx, "StartTransfer", map[string]dbus.Variant{
		"writable": dbus.MakeVariant(false),
		"autostop": dbus.MakeVariant(true),
	})
	if err != nil {
		return fehler(err)
	}
	schluessel, _ := firstString(antwort)
	if schluessel == "" {
		return fehler(errors.New("StartTransfer ohne Schlüssel"))
	}
	for von := 0; von < len(pfade); von += uebergabeStueck {
		bis := min(von+uebergabeStueck, len(pfade))
		fds := make([]dbus.UnixFD, 0, bis-von)
		zu := func() {
			for _, fd := range fds {
				_ = unix.Close(int(fd))
			}
		}
		for _, p := range pfade[von:bis] {
			fd, err := oeffnePfad(p)
			if err != nil {
				zu()
				return fehler(err)
			}
			fds = append(fds, dbus.UnixFD(fd))
		}
		_, err := bus.Rufe(ctx, "AddFiles", schluessel, fds, map[string]dbus.Variant{})
		zu()
		if err != nil {
			return fehler(err)
		}
	}
	return &Uebergabe{Schluessel: schluessel, schliesse: func() {
		ctx, abbruch := context.WithTimeout(context.Background(), 2e9)
		defer abbruch()
		_, _ = bus.Rufe(ctx, "StopTransfer", schluessel)
		_ = bus.Close()
	}}, nil
}

// firstString liefert den ersten Wert einer Antwort als Zeichenkette.
func firstString(body []any) (string, bool) {
	if len(body) == 0 {
		return "", false
	}
	s, ok := body[0].(string)
	return s, ok
}

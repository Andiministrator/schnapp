// SPDX-License-Identifier: GPL-3.0-or-later

package capture

import (
	"context"
	"errors"
	"image/color"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
)

// mitFarbwahl ersetzt den Aufruf des Farbwählers von KWin für einen Test.
func mitFarbwahl(t *testing.T, f func(ctx context.Context) (uint32, error)) {
	alt := rufeFarbwahl
	rufeFarbwahl = f
	t.Cleanup(func() { rufeFarbwahl = alt })
}

// ADR-0054: 0xAARRGGBB wird zu NRGBA, die bekannten D-Bus-Fehler zu den Fehlerwerten; der Aufruf hat eine Frist.
func TestFarbeVomBildschirm(t *testing.T) {
	var frist time.Time
	mitFarbwahl(t, func(ctx context.Context) (uint32, error) {
		frist, _ = ctx.Deadline()
		return 0xff112233, nil
	})
	vor := time.Now()
	c, err := FarbeVomBildschirm(context.Background())
	if err != nil || c != (color.NRGBA{R: 0x11, G: 0x22, B: 0x33, A: 0xff}) {
		t.Fatalf("Farbe %v, %v", c, err)
	}
	if d := frist.Sub(vor); d < zeitgrenzeInteraktiv-time.Second || d > zeitgrenzeInteraktiv+time.Second {
		t.Errorf("Frist %v, Soll %v", d, zeitgrenzeInteraktiv)
	}
	mitFarbwahl(t, func(context.Context) (uint32, error) { return 0x80a0b0c0, nil })
	if c, _ := FarbeVomBildschirm(context.Background()); c != (color.NRGBA{R: 0xa0, G: 0xb0, B: 0xc0, A: 0xff}) {
		t.Errorf("Deckkraft von KWin nicht deckend gemacht (F-1134): %v", c)
	}
	for _, fall := range []struct {
		name string
		err  error
		soll error
	}{
		{"abgebrochen", dbus.Error{Name: "org.kde.kwin.ColorPicker.Error.Cancelled", Body: []any{"Color picking got cancelled"}}, ErrAbgebrochen},
		{"kein Objekt", dbus.Error{Name: "org.freedesktop.DBus.Error.UnknownObject"}, ErrKeinFarbwaehler},
		{"keine Methode", dbus.Error{Name: "org.freedesktop.DBus.Error.UnknownMethod"}, ErrKeinFarbwaehler},
		{"kein KWin", dbus.Error{Name: "org.freedesktop.DBus.Error.ServiceUnknown"}, ErrKeinFarbwaehler},
		{"kein Besitzer", dbus.Error{Name: "org.freedesktop.DBus.Error.NameHasNoOwner"}, ErrKeinFarbwaehler},
		{"keine Schnittstelle", dbus.Error{Name: "org.freedesktop.DBus.Error.UnknownInterface"}, ErrKeinFarbwaehler},
		{"läuft schon", dbus.Error{Name: "org.freedesktop.DBus.Error.Failed", Body: []any{"Color picking is already in progress"}}, ErrFarbwahlLaeuft},
		{"kein Bus", &nutzerFehler{sentinel: ErrKeinFarbwaehler, ursache: errors.New("kein Bus")}, ErrKeinFarbwaehler},
	} {
		mitFarbwahl(t, func(context.Context) (uint32, error) { return 0, fall.err })
		if _, err := FarbeVomBildschirm(context.Background()); !errors.Is(err, fall.soll) {
			t.Errorf("%s: %v, Soll %v", fall.name, err, fall.soll)
		}
	}
	// „in progress“ unter einem anderen Fehlernamen ist kein „läuft schon“ (Kritik #360 M9).
	mitFarbwahl(t, func(context.Context) (uint32, error) {
		return 0, dbus.Error{Name: "org.example.Other", Body: []any{"in progress"}}
	})
	if _, err := FarbeVomBildschirm(context.Background()); errors.Is(err, ErrFarbwahlLaeuft) {
		t.Errorf("fremder Fehlername gilt als läuft schon: %v", err)
	}
	// Ein anderer Fehlschlag bleibt der Fehler des Busses, mit Paketpräfix.
	mitFarbwahl(t, func(context.Context) (uint32, error) {
		return 0, dbus.Error{Name: "org.freedesktop.DBus.Error.Failed", Body: []any{"something else"}}
	})
	_, err = FarbeVomBildschirm(context.Background())
	if err == nil || errors.Is(err, ErrFarbwahlLaeuft) || errors.Is(err, ErrKeinFarbwaehler) || errors.Is(err, ErrAbgebrochen) {
		t.Errorf("anderer Fehler: %v", err)
	}
	if got := err.Error(); len(got) < 9 || got[:9] != "capture: " {
		t.Errorf("ohne Präfix: %q", got)
	}
	// Meldungen für Nutzer.
	for _, s := range []error{ErrKeinFarbwaehler, ErrFarbwahlLaeuft} {
		if m := (&nutzerFehler{sentinel: s}).Error(); m == (&nutzerFehler{sentinel: ErrKeineSchnittstelle}).Error() {
			t.Errorf("%v ohne eigene Meldung: %q", s, m)
		}
	}
}

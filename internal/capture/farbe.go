// SPDX-License-Identifier: GPL-3.0-or-later

package capture

import (
	"context"
	"errors"
	"fmt"
	"image/color"
	"strings"

	"github.com/godbus/dbus/v5"
)

// Farbe vom Bildschirm über den Farbwähler von KWin (ADR-0054): Effekt colorpicker, Objekt /ColorPicker, Methode
// pick. KWin zeigt einen Hinweis und ein Fadenkreuz; die Antwort ist ein Struct mit einem uint32 0xAARRGGBB
// (QColor::rgba()).
const (
	farbwahlPfad          = dbus.ObjectPath("/ColorPicker")
	farbwahlSchnittstelle = "org.kde.kwin.ColorPicker"
	farbwahlAbgebrochen   = farbwahlSchnittstelle + ".Error.Cancelled"
	dbusFehlgeschlagen    = "org.freedesktop.DBus.Error.Failed" // „Color picking is already in progress“
)

// Fehlernamen von D-Bus, die heißen: Es gibt hier keinen Farbwähler (Dienst, Objekt, Schnittstelle oder Methode fehlt).
var farbwahlFehlt = map[string]bool{
	"org.freedesktop.DBus.Error.ServiceUnknown":   true,
	"org.freedesktop.DBus.Error.NameHasNoOwner":   true,
	"org.freedesktop.DBus.Error.UnknownObject":    true,
	"org.freedesktop.DBus.Error.UnknownInterface": true,
	"org.freedesktop.DBus.Error.UnknownMethod":    true,
}

// rufeFarbwahl ist die Naht zu D-Bus: ein Aufruf von pick über eine eigene, kurze Verbindung zum Sitzungsbus. Tests
// ersetzen sie.
var rufeFarbwahl = func(ctx context.Context) (uint32, error) {
	// Eigene Verbindung, damit sie nach dem Aufruf wieder zu ist; schon das Verbinden hält die Frist ein (F-1137).
	c, err := verbindeFarbwahl(ctx)
	if err != nil {
		if ctx.Err() != nil { // Frist oder Abbruch beim Verbinden: kein Zeichen für einen fehlenden Farbwähler (F-1149)
			return 0, fmt.Errorf("%w (%v)", ctx.Err(), err)
		}
		return 0, &nutzerFehler{sentinel: ErrKeinFarbwaehler, ursache: err}
	}
	defer c.Close()
	var antwort struct{ RGBA uint32 }
	err = c.Object(kwinDienst, farbwahlPfad).CallWithContext(ctx, farbwahlSchnittstelle+".pick", 0).Store(&antwort)
	if err != nil && ctx.Err() != nil {
		// Endet der Kontext während pick, schließt er auch die Verbindung (WithContext); deren Lesefehler kann den
		// Kontextfehler des Aufrufs überholen. Frist bleibt Frist (Kritik #414 K414-3).
		return 0, fmt.Errorf("%w (%v)", ctx.Err(), err)
	}
	return antwort.RGBA, err
}

// verbindeFarbwahl verbindet mit dem Sitzungsbus unter ctx; Tests setzen einen eigenen Bus ein.
var verbindeFarbwahl = func(ctx context.Context) (*dbus.Conn, error) {
	return dbus.ConnectSessionBus(dbus.WithContext(ctx))
}

// FarbeVomBildschirm lässt den Nutzer mit dem Farbwähler von KWin eine Farbe irgendwo auf dem Bildschirm wählen
// (ADR-0054). Der Aufruf wartet, bis der Nutzer klickt oder abbricht, höchstens zeitgrenzeInteraktiv. Fehler:
// ErrAbgebrochen (Esc, Rechtsklick), ErrKeinFarbwaehler, ErrFarbwahlLaeuft; endet ctx beim Verbinden oder während pick
// (Frist, Schließen), der eingewickelte Kontextfehler (F-1149); sonst der Fehler des Busses.
func FarbeVomBildschirm(ctx context.Context) (color.NRGBA, error) {
	ctx, ende := context.WithTimeout(ctx, zeitgrenzeInteraktiv)
	defer ende()
	v, err := rufeFarbwahl(ctx)
	if err != nil {
		return color.NRGBA{}, farbwahlFehler(err)
	}
	c := color.NRGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: uint8(v >> 24)}
	c.A = 0xff // deckend wie die Pipette im Bild: Ein Bildschirmpunkt hat keine Deckkraft (ADR-0054 Punkt 1, F-1134)
	return c, nil
}

// farbwahlFehler macht aus den bekannten Fehlern der Farbwahl die erkennbaren Fehlerwerte.
func farbwahlFehler(err error) error {
	var nf *nutzerFehler
	if errors.As(err, &nf) {
		return err
	}
	var de dbus.Error
	if errors.As(err, &de) {
		switch {
		case de.Name == farbwahlAbgebrochen:
			return &nutzerFehler{sentinel: ErrAbgebrochen, ursache: err}
		case farbwahlFehlt[de.Name]:
			return &nutzerFehler{sentinel: ErrKeinFarbwaehler, ursache: err}
		case de.Name == dbusFehlgeschlagen && strings.Contains(fmt.Sprint(de.Body...), "in progress"):
			return &nutzerFehler{sentinel: ErrFarbwahlLaeuft, ursache: err}
		}
	}
	return fmt.Errorf("capture: pick: %w", err)
}

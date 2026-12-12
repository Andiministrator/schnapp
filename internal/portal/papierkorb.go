// SPDX-License-Identifier: GPL-3.0-or-later

package portal

// Wegwerfen im Flatpak (ADR-0016 Nachtrag 17, F-1797): org.freedesktop.portal.Trash.TrashFile legt die Datei hinter
// einem Deskriptor in den Papierkorb des Desktops. xdg-desktop-portal setzt es selbst um, ohne Backend; es verlangt
// einen zum Schreiben geöffneten Deskriptor und antwortet mit 1 (verschoben) oder einem anderen Wert (gescheitert).

import (
	"context"
	"errors"
	"fmt"

	"github.com/godbus/dbus/v5"
)

const papierkorbMethode = "org.freedesktop.portal.Trash.TrashFile"

// ErrPapierkorbAbgelehnt: Das Portal hat die Datei nicht verschoben (Ergebnis nicht 1).
var ErrPapierkorbAbgelehnt = errors.New("portal: der Papierkorb hat die Datei nicht angenommen")

// papierkorbRuf ruft TrashFile mit dem Deskriptor fd auf dem Sitzungsbus auf; Naht für Tests.
var papierkorbRuf = func(ctx context.Context, fd int) (uint32, error) {
	c, err := dbus.ConnectSessionBus()
	if err != nil {
		return 0, errKeinPortal(err)
	}
	defer c.Close()
	var ergebnis uint32
	err = c.Object(dienst, objekt).CallWithContext(ctx, papierkorbMethode, 0, dbus.UnixFD(fd)).Store(&ergebnis)
	return ergebnis, err
}

// InDenPapierkorb legt die Datei hinter fd über das Portal in den Papierkorb des Desktops. fd muss zum Schreiben
// offen sein; der Aufrufer behält ihn und schließt ihn. Fehlt das Portal, kommt ErrKeinPortal, lehnt es ab,
// ErrPapierkorbAbgelehnt.
func InDenPapierkorb(ctx context.Context, fd int) error {
	if fd < 0 {
		return ErrKeineDatei
	}
	ergebnis, err := papierkorbRuf(ctx, fd)
	switch {
	case err != nil && keinDienst(err):
		return errKeinPortal(err)
	case err != nil:
		return err
	case ergebnis != 1:
		return fmt.Errorf("%w (Ergebnis %d)", ErrPapierkorbAbgelehnt, ergebnis)
	}
	return nil
}

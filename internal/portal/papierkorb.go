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

// verbindePapierkorb baut die Verbindung zum Sitzungsbus auf. Mit WithContext schließt godbus eine Verbindung, deren
// Anmeldung oder Hello bei Ablauf von ctx noch hängt, selbst (Verify 2 S21 W-3). Naht für Tests.
var verbindePapierkorb = func(ctx context.Context) (*dbus.Conn, error) {
	return dbus.ConnectSessionBus(dbus.WithContext(ctx))
}

// verbindeMitFrist baut die Verbindung auf, aber nicht länger als ctx erlaubt: Die Suche nach der Adresse und das
// Verbinden selbst kennen keine Frist, und ein Bus, der dabei nicht antwortet, hielte den Ruf (und darüber die Sperre
// der Bibliothek) sonst unbegrenzt (Verify S21 V-2). Kommt die Verbindung nach der Frist doch noch, wird sie
// geschlossen.
func verbindeMitFrist(ctx context.Context) (*dbus.Conn, error) {
	type ergebnis struct {
		c   *dbus.Conn
		err error
	}
	fertig := make(chan ergebnis, 1)
	// Die Naht vorher lesen: Die Goroutine kann den Ruf überleben (Frist um), und ein Test setzt die Naht in seinem
	// Cleanup zurück, während sie noch läuft (Data Race, F-1818).
	verbinde := verbindePapierkorb
	go func() {
		c, err := verbinde(ctx)
		fertig <- ergebnis{c, err}
	}()
	select {
	case e := <-fertig:
		return e.c, e.err
	case <-ctx.Done():
		go func() {
			if e := <-fertig; e.c != nil {
				_ = e.c.Close()
			}
		}()
		return nil, ctx.Err()
	}
}

// papierkorbRuf ruft TrashFile mit dem Deskriptor fd auf dem Sitzungsbus auf; Naht für Tests.
var papierkorbRuf = func(ctx context.Context, fd int) (uint32, error) {
	c, err := verbindeMitFrist(ctx)
	if err != nil {
		// Ist die Frist um (oder der Ruf abgebrochen), ist das kein fehlendes Portal: WithContext schließt die hängende
		// Verbindung selbst, und deren Lesefehler kann vor ctx.Done ankommen (Kritik 2 S21 K-1).
		if ctx.Err() != nil {
			return 0, ctx.Err()
		}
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

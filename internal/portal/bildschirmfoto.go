// SPDX-License-Identifier: GPL-3.0-or-later

package portal

import (
	"context"
	"fmt"

	"github.com/godbus/dbus/v5"

	"github.com/Andiministrator/schnapp/internal/errprefix"
)

// screenshotSchnittstelle ist org.freedesktop.portal.Screenshot (ADR-0079).
const screenshotSchnittstelle = "org.freedesktop.portal.Screenshot"

// Bildschirmfoto bittet das Portal um ein Bildschirmfoto und liefert die URI der Datei, die das Portal dafür anlegt
// (ADR-0079 Punkt 1). interaktiv: Der Desktop bietet vor der Aufnahme seine Auswahl an (Bereich, Fenster,
// Bildschirm); sonst nimmt er den ganzen Desktop auf, unter GNOME womöglich nach einer Rückfrage. Abbruch im Dialog:
// ErrAbgebrochen.
func (d *Dialog) Bildschirmfoto(ctx context.Context, interaktiv bool) (uri string, fehler error) {
	defer errprefix.Defer("portal", &fehler)
	r, err := d.anfrage(ctx, func(token string) (dbus.ObjectPath, error) {
		return d.t.RufeAnfrage(ctx, screenshotSchnittstelle, "Screenshot", "", map[string]dbus.Variant{
			"handle_token": dbus.MakeVariant(token),
			"modal":        dbus.MakeVariant(true),
			"interactive":  dbus.MakeVariant(interaktiv),
		})
	})
	if err != nil {
		return "", err
	}
	if err := antwortCode(r); err != nil {
		return "", err
	}
	if v, ok := r.Ergebnisse["uri"]; ok {
		if s, ok := v.Value().(string); ok && s != "" {
			return s, nil
		}
	}
	return "", ErrOhneDatei
}

// Farbe fragt das Portal nach der Farbe eines Bildschirmpunkts, den der Nutzer wählt (PickColor, ADR-0079 Punkt 4):
// Rot, Grün und Blau in sRGB von 0 bis 1.
func (d *Dialog) Farbe(ctx context.Context) (rgb [3]float64, fehler error) {
	defer errprefix.Defer("portal", &fehler)
	r, err := d.anfrage(ctx, func(token string) (dbus.ObjectPath, error) {
		return d.t.RufeAnfrage(ctx, screenshotSchnittstelle, "PickColor", "", map[string]dbus.Variant{
			"handle_token": dbus.MakeVariant(token),
		})
	})
	if err != nil {
		return rgb, err
	}
	if err := antwortCode(r); err != nil {
		return rgb, err
	}
	v, ok := r.Ergebnisse["color"]
	if !ok {
		return rgb, fmt.Errorf("%w: ohne color", ErrAntwort)
	}
	var c struct{ R, G, B float64 }
	if err := v.Store(&c); err != nil {
		return rgb, fmt.Errorf("%w: color %v", ErrAntwort, err)
	}
	for i, w := range []float64{c.R, c.G, c.B} {
		if !(w >= 0 && w <= 1) { // auch NaN
			return [3]float64{}, fmt.Errorf("%w: color außerhalb 0…1", ErrAntwort)
		}
		rgb[i] = w
	}
	return rgb, nil
}

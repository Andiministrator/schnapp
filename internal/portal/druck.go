// SPDX-License-Identifier: GPL-3.0-or-later

package portal

import (
	"context"
	"errors"
	"fmt"

	"github.com/godbus/dbus/v5"

	"github.com/Andiministrator/schnapp/internal/errprefix"
)

// Drucken über org.freedesktop.portal.Print (ADR-0057): PreparePrint zeigt den Druckdialog des Desktops und liefert
// Einstellungen, Seite und ein Token; Print druckt die Datei hinter einem Deskriptor (PDF) mit diesem Token.

const druckSchnittstelle = "org.freedesktop.portal.Print"

var (
	// ErrDruckUnbestaetigt: Print endete mit Code 2. xdg-desktop-portal-kde meldet so auch einen gelungenen Druck auf
	// einen Drucker (print.cpp: Exit 0 von lpr wird zu OtherError); der Auftrag ist übergeben, bestätigt ist er nicht
	// (ADR-0057 Nachtrag 1, Kritik 3245c15 K-1).
	ErrDruckUnbestaetigt = errors.New("portal: Druck übergeben, nicht bestätigt")
	// ErrDruckGescheitert: Print endete mit Code 1. Nach bestätigtem Dialog ist das kein Abbruch durch den Nutzer;
	// KDE meldet so einen Fehler von lpr.
	ErrDruckGescheitert = errors.New("portal: Druck gescheitert")
)

// Druckwahl ist die Antwort von PreparePrint: die Seite (Papier und Ränder in mm, quer) und das Token für Print.
// Einstellungen und Seite gehen unverändert weiter, falls sie gebraucht werden.
type Druckwahl struct {
	BreiteMM, HoeheMM float64 // Papier; 0: nicht gemeldet
	RandMM            float64 // größter der vier Ränder
	Quer              bool    // Orientation landscape oder reverse-landscape
	Token             uint32
}

// Papier ist ein Papierformat für die Vorbelegung des Druckdialogs (ADR-0057 Nachtrag 2 Punkt 3): Name nach PWG wie
// GTK ihn führt (iso_a4, na_letter), PPD-Name, Maße hochkant in mm.
type Papier struct {
	Name, PPD         string
	BreiteMM, HoeheMM float64
}

// Druckvorgabe belegt den Druckdialog vor: Ausrichtung, wahlweise Papier (Name leer: keins) und Rand in mm (0: keiner).
type Druckvorgabe struct {
	Quer   bool
	Papier Papier
	RandMM float64
}

// DruckVorbereiten zeigt den Druckdialog (PreparePrint) für titel; quer belegt die Ausrichtung vor. Abbruch:
// ErrAbgebrochen.
func (d *Dialog) DruckVorbereiten(ctx context.Context, titel string, quer bool) (Druckwahl, error) {
	return d.DruckVorbereitenMit(ctx, titel, Druckvorgabe{Quer: quer})
}

// DruckVorbereitenMit zeigt den Druckdialog mit der Vorbelegung v: orientation in den Einstellungen und der Seite,
// mit Papier dazu paper-format sowie PPDName, Name, Width, Height und die vier Ränder in der Seite. Ob der Dialog sie
// übernimmt, entscheidet der Desktop.
func (d *Dialog) DruckVorbereitenMit(ctx context.Context, titel string, v Druckvorgabe) (w Druckwahl, fehler error) {
	defer errprefix.Defer("portal", &fehler)
	ausrichtung := "portrait"
	if v.Quer {
		ausrichtung = "landscape"
	}
	einstellungen := map[string]dbus.Variant{"orientation": dbus.MakeVariant(ausrichtung)}
	seite := map[string]dbus.Variant{"Orientation": dbus.MakeVariant(ausrichtung)}
	if p := v.Papier; p.Name != "" && p.BreiteMM > 0 && p.HoeheMM > 0 {
		einstellungen["paper-format"] = dbus.MakeVariant(p.Name)
		seite["Name"] = dbus.MakeVariant(p.Name)
		seite["PPDName"] = dbus.MakeVariant(p.PPD)
		seite["DisplayName"] = dbus.MakeVariant(p.PPD)
		seite["Width"] = dbus.MakeVariant(p.BreiteMM)
		seite["Height"] = dbus.MakeVariant(p.HoeheMM)
	}
	if v.RandMM > 0 {
		for _, k := range []string{"MarginTop", "MarginBottom", "MarginLeft", "MarginRight"} {
			seite[k] = dbus.MakeVariant(v.RandMM)
		}
	}
	r, err := d.anfrage(ctx, func(token string) (dbus.ObjectPath, error) {
		opt := map[string]dbus.Variant{
			"handle_token":                  dbus.MakeVariant(token),
			"modal":                         dbus.MakeVariant(true),
			"supported_output_file_formats": dbus.MakeVariant([]string{"pdf"}),
		}
		return d.t.RufeDruck(ctx, "PreparePrint", titel, einstellungen, seite, opt)
	})
	if err != nil {
		return Druckwahl{}, err
	}
	if err := antwortCode(r); err != nil {
		return Druckwahl{}, err
	}
	return druckwahlAus(r.Ergebnisse)
}

// druckwahlAus liest page-setup und token aus der Antwort von PreparePrint.
func druckwahlAus(erg map[string]dbus.Variant) (Druckwahl, error) {
	var w Druckwahl
	v, ok := erg["token"]
	if !ok {
		return Druckwahl{}, fmt.Errorf("%w: Antwort ohne token", ErrAntwort)
	}
	if err := v.Store(&w.Token); err != nil {
		return Druckwahl{}, fmt.Errorf("%w: token %v", ErrAntwort, err)
	}
	var seite map[string]dbus.Variant
	if v, ok := erg["page-setup"]; ok {
		_ = v.Store(&seite) // fehlt oder falsch: Voreinstellung der Oberfläche (ADR-0057 Punkt 3)
	}
	zahl := func(k string) float64 {
		var f float64
		if v, ok := seite[k]; ok && v.Store(&f) == nil && f > 0 && f < 1e5 {
			return f
		}
		return 0
	}
	w.BreiteMM, w.HoeheMM = zahl("Width"), zahl("Height")
	for _, k := range []string{"MarginTop", "MarginBottom", "MarginLeft", "MarginRight"} {
		w.RandMM = max(w.RandMM, zahl(k))
	}
	var o string
	if v, ok := seite["Orientation"]; ok && v.Store(&o) == nil {
		w.Quer = o == "landscape" || o == "reverse-landscape" || o == "reverse_landscape" // beide Schreibweisen (K-7)
	}
	return w, nil
}

// Drucke sendet die Datei hinter fd (PDF, lesbar ab Anfang) mit dem Token aus DruckVorbereiten an den Druck (Print).
func (d *Dialog) Drucke(ctx context.Context, titel string, fd int, token uint32) (fehler error) {
	defer errprefix.Defer("portal", &fehler)
	r, err := d.anfrage(ctx, func(t string) (dbus.ObjectPath, error) {
		opt := map[string]dbus.Variant{
			"handle_token": dbus.MakeVariant(t),
			"modal":        dbus.MakeVariant(true),
			"token":        dbus.MakeVariant(token),
		}
		return d.t.RufeDruck(ctx, "Print", titel, dbus.UnixFD(fd), opt)
	})
	if err != nil {
		return err
	}
	if r.Err != nil {
		return r.Err
	}
	switch r.Code {
	case antwortOK:
		return nil
	case antwortAbgebrochen:
		return ErrDruckGescheitert
	}
	return fmt.Errorf("%w (Antwort %d)", ErrDruckUnbestaetigt, r.Code)
}

// antwortCode übersetzt den Code von Request.Response: 0 gut, 1 abgebrochen, sonst Fehler.
func antwortCode(r Antwort) error {
	if r.Err != nil {
		return r.Err
	}
	switch r.Code {
	case antwortOK:
		return nil
	case antwortAbgebrochen:
		return ErrAbgebrochen
	}
	return fmt.Errorf("%w (Antwort %d)", ErrAntwort, r.Code)
}

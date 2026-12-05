// SPDX-License-Identifier: GPL-3.0-or-later

package portal

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/godbus/dbus/v5"
)

// ADR-0057: PreparePrint mit Titel, vorbelegter Ausrichtung, PDF als Format; die Antwort liefert Papier, größten Rand,
// Ausrichtung und Token.
func TestDruckVorbereiten(t *testing.T) {
	seite := map[string]dbus.Variant{
		"Width": dbus.MakeVariant(210.0), "Height": dbus.MakeVariant(297.0),
		"MarginTop": dbus.MakeVariant(5.0), "MarginLeft": dbus.MakeVariant(12.5), "MarginRight": dbus.MakeVariant(3.0),
		"Orientation": dbus.MakeVariant("reverse-landscape"),
	}
	a := &attrappe{name: ":1.7", antwort: &Antwort{Code: 0, Ergebnisse: map[string]dbus.Variant{
		"settings": dbus.MakeVariant(map[string]dbus.Variant{}), "page-setup": dbus.MakeVariant(seite), "token": dbus.MakeVariant(uint32(42)),
	}}}
	d := &Dialog{t: a, token: func() string { return "t1" }}
	w, err := d.DruckVorbereiten(context.Background(), "Aufnahme.png", true)
	if err != nil {
		t.Fatal(err)
	}
	if w != (Druckwahl{BreiteMM: 210, HoeheMM: 297, RandMM: 12.5, Quer: true, Token: 42}) {
		t.Errorf("Wahl %+v", w)
	}
	if len(a.ablauf) < 2 || a.ablauf[1] != "PreparePrint" || len(a.druckArgs) != 1 {
		t.Fatalf("Ablauf %v", a.ablauf)
	}
	args := a.druckArgs[0]
	if args[0] != "Aufnahme.png" || args[1].(map[string]dbus.Variant)["orientation"].Value() != "landscape" ||
		args[2].(map[string]dbus.Variant)["Orientation"].Value() != "landscape" {
		t.Errorf("Argumente %v", args)
	}
	if f := a.letzteOpt["supported_output_file_formats"].Value(); f == nil || f.([]string)[0] != "pdf" {
		t.Errorf("Formate %v", f)
	}
	// Hochkant vorbelegt; Antwort ohne page-setup: nur Token.
	a.antwort = &Antwort{Code: 0, Ergebnisse: map[string]dbus.Variant{"token": dbus.MakeVariant(uint32(7))}}
	if w, err := d.DruckVorbereiten(context.Background(), "x", false); err != nil || w != (Druckwahl{Token: 7}) ||
		a.druckArgs[1][1].(map[string]dbus.Variant)["orientation"].Value() != "portrait" {
		t.Errorf("ohne Seite: %+v %v", w, err)
	}
	// Abbruch, Fehlercode, fehlendes Token, unsinnige Maße.
	a.antwort = &Antwort{Code: 1}
	if _, err := d.DruckVorbereiten(context.Background(), "x", false); !errors.Is(err, ErrAbgebrochen) || !strings.HasPrefix(err.Error(), "portal: ") {
		t.Errorf("Abbruch: %v", err)
	}
	a.antwort = &Antwort{Code: 2}
	if _, err := d.DruckVorbereiten(context.Background(), "x", false); !errors.Is(err, ErrAntwort) {
		t.Errorf("Code 2: %v", err)
	}
	a.antwort = &Antwort{Code: 0, Ergebnisse: map[string]dbus.Variant{}}
	if _, err := d.DruckVorbereiten(context.Background(), "x", false); !errors.Is(err, ErrAntwort) {
		t.Errorf("ohne Token: %v", err)
	}
	seite = map[string]dbus.Variant{"Width": dbus.MakeVariant(-1.0), "Height": dbus.MakeVariant("A4"), "MarginTop": dbus.MakeVariant(1e9)}
	a.antwort = &Antwort{Code: 0, Ergebnisse: map[string]dbus.Variant{"page-setup": dbus.MakeVariant(seite), "token": dbus.MakeVariant(uint32(1))}}
	if w, err := d.DruckVorbereiten(context.Background(), "x", false); err != nil || w != (Druckwahl{Token: 1}) {
		t.Errorf("unsinnige Seite: %+v %v", w, err)
	}
}

// ADR-0057: Print mit Deskriptor und Token; Abbruch und Fehler kommen zurück.
func TestDrucke(t *testing.T) {
	a := &attrappe{name: ":1.7", antwort: &Antwort{Code: 0, Ergebnisse: map[string]dbus.Variant{}}}
	d := &Dialog{t: a, token: func() string { return "t2" }}
	if err := d.Drucke(context.Background(), "Aufnahme.png", 9, 42); err != nil {
		t.Fatal(err)
	}
	if a.ablauf[1] != "Print" || a.druckArgs[0][0] != "Aufnahme.png" || a.druckArgs[0][1] != dbus.UnixFD(9) ||
		a.letzteOpt["token"].Value() != uint32(42) {
		t.Errorf("Ablauf %v, Argumente %v, Optionen %v", a.ablauf, a.druckArgs, a.letzteOpt)
	}
	// Kritik 3245c15 K-1: Code 1 ist nach bestätigtem Dialog ein Fehler (KDE: lpr scheiterte), Code 2 ein übergebener,
	// nicht bestätigter Druck (KDE meldet so auch Erfolg).
	a.antwort = &Antwort{Code: 1}
	if err := d.Drucke(context.Background(), "x", 9, 1); !errors.Is(err, ErrDruckGescheitert) || errors.Is(err, ErrAbgebrochen) {
		t.Errorf("Code 1: %v", err)
	}
	a.antwort = &Antwort{Code: 2}
	if err := d.Drucke(context.Background(), "x", 9, 1); !errors.Is(err, ErrDruckUnbestaetigt) || strings.Count(err.Error(), "portal:") != 1 {
		t.Errorf("Code 2: %v", err)
	}
	if a.letzteOpt["modal"].Value() != true {
		t.Errorf("Print ohne modal: %v", a.letzteOpt)
	}
	a.antwort, a.fehler = nil, errKeinPortal(errors.New("kein Dienst"))
	if err := d.Drucke(context.Background(), "x", 9, 1); !errors.Is(err, ErrKeinPortal) {
		t.Errorf("kein Portal: %v", err)
	}
}

// Kritik 3245c15 K-7: reverse_landscape mit Unterstrich gilt ebenfalls als quer.
func TestDruckwahlUnterstrich(t *testing.T) {
	for o, quer := range map[string]bool{"reverse_landscape": true, "reverse-landscape": true, "landscape": true, "portrait": false, "reverse_portrait": false} {
		w, err := druckwahlAus(map[string]dbus.Variant{"token": dbus.MakeVariant(uint32(1)),
			"page-setup": dbus.MakeVariant(map[string]dbus.Variant{"Orientation": dbus.MakeVariant(o)})})
		if err != nil || w.Quer != quer {
			t.Errorf("%s: quer %v, %v", o, w.Quer, err)
		}
	}
}

// ADR-0057 Nachtrag 2 Punkt 3: Die Vorbelegung trägt Papier und Rand in Einstellungen und Seite; ohne Papier nur die
// Ausrichtung wie bisher.
func TestDruckVorbereitenMitVorgabe(t *testing.T) {
	a := &attrappe{name: ":1.7", antwort: &Antwort{Code: 0, Ergebnisse: map[string]dbus.Variant{"token": dbus.MakeVariant(uint32(3))}}}
	d := &Dialog{t: a, token: func() string { return "t1" }}
	v := Druckvorgabe{Quer: true, Papier: Papier{Name: "na_letter", PPD: "Letter", BreiteMM: 215.9, HoeheMM: 279.4}, RandMM: 12}
	if _, err := d.DruckVorbereitenMit(context.Background(), "x", v); err != nil {
		t.Fatal(err)
	}
	ein, seite := a.druckArgs[0][1].(map[string]dbus.Variant), a.druckArgs[0][2].(map[string]dbus.Variant)
	if ein["paper-format"].Value() != "na_letter" || ein["orientation"].Value() != "landscape" {
		t.Errorf("Einstellungen %v", ein)
	}
	if seite["PPDName"].Value() != "Letter" || seite["Width"].Value() != 215.9 || seite["Height"].Value() != 279.4 ||
		seite["MarginLeft"].Value() != 12.0 || seite["Orientation"].Value() != "landscape" {
		t.Errorf("Seite %v", seite)
	}
	if _, err := d.DruckVorbereitenMit(context.Background(), "x", Druckvorgabe{}); err != nil {
		t.Fatal(err)
	}
	if ein, seite := a.druckArgs[1][1].(map[string]dbus.Variant), a.druckArgs[1][2].(map[string]dbus.Variant); len(ein) != 1 || len(seite) != 1 {
		t.Errorf("ohne Papier: %v %v", ein, seite)
	}
}

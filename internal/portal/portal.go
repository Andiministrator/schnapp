// SPDX-License-Identifier: GPL-3.0-or-later

// Package portal spricht das Desktop-Portal über D-Bus an, ohne Gio: die Dateidialoge zum Speichern und Öffnen
// (org.freedesktop.portal.FileChooser.SaveFile/OpenFile, ADR-0025, ADR-0026 Nachtrag 11). Der Busaufruf liegt hinter der Schnittstelle transport,
// damit Aufbau der Anfrage und Auswertung der Antwort ohne echten Bus prüfbar sind.
package portal

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"github.com/godbus/dbus/v5"

	"github.com/Andiministrator/schnapp/internal/errprefix"
)

const (
	dienst             = "org.freedesktop.portal.Desktop"
	objekt             = dbus.ObjectPath("/org/freedesktop/portal/desktop")
	fileChooser        = "org.freedesktop.portal.FileChooser"
	schnittstelleReq   = "org.freedesktop.portal.Request"
	signalAntwort      = "Response"
	musterGlob         = 0 // Art 0: Glob-Muster, Art 1: MIME-Typ (Portal-Spezifikation)
	musterMIME         = 1
	antwortOK          = 0
	antwortAbgebrochen = 1
)

var (
	// ErrAbgebrochen: Der Nutzer hat den Dialog abgebrochen (Antwort 1). Kein Fehler im eigentlichen Sinn.
	ErrAbgebrochen = errors.New("portal: Dialog abgebrochen")
	// ErrKeinPortal: Es gibt keinen Sitzungsbus oder keinen Portal-Dienst mit FileChooser.
	ErrKeinPortal = errors.New("portal: kein Desktop-Portal verfügbar")
	// ErrVerbindung: Die Busverbindung wurde getrennt, bevor eine Antwort kam (A-2).
	ErrVerbindung = errors.New("portal: Busverbindung getrennt")
	// ErrAntwort: Das Portal beendete den Dialog mit einem Fehlercode (Antwort weder 0 noch 1).
	ErrAntwort = errors.New("portal: Dialog endete ohne Ergebnis")
	// ErrOhneDatei: Antwort ohne lesbare Datei-Adresse.
	ErrOhneDatei = errors.New("portal: Antwort ohne Datei")
)

// Filter ist ein Dateifilter des Dialogs (Name, dazu Globs und MIME-Typen).
type Filter struct {
	Name  string
	Globs []string
	MIMEs []string
}

// Anfrage beschreibt einen Speichern-Dialog.
type Anfrage struct {
	Titel     string
	Dateiname string // Vorschlag (current_name)
	Filter    []Filter
	Aktuell   int // Index des voreingestellten Filters
	// Auswahl sind Auswahllisten im Dialog (Option choices; ADR-0055). Ob das Portal sie zeigt, ist nicht zugesagt.
	Auswahl []Auswahl
}

// Auswahl ist eine Auswahlliste im Dialog: Kennung, Beschriftung, Einträge (Kennung, Beschriftung) und die
// voreingestellte Kennung.
type Auswahl struct {
	ID, Name string
	Werte    [][2]string
	Vorgabe  string
}

// Ergebnis ist die Wahl des Nutzers.
type Ergebnis struct {
	URI    string
	Filter int // Index in Anfrage.Filter, -1 wenn nicht bestimmbar
	// Auswahl: gewählte Kennung je Auswahlliste (choices der Antwort); fehlt eine, hat das Portal sie nicht gemeldet.
	Auswahl map[string]string
}

// Antwort ist das Signal Request.Response, schon aus dem Bus-Paket gelöst.
type Antwort struct {
	Code       uint32
	Ergebnisse map[string]dbus.Variant
	Err        error // gesetzt, wenn statt eines Signals ein Fehler eintrifft (getrennte Verbindung, A-2)
}

// transport ist der Busaufruf. Die echte Umsetzung steht in dbus.go, die Tests nehmen eine Attrappe.
type transport interface {
	// Name ist der eindeutige Verbindungsname (":1.42").
	Name() string
	// Abonniere meldet sich für Response auf pfad an; erst wenn die Methode zurückkehrt, ist die Anmeldung wirksam.
	Abonniere(pfad dbus.ObjectPath) (<-chan Antwort, func(), error)
	// Rufe ruft FileChooser.<methode> auf ("SaveFile" oder "OpenFile") und liefert den Pfad der Anfrage.
	Rufe(ctx context.Context, methode, elternfenster, titel string, optionen map[string]dbus.Variant) (dbus.ObjectPath, error)
	// RufeDruck ruft Print.<methode> ("PreparePrint" oder "Print") mit den Argumenten nach dem Elternfenster auf (ADR-0057).
	RufeDruck(ctx context.Context, methode string, args ...any) (dbus.ObjectPath, error)
	// RufeAnfrage ruft <schnittstelle>.<methode> mit args auf und liefert den Pfad der Anfrage (RemoteDesktop,
	// ADR-0073: CreateSession, SelectDevices, Start).
	RufeAnfrage(ctx context.Context, schnittstelle, methode string, args ...any) (dbus.ObjectPath, error)
	// Sende ruft <schnittstelle>.<methode> ohne Rückgabewert auf (RemoteDesktop.Notify*).
	Sende(ctx context.Context, schnittstelle, methode string, args ...any) error
	// SchliesseSitzung beendet eine Portal-Sitzung (Session.Close), soweit möglich.
	SchliesseSitzung(pfad dbus.ObjectPath)
	// Schliesse bricht eine offene Anfrage ab (Request.Close), soweit möglich.
	Schliesse(pfad dbus.ObjectPath)
	Close() error
}

// Dialog öffnet Dateidialoge über das Portal.
type Dialog struct {
	t     transport
	token func() string
}

// Neu verbindet mit dem Sitzungsbus. Ohne Bus: ErrKeinPortal.
func Neu() (*Dialog, error) {
	t, err := neuerDBusTransport()
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrKeinPortal, err)
	}
	return &Dialog{t: t, token: zufallsToken}, nil
}

// Close gibt die Verbindung frei.
func (d *Dialog) Close() error { return errprefix.Wrap("portal", d.t.Close()) }

func zufallsToken() string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "schnapp_0"
	}
	return "schnapp_" + hex.EncodeToString(b[:])
}

// RequestPfad ist der Objektpfad, unter dem das Portal die Antwort sendet:
// /org/freedesktop/portal/desktop/request/<Absender ohne ':' und mit '_' statt '.'>/<Token>.
func RequestPfad(absender, token string) dbus.ObjectPath {
	s := strings.ReplaceAll(strings.TrimPrefix(absender, ":"), ".", "_")
	return dbus.ObjectPath("/org/freedesktop/portal/desktop/request/" + s + "/" + token)
}

type musterD struct {
	Art    uint32
	Muster string
}

// filterD ist die Drahtform (sa(us)).
type filterD struct {
	Name   string
	Muster []musterD
}

func drahtFilter(f Filter) filterD {
	w := filterD{Name: f.Name, Muster: []musterD{}}
	for _, g := range f.Globs {
		w.Muster = append(w.Muster, musterD{musterGlob, g})
	}
	for _, m := range f.MIMEs {
		w.Muster = append(w.Muster, musterD{musterMIME, m})
	}
	return w
}

// auswahlD ist die Drahtform einer Auswahlliste (ssa(ss)s).
type auswahlD struct {
	ID, Name string
	Werte    []wertD
	Vorgabe  string
}

// wertD ist ein Eintrag (ss): Kennung, Beschriftung — auch die Form der gewählten Werte in der Antwort.
type wertD struct {
	ID, Name string
}

// baueOptionen setzt die Optionen von SaveFile zusammen.
func baueOptionen(token string, a Anfrage) map[string]dbus.Variant {
	opt := map[string]dbus.Variant{
		"handle_token": dbus.MakeVariant(token),
		"modal":        dbus.MakeVariant(true),
	}
	if a.Dateiname != "" {
		opt["current_name"] = dbus.MakeVariant(a.Dateiname)
	}
	if len(a.Filter) > 0 {
		fl := make([]filterD, len(a.Filter))
		for i, f := range a.Filter {
			fl[i] = drahtFilter(f)
		}
		opt["filters"] = dbus.MakeVariant(fl)
		if a.Aktuell >= 0 && a.Aktuell < len(fl) {
			opt["current_filter"] = dbus.MakeVariant(fl[a.Aktuell])
		}
	}
	if len(a.Auswahl) > 0 {
		al := make([]auswahlD, len(a.Auswahl))
		for i, w := range a.Auswahl {
			al[i] = auswahlD{ID: w.ID, Name: w.Name, Werte: []wertD{}, Vorgabe: w.Vorgabe}
			for _, v := range w.Werte {
				al[i].Werte = append(al[i].Werte, wertD{v[0], v[1]})
			}
		}
		opt["choices"] = dbus.MakeVariant(al)
	}
	return opt
}

// Speichern zeigt den Dialog und wartet auf die Antwort (oder auf ctx). Die Anmeldung für Request.Response steht vor
// dem Aufruf von SaveFile: Das Portal kann antworten, bevor der Aufruf zurückkehrt (bekannte Wettlauf-Falle).
func (d *Dialog) Speichern(ctx context.Context, a Anfrage) (Ergebnis, error) {
	return d.dialog(ctx, "SaveFile", a, baueOptionen)
}

// Oeffnen zeigt den Dialog zum Öffnen einer Datei (OpenFile, eine Datei, ohne Vorschlag für den Namen) und wartet wie
// Speichern auf die Antwort (ADR-0026 Nachtrag 11, Karte #326).
func (d *Dialog) Oeffnen(ctx context.Context, a Anfrage) (Ergebnis, error) {
	return d.dialog(ctx, "OpenFile", a, func(token string, a Anfrage) map[string]dbus.Variant {
		a.Dateiname = "" // OpenFile kennt kein current_name
		opt := baueOptionen(token, a)
		opt["multiple"] = dbus.MakeVariant(false)
		return opt
	})
}

// Ordner zeigt den Dialog zur Wahl eines Ordners (OpenFile mit directory, Portal-Version 3; ADR-0055) und wartet wie
// Speichern auf die Antwort. Filter und Dateiname gelten nicht, Auswahllisten schon.
func (d *Dialog) Ordner(ctx context.Context, a Anfrage) (Ergebnis, error) {
	const methode = "OpenFile" // mit directory: ein Ordner statt einer Datei
	return d.dialog(ctx, methode, a, func(token string, a Anfrage) map[string]dbus.Variant {
		a.Dateiname, a.Filter = "", nil
		opt := baueOptionen(token, a)
		opt["directory"], opt["multiple"] = dbus.MakeVariant(true), dbus.MakeVariant(false)
		return opt
	})
}

// dialog ist der gemeinsame Ablauf beider Dialoge.
func (d *Dialog) dialog(ctx context.Context, methode string, a Anfrage,
	optionen func(string, Anfrage) map[string]dbus.Variant) (erg Ergebnis, fehler error) {
	defer errprefix.Defer("portal", &fehler) // ADR-0019 Nachtrag 2: D-Bus- und Kontextfehler tragen das Präfix (F-379)
	r, err := d.anfrage(ctx, func(token string) (dbus.ObjectPath, error) {
		return d.t.Rufe(ctx, methode, "", a.Titel, optionen(token, a))
	})
	if err != nil {
		return Ergebnis{}, err
	}
	return auswerten(r, a)
}

// anfrage ist der gemeinsame Ablauf jeder Portal-Anfrage mit Request.Response (Dateidialoge, Druck, ADR-0057): erst für
// die Antwort anmelden, dann rufen (das Portal kann antworten, bevor der Aufruf zurückkehrt), dann auf die Antwort
// oder das Ende von ctx warten; bei diesem wird die Anfrage geschlossen.
func (d *Dialog) anfrage(ctx context.Context, rufe func(token string) (dbus.ObjectPath, error)) (Antwort, error) {
	token := d.token()
	pfad := RequestPfad(d.t.Name(), token)
	ch, ab, err := d.t.Abonniere(pfad)
	if err != nil {
		return Antwort{}, err
	}
	defer ab()
	handle, err := rufe(token)
	if err != nil {
		if ctx.Err() != nil { // der Kontext endete während des Aufrufs: das Portal kann die Anfrage schon angelegt haben (A-8)
			d.t.Schliesse(pfad)
		}
		return Antwort{}, err
	}
	var ch2 <-chan Antwort
	if handle != pfad && handle != "" { // ältere Portale: anderer Pfad als erwartet, dann dort zusätzlich lauschen
		c, ab2, err := d.t.Abonniere(handle)
		if err == nil {
			defer ab2()
			ch2 = c
		}
	}
	select {
	case r := <-ch:
		return r, nil
	case r := <-ch2:
		return r, nil
	case <-ctx.Done():
		if handle == "" {
			handle = pfad
		}
		d.t.Schliesse(handle)
		return Antwort{}, ctx.Err()
	}
}

// auswerten übersetzt Request.Response: 0 = Wahl, 1 = abgebrochen, sonst Fehler.
func auswerten(r Antwort, a Anfrage) (Ergebnis, error) {
	if r.Err != nil {
		return Ergebnis{}, r.Err
	}
	switch r.Code {
	case antwortAbgebrochen:
		return Ergebnis{}, ErrAbgebrochen
	case antwortOK:
	default:
		return Ergebnis{}, fmt.Errorf("%w (Antwort %d)", ErrAntwort, r.Code)
	}
	var uris []string
	if v, ok := r.Ergebnisse["uris"]; ok {
		if err := v.Store(&uris); err != nil {
			return Ergebnis{}, fmt.Errorf("%w: %v", ErrOhneDatei, err)
		}
	}
	if len(uris) == 0 {
		return Ergebnis{}, ErrOhneDatei
	}
	erg := Ergebnis{URI: uris[0], Filter: -1}
	if v, ok := r.Ergebnisse["current_filter"]; ok {
		var f filterD
		if err := v.Store(&f); err == nil {
			for i, g := range a.Filter {
				if g.Name == f.Name {
					erg.Filter = i
					break
				}
			}
		}
	}
	if v, ok := r.Ergebnisse["choices"]; ok {
		var gewaehlt []wertD
		if err := v.Store(&gewaehlt); err == nil && len(gewaehlt) > 0 {
			erg.Auswahl = map[string]string{}
			for _, w := range gewaehlt {
				erg.Auswahl[w.ID] = w.Name // in der Antwort: Kennung der Liste, Kennung des Werts
			}
		}
	}
	return erg, nil
}

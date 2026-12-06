// SPDX-License-Identifier: GPL-3.0-or-later

package portal

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/godbus/dbus/v5"

	"github.com/Andiministrator/schnapp/internal/errprefix"
)

// Fernsteuerung über das Portal RemoteDesktop (ADR-0073 Punkt 2): eine Sitzung nur für den Zeiger, damit Schnapp bei
// der Scroll-Aufnahme selbst rollen kann. Nie Tastatur, nie Klicks.
const (
	fernSchnittstelle    = "org.freedesktop.portal.RemoteDesktop"
	sitzungSchnittstelle = "org.freedesktop.portal.Session"

	// geraetZeiger ist das Bit für den Zeiger in SelectDevices/types und in der Antwort von Start (devices).
	geraetZeiger uint32 = 2
	// persistBisWiderruf: Die Freigabe gilt, bis der Nutzer sie widerruft (persist_mode 2).
	persistBisWiderruf uint32 = 2
	// achseSenkrecht ist die Achse für NotifyPointerAxisDiscrete.
	achseSenkrecht uint32 = 0
)

// Fehler der Freigabe.
var (
	// ErrKeinZeiger: Das Portal hat die Sitzung gestartet, aber keine Steuerung des Zeigers gewährt.
	ErrKeinZeiger = errors.New("the portal did not grant pointer control")
	// ErrZuVielFreigabe: Die Sitzung gewährt mehr als den Zeiger (etwa auch die Tastatur, aus einem alten Token);
	// Schnapp nimmt sie nicht an und speichert ihr Token nicht (ADR-0073 Punkt 2, Kritik B-4).
	ErrZuVielFreigabe = errors.New("the portal granted more than pointer control")
)

// Fernsteuerung ist eine gestartete RemoteDesktop-Sitzung nur für den Zeiger.
type Fernsteuerung struct {
	d       *Dialog
	sitzung dbus.ObjectPath
	// Token ist das neue restore_token aus der Antwort von Start (leer, wenn das Portal keins gibt). Es gilt einmal und
	// gehört beim nächsten Start übergeben (SchreibeFernToken).
	Token string
}

// FernsteuerungStarten legt eine Sitzung an, wählt nur den Zeiger mit Freigabe bis zum Widerruf (mit token, falls
// eins da ist) und startet sie; dabei zeigt das Portal beim ersten Mal seinen Freigabedialog. Lehnt der Nutzer ab:
// ErrAbgebrochen; ohne Portal: ErrKeinPortal; ohne Zeiger in der Freigabe: ErrKeinZeiger. Scheitert ein Schritt nach
// dem Anlegen, wird die Sitzung geschlossen.
func (d *Dialog) FernsteuerungStarten(ctx context.Context, token string) (f *Fernsteuerung, fehler error) {
	defer errprefix.Defer("portal", &fehler)
	r, err := d.anfrage(ctx, func(t string) (dbus.ObjectPath, error) {
		return d.t.RufeAnfrage(ctx, fernSchnittstelle, "CreateSession", map[string]dbus.Variant{
			"handle_token":         dbus.MakeVariant(t),
			"session_handle_token": dbus.MakeVariant(t),
		})
	})
	if err != nil {
		return nil, err
	}
	if err := antwortCode(r); err != nil {
		return nil, err
	}
	var s string
	// Die Spezifikation nennt eine Zeichenkette; ein Objektpfad lässt sich ebenso ablegen (godbus wandelt).
	if v, ok := r.Ergebnisse["session_handle"]; !ok || v.Store(&s) != nil || s == "" {
		return nil, fmt.Errorf("%w: no session_handle", ErrAntwort)
	}
	sitzung := dbus.ObjectPath(s)
	gut := false
	defer func() {
		if !gut {
			d.t.SchliesseSitzung(sitzung)
		}
	}()

	r, err = d.anfrage(ctx, func(t string) (dbus.ObjectPath, error) {
		opt := map[string]dbus.Variant{
			"handle_token": dbus.MakeVariant(t),
			"types":        dbus.MakeVariant(geraetZeiger),
			"persist_mode": dbus.MakeVariant(persistBisWiderruf),
		}
		if token != "" {
			opt["restore_token"] = dbus.MakeVariant(token)
		}
		return d.t.RufeAnfrage(ctx, fernSchnittstelle, "SelectDevices", sitzung, opt)
	})
	if err != nil {
		return nil, err
	}
	if err := antwortCode(r); err != nil {
		return nil, err
	}

	r, err = d.anfrage(ctx, func(t string) (dbus.ObjectPath, error) {
		return d.t.RufeAnfrage(ctx, fernSchnittstelle, "Start", sitzung, "", map[string]dbus.Variant{
			"handle_token": dbus.MakeVariant(t),
		})
	})
	if err != nil {
		return nil, err
	}
	if err := antwortCode(r); err != nil {
		return nil, err
	}
	var geraete uint32
	if v, ok := r.Ergebnisse["devices"]; !ok || v.Store(&geraete) != nil || geraete&geraetZeiger == 0 {
		return nil, ErrKeinZeiger
	}
	if geraete&^geraetZeiger != 0 {
		return nil, ErrZuVielFreigabe
	}
	f = &Fernsteuerung{d: d, sitzung: sitzung}
	if v, ok := r.Ergebnisse["restore_token"]; ok {
		_ = v.Store(&f.Token)
	}
	gut = true
	return f, nil
}

// Bewege verschiebt den Zeiger relativ um dx, dy (logische Pixel; ohne Bildschirmfreigabe gibt es keine absolute
// Bewegung).
func (f *Fernsteuerung) Bewege(ctx context.Context, dx, dy float64) error {
	return errprefix.Wrap("portal", f.d.t.Sende(ctx, fernSchnittstelle, "NotifyPointerMotion",
		f.sitzung, map[string]dbus.Variant{}, dx, dy))
}

// Rolle rollt senkrecht um stufen Rasten (positiv nach unten) dort, wo der Zeiger steht.
func (f *Fernsteuerung) Rolle(ctx context.Context, stufen int) error {
	return errprefix.Wrap("portal", f.d.t.Sende(ctx, fernSchnittstelle, "NotifyPointerAxisDiscrete",
		f.sitzung, map[string]dbus.Variant{}, achseSenkrecht, int32(stufen)))
}

// Schliesse beendet die Sitzung.
func (f *Fernsteuerung) Schliesse() { f.d.t.SchliesseSitzung(f.sitzung) }

// maxTokenLaenge begrenzt das gelesene Token (ein echtes ist eine UUID oder kurz).
const maxTokenLaenge = 512

// FernTokenPfad ist der Ort des restore_token: $XDG_STATE_HOME/schnapp/remote-desktop-token, ohne XDG_STATE_HOME
// ~/.local/state/schnapp/remote-desktop-token.
func FernTokenPfad() (string, error) {
	basis := os.Getenv("XDG_STATE_HOME")
	if !filepath.IsAbs(basis) {
		heim, err := os.UserHomeDir()
		if err != nil {
			return "", errprefix.Wrap("portal", err)
		}
		basis = filepath.Join(heim, ".local", "state")
	}
	return filepath.Join(basis, "schnapp", "remote-desktop-token"), nil
}

// LiesFernToken liest das gespeicherte Token; fehlt die Datei, ist sie keine reguläre Datei oder zu lang, gilt kein
// Token (das Portal fragt dann wieder).
// Geöffnet wird ohne Verweisen zu folgen; Art und Länge prüft der offene Deskriptor (kein Tausch zwischen Prüfen und
// Lesen, Kritik B-13).
func LiesFernToken(pfad string) string {
	f, err := os.OpenFile(pfad, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return ""
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil || !fi.Mode().IsRegular() {
		return ""
	}
	b, err := io.ReadAll(io.LimitReader(f, maxTokenLaenge+1))
	if err != nil || len(b) > maxTokenLaenge {
		return ""
	}
	t := strings.TrimSpace(string(b))
	if strings.ContainsAny(t, "\n\r\x00") {
		return ""
	}
	return t
}

// SchreibeFernToken legt das Token mit Rechten 0600 ab (Ordner 0700), atomar über eine Zwischendatei im selben Ordner.
// Ein leeres Token leert die Datei (das alte gilt nach einem Start ohnehin nicht mehr).
func SchreibeFernToken(pfad, token string) (fehler error) {
	defer errprefix.Defer("portal", &fehler)
	if len(token) > maxTokenLaenge || strings.ContainsAny(token, "\n\r\x00") {
		return fmt.Errorf("invalid restore token")
	}
	ordner := filepath.Dir(pfad)
	if err := os.MkdirAll(ordner, 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(ordner, ".remote-desktop-token-*")
	if err != nil {
		return err
	}
	name := f.Name()
	ok := false
	defer func() {
		if !ok {
			_ = os.Remove(name)
		}
	}()
	if err := f.Chmod(0o600); err != nil {
		f.Close()
		return err
	}
	if _, err := f.WriteString(token); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Rename(name, pfad); err != nil {
		return err
	}
	ok = true
	return nil
}

// SPDX-License-Identifier: GPL-3.0-or-later

//go:build probe

package main

// Probe der Scroll-Aufnahme (ADR-0073 Punkt 8, Karte #504): Im virtuellen KWin gibt es kein RemoteDesktop-Portal. Mit
// SCHNAPP_PROBE_ROLLEN=fake_input rollt Schnapp darum über org_kde_kwin_fake_input (dieselbe Schnittstelle wie die
// Fernbedienung), sonst gilt der gewöhnliche Weg (ohne Portal: der Nutzer rollt selbst). Nur im Probe-Build; KWin
// winkt die Anmeldung ohne Prüfung durch.

import (
	"context"
	"errors"
	"io"
	"os"
	"time"

	"github.com/Andiministrator/schnapp/internal/probeguard"
	"github.com/Andiministrator/schnapp/internal/wlwire"
)

const (
	fakeSchnittstelle = "org_kde_kwin_fake_input"
	fakeAuthenticate  = 0
	fakePointerMotion = 1
	fakeAxis          = 3
	fakeRaste         = 15 // Radwert je Raste, wie libinput
)

func init() {
	if os.Getenv("SCHNAPP_PROBE_ROLLEN") == "fake_input" {
		standardRollen = fakeRollen
	}
}

// fakeRoller rollt und bewegt den Zeiger über fake_input.
type fakeRoller struct {
	v   *wlwire.Verbindung
	obj uint32
}

func fakeRollen(context.Context, io.Writer) (scrollRoller, error) {
	if err := probeguard.NurVirtuell(os.Getenv); err != nil {
		return nil, err
	}
	v, err := wlwire.Verbinde()
	if err != nil {
		return nil, err
	}
	reg, g, err := v.Globale(5 * time.Second)
	if err != nil {
		v.Close()
		return nil, err
	}
	gl, ok := g[fakeSchnittstelle]
	if !ok {
		v.Close()
		return nil, errors.New("probe: " + fakeSchnittstelle + " fehlt")
	}
	obj, err := v.Bind(reg, gl, fakeSchnittstelle, min(gl.Version, 6))
	if err == nil {
		err = v.Sende(obj, fakeAuthenticate, new(wlwire.Nachricht).Str("schnapp-probe").Str("Probe der Scroll-Aufnahme"))
	}
	if err == nil {
		err = v.Rundlauf(5*time.Second, func(wlwire.Ereignis) error { return nil })
	}
	if err != nil {
		v.Close()
		return nil, err
	}
	return fakeRoller{v: v, obj: obj}, nil
}

func (f fakeRoller) Rolle(_ context.Context, stufen int) error {
	if err := f.v.Sende(f.obj, fakeAxis, new(wlwire.Nachricht).U32(0).Fixed(float64(stufen*fakeRaste))); err != nil {
		return err
	}
	return f.v.Rundlauf(5*time.Second, func(wlwire.Ereignis) error { return nil })
}

func (f fakeRoller) Bewege(_ context.Context, dx, dy float64) error {
	if err := f.v.Sende(f.obj, fakePointerMotion, new(wlwire.Nachricht).Fixed(dx).Fixed(dy)); err != nil {
		return err
	}
	return f.v.Rundlauf(5*time.Second, func(wlwire.Ereignis) error { return nil })
}

func (f fakeRoller) Schliesse() { f.v.Close() }

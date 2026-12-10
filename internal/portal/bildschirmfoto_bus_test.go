// SPDX-License-Identifier: GPL-3.0-or-later

package portal

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
)

// fotoPortal spielt org.freedesktop.portal.Screenshot (Version 2) auf dem eigenen Bus.
type fotoPortal struct {
	conn       *dbus.Conn
	mu         sync.Mutex
	interaktiv []bool
	modal      []bool
	code       uint32
	erg        map[string]dbus.Variant
}

func (p *fotoPortal) antworte(pfad dbus.ObjectPath) {
	p.mu.Lock()
	code, erg := p.code, p.erg
	p.mu.Unlock()
	go func() {
		time.Sleep(20 * time.Millisecond)
		_ = p.conn.Emit(pfad, "org.freedesktop.portal.Request.Response", code, erg)
	}()
}

func (p *fotoPortal) Screenshot(sender dbus.Sender, eltern string, opt map[string]dbus.Variant) (dbus.ObjectPath, *dbus.Error) {
	p.mu.Lock()
	var i, m bool
	if v, ok := opt["interactive"]; ok {
		_ = v.Store(&i)
	}
	if v, ok := opt["modal"]; ok {
		_ = v.Store(&m)
	}
	p.interaktiv, p.modal = append(p.interaktiv, i), append(p.modal, m)
	p.mu.Unlock()
	pfad := RequestPfad(string(sender), opt["handle_token"].Value().(string))
	p.antworte(pfad)
	return pfad, nil
}

func (p *fotoPortal) PickColor(sender dbus.Sender, eltern string, opt map[string]dbus.Variant) (dbus.ObjectPath, *dbus.Error) {
	pfad := RequestPfad(string(sender), opt["handle_token"].Value().(string))
	p.antworte(pfad)
	return pfad, nil
}

func (p *fotoPortal) setze(code uint32, erg map[string]dbus.Variant) {
	p.mu.Lock()
	p.code, p.erg = code, erg
	p.mu.Unlock()
}

// ADR-0079 Punkt 1: Screenshot und PickColor über den echten Transport gegen eine Attrappe des Portals: Optionen,
// URI, Farbe, Abbruch, Fehlercode, Antwort ohne Datei.
func TestBildschirmfotoAufEigenemBus(t *testing.T) {
	eigenerBus(t)
	c, err := dbus.ConnectSessionBus()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	p := &fotoPortal{conn: c}
	if err := c.Export(p, objekt, screenshotSchnittstelle); err != nil {
		t.Fatal(err)
	}
	if antwort, err := c.RequestName(dienst, dbus.NameFlagDoNotQueue); err != nil || antwort != dbus.RequestNameReplyPrimaryOwner {
		t.Fatalf("Name: %v %v", antwort, err)
	}
	d, err := Neu()
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	ctx, ende := context.WithTimeout(context.Background(), 10*time.Second)
	defer ende()

	p.setze(0, map[string]dbus.Variant{"uri": dbus.MakeVariant("file:///bilder/Screenshot.png")})
	for _, interaktiv := range []bool{true, false} {
		uri, err := d.Bildschirmfoto(ctx, interaktiv)
		if err != nil || uri != "file:///bilder/Screenshot.png" {
			t.Fatalf("interaktiv %v: %q, %v", interaktiv, uri, err)
		}
	}
	p.mu.Lock()
	if len(p.interaktiv) != 2 || !p.interaktiv[0] || p.interaktiv[1] || !p.modal[0] || !p.modal[1] {
		t.Errorf("Optionen interactive %v, modal %v", p.interaktiv, p.modal)
	}
	p.mu.Unlock()

	p.setze(1, map[string]dbus.Variant{})
	if _, err := d.Bildschirmfoto(ctx, true); !errors.Is(err, ErrAbgebrochen) {
		t.Errorf("Abbruch: %v", err)
	}
	p.setze(2, map[string]dbus.Variant{})
	if _, err := d.Bildschirmfoto(ctx, true); !errors.Is(err, ErrAntwort) {
		t.Errorf("Code 2: %v", err)
	}
	p.setze(0, map[string]dbus.Variant{})
	if _, err := d.Bildschirmfoto(ctx, false); !errors.Is(err, ErrOhneDatei) {
		t.Errorf("ohne uri: %v", err)
	}
	p.setze(0, map[string]dbus.Variant{"uri": dbus.MakeVariant("")})
	if _, err := d.Bildschirmfoto(ctx, false); !errors.Is(err, ErrOhneDatei) {
		t.Errorf("leere uri: %v", err)
	}

	p.setze(0, map[string]dbus.Variant{"color": dbus.MakeVariant(struct{ R, G, B float64 }{0.2, 0.4, 1})})
	if rgb, err := d.Farbe(ctx); err != nil || rgb != [3]float64{0.2, 0.4, 1} {
		t.Errorf("Farbe %v, %v", rgb, err)
	}
	p.setze(0, map[string]dbus.Variant{"color": dbus.MakeVariant(struct{ R, G, B float64 }{0.2, 1.5, 1})})
	if _, err := d.Farbe(ctx); !errors.Is(err, ErrAntwort) {
		t.Errorf("Farbe außerhalb: %v", err)
	}
	p.setze(0, map[string]dbus.Variant{})
	if _, err := d.Farbe(ctx); !errors.Is(err, ErrAntwort) {
		t.Errorf("ohne color: %v", err)
	}
	p.setze(1, map[string]dbus.Variant{})
	if _, err := d.Farbe(ctx); !errors.Is(err, ErrAbgebrochen) {
		t.Errorf("Farbe abgebrochen: %v", err)
	}
}

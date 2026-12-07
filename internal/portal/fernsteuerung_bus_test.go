// SPDX-License-Identifier: GPL-3.0-or-later

package portal

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
)

// fernPortal spielt org.freedesktop.portal.RemoteDesktop und org.freedesktop.portal.Session auf dem eigenen Bus. Die
// Methoden tragen die Signaturen der Spezifikation (Version 2); godbus lehnt Aufrufe mit anderen Typen ab.
type fernPortal struct {
	conn       *dbus.Conn
	mu         sync.Mutex
	typen      uint32
	persist    uint32
	token      string
	bewegt     [2]float64
	achse      uint32
	stufen     int32
	geschlosen bool
	// sitzungsToken ist session_handle_token aus CreateSession; das Portal leitet daraus den Pfad der Sitzung ab
	// (Mutant KF1, F-1595).
	sitzungsToken string
}

const busSitzung = dbus.ObjectPath("/org/freedesktop/portal/desktop/session/test/s1")

func (p *fernPortal) antworte(pfad dbus.ObjectPath, erg map[string]dbus.Variant) {
	go func() {
		time.Sleep(20 * time.Millisecond)
		_ = p.conn.Emit(pfad, "org.freedesktop.portal.Request.Response", uint32(0), erg)
	}()
}

func (p *fernPortal) CreateSession(sender dbus.Sender, opt map[string]dbus.Variant) (dbus.ObjectPath, *dbus.Error) {
	p.mu.Lock()
	if v, ok := opt["session_handle_token"]; ok {
		_ = v.Store(&p.sitzungsToken)
	}
	p.mu.Unlock()
	pfad := RequestPfad(string(sender), opt["handle_token"].Value().(string))
	p.antworte(pfad, map[string]dbus.Variant{"session_handle": dbus.MakeVariant(string(busSitzung))})
	return pfad, nil
}

func (p *fernPortal) SelectDevices(sender dbus.Sender, sitzung dbus.ObjectPath, opt map[string]dbus.Variant) (dbus.ObjectPath, *dbus.Error) {
	p.mu.Lock()
	if v, ok := opt["types"]; ok { // fehlt es (Mutant), sieht der Test 0 statt eines Absturzes der Attrappe
		_ = v.Store(&p.typen)
	}
	if v, ok := opt["persist_mode"]; ok {
		_ = v.Store(&p.persist)
	}
	if v, ok := opt["restore_token"]; ok {
		_ = v.Store(&p.token)
	}
	p.mu.Unlock()
	pfad := RequestPfad(string(sender), opt["handle_token"].Value().(string))
	p.antworte(pfad, map[string]dbus.Variant{})
	return pfad, nil
}

func (p *fernPortal) Start(sender dbus.Sender, sitzung dbus.ObjectPath, eltern string, opt map[string]dbus.Variant) (dbus.ObjectPath, *dbus.Error) {
	pfad := RequestPfad(string(sender), opt["handle_token"].Value().(string))
	p.antworte(pfad, map[string]dbus.Variant{"devices": dbus.MakeVariant(uint32(2)), "restore_token": dbus.MakeVariant("bus-neu")})
	return pfad, nil
}

func (p *fernPortal) NotifyPointerMotion(sitzung dbus.ObjectPath, opt map[string]dbus.Variant, dx, dy float64) *dbus.Error {
	p.mu.Lock()
	p.bewegt = [2]float64{dx, dy}
	p.mu.Unlock()
	return nil
}

func (p *fernPortal) NotifyPointerAxisDiscrete(sitzung dbus.ObjectPath, opt map[string]dbus.Variant, achse uint32, stufen int32) *dbus.Error {
	p.mu.Lock()
	p.achse, p.stufen = achse, stufen
	p.mu.Unlock()
	return nil
}

type fernSitzung struct{ p *fernPortal }

func (s fernSitzung) Close() *dbus.Error {
	s.p.mu.Lock()
	s.p.geschlosen = true
	s.p.mu.Unlock()
	return nil
}

// Der echte Transport gegen ein RemoteDesktop-Portal auf eigenem Bus: Signaturen, Optionen, Notify-Aufrufe, Close.
func TestFernsteuerungAufEigenemBus(t *testing.T) {
	eigenerBus(t)
	c, err := dbus.ConnectSessionBus()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	p := &fernPortal{conn: c}
	if err := c.Export(p, objekt, fernSchnittstelle); err != nil {
		t.Fatal(err)
	}
	if err := c.Export(fernSitzung{p}, busSitzung, sitzungSchnittstelle); err != nil {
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
	f, err := d.FernsteuerungStarten(ctx, "bus-alt")
	if err != nil {
		t.Fatal(err)
	}
	if f.Token != "bus-neu" {
		t.Errorf("Token %q", f.Token)
	}
	if err := f.Bewege(ctx, 4, -2.5); err != nil {
		t.Fatal(err)
	}
	if err := f.Rolle(ctx, 5); err != nil {
		t.Fatal(err)
	}
	f.Schliesse()
	frist := time.Now().Add(5 * time.Second)
	for {
		p.mu.Lock()
		zu := p.geschlosen
		p.mu.Unlock()
		if zu || time.Now().After(frist) {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.sitzungsToken == "" {
		t.Error("CreateSession ohne session_handle_token")
	}
	if p.typen != 2 || p.persist != 2 || p.token != "bus-alt" {
		t.Errorf("SelectDevices sah types %d, persist_mode %d, restore_token %q", p.typen, p.persist, p.token)
	}
	if p.bewegt != [2]float64{4, -2.5} || p.achse != 0 || p.stufen != 5 {
		t.Errorf("Notify sah Bewegung %v, Achse %d, Stufen %d", p.bewegt, p.achse, p.stufen)
	}
	if !p.geschlosen {
		t.Error("Session.Close kam nicht an")
	}
}

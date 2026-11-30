// SPDX-License-Identifier: GPL-3.0-or-later

package portal

import (
	"bufio"
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
	"golang.org/x/sys/unix"
)

// eigenerBus startet einen leeren Sitzungsbus nur für diesen Test (nie den der Sitzung) und richtet
// DBUS_SESSION_BUS_ADDRESS darauf (wie internal/capture, F-1137): abstrakter Socket, weil ein Pfad unter einem tiefen
// Testordner (Mutantenbaum) zu lang für einen Unix-Socket wird. Ohne dbus-daemon wird der Test übersprungen; die CI
// installiert ihn.
func eigenerBus(t *testing.T) {
	t.Helper()
	prog, err := exec.LookPath("dbus-daemon")
	if err != nil {
		t.Skip("dbus-daemon fehlt")
	}
	ordner := t.TempDir()
	konf := filepath.Join(ordner, "bus.conf")
	if err := os.WriteFile(konf, []byte(`<!DOCTYPE busconfig PUBLIC "-//freedesktop//DTD D-Bus Bus Configuration 1.0//EN"
 "http://www.freedesktop.org/standards/dbus/1.0/busconfig.dtd">
<busconfig>
  <type>session</type>
  <listen>unix:abstract=schnapp-druck-`+strconv.Itoa(os.Getpid())+"-"+strconv.FormatInt(time.Now().UnixNano(), 36)+`</listen>
  <auth>EXTERNAL</auth>
  <policy context="default">
    <allow send_destination="*" eavesdrop="true"/>
    <allow eavesdrop="true"/>
    <allow own="*"/>
  </policy>
</busconfig>
`), 0o600); err != nil {
		t.Fatal(err)
	}
	c := exec.Command(prog, "--config-file="+konf, "--nofork", "--print-address=1")
	var fehler strings.Builder
	c.Stderr = &fehler
	aus, err := c.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Process.Kill(); _ = c.Wait() })
	adresse := make(chan string, 1)
	go func() {
		a, _ := bufio.NewReader(aus).ReadString('\n')
		adresse <- strings.TrimSpace(a)
	}()
	select {
	case a := <-adresse:
		if a == "" {
			t.Fatalf("dbus-daemon nannte keine Adresse: %s", fehler.String())
		}
		t.Setenv("DBUS_SESSION_BUS_ADDRESS", a)
	case <-time.After(10 * time.Second):
		t.Fatal("dbus-daemon nannte binnen 10 s keine Adresse")
	}
}

// druckPortal spielt org.freedesktop.portal.Print auf dem eigenen Bus: merkt Argumente und liest den Deskriptor.
type druckPortal struct {
	conn    *dbus.Conn
	mu      sync.Mutex
	titel   []string
	quer    string
	inhalt  []byte
	token   uint32
	antwort uint32
}

func (p *druckPortal) antworte(pfad dbus.ObjectPath, code uint32, erg map[string]dbus.Variant) {
	go func() { // nach der Rückkehr des Aufrufs, wie ein echtes Portal; das Abo steht schon vorher
		time.Sleep(20 * time.Millisecond)
		_ = p.conn.Emit(pfad, "org.freedesktop.portal.Request.Response", code, erg)
	}()
}

func (p *druckPortal) PreparePrint(sender dbus.Sender, parent, titel string, einst, seite, opt map[string]dbus.Variant) (dbus.ObjectPath, *dbus.Error) {
	p.mu.Lock()
	p.titel = append(p.titel, titel)
	_ = einst["orientation"].Store(&p.quer)
	p.mu.Unlock()
	pfad := RequestPfad(string(sender), opt["handle_token"].Value().(string))
	p.antworte(pfad, 0, map[string]dbus.Variant{
		"settings": dbus.MakeVariant(map[string]dbus.Variant{}),
		"page-setup": dbus.MakeVariant(map[string]dbus.Variant{"Width": dbus.MakeVariant(210.0), "Height": dbus.MakeVariant(297.0),
			"Orientation": dbus.MakeVariant("landscape")}),
		"token": dbus.MakeVariant(uint32(77)),
	})
	return pfad, nil
}

func (p *druckPortal) Print(sender dbus.Sender, parent, titel string, fd dbus.UnixFD, opt map[string]dbus.Variant) (dbus.ObjectPath, *dbus.Error) {
	f := os.NewFile(uintptr(fd), "druck")
	inhalt, err := io.ReadAll(f)
	f.Close()
	if err != nil {
		return "", dbus.MakeFailedError(err)
	}
	p.mu.Lock()
	p.titel = append(p.titel, titel)
	p.inhalt = inhalt
	if v, ok := opt["token"]; ok { // fehlt es (Mutant), sieht der Test Token 0 statt eines Absturzes der Attrappe
		_ = v.Store(&p.token)
	}
	code := p.antwort
	p.mu.Unlock()
	pfad := RequestPfad(string(sender), opt["handle_token"].Value().(string))
	p.antworte(pfad, code, map[string]dbus.Variant{})
	return pfad, nil
}

// Kritik 3245c15 K-4 (E8): der echte Transport gegen ein Portal auf eigenem Bus — Elternfenster vorangestellt,
// Signaturen, Deskriptor-Übergabe mit Inhalt, Token, Antwortcodes.
func TestDruckAufEigenemBus(t *testing.T) {
	eigenerBus(t)
	c, err := dbus.ConnectSessionBus()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	p := &druckPortal{conn: c}
	if err := c.Export(p, objekt, druckSchnittstelle); err != nil {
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
	w, err := d.DruckVorbereiten(ctx, "Aufnahme.png", true)
	if err != nil {
		t.Fatal(err)
	}
	p.mu.Lock() // die Attrappe schreibt in der Goroutine des Busses (Datenwettlauf unter -race, CI)
	quer := p.quer
	p.mu.Unlock()
	if w != (Druckwahl{BreiteMM: 210, HoeheMM: 297, Quer: true, Token: 77}) || quer != "landscape" {
		t.Errorf("Wahl %+v, Ausrichtung %q", w, quer)
	}
	fd, err := unix.MemfdCreate("test-druck", unix.MFD_CLOEXEC)
	if err != nil {
		t.Fatal(err)
	}
	f := os.NewFile(uintptr(fd), "test-druck")
	defer f.Close()
	if _, err := f.WriteString("%PDF-1.4\nInhalt"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Seek(0, 0); err != nil {
		t.Fatal(err)
	}
	if err := d.Drucke(ctx, "Aufnahme.png", int(f.Fd()), w.Token); err != nil {
		t.Fatal(err)
	}
	p.mu.Lock()
	if string(p.inhalt) != "%PDF-1.4\nInhalt" || p.token != 77 || len(p.titel) != 2 || p.titel[1] != "Aufnahme.png" {
		t.Errorf("Portal sah Inhalt %q, Token %d, Titel %v", p.inhalt, p.token, p.titel)
	}
	p.antwort = 2 // KDE meldet so einen gelungenen Druck (K-1)
	p.mu.Unlock()
	if _, err := f.Seek(0, 0); err != nil {
		t.Fatal(err)
	}
	if err := d.Drucke(ctx, "x", int(f.Fd()), 1); err == nil || !strings.Contains(err.Error(), "nicht bestätigt") {
		t.Errorf("Code 2: %v", err)
	}
}

// SPDX-License-Identifier: GPL-3.0-or-later

package notify

import (
	"bufio"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
)

// eigenerBus startet einen leeren Sitzungsbus nur für diesen Test (nie den der Sitzung) und richtet
// DBUS_SESSION_BUS_ADDRESS darauf. Ohne dbus-daemon wird der Test übersprungen. Weil dbus.SessionBus die Verbindung
// je Prozess merkt, gibt es genau einen Test auf eigenem Bus.
func eigenerBus(t *testing.T) {
	t.Helper()
	prog, err := exec.LookPath("dbus-daemon")
	if err != nil {
		t.Skip("dbus-daemon fehlt")
	}
	// Abstrakter Socket wie in internal/capture/farbe_bus_test.go: unix:dir unter einem langen TMPDIR scheitert an
	// der Länge von sun_path (F-1487).
	// Eigene Konfiguration statt --session: session.conf liegt unter Ubuntu in einem eigenen Paket, das in der CI
	// fehlen kann; so hängt der Test nur am Programm dbus-daemon.
	ordner := t.TempDir()
	konf := filepath.Join(ordner, "bus.conf")
	if err := os.WriteFile(konf, []byte(`<!DOCTYPE busconfig PUBLIC "-//freedesktop//DTD D-Bus Bus Configuration 1.0//EN"
 "http://www.freedesktop.org/standards/dbus/1.0/busconfig.dtd">
<busconfig>
  <type>session</type>
  <listen>unix:abstract=schnapp-notify-`+strconv.Itoa(os.Getpid())+"-"+strconv.FormatInt(time.Now().UnixNano(), 36)+`</listen>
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
	go func() { // mit Frist: druckt der Daemon keine Adresse, scheitert der Test statt zu hängen (F-1061)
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

// verbinde öffnet eine eigene Verbindung, wahlweise als Inhaber des Dienstnamens.
func verbinde(t *testing.T, alsDienst bool) *dbus.Conn {
	t.Helper()
	c, err := dbus.ConnectSessionBus()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	if alsDienst {
		if r, err := c.RequestName(dienst, dbus.NameFlagDoNotQueue); err != nil || r != dbus.RequestNameReplyPrimaryOwner {
			t.Fatalf("Name: %v %v", r, err)
		}
	}
	return c
}

// sende schickt ActionInvoked von c, gestreut oder an ziel gerichtet, und wartet, bis der Bus es hat.
func sende(t *testing.T, c *dbus.Conn, ziel string, id uint32) {
	t.Helper()
	if ziel == "" {
		if err := c.Emit(dbus.ObjectPath(pfad), dienst+".ActionInvoked", id, "cancel"); err != nil {
			t.Fatal(err)
		}
	} else {
		msg := &dbus.Message{Type: dbus.TypeSignal, Headers: map[dbus.HeaderField]dbus.Variant{
			dbus.FieldPath:        dbus.MakeVariant(dbus.ObjectPath(pfad)),
			dbus.FieldInterface:   dbus.MakeVariant(dienst),
			dbus.FieldMember:      dbus.MakeVariant("ActionInvoked"),
			dbus.FieldDestination: dbus.MakeVariant(ziel),
			dbus.FieldSignature:   dbus.MakeVariant(dbus.SignatureOf(uint32(0), "")),
		}, Body: []any{id, "cancel"}}
		c.Send(msg, nil)
	}
	var s string
	_ = c.BusObject().Call("org.freedesktop.DBus.GetId", 0).Store(&s) // Rundlauf: das Signal ist beim Bus
}

func nichts(t *testing.T, k <-chan Aktion, was string) {
	t.Helper()
	select {
	case a := <-k:
		t.Fatalf("%s angenommen: %+v", was, a)
	case <-time.After(300 * time.Millisecond):
	}
}

// F-1052, F-1054, F-1058 (Kritik und Verify der Sitzung 28.11.): Das echte Abonnement lebt über die Aufbaufrist
// hinaus, bis sein Kontext endet, und nimmt nur Signale des Benachrichtigungsdienstes an — weder gestreute noch an die
// eigene Verbindung gerichtete eines anderen Programms. Nach dem Ende des Kontexts kommt nichts mehr.
func TestAboAufEigenemBus(t *testing.T) {
	eigenerBus(t)
	dienstConn := verbinde(t, true)
	fremd := verbinde(t, false)
	ctx, ende := context.WithCancel(context.Background())
	k, err := Aktionen(ctx, 800*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	gemeinsam, err := dbus.SessionBus()
	if err != nil {
		t.Fatal(err)
	}
	ich := gemeinsam.Names()[0]
	time.Sleep(900 * time.Millisecond) // länger als die Aufbaufrist
	sende(t, fremd, "", 3)
	nichts(t, k, "gestreutes Signal eines Fremden")
	sende(t, fremd, ich, 4)
	nichts(t, k, "gerichtetes Signal eines Fremden")
	sende(t, dienstConn, "", 7)
	select {
	case a := <-k:
		if a != (Aktion{ID: 7, Schluessel: "cancel"}) {
			t.Errorf("Aktion %+v", a)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Klick des Dienstes kam nicht an")
	}
	ende()
	time.Sleep(200 * time.Millisecond)
	sende(t, dienstConn, "", 8)
	nichts(t, k, "Signal nach dem Ende des Abonnements")
}

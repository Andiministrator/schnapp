// SPDX-License-Identifier: GPL-3.0-or-later

package capture

import (
	"bufio"
	"context"
	"errors"
	"image/color"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
)

// eigenerBus startet einen eigenen dbus-daemon (Muster internal/notify/abo_bus_test.go, aber mit abstraktem Socket:
// Im Laufordner der Mutationsprobe wäre ein Socket-Pfad unter t.TempDir() zu lang für unix:dir) und setzt
// DBUS_SESSION_BUS_ADDRESS für den Test; der Daemon endet mit dem Test.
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
  <listen>unix:abstract=schnapp-farbwahl-`+strconv.FormatInt(time.Now().UnixNano(), 36)+`</listen>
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

// F-1137: Der echte Aufruf (rufeFarbwahl) gegen eine Attrappe von KWins Farbwähler auf eigenem Bus: Dienstname,
// Objektpfad, Schnittstelle, Methode „pick“ und das Entpacken von (u) stimmen; Abbruch und fehlender Dienst werden zu
// den Fehlerwerten.
func TestFarbwahlAufEigenemBus(t *testing.T) {
	eigenerBus(t)
	// Ohne Dienst: kein Farbwähler.
	if _, err := FarbeVomBildschirm(context.Background()); !errors.Is(err, ErrKeinFarbwaehler) {
		t.Fatalf("ohne KWin: %v", err)
	}
	kwin, err := dbus.ConnectSessionBus()
	if err != nil {
		t.Fatal(err)
	}
	defer kwin.Close()
	antwort := uint32(0xff336699)
	var abbrechen atomic.Bool // der Handler läuft in der Goroutine der Busverbindung
	if err := kwin.ExportMethodTable(map[string]any{
		"pick": func() (struct{ V uint32 }, *dbus.Error) {
			if abbrechen.Load() {
				return struct{ V uint32 }{}, dbus.NewError("org.kde.kwin.ColorPicker.Error.Cancelled",
					[]any{"Color picking got cancelled"})
			}
			return struct{ V uint32 }{antwort}, nil
		},
	}, "/ColorPicker", "org.kde.kwin.ColorPicker"); err != nil {
		t.Fatal(err)
	}
	if r, err := kwin.RequestName("org.kde.KWin", dbus.NameFlagDoNotQueue); err != nil || r != dbus.RequestNameReplyPrimaryOwner {
		t.Fatalf("Dienstname: %v %v", r, err)
	}
	c, err := FarbeVomBildschirm(context.Background())
	if err != nil || c != (color.NRGBA{R: 0x33, G: 0x66, B: 0x99, A: 0xff}) {
		t.Errorf("Farbe %v, %v", c, err)
	}
	abbrechen.Store(true)
	if _, err := FarbeVomBildschirm(context.Background()); !errors.Is(err, ErrAbgebrochen) {
		t.Errorf("Abbruch: %v", err)
	}
	// Ein abgelaufener Kontext endet schon beim Verbinden oder Aufrufen, ohne zu hängen.
	ctx, ende := context.WithCancel(context.Background())
	ende()
	if _, err := FarbeVomBildschirm(ctx); err == nil {
		t.Error("abgebrochener Kontext ohne Fehler")
	}
}

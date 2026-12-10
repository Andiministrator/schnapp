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
func eigenerBus(t *testing.T) { t.Helper(); eigenerBusMit(t, "") }

// eigenerBusMit ist eigenerBus mit zusatz in der Konfiguration (etwa ein servicedir für startbare Dienste).
func eigenerBusMit(t *testing.T, zusatz string) {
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
  <listen>unix:abstract=schnapp-farbwahl-`+strconv.Itoa(os.Getpid())+"-"+strconv.FormatInt(time.Now().UnixNano(), 36)+`</listen>
  <auth>EXTERNAL</auth>
`+zusatz+`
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
	beende := func() { _ = c.Process.Kill(); _ = c.Wait() }
	t.Cleanup(beende)
	adresse := make(chan string, 1)
	go func() {
		a, _ := bufio.NewReader(aus).ReadString('\n')
		adresse <- strings.TrimSpace(a)
	}()
	select {
	case a := <-adresse:
		if a == "" {
			beende() // erst nach Wait ist fehler fertig geschrieben (kein Rennen mit der Kopier-Goroutine, F-1149)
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

// F-1149 (VX11): Die Verbindung der Farbwahl hängt am Kontext des Aufrufs — endet er, schließt sie sich.
func TestFarbwahlVerbindungEndetMitKontext(t *testing.T) {
	eigenerBus(t)
	ctx, ende := context.WithCancel(context.Background())
	c, err := verbindeFarbwahl(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if !c.Connected() {
		t.Fatal("nicht verbunden")
	}
	ende()
	frist := time.Now().Add(5 * time.Second)
	for c.Connected() {
		if time.Now().After(frist) {
			t.Fatal("Verbindung bleibt nach dem Ende des Kontexts offen")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// F-1149 (V-5.3): Scheitert das Verbinden, weil die Frist abläuft, ist das kein fehlender Farbwähler.
func TestFarbwahlFristBeimVerbindenIstKeinFehlenderFarbwaehler(t *testing.T) {
	alt := verbindeFarbwahl
	verbindeFarbwahl = func(ctx context.Context) (*dbus.Conn, error) {
		<-ctx.Done()
		return nil, errors.New("dial abgebrochen")
	}
	t.Cleanup(func() { verbindeFarbwahl = alt })
	ctx, ende := context.WithCancel(context.Background())
	ende()
	_, err := FarbeVomBildschirm(ctx)
	if errors.Is(err, ErrKeinFarbwaehler) || !errors.Is(err, context.Canceled) {
		t.Errorf("Fehler %v, Soll Abbruch ohne ErrKeinFarbwaehler", err)
	}
	// Abgelaufene Frist ebenso (Kritik #414 K414-1).
	fristCtx, fristEnde := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer fristEnde()
	if _, err := FarbeVomBildschirm(fristCtx); errors.Is(err, ErrKeinFarbwaehler) || !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Frist: %v, Soll DeadlineExceeded ohne ErrKeinFarbwaehler", err)
	}
	// Ohne abgelaufenen Kontext bleibt ein Verbindungsfehler „kein Farbwähler“.
	verbindeFarbwahl = func(context.Context) (*dbus.Conn, error) { return nil, errors.New("kein Bus") }
	if _, err := FarbeVomBildschirm(context.Background()); !errors.Is(err, ErrKeinFarbwaehler) {
		t.Errorf("Verbindungsfehler: %v", err)
	}
}

// Kritik #414 K414-3: Läuft die Frist ab, während KWin noch wählt, meldet die Farbwahl die Frist (nicht den Lesefehler
// der vom Kontext geschlossenen Verbindung). Das Rennen selbst ist selten; der Test hält den Gutfall fest.
func TestFarbwahlFristWaehrendPick(t *testing.T) {
	eigenerBus(t)
	kwin, err := dbus.ConnectSessionBus()
	if err != nil {
		t.Fatal(err)
	}
	defer kwin.Close()
	los := make(chan struct{})
	defer close(los)
	if err := kwin.ExportMethodTable(map[string]any{
		"pick": func() (struct{ V uint32 }, *dbus.Error) { <-los; return struct{ V uint32 }{}, nil },
	}, "/ColorPicker", "org.kde.kwin.ColorPicker"); err != nil {
		t.Fatal(err)
	}
	if r, err := kwin.RequestName("org.kde.KWin", dbus.NameFlagDoNotQueue); err != nil || r != dbus.RequestNameReplyPrimaryOwner {
		t.Fatalf("Dienstname: %v %v", r, err)
	}
	for range 20 {
		ctx, ende := context.WithTimeout(context.Background(), 50*time.Millisecond)
		_, err := FarbeVomBildschirm(ctx)
		ende()
		if !errors.Is(err, context.DeadlineExceeded) || errors.Is(err, ErrKeinFarbwaehler) {
			t.Fatalf("Frist während pick: %v", err)
		}
	}
}

// SPDX-License-Identifier: GPL-3.0-or-later

package capture

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
)

// eigenschaften stellt org.freedesktop.DBus.Properties.Get für genau eine Schnittstelle bereit.
func eigenschaften(t *testing.T, c *dbus.Conn, pfad dbus.ObjectPath, schnittstelle, name string, wert any) {
	t.Helper()
	if err := c.ExportMethodTable(map[string]any{
		"Get": func(s, n string) (dbus.Variant, *dbus.Error) {
			if s != schnittstelle || n != name {
				return dbus.Variant{}, dbus.NewError("org.freedesktop.DBus.Error.UnknownProperty", []any{s + "." + n})
			}
			return dbus.MakeVariant(wert), nil
		},
	}, pfad, "org.freedesktop.DBus.Properties"); err != nil {
		t.Fatal(err)
	}
}

// F-1658: Die echten Prüfungen gegen Attrappen von KWin und Portal auf eigenem Bus: Dienstname, Objektpfad,
// Schnittstelle und Eigenschaft stimmen; ohne Dienst antworten sie nein.
func TestEchterPrueferBus(t *testing.T) {
	eigenerBus(t)
	var p echterPruefer
	ctx := context.Background()
	if p.kwin(ctx) || p.portal(ctx) {
		t.Fatal("ohne Dienste: ja")
	}
	kwin, err := dbus.ConnectSessionBus()
	if err != nil {
		t.Fatal(err)
	}
	defer kwin.Close()
	// Nur ScreenShot2 (Plasma vor 6.0): reicht.
	eigenschaften(t, kwin, dbus.ObjectPath(schnittstelle2.pfad), schnittstelle2.name, "Version", uint32(4))
	if p.kwin(ctx) {
		t.Fatal("ohne Dienstnamen: ja")
	}
	if r, err := kwin.RequestName(kwinDienst, dbus.NameFlagDoNotQueue); err != nil || r != dbus.RequestNameReplyPrimaryOwner {
		t.Fatalf("Dienstname: %v %v", r, err)
	}
	if !p.kwin(ctx) {
		t.Error("KWin mit ScreenShot2: nein")
	}
	if p.portal(ctx) {
		t.Error("Portal ohne Dienst: ja")
	}

	portal, err := dbus.ConnectSessionBus()
	if err != nil {
		t.Fatal(err)
	}
	defer portal.Close()
	// Falsche Schnittstelle (etwa nur FileChooser): nein.
	eigenschaften(t, portal, portalPfad, "org.freedesktop.portal.FileChooser", "version", uint32(3))
	if r, err := portal.RequestName(portalDienst, dbus.NameFlagDoNotQueue); err != nil || r != dbus.RequestNameReplyPrimaryOwner {
		t.Fatalf("Dienstname Portal: %v %v", r, err)
	}
	if p.portal(ctx) {
		t.Error("Portal ohne Screenshot: ja")
	}
	eigenschaften(t, portal, portalPfad, "org.freedesktop.portal.Screenshot", "version", uint32(2))
	if !p.portal(ctx) {
		t.Error("Portal mit Screenshot: nein")
	}
}

// ADR-0078 Nachtrag 1 Punkt 8: Ein Dienst, der nicht läuft, aber starten kann, gilt als da; einer, der weder läuft
// noch starten kann, nicht.
func TestDienstDaStartbar(t *testing.T) {
	ordner := t.TempDir()
	if err := os.WriteFile(filepath.Join(ordner, portalDienst+".service"),
		[]byte("[D-BUS Service]\nName="+portalDienst+"\nExec=/bin/false\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	eigenerBusMit(t, "<servicedir>"+ordner+"</servicedir>")
	c, err := dbus.ConnectSessionBus()
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	ctx := context.Background()
	if !dienstDa(ctx, c, portalDienst) {
		t.Error("startbarer Dienst: nicht da")
	}
	if dienstDa(ctx, c, "org.example.Fehlt") {
		t.Error("fehlender Dienst: da")
	}
	// Die Aktivierung scheitert (Exec=/bin/false): nein, ohne die lange Frist auszuschöpfen.
	start := time.Now()
	if (echterPruefer{}).portal(ctx) {
		t.Error("gescheiterte Aktivierung: ja")
	}
	if d := time.Since(start); d > PortalFrist/2 {
		t.Errorf("gescheiterte Aktivierung dauerte %v", d)
	}
}

// F-1662: Die Frist deckt auch den Verbindungsaufbau. Ein Bus, der die Verbindung annimmt und nie antwortet, hält
// keine der beiden Prüfungen über die Frist hinaus fest (Gegenprobe: ConnectSessionBus ohne dbus.WithContext macht
// diesen Test rot).
func TestPrueferFristDecktVerbindungsaufbau(t *testing.T) {
	name := "schnapp-stumm-" + strconv.Itoa(os.Getpid()) + "-" + strconv.FormatInt(time.Now().UnixNano(), 36)
	l, err := net.Listen("unix", "@"+name)
	if err != nil {
		t.Fatal(err)
	}
	var offen []net.Conn
	fertig := make(chan struct{})
	go func() {
		defer close(fertig)
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			offen = append(offen, c) // angenommen, nie beantwortet
		}
	}()
	t.Cleanup(func() {
		_ = l.Close()
		<-fertig
		for _, c := range offen {
			_ = c.Close()
		}
	})
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", "unix:abstract="+name)
	var p echterPruefer
	for _, f := range []struct {
		name   string
		pruefe func(context.Context) bool
	}{{"kwin", p.kwin}, {"portal", p.portal}} {
		ctx, abbruch := context.WithTimeout(context.Background(), 100*time.Millisecond)
		antwort := make(chan bool, 1)
		go func() { antwort <- f.pruefe(ctx) }()
		select {
		case ja := <-antwort:
			if ja {
				t.Errorf("%s: ja von einem stummen Bus", f.name)
			}
		case <-time.After(5 * time.Second):
			t.Errorf("%s: hängt im Verbindungsaufbau über die Frist hinaus", f.name)
		}
		abbruch()
	}
}

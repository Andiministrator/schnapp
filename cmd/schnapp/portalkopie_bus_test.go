// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"bufio"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/Andiministrator/schnapp/internal/capture"
	"github.com/godbus/dbus/v5"
)

// eigenerKopieBus startet einen leeren Sitzungsbus nur für diesen Test (nie den der Sitzung) und richtet
// DBUS_SESSION_BUS_ADDRESS darauf; der Helfer erbt ihn. Muster: internal/notify/abo_bus_test.go. Dieser Prozess
// selbst nutzt dbus.SessionBus nicht, nur eigene Verbindungen.
func eigenerKopieBus(t *testing.T) {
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
  <listen>unix:abstract=schnapp-kopie-`+strconv.Itoa(os.Getpid())+"-"+strconv.FormatInt(time.Now().UnixNano(), 36)+`</listen>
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
			t.Fatal("dbus-daemon nannte keine Adresse")
		}
		t.Setenv("DBUS_SESSION_BUS_ADDRESS", a)
	case <-time.After(10 * time.Second):
		t.Fatal("dbus-daemon nannte binnen 10 s keine Adresse")
	}
}

// hinweisDienst ist eine Attrappe von org.freedesktop.Notifications: meldet jeden Notify- und CloseNotification-Aufruf.
type hinweisDienst struct {
	n     uint32
	notiz chan []string // Titel, Text, Aktionen …
	zu    chan []string // Absender, Kennung
	// ablehnen: CloseNotification scheitert (ein Dienst, der fremdes oder jedes Schließen ablehnt)
	ablehnen atomic.Bool
}

func (d *hinweisDienst) Notify(_ string, _ uint32, _, titel, text string, aktionen []string, _ map[string]dbus.Variant,
	_ int32) (uint32, *dbus.Error) {
	d.n++
	d.notiz <- append([]string{titel, text, strconv.Itoa(int(d.n))}, aktionen...)
	return d.n, nil
}

func (d *hinweisDienst) CloseNotification(absender dbus.Sender, id uint32) *dbus.Error {
	select {
	case d.zu <- []string{string(absender), strconv.FormatUint(uint64(id), 10)}:
	default:
	}
	if d.ablehnen.Load() {
		return dbus.MakeFailedError(errors.New("abgelehnt"))
	}
	return nil
}

// GetCapabilities: Knöpfe kann die Attrappe (F-1672).
func (d *hinweisDienst) GetCapabilities() ([]string, *dbus.Error) {
	return []string{"body", "actions"}, nil
}

// testKopieDatei legt eine Datei an und liefert ihre Kopie-Angaben wie die Portal-Quelle.
func testKopieDatei(t *testing.T) capture.Kopie {
	t.Helper()
	p := filepath.Join(t.TempDir(), "Screenshot_20261210_100000.png")
	if err := os.WriteFile(p, []byte("Bild"), 0o600); err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	sys := st.Sys().(*syscall.Stat_t)
	return capture.Kopie{Pfad: p, Geraet: uint64(sys.Dev), Inode: uint64(sys.Ino), Groesse: st.Size(), Zeit: st.ModTime().UnixNano()}
}

// ADR-0079 Nachtrag 1 Punkt 3, ganzer Weg: Schnapp startet den Helfer als eigenen Prozess, er zeigt über den Bus eine
// Benachrichtigung mit beiden Knöpfen und meldet „ok“; „Delete copy“ an seiner Benachrichtigung löscht die Datei,
// „Keep“ lässt sie liegen. Ohne Benachrichtigungsdienst scheitert der Start binnen der Meldefrist.
func TestKopieHelferAufEigenemBus(t *testing.T) {
	eigenerKopieBus(t)
	dienstVerb, err := dbus.ConnectSessionBus()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = dienstVerb.Close() })
	d := &hinweisDienst{notiz: make(chan []string, 4), zu: make(chan []string, 4)}
	if err := dienstVerb.Export(d, "/org/freedesktop/Notifications", "org.freedesktop.Notifications"); err != nil {
		t.Fatal(err)
	}
	if r, err := dienstVerb.RequestName("org.freedesktop.Notifications", dbus.NameFlagDoNotQueue); err != nil ||
		r != dbus.RequestNameReplyPrimaryOwner {
		t.Fatalf("Name: %v %v", r, err)
	}
	ablage := t.TempDir()
	klick := func(id, schluessel string) {
		n, _ := strconv.Atoi(id)
		if err := dienstVerb.Emit("/org/freedesktop/Notifications", "org.freedesktop.Notifications.ActionInvoked",
			uint32(n), schluessel); err != nil {
			t.Fatal(err)
		}
	}
	warteNotiz := func() []string {
		select {
		case n := <-d.notiz:
			return n
		case <-time.After(10 * time.Second):
			t.Fatal("keine Benachrichtigung")
		}
		return nil
	}

	for _, f := range []struct {
		knopf  string
		bleibt bool
	}{{aktionKopieLoeschen, false}, {aktionKopieBehalten, true}} {
		k := testKopieDatei(t)
		h, err := starteKopieHelfer(kopieUebergabe{Ablage: ablage, Kopien: []capture.Kopie{k}})
		if err != nil {
			t.Fatalf("%s: Helfer: %v", f.knopf, err)
		}
		id := h.id
		n := warteNotiz()
		if strconv.FormatUint(uint64(id), 10) != n[2] {
			t.Errorf("gemeldete Kennung %d, Benachrichtigung %s", id, n[2])
		}
		if !strings.Contains(n[1], filepath.Base(k.Pfad)) || strings.Join(n[3:], ",") != "delete,Delete copy,keep,Keep" {
			t.Fatalf("Benachrichtigung %q", n)
		}
		klick(n[2], f.knopf)
		if f.bleibt { // „Keep“: nichts geschieht; kurz warten, ob doch gelöscht wird
			time.Sleep(500 * time.Millisecond)
			if _, err := os.Lstat(k.Pfad); err != nil {
				t.Errorf("%s: Datei weg: %v", f.knopf, err)
			}
			continue
		}
		ende := time.Now().Add(10 * time.Second)
		for {
			if _, err := os.Lstat(k.Pfad); err != nil {
				break
			}
			if time.Now().After(ende) {
				t.Fatalf("%s: Datei nach 10 s noch da", f.knopf)
			}
			time.Sleep(20 * time.Millisecond)
		}
	}

	// F-1674: Vor der nächsten Aufnahme nimmt der MCP-Server die Frage über den Helfer zurück. Der Helfer schließt sie
	// über seine eigene Verbindung (nicht die des Servers), endet ohne zu löschen, und zurueck wartet auf sein Ende.
	k0 := testKopieDatei(t)
	h, err := starteKopieHelfer(kopieUebergabe{Ablage: ablage, Kopien: []capture.Kopie{k0}})
	if err != nil {
		t.Fatalf("Rücknahme: Helfer: %v", err)
	}
	n := warteNotiz()
	start := time.Now()
	if !h.zurueck(t.Context()) {
		t.Error("Rücknahme: Helfer nicht als beendet gemeldet")
	}
	if d := time.Since(start); d >= kopieAufbau {
		t.Errorf("Rücknahme wartete %v: Helfer nicht beendet", d)
	}
	select {
	case z := <-d.zu:
		if z[1] != n[2] || z[0] == "" || z[0] == dienstVerb.Names()[0] {
			t.Errorf("geschlossen %q, erwartet Kennung %s von der Verbindung des Helfers", z, n[2])
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Rücknahme: keine CloseNotification")
	}
	if _, err := os.Lstat(k0.Pfad); err != nil {
		t.Errorf("Rücknahme: Datei weg: %v", err)
	}
	// Ein zweites Mal trifft keinen Prozess mehr; es gilt sein Ausgang (Exit 0: Frage sauber geschlossen), sofort.
	start = time.Now()
	if !h.zurueck(t.Context()) || time.Since(start) > time.Second {
		t.Error("Rücknahme an einen sauber beendeten Helfer nicht sofort als gelungen gemeldet")
	}

	// Verify 5 Abschluss S19 Fund 1: Lehnt der Dienst das Schließen ab, endet der echte Helfer mit Fehler, und die
	// Rücknahme meldet „nicht geschlossen“ (der Server schließt dann selbst).
	d.ablehnen.Store(true)
	k1 := testKopieDatei(t)
	h1, err := starteKopieHelfer(kopieUebergabe{Ablage: ablage, Kopien: []capture.Kopie{k1}})
	if err != nil {
		t.Fatalf("Ablehnung: Helfer: %v", err)
	}
	warteNotiz()
	if h1.zurueck(t.Context()) {
		t.Error("Ablehnung: Rücknahme als gelungen gemeldet")
	}
	d.ablehnen.Store(false)
	for len(d.zu) > 0 {
		<-d.zu
	}

	// Ohne Dienst: kein ok, der Start scheitert, die Datei bleibt.
	if _, err := dienstVerb.ReleaseName("org.freedesktop.Notifications"); err != nil {
		t.Fatal(err)
	}
	k := testKopieDatei(t)
	start = time.Now()
	if _, err := starteKopieHelfer(kopieUebergabe{Ablage: ablage, Kopien: []capture.Kopie{k}}); err == nil {
		t.Error("ohne Benachrichtigungsdienst: kein Fehler")
	}
	if d := time.Since(start); d > kopieMeldeFrist+2*time.Second {
		t.Errorf("Dauer %v", d)
	}
	if _, err := os.Lstat(k.Pfad); err != nil {
		t.Errorf("Datei weg: %v", err)
	}
}

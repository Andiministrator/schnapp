// SPDX-License-Identifier: GPL-3.0-or-later

package portal

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
	"golang.org/x/sys/unix"
)

// papierkorbPortal spielt org.freedesktop.portal.Trash auf dem eigenen Bus: merkt Gerät, Inode und Zugriffsart des
// übergebenen Deskriptors und antwortet mit ergebnis.
type papierkorbPortal struct {
	mu        sync.Mutex
	ergebnis  uint32
	aufrufe   int
	ino, dev  uint64
	schreiben bool
	warte     chan struct{} // nicht nil: antwortet erst, wenn es geschlossen ist (Portal hängt)
}

func (p *papierkorbPortal) TrashFile(fd dbus.UnixFD) (uint32, *dbus.Error) {
	f := os.NewFile(uintptr(fd), "papierkorb")
	defer f.Close()
	var st unix.Stat_t
	if err := unix.Fstat(int(fd), &st); err != nil {
		return 0, dbus.MakeFailedError(err)
	}
	modus, err := unix.FcntlInt(uintptr(fd), unix.F_GETFL, 0)
	if err != nil {
		return 0, dbus.MakeFailedError(err)
	}
	p.mu.Lock()
	warte := p.warte
	p.mu.Unlock()
	if warte != nil {
		<-warte
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.aufrufe++
	p.ino, p.dev = st.Ino, uint64(st.Dev)
	p.schreiben = modus&unix.O_ACCMODE == unix.O_RDWR || modus&unix.O_ACCMODE == unix.O_WRONLY
	return p.ergebnis, nil
}

// ADR-0016 Nachtrag 17, F-1797: der echte Ruf gegen ein Portal auf eigenem Bus — der Deskriptor zeigt auf die Datei und
// ist zum Schreiben offen (das verlangt xdg-desktop-portal), Ergebnis 1 ist Erfolg, jedes andere Ablehnung, ein
// fehlender Dienst ErrKeinPortal.
func TestPapierkorbAufEigenemBus(t *testing.T) {
	eigenerBus(t)
	datei := filepath.Join(t.TempDir(), "aufnahme.png")
	if err := os.WriteFile(datei, []byte("bild"), 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(datei, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var soll unix.Stat_t
	if err := unix.Stat(datei, &soll); err != nil {
		t.Fatal(err)
	}
	ctx, ende := context.WithTimeout(context.Background(), 10*time.Second)
	defer ende()

	// Ohne Dienst auf dem Bus.
	if err := InDenPapierkorb(ctx, int(f.Fd())); !errors.Is(err, ErrKeinPortal) {
		t.Errorf("ohne Portal: %v, will ErrKeinPortal", err)
	}

	c, err := dbus.ConnectSessionBus()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	p := &papierkorbPortal{ergebnis: 1}
	if err := c.Export(p, objekt, "org.freedesktop.portal.Trash"); err != nil {
		t.Fatal(err)
	}
	if antwort, err := c.RequestName(dienst, dbus.NameFlagDoNotQueue); err != nil || antwort != dbus.RequestNameReplyPrimaryOwner {
		t.Fatalf("Name: %v %v", antwort, err)
	}
	if err := InDenPapierkorb(ctx, int(f.Fd())); err != nil {
		t.Fatalf("Ergebnis 1: %v", err)
	}
	p.mu.Lock()
	if p.aufrufe != 1 || p.ino != soll.Ino || p.dev != uint64(soll.Dev) || !p.schreiben {
		t.Errorf("Aufrufe %d, Inode %d (Soll %d), Gerät %d (Soll %d), zum Schreiben offen %v",
			p.aufrufe, p.ino, soll.Ino, p.dev, soll.Dev, p.schreiben)
	}
	p.ergebnis = 0
	p.mu.Unlock()
	if err := InDenPapierkorb(ctx, int(f.Fd())); !errors.Is(err, ErrPapierkorbAbgelehnt) {
		t.Errorf("Ergebnis 0: %v, will ErrPapierkorbAbgelehnt", err)
	}
	p.mu.Lock()
	p.ergebnis = 2 // „other values may be returned in the future“: nur 1 heißt verschoben
	p.mu.Unlock()
	if err := InDenPapierkorb(ctx, int(f.Fd())); !errors.Is(err, ErrPapierkorbAbgelehnt) {
		t.Errorf("Ergebnis 2: %v, will ErrPapierkorbAbgelehnt", err)
	}
	if err := InDenPapierkorb(ctx, -1); !errors.Is(err, ErrKeineDatei) {
		t.Errorf("ohne Deskriptor: %v", err)
	}

	// Ein Portal, das nicht antwortet: Die Frist des Aufrufers beendet den Ruf mit einem Fehler, nicht als „kein Portal“
	// (Kritik S21 K-2, ADR-0016 Nachtrag 17 Punkt 7).
	warte := make(chan struct{})
	t.Cleanup(func() { close(warte) })
	p.mu.Lock()
	p.warte, p.ergebnis = warte, 1
	p.mu.Unlock()
	kurz, kurzEnde := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer kurzEnde()
	beginn := time.Now()
	err = InDenPapierkorb(kurz, int(f.Fd()))
	if err == nil || errors.Is(err, ErrKeinPortal) || time.Since(beginn) > 5*time.Second {
		t.Errorf("Portal hängt: %v nach %v", err, time.Since(beginn))
	}
}

// Verify S21 V-2, Verify 2 S21 W-2: Hängt schon der Aufbau der Verbindung zum Bus, beendet die Frist des Aufrufers den
// Ruf mit einem Fehler (nicht „kein Portal“). Kommt die Verbindung danach doch noch, wird sie geschlossen.
func TestPapierkorbVerbindungMitFrist(t *testing.T) {
	eigenerBus(t)
	alt := verbindePapierkorb
	t.Cleanup(func() { verbindePapierkorb = alt })
	los := make(chan struct{})
	spaet := make(chan *dbus.Conn, 1)
	verbindePapierkorb = func(context.Context) (*dbus.Conn, error) {
		<-los
		c, err := dbus.ConnectSessionBus() // ohne Frist: das Schließen muss von verbindeMitFrist kommen
		if err == nil {
			spaet <- c
		}
		return c, err
	}
	// Nach 300 ms kommt die Verbindung: Ohne Frist endete der Ruf dann mit „kein Portal“ statt zu hängen.
	time.AfterFunc(300*time.Millisecond, func() { close(los) })
	ctx, ende := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer ende()
	beginn := time.Now()
	// Zurück vor der verspäteten Verbindung (300 ms): sonst hat erst sie den Ruf beendet, nicht die Frist.
	if err := InDenPapierkorb(ctx, 3); !errors.Is(err, context.DeadlineExceeded) || time.Since(beginn) >= 250*time.Millisecond {
		t.Fatalf("Aufbau hängt: %v nach %v", err, time.Since(beginn))
	}
	var c *dbus.Conn
	select {
	case c = <-spaet:
	case <-time.After(5 * time.Second):
		t.Fatal("keine verspätete Verbindung")
	}
	for i := 0; c.Connected() && i < 100; i++ {
		time.Sleep(20 * time.Millisecond)
	}
	if c.Connected() {
		_ = c.Close()
		t.Error("verspätete Verbindung blieb offen")
	}
}

// Kritik 2 S21 K-1: Schließt godbus die hängende Verbindung bei Fristablauf selbst (WithContext), kommt ihr Lesefehler
// fast gleichzeitig mit ctx.Done an. Gemeldet wird trotzdem immer die Frist, nie „kein Portal“; ebenso ein Abbruch.
func TestPapierkorbFristNieAlsKeinPortal(t *testing.T) {
	alt := verbindePapierkorb
	t.Cleanup(func() { verbindePapierkorb = alt })
	verbindePapierkorb = func(ctx context.Context) (*dbus.Conn, error) {
		<-ctx.Done()
		return nil, errors.New("Test: use of closed network connection")
	}
	for i := range 50 {
		ctx, ende := context.WithTimeout(context.Background(), time.Millisecond)
		err := InDenPapierkorb(ctx, 3)
		ende()
		if !errors.Is(err, context.DeadlineExceeded) || errors.Is(err, ErrKeinPortal) {
			t.Fatalf("Lauf %d: %v", i, err)
		}
	}
	ctx, abbrechen := context.WithCancel(context.Background())
	abbrechen()
	if err := InDenPapierkorb(ctx, 3); !errors.Is(err, context.Canceled) {
		t.Errorf("Abbruch: %v", err)
	}
}

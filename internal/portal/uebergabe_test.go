// SPDX-License-Identifier: GPL-3.0-or-later

package portal

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/godbus/dbus/v5"
	"golang.org/x/sys/unix"
)

type uebergabeAttrappe struct {
	rufe      []string
	args      [][]any
	schluesel string
	fehler    map[string]error
	zu        bool
}

func (a *uebergabeAttrappe) Rufe(_ context.Context, methode string, args ...any) ([]any, error) {
	a.rufe = append(a.rufe, methode)
	a.args = append(a.args, args)
	if err := a.fehler[methode]; err != nil {
		return nil, err
	}
	if methode == "StartTransfer" {
		return []any{a.schluesel}, nil
	}
	return nil, nil
}

func (a *uebergabeAttrappe) Close() error { a.zu = true; return nil }

func mitUebergabeAttrappe(t *testing.T, a *uebergabeAttrappe) *[]int {
	t.Helper()
	altV, altO := uebergabeVerbinde, oeffnePfad
	uebergabeVerbinde = func() (uebergabeBus, error) { return a, nil }
	var offen []int
	oeffnePfad = func(p string) (int, error) {
		fd, err := altO(p)
		if err == nil {
			offen = append(offen, fd)
		}
		return fd, err
	}
	t.Cleanup(func() { uebergabeVerbinde, oeffnePfad = altV, altO })
	return &offen
}

// ADR-0061 Nachtrag 5: StartTransfer nur lesbar mit autostop, AddFiles in Stücken zu 16 mit dem Schlüssel, die
// Deskriptoren sind danach geschlossen; Schliesse stoppt und trennt die Verbindung, die bis dahin offen bleibt.
func TestStarteUebergabe(t *testing.T) {
	a := &uebergabeAttrappe{schluesel: "k1"}
	offen := mitUebergabeAttrappe(t, a)
	ordner := t.TempDir()
	var pfade []string
	for i := range 20 {
		p := filepath.Join(ordner, strconv.Itoa(i)+".png")
		if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		pfade = append(pfade, p)
	}
	u, err := StarteUebergabe(context.Background(), pfade)
	if err != nil {
		t.Fatal(err)
	}
	if u.Schluessel != "k1" || a.zu {
		t.Fatalf("Schlüssel %q, Verbindung zu %v", u.Schluessel, a.zu)
	}
	if len(a.rufe) != 3 || a.rufe[0] != "StartTransfer" || a.rufe[1] != "AddFiles" || a.rufe[2] != "AddFiles" {
		t.Fatalf("Aufrufe %v", a.rufe)
	}
	opt := a.args[0][0].(map[string]dbus.Variant)
	if opt["writable"].Value() != false || opt["autostop"].Value() != true {
		t.Errorf("Optionen %v", opt)
	}
	if a.args[1][0] != "k1" || len(a.args[1][1].([]dbus.UnixFD)) != 16 || len(a.args[2][1].([]dbus.UnixFD)) != 4 {
		t.Errorf("AddFiles %v", a.args[1:])
	}
	if len(*offen) != 20 {
		t.Fatalf("%d Deskriptoren", len(*offen))
	}
	for _, fd := range *offen {
		if _, err := unix.FcntlInt(uintptr(fd), unix.F_GETFD, 0); err == nil {
			t.Errorf("Deskriptor %d offen", fd)
		}
	}
	u.Schliesse()
	u.Schliesse()
	if !a.zu || a.rufe[len(a.rufe)-1] != "StopTransfer" || len(a.rufe) != 4 {
		t.Errorf("Schliessen: zu %v, Aufrufe %v", a.zu, a.rufe)
	}
}

// Fehler: ohne Dienst ErrKeineUebergabe, fehlende Datei bricht ab; in beiden Fällen ist die Verbindung zu.
func TestStarteUebergabeFehler(t *testing.T) {
	if _, err := StarteUebergabe(context.Background(), nil); !errors.Is(err, ErrKeineDatei) {
		t.Errorf("ohne Dateien %v", err)
	}
	a := &uebergabeAttrappe{schluesel: "k", fehler: map[string]error{
		"StartTransfer": dbus.Error{Name: "org.freedesktop.DBus.Error.ServiceUnknown"}}}
	mitUebergabeAttrappe(t, a)
	if _, err := StarteUebergabe(context.Background(), []string{"/x"}); !errors.Is(err, ErrKeineUebergabe) || !a.zu {
		t.Errorf("ohne Dienst: %v, zu %v", err, a.zu)
	}
	b := &uebergabeAttrappe{schluesel: "k"}
	mitUebergabeAttrappe(t, b)
	if _, err := StarteUebergabe(context.Background(), []string{filepath.Join(t.TempDir(), "fehlt.png")}); err == nil || !b.zu {
		t.Errorf("fehlende Datei: %v, zu %v", err, b.zu)
	}
	c := &uebergabeAttrappe{}
	mitUebergabeAttrappe(t, c)
	if _, err := StarteUebergabe(context.Background(), []string{"/x"}); err == nil || !c.zu {
		t.Errorf("ohne Schlüssel: %v", err)
	}
}

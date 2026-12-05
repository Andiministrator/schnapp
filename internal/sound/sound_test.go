// SPDX-License-Identifier: GPL-3.0-or-later

package sound

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// mitNaehten ersetzt Suche, Start und Datenordner; programme sind die vorhandenen Programme, gestartet sammelt die
// Aufrufe.
func mitNaehten(t *testing.T, programme []string, ordner []string, startFehler error) *[][]string {
	t.Helper()
	altS, altA, altD := suche, starte, datenOrdner
	t.Cleanup(func() { suche, starte, datenOrdner = altS, altA, altD })
	gestartet := new([][]string)
	suche = func(n string) (string, error) {
		if slices.Contains(programme, n) {
			return "/bin/" + n, nil
		}
		return "", errors.New("fehlt")
	}
	starte = func(p string, a ...string) error {
		*gestartet = append(*gestartet, append([]string{p}, a...))
		return startFehler
	}
	datenOrdner = func() []string { return ordner }
	return gestartet
}

func themaMit(t *testing.T, thema, datei string) string {
	t.Helper()
	o := t.TempDir()
	p := filepath.Join(o, "sounds", thema, "stereo", datei)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	return o
}

// ADR-0066 Punkt 3: canberra-gtk-play zuerst, mit dem Ereignisnamen.
func TestSpieleCanberraZuerst(t *testing.T) {
	g := mitNaehten(t, []string{"canberra-gtk-play", "pw-play"}, []string{themaMit(t, "freedesktop", "camera-shutter.oga")}, nil)
	if p, err := Spiele(); err != nil || p != "/bin/canberra-gtk-play" {
		t.Fatalf("%q %v", p, err)
	}
	if len(*g) != 1 || !slices.Equal((*g)[0], []string{"/bin/canberra-gtk-play", "-i", "camera-shutter", "-d", "Schnapp"}) {
		t.Errorf("Aufrufe %v", *g)
	}
}

// Ohne canberra die Datei mit pw-play, ohne pw-play mit paplay; scheitert der Start, das nächste Programm.
func TestSpieleDateiMitPwPlayOderPaplay(t *testing.T) {
	o := themaMit(t, "freedesktop", "camera-shutter.oga")
	d := filepath.Join(o, "sounds", "freedesktop", "stereo", "camera-shutter.oga")
	g := mitNaehten(t, []string{"pw-play", "paplay"}, []string{o}, nil)
	if p, err := Spiele(); err != nil || p != "/bin/pw-play "+d || len(*g) != 1 {
		t.Fatalf("pw-play: %q %v %v", p, err, *g)
	}
	g = mitNaehten(t, []string{"paplay"}, []string{o}, nil)
	if p, err := Spiele(); err != nil || p != "/bin/paplay "+d || !slices.Equal((*g)[0], []string{"/bin/paplay", d}) {
		t.Fatalf("paplay: %q %v %v", p, err, *g)
	}
	// canberra scheitert beim Start: weiter mit der Datei
	g = mitNaehten(t, []string{"canberra-gtk-play", "pw-play"}, []string{o}, errors.New("kaputt"))
	if _, err := Spiele(); !errors.Is(err, ErrKeinWeg) || len(*g) != 2 {
		t.Errorf("alles scheitert: %v %v", err, *g)
	}
}

// Ohne Programm oder ohne Datei bleibt es still.
func TestSpieleOhneWeg(t *testing.T) {
	mitNaehten(t, nil, []string{themaMit(t, "freedesktop", "camera-shutter.oga")}, nil)
	if _, err := Spiele(); !errors.Is(err, ErrKeinWeg) {
		t.Errorf("ohne Programm: %v", err)
	}
	g := mitNaehten(t, []string{"pw-play"}, []string{t.TempDir()}, nil)
	if _, err := Spiele(); !errors.Is(err, ErrKeinWeg) || len(*g) != 0 {
		t.Errorf("ohne Datei: %v %v", err, *g)
	}
}

// Datei: freedesktop vor anderen Themen, Endungen in der Reihenfolge oga, ogg, wav; andere Themen als Rückfall.
func TestDateiSuche(t *testing.T) {
	anders := themaMit(t, "COSMIC", "camera-shutter.wav")
	fd := themaMit(t, "freedesktop", "camera-shutter.ogg")
	mitNaehten(t, nil, []string{anders, fd}, nil)
	if d := Datei(); d != filepath.Join(fd, "sounds", "freedesktop", "stereo", "camera-shutter.ogg") {
		t.Errorf("freedesktop zuerst: %q", d)
	}
	mitNaehten(t, nil, []string{anders}, nil)
	if d := Datei(); d != filepath.Join(anders, "sounds", "COSMIC", "stereo", "camera-shutter.wav") {
		t.Errorf("anderes Thema: %q", d)
	}
}

// XDG-Ordner: Voreinstellungen, nur absolute Pfade.
func TestXdgDatenOrdner(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", "/heim/daten")
	t.Setenv("XDG_DATA_DIRS", "/a:relativ:/b")
	if o := xdgDatenOrdner(); !slices.Equal(o, []string{"/heim/daten", "/a", "/b"}) {
		t.Errorf("%v", o)
	}
	t.Setenv("XDG_DATA_DIRS", "")
	if o := xdgDatenOrdner(); !slices.Equal(o[1:], []string{"/usr/local/share", "/usr/share"}) {
		t.Errorf("Voreinstellung %v", o)
	}
}

// SPDX-License-Identifier: GPL-3.0-or-later

package settings

// Paletten in colors.ini (ADR-0021 Nachtrag 29, Karte #317; vorher eigene Farbfelder, Nachtrag 24, Karte #364).

import (
	"errors"
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
)

var (
	ffRot  = color.NRGBA{R: 0xD9, G: 0x3A, B: 0x33, A: 0xFF}
	ffHalb = color.NRGBA{R: 0x11, G: 0x22, B: 0x33, A: 0x80}
	ffBlau = color.NRGBA{B: 0xFF, A: 0xFF}
)

func TestParsePaletten(t *testing.T) {
	inhalt := "\xef\xbb\xbf; Kommentar\n[view]\npalette = own:Web\nadvanced = yes\n[palette]\nname = Web\n# rot\ncolor = #D93A33\n" +
		"color=#11223380\ncolor = #D93A33FF\ncolor = rot\nfarbe = #000000\n[andere]\ncolor = #FFFFFF\n"
	f, warn := ParsePaletten("colors.ini", inhalt, "Eigene")
	if f.Gewaehlt != "own:Web" || !f.Erweitert || len(f.Paletten) != 1 || f.Paletten[0].Name != "Web" ||
		!slices.Equal(f.Paletten[0].Farben, []color.NRGBA{ffRot, ffHalb}) {
		t.Errorf("gelesen %+v", f)
	}
	if len(warn) != 3 { // „rot“, „farbe“, [andere]
		t.Errorf("%d Warnungen: %q", len(warn), warn)
	}
	for _, w := range warn {
		if !strings.HasPrefix(w, "colors.ini:") {
			t.Errorf("Warnung ohne Datei und Zeile: %q", w)
		}
	}
	if _, warn := ParsePaletten("x", "color = #FFFFFF\n", "E"); len(warn) != 1 {
		t.Errorf("Zeile vor einem Abschnitt: %q", warn)
	}
	if f, warn := ParsePaletten("x", "[view]\nadvanced = no\n", "E"); f.Erweitert || len(warn) != 0 {
		t.Errorf("advanced = no: %+v, %q", f, warn)
	}
	if _, warn := ParsePaletten("x", "[view]\nadvanced = vielleicht\n", "E"); len(warn) != 1 {
		t.Errorf("advanced ungültig: %q", warn)
	}
}

// Gleiche Namen werden eindeutig, eine Palette ohne Namen bekommt einen nach eigene; ungültige Namen zählen nicht.
func TestParsePalettenNamen(t *testing.T) {
	inhalt := "[palette]\nname = A\ncolor = #FF0000\n[palette]\nname = A\n[palette]\ncolor = #00FF00\n[palette]\nname = " +
		strings.Repeat("x", MaxPalettenName+1) + "\n"
	f, warn := ParsePaletten("x", inhalt, "Eigene")
	var namen []string
	for _, p := range f.Paletten {
		namen = append(namen, p.Name)
	}
	if !slices.Equal(namen, []string{"A", "A 2", "Eigene", "Eigene 2"}) {
		t.Errorf("Namen %q", namen)
	}
	if len(warn) != 3 { // zu langer Name, zwei ohne Namen
		t.Errorf("Warnungen %q", warn)
	}
}

func TestParsePalettenGrenzen(t *testing.T) {
	var b strings.Builder
	b.WriteString("[palette]\nname = P\n")
	for i := range MaxPalettenFarben + 2 {
		fmt.Fprintf(&b, "color = #0000%02X\n", i)
	}
	for i := range MaxPaletten {
		fmt.Fprintf(&b, "[palette]\nname = Q%d\n", i)
	}
	f, warn := ParsePaletten("x", b.String(), "E")
	if len(f.Paletten) != MaxPaletten || len(f.Paletten[0].Farben) != MaxPalettenFarben || len(warn) != 3 {
		t.Errorf("%d Paletten, %d Farben, Warnungen %q", len(f.Paletten), len(f.Paletten[0].Farben), warn)
	}
}

// Übergang (ADR-0021 Nachtrag 29 Punkt 4): Das alte [swatches] mit bis zu 24 Farben wird zu Paletten zu je acht, ohne
// Warnung, nichts geht verloren.
func TestParsePalettenAltesFormat(t *testing.T) {
	var b strings.Builder
	b.WriteString("[swatches]\n")
	for i := range 20 {
		fmt.Fprintf(&b, "color = #00%02X00\n", i)
	}
	f, warn := ParsePaletten("x", b.String(), "Eigene")
	if len(warn) != 0 || len(f.Paletten) != 3 {
		t.Fatalf("%d Paletten, Warnungen %q", len(f.Paletten), warn)
	}
	var alle []color.NRGBA
	for i, p := range f.Paletten {
		if soll := []string{"Eigene", "Eigene 2", "Eigene 3"}[i]; p.Name != soll {
			t.Errorf("Palette %d heißt %q", i, p.Name)
		}
		alle = append(alle, p.Farben...)
	}
	if len(alle) != 20 || alle[19] != (color.NRGBA{G: 19, A: 255}) {
		t.Errorf("Farben %v", alle)
	}
	if f.Gewaehlt != "own:Eigene" { // Kritik #317 K-6: die übernommenen Farben stehen gleich da
		t.Errorf("Wahl nach dem Übergang: %q", f.Gewaehlt)
	}
	// Mit gemerkter Wahl bleibt sie; mehr als 24 alte Farben warnen (dann entsteht vor dem Schreiben colors.ini.bak).
	if f, _ := ParsePaletten("x", "[view]\npalette = builtin:muted\n[swatches]\ncolor = #FF0000\n", "Eigene"); f.Gewaehlt != "builtin:muted" {
		t.Errorf("gemerkte Wahl überschrieben: %q", f.Gewaehlt)
	}
	b.Reset()
	b.WriteString("[swatches]\n")
	for i := range 26 {
		fmt.Fprintf(&b, "color = #00%02X00\n", i)
	}
	if _, warn := ParsePaletten("x", b.String(), "Eigene"); len(warn) != 2 {
		t.Errorf("26 alte Farben: Warnungen %q", warn)
	}
	if f, warn := ParsePaletten("x", "[palette]\nname = A\ncolor = #FF000000\n", "E"); len(f.Paletten[0].Farben) != 0 || len(warn) != 1 {
		t.Errorf("durchsichtige Farbe gelesen: %v, %q", f.Paletten[0].Farben, warn)
	}
	// Neben eigenen Paletten: die übernommenen hängen sich an, ohne Namen zu doppeln.
	f, _ = ParsePaletten("x", "[palette]\nname = Eigene\n[swatches]\ncolor = #FF0000\n", "Eigene")
	if len(f.Paletten) != 2 || f.Paletten[1].Name != "Eigene 2" {
		t.Errorf("neben eigenen: %+v", f.Paletten)
	}
}

func TestFormatPalettenRundlauf(t *testing.T) {
	alt := Farbdatei{Gewaehlt: "builtin:muted", Erweitert: true, Paletten: []Palette{
		{Name: "Web = bunt", Farben: []color.NRGBA{ffRot, ffHalb}}, {Name: "leer"}}}
	neu, warn := ParsePaletten("x", FormatPaletten(alt), "E")
	if len(warn) != 0 || neu.Gewaehlt != alt.Gewaehlt || !neu.Erweitert || len(neu.Paletten) != 2 ||
		neu.Paletten[0].Name != "Web = bunt" || !slices.Equal(neu.Paletten[0].Farben, alt.Paletten[0].Farben) ||
		neu.Paletten[1].Name != "leer" || len(neu.Paletten[1].Farben) != 0 {
		t.Errorf("Rundlauf %+v, Warnungen %q", neu, warn)
	}
}

func TestLadePalettenDateiFehltUndLeer(t *testing.T) {
	pfad := filepath.Join(t.TempDir(), "colors.ini")
	if f, da, warn := LadePalettenDatei(pfad, "E"); da || len(f.Paletten) != 0 || warn != nil {
		t.Errorf("fehlt: %+v, %v, %q", f, da, warn)
	}
	if err := os.WriteFile(pfad, []byte(FormatPaletten(Farbdatei{})), 0o600); err != nil {
		t.Fatal(err)
	}
	if f, da, _ := LadePalettenDatei(pfad, "E"); !da || len(f.Paletten) != 0 {
		t.Errorf("leer: %+v, %v", f, da)
	}
}

func TestAenderePalettenDatei(t *testing.T) {
	ordner := filepath.Join(t.TempDir(), "schnapp")
	pfad := filepath.Join(ordner, "colors.ini")
	neu, err := AenderePalettenDatei(pfad, "E", func(alt Farbdatei, da bool) Farbdatei {
		if da || len(alt.Paletten) != 0 {
			t.Errorf("erste Änderung: da %v, alt %+v", da, alt)
		}
		n, _, _ := alt.PaletteNeu("Meine", []color.NRGBA{ffRot})
		return n
	})
	if err != nil || len(neu.Paletten) != 1 || neu.Gewaehlt != "own:Meine" {
		t.Fatalf("anlegen: %+v, %v", neu, err)
	}
	info, err := os.Stat(pfad)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("Datei: %v, %v", info, err)
	}
	if oi, err := os.Stat(ordner); err != nil || oi.Mode().Perm() != 0o700 {
		t.Errorf("Ordner: %v, %v", oi, err)
	}
	neu, err = AenderePalettenDatei(pfad, "E", func(alt Farbdatei, da bool) Farbdatei {
		if !da || len(alt.Paletten) != 1 {
			t.Errorf("zweite Änderung: da %v, alt %+v", da, alt)
		}
		n, _ := alt.FarbeHinzu("Meine", ffHalb)
		return n
	})
	if err != nil || !slices.Equal(neu.Paletten[0].Farben, []color.NRGBA{ffRot, ffHalb}) {
		t.Fatalf("hinzu: %+v, %v", neu, err)
	}
	if f, _, _ := LadePalettenDatei(pfad, "E"); !slices.Equal(f.Paletten[0].Farben, neu.Paletten[0].Farben) {
		t.Errorf("gelesen %+v, geschrieben %+v", f, neu)
	}
}

// Liefert die Änderung mehr als die Grenzen, wird beim Schreiben gekürzt; ungültige und doppelte Namen fallen weg.
func TestAenderePalettenBegrenzt(t *testing.T) {
	pfad := filepath.Join(t.TempDir(), "colors.ini")
	neu, err := AenderePalettenDatei(pfad, "E", func(Farbdatei, bool) Farbdatei {
		var f Farbdatei
		viele := make([]color.NRGBA, MaxPalettenFarben+6)
		for i := range viele {
			viele[i] = color.NRGBA{G: uint8(i), A: 255}
		}
		f.Paletten = append(f.Paletten, Palette{Name: "A", Farben: viele}, Palette{Name: "A"}, Palette{Name: " "},
			Palette{Name: "B\nC"})
		for i := range MaxPaletten {
			f.Paletten = append(f.Paletten, Palette{Name: fmt.Sprint("P", i)})
		}
		return f
	})
	if err != nil || len(neu.Paletten) != MaxPaletten || len(neu.Paletten[0].Farben) != MaxPalettenFarben ||
		neu.Paletten[1].Name != "P0" {
		t.Fatalf("%d Paletten, %v", len(neu.Paletten), err)
	}
	if f, _, warn := LadePalettenDatei(pfad, "E"); len(f.Paletten) != MaxPaletten || len(warn) != 0 {
		t.Errorf("gelesen %d, Warnungen %q", len(f.Paletten), warn)
	}
}

func TestPalettenAenderungen(t *testing.T) {
	f := Farbdatei{Paletten: []Palette{{Name: "A", Farben: []color.NRGBA{ffRot, ffHalb}}}}
	if _, ok := f.FarbeHinzu("A", ffRot); ok {
		t.Error("doppelte Farbe hinzugefügt")
	}
	if _, ok := f.FarbeHinzu("A", color.NRGBA{R: 9}); ok {
		t.Error("durchsichtige Farbe hinzugefügt")
	}
	if _, ok := f.FarbeHinzu("fehlt", ffBlau); ok {
		t.Error("in fehlende Palette hinzugefügt")
	}
	voll := Farbdatei{Paletten: []Palette{{Name: "V"}}}
	for i := range MaxPalettenFarben {
		voll, _ = voll.FarbeHinzu("V", color.NRGBA{B: uint8(i), A: 255})
	}
	if _, ok := voll.FarbeHinzu("V", ffRot); ok || len(voll.Paletten[0].Farben) != MaxPalettenFarben {
		t.Error("volle Palette nimmt eine Farbe")
	}
	g, ok := f.FarbeHinzu("A", ffBlau)
	if !ok || !slices.Equal(g.Paletten[0].Farben, []color.NRGBA{ffRot, ffHalb, ffBlau}) || len(f.Paletten[0].Farben) != 2 {
		t.Errorf("hinzu: %v, Ausgang %v", g.Paletten[0].Farben, f.Paletten[0].Farben)
	}
	if g, ok := f.FarbeEntfernt("A", ffRot); !ok || !slices.Equal(g.Paletten[0].Farben, []color.NRGBA{ffHalb}) {
		t.Errorf("entfernt: %v", g.Paletten[0].Farben)
	}
	if g, ok := f.FarbeErsetzt("A", ffRot, ffBlau); !ok || !slices.Equal(g.Paletten[0].Farben, []color.NRGBA{ffBlau, ffHalb}) {
		t.Errorf("ersetzt: %v", g.Paletten[0].Farben)
	}
	if g, ok := f.FarbeErsetzt("A", ffRot, ffHalb); !ok || !slices.Equal(g.Paletten[0].Farben, []color.NRGBA{ffHalb}) {
		t.Errorf("ersetzt durch vorhandene: %v", g.Paletten[0].Farben)
	}
	if _, ok := f.FarbeErsetzt("A", ffRot, color.NRGBA{}); ok {
		t.Error("durch Durchsichtiges ersetzt")
	}
	if g, ok := f.FarbeVerschoben("A", ffRot, 1); !ok || !slices.Equal(g.Paletten[0].Farben, []color.NRGBA{ffHalb, ffRot}) {
		t.Errorf("nach rechts: %v", g.Paletten[0].Farben)
	}
	for _, fall := range []struct {
		c color.NRGBA
		s int
	}{{ffRot, -1}, {ffHalb, 1}, {ffBlau, 1}} {
		if _, ok := f.FarbeVerschoben("A", fall.c, fall.s); ok {
			t.Errorf("über das Ende verschoben: %v %d", fall.c, fall.s)
		}
	}
	g, name, ok := f.PaletteNeu("A", []color.NRGBA{ffRot, ffRot, {}, ffBlau})
	if !ok || name != "A 2" || g.Gewaehlt != "own:A 2" || !slices.Equal(g.Paletten[1].Farben, []color.NRGBA{ffRot, ffBlau}) {
		t.Errorf("neu: %q %+v", name, g)
	}
	g, ok = g.Umbenannt("A 2", " B ")
	if !ok || g.Paletten[1].Name != "B" || g.Gewaehlt != "own:B" {
		t.Errorf("umbenannt: %+v", g)
	}
	if _, ok := g.Umbenannt("B", "A"); ok {
		t.Error("auf vergebenen Namen umbenannt")
	}
	if _, ok := g.Umbenannt("B", ""); ok {
		t.Error("auf leeren Namen umbenannt")
	}
	g, ok = g.Geloescht("B")
	if !ok || len(g.Paletten) != 1 || g.Gewaehlt != "" {
		t.Errorf("gelöscht: %+v", g)
	}
	viele := Farbdatei{}
	for i := range MaxPaletten {
		viele.Paletten = append(viele.Paletten, Palette{Name: fmt.Sprint(i)})
	}
	if _, _, ok := viele.PaletteNeu("X", nil); ok {
		t.Error("mehr als MaxPaletten")
	}
}

func TestFreierNameKuerzt(t *testing.T) {
	lang := strings.Repeat("ä", MaxPalettenName)
	f := Farbdatei{Paletten: []Palette{{Name: lang}}}
	n := f.FreierName(lang)
	if n == lang || len([]rune(n)) > MaxPalettenName || !strings.HasSuffix(n, " 2") {
		t.Errorf("freier Name %q", n)
	}
}

// Unlesbares wird vor dem Schreiben als colors.ini.bak gesichert; gibt es die Sicherung schon, bleibt alles.
func TestAenderePalettenSichertUnlesbares(t *testing.T) {
	ordner := t.TempDir()
	pfad := filepath.Join(ordner, "colors.ini")
	roh := "[swatches]\ncolor = #D93A33\ncolor = kaputt\n"
	if err := os.WriteFile(pfad, []byte(roh), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := AenderePalettenDatei(pfad, "Eigene", func(alt Farbdatei, _ bool) Farbdatei { return alt }); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(pfad + ".bak"); err != nil || string(b) != roh {
		t.Errorf("Sicherung: %q, %v", b, err)
	}
	if err := os.WriteFile(pfad, []byte(roh), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := AenderePalettenDatei(pfad, "Eigene", func(Farbdatei, bool) Farbdatei { return Farbdatei{} })
	if !errors.Is(err, ErrFarbenSicherung) {
		t.Errorf("zweite Sicherung: %v, Soll ErrFarbenSicherung", err)
	}
	if b, _ := os.ReadFile(pfad); string(b) != roh {
		t.Errorf("Datei verändert trotz Fehler: %q", b)
	}
}

func TestAenderePalettenUnlesbarBleibt(t *testing.T) {
	ordner := t.TempDir()
	pfad := filepath.Join(ordner, "colors.ini")
	if err := os.Mkdir(pfad, 0o700); err != nil { // keine reguläre Datei
		t.Fatal(err)
	}
	_, err := AenderePalettenDatei(pfad, "Eigene", func(alt Farbdatei, _ bool) Farbdatei { return alt })
	if !errors.Is(err, ErrFarbenUnlesbar) {
		t.Errorf("Ordner statt Datei: %v", err)
	}
	// Der Fehler trägt keinen Fehlerwert der Stildatei: fehlerGrund spräche sonst von styles.ini (F-837).
	if errors.Is(err, ErrStileKeineDatei) || err != nil && strings.Contains(err.Error(), "styles") {
		t.Errorf("Fehler nennt die Stildatei: %v", err)
	}
}

// F-835 (K-4): Hält ein anderes Fenster die Sperre, bleibt die Datei, wie sie ist (ErrFarbenGesperrt).
func TestAenderePalettenGesperrt(t *testing.T) {
	alt := stileFlock
	stileFlock = func(int, int) error { return syscall.EWOULDBLOCK }
	t.Cleanup(func() { stileFlock = alt })
	pfad := filepath.Join(t.TempDir(), "colors.ini")
	roh := FormatPaletten(Farbdatei{Paletten: []Palette{{Name: "A", Farben: []color.NRGBA{ffRot}}}})
	if err := os.WriteFile(pfad, []byte(roh), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := AenderePalettenDatei(pfad, "Eigene", func(Farbdatei, bool) Farbdatei { return Farbdatei{} })
	if !errors.Is(err, ErrFarbenGesperrt) {
		t.Errorf("gesperrt: %v", err)
	}
	if b, _ := os.ReadFile(pfad); string(b) != roh {
		t.Errorf("trotz Sperre geschrieben: %q", b)
	}
}

// F-835 (K-4): Ist colors.ini ein Verweis, wird das Ziel geschrieben und der Verweis bleibt; ein hängender Verweis
// bleibt unberührt.
func TestAenderePalettenVerweis(t *testing.T) {
	ordner := t.TempDir()
	ziel := filepath.Join(ordner, "woanders", "farben.ini")
	if err := os.MkdirAll(filepath.Dir(ziel), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ziel, []byte(FormatPaletten(Farbdatei{Paletten: []Palette{{Name: "A"}}})), 0o600); err != nil {
		t.Fatal(err)
	}
	pfad := filepath.Join(ordner, "colors.ini")
	if err := os.Symlink(ziel, pfad); err != nil {
		t.Fatal(err)
	}
	if _, err := AenderePalettenDatei(pfad, "Eigene", func(alt Farbdatei, _ bool) Farbdatei { n, _ := alt.FarbeHinzu("A", ffRot); return n }); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Lstat(pfad); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Errorf("Verweis ersetzt: %v, %v", info, err)
	}
	if f, _, _ := LadePalettenDatei(ziel, "Eigene"); len(f.Paletten) != 1 || !slices.Equal(f.Paletten[0].Farben, []color.NRGBA{ffRot}) {
		t.Errorf("Ziel: %+v", f)
	}
	haengend := filepath.Join(ordner, "haengend.ini")
	if err := os.Symlink(filepath.Join(ordner, "fehlt", "x.ini"), haengend); err != nil {
		t.Fatal(err)
	}
	if _, err := AenderePalettenDatei(haengend, "Eigene", func(alt Farbdatei, _ bool) Farbdatei { return alt }); err == nil {
		t.Error("hängender Verweis: kein Fehler")
	}
	if info, err := os.Lstat(haengend); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Errorf("hängender Verweis ersetzt: %v, %v", info, err)
	}
}

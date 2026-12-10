// SPDX-License-Identifier: GPL-3.0-or-later

package capture

import (
	"context"
	"encoding/base64"
	"errors"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Andiministrator/schnapp/internal/wloutputs"
)

// Testlücken der Portal-Quelle (F-1669, Kritik 10.12. Befund 8).

// schreibeDatei legt ein Bild mit kodiere unter name an und liefert die file://-URI.
func schreibeDatei(t *testing.T, name string, kodiere func(f *os.File) error) string {
	t.Helper()
	pfad := filepath.Join(t.TempDir(), name)
	f, err := os.Create(pfad)
	if err != nil {
		t.Fatal(err)
	}
	if err := kodiere(f); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return "file://" + pfad
}

// Datei und entpacktes Bild halten die Grenze portalMaxBytes ein, jede für sich.
func TestPortalBildGrenzen(t *testing.T) {
	// Die Dateigrenze allein: ein 1×1-Bild (4 Bytes entpackt) mit angehängten Bytes, die der Decoder übergeht.
	klein := schreibeDatei(t, "gross.png", func(f *os.File) error {
		if err := png.Encode(f, image.NewNRGBA(image.Rect(0, 0, 1, 1))); err != nil {
			return err
		}
		_, err := f.Write(make([]byte, 300))
		return err
	})
	gross, err := os.Stat(klein[len("file://"):])
	if err != nil {
		t.Fatal(err)
	}
	altGrenze := portalMaxBytes
	t.Cleanup(func() { portalMaxBytes = altGrenze })
	portalMaxBytes = gross.Size()
	if _, _, err := ladePortalBild(klein, time.Time{}); err != nil {
		t.Fatalf("Datei an der Grenze: %v", err)
	}
	portalMaxBytes = gross.Size() - 1
	if _, _, err := ladePortalBild(klein, time.Time{}); !errors.Is(err, ErrPortalBild) {
		t.Errorf("Datei ein Byte über der Grenze: %v", err)
	}

	uri := "file://" + schreibeBild(t, 8, 4) // 8×4×4 = 128 Bytes entpackt
	st, err := os.Stat(uri[len("file://"):])
	if err != nil {
		t.Fatal(err)
	}
	portalMaxBytes = max(st.Size(), 128)
	if _, _, err := ladePortalBild(uri, time.Time{}); err != nil {
		t.Fatalf("an der Grenze: %v", err)
	}
	if st.Size() >= 128 {
		t.Fatalf("Testbild zu groß (%d Bytes) für die Probe der Pixelgrenze", st.Size())
	}
	portalMaxBytes = 127 // Datei passt, das entpackte Bild nicht
	if _, _, err := ladePortalBild(uri, time.Time{}); !errors.Is(err, ErrPortalBild) {
		t.Errorf("entpacktes Bild ein Byte über der Grenze: %v", err)
	}
}

// JPEG wird gelesen und nach NRGBA umgesetzt; ein PNG mit Durchsichtigkeit kommt auf dem schnellen Weg (schon
// NRGBA), beide mit Ursprung 0 und den richtigen Pixeln.
func TestPortalBildFormate(t *testing.T) {
	roh, err := base64.StdEncoding.DecodeString(grauesJPEG)
	if err != nil {
		t.Fatal(err)
	}
	jpg := schreibeDatei(t, "Screenshot.jpg", func(f *os.File) error { _, err := f.Write(roh); return err })
	b, k, err := ladePortalBild(jpg, time.Time{})
	if err != nil || k == nil {
		t.Fatalf("JPEG: %v, Kopie %v", err, k)
	}
	if b.Rect != image.Rect(0, 0, 16, 8) {
		t.Errorf("JPEG: Rechteck %v", b.Rect)
	}
	if c := b.NRGBAAt(3, 3); c.A != 255 || c.R < 195 || c.R > 205 || c.R != c.G || c.G != c.B {
		t.Errorf("JPEG: Pixel %v, erwartet Grau um 200", c)
	}

	durch := image.NewNRGBA(image.Rect(0, 0, 3, 2))
	durch.SetNRGBA(1, 1, color.NRGBA{R: 10, G: 20, B: 30, A: 128})
	pngURI := schreibeDatei(t, "Screenshot.png", func(f *os.File) error { return png.Encode(f, durch) })
	b, _, err = ladePortalBild(pngURI, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if b.Rect != image.Rect(0, 0, 3, 2) || b.NRGBAAt(1, 1) != (color.NRGBA{R: 10, G: 20, B: 30, A: 128}) {
		t.Errorf("PNG mit Alpha: %v, Pixel %v", b.Rect, b.NRGBAAt(1, 1))
	}
}

// grauesJPEG ist ein JPEG 16×8, Grau 200, Qualität 100. Fest eingebettet statt mit image/jpeg kodiert: Der Import
// registrierte den Decoder auch im Testbinary, der Mutant „JPEG nicht lesbar“ (AK27) überlebte.
const grauesJPEG = "/9j/2wCEAAEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAf/AAAsIAAgAEAEBEQD/xADSAAABBQEBAQEBAQAAAAAAAAAAAQIDBAUGBwgJCgsQAAIBAwMCBAMFBQQEAAABfQECAwAEEQUSITFBBhNRYQcicRQygZGhCCNCscEVUtHwJDNicoIJChYXGBkaJSYnKCkqNDU2Nzg5OkNERUZHSElKU1RVVldYWVpjZGVmZ2hpanN0dXZ3eHl6g4SFhoeIiYqSk5SVlpeYmZqio6Slpqeoqaqys7S1tre4ubrCw8TFxsfIycrS09TV1tfY2drh4uPk5ebn6Onq8fLz9PX29/j5+v/aAAgBAQAAPwD+kCiv/9k="

// Die 2-%-Grenze zwischen den Faktoren in Breite und Höhe: knapp darunter gilt der Faktor, knapp darüber nicht.
// Werte als Zweierbrüche, damit die Rundung nichts verschiebt.
func TestFaktorGrenze(t *testing.T) {
	ls := []wloutputs.Lage{{Name: "A", Bereich: image.Rect(0, 0, 128, 128)}}
	for _, f := range []struct {
		hoehe int
		ok    bool
	}{{128, true}, {130, true}, {131, false}, {126, true}, {125, false}} { // 2/128 = 1,6 %, 3/128 = 2,3 %
		b := image.NewNRGBA(image.Rect(0, 0, 128, f.hoehe))
		if v, ok := faktor(b, ls); ok != f.ok || ok && v != 1 {
			t.Errorf("Höhe %d: Faktor %v, ok %v; erwartet ok %v", f.hoehe, v, ok, f.ok)
		}
	}
	if _, ok := faktor(image.NewNRGBA(image.Rect(0, 0, 4, 4)), nil); ok {
		t.Error("ohne Lage: ok")
	}
}

// Ein Monitor, der nach dem Runden keinen Bildpunkt behält, ist kein Ausschnitt (px.Empty).
func TestAusschnittLeer(t *testing.T) {
	ls := []wloutputs.Lage{
		{Name: "A", Bereich: image.Rect(0, 0, 990, 990)},
		{Name: "B", Bereich: image.Rect(990, 0, 1000, 10)}, // bei Faktor 0,01 rund 0,1 × 0,1 Bildpunkte
	}
	b := image.NewNRGBA(image.Rect(0, 0, 10, 10))
	if _, err := ausschnitt(b, ls, "B"); !errors.Is(err, ErrLageUnpassend) {
		t.Errorf("leerer Ausschnitt: %v", err)
	}
	if a, err := ausschnitt(b, ls, "A"); err != nil || a.Pixel.Rect.Empty() {
		t.Errorf("A: %v, %v", a, err)
	}
}

// Fehlt ein Monitor in den Lagen (doppelter Name), ist die Hülle zu klein: kein Zuschnitt, auch nicht für den
// einzigen übrigen Monitor, und vor der Aufnahme (keine Datei im Bilderordner).
func TestPortalLagenUnvollstaendig(t *testing.T) {
	d := &dialogAttrappe{uri: "file://" + schreibeBild(t, 320, 100)}
	p := &Portal{d: d, jetzt: time.Now, lagen: func() ([]wloutputs.Lage, error) {
		return []wloutputs.Lage{{Name: "B", Bereich: image.Rect(0, 0, 160, 50)}}, wloutputs.ErrLagenUnvollstaendig
	}}
	if _, err := p.Bildschirm(context.Background(), "B", Optionen{}); !errors.Is(err, ErrLageUnpassend) {
		t.Errorf("Bildschirm: %v", err)
	}
	if _, err := p.AktiverBildschirm(context.Background(), Optionen{}); !errors.Is(err, ErrLageUnpassend) {
		t.Errorf("aktiver Bildschirm: %v", err)
	}
	if len(d.interaktiv) != 0 {
		t.Errorf("Portal %d-mal gefragt, erwartet 0", len(d.interaktiv))
	}
	a, err := p.Alle(context.Background(), Optionen{})
	if err != nil || a.Skala != 1 {
		t.Errorf("Alle: Skala %v, %v; erwartet 1 ohne Lage", a.Skala, err)
	}
}

// SPDX-License-Identifier: GPL-3.0-or-later

package capture

import (
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/Andiministrator/schnapp/internal/portal"
	"github.com/Andiministrator/schnapp/internal/wloutputs"
)

// dialogAttrappe liefert feste URIs; zählt die Aufrufe je Art.
type dialogAttrappe struct {
	uri         string
	err         error
	interaktiv  []bool
	farbe       [3]float64
	farbFehler  error
	geschlossen bool
	haengt      bool // Bildschirmfoto antwortet erst am Ende von ctx
}

func (d *dialogAttrappe) Bildschirmfoto(ctx context.Context, i bool) (string, error) {
	d.interaktiv = append(d.interaktiv, i)
	if d.haengt {
		<-ctx.Done()
		return "", ctx.Err()
	}
	return d.uri, d.err
}
func (d *dialogAttrappe) Farbe(context.Context) ([3]float64, error) { return d.farbe, d.farbFehler }
func (d *dialogAttrappe) Close() error                              { d.geschlossen = true; return nil }

// schreibeBild legt ein PNG der Größe b×h an, jedes Pixel mit (x, y) im Rot- und Grünkanal.
func schreibeBild(t *testing.T, b, h int) string {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, b, h))
	for y := range h {
		for x := range b {
			img.SetNRGBA(x, y, color.NRGBA{R: uint8(x), G: uint8(y), B: 7, A: 255})
		}
	}
	pfad := filepath.Join(t.TempDir(), "Screenshot.png")
	f, err := os.Create(pfad)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return pfad
}

func neuesTestPortal(d *dialogAttrappe, ls []wloutputs.Lage) *Portal {
	return &Portal{d: d, lagen: func() ([]wloutputs.Lage, error) { return ls, nil }, jetzt: time.Now}
}

// Zwei Monitore nebeneinander, logisch 100×50 und 60×40 bei x = 100, Bild in doppelter Auflösung (320×100).
var zweiMonitore = []wloutputs.Lage{
	{Name: "A", Bereich: image.Rect(0, 0, 100, 50), Skala: 2},
	{Name: "B", Bereich: image.Rect(100, 0, 160, 40), Skala: 2},
}

// ADR-0079 Punkt 3: ein einzelner Monitor wird aus dem Bild des ganzen Desktops geschnitten, mit dem Faktor
// Bildbreite durch logische Breite; die Bereichswahl fragt mehrere Monitore mit einer einzigen Aufnahme.
func TestPortalBildschirmAusschnitt(t *testing.T) {
	d := &dialogAttrappe{uri: "file://" + schreibeBild(t, 320, 100)}
	p := neuesTestPortal(d, zweiMonitore)
	b, err := p.Bildschirm(context.Background(), "B", Optionen{})
	if err != nil {
		t.Fatal(err)
	}
	if b.Pixel.Rect != image.Rect(0, 0, 120, 80) || b.Skala != 2 || b.Bildschirm != "B" {
		t.Fatalf("Ausschnitt %v, Skala %v, Name %q", b.Pixel.Rect, b.Skala, b.Bildschirm)
	}
	if c := b.Pixel.NRGBAAt(0, 0); c.R != 200 || c.G != 0 {
		t.Errorf("Ecke oben links %v, erwartet Bildpunkt (200, 0)", c)
	}
	a, err := p.Bildschirm(context.Background(), "A", Optionen{})
	if err != nil || a.Pixel.Rect != image.Rect(0, 0, 200, 100) {
		t.Fatalf("A: %v, %v", a, err)
	}
	if len(d.interaktiv) != 1 || d.interaktiv[0] {
		t.Errorf("Portal-Aufrufe %v, erwartet einen nicht interaktiven", d.interaktiv)
	}
	frisch := neuesTestPortal(&dialogAttrappe{uri: d.uri}, zweiMonitore)
	if _, err := frisch.Bildschirm(context.Background(), "C", Optionen{}); !errors.Is(err, ErrUnbekannterBildschirm) {
		t.Errorf("unbekannter Monitor: %v", err)
	}
	if n := len(frisch.d.(*dialogAttrappe).interaktiv); n != 0 {
		t.Errorf("unbekannter Monitor: Portal %d-mal gefragt, erwartet 0", n)
	}
	alle, err := p.Alle(context.Background(), Optionen{})
	if err != nil || alle.Pixel.Rect != image.Rect(0, 0, 320, 100) || alle.Skala != 2 {
		t.Errorf("Alle: %+v, %v", alle, err)
	}
}

// Nach der Merkdauer nimmt das Portal frisch auf (Countdown vor der Aufnahme).
func TestPortalMerktNurKurz(t *testing.T) {
	d := &dialogAttrappe{uri: "file://" + schreibeBild(t, 320, 100)}
	p := neuesTestPortal(d, zweiMonitore)
	jetzt := time.Unix(1000, 0)
	p.jetzt = func() time.Time { return jetzt }
	if _, err := p.Alle(context.Background(), Optionen{}); err != nil {
		t.Fatal(err)
	}
	jetzt = jetzt.Add(portalMerkDauer - time.Millisecond)
	_, _ = p.Bildschirm(context.Background(), "A", Optionen{})
	jetzt = jetzt.Add(time.Millisecond)
	_, _ = p.Bildschirm(context.Background(), "A", Optionen{})
	if len(d.interaktiv) != 2 {
		t.Errorf("Portal %d-mal gefragt, erwartet 2", len(d.interaktiv))
	}
}

// Passt die Lage nicht zum Bild (verschiedene Faktoren in x und y), wird nichts geschnitten.
func TestPortalLageUnpassend(t *testing.T) {
	d := &dialogAttrappe{uri: "file://" + schreibeBild(t, 320, 60)}
	p := neuesTestPortal(d, zweiMonitore)
	if _, err := p.Bildschirm(context.Background(), "A", Optionen{}); !errors.Is(err, ErrLageUnpassend) {
		t.Errorf("Faktor 2 gegen 1,2: %v", err)
	}
	p = &Portal{d: d, lagen: func() ([]wloutputs.Lage, error) { return nil, errors.New("keine Registry") }, jetzt: time.Now}
	if _, err := p.Bildschirm(context.Background(), "A", Optionen{}); !errors.Is(err, ErrLageUnpassend) {
		t.Errorf("Lage unlesbar: %v", err)
	}
}

// Aktiver Bildschirm: bei einem Monitor dieser, bei mehreren unbekannt.
func TestPortalAktiverBildschirm(t *testing.T) {
	d := &dialogAttrappe{uri: "file://" + schreibeBild(t, 200, 100)}
	p := neuesTestPortal(d, zweiMonitore[:1])
	if b, err := p.AktiverBildschirm(context.Background(), Optionen{}); err != nil || b.Bildschirm != "A" {
		t.Errorf("ein Monitor: %+v, %v", b, err)
	}
	p = neuesTestPortal(d, zweiMonitore)
	if _, err := p.AktiverBildschirm(context.Background(), Optionen{}); !errors.Is(err, ErrKeinAktiverBildschirm) {
		t.Errorf("zwei Monitore: %v", err)
	}
}

// ADR-0079 Punkt 2: Bereich und Fenster fragen interaktiv; ein Abbruch im Dialog ist ErrAbgebrochen.
func TestPortalAuswahl(t *testing.T) {
	d := &dialogAttrappe{uri: "file://" + schreibeBild(t, 30, 20)}
	p := neuesTestPortal(d, nil)
	for _, f := range []func(context.Context, Optionen) (*Bild, error){p.Auswahl, p.Fenster} {
		b, err := f(context.Background(), Optionen{})
		if err != nil || b.Pixel.Rect != image.Rect(0, 0, 30, 20) {
			t.Fatalf("%+v, %v", b, err)
		}
	}
	if len(d.interaktiv) != 2 || !d.interaktiv[0] || !d.interaktiv[1] {
		t.Errorf("interaktiv %v", d.interaktiv)
	}
	d.err = portal.ErrAbgebrochen
	if _, err := p.Auswahl(context.Background(), Optionen{}); !errors.Is(err, ErrAbgebrochen) {
		t.Errorf("Abbruch: %v", err)
	}
	d.err = errors.New("Bus weg")
	if _, err := p.Auswahl(context.Background(), Optionen{}); err == nil || errors.Is(err, ErrAbgebrochen) {
		t.Errorf("Fehler: %v", err)
	}
}

// ADR-0079 Punkt 1: nur eine lesbare lokale Bilddatei wird angenommen.
func TestPortalBildPruefung(t *testing.T) {
	ordner := t.TempDir()
	gut := schreibeBild(t, 4, 3)
	link := filepath.Join(ordner, "link.png")
	if err := os.Symlink(gut, link); err != nil {
		t.Fatal(err)
	}
	kaputt := filepath.Join(ordner, "kaputt.png")
	if err := os.WriteFile(kaputt, []byte("kein Bild"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, uri := range []string{
		"https://example.org/x.png", "file://andererrechner" + gut, "file://" + link, "file://" + kaputt,
		"file://" + ordner, "file://" + filepath.Join(ordner, "fehlt.png"), "",
	} {
		if _, _, err := ladePortalBild(uri, time.Time{}); !errors.Is(err, ErrPortalBild) {
			t.Errorf("%q: %v", uri, err)
		}
	}
	for _, uri := range []string{"file://" + gut, "file://localhost" + gut} {
		if b, _, err := ladePortalBild(uri, time.Time{}); err != nil || b.Rect != image.Rect(0, 0, 4, 3) {
			t.Errorf("%q: %v", uri, err)
		}
	}
}

// ADR-0079 Punkt 4: PickColor über das Portal, sRGB 0…1 auf 0…255 gerundet, deckend.
func TestFarbeUeberPortal(t *testing.T) {
	d := &dialogAttrappe{farbe: [3]float64{0.2, 0.5, 1}}
	alt := oeffnePortal
	oeffnePortal = func() (portalDialog, error) { return d, nil }
	t.Cleanup(func() { oeffnePortal = alt })
	c, err := FarbeUeberPortal(context.Background())
	if err != nil || c != (color.NRGBA{R: 51, G: 128, B: 255, A: 255}) || !d.geschlossen {
		t.Errorf("Farbe %v, %v, geschlossen %v", c, err, d.geschlossen)
	}
	d.farbFehler = portal.ErrAbgebrochen
	if _, err := FarbeUeberPortal(context.Background()); !errors.Is(err, ErrAbgebrochen) {
		t.Errorf("Abbruch: %v", err)
	}
}

// Oeffne öffnet für portal die Quelle über das Portal.
func TestOeffnePortal(t *testing.T) {
	d := &dialogAttrappe{}
	alt := oeffnePortal
	oeffnePortal = func() (portalDialog, error) { return d, nil }
	t.Cleanup(func() { oeffnePortal = alt })
	q, err := Oeffne(Erkannt{Schicht: SchichtPortal})
	if _, ist := q.(*Portal); err != nil || !ist {
		t.Fatalf("%T, %v", q, err)
	}
	if err := q.Close(); err != nil || !d.geschlossen {
		t.Errorf("Close %v, %v", err, d.geschlossen)
	}
	oeffnePortal = func() (portalDialog, error) { return nil, portal.ErrKeinPortal }
	if _, err := Oeffne(Erkannt{Schicht: SchichtPortal}); !errors.Is(err, portal.ErrKeinPortal) {
		t.Errorf("ohne Portal: %v", err)
	}
}

// Ein Portal, das nie antwortet, hält die Aufnahme höchstens portalAufnahmeFrist fest (Probe 10.12.: eine
// unbeantwortete Berechtigungsfrage ließ den Aufruf sonst ewig warten).
func TestPortalAufnahmeFrist(t *testing.T) {
	alt := portalAufnahmeFrist
	portalAufnahmeFrist = 50 * time.Millisecond
	t.Cleanup(func() { portalAufnahmeFrist = alt })
	p := neuesTestPortal(&dialogAttrappe{haengt: true}, zweiMonitore)
	start := time.Now()
	_, err := p.Alle(context.Background(), Optionen{})
	if !errors.Is(err, context.DeadlineExceeded) || time.Since(start) > 5*time.Second {
		t.Errorf("Fehler %v nach %v", err, time.Since(start))
	}
}

// Kritik 10.12. Befund 5: Eine FIFO hinter der URI hält das Lesen nicht fest (O_NONBLOCK), sie ist keine reguläre Datei.
func TestPortalBildFIFO(t *testing.T) {
	fifo := filepath.Join(t.TempDir(), "fifo.png")
	if err := syscall.Mkfifo(fifo, 0o600); err != nil {
		t.Skip("mkfifo:", err)
	}
	fertig := make(chan error, 1)
	go func() { _, _, err := ladePortalBild("file://"+fifo, time.Time{}); fertig <- err }()
	select {
	case err := <-fertig:
		if !errors.Is(err, ErrPortalBild) {
			t.Errorf("FIFO: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("ladePortalBild hängt an einer FIFO")
	}
}

// Kritik 10.12. Befund 6: Vergiss verwirft das gemerkte Bild; die nächste Aufnahme fragt das Portal neu.
func TestPortalVergiss(t *testing.T) {
	d := &dialogAttrappe{uri: "file://" + schreibeBild(t, 320, 100)}
	p := neuesTestPortal(d, zweiMonitore)
	_, _ = p.Bildschirm(context.Background(), "A", Optionen{})
	p.Vergiss()
	_, _ = p.Bildschirm(context.Background(), "A", Optionen{})
	if len(d.interaktiv) != 2 {
		t.Errorf("Portal %d-mal gefragt, erwartet 2", len(d.interaktiv))
	}
}

// Kritik 10.12. Befund 7: Antwort 2 und Fristablauf kommen als übersetzte Meldung, nicht als Interna.
func TestPortalFehlerMeldungen(t *testing.T) {
	p := neuesTestPortal(&dialogAttrappe{err: fmt.Errorf("x: %w", portal.ErrAntwort)}, nil)
	if _, err := p.Auswahl(context.Background(), Optionen{}); !errors.Is(err, ErrPortalAbgelehnt) || strings.Contains(err.Error(), "Antwort") {
		t.Errorf("Antwort 2: %v", err)
	}
	alt := portalAufnahmeFrist
	portalAufnahmeFrist = 20 * time.Millisecond
	t.Cleanup(func() { portalAufnahmeFrist = alt })
	p = neuesTestPortal(&dialogAttrappe{haengt: true}, nil)
	if _, err := p.Auswahl(context.Background(), Optionen{}); !errors.Is(err, ErrPortalFrist) || strings.Contains(err.Error(), "deadline") {
		t.Errorf("Frist: %v", err)
	}
}

// Kritik 10.12. Befund 8: ein Monitor links vom Hauptmonitor (negative Lage) wird an der richtigen Stelle geschnitten.
func TestPortalAusschnittVersetzteHuelle(t *testing.T) {
	ls := []wloutputs.Lage{{Name: "L", Bereich: image.Rect(-100, 0, 0, 50)}, {Name: "R", Bereich: image.Rect(0, 0, 60, 50)}}
	d := &dialogAttrappe{uri: "file://" + schreibeBild(t, 160, 50)}
	b, err := neuesTestPortal(d, ls).Bildschirm(context.Background(), "R", Optionen{})
	if err != nil || b.Pixel.Rect != image.Rect(0, 0, 60, 50) {
		t.Fatalf("%+v, %v", b, err)
	}
	if c := b.Pixel.NRGBAAt(0, 0); c.R != 100 {
		t.Errorf("Ecke von R bei Bild-x %d, erwartet 100", c.R)
	}
}

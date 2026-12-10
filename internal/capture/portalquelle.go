// SPDX-License-Identifier: GPL-3.0-or-later

package capture

import (
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	_ "image/jpeg" // das Portal darf JPEG liefern
	_ "image/png"  // Normalfall des Portals
	"io"
	"math"
	"net/url"
	"os"
	"slices"
	"syscall"
	"time"

	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/portal"
	"github.com/Andiministrator/schnapp/internal/wloutputs"
)

// Erkennbare Fehler der Quelle portal (ADR-0079).
var (
	// ErrPortalBild: Das Portal lieferte keine lesbare Bilddatei (keine file://-URI, keine reguläre Datei, zu groß,
	// kein PNG oder JPEG).
	ErrPortalBild = errors.New("capture: portal returned no readable image")
	// ErrKeinAktiverBildschirm: Über das Portal ist bei mehreren Monitoren nicht zu erfahren, welcher aktiv ist.
	ErrKeinAktiverBildschirm = errors.New("capture: active screen unknown")
	// ErrLageUnpassend: Die Lage der Monitore passt nicht zum Bild des ganzen Desktops; ein einzelner Monitor lässt
	// sich nicht ausschneiden.
	ErrLageUnpassend = errors.New("capture: monitor layout does not match the image")
	// ErrPortalAbgelehnt: Das Portal beendete die Anfrage ohne Bild (Antwort 2, etwa eine verweigerte Berechtigung).
	ErrPortalAbgelehnt = errors.New("capture: portal declined")
	// ErrPortalFrist: Das Portal antwortete nicht in portalAufnahmeFrist.
	ErrPortalFrist = errors.New("capture: portal did not answer")
	// ErrUnbekannterBildschirm: Den genannten Monitor meldet der Compositor nicht.
	ErrUnbekannterBildschirm = errors.New("capture: unknown screen")
)

// portalFehler trägt eine übersetzte Meldung und gilt für errors.Is als sentinel.
type portalFehler struct {
	sentinel error
	ursache  error
}

func (f *portalFehler) Error() string {
	switch f.sentinel {
	case ErrKeinAktiverBildschirm:
		return i18n.T("The desktop portal cannot tell which screen is active. Name a screen or capture all screens.")
	case ErrLageUnpassend:
		return i18n.T("The monitor layout does not match the screenshot of the desktop portal. Capture all screens instead.")
	case ErrUnbekannterBildschirm:
		return i18n.T("The desktop does not report this screen.")
	case ErrPortalAbgelehnt:
		return i18n.T("The desktop portal declined the screenshot. Check whether Schnapp may take screenshots in the settings of the desktop.")
	case ErrPortalFrist:
		return i18n.T("The desktop portal did not answer in time. Nothing was captured.")
	default:
		return i18n.T("The desktop portal returned no readable image.")
	}
}

func (f *portalFehler) Is(ziel error) bool { return ziel == f.sentinel }
func (f *portalFehler) Unwrap() error      { return f.ursache }

// portalDialog ist die Naht zum Portal (internal/portal); Tests setzen eine Attrappe ein.
type portalDialog interface {
	Bildschirmfoto(ctx context.Context, interaktiv bool) (string, error)
	Farbe(ctx context.Context) ([3]float64, error)
	Close() error
}

// oeffnePortal und monitorLagen sind die Nähte zu Bus und Compositor.
var (
	oeffnePortal = func() (portalDialog, error) { return portal.Neu() }
	monitorLagen = wloutputs.Lagen
)

// portalMerkDauer: So lange gilt ein Bild des ganzen Desktops für weitere Aufrufe derselben Quelle. Die Bereichswahl
// fragt jeden Monitor einzeln; über das Portal soll das eine Aufnahme bleiben (eine Rückfrage, eine Datei). Ein
// Countdown dauert länger und nimmt danach frisch auf.
const portalMerkDauer = 2 * time.Second

// Auswaehler ist eine Quelle, die den Nutzer in der Oberfläche des Desktops wählen lässt, statt in Schnapps Overlay
// (ADR-0079 Punkt 2: ohne layer-shell gibt es kein Overlay).
type Auswaehler interface {
	Auswahl(ctx context.Context, opt Optionen) (*Bild, error)
}

// Portal ist die Aufnahmeschicht über org.freedesktop.portal.Screenshot (ADR-0079).
type Portal struct {
	d      portalDialog
	lagen  func() ([]wloutputs.Lage, error)
	jetzt  func() time.Time
	bild   *image.NRGBA // zuletzt aufgenommener ganzer Desktop
	bildAm time.Time
	kopien []Kopie // Dateien, die das Portal für diese Quelle in den Bilderordner gelegt hat (Nachtrag 1 Punkt 1)
}

// NeuPortal verbindet mit dem Portal.
func NeuPortal() (*Portal, error) {
	d, err := oeffnePortal()
	if err != nil {
		return nil, fmt.Errorf("capture: %w", err)
	}
	return &Portal{d: d, lagen: monitorLagen, jetzt: time.Now}, nil
}

// Close gibt die Verbindung frei.
func (p *Portal) Close() error { return p.d.Close() }

// Auswahl lässt den Nutzer in der Oberfläche des Desktops wählen (Bereich, Fenster oder Bildschirm) und liefert das
// gewählte Bild (ADR-0079 Punkt 2). Abbruch: ErrAbgebrochen.
func (p *Portal) Auswahl(ctx context.Context, _ Optionen) (*Bild, error) {
	b, err := p.foto(ctx, true)
	if err != nil {
		return nil, err
	}
	return &Bild{Pixel: b, Skala: 1}, nil
}

// Fenster läuft über dieselbe Auswahl: Der Nutzer wählt das Fenster im Dialog des Desktops.
func (p *Portal) Fenster(ctx context.Context, opt Optionen) (*Bild, error) {
	return p.Auswahl(ctx, opt)
}

// Alle nimmt den ganzen Desktop auf.
func (p *Portal) Alle(ctx context.Context, _ Optionen) (*Bild, error) {
	b, err := p.ganzerDesktop(ctx)
	if err != nil {
		return nil, err
	}
	skala := 1.0
	if ls, err := p.lagen(); err == nil {
		if f, ok := faktor(b, ls); ok {
			skala = f
		}
	}
	return &Bild{Pixel: b, Skala: skala}, nil
}

// Bildschirm schneidet den Monitor name aus dem Bild des ganzen Desktops (ADR-0079 Punkt 3).
func (p *Portal) Bildschirm(ctx context.Context, name string, _ Optionen) (*Bild, error) {
	ls, err := p.lagen()
	if err != nil {
		return nil, &portalFehler{sentinel: ErrLageUnpassend, ursache: err}
	}
	// Erst den Namen prüfen, dann aufnehmen: Ein Tippfehler soll weder eine Rückfrage noch eine Datei kosten (Probe
	// 10.12.2026).
	if !slices.ContainsFunc(ls, func(l wloutputs.Lage) bool { return l.Name == name }) {
		return nil, &portalFehler{sentinel: ErrUnbekannterBildschirm}
	}
	b, err := p.ganzerDesktop(ctx)
	if err != nil {
		return nil, err
	}
	return ausschnitt(b, ls, name)
}

// AktiverBildschirm: Bei einem Monitor ist es dieser; bei mehreren verrät das Portal nicht, welcher aktiv ist.
func (p *Portal) AktiverBildschirm(ctx context.Context, opt Optionen) (*Bild, error) {
	ls, err := p.lagen()
	if errors.Is(err, wloutputs.ErrLagenUnvollstaendig) { // ein Monitor ohne eindeutige Lage: kein sicherer Zuschnitt
		return nil, &portalFehler{sentinel: ErrLageUnpassend, ursache: err}
	}
	if err != nil || len(ls) != 1 {
		return nil, &portalFehler{sentinel: ErrKeinAktiverBildschirm, ursache: err}
	}
	return p.Bildschirm(ctx, ls[0].Name, opt)
}

// Vergiss verwirft das gemerkte Bild des ganzen Desktops: Die nächste Aufnahme ist frisch (nach dem Countdown über
// dem gewählten Ziel, ADR-0042 Nachtrag 3 Punkt 1; Kritik 10.12. Befund 6).
func (p *Portal) Vergiss() { p.bild = nil }

// ganzerDesktop nimmt nicht interaktiv auf; ein eben aufgenommenes Bild gilt noch portalMerkDauer.
func (p *Portal) ganzerDesktop(ctx context.Context) (*image.NRGBA, error) {
	if p.bild != nil && p.jetzt().Sub(p.bildAm) < portalMerkDauer {
		return p.bild, nil
	}
	b, err := p.foto(ctx, false)
	if err != nil {
		return nil, err
	}
	p.bild, p.bildAm = b, p.jetzt()
	return b, nil
}

// portalMaxBytes begrenzt Datei und entpacktes Bild des Portals (capture.MaxBytes); Tests senken es (F-1669).
var portalMaxBytes int64 = MaxBytes

// portalAufnahmeFrist begrenzt jede Aufnahme über das Portal. Auch die nicht interaktive kann auf den Nutzer warten
// (GNOME fragt „Share this screenshot …?“, KDE womöglich nach der Berechtigung); deshalb dieselbe Frist wie für die
// Fensterwahl über KWin. Tests kürzen sie.
var portalAufnahmeFrist = zeitgrenzeInteraktiv

// foto bittet das Portal um ein Bild und liest die gelieferte Datei.
func (p *Portal) foto(ctx context.Context, interaktiv bool) (*image.NRGBA, error) {
	ctx, ende := context.WithTimeout(ctx, portalAufnahmeFrist)
	defer ende()
	seit := p.jetzt()
	uri, err := p.d.Bildschirmfoto(ctx, interaktiv)
	switch {
	case errors.Is(err, portal.ErrAbgebrochen):
		return nil, &nutzerFehler{sentinel: ErrAbgebrochen, ursache: err}
	case errors.Is(err, portal.ErrAntwort):
		return nil, &portalFehler{sentinel: ErrPortalAbgelehnt, ursache: err}
	case errors.Is(err, context.DeadlineExceeded):
		return nil, &portalFehler{sentinel: ErrPortalFrist, ursache: err}
	case err != nil:
		return nil, fmt.Errorf("capture: %w", err)
	}
	b, k, err := ladePortalBild(uri, seit)
	if k != nil {
		p.kopien = append(p.kopien, *k)
	}
	return b, err
}

// ladePortalBild liest die Datei hinter uri: nur file://, reguläre Datei ohne Symlink, höchstens MaxBytes in Datei und
// entpacktem Bild, PNG oder JPEG (ADR-0079 Punkt 1). k ist die Kopie im Bilderordner, wenn das Lesen gelang und die
// Datei nicht vor seit geändert wurde (Nachtrag 1 Punkt 1); sonst nil.
func ladePortalBild(uri string, seit time.Time) (_ *image.NRGBA, k *Kopie, _ error) {
	fehler := func(err error) (*image.NRGBA, *Kopie, error) {
		return nil, nil, &portalFehler{sentinel: ErrPortalBild, ursache: err}
	}
	u, err := url.Parse(uri)
	if err != nil {
		return fehler(err)
	}
	if u.Scheme != "file" || u.Path == "" || (u.Host != "" && u.Host != "localhost") {
		return fehler(fmt.Errorf("URI %q ist keine lokale Datei", uri))
	}
	f, err := os.OpenFile(u.Path, os.O_RDONLY|nofollow|syscall.O_NONBLOCK, 0)
	if err != nil {
		return fehler(err)
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return fehler(err)
	}
	if !st.Mode().IsRegular() || st.Size() > portalMaxBytes {
		return fehler(fmt.Errorf("keine reguläre Datei bis %d Bytes: %v, %d", portalMaxBytes, st.Mode(), st.Size()))
	}
	cfg, _, err := image.DecodeConfig(io.LimitReader(f, portalMaxBytes))
	if err != nil {
		return fehler(err)
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || int64(cfg.Width)*int64(cfg.Height)*4 > portalMaxBytes {
		return fehler(fmt.Errorf("Bildgröße %d×%d", cfg.Width, cfg.Height))
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return fehler(err)
	}
	img, _, err := image.Decode(io.LimitReader(f, portalMaxBytes))
	if err != nil {
		return fehler(err)
	}
	k = kopieAus(u.Path, st, seit)
	if n, ok := img.(*image.NRGBA); ok && n.Rect.Min == (image.Point{}) {
		return n, k, nil
	}
	r := img.Bounds()
	n := image.NewNRGBA(image.Rect(0, 0, r.Dx(), r.Dy()))
	draw.Draw(n, n.Rect, img, r.Min, draw.Src)
	return n, k, nil
}

// faktor ist Bildpixel je logischem Pixel: Bildbreite durch die Breite der Hülle aller Monitore. ok false, wenn die
// Lage fehlt oder Breite und Höhe verschiedene Faktoren ergeben (mehr als 2 % auseinander).
func faktor(b *image.NRGBA, ls []wloutputs.Lage) (float64, bool) {
	if len(ls) == 0 {
		return 0, false
	}
	h := ls[0].Bereich
	for _, l := range ls[1:] {
		h = h.Union(l.Bereich)
	}
	if h.Dx() <= 0 || h.Dy() <= 0 {
		return 0, false
	}
	fx, fy := float64(b.Rect.Dx())/float64(h.Dx()), float64(b.Rect.Dy())/float64(h.Dy())
	if math.Abs(fx-fy) > 0.02*fx {
		return 0, false
	}
	return fx, true
}

// ausschnitt schneidet den Monitor name aus dem Bild des ganzen Desktops.
func ausschnitt(b *image.NRGBA, ls []wloutputs.Lage, name string) (*Bild, error) {
	f, ok := faktor(b, ls)
	if !ok {
		return nil, &portalFehler{sentinel: ErrLageUnpassend}
	}
	h := ls[0].Bereich
	for _, l := range ls[1:] {
		h = h.Union(l.Bereich)
	}
	for _, l := range ls {
		if l.Name != name {
			continue
		}
		r := l.Bereich.Sub(h.Min)
		px := image.Rect(int(math.Round(float64(r.Min.X)*f)), int(math.Round(float64(r.Min.Y)*f)),
			int(math.Round(float64(r.Max.X)*f)), int(math.Round(float64(r.Max.Y)*f))).Intersect(b.Rect)
		if px.Empty() {
			return nil, &portalFehler{sentinel: ErrLageUnpassend}
		}
		n := image.NewNRGBA(image.Rect(0, 0, px.Dx(), px.Dy()))
		draw.Draw(n, n.Rect, b, px.Min, draw.Src)
		return &Bild{Pixel: n, Skala: f, Bildschirm: name}, nil
	}
	return nil, &portalFehler{sentinel: ErrUnbekannterBildschirm}
}

// FarbeUeberPortal lässt den Nutzer über das Portal eine Farbe auf dem Bildschirm wählen (PickColor, ADR-0079 Punkt
// 4). Abbruch: ErrAbgebrochen.
func FarbeUeberPortal(ctx context.Context) (color.NRGBA, error) {
	ctx, ende := context.WithTimeout(ctx, zeitgrenzeInteraktiv)
	defer ende()
	d, err := oeffnePortal()
	if err != nil {
		return color.NRGBA{}, fmt.Errorf("capture: %w", err)
	}
	defer d.Close()
	rgb, err := d.Farbe(ctx)
	if errors.Is(err, portal.ErrAbgebrochen) {
		return color.NRGBA{}, &nutzerFehler{sentinel: ErrAbgebrochen, ursache: err}
	}
	if err != nil {
		return color.NRGBA{}, fmt.Errorf("capture: %w", err)
	}
	k := func(w float64) uint8 { return uint8(math.Round(w * 255)) }
	return color.NRGBA{R: k(rgb[0]), G: k(rgb[1]), B: k(rgb[2]), A: 0xff}, nil
}

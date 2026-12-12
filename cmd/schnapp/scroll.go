// SPDX-License-Identifier: GPL-3.0-or-later

package main

// Scroll-Aufnahme (ADR-0073, Karte #502): Nach der Bereichswahl rollt Schnapp über das RemoteDesktop-Portal (nur der
// Zeiger) den Inhalt unter dem Bereich, nimmt denselben Bereich nach jedem Schritt neu auf und setzt die Bilder mit
// internal/scroll und internal/stitch zusammen. Das Ergebnis geht den gewöhnlichen Weg (speichere: Bibliothek, Editor,
// --output, --json); der Auslöseton klingt einmal am Ende.

import (
	"context"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"io"
	"os"
	"os/signal"
	"time"

	"github.com/Andiministrator/schnapp/internal/capture"
	sichtbar "github.com/Andiministrator/schnapp/internal/countdown"
	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/library"
	"github.com/Andiministrator/schnapp/internal/portal"
	"github.com/Andiministrator/schnapp/internal/scroll"
	"github.com/Andiministrator/schnapp/internal/selection"
	"github.com/Andiministrator/schnapp/internal/stitch"
	"github.com/Andiministrator/schnapp/internal/ui"
)

// scrollRoller rollt und bewegt den Zeiger (Portal-Sitzung; im Probe-Bau fake_input, Karte #504).
type scrollRoller interface {
	scroll.Roller
	Bewege(ctx context.Context, dx, dy float64) error
	Schliesse()
}

// scrollAnzeige ist die Plakette während der Scroll-Aufnahme (Höhe, Klick oder Esc beendet). Ueberlappt meldet, dass
// sie mangels Platz über dem Bereich steht; dann blendet der Lauf sie vor jeder Aufnahme aus (Verbirg) und danach
// wieder ein (Zeig).
type scrollAnzeige interface {
	scroll.Anzeige
	Ueberlappt() bool
	Verbirg()
	Zeig()
	Close()
}

// stilleAnzeige ersetzt eine Plakette, die nicht zu zeigen ist (kein layer-shell): Der Lauf endet dann am
// Seitenende, an einer Grenze oder mit Strg+C (SIGINT beendet den Lauf, das Bild bis dahin bleibt, F-1636).
type stilleAnzeige struct{}

func (stilleAnzeige) Hoehe(int)        {}
func (stilleAnzeige) Beendet() bool    { return false }
func (stilleAnzeige) Ueberlappt() bool { return false }
func (stilleAnzeige) Verbirg()         {}
func (stilleAnzeige) Zeig()            {}
func (stilleAnzeige) Close()           {}

// scrollPlakette zeigt die Plakette der Scroll-Aufnahme außerhalb des Bereichs (countdown.ZeigeScroll); rollt der
// Nutzer selbst, mit Maus statt Pfeil.
func scrollPlakette(z sichtbar.Ziel, selbst bool) (scrollAnzeige, error) {
	a, err := sichtbar.ZeigeScroll(z, plakettenOptionen(selbst, os.Getenv))
	if err != nil {
		return nil, err
	}
	return plakettenAnzeige{a}, nil
}

// plakettenOptionen sind die Optionen der Scroll-Plakette (getrennt, damit ein Test die Weitergabe von selbst prüft).
func plakettenOptionen(selbst bool, getenv func(string) string) sichtbar.Optionen {
	return sichtbar.Optionen{Reduziert: sichtbar.BewegungReduziert(getenv), Selbst: selbst}
}

// plakettenAnzeige schließt die Plakette mit Verbirg vor Close (wie der Countdown: erst durchsichtig, dann weg).
type plakettenAnzeige struct{ *sichtbar.Anzeige }

func (p plakettenAnzeige) Close() { p.Anzeige.Verbirg(); p.Anzeige.Close() }

// errMonitorGeaendert: Größe oder Skala des Monitors änderten sich während der Scroll-Aufnahme.
var errMonitorGeaendert = errors.New("the monitor changed during the scrolling capture")

// scrollTakt sind Zeiten und Grenzen eines Laufs; Tests verkürzen sie.
var scrollTakt = func() scroll.Takt {
	return scroll.Voreinstellung(stitch.Grenzen{Hoehe: document.MaxSeite, Pixel: document.MaxPixel})
}

// scrollLaufe und scrollLaufeSelbst setzen zusammen (Naht für Tests: welchen Takt scrolle übergibt, F-1622).
var scrollLaufe, scrollLaufeSelbst = scroll.Laufe, scroll.LaufeSelbst

// beruhigen ist die Wartezeit nach der Zeigerbewegung vor dem ersten Bild (Hover-Effekte unter dem Zeiger).
var beruhigen = 200 * time.Millisecond

// rollSitzung ist der Weg zum Rollen, gewählt vor der Bereichswahl (F-1619): Schnapp über das Portal (r), oder der
// Nutzer selbst (selbst; rueckfall: ohne es eingestellt zu haben).
type rollSitzung struct {
	r                 scrollRoller
	selbst, rueckfall bool
	zu                func()
}

// nachDialog ist die Wartezeit nach dem Start der Fernsteuerung (angenommen oder abgelehnt), bevor die Monitore
// aufgenommen werden: Der Freigabedialog des Portals blendet aus und stünde sonst im eingefrorenen Bild. Gewartet wird
// auch, wenn ein gespeichertes Token den Dialog erspart (300 ms gegen die Sekunden des Rollens; Kritik A-2).
var nachDialog = 300 * time.Millisecond

// warteNachDialog wartet nachDialog (Naht für Tests: wann gewartet wird).
var warteNachDialog = func() { time.Sleep(nachDialog) }

// starteRollen wählt den Weg zum Rollen, bevor der Bereich gewählt wird (ADR-0073 Punkt 3, Nachtrag 6 und 8): So
// kommt der Freigabedialog vor der Bereichswahl, und der Zeiger steht beim Loslassen dort, von wo Bewege rechnet
// (F-1619). ok false: Abbruch mit code.
func (an anschluesse) starteRollen(ctx context.Context, t Auftrag, fehler io.Writer) (s rollSitzung, code int, ok bool) {
	s.zu = func() {}
	if t.SelbstRollen {
		s.selbst = true
		return s, 0, true
	}
	var err error = portal.ErrKeinPortal
	if an.rollen != nil {
		s.r, err = an.rollen(ctx, fehler)
	}
	switch {
	case errors.Is(err, portal.ErrAbgebrochen), errors.Is(err, portal.ErrKeinZeiger):
		fmt.Fprintln(fehler, i18n.T("Remote control was not allowed: scroll the page yourself, slowly. Click the badge or press Esc to stop."))
		s.selbst, s.rueckfall = true, true
		warteNachDialog() // auch der abgelehnte Dialog blendet aus
	case errors.Is(err, portal.ErrKeinPortal):
		fmt.Fprintln(fehler, i18n.T("Without the desktop portal for remote control (RemoteDesktop): scroll the page yourself, slowly. Click the badge or press Esc to stop."))
		s.selbst, s.rueckfall = true, true
	case errors.Is(err, portal.ErrZuVielFreigabe):
		return s, an.meldeText(t, fehler, i18n.T("The portal granted more than pointer control, so Schnapp did not use it. Revoke the remote control permission in the system settings and try again.")), false
	case err != nil:
		diagnose(fehler, "Fernsteuerung: %v", err)
		return s, an.meldeText(t, fehler, i18n.T("Could not start scrolling.")), false
	default:
		s.zu = sync1(s.r.Schliesse)
		warteNachDialog()
	}
	return s, 0, true
}

// scrolle führt die Scroll-Aufnahme über dem gewählten Bereich aus (ADR-0073 Punkte 1, 2, 4, 5, 7, Nachtrag 1); den
// Weg zum Rollen hat starteRollen vor der Bereichswahl gewählt.
func (an anschluesse) scrolle(ctx context.Context, q capture.Quelle, name string, groesse image.Point, skala float64,
	e ui.OverlayErgebnis, t Auftrag, rs rollSitzung, aus, fehler io.Writer) (int, *abgelegt) {
	// rueckfall: Der Nutzer rollt selbst, ohne es eingestellt zu haben; rollt er dann nicht, wird nichts abgelegt (Exit 3
	// wie vor dem Rückfall, Kritik K-1).
	selbst, rueckfall, r, sitzungZu := rs.selbst, rs.rueckfall, rs.r, rs.zu // auf Fehlerpfaden schließt aufnehmen
	if r != nil {
		r = fristRoller{r} // kein Portal-Aufruf wartet ewig, während die Plakette die Tastatur hält (F-1636)
	}

	// Zeiger relativ in die Mitte des Bereichs: vom Loslass-Punkt aus, in logischen Pixeln (ADR-0073 Punkt 2). Nach
	// Enter (ganzer Monitor) ist der Zeiger unbekannt; dann rollt das Fenster unter dem Zeiger. Rollt der Nutzer
	// selbst, bleibt der Zeiger seiner.
	takt := scrollTakt()
	if r != nil && e.ZeigerBekannt && skala > 0 {
		mitte := image.Pt((e.Bereich.Min.X+e.Bereich.Max.X)/2, (e.Bereich.Min.Y+e.Bereich.Max.Y)/2)
		dx, dy := float64(mitte.X-e.Zeiger.X)/skala, float64(mitte.Y-e.Zeiger.Y)/skala
		if err := r.Bewege(ctx, dx, dy); err != nil {
			diagnose(fehler, "Zeiger in die Mitte: %v", err)
		} else {
			takt.ZeigerVon, takt.ZeigerBis = zeigerBand(mitte.Y-e.Bereich.Min.Y, e.Bereich.Dy(), skala)
		}
	}

	var anzeige scrollAnzeige = stilleAnzeige{}
	if an.plakette != nil {
		if a, err := an.plakette(sichtbar.Ziel{Monitor: name, Bereich: e.Bereich}, selbst); err != nil {
			diagnose(fehler, "Plakette: %v", err)
		} else {
			anzeige = a
		}
	}
	plaketteZu := sync1(anzeige.Close)
	defer plaketteZu()

	opt := capture.Optionen{} // nie mit Mauszeiger: er steht in der Mitte des Bereichs (ADR-0073 Punkt 7)
	nimm := func(ctx context.Context) (image.Image, error) {
		if anzeige.Ueberlappt() { // nie im Bild (ADR-0073 Punkt 7)
			anzeige.Verbirg()
			defer anzeige.Zeig()
		}
		b, err := q.Bildschirm(ctx, name, opt)
		if err != nil {
			return nil, err
		}
		if b.Pixel.Bounds().Size() != groesse || !(selection.Letzter{Skala: skala}).SkalaPasst(b.Skala) {
			return nil, errMonitorGeaendert
		}
		return b.Pixel.SubImage(e.Bereich), nil
	}
	time.Sleep(beruhigen)
	erstes, err := nimm(ctx)
	if errors.Is(err, errMonitorGeaendert) { // übersetzt, wie nach dem Countdown (F-1622)
		return an.meldeText(t, fehler, i18n.T("The monitor changed before the scrolling capture began. Nothing was captured.")), nil
	}
	if err != nil {
		return an.meldeFehler(t, fehler, err), nil
	}
	// SIGTERM, SIGINT und SIGHUP beenden den Lauf wie Esc; das Bild bis dahin wird abgelegt (F-1636). Ein weiteres
	// Signal nach dem Lauf (beim Ablegen) beendet den Prozess wie sonst.
	laufCtx, signaleAb := scrollKontext(ctx, signaleDerWache...)
	var erg scroll.Ergebnis
	if selbst {
		erg = scrollLaufeSelbst(laufCtx, erstes, nimm, anzeige, takt)
	} else {
		erg = scrollLaufe(laufCtx, erstes, nimm, r, anzeige, takt)
	}
	durchSignal := laufCtx.Err() != nil && ctx.Err() == nil
	signaleAb()
	plaketteZu()
	sitzungZu() // die Fernsteuerung endet mit der Aufnahme, nicht erst nach dem Ablegen (ADR-0073 Punkt 2)
	diagnose(fehler, "Scroll-Aufnahme: Ende %d nach %d Schritten, Höhe %d, Fehler %v", erg.Ende, erg.Schritte,
		erg.Bild.Rect.Dy(), erg.Fehler)
	if rueckfall && erg.Schritte == 0 && (erg.Ende == scroll.Stillstand || erg.Ende == scroll.Beendet) {
		fmt.Fprintln(fehler, i18n.T("Nothing was scrolled, so nothing was captured."))
		return exitAbgebrochen, nil
	}
	switch erg.Ende {
	case scroll.Seitenende:
		if erg.Schritte == 0 { // nur wenn Schnapp rollt: LaufeSelbst endet nie mit Seitenende
			// Nichts bewegte sich: Der Zeiger stand nicht über dem Inhalt, oder die Seite ist schon am Ende (F-1619).
			fmt.Fprintln(fehler, i18n.T("The content did not scroll, so only one image was captured. Is the area over a scrollable page?"))
		}
	case scroll.KeineUeberlappung:
		if selbst {
			fmt.Fprintln(fehler, i18n.T("Scrolling capture stopped: a part did not overlap with the previous one (scrolled too far at once, or the content moved). The result so far was kept."))
			break
		}
		fmt.Fprintln(fehler, i18n.T("Scrolling capture stopped: the next part did not overlap with the previous one. The result so far was kept."))
	case scroll.GrenzeErreicht:
		fmt.Fprintln(fehler, i18n.T("Scrolling capture stopped at the size limit. The result so far was kept."))
	case scroll.RollenGescheitert, scroll.AufnahmeGescheitert:
		fmt.Fprintln(fehler, i18n.T("Scrolling capture stopped early. The result so far was kept."))
	}
	bild := alsNRGBA(erg.Bild)
	erg.Bild = nil
	code, ab := an.speichere(bild, bild.Rect, library.Herkunft{Bildschirm: name}, t, aus, fehler)
	if durchSignal && code == exitOK {
		// Wie die Signalwache (ADR-0030 Nachtrag 1): Das Bild ist abgelegt und sein Pfad genannt, der Aufruf endet
		// trotzdem mit Exit 1 und einer Meldung, damit ein Skript das Signal sieht, und ohne Editor: Wer abbricht, will
		// kein Fenster (ADR-0073 Nachtrag 11 Punkt 2, F-1650).
		ziel := t.Ausgabe
		if ab != nil {
			ziel = ab.pfad
		}
		return an.meldeText(t, fehler, fmt.Sprintf(i18n.T("Interrupted by a signal after %s was written completely."), ziel)), nil
	}
	return code, ab
}

// alsNRGBA übergibt ein deckendes RGBA ohne Kopie als NRGBA (bei Alpha 255 sind beide Darstellungen gleich): Ein langes
// Ergebnis läge sonst ein weiteres Mal im Speicher (F-1643). Mit durchscheinenden Pixeln wird umgerechnet.
func alsNRGBA(b *image.RGBA) *image.NRGBA {
	deckend := true
	for i := 3; i < len(b.Pix); i += 4 {
		if b.Pix[i] != 0xff {
			deckend = false
			break
		}
	}
	if deckend {
		return &image.NRGBA{Pix: b.Pix, Stride: b.Stride, Rect: b.Rect}
	}
	n := image.NewNRGBA(b.Rect)
	draw.Draw(n, n.Rect, b, b.Rect.Min, draw.Src)
	return n
}

// rollFrist begrenzt jeden Aufruf der Fernsteuerung (Rollen, Zeiger bewegen): Hängt das Portal-Backend, endet der
// Lauf mit RollenGescheitert und legt das Bild bis dahin ab, statt mit exklusiv gehaltener Tastatur zu warten (F-1636).
// Eine Variable für Tests.
var rollFrist = 5 * time.Second

// fristRoller gibt jedem Rolle und Bewege die rollFrist.
type fristRoller struct{ scrollRoller }

func (f fristRoller) Rolle(ctx context.Context, stufen int) error {
	ctx, ab := context.WithTimeout(ctx, rollFrist)
	defer ab()
	return f.scrollRoller.Rolle(ctx, stufen)
}

func (f fristRoller) Bewege(ctx context.Context, dx, dy float64) error {
	ctx, ab := context.WithTimeout(ctx, rollFrist)
	defer ab()
	return f.scrollRoller.Bewege(ctx, dx, dy)
}

// scrollKontext liefert einen Kontext, der mit einem der Signale endet, und die Abmeldung. Schon ignorierte Signale
// (etwa SIGHUP unter nohup) meldet er nicht an, wie die Signalwache (F-443). Eine Variable für Tests.
var scrollKontext = func(ctx context.Context, signale ...os.Signal) (context.Context, func()) {
	var fangen []os.Signal
	for _, s := range signale {
		if !signal.Ignored(s) {
			fangen = append(fangen, s)
		}
	}
	if len(fangen) == 0 { // NotifyContext ohne Signale finge alle
		return ctx, func() {}
	}
	return signal.NotifyContext(ctx, fangen...)
}

// zeigerHalb ist die halbe Höhe der Zeilen unter dem Zeiger, die beim Zusammensetzen nicht gegen einen Versatz zählen
// (logische Pixel; eine hervorgehobene Listenzeile, ein kleiner Tooltip; ADR-0073 Nachtrag 5).
const zeigerHalb = 40

// zeigerBand: Zeilen [von, bis) der Einzelbilder (Höhe hoehe, physische Pixel) um die Zeigerzeile y, zeigerHalb
// logische Pixel nach oben und unten, höchstens ein Achtel der Höhe (sonst bliebe kleinen Bereichen zu wenig
// Vergleich).
func zeigerBand(y, hoehe int, skala float64) (von, bis int) {
	halb := min(int(zeigerHalb*skala+0.5), hoehe/8)
	return max(0, y-halb), min(hoehe, y+halb)
}

// sync1 macht f einmalig aufrufbar (Plakette vor dem Ablegen schließen, und sicher im defer).
func sync1(f func()) func() {
	fertig := false
	return func() {
		if !fertig {
			fertig = true
			f()
		}
	}
}

// portalRoller ist die Fernsteuerung über das RemoteDesktop-Portal samt Verbindung.
type portalRoller struct {
	d *portal.Dialog
	f *portal.Fernsteuerung
}

func (p portalRoller) Rolle(ctx context.Context, stufen int) error { return p.f.Rolle(ctx, stufen) }
func (p portalRoller) Bewege(ctx context.Context, dx, dy float64) error {
	return p.f.Bewege(ctx, dx, dy)
}
func (p portalRoller) Schliesse() { p.f.Schliesse(); p.d.Close() }

// fernStarter startet die Fernsteuerung mit einem Token; scheitert der Start, hat er seine Verbindung schon
// geschlossen. Zurück kommen die Sitzung und das neue Token (leer, wenn das Portal keins gibt).
type fernStarter interface {
	Starte(ctx context.Context, token string) (scrollRoller, string, error)
}

// portalVerbindung ist der fernStarter über das RemoteDesktop-Portal.
type portalVerbindung struct{ d *portal.Dialog }

func (v portalVerbindung) Starte(ctx context.Context, token string) (scrollRoller, string, error) {
	f, err := v.d.FernsteuerungStarten(ctx, token)
	if err != nil {
		v.d.Close()
		return nil, "", err
	}
	return portalRoller{d: v.d, f: f}, f.Token, nil
}

// standardRollen ist der Weg zum Rollen im Programm: das Portal; im Probe-Build auf Wunsch fake_input (Karte #504).
var standardRollen = portalRollen

// portalRollen startet die Portal-Sitzung nur für den Zeiger (ADR-0073 Nachtrag 1 Punkt 9).
func portalRollen(ctx context.Context, fehler io.Writer) (scrollRoller, error) {
	return rollenMitToken(ctx, fehler, func() (fernStarter, error) {
		d, err := portal.Neu()
		if err != nil {
			return nil, err
		}
		return portalVerbindung{d}, nil
	}, portal.FernTokenPfad)
}

// rollenMitToken verbindet und startet die Fernsteuerung. Das gespeicherte Token gilt einmal: Es wird erst nach
// gelungener Verbindung (ohne Portal bleibt es liegen) und vor dem Start geleert und nach dem Start durch das neue
// ersetzt (ADR-0073 Nachtrag 1 Punkt 9). Ohne Token-Pfad startet die Sitzung ohne Token, nichts wird geschrieben.
func rollenMitToken(ctx context.Context, fehler io.Writer, verbinde func() (fernStarter, error),
	tokenPfad func() (string, error)) (scrollRoller, error) {
	v, err := verbinde()
	if err != nil {
		return nil, err
	}
	pfad, err := tokenPfad()
	token := ""
	if err == nil {
		token = portal.LiesFernToken(pfad)
		if token != "" {
			if err := portal.SchreibeFernToken(pfad, ""); err != nil {
				diagnose(fehler, "Token leeren: %v", err)
			}
		}
	} else {
		diagnose(fehler, "Token-Pfad: %v", err)
		pfad = ""
	}
	r, neu, err := v.Starte(ctx, token)
	if err != nil {
		return nil, err
	}
	if pfad != "" && neu != "" {
		if err := portal.SchreibeFernToken(pfad, neu); err != nil {
			diagnose(fehler, "Token speichern: %v", err)
		}
	}
	return r, nil
}

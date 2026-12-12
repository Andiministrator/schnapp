// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"context"
	"errors"
	"fmt"
	"image"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/Andiministrator/schnapp/internal/capture"
	sichtbar "github.com/Andiministrator/schnapp/internal/countdown"
	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/fileformat"
	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/library"
	"github.com/Andiministrator/schnapp/internal/render"
	"github.com/Andiministrator/schnapp/internal/selection"
	"github.com/Andiministrator/schnapp/internal/settings"
	"github.com/Andiministrator/schnapp/internal/sound"
	"github.com/Andiministrator/schnapp/internal/ui"
)

// exitAbgebrochen: Der Nutzer hat die Auswahl abgebrochen (Esc im Overlay, Abbruch der Fensterwahl).
const exitAbgebrochen = 3

// Ausfuehrung führt einen Aufnahme-Auftrag aus und liefert den Exit-Code; Tests ersetzen sie.
type Ausfuehrung func(t Auftrag, aus, fehler io.Writer) int

// anschluesse sind die Außenanschlüsse eines Aufnahme-Laufs. Das Programm nimmt die echten (echteAnschluesse),
// Tests ihre Attrappen: keine echte Aufnahme, kein Fenster, keine Datei außerhalb von t.TempDir().
type anschluesse struct {
	// quelle öffnet die Quelle der erkannten Schicht (ADR-0078 Nachtrag 1 Punkt 2).
	quelle func(e capture.Erkannt) (capture.Quelle, error)
	// erkenne wählt die Aufnahmeschicht nach [capture] backend (ADR-0078), einmal je Lauf vor der ersten Aufnahme und
	// vor einem Editor ohne Aufnahme; nil = nicht erkennen (Tests mit Attrappen-Quelle).
	erkenne func(ctx context.Context, wahl capture.Schicht) (capture.Erkannt, error)
	// melde zeigt eine Meldung zusätzlich als Benachrichtigung, wenn stderr kein Terminal ist (Desktop-Aktion,
	// ADR-0078 Punkt 6); nil = nur stderr.
	melde    func(text string)
	monitore func() ([]ui.Monitor, error)
	overlay  func([]ui.MonitorBild, selection.Modus, func(ui.OverlayErgebnis)) (ui.OverlayErgebnis, error)
	// ablegen liefert den absoluten Pfad der Datei und ihren Stand unmittelbar nach dem Schreiben (F-110: Ändert sie
	// sich danach, etwa durch ein Skript, das den Pfad von stdout liest, merkt es das Speichern im Editor). h ist die
	// Herkunft der Aufnahme für die Platzhalter {screen}, {window}, {app} (ADR-0016 Nachtrag 18).
	ablegen func(d *document.Dokument, h library.Herkunft) (string, library.Stand, error)
	// pruefeAblage prüft [library] folder und name vor jeder Aufnahme in die Bibliothek (ADR-0016 Nachtrag 13 Punkt 1,
	// F-1748): Ein Fehler beendet den Lauf, bevor Countdown, Overlay oder Quelle laufen. nil = keine Prüfung.
	pruefeAblage func() error
	letzterPfad  string
	// aufraeumen räumt die Bibliothek auf; tagesmarke ist die Marke für „höchstens einmal am Tag“. Ohne
	// aufraeumen (nil) entfällt das Aufräumen.
	aufraeumen func(e library.Einstellung, jetzt time.Time) (library.AufraeumErgebnis, error)
	tagesmarke string
	// editor öffnet eine Datei im Editor und kehrt nach dem Schließen zurück (ADR-0020); nil = kein Editor.
	// ohneGrenze ist --ignore-limit (nur bei schnapp DATEI, ADR-0017 Nachtrag 6).
	// kante ist [capture] seam: die Form der Stauch-Kante, wenn die Datei ein einfaches Bild ist (ADR-0023 Nachtrag 6).
	editor func(pfad string, ohneGrenze bool, kante document.Kante) error
	// bearbeiten öffnet eine eben abgelegte Aufnahme im Editor, mit dem Dokument aus dem Speicher statt die Datei neu
	// zu lesen (F-112). nil = kein Editor nach der Aufnahme.
	bearbeiten func(a abgelegt) error
	// schutz prüft vor jeder Aufnahme und vor dem Editor, ob der Lauf erlaubt ist (Probe-Build nur im virtuellen KWin,
	// F-229); ein Fehler beendet den Lauf mit exitFehler, bevor etwas aufgenommen oder geöffnet wird. nil = keine Prüfung.
	schutz func() error
	// warte wartet vor der Aufnahme sek Sekunden mit sichtbarem Countdown (ADR-0042); nil = nicht warten. true heißt
	// abgebrochen (Knopf „Cancel“ am Hinweis, ADR-0042 Nachtrag 2).
	warte func(sek int, fehler io.Writer) bool
	// warteZiel wartet sek Sekunden mit dem Countdown über dem schon gewählten Ziel (ADR-0042 Nachtrag 3); true heißt
	// abgebrochen. danach räumt die Anzeige weg und läuft erst nach der frischen Aufnahme. nil = wie bisher vor der
	// Aufnahme mit warte.
	warteZiel func(sek int, z sichtbar.Ziel, fehler io.Writer) (abgebrochen bool, danach func())
	// nachMinimieren wartet vor einer Aufnahme ohne Verzögerung, bis KWin das minimierte Editorfenster ausgeblendet
	// hat (Strg+N, ADR-0046 Nachtrag 4, Karte #448); nil = nicht warten. Mit Verzögerung deckt der Countdown die Zeit.
	nachMinimieren func()
	// klang spielt das Auslösegeräusch (ADR-0066); nil = still (Tests).
	klang func(fehler io.Writer)
	// wecke hält die Audioausgabe wach, bis die zurückgegebene Funktion läuft (ADR-0066 Nachtrag 4); nil: nie.
	wecke func(fehler io.Writer) func()
	// rollen startet die Fernsteuerung für die Scroll-Aufnahme (Portal, ADR-0073 Punkt 2); nil = nicht verfügbar.
	rollen func(ctx context.Context, fehler io.Writer) (scrollRoller, error)
	// kopie verfährt mit den Kopien, die das Desktop-Portal in den Bilderordner gelegt hat (ADR-0079 Nachtrag 1); nil =
	// nichts tun (Tests mit Attrappen-Quelle).
	kopie func(ks []capture.Kopie, wahl settings.Kopiewahl, fehler io.Writer) kopieAusgang
	// plakette zeigt die Höhe während der Scroll-Aufnahme außerhalb des Bereichs; selbst: der Nutzer rollt (Maus statt
	// Pfeil); nil = keine Plakette.
	plakette func(z sichtbar.Ziel, selbst bool) (scrollAnzeige, error)
}

// ohneKlang schaltet das Auslösegeräusch ab (Probe-Build, klang_probe.go).
var ohneKlang = false

func echteAnschluesse() anschluesse {
	return anschluesse{
		quelle:  capture.Oeffne,
		erkenne: capture.Erkenne,
		melde:   meldeOhneTerminal,
		kopie:   echterKopieAnbieter().biete,
		klang: func(fehler io.Writer) {
			if ohneKlang { // Probe-Build: der virtuelle KWin teilt sich den Ton mit der echten Sitzung
				diagnose(fehler, "Auslösegeräusch: im Probe-Build still")
				return
			}
			p, err := sound.Spiele() // kehrt sofort zurück, das Programm läuft abgelöst (ADR-0066 Punkt 3)
			diagnose(fehler, "Auslösegeräusch: %q %v", p, err)
		},
		wecke: func(fehler io.Writer) func() {
			if ohneKlang {
				return func() {}
			}
			stopp, p := sound.Wecke() // stiller Strom bis stopp, höchstens sound.WeckDauer (ADR-0066 Nachtrag 4)
			diagnose(fehler, "Audioausgabe wecken: %q", p)
			return stopp
		},
		monitore: ui.Monitore,
		overlay:  ui.OverlayMit,
		ablegen: func(d *document.Dokument, h library.Herkunft) (string, library.Stand, error) {
			orte, err := bibliotheksOrte()
			if err != nil {
				return "", library.Stand{}, err
			}
			sichtbar, err := render.Bild(d)
			if err != nil {
				return "", library.Stand{}, err
			}
			e, err := library.Neu(orte).AblegenMit(d, sichtbar, fileformat.Metadaten{}, h)
			if e.Pfad == "" {
				return "", library.Stand{}, err
			}
			// Index oder Vorschau gescheitert: Die Datei liegt trotzdem in der Ablage, das ist der Erfolg. Den Stand
			// sofort merken (F-110, Verify W-5); unlesbar bleibt der Nullwert, dann weicht Speichern auf eine neue
			// Aufnahme aus.
			pfad := filepath.Join(orte.Ablage, filepath.FromSlash(e.Pfad))
			stand, _ := library.StandVon(pfad)
			// Eine liegen gebliebene temporäre Kopie (F-274, Z-4) ist kein Fehler der Aufnahme, aber der Aufrufer
			// meldet sie: Zusammen mit dem Pfad kommt nur ErrTempRest zurück (alle anderen Folgefehler bleiben still).
			if errors.Is(err, library.ErrTempRest) {
				return pfad, stand, err
			}
			return pfad, stand, nil
		},
		pruefeAblage: func() error {
			_, err := bibliotheksOrte()
			return err
		},
		letzterPfad: selection.LetzterPfad(os.Getenv),
		aufraeumen: func(e library.Einstellung, jetzt time.Time) (library.AufraeumErgebnis, error) {
			orte, err := bibliotheksOrte()
			if err != nil {
				return library.AufraeumErgebnis{}, err
			}
			return library.Neu(orte).Aufraeumen(jetzt, e)
		},
		tagesmarke: library.TagesmarkePfad(os.Getenv),
		editor:     oeffneImEditor,
		bearbeiten: bearbeiteNeu,
		schutz:     probeGuard,
		warte:      countdown,
		warteZiel:  sichtbarWarten,
		rollen:     standardRollen,
		plakette:   scrollPlakette,
	}
}

// countdownZeige baut die sichtbare Anzeige auf; Tests tauschen sie.
var countdownZeige = func(z sichtbar.Ziel, sek int, opt sichtbar.Optionen) (laeufer, error) {
	a, err := sichtbar.Zeige(z, sek, opt)
	if err != nil {
		return nil, err
	}
	return a, nil
}

// laeufer ist die laufende Anzeige (sichtbar.Anzeige).
type laeufer interface {
	Laufe(sek int) bool
	Close()
}

// sichtbarWarten zählt über dem Ziel herunter (ADR-0042 Nachtrag 3 Punkt 2); geht das nicht, über die
// Benachrichtigung wie bisher (Punkt 5).
func sichtbarWarten(sek int, z sichtbar.Ziel, fehler io.Writer) (bool, func()) {
	opt := sichtbar.Optionen{
		Reduziert: sichtbar.BewegungReduziert(os.Getenv),
		Diagnose:  func(format string, a ...any) { diagnose(fehler, format, a...) },
	}
	a, err := countdownZeige(z, sek, opt)
	if err != nil {
		diagnose(fehler, "Countdown über dem Ziel nicht möglich, zähle über die Benachrichtigung: %v", err)
		return countdown(sek, fehler), func() {}
	}
	return a.Laufe(sek), a.Close
}

// hatZiel: Das Ziel der Aufnahme steht vor dem Warten fest (ADR-0042 Nachtrag 3 Punkt 1) — Bereich, gemerkter
// Bereich, benannter Monitor oder Monitor per Klick; nicht bei Fenster, allen Monitoren und dem Monitor am Zeiger.
func hatZiel(t Auftrag) bool {
	switch t.Modus {
	case ModusBereich, ModusWiederholen, ModusScroll:
		return true
	case ModusBildschirm:
		return t.Ziel.Name != "" || (t.Ziel.Wahl != settings.WahlZeiger && t.Ziel.Wahl != settings.WahlAlle)
	}
	return false
}

// Ausfuehren ist die echte Ausführung.
func (an anschluesse) Ausfuehren(t Auftrag, aus, fehler io.Writer) int {
	if an.schutz != nil {
		if err := an.schutz(); err != nil {
			fmt.Fprintln(fehler, "schnapp (Probe-Build):", err)
			return exitFehler
		}
	}
	if t.Modus == ModusOeffnen {
		if an.editor == nil {
			return exitFehler
		}
		// Die Erkennung läuft neben dem Editor, damit das Fenster sofort öffnet (ADR-0078 Nachtrag 1 Punkt 7); sie
		// endet spätestens mit ihm, danach schreibt sie nichts mehr nach fehler.
		ctx, abbruch := context.WithCancel(context.Background())
		erkannt := make(chan struct{})
		go func() { defer close(erkannt); an.schichtFuerEditor(ctx, t, fehler) }()
		err := an.editor(t.Datei, t.OhneGrenze, t.Kante)
		abbruch()
		<-erkannt
		if err != nil {
			diagnoseUrsache(fehler, err)
			if ungesichert(err) {
				// Geöffnet war die Datei; gescheitert ist das Speichern beim Schließen (F-302).
				return an.meldeText(t, fehler, fmt.Sprintf(i18n.T("The editor could not be opened or saved: %v"), nutzerFehler(err)))
			}
			// Auch über „Öffnen mit“ im Dateimanager, ohne Terminal (F-1686).
			return an.meldeText(t, fehler, fmt.Sprintf(i18n.T("Cannot open %s: %s"), t.Datei, nutzerFehler(err)))
		}
		return exitOK
	}
	if t.Ausgabe == "" && an.pruefeAblage != nil {
		// Vor allem anderen: Sonst liefen Countdown, Overlay oder Scroll-Aufnahme durch, und die Pixel gingen beim
		// Ablegen verloren (F-1748). Die Prüfung liest nur settings.ini und löst Symlinks auf, kostet also kaum Zeit.
		if err := an.pruefeAblage(); err != nil {
			diagnose(fehler, "Ablage vor der Aufnahme: %v", err)
			return an.meldeText(t, fehler, nutzerFehler(err))
		}
	}
	code, neu := an.aufnehmen(t, aus, fehler)
	if neu != nil && t.Editor && an.bearbeiten != nil {
		// Erst hier, nach der Rückkehr aus aufnehmen: Die Verbindung zu KWin ist zu, die Monitorbilder hängen an
		// keinem Aufruf mehr und können freigegeben werden; der Editor bekommt nur das Dokument (F-112). Die Aufnahme
		// liegt schon in der Bibliothek, der Pfad steht auf stdout: Was der Editor meldet, ist nur noch eine Warnung
		// (ADR-0020).
		start := time.Now()
		err := an.bearbeiten(*neu)
		diagnose(fehler, "Editor-Sitzung bis Fenster zu: %v", time.Since(start).Round(time.Millisecond))
		if err != nil {
			diagnoseUrsache(fehler, err)
			text := fmt.Sprintf(i18n.T("The editor could not be opened or saved: %v"), nutzerFehler(err))
			// Die Aufnahme liegt in der Bibliothek, ein Fensterfehler allein bleibt eine Warnung (Exit 0). Gingen aber
			// Änderungen verloren, ist es ein Fehler (ADR-0020 Nachtrag 7, F-302), und der geht auch als
			// Benachrichtigung hinaus (F-1686).
			if code == exitOK && ungesichert(err) {
				code = an.meldeText(t, fehler, text)
			} else {
				fmt.Fprintln(fehler, text)
			}
		}
	}
	return code
}

// abgelegt ist eine eben in der Bibliothek abgelegte Aufnahme, die der Editor danach öffnet (F-112).
type abgelegt struct {
	pfad  string             // absoluter Pfad der Datei
	d     *document.Dokument // das abgelegte Dokument; hält nur den gewählten Bereich, nicht die Monitorbilder
	stand library.Stand      // Stand der Datei unmittelbar nach dem Ablegen (F-110)
	kante document.Kante     // [capture] seam: Kantenform für ein einfaches Bild, das der Editor später öffnet (ADR-0036)
}

// aufnehmen nimmt auf und legt in der Bibliothek ab. Zurück kommen der Exit-Code und bei Erfolg die abgelegte
// Aufnahme. Alles, was die Aufnahme braucht (Verbindung zu KWin, Bilder aller Monitore), lebt nur bis zur Rückkehr.
func (an anschluesse) aufnehmen(t Auftrag, aus, fehler io.Writer) (int, *abgelegt) {
	// Vor Countdown und Bereichswahl: Was die Schicht nicht trägt, endet sofort (ADR-0078 Punkte 4 und 6).
	erkannt, code, ok := an.pruefeSchicht(t, fehler)
	if !ok {
		return code, nil
	}
	var aufraeumen []func() // Anzeige des Countdowns, nach der Aufnahme
	defer func() {
		for _, f := range aufraeumen {
			f()
		}
	}()
	// Die Audioausgabe schläft oft und braucht beim ersten Ton bis zu einer Sekunde (ADR-0066 Nachtrag 4): wecken()
	// startet einen stillen Strom beim Einfrieren vor dem Overlay und vor jedem Countdown neu (dann zählt die
	// Obergrenze sound.WeckDauer ab dem Countdown, nicht ab dem Einfrieren; F-1594, Nachtrag 5). Es läuft höchstens ein
	// Strom; er endet mit dem Aufruf, nach dem Geräusch.
	weckStopp := func() {}
	defer func() { weckStopp() }()
	wecken := func() {
		if !klingt(t, an) || an.wecke == nil {
			return
		}
		weckStopp()
		weckStopp = an.wecke(fehler)
	}
	// Ohne layer-shell gibt es weder Overlay noch Countdown über dem Ziel; gewählt wird dann im Dialog des Desktops
	// (ADR-0079 Punkte 2 und 5). Unbekannt (keine Erkennung) gilt als vorhanden.
	ohneEbenen := erkannt.Schicht != "" && !erkannt.Kann.Ebenen
	// Mit Ziel wird erst gewählt, dann gewartet, dann frisch aufgenommen (ADR-0042 Nachtrag 3 Punkt 1).
	nachWahl := t.Verzoegerung > 0 && an.warteZiel != nil && hatZiel(t) && !ohneEbenen
	vorher := t.Verzoegerung > 0 && !nachWahl
	if vorher && an.warte != nil {
		// vor der Verbindung zu KWin: das Bild entsteht erst nach dem Warten
		wecken()
		if an.warte(t.Verzoegerung, fehler) {
			return exitAbgebrochen, nil // wie Esc im Overlay: nichts abgelegt, kein Editor
		}
	}
	if !vorher && an.nachMinimieren != nil { // Strg+N: ohne Countdown davor muss das Fenster erst weg sein (Punkt 6)
		an.nachMinimieren()
	}
	// warteAufZiel zählt über dem Ziel herunter; die Anzeige verschwindet nach der Aufnahme (defer, vor dem Editor).
	warteAufZiel := func(z sichtbar.Ziel) bool {
		if !nachWahl {
			return false
		}
		wecken()
		abgebrochen, danach := an.warteZiel(t.Verzoegerung, z, fehler)
		aufraeumen = append(aufraeumen, danach)
		return abgebrochen
	}
	q, err := an.quelle(erkannt)
	if err != nil {
		return an.meldeFehler(t, fehler, err), nil
	}
	// Nach jeder Aufnahme über das Portal, auch nach Abbruch oder Fehler, vor dem Editor: die Kopie im Bilderordner
	// (ADR-0079 Nachtrag 1). Läuft nach q.Close; die Liste hängt nicht an der Verbindung.
	defer func() {
		if kq, ok := q.(capture.KopienQuelle); ok && an.kopie != nil {
			ks := kq.Kopien()
			// Ohne Frage liegt die Kopie still da; stderr liest etwa nach Strg+N niemand: dann zusätzlich als
			// Benachrichtigung, soweit es geht (Kritik 10.12. K-8 Punkt 2).
			if aus := an.kopie(ks, t.PortalKopie, fehler); (aus == kopieNichtGefragt || aus == kopieNichtGeloescht) && an.melde != nil {
				for _, k := range nochDa(ks) { // gelöschte nicht nennen (Verify 2 Abschluss S19 N2-1)
					an.melde(fmt.Sprintf(i18n.T("The desktop portal also saved a copy of the screenshot: %s"), k.Pfad))
				}
			}
		}
	}()
	defer q.Close()
	ctx := context.Background()
	opt := capture.Optionen{Mauszeiger: t.Mauszeiger} // [capture] cursor, --cursor (ADR-0043)
	// Karte #451: Bei der Echtprobe ist sonst nicht zu sehen, ob die Wahl bei KWin ankam (include-cursor).
	diagnose(fehler, "Mauszeiger mit aufnehmen (include-cursor): %v", opt.Mauszeiger)

	switch {
	case t.Modus == ModusFenster:
		b, err := q.Fenster(ctx, opt)
		if err != nil {
			return an.meldeFehler(t, fehler, err), nil
		}
		h := library.Herkunft{Bildschirm: b.Bildschirm, Fenster: b.Fenster, Programm: b.Programm}
		return an.speichere(b.Pixel, b.Pixel.Bounds(), h, t, aus, fehler)

	case t.Modus == ModusWiederholen:
		l, err := selection.LadeLetzten(an.letzterPfad)
		if err != nil {
			if errors.Is(err, selection.ErrKeinZustandsordner) {
				return an.meldeText(t, fehler, i18n.T("No state directory (HOME is not set), so there is no last area to repeat.")), nil
			}
			if errors.Is(err, selection.ErrKeinLetzter) && ohneEbenen {
				// Ohne Overlay wählt der Desktop den Bereich; einen letzten Bereich merkt Schnapp dabei nicht (Kritik
				// 10.12. Befund 9).
				return an.meldeText(t, fehler, i18n.T("Repeating an area needs Schnapp's own area selection, which this desktop does not offer.")), nil
			}
			if errors.Is(err, selection.ErrKeinLetzter) {
				return an.meldeText(t, fehler, i18n.T("No area to repeat yet. Select one with --region first.")), nil
			}
			return an.meldeFehler(t, fehler, err), nil
		}
		if warteAufZiel(sichtbar.Ziel{Monitor: l.Monitor, Bereich: l.Bereich}) {
			return exitAbgebrochen, nil
		}
		b, err := q.Bildschirm(ctx, l.Monitor, opt)
		if err != nil {
			return an.meldeFehler(t, fehler, err), nil
		}
		if b.Pixel.Bounds().Size() != l.Groesse || !l.SkalaPasst(b.Skala) {
			return an.meldeText(t, fehler, i18n.T("The monitor of the last area has changed. Select a new area with --region.")), nil
		}
		return an.speichere(b.Pixel, l.Bereich, library.Herkunft{Bildschirm: l.Monitor}, t, aus, fehler)

	case t.Modus == ModusBildschirm && t.Ziel.Name != "":
		if warteAufZiel(sichtbar.Ziel{Monitor: t.Ziel.Name}) {
			return exitAbgebrochen, nil
		}
		b, err := q.Bildschirm(ctx, t.Ziel.Name, opt)
		if err != nil {
			return an.meldeFehler(t, fehler, err), nil
		}
		an.merke(t.Ziel.Name, b.Pixel, b.Skala, b.Pixel.Bounds(), fehler)
		return an.speichere(b.Pixel, b.Pixel.Bounds(), library.Herkunft{Bildschirm: t.Ziel.Name}, t, aus, fehler)

	case t.Modus == ModusBildschirm && t.Ziel.Wahl == settings.WahlZeiger:
		b, err := q.AktiverBildschirm(ctx, opt)
		if err != nil {
			return an.meldeFehler(t, fehler, err), nil
		}
		return an.speichere(b.Pixel, b.Pixel.Bounds(), library.Herkunft{Bildschirm: b.Bildschirm}, t, aus, fehler)

	case t.Modus == ModusBildschirm && t.Ziel.Wahl == settings.WahlAlle:
		// Alle Monitore zusammengesetzt (CaptureWorkspace). Ohne Monitorname gibt es keinen „letzten Bereich“ zu merken.
		b, err := q.Alle(ctx, opt)
		if err != nil {
			return an.meldeFehler(t, fehler, err), nil
		}
		return an.speichere(b.Pixel, b.Pixel.Bounds(), library.Herkunft{}, t, aus, fehler) // alle Monitore: kein Name
	}

	// Ohne Overlay wählt der Nutzer im Dialog des Desktops (ADR-0079 Punkt 2); die Scroll-Aufnahme ist dort schon
	// vorher abgelehnt (OhneScroll).
	if aw, ok := q.(capture.Auswaehler); ok && ohneEbenen && t.Modus != ModusScroll {
		b, err := aw.Auswahl(ctx, opt)
		if err != nil {
			return an.meldeFehler(t, fehler, err), nil
		}
		return an.speichere(b.Pixel, b.Pixel.Bounds(), library.Herkunft{Bildschirm: b.Bildschirm}, t, aus, fehler)
	}
	// Overlay: --region (Bereich) oder --screen mit der Einstellung pick (Monitor per Klick).
	modus := selection.ModusBereich
	switch t.Modus {
	case ModusBildschirm:
		modus = selection.ModusMonitor
	}
	// Scroll-Aufnahme: der Weg zum Rollen vor der Bereichswahl (F-1619, ADR-0073 Nachtrag 8) — der Freigabedialog des
	// Portals kommt zuerst, der Zeiger steht danach beim Loslassen dort, von wo Bewege rechnet, und das Overlay kennt
	// den Weg schon (Hinweis „Maus nicht bewegen“ oder „selbst rollen“).
	var rs rollSitzung
	if t.Modus == ModusScroll {
		var code int
		var ok bool
		if rs, code, ok = an.starteRollen(ctx, t, fehler); !ok {
			return code, nil
		}
		defer rs.zu()                 // Esc in der Bereichswahl, Fehler: die Sitzung endet
		modus = selection.ModusScroll // Hinweis „Maus nicht bewegen“ (ADR-0073 Nachtrag 4)
		switch {
		case rs.selbst:
			modus = selection.ModusScrollSelbst // Hinweis „selbst rollen, langsam“ (ADR-0073 Punkt 3)
		case nachWahl:
			modus = selection.ModusScrollVerzoegert // Zeiger während des Countdowns auf die Seite (Nachtrag 8, A-3)
		}
	}
	monitore, err := an.monitore()
	if err != nil {
		return an.meldeText(t, fehler, fmt.Sprintf(i18n.T("Could not query the monitors: %v"), err)), nil
	}
	if len(monitore) == 0 {
		return an.meldeText(t, fehler, i18n.T("No monitors found.")), nil
	}
	// Erst alle Monitore aufnehmen, dann im eingefrorenen Bild wählen (knowledge/topics/kwin-screenshot.md).
	start := time.Now()
	bilder := make([]ui.MonitorBild, 0, len(monitore))
	pixel := make([]*image.NRGBA, 0, len(monitore))
	skalen := make([]float64, 0, len(monitore))
	for _, m := range monitore {
		b, err := q.Bildschirm(ctx, m.Name, opt)
		if err != nil {
			return an.meldeFehler(t, fehler, err), nil
		}
		bilder = append(bilder, ui.MonitorBild{Name: m.Name, Bild: b.Pixel})
		pixel = append(pixel, b.Pixel)
		skalen = append(skalen, b.Skala)
	}
	diagnose(fehler, "Aufnahme aller Monitore: %v", time.Since(start).Round(time.Millisecond))
	start = time.Now()
	// Schon beim Einfrieren wecken, damit das Geräusch beim Loslassen sofort klingt (ADR-0066 Nachtrag 4).
	wecken()
	// Ohne Countdown spielt das Auslösegeräusch, sobald die Auswahl feststeht (Maustaste losgelassen), nicht erst nach
	// dem Schließen der Overlay-Fenster (ADR-0066 Nachtrag 3). Nur zu einer gültigen Auswahl (F-1563): eine verworfene
	// klickt nicht. Mit Countdown klingt es zur eigentlichen Aufnahme danach.
	var beiErgebnis func(ui.OverlayErgebnis)
	// Scroll-Aufnahme: der Ton klingt erst am Ende (ADR-0073 Punkt 7).
	if klingt(t, an) && !nachWahl && t.Modus != ModusScroll {
		beiErgebnis = func(e ui.OverlayErgebnis) {
			if !auswahlGueltig(e, pixel) {
				return
			}
			an.klang(fehler)
			t.Klang = false // speichere spielt es nicht noch einmal
		}
	}
	e, err := an.overlay(bilder, modus, beiErgebnis)
	diagnose(fehler, "Overlay bis Ergebnis und Fenster zu: %v", time.Since(start).Round(time.Millisecond))
	if errors.Is(err, ui.ErrAbgebrochen) {
		return exitAbgebrochen, nil
	}
	if err != nil {
		return an.meldeFehler(t, fehler, err), nil
	}
	if !auswahlGueltig(e, pixel) {
		return an.meldeText(t, fehler, i18n.T("The selection is outside the captured image.")), nil
	}
	name, bild, skala := monitore[e.Monitor].Name, pixel[e.Monitor], skalen[e.Monitor]
	if nachWahl {
		// Das eingefrorene Bild diente nur der Wahl; nach dem Countdown wird der Monitor frisch aufgenommen
		// (ADR-0042 Nachtrag 3 Punkt 1). Die übrigen Monitorbilder hält während des Wartens nichts mehr fest.
		groesse := bild.Bounds().Size()
		bilder, pixel, bild = nil, nil, nil
		if warteAufZiel(sichtbar.Ziel{Monitor: name, Bereich: e.Bereich}) {
			return exitAbgebrochen, nil
		}
		if v, ok := q.(interface{ Vergiss() }); ok { // Portal: kein gemerktes Bild nach dem Countdown (Kritik 10.12. Befund 6)
			v.Vergiss()
		}
		b, err := q.Bildschirm(ctx, name, opt)
		if err != nil {
			return an.meldeFehler(t, fehler, err), nil
		}
		if b.Pixel.Bounds().Size() != groesse || !(selection.Letzter{Skala: skala}).SkalaPasst(b.Skala) {
			return an.meldeText(t, fehler, i18n.T("The monitor changed during the countdown. Nothing was captured.")), nil
		}
		bild, skala = b.Pixel, b.Skala
		// Während des Countdowns kann der Nutzer die Maus bewegt haben: Der Loslass-Punkt gilt nicht mehr als Ort des
		// Zeigers; gerollt wird, wo er steht (F-1619).
		e.ZeigerBekannt = false
	}
	an.merke(name, bild, skala, e.Bereich, fehler)
	if t.Modus == ModusScroll {
		groesse := bild.Bounds().Size()
		bilder, pixel, bild = nil, nil, nil // die eingefrorenen Monitorbilder braucht der Lauf nicht mehr
		return an.scrolle(ctx, q, name, groesse, skala, e, t, rs, aus, fehler)
	}
	return an.speichere(bild, e.Bereich, library.Herkunft{Bildschirm: name}, t, aus, fehler)
}

// speichere legt den Bereich als neue Aufnahme in der Bibliothek ab und schreibt den Pfad nach aus. Das Original
// der Arbeitsdatei ist nur der gewählte Bereich, nicht der ganze Monitor: Was der Nutzer nicht gewählt hat, gehört
// nicht in die Datei (Kernprinzip 3). Den Editor öffnet nicht speichere, sondern Ausfuehren nach der Rückkehr (F-112);
// zurück kommt die abgelegte Aufnahme. document.Neu kopiert den Bereich: Das Dokument hält das Monitorbild nicht fest.
// h ist die Herkunft für den Dateinamen (ADR-0016 Nachtrag 18); mit --output gilt kein Muster, h bleibt ungenutzt.
func (an anschluesse) speichere(b *image.NRGBA, bereich image.Rectangle, h library.Herkunft, t Auftrag, aus, fehler io.Writer) (int, *abgelegt) {
	// Die Messung endet mit dem Ablegen; die Editor-Sitzung misst eine eigene Zeile (sonst stand die ganze
	// Bearbeitungszeit unter „Speichern“, Echtlauf #86).
	start := time.Now()
	if klingt(t, an) { // Auslösegeräusch, sobald Bild und Bereich feststehen (ADR-0066 Punkt 2)
		an.klang(fehler)
	}
	d, err := document.Neu(b.SubImage(bereich))
	if err != nil {
		return an.meldeFehler(t, fehler, err), nil
	}
	// Form der Stauch-Kante aus [capture] seam (ADR-0023 Nachtrag 6): Sie steht mit in der abgelegten Datei. Ein frisches
	// Dokument hat keinen Verlauf; ein Fehler hieße eine ungültige Form, dann bleibt die Voreinstellung.
	if err := d.VorgabeKante(t.Kante); err != nil {
		diagnose(fehler, "Kantenform %v nicht gesetzt: %v", t.Kante, err)
	}
	// Autor und Copyright aus [general] author/copyright (ADR-0077 Punkt 3), ohne Verlaufsschritt; ungültige Werte hat
	// schon das Lesen der Einstellungen verworfen.
	if err := d.LadeEigenschaften(t.Eigenschaften); err != nil {
		diagnose(fehler, "Eigenschaften nicht gesetzt: %v", err)
	}
	if t.Ausgabe != "" {
		// --output (ADR-0030 Punkt 2): statt in die Bibliothek an den angegebenen Ort; kein Editor, kein Aufräumen.
		abs, err := schreibeBild(d, t.Ausgabe, true, false)
		diagnose(fehler, "Schreiben nach --output: %v", time.Since(start).Round(time.Millisecond))
		if err != nil {
			diagnose(fehler, "Ursache: %v", err)
			meldeSchreibFehler(fehler, t.Ausgabe, err)
			if errors.Is(err, errNachSchreiben) {
				gibPfadAus(aus, fehler, t.JSON, ergebnis{Path: abs, Width: d.Groesse().X, Height: d.Groesse().Y}) // die Datei liegt vor (F-441)
			}
			return exitFehler, nil
		}
		gibPfadAus(aus, fehler, t.JSON, ergebnis{Path: abs, Width: d.Groesse().X, Height: d.Groesse().Y}) // Exit 0 auch ohne Zeile, wie unten (F-180)
		return exitOK, nil
	}
	pfad, stand, err := an.ablegen(d, h)
	diagnose(fehler, "Ablegen in der Bibliothek: %v", time.Since(start).Round(time.Millisecond))
	if err != nil && !(pfad != "" && errors.Is(err, library.ErrTempRest)) {
		// Ohne Pfad und ohne Paketpräfix wie beim Editor (F-117, F-303, F-305): Der Nutzer sieht den übersetzten
		// Grund, die rohe Ursache nur mit SCHNAPP_DEBUG. Library.Ablegen liefert ErrTempRest nie ohne Pfad; ein
		// eigener Zweig dafür war toter Code (F-306) und entfällt, ein solcher Fall läuft hier über den
		// allgemeinen Text.
		diagnose(fehler, "Ursache des Ablegens: %v", err)
		return an.meldeText(t, fehler, fmt.Sprintf(i18n.T("Could not save the screenshot: %v"), speicherFehler(err).Error())), nil
	}
	if err != nil {
		// Abgelegt, aber eine temporäre Kopie blieb liegen (F-274, Z-4): Sie zeigt nach einem späteren Schwärzen noch
		// den alten Stand. Warnen, der Weg geht weiter. Der Text trägt weder Pfad noch Paketpräfix noch rohe Ursache
		// (F-303, wie F-117 beim Editor); die Ursache steht nur mit SCHNAPP_DEBUG im Debug-Log.
		diagnose(fehler, "Ursache der temporären Kopie: %v", err)
		fmt.Fprintln(fehler, i18n.T("Warning: a temporary copy of the screenshot could not be removed and may still show it after you redact it later."))
	}
	// Die Aufnahme liegt in der Bibliothek; geht nur die Pfadzeile verloren, meldet gibPfadAus das (F-162). Nicht
	// verschlucken: Skripte verlassen sich auf sie. Der Exit-Code bleibt 0 (F-180): Die Aufnahme liegt vor, und der
	// Editor öffnet trotzdem; ein Fehler-Code ließe ein Skript die Aufnahme wiederholen. Ist stdout eine geschlossene
	// Pipe, beendet SIGPIPE das Programm wie jedes Go-Programm schon beim Schreiben (Go-Standard, bewusst so gelassen):
	// Wer die Ausgabe nicht mehr liest, will auch keinen Editor. Mit --json steht dieselbe Angabe als JSON-Zeile da
	// (ADR-0030 Punkt 1).
	gibPfadAus(aus, fehler, t.JSON, ergebnis{Path: pfad, Width: d.Groesse().X, Height: d.Groesse().Y})
	an.raeumeAuf(t.Aufraeumen, time.Now(), fehler)
	return exitOK, &abgelegt{pfad: pfad, d: d, stand: stand, kante: t.Kante}
}

// raeumeAuf räumt nach dem Speichern die Bibliothek auf, höchstens einmal am Tag (ADR-0016 Nachtrag 2). Die Aufnahme
// ist dann schon gespeichert: Was hier scheitert, ist nur eine Warnung und ändert den Exit-Code nicht. Auf stdout
// steht weiter nur der Pfad.
func (an anschluesse) raeumeAuf(e library.Einstellung, jetzt time.Time, fehler io.Writer) {
	if !e.An || an.aufraeumen == nil {
		return
	}
	heute, err := library.BeanspruchenHeute(an.tagesmarke, jetzt)
	switch {
	case errors.Is(err, library.ErrKeinZustandsordner):
		fmt.Fprintln(fehler, i18n.T("Automatic cleanup of the library skipped: no state directory (HOME is not set)."))
		return
	case err != nil:
		fmt.Fprintf(fehler, i18n.T("Automatic cleanup of the library skipped: %v")+"\n", err)
		return
	case !heute:
		return
	}
	erg, err := an.aufraeumen(e, jetzt)
	if err != nil {
		fmt.Fprintf(fehler, i18n.T("Automatic cleanup of the library failed: %v")+"\n", err)
	}
	if n := len(erg.Uebersprungen); n > 0 {
		fmt.Fprintf(fehler, i18n.N("Automatic cleanup could not move %d screenshot to the trash.",
			"Automatic cleanup could not move %d screenshots to the trash.", n)+"\n", n)
	}
	for _, u := range erg.Uebersprungen {
		diagnose(fehler, "Aufräumen übersprungen: %s: %v", u.Pfad, u.Grund)
	}
	diagnose(fehler, "Aufräumen: %d in den Papierkorb", len(erg.Verschoben))
}

// merke speichert den Bereich für --repeat. Scheitert das, ist die Aufnahme trotzdem gelungen: nur eine Warnung.
func (an anschluesse) merke(monitor string, b *image.NRGBA, skala float64, bereich image.Rectangle, fehler io.Writer) {
	l := selection.Letzter{Monitor: monitor, Groesse: b.Bounds().Size(), Skala: skala, Bereich: bereich}
	err := selection.SpeichereLetzten(an.letzterPfad, l)
	switch {
	case errors.Is(err, selection.ErrKeinZustandsordner):
		// Fehlertexte des Pakets sind nicht übersetzt; den bekannten Fall übersetzt hier (F-100).
		fmt.Fprintln(fehler, i18n.T("Could not remember the area for --repeat: no state directory (HOME is not set)."))
	case err != nil:
		fmt.Fprintf(fehler, i18n.T("Could not remember the area for --repeat: %v")+"\n", err)
	}
}

// diagnose schreibt nur mit gesetztem SCHNAPP_DEBUG (Fehlersuche bei echten Läufen).
func diagnose(fehler io.Writer, format string, args ...any) {
	if os.Getenv("SCHNAPP_DEBUG") != "" {
		fmt.Fprintf(fehler, "[schnapp] "+format+"\n", args...)
	}
}

// diagnoseUrsache schreibt mit gesetztem SCHNAPP_DEBUG die ursprüngliche Ursache eines übersetzten Speicherfehlers
// (F-129). Sie kann Pfade enthalten und steht deshalb nie in der normalen Ausgabe.
func diagnoseUrsache(fehler io.Writer, err error) {
	if u := ursacheSpeicherfehler(err); u != "" {
		diagnose(fehler, "Ursache des Speicherfehlers: %s", u)
	}
}

// meldeFehler schreibt einen Aufnahmefehler und liefert den Exit-Code. Ein Abbruch durch den Nutzer ist kein Fehler.
// Wie meldeSchicht zusätzlich als Benachrichtigung, wenn niemand stderr liest (Tastenkürzel, Desktop-Aktion): Die
// Fehler der Schichten nennen die Abhilfe, etwa die Freigabe im Portal (Kritik Abschluss S19 K-1, F-1673).
// Agenten-Aufrufe (--json, --output) lesen ihr Ergebnis selbst.
func (an anschluesse) meldeFehler(t Auftrag, fehler io.Writer, err error) int {
	if errors.Is(err, capture.ErrAbgebrochen) {
		return exitAbgebrochen
	}
	return an.meldeText(t, fehler, err.Error())
}

// meldeText schreibt eine Fehlermeldung nach fehler und zeigt sie wie meldeFehler auch als Benachrichtigung, wenn
// niemand stderr liest; liefert exitFehler. Für jeden Ausgang mit Exit ≠ 0, der keinen error mitbringt (F-1686).
// Warnungen bei Exit 0 laufen nicht hierüber (F-1693).
func (an anschluesse) meldeText(t Auftrag, fehler io.Writer, text string) int {
	fmt.Fprintln(fehler, text)
	if an.melde != nil && !t.JSON && t.Ausgabe == "" {
		an.melde(text)
	}
	return exitFehler
}

// klingt sagt, ob diese Aufnahme das Auslösegeräusch spielt: eingeschaltet, in die Bibliothek (nicht --output) und mit
// Spieler (ADR-0066).
func klingt(t Auftrag, an anschluesse) bool {
	return t.Klang && t.Ausgabe == "" && an.klang != nil
}

// auswahlGueltig meldet, ob das Ergebnis des Overlays einen Bereich in einem der aufgenommenen Monitorbilder nennt.
func auswahlGueltig(e ui.OverlayErgebnis, pixel []*image.NRGBA) bool {
	return e.Monitor >= 0 && e.Monitor < len(pixel) && e.Bereich.In(pixel[e.Monitor].Bounds()) && !e.Bereich.Empty()
}

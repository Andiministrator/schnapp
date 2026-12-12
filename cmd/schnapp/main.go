// SPDX-License-Identifier: GPL-3.0-or-later

// Command schnapp ist das Screenshot- und Beschriftungswerkzeug (siehe README). Es wertet die Argumente aus, nimmt
// auf (Overlay für Bereich und Monitor, aufnehmen.go) und legt die Aufnahme in der Bibliothek ab.
//
// Bauen mit den Gio-Build-Tags novulkan und nox11, siehe CONTRIBUTING.md.
package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/Andiministrator/schnapp/internal/capture"
	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/library"
	"github.com/Andiministrator/schnapp/internal/po"
	"github.com/Andiministrator/schnapp/internal/portal"
	"github.com/Andiministrator/schnapp/internal/settings"
	"github.com/Andiministrator/schnapp/internal/ui"
	"github.com/Andiministrator/schnapp/internal/wlclip"
	"github.com/Andiministrator/schnapp/internal/wloutputs"
)

// version wird beim Bau gesetzt: go build -ldflags "-X main.version=0.1.0".
var version = "0.0.0-dev"

// versionsText ist die Version für --version; der Probe-Build (Tag probe, ui.ProbeBuild) hängt „+probe“ an, damit er
// nicht für ein ausgeliefertes Programm gehalten wird (F-179).
func versionsText() string {
	if ui.ProbeBuild {
		return version + "+probe"
	}
	return version
}

// Exit-Codes.
const (
	exitOK     = 0
	exitFehler = 1 // Laufzeitfehler oder Modus noch nicht umgesetzt
	exitAufruf = 2 // Fehler in der Kommandozeile
	// exitAbgebrochen = 3 (aufnehmen.go): vom Nutzer abgebrochen
)

func main() {
	args, ausEditor := neueAufnahmeArgs(os.Args[1:], wlclip.SchliesseGeerbteAb)
	if code, ok := halter(args, os.Stderr, wlclip.HelferLauf); ok { // Bild oder Text (ADR-0024 Nachtrag 9)
		os.Exit(code)
	}
	starteSprache(settings.Lade)
	if code, ok := kopieHelferEinstieg(args, wlclip.SchliesseGeerbteAb, laufeKopieHelfer); ok {
		os.Exit(code)
	}
	ui.Version = versionsText() // „Über Schnapp“ im Menü Hilfe (ADR-0031)
	// Gio braucht die Hauptschleife auf dem Haupt-Goroutine, sobald das Overlay ein Fenster öffnet.
	ui.Starte(func() int {
		// MCP-Server und sein Bestätigungsdialog (ADR-0030 Nachtrag 2): nur genau so aufgerufen, ohne weitere
		// Argumente; der Dialog braucht die Gio-Hauptschleife, der Server die Monitorabfrage.
		switch {
		case len(args) == 1 && args[0] == mcpArgument:
			an := echteMcpAnschluesse(os.Stderr)
			mcpSprache = starteSprache(an.lade) // auch die Sprache aus dem echten Heim (ADR-0030 Nachtrag 4 Punkt 1)
			return laufeMcp(os.Stdin, os.Stdout, os.Stderr, an)
		case len(args) == 1 && args[0] == bestaetigenArgument:
			return laufeBestaetigung(os.Stdin, os.Stderr)
		}
		return laufe(args, os.Stdout, os.Stderr, ui.MonitoreMitSkala, settings.Lade,
			mitPause(echteAnschluesse(), ausEditor, time.Sleep).Ausfuehren)
	})
}

// neueAufnahmeArgs: Mit ui.NeueAufnahmeArgument (Strg+N im Editor, ADR-0046 Punkt 7) schließt der neue Prozess
// vor allem anderen die vom Editor ohne CLOEXEC geerbten Deskriptoren ab 3 (wie der Halter, F-189) und nimmt dann auf
// wie ohne Argumente; folgt genau ein --delay=… oder --scroll, nimmt er damit auf (ADR-0042 Nachtrag 2, ADR-0046
// Nachtrag 5, geprüft wie jede Befehlszeile). Jede andere Liste bleibt, wie sie ist.
func neueAufnahmeArgs(args []string, schliesse func(ab int) []int) (rest []string, ausEditor bool) {
	if len(args) == 0 || args[0] != ui.NeueAufnahmeArgument ||
		len(args) > 2 || len(args) == 2 && !strings.HasPrefix(args[1], "--delay=") && args[1] != "--scroll" {
		return args, false
	}
	zu := schliesse(3)
	if os.Getenv("SCHNAPP_DEBUG") != "" {
		fmt.Fprintf(os.Stderr, "[schnapp] Neue Aufnahme: %d geerbte Deskriptoren ohne CLOEXEC geschlossen: %v\n", len(zu), zu)
	}
	return args[1:], true
}

// minimierPause: So lange wartet eine Aufnahme aus Strg+N ohne Verzögerung, bevor sie KWin um die Bilder bittet. Das
// Editorfenster hat sich davor minimiert; mit Animation (Plasma: „Squash“, „Magic Lamp“, je rund 250 ms bei normaler
// Geschwindigkeit) stand es sonst halb durchsichtig in der Aufnahme (Echtprobe Andi 05.12., Karte #448). Eine
// Rückmeldung „ausgeblendet“ gibt es unter Wayland nicht (ADR-0046 Nachtrag 4).
const minimierPause = 600 * time.Millisecond

// mitPause setzt an.nachMinimieren für eine Aufnahme aus Strg+N (ausEditor): schlaf(minimierPause). Sonst bleibt es nil,
// dann wartet keine Aufnahme (Kritik #448 K-4: die Verdrahtung in main war ungetestet).
func mitPause(an anschluesse, ausEditor bool, schlaf func(time.Duration)) anschluesse {
	if ausEditor {
		an.nachMinimieren = func() { schlaf(minimierPause) }
		// Aus dem Editor gestartet: stderr liest niemand, das Editorfenster ist minimiert. Eine fehlende Schicht
		// meldet deshalb immer eine Benachrichtigung (Kritik Abschluss S18 K-1).
		if an.melde != nil {
			an.melde = func(text string) { zeigeMeldung(text) }
		}
	}
	return an
}

// starteSprache setzt die Sprache der Oberfläche: aus [general] language, sonst aus der Umgebung (ADR-0014 Nachtrag
// 2). Die Warnungen über die Einstellungsdatei gibt erst laufe aus (übersetzt, nur bei Aufnahmen); hier zählt nur die
// Sprache. Scheitert das Laden der Sprache, bleibt Englisch aktiv; das Programm läuft trotzdem (i18n.Starte). lade
// kommt von außen, damit der Test ohne echte Datei auskommt (KB-11).
func starteSprache(lade Ladefunktion) string {
	einst, _ := lade()
	s, _ := i18n.Starte(po.Dateien, einst.Sprache)
	return s
}

// halter führt den Halter der Zwischenablage aus (ADR-0024), wenn args genau ein Helfer-Argument ist (Bild oder Text,
// ADR-0024 Nachtrag 9): vom Editor
// gestartet, ohne Gio, ohne Einstellungen, ohne Sprache. ok ist false bei jedem anderen Aufruf. Der Probe-Build läuft
// nur im virtuellen KWin (F-229); lauf kommt von außen, damit der Test den Schutz ohne echte Zwischenablage prüft
// (F-244).
func halter(args []string, fehler io.Writer, lauf func(argument string) int) (code int, ok bool) {
	if len(args) != 1 {
		return 0, false
	}
	if _, ist := wlclip.ArtVon(args[0]); !ist {
		return 0, false
	}
	if err := probeGuard(); err != nil {
		fmt.Fprintln(fehler, "schnapp (Probe-Build):", err)
		return exitFehler, true
	}
	return lauf(args[0]), true
}

// Ladefunktion lädt die Einstellungen und liefert die Warnungen dazu (settings.Lade); sie kommt von außen, damit
// der Test ohne echte Datei auskommt.
type Ladefunktion func() (settings.Einstellungen, []string)

// laufe führt einen Aufruf aus und liefert den Exit-Code. Die Monitorabfrage und das Laden der Einstellungen kommen
// von außen, damit der Test ohne Wayland und ohne echte Datei auskommt. --version, --help, --list-screens und
// --export warnen nicht über die Einstellungsdatei (main liest aus ihr vorher nur die Sprache); nur die Aufnahme-Modi
// laden sie hier, geben jede Warnung als eine Zeile auf fehler aus und machen weiter (ADR-0018).
func laufe(args []string, aus, fehler io.Writer, monitore func() ([]ui.Monitor, error), lade Ladefunktion, ausfuehren Ausfuehrung) int {
	a, err := Auswerten(args)
	if err != nil {
		fmt.Fprintln(fehler, err)
		fmt.Fprintln(fehler, i18n.T("Try --help for the available options."))
		return exitAufruf
	}
	switch a.Modus {
	case ModusHilfe:
		fmt.Fprint(aus, hilfe())
		return exitOK
	case ModusVersion:
		if a.JSON {
			return gibJSONAus(aus, fehler, struct {
				Version string `json:"version"`
			}{versionsText()})
		}
		fmt.Fprintf(aus, i18n.T("Schnapp %s")+"\n", versionsText())
		return exitOK
	case ModusMonitorliste:
		return gibMonitoreAus(aus, fehler, monitore, a.JSON)
	case ModusExport:
		return exportiere(a, aus, fehler)
	case ModusBeschriften:
		einst, _ := lade() // nur [capture] seam für ein einfaches Bild; Warnungen wie bei --export nicht
		return beschrifte(a, aus, fehler, einst.Kante)
	}
	einst, warnungen := lade()
	for _, w := range warnungen {
		fmt.Fprintln(fehler, w)
	}
	return ausfuehren(plane(a, einst), aus, fehler)
}

// Auftrag ist der Aufruf samt aufgelöstem Bildschirmziel: das, was ein Aufnahme-Modus später ausführt.
type Auftrag struct {
	Modus Modus
	// Ziel gilt nur bei ModusBildschirm: Name != "" ist ein bestimmter Monitor (--screen=NAME), sonst entscheidet
	// Wahl (Einstellung [capture] screen).
	Ziel Bildschirmziel
	// Aufraeumen ist [library] cleanup/cleanup-days; es läuft nach dem Speichern, höchstens einmal am Tag
	// (ADR-0016 Nachtrag 2).
	Aufraeumen library.Einstellung
	// Editor: nach der Aufnahme den Editor öffnen ([capture] open-editor, außer --no-editor; ADR-0020).
	Editor bool
	// Datei: bei ModusOeffnen die zu öffnende Datei.
	Datei string
	// OhneGrenze: bei ModusOeffnen das Rechenbudget nicht prüfen (--ignore-limit, ADR-0017 Nachtrag 6).
	OhneGrenze bool
	// Ausgabe: --output=DATEI, die Aufnahme dorthin statt in die Bibliothek, ohne Editor (ADR-0030 Punkt 2).
	Ausgabe string
	// JSON: --json, das Ergebnis als eine Zeile JSON (ADR-0030 Punkt 1).
	JSON bool
	// Kante: [capture] seam, die Form der Stauch-Kante für neue Dokumente — die Aufnahme und ein einfaches PNG/JPEG,
	// das ModusOeffnen öffnet (ADR-0023 Nachtrag 6). Eine Arbeitsdatei behält ihre eigene.
	Kante document.Kante
	// Verzoegerung: Sekunden vor der Aufnahme, --delay=SEK vor [capture] delay (ADR-0042).
	Verzoegerung int
	// Mauszeiger: den Mauszeiger mit aufnehmen, --cursor/--no-cursor vor [capture] cursor (ADR-0043).
	Mauszeiger bool
	// Klang: Auslösegeräusch nach [capture] sound, nur bei Aufnahmen in die Bibliothek (nicht --output, ADR-0066).
	Klang bool
	// SelbstRollen: Scroll-Aufnahme, bei der der Nutzer selbst rollt ([capture] scroll-input = manual, ADR-0073 Punkt 3).
	SelbstRollen bool
	// Schicht: [capture] backend, die gewünschte Aufnahmeschicht (ADR-0078 Punkt 3).
	Schicht capture.Schicht
	// Eigenschaften: Vorgaben für Autor und Copyright einer neuen Aufnahme aus [general] author/copyright (ADR-0077
	// Punkt 3); eine geöffnete Datei behält ihre eigenen.
	Eigenschaften document.Eigenschaften
	// PortalKopie: [capture] portal-copy, was mit der Kopie des Desktop-Portals geschieht (ADR-0079 Nachtrag 1).
	PortalKopie settings.Kopiewahl
}

// Bildschirmziel sagt, welcher Monitor aufgenommen wird.
type Bildschirmziel struct {
	Name string                  // --screen=NAME; leer = laut Einstellung
	Wahl settings.Bildschirmwahl // nur bei leerem Namen maßgeblich
}

// plane löst den Aufruf mit den Einstellungen auf. Vorrang: Kommandozeile vor Datei vor Voreinstellung
// (ADR-0018): --screen=NAME ignoriert [capture] screen, --screen ohne Wert folgt ihr.
func plane(a Aufruf, e settings.Einstellungen) Auftrag {
	t := Auftrag{Modus: a.Modus, Aufraeumen: e.Bibliothek,
		Editor: a.Modus.Aufnahme() && e.Editor && !a.OhneEditor && a.Ausgabe == "",
		Datei:  a.Datei, OhneGrenze: a.OhneGrenze, Ausgabe: a.Ausgabe, JSON: a.JSON, Kante: e.Kante, Schicht: capture.Schicht(e.Schicht),
		Eigenschaften: document.Eigenschaften{Autor: e.Autor, Copyright: e.Copyright}}
	if a.Modus.Aufnahme() {
		t.Verzoegerung = e.Verzoegerung
		if a.VerzoegerungGesetzt {
			t.Verzoegerung = a.Verzoegerung
		}
		t.Mauszeiger = e.Mauszeiger && a.Mauszeiger >= 0 || a.Mauszeiger > 0
		t.Klang = e.Klang && a.Ausgabe == ""
		t.SelbstRollen = a.Modus == ModusScroll && e.Rollen == settings.RollenManuell
		t.PortalKopie = e.PortalKopie
	}
	if a.Modus == ModusBildschirm {
		if a.Bildschirm != "" {
			t.Ziel = Bildschirmziel{Name: a.Bildschirm}
		} else {
			t.Ziel = Bildschirmziel{Wahl: e.Bildschirm}
		}
	}
	return t
}

// hilfe liefert den Hilfetext.
func hilfe() string {
	return i18n.T("Usage: schnapp [option] [--json] [--output=FILE] | schnapp [--ignore-limit] [--export=TARGET [--json] | --annotate=LIST [--json]] FILE | schnapp mcp") + "\n\n" +
		i18n.T("Take a screenshot. Without an option, you select an area (--region).") + "\n\n" +
		"  --region       " + i18n.T("Select an area") + "\n" +
		"  --screen       " + i18n.T("Capture a monitor, as set in the settings (default: pick by click)") + "\n" +
		"  --screen=NAME  " + i18n.T("Capture the monitor NAME") + "\n" +
		"  --list-screens " + i18n.T("List the monitors") + "\n" +
		"  --window       " + i18n.T("Select a window") + "\n" +
		"  --repeat       " + i18n.T("Repeat the last area") + "\n" +
		"  --scroll       " + i18n.T("Select an area, then scroll its content and capture it as one long image") + "\n" +
		"  --no-editor    " + i18n.T("Do not open the editor after capturing") + "\n" +
		"  --delay=SEC    " + i18n.T("Wait SEC seconds before capturing (0 to 60), with a countdown notification") + "\n" +
		"  --cursor, --no-cursor " + i18n.T("Include the mouse pointer or not (default: as set in the settings, off)") + "\n" +
		"  --output=FILE  " + i18n.T("Write the screenshot to FILE (.png, .jpg, .svg, .pdf, .gif, .webp) instead of the library") + "\n" +
		"  --json         " + i18n.T("Print the result as one line of JSON") + "\n" +
		"  FILE           " + i18n.T("Open FILE in the editor") + "\n" +
		"  --export=TARGET FILE " + i18n.T("Export FILE to TARGET (.png, .jpg, .svg, .pdf, .gif, .webp) without a window") + "\n" +
		"  --annotate=LIST FILE " + i18n.T("Add annotations and redactions from LIST (JSON, - = standard input) to FILE and save as the editor does") + "\n" +
		"  --ignore-limit " + i18n.T("Open FILE even if it is too costly to render") + "\n" +
		"  mcp            " + i18n.T("Run as MCP server for AI agents (standard input and output only)") + "\n" +
		"  -V, --version  " + i18n.T("Show the version") + "\n" +
		"  -h, --help     " + i18n.T("Show this help") + "\n"
}

// gibMonitoreAus schreibt die Monitorliste nach aus, mit alsJSON als eine Zeile JSON (F-98, ADR-0030 Punkt 1).
func gibMonitoreAus(aus, fehler io.Writer, monitore func() ([]ui.Monitor, error), alsJSON bool) int {
	liste, err := monitore()
	if err != nil {
		fmt.Fprintf(fehler, i18n.T("Could not query the monitors: %v")+"\n", err)
		return exitFehler
	}
	if len(liste) == 0 {
		fmt.Fprintln(fehler, i18n.T("No monitors found."))
		return exitFehler
	}
	if alsJSON {
		return gibJSONAus(aus, fehler, bildschirmeJSON(liste))
	}
	fmt.Fprintf(aus, i18n.N("%d monitor found:", "%d monitors found:", len(liste))+"\n", len(liste))
	for _, m := range liste {
		// Nur die wirksame Skala aus xdg_output (F-668); die ganzzahlige Pufferskala (2 bei 1,6) führte in die
		// Irre (F-57). Unbekannt: ohne Skala.
		if p := wloutputs.Prozent(m.Bruch); p > 0 {
			fmt.Fprintf(aus, i18n.T("  %s: %d × %d pixels, scale %d %%")+"\n", m.Name, m.Breite, m.Hoehe, p)
			continue
		}
		fmt.Fprintf(aus, i18n.T("  %s: %d × %d pixels")+"\n", m.Name, m.Breite, m.Hoehe)
	}
	return exitOK
}

// bildschirmJSON ist ein Monitor in --list-screens --json und im MCP-Werkzeug list_screens; scale fehlt, wenn der
// Compositor die logische Größe nicht meldet (ADR-0017 Nachtrag 9).
type bildschirmJSON struct {
	Name   string  `json:"name"`
	Width  int     `json:"width"`
	Height int     `json:"height"`
	Scale  float64 `json:"scale,omitempty"`
}

type bildschirmListe struct {
	Screens []bildschirmJSON `json:"screens"`
}

func bildschirmeJSON(liste []ui.Monitor) bildschirmListe {
	j := bildschirmListe{Screens: []bildschirmJSON{}}
	for _, m := range liste {
		j.Screens = append(j.Screens, bildschirmJSON{m.Name, m.Breite, m.Hoehe, m.Bruch})
	}
	return j
}

// Wegwerfen im Flatpak (ADR-0016 Nachtrag 17). Beim Laden des Pakets gesetzt, nicht erst in main, damit ein Test die
// Verdrahtung sieht (Kritik S21 K-2).
func init() { library.PortalPapierkorb = portalPapierkorb }

// fristPapierkorb ist die Frist eines Rufs an das Papierkorb-Portal; library begrenzt dazu die Zeit eines ganzen Laufs.
const fristPapierkorb = 10 * time.Second

// inDenPapierkorb ist der Ruf an das Portal; Naht für Tests.
var inDenPapierkorb = portal.InDenPapierkorb

// portalPapierkorb legt die Datei hinter fd über das Papierkorb-Portal weg, mit einer Frist, damit ein hängendes
// Portal das Wegwerfen nicht festhält (ADR-0016 Nachtrag 17, F-1797).
func portalPapierkorb(fd int) error {
	ctx, abbrechen := context.WithTimeout(context.Background(), fristPapierkorb)
	defer abbrechen()
	return inDenPapierkorb(ctx, fd)
}

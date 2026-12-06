// SPDX-License-Identifier: GPL-3.0-or-later

package main

// Schnittstelle für Skripte und Agenten, Fassung 1 (ADR-0030): --json, --output=DATEI, --export=ZIEL DATEI.

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"unicode/utf8"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/export"
	"github.com/Andiministrator/schnapp/internal/fileformat"
	"github.com/Andiministrator/schnapp/internal/i18n"
)

// ergebnis ist die JSON-Zeile einer Aufnahme oder eines Exports (ADR-0030 Punkt 1). Die Schlüssel sind Oberfläche.
type ergebnis struct {
	Path   string `json:"path"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	// Scale ist die Ausgabeskala des Dokuments in Prozent, nur wenn sie nicht 100 ist (ADR-0059 Nachtrag 4): Dann sind
	// width/height eines gelieferten Bilds die Ansicht (Koordinaten für annotate), eine exportierte Datei aber kleiner
	// oder größer. Seit ADR-0059 Nachtrag 6 mit bis zu vier Nachkommastellen (66.65).
	Scale float64 `json:"scale,omitempty"`
	// Offset ist die Lage der Ansicht in einer exportierten Datei mit Bildeffekten, in Ansichtspixeln (ADR-0060
	// Punkt 6), EffectSize die Größe des Bilds mit Effekten vor der Skala. Beide stehen, sobald Rahmen oder Schatten
	// das Bild größer machen als die Ansicht, auch bei Versatz (0, 0) (V-1). Ein Punkt der Datei ist je Achse
	// x · effect_size[0] / width − offset[0], y · effect_size[1] / height − offset[1] (V-2).
	Offset     *[2]int `json:"offset,omitempty"`
	EffectSize *[2]int `json:"effect_size,omitempty"`
}

// exportErgebnis ist das Ergebnis eines Exports von d nach pfad: Größe der geschriebenen Datei, Skala und Versatz der
// Ansicht (ADR-0059 Nachtrag 4, ADR-0060 Punkt 6).
func exportErgebnis(pfad string, d *document.Dokument) ergebnis {
	a := d.AusgabeGroesse()
	e := ergebnis{Path: pfad, Width: a.X, Height: a.Y, Scale: skalaFeld(d)}
	if g := d.EffektGroesse(); g != d.Groesse() {
		v := d.EffektVersatz()
		e.Offset = &[2]int{v.X, v.Y}
		e.EffectSize = &[2]int{g.X, g.Y}
	}
	return e
}

// skalaFeld ist die Skala von d für das Feld scale in Prozent: 0 (weggelassen) bei 100 %, sonst mit höchstens vier
// Nachkommastellen (ADR-0059 Nachtrag 6 Punkt 4).
func skalaFeld(d *document.Dokument) float64 {
	p := d.Skala()
	if p.Eins() {
		return 0
	}
	v, _ := strconv.ParseFloat(p.Text(), 64) // Text hat genau die gespeicherten Stellen, ohne Rundungsrest
	return v
}

// gibJSONAus schreibt v als eine Zeile JSON nach aus. Scheitert das Schreiben, ist das ein Fehler: Ein Skript mit
// --json wertet nur diese Zeile aus.
func gibJSONAus(aus, fehler io.Writer, v any) int {
	b, err := json.Marshal(v)
	if err == nil {
		_, err = fmt.Fprintf(aus, "%s\n", b)
	}
	if err != nil {
		fmt.Fprintf(fehler, i18n.T("Could not write to standard output: %v")+"\n", err)
		return exitFehler
	}
	return exitOK
}

// gibPfadAus schreibt das Ergebnis einer Aufnahme oder eines Exports: den Pfad als Zeile, mit alsJSON die JSON-Zeile.
// Scheitert das Schreiben, meldet es fehler (die Datei liegt trotzdem vor, F-162) und liefert false. Ein Pfad, der kein
// gültiges UTF-8 ist, lässt sich in JSON nicht treu wiedergeben (json.Marshal setzte still U+FFFD ein): Mit alsJSON
// steht dann keine Zeile da, sondern eine Meldung auf fehler (KA-8). Ziele von --output und --export lehnt Auswerten
// schon vorher ab; übrig bleiben ein Bibliotheksordner oder ein Arbeitsordner mit solchem Namen.
func gibPfadAus(aus, fehler io.Writer, alsJSON bool, e ergebnis) bool {
	var err error
	pfad := e.Path
	if alsJSON && !utf8.ValidString(pfad) {
		fmt.Fprintln(fehler, i18n.T("The path is not valid UTF-8 and cannot be written as JSON."))
		return false
	}
	if alsJSON {
		var b []byte
		if b, err = json.Marshal(e); err == nil {
			_, err = fmt.Fprintf(aus, "%s\n", b)
		}
	} else {
		_, err = fmt.Fprintln(aus, pfad)
	}
	if err != nil {
		fmt.Fprintf(fehler, i18n.T("Could not write the path to standard output: %v")+"\n", err)
		return false
	}
	return true
}

// schreibeBild schreibt das sichtbare Bild von d nach pfad, Format nach der Endung (ADR-0030 Punkte 2 und 3), atomar
// (ADR-0025 Punkt 5). Liefert den absoluten Pfad. Das Bild wird zuerst vollständig im Speicher gerendert und kodiert;
// erst dann entsteht die temporäre Datei neben dem Ziel (KA-3): Ein Abbruch (etwa SIGTERM) während des langen
// Renderns hinterlässt so nichts, ein Signal während des kurzen Schreibens fängt mitSignalwache (F-396).
// privat (--output): eine neue Datei bekommt die Rechte 0600 (Bildschirminhalt, wie die Bibliothek; KA-4); sonst
// (--export) gilt die umask wie beim Export aus dem Editor (ADR-0025). Eine vorhandene Zieldatei behält ihre Rechte.
// ohneGrenze (--export --ignore-limit) hebt die Grenze der Lupenpixel im SVG auf (ADR-0033 Nachtrag 5).
func schreibeBild(d *document.Dokument, pfad string, privat, ohneGrenze bool) (string, error) {
	f, ok := export.AusEndung(pfad)
	if !ok {
		// Auswerten prüft die Endung schon; hier nur gegen einen Aufruf von anderer Stelle.
		return "", fmt.Errorf("schnapp: unbekannte Endung %q", filepath.Ext(pfad))
	}
	abs, err := filepath.Abs(pfad)
	if err != nil {
		return "", err
	}
	schreibe := export.Schreibe
	if ohneGrenze {
		schreibe = export.SchreibeOhneGrenze
	}
	var inhalt bytes.Buffer
	if err := schreibe(d, f, &inhalt); err != nil {
		return "", err
	}
	return abs, schreibeInhalt(abs, inhalt.Bytes(), privat, nil)
}

// schreibFehler übersetzt einen Fehler beim Schreiben der Ausgabe für die Meldung. Was keine bekannte Ursache hat,
// erscheint als allgemeine übersetzte Meldung; die Ursache selbst (deutsche Paketfehler, womöglich mit Pfaden) zeigt
// nur SCHNAPP_DEBUG, das schreiben die Aufrufer über diagnose (KA-8).
func schreibFehler(err error) string {
	switch {
	case errors.Is(err, export.ErrZielBeschaedigt):
		return i18n.T("Writing failed and the old content could not be restored; the target file is incomplete.")
	case errors.Is(err, fileformat.ErrLupenZuGross):
		return i18n.T("The magnifiers would embed too many pixels in the SVG. Export as PNG or JPG, or use --ignore-limit.")
	case errors.Is(err, export.ErrWebPZuGross): // F-1560: die Grenze aus ADR-0068 Nachtrag 3 beim Namen nennen
		return fmt.Sprintf(i18n.T("The image is too large for WebP (at most %d pixels per side and %d megapixels, lossless %d megapixels). Make it smaller or choose another format."), export.MaxWebPSeite, export.MaxWebPPixel/1000000, export.MaxWebPPixelVerlustfrei/1000000)
	case errors.Is(err, fs.ErrPermission):
		return i18n.T("No permission to write there.")
	case errors.Is(err, fs.ErrNotExist):
		return i18n.T("The folder does not exist.")
	}
	return i18n.T("The file could not be written.")
}

// errZielIstQuelle: --export=ZIEL DATEI mit ZIEL = DATEI (auch über einen Link) überschriebe die Arbeitsdatei mit dem
// flachen Bild (KA-2).
var errZielIstQuelle = errors.New("schnapp: Exportziel ist die Datei selbst")

// pruefeZielNichtQuelle lehnt ein Exportziel ab, das dieselbe Datei ist wie die Quelle — gleich ob über denselben
// Namen, einen symbolischen oder einen harten Link (os.SameFile). Gibt es das Ziel noch nicht oder lässt es sich nicht
// prüfen, entscheidet das Schreiben selbst.
func pruefeZielNichtQuelle(quelle, ziel string) error {
	q, err := os.Stat(quelle)
	if err != nil {
		return nil // das Laden meldet den Fehler der Quelle
	}
	z, err := os.Stat(ziel)
	if err != nil {
		return nil
	}
	if os.SameFile(q, z) {
		return errZielIstQuelle
	}
	return nil
}

// exportiere öffnet die Datei ohne Fenster und schreibt ihr sichtbares Bild nach a.Ziel (--export, ADR-0030 Punkt 3).
// Das Rechenbudget gilt wie beim Öffnen im Editor, außer mit --ignore-limit. Die Datei selbst bleibt unverändert; ein
// Ziel, das die Datei selbst ist, wird abgelehnt (KA-2).
func exportiere(a Aufruf, aus, fehler io.Writer) int {
	if err := pruefeZielNichtQuelle(a.Datei, a.Ziel); err != nil {
		fmt.Fprintf(fehler, i18n.T("Cannot export %s onto itself; choose a different target.")+"\n", a.Datei)
		return exitFehler
	}
	_, g, _, err := ladeFuerEditor(a.Datei, a.OhneGrenze)
	if err != nil {
		fmt.Fprintf(fehler, i18n.T("Cannot open %s: %s")+"\n", a.Datei, nutzerFehler(err))
		return exitFehler
	}
	abs, err := schreibeBild(g.Dokument, a.Ziel, false, a.OhneGrenze)
	if err != nil {
		diagnose(fehler, "Ursache des Exports: %v", err)
		meldeSchreibFehler(fehler, a.Ziel, err)
		if errors.Is(err, errNachSchreiben) {
			gibPfadAus(aus, fehler, a.JSON, exportErgebnis(abs, g.Dokument)) // die Datei liegt vor (F-441)
		}
		return exitFehler
	}
	// Wie bei der Aufnahme (F-180): Die Datei liegt vor; eine verlorene Ergebniszeile ist nur gemeldet.
	// Größe der geschriebenen Datei: die Ausgabegröße, dazu die Skala, damit ein Agent vor --annotate auf die Ansicht
	// zurückrechnen kann (ADR-0059 Nachtrag 4, F-1231, F-1235).
	gibPfadAus(aus, fehler, a.JSON, exportErgebnis(abs, g.Dokument))
	return exitOK
}

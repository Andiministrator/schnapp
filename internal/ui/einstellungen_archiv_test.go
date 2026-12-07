// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/png"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"

	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/portal"
	"github.com/Andiministrator/schnapp/internal/settings"
)

// archivLauf öffnet die Tafel über einem Editor mit eigenem Konfigurationsordner (settings.ini mit inhalt) und setzt
// die Nähte der Dialoge auf ziel (beide Richtungen) und die Uhr auf eine feste Zeit, die der Test vorstellt.
type archivLauf struct {
	*menueLauf
	ordner string // Konfigurationsordner
	ziel   string // Datei, die die Dialoge wählen
	uhr    time.Time
}

func neuerArchivLauf(t *testing.T, inhalt string) *archivLauf {
	t.Helper()
	p := eigeneEinstellungen(t, inhalt)
	l := &archivLauf{ordner: filepath.Dir(p), ziel: filepath.Join(t.TempDir(), "mitnehmen.json"),
		uhr: time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)}
	if err := os.MkdirAll(l.ordner, 0o700); err != nil {
		t.Fatal(err)
	}
	dialog := func(context.Context, portal.Anfrage) (portal.Ergebnis, error) {
		return portal.Ergebnis{URI: (&url.URL{Scheme: "file", Path: l.ziel}).String()}, nil
	}
	alt := []any{archivDialogSpeichern, archivDialogOeffnen, archivOrte, archivJetzt}
	archivDialogSpeichern, archivDialogOeffnen = dialog, dialog
	archivOrte = func() (settings.ImportOrte, error) {
		return settings.ImportOrte{Ordner: l.ordner, AgentenDatei: filepath.Join(l.ordner, "settings.ini")}, nil
	}
	archivJetzt = func() time.Time { return l.uhr }
	t.Cleanup(func() {
		archivDialogSpeichern = alt[0].(func(context.Context, portal.Anfrage) (portal.Ergebnis, error))
		archivDialogOeffnen = alt[1].(func(context.Context, portal.Anfrage) (portal.Ergebnis, error))
		archivOrte = alt[2].(func() (settings.ImportOrte, error))
		archivJetzt = alt[3].(func() time.Time)
	})
	l.menueLauf = neuerMenueLauf(t, image.Pt(1200, 800))
	l.taste(",", key.ModShortcut)
	if !l.e.einst.offen {
		t.Fatal("Tafel nicht offen")
	}
	return l
}

func (l *archivLauf) warteDialog(t *testing.T) {
	t.Helper()
	l.warteBis(t, "Dateidialog", func() bool { return !l.e.einst.arch.offen })
	l.setle()
}

// Export: „Export…“ in der Spalte der Reiter schreibt das Archiv 0600 an den gewählten Ort; der Fuß sagt es.
func TestArchivExportPerKnopf(t *testing.T) {
	l := neuerArchivLauf(t, "[capture]\ndelay = 3\n")
	a := &l.e.einst.arch
	if a.exportR.Empty() || a.importR.Empty() {
		t.Fatalf("Knöpfe nicht gezeichnet: %v %v", a.exportR, a.importR)
	}
	l.klick(mittenPunkt(a.exportR))
	l.warteDialog(t)
	daten, err := os.ReadFile(l.ziel)
	if err != nil {
		t.Fatal(err)
	}
	var roh struct {
		Format string            `json:"format"`
		Files  map[string]string `json:"files"`
	}
	if err := json.Unmarshal(daten, &roh); err != nil || roh.Format != settings.ArchivFormat ||
		roh.Files["settings.ini"] != "[capture]\ndelay = 3\n" {
		t.Fatalf("Archiv: %s %v", daten, err)
	}
	if info, _ := os.Stat(l.ziel); info.Mode().Perm() != 0o600 {
		t.Errorf("Rechte %v", info.Mode())
	}
	if !strings.Contains(a.hinweis, "mitnehmen.json") || l.e.einst.fehler != "" {
		t.Errorf("Fuß: %q / %q", a.hinweis, l.e.einst.fehler)
	}
}

// F-196, F-1604: Unter dem Dokumenten-Portal entsteht genau die gewählte Datei ohne .json; sonst hängt der Export an.
func TestArchivExportUnterDokumentenPortalOhneEndung(t *testing.T) {
	l := neuerArchivLauf(t, "[capture]\ndelay = 3\n")
	laufdir := t.TempDir()
	t.Setenv("XDG_RUNTIME_DIR", laufdir)
	ordner := filepath.Join(laufdir, "doc", "ab12cd34")
	if err := os.MkdirAll(ordner, 0o700); err != nil {
		t.Fatal(err)
	}
	l.ziel = filepath.Join(ordner, "mitnehmen")
	l.e.archivExportStarten()
	l.warteDialog(t)
	if b, err := os.ReadFile(l.ziel); err != nil || !strings.Contains(string(b), settings.ArchivFormat) {
		t.Fatalf("keine Datei ohne Endung: %v (Fehler %q)", err, l.e.einst.fehler)
	}
	if _, err := os.Stat(l.ziel + ".json"); err == nil {
		t.Error("Endung wurde angehängt")
	}
	l.ziel = filepath.Join(t.TempDir(), "woanders")
	l.e.archivExportStarten()
	l.warteDialog(t)
	if _, err := os.Stat(l.ziel + ".json"); err != nil {
		t.Errorf("außerhalb des Portals ohne Endung: %v (Fehler %q)", err, l.e.einst.fehler)
	}
	if _, err := os.Stat(l.ziel); err == nil {
		t.Error("außerhalb des Portals ohne Endung geschrieben")
	}
}

// Ins Konfigurationsverzeichnis exportiert es nicht: dort ersetzte JSON eine Einstellungsdatei.
func TestArchivExportNichtInDieEinstellungen(t *testing.T) {
	l := neuerArchivLauf(t, "[capture]\ndelay = 3\n")
	l.ziel = filepath.Join(l.ordner, "settings.ini")
	l.e.archivExportStarten()
	l.warteDialog(t)
	if l.e.einst.fehler != i18n.T("Choose a place outside the settings folder.") {
		t.Errorf("Fehler: %q", l.e.einst.fehler)
	}
	if b, _ := os.ReadFile(l.ziel); string(b) != "[capture]\ndelay = 3\n" {
		t.Errorf("settings.ini überschrieben: %q", b)
	}
}

func schreibeArchiv(t *testing.T, pfad string, files map[string]string) {
	t.Helper()
	b, _ := json.Marshal(map[string]any{"format": settings.ArchivFormat, "version": 1, "files": files})
	if err := os.WriteFile(pfad, b, 0o600); err != nil {
		t.Fatal(err)
	}
}

// Import ohne abweichende Freigaben: Vorschau, Enter spielt ein, die Tafel zeigt danach den neuen Stand.
func TestArchivImportOhneAgenten(t *testing.T) {
	l := neuerArchivLauf(t, "[capture]\ndelay = 3\n")
	schreibeArchiv(t, l.ziel, map[string]string{"settings.ini": "[capture]\ndelay = 5\ncursor = yes\n"})
	l.klick(mittenPunkt(l.e.einst.arch.importR))
	l.warteDialog(t)
	p := l.e.einst.arch.vor
	if p == nil {
		t.Fatalf("keine Vorschau: %q", l.e.einst.fehler)
	}
	if p.v.Dateien[0].Lage != settings.LageErsetzt || len(p.v.Agenten) != 0 || p.fokus != 1 {
		t.Fatalf("Vorschau: %+v Fokus %d", p.v, p.fokus)
	}
	l.taste(key.NameTab, 0) // auf „Import“
	l.taste(key.NameReturn, 0)
	if l.e.einst.arch.vor != nil {
		t.Fatalf("Vorschau nach Enter offen: %q", l.e.einst.fehler)
	}
	l.setle()
	if !l.e.einst.offen || l.e.einst.wert.Verzoegerung != 5 || !l.e.mauszeiger {
		t.Errorf("nach dem Import: offen %v, delay %d, Mauszeiger %v", l.e.einst.offen, l.e.einst.wert.Verzoegerung, l.e.mauszeiger)
	}
	if b, _ := os.ReadFile(filepath.Join(l.ordner, "settings.ini"+settings.SicherungEndung)); string(b) != "[capture]\ndelay = 3\n" {
		t.Errorf("Sicherung: %q", b)
	}
	if l.e.einst.arch.hinweis == "" {
		t.Error("kein Hinweis im Fuß")
	}
}

// Mit abweichenden Freigaben: ohne Kästchen bleiben die eigenen; mit Kästchen nimmt „Import“ weder eine Taste noch
// einen Klick in der Sperre an, erst einen Klick danach.
func TestArchivImportAgentenNurPerKlickNachSperre(t *testing.T) {
	l := neuerArchivLauf(t, "[agents]\ncapture = no\n")
	schreibeArchiv(t, l.ziel, map[string]string{"settings.ini": "[agents]\ncapture = yes\n"})
	l.e.archivImportStarten()
	l.warteDialog(t)
	p := l.e.einst.arch.vor
	if p == nil || len(p.v.Agenten) != 1 || p.fokus != 1 || p.kaestchenR.Empty() {
		t.Fatalf("Vorschau: %+v", p)
	}
	l.taste(key.NameTab, key.ModShift) // vom Startfokus „Cancel“ zum Kästchen
	l.taste(key.NameSpace, 0)          // Kästchen an
	if !p.mitAgenten {
		t.Fatal("Leertaste schaltet das Kästchen nicht")
	}
	l.taste(key.NameTab, 0)
	l.taste(key.NameTab, 0)
	l.taste(key.NameReturn, 0) // „Import“ per Taste: nein
	if l.e.einst.arch.vor == nil {
		t.Fatal("Import per Taste mit Freigaben")
	}
	klick := func() {
		r := mittenPunkt(p.importR)
		l.maus(pointer.Move, r, 0)
		l.maus(pointer.Press, r, pointer.ButtonPrimary)
		l.maus(pointer.Release, r, 0)
		l.setle()
	}
	klick() // in der Sperre
	if l.e.einst.arch.vor == nil {
		t.Fatal("Klick in der Sperre übernimmt die Freigaben")
	}
	l.uhr = l.uhr.Add(bestaetigenSperre + time.Millisecond)
	l.setle()
	klick()
	if l.e.einst.arch.vor != nil {
		t.Fatalf("Klick nach der Sperre wirkt nicht: %q", l.e.einst.fehler)
	}
	if e, _ := settings.LadeDatei(filepath.Join(l.ordner, "settings.ini")); !e.Agenten.Aufnehmen {
		t.Error("Freigabe nicht übernommen")
	}
}

// Ohne Kästchen spielt Enter ein und lässt die eigenen Freigaben stehen; Esc in der Vorschau bricht nur sie ab.
func TestArchivImportAgentenOhneKaestchen(t *testing.T) {
	l := neuerArchivLauf(t, "[agents]\ncapture = no\n")
	schreibeArchiv(t, l.ziel, map[string]string{"settings.ini": "[capture]\ndelay = 7\n[agents]\ncapture = yes\n"})
	l.e.archivImportStarten()
	l.warteDialog(t)
	l.taste(key.NameEscape, 0)
	if l.e.einst.arch.vor != nil || !l.e.einst.offen {
		t.Fatal("Esc: Vorschau offen oder Tafel zu")
	}
	l.e.archivImportStarten()
	l.warteDialog(t)
	l.taste(key.NameTab, 0) // vom Startfokus „Cancel“ auf „Import“
	l.taste(key.NameReturn, 0)
	if l.e.einst.arch.vor != nil {
		t.Fatalf("Import ohne Kästchen nicht geschrieben: %q", l.e.einst.fehler)
	}
	e, _ := settings.LadeDatei(filepath.Join(l.ordner, "settings.ini"))
	if e.Agenten.Aufnehmen || e.Verzoegerung != 7 {
		t.Errorf("nach dem Import: %+v", e)
	}
}

// Ein ungültiges Archiv öffnet keine Vorschau, der Fuß nennt den Grund.
func TestArchivImportUngueltig(t *testing.T) {
	l := neuerArchivLauf(t, "")
	schreibeArchiv(t, l.ziel, map[string]string{"settings.ini": "[capture]\ndelay = viel\n"})
	l.e.archivImportStarten()
	l.warteDialog(t)
	if l.e.einst.arch.vor != nil || !strings.Contains(l.e.einst.fehler, "settings.ini") {
		t.Errorf("Vorschau %v, Fehler %q", l.e.einst.arch.vor != nil, l.e.einst.fehler)
	}
}

// Die Vorschau eines Imports mit abweichenden Freigaben ist gezeichnet: Kasten mit orangem Streifen, Kästchen, die
// Knöpfe „Export…“/„Import…“ in der Spalte der Reiter. Mit SCHNAPP_BILD_ORDNER legt der Test das Bild dort ab
// (Sichtprobe ohne Portal-Dialog, den der virtuelle KWin nicht hat).
func TestArchivVorschauGezeichnet(t *testing.T) {
	l := neuerArchivLauf(t, "[agents]\ncapture = no\n")
	schreibeArchiv(t, l.ziel, map[string]string{"settings.ini": "[agents]\ncapture = yes\nedit = yes\n",
		"colors.ini": "[palette]\nname = Haus\ncolor = #112233\n", "stamps/a.svg": "x"})
	l.e.archivImportStarten()
	l.warteDialog(t)
	if l.e.einst.arch.vor == nil {
		t.Fatalf("keine Vorschau: %q", l.e.einst.fehler)
	}
	bild := headlessBild(t, l.fenst, func(gtx layout.Context) { l.e.frame(gtx) })
	if zaehleFarbe(bild, farbeAkzent) < 50 {
		t.Error("kein oranger Streifen am Kasten der Freigaben")
	}
	if o := os.Getenv("SCHNAPP_BILD_ORDNER"); o != "" {
		f, err := os.Create(filepath.Join(o, "archiv-vorschau.png"))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, bild); err != nil {
			t.Fatal(err)
		}
	}
}

// Ein offener Dateidialog der Tafel sperrt die übrigen Dateidialoge (und einen zweiten der Tafel).
func TestArchivDialogSperrtDateidialoge(t *testing.T) {
	e := testEditor(t)
	e.einst.arch.offen = true
	if !e.dateidialogOffen() {
		t.Error("offener Dialog der Tafel sperrt die Dateidialoge nicht")
	}
}

// archivKlick drückt und lässt los über „Import“, mit eigener Zeit zwischen beidem.
func (l *archivLauf) archivKlick(t *testing.T, zwischen func()) {
	t.Helper()
	r := mittenPunkt(l.e.einst.arch.vor.importR)
	l.maus(pointer.Move, r, 0)
	l.maus(pointer.Press, r, pointer.ButtonPrimary)
	l.setle()
	if zwischen != nil {
		zwischen()
	}
	l.maus(pointer.Release, r, 0)
	l.setle()
}

func (l *archivLauf) agentenVorschau(t *testing.T) *archivVorschau {
	t.Helper()
	schreibeArchiv(t, l.ziel, map[string]string{"settings.ini": "[agents]\ncapture = yes\n"})
	l.e.archivImportStarten()
	l.warteDialog(t)
	if l.e.einst.arch.vor == nil {
		t.Fatalf("keine Vorschau: %q", l.e.einst.fehler)
	}
	return l.e.einst.arch.vor
}

// Kritik #425 K-2 (F-1356): Drücken in der Sperre und Loslassen danach gilt nicht; die Sperre beginnt beim Einschalten
// des Kästchens neu, auch wenn die Vorschau schon länger offen ist; ein Fokus-Erhalt des Fensters startet sie neu.
func TestArchivSperreWieAgentenDialog(t *testing.T) {
	l := neuerArchivLauf(t, "[agents]\ncapture = no\n")
	p := l.agentenVorschau(t)
	l.uhr = l.uhr.Add(5 * bestaetigenSperre) // Vorschau lange offen
	l.setle()
	l.klick(mittenPunkt(p.kaestchenR))
	if !p.mitAgenten {
		t.Fatal("Klick auf das Kästchen schaltet nicht")
	}
	l.archivKlick(t, nil) // sofort nach dem Einschalten
	if l.e.einst.arch.vor == nil {
		t.Fatal("Klick direkt nach dem Einschalten übernimmt die Freigaben")
	}
	l.archivKlick(t, func() { l.uhr = l.uhr.Add(bestaetigenSperre + time.Millisecond) }) // Drücken in der Sperre
	if l.e.einst.arch.vor == nil {
		t.Fatal("Drücken in der Sperre, Loslassen danach übernimmt die Freigaben")
	}
	l.e.fensterFokus(false)
	l.e.fensterFokus(true) // Fokus-Erhalt: Sperre neu
	l.setle()
	l.archivKlick(t, nil)
	if l.e.einst.arch.vor == nil {
		t.Fatal("Klick direkt nach dem Fokus-Erhalt übernimmt die Freigaben")
	}
	l.uhr = l.uhr.Add(bestaetigenSperre + time.Millisecond)
	l.setle()
	l.archivKlick(t, nil)
	if l.e.einst.arch.vor != nil {
		t.Fatalf("gültiger Klick wirkt nicht: %q", l.e.einst.fehler)
	}
}

// K-1 (F-1355): Im niedrigen Fenster ist der Kasten der Freigaben nicht ganz zu sehen; das Kästchen schaltet dann per
// Taste nicht, und der Fuß sagt warum (ein Klick erreicht es gar nicht: ohne sichtbaren Kasten ist es nicht angemeldet).
func TestArchivKaestchenNurSichtbar(t *testing.T) {
	l := neuerArchivLauf(t, "[agents]\ncapture = no\nlibrary = no\nedit = no\nconfirm = yes\nimage = yes\n")
	l.fenst = image.Pt(1000, 330)
	l.setle()
	schreibeArchiv(t, l.ziel, map[string]string{"settings.ini": "[agents]\ncapture = yes\nlibrary = yes\nedit = yes\nconfirm = no\nimage = no\n"})
	l.e.archivImportStarten()
	l.warteDialog(t)
	p := l.e.einst.arch.vor
	if p == nil || p.kastenSichtbar {
		t.Fatalf("Vorbedingung: Vorschau %v, sichtbar %v", p != nil, p != nil && p.kastenSichtbar)
	}
	l.taste(key.NameTab, key.ModShift)
	l.taste(key.NameSpace, 0)
	if p.mitAgenten || l.e.einst.fehler == "" {
		t.Errorf("Kästchen im verdeckten Kasten: an %v, Fuß %q", p.mitAgenten, l.e.einst.fehler)
	}
}

// K-3 (F-1357): Der Export trägt den Stil je Werkzeug des Fensters, auch bevor ein Fenster geschlossen wurde.
func TestArchivExportMitWerkzeugstilen(t *testing.T) {
	l := neuerArchivLauf(t, "")
	l.e.werkzeugStand = werkzeugStand(l.e.s) + "x" // das Fenster hat eine ungeschriebene Änderung
	l.e.archivExportStarten()
	l.warteDialog(t)
	daten, err := os.ReadFile(l.ziel)
	if err != nil {
		t.Fatalf("kein Archiv: %v / %q", err, l.e.einst.fehler)
	}
	if !strings.Contains(string(daten), `"tools.ini"`) {
		t.Errorf("tools.ini fehlt im Archiv: %s", daten)
	}
}

// K-5 (F-1359): Ändert ein zweites Fenster die Freigaben zwischen Vorschau und „Import“, schreibt die Tafel nicht,
// sondern zeigt die neue Vorschau.
func TestArchivImportVorschauVeraltet(t *testing.T) {
	l := neuerArchivLauf(t, "[agents]\ncapture = yes\n")
	schreibeArchiv(t, l.ziel, map[string]string{"settings.ini": "[capture]\ndelay = 2\n\n[agents]\ncapture = yes\n"})
	l.e.archivImportStarten()
	l.warteDialog(t)
	if err := os.WriteFile(filepath.Join(l.ordner, "settings.ini"), []byte("[agents]\ncapture = no\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	l.taste(key.NameTab, 0)
	l.taste(key.NameReturn, 0)
	p := l.e.einst.arch.vor
	if p == nil || len(p.v.Agenten) != 1 || l.e.einst.fehler == "" {
		t.Fatalf("veraltete Vorschau geschrieben: Vorschau %v, Fuß %q", p != nil, l.e.einst.fehler)
	}
	if e, _ := settings.LadeDatei(filepath.Join(l.ordner, "settings.ini")); e.Agenten.Aufnehmen {
		t.Error("Widerruf überschrieben")
	}
}

// K-8 (F-1362): Kommt die Antwort des Speichern-Dialogs nach dem Schließen der Tafel, schreibt der Export trotzdem und
// meldet sich in der Fußzeile; die eines Imports sagt, dass er neu zu starten ist.
func TestArchivSpaeteAntwort(t *testing.T) {
	l := neuerArchivLauf(t, "[capture]\ndelay = 3\n")
	tor := make(chan struct{})
	alt := archivDialogSpeichern
	archivDialogSpeichern = func(ctx context.Context, a portal.Anfrage) (portal.Ergebnis, error) {
		<-tor
		return alt(ctx, a)
	}
	l.e.archivExportStarten()
	l.taste(key.NameEscape, 0)
	if l.e.einst.offen {
		t.Fatal("Tafel nicht zu")
	}
	close(tor)
	l.warteDialog(t)
	if _, err := os.Stat(l.ziel); err != nil {
		t.Fatalf("kein Archiv: %v", err)
	}
	if !strings.Contains(l.e.meldung.Text, "mitnehmen.json") {
		t.Errorf("Fußzeile: %q", l.e.meldung.Text)
	}
}

// Verify 03.12. V-1 (F-1367): Ändert ein zweites Fenster die Freigaben, während das Kästchen an ist, rechnet „Import“
// neu, schaltet das Kästchen aus und schreibt auch beim sofortigen zweiten Klick nichts Fremdes.
func TestArchivNeurechnenSchaltetKaestchenAus(t *testing.T) {
	l := neuerArchivLauf(t, "[agents]\ncapture = no\nlibrary = yes\n")
	schreibeArchiv(t, l.ziel, map[string]string{"settings.ini": "[agents]\ncapture = yes\nlibrary = yes\n"})
	l.e.archivImportStarten()
	l.warteDialog(t)
	p := l.e.einst.arch.vor
	l.klick(mittenPunkt(p.kaestchenR))
	l.uhr = l.uhr.Add(bestaetigenSperre + time.Millisecond)
	l.setle()
	if err := os.WriteFile(filepath.Join(l.ordner, "settings.ini"), []byte("[agents]\ncapture = no\nlibrary = no\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	l.archivKlick(t, nil) // rechnet neu
	if l.e.einst.arch.vor == nil || p.mitAgenten || l.e.einst.fehler == "" {
		t.Fatalf("nach dem Neurechnen: Vorschau %v, Kästchen %v, Fuß %q", l.e.einst.arch.vor != nil, p.mitAgenten, l.e.einst.fehler)
	}
	l.archivKlick(t, nil) // sofort noch einmal: schreibt ohne fremde Freigaben
	e, _ := settings.LadeDatei(filepath.Join(l.ordner, "settings.ini"))
	if e.Agenten.Aufnehmen || e.Agenten.Bibliothek {
		t.Errorf("fremde Freigaben nach dem zweiten Klick: %+v", e.Agenten)
	}
}

// Verify 03.12. V-3 (F-1369): Scheitert das Neurechnen vor dem Schreiben, schreibt „Import“ nichts.
func TestArchivNeurechnenFehlerSchreibtNicht(t *testing.T) {
	l := neuerArchivLauf(t, "[capture]\ndelay = 3\n")
	farben := "[palette]\nname = Haus\ncolor = #112233\n"
	if err := os.WriteFile(filepath.Join(l.ordner, "colors.ini"), []byte(farben), 0o600); err != nil {
		t.Fatal(err)
	}
	// colors.ini ist „gleich“ und würde nicht geschrieben: Nur die Prüfung beim Neurechnen hält den Import auf.
	schreibeArchiv(t, l.ziel, map[string]string{"settings.ini": "[capture]\ndelay = 5\n", "colors.ini": farben})
	l.e.archivImportStarten()
	l.warteDialog(t)
	if err := os.Remove(filepath.Join(l.ordner, "colors.ini")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(l.ordner, "colors.ini"), 0o700); err != nil { // eigene Datei jetzt unlesbar
		t.Fatal(err)
	}
	l.taste(key.NameTab, 0)
	l.taste(key.NameReturn, 0)
	// Der Fuß nennt den Grund (nicht „inzwischen geändert“), und die Vorschau bleibt, wie sie war.
	soll := i18n.T("Could not import the settings: %v")[:20]
	if b, _ := os.ReadFile(filepath.Join(l.ordner, "settings.ini")); string(b) != "[capture]\ndelay = 3\n" ||
		!strings.HasPrefix(l.e.einst.fehler, soll) {
		t.Errorf("settings.ini %q, Fuß %q", b, l.e.einst.fehler)
	}
}

// Verify 03.12. V-4 (F-1370): Lässt sich tools.ini nicht schreiben, exportiert der Export trotzdem und sagt es.
func TestArchivExportOhneSchreibbareWerkzeugstile(t *testing.T) {
	l := neuerArchivLauf(t, "[capture]\ndelay = 3\n")
	l.e.werkzeugStand = werkzeugStand(l.e.s) + "x"
	alt := schreibeWerkzeugStile
	schreibeWerkzeugStile = func([]settings.WerkzeugStil) error { return errors.New("nur lesbar") }
	t.Cleanup(func() { schreibeWerkzeugStile = alt })
	l.e.archivExportStarten()
	l.warteDialog(t)
	if _, err := os.Stat(l.ziel); err != nil || !strings.Contains(l.e.einst.arch.hinweis, "nur lesbar") {
		t.Errorf("Archiv %v, Hinweis %q, Fuß %q", err, l.e.einst.arch.hinweis, l.e.einst.fehler)
	}
}

// Verify 03.12. V-5 (F-1371): Ein später Import bei geschlossener Tafel öffnet nichts und sagt es; vor dem Import wird
// der Stil je Werkzeug geschrieben (die Sicherung trägt ihn).
func TestArchivSpaeterImportUndStileVorImport(t *testing.T) {
	l := neuerArchivLauf(t, "[capture]\ndelay = 3\n")
	schreibeArchiv(t, l.ziel, map[string]string{"settings.ini": "[capture]\ndelay = 5\n"})
	tor := make(chan struct{})
	alt := archivDialogOeffnen
	archivDialogOeffnen = func(ctx context.Context, a portal.Anfrage) (portal.Ergebnis, error) {
		<-tor
		return alt(ctx, a)
	}
	l.e.archivImportStarten()
	l.taste(key.NameEscape, 0)
	close(tor)
	l.warteDialog(t)
	if l.e.einst.offen || l.e.einst.arch.vor != nil || !strings.Contains(l.e.meldung.Text, i18n.T("Settings")) {
		t.Errorf("später Import: Tafel %v, Vorschau %v, Fußzeile %q", l.e.einst.offen, l.e.einst.arch.vor != nil, l.e.meldung.Text)
	}
	archivDialogOeffnen = alt
	l.taste(",", key.ModShortcut)
	var geschrieben bool
	altS := schreibeWerkzeugStile
	schreibeWerkzeugStile = func([]settings.WerkzeugStil) error { geschrieben = true; return nil }
	t.Cleanup(func() { schreibeWerkzeugStile = altS })
	l.e.werkzeugStand = werkzeugStand(l.e.s) + "x"
	l.e.archivImportStarten()
	l.warteDialog(t)
	if !geschrieben {
		t.Error("Werkzeugstile vor dem Import nicht geschrieben")
	}
}

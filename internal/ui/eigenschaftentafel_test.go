// SPDX-License-Identifier: GPL-3.0-or-later

package ui

// ADR-0077 Punkte 4 und 5: Tafel „Properties…“, „Include metadata“ und „Properties…“ in Export- und Web-Tafel.

import (
	"bytes"
	"context"
	"errors"
	"image"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"gioui.org/io/key"
	"gioui.org/unit"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/export"
	"github.com/Andiministrator/schnapp/internal/portal"
	"github.com/Andiministrator/schnapp/internal/settings"
)

// Öffnen mit dem Stand des Dokuments, tippen, Tab, Umschalt+Enter in der Beschreibung, Enter übernimmt als ein Schritt.
func TestEigenschaftentafelAblauf(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	if err := l.e.s.D.LadeEigenschaften(document.Eigenschaften{Autor: "Vorgabe"}); err != nil {
		t.Fatal(err)
	}
	vor := l.e.s.D.Stand()
	l.e.fuehreAus(l.gtx(), aktEigenschaften, true)
	l.setle()
	et := &l.e.et
	if !et.offen || !l.fokus(et) || et.ziel != eigTitel || et.felder[eigAutor] != "Vorgabe" || !l.e.tafelOffen() {
		t.Fatalf("offen %v, Fokus %v, Ziel %d, Felder %q", et.offen, l.fokus(et), et.ziel, et.felder)
	}
	l.tippe("Mein Titel")
	l.taste(key.NameTab, 0)
	l.taste(key.NameDeleteBackward, 0)
	l.tippe("X")
	l.taste(key.NameTab, 0)
	l.taste(key.NameTab, 0)
	l.tippe("eins")
	l.taste(key.NameReturn, key.ModShift)
	l.tippe("zwei")
	if !et.offen || l.e.s.D.Stand() != vor {
		t.Fatal("vor Enter geschlossen oder schon gesetzt")
	}
	l.taste(key.NameReturn, 0)
	soll := document.Eigenschaften{Titel: "Mein Titel", Autor: "VorgabX", Beschreibung: "eins\nzwei"}
	if et.offen || l.e.s.D.Eigenschaften() != soll || l.e.s.D.Stand() == vor || l.e.meldung.Text == "" {
		t.Fatalf("nach Enter: offen %v, %+v, Meldung %q", et.offen, l.e.s.D.Eigenschaften(), l.e.meldung.Text)
	}
	if !l.fokus(l.e) {
		t.Error("Fokus nicht zurück an der Leinwand")
	}
	// Esc schließt ohne Änderung; Zeilenumbrüche und Steuerzeichen landen nicht in einer Zeile.
	l.e.fuehreAus(l.gtx(), aktEigenschaften, true)
	l.setle()
	l.tippe("\n\x01neu")
	if et.felder[eigTitel] != "Mein Titel neu" {
		t.Errorf("Titel %q", et.felder[eigTitel])
	}
	l.taste(key.NameEscape, 0)
	if et.offen || l.e.s.D.Eigenschaften() != soll {
		t.Errorf("Esc: offen %v, %+v", et.offen, l.e.s.D.Eigenschaften())
	}
}

// Die Felder begrenzen auf die Zeichenzahl des Formats; ein Klick auf ein Feld fokussiert es.
func TestEigenschaftentafelGrenzeUndKlick(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	l.e.fuehreAus(l.gtx(), aktEigenschaften, true)
	l.setle()
	et := &l.e.et
	l.tippe(strings.Repeat("ä", document.MaxEigenschaftZeile+5))
	if n := len([]rune(et.felder[eigTitel])); n != document.MaxEigenschaftZeile {
		t.Errorf("Titel %d Zeichen", n)
	}
	l.klick(mittenPunkt(et.rahmen.ziel[eigCopyright]))
	if et.ziel != eigCopyright {
		t.Errorf("Klick: Ziel %d", et.ziel)
	}
	l.klick(mittenPunkt(et.rahmen.ziel[eigOK]))
	if et.offen || len([]rune(l.e.s.D.Eigenschaften().Titel)) != document.MaxEigenschaftZeile {
		t.Errorf("Apply: offen %v", et.offen)
	}
}

// Exporttafel: „Include metadata“ schaltet für das Fenster, „Properties…“ öffnet die Tafel darüber; nach Esc hat die
// Exporttafel wieder den Fokus. Der Auftrag trägt Eigenschaften und Schlagworte der Datei.
func TestExporttafelMetadaten(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	alt := leseSchlagworte
	leseSchlagworte = func(string) []string { return []string{"rot", "blau"} }
	t.Cleanup(func() { leseSchlagworte = alt })
	l.e.pfad = func() string { return "aufnahme.png" }
	if err := l.e.s.D.LadeEigenschaften(document.Eigenschaften{Titel: "T"}); err != nil {
		t.Fatal(err)
	}
	if l.e.exportAngabenWahl() != nil {
		t.Fatal("ohne Kästchen Angaben")
	}
	l.taste("E", key.ModShortcut|key.ModShift)
	warteExport(t, l)
	ex := &l.e.ex
	if ex.rahmen[ezMetadaten].Empty() || ex.rahmen[ezEigenschaft].Empty() {
		t.Fatalf("Kästchen %v, Knopf %v", ex.rahmen[ezMetadaten], ex.rahmen[ezEigenschaft])
	}
	l.klick(mittenPunkt(ex.rahmen[ezMetadaten]))
	if !l.e.metadatenAn || ex.ziel != ezMetadaten {
		t.Fatalf("Klick aufs Kästchen: an %v, Ziel %d", l.e.metadatenAn, ex.ziel)
	}
	l.taste(key.NameSpace, 0)
	l.taste(key.NameSpace, 0)
	if !l.e.metadatenAn {
		t.Fatal("Leertaste schaltet nicht zweimal")
	}
	a := l.e.exportAngabenWahl()
	if a == nil || a.Titel != "T" || strings.Join(a.Schlagworte, ",") != "rot,blau" {
		t.Fatalf("Angaben %+v", a)
	}
	if o := (&exportAuftrag{v: ex.v, angaben: a}).optionen(export.PNG, false); o.Angaben != a {
		t.Error("optionen ohne Angaben")
	}
	l.klick(mittenPunkt(ex.rahmen[ezEigenschaft]))
	l.setle()
	if !l.e.et.offen || !ex.offen || !l.fokus(&l.e.et) {
		t.Fatalf("Edit: Eigenschaften %v, Export %v, Fokus %v", l.e.et.offen, ex.offen, l.fokus(&l.e.et))
	}
	l.tippe("2")
	l.taste(key.NameReturn, 0) // nur die obere Tafel übernimmt und schließt
	l.setle()
	if l.e.et.offen || !ex.offen || !l.fokus(ex) || l.e.s.D.Eigenschaften().Titel != "T2" {
		t.Fatalf("nach Apply: Eigenschaften %v, Export %v, Fokus %v, Titel %q", l.e.et.offen, ex.offen, l.fokus(ex),
			l.e.s.D.Eigenschaften().Titel)
	}
	if a := l.e.exportAngabenWahl(); a.Titel != "T2" {
		t.Errorf("Angaben nach Edit: %+v", a)
	}
	l.taste(key.NameEscape, 0)
	if ex.offen {
		t.Error("Esc schließt die Exporttafel nicht")
	}
}

// Web-Tafel: Kästchen und Knopf in der Fußzeile.
func TestWebTafelMetadaten(t *testing.T) {
	l := neuerWebLauf(t, image.Pt(1200, 800), 160, 120)
	l.taste("E", key.ModShortcut|key.ModShift|key.ModAlt)
	warteWeb(t, l)
	w := &l.e.web
	if w.rahmen[wzMetadaten].Empty() || w.rahmen[wzEigenschaft].Empty() {
		t.Fatalf("Kästchen %v, Knopf %v", w.rahmen[wzMetadaten], w.rahmen[wzEigenschaft])
	}
	l.klick(mittenPunkt(w.rahmen[wzMetadaten]))
	if !l.e.metadatenAn {
		t.Fatal("Klick schaltet nicht")
	}
	w.fokusAuf(wzEigenschaft)
	l.taste(key.NameReturn, 0)
	l.setle()
	if !l.e.et.offen || !w.offen {
		t.Fatalf("Enter auf „Properties…“: %v %v", l.e.et.offen, w.offen)
	}
	l.taste(key.NameEscape, 0)
	l.setle()
	if l.e.et.offen || !w.offen || !l.fokus(w) {
		t.Errorf("Esc: Eigenschaften %v, Web %v, Fokus %v", l.e.et.offen, w.offen, l.fokus(w))
	}
}

// Einstellungstafel: [general] author und copyright als Textzeilen im Reiter General (ADR-0077 Punkt 3): tippen ohne
// Steuerzeichen, Rücktaste, Grenze; geschrieben wird nur, was sich geändert hat.
func TestEinstellungenAutorTextzeile(t *testing.T) {
	testEditor(t)
	tf := &tafel{}
	tf.oeffne(settings.Voreinstellungen(), nil, "", tafelSprachen())
	autor := slices.IndexFunc(tafelZeilen[:], func(z tafelZeile) bool { return z.schluessel == "author" })
	if autor < 0 || tafelZeilen[autor].reiter != reiterAllgemein || zeileTitel(autor) == "" {
		t.Fatalf("Zeile author: %d", autor)
	}
	tf.fokusAuf(autor)
	tf.tippe("Erika\x01 Musterx\n")
	tf.taste(key.NameDeleteBackward, 0)
	tf.taste(key.NameDeleteBackward, 0)
	if tf.wert.Autor != "Erika Muster" {
		t.Errorf("Autor %q", tf.wert.Autor)
	}
	tf.tippe(strings.Repeat("ä", document.MaxEigenschaftZeile))
	if n := len([]rune(tf.wert.Autor)); n != document.MaxEigenschaftZeile {
		t.Errorf("Grenze: %d", n)
	}
	u := settings.Unterschiede(tf.geladen, tf.wert)
	if len(u) != 1 || u[0].Schluessel != "author" {
		t.Errorf("Unterschiede %v", u)
	}
	copyright := slices.IndexFunc(tafelZeilen[:], func(z tafelZeile) bool { return z.schluessel == "copyright" })
	tf.fokusAuf(copyright)
	tf.tippe("© 2026")
	if tf.wert.Copyright != "© 2026" || zeileErklaerung(copyright) == "" {
		t.Errorf("Copyright %q", tf.wert.Copyright)
	}
}

// Kritik 08.12. K-2: Die Angaben gelten beim Schreiben, nicht beim Klick — wer während des Dateidialogs „Properties…“
// ändert, bekommt die neuen in die Datei.
func TestExportAngabenBeimSchreiben(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	if err := l.e.s.D.LadeEigenschaften(document.Eigenschaften{Titel: "alterTitel"}); err != nil {
		t.Fatal(err)
	}
	l.e.metadatenAn = true
	l.taste("E", key.ModShortcut|key.ModShift)
	warteExport(t, l)
	ziel := filepath.Join(t.TempDir(), "aus.png")
	weiter := make(chan struct{})
	alt := exportDialog
	exportDialog = func(_ context.Context, a portal.Anfrage) (portal.Ergebnis, error) {
		<-weiter
		return portal.Ergebnis{URI: "file://" + ziel, Filter: int(export.PNG)}, nil
	}
	t.Cleanup(func() { exportDialog = alt })
	l.e.titel = "aufnahme.png"
	l.e.ex.fokusAuf(ezExportieren)
	l.taste(key.NameReturn, 0)
	if !l.e.exportOffen {
		t.Fatal("kein Dialog")
	}
	if !l.e.s.SetzeEigenschaften(document.Eigenschaften{Titel: "neuerTitel"}) {
		t.Fatal("Setzen")
	}
	close(weiter)
	ende := time.Now().Add(20 * time.Second)
	for time.Now().Before(ende) {
		l.bild()
		if _, err := os.Stat(ziel); err == nil && !l.e.exportOffen {
			break
		}
		time.Sleep(time.Millisecond)
	}
	b, err := os.ReadFile(ziel)
	if err != nil || !bytes.Contains(b, []byte("neuerTitel")) || bytes.Contains(b, []byte("alterTitel")) {
		t.Errorf("Datei: %v, neu %v, alt %v", err, bytes.Contains(b, []byte("neuerTitel")), bytes.Contains(b, []byte("alterTitel")))
	}
}

// Kritik 08.12. K-8: Ein Fehler der Vorschau bekommt die ganze Fußzeile; Kästchen und Knopf fallen weg, auch aus der
// Tab-Folge.
func TestExporttafelFehlerVorMetadaten(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	l.taste("E", key.ModShortcut|key.ModShift)
	warteExport(t, l)
	ex := &l.e.ex
	ex.fokusAuf(ezMetadaten)
	ex.vorlage.err = errors.New("kaputt")
	l.setle()
	if !ex.rahmen[ezMetadaten].Empty() || !ex.rahmen[ezEigenschaft].Empty() || slices.Contains(ex.ziele(), ezMetadaten) {
		t.Errorf("Rahmen %v %v, Ziele %v", ex.rahmen[ezMetadaten], ex.rahmen[ezEigenschaft], ex.ziele())
	}
	// F-1639: Der Fokus stand auf dem weggefallenen Kästchen; Enter und Leertaste schalten es nicht ungesehen um.
	for _, n := range []key.Name{key.NameReturn, key.NameSpace} {
		l.taste(n, 0)
		if l.e.metadatenAn || ex.ziel == ezMetadaten || !ex.offen {
			t.Fatalf("%s auf verborgenem Kästchen: an %v, Ziel %d, offen %v", n, l.e.metadatenAn, ex.ziel, ex.offen)
		}
		ex.fokusAuf(ezMetadaten)
	}
}

// F-1639: Ein an gebliebener Schalter wirkt nur, wenn das Kästchen gezeichnet war.
func TestExportAngabenNurGezeigt(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	if err := l.e.s.D.LadeEigenschaften(document.Eigenschaften{Titel: "T"}); err != nil {
		t.Fatal(err)
	}
	l.e.metadatenAn = true
	if a := l.e.exportAngabenGezeigt(false); a != nil {
		t.Errorf("ohne gezeigtes Kästchen Angaben %+v", a)
	}
	if a := l.e.exportAngabenGezeigt(true); a == nil || a.Titel != "T" {
		t.Errorf("mit gezeigtem Kästchen Angaben %+v", a)
	}
}

// F-1639 in der Web-Tafel: Fokus auf dem Kästchen, Vorschaufehler, Enter schaltet nicht um.
func TestWebTafelFehlerVorMetadaten(t *testing.T) {
	l := neuerWebLauf(t, image.Pt(1200, 800), 160, 120)
	l.taste("E", key.ModShortcut|key.ModShift|key.ModAlt)
	warteWeb(t, l)
	w := &l.e.web
	w.fokusAuf(wzMetadaten)
	w.vorlage.err = errors.New("kaputt")
	l.setle()
	if !w.rahmen[wzMetadaten].Empty() || slices.Contains(w.ziele(), wzMetadaten) {
		t.Fatalf("Rahmen %v, Ziele %v", w.rahmen[wzMetadaten], w.ziele())
	}
	for _, n := range []key.Name{key.NameReturn, key.NameSpace} {
		l.taste(n, 0)
		if l.e.metadatenAn || w.ziel == wzMetadaten || !w.offen {
			t.Fatalf("%s auf verborgenem Kästchen: an %v, Ziel %d, offen %v", n, l.e.metadatenAn, w.ziel, w.offen)
		}
		w.fokusAuf(wzMetadaten)
	}
}

// Kritik 08.12. K-10 b: Die Leertaste (kommt nur als getippter Text) löst „Cancel“ und „Apply“ aus.
func TestEigenschaftentafelLeertasteAufKnoepfen(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	l.e.fuehreAus(l.gtx(), aktEigenschaften, true)
	l.setle()
	l.tippe("T")
	l.e.et.ziel = eigOK
	l.tippe(" ")
	if l.e.et.offen || l.e.s.D.Eigenschaften().Titel != "T" {
		t.Fatalf("Leertaste auf Apply: offen %v, %+v", l.e.et.offen, l.e.s.D.Eigenschaften())
	}
	l.e.fuehreAus(l.gtx(), aktEigenschaften, true)
	l.setle()
	l.tippe("x")
	l.e.et.ziel = eigAbbrechen
	l.tippe(" ")
	if l.e.et.offen || l.e.s.D.Eigenschaften().Titel != "T" {
		t.Errorf("Leertaste auf Cancel: offen %v, %+v", l.e.et.offen, l.e.s.D.Eigenschaften())
	}
}

// F-1637: Ein langer Text zeigt im Feld sein Ende mit „…“ davor; ein kurzer bleibt, wie er ist.
func TestTafelTextEnde(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	g := l.gtx()
	breite := g.Dp(200)
	if _, txt := l.e.tafelTextEnde(g, "kurz", unit.Sp(14), farbeText, breite, 1); txt != "kurz" {
		t.Errorf("kurz: %q", txt)
	}
	lang := strings.Repeat("x", 149) + "Z"
	s, txt := l.e.tafelTextEnde(g, lang, unit.Sp(14), farbeText, breite, 1)
	if !strings.HasPrefix(txt, "…") || !strings.HasSuffix(txt, "xZ") || len([]rune(txt)) >= len(lang) {
		t.Errorf("lang: %q", txt)
	}
	eine := l.e.tafelText(g, "Ag", unit.Sp(14), farbeText, breite, 0, false).groesse.Y
	if s.groesse.Y > eine || s.groesse.X > breite {
		t.Errorf("Größe %v, Breite %d, eine Zeile %d", s.groesse, breite, eine)
	}
	// Beschreibung: ein langer Absatz ohne Umbruch in vier Zeilen
	absatz := strings.Repeat("wort ", 300) + "ENDE"
	_, txt = l.e.tafelTextEnde(g, absatz, unit.Sp(14), farbeText, breite, 4)
	if !strings.HasPrefix(txt, "…") || !strings.HasSuffix(txt, "ENDE") {
		t.Errorf("Absatz: %q…", txt[:min(len(txt), 20)])
	}
}

// F-1645: Ein an gebliebener Schalter schreibt nichts, wenn das Kästchen beim Auslösen nicht gezeichnet war (der
// Aufrufort in der Exporttafel, nicht nur exportAngabenGezeigt selbst).
func TestExportOhneGezeichnetesKaestchen(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	if err := l.e.s.D.LadeEigenschaften(document.Eigenschaften{Titel: "geheimerTitel"}); err != nil {
		t.Fatal(err)
	}
	l.e.metadatenAn = true
	l.taste("E", key.ModShortcut|key.ModShift)
	warteExport(t, l)
	ziel := filepath.Join(t.TempDir(), "aus.png")
	alt := exportDialog
	exportDialog = func(_ context.Context, a portal.Anfrage) (portal.Ergebnis, error) {
		return portal.Ergebnis{URI: "file://" + ziel, Filter: int(export.PNG)}, nil
	}
	t.Cleanup(func() { exportDialog = alt })
	l.e.titel = "aufnahme.png"
	l.e.ex.fokusAuf(ezExportieren)
	l.e.ex.rahmen[ezMetadaten] = image.Rectangle{} // wie nach einem Bild ohne Kästchen
	l.taste(key.NameReturn, 0)
	ende := time.Now().Add(20 * time.Second)
	for time.Now().Before(ende) {
		l.bild()
		if _, err := os.Stat(ziel); err == nil && !l.e.exportOffen {
			break
		}
		time.Sleep(time.Millisecond)
	}
	b, err := os.ReadFile(ziel)
	if err != nil || bytes.Contains(b, []byte("geheimerTitel")) {
		t.Errorf("Datei: %v, Titel drin %v", err, bytes.Contains(b, []byte("geheimerTitel")))
	}
}

// F-1645 in der Web-Tafel: derselbe Aufrufort.
func TestWebExportOhneGezeichnetesKaestchen(t *testing.T) {
	l := neuerWebLauf(t, image.Pt(1200, 800), 160, 120)
	if err := l.e.s.D.LadeEigenschaften(document.Eigenschaften{Titel: "geheimerTitel"}); err != nil {
		t.Fatal(err)
	}
	l.e.metadatenAn = true
	ziel := filepath.Join(t.TempDir(), "aus.jpg")
	alt := exportDialog
	exportDialog = func(_ context.Context, a portal.Anfrage) (portal.Ergebnis, error) {
		return portal.Ergebnis{URI: "file://" + ziel, Filter: a.Aktuell}, nil
	}
	t.Cleanup(func() { exportDialog = alt })
	l.e.titel = "aufnahme.png"
	l.taste("E", key.ModShortcut|key.ModShift|key.ModAlt)
	warteWeb(t, l)
	w := &l.e.web
	w.fokusAuf(wzExportieren)
	w.rahmen[wzMetadaten] = image.Rectangle{}
	l.taste(key.NameReturn, 0)
	ende := time.Now().Add(20 * time.Second)
	for time.Now().Before(ende) {
		l.bild()
		if _, err := os.Stat(ziel); err == nil && !l.e.exportOffen {
			break
		}
		time.Sleep(time.Millisecond)
	}
	b, err := os.ReadFile(ziel)
	if err != nil || bytes.Contains(b, []byte("geheimerTitel")) {
		t.Errorf("Datei: %v, Titel drin %v", err, bytes.Contains(b, []byte("geheimerTitel")))
	}
}

// F-1646: Die Tafel „Properties…“ und die Textzeilen der Einstellungen zeigen bei langem Text das Ende (Aufrufstellen
// von tafelTextEnde, nicht nur die Funktion).
func TestTafelnZeigenTextende(t *testing.T) {
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	l.e.fuehreAus(l.gtx(), aktEigenschaften, true)
	l.setle()
	l.tippe(strings.Repeat("x", 150) + "TITELENDE")
	l.setle()
	if g := l.e.et.rahmen.gezeigt[eigTitel]; !strings.HasPrefix(g, "…") || !strings.HasSuffix(g, "TITELENDE") {
		t.Errorf("Titel gezeigt %q", g)
	}
	l.taste(key.NameEscape, 0)
	l.setle()
	l.e.einstellungenOeffnen(l.gtx())
	l.e.einst.reiter = reiterAllgemein
	autor := slices.IndexFunc(tafelZeilen[:], func(z tafelZeile) bool { return z.schluessel == "author" })
	l.e.einst.wert.Autor = strings.Repeat("y", 190) + "AUTORENDE"
	l.setle()
	if g := l.e.einst.textGezeigt[autor]; !strings.HasPrefix(g, "…") || !strings.HasSuffix(g, "AUTORENDE") {
		t.Errorf("Autor gezeigt %q", g)
	}
}

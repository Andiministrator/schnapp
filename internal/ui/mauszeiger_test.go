// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"errors"
	"image"
	"os"
	"testing"

	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/io/pointer"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/settings"
)

// mauszeigerEintrag ist der Eintrag „Include mouse pointer“ im Menü Datei (ADR-0043 Nachtrag 1 Punkt 2).
func mauszeigerEintrag(t *testing.T, e *editor) menueEintrag {
	t.Helper()
	for _, en := range e.menueEintraegeVon(menueDatei) {
		if en.akt == aktMauszeiger {
			return en
		}
	}
	t.Fatal("Menü Datei ohne „Include mouse pointer“")
	return menueEintrag{}
}

// Ein Klick auf den Eintrag schaltet [capture] cursor in settings.ini um, der Haken folgt; ein zweiter schaltet zurück.
// Eine Datei mit anderen Schlüsseln behält sie.
func TestMauszeigerSchalterSchreibtEinstellung(t *testing.T) {
	p := eigeneEinstellungen(t, "[capture]\ndelay = 3\n")
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	en := mauszeigerEintrag(t, l.e)
	if !en.an || en.aktiv || en.text != i18n.T("Include mouse pointer") {
		t.Fatalf("Eintrag zu Beginn: %+v", en)
	}
	for _, soll := range []bool{true, false} {
		l.e.menueOeffne(menueDatei, false)
		l.bild()
		l.waehleEintrag(t, i18n.T("Include mouse pointer"))
		if l.e.mauszeiger != soll || mauszeigerEintrag(t, l.e).aktiv != soll {
			t.Fatalf("Haken nach dem Klick: %v, soll %v", l.e.mauszeiger, soll)
		}
		w, _ := settings.LadeDatei(p)
		if w.Mauszeiger != soll || w.Verzoegerung != 3 {
			t.Fatalf("settings.ini: cursor %v (soll %v), delay %d", w.Mauszeiger, soll, w.Verzoegerung)
		}
		if l.e.meldung.Fehler {
			t.Fatalf("Meldung als Fehler: %q", l.e.meldung.Text)
		}
		// Die Fußzeile sagt, was geschrieben wurde (F-1351, Kritik #386 K-3).
		soll := i18n.T("The next captures leave out the mouse pointer")
		if w.Mauszeiger {
			soll = i18n.T("The next captures include the mouse pointer where it is when the capture starts")
		}
		if l.e.meldung.Text != soll {
			t.Errorf("Meldung nach dem Schalten auf %v: %q", w.Mauszeiger, l.e.meldung.Text)
		}
	}
}

// Scheitert das Schreiben, bleibt der Haken beim alten Wert und die Fußzeile meldet einen Fehler (Nachtrag 1 Punkt 3).
func TestMauszeigerSchalterFehlerBehaeltWert(t *testing.T) {
	eigeneEinstellungen(t, "")
	alt := schreibeEinstellungen
	schreibeEinstellungen = func(string, []settings.Aenderung) error { return errors.New("kaputt") }
	t.Cleanup(func() { schreibeEinstellungen = alt })
	e := testEditor(t)
	e.schalteMauszeiger()
	if e.mauszeiger {
		t.Error("Haken gesetzt, obwohl das Schreiben scheiterte")
	}
	if !e.meldung.Fehler {
		t.Errorf("keine Fehlermeldung: %q", e.meldung.Text)
	}
}

// Der Editor liest [capture] cursor beim Öffnen; die Einstellungstafel gleicht den Haken beim Speichern an die Datei an,
// auch wenn sie den Schlüssel selbst nicht ändert (Stand eines zweiten Fensters).
func TestMauszeigerAusDateiUndTafel(t *testing.T) {
	p := eigeneEinstellungen(t, "[capture]\ncursor = yes\n")
	d, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, 40, 30)))
	if err != nil {
		t.Fatal(err)
	}
	if e := neuerEditor("t", d, nil, nil); !e.mauszeiger {
		t.Error("[capture] cursor = yes beim Öffnen nicht gelesen")
	}
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	if l.e.mauszeiger {
		t.Fatal("Testeditor beginnt mit Haken")
	}
	l.taste(",", key.ModShortcut)
	if !l.e.einst.offen {
		t.Fatal("Tafel nicht offen")
	}
	l.e.einst.wert.Sprache = "de" // eine andere Änderung
	l.e.einstellungenSpeichern(l.gtx())
	if l.e.einst.offen {
		t.Fatalf("Tafel nicht gespeichert: %q", l.e.einst.fehler)
	}
	if !l.e.mauszeiger {
		t.Error("Haken folgt der Datei nach dem Speichern der Tafel nicht")
	}
	l.taste(",", key.ModShortcut)
	l.e.einst.wert.Mauszeiger = false
	l.e.einstellungenSpeichern(l.gtx())
	if l.e.mauszeiger {
		t.Error("Haken folgt der Tafel nicht (aus)")
	}
	if w, _ := settings.LadeDatei(p); w.Mauszeiger {
		t.Error("Tafel hat cursor nicht geschrieben")
	}
}

// merkeEinstellung nimmt capture.cursor an, aber keinen anderen Schlüssel aus [capture].
func TestMerkeEinstellungMauszeiger(t *testing.T) {
	p := eigeneEinstellungen(t, "")
	if err := merkeEinstellung(settings.Aenderung{Abschnitt: "capture", Schluessel: "delay", Wert: "3"}); !errors.Is(err, errNichtMerkbar) {
		t.Errorf("capture.delay: %v", err)
	}
	if err := merkeEinstellung(settings.Aenderung{Abschnitt: "capture", Schluessel: "cursor", Wert: "yes"}); err != nil {
		t.Fatal(err)
	}
	if w, _ := settings.LadeDatei(p); !w.Mauszeiger {
		t.Error("capture.cursor nicht gemerkt")
	}
}

// Bei offener voller Ansicht der Bibliothek bleibt der Schalter bedienbar (Nachtrag 1 Punkt 4).
func TestMauszeigerInDerBibliothek(t *testing.T) {
	if !bibliothekErlaubt(aktMauszeiger) {
		t.Error("„Include mouse pointer“ bei offener Bibliothek gesperrt")
	}
}

// F-1349 (Kritik #386 K-1): Ein zweites Fenster (nach Strg+N) schaltet um; beim Öffnen des Menüs Datei, per Klick wie
// per Überfahren, liest dieses Fenster den Stand frisch.
func TestMauszeigerMenueLiestFrisch(t *testing.T) {
	p := eigeneEinstellungen(t, "# leer\n")
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	if err := os.WriteFile(p, []byte("[capture]\ncursor = yes\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	l.klick(menueKnopfMitte(l))
	if !l.e.menue.offen || l.e.menue.welches != menueDatei || !l.e.mauszeiger {
		t.Fatalf("Klick auf „Datei“: offen %v, Menü %d, Haken %v", l.e.menue.offen, l.e.menue.welches, l.e.mauszeiger)
	}
	// Über „Bild“ und zurück über „Datei“: das Überfahren liest ebenfalls.
	ueber := func(m int) {
		r := l.e.menue.titelRahmen[m]
		q := r.Min.Add(r.Max).Div(2)
		l.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: f32.Pt(float32(q.X), float32(q.Y))})
		l.setle()
	}
	ueber(menueBild)
	if err := os.WriteFile(p, []byte("[capture]\ncursor = no\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	ueber(menueDatei)
	if l.e.menue.welches != menueDatei || l.e.mauszeiger {
		t.Errorf("Überfahren von „Datei“: Menü %d, Haken %v", l.e.menue.welches, l.e.mauszeiger)
	}
}

// F-1350 (Kritik #386 K-2): Speichern der Tafel ohne Änderung holt einen von außen geänderten Stand; ein gescheitertes
// Speichern lässt den Haken stehen.
func TestMauszeigerTafelOhneAenderungUndFehler(t *testing.T) {
	p := eigeneEinstellungen(t, "# leer\n")
	l := neuerMenueLauf(t, image.Pt(1200, 800))
	l.taste(",", key.ModShortcut)
	if err := os.WriteFile(p, []byte("[capture]\ncursor = yes\n"), 0o600); err != nil { // zweites Fenster, Tafel offen
		t.Fatal(err)
	}
	l.e.einstellungenSpeichern(l.gtx())
	if l.e.einst.offen || !l.e.mauszeiger {
		t.Fatalf("Speichern ohne Änderung: offen %v, Haken %v", l.e.einst.offen, l.e.mauszeiger)
	}
	alt := schreibeEinstellungen
	schreibeEinstellungen = func(string, []settings.Aenderung) error { return errors.New("kaputt") }
	t.Cleanup(func() { schreibeEinstellungen = alt })
	l.taste(",", key.ModShortcut)
	l.e.einst.wert.Mauszeiger = false
	l.e.einstellungenSpeichern(l.gtx())
	if !l.e.einst.offen || !l.e.mauszeiger {
		t.Errorf("gescheitertes Speichern: offen %v, Haken %v", l.e.einst.offen, l.e.mauszeiger)
	}
}

// F-1354 (Kritik #386 K-6): Ein Titelmenü mit eingeschaltetem Schalter beginnt auch im niedrigen Fenster oben; zum
// aktiven Eintrag rollen nur Listen mit einer Wahl (Auswahllisten, Menü Werkzeuge).
func TestMauszeigerMenueBeginntOben(t *testing.T) {
	eigeneEinstellungen(t, "[capture]\ncursor = yes\n")
	l := neuerMenueLauf(t, image.Pt(900, 150))
	l.klick(menueKnopfMitte(l))
	l.setle()
	if !l.e.menue.offen || !l.e.mauszeiger || l.e.menue.rollMax <= 0 {
		t.Fatalf("Vorbedingung: offen %v, Haken %v, rollMax %d", l.e.menue.offen, l.e.mauszeiger, l.e.menue.rollMax)
	}
	if l.e.menue.rollen != 0 {
		t.Errorf("Menü Datei gerollt: %d", l.e.menue.rollen)
	}
}

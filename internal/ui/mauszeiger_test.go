// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"errors"
	"image"
	"testing"

	"gioui.org/io/key"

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
	}
	if l.e.meldung.Text != i18n.T("The next captures leave out the mouse pointer") {
		t.Errorf("Meldung nach dem Ausschalten: %q", l.e.meldung.Text)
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

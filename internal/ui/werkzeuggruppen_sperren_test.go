// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gioui.org/io/key"
	"gioui.org/io/pointer"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/i18n"
	"github.com/Andiministrator/schnapp/internal/settings"
)

// Sperren und Nebenwege der Werkzeugleiste (ADR-0031 Nachträge 20 und 21, Kritik #223 V-1, F-1433).

// leertaste drückt und löst die Leertaste (Gio löst einen Knopf mit Fokus beim Loslassen aus).
func (l *menueLauf) leertaste() {
	l.r.Queue(key.Event{Name: key.NameSpace, State: key.Press})
	l.setle()
	l.r.Queue(key.Event{Name: key.NameSpace, State: key.Release})
	l.setle()
}

// Hinter der Übersicht F1 und der Einstellungstafel wirken Zeilen, Überschriften und der Umschalter «/» der
// ausgeklappten Leiste auch mit Fokus nicht (Klasse F-1321/F-257); geschrieben wird dabei nichts.
func TestWerkzeugleisteHinterTafelOhneWirkung(t *testing.T) {
	for _, hinter := range []string{"Übersicht", "Tafel"} {
		t.Run(hinter, func(t *testing.T) {
			l := wlLauf(t, image.Pt(1200, 800))
			l.e.schalteWerkzeugnamen()
			l.setle()
			pfad, _ := settings.Pfad()
			vorher, _ := os.ReadFile(pfad)
			for _, ziel := range []any{&l.e.wl.zeile[canvas.WerkzeugEllipse], &l.e.wl.kopf[gruppeLupe], &l.e.wl.umschalter} {
				l.fokusiere(ziel)
				if hinter == "Übersicht" {
					l.e.hilfeOffen = true
				} else {
					l.e.einst.offen = true
				}
				l.setle()
				l.leertaste()
				l.e.hilfeOffen, l.e.einst.offen = false, false
				l.setle()
			}
			if l.e.s.Werkzeug == canvas.WerkzeugEllipse || l.e.wl.zu[gruppeLupe] || !l.e.wl.namen {
				t.Errorf("hinter der %s: Werkzeug %v, Lupe zu %v, Namen %v", hinter, l.e.s.Werkzeug, l.e.wl.zu[gruppeLupe],
					l.e.wl.namen)
			}
			if jetzt, _ := os.ReadFile(pfad); string(jetzt) != string(vorher) {
				t.Errorf("settings.ini geändert: %q → %q", vorher, jetzt)
			}
			// Gegenprobe: ohne Tafel wirkt dieselbe Taste.
			l.fokusiere(&l.e.wl.zeile[canvas.WerkzeugEllipse])
			l.leertaste()
			if l.e.s.Werkzeug != canvas.WerkzeugEllipse {
				t.Errorf("Gegenprobe: Leertaste an der Zeile wählt nicht (%v)", l.e.s.Werkzeug)
			}
		})
	}
}

// Während des Speicherns öffnen weder Rechtsklick noch langer Druck die Varianten; „Add margin“ und die Einträge von
// „Image size …“ sind grau (ADR-0020 Nachtrag 6).
func TestWerkzeugleisteWaehrendDesSpeicherns(t *testing.T) {
	l := wlLauf(t, image.Pt(1200, 800))
	v := neuerSperrSpeicher()
	l.e.speichern = v.speichern
	l.e.wecker = canvas.NeuerWecker(func() {}, weckTakt, weckGrenze)
	defer l.e.wecker.Ende()
	l.e.s.SetzeWerkzeug(canvas.WerkzeugKasten)
	l.zug(image.Pt(22, 18), image.Pt(34, 27))
	l.e.wl.variante = gruppeZuschneiden
	if en := l.e.variantenListe(); !en[3].an {
		t.Fatalf("Kontrolle: „Add margin“ grau ohne Speichern")
	}
	if en := l.e.bildgroesseListe(); !en[len(en)-1].an || !en[len(en)-2].an { // „50%“ und „Image size…“
		t.Fatalf("Kontrolle: Bildgröße %+v", en)
	}
	l.taste("S", key.ModShortcut)
	if !l.e.s.SpeichernLaeuft() {
		t.Fatal("Speichern läuft nicht")
	}
	l.rechtsklick(mittenPunkt(l.e.wl.knopfRahmen[gruppeForm]))
	if l.e.menue.offen {
		t.Error("Rechtsklick öffnet die Varianten während des Speicherns")
		l.taste(key.NameEscape, 0)
	}
	p := mittenPunkt(l.e.wl.knopfRahmen[gruppeUnkenntlich])
	l.maus(pointer.Move, p, 0)
	l.setle()
	l.maus(pointer.Press, p, pointer.ButtonPrimary)
	l.setle()
	l.jetzt = l.jetzt.Add(2 * variantenDruckZeit)
	l.setle()
	if l.e.menue.offen {
		t.Error("langer Druck öffnet die Varianten während des Speicherns")
	}
	l.maus(pointer.Release, p, 0)
	l.setle()
	l.e.wl.variante = gruppeZuschneiden
	if en := l.e.variantenListe(); en[3].an {
		t.Error("„Add margin“ während des Speicherns an")
	}
	for _, en := range l.e.bildgroesseListe() {
		if en.an {
			t.Errorf("%q während des Speicherns an", en.text)
		}
	}
	close(v.frei)
	l.warteBis(t, "Speichern", func() bool { return !l.e.s.SpeichernLaeuft() })
}

// Nummer und Stempel haben keine Varianten: auch ein langer Druck öffnet keine Liste, und das Loslassen wählt das
// Werkzeug (WL15 deckt nur den Rechtsklick).
func TestLangerDruckOhneVarianten(t *testing.T) {
	l := wlLauf(t, image.Pt(1200, 800))
	for _, g := range []int{gruppeNummer, gruppeStempel} {
		p := mittenPunkt(l.e.wl.knopfRahmen[g])
		l.maus(pointer.Move, p, 0)
		l.setle()
		l.maus(pointer.Press, p, pointer.ButtonPrimary)
		l.setle()
		l.jetzt = l.jetzt.Add(2 * variantenDruckZeit)
		l.setle()
		if l.e.menue.offen {
			t.Errorf("Gruppe %d: langer Druck öffnet eine Liste", g)
			l.taste(key.NameEscape, 0)
		}
		l.maus(pointer.Release, p, 0)
		l.setle()
		if l.e.s.Werkzeug != werkzeugGruppen[g].werkzeuge[0] {
			t.Errorf("Gruppe %d: Loslassen wählt %v", g, l.e.s.Werkzeug)
		}
	}
}

// Ein Import übernimmt [toolbar] sofort (Nachtrag 20 Punkt 5); die gezeigten Varianten bleiben.
func TestArchivImportUebernimmtWerkzeugleiste(t *testing.T) {
	l := neuerArchivLauf(t, "[capture]\ndelay = 3\n")
	l.e.s.SetzeWerkzeug(canvas.WerkzeugLinie)
	l.setle()
	schreibeArchiv(t, l.ziel, map[string]string{"settings.ini": "[toolbar]\nnames = yes\nopen-redact = no\n"})
	l.e.archivImportStarten()
	l.warteDialog(t)
	if l.e.einst.arch.vor == nil {
		t.Fatalf("keine Vorschau: %q", l.e.einst.fehler)
	}
	l.e.archivImportieren(false)
	if l.e.einst.arch.vor != nil {
		t.Fatalf("nicht importiert: %q", l.e.einst.fehler)
	}
	if !l.e.wl.namen || !l.e.wl.zu[gruppeUnkenntlich] || l.e.wl.zu[gruppeLinie] {
		t.Errorf("Leiste nach dem Import: Namen %v, zu %v", l.e.wl.namen, l.e.wl.zu)
	}
	if l.e.wl.gezeigt[gruppeLinie] != canvas.WerkzeugLinie {
		t.Errorf("gezeigte Variante verloren: %v", l.e.wl.gezeigt[gruppeLinie])
	}
}

// Scheitert das Merken in settings.ini, bleibt die Ansicht und die Fußzeile sagt es (Nachtrag 20 Punkt 5).
func TestWerkzeugleisteMerkenScheitert(t *testing.T) {
	l := wlLauf(t, image.Pt(1200, 800))
	datei := filepath.Join(t.TempDir(), "keinordner")
	if err := os.WriteFile(datei, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_CONFIG_HOME", datei) // ein Ordner, der eine Datei ist: Schreiben scheitert
	l.klick(mittenPunkt(l.e.wl.umschalterRahmen))
	if !l.e.wl.namen {
		t.Fatal("ausgeklappt trotz Schreibfehler nicht")
	}
	vorn := strings.SplitN(i18n.T("Could not remember the setting: %v"), "%", 2)[0]
	if !strings.HasPrefix(l.e.meldung.Text, vorn) {
		t.Errorf("Fußzeile: %q", l.e.meldung.Text)
	}
}

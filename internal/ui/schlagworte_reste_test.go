// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"gioui.org/io/key"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/libview"
)

// Reste der Prüfung 29.11. zu Schlagworten mehrerer (F-1147, ADR-0036 Zusatz Karte #373 Punkt 9).

// bibViele öffnet die Ansicht mit n Aufnahmen in einem niedrigen Fenster, damit das Raster rollt.
func bibViele(t *testing.T, n int) *leistenLauf {
	t.Helper()
	l := bibLauf(t, n)
	l.bibRuhig()
	if l.e.bibl.r.RollMax(l.e.bibl.masse) == 0 {
		t.Fatal("Raster rollt nicht: Fenster zu groß für den Test")
	}
	return l
}

// K-5: Das Rad rollt die Ansicht auch bei offenem Feld; jede Taste und jedes getippte Zeichen holt die Kachel mit dem
// Feld zurück ins Bild, damit niemand blind schreibt.
func TestSchlagwortFeldRolltZurueck(t *testing.T) {
	l := bibViele(t, 30)
	b := &l.e.bibl
	b.r.SetzeFokus(0)
	b.r.Zeige(0, b.masse)
	l.taste(key.NameF2, 0)
	if b.bearbeite == "" {
		t.Fatal("Feld nicht offen")
	}
	oben := b.r.Rollen(b.masse)
	b.r.Rad(float32(b.r.RollMax(b.masse)), b.masse) // ganz nach unten
	if b.r.Rollen(b.masse) == oben {
		t.Fatal("Rad rollt nicht")
	}
	l.tippe("a")
	if b.r.Rollen(b.masse) != oben {
		t.Errorf("Tippen: Rollen %d, Feld bei %d", b.r.Rollen(b.masse), oben)
	}
	b.r.Rad(float32(b.r.RollMax(b.masse)), b.masse)
	l.taste(key.NameDeleteBackward, 0)
	if b.r.Rollen(b.masse) != oben || b.worte != "" {
		t.Errorf("Rücktaste: Rollen %d, Eingabe %q", b.r.Rollen(b.masse), b.worte)
	}
	l.taste(key.NameEscape, 0)
}

// K-6.7: Menü Bearbeiten → „Edit keywords“ bei offenem Feld lässt die Eingabe stehen (vorher: neu begonnen, leer bzw.
// mit den gespeicherten Schlagworten).
func TestSchlagwortMenueLeertEingabeNicht(t *testing.T) {
	for _, mehrere := range []bool{false, true} {
		l := bibLauf(t, 3)
		b := &l.e.bibl
		if mehrere {
			l.klickMit(l.bibKachel(0), key.ModShortcut)
			l.klickMit(l.bibKachel(2), key.ModShortcut)
		}
		b.r.SetzeFokus(2)
		l.taste(key.NameF2, 0)
		l.tippe("halb")
		vorher := b.worte
		b.ziel = bibZielSuche
		l.e.bibSchlagworteBeginnen() // wie aktBibSchlagworte aus dem Menü
		if b.worte != vorher || b.bearbeite != l.rel(2) || b.ziel != bibZielRaster || (b.mehrere != nil) != mehrere {
			t.Errorf("mehrere %v: Eingabe %q (vorher %q), Feld %q, Ziel %v, Menge %v", mehrere, b.worte, vorher,
				b.bearbeite, b.ziel, b.mehrere)
		}
		l.taste(key.NameEscape, 0)
	}
}

// K-6.5 und QK2: Der Eintrag „Edit keywords of N captures“ zählt ohne die offene und ist grau, wenn nur die offene
// markiert ist oder die Bibliothek arbeitet.
func TestSchlagwortKontextZaehltOhneOffene(t *testing.T) {
	l := bibLauf(t, 3)
	b := &l.e.bibl
	eintrag := func() *menueEintrag {
		t.Helper()
		for _, en := range l.e.vorschauEintraegeRoh() {
			if en.akt == aktVorschauSchlagworte {
				return &en
			}
		}
		return nil
	}
	for _, i := range []int{0, 1, 2} { // 1 ist die offene
		l.klickMit(l.bibKachel(i), key.ModShortcut)
	}
	l.e.kontext.inLeiste, l.e.kontext.vorschau, l.e.kontext.mehrere = false, l.rel(0), l.e.vorschauMarkiert()
	if en := eintrag(); en == nil || !strings.Contains(en.text, "2 captures") || !en.an {
		t.Fatalf("drei markiert, eine offen: %+v", en)
	}
	b.arbeitLaeuft = true
	if en := eintrag(); en == nil || en.an {
		t.Errorf("Bibliothek arbeitet: %+v", en)
	}
	b.arbeitLaeuft = false
	l.klickMit(l.bibKachel(0), key.ModShortcut)
	l.klickMit(l.bibKachel(2), key.ModShortcut)        // nur noch die offene markiert
	l.e.kontext.mehrere = []string{l.rel(1), l.rel(1)} // die Liste kennt den Zweig „mehrere“ ab zwei
	if en := eintrag(); en == nil || en.an || !strings.Contains(en.text, "0 captures") {
		t.Errorf("nur die offene: %+v", en)
	}
}

// QK3: Jede Aufnahme geht über UmDatei (die Rettungskopie bleibt anwendbar, F-703), mit ihrem vollen Pfad.
func TestSchlagworteMehrereUeberUmDatei(t *testing.T) {
	l := bibLauf(t, 3)
	b := &l.e.bibl
	var gesehen []string
	altUm := l.e.bib.UmDatei
	l.e.bib.UmDatei = func(pfad string, f func() error) error {
		gesehen = append(gesehen, pfad) // nur die Arbeit ruft, nacheinander
		return f()
	}
	t.Cleanup(func() { l.e.bib.UmDatei = altUm })
	l.klickMit(l.bibKachel(0), key.ModShortcut)
	l.klickMit(l.bibKachel(2), key.ModShortcut)
	b.r.SetzeFokus(2)
	l.taste(key.NameF2, 0)
	l.tippe("neu")
	l.taste(key.NameReturn, 0)
	l.bibRuhig()
	if len(gesehen) != 2 || !strings.HasSuffix(gesehen[0], l.rel(0)) || !strings.HasSuffix(gesehen[1], l.rel(2)) {
		t.Errorf("UmDatei mit %q", gesehen)
	}
}

// QK4: Nach dem Schreiben vergisst der Vorschauspeicher die Bilder der Aufnahmen (sie sind neu geschrieben).
func TestSchlagworteMehrereVergisstVorschauen(t *testing.T) {
	l := bibLauf(t, 3)
	l.bibRuhig()
	v := l.e.unten.v
	if v == nil {
		t.Fatal("kein Vorschauspeicher")
	}
	l.warte(func() bool { _, z := v.Bild(l.rel(0)); return z != libview.Laedt })
	l.e.schlagworteMehrereFertig(bibArbeit{worteMehrere: true, rels: []string{l.rel(0)}, anzahl: 1})
	if _, z := v.Bild(l.rel(0)); z != libview.Laedt {
		t.Errorf("Vorschau nach dem Schreiben nicht vergessen: Zustand %v", z)
	}
	l.bibRuhig()
}

// QK5: Das Feld für mehrere nimmt den Tastaturfokus ins Raster, auch wenn er im Suchfeld stand (Kontextmenü).
func TestSchlagworteMehrereZielRaster(t *testing.T) {
	l := bibLauf(t, 3)
	b := &l.e.bibl
	b.ziel = bibZielSuche
	if !l.e.bibSchlagworteMehrereBeginnen(2, []string{l.rel(0), l.rel(2)}) || b.ziel != bibZielRaster {
		t.Errorf("Ziel %v", b.ziel)
	}
	l.taste(key.NameEscape, 0)
}

// QK6: Scheitern alle, nennt die Meldung „2 of 2“ als Fehler und keine gespeicherte.
func TestSchlagworteMehrereAlleGescheitert(t *testing.T) {
	l := bibLauf(t, 3)
	b := &l.e.bibl
	l.klickMit(l.bibKachel(0), key.ModShortcut)
	l.klickMit(l.bibKachel(2), key.ModShortcut)
	b.r.SetzeFokus(2)
	l.taste(key.NameF2, 0)
	for _, i := range []int{0, 2} {
		if err := os.Remove(l.pfade[i]); err != nil {
			t.Fatal(err)
		}
	}
	l.tippe("y")
	l.taste(key.NameReturn, 0)
	l.bibRuhig()
	m := l.e.meldung
	if !strings.Contains(m.Text, "Could not save keywords for 2 of 2") || strings.Contains(m.Text, "saved for") || !m.Fehler {
		t.Errorf("Meldung %+v", m)
	}
}

// V-4: Die Rückfrage verdrängt eine haltende Meldung (hier: nur das Fenster hält die Kopie); endet sie, ob vergessen
// oder abgelaufen, steht jene wieder und hält.
func TestRueckfrageGibtHaltendeMeldungZurueck(t *testing.T) {
	for _, ablauf := range []bool{false, true} {
		l := bibLauf(t, 3)
		b := &l.e.bibl
		mitWorteSchwelle(t, 2)
		jetzt := time.Date(2026, 11, 24, 18, 0, 0, 0, time.UTC)
		leisteUhr = func() time.Time { return jetzt }
		l.e.fensterHaeltKopie = true
		l.e.meldeHaltend(haltFenster, "Fenster hält die Kopie", true)
		l.klickMit(l.bibKachel(0), key.ModShortcut)
		l.klickMit(l.bibKachel(2), key.ModShortcut)
		b.r.SetzeFokus(2)
		l.taste(key.NameF2, 0)
		l.tippe("neu")
		l.taste(key.NameReturn, 0)
		if l.e.meldungHaelt != haltRueckfrage {
			t.Fatalf("ablauf %v: keine Rückfrage: %+v", ablauf, l.e.meldung)
		}
		if ablauf {
			jetzt = jetzt.Add(11 * time.Second)
			l.setle()
		} else {
			l.taste(key.NameEscape, 0) // Esc schließt das Feld und vergisst die Rückfrage
		}
		if l.e.meldungHaelt != haltFenster || l.e.meldung.Text != "Fenster hält die Kopie" {
			t.Errorf("ablauf %v: Meldung %+v, hält %v", ablauf, l.e.meldung, l.e.meldungHaelt)
		}
		if b.rueckfrage.vorherHalt != keinHalt {
			t.Errorf("ablauf %v: Merker bleibt", ablauf)
		}
	}
}

// V-4 Gegenprobe: Ohne verdrängte Meldung sagt der Ablauf weiter „Not confirmed“; eine verdrängte, die nicht mehr gilt
// (Dokument geändert), kommt nicht zurück.
func TestRueckfrageOhneHaltendeMeldung(t *testing.T) {
	l := bibLauf(t, 3)
	b := &l.e.bibl
	mitWorteSchwelle(t, 2)
	jetzt := time.Date(2026, 11, 24, 18, 0, 0, 0, time.UTC)
	leisteUhr = func() time.Time { return jetzt }
	l.e.melde("gewöhnlich", false)
	l.klickMit(l.bibKachel(0), key.ModShortcut)
	l.klickMit(l.bibKachel(2), key.ModShortcut)
	b.r.SetzeFokus(2)
	l.taste(key.NameF2, 0)
	l.tippe("neu")
	l.taste(key.NameReturn, 0)
	jetzt = jetzt.Add(11 * time.Second)
	l.setle()
	if !strings.Contains(l.e.meldung.Text, "Not confirmed") || l.e.meldungHaelt != keinHalt {
		t.Errorf("Meldung %+v, hält %v", l.e.meldung, l.e.meldungHaelt)
	}
}

// V-4 Gegenprobe: Eine verdrängte haltende Meldung, die inzwischen nicht mehr gilt (anderer Dokumentstand), kommt nach
// dem Ablauf nicht zurück; die Fußzeile sagt „Not confirmed“.
func TestRueckfrageVerdraengteUngueltig(t *testing.T) {
	l := bibLauf(t, 3)
	b := &l.e.bibl
	mitWorteSchwelle(t, 2)
	jetzt := time.Date(2026, 11, 24, 18, 0, 0, 0, time.UTC)
	leisteUhr = func() time.Time { return jetzt }
	l.e.meldeHaltend(haltHinweis, "Hinweis beim Speichern", false)
	l.klickMit(l.bibKachel(0), key.ModShortcut)
	l.klickMit(l.bibKachel(2), key.ModShortcut)
	b.r.SetzeFokus(2)
	l.taste(key.NameF2, 0)
	l.tippe("neu")
	l.taste(key.NameReturn, 0)
	if b.rueckfrage.vorherHalt != haltHinweis {
		t.Fatalf("verdrängte Meldung nicht gemerkt: %v", b.rueckfrage.vorherHalt)
	}
	if _, err := l.e.s.D.Hinzufuegen(document.Kasten{Bereich: document.R(document.Pt(1, 1), document.Pt(5, 5))}); err != nil {
		t.Fatal(err)
	}
	jetzt = jetzt.Add(11 * time.Second)
	l.setle()
	if !strings.Contains(l.e.meldung.Text, "Not confirmed") || l.e.meldungHaelt != keinHalt {
		t.Errorf("Meldung %+v, hält %v", l.e.meldung, l.e.meldungHaelt)
	}
}

// Kritik 7318134 K-1: Übernimmt ein anderes Programm die Zwischenablage während der Rückfrage, kommt die
// Fenster-Warnung danach nicht zurück (sie wäre falsch).
func TestRueckfrageFensterWarnungVeraltet(t *testing.T) {
	l := bibLauf(t, 3)
	b := &l.e.bibl
	mitWorteSchwelle(t, 2)
	jetzt := time.Date(2026, 11, 24, 18, 0, 0, 0, time.UTC)
	leisteUhr = func() time.Time { return jetzt }
	l.e.fensterHaeltKopie = true
	if !l.e.fensterWarnen() {
		t.Fatal("keine Fenster-Warnung")
	}
	l.klickMit(l.bibKachel(0), key.ModShortcut)
	l.klickMit(l.bibKachel(2), key.ModShortcut)
	b.r.SetzeFokus(2)
	l.taste(key.NameF2, 0)
	l.tippe("neu")
	l.taste(key.NameReturn, 0)
	if l.e.meldungHaelt != haltRueckfrage {
		t.Fatalf("keine Rückfrage: %+v", l.e.meldung)
	}
	zwischenablageUebernommen.Store(true)
	l.e.zwischenablageUebernommenMelden()
	if l.e.fensterHaeltKopie {
		t.Fatal("Merker nicht zurückgenommen")
	}
	jetzt = jetzt.Add(11 * time.Second)
	l.setle()
	if l.e.meldungHaelt == haltFenster || !strings.Contains(l.e.meldung.Text, "Not confirmed") {
		t.Errorf("hält %v, Meldung %q", l.e.meldungHaelt, l.e.meldung.Text)
	}
}

// Kritik 7318134 K-2: Auch die Rückfrage des Papierkorbs gibt die verdrängte Meldung zurück; eine Rückfrage, die eine
// andere Meldung schon abgelöst hat, holt beim Ablauf nichts zurück.
func TestRueckfragePapierkorbGibtZurueck(t *testing.T) {
	l := bibLauf(t, 3)
	jetzt := time.Date(2026, 11, 24, 18, 0, 0, 0, time.UTC)
	leisteUhr = func() time.Time { return jetzt }
	alt := papierkorbRueckfrageAb
	papierkorbRueckfrageAb = 2
	t.Cleanup(func() { papierkorbRueckfrageAb = alt })
	l.e.fensterHaeltKopie = true
	l.e.meldeHaltend(haltFenster, "Fenster hält die Kopie", true)
	if l.e.papierkorbBestaetigt([]string{"a", "b"}) {
		t.Fatal("ohne Rückfrage bestätigt")
	}
	l.e.melde("etwas anderes", false)
	jetzt = jetzt.Add(11 * time.Second)
	l.setle()
	if l.e.meldungHaelt != keinHalt || l.e.meldung.Text != "etwas anderes" {
		t.Errorf("abgelöste Rückfrage: hält %v, Meldung %q", l.e.meldungHaelt, l.e.meldung.Text)
	}
	l.e.meldeHaltend(haltFenster, "Fenster hält die Kopie", true)
	l.e.papierkorbBestaetigt([]string{"a", "b"})
	if l.e.meldungHaelt != haltRueckfrage {
		t.Fatalf("keine Rückfrage: %+v", l.e.meldung)
	}
	jetzt = jetzt.Add(11 * time.Second)
	l.setle()
	if l.e.meldungHaelt != haltFenster || l.e.meldung.Text != "Fenster hält die Kopie" {
		t.Errorf("Papierkorb-Rückfrage: hält %v, Meldung %q", l.e.meldungHaelt, l.e.meldung.Text)
	}
}

// Kritik 7318134 K-5: Ist beim bestätigenden Enter keine Aufnahme mehr übrig, vergisst das Schließen des Felds auch
// die Rückfrage.
func TestSchlagworteRueckfrageLeereMenge(t *testing.T) {
	l := bibLauf(t, 3)
	b := &l.e.bibl
	mitWorteSchwelle(t, 2)
	jetzt := time.Date(2026, 11, 24, 18, 0, 0, 0, time.UTC)
	leisteUhr = func() time.Time { return jetzt }
	l.klickMit(l.bibKachel(0), key.ModShortcut)
	l.klickMit(l.bibKachel(2), key.ModShortcut)
	b.r.SetzeFokus(2)
	l.taste(key.NameF2, 0)
	l.tippe("neu")
	l.taste(key.NameReturn, 0)
	if b.rueckfrage.rels == nil {
		t.Fatal("keine Rückfrage")
	}
	b.r.Markierung().Leere()
	jetzt = jetzt.Add(time.Second)
	l.taste(key.NameReturn, 0)
	if b.rueckfrage.rels != nil || b.rueckfrage.worte || b.bearbeite != "" {
		t.Errorf("Rückfrage bleibt: %+v, Feld %q", b.rueckfrage, b.bearbeite)
	}
}

// Kritik 7318134 K-4: Punkt nach dem Fehlergrund vor dem Folgesatz, Einzahl bei einer Aufnahme.
func TestSchlagworteMehrereMeldungSatzbau(t *testing.T) {
	l := bibLauf(t, 3)
	l.bibRuhig()
	l.e.schlagworteMehrereFertig(bibArbeit{worteMehrere: true, rels: []string{"a", "b"}, anzahl: 1, fehlgeschlagen: 1,
		err: errors.New("library: Platte voll"), offenBleibt: true})
	if !strings.Contains(l.e.meldung.Text, "voll. The open capture was left out.") {
		t.Errorf("Satzgrenze: %q", l.e.meldung.Text)
	}
	l.e.schlagworteMehrereFertig(bibArbeit{worteMehrere: true, rels: []string{"a"}, fehlgeschlagen: 1,
		err: errors.New("library: Platte voll.")})
	if !strings.Contains(l.e.meldung.Text, "for 1 of 1 capture: ") || strings.Contains(l.e.meldung.Text, "..") {
		t.Errorf("Einzahl/Punkt: %q", l.e.meldung.Text)
	}
	l.e.schlagworteMehrereFertig(bibArbeit{worteMehrere: true, rels: []string{"a"}, abgebrochen: true})
	if !strings.Contains(l.e.meldung.Text, "Stopped after 0 of 1 capture;") {
		t.Errorf("Abbruch Einzahl: %q", l.e.meldung.Text)
	}
}

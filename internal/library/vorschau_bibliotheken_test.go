// SPDX-License-Identifier: GPL-3.0-or-later

package library

import (
	"bytes"
	"image"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/fileformat"
)

// F-1747 (ADR-0016 Nachtrag 15, Kritik Abschluss S20 A-1): Liegt die voreingestellte Ablage in einer eingestellten
// (`[library] folder = ~/Pictures`), zeigen beide Bibliotheken dieselbe Datei. Sie teilen sich ihr Vorschaubild:
// Schwärzen über die eine erneuert es, der Papierkorb über die eine entfernt es. Vorher hatte jede Bibliothek ihr
// eigenes, und das ungeschwärzte der anderen blieb bytegleich liegen.
func TestVorschauGeteiltZwischenBibliotheken(t *testing.T) {
	env, heim := umgebung(t, nil)
	o1, err := OrteAus(env)
	if err != nil {
		t.Fatal(err)
	}
	b1 := Neu(o1)
	b1.Zone = time.UTC
	e1 := ablegen(t, b1, fileformat.Metadaten{Erstellt: zeit("2026-11-19T12:35:12Z")})
	v1 := b1.VorschauPfad(e1.Pfad)
	alt, err := os.ReadFile(v1)
	if err != nil {
		t.Fatal(err)
	}
	o2, err := OrteMit(env, filepath.Join(heim, "Pictures"), "")
	if err != nil {
		t.Fatal(err)
	}
	b2 := Neu(o2)
	b2.Zone = time.UTC
	if _, err := b2.Neuaufbau(); err != nil {
		t.Fatal(err)
	}
	g, err := b2.Laden()
	if err != nil || len(g.Eintraege) != 1 {
		t.Fatalf("Laden der zweiten Bibliothek: %v %+v", err, g)
	}
	rel2 := g.Eintraege[0].Pfad
	if rel2 == e1.Pfad {
		t.Fatalf("Pfad in der umfassenden Bibliothek gleich dem der voreingestellten (%s): Probe greift nicht", rel2)
	}
	if v2 := b2.VorschauPfad(rel2); v2 != v1 {
		t.Fatalf("zwei Vorschaubilder für dieselbe Datei: %s gegen %s", v2, v1)
	}
	st, err := StandVon(filepath.Join(o2.Ablage, filepath.FromSlash(rel2)))
	if err != nil {
		t.Fatal(err)
	}
	schwarz := image.NewNRGBA(image.Rect(0, 0, 40, 30))
	for i := 3; i < len(schwarz.Pix); i += 4 {
		schwarz.Pix[i] = 255
	}
	d, err := document.Neu(schwarz)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := b2.Speichern(rel2, st, d, schwarz); err != nil {
		t.Fatalf("Speichern: %v", err)
	}
	if neu, err := os.ReadFile(v1); err == nil && bytes.Equal(alt, neu) {
		t.Errorf("Vorschaubild der voreingestellten Bibliothek zeigt nach dem Speichern über die zweite den alten Stand")
	}
	if _, err := b2.InPapierkorb(rel2, time.Now()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(v1); err == nil {
		t.Errorf("nach dem Papierkorb über die zweite Bibliothek liegt das Vorschaubild der ersten noch: %s", v1)
	}
}

// F-1747: Eine Ablage außerhalb der voreingestellten nimmt denselben Vorschau-Ordner, geschlüsselt nach dem absoluten
// Pfad. Wer zurückwechselt, findet die Bilder der voreingestellten Bibliothek unter ihren alten Namen; der Abgleich der
// aktiven Bibliothek räumt die Vorschaubilder einer verlassenen, die keiner Aufnahme mehr gehören.
func TestVorschauEigeneAblageImGemeinsamenOrdner(t *testing.T) {
	env, heim := umgebung(t, nil)
	o1, err := OrteAus(env)
	if err != nil {
		t.Fatal(err)
	}
	o2, err := OrteMit(env, filepath.Join(heim, "Aufnahmen"), "")
	if err != nil {
		t.Fatal(err)
	}
	if o2.Vorschau != o1.Vorschau {
		t.Fatalf("eigener Vorschau-Ordner %s statt des gemeinsamen %s", o2.Vorschau, o1.Vorschau)
	}
	b1, b2 := Neu(o1), Neu(o2)
	b1.Zone, b2.Zone = time.UTC, time.UTC
	if b1.VorschauPfad("2026-11/a.png") == b2.VorschauPfad("2026-11/a.png") {
		t.Fatal("gleicher relativer Pfad in zwei getrennten Bibliotheken ergibt dasselbe Vorschaubild")
	}
	e1 := ablegen(t, b1, fileformat.Metadaten{Erstellt: zeit("2026-11-19T08:00:00Z")})
	e2 := ablegen(t, b2, fileformat.Metadaten{Erstellt: zeit("2026-11-20T08:00:00Z")})
	v2 := b2.VorschauPfad(e2.Pfad)
	if _, err := os.Stat(v2); err != nil {
		t.Fatal(err)
	}
	// Die Aufnahme verschwindet von außen; die verlassene Bibliothek wird nie mehr abgeglichen.
	if err := os.Remove(filepath.Join(o2.Ablage, filepath.FromSlash(e2.Pfad))); err != nil {
		t.Fatal(err)
	}
	verwaist, err := b1.VerwaisteVorschauen()
	if err != nil {
		t.Fatal(err)
	}
	gefunden := false
	for _, p := range verwaist {
		gefunden = gefunden || p == v2
	}
	for _, p := range verwaist {
		if p == b1.VorschauPfad(e1.Pfad) {
			t.Errorf("Abgleich hält das Vorschaubild einer vorhandenen Aufnahme für verwaist: %s", p)
		}
	}
	if !gefunden {
		t.Errorf("Abgleich der voreingestellten Bibliothek übergeht das Vorschaubild der verlassenen: %s nicht in %v", v2, verwaist)
	}
}

// F-1755 (Kritik Abschluss S20 A-7): In der umfassenden Bibliothek sind die Agenten-Aufnahmen der voreingestellten
// Ablage (`schnapp/agents/…`) Agenten-Aufnahmen: OhneAgenten blendet sie aus.
func TestAgentenAufnahmeInUmfassenderBibliothek(t *testing.T) {
	env, heim := umgebung(t, nil)
	o1, err := OrteAus(env)
	if err != nil {
		t.Fatal(err)
	}
	d := neuesDokument(t, 40, 30)
	if _, err := Neu(o1).AblegenAgent(d, d.Original(), fileformat.Metadaten{}); err != nil {
		t.Fatal(err)
	}
	o2, err := OrteMit(env, filepath.Join(heim, "Pictures"), "")
	if err != nil {
		t.Fatal(err)
	}
	b2 := Neu(o2)
	if _, err := b2.Neuaufbau(); err != nil {
		t.Fatal(err)
	}
	alle, err := b2.Suchen(Anfrage{})
	if err != nil || len(alle) != 1 {
		t.Fatalf("Suchen ohne Filter: %v %+v", err, alle)
	}
	if !b2.IstAgent(alle[0]) {
		t.Errorf("%s gilt nicht als Agenten-Aufnahme", alle[0].Pfad)
	}
	ohne, err := b2.Suchen(Anfrage{OhneAgenten: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(ohne) != 0 {
		t.Errorf("Agenten-Aufnahme erscheint trotz OhneAgenten: %+v", ohne)
	}
}

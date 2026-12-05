// SPDX-License-Identifier: GPL-3.0-or-later

package render

import (
	"image"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// ADR-0060 Nachtrag 7 Punkt 5: EffektePassen rechnet Effekte und Skalieren gegen die Gesamtgrenze, wie Pruefe sie
// für dieselben Effekte ohne Objekte zählt.
func TestEffektePassen(t *testing.T) {
	g := image.Pt(400, 300)
	e := document.Bildeffekte{Rahmen: 20, RahmenFarbe: document.StandardRahmenFarbe, Ecken: 30,
		Schatten: document.StandardBildschatten(1)}
	if !EffektePassen(g, document.SkalaProzent(100), e) || !EffektePassen(g, document.SkalaProzent(100), document.Bildeffekte{}) {
		t.Fatal("kleine Effekte passen nicht")
	}
	eg := document.EffektRahmenVon(g, e).Size()
	kosten := effektKostenVon(g, e) + skalierKostenVon(eg, document.AusgabeGroesseVon(eg, document.SkalaProzent(150)))
	alt := grenzen
	defer func() { grenzen = alt }()
	grenzen.gesamt = kosten
	if !EffektePassen(g, document.SkalaProzent(150), e) {
		t.Error("genau an der Grenze abgelehnt")
	}
	grenzen.gesamt = kosten - 1
	if EffektePassen(g, document.SkalaProzent(150), e) {
		t.Error("über der Grenze angenommen")
	}
	if !EffektePassen(g, document.SkalaProzent(100), e) {
		t.Error("ohne Skalieren abgelehnt") // 100 %: kein Skalieren, also billiger
	}
	// Dieselbe Rechnung wie im Kostenmodell des Dokuments.
	d, err := document.Neu(image.NewNRGBA(image.Rectangle{Max: g}))
	if err != nil {
		t.Fatal(err)
	}
	if err := d.SetzeBildeffekte(e); err != nil {
		t.Fatal(err)
	}
	if effektKosten(d) != effektKostenVon(g, e) || skalierKosten(d) != 0 {
		t.Error("Kosten weichen ab")
	}
}

// Kritik K-2: Über dem Budget nimmt EffekteAnnehmbar nur, was nicht teurer wird.
func TestEffekteAnnehmbar(t *testing.T) {
	g := image.Pt(400, 300)
	gross := document.Bildeffekte{Rahmen: 30, RahmenFarbe: document.StandardRahmenFarbe}
	klein := gross
	klein.Rahmen = 20
	alt := grenzen
	defer func() { grenzen = alt }()
	grenzen.gesamt = 1
	if !EffekteAnnehmbar(g, document.SkalaProzent(100), gross, klein) || !EffekteAnnehmbar(g, document.SkalaProzent(100), gross, gross) {
		t.Error("Verkleinern über dem Budget abgelehnt")
	}
	if EffekteAnnehmbar(g, document.SkalaProzent(100), klein, gross) {
		t.Error("Vergrößern über dem Budget angenommen")
	}
	// Verify V-2 (Nachtrag 9 Punkt 1): Drehen und Umfärben gehen über dem Budget in jede Richtung, Einschalten nicht.
	sch := document.StandardBildschatten(1)
	sch.Laenge = 40
	for w := 0.0; w < 360; w += 15 {
		a, b := sch, sch
		a.Winkel, b.Winkel = w, w+15
		b.Farbe.R = 200
		ea, eb := document.Bildeffekte{Schatten: a}, document.Bildeffekte{Schatten: b}
		if !EffekteAnnehmbar(g, document.SkalaProzent(100), ea, eb) || !EffekteAnnehmbar(g, document.SkalaProzent(100), eb, ea) {
			t.Errorf("Drehen %v° ↔ %v° über dem Budget abgelehnt", w, w+15)
		}
	}
	lang := document.Bildeffekte{Schatten: sch}
	lang.Schatten.Laenge, lang.Schatten.Winkel = 60, 10
	if EffekteAnnehmbar(g, document.SkalaProzent(100), document.Bildeffekte{Schatten: sch}, lang) {
		t.Error("längerer Schatten mit Drehung über dem Budget angenommen")
	}
	if EffekteAnnehmbar(g, document.SkalaProzent(100), document.Bildeffekte{}, document.Bildeffekte{Schatten: sch}) {
		t.Error("Einschalten des Schattens über dem Budget angenommen")
	}
	grenzen = alt
	if !EffekteAnnehmbar(g, document.SkalaProzent(100), klein, gross) {
		t.Error("unter dem Budget abgelehnt")
	}
}

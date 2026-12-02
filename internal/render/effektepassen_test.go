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
	if !EffektePassen(g, 100, e) || !EffektePassen(g, 100, document.Bildeffekte{}) {
		t.Fatal("kleine Effekte passen nicht")
	}
	eg := document.EffektRahmenVon(g, e).Size()
	kosten := effektKostenVon(g, e) + skalierKostenVon(eg, document.AusgabeGroesseVon(eg, 150))
	alt := grenzen
	defer func() { grenzen = alt }()
	grenzen.gesamt = kosten
	if !EffektePassen(g, 150, e) {
		t.Error("genau an der Grenze abgelehnt")
	}
	grenzen.gesamt = kosten - 1
	if EffektePassen(g, 150, e) {
		t.Error("über der Grenze angenommen")
	}
	if !EffektePassen(g, 100, e) {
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
	if !EffekteAnnehmbar(g, 100, gross, klein) || !EffekteAnnehmbar(g, 100, gross, gross) {
		t.Error("Verkleinern über dem Budget abgelehnt")
	}
	if EffekteAnnehmbar(g, 100, klein, gross) {
		t.Error("Vergrößern über dem Budget angenommen")
	}
	grenzen = alt
	if !EffekteAnnehmbar(g, 100, klein, gross) {
		t.Error("unter dem Budget abgelehnt")
	}
}

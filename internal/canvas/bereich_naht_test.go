// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

// Schwärzen am Bereich über einer Stauch-Naht (F-1412): sichtbar pixelgenau auf beiden Seiten der Naht, und im
// Original auch der verborgene Streifen dazwischen, damit „Gestauchtes zurückholen“ nichts Ungeschwärztes zeigt
// (Kernprinzip 2, ADR-0059 Nachtrag 2 Punkt 1).

import (
	"image"
	"image/color"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

func TestBereichSchwaerzenUeberNaht(t *testing.T) {
	for _, zeilen := range []bool{false, true} {
		s := bereichSitzung(t, 200, 200)
		if err := s.D.SetzeStreifen([]document.Streifen{{Zeilen: zeilen, Von: 60, Bis: 100}}); err != nil {
			t.Fatal(err)
		}
		// Ansicht 160 breit bzw. hoch; die Naht liegt bei 60. Bereich 40..80 in der Ansicht.
		ziehe(s, document.Pt(40, 40), document.Pt(80, 80))
		if g := s.BereichSchwaerzen(SchwaerzSchwarz); g != BereichGeht {
			t.Fatalf("zeilen=%v: Grund %v", zeilen, g)
		}
		schwarz := color.NRGBA{A: 0xFF}
		ansicht := s.D.Ansichtsbild()
		for _, p := range []image.Point{{40, 40}, {59, 59}, {60, 60}, {79, 79}, {40, 79}, {79, 40}} {
			if c := ansicht.NRGBAAt(p.X, p.Y); c != schwarz {
				t.Errorf("zeilen=%v: Ansicht %v = %v, schwarz erwartet", zeilen, p, c)
			}
		}
		for _, p := range []image.Point{{39, 60}, {80, 60}, {60, 39}, {60, 80}} {
			if c := ansicht.NRGBAAt(p.X, p.Y); c == schwarz {
				t.Errorf("zeilen=%v: Ansicht %v außerhalb geschwärzt", zeilen, p)
			}
		}
		// Im Original: in Stauchrichtung 40..120 (Ansicht 40..80 über den Streifen 60..100), quer 40..80.
		orig := s.D.Original()
		punkt := func(langs, quer int) image.Point {
			if zeilen {
				return image.Pt(quer, langs)
			}
			return image.Pt(langs, quer)
		}
		for _, l := range []int{40, 59, 60, 80, 99, 100, 119} {
			if c := orig.NRGBAAt(punkt(l, 50).X, punkt(l, 50).Y); c != schwarz {
				t.Errorf("zeilen=%v: Original bei %d = %v, schwarz erwartet (auch im Streifen)", zeilen, l, c)
			}
		}
		for _, l := range []int{39, 120} {
			if c := orig.NRGBAAt(punkt(l, 50).X, punkt(l, 50).Y); c == schwarz {
				t.Errorf("zeilen=%v: Original bei %d außerhalb geschwärzt", zeilen, l)
			}
		}
	}
}

// Zu schmal zum Verpixeln oder Weichzeichnen wird geschwärzt; gemerkt wird die ausgeführte Art, sodass ein folgendes
// Schwärzen (B) und eine Wiederholung der gewollten Art keinen weiteren Schritt anlegen (F-1411). Rückgängig gibt
// beide wieder frei.
func TestBereichErsatzMerktAusgefuehrteArt(t *testing.T) {
	for _, art := range []SchwaerzArt{SchwaerzMosaik, SchwaerzWeich} {
		s := bereichSitzung(t, 100, 80)
		ziehe(s, document.Pt(10, 10), document.Pt(16, 60)) // 6 px breit: über MinObjekt, unter MinBlock
		if g := s.BereichSchwaerzen(art); g != BereichGeht {
			t.Fatalf("Art %v: %v", art, g)
		}
		if _, ersatz := s.NimmErsetzt(); !ersatz {
			t.Fatalf("Art %v: kein Ersatz gemeldet", art)
		}
		st := s.D.Stand()
		for _, nochmal := range []SchwaerzArt{SchwaerzSchwarz, art} {
			if g := s.BereichSchwaerzen(nochmal); g != BereichSchonGetan || s.D.Stand() != st {
				t.Errorf("Art %v, dann %v: %v, Stand geändert %v", art, nochmal, g, s.D.Stand() != st)
			}
		}
		s.Rueckgaengig()
		if g := s.BereichSchwaerzenGrund(SchwaerzSchwarz); g != BereichGeht {
			t.Errorf("Art %v nach Rückgängig: Schwärzen %v", art, g)
		}
	}
	// Ohne Ersatz bleibt Schwärzen nach Verpixeln frei (andere Handlung).
	s := bereichSitzung(t, 100, 80)
	ziehe(s, document.Pt(10, 10), document.Pt(50, 50))
	if g := s.BereichSchwaerzen(SchwaerzMosaik); g != BereichGeht {
		t.Fatal(g)
	}
	if g := s.BereichSchwaerzenGrund(SchwaerzSchwarz); g != BereichGeht {
		t.Errorf("Schwärzen nach echtem Verpixeln: %v", g)
	}
}

// F-1413 (Verify #325 Teil a, V-1): Liegt eine andere Handlung dazwischen und wird zurückgenommen, gilt die frühere am
// selben Bereich und Stand wieder als getan — Entf, B, Strg+Z, Entf stapelt keine zweite Abdeckung, U, P, Strg+Z, U
// zeichnet nicht doppelt weich. Wiederholen sperrt wieder.
func TestBereichSperreUeberRueckgaengigHinweg(t *testing.T) {
	s := bereichSitzung(t, 100, 80)
	ziehe(s, document.Pt(10, 10), document.Pt(50, 50))
	b, _ := s.Bereich()
	if _, g := s.BereichAbdecken(b, ""); g != BereichGeht {
		t.Fatal(g)
	}
	st := s.D.Stand()
	if g := s.BereichSchwaerzen(SchwaerzSchwarz); g != BereichGeht {
		t.Fatal(g)
	}
	s.Rueckgaengig()
	if s.D.Stand() != st {
		t.Fatal("Stand nach Rückgängig")
	}
	if _, g := s.BereichAbdecken(b, ""); g != BereichSchonGetan || len(s.D.Objekte()) != 1 {
		t.Errorf("Entf, B, Strg+Z, Entf: Grund %v, %d Objekte", g, len(s.D.Objekte()))
	}
	if g := s.BereichSchwaerzenGrund(SchwaerzSchwarz); g != BereichGeht {
		t.Errorf("Schwärzen nach Rückgängig: %v", g)
	}
	s.Wiederholen()
	if g := s.BereichSchwaerzenGrund(SchwaerzSchwarz); g != BereichSchonGetan {
		t.Errorf("Schwärzen nach Wiederholen: %v", g)
	}

	s = bereichSitzung(t, 100, 80)
	ziehe(s, document.Pt(10, 10), document.Pt(50, 50))
	if g := s.BereichSchwaerzen(SchwaerzWeich); g != BereichGeht {
		t.Fatal(g)
	}
	st = s.D.Stand()
	if g := s.BereichSchwaerzen(SchwaerzMosaik); g != BereichGeht {
		t.Fatal(g)
	}
	s.Rueckgaengig()
	if g := s.BereichSchwaerzen(SchwaerzWeich); g != BereichSchonGetan || s.D.Stand() != st {
		t.Errorf("U, P, Strg+Z, U: Grund %v, Stand geändert %v", g, s.D.Stand() != st)
	}
}

// Die Liste ist begrenzt; die jüngsten Handlungen bleiben gemerkt.
func TestBereichGetanBegrenzt(t *testing.T) {
	s := bereichSitzung(t, 100, 80)
	ziehe(s, document.Pt(10, 10), document.Pt(50, 50))
	for i := range bereichGetanGrenze + 5 {
		if g := s.BereichSchwaerzen(SchwaerzArt(i % 3)); g != BereichGeht {
			t.Fatalf("Schritt %d: %v", i, g)
		}
	}
	if n := len(s.ber.getan); n != bereichGetanGrenze {
		t.Errorf("%d gemerkt, Grenze %d", n, bereichGetanGrenze)
	}
	letzte := SchwaerzArt((bereichGetanGrenze + 4) % 3)
	if g := s.BereichSchwaerzenGrund(letzte); g != BereichSchonGetan {
		t.Errorf("jüngste Handlung nicht gemerkt: %v", g)
	}
}

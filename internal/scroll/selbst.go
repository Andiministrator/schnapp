// SPDX-License-Identifier: GPL-3.0-or-later

package scroll

import (
	"context"
	"errors"
	"image"

	"github.com/Andiministrator/schnapp/internal/stitch"
)

// LaufeSelbst ist der Rückfall Weg a (ADR-0073 Punkt 3, Nachtrag 6): Der Nutzer rollt selbst, Schnapp nimmt den
// Bereich alle t.SelbstAbstand auf und hängt neue Zeilen an. Ein Bild gleich dem zuletzt aufgenommenen bringt nichts
// Neues; nach t.SelbstRuhe ohne neue Zeilen endet der Lauf (Stillstand), vor den ersten neuen Zeilen nach
// t.SelbstStart. Findet ein Bild keine Überlappung mit dem
// zuletzt angehängten (zu schnell gerollt, nach oben gerollt), bleibt das Ergebnis, und der Lauf wartet weiter: Rollt
// der Nutzer zurück, passt ein späteres Bild wieder; die Ruhe beginnt dafür beim ersten Verlust nach einem Schritt neu.
// Endet die Ruhe in diesem Zustand, ist das Ende KeineUeberlappung. Vor dem ersten Schritt wird stattdessen neu
// geankert (das neue Bild ersetzt das erste). Ohne Vermutung (der Nutzer rollt unterschiedlich weit) und ohne Zeigerzeilen (der Zeiger ist
// der des Nutzers). Plakette (Klick, Esc), Kontext und Grenzen beenden wie bei Laufe; Schritte zählt die angehängten
// Bilder, MaxSchritte gilt hier nicht (die Höhe begrenzt).
func LaufeSelbst(ctx context.Context, erstes image.Image, auf Aufnehmer, a Anzeige, t Takt) Ergebnis {
	uhr := t.Uhr
	if uhr == nil {
		uhr = wanduhr{}
	}
	z := stitch.Neu(erstes, t.Grenzen)
	a.Hoehe(z.Hoehe())
	fertig := func(e Ende, schritte int, err error) Ergebnis {
		return Ergebnis{Bild: z.Bild(), Ende: e, Schritte: schritte, Fehler: err}
	}
	zuletzt := rgba(erstes) // zuletzt aufgenommenes Bild
	neuSeit := uhr.Jetzt()  // seit wann keine neuen Zeilen
	verloren := false       // das zuletzt aufgenommene Bild fand keine Überlappung
	fristNeu := false       // die Frist wurde nach dem letzten Schritt schon einmal für einen Verlust neu gestartet
	schritte := 0
	for {
		if a.Beendet() || ctx.Err() != nil {
			return fertig(Beendet, schritte, nil)
		}
		ruhe := t.SelbstRuhe
		if schritte == 0 {
			ruhe = max(ruhe, t.SelbstStart) // Zeit zum Ansetzen, etwa nach dem Dialog der Fernsteuerung
		}
		if uhr.Jetzt().Sub(neuSeit) >= ruhe {
			if verloren {
				return fertig(KeineUeberlappung, schritte, nil)
			}
			return fertig(Stillstand, schritte, nil)
		}
		uhr.Schlafe(t.SelbstAbstand)
		b, err := auf(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return fertig(Beendet, schritte, nil)
			}
			return fertig(AufnahmeGescheitert, schritte, err)
		}
		bild := rgba(b)
		if gleich(bild, zuletzt) {
			continue
		}
		zuletzt = bild
		sch, err := z.Haenge(bild, 0)
		switch {
		case errors.Is(err, stitch.ErrZuGross):
			return fertig(GrenzeErreicht, schritte, nil)
		case errors.Is(err, stitch.ErrKeineUeberlappung) && schritte == 0:
			// Vor dem ersten Schritt geht nichts verloren: neu ankern. So bleibt kein vorübergehender Inhalt des ersten
			// Bilds (ein ausblendender Dialog) der Anker, und wer zu Beginn zu weit rollt, fängt dort an (Kritik K-5).
			z = stitch.Neu(bild, t.Grenzen)
			a.Hoehe(z.Hoehe())
			continue
		case errors.Is(err, stitch.ErrKeineUeberlappung):
			if !verloren && !fristNeu { // einmal je Verlust Zeit zum Zurückrollen geben (Kritik K-2)
				neuSeit, fristNeu = uhr.Jetzt(), true
			}
			verloren = true
			continue
		case err != nil:
			return fertig(AufnahmeGescheitert, schritte, err)
		case sch.Ende:
			verloren = false // wieder deckungsgleich mit dem zuletzt angehängten Bild (zurückgerollt)
			continue         // nur Kopf, Fußzeile oder ein Hover-Pixel hat sich geändert: nichts Neues
		}
		schritte++
		verloren, fristNeu = false, false
		neuSeit = uhr.Jetzt()
		a.Hoehe(z.Hoehe())
	}
}

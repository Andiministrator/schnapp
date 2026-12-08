// SPDX-License-Identifier: GPL-3.0-or-later

package document

import (
	"fmt"
	"image"
	"image/color"
)

// Angaben für die Rettungskopie (ADR-0029): Was eine Bearbeitung ohne Pixel ausmacht, lässt sich auslesen (Objekte,
// Zuschnitt, Streifen, Schwärzungen im Verlauf) und in einem Rückgängig-Schritt wieder setzen.

// SchwaerzAngabe ist eine Schwärzung oder Verpixelung als Angabe: Bereich im Original und Art. Auf demselben
// Ausgangsbild in derselben Reihenfolge wiederholt, ergibt sie dieselbe Unkenntlichmachung (beim Mosaik mit neuen
// Zufallswerten, ADR-0029 Folgen).
type SchwaerzAngabe struct {
	Bereich image.Rectangle
	Art     Schwaerzung
}

// SchwaerzungenImVerlauf liefert die wirksamen Schwärzungen, die im Rückgängig-Verlauf stehen, in ihrer Reihenfolge.
// Nach einem Speichern mit Schwärzung leert die Oberfläche den Verlauf (canvas.Sitzung, ADR-0022 Punkt 3); die Liste
// nennt also genau die Schwärzungen seit dem letzten Speichern. vollstaendig ist false, wenn die Grenze des Verlaufs
// (verlaufGrenze) seitdem eine Schwärzung verworfen hat: Dann fehlt sie in der Liste.
func (d *Dokument) SchwaerzungenImVerlauf() (liste []SchwaerzAngabe, vollstaendig bool) {
	for _, s := range d.verlauf.erledigt {
		if b, ok := s.b.(*schwaerzen); ok {
			liste = append(liste, SchwaerzAngabe{Bereich: b.r, Art: b.s})
		}
	}
	return liste, !d.schwaerzVerworfen
}

// ObjekteOhneZug liefert die Objekte des Stands Stand(): Ein laufender Zug zählt nicht — ein neues Objekt im Zug fehlt,
// ein gezogenes steht mit seinem Stand vor dem Zug darin. So enthält, was gespeichert oder als Rettungskopie
// geschrieben wird, nie ein Objekt, das der Nutzer noch verwerfen kann (Esc), auch kein leeres oder entartetes (F-409).
func (d *Dokument) ObjekteOhneZug() []Objekt {
	if d.zug == nil {
		return d.Objekte()
	}
	liste := make([]Objekt, 0, len(d.objekte))
	for _, o := range d.objekte {
		if alt, ok := d.zug.altVon(o.Kennung()); ok {
			if alt == nil {
				continue // neues Objekt im Zug
			}
			o = alt
		}
		liste = append(liste, o)
	}
	return liste
}

type angabenSetzen struct {
	altO, neuO     []Objekt
	altZ, neuZ     image.Rectangle
	altSt, neuSt   []Streifen
	altK, neuK     Kante
	altL, neuL     color.NRGBA
	altS, neuS     Skala
	altE, neuE     Bildeffekte
	altEig, neuEig Eigenschaften // ADR-0077: im selben Schritt (Rettungskopie, Kritik 08.12. K-6)
}

func (b angabenSetzen) ausfuehren(d *Dokument) {
	d.objekte = append([]Objekt(nil), b.neuO...)
	d.setzeAnsicht(b.neuZ, b.neuSt)
	d.kante = b.neuK
	d.leinwand = b.neuL
	d.skala = b.neuS
	d.effekte = b.neuE
	d.eigenschaften = b.neuEig
}

func (b angabenSetzen) zuruecknehmen(d *Dokument) {
	d.objekte = append([]Objekt(nil), b.altO...)
	d.setzeAnsicht(b.altZ, b.altSt)
	d.kante = b.altK
	d.leinwand = b.altL
	d.skala = b.altS
	d.effekte = b.altE
	d.eigenschaften = b.altEig
}

// SetzeAngaben ersetzt Objekte, Zuschnitt, Streifen, Kantenform, Leinwandfarbe, Ausgabeskala und Bildeffekte in einem
// einzigen Rückgängig-Schritt (Wiederherstellen einer Rettungskopie, ADR-0029 Punkt 6; die Kantenform seit ADR-0023
// Nachtrag 6, die Leinwandfarbe seit ADR-0059 Punkt 6, die Skala seit ADR-0059 Nachtrag 3, die Effekte seit ADR-0060).
// Die Objekte bekommen neue Kennungen; es gelten dieselben Grenzen wie bei Hinzufuegen, SetzeZuschnitt, SetzeStreifen,
// SetzeKante, SetzeSkala und SetzeBildeffekte.
func (d *Dokument) SetzeAngaben(objekte []Objekt, z image.Rectangle, st []Streifen, k Kante, l color.NRGBA, skala Skala,
	e Bildeffekte) error {
	return d.SetzeAngabenMit(objekte, z, st, k, l, skala, e, d.eigenschaften)
}

// SetzeAngabenMit ist SetzeAngaben samt den Eigenschaften (ADR-0077), alles in einem Rückgängig-Schritt; eig wird wie
// bei SetzeEigenschaften bereinigt und geprüft.
func (d *Dokument) SetzeAngabenMit(objekte []Objekt, z image.Rectangle, st []Streifen, k Kante, l color.NRGBA,
	skala Skala, e Bildeffekte, eig Eigenschaften) error {
	if d.zug != nil {
		return ErrZugLaeuft
	}
	if len(objekte) > MaxObjekte {
		return fmt.Errorf("%w: mehr als %d Objekte", ErrObjekteVoll, MaxObjekte)
	}
	if n := FreihandPunkteGesamt(objekte); n > MaxFreihandGesamt {
		return fmt.Errorf("%w: %d Punkte", ErrFreihandVoll, n)
	}
	if err := pruefeKante(k); err != nil {
		return err
	}
	if err := pruefeSkala(skala); err != nil {
		return err
	}
	if err := PruefeBildeffekte(e); err != nil {
		return err
	}
	eig = eig.Bereinige()
	if err := PruefeEigenschaften(eig); err != nil {
		return err
	}
	z, st = z.Canon(), sortiert(st)
	if err := d.pruefeAnsicht(z, st); err != nil {
		return err
	}
	neu := make([]Objekt, 0, len(objekte))
	id := d.naechsteID
	for _, o := range objekte {
		if o == nil {
			return ErrUnbekannt
		}
		if err := o.pruefe(); err != nil {
			return err
		}
		neu = append(neu, o.mitKennung(id))
		id++
	}
	d.naechsteID = id
	d.fuehreAus(angabenSetzen{
		altO: append([]Objekt(nil), d.objekte...), neuO: neu,
		altZ: d.zuschnitt, neuZ: z,
		altSt: append([]Streifen(nil), d.streifen...), neuSt: st,
		altK: d.kante, neuK: k,
		altL: d.leinwand, neuL: leinwandNorm(l),
		altS: d.skala, neuS: skala,
		altE: d.effekte, neuE: e.norm(),
		altEig: d.eigenschaften, neuEig: eig,
	})
	return nil
}

// SchwaerzungenGesichert meldet dem Dokument ein gelungenes Speichern: Was die Grenze des Verlaufs vorher verworfen
// hat, steht jetzt in der Datei; SchwaerzungenImVerlauf ist wieder vollständig (Verify 7, V7-3). canvas.Sitzung ruft es
// nach jedem gelungenen Speichern.
func (d *Dokument) SchwaerzungenGesichert() { d.schwaerzVerworfen = false }

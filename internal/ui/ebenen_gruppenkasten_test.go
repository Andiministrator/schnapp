// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"image"
	"slices"
	"strings"
	"testing"

	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/io/pointer"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
)

// gruppenLauf: drei Kästen von unten 1, 2, 3 (über dem Text „Hallo“ von ebenenLauf); 1 und 3 werden gruppiert.
func gruppenLauf(t *testing.T) (*menueLauf, []int) {
	t.Helper()
	l, k := ebenenLauf(t)
	ids := []int{k}
	for i := range 2 {
		x := float64(4 + 4*i) // im kleinen Testbild, sonst nicht wählbar
		id, err := l.e.s.D.Hinzufuegen(document.Kasten{Bereich: document.R(document.Pt(x, 4), document.Pt(x+8, 14)),
			Strich: document.Strich{Farbe: canvas.Schwaerzfarbe, Breite: 2}})
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	l.setle()
	return l, ids
}

// eintrag liefert den gezeichneten Eintrag der Art art (Zeile: mit Kennung id, Kopf: der Gruppe id).
func (l *menueLauf) eintrag(art ebenenArt, id int) ebenenZeileLage {
	l.t.Helper()
	for _, z := range l.e.ebenen.zeilen {
		if z.art == art && ((art == eintragZeile && z.id == id) || (art == eintragKopf && z.gruppe == id) || art == eintragBild) {
			return z
		}
	}
	l.t.Fatalf("Eintrag %d/%d nicht gezeichnet", art, id)
	return ebenenZeileLage{}
}

func (l *menueLauf) zieheListe(a, b image.Point) {
	l.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: f32.Pt(float32(a.X), float32(a.Y))})
	l.setle()
	l.r.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: f32.Pt(float32(a.X), float32(a.Y))})
	l.setle()
	l.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: f32.Pt(float32(b.X), float32(b.Y))})
	l.setle()
	l.r.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: f32.Pt(float32(b.X), float32(b.Y))})
	l.setle()
}

// ADR-0032 Nachtrag 1 Punkt 5, ADR-0044 Nachtrag 4: Strg+G holt die Mitglieder zusammen und sagt es in der Fußzeile;
// die Liste zeigt sie in einem Kasten mit Kopfzeile; Klick auf den Kopf wählt die Gruppe, sein Auge und Schloss
// schalten alle, das Dreieck klappt ein; Ziehen am Kopf verschiebt die Gruppe als Block.
func TestEbenenGruppenKasten(t *testing.T) {
	l, ids := gruppenLauf(t)
	l.e.s.WaehleEbene(ids[0])
	l.e.s.WaehleEbeneMehr(ids[2], true)
	l.e.gruppieren()
	l.setle()
	if !strings.Contains(l.e.meldung.Text, "lie together") {
		t.Errorf("Meldung %q", l.e.meldung.Text)
	}
	g := l.e.s.GruppeVon(ids[0])
	if g == 0 {
		t.Fatal("nicht gruppiert")
	}
	kopf := l.eintrag(eintragKopf, g)
	if !slices.Equal(kopf.ids, []int{ids[2], ids[0]}) || len(l.e.ebenen.kaesten) != 1 {
		t.Fatalf("Kopf %+v, Kästen %v", kopf, l.e.ebenen.kaesten)
	}
	m := l.eintrag(eintragZeile, ids[0])
	if m.gruppe != g || m.rahmen.Min.X <= kopf.rahmen.Min.X || !m.rahmen.In(l.e.ebenen.kaesten[0].rahmen) {
		t.Errorf("Mitglied %v nicht eingerückt im Kasten %v", m.rahmen, l.e.ebenen.kaesten[0].rahmen)
	}
	// Klick auf den Kopf (Text): die ganze Gruppe
	l.e.s.WaehleEbene(ids[1])
	l.setle()
	kopf = l.eintrag(eintragKopf, g)
	l.klick(image.Pt(kopf.rahmen.Min.X+kopf.rahmen.Dx()/2, mitte(kopf.rahmen).Y))
	if l.e.s.Auswahl != ids[2] || !l.e.s.IstGewaehlt(ids[0]) || l.e.s.IstGewaehlt(ids[1]) {
		t.Fatalf("Kopf wählt nicht die Gruppe: Auswahl %d", l.e.s.Auswahl)
	}
	// Auge und Schloss der Kopfzeile
	eb := &l.e.ebenen
	l.klick(image.Pt(kopf.rahmen.Min.X+eb.augeB/2, mitte(kopf.rahmen).Y))
	if !l.ebene(ids[0]).Ausgeblendet || !l.ebene(ids[2]).Ausgeblendet || l.ebene(ids[1]).Ausgeblendet {
		t.Error("Kopf-Auge schaltet nicht alle Mitglieder")
	}
	l.klick(image.Pt(kopf.rahmen.Min.X+eb.augeB/2, mitte(kopf.rahmen).Y))
	l.klick(image.Pt(kopf.rahmen.Max.X-eb.augeB/2, mitte(kopf.rahmen).Y))
	if !l.ebene(ids[0]).Gesperrt || !l.ebene(ids[2]).Gesperrt || l.ebene(ids[0]).Ausgeblendet {
		t.Error("Kopf-Schloss sperrt nicht alle")
	}
	l.klick(image.Pt(kopf.rahmen.Max.X-eb.augeB/2, mitte(kopf.rahmen).Y))
	// Dreieck: einklappen, die Mitglieder verschwinden aus der Liste
	l.klick(image.Pt(kopf.rahmen.Min.X+eb.augeB+l.gtx().Dp(8), mitte(kopf.rahmen).Y))
	for _, z := range eb.zeilen {
		if z.art == eintragZeile && z.gruppe == g {
			t.Fatal("eingeklappt, Mitglied noch gezeigt")
		}
	}
	l.klick(image.Pt(kopf.rahmen.Min.X+eb.augeB+l.gtx().Dp(8), mitte(kopf.rahmen).Y))
	// Ziehen am Kopf unter die Zeile von ids[1]: die Gruppe als Block darunter
	kopf = l.eintrag(eintragKopf, g)
	ziel := l.eintrag(eintragBild, 0)
	l.zieheListe(image.Pt(kopf.rahmen.Min.X+kopf.rahmen.Dx()/2, mitte(kopf.rahmen).Y), image.Pt(mitte(ziel.rahmen).X, ziel.rahmen.Min.Y+2))
	var folge []int
	for _, o := range l.e.s.D.Objekte() {
		folge = append(folge, o.Kennung())
	}
	if folge[0] != ids[0] || folge[1] != ids[2] {
		t.Errorf("Folge nach dem Ziehen %v, Gruppe soll unten liegen", folge)
	}
}

// Punkt 3: Merkzeichen „fx“ bei Schatten und die Deckkraft unter 100 %.
func TestEbenenMerkzeichen(t *testing.T) {
	var e document.Ebene
	if ebenenMerkzeichen(e) != "" {
		t.Error("Merkzeichen ohne Grund")
	}
	e.Schatten.An = true
	e.Transparenz = 40
	if m := ebenenMerkzeichen(e); !strings.Contains(m, "fx") || !strings.Contains(m, "60") {
		t.Errorf("Merkzeichen %q", m)
	}
}

// Punkt 8: Der Zeiger über einer Zeile merkt sie (die Leinwand zeigt das Objekt); eine Wahl auf der Leinwand rollt
// die Liste zu ihrer Zeile.
func TestEbenenZeigenUndFolgen(t *testing.T) {
	l, ids := gruppenLauf(t)
	for range 6 { // genug Zeilen, dass die Liste blättert
		if _, err := l.e.s.D.Hinzufuegen(document.Kasten{Bereich: document.R(document.Pt(6, 6), document.Pt(12, 12)),
			Strich: document.Strich{Farbe: canvas.Schwaerzfarbe, Breite: 2}}); err != nil {
			t.Fatal(err)
		}
	}
	l.setle()
	eb := &l.e.ebenen
	z := eb.zeilen[0]
	p := mitte(z.rahmen)
	l.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: f32.Pt(float32(p.X), float32(p.Y))})
	l.setle()
	if !eb.ueberHat || eb.ueber.id != z.id {
		t.Fatalf("über %v %+v", eb.ueberHat, eb.ueber)
	}
	l.r.Queue(pointer.Event{Kind: pointer.Leave, Source: pointer.Mouse, Position: f32.Pt(0, 0)})
	l.setle()
	if eb.inhaltH <= eb.liste.Dy() {
		t.Fatalf("Kontrolle: Liste blättert nicht (Inhalt %d, Höhe %d)", eb.inhaltH, eb.liste.Dy())
	}
	eb.versatz = 0
	l.e.s.WaehleEbene(ids[0]) // ganz unten in der Liste, wie ein Klick auf der Leinwand
	l.setle()
	r := l.eintrag(eintragZeile, ids[0]).rahmen
	if !r.In(eb.liste) {
		t.Errorf("Zeile %v nicht in der Liste %v (Versatz %d)", r, eb.liste, eb.versatz)
	}
}

// ebenenAufbau: zusammenhängende Mitglieder im Kasten, getrennte je Teil, eingeklappt nur der Kopf; Bild zuletzt.
func TestEbenenAufbau(t *testing.T) {
	z := []canvas.EbenenZeile{{ID: 5, Gruppe: 2}, {ID: 4, Gruppe: 2}, {ID: 3}, {ID: 2, Gruppe: 2}, {ID: 1}}
	m := ebenenMasse{breite: 100, zeile: 40, abstand: 3, kopf: 24, einzug: 8}
	ein, ka, h := ebenenAufbau(z, nil, m)
	var arten []ebenenArt
	for _, e := range ein {
		arten = append(arten, e.art)
	}
	soll := []ebenenArt{eintragKopf, eintragZeile, eintragZeile, eintragZeile, eintragKopf, eintragZeile, eintragZeile, eintragBild}
	if !slices.Equal(arten, soll) || len(ka) != 2 {
		t.Fatalf("Arten %v, Kästen %d", arten, len(ka))
	}
	if ein[0].slot != 0 || ein[3].slot != 2 || ein[4].slot != 3 || ein[7].slot != 5 || ein[1].rahmen.Min.X != 8 {
		t.Errorf("Stellen/Einzug %+v", ein)
	}
	if h != ein[7].rahmen.Max.Y {
		t.Errorf("Höhe %d", h)
	}
	ein2, _, h2 := ebenenAufbau(z, map[int]bool{2: true}, m)
	if len(ein2) != 5 || h2 >= h {
		t.Errorf("eingeklappt %d Einträge, Höhe %d", len(ein2), h2)
	}
}

// Kritik #314 B-3, B-6: F2 an einem Mitglied klappt dessen Kasten auf, damit das Feld eine Zeile hat; eingeklappt gilt
// nicht für eine später neu vergebene Kennung.
func TestEbenenEingeklapptUmbenennenUndKennung(t *testing.T) {
	l, ids := gruppenLauf(t)
	l.e.s.WaehleEbene(ids[0])
	l.e.s.WaehleEbeneMehr(ids[1], true)
	l.e.gruppieren()
	l.setle()
	g := l.e.s.GruppeVon(ids[0])
	l.e.ebenen.eingeklappt = map[int]bool{g: true}
	l.setle()
	l.e.s.WaehleEbene(ids[0])
	l.taste(key.NameF2, 0)
	if l.e.ebenen.eingeklappt[g] || l.e.ebenen.name.rahmen.Empty() {
		t.Fatalf("F2: eingeklappt %v, Feld %v", l.e.ebenen.eingeklappt[g], l.e.ebenen.name.rahmen)
	}
	l.taste(key.NameEscape, 0)
	l.e.ebenen.eingeklappt = map[int]bool{g: true}
	l.e.s.WaehleGruppe(g)
	l.e.s.GruppierungAufheben()
	l.setle()
	if l.e.ebenen.eingeklappt[g] {
		t.Error("eingeklappt bleibt für eine Gruppe, die es nicht mehr gibt")
	}
}

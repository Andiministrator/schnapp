// SPDX-License-Identifier: GPL-3.0-or-later

package canvas

import (
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/settings"
)

// ADR-0051 Punkt 6: Die Form gilt für folgende Sprechblasen, ändert eine gewählte als einen Rückgängig-Schritt, in der
// Texteingabe als Teil der Eingabe, mehrere gewählte in einem Schritt; das Werkzeug merkt sie (tools.ini [text] shape).
func TestBlasenformWerkzeugUndAuswahl(t *testing.T) {
	s := blasenSitzung(t)
	s.SchalteEinrasten()
	s.SetzeWerkzeug(WerkzeugSprechblase)
	if !s.Seitenleiste().Blasenform || s.Blasenform() != document.BlaseEckig {
		t.Fatalf("Leiste %+v, Form %v", s.Seitenleiste(), s.Blasenform())
	}
	vor := s.D.Stand()
	if s.SetzeBlasenform(document.BlasePille) || s.D.Stand() != vor || s.SetzeBlasenform(document.Blasenform(9)) {
		t.Error("ohne Auswahl ein Schritt oder ungültige Form angenommen")
	}
	s.Druecken(f(100, 200), TastePrimaer)
	s.Ziehen(f(150, 150))
	s.Loslassen(f(160, 120))
	if tx, ok := s.TextObjekt(); !ok || tx.Blasenform != document.BlasePille {
		t.Fatalf("neue Blase ohne Form des Werkzeugs: %v", tx.Blasenform)
	}
	// In der Eingabe: Teil der Eingabe, kein eigener Schritt.
	if s.SetzeBlasenform(document.BlaseEllipse) {
		t.Error("in der Eingabe ein eigener Schritt")
	}
	a := bestaetigeBlase(t, s, "Hallo")
	if a.Blasenform != document.BlaseEllipse {
		t.Fatalf("neue Blase mit Form %v", a.Blasenform)
	}
	s.SetzeWerkzeug(WerkzeugText)
	if s.Seitenleiste().Blasenform {
		t.Error("Werkzeug Text zeigt die Blasenform")
	}
	s.SetzeWerkzeug(WerkzeugAuswahl)
	s.Auswahl = a.ID
	if !s.Seitenleiste().Blasenform || s.Blasenform() != document.BlaseEllipse {
		t.Errorf("gewählte Blase: %v %v", s.Seitenleiste().Blasenform, s.Blasenform())
	}
	vor = s.D.Stand()
	if !s.SetzeBlasenform(document.BlaseAbgerundet) || s.D.Stand() == vor || s.SetzeBlasenform(document.BlaseAbgerundet) {
		t.Fatal("gewählte Blase nicht in einem Schritt geändert")
	}
	s.Rueckgaengig()
	if s.Blasenform() != document.BlaseEllipse {
		t.Errorf("nach Rückgängig %v", s.Blasenform())
	}
	// Ein Text ohne Spitze trägt die Eigenschaft nicht.
	if _, ok := eigenschaftWert(document.Text{}, EigBlasenform); ok {
		t.Error("Text ohne Spitze trägt die Blasenform")
	}
	// tools.ini: der Stil des Texts trägt die Form, eine neue Sitzung übernimmt sie.
	s.SetzeBlasenform(document.BlasePille)
	var gesehen bool
	for _, w := range s.WerkzeugStile() {
		if w.Art == settings.ArtText {
			gesehen = w.Blasenform == document.BlasePille
		}
	}
	if !gesehen {
		t.Error("tools.ini ohne Form der Blase")
	}
	n := blasenSitzung(t)
	n.SetzeWerkzeugStile([]settings.WerkzeugStil{{Stil: settings.Stil{Art: settings.ArtText}, Blasenform: document.BlaseEllipse,
		Gesetzt: map[string]bool{"shape": true}}})
	n.SetzeWerkzeug(WerkzeugSprechblase)
	if n.Blasenform() != document.BlaseEllipse {
		t.Errorf("aus tools.ini: %v", n.Blasenform())
	}
}

// Mehrere gewählte: alle Sprechblasen in einem Schritt, Texte ohne Spitze bleiben; gemischt erkannt.
func TestBlasenformMehrere(t *testing.T) {
	s := blasenSitzung(t)
	sp := document.Pt(10, 280)
	ids := []int{}
	for _, o := range []document.Text{
		{Ort: document.Pt(100, 50), Inhalt: "A", Schriftgrad: 20, Spitze: &sp},
		{Ort: document.Pt(200, 50), Inhalt: "B", Schriftgrad: 20, Spitze: &sp, Blasenform: document.BlaseEllipse},
		{Ort: document.Pt(300, 50), Inhalt: "C", Schriftgrad: 20},
	} {
		id, err := s.D.Hinzufuegen(o)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	s.SetzeWerkzeug(WerkzeugAuswahl)
	if !s.WaehleAlle() || !s.Gemischt(EigBlasenform) || !s.Seitenleiste().Blasenform {
		t.Fatal("Auswahl, Gemischt oder Leiste")
	}
	vor := s.D.Stand()
	if !s.SetzeBlasenform(document.BlasePille) {
		t.Fatal("nicht geändert")
	}
	for i, id := range ids {
		o, _ := s.D.Objekt(id)
		want := document.BlasePille
		if i == 2 {
			want = document.BlaseEckig
		}
		if o.(document.Text).Blasenform != want {
			t.Errorf("Text %d: %v", i, o.(document.Text).Blasenform)
		}
	}
	s.Rueckgaengig()
	if s.D.Stand() != vor {
		t.Error("nicht ein Schritt")
	}
}

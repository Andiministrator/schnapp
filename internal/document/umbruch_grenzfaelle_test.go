// SPDX-License-Identifier: GPL-3.0-or-later

package document

import (
	"math/rand"
	"strings"
	"testing"
)

// Grenzfälle Karte #320 (Kritik Fable, F-1297 bis F-1302): Ein Textfeld, das genau so breit ist wie seine längste Zeile (so setzt es das Kästchen
// „Fixed width“ und ein Seitengriff ohne Bewegung), darf nicht umbrechen. Der Umbruch muss dafür genauso summieren
// wie die Zeilenmessung (schriftMass.zeile).
func TestTextfeldGrenzfallGenaueBreiteBrichtNicht(t *testing.T) {
	ladeTestkern(t)
	zufall := rand.New(rand.NewSource(320))
	fehler := 0
	for n := 0; n < 4000 && fehler < 5; n++ {
		var b strings.Builder
		for i := 0; i < 2+zufall.Intn(30); i++ {
			b.WriteString([]string{"A", "V", "AV", "VA", " "}[zufall.Intn(5)])
		}
		inhalt := strings.TrimSpace(b.String())
		if inhalt == "" {
			continue
		}
		tx := Text{Inhalt: inhalt, Schriftgrad: 5 + zufall.Float64()*90, Schrift: testkern}
		tx.BreiteGrenze = tx.FeldBreite() // wie canvas.SchalteFesteBreite
		if g := tx.Gesetzt(); g != inhalt {
			fehler++
			t.Errorf("Grad %v, Breite %v: %q bricht um zu %q", tx.Schriftgrad, tx.BreiteGrenze, inhalt, g)
		}
	}
}

// Dasselbe mit der eingebauten Schrift Go.
func TestTextfeldGrenzfallGenaueBreiteGo(t *testing.T) {
	zufall := rand.New(rand.NewSource(321))
	woerter := []string{"Text", "AV", "To", "Wa", "Ty", "il", "Schnapp", "VAT", "x.", "f,"}
	fehler := 0
	for n := 0; n < 4000 && fehler < 5; n++ {
		var b []string
		for i := 0; i < 1+zufall.Intn(12); i++ {
			b = append(b, woerter[zufall.Intn(len(woerter))])
		}
		inhalt := strings.Join(b, " ")
		tx := Text{Inhalt: inhalt, Schriftgrad: 5 + zufall.Float64()*90}
		tx.BreiteGrenze = tx.FeldBreite()
		if g := tx.Gesetzt(); g != inhalt {
			fehler++
			t.Errorf("Grad %v, Breite %v: %q bricht um zu %q", tx.Schriftgrad, tx.BreiteGrenze, inhalt, g)
		}
	}
}

// Eine Einrückung, die breiter ist als das Feld, ergibt eine Zeile nur aus Leerzeichen (Beobachtung, kein Soll).
func TestTextfeldGrenzfallEinrueckungBreiterAlsFeld(t *testing.T) {
	tx := Text{Inhalt: "        x", Schriftgrad: 20}
	tx.BreiteGrenze = 20
	t.Logf("Zeilen: %q", strings.Split(tx.Gesetzt(), "\n"))
}

// Der Merker des Umbruchs bleibt begrenzt: Viele verschiedene Breiten (Ziehen am Seitengriff) leeren ihn, sobald die
// geschätzte Belegung umbruchSpeicherMax übersteigt. Diesen Zweig prüft bisher kein Test und kein Mutant.
func TestTextfeldGrenzfallMerkerBegrenzt(t *testing.T) {
	schriftMu.Lock()
	alt := umbruchSpeicherMax
	umbruchSpeicherMax = 4096
	clear(umbruchSpeicher)
	umbruchSpeicherBytes = 0
	schriftMu.Unlock()
	defer func() {
		schriftMu.Lock()
		umbruchSpeicherMax = alt
		clear(umbruchSpeicher)
		umbruchSpeicherBytes = 0
		schriftMu.Unlock()
	}()
	tx := Text{Inhalt: "eins zwei drei vier fünf sechs sieben acht", Schriftgrad: 12}
	groesste := 0
	for i := 0; i < 500; i++ {
		tx.BreiteGrenze = 20 + float64(i)*0.37
		_ = tx.Gesetzt()
		schriftMu.Lock()
		groesste = max(groesste, len(umbruchSpeicher))
		if umbruchSpeicherBytes > umbruchSpeicherMax {
			t.Errorf("Belegung %d über der Grenze %d", umbruchSpeicherBytes, umbruchSpeicherMax)
		}
		schriftMu.Unlock()
	}
	if groesste >= 500 || groesste == 0 {
		t.Errorf("Merker hielt bis zu %d Einträge bei Grenze 4096 Byte", groesste)
	}
}

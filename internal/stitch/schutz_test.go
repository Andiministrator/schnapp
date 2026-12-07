// SPDX-License-Identifier: GPL-3.0-or-later

package stitch

import "testing"

// Verify #523 V-1: Der Schutz aus Karte #522 (Leerraum mit Fehlzeilen gewinnt nicht über die Bänder gegen einen
// fehlerfreien Besten) bleibt neben der Regel aus #523 nötig, wenn die Fehlzeilen des Leerraum-Versatzes alle unter dem
// Zeiger liegen (bruch == 0):
// feste Leiste (zwei Bänder, Periode 20, wandernder Block), unten Leerraum mit sechs Zeilen Inhalt. Der wahre Versatz
// 210 ist fehlerfrei, trägt aber in jeder Zeile zwei Bandfehler (Leiste); der falsche 240 (Vielfaches der Periode) ist
// Leerraum mit 12 Fehlzeilen, alle im Zeigerband.
func TestLeisteLeerraumFehlzeilenUnterZeiger(t *testing.T) {
	const h, wahr = 500, 210
	// inhalt: Zeilen Inhalt im Leerraum. Mit 1 oder 2 Zeilen liegt schon die Fassung vor #523 falsch (Bandfehler der
	// Leiste gegen sehr wenig Inhalt; nicht Gegenstand dieses Tests).
	for _, inhalt := range []int{6, 4} {
		s := kSeite(h+wahr, func(y int) bool { return y >= 210 && y < 520 && (y < 460 || y >= 460+inhalt) })
		p, n := kAusschnitt(s, 0, h), kAusschnitt(s, wahr, h)
		leisteBild(p, 100)
		leisteBild(n, 300)
		for _, erw := range []int{0, wahr, 240} {
			z := Neu(p, Grenzen{})
			z.Ausblenden(h/2-40, h/2+40)
			sch, err := z.Haenge(n, erw)
			if err != nil || sch.Versatz != wahr {
				t.Errorf("%d Zeilen Inhalt, Vermutung %d: Versatz %d, %v; erwartet %d", inhalt, erw, sch.Versatz, err, wahr)
			}
		}
	}
}

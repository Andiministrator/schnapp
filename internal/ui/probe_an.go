// SPDX-License-Identifier: GPL-3.0-or-later

//go:build probe

package ui

import (
	"fmt"
	"image"
	"os"
)

// probeAutoWahl: Probe-Build für automatische Läufe in einem virtuellen KWin (go build -tags probe). Das Overlay wählt
// dann ohne Eingabe den ganzen ersten Monitor. Nie in ausgelieferten Programmen (install.sh und CI bauen ohne Tag).
const probeAutoWahl = true

// ProbeBuild meldet den Probe-Build; schnapp --version hängt dann „+probe“ an (F-179).
const ProbeBuild = probeAutoWahl

// probeOhneFolgebildBeiZug schaltet im Probe-Build das Folgebild je Zeigerzug ab (SCHNAPP_PROBE_OHNE_FOLGEBILD=1), um
// es für die Messung F-235 zu vergleichen; im Normalbau gibt es die Weiche nicht.
var probeOhneFolgebildBeiZug = os.Getenv("SCHNAPP_PROBE_OHNE_FOLGEBILD") != ""

// probeLeisteAus: Im Drehbuch-Lauf (scripts/probe.sh setzt SCHNAPP_PROBE_LEISTE_AUS=1) startet die Leiste der letzten
// Aufnahmen ausgeschaltet, und ihr Schalter wird nicht in settings.ini gemerkt (ADR-0036 Punkt 2, Lehre aus F-539):
// Drehbücher mit festen Leinwandkoordinaten bleiben gültig, und ein Umschalten kippt den nächsten Lauf nicht.
// Derselbe Schalter hält im Drehbuch-Lauf tools.ini aus dem Spiel (werkzeugstile.go, F-932).
var probeLeisteAus = os.Getenv("SCHNAPP_PROBE_LEISTE_AUS") != ""

// probeBereich: Mit SCHNAPP_PROBE_BEREICH="X,Y,B,H" (physische Pixel des ersten Monitors) wählt das Overlay im
// Probe-Build diesen Bereich statt des ganzen Monitors, ohne bekannten Zeiger (Probe der Scroll-Aufnahme, Karte #504).
// Leer oder unlesbar: der ganze Monitor.
var probeBereich = func() image.Rectangle {
	var x, y, b, h int
	if n, err := fmt.Sscanf(os.Getenv("SCHNAPP_PROBE_BEREICH"), "%d,%d,%d,%d", &x, &y, &b, &h); err != nil || n != 4 || b < 1 || h < 1 {
		return image.Rectangle{}
	}
	return image.Rect(x, y, x+b, y+h)
}()

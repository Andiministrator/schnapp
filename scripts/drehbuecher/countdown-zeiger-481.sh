#!/bin/bash
# SPDX-License-Identifier: GPL-3.0-or-later
# Sichtprobe Karte #481 (F-1537): Zeigerform in der Aufnahme mit --cursor nach sichtbarem Countdown. Aufruf (die
# Fernbedienung baut --innen nicht selbst):
#   GOFLAGS= go build -race -trimpath -tags novulkan,nox11,probe -o tmp/probe/fernbedienung ./cmd/schnapp-fernbedienung
#   scripts/probe.sh --zeit 120 --innen scripts/drehbuecher/countdown-zeiger-481.sh   (nie direkt starten)
# Der Zeiger steht auf der Plakettenmitte (Mitte des gemerkten Bereichs). Drei Aufnahmen mit gleicher Zeigerlage:
#   a) --repeat --cursor ohne Countdown, b) --repeat --cursor --delay=2, c) --repeat ohne --cursor.
# Schritt 0: Zeichnet KWin im virtuellen Lauf überhaupt einen Zeiger? Ist a gleich c, nein: dann ist die Probe hier nicht
# möglich (Echtprobe nötig). Sonst gilt F-1537 als widerlegt, wenn b gleich a ist (der Zeiger des Programms darunter,
# nicht die Hand der Plakette), und als bestätigt, wenn b von a abweicht (Bereich um den Zeiger ansehen).
set -u
wurzel="$PWD"
[ -x "$wurzel/scripts/probe.sh" ] || { echo "probe.sh: nicht in der Wurzel des Repos ($wurzel)"; exit 1; }
probe="$wurzel/tmp/probe"
[ "${PROBE_INNEN:-}" = 1 ] || { echo "probe.sh: nur über scripts/probe.sh --innen aufrufen"; exit 1; }
for ordner in "${HOME:-}" "${XDG_CONFIG_HOME:-}" "${XDG_STATE_HOME:-}"; do
	case "$ordner" in
	"$probe/"*) ;;
	*) echo "probe.sh: Ordner außerhalb von tmp/probe ($ordner), Abbruch"; exit 1 ;;
	esac
done
fotos="$probe/fotos/countdown-zeiger-481-$(date +%Y%m%d-%H%M%S)"
mkdir -p "$HOME/Bilder" "$fotos" "$XDG_STATE_HOME/schnapp"
printf 'XDG_PICTURES_DIR="$HOME/Bilder"\n' > "$XDG_CONFIG_HOME/user-dirs.dirs"
fehler=0

monitor="$("$probe/schnapp" --list-screens --json | sed -n 's/.*"name":"\([^"]*\)".*/\1/p' | head -1)"
echo "Monitor: $monitor"
printf '{"monitor":"%s","size":{"X":1600,"Y":1000},"scale":1,"area":{"Min":{"X":400,"Y":300},"Max":{"X":1000,"Y":700}}}\n' \
	"$monitor" > "$XDG_STATE_HOME/schnapp/last-area.json"

# Heller Grund hinter dem Bereich, damit ein Zeiger sichtbar wird; der Zeiger steht auf der Plakettenmitte.
printf 'empfaenger 300 200 1000 600\nzeiger 700 500\nwarte 30000\n' > "$fotos/halter.txt"
FOTOS="$fotos" "$probe/fernbedienung" "$fotos/halter.txt" > "$fotos/halter-ausgabe.txt" 2>&1 &
fb=$!
sleep 2

"$probe/schnapp" --repeat --cursor "--output=$fotos/a-ohne-countdown.png" > /dev/null 2> "$probe/stderr-a.txt"
echo "Exit a: $?"
SCHNAPP_DEBUG=1 "$probe/schnapp" --repeat --cursor --delay=2 "--output=$fotos/b-mit-countdown.png" > /dev/null 2> "$probe/stderr-b.txt"
echo "Exit b: $?"
"$probe/schnapp" --repeat "--output=$fotos/c-ohne-zeiger.png" > /dev/null 2> "$probe/stderr-c.txt"
echo "Exit c: $?"
grep -E 'include-cursor|Countdown|countdown' "$probe/stderr-b.txt"

if cmp -s "$fotos/a-ohne-countdown.png" "$fotos/c-ohne-zeiger.png"; then
	echo "KEIN ZEIGER: a gleich c, KWin zeichnet im virtuellen Lauf keinen Zeiger ein, Echtprobe nötig"
	fehler=1
else
	echo "Zeiger sichtbar (a weicht von c ab)"
	if cmp -s "$fotos/a-ohne-countdown.png" "$fotos/b-mit-countdown.png"; then
		echo "OK: b gleich a (der Zeiger des Programms darunter), die Befürchtung F-1537 trifft nicht zu"
	else
		echo "BEFUND: b weicht von a ab (F-1537 bestätigt, die Probe fällt durch), Bereich um 300,200 ansehen"
		fehler=1
	fi
fi
kill -TERM "$fb" 2> /dev/null
wait "$fb" 2> /dev/null
echo "-- Fotos: $fotos"
ls "$fotos"
[ "$fehler" = 0 ] && echo "BESTANDEN (F-1537 nicht bestätigt)" || { echo "probe.sh: DURCHGEFALLEN (oder nicht entscheidbar, siehe oben)"; exit 1; }

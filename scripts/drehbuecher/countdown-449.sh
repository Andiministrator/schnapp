#!/bin/bash
# SPDX-License-Identifier: GPL-3.0-or-later
# Sichtprobe Karte #449 (ADR-0042 Nachtrag 3): sichtbarer Countdown über dem Ziel. Aufruf (die Fernbedienung baut
# --innen nicht selbst):
#   GOFLAGS= go build -race -trimpath -tags novulkan,nox11,probe -o tmp/probe/fernbedienung ./cmd/schnapp-fernbedienung
#   scripts/probe.sh --zeit 120 --innen scripts/drehbuecher/countdown-449.sh   (nie direkt starten)
# Lauf 1: --repeat --delay=3 über einem gemerkten Bereich; Fotos während des Countdowns zeigen Rahmen und Plakette, die
# abgelegte Aufnahme zeigt sie nicht. Lauf 2: Klick auf die Plakette bricht ab
# (Exit 3, nichts abgelegt). Lauf 3: --screen=NAME --delay=2, Plakette in der Mitte, ohne Rahmen. Lauf 4: --region --delay=2.
# Danach die Aufnahmen ansehen: ganz schwarz (der virtuelle Bildschirm ist leer), keine Spur der Anzeige.
# Lauf 5 (F-1519): heller Grund — die Fernbedienung stellt eine hellgrüne Fläche hinter den Bereich; die Aufnahme mit
# Countdown muss bytegleich zu der ohne sein (--output schreibt ein reines PNG) und sich von der schwarzen unterscheiden.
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
fotos="$probe/fotos/countdown-449-$(date +%Y%m%d-%H%M%S)"
mkdir -p "$HOME/Bilder" "$fotos" "$XDG_STATE_HOME/schnapp"
printf 'XDG_PICTURES_DIR="$HOME/Bilder"\n' > "$XDG_CONFIG_HOME/user-dirs.dirs"
fehler=0
pruefe() { if [ "$2" = "$3" ]; then echo "OK   $1 ($2)"; else echo "FEHL $1: $2, erwartet $3"; fehler=1; fi; }
aufnahmen() { find "$HOME/Bilder/schnapp" -type f -name '*.png' ! -path '*/.thumbnails/*' 2> /dev/null | sort; }

monitor="$("$probe/schnapp" --list-screens --json | sed -n 's/.*"name":"\([^"]*\)".*/\1/p' | head -1)"
echo "Monitor: $monitor"
# Gemerkter Bereich 400,300 bis 1000,700 im Bild 1600×1000 (Skala 1); --repeat nimmt ihn ohne Overlay.
printf '{"monitor":"%s","size":{"X":1600,"Y":1000},"scale":1,"area":{"Min":{"X":400,"Y":300},"Max":{"X":1000,"Y":700}}}\n' \
	"$monitor" > "$XDG_STATE_HOME/schnapp/last-area.json"

# Drehbücher der Fernbedienung (nur Fotos bzw. ein Klick).
printf 'warte 1000\nfoto countdown-a\nwarte 600\nfoto countdown-b\n' > "$fotos/fotos.txt"
printf 'warte 1200\nfoto vor-klick\nklick 700 500\n' > "$fotos/klick.txt"
printf 'warte 900\nfoto monitor\n' > "$fotos/monitor.txt"
printf 'warte 900\nfoto region\n' > "$fotos/region.txt"

echo "== Lauf 1: --repeat --delay=3"
vorher="$(aufnahmen | wc -l)"
SCHNAPP_DEBUG=1 "$probe/schnapp" --repeat --delay=3 --no-editor > "$probe/stdout-1.txt" 2> "$probe/stderr-1.txt" &
pid=$!
FOTOS="$fotos" "$probe/fernbedienung" "$fotos/fotos.txt" 2>&1
wait "$pid"
pruefe "Lauf 1 Exit" "$?" 0
pruefe "Lauf 1 abgelegt" "$(($(aufnahmen | wc -l) - vorher))" 1
neu="$(head -1 "$probe/stdout-1.txt")"
[ -f "$neu" ] && cp -- "$neu" "$fotos/aufnahme-1.png"
grep -E 'Countdown|countdown' "$probe/stderr-1.txt"

echo "== Lauf 2: Klick auf die Plakette"
vorher="$(aufnahmen | wc -l)"
SCHNAPP_DEBUG=1 "$probe/schnapp" --repeat --delay=5 --no-editor > "$probe/stdout-2.txt" 2> "$probe/stderr-2.txt" &
pid=$!
start=$(date +%s)
FOTOS="$fotos" "$probe/fernbedienung" "$fotos/klick.txt" 2>&1
wait "$pid"
pruefe "Lauf 2 Exit (abgebrochen)" "$?" 3
pruefe "Lauf 2 abgelegt" "$(($(aufnahmen | wc -l) - vorher))" 0
dauer=$(($(date +%s) - start))
[ "$dauer" -lt 5 ] && echo "OK   Abbruch vor Ablauf ($dauer s)" || { echo "FEHL Abbruch erst nach $dauer s"; fehler=1; }

echo "== Lauf 3: --screen=$monitor --delay=2"
SCHNAPP_DEBUG=1 "$probe/schnapp" "--screen=$monitor" --delay=2 --no-editor > "$probe/stdout-3.txt" 2> "$probe/stderr-3.txt" &
pid=$!
FOTOS="$fotos" "$probe/fernbedienung" "$fotos/monitor.txt" 2>&1
wait "$pid"
pruefe "Lauf 3 Exit" "$?" 0
neu="$(head -1 "$probe/stdout-3.txt")"
[ -f "$neu" ] && cp -- "$neu" "$fotos/aufnahme-3.png"

echo "== Lauf 4: --region --delay=2 (das Probe-Overlay wählt den ganzen ersten Monitor)"
SCHNAPP_DEBUG=1 "$probe/schnapp" --region --delay=2 --no-editor > "$probe/stdout-4.txt" 2> "$probe/stderr-4.txt" &
pid=$!
FOTOS="$fotos" "$probe/fernbedienung" "$fotos/region.txt" 2>&1
wait "$pid"
pruefe "Lauf 4 Exit" "$?" 0
neu="$(head -1 "$probe/stdout-4.txt")"
[ -f "$neu" ] && cp -- "$neu" "$fotos/aufnahme-4.png"

echo "== Lauf 5: heller Grund, Pixelvergleich (F-1519)"
# Lauf 4 hat den gemerkten Bereich auf den ganzen Monitor gesetzt: wieder 400,300 bis 1000,700, ganz im hellen Grund.
printf '{"monitor":"%s","size":{"X":1600,"Y":1000},"scale":1,"area":{"Min":{"X":400,"Y":300},"Max":{"X":1000,"Y":700}}}\n' \
	"$monitor" > "$XDG_STATE_HOME/schnapp/last-area.json"
# Das Foto macht eine zweite Fernbedienung (die erste hält nur die Fläche).
printf 'empfaenger 300 200 1000 600\nwarte 9000\n' > "$fotos/hell.txt"
printf 'warte 1200\nfoto hell-countdown\n' > "$fotos/hell-foto.txt"
"$probe/schnapp" --repeat "--output=$fotos/hell-schwarz.png" > /dev/null 2> "$probe/stderr-5a.txt"
pruefe "Lauf 5 schwarz Exit" "$?" 0
FOTOS="$fotos" "$probe/fernbedienung" "$fotos/hell.txt" > "$fotos/hell-fernbedienung.txt" 2>&1 &
fb=$!
sleep 1.5
"$probe/schnapp" --repeat "--output=$fotos/hell-ohne.png" > /dev/null 2> "$probe/stderr-5b.txt"
pruefe "Lauf 5 ohne Countdown Exit" "$?" 0
SCHNAPP_DEBUG=1 "$probe/schnapp" --repeat --delay=3 "--output=$fotos/hell-mit.png" > /dev/null 2> "$probe/stderr-5c.txt" &
pid=$!
FOTOS="$fotos" "$probe/fernbedienung" "$fotos/hell-foto.txt" 2>&1
wait "$pid"
pruefe "Lauf 5 mit Countdown Exit" "$?" 0
wait "$fb"
grep -E 'Countdown|countdown' "$probe/stderr-5c.txt"
if cmp -s "$fotos/hell-ohne.png" "$fotos/hell-schwarz.png"; then
	echo "FEHL Lauf 5: heller Grund fehlt (Aufnahme gleich der schwarzen)"; fehler=1
else echo "OK   Lauf 5 heller Grund sichtbar"; fi
if cmp -s "$fotos/hell-ohne.png" "$fotos/hell-mit.png"; then echo "OK   Lauf 5 keine Spur des Countdowns (bytegleich)"; else
	echo "FEHL Lauf 5: Aufnahme mit Countdown weicht ab"; fehler=1
fi

echo "-- Fotos: $fotos"
ls "$fotos"
if [ "$fehler" = 0 ]; then echo "BESTANDEN (Fotos ansehen: Rahmen und Plakette in countdown-a/b und hell-countdown, nicht in aufnahme-1/3)"; else
	echo "probe.sh: DURCHGEFALLEN"
	exit 1
fi

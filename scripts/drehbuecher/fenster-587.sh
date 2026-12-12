#!/bin/bash
# SPDX-License-Identifier: GPL-3.0-or-later
# Echtprobe Karte #587 (Kritik 12.12. K-1, ADR-0016 Nachtrag 18): Fensteraufnahme im virtuellen KWin, Titel und Programm
# aus org.kde.KWin.getWindowInfo im Dateinamen. Aufruf (die Fernbedienung baut --innen nicht selbst):
#   GOFLAGS= go build -race -trimpath -tags novulkan,nox11,probe -o tmp/probe/fernbedienung ./cmd/schnapp-fernbedienung
#   scripts/probe.sh --zeit 120 --innen scripts/drehbuecher/fenster-587.sh   (nie direkt starten)
# Ablauf: kwrite öffnet probe-587.txt, schnapp --window --no-editor wartet auf die Fensterwahl, die Fernbedienung klickt
# in die Mitte des Bildschirms (dort liegt das kwrite-Fenster). Muster [library] name = {app}_{window}_{n}: Der Pfad auf
# stdout muss das Programm (org.kde.kwrite) und den Titel (probe-587.txt) tragen. Braucht kwrite auf dem Rechner.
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
[ -x "$probe/fernbedienung" ] || { echo "fernbedienung fehlt (siehe Kopf)"; exit 1; }
command -v kwrite > /dev/null || { echo "kwrite fehlt"; exit 1; }
fotos="$probe/fotos/fenster-587-$(date +%Y%m%d-%H%M%S)"
mkdir -p "$HOME/Bilder" "$fotos" "$XDG_CONFIG_HOME/schnapp"
printf 'XDG_PICTURES_DIR="$HOME/Bilder"\n' > "$XDG_CONFIG_HOME/user-dirs.dirs"
einst="$XDG_CONFIG_HOME/schnapp/settings.ini"
[ -e "$einst" ] && cp "$einst" "$fotos/settings.ini.vorher"
printf '[library]\nname = {app}_{window}_{n}\n' > "$einst"
fehler=0

printf 'Probe 587\n' > "$fotos/probe-587.txt"
QT_QPA_PLATFORM=wayland kwrite "$fotos/probe-587.txt" > "$fotos/kwrite.txt" 2>&1 &
kw=$!
kw_start="$(cut -d' ' -f22 "/proc/$kw/stat" 2> /dev/null)"
sleep 4
printf 'warte 1500\nfoto vor-klick\nklick 800 500\n' > "$fotos/klick.txt"

SCHNAPP_DEBUG=1 "$probe/schnapp" --window --no-editor > "$fotos/stdout.txt" 2> "$fotos/stderr.txt" &
sn=$!
FOTOS="$fotos" "$probe/fernbedienung" "$fotos/klick.txt" > "$fotos/fernbedienung.txt" 2>&1
wait "$sn"
code=$?
echo "schnapp Exit $code"
pfad="$(head -n 1 "$fotos/stdout.txt")"
echo "Pfad: $pfad"
grep -E '\[capture\]' "$fotos/stderr.txt" | head -n 5
case "$pfad" in
*org.kde.kwrite_*probe-587.txt*) echo "OK   Programm und Titel im Namen" ;;
*) echo "FEHL Programm oder Titel fehlt im Namen"; fehler=1 ;;
esac
[ "$code" = 0 ] || fehler=1

# Nur das eigene kwrite beenden: PID, Startzeit und Name wie beim Start.
if [ -n "$kw_start" ] && [ "$(cut -d' ' -f22 "/proc/$kw/stat" 2> /dev/null)" = "$kw_start" ] &&
	[ "$(cat "/proc/$kw/comm" 2> /dev/null)" = kwrite ]; then
	kill -TERM "$kw"
fi
if [ -e "$fotos/settings.ini.vorher" ]; then cp "$fotos/settings.ini.vorher" "$einst"; else mv "$einst" "$fotos/settings.ini.probe"; fi
echo "Fotos: $fotos"
exit "$fehler"

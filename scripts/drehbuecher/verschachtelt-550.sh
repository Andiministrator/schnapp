#!/bin/bash
# SPDX-License-Identifier: GPL-3.0-or-later
# Karte #550: läuft in sway, nie direkt:
#   KOMPOSITOR=labwc scripts/sway-probe.sh scripts/drehbuecher/verschachtelt-550.sh
# KOMPOSITOR: cosmic, labwc, niri oder wayfire. Startet ihn verschachtelt (Wayland-Backend, weil
# WAYLAND_DISPLAY gesetzt ist; ohne es griffe er nach dem echten Bildschirm) als eigenes Kind, nimmt darin mit Schnapp
# auf und beendet ihn über seine PID. Hyprland fehlt bewusst (ADR-0080 Nachtrag 4): Es versucht zuerst DRM über logind
# (TakeControl der laufenden Sitzung, scheiterte am 10.12. nur an „busy“) und läuft verschachtelt in sway mit pixman
# nicht (kein Allocator).
set -u
w="$SCHNAPP_WURZEL"
p="$w/tmp/probe"
case "$HOME" in "$p/"*) ;; *) echo "HOME außerhalb von tmp/probe, Abbruch"; exit 1 ;; esac
[ -n "${WAYLAND_DISPLAY:-}" ] || { echo "kein WAYLAND_DISPLAY: der Compositor liefe nicht verschachtelt, Abbruch"; exit 1; }
k="${KOMPOSITOR:-}"
case "$k" in cosmic | labwc | niri | wayfire) ;; *) echo "KOMPOSITOR fehlt oder unbekannt: $k"; exit 1 ;; esac
aus="$p/sway/fotos-$k-$(date +%H%M%S)"
mkdir -p "$aus"
export SCHNAPP_DEBUG=1
s="$p/schnapp-normal"
# Den neuen Socket am Zeitstempel erkennen: ein liegengebliebener Socket eines früheren Laufs wird wiederverwendet.
marke="$aus/start"
touch "$marke"
sleep 1
# Ohne DISPLAY: sways Xwayland verleitete die Compositoren sonst zum X11-Backend. Die wlroots-Compositoren erben von
# sway WLR_BACKENDS=headless und bekommen hier das Wayland-Backend.
case "$k" in
cosmic) env -u DISPLAY RUST_LOG=warn cosmic-comp --no-xwayland > "$aus/kompositor.log" 2>&1 & ;;
labwc) env -u DISPLAY WLR_BACKENDS=wayland labwc -s true > "$aus/kompositor.log" 2>&1 & ;;
wayfire) env -u DISPLAY WLR_BACKENDS=wayland wayfire > "$aus/kompositor.log" 2>&1 & ;;
niri) env -u DISPLAY RUST_LOG=warn niri > "$aus/kompositor.log" 2>&1 & ;;
esac
kind=$!
neu=""
for i in $(seq 1 60); do
	sleep 0.5
	neu=$(find "$XDG_RUNTIME_DIR" -maxdepth 1 -type s -name 'wayland-[0-9]*' -newer "$marke" ! -name "$WAYLAND_DISPLAY" -printf '%f\n' | head -1)
	[ -n "$neu" ] && break
	kill -0 "$kind" 2>/dev/null || break
done
echo "sway: $WAYLAND_DISPLAY, $k: ${neu:-keins} (PID $kind)"
if [ -z "$neu" ]; then
	tail -20 "$aus/kompositor.log"
	kill "$kind" 2>/dev/null; wait "$kind"; exit 1
fi
sleep 2
groesse() { file -b "$1" | grep -o '[0-9]* x [0-9]*'; }
nimm() { # NAME ARGUMENTE…
	local n="$1"; shift
	WAYLAND_DISPLAY="$neu" timeout 30 "$s" "$@" --output="$aus/$n.png" --json 2> "$aus/$n.err"
	echo "  $n: Exit $? $(groesse "$aus/$n.png" 2>/dev/null)"
	grep -v '^\[' "$aus/$n.err" | head -3
	grep -E '\[(capture|wlroots|schicht)' "$aus/$n.err" | head -4
}
echo "== Monitore"; WAYLAND_DISPLAY="$neu" timeout 20 "$s" --list-screens --json
echo "== Bildschirm (ext)"
nimm a-screen --screen
nimm b-screen-zeiger --screen --cursor
echo "== wlr-screencopy erzwungen (COSMIC hat es nicht: dort erwartet Meldung)"
SCHNAPP_WLR_SCREENCOPY=1 nimm c-wlr --screen
echo "== Overlay des Normalbaus offen halten und fotografieren"
WAYLAND_DISPLAY="$neu" timeout 8 "$s" --region --no-editor 2> "$aus/d-overlay-lauf.err" &
sleep 4
nimm d-overlay --screen
wait $!
grep 'overlay\]' "$aus/d-overlay-lauf.err" | head -4
kill "$kind" 2>/dev/null; wait "$kind"
echo "$k Ende; Fotos: $aus"
tail -5 "$aus/kompositor.log"

#!/bin/bash
# SPDX-License-Identifier: GPL-3.0-or-later
# Läuft in sway (über exec der Konfiguration von scripts/sway-probe.sh, nie direkt). Ausgabe nach tmp/probe/sway/ergebnis-wlroots-461.txt.
set -u
w="$SCHNAPP_WURZEL"
p="$w/tmp/probe"
case "$HOME" in "$p/"*) ;; *) echo "HOME außerhalb von tmp/probe, Abbruch"; exit 1 ;; esac
aus="$p/sway/fotos-$(date +%H%M%S)"
mkdir -p "$aus"
export SCHNAPP_DEBUG=1
echo "WAYLAND_DISPLAY=$WAYLAND_DISPLAY"
s="$p/schnapp-normal"
groesse() { file -b "$1" | grep -o '[0-9]* x [0-9]*'; }
nimm() { # NAME ARGUMENTE…
	local n="$1"; shift
	timeout 30 "$s" "$@" --output="$aus/$n.png" --json 2> "$aus/$n.err"; echo "  $n: Exit $? $(groesse "$aus/$n.png" 2>/dev/null)"
	grep -v '^\[' "$aus/$n.err" | head -3
}
echo "== Monitore"; timeout 20 "$s" --list-screens --json
echo "== ext"
nimm a-ext --screen=HEADLESS-1
nimm a-ext-zeiger --screen=HEADLESS-1 --cursor
echo "== wlr-screencopy"
SCHNAPP_WLR_SCREENCOPY=1 nimm b-wlr --screen=HEADLESS-1
echo "== Editor als sichtbares Fenster"
timeout 90 "$s" "$w/brand/cd/ui-beispiel.png" 2> "$aus/editor.err" &
sleep 4
nimm c-editor --screen=HEADLESS-1
echo "== Drehung 90"
swaymsg output HEADLESS-1 transform 90 > /dev/null; sleep 2
nimm d-ext-90 --screen=HEADLESS-1
SCHNAPP_WLR_SCREENCOPY=1 nimm e-wlr-90 --screen=HEADLESS-1
swaymsg output HEADLESS-1 transform flipped > /dev/null; sleep 2
nimm d2-ext-gespiegelt --screen=HEADLESS-1
SCHNAPP_WLR_SCREENCOPY=1 nimm e2-wlr-gespiegelt --screen=HEADLESS-1
swaymsg output HEADLESS-1 transform normal > /dev/null; sleep 1
echo "== Zweiter Monitor, Skala 2"
swaymsg create_output > /dev/null; sleep 1
swaymsg output HEADLESS-2 resolution 800x600 scale 2 position 1280 0 > /dev/null; sleep 2
timeout 20 "$s" --list-screens
nimm f-alle --screen
SCHNAPP_WLR_SCREENCOPY=1 nimm f2-alle-wlr --screen
nimm g-zweiter --screen=HEADLESS-2
echo "== Probe-Build: Bereich über das Overlay (layer-shell), ohne Editor, in die Bibliothek"
ln -sfn "$p/run/$WAYLAND_DISPLAY" "$p/run/schnapp-probe"
PROBE_INNEN=1 WAYLAND_DISPLAY=schnapp-probe timeout 40 "$p/schnapp" --region --no-editor 2> "$aus/h-region.err"; echo "  region: Exit $?"
grep -v '^\[' "$aus/h-region.err" | head -3
find "$HOME/Bilder/schnapp" -name '*.png' -newer "$aus/a-ext.png" 2>/dev/null | head -3
echo "== Overlay des Normalbaus offen halten und fotografieren"
timeout 8 "$s" --region --no-editor 2> "$aus/i-overlay-lauf.err" &
sleep 4
nimm i-overlay --screen=HEADLESS-1
nimm i2-overlay-zweiter --screen=HEADLESS-2
wait
grep 'overlay\]' "$aus/i-overlay-lauf.err" | head -4
echo "Fotos: $aus"

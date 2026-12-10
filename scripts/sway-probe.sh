#!/bin/bash
# SPDX-License-Identifier: GPL-3.0-or-later
# Probe ADR-0080 (Karte #461): Schnapp in einem kopflosen sway auf eigenem D-Bus, mit HOME, XDG-Ordnern und
# Laufzeitordner unter tmp/probe/. sway startet das innere Skript selbst und beendet sich danach (swaymsg exit);
# timeout ist die harte Grenze für sway und alles, was es startet (nur der eigene Kindprozess, keine Suche nach Namen).
# Aufruf aus der Wurzel des Repos: scripts/sway-probe.sh [DREHBUCH] (Voreinstellung scripts/drehbuecher/wlroots-461.sh;
# Ergebnis in tmp/probe/sway/ergebnis-<Drehbuch>.txt, Fotos daneben). Weiteres Drehbuch: verschachtelt-550.sh
# mit KOMPOSITOR=cosmic|labwc|niri|wayfire (Compositor verschachtelt in sway, Karte #550; nie Hyprland).
# Vorher bauen: GOFLAGS= go build -trimpath -tags novulkan,nox11 -o tmp/probe/schnapp-normal ./cmd/schnapp
#               GOFLAGS= go build -trimpath -tags novulkan,nox11,probe -o tmp/probe/schnapp ./cmd/schnapp
set -u
wurzel="$PWD"
[ -x "$wurzel/scripts/sway-probe.sh" ] || { echo "nicht in der Wurzel des Repos ($wurzel)"; exit 1; }
[ -x "$wurzel/tmp/probe/schnapp-normal" ] || { echo "tmp/probe/schnapp-normal fehlt"; exit 1; }
drehbuch="$(realpath -e -- "${1:-$wurzel/scripts/drehbuecher/wlroots-461.sh}")" || exit 2
p="$wurzel/tmp/probe"
ergebnis="$p/sway/ergebnis-$(basename "$drehbuch" .sh).txt"
heim="$p/home-sway"
mkdir -p "$heim/.config/schnapp" "$heim/Bilder" "$p/run" "$p/sway"
chmod 700 "$p/run"
cat > "$heim/.config/user-dirs.dirs" <<'X'
XDG_PICTURES_DIR="$HOME/Bilder"
X
printf '[capture]\nopen-editor = false\nsound = no\nscreen = all\n' > "$heim/.config/schnapp/settings.ini"
cat > "$p/sway/konfig" <<X
output HEADLESS-1 resolution 1280x800 position 0 0
exec sh -c 'bash $drehbuch > $ergebnis 2>&1; swaymsg exit'
X
export PROBE_AUSSENBUS="${DBUS_SESSION_BUS_ADDRESS:-}"
env -u WAYLAND_DISPLAY -u DISPLAY -u SWAYSOCK HOME="$heim" XDG_CONFIG_HOME="$heim/.config" XDG_DATA_HOME="$heim/.local/share" \
	XDG_STATE_HOME="$heim/.local/state" XDG_CACHE_HOME="$heim/.cache" XDG_RUNTIME_DIR="$p/run" \
	WLR_BACKENDS=headless WLR_LIBINPUT_NO_DEVICES=1 WLR_RENDERER=pixman SCHNAPP_WURZEL="$wurzel" \
	timeout -k 5 240 dbus-run-session -- sway -c "$p/sway/konfig" > "$p/sway/sway.log" 2>&1
echo "sway Exit $?"
cat "$ergebnis"

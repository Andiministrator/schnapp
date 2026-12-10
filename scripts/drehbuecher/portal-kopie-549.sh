#!/bin/bash
# SPDX-License-Identifier: GPL-3.0-or-later
# Probe ADR-0079 Nachtrag 1 (Karte #549) im virtuellen KWin: Kopie des Portals mit [capture] portal-copy = ask (Klick
# auf „Delete copy“ bzw. „Keep“ durch die Attrappe), delete, keep und ask ohne Benachrichtigungsdienst.
# Vorher bauen: GOFLAGS= go build -race -trimpath -tags novulkan,nox11 -o tmp/probe/fake-notifications ./scripts/fake-notifications
# Aufruf: scripts/probe.sh --zeit 300 --innen scripts/drehbuecher/portal-kopie-549.sh   (nie direkt starten)
# Startet nur Prozesse, die von selbst enden (Attrappe mit Zeitgrenze, schnapp mit timeout, Helfer mit 30-min-Grenze;
# die Helfer enden hier nach dem Klick oder mit der Sitzung des virtuellen KWin). Löscht nichts selbst.
set -u
[ "${PROBE_INNEN:-}" = 1 ] || { echo "nur über scripts/probe.sh --innen"; exit 1; }
probe="$PWD/tmp/probe"
case "$HOME" in "$probe/"*) ;; *) echo "HOME außerhalb von tmp/probe, Abbruch"; exit 1 ;; esac
export SCHNAPP_DEBUG=1
export XDG_CURRENT_DESKTOP=KDE
dbus-update-activation-environment --all && echo "Aktivierungsumgebung gesetzt"
ini="$HOME/.config/schnapp/settings.ini"
cp -- "$ini" "$HOME/settings.ini.vorher"
dbus-send --session --print-reply --dest=org.freedesktop.impl.portal.PermissionStore /org/freedesktop/impl/portal/PermissionStore org.freedesktop.impl.portal.PermissionStore.SetPermission string:screenshot boolean:true string:screenshot string: array:string:yes 2>&1 | tail -1
bilder="$(xdg-user-dir PICTURES 2>/dev/null || echo "$HOME/Pictures")"
echo "Bilderordner: $bilder"
zaehle() { find "$bilder" -maxdepth 1 -name 'Screenshot*' -type f 2>/dev/null | wc -l; }
fehler=0
pruefe() { # NAME ERWARTET IST
	if [ "$2" = "$3" ]; then echo "OK   $1 ($3)"; else echo "FEHL $1: erwartet $2, ist $3"; fehler=1; fi
}
warte_auf() { # ERWARTET, höchstens 10 s
	for _ in $(seq 1 100); do [ "$(zaehle)" = "$1" ] && return; sleep 0.1; done
}
lauf() { # WAHL KLICK(leer: ohne Dienst) NAME ERWARTETE-DIFFERENZ
	printf '[capture]\nscreen = pointer\nopen-editor = false\nbackend = portal\nportal-copy = %s\n' "$1" > "$ini"
	local log="$HOME/notify-$3.txt" pid=""
	: > "$log"
	if [ -n "$2" ]; then
		"$probe/fake-notifications" "$log" 25 "$2" &
		pid=$!
		for _ in $(seq 1 50); do grep -q bereit "$log" && break; sleep 0.1; done
	fi
	local vorher; vorher="$(zaehle)"
	echo "== $3: portal-copy = $1, Klick „$2“"
	timeout 60 "$probe/schnapp" --screen --no-editor 2> "$HOME/stderr-$3.txt"; echo "exit $?"
	grep -v '^\[' "$HOME/stderr-$3.txt" | head -5
	warte_auf "$((vorher + $4))"
	sleep 1 # ein verspätetes Löschen fiele jetzt noch auf
	pruefe "$3" "$((vorher + $4))" "$(zaehle)"
	cat "$log"
	[ -z "$pid" ] || wait "$pid"
}
lauf ask delete ask-loeschen 0
lauf ask keep ask-behalten 1
lauf delete "" delete 0
lauf keep "" keep 1
lauf ask "" ask-ohne-dienst 1
grep -q -e 'also saved a copy' -e 'außerdem eine Kopie' "$HOME/stderr-ask-ohne-dienst.txt" && echo "OK   Pfad auf stderr ohne Dienst" || { echo "FEHL kein Pfad auf stderr ohne Dienst"; fehler=1; }
cp -- "$HOME/settings.ini.vorher" "$ini"
echo "Ergebnis: fehler=$fehler"

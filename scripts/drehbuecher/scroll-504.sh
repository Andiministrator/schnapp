#!/bin/bash
# SPDX-License-Identifier: GPL-3.0-or-later
# Probe der Scroll-Aufnahme (ADR-0073 Punkt 8, Karte #504) im virtuellen KWin. Aufruf (beides vorher bauen, --innen
# baut nur Schnapp selbst):
#   GOFLAGS= go build -race -trimpath -tags novulkan,nox11,probe -o tmp/probe/fernbedienung ./cmd/schnapp-fernbedienung
#   GOFLAGS= go build -trimpath -o tmp/probe/bildvergleich ./scripts/bildvergleich
#   scripts/probe.sh --zeit 240 --innen scripts/drehbuecher/scroll-504.sh   (nie direkt starten)
# Die Fernbedienung stellt eine Rollfläche 600×800 an 400,100 mit einer synthetischen Seite von 4000 Zeilen auf
# (Befehl rollflaeche, Seite als PNG daneben). Schnapp wählt im Probe-Build ohne Eingabe genau diese Fläche
# (SCHNAPP_PROBE_BEREICH), ohne bekannten Zeiger; der Zeiger steht auf der Fläche.
#   a) Schnapp rollt (SCHNAPP_PROBE_ROLLEN=fake_input statt Portal) bis zum Seitenende: Ergebnis gleich der Seite.
#   b) Kein Portal im virtuellen KWin: Rückfall, der Nutzer rollt selbst (Radereignisse der Fernbedienung, 90 Zeilen
#      alle 400 ms) bis zum Seitenende: Ergebnis gleich der Seite.
#   c) Schnapp rollt, nach 3 s Esc: Die Plakette hat die Tastatur (F-1618), der Lauf endet mit dem Bisherigen
#      (Exit 0, Höhe zwischen 800 und 4000, die oberen Zeilen gleich der Seite).
# Die Fläche bekommt per Klick den Tastaturfokus und meldet ihn („tastatur an/weg“): so zeigt a, ob die Plakette ihn
# der Seite während des Laufs nimmt (F-1618).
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
[ -x "$probe/fernbedienung" ] && [ -x "$probe/bildvergleich" ] || { echo "fernbedienung oder bildvergleich fehlt (siehe Kopf)"; exit 1; }
fotos="$probe/fotos/scroll-504-$(date +%Y%m%d-%H%M%S)"
mkdir -p "$HOME/Bilder" "$fotos"
printf 'XDG_PICTURES_DIR="$HOME/Bilder"\n' > "$XDG_CONFIG_HOME/user-dirs.dirs"
export SCHNAPP_PROBE_BEREICH=400,100,600,800 SCHNAPP_DEBUG=1
fehler=0

# flaeche NAME: neue Rollfläche (Versatz 0) mit dem Zeiger darauf; die PID steht danach in $fb.
flaeche() {
	printf 'rollflaeche 400 100 600 800 4000\nklick 700 500\nwarte 120000\n' > "$fotos/flaeche-$1.txt"
	FOTOS="$fotos" "$probe/fernbedienung" "$fotos/flaeche-$1.txt" > "$fotos/flaeche-$1-ausgabe.txt" 2>&1 &
	fb=$!
	sleep 2
	# Lebt die Fernbedienung nicht mehr (Fläche nicht aufgestellt), wären alle Befunde danach irreführend.
	kill -0 "$fb" 2> /dev/null || { echo "FEHLER: Fernbedienung für Fläche $1 beendet, siehe $fotos/flaeche-$1-ausgabe.txt"; exit 1; }
}
flaeche_weg() {
	kill -TERM "$fb" 2> /dev/null
	wait "$fb" 2> /dev/null
}
vergleich() { # NAME: Ergebnis gegen die ganze Seite
	if "$probe/bildvergleich" "$fotos/$1.png" "$fotos/rollflaeche-seite.png" > "$fotos/$1-vergleich.txt" 2>&1; then
		echo "OK $1: gleich der Seite"
	else
		echo "BEFUND $1: $(tr '\n' ' ' < "$fotos/$1-vergleich.txt")"
		fehler=1
	fi
}

# a) Schnapp rollt über fake_input.
flaeche a
SCHNAPP_PROBE_ROLLEN=fake_input "$probe/schnapp" --scroll --json "--output=$fotos/a.png" > "$fotos/a-aus.txt" 2> "$fotos/a-fehler.txt"
echo "Exit a: $? $(cat "$fotos/a-aus.txt")"
grep -E 'Scroll-Aufnahme|Fernsteuerung|Zeiger' "$fotos/a-fehler.txt"
flaeche_weg
vergleich a
# F-1618: Die Fläche hat nach dem Klick den Tastaturfokus; nimmt die Plakette ihn ihr während des Laufs?
echo "Tastaturfokus der Fläche in a: $(grep -o 'tastatur [a-z]*' "$fotos/flaeche-a-ausgabe.txt" | tr '\n' ' ')"

# b) Rückfall ohne Portal: der Nutzer rollt selbst.
flaeche b
"$probe/schnapp" --scroll --json "--output=$fotos/b.png" > "$fotos/b-aus.txt" 2> "$fotos/b-fehler.txt" &
sp=$!
# Erst rollen, wenn Schnapp sein erstes Bild hat: Die Hinweiszeile kommt vor der Plakette und dem ersten Bild (dazu
# 200 ms Ruhe); vorher gerollte Zeilen fehlten oben (erster Lauf: Ergebnis ab Seitenzeile 270).
for _ in $(seq 1 100); do
	grep -q 'RemoteDesktop' "$fotos/b-fehler.txt" && break # Hinweis in jeder Sprache
	sleep 0.2
done
sleep 1.5
: > "$fotos/rad-b.txt"
for _ in $(seq 1 45); do
	printf 'rad 700 500 6\nwarte 400\n' >> "$fotos/rad-b.txt"
done
FOTOS="$fotos" "$probe/fernbedienung" "$fotos/rad-b.txt" > "$fotos/rad-b-ausgabe.txt" 2>&1
wait "$sp"
echo "Exit b: $? $(cat "$fotos/b-aus.txt")"
grep -E 'Scroll-Aufnahme|RemoteDesktop' "$fotos/b-fehler.txt"
flaeche_weg
vergleich b

# c) Esc über die Plakette beendet einen laufenden Lauf.
flaeche c
SCHNAPP_PROBE_ROLLEN=fake_input "$probe/schnapp" --scroll --json "--output=$fotos/c.png" > "$fotos/c-aus.txt" 2> "$fotos/c-fehler.txt" &
sp=$!
sleep 3
printf 'foto c-laufend\ntaste Esc\n' > "$fotos/esc-c.txt"
FOTOS="$fotos" "$probe/fernbedienung" "$fotos/esc-c.txt" > "$fotos/esc-c-ausgabe.txt" 2>&1
wait "$sp"
code=$?
echo "Exit c: $code $(cat "$fotos/c-aus.txt")"
grep -E 'Scroll-Aufnahme' "$fotos/c-fehler.txt"
flaeche_weg
"$probe/bildvergleich" "$fotos/c.png" "$fotos/rollflaeche-seite.png" > "$fotos/c-vergleich.txt" 2>&1
cat "$fotos/c-vergleich.txt"
# Höhe echt zwischen 800 (ein Bild) und 4000 (ganze Seite): Esc kam mitten im Lauf.
hoehe_c="$(sed -n 's/^Größe 600x\([0-9]*\),.*/\1/p' "$fotos/c-vergleich.txt")"
if [ "$code" = 0 ] && [ -n "$hoehe_c" ] && [ "$hoehe_c" -gt 800 ] && [ "$hoehe_c" -lt 4000 ] &&
	grep -q 'abweichend im gemeinsamen Teil: 0 Pixel' "$fotos/c-vergleich.txt"; then
	echo "OK c: Esc beendet, Anfang der Seite abgelegt"
else
	echo "BEFUND c: Esc beendet den Lauf nicht wie erwartet"
	fehler=1
fi
echo "Fotos und Ausgaben: $fotos"
exit "$fehler"

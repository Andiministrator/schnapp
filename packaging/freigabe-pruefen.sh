#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-or-later
#
# Prüft, ob der ausgecheckte Commit als Release mit Tag TAG taugt (ADR-0074 Punkte 1 und 3, Nachtrag 2):
# - TAG ist genau vX.Y.Z (ADR-0006),
# - der Commit liegt auf main (origin/main, sonst main),
# - docs/releases/TAG.md liegt vor und ist nicht leer,
# - packaging/version.sh nennt genau X.Y.Z (also steht der Tag auf diesem Commit),
# - flake.nix trägt basis = "X.Y.Z" und freigabe = true (ADR-0070 Punkt 4, F-1602).
#
#   packaging/freigabe-pruefen.sh vX.Y.Z
#
# Läuft im Release-Workflow vor dem Bau. Vor dem Tag probt man es in einem Wegwerf-Klon unter tmp/ mit einem dort
# lokal gesetzten Tag (docs/qa/sprint-abschluss.md); im Arbeitsrepo setzt es keinen Tag.
# Ausgabe im Fehlerfall als ::error-Zeile (GitHub-Annotation), Exit 1.
set -euo pipefail

tag="${1:-}"
wurzel="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
fehler() { echo "::error::$*"; exit 1; }

[[ "$tag" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]] || fehler "Tag $tag ist kein vX.Y.Z"
v="${tag#v}"
zweig=origin/main
git -C "$wurzel" rev-parse --verify --quiet "$zweig" >/dev/null || zweig=main
git -C "$wurzel" merge-base --is-ancestor HEAD "$zweig" || fehler "$tag liegt nicht auf $zweig"
[ -s "$wurzel/docs/releases/$tag.md" ] || fehler "Notizen fehlen: docs/releases/$tag.md"
ist="$("$wurzel/packaging/version.sh")" || fehler "packaging/version.sh scheitert"
[ "$ist" = "$v" ] || fehler "version.sh nennt $ist, nicht $v (steht der Tag auf diesem Commit?)"
# wert NAME gibt den Wert der einzigen Zuweisung „NAME = WERT;“ in flake.nix aus; Exit 1 bei keiner oder mehreren.
# Kommentare (# bis Zeilenende, /* … */ auch über Zeilen) zählen nicht, CRLF ist erlaubt (F-1607, Sitzungs-QA 07.12.
# Q-12; vorher bestand ein Blockkommentar oder eine zweite Zuweisung). Verglichen wird der Wert als feste Zeichenkette:
# Punkte der Version sind keine Joker (Verify S16 V-2). Grenze: awk kennt keine Nix-Strings; ein # oder /* in einem
# String gilt als Kommentar, eine Zuweisung über zwei Zeilen zählt nicht. Beides scheitert geschlossen (keine oder
# mehrere Zuweisungen), solange flake.nix die beiden Zeilen schlicht hält.
wert() {
	awk -v n="$1" '
		{ sub(/\r$/, ""); z = $0; aus = "" }
		{
			while (z != "") {
				if (block) { i = index(z, "*/"); if (!i) { z = ""; break }; z = substr(z, i + 2); block = 0; continue }
				i = index(z, "/*"); h = index(z, "#")
				if (h && (!i || h < i)) { aus = aus substr(z, 1, h - 1); z = ""; break }
				if (i) { aus = aus substr(z, 1, i - 1); z = substr(z, i + 2); block = 1; continue }
				aus = aus z; z = ""
			}
			muster = "^[ \t]*" n "[ \t]*=[ \t]*[^;]*;[ \t]*$"
			if (aus ~ muster) { w = aus; sub("^[ \t]*" n "[ \t]*=[ \t]*", "", w); sub(/[ \t]*;[ \t]*$/, "", w); k++ }
		}
		END { if (k != 1) exit 1; print w }' "$wurzel/flake.nix"
}
basis="$(wert basis)" || fehler "flake.nix: nicht genau eine Zuweisung basis = …;"
freigabe="$(wert freigabe)" || fehler "flake.nix: nicht genau eine Zuweisung freigabe = …;"
[ "$basis" = "\"$v\"" ] && [ "$freigabe" = true ] \
	|| fehler "flake.nix nicht auf $v mit freigabe = true (basis = $basis, freigabe = $freigabe; Freigabe-Commit, ADR-0070 Punkt 4)"
echo "Freigabe $tag in Ordnung"

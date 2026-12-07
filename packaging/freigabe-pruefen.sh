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
# Ganze Zeile, ohne Einrückung, als feste Zeichenkette verglichen: Punkte der Version sind keine Joker (Verify S16 V-2),
# und ein Kommentar mit demselben Text zählt nicht (Verify S16 N-3).
zeile() { awk -v s="$1" '{ $1 = $1 } $0 == s { f = 1 } END { exit !f }' "$wurzel/flake.nix"; }
zeile "basis = \"$v\";" && zeile "freigabe = true;" \
	|| fehler "flake.nix nicht auf $v mit freigabe = true (Freigabe-Commit, ADR-0070 Punkt 4)"
echo "Freigabe $tag in Ordnung"

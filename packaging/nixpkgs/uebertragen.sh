#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-or-later
#
# Legt package.nix nach pkgs/by-name/sc/schnapp/ eines nixpkgs-Klons (Andis Fork) und trägt den Maintainer aus
# maintainer.nix in maintainers/maintainer-list.nix ein, falls er dort noch fehlt (ADR-0075 Punkt 2, Karte #499).
# Committen, pushen und den PR schreiben macht der Maintainer selbst; nixpkgs verlangt menschliche Commit-Rümpfe und
# PR-Texte und einen Trailer „Assisted-by:“ (CONTRIBUTING.md, Automation/AI policy). Anleitung: docs/betrieb.md.
#
#   packaging/nixpkgs/uebertragen.sh PFAD-ZUM-NIXPKGS-KLON
#
# Das Skript löscht nichts und committet nichts (ein misslungener Eintrag bleibt als maintainer-list.nix.verworfen); es verweigert den Hauptzweig des Forks und setzt dort die
# Git-Identität auf die noreply-Adresse.
set -euo pipefail

hier="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
ziel="${1:-}"
[ -n "$ziel" ] || { echo "Aufruf: $0 PFAD-ZUM-NIXPKGS-KLON" >&2; exit 2; }
liste="$ziel/maintainers/maintainer-list.nix"
[ -f "$liste" ] && [ -d "$ziel/pkgs/by-name" ] || { echo "uebertragen.sh: $ziel ist kein nixpkgs-Klon" >&2; exit 1; }
zweig="$(git -C "$ziel" branch --show-current)"
case "$zweig" in
	master | main | staging | release-* | "") echo "uebertragen.sh: im Fork erst einen eigenen Zweig anlegen (jetzt: „$zweig“)" >&2; exit 1 ;;
esac
# Commits in nixpkgs bleiben dauerhaft öffentlich: Identität des Forks zuerst auf die noreply-Adresse (wie beim AUR),
# auch wenn ein späterer Schritt scheitert (Verify V-4).
git -C "$ziel" config user.name Andiministrator
git -C "$ziel" config user.email 355946+Andiministrator@users.noreply.github.com

install -D -m 644 -- "$hier/package.nix" "$ziel/pkgs/by-name/sc/schnapp/package.nix"

schluessel="$(sed -n 's/^  \([a-zA-Z0-9_-]*\) = {$/\1/p' "$hier/maintainer.nix")"
[ -n "$schluessel" ] || { echo "uebertragen.sh: kein Schlüssel in maintainer.nix" >&2; exit 1; }
if grep -q "^  $schluessel = {" "$liste"; then
	echo "Maintainer $schluessel steht schon in maintainer-list.nix."
else
	if ! awk -v k="$schluessel" -v datei="$hier/maintainer.nix" -f "$hier/maintainer-einfuegen.awk" "$liste" > "$liste.neu"; then
		echo "uebertragen.sh: keinen Platz für $schluessel in maintainer-list.nix gefunden; von Hand einsortieren" >&2
		mv -- "$liste.neu" "$ziel/maintainer-list.nix.verworfen"
		exit 1
	fi
	mv -- "$liste.neu" "$liste"
	echo "Maintainer $schluessel in maintainer-list.nix eingetragen."
fi
git -C "$ziel" status --short -- maintainers/maintainer-list.nix pkgs/by-name/sc/schnapp

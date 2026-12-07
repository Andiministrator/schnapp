#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-or-later
#
# Kopiert die Dateien für das AUR (Liste: packaging/aur/dateien.txt) in einen Klon von
# ssh://aur@aur.archlinux.org/schnapp.git und stellt dort die Git-Identität auf die noreply-Adresse
# (das AUR übernimmt Name und Mail jedes Commits sichtbar und dauerhaft). Committen und pushen macht der
# Maintainer selbst, die Commit-Nachricht schreibt er auch (ADR-0075 Punkt 2, Karte #512).
#
#   packaging/aur/uebertragen.sh PFAD-ZUM-AUR-KLON
#
# Vorher packaging/aur/pruefen.sh laufen lassen. Das Skript löscht nichts; es überschreibt nur die Dateien der Liste.
set -euo pipefail

hier="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
ziel="${1:-}"
[ -n "$ziel" ] || { echo "Aufruf: $0 PFAD-ZUM-AUR-KLON" >&2; exit 2; }
[ -d "$ziel/.git" ] || { echo "uebertragen.sh: $ziel ist kein git-Klon (erst: git -c init.defaultBranch=master clone ssh://aur@aur.archlinux.org/schnapp.git $ziel)" >&2; exit 1; }

url="$(git -C "$ziel" remote get-url origin 2>/dev/null || true)"
case "$url" in
	ssh://aur@aur.archlinux.org/schnapp.git) ;;
	*) echo "uebertragen.sh: origin von $ziel ist „$url“, erwartet ssh://aur@aur.archlinux.org/schnapp.git" >&2; exit 1 ;;
esac

# Nur Dateien aus der Liste, Zeile für Zeile; Unterordner wie LICENSES/ werden angelegt.
while IFS= read -r datei; do
	[ -n "$datei" ] || continue
	install -D -m 644 -- "$hier/$datei" "$ziel/$datei"
done < "$hier/dateien.txt"

git -C "$ziel" config user.name Andiministrator
git -C "$ziel" config user.email 355946+Andiministrator@users.noreply.github.com
git -C "$ziel" add -- $(cat "$hier/dateien.txt")
git -C "$ziel" status --short
echo "Bereit. Jetzt im Klon committen (eigene Nachricht) und pushen: git -C $ziel commit && git -C $ziel push"

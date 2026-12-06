#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-or-later
#
# Gibt die Paketversion aus (ADR-0071 Punkt 4): auf einem v-Tag dessen Zahl, sonst
# <letzter Tag>+git.<Anzahl>.g<Kurzhash>[.dirty]. Genutzt von packaging/bauen.sh und packaging/appimage/bauen.sh.
set -euo pipefail
wurzel="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
command -v git >/dev/null 2>&1 || { echo "version.sh: git wurde nicht gefunden" >&2; exit 1; }
# Nur ein Tag dieses Repos zählt (wie install.sh): Liegen die Quellen in einem fremden Repo (ausgepackter Tarball),
# gilt dessen Stand nicht (Kritik A-6).
if [ "$(git -C "$wurzel" rev-parse --show-toplevel 2>/dev/null || true)" != "$wurzel" ]; then
	echo "version.sh: $wurzel ist nicht die Wurzel eines git-Repos" >&2
	exit 1
fi
beschreibung="$(git -C "$wurzel" describe --tags --match 'v[0-9]*' --long --dirty)" \
	|| { echo "version.sh: kein v-Tag erreichbar (flacher Klon?)" >&2; exit 1; }
# v0.9.0-3-gabc1234[-dirty]
schmutzig=""
case "$beschreibung" in *-dirty) schmutzig=".dirty"; beschreibung="${beschreibung%-dirty}" ;; esac
hash="${beschreibung##*-}"
rest="${beschreibung%-*}"
anzahl="${rest##*-}"
tag="${rest%-*}"
version="${tag#v}"
if [ "$anzahl" != 0 ] || [ -n "$schmutzig" ]; then
	version="$version+git.$anzahl.$hash$schmutzig"
fi
# Nur strikte vX.Y.Z-Tags (ADR-0006 kennt keine Vorab-Tags; ein „-rc1“ wäre im Arch-pkgver verboten und sortierte
# in deb/rpm nach der Freigabe, Kritik A-6).
if ! [[ "$tag" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
	echo "version.sh: Tag $tag ist kein vX.Y.Z (aus $beschreibung)" >&2
	exit 1
fi

echo "$version"

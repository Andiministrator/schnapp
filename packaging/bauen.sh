#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-or-later
#
# Baut Schnapp als .deb, .rpm und Arch-Paket (.pkg.tar.zst) aus packaging/nfpm.yaml (ADR-0071).
#
#   packaging/bauen.sh [deb|rpm|archlinux ...]     # ohne Angabe alle drei
#
# Ergebnis unter $AUSGABE (Vorgabe tmp/pakete im Repo), Zwischenstände unter $AUSGABE/bau (bei jedem Lauf
# überschrieben, nichts wird gelöscht). Braucht go, git und die cgo-Bibliotheken wie install.sh; nfpm wird fest auf
# NFPM_FASSUNG per `go run` geholt.
#
# Version: auf einem v-Tag dessen Zahl, sonst <letzter Tag>+git.<Anzahl>.g<Kurzhash>[.dirty], im Arch-Paket
# <letzter Tag>.r<Anzahl>.g<Kurzhash>[.dirty] (ADR-0071 Punkt 4).
set -euo pipefail

NFPM_FASSUNG=v2.49.0

wurzel="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
AUSGABE="${AUSGABE:-$wurzel/tmp/pakete}"
formate=("$@")
[ "${#formate[@]}" -gt 0 ] || formate=(deb rpm archlinux)
for f in "${formate[@]}"; do
	case "$f" in deb | rpm | archlinux) ;; *) echo "bauen.sh: unbekanntes Format: $f (deb, rpm, archlinux)" >&2; exit 2 ;; esac
done

command -v go >/dev/null 2>&1 || { echo "bauen.sh: go wurde nicht gefunden" >&2; exit 1; }
command -v git >/dev/null 2>&1 || { echo "bauen.sh: git wurde nicht gefunden" >&2; exit 1; }

beschreibung="$(git -C "$wurzel" describe --tags --match 'v[0-9]*' --long --dirty)" \
	|| { echo "bauen.sh: kein v-Tag erreichbar (flacher Klon?)" >&2; exit 1; }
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
case "$version" in
	[0-9]*.[0-9]*.[0-9]*) ;;
	*) echo "bauen.sh: Version nicht lesbar: $version (aus $beschreibung)" >&2; exit 1 ;;
esac

bau="$AUSGABE/bau"
mkdir -p -- "$bau"
echo "Version $version, Ausgabe $AUSGABE"

(cd "$wurzel" && CGO_ENABLED=1 GOFLAGS="-tags=novulkan,nox11" \
	go build -trimpath -ldflags "-X main.version=$version" -o "$bau/schnapp" ./cmd/schnapp)
(cd "$wurzel/ocr" && CGO_ENABLED=0 GOFLAGS= \
	go build -trimpath -ldflags "-X main.version=$version" -o "$bau/schnapp-ocr" .)

# Desktop-Datei wie install.sh: Kommentare vor [Desktop Entry] fallen weg, @EXEC@ wird /usr/bin/schnapp.
vorlage="$wurzel/data/schnapp.desktop.in"
sed -n '/^\[Desktop Entry\]$/,$p' "$vorlage" | sed 's|@EXEC@|/usr/bin/schnapp|g' > "$bau/schnapp.desktop"
grep -qxF '[Desktop Entry]' "$bau/schnapp.desktop" || { echo "bauen.sh: Desktop-Datei ohne [Desktop Entry]" >&2; exit 1; }
grep -qxF 'Exec="/usr/bin/schnapp" %f' "$bau/schnapp.desktop" || { echo "bauen.sh: Exec= nicht ersetzt" >&2; exit 1; }

# Symbol und Lizenztexte daneben legen (Kopien überschreiben den letzten Lauf).
cp -- "$wurzel/brand/logo/svg/schnapp-symbol-dunkel.svg" "$bau/schnapp.svg"
cp -- "$wurzel/LICENSE" "$bau/LICENSE"
mkdir -p -- "$bau/THIRD-PARTY-LICENSES" "$bau/ocr-THIRD-PARTY-LICENSES"
cp -R -T -- "$wurzel/THIRD-PARTY-LICENSES" "$bau/THIRD-PARTY-LICENSES"
cp -R -T -- "$wurzel/ocr/THIRD-PARTY-LICENSES" "$bau/ocr-THIRD-PARTY-LICENSES"
# Die Quellen sind teils schreibgeschützt; ohne u+w ließe der nächste Lauf sich nicht darüber kopieren.
chmod -R u+w,a+r -- "$bau/THIRD-PARTY-LICENSES" "$bau/ocr-THIRD-PARTY-LICENSES"

# nfpm erst bauen (aus dem Repo heraus, damit go das Modul nicht im Bauverzeichnis sucht), dann dort aufrufen.
GOBIN="$bau/werkzeug" GOFLAGS= go install "github.com/goreleaser/nfpm/v2/cmd/nfpm@$NFPM_FASSUNG"
for f in "${formate[@]}"; do
	# Arch: kein „+“ in pkgver; Brauch für Stände nach einem Tag ist <tag>.r<Anzahl>.g<hash> (sortiert danach).
	v="$version"
	if [ "$f" = archlinux ]; then v="${version/+git./.r}"; fi
	(cd "$bau" && VERSION="$v" "$bau/werkzeug/nfpm" package \
		--config "$wurzel/packaging/nfpm.yaml" --packager "$f" --target "$AUSGABE/")
done
ls -l -- "$AUSGABE"

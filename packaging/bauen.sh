#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-or-later
#
# Baut Schnapp als .deb, .rpm und Arch-Paket (.pkg.tar.zst) aus packaging/nfpm.yaml (ADR-0071).
#
#   packaging/bauen.sh [deb|rpm|archlinux ...]     # ohne Angabe alle drei
#
# Ergebnis unter $AUSGABE (Vorgabe tmp/pakete im Repo, muss absolut sein). Jeder Lauf baut in einem frischen
# Verzeichnis $AUSGABE/bau.XXXXXX (nichts wird gelöscht, alte Bauverzeichnisse bleiben liegen; so gelangt keine
# Altdatei ins Paket, Kritik A-3). Braucht go, git, objdump und die cgo-Bibliotheken wie install.sh; nfpm wird fest
# auf NFPM_FASSUNG per `go install` nach $AUSGABE/werkzeug geholt (Prüfsumme über sum.golang.org).
#
# Version: auf einem v-Tag dessen Zahl, sonst <letzter Tag>+git.<Anzahl>.g<Kurzhash>[.dirty], im Arch-Paket
# <letzter Tag>.r<Anzahl>.g<Kurzhash>[.dirty] (ADR-0071 Punkt 4).
set -euo pipefail

NFPM_FASSUNG=v2.49.0

wurzel="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
AUSGABE="${AUSGABE:-$wurzel/tmp/pakete}"
case "$AUSGABE" in /*) ;; *) echo "bauen.sh: AUSGABE muss ein absoluter Pfad sein: $AUSGABE" >&2; exit 1 ;; esac
# Höchste glibc-Fassung, die das Programm verlangen darf: so steht sie als Abhängigkeit in nfpm.yaml (Kritik A-8).
GLIBC_GRENZE=2.34
formate=("$@")
[ "${#formate[@]}" -gt 0 ] || formate=(deb rpm archlinux)
for f in "${formate[@]}"; do
	case "$f" in deb | rpm | archlinux) ;; *) echo "bauen.sh: unbekanntes Format: $f (deb, rpm, archlinux)" >&2; exit 2 ;; esac
done

command -v go >/dev/null 2>&1 || { echo "bauen.sh: go wurde nicht gefunden" >&2; exit 1; }
command -v git >/dev/null 2>&1 || { echo "bauen.sh: git wurde nicht gefunden" >&2; exit 1; }
command -v objdump >/dev/null 2>&1 || { echo "bauen.sh: objdump (binutils) wurde nicht gefunden" >&2; exit 1; }

version="$("$wurzel/packaging/version.sh")"

mkdir -p -- "$AUSGABE"
bau="$(mktemp -d "$AUSGABE/bau.XXXXXX")"
echo "Version $version, Ausgabe $AUSGABE, Bau $bau"

(cd "$wurzel" && CGO_ENABLED=1 GOFLAGS="-tags=novulkan,nox11" \
	go build -trimpath -ldflags "-X main.version=$version" -o "$bau/schnapp" ./cmd/schnapp)
(cd "$wurzel/ocr" && CGO_ENABLED=0 GOFLAGS= \
	go build -trimpath -ldflags "-X main.version=$version" -o "$bau/schnapp-ocr" .)
# Verlangt das Programm eine neuere glibc als die Abhängigkeit sagt (Bau auf einem neueren System), abbrechen.
hoechste="$(objdump -T "$bau/schnapp" | grep -o 'GLIBC_[0-9.]*' | sed 's/^GLIBC_//' | sort -V | tail -n 1)"
if [ "$(printf '%s\n%s\n' "$hoechste" "$GLIBC_GRENZE" | sort -V | tail -n 1)" != "$GLIBC_GRENZE" ]; then
	echo "bauen.sh: das Programm verlangt glibc $hoechste, die Pakete sagen >= $GLIBC_GRENZE (nfpm.yaml anpassen)" >&2
	exit 1
fi

# Desktop-Datei wie install.sh: Kommentare vor [Desktop Entry] fallen weg, @EXEC@ wird /usr/bin/schnapp.
vorlage="$wurzel/data/schnapp.desktop.in"
sed -n '/^\[Desktop Entry\]$/,$p' "$vorlage" | sed 's|@EXEC@|/usr/bin/schnapp|g' > "$bau/schnapp.desktop"
grep -qxF '[Desktop Entry]' "$bau/schnapp.desktop" || { echo "bauen.sh: Desktop-Datei ohne [Desktop Entry]" >&2; exit 1; }
grep -qxF 'Exec="/usr/bin/schnapp" %f' "$bau/schnapp.desktop" || { echo "bauen.sh: Exec= nicht ersetzt" >&2; exit 1; }

# Symbol und Lizenztexte daneben legen.
cp -- "$wurzel/brand/logo/svg/schnapp-symbol-dunkel.svg" "$bau/schnapp.svg"
cp -- "$wurzel/LICENSE" "$bau/LICENSE"
cp -R -T -- "$wurzel/THIRD-PARTY-LICENSES" "$bau/THIRD-PARTY-LICENSES"
cp -R -T -- "$wurzel/ocr/THIRD-PARTY-LICENSES" "$bau/ocr-THIRD-PARTY-LICENSES"
# Lesbar für alle im Paket; die Quellen sind teils schreibgeschützt.
chmod -R u+w,a+r -- "$bau/THIRD-PARTY-LICENSES" "$bau/ocr-THIRD-PARTY-LICENSES"

# nfpm einmal je Fassung nach $AUSGABE/werkzeug holen (go install mit @Fassung braucht kein Modul), im Bauverzeichnis
# aufrufen (src in nfpm.yaml ist relativ dazu).
werkzeug="$AUSGABE/werkzeug/nfpm-$NFPM_FASSUNG"
mkdir -p -- "$werkzeug"
[ -x "$werkzeug/nfpm" ] || GOBIN="$werkzeug" GOFLAGS= go install "github.com/goreleaser/nfpm/v2/cmd/nfpm@$NFPM_FASSUNG"
for f in "${formate[@]}"; do
	# Arch: kein „+“ in pkgver; Brauch für Stände nach einem Tag ist <tag>.r<Anzahl>.g<hash> (sortiert danach).
	v="$version"
	if [ "$f" = archlinux ]; then v="${version/+git./.r}"; fi
	(cd "$bau" && VERSION="$v" "$werkzeug/nfpm" package \
		--config "$wurzel/packaging/nfpm.yaml" --packager "$f" --target "$AUSGABE/")
done
ls -l -- "$AUSGABE"

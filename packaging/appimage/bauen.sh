#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-or-later
#
# Was der Container anlegt, gibt er per chown an den Aufrufer zurück, aber nur unter root-Docker (F-1670): Unter
# rootlosem Docker oder Podman ist root im Container der Aufrufer selbst, /aus gehört dann root ([ -O /aus ]) und alles
# Angelegte ihm schon; ein chown machte es zu einer Sub-UID.
#
# Baut Schnapp als AppImage (ADR-0072): in ubuntu:22.04 (glibc 2.35, damit es auf älteren Systemen läuft) mit dem
# offiziellen Go und der type2-Laufzeit, beide fest auf Fassung und Prüfsumme. Ein AppImage (Typ 2) ist die Laufzeit,
# direkt gefolgt von einem SquashFS des AppDir; das SquashFS baut mksquashfs aus dem Ubuntu-Paket. Die geladene
# Laufzeit wird beim Bau nicht ausgeführt, nur vorangestellt (kein appimagetool).
#
#   packaging/appimage/bauen.sh
#
# Ergebnis: $AUSGABE/schnapp-<version>-x86_64.AppImage (Vorgabe tmp/appimage, muss absolut sein). Werkzeuge werden
# einmal nach $AUSGABE/werkzeug geladen und vor jeder Verwendung gegen die Prüfsumme gehalten; Go-Zwischenspeicher
# unter $AUSGABE/cache, das AppDir je Lauf frisch unter $AUSGABE/bau.XXXXXX (nichts wird gelöscht, alte bleiben liegen;
# so kommt keine Altdatei ins AppImage, Kritik A-3). Das Basisbild ist per Digest fest (Kritik A-9). Braucht docker,
# curl, git, sha256sum.
set -euo pipefail

GO_ARCHIV=go1.27.5.linux-amd64.tar.gz
GO_SHA256=174b28eaedab04ef98bf14ee72d24122d14f66fcde618c76028b61d9f88fff91
# Laufzeit: Fassung, Prüfsumme und Signaturangaben in laufzeit.sh (gemeinsam mit pruefen.sh, laufzeit-signatur.sh).
. "$(dirname "${BASH_SOURCE[0]}")/laufzeit.sh"
# ubuntu:22.04, fest per Digest (06.12.2026); heben heißt Digest ändern und neu prüfen.
BILD=ubuntu:22.04@sha256:b000e69a50ff940390233025e7a337fb8469b509e2334fa4d018ac30f3e18cdb

wurzel="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd -P)"
AUSGABE="${AUSGABE:-$wurzel/tmp/appimage}"
case "$AUSGABE" in /*) ;; *) echo "bauen.sh: AUSGABE muss ein absoluter Pfad sein: $AUSGABE" >&2; exit 1 ;; esac
for p in docker curl sha256sum; do
	command -v "$p" >/dev/null 2>&1 || { echo "bauen.sh: $p wurde nicht gefunden" >&2; exit 1; }
done
version="$("$wurzel/packaging/version.sh")"
werkzeug="$AUSGABE/werkzeug"
mkdir -p -- "$werkzeug" "$AUSGABE/cache"
bau="$(mktemp -d "$AUSGABE/bau.XXXXXX")"

# hole URL DATEI SHA256: lädt einmal (geprüft, bevor die Datei ihren Namen bekommt), prüft jedes Mal.
hole() {
	if [ ! -f "$werkzeug/$2" ]; then
		curl -sSfL --retry 4 --retry-connrefused --retry-delay 5 -A schnapp-build -o "$werkzeug/$2.neu" "$1"
		echo "$3  $werkzeug/$2.neu" | sha256sum -c --quiet - \
			|| { echo "bauen.sh: Prüfsumme der geladenen Datei falsch, liegt als $werkzeug/$2.neu" >&2; exit 1; }
		mv -- "$werkzeug/$2.neu" "$werkzeug/$2"
	fi
	echo "$3  $werkzeug/$2" | sha256sum -c --quiet - \
		|| { echo "bauen.sh: Prüfsumme falsch: $werkzeug/$2 (Datei entfernen, sie wird neu geladen)" >&2; exit 1; }
}
hole "https://go.dev/dl/$GO_ARCHIV" "$GO_ARCHIV" "$GO_SHA256"
hole "$LAUFZEIT_URL" "$LAUFZEIT_DATEI" "$LAUFZEIT_SHA256"

echo "Version $version, Ausgabe $AUSGABE, Bau $bau"
# Im Container: Quellen nur lesend, Ergebnis in /aus; was der Container anlegt, gehört am Ende — auch nach einem
# Fehlschlag (Falle EXIT, Kritik A-2) — wieder dem aufrufenden Benutzer.
# Projektschlüssel (ssh/, gitignoriert) sieht der Container nicht: leeres tmpfs darüber (Kritik 11.12. K-7).
verdecke=()
[ -d "$wurzel/ssh" ] && verdecke=(--mount type=tmpfs,destination=/src/ssh)
docker run --rm \
	-v "$wurzel:/src:ro,z" "${verdecke[@]}" -v "$werkzeug:/werkzeug:ro,z" -v "$AUSGABE:/aus:z" \
	-e VERSION="$version" -e UID_GID="$(id -u):$(id -g)" -e BAU="/aus/$(basename -- "$bau")" \
	-e GO_ARCHIV="$GO_ARCHIV" -e LAUFZEIT_DATEI="$LAUFZEIT_DATEI" \
	"$BILD" bash -euo pipefail -c '
ziel="/aus/schnapp-$VERSION-x86_64.AppImage"
aufraeumen() {
	[ -O /aus ] && return 0 # rootlos: root im Container ist der Aufrufer, alles gehört ihm schon (F-1670)
	chown -R "$UID_GID" "$BAU" /aus/cache
	if [ -e "$ziel" ]; then chown "$UID_GID" "$ziel"; fi
}
trap aufraeumen EXIT
export DEBIAN_FRONTEND=noninteractive
apt-get update -qq >/dev/null
apt-get install -y -qq --no-install-recommends gcc libc6-dev pkg-config libwayland-dev libegl-dev libxkbcommon-dev \
	ca-certificates squashfs-tools >/dev/null
tar -xzf "/werkzeug/$GO_ARCHIV" -C /opt
export PATH=/opt/go/bin:$PATH GOTOOLCHAIN=local GOCACHE=/aus/cache/go GOMODCACHE=/aus/cache/gomod GOFLAGS=-modcacherw

app="$BAU/AppDir"
mkdir -p "$app/usr/bin" "$app/usr/share/applications" "$app/usr/share/icons/hicolor/scalable/apps" \
	"$app/usr/share/licenses/schnapp"
cd /src
CGO_ENABLED=1 go build -tags novulkan,nox11 -trimpath -ldflags "-X main.version=$VERSION" \
	-o "$app/usr/bin/schnapp" ./cmd/schnapp
(cd ocr && CGO_ENABLED=0 go build -trimpath -ldflags "-X main.version=$VERSION" -o "$app/usr/bin/schnapp-ocr" .)

# Desktop-Datei: Exec ist der Programmname (AppImage-Brauch); der Pfad im Einhängepunkt wechselt bei jedem Start.
sed -n "/^\[Desktop Entry\]\$/,\$p" data/schnapp.desktop.in | sed "s|@EXEC@|schnapp|g" \
	> "$app/usr/share/applications/schnapp.desktop"
cp data/../brand/logo/svg/schnapp-symbol-dunkel.svg "$app/usr/share/icons/hicolor/scalable/apps/schnapp.svg"
cp "$app/usr/share/applications/schnapp.desktop" "$app/schnapp.desktop"
cp "$app/usr/share/icons/hicolor/scalable/apps/schnapp.svg" "$app/schnapp.svg"
cp LICENSE "$app/usr/share/licenses/schnapp/LICENSE"
cp -R -T THIRD-PARTY-LICENSES "$app/usr/share/licenses/schnapp/THIRD-PARTY-LICENSES"
cp -R -T ocr/THIRD-PARTY-LICENSES "$app/usr/share/licenses/schnapp/schnapp-ocr"
chmod -R u+w,a+r "$app/usr/share/licenses/schnapp"
ln -sf usr/bin/schnapp "$app/AppRun"
ln -sf schnapp.svg "$app/.DirIcon"

# Wie appimagetool: Dateien gehören root, zstd (kann die type2-Laufzeit lesen); ohne Bauzeit — weder im Dateisystem
# (-mkfs-time) noch an den Dateien (-all-time, Kritik A-10).
mksquashfs "$app" "$BAU/schnapp.squashfs" -root-owned -noappend -comp zstd -mkfs-time 0 -all-time 0 -quiet >/dev/null
cat "/werkzeug/$LAUFZEIT_DATEI" "$BAU/schnapp.squashfs" > "$ziel.neu"
chmod 0755 "$ziel.neu"
mv -f "$ziel.neu" "$ziel"
echo "$ziel"
'
ls -l -- "$AUSGABE"/schnapp-*.AppImage

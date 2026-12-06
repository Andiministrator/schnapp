#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-or-later
#
# Baut Schnapp als AppImage (ADR-0072): in ubuntu:22.04 (glibc 2.35, damit es auf älteren Systemen läuft) mit dem
# offiziellen Go und der type2-Laufzeit, beide fest auf Fassung und Prüfsumme. Ein AppImage (Typ 2) ist die Laufzeit,
# direkt gefolgt von einem SquashFS des AppDir; das SquashFS baut mksquashfs aus dem Ubuntu-Paket. Die geladene
# Laufzeit wird beim Bau nicht ausgeführt, nur vorangestellt (kein appimagetool).
#
#   packaging/appimage/bauen.sh
#
# Ergebnis: $AUSGABE/schnapp-<version>-x86_64.AppImage (Vorgabe tmp/appimage). Werkzeuge werden einmal nach
# $AUSGABE/werkzeug geladen und bei jedem Lauf gegen die Prüfsumme gehalten; AppDir und Go-Zwischenspeicher liegen
# unter $AUSGABE/bau (bei jedem Lauf überschrieben, nichts wird gelöscht). Braucht docker, curl, git, sha256sum.
set -euo pipefail

GO_ARCHIV=go1.27.4.linux-amd64.tar.gz
GO_SHA256=7226736c2339719cda28fbf3a54d71aa63bcefe376e98cef00034268dab24840
LAUFZEIT_URL=https://github.com/AppImage/type2-runtime/releases/download/20251108/runtime-x86_64
LAUFZEIT_DATEI=runtime-20251108-x86_64
LAUFZEIT_SHA256=2fca8b443c92510f1483a883f60061ad09b46b978b2631c807cd873a47ec260d
BILD=ubuntu:22.04

wurzel="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd -P)"
AUSGABE="${AUSGABE:-$wurzel/tmp/appimage}"
for p in docker curl sha256sum; do
	command -v "$p" >/dev/null 2>&1 || { echo "bauen.sh: $p wurde nicht gefunden" >&2; exit 1; }
done
version="$("$wurzel/packaging/version.sh")"
werkzeug="$AUSGABE/werkzeug"
bau="$AUSGABE/bau"
mkdir -p -- "$werkzeug" "$bau"

# hole URL DATEI SHA256: lädt einmal, prüft jedes Mal.
hole() {
	if [ ! -f "$werkzeug/$2" ]; then
		curl -sSfL -A schnapp-build -o "$werkzeug/$2.neu" "$1"
		mv -- "$werkzeug/$2.neu" "$werkzeug/$2"
	fi
	echo "$3  $werkzeug/$2" | sha256sum -c --quiet - || { echo "bauen.sh: Prüfsumme falsch: $werkzeug/$2" >&2; exit 1; }
}
hole "https://go.dev/dl/$GO_ARCHIV" "$GO_ARCHIV" "$GO_SHA256"
hole "$LAUFZEIT_URL" "$LAUFZEIT_DATEI" "$LAUFZEIT_SHA256"

echo "Version $version, Ausgabe $AUSGABE"
# Im Container: Quellen nur lesend, Ergebnis in /aus; am Ende gehört alles wieder dem aufrufenden Benutzer.
docker run --rm \
	-v "$wurzel:/src:ro" -v "$werkzeug:/werkzeug:ro" -v "$AUSGABE:/aus" \
	-e VERSION="$version" -e UID_GID="$(id -u):$(id -g)" \
	-e GO_ARCHIV="$GO_ARCHIV" -e LAUFZEIT_DATEI="$LAUFZEIT_DATEI" \
	"$BILD" bash -euo pipefail -c '
export DEBIAN_FRONTEND=noninteractive
apt-get update -qq >/dev/null
apt-get install -y -qq --no-install-recommends gcc libc6-dev pkg-config libwayland-dev libegl-dev libxkbcommon-dev \
	ca-certificates squashfs-tools >/dev/null
tar -xzf "/werkzeug/$GO_ARCHIV" -C /opt
export PATH=/opt/go/bin:$PATH GOTOOLCHAIN=local GOCACHE=/aus/bau/gocache GOMODCACHE=/aus/bau/gomod GOFLAGS=-modcacherw

app=/aus/bau/AppDir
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

ziel="/aus/schnapp-$VERSION-x86_64.AppImage"
# Wie appimagetool: Dateien gehören root, kein Zeitstempel des Baus, zstd (kann die type2-Laufzeit lesen).
mksquashfs "$app" /aus/bau/schnapp.squashfs -root-owned -noappend -comp zstd -mkfs-time 0 -quiet >/dev/null
cat "/werkzeug/$LAUFZEIT_DATEI" /aus/bau/schnapp.squashfs > "$ziel.neu"
chmod 0755 "$ziel.neu"
mv -f "$ziel.neu" "$ziel"
chown -R "$UID_GID" /aus
echo "$ziel"
'
ls -l -- "$AUSGABE"/schnapp-*.AppImage

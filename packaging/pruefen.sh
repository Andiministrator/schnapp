#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-or-later
#
# Installiert die Pakete aus packaging/bauen.sh in frischen Containern und prüft sie (ADR-0071 Punkt 6):
# Paketwerkzeug der Distribution zieht die Abhängigkeiten (auch die empfohlenen), ldd findet jede Bibliothek, beide
# Programme nennen ihre Version, Desktop-Datei und Symbol liegen an ihrem Ort, die Desktop-Datei ist gültig.
#
#   packaging/pruefen.sh [debian|ubuntu|fedora|arch ...]   # ohne Angabe alle vier
#
# Braucht docker. Liest die Pakete aus $AUSGABE (Vorgabe tmp/pakete), je Format das jüngste; schreibt nichts außer
# in die Container.
set -euo pipefail

wurzel="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
AUSGABE="${AUSGABE:-$wurzel/tmp/pakete}"
case "$AUSGABE" in /*) ;; *) echo "pruefen.sh: AUSGABE muss ein absoluter Pfad sein: $AUSGABE" >&2; exit 1 ;; esac
# Erwartete Version: die von version.sh (so baut bauen.sh); die Programme müssen genau sie nennen (Kritik A-10).
VERSION="${VERSION:-$("$wurzel/packaging/version.sh")}"
ziele=("$@")
[ "${#ziele[@]}" -gt 0 ] || ziele=(debian ubuntu fedora arch)
command -v docker >/dev/null 2>&1 || { echo "pruefen.sh: docker wurde nicht gefunden" >&2; exit 1; }

# Gemeinsame Prüfung im Container, nach der Installation.
gemeinsam='
set -e
if ldd /usr/bin/schnapp | grep -F "not found"; then echo "FEHLT: Bibliothek" >&2; exit 1; fi
/usr/bin/schnapp --version | grep -qF "$VERSION" || { echo "FALSCHE VERSION: $(/usr/bin/schnapp --version)" >&2; exit 1; }
/usr/bin/schnapp-ocr --version | grep -qF "$VERSION" || { echo "FALSCHE VERSION: $(/usr/bin/schnapp-ocr --version)" >&2; exit 1; }
echo "Version $VERSION"
grep -qxF "Exec=\"/usr/bin/schnapp\" %f" /usr/share/applications/schnapp.desktop
grep -qxF "X-KDE-DBUS-Restricted-Interfaces=org.kde.KWin.ScreenShot2" /usr/share/applications/schnapp.desktop
test -f /usr/share/icons/hicolor/scalable/apps/schnapp.svg
test -f /usr/share/licenses/schnapp/LICENSE
test -d /usr/share/licenses/schnapp/schnapp-ocr
if command -v desktop-file-validate >/dev/null 2>&1; then desktop-file-validate /usr/share/applications/schnapp.desktop; fi
if command -v tesseract >/dev/null 2>&1; then tesseract --list-langs 2>&1 | grep -qx eng; echo "tesseract mit eng da"; fi
echo PAKET-OK
'

pruefe() {
	local bild="$1" installieren="$2"
	echo "== $bild"
	docker run --rm -v "$AUSGABE:/pakete:ro,z" -e VERSION="$VERSION" "$bild" sh -c "$installieren
$gemeinsam"
}

for z in "${ziele[@]}"; do
	case "$z" in
		debian | ubuntu)
			bild="debian:stable"; [ "$z" = ubuntu ] && bild="ubuntu:latest"
			pruefe "$bild" 'set -e; export DEBIAN_FRONTEND=noninteractive; apt-get update -qq >/dev/null
apt-get install -y -qq desktop-file-utils >/dev/null
apt-get install -y -qq "$(ls -t /pakete/schnapp_*_amd64.deb | head -n 1)" >/dev/null
dpkg -s schnapp | grep -E "^(Version|Depends|Recommends)"' ;;
		fedora)
			pruefe fedora:latest 'set -e; dnf -y -q install desktop-file-utils >/dev/null
dnf -y -q install "$(ls -t /pakete/schnapp-*.x86_64.rpm | head -n 1)" >/dev/null
rpm -q schnapp; rpm -q --requires schnapp | grep -v rpmlib
# Kein Rechnername im Paket (Kernprinzip 3, Kritik A-1)
test "$(rpm -q --qf "%{BUILDHOST}" schnapp)" = localhost || { echo "BUILDHOST: $(rpm -q --qf "%{BUILDHOST}" schnapp)" >&2; exit 1; }' ;;
		arch)
			pruefe archlinux:latest 'set -e; pacman -Syu --noconfirm desktop-file-utils tesseract tesseract-data-eng >/dev/null
pacman -U --noconfirm "$(ls -t /pakete/schnapp-*-x86_64.pkg.tar.zst | head -n 1)" >/dev/null
pacman -Qi schnapp | grep -E "^(Version|Depends On|Optional Deps)"
pacman -Si tesseract tesseract-data-eng tesseract-data-deu sound-theme-freedesktop libcanberra >/dev/null' ;;
		*) echo "pruefen.sh: unbekanntes Ziel: $z (debian, ubuntu, fedora, arch)" >&2; exit 2 ;;
	esac
done
echo "Alle Pakete in Ordnung: ${ziele[*]}"

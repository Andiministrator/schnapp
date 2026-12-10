#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-or-later
#
# Prüft das jüngste AppImage aus packaging/appimage/bauen.sh (ADR-0072), ohne die Laufzeit auszuführen:
# - die Datei beginnt genau mit der festgelegten type2-Laufzeit, dahinter steht ein SquashFS;
# - in frischen Containern (ubuntu:22.04, debian:stable, fedora:latest, archlinux:latest) mit den
#   Wayland-/EGL-/xkbcommon-Bibliotheken der Distribution wird das SquashFS per unsquashfs ausgepackt, ldd findet jede
#   Bibliothek, beide Programme nennen ihre Version, AppRun zeigt auf schnapp, die Desktop-Datei ist gültig;
# - kein Symbol verlangt eine neuere glibc als 2.34 (so sagen es README und ADR-0072 zu; gebaut auf Ubuntu 22.04 mit 2.35).
# Den echten Start über die Laufzeit (FUSE) und die Aufnahme prüft Andi (Echtprobe).
#
#   packaging/appimage/pruefen.sh
set -euo pipefail

wurzel="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd -P)"
AUSGABE="${AUSGABE:-$wurzel/tmp/appimage}"
case "$AUSGABE" in /*) ;; *) echo "pruefen.sh: AUSGABE muss ein absoluter Pfad sein: $AUSGABE" >&2; exit 1 ;; esac
command -v docker >/dev/null 2>&1 || { echo "pruefen.sh: docker wurde nicht gefunden" >&2; exit 1; }
. "$wurzel/packaging/appimage/laufzeit.sh"
laufzeit="$AUSGABE/werkzeug/$LAUFZEIT_DATEI"
[ -f "$laufzeit" ] || { echo "pruefen.sh: Laufzeit fehlt, erst bauen.sh: $laufzeit" >&2; exit 1; }
bild="$(ls -t -- "$AUSGABE"/schnapp-*-x86_64.AppImage 2>/dev/null | head -n 1 || true)"
[ -n "$bild" ] || { echo "pruefen.sh: kein AppImage unter $AUSGABE" >&2; exit 1; }
echo "Prüfe $bild"

versatz="$(stat -c %s -- "$laufzeit")"
cmp -s -n "$versatz" -- "$laufzeit" "$bild" || { echo "pruefen.sh: Anfang ist nicht die Laufzeit" >&2; exit 1; }
magie="$(dd if="$bild" bs=1 skip="$versatz" count=4 status=none)"
[ "$magie" = hsqs ] || { echo "pruefen.sh: kein SquashFS hinter der Laufzeit (gefunden: $magie)" >&2; exit 1; }

name="$(basename -- "$bild")"
# Erwartete Version: die von version.sh (so baut bauen.sh); Dateiname und beide Programme müssen sie nennen (F-1607).
VERSION="${VERSION:-$("$wurzel/packaging/version.sh")}"
[ "$name" = "schnapp-$VERSION-x86_64.AppImage" ] || { echo "pruefen.sh: $name ist nicht die Version $VERSION" >&2; exit 1; }
pruefe() {
	local img="$1" vorbereiten="$2"
	echo "== $img"
	docker run --rm -v "$AUSGABE:/aus:ro,z" -e NAME="$name" -e VERSATZ="$versatz" -e VERSION="$VERSION" "$img" sh -c "set -e
$vorbereiten
unsquashfs -q -o \"\$VERSATZ\" -d /app \"/aus/\$NAME\" >/dev/null
test \"\$(readlink /app/AppRun)\" = usr/bin/schnapp
if ldd /app/usr/bin/schnapp | grep -F 'not found'; then echo 'FEHLT: Bibliothek' >&2; exit 1; fi
/app/usr/bin/schnapp --version | grep -qF \"\$VERSION\" || { echo \"FALSCHE VERSION: \$(/app/usr/bin/schnapp --version)\" >&2; exit 1; }
/app/usr/bin/schnapp-ocr --version | grep -qF \"\$VERSION\" || { echo \"FALSCHE VERSION: \$(/app/usr/bin/schnapp-ocr --version)\" >&2; exit 1; }
echo \"Version \$VERSION\"
desktop-file-validate /app/schnapp.desktop
grep -qxF 'Exec=\"schnapp\" %f' /app/schnapp.desktop
test -f /app/schnapp.svg
test \"\$(readlink /app/.DirIcon)\" = schnapp.svg
test -f /app/usr/share/licenses/schnapp/LICENSE
echo APPIMAGE-OK"
}

pruefe ubuntu:22.04 'export DEBIAN_FRONTEND=noninteractive; apt-get update -qq >/dev/null
apt-get install -y -qq --no-install-recommends squashfs-tools desktop-file-utils binutils libegl1 libwayland-client0 libwayland-cursor0 libwayland-egl1 libxkbcommon0 >/dev/null
unsquashfs -q -o "$VERSATZ" -d /glibc "/aus/$NAME" usr/bin/schnapp >/dev/null
hoechste="$(objdump -T /glibc/usr/bin/schnapp | grep -o "GLIBC_[0-9.]*" | sed "s/^GLIBC_//" | sort -V | tail -n 1)"
echo "höchste glibc-Fassung: $hoechste"
[ "$(printf "%s\n2.34\n" "$hoechste" | sort -V | tail -n 1)" = 2.34 ] || { echo "zu neu: $hoechste (zugesagt glibc 2.34)" >&2; exit 1; }'
pruefe debian:stable 'export DEBIAN_FRONTEND=noninteractive; apt-get update -qq >/dev/null
apt-get install -y -qq --no-install-recommends squashfs-tools desktop-file-utils libegl1 libwayland-client0 libwayland-cursor0 libwayland-egl1 libxkbcommon0 >/dev/null'
pruefe fedora:latest 'dnf -y -q install squashfs-tools desktop-file-utils libglvnd-egl libwayland-client libwayland-cursor libwayland-egl libxkbcommon >/dev/null'
pruefe archlinux:latest 'pacman -Syu --noconfirm squashfs-tools desktop-file-utils libglvnd wayland libxkbcommon >/dev/null 2>&1'
echo "AppImage in Ordnung"

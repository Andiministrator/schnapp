#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-or-later
#
# Baut packaging/aur/PKGBUILD in einem frischen archlinux-Container mit makepkg (als einfacher Benutzer, wie im AUR),
# installiert das Paket und startet beide Programme (ADR-0071 Punkt 5). Lädt den Tarball des Tags von GitHub.
# Prüft außerdem .SRCINFO gegen das PKGBUILD und die Lizenzangaben der AUR-Dateien mit reuse lint (Arch-Richtlinie:
# Paketquellen unter 0BSD mit LICENSE und REUSE.toml; die Liste der Dateien steht in packaging/aur/dateien.txt).
#
#   packaging/aur/pruefen.sh
set -euo pipefail

hier="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
command -v docker >/dev/null 2>&1 || { echo "pruefen.sh: docker wurde nicht gefunden" >&2; exit 1; }

docker run --rm -v "$hier:/aur:ro,z" archlinux:latest sh -c '
set -e
# Laufzeit-Abhängigkeiten vorab: makepkg läuft ohne sudo und kann sie nicht selbst holen.
pacman -Syu --noconfirm --needed base-devel go desktop-file-utils glibc libglvnd libxkbcommon wayland reuse >/dev/null
# Genau die Dateien, die ins AUR gehen, in einem eigenen Ordner gegen REUSE prüfen.
install -d /tmp/aurdateien
(cd /aur && cp --parents $(cat dateien.txt) /tmp/aurdateien/)
(cd /tmp/aurdateien && reuse lint -q) || { (cd /tmp/aurdateien && reuse lint) >&2; exit 1; }
useradd -m bauer
install -d -o bauer /home/bauer/schnapp
cp /aur/PKGBUILD /aur/.SRCINFO /home/bauer/schnapp/
chown bauer /home/bauer/schnapp/PKGBUILD /home/bauer/schnapp/.SRCINFO
cd /home/bauer/schnapp
su bauer -c "makepkg --printsrcinfo" > /tmp/srcinfo.neu
if ! cmp -s /tmp/srcinfo.neu .SRCINFO; then
	echo ".SRCINFO passt nicht zum PKGBUILD (neu erzeugen: makepkg --printsrcinfo > .SRCINFO):" >&2
	diff .SRCINFO /tmp/srcinfo.neu >&2 || true
	exit 1
fi
su bauer -c "makepkg --noconfirm" > /tmp/makepkg.log 2>&1 || { tail -n 40 /tmp/makepkg.log >&2; exit 1; }
pacman -U --noconfirm schnapp-*-x86_64.pkg.tar.zst >/dev/null
pacman -Qi schnapp | grep -E "^(Version|Depends On)"
schnapp --version
schnapp-ocr --version
grep -qxF "Exec=\"/usr/bin/schnapp\" %f" /usr/share/applications/schnapp.desktop
desktop-file-validate /usr/share/applications/schnapp.desktop
test -f /usr/share/icons/hicolor/scalable/apps/schnapp.svg
test -f /usr/share/licenses/schnapp/LICENSE
echo AUR-OK
'

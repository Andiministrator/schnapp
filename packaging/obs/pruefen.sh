#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-or-later
#
# Prüft packaging/obs/PKGBUILD wie der openSUSE Build Service (ADR-0075 Nachtrag 5): Bau ohne Netz.
#
#   packaging/obs/pruefen.sh
#
# 1. Abbild schnapp-obs-pruefen:lokal aus archlinux:latest mit base-devel, go und den Laufzeit-Bibliotheken (bleibt
#    liegen, entfernen mit „docker image rm schnapp-obs-pruefen:lokal“).
# 2. Mit Netz: Tarball des Tags laden, gegen die Prüfsumme im PKGBUILD prüfen, Vendor-Archiv mit
#    packaging/vendor-archiv.sh bauen. Beide Dateien kommen als tar über stdout heraus, also ohne Dateien von root auf
#    dem Rechner (vgl. F-1663). Ablage: tmp/obs/lauf.XXXXXX im Projekt (bleibt liegen).
# 3. Ohne Netz (--network none): makepkg als einfacher Benutzer mit beiden Quellen, Installation, beide Programme starten.
#
# Steht im PKGBUILD als zweite Prüfsumme noch VENDOR_SUMME (vor dem ersten Tag mit Release-Asset), setzt der Lauf die
# Summe des eben gebauten Archivs in eine Kopie ein; sonst muss sie gleich sein (reproduzierbares Archiv). Nach einem
# Tag gilt die Summe des Release-Assets (sha256sum der heruntergeladenen Datei), nicht die eines lokalen Baus.
set -euo pipefail

hier="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
wurzel="$(cd "$hier/../.." && pwd -P)"
command -v docker >/dev/null 2>&1 || { echo "pruefen.sh: docker wurde nicht gefunden" >&2; exit 1; }

pkgver="$(sed -n 's/^pkgver=//p' "$hier/PKGBUILD")"
summe="$(sed -n "s/^sha256sums=('\([0-9a-f]\{64\}\)'$/\1/p" "$hier/PKGBUILD")"
vsumme="$(sed -n "s/^ \{12\}'\([0-9a-fA-Z_]*\)')$/\1/p" "$hier/PKGBUILD")"
[ -n "$pkgver" ] && [ -n "$summe" ] && [ -n "$vsumme" ] || { echo "pruefen.sh: pkgver oder sha256sums im PKGBUILD nicht lesbar" >&2; exit 1; }

docker build -q -t schnapp-obs-pruefen:lokal - >/dev/null <<'DOCKERFILE'
FROM archlinux:latest
RUN pacman -Syu --noconfirm --needed base-devel go desktop-file-utils glibc libglvnd libxkbcommon wayland >/dev/null \
 && useradd -m bauer
DOCKERFILE

mkdir -p "$wurzel/tmp/obs"
lauf="$(mktemp -d "$wurzel/tmp/obs/lauf.XXXXXX")"
docker run --rm -i -v "$wurzel/packaging:/packaging:ro" -e PKGVER="$pkgver" -e SUMME="$summe" schnapp-obs-pruefen:lokal sh -c '
set -e
cd /tmp
curl -fsSL -o "schnapp-$PKGVER.tar.gz" "https://github.com/Andiministrator/schnapp/archive/refs/tags/v$PKGVER.tar.gz"
echo "$SUMME  schnapp-$PKGVER.tar.gz" | sha256sum -c --quiet - >&2
mkdir baum && tar -xzf "schnapp-$PKGVER.tar.gz" -C baum --strip-components=1
GOFLAGS=-mod=mod sh /packaging/vendor-archiv.sh baum "schnapp-$PKGVER-vendor.tar.gz" >&2
tar -cf - "schnapp-$PKGVER.tar.gz" "schnapp-$PKGVER-vendor.tar.gz"
' | tar -xf - -C "$lauf"

neu="$(cd "$lauf" && sha256sum "schnapp-$pkgver-vendor.tar.gz" | cut -d' ' -f1)"
# Das PKGBUILD des Laufs: mit Platzhalter die eben gebaute Summe eingesetzt (es gibt noch kein Release-Asset),
# sonst unverändert und die Summe muss stimmen.
if [ "$vsumme" = "VENDOR_SUMME" ]; then
	echo "pruefen.sh: PKGBUILD ohne Vendor-Summe; der Lauf nimmt die lokale $neu (nach dem nächsten Tag die des Assets eintragen)"
	sed "s/VENDOR_SUMME/$neu/" "$hier/PKGBUILD" >"$lauf/PKGBUILD"
else
	[ "$neu" = "$vsumme" ] || { echo "pruefen.sh: Vendor-Archiv hat $neu, das PKGBUILD nennt $vsumme" >&2; exit 1; }
	cp "$hier/PKGBUILD" "$lauf/PKGBUILD"
fi

docker run --rm --network none -v "$lauf:/quellen:ro" schnapp-obs-pruefen:lokal sh -c '
set -e
install -d -o bauer /home/bauer/schnapp
cp /quellen/PKGBUILD /quellen/*.tar.gz /home/bauer/schnapp/
chown bauer /home/bauer/schnapp/*
cd /home/bauer/schnapp
su bauer -c "makepkg --noconfirm" > /tmp/makepkg.log 2>&1 || { tail -n 40 /tmp/makepkg.log >&2; exit 1; }
pacman -U --noconfirm schnapp-*-x86_64.pkg.tar.zst >/dev/null
pacman -Qi schnapp | grep -E "^(Version|Depends On)"
schnapp --version
schnapp-ocr --version
grep -qxF "Exec=\"/usr/bin/schnapp\" %f" /usr/share/applications/schnapp.desktop
desktop-file-validate /usr/share/applications/schnapp.desktop
test -f /usr/share/icons/hicolor/scalable/apps/schnapp.svg
test -f /usr/share/licenses/schnapp/LICENSE
echo OBS-OK
'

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
# Steht im PKGBUILD als zweite Prüfsumme noch VENDOR_SUMME (vor dem ersten Tag mit Release-Asset), baut der Lauf mit
# einem lokalen Nachbau und setzt dessen Summe in eine Kopie ein. Mit echter Summe lädt er das Release-Asset, prüft es
# gegen das PKGBUILD und baut damit, wie OBS; ein abweichender lokaler Nachbau ist dann nur ein Hinweis. Das Asset ist
# erst ladbar, wenn Andi die Release veröffentlicht hat (vorher ist sie ein Entwurf).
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
# Im Container entsteht immer ein lokaler Nachbau (lokal-vendor.tar.gz); mit echter Summe im PKGBUILD lädt er zusätzlich
# das Release-Asset, wie OBS es tut (Kritik 10.12. K-1).
docker run --rm -i -v "$wurzel/packaging:/packaging:ro,z" -e PKGVER="$pkgver" -e SUMME="$summe" -e VSUMME="$vsumme" \
	schnapp-obs-pruefen:lokal sh -c '
set -e
cd /tmp
url=https://github.com/Andiministrator/schnapp
curl -fsSL -o "schnapp-$PKGVER.tar.gz" "$url/archive/refs/tags/v$PKGVER.tar.gz"
echo "$SUMME  schnapp-$PKGVER.tar.gz" | sha256sum -c --quiet - >&2
mkdir baum && tar -xzf "schnapp-$PKGVER.tar.gz" -C baum --strip-components=1
GOFLAGS=-mod=mod sh /packaging/vendor-archiv.sh baum lokal-vendor.tar.gz >&2
dateien="schnapp-$PKGVER.tar.gz lokal-vendor.tar.gz"
if [ "$VSUMME" != VENDOR_SUMME ]; then
	curl -fsSL -o "schnapp-$PKGVER-vendor.tar.gz" "$url/releases/download/v$PKGVER/schnapp-$PKGVER-vendor.tar.gz"
	echo "$VSUMME  schnapp-$PKGVER-vendor.tar.gz" | sha256sum -c --quiet - >&2
	dateien="$dateien schnapp-$PKGVER-vendor.tar.gz"
fi
tar -cf - $dateien
' | tar -xf - -C "$lauf"

lokal="$(cd "$lauf" && sha256sum lokal-vendor.tar.gz | cut -d' ' -f1)"
if [ "$vsumme" = "VENDOR_SUMME" ]; then
	# Vor dem ersten Tag mit Asset: der lokale Nachbau steht für das Asset.
	echo "pruefen.sh: PKGBUILD ohne Vendor-Summe; der Lauf nimmt den lokalen Nachbau $lokal (nach dem nächsten Tag die Summe des Assets eintragen)"
	cp "$lauf/lokal-vendor.tar.gz" "$lauf/schnapp-$pkgver-vendor.tar.gz"
	sed "s/VENDOR_SUMME/$lokal/" "$hier/PKGBUILD" >"$lauf/PKGBUILD"
else
	# Das Asset ist geladen und gegen das PKGBUILD geprüft; ein abweichender Nachbau ist nur ein Hinweis (Go-Fassung).
	[ "$lokal" = "$vsumme" ] || echo "pruefen.sh: Hinweis: lokaler Nachbau $lokal weicht vom Asset ab (andere Go-Fassung?)"
	cp "$hier/PKGBUILD" "$lauf/PKGBUILD"
fi

docker run --rm --network none -v "$lauf:/quellen:ro,z" -e PKGVER="$pkgver" schnapp-obs-pruefen:lokal sh -c '
set -e
install -d -o bauer /home/bauer/schnapp
cp /quellen/PKGBUILD "/quellen/schnapp-$PKGVER.tar.gz" "/quellen/schnapp-$PKGVER-vendor.tar.gz" /home/bauer/schnapp/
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

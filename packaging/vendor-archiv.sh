#!/bin/sh
# SPDX-License-Identifier: GPL-3.0-or-later
#
# Packt die Go-Module beider Module (Wurzel und ocr/) per „go mod vendor“ in ein reproduzierbares Archiv mit vendor/ und
# ocr/vendor/ (sortiert, feste Zeit, ohne Besitzer, gzip ohne Namen und Zeit). Für Bauten ohne Netz: COPR
# (packaging/copr/srpm.sh, Source1) und den openSUSE Build Service (packaging/obs/PKGBUILD); der Release-Workflow hängt
# es je Tag als schnapp-X.Y.Z-vendor.tar.gz an (ADR-0075 Nachträge 3 und 5).
#
#   sh packaging/vendor-archiv.sh QUELLBAUM AUSGABEDATEI
#
# Der Quellbaum bleibt unverändert: vendor/ entsteht per „go mod vendor -o“ in einem eigenen mktemp-Ordner. Die
# Prüfsummen kommen aus go.sum; das Laden der Module braucht Netz (oder einen gefüllten Modul-Cache).
set -eu

baum="${1:-}"
aus="${2:-}"
[ -n "$baum" ] && [ -n "$aus" ] || { echo "Aufruf: $0 QUELLBAUM AUSGABEDATEI" >&2; exit 2; }
[ -f "$baum/go.mod" ] && [ -f "$baum/ocr/go.mod" ] || { echo "vendor-archiv.sh: $baum ist kein Schnapp-Quellbaum" >&2; exit 2; }

arbeit="$(mktemp -d)"
mkdir -p "$arbeit/ocr"
(cd "$baum" && go mod vendor -o "$arbeit/vendor")
(cd "$baum/ocr" && go mod vendor -o "$arbeit/ocr/vendor")
tar --sort=name --mtime=@0 --owner=0 --group=0 --numeric-owner -C "$arbeit" -cf - vendor ocr/vendor | gzip -n >"$aus"
echo "vendor-archiv.sh: $aus"
# Der Arbeitsordner bleibt liegen (mktemp, nur Wegwerf-Umgebungen: CI, Container, COPR-Chroot).

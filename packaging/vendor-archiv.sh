#!/bin/sh
# SPDX-License-Identifier: GPL-3.0-or-later
#
# Packt die Go-Module beider Module (Wurzel und ocr/) per „go mod vendor“ in ein Archiv mit vendor/ und ocr/vendor/
# (sortiert, feste Zeit, ohne Besitzer, feste Rechte, gzip ohne Namen und Zeit). Für Bauten ohne Netz: COPR
# (packaging/copr/srpm.sh, Source1) und den openSUSE Build Service (packaging/obs/PKGBUILD); der Release-Workflow hängt
# es je Tag als schnapp-X.Y.Z-vendor.tar.gz an (ADR-0075 Nachträge 3 und 5).
#
#   sh packaging/vendor-archiv.sh QUELLBAUM AUSGABEDATEI [ARBEITSORDNER]
#
# Der Quellbaum bleibt unverändert: vendor/ entsteht per „go mod vendor -o“ in einem eigenen mktemp-Ordner unter
# ARBEITSORDNER (ohne Angabe unter $TMPDIR bzw. /tmp — das gilt nur in Wegwerf-Umgebungen wie CI, Container und
# COPR-Chroot; auf dem eigenen Rechner einen Ordner unter tmp/ im Projekt angeben). Der Ordner bleibt liegen.
# Gleich bleibt das Archiv bei gleichem go.sum und gleicher Go-Fassung (go mod vendor schreibt modules.txt je nach
# Fassung); die Dateirechte setzt tar fest, die umask zählt nicht. Die Prüfsummen kommen aus go.sum; das Laden der
# Module braucht Netz (oder einen gefüllten Modul-Cache).
set -eu

baum="${1:-}"
aus="${2:-}"
ort="${3:-${TMPDIR:-/tmp}}"
[ -n "$baum" ] && [ -n "$aus" ] || { echo "Aufruf: $0 QUELLBAUM AUSGABEDATEI [ARBEITSORDNER]" >&2; exit 2; }
[ -f "$baum/go.mod" ] && [ -f "$baum/ocr/go.mod" ] || { echo "vendor-archiv.sh: $baum ist kein Schnapp-Quellbaum" >&2; exit 2; }

arbeit="$(mktemp -d "$ort/vendor-archiv.XXXXXX")"
mkdir -p "$arbeit/ocr"
(cd "$baum" && go mod vendor -o "$arbeit/vendor")
(cd "$baum/ocr" && go mod vendor -o "$arbeit/ocr/vendor")
# Erst tar in eine Datei, dann gzip: in einer Pipe ginge ein Fehler von tar unter sh verloren (Kritik 10.12. K-2).
tar --sort=name --mtime=@0 --owner=0 --group=0 --numeric-owner --mode='a+rX,u+w,go-w' -C "$arbeit" \
	-cf "$arbeit/vendor.tar" vendor ocr/vendor
gzip -n <"$arbeit/vendor.tar" >"$aus"
echo "vendor-archiv.sh: $aus"

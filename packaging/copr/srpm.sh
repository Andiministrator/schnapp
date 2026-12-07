#!/bin/sh
# SPDX-License-Identifier: GPL-3.0-or-later
#
# Baut das SRPM für COPR (ADR-0075 Nachtrag 3): lädt den Tarball des Tags aus packaging/copr/schnapp.spec (Version),
# packt die Go-Module beider Module per „go mod vendor“ als Source1 und ruft rpmbuild -bs. Läuft im COPR-Chroot über
# .copr/Makefile (mit Netz, als root) und in packaging/copr/pruefen.sh im Container; braucht golang, rpm-build, curl.
#
#   sh packaging/copr/srpm.sh AUSGABEORDNER
#
# Arbeitet in einem eigenen mktemp-Ordner und ist nur für Wegwerf-Umgebungen gedacht, nicht für den eigenen Rechner.
# Das Vendor-Archiv ist reproduzierbar (sortiert, feste Zeit, ohne Besitzer).
set -eu

aus="${1:-}"
[ -n "$aus" ] || { echo "Aufruf: $0 AUSGABEORDNER" >&2; exit 2; }
hier="$(cd "$(dirname "$0")" && pwd -P)"
spec="$hier/schnapp.spec"
version="$(rpmspec -q --srpm --qf '%{version}' "$spec")"
case "$version" in
	[0-9]*.[0-9]*.[0-9]*) ;;
	*) echo "srpm.sh: Version „$version“ aus der Spec ist kein X.Y.Z" >&2; exit 1 ;;
esac

arbeit="$(mktemp -d)"
mkdir -p "$arbeit/quellen" "$arbeit/baum" "$aus"
curl -fsSL -o "$arbeit/quellen/schnapp-$version.tar.gz" \
	"https://github.com/Andiministrator/schnapp/archive/v$version/schnapp-$version.tar.gz"
# Derselbe Tarball wie im PKGBUILD (gleiche Version, TestPaketstand): dessen Prüfsumme gilt auch hier.
summe="$(sed -n "s/^sha256sums=('\([0-9a-f]\{64\}\)')$/\1/p" "$hier/../aur/PKGBUILD")"
pkgver="$(sed -n 's/^pkgver=//p' "$hier/../aur/PKGBUILD")"
[ "$pkgver" = "$version" ] || { echo "srpm.sh: PKGBUILD nennt $pkgver, die Spec $version" >&2; exit 1; }
[ -n "$summe" ] || { echo "srpm.sh: keine einzeilige sha256sums=('…') im PKGBUILD" >&2; exit 1; }
echo "$summe  $arbeit/quellen/schnapp-$version.tar.gz" | sha256sum -c --quiet -
tar -xzf "$arbeit/quellen/schnapp-$version.tar.gz" -C "$arbeit/baum" --strip-components=1

# Module holen, Prüfsummen aus go.sum. Die Werkzeugkette darf hier nachladen (GOTOOLCHAIN auto): „make srpm“ läuft im
# Chroot der Fedora-Fassung des Builders, die älter sein kann als die go-Zeile in go.mod; der Bau selbst bleibt bei
# GOTOOLCHAIN=local in den Ziel-Chroots.
export GOTOOLCHAIN=auto GOFLAGS=-mod=mod GOPATH="$arbeit/gopath" GOMODCACHE="$arbeit/gopath/pkg/mod"
(cd "$arbeit/baum" && go mod vendor)
(cd "$arbeit/baum/ocr" && go mod vendor)
tar --sort=name --mtime=@0 --owner=0 --group=0 --numeric-owner -C "$arbeit/baum" -cf - vendor ocr/vendor \
	| gzip -n > "$arbeit/quellen/schnapp-$version-vendor.tar.gz"

rpmbuild -bs --define "_sourcedir $arbeit/quellen" --define "_srcrpmdir $aus" "$spec"
# Der Arbeitsordner bleibt liegen: das Skript läuft nur in Wegwerf-Umgebungen (COPR-Chroot, Container).

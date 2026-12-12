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
sh "$hier/../vendor-archiv.sh" "$arbeit/baum" "$arbeit/quellen/schnapp-$version-vendor.tar.gz"

# Source2: offizielles Go der Mindestfassung für Ziele mit älterem Distro-Go (EPEL 9 und 10, ADR-0075 Nachtrag 7). Die
# Spec prüft die Summe im Bau noch einmal; hier fällt ein falsches Archiv schon beim SRPM auf.
go_min="$(sed -n 's/^%global go_min //p' "$spec")"
go_summe="$(sed -n 's/^%global go_sha256 \([0-9a-f]\{64\}\)$/\1/p' "$spec")"
[ -n "$go_min" ] && [ -n "$go_summe" ] || { echo "srpm.sh: go_min oder go_sha256 fehlt in der Spec" >&2; exit 1; }
curl -fsSL -o "$arbeit/quellen/go$go_min.linux-amd64.tar.gz" "https://go.dev/dl/go$go_min.linux-amd64.tar.gz"
echo "$go_summe  $arbeit/quellen/go$go_min.linux-amd64.tar.gz" | sha256sum -c --quiet -

rpmbuild -bs --define "_sourcedir $arbeit/quellen" --define "_srcrpmdir $aus" "$spec"
# Der Arbeitsordner bleibt liegen: das Skript läuft nur in Wegwerf-Umgebungen (COPR-Chroot, Container).

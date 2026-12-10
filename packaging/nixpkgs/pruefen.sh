#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-or-later
#
# bau.log gibt der Container per chown an den Aufrufer zurück, aber nur unter root-Docker (F-1670): Unter rootlosem
# Docker oder Podman ist root im Container der Aufrufer selbst, /aus gehört dann root ([ -O /aus ]) und bau.log ihm
# schon; ein chown machte es zu einer Sub-UID.
#
# Prüft packaging/nixpkgs/package.nix so, wie es in nixpkgs liegen wird (ADR-0075 Punkt 2, Karte #499): lädt den
# nixpkgs-Stand eines Commits (Voreinstellung: master jetzt), legt das Paket nach pkgs/by-name/sc/schnapp/, trägt den
# Maintainer aus maintainer.nix in maintainers/maintainer-list.nix ein, prüft die Form mit nixfmt und baut mit
# nix-build -A schnapp im Container nixos/nix. Danach starten beide Programme, und die Desktop-Datei und der
# tesseract-Pfad werden geprüft.
#
#   packaging/nixpkgs/pruefen.sh [NIXPKGS-COMMIT]
#
# Arbeitsordner: tmp/nixpkgs/ im Repo (Tarball und Bauprotokoll bau.log bleiben liegen; der Container arbeitet in seinem eigenen
# Dateisystem). package.nix und maintainer.nix gehen nach nixpkgs und stehen dort unter MIT (nixpkgs/COPYING).
set -euo pipefail

hier="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
wurzel="$(cd "$hier/../.." && pwd -P)"
command -v docker >/dev/null 2>&1 || { echo "pruefen.sh: docker wurde nicht gefunden" >&2; exit 1; }

commit="${1:-}"
if [ -z "$commit" ]; then
	# Erster 40-stelliger "sha" der Antwort (Format der API mit oder ohne Einrückung); leer bei Ratenlimit.
	commit="$(curl -fsS -A nixpkgs-pruefen https://api.github.com/repos/NixOS/nixpkgs/commits/master | grep -o -m 1 '"sha": *"[0-9a-f]\{40\}"' | head -n 1 | grep -o '[0-9a-f]\{40\}' || true)"
fi
case "$commit" in
	[0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f]*) ;;
	*) echo "pruefen.sh: kein nixpkgs-Commit ermittelt („$commit“)" >&2; exit 1 ;;
esac

arbeit="$wurzel/tmp/nixpkgs"
mkdir -p "$arbeit"
tarball="$arbeit/nixpkgs-$commit.tar.gz"
if [ ! -s "$tarball" ]; then
	curl -fsSL -o "$tarball.teil" "https://github.com/NixOS/nixpkgs/archive/$commit.tar.gz"
	mv "$tarball.teil" "$tarball"
fi
echo "nixpkgs $commit"

docker run --rm \
	-v "$hier:/paket:ro,z" \
	-v "$tarball:/nixpkgs.tar.gz:ro,z" \
	-v "$arbeit:/aus:z" \
	-e EIGNER="$(id -u):$(id -g)" \
	nixos/nix@sha256:746280551ddc1c72177d1a597c05eacac86dfaa18d5d649bf86411278bcd5470 \
	sh -c '
set -eu
# bau.log gehört sonst root (wie F-1663)
trap "[ -O /aus ] || chown \"\$EIGNER\" /aus/bau.log 2>/dev/null || true" EXIT
echo "experimental-features = nix-command" >> /etc/nix/nix.conf
mkdir /w && cd /w
tar -xzf /nixpkgs.tar.gz --strip-components=1
# Das Abbild bringt weder sed noch awk mit; beide aus genau diesem nixpkgs-Stand (Binär-Cache).
for p in gnused gawk gnugrep binutils; do PATH="$(nix-build --no-out-link -A $p)/bin:$PATH"; done
export PATH
mkdir -p pkgs/by-name/sc/schnapp
cp /paket/package.nix pkgs/by-name/sc/schnapp/package.nix

# Maintainer-Eintrag alphabetisch vor dem ersten größeren Schlüssel einfügen (Schlüssel stehen zweifach eingerückt).
schluessel="$(sed -n "s/^  \([a-zA-Z0-9_-]*\) = {$/\1/p" /paket/maintainer.nix)"
if ! grep -q "^  $schluessel = {" maintainers/maintainer-list.nix; then
	awk -v k="$schluessel" -v datei=/paket/maintainer.nix -f /paket/maintainer-einfuegen.awk maintainers/maintainer-list.nix > ml.neu
	mv ml.neu maintainers/maintainer-list.nix
fi
grep -q "^  $schluessel = {" maintainers/maintainer-list.nix

nixfmt="$(nix-build --no-out-link -A nixfmt)/bin/nixfmt"
"$nixfmt" --check pkgs/by-name/sc/schnapp/package.nix maintainers/maintainer-list.nix

nix-build -A schnapp -o /ergebnis > /aus/bau.log 2>&1 || { tail -n 40 /aus/bau.log; exit 1; }
r=/ergebnis
"$r/bin/schnapp" --version
"$r/bin/schnapp-ocr" --version
grep -qxF "Exec=\"$(readlink -f $r)/bin/schnapp\" %f" $r/share/applications/schnapp.desktop
test -f $r/share/icons/hicolor/scalable/apps/schnapp.svg
tess="$(nix-instantiate --eval --raw -E "with import ./. {}; \"\${tesseract.override { enableLanguages = [ \"deu\" \"eng\" ]; }}\"")"
grep -aqF "$tess/bin/tesseract" $r/bin/schnapp
"$tess/bin/tesseract" --list-langs > sprachen 2>&1
grep -qx deu sprachen
grep -qx eng sprachen
nix-instantiate --eval --strict -A schnapp.meta.maintainers > /dev/null
echo NIXPKGS-OK
'

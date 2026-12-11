#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-or-later
#
# Prüft den COPR-Weg in Containern (ADR-0075 Nachtrag 3, Karte #513):
#  1. SRPM wie COPR: fedora:latest, make -f .copr/Makefile srpm (lädt den Tag-Tarball, vendort die Go-Module).
#  2. Je Ziel (Fedora aktuell und Rawhide, CentOS Stream 9 und 10 als Ersatz für EPEL): Bauabhängigkeiten holen,
#     rpmbuild --rebuild mit GOPROXY=off und GOTOOLCHAIN=local (die Spec setzt beides), rpmlint auf Fedora.
#  3. Je Ziel in einem frischen Container installieren, beide Programme starten, Desktop-Datei prüfen.
#
#   packaging/copr/pruefen.sh [ZIEL …]      # Voreinstellung: alle vier
#
# Ergebnisse je Lauf unter tmp/copr/lauf.XXXXXX/ im Repo (SRPM, RPMs je Ziel, Protokolle). Die Container schreiben als
# root und geben am Ende, auch nach einem Fehlschlag, alles an den aufrufenden Benutzer zurück (F-1663). Mounts mit
# „z“ für Wirte mit SELinux (F-1590). Unter rootlosem Docker oder Podman ist root im Container der Aufrufer selbst:
# /aus gehört dann root ([ -O /aus ]) und alles Angelegte ihm schon, das chown entfällt (F-1670); es machte die
# Dateien sonst zu einer Sub-UID.
set -euo pipefail

hier="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
wurzel="$(cd "$hier/../.." && pwd -P)"
command -v docker >/dev/null 2>&1 || { echo "pruefen.sh: docker wurde nicht gefunden" >&2; exit 1; }
# Jeder Lauf in einem frischen Ordner (wie bauen.sh): sonst nimmt das Glob der Installation RPMs eines früheren Laufs
# mit, und nach einem Versionswechsel scheitert dnf an zwei Fassungen (Abschluss Sprint 18, 10.12.2026). Nichts wird
# gelöscht, alte Läufe bleiben unter tmp/copr/ liegen.
mkdir -p "$wurzel/tmp/copr"
aus="$(mktemp -d "$wurzel/tmp/copr/lauf.XXXXXX")"
# mktemp legt 0700 an; bei userns-remap darf der root des Containers sonst nicht hinein (F-1663).
chmod 755 "$aus"
eigner="$(id -u):$(id -g)"
mkdir -p "$aus/srpm"
echo "Lauf: $aus"

ziele=("$@")
[ "${#ziele[@]}" -gt 0 ] || ziele=(fedora:latest fedora:rawhide quay.io/centos/centos:stream9 quay.io/centos/centos:stream10)

echo "== SRPM"
# Projektschlüssel (ssh/, gitignoriert) sieht der Container nicht: leeres tmpfs darüber (Kritik 11.12. K-7).
verdecke=()
[ -d "$wurzel/ssh" ] && verdecke=(--mount type=tmpfs,destination=/src/ssh)
docker run --rm -v "$wurzel:/src:ro,z" "${verdecke[@]}" -v "$aus/srpm:/aus:z" -e EIGNER="$eigner" -w /src fedora:latest \
	sh -c 'trap "[ -O /aus ] || chown -R \"\$EIGNER\" /aus" EXIT; dnf -y -q install make >/dev/null && make -s -f .copr/Makefile srpm outdir=/aus spec=packaging/copr/schnapp.spec >/aus/srpm.log 2>&1 || { tail -n 40 /aus/srpm.log; exit 1; }'
srpm="$(cd "$aus/srpm" && ls -t schnapp-*.src.rpm | head -n 1)"
echo "$srpm"

# Go-Mindestfassung der Spec (folgt der toolchain-Zeile in go.mod, F-1713). Hat ein Ziel noch kein so neues Go, wird es
# übersprungen und am Ende genannt: COPR baut dort ebenfalls nicht, statt mit einem anfälligen Go (GO-2026-7038).
noetig="$(sed -n 's/^BuildRequires:[[:space:]]*golang >= //p' "$wurzel/packaging/copr/schnapp.spec")"
[ -n "$noetig" ] || { echo "pruefen.sh: golang-Mindestfassung in der Spec nicht gefunden" >&2; exit 1; }
uebersprungen=()

for ziel in "${ziele[@]}"; do
	name="$(echo "$ziel" | tr -c 'a-z0-9.\n' '-')"
	mkdir -p "$aus/$name"
	echo "== $ziel: Bau"
	docker run --rm -v "$aus/srpm:/srpm:ro,z" -v "$aus/$name:/aus:z" -e EIGNER="$eigner" -e NOETIG="$noetig" "$ziel" sh -c '
set -e
trap "[ -O /aus ] || chown -R \"\$EIGNER\" /aus" EXIT
case "$(. /etc/os-release; echo $ID)" in
	centos) dnf -y -q install dnf-plugins-core >/dev/null; dnf config-manager --set-enabled crb ;;
esac
hat="$(dnf -q repoquery --latest-limit 1 --qf "%{version}\n" golang 2>/dev/null | head -n 1)"
if [ -z "$hat" ] || [ "$(printf "%s\n%s\n" "$NOETIG" "$hat" | sort -V | head -n 1)" != "$NOETIG" ]; then
	echo "golang ${hat:-fehlt} < $NOETIG" > /aus/uebersprungen
	cat /aus/uebersprungen
	exit 0
fi
dnf -y -q install rpm-build dnf-plugins-core >/dev/null
dnf -y -q builddep /srpm/'"$srpm"' >/dev/null
rpmbuild --rebuild --define "_rpmdir /aus" /srpm/'"$srpm"' > /aus/bau.log 2>&1 || { tail -n 40 /aus/bau.log; exit 1; }
if [ "$(. /etc/os-release; echo $ID)" = fedora ]; then
	dnf -y -q install rpmlint >/dev/null
	rpmlint /srpm/'"$srpm"' /aus/x86_64/schnapp-[0-9]*.rpm > /aus/rpmlint.log 2>&1 || true
	tail -n 1 /aus/rpmlint.log
	grep -q " 0 errors" /aus/rpmlint.log || { echo "rpmlint meldet Fehler" >&2; exit 1; }
fi
'
	if [ -f "$aus/$name/uebersprungen" ]; then
		uebersprungen+=("$ziel ($(cat "$aus/$name/uebersprungen"))")
		continue
	fi
	echo "== $ziel: Installation"
	docker run --rm -v "$aus/$name:/aus:ro,z" "$ziel" sh -c '
set -e
dnf -y -q install --setopt=install_weak_deps=False desktop-file-utils /aus/x86_64/schnapp-[0-9]*.x86_64.rpm >/dev/null
rpm -q schnapp
schnapp --version
schnapp-ocr --version
grep -qxF "Exec=\"/usr/bin/schnapp\" %f" /usr/share/applications/schnapp.desktop
desktop-file-validate /usr/share/applications/schnapp.desktop
test -f /usr/share/icons/hicolor/scalable/apps/schnapp.svg
test -f /usr/share/licenses/schnapp/LICENSE
test -f /usr/share/licenses/schnapp/schnapp-ocr/README.md
echo COPR-OK
'
done
if [ "${#uebersprungen[@]}" -gt 0 ]; then
	echo "Übersprungen (Distribution hat noch kein ausreichendes Go, COPR baut dort ebenfalls nicht):"
	printf '  %s\n' "${uebersprungen[@]}"
fi

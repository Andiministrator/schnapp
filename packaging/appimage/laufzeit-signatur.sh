#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-or-later
#
# Prüft die Signatur der AppImage-Laufzeit gegen den Schlüssel des AppImage-Projekts (ADR-0074 Punkt 5, F-1589).
# Lädt Laufzeit, Signatur und Schlüssel (Laufzeit und Schlüssel fest per SHA-256 aus laufzeit.sh), baut einen
# Schlüsselbund nur aus diesem Schlüssel in einem frischen GNUPGHOME und prüft mit gpgv. Der Fingerabdruck des
# signierenden Schlüssels steht danach als ::notice-Annotation im CI-Lauf.
#
#   packaging/appimage/laufzeit-signatur.sh
#
# Läuft nur im Runner von GitHub Actions: Auf dem Rechner des Maintainers ist gpg für Sitzungen tabu. Andi kann es dort
# mit SCHNAPP_GPG_LOKAL=1 selbst aufrufen. Arbeitsort ist ein neues Verzeichnis unter $RUNNER_TEMP (lokal unter
# tmp/laufzeit-signatur im Repo); nichts wird gelöscht.
set -euo pipefail

if [ "${GITHUB_ACTIONS:-}" != true ] && [ "${SCHNAPP_GPG_LOKAL:-}" != 1 ]; then
	echo "laufzeit-signatur.sh: läuft nur in GitHub Actions (lokal nur mit SCHNAPP_GPG_LOKAL=1, ADR-0074)" >&2
	exit 2
fi
wurzel="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd -P)"
. "$wurzel/packaging/appimage/laufzeit.sh"
for p in curl sha256sum gpg gpgv; do
	command -v "$p" >/dev/null 2>&1 || { echo "laufzeit-signatur.sh: $p wurde nicht gefunden" >&2; exit 1; }
done
basis="${RUNNER_TEMP:-$wurzel/tmp/laufzeit-signatur}"
mkdir -p -- "$basis"
ort="$(mktemp -d "$basis/signatur.XXXXXX")"
mkdir -m 0700 -- "$ort/gnupg"
export GNUPGHOME="$ort/gnupg"

curl -sSfL -A schnapp-build -o "$ort/laufzeit" "$LAUFZEIT_URL"
curl -sSfL -A schnapp-build -o "$ort/laufzeit.sig" "$LAUFZEIT_SIG_URL"
curl -sSfL -A schnapp-build -o "$ort/schluessel.asc" "$LAUFZEIT_SCHLUESSEL_URL"
echo "$LAUFZEIT_SHA256  $ort/laufzeit" | sha256sum -c --quiet - \
	|| { echo "laufzeit-signatur.sh: Prüfsumme der Laufzeit falsch" >&2; exit 1; }
echo "$LAUFZEIT_SCHLUESSEL_SHA256  $ort/schluessel.asc" | sha256sum -c --quiet - \
	|| { echo "laufzeit-signatur.sh: Prüfsumme des Schlüssels falsch" >&2; exit 1; }

# Schlüsselbund nur aus diesem einen Schlüssel; gpgv vertraut genau den Schlüsseln im angegebenen Bund.
gpg --batch --quiet --dearmor --output "$ort/bund.gpg" "$ort/schluessel.asc"
if ! gpgv --status-fd 3 --keyring "$ort/bund.gpg" "$ort/laufzeit.sig" "$ort/laufzeit" 3>"$ort/status" 2>"$ort/gpgv.err"; then
	cat -- "$ort/gpgv.err" >&2
	echo "::error title=AppImage-Laufzeit::Signatur der type2-runtime $LAUFZEIT_FASSUNG ungültig (F-1589)"
	exit 1
fi
cat -- "$ort/gpgv.err"
fpr="$(awk '$2 == "VALIDSIG" { print $3; exit }' "$ort/status")"
[ -n "$fpr" ] || { echo "laufzeit-signatur.sh: gpgv meldet keine gültige Signatur" >&2; exit 1; }
echo "::notice title=AppImage-Laufzeit::type2-runtime $LAUFZEIT_FASSUNG gültig signiert, Schlüssel $fpr"
echo "Signatur gültig, Schlüssel $fpr"

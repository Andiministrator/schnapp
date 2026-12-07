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

# Wiederholen bei Netzfehlern (F-1607); ein endgültiger Fehlschlag bricht ab.
hole() { curl -sSfL --retry 4 --retry-connrefused --retry-delay 5 -A schnapp-build -o "$1" "$2"; }
hole "$ort/laufzeit" "$LAUFZEIT_URL"
hole "$ort/laufzeit.sig" "$LAUFZEIT_SIG_URL"
hole "$ort/schluessel.asc" "$LAUFZEIT_SCHLUESSEL_URL"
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
# Exit 0 und VALIDSIG allein reichen nicht: gpgv meldet auch eine Signatur eines abgelaufenen oder widerrufenen
# Schlüssels so (EXPKEYSIG/REVKEYSIG statt GOODSIG). Verlangt wird GOODSIG; jede dieser Zeilen bricht ab (F-1606).
if awk '$2 ~ /^(BADSIG|ERRSIG|EXPSIG|EXPKEYSIG|REVKEYSIG|NO_PUBKEY)$/ { f = 1 } END { exit !f }' "$ort/status"; then
	cat -- "$ort/status" >&2
	echo "::error title=AppImage-Laufzeit::Signatur der type2-runtime $LAUFZEIT_FASSUNG nicht in Ordnung (Status oben)"
	exit 1
fi
awk '$2 == "GOODSIG" { f = 1 } END { exit !f }' "$ort/status" \
	|| { echo "laufzeit-signatur.sh: gpgv meldet kein GOODSIG" >&2; exit 1; }
fpr="$(awk '$2 == "VALIDSIG" { print $3; exit }' "$ort/status")"
[ -n "$fpr" ] || { echo "laufzeit-signatur.sh: gpgv meldet keine gültige Signatur" >&2; exit 1; }
echo "::notice title=AppImage-Laufzeit::type2-runtime $LAUFZEIT_FASSUNG gültig signiert, Schlüssel $fpr"
echo "Signatur gültig, Schlüssel $fpr"

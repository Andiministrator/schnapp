# SPDX-License-Identifier: GPL-3.0-or-later
#
# Fassung der AppImage-Laufzeit (type2-runtime), ihre Signatur und der Schlüssel des AppImage-Projekts (ADR-0072
# Punkt 2, ADR-0074 Punkt 5). Wird von bauen.sh, pruefen.sh und laufzeit-signatur.sh eingelesen (`.`), nie ausgeführt.
# Heben heißt: Fassung und Prüfsumme der Laufzeit ändern, dann muss der CI-Job appimage-laufzeit grün sein.

LAUFZEIT_FASSUNG=20251108
LAUFZEIT_URL=https://github.com/AppImage/type2-runtime/releases/download/$LAUFZEIT_FASSUNG/runtime-x86_64
LAUFZEIT_SIG_URL=$LAUFZEIT_URL.sig
LAUFZEIT_DATEI=runtime-$LAUFZEIT_FASSUNG-x86_64
LAUFZEIT_SHA256=2fca8b443c92510f1483a883f60061ad09b46b978b2631c807cd873a47ec260d
# Öffentlicher Schlüssel aus dem Quellbaum des Projekts, Stand des Commits, der das Signieren einführte (05.05.2024);
# gleich dem Anhang signing-pubkey.asc der Release 20251108 (geprüft 06.12.2026).
LAUFZEIT_SCHLUESSEL_URL=https://raw.githubusercontent.com/AppImage/type2-runtime/177b3204a23715d4fca4d1169629b2d645625713/signing-pubkey.asc
LAUFZEIT_SCHLUESSEL_SHA256=db8b615eb5bbf5e8418d52906b4a492960926370e2c5041ad6acaccda56ef0c6

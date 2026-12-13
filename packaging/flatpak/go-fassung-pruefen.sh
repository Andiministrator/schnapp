#!/bin/sh
# SPDX-License-Identifier: GPL-3.0-or-later
#
# Läuft im Flatpak-Bau vor dem Übersetzen (Manifest, build-commands): Das Go der SDK-Erweiterung muss mindestens die
# Fassung haben, die go.mod und ocr/go.mod als toolchain nennen (dort steht die Fassung mit den Sicherheitskorrekturen,
# F-1713). Gebaut wird mit GOTOOLCHAIN=local ohne Netz; ein älteres Go würde sonst still bauen (F-1824).
#
#   sh packaging/flatpak/go-fassung-pruefen.sh   (im Quellbaum)
set -eu

ist="$(go env GOVERSION)"
ist="${ist#go}"
for mod in go.mod ocr/go.mod; do
	soll="$(sed -n 's/^toolchain go//p' "$mod")"
	[ -n "$soll" ] || { echo "go-fassung-pruefen.sh: $mod nennt keine toolchain" >&2; exit 1; }
	kleiner="$(printf '%s\n%s\n' "$soll" "$ist" | sort -V | head -n 1)"
	if [ "$kleiner" != "$soll" ]; then
		echo "go-fassung-pruefen.sh: Go $ist ist älter als toolchain $soll aus $mod" >&2
		exit 1
	fi
	echo "go-fassung-pruefen.sh: Go $ist, $mod verlangt $soll"
done

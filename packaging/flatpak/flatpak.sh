#!/bin/sh
# SPDX-License-Identifier: GPL-3.0-or-later
#
# Flatpak für das eigene Repo (ADR-0082). Vier Schritte, einzeln für den Workflow release (Jobs bauen und flatpak)
# und flatpak-repo, zusammen für den Bau auf dem eigenen Rechner:
#
#   flatpak.sh vorbereiten VERSION ORDNER        Manifest mit Version, quelle.tar.gz (git archive HEAD) und
#                                                vendor.tar.gz (packaging/vendor-archiv.sh) nach ORDNER
#   flatpak.sh buendeln VERSION REPO ORDNER      schnapp-VERSION-x86_64.flatpak aus dem Bau-Repo REPO nach ORDNER
#   flatpak.sh repo BUENDEL ZIEL                 frisches Repo aus BUENDEL unter ZIEL/flatpak, dazu
#                                                ZIEL/schnapp.flatpakref, ZIEL/schnapp.flatpakrepo, ZIEL/index.html
#   flatpak.sh lokal [ORDNER]                    alles auf diesem Rechner (flatpak-builder als Flatpak
#                                                org.flatpak.Builder), Ergebnis unter ORDNER (Vorgabe tmp/flatpak/lauf.XXXXXX)
#
# Schlüssel: Liegt packaging/flatpak/schnapp-flatpak.gpg (öffentlicher Teil), trägt die .flatpak-Datei Adresse und
# Schlüssel des Repos (Updates aus dem Repo) und die .flatpakref/.flatpakrepo den Schlüssel. Fehlt er, entsteht eine
# Datei ohne Update-Quelle; mit SCHLUESSEL_PFLICHT=1 (bei einem Tag) ist das ein Fehler. Signiert wird in „repo“ nur,
# wenn GPG_SCHLUESSEL eine Schlüsselkennung nennt (im Runner, nie auf einem Rechner; gpg ruft dieses Skript dann über
# flatpak auf, GNUPGHOME wie gesetzt). Ohne GPG_SCHLUESSEL ist das Repo unsigniert und taugt nur zur Probe.
set -eu

APP=io.github.andiministrator.Schnapp
ZWEIG=stable
SEITE=https://andiministrator.github.io/schnapp
REPO_URL="$SEITE/flatpak/"
RUNTIME_REPO=https://dl.flathub.org/repo/flathub.flatpakrepo
HEIMAT=https://github.com/Andiministrator/schnapp

hier="$(cd "$(dirname "$0")" && pwd -P)"
wurzel="$(cd "$hier/../.." && pwd -P)"
schluessel="$hier/schnapp-flatpak.gpg"

fehler() { echo "flatpak.sh: $*" >&2; exit 1; }

# vorbereiten VERSION ORDNER
vorbereiten() {
	version="${1:-}"
	ordner="${2:-}"
	[ -n "$version" ] && [ -n "$ordner" ] || fehler "Aufruf: flatpak.sh vorbereiten VERSION ORDNER"
	case "$version" in *[!0-9A-Za-z.+~-]*) fehler "ungültige Version: $version" ;; esac
	mkdir -p -- "$ordner"
	sed "s/@VERSION@/$version/g" "$hier/$APP.yml" >"$ordner/$APP.yml"
	grep -q '@VERSION@' "$ordner/$APP.yml" && fehler "Platzhalter nicht ersetzt"
	git -C "$wurzel" archive --format=tar.gz --prefix=schnapp/ -o "$ordner/quelle.tar.gz" HEAD
	sh "$wurzel/packaging/vendor-archiv.sh" "$wurzel" "$ordner/vendor.tar.gz" "${ARBEITSORDNER:-${TMPDIR:-/tmp}}"
	echo "flatpak.sh: vorbereitet in $ordner"
}

# buendeln VERSION REPO ORDNER
buendeln() {
	version="${1:-}"
	repo="${2:-}"
	ordner="${3:-}"
	[ -n "$version" ] && [ -n "$repo" ] && [ -n "$ordner" ] || fehler "Aufruf: flatpak.sh buendeln VERSION REPO ORDNER"
	mkdir -p -- "$ordner"
	datei="$ordner/schnapp-$version-x86_64.flatpak"
	if [ -f "$schluessel" ]; then
		flatpak build-bundle --arch=x86_64 --runtime-repo="$RUNTIME_REPO" --repo-url="$REPO_URL" \
			--gpg-keys="$schluessel" "$repo" "$datei" "$APP" "$ZWEIG"
	else
		[ "${SCHLUESSEL_PFLICHT:-0}" = 1 ] && fehler "$schluessel fehlt (Pflicht bei einem Tag, ADR-0082 Punkt 4)"
		echo "::warning::flatpak.sh: $schluessel fehlt — .flatpak-Datei ohne Update-Quelle" >&2
		flatpak build-bundle --arch=x86_64 --runtime-repo="$RUNTIME_REPO" "$repo" "$datei" "$APP" "$ZWEIG"
	fi
	echo "flatpak.sh: $datei"
}

# repo BUENDEL ZIEL
repo() {
	buendel="${1:-}"
	ziel="${2:-}"
	[ -n "$buendel" ] && [ -n "$ziel" ] || fehler "Aufruf: flatpak.sh repo BUENDEL ZIEL"
	[ -f "$buendel" ] || fehler "$buendel fehlt"
	[ ! -e "$ziel/flatpak" ] || fehler "$ziel/flatpak gibt es schon (das Repo entsteht jedes Mal frisch)"
	mkdir -p -- "$ziel"
	ostree init --mode=archive-z2 --repo="$ziel/flatpak"
	set --
	if [ -n "${GPG_SCHLUESSEL:-}" ]; then
		set -- --gpg-sign="$GPG_SCHLUESSEL"
		[ -n "${GNUPGHOME:-}" ] && set -- "$@" --gpg-homedir="$GNUPGHOME"
	else
		echo "::warning::flatpak.sh: GPG_SCHLUESSEL leer — Repo unsigniert, nur zur Probe" >&2
	fi
	flatpak build-import-bundle --no-update-summary "$@" "$ziel/flatpak" "$buendel"
	flatpak build-update-repo --title=Schnapp --default-branch="$ZWEIG" --generate-static-deltas --prune "$@" \
		"$ziel/flatpak"
	gpgzeile=""
	if [ -f "$schluessel" ]; then
		gpgzeile="GPGKey=$(base64 -w0 "$schluessel")"
	fi
	{
		echo "[Flatpak Ref]"
		echo "Title=Schnapp"
		echo "Name=$APP"
		echo "Branch=$ZWEIG"
		echo "Url=$REPO_URL"
		echo "SuggestRemoteName=schnapp"
		echo "Homepage=$HEIMAT"
		echo "RuntimeRepo=$RUNTIME_REPO"
		echo "IsRuntime=false"
		[ -z "$gpgzeile" ] || echo "$gpgzeile"
	} >"$ziel/schnapp.flatpakref"
	{
		echo "[Flatpak Repo]"
		echo "Title=Schnapp"
		echo "Url=$REPO_URL"
		echo "Homepage=$HEIMAT"
		echo "Comment=Screenshot and annotation tool for Wayland"
		[ -z "$gpgzeile" ] || echo "$gpgzeile"
	} >"$ziel/schnapp.flatpakrepo"
	cat >"$ziel/index.html" <<EOF
<!DOCTYPE html>
<html lang="en">
<head><meta charset="utf-8"><title>Schnapp Flatpak repository</title></head>
<body>
<h1>Schnapp Flatpak repository</h1>
<p>Install Schnapp with updates from this repository:</p>
<pre>flatpak install $SEITE/schnapp.flatpakref</pre>
<p>Files: <a href="schnapp.flatpakref">schnapp.flatpakref</a> (install the app),
<a href="schnapp.flatpakrepo">schnapp.flatpakrepo</a> (add the repository).
Source and other packages: <a href="$HEIMAT">$HEIMAT</a>.</p>
</body>
</html>
EOF
	echo "flatpak.sh: Repo unter $ziel"
}

# lokal [ORDNER]: flatpak-builder als Flatpak (org.flatpak.Builder), ohne Netz im Bau. Eigene Variablennamen: in sh
# sind Variablen der Funktionen global, vorbereiten und buendeln setzen ordner und version.
lokal() {
	lauf="${1:-}"
	if [ -z "$lauf" ]; then
		mkdir -p -- "$wurzel/tmp/flatpak"
		lauf="$(mktemp -d "$wurzel/tmp/flatpak/lauf.XXXXXX")"
	fi
	lversion="$("$wurzel/packaging/version.sh")"
	ARBEITSORDNER="$lauf" vorbereiten "$lversion" "$lauf/quellen"
	# Wie flathub-build: ohne FLATPAK_USER_DIR sieht der Builder in seiner Sandbox eine eigene, leere
	# Benutzer-Installation und will die Runtime von Flathub holen („No remote refs found“).
	flatpak run --filesystem="$lauf" --env=FLATPAK_USER_DIR="$HOME/.local/share/flatpak" \
		--env=FLATPAK_BINARY="$(command -v flatpak)" --command=flatpak-builder org.flatpak.Builder \
		--user --install-deps-from=flathub --force-clean --disable-rofiles-fuse \
		--state-dir="$lauf/zustand" --repo="$lauf/repo" "$lauf/bau" "$lauf/quellen/$APP.yml"
	buendeln "$lversion" "$lauf/repo" "$lauf/aus"
}

schritt="${1:-}"
[ $# -gt 0 ] && shift
case "$schritt" in
vorbereiten) vorbereiten "$@" ;;
buendeln) buendeln "$@" ;;
repo) repo "$@" ;;
lokal) lokal "$@" ;;
*) fehler "Aufruf: flatpak.sh vorbereiten|buendeln|repo|lokal …" ;;
esac

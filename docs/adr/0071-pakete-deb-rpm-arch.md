# ADR-0071: Pakete deb, rpm und Arch aus einer Beschreibung (nfpm), AUR-PKGBUILD

## Status
Akzeptiert (Claude Opus 5.5, 06.12.2026, Karte #464 in Sprint 16; Wunsch von Andi am 05.12.2026: „RPM gehört dazu“,
Bezugsquelle für Fedora COPR, für openSUSE optional OBS; „arbeite selbstständig und ziehe selbstständig karten“, Andi
06.12.2026). Ergänzt ADR-0006 (Versionierung), ADR-0011 (Fremdpakete), ADR-0017 (Desktop-Datei) und ADR-0070
(Nix-Flake).

## Kontext
Außer NixOS (ADR-0070) sollen Debian/Ubuntu, Fedora/openSUSE und Arch Schnapp als Paket bekommen, ohne `install.sh` und
ohne Go auf dem Zielrechner. Drei Paketformate mit je eigener Beschreibung (`debian/`, `.spec`, `PKGBUILD`) wären drei
Stellen für dieselben Dateien und Abhängigkeiten. Die Programme sind fertige Go-Binärdateien; ein Paket muss sie nur
mit Desktop-Datei, Symbol und Lizenztexten an die richtigen Orte legen und die Laufzeitbibliotheken nennen.

## Entscheidung
1. **nfpm** (github.com/goreleaser/nfpm, MIT) baut aus einer Beschreibung `packaging/nfpm.yaml` je ein `.deb`, `.rpm`
   und `.pkg.tar.zst`. Kein Go-Modul des Repos: `packaging/bauen.sh` holt es fest auf eine Fassung mit
   `go install github.com/goreleaser/nfpm/v2/cmd/nfpm@<Fassung>` nach `tmp/pakete/werkzeug/` und führt es auf dem
   Bau-Rechner aus; gesichert ist das über die Prüfsummendatenbank von Go (sum.golang.org), nicht über eine Prüfsumme im
   Repo (bewusste Abwägung, Kritik A-9: dieselbe Sicherung wie für jedes Go-Modul des Projekts). Alternativen:
   drei Beschreibungen von Hand (dreifache Pflege), fpm (Ruby), GoReleaser (bringt Release-Weg mit, den Karte #306
   erst festlegt).
2. **Inhalt** (alle Formate gleich): `/usr/bin/schnapp`, `/usr/bin/schnapp-ocr`, `/usr/share/applications/schnapp.desktop`
   (aus `data/schnapp.desktop.in`, `Exec="/usr/bin/schnapp"`, sonst wie `install.sh`),
   `/usr/share/icons/hicolor/scalable/apps/schnapp.svg`, `LICENSE` und die Lizenztexte der Fremdteile unter
   `/usr/share/licenses/schnapp/` (deb zusätzlich `/usr/share/doc/schnapp/copyright`). Gebaut wie `install.sh`:
   `-trimpath`, Tags `novulkan,nox11`, Version per `-ldflags`.
3. **Abhängigkeiten je Format** (nfpm `overrides`): Pflicht sind die gelinkten Bibliotheken wayland-client,
   wayland-cursor, wayland-egl, EGL und xkbcommon; tesseract mit englischen Sprachdaten ist empfohlen (ohne es greift
   `schnapp-ocr`); ein Klang-Abspieler (`pipewire`/`libcanberra`) ist vorgeschlagen. Die Paketnamen sind im Container
   der jeweiligen Distribution geprüft (Punkt 6), nicht geraten.
4. **Version** (`packaging/version.sh`): auf einem Tag dessen Zahl (`v0.10.0` → `0.10.0`); dazwischen
   `<letzter Tag>+git.<Anzahl>.g<Kurzhash>[.dirty]` (SemVer-Baumetadaten, sortiert nach dem Tag), im Arch-Paket
   `<letzter Tag>.r<Anzahl>.g<Kurzhash>` (Arch erlaubt kein `+`). Nur strikte `vX.Y.Z`-Tags und nur das eigene Repo
   (Kritik A-6). Architektur nur `amd64`/`x86_64` (nur dort geprüft). `install.sh` schreibt `0.9.0-13-g…`, der Flake
   `0.9.0+git.<rev>` — drei Schreibweisen desselben Stands, alle nach dem Tag einsortiert.
4a. **Mindestfassungen** (Kritik A-8): glibc ≥ 2.34 und libwayland ≥ 1.20 (`wl_proxy_marshal_flags`); `bauen.sh`
   bricht ab, wenn das gebaute Programm eine neuere glibc verlangt. **Kein Rechnername** im rpm: `rpm.buildhost:
   localhost` (Kritik A-1, sonst setzt nfpm den Namen des Bau-Rechners). Jeder Lauf baut in einem frischen
   Verzeichnis (Kritik A-3).
5. **AUR:** `packaging/aur/PKGBUILD` baut aus dem Quell-Tarball eines Tags (Paket `schnapp`, Arch-Richtlinien für
   Go: `-trimpath`, `-buildmode=pie`, `-mod=readonly`, `-modcacherw`). Hochladen ins AUR braucht Andis Konto und
   geschieht durch ihn; ein Binärpaket `schnapp-bin` folgt erst mit einem Release-Weg (#306).
6. **Prüfung:** `packaging/pruefen.sh` installiert jedes Paket in einem frischen Container (debian:stable,
   ubuntu:latest, fedora:latest, archlinux:latest) mit dem Paketwerkzeug der Distribution (zieht die
   Abhängigkeiten), prüft mit `ldd`, dass keine Bibliothek fehlt, startet `schnapp --version` und
   `schnapp-ocr --version` und vergleicht die Ausgabe mit der Version aus `version.sh`; im rpm prüft es
   `BUILDHOST = localhost`. openSUSE ist ungeprüft (weiche Abhängigkeiten tragen Fedora-Namen). Die echte Aufnahme prüft Andi (Echtprobe).
7. **Veröffentlichen** (Release-Seite, COPR, OBS, eine eigene apt-Quelle) gehört zu Karte #306; bis dahin entstehen
   die Pakete lokal unter `tmp/pakete/`.

## Folgen
- Eine Stelle für Dateien und Abhängigkeiten; neue Dateien im Paket in `packaging/nfpm.yaml` ergänzen.
- nfpm wird beim Bau aus dem Netz geholt (einmal je Fassung in den Modul-Zwischenspeicher).
- Fedora-Richtlinien (Bau aus Quellen in COPR) verlangen später eine eigene `.spec`; nfpm-RPMs sind Binärpakete
  für eine eigene Quelle. Das entscheidet #306.

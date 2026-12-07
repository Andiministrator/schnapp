# ADR-0072: AppImage für Distributionen ohne Paket

## Status
Akzeptiert (Claude Opus 5.5, 06.12.2026, Karte #466 in Sprint 16; „arbeite selbstständig und ziehe selbstständig
karten“, Andi 06.12.2026). Ergänzt ADR-0070 (Nix-Flake) und ADR-0071 (deb, rpm, Arch).

## Kontext
Für Distributionen ohne eigenes Paket (und Linux auf Chromebooks) soll es eine einzelne ausführbare Datei geben. Ein
AppImage (Typ 2) ist eine kleine Laufzeit (ELF), direkt gefolgt von einem SquashFS mit dem Programm; beim Start hängt
die Laufzeit das SquashFS per FUSE ein und ruft `AppRun` auf. Schnapp braucht zur Laufzeit nur libwayland-client,
-cursor, -egl, libEGL und libxkbcommon. Diese Bibliotheken gehören zu jedem Wayland-Desktop, libEGL muss ohnehin vom
System kommen (Grafiktreiber).

## Entscheidung
1. **Inhalt:** `schnapp`, `schnapp-ocr`, Desktop-Datei (`Exec="schnapp"`), Symbol und Lizenztexte; `AppRun` ist ein
   Verweis auf `usr/bin/schnapp`, damit `schnapp-ocr` neben dem laufenden Programm gefunden wird. Gebündelt wird
   **keine** Bibliothek: alle fünf kommen vom System (sonst passte gebündeltes libEGL nicht zum Treiber).
2. **Bau in `ubuntu:22.04`**, fest per Digest (glibc 2.35; gemessen höchste verlangte Fassung GLIBC_2.34), mit dem
   offiziellen Go (Fassung und SHA-256 von go.dev fest im Skript), damit das AppImage auch auf älteren Systemen läuft.
   Jeder Lauf legt das AppDir frisch an; Dateien, die der Container anlegt, gehören auch nach einem Fehlschlag wieder
   dem Aufrufer (Falle EXIT, Kritik A-2/A-3).
3. **Ohne appimagetool:** `mksquashfs` aus dem Ubuntu-Paket (`-root-owned -noappend -comp zstd -mkfs-time 0
   -all-time 0`, ohne Bauzeit), `.DirIcon` als Verweis auf das Symbol, davor die type2-Laufzeit `20251108` (github.com/AppImage/type2-runtime, SHA-256 beim ersten Laden
   festgehalten; das Projekt veröffentlicht nur eine Signatur, keine Prüfsumme — die Signatur war ungeprüft, Kritik A-9;
   seit 06.12.2026 prüft sie der Runner, ADR-0074 Punkt 5, F-1589 behoben). Die geladene Laufzeit wird beim Bau nicht ausgeführt. Ohne Aktualisierungsangabe und ohne Signatur des AppImage.
4. **Prüfung** (`packaging/appimage/pruefen.sh`): Anfang gleich der Laufzeit, dahinter ein SquashFS; in ubuntu:22.04,
   debian:stable, fedora:latest und archlinux:latest auspacken (`unsquashfs -o <Versatz>`), ldd, `--version` beider
   Programme (gleich der Version aus `version.sh`, seit ADR-0074 Nachtrag 1), `desktop-file-validate`, glibc ≤ 2.34 (bis
   07.12.2026: ≤ 2.35). Den Start über die Laufzeit (FUSE) und die Aufnahme prüft Andi.
5. **Grenze unter Plasma 6.7 und älter:** Das AppImage läuft aus einem wechselnden Einhängepunkt
   (`/tmp/.mount_…/usr/bin/schnapp`); KWin bindet die Aufnahme-Berechtigung dort an den Programmpfad der installierten
   Desktop-Datei (`knowledge/topics/kwin-screenshot.md`). Unter Plasma ≥ 6.8 entfällt die Prüfung. Für ältere Plasma
   bleibt das Paket der Distribution oder `install.sh`; die Doku sagt es.
6. **Veröffentlichen** (Release-Seite, Aktualisierung per zsync) gehört zu Karte #306. **Nachtrag 06.12.2026:** geregelt
   in ADR-0074 (Entwurf der Release bei einem v-Tag, Signaturprüfung der Laufzeit im Runner); zsync bleibt offen.

## Folgen
- Ein AppImage für alle x86_64-Distributionen mit glibc ≥ 2.34 und Wayland-Desktop, rund 23 MB.
- Die Fassungen von Go und Laufzeit stehen im Skript; heben heißt Fassung und Prüfsumme ändern.
- Kein Weg über appimagetool: Neue Funktionen von dort (eingebettete Aktualisierungsangabe, Signatur) müssten nachgebaut
  werden, wenn #306 sie braucht.

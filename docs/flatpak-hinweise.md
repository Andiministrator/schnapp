# Flatpak: Bauprobe, Rechte, Hinweise für das Manifest

Stand 06.12.2026, Karte #463 (Sprint 16). **Das Flathub-Manifest schreibt Andi selbst** — Flathub verlangt, dass es
weder KI-erzeugt noch KI-unterstützt ist, und KI öffnet keine Einreichung
(`knowledge/topics/plattformen-und-ki-regeln.md`). Dieses Dokument nennt nur, was Schnapp im Sandkasten braucht und
was eine Bauprobe ergeben hat. Ein Probe-Manifest gibt es nur außerhalb des Repos (`tmp/`).

## Bauprobe (06.12.2026)

Im Container `fedora:latest` (privilegiert, flatpak 1.18.6, flatpak-builder 1.4.12) mit
`org.freedesktop.Platform//26.08`, `org.freedesktop.Sdk//26.08` und `org.freedesktop.Sdk.Extension.golang//26.08`:
Bau, Installation und `schnapp --version`/`schnapp-ocr --version` im Sandkasten gingen; `ldd` fand jede Bibliothek
(Wayland, EGL, xkbcommon kommen aus der Freedesktop-Laufzeit; die KDE-Laufzeit ist nicht nötig). Gebaut wie
`install.sh`: `go build -tags novulkan,nox11 -trimpath`, `schnapp-ocr` aus `ocr/` mit `CGO_ENABLED=0`.

## Rechte (so eng wie möglich)

| Recht | Wofür |
|---|---|
| `--socket=wayland` | Fenster und Overlay; kein X11 (ADR-0007) |
| `--device=dri` | EGL (Gio zeichnet mit OpenGL ES) |
| `--talk-name=org.kde.KWin` | Aufnahme (`org.kde.KWin.ScreenShot2/3`) und Farbwähler (`org.kde.kwin.ColorPicker`) |
| `--talk-name=org.freedesktop.Notifications` | Meldungen (`internal/notify`, Countdown bei Fensteraufnahmen) |
| `--talk-name=org.freedesktop.FileManager1` | „Im Dateimanager zeigen“ (`ShowItems`) |
| `--filesystem=xdg-pictures/schnapp:create` | Bibliothek `<Bilderordner>/schnapp/` (ADR-0016) |

Ohne eigenes Recht über Portale: Öffnen/Speichern/Export (FileChooser, Documents), Drucken (Print). Kein Netz, kein
Zugriff auf das ganze Home.

## Was im Sandkasten anders ist (vor einer Einreichung klären)

1. **Aufnahme-Berechtigung unter Plasma ≤ 6.7:** KWin vergleicht den Programmpfad mit `Exec=` einer installierten
   Desktop-Datei; die exportierte Flatpak-Datei startet `flatpak run …`. Unter Plasma ≤ 6.7 wird die Aufnahme deshalb
   verweigert, ab 6.8 prüft KWin nicht mehr (`knowledge/topics/kwin-screenshot.md`).
2. **Export unter dem Dokumenten-Portal (F-196, Karte #134):** Seit 06.12.2026 hängt der Export an einen Pfad unter
   dem Dokumenten-Portal keine Endung an (ADR-0025 Nachtrag 9), `current_name` trägt die Endung des vorgewählten
   Filters. Ob das Schreiben (Zwischendatei und Umbenennen, sonst Rückfall nach Nachtrag 3/4) auf dem FUSE des
   Portals geht, zeigt nur die Echtprobe mit einem Flatpak-Bündel. **Echtprobe 07.12.2026 (KDE):** Export und Ersetzen
   über das Portal gehen; der KDE-Dialog hängt die Endung des Filters immer selbst an, der Fall ohne Endung kommt dort
   nicht vor (unter GNOME ansehen).
3. **Bilderordner:** `internal/library` liest `XDG_PICTURES_DIR` aus `$XDG_CONFIG_HOME/user-dirs.dirs`; im Sandkasten
   zeigt `XDG_CONFIG_HOME` nach `~/.var/app/<ID>/config`. Ob Flatpak die `user-dirs.dirs` des Wirts dort bereitstellt,
   blieb in der Probe offen — sonst landet die Bibliothek unter `~/Pictures` statt `~/Bilder`. In der Echtprobe ansehen.
4. **Einstellungen** liegen unter `~/.var/app/<ID>/config/schnapp/`, getrennt von einer nativen Installation.
5. **Texterkennung:** tesseract ist nicht in der Laufzeit; Schnapp nimmt dann `schnapp-ocr` (mitgebaut, langsamer).
6. **Auslösegeräusch:** `canberra-gtk-play`, `pw-play` und `paplay` fehlen im Sandkasten; ohne zusätzliches Modul
   bleibt Schnapp still (ADR-0066).
7. **Go-Module ohne Netz:** Flathub baut ohne Netz. Die Module beider Go-Module (Wurzel samt `third_party/gio`, `ocr/`)
   müssen als Quellen ins Manifest (vendort oder als einzelne Quellen erzeugt); die Bauprobe durfte ins Netz.
8. **App-ID:** ADR-0013 schlägt `io.github.andiministrator.Schnapp` vor (GitHub-Konto als Präfix). Desktop-Datei und
   Symbol tragen im Paket die App-ID als Namen (`Icon=<App-ID>`).
9. **AppStream:** Flathub verlangt eine Metainfo-Datei (`<App-ID>.metainfo.xml`) mit Beschreibung, Screenshots und
   Versionen; es gibt sie noch nicht.
10. **Offenlegung:** Code, Doku und Paketierung sind überwiegend KI-geschrieben; das gehört in die Einreichung.

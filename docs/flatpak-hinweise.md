# Flatpak: Bauprobe, Rechte, Hinweise für das Manifest

**Stand 13.12.2026: Flathub verworfen, eigenes Repo (ADR-0082, Karte #596).** Das Manifest liegt jetzt im Repo
(`packaging/flatpak/`), geschrieben von Claude; gebaut wird je Tag im Workflow `release`, das Repo entsteht beim
Veröffentlichen im Workflow `flatpak-repo` auf GitHub Pages (Einrichtung in `docs/betrieb.md`). Lokal:
`packaging/flatpak/flatpak.sh lokal` (Ergebnis unter `tmp/flatpak/lauf.XXXXXX/aus/`). Die Abschnitte unten über
Rechte und Sandkasten gelten weiter; was dort über Andis Flathub-Manifest (`flathub/`, am 13.12. gelöscht) und die
Einreichung steht, ist Geschichte.

Frühere Fassung (10.12.2026, Karte #514; erste Fassung 06.12.2026, Karte #463): Das Flathub-Manifest schrieb Andi
selbst, weil Flathub KI-Hilfe am Manifest verbietet (`knowledge/topics/plattformen-und-ki-regeln.md`).

## Bauprobe (06.12.2026)

Im Container `fedora:latest` (privilegiert, flatpak 1.18.6, flatpak-builder 1.4.12) mit
`org.freedesktop.Platform//26.08`, `org.freedesktop.Sdk//26.08` und `org.freedesktop.Sdk.Extension.golang//26.08`:
Bau, Installation und `schnapp --version`/`schnapp-ocr --version` im Sandkasten gingen; `ldd` fand jede Bibliothek
(Wayland, EGL, xkbcommon kommen aus der Freedesktop-Laufzeit; die KDE-Laufzeit ist nicht nötig). Gebaut wie
`install.sh`: `go build -tags novulkan,nox11 -trimpath`, `schnapp-ocr` aus `ocr/` mit `CGO_ENABLED=0`.

## Echtprobe (10.12.2026, Plasma mit KWin 6.8.4, flatpak 1.18.6)

Bündel aus dem Manifest des Maintainers (lokaler Bau mit Netz, Quelle der Stand von `main`): `--version` beider
Programme, Desktop-Datei gültig (`desktop-file-validate`), Symbol unter der App-ID. Im Flatpak: `--region` mit
Overlay und Aufnahme geht (KWin ab 6.8 prüft den Programmpfad nicht, siehe Punkt 1 unten); die Aufnahme liegt im
Bilderordner des Wirts (`~/Bilder/schnapp/…`, nicht `~/Pictures`), Punkt 3 unten ist damit beantwortet; der Editor
öffnet, der Export über das Dateiportal geht.

## Rechte (so eng wie möglich)

| Recht | Wofür |
|---|---|
| `--socket=wayland` | Fenster und Overlay; kein X11 (ADR-0007) |
| `--device=dri` | EGL (Gio zeichnet mit OpenGL ES) |
| `--talk-name=org.kde.KWin` | Aufnahmeschicht `kwin`: Aufnahme (`org.kde.KWin.ScreenShot2/3`) und Farbwähler (`org.kde.kwin.ColorPicker`) |
| `--talk-name=org.freedesktop.Notifications` | Meldungen (`internal/notify`, Countdown bei Fensteraufnahmen) |
| `--talk-name=org.freedesktop.FileManager1` | „Im Dateimanager zeigen“ (`ShowItems`) |
| `--filesystem=xdg-pictures/schnapp:create` | Bibliothek `<Bilderordner>/schnapp/` (ADR-0016) |

Ohne eigenes Recht über Portale: Öffnen/Speichern/Export (FileChooser, Documents), Drucken (Print) und die
Aufnahmeschicht `portal` (`org.freedesktop.portal.Screenshot`, ADR-0079; `org.freedesktop.portal.Desktop` ist im
Sandkasten immer erreichbar). Kein Netz, kein Zugriff auf das ganze Home.

**Eigener Ablageordner (`[library] folder`, F-1750, F-1768):** Im Flatpak (`FLATPAK_ID` oder `/.flatpak-info`) nimmt
Schnapp einen eingestellten Ordner nur, wenn er unter einer beschreibbaren Freigabe aus `[Context] filesystems` in
`/.flatpak-info` liegt (`host`, `home`, `~/…`, absolute Pfade, `xdg-<Benutzerordner>[/…]`; es gilt der genaueste Eintrag über
dem Ordner, `:ro` oder `!…` dort sperren auch unter `home`; `:reset` zählt nicht; `host` ohne `/tmp`, `/var`, `/run`
(außer `/run/media`), `/root` und die Systemordner, gibt aber `/home`, `/media`, `/mnt`, `/opt`, `/srv` auch als Verweise unter `/var` frei (Fedora Atomic); `home/…` wie `~/…`; eine Freigabe ohne `:create` zählt nur, wenn ihr Ordner vorhanden ist; ein Verweis muss geschrieben gegen die
geschriebenen und aufgelöst gegen die aufgelösten Freigaben passen);
darunter darf er noch fehlen. Etwa `flatpak override --user --filesystem=~/Dokumente io.github.andiministrator.Schnapp`.
Sonst lehnen Aufnahme, Tafel und MCP-Server ihn mit Grund ab. Dass ein Ordner in der Sandbox vorhanden ist, sagt nichts:
Auch der Bilderordner als Elternordner von `xdg-pictures/schnapp` ist da, aber flüchtig (ADR-0016 Nachtrag 16 Punkt 9).
Gemessen am 12.12. im Flatpak-Bau: `flatpak override` erscheint in `/.flatpak-info`, dort steht die aufgelöste Liste
(`!…` und `:reset` erscheinen nicht, `:ro` und `:create` wörtlich; ADR-0016 Nachtrag 17 Punkt 6).

## Aufnahmeschichten im Sandkasten (ADR-0078 bis ADR-0080)

- **kwin:** wie nativ, mit dem Recht `--talk-name=org.kde.KWin`; Einschränkung unter Plasma ≤ 6.7 siehe unten, Punkt 1.
- **wlroots (ADR-0080):** Flatpak gibt dem Programm seit 1.15.6 einen eigenen Wayland-Socket mit Sicherheitskontext
  (`wp_security_context_v1`, flatpak `NEWS`). sway blendet für solche Programme die Bildschirmkopie
  (`zwlr_screencopy_manager_v1`, `ext_image_copy_capture_manager_v1`) und `zwlr_layer_shell_v1` aus (`is_privileged` in
  `sway/server.c`, gelesen am 10.12.2026). Im Flatpak erkennt Schnapp unter sway die Schicht `wlroots` also nicht und
  nimmt das Portal, wenn `xdg-desktop-portal-wlr` (oder ein anderes Screenshot-Portal) installiert ist; ohne
  layer-shell meldet die Erkennung `Ebenen` nicht. Andere wlroots-Compositoren (Labwc, Wayfire) und COSMIC sind dazu
  ungeprüft. Wer die Schicht `wlroots` will, braucht die native Installation.
- **portal (ADR-0079):** geht ohne eigenes Recht. Die Datei des Portals reicht xdg-desktop-portal einem Programm im
  Sandkasten über das Dokumenten-Portal weiter (Pfad unter `/run/user/<uid>/doc/`). Ob das Angebot „Kopie löschen“
  (E-30, ADR-0079 Punkt 6) dort die Datei im Bilderordner löschen darf oder still scheitert, zeigt nur die Echtprobe.

## Was im Sandkasten anders ist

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
   blieb in der Bauprobe offen. **Echtprobe 10.12.2026:** Die Bibliothek landet richtig unter `~/Bilder/schnapp/`.
4. **Einstellungen** liegen unter `~/.var/app/<ID>/config/schnapp/`, getrennt von einer nativen Installation.
5. **Texterkennung:** tesseract ist nicht in der Laufzeit; Schnapp nimmt dann `schnapp-ocr` (mitgebaut, langsamer).
6. **Auslösegeräusch:** `canberra-gtk-play`, `pw-play` und `paplay` fehlen im Sandkasten; ohne zusätzliches Modul
   bleibt Schnapp still (ADR-0066).
7. **Go-Module ohne Netz:** Der Flatpak-Bau läuft ohne Netz (heute `packaging/flatpak/`, ADR-0082). Seit Karte #551 hängt der Release-Workflow je Tag das Archiv
   `schnapp-X.Y.Z-vendor.tar.gz` an (`packaging/vendor-archiv.sh`: `vendor/` und `ocr/vendor/`, reproduzierbar). Das
   Manifest kann es als zweite `archive`-Quelle mit `sha256` neben dem Tarball des Tags nehmen; gebaut wird dann mit
   `-mod=vendor` (Muster: `packaging/obs/PKGBUILD`, `packaging/copr/schnapp.spec`). `third_party/gio` liegt im Quellbaum.
8. **Desktop-Datei ohne Umschreiben im Manifest:** `data/schnapp.desktop` ist die Vorlage mit `Exec="schnapp"`,
   fertig zum Installieren (Test `TestDesktopDateiWieVorlage`). Umbenennen auf die App-ID (Datei und `Icon=`) kann
   flatpak-builder selbst (Angaben `rename-desktop-file`, `rename-icon` in der Referenz).
9. **App-ID:** ADR-0013 schlägt `io.github.andiministrator.Schnapp` vor (GitHub-Konto als Präfix). Desktop-Datei und
   Symbol tragen im Paket die App-ID als Namen (`Icon=<App-ID>`).
10. **AppStream:** Software-Zentren brauchen eine Metainfo-Datei (`<App-ID>.metainfo.xml`) mit Beschreibung, Screenshots und
   Versionen: `data/io.github.andiministrator.Schnapp.metainfo.xml` (Inhalt von Andi, Release-Einträge von Claude).
11. **Offenlegung:** Code, Doku und Paketierung sind überwiegend KI-geschrieben; die README sagt es.
12. **Zwischenablage unter KDE (F-1826, gemessen 14.12.2026):** Im Flatpak aus dem eigenen Repo (v0.14.1, Plasma)
   bleibt ein mit Strg+C kopiertes Bild nach dem Schließen des Editors erhalten und lässt sich in einem anderen
   Programm einfügen. Über welches Protokoll der Halter das schafft, ist nicht gemessen (keine `SCHNAPP_DEBUG`-Zeile);
   die gelesene KWin-Quelle (`restrictedInterfaces`) ließe etwas anderes erwarten. Ebenso ungemessen: ein Bild aus einem
   anderen Programm im Flatpak-Editor einfügen (Karte #600, F-1850).
13. **MCP mit `confirm` (F-1823, nicht gemessen):** Die Prozessbindung scheitert im Flatpak (ADR-0030 Nachtrag 5,
   Grenze); mit `confirm` nimmt `schnapp mcp` dort nicht auf. Vorher greift F-1846 (gemessen 14.12.2026): `schnapp mcp`
   liest die Einwilligung aus `~/.config/schnapp/settings.ini` im echten Heimverzeichnis, und dieser Ordner ist im
   Sandkasten nicht freigegeben. Jede Aufnahme endet mit „Capturing is not allowed“, auch wenn die Datei `capture = yes`
   trägt; die Meldung nennt die Datei, ohne zu sagen, dass das Flatpak sie nicht sieht.
14. **Fensterkennung:** `xdg_toplevel.app_id` ist im Flatpak die App-ID aus `/.flatpak-info` (nicht `FLATPAK_ID` aus der
   Umgebung), ebenso Symbol und `desktop-entry` der Hinweise (ADR-0017 Nachträge 11 und 12, F-1825, F-1832, F-1835). Gemessen
   14.12.2026 (Plasma, v0.14.1): Taskleiste und Hinweise zeigen das Schnapp-Symbol, Anheften startet Schnapp, die
   Benachrichtigungseinstellungen führen Schnapp mit Symbol.

**Prüfbau wie bei Flathub (12.12.2026, Andis Manifest an v0.13.0):** Bauen mit
`flatpak run --filesystem="$PWD" --command=flathub-build org.flatpak.Builder --install <Manifest>` (setzt
`--mirror-screenshots-url` und `--compose-url-policy=full`, legt `repo/` an), dann
`flatpak run --filesystem="$PWD" --command=flatpak-builder-lint org.flatpak.Builder manifest <Manifest>` und `… repo repo`.
`--filesystem="$PWD"` braucht es, weil der Linter selbst als Flatpak den Projektordner nicht sieht. Stammt der
Zwischenspeicher `.flatpak-builder` aus einem Bau ohne diese Optionen, überspringt `flathub-build` das Spiegeln der
Screenshots („Media directory does not exist“), und der Linter meldet `appstream-screenshots-not-mirrored-in-ostree`
und `appstream-external-screenshot-url` (beide ohne Ausnahme). Abhilfe: `.flatpak-builder`, `builddir`, `repo` leeren
und neu bauen. Ergebnis danach: nur die Warnung `finish-args-only-wayland`; Warnungen blockieren nicht und brauchen keine
Ausnahme (Linter-Doku). Schnapp ist absichtlich nur Wayland (ADR-0007, Gio mit `nox11`), also kein `fallback-x11`.
**13.12.2026, Andis Manifest an v0.14.0** (Tag-Archiv und Vendor-Archiv, Summe des Vendor-Archivs wie bei v0.13.0, weil
die Go-Module gleich blieben): `flathub-build` grün ohne Leeren des Zwischenspeichers, Screenshots gespiegelt, Linter
über Manifest und Repo wieder nur `finish-args-only-wayland`; `schnapp --version` und `schnapp-ocr --version` melden
0.14.0. Nicht geprüft: Bau für aarch64, den Flathub ohne `flathub.json` (`only-arches`) mitbaut.

**Papierkorb im Flatpak (F-1786, F-1797):** Freigaben sind eigene Einhängungen, Umbenennen in den Papierkorb scheitert
dort mit EXDEV. Der Papierkorb an der Wurzel eines Datenträgers (ADR-0016 Nachtrag 16 Punkt 6) ist im Flatpak
abgeschaltet, er läge in der Freigabe, wo ihn kein Papierkorb des Desktops zeigt. Seit ADR-0016 Nachtrag 17 wirft
Schnapp im Flatpak immer über das Portal `org.freedesktop.portal.Trash` weg (`TrashFile` mit einem zum Schreiben
offenen Deskriptor; xdg-desktop-portal legt die Datei selbst in den Papierkorb des Desktops, ohne Backend). Fehlt das
Portal oder lehnt es ab, bleibt die Aufnahme liegen, und Schnapp sagt es; das tägliche Aufräumen fragt es dann im
selben Lauf nicht weiter. Eine schreibgeschützte Aufnahme (0444, Freigabe mit `:ro`) bleibt ebenso liegen, weil das
Portal einen beschreibbaren Deskriptor verlangt (`ErrPapierkorbSchreibschutz`, Kritik 12.12. K-4). Meldet das Portal
Erfolg, prüft Schnapp, dass die Datei weg ist. Kein eigenes Recht im Manifest nötig. Das
Portal lehnt jede Datei ab, solange `~/.local/share/Trash` nicht 0700 hat (gemessen 12.12., ADR-0016 Nachtrag 17
Punkt 6). Nicht gemessen: ob `host` auf Fedora Atomic `/var/home` freigibt (zurückgestellt, Andi 12.12.2026; blockiert die
Einreichung nicht, die Voreinstellung `xdg-pictures/schnapp` gilt immer, die Logik prüfen Tests, F-1788).

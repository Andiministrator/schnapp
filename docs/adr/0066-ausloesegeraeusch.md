# ADR-0066: Auslösegeräusch bei der Aufnahme

## Status
Akzeptiert (Claude Opus 5.5, 05.12.2026, Karte #458 in Sprint 15; Wunsch und Voreinstellung „an“ von Andi am
05.12.2026; „arbeite selbstständig und ziehe auch selbstständig karten usw.“). Ergänzt ADR-0018 (Einstellungen) und
ADR-0011 (Fremdpakete).

## Kontext
Andi möchte bei jeder Aufnahme ein Kamera-Geräusch hören, abschaltbar. Schnapp hat keine Audio-Ausgabe; ein Weg mit
cgo (libcanberra, libpulse) erschwert Flatpak und Kreuzbau (CLAUDE.md), ein reiner Go-Weg bräuchte einen
PulseAudio/PipeWire-Client und einen Vorbis-Dekoder als Fremdpakete. Linux-Desktops bringen das Nötige schon mit:

- Die freedesktop-Klangbenennung kennt das Ereignis **`camera-shutter`**; das Klangthema `freedesktop` liefert es als
  `stereo/camera-shutter.oga` (Paket sound-theme-freedesktop, unter KDE und GNOME üblich installiert).
- **`canberra-gtk-play -i camera-shutter`** spielt ein Ereignis aus dem eingestellten Klangthema und beachtet, ob
  Ereignisklänge abgeschaltet sind.
- **`pw-play DATEI`** (PipeWire) bzw. **`paplay DATEI`** (PulseAudio, auch pipewire-pulse) spielen eine Datei.
- Ein Hinweis mit `sound-name` über `org.freedesktop.Notifications` zeigte zugleich eine Blase; das will niemand bei
  jeder Aufnahme.

## Entscheidung
1. **Einstellung** `[capture] sound = yes|no`, Voreinstellung **yes**, Zeile „Shutter sound“ im Reiter Capture der
   Einstellungstafel. Gilt für Aufnahmen in die Bibliothek (Overlay, Bildschirm, Fenster, Wiederholen, auch „New
   capture“ aus dem Editor); nicht für `--output` (Skripte), nicht für MCP-Aufnahmen von Agenten.
2. **Zeitpunkt:** sobald das Bild aufgenommen und der Bereich gewählt ist, vor dem Ablegen (`anschluesse.speichere`).
3. **Abspielen ohne cgo und ohne Fremdpaket** über ein vorhandenes Programm (`internal/sound`), in dieser Reihenfolge:
   `canberra-gtk-play -i camera-shutter -d Schnapp`; sonst die Datei `camera-shutter.{oga,ogg,wav}` aus `sounds/<thema>/stereo/`
   in den XDG-Datenordnern (Themen `freedesktop`, dann jedes andere gefundene) mit `pw-play`, sonst `paplay`. Gestartet
   wird abgelöst (eigene Sitzung, ohne Ein- und Ausgaben, kein Warten): Schnapp endet nicht später, und das Geräusch
   läuft zu Ende, auch wenn `schnapp --no-editor` sofort endet. Fehlt alles, bleibt es still; mit `SCHNAPP_DEBUG` steht
   der Grund im Protokoll. Kein Wächter, kein Beenden des Kindes: Die Programme enden nach dem kurzen Geräusch selbst.
4. **Flatpak (später, Sprint 16):** in der Sandbox fehlen die Programme meist; dann still, bis ein Portal- oder
   Pulse-Weg entschieden ist.

## Folgen
- Kein neues Fremdpaket, keine neue Bibliothek; abhängig von installierten Desktop-Programmen.
- Im Probe-Build ist das Geräusch abgeschaltet (`cmd/schnapp/klang_probe.go`): Der virtuelle KWin läuft in der
  echten Sitzung, ein Geräusch käme aus deren Lautsprechern.
- Im virtuellen KWin gibt es ohnehin keinen eigenen Ton: Der Weg ist per Test (Naht `sound.starte`) geprüft, das Hören bleibt der
  Echtprobe bei Andi.
- Umsetzung: `internal/sound`, `internal/settings` (`Klang`), `cmd/schnapp` (`Auftrag.Klang`, `anschluesse.klang`),
  Tafelzeile in `internal/ui/einstellungen_logik.go`, docs/settings.md.

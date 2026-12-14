# Flatpak-Sandbox: Freigaben und Papierkorb

Stand: 2026-12-12. Quellen: flatpak-metadata(5) (lokal als Manpage gelesen), freedesktop Trash Specification 1.0
(aus dem Gedächtnis, nicht neu abgerufen). Code: `internal/library/sandkasten.go`, `internal/library/papierkorb_datentraeger.go`.
Entscheidung: ADR-0016 Nachtrag 16 Punkte 8 bis 12.

## Freigaben (`[Context] filesystems` in `/.flatpak-info`)

- Einträge mit `;` getrennt: `host`, `host-os`, `host-etc`, `home`, `~/…` (auch `home/…` seit 1.10), absolute Pfade,
  `xdg-<Benutzerordner>[/…]` (nach `user-dirs.dirs`), `xdg-config`, `xdg-data`, `xdg-cache`, `xdg-run/…`.
- Modus hinter `:`: `ro`, `rw` (Voreinstellung), `create` (legt den Ordner auf dem Rechner an). Ohne `create` bindet
  Flatpak nur ein, was es schon gibt.
- `!` verneint; `!host:reset` setzt Geerbtes zurück (Bedeutung in `/.flatpak-info` nicht gemessen).
- Es gilt der genaueste Eintrag über einem Pfad: `home;~/Pictures:ro` macht `~/Pictures/x` nur lesbar.
- `host` teilt nicht alles: ausgenommen `/app`, `/bin`, `/boot`, `/efi`, `/etc`, `/lib*`, `/proc`, `/root`, `/run`
  (außer `/run/media`), `/sbin`, `/tmp`, `/usr`, `/var`; ausdrücklich geteilt `/home`, `/media`, `/opt`, `/run/media`,
  `/srv`. Auf Fedora Atomic liegen `/home` und `/mnt` als Verweise unter `/var`.
- In der Sandbox sind auch Elternordner einer Freigabe vorhanden (tmpfs): „Ordner existiert“ heißt nicht „freigegeben“.
  Was dort angelegt wird, ist mit der Sandbox weg.

## Papierkorb an der Wurzel eines Datenträgers (freedesktop)

- Liegt eine Datei nicht auf dem Dateisystem des Heims: `$topdir/.Trash/$uid`, wenn `$topdir/.Trash` ein echter Ordner
  mit Sticky-Bit ist (Schnapp verlangt zusätzlich: Besitzer root oder der Benutzer), sonst `$topdir/.Trash-$uid` (0700).
- `Path` in der `.trashinfo` steht relativ zu `$topdir`.
- In einem Sticky-Ordner darf auch sein Besitzer fremde Einträge umbenennen.
- Ist die Ablage selbst `$topdir`, liegt der Papierkorb in ihr; Durchläufe müssen ihn übergehen.
- Im Flatpak sind Freigaben eigene Einhängungen (`rename` scheitert mit EXDEV); der Weg dort ist das Portal
  `org.freedesktop.portal.Trash` (F-1797, ADR-0016 Nachtrag 17).

## Papierkorb-Portal (xdg-desktop-portal, `desktop-portal/trash.c`, gelesen 12.12.2026)

- `TrashFile(h fd) → u`, Version 1. Ergebnis 1 heißt verschoben, 0 gescheitert, andere Werte „may be returned in the
  future“: nur 1 als Erfolg werten.
- Das Portal setzt es selbst um, ohne Backend des Desktops. Es sucht den Pfad des Deskriptors auf dem Rechner, öffnet
  ihn dort neu und vergleicht Inode und Gerät per statx (sonst „Cannot determine path on the host“), dann freedesktop:
  Papierkorb des Heims oder `$topdir/.Trash/$uid` bzw. `.Trash-$uid`.
- Der Deskriptor muss **zum Schreiben** offen sein („File descriptor is not opened for writing“); die Doku sagt:
  „allowed to trash a file if they can open it in r/w mode“. Schnapp öffnet `O_RDWR|O_NOFOLLOW`. Eine schreibgeschützte
  Datei (0444, Freigabe mit `:ro`) ist damit im Flatpak nicht wegzuwerfen; Schnapp meldet das eigens (Kritik 12.12. K-4).
  Ein gemeldeter Erfolg wird mit `Lstat` nachgeprüft (K-3).
- Zugang über die Berechtigung (Entitlement) `org.freedesktop.portal.Trash`; ein eigenes `finish-args` braucht es nicht.

- Das Portal verlangt `~/.local/share/Trash` mit den Rechten 0700. Sonst lehnt es jede Datei ab (Ergebnis 0, im
  Protokoll „Directory already exists with bad permissions“), auch für Programme außerhalb des Flatpaks. Gemessen am
  12.12. an einem Papierkorb mit 0755.

## Gemessen (Echtprobe 12.12.2026, flatpak 1.16/xdg-desktop-portal 1.22.1, Karte #514)

- `flatpak override --user --filesystem=…` erscheint unter `[Context] filesystems` in `/.flatpak-info`, hinter den
  Freigaben des Manifests. `:ro` und `:create` stehen dort wörtlich; `:create` legt den Ordner auf dem Rechner an.
- `/.flatpak-info` trägt die **aufgelöste** Liste: `!xdg-pictures/schnapp` (Verneinung der Manifest-Freigabe) ergibt
  `filesystems=` (leer); `--filesystem=home --nofilesystem=host:reset` ergibt nur `home` (das Geerbte fällt weg);
  eine Verneinung ohne genau passenden Eintrag (`!home/Bilder` unter `home`) fällt ersatzlos weg. `!…` und `:reset`
  erscheinen dort also nicht; `sandkasten.go` behandelt sie trotzdem vorsichtig, das schadet nicht.
- Papierkorb-Portal aus dem Flatpak: `TrashFile` mit `O_RDWR`-Deskriptor auf eine freigegebene Datei → Ergebnis 1,
  Datei samt `.trashinfo` im Papierkorb des Rechners (gemessen mit eigenem Portal auf eigenem Bus und eigenem
  `XDG_DATA_HOME`, weil der Papierkorb des Testrechners 0755 hat).
- Nicht gemessen: `host` auf Fedora Atomic (`/var/home`). Die GNOME-VM ist ein normales Fedora (Cloud-Abbild), kein
  Atomic; zurückgestellt (Andi 12.12.), eine Messung bräuchte eine Silverblue-VM.

## Gemessen (Echtprobe 14.12.2026, Flatpak v0.14.1 aus dem eigenen Repo, Plasma, Karte #600)

- Zwischenablage: ein mit Strg+C kopiertes Bild bleibt nach dem Schließen des Editors und lässt sich in einem anderen
  Programm einfügen. Über welches Protokoll, ist nicht gemessen; die KWin-Quelle (`restrictedInterfaces`) ließe anderes
  erwarten (F-1826 widerlegt, F-1850). Einfügen eines Bilds in den Flatpak-Editor: nicht gemessen.
- Taskleiste und Hinweise zeigen das Schnapp-Symbol, Anheften startet Schnapp; die Kennung kommt aus `/.flatpak-info`
  (`internal/appid`, ADR-0017 Nachtrag 12).
- `schnapp mcp` im Flatpak (`flatpak run --command=schnapp io.github.andiministrator.Schnapp mcp`): `capture_screen` endet
  mit „Capturing is not allowed“, weil `~/.config/schnapp/settings.ini` im Sandkasten fehlt (F-1846, Weg: nur lesend
  freigeben, Karte #604).
- Repo-Abfrage ohne Andis Installation: `FLATPAK_USER_DIR=$PWD/tmp/flatpak/probe flatpak --user remote-add
  --if-not-exists probe https://andiministrator.github.io/schnapp/schnapp.flatpakrepo`, dann `flatpak --user remote-info
  probe io.github.andiministrator.Schnapp` („Built from <SHA>“).

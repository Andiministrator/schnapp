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
  „allowed to trash a file if they can open it in r/w mode“. Schnapp öffnet `O_RDWR|O_NOFOLLOW`.
- Zugang über die Berechtigung (Entitlement) `org.freedesktop.portal.Trash`; ein eigenes `finish-args` braucht es nicht.

## Noch zu messen (Echtprobe vor der Flathub-Einreichung, Karte #514)

`flatpak override` in `/.flatpak-info`, `:reset`, `:create` bei `xdg-pictures/schnapp`, `host` auf Fedora Atomic, EXDEV
beim Wegwerfen.

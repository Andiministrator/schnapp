# Aufnahme über das Desktop-Portal und über Wayland-Protokolle

Stand: 2026-12-10. Quellen in `../sources-visited.md` (10.12.2026). Entscheidungen: ADR-0078 (Nachträge 1 und 2),
ADR-0079 (Portal), ADR-0080 (wlroots-Protokolle), E-30.

## Desktop-Portal (`org.freedesktop.portal.Screenshot`)

- Doku Version 3: `Screenshot(parent_window, {handle_token, modal, interactive, target})`, Antwort über
  `Request::Response` mit `uri` (0 Erfolg, 1 abgebrochen, 2 anders beendet); `PickColor` liefert `(ddd)` in sRGB 0…1.
- **GNOME und KDE melden Version 2** (kein `target`).
- **GNOME:** `interactive=true` öffnet die Aufnahme-Oberfläche der Shell; nicht interaktiv ganzer Desktop mit Rückfrage
  „Share this screenshot with …?“, außer die Berechtigung `screenshot` steht im Permission Store. gnome-shell schreibt
  `Screenshot.png` (bei Gleichstand mit Zähler) in den Bilderordner, sonst ins Home.
- **KDE:** nicht interaktiv still über KWin `CaptureWorkspace`, interaktiv eigener Dialog; Datei
  `<Bilderordner>/Screenshot_JJJJMMTT_hhmmss.png`. Das Frontend fragt bei fehlender Berechtigung nach.
- Jede Aufnahme hinterlässt also eine Kopie im Bilderordner (E-30: Schnapp bietet das Löschen an, Karte #549).
- **Probe im virtuellen KWin:** `dbus-update-activation-environment --all`, `XDG_CURRENT_DESKTOP=KDE`, Berechtigung
  vorab setzen: `dbus-send --session --dest=org.freedesktop.impl.portal.PermissionStore
  /org/freedesktop/impl/portal/PermissionStore org.freedesktop.impl.portal.PermissionStore.SetPermission
  string:screenshot boolean:true string:screenshot string: array:string:yes`.
- **Echtprobe GNOME in einer Test-VM (11.12.2026, Karte #553):** Fedora 45 Cloud Base mit gnome-shell, gdm,
  gnome-session-wayland-session, xdg-desktop-portal(-gnome), Autologin per `/etc/gdm/custom.conf` (cloud-init, Seed als
  vvfat-Datenträger mit `file.label=cidata`, unter QEMU 11.1 gemessen). QEMU mit `-display none`, `virtio-vga`,
  `virtio-tablet-pci`/`virtio-keyboard-pci`; Bild per QMP `screendump` (`format: png`), Eingabe per `input-send-event`,
  Befehle über eine serielle Root-Konsole (getty-Autologin auf ttyS0), Dateien hinein über einen zweiten vvfat-Datenträger
  (liest den Ordner nur beim Start). Befund: GNOME 49/50 zeigt bei jeder Portal-Aufnahme seine Aufnahme-Oberfläche
  (Vorwahl „Selection“), legt eine Kopie unter `~/Pictures/Screenshots/Screenshot From …png` ab und meldet sie selbst
  („Screenshot Captured“); Schnapps Frage zur Kopie erscheint danach, Knöpfe erst aufgeklappt. Editor (Gio) läuft ohne
  GPU mit Mesa-Software. **Lokal gebaute Binaries laufen in fremden VMs womöglich nicht:** ein Bau auf einer Distribution
  mit x86-64-v3-Paketen erbt die ISA-Marke aus crt und libgcc („CPU ISA level is lower than required“); für Proben das
  Fedora-RPM aus `packaging/copr/pruefen.sh` nehmen (`readelf -n` zeigt „x86 ISA needed“).

## Wayland-Protokolle (wlroots, Smithay)

- **ext-image-copy-capture-v1** mit **ext-image-capture-source-v1** (Ausgangsquelle): COSMIC, Hyprland, Labwc, Sway,
  river u. a.; nicht niri, Wayfire, KWin, Mutter. Ablauf: Quelle, Sitzung (`paint_cursors`), `buffer_size`/`shm_format`
  bis `done`, Frame, `attach_buffer`, `damage_buffer`, `capture`, dann `transform` + `ready` oder `failed`.
- **wlr-screencopy-unstable-v1** (als veraltet markiert): Sway, Hyprland, Labwc, niri, Wayfire, river; nicht COSMIC.
  `capture_output(overlay_cursor)`, `buffer`, ab v3 `buffer_done`, `copy`, `flags` (`y_invert`), `ready`/`failed`.
- **wlr-layer-shell** haben alle außer Mutter und Weston: eigenes Overlay und Countdown gehen dort.
- Die XML-Dateien bei freedesktop.org lagen am 10.12. hinter einer Bot-Sperre; wayland.app erzeugt seine Seiten aus
  ihnen.
- Seit 10.12. abends allgemein: `KOMPOSITOR=labwc|niri|wayfire|cosmic scripts/sway-probe.sh
  scripts/drehbuecher/verschachtelt-550.sh` (wlroots-Compositoren mit `WLR_BACKENDS=wayland`). **Hyprland nie
  verschachtelt starten:** Es versucht zuerst DRM über logind, also die laufende Sitzung zu übernehmen (ADR-0080
  Nachtrag 4). Auf Rechnern mit Nix nur `nix shell --inputs-from . nixpkgs#…`, nichts installieren.
- Andere Compositoren verschachtelt im kopflosen sway (10.12.2026): cosmic-comp ohne `DISPLAY` starten, sonst versucht es X11 über sways Xwayland. Den neuen Socket am
  Zeitstempel erkennen, weil ein liegengebliebener `wayland-N` wiederverwendet wird. cosmic-comp läuft so im Backend
  winit (Monitor `WINIT-0`), mit ext und layer-shell, ohne wlr-screencopy (ADR-0080 Nachtrag 3).
- Probe: sway kopflos (`WLR_BACKENDS=headless WLR_RENDERER=pixman`), `scripts/sway-probe.sh` (eigener D-Bus, HOME und
  Laufzeitordner unter `tmp/probe/`; sway startet das innere Skript und endet mit `swaymsg exit`). In der sway-Konfig
  trennt `;` Befehle: `exec sh -c '…; swaymsg exit'`. `swaymsg create_output` legt einen zweiten Ausgang an,
  `output NAME transform 90|flipped` dreht. Ohne swaybg ist der Hintergrund schwarz: für Richtungsproben ein
  sichtbares Fenster öffnen (der Schnapp-Editor) und die Fotos ansehen. Der Probe-Build braucht
  `WAYLAND_DISPLAY=schnapp-probe` (Symlink im Laufzeitordner auf sways Socket) und `PROBE_INNEN=1`.
- **sway in der devShell** (für NixOS-Rechner): am 10.12. ergänzt, ließ den CI-Job `nix` scheitern (Protokoll ohne
  Anmeldung nicht lesbar) und ist wieder draußen; Karte #550. Bis dahin sway auf dem Rechner selbst installieren.
- **sway und Vollbild:** Ein vor dem Einblenden angefordertes Vollbild gilt erst nach dem ersten Puffer; die erste
  Konfiguration ist 0×0 und die Dekoration kommt davor. Gio brauchte dafür zwei Korrekturen (ADR-0080 Nachtrag 1
  Punkt 5).
- **Drehung:** Puffer kommen im Raum des Bildspeichers; Schnapp wendet die Umkehrung von `transform` an (ext: Ereignis
  des Frames; screencopy: `wl_output.geometry`, nach `y_invert`). In sway mit 90° und gespiegelt geprüft.

# ADR-0080: Aufnahme über Wayland-Protokolle (wlroots- und Smithay-Compositoren)

## Status
Akzeptiert (Claude Opus 5.5, 10.12.2026, Karte #461). Baut auf ADR-0007, ADR-0078 (Schicht `wlroots`) und ADR-0079
(Portal, gleiche Regeln für Monitorwahl) auf. Umgesetzt mit Karte #461 (Nachtrag 1, 80df93bd; Nachbesserungen nach der
Sitzungskritik in Nachtrag 2).

## Kontext
Labwc (Xfce und LXQt unter Wayland), Sway, Hyprland, niri, Wayfire, river, COSMIC und weitere bieten weder KWins
D-Bus-Schnittstelle noch immer ein Screenshot-Portal, aber Wayland-Protokolle, über die ein Programm ohne Dialog
aufnimmt. ADR-0078 erkennt die Schicht `wlroots` schon an `ext_image_copy_capture_manager_v1` oder
`zwlr_screencopy_manager_v1`, baut sie aber nicht.

Stand der Protokolle (wayland.app, 10.12.2026; die XML-Dateien bei freedesktop.org waren hinter einer Bot-Sperre):
- **ext-image-copy-capture-v1** (Staging) mit **ext-image-capture-source-v1**: Quelle je Ausgang
  (`ext_output_image_capture_source_manager_v1.create_source`), Sitzung (`create_session`, Option `paint_cursors`),
  Ereignisse `buffer_size`, `shm_format`, `done`; dann `create_frame`, `attach_buffer`, `damage_buffer`, `capture`;
  Ergebnis `transform`, `ready` oder `failed` (Grund `buffer_constraints`: neu anlegen, nochmals).
  Unterstützt laut Tabelle: COSMIC, Hyprland, Labwc, Sway (Ausgangsquelle), river, Jay, Mir, phoc, Treeland u. a.;
  nicht: niri, Wayfire, KWin, Mutter.
- **wlr-screencopy-unstable-v1** (als „deprecated“ markiert, aber verbreitet): `capture_output(overlay_cursor,
  output)`, Ereignisse `buffer` (wl_shm-Format, Breite, Höhe, Zeilenlänge), ab v3 `buffer_done`; `copy`, dann `flags`
  (`y_invert`) und `ready` oder `failed`. Unterstützt: Sway, Hyprland, Labwc, niri, Wayfire, river, Cage u. a.; nicht:
  COSMIC, KWin, Mutter.
- **wlr-layer-shell** haben alle genannten außer Mutter und Weston; **xdg-output** alle.
- Fensteraufnahme gäbe es über `ext_foreign_toplevel_image_capture_source_manager_v1`, aber ohne Klick-Auswahl und
  ohne Lage der Fenster.

## Entscheidung
1. **Weg:** zuerst ext-image-copy-capture (gilt nur, wenn auch `ext_output_image_capture_source_manager_v1` da ist),
   sonst wlr-screencopy. Beide in reinem Go über `internal/wlwire`, Puffer über `wl_shm` mit einem memfd (wie die
   Aufnahme über KWin, ADR-0011: kein cgo). Die Erkennung in ADR-0078 Punkt 2 prüft für ext beide Globale.
2. **Pixelformate:** angenommen werden `XRGB8888`, `ARGB8888`, `XBGR8888`, `ABGR8888` (wl_shm, little-endian), in
   dieser Vorliebe; bietet der Compositor keines davon, ist das ein Fehler mit Meldung. `y_invert` (screencopy) und
   `transform` (ext) werden angewendet, sodass das Bild wie auf dem Monitor steht.
3. **Grenzen:** Breite × Höhe × 4 höchstens `capture.MaxBytes`, Zeilenlänge passend zum Format; jede Antwort des
   Compositors unter der Frist der Aufnahme (wie `zeitgrenze` bei KWin). Ein `failed` mit `buffer_constraints` wird
   einmal mit neuem Puffer wiederholt.
4. **Monitore:** Namen aus `wl_output.name` (v4), sonst xdg-output, wie `internal/wloutputs`. `Bildschirm(name)` nimmt
   genau diesen Ausgang auf; `Alle` setzt alle Ausgänge an ihrer logischen Lage zusammen, in der größten Skala (wie
   KWins `CaptureWorkspace`). `AktiverBildschirm` wie beim Portal (ADR-0079 Punkt 3): bei einem Monitor dieser, sonst
   Meldung.
5. **Fähigkeiten** (Spalte `wlroots` in ADR-0078 Punkt 5, bestätigt): `Still` ja, `Fenster` nein, `Alle` ja,
   `Mauszeiger` ja (`paint_cursors` bzw. `overlay_cursor`), `Farbe` nein (der Farbwähler des Editors ist grau mit
   Grund; ein eigener Farbwähler über das eingefrorene Bild ist eine spätere Idee). `Ebenen` meldet der Compositor.
   Bereichswahl, Countdown und Scroll-Aufnahme laufen wie unter KWin über layer-shell; gerollt wird über das Portal,
   wo es RemoteDesktop anbietet, sonst rollt der Nutzer selbst (ADR-0073 Punkt 3).
6. **Gebaut:** `capture.Gebaut(wlroots)` erst, wenn 1 bis 5 umgesetzt und im echten Compositor geprobt sind.
7. **Prüfung:** Nachbau des Compositors über ein Socketpaar wie in `internal/wloutputs` (beide Protokolle, memfd über
   SCM_RIGHTS, Fehlerwege); Probe in einem kopflosen Compositor (`sway` mit `WLR_BACKENDS=headless` oder `labwc`) über
   ein Skript wie `scripts/probe.sh`. Dafür muss ein solcher Compositor installiert sein (Andi, Paketquelle der
   Distribution).

## Folgen
- Unter Labwc, Sway, Hyprland, river, COSMIC und niri nimmt Schnapp ohne Dialog auf, mit eigener Bereichswahl.
- Unter niri und Wayfire nur über wlr-screencopy; fällt es dort einmal weg, bleibt das Portal (`backend = portal`).
- Ohne Fensterwahl ist „Fenster aufnehmen“ dort grau (wie bisher über `OhneFenster`).

## Nachtrag 1 (10.12.2026, Claude Opus 5.5, Karte #461): Umsetzung und Probe

1. **Gebaut.** Quelle `wlroots` in `internal/capture/wlroots.go` (Punkte 1 bis 5); `capture.Gebaut(wlroots)` gilt. Die
   Erkennung verlangt für ext beide Globale (`ext_image_copy_capture_manager_v1` und
   `ext_output_image_capture_source_manager_v1`), sonst `zwlr_screencopy_manager_v1`. Die Ausgänge liest
   `wloutputs.LiesAusgaben` auf derselben Verbindung (Objekt-ID, Name, Modus, logische Lage, Drehung aus
   `wl_output.geometry`).
2. **Drehung:** Die Quelle wendet die Umkehrung von `transform` (ext) bzw. der Drehung des Ausgangs (screencopy, nach
   `y_invert`) an; geprüft mit 90° und gespiegelt in sway, beide Wege gleich und aufrecht.
3. **Abbruch:** Fristen wie bei KWin; ein Abbruch über den Context setzt die Frist der Verbindung sofort. Bricht eine
   Aufnahme mitten im Protokoll ab, ist die Quelle danach unbrauchbar (jeder weitere Aufruf meldet den Fehler), statt
   veraltete Ereignisse falsch zuzuordnen.
4. **Nur für Proben:** `SCHNAPP_WLR_SCREENCOPY=1` erzwingt wlr-screencopy, auch wo ext da ist (beide Wege im selben
   Compositor prüfbar). Kein Nutzerschalter.
5. **Overlay unter sway (Gio-Patch, ADR-0015):** sway wendet ein vor dem Einblenden angefordertes Vollbild erst beim
   Einblenden an; die erste Konfiguration ist 0×0, und die Dekoration kommt davor. Gio zog die Titelleiste von der
   Größe 0 ab und zeichnete (EGL scheiterte), dann zeichnete es ein Bild der Größe 0 (Panik). Der Patch fängt beides ab
   und gibt einem Vollbildfenster ohne Größe zunächst die Fenstergröße; die Vollbild-Konfiguration folgt. Unter KWin
   unverändert (Gegenprobe im virtuellen KWin).
6. **Probe** (10.12.2026, sway 1.12 kopflos, `scripts/sway-probe.sh`): ext und screencopy je mit und ohne Mauszeiger,
   Drehung 90° und gespiegelt, zwei Monitore mit Skala 1 und 2 (Gesamtbild in Skala 2), Bereichswahl über das Overlay
   (Probe-Build) und ein offen gehaltenes Overlay auf beiden Monitoren (Fotos angesehen). Nicht geprobt: Labwc,
   Hyprland, niri, COSMIC, echte Monitore.

## Nachtrag 2 (10.12.2026, Claude Opus 5.5; Sitzungskritik 10.12. K-2, K-5, K-9, K-10)

1. **Gleiche Skala ohne Umrechnung:** `Alle` legt jeden Monitor, dessen Skala die größte ist, 1:1 an seinen Platz,
   auch wenn die gerundete logische Größe mal Skala um ein Pixel abweicht (gebrochene Skala); nur kleinere Skalen werden
   hochgerechnet.
2. **Abbruch ohne Wettlauf:** Ein schon abgebrochener Context sendet nichts und lässt die Quelle brauchbar; das Ende
   einer Aufnahme wartet auf eine gerade laufende Abbruch-Funktion, bevor es die Frist zurücksetzt.
3. **Einzelner Ausgang:** Bei genau einem Ausgang nehmen `AktiverBildschirm` und `Alle` ihn über sein Objekt auf, auch
   ohne Namen. Die Schreibfrist gilt nach `LiesAusgaben` erneut für Binds und Rundlauf.
4. **Grenze der Tests:** Der Compositor-Nachbau in `internal/capture/wlroots_test.go` nutzt dieselben Opcode-Konstanten
   wie die Quelle; ein falscher Opcode fällt nur in einer Probe mit echtem Compositor auf (`scripts/sway-probe.sh`).

## Nachtrag 3 (10.12.2026, Claude Opus 5.5, Karte #550): Probe unter COSMIC

1. **COSMIC (cosmic-comp 1.12.0, Paket der Distribution) verschachtelt in sway:** `scripts/sway-probe.sh
   scripts/drehbuecher/cosmic-550.sh`. Das Drehbuch startet cosmic-comp als eigenes Kind ohne `DISPLAY` (sonst greift
   cosmic-comp zum X11-Backend über sways Xwayland) und erkennt den neuen Socket am Zeitstempel (ein liegengebliebener
   Socket wird wiederverwendet). cosmic-comp läuft im Backend winit mit einem Monitor `WINIT-0`.
2. **Ergebnis:** Die Erkennung wählt `wlroots` mit `Ebenen` (layer-shell). Die Aufnahme über ext
   (`--screen`, auch mit `--cursor`) liefert 1276 × 771, die Größe des Fensters. Das Overlay des Normalbaus erscheint
   über layer-shell mit Hinweisleiste. wlr-screencopy bietet COSMIC nicht an; der Probe-Schalter
   `SCHNAPP_WLR_SCREENCOPY=1` endet dort erwartungsgemäß mit „gibt es auf diesem Desktop nicht“. Die Meldung nennt dabei
   settings.ini, weil sie für den Fall der erzwungenen Schicht geschrieben ist. Ohne den Probe-Schalter ist der Weg
   nicht erreichbar, denn Erkennung und Öffnen prüfen dieselben Schnittstellen.
3. **Grenzen:** Der verschachtelte Compositor hat weder Panel noch Hintergrundbild. Im Bild mit `--cursor` war kein
   Zeiger zu sehen, weil der Zeiger des äußeren sway nicht über dem Fenster von cosmic-comp stand. Mehrere Monitore,
   Drehung und Skala sind so nicht prüfbar.
4. **Offen (Karte #550):** Labwc, Hyprland, niri und Wayfire sind auf dem Prüfrechner nicht installiert. GNOME gibt es dort
   nicht. Ein installierter Compositor mit Wayland-Backend lässt sich nach demselben Muster verschachtelt proben.

## Nachtrag 4 (10.12.2026, Claude Opus 5.5, Karte #550): labwc, niri, Wayfire; Hyprland nicht verschachtelt

1. **Drehbuch für alle:** `KOMPOSITOR=<name> scripts/sway-probe.sh scripts/drehbuecher/verschachtelt-550.sh` mit
   `cosmic`, `labwc`, `niri` oder `wayfire`. Die wlroots-Compositoren bekommen `WLR_BACKENDS=wayland`, sonst erben sie
   `headless` von sway.
2. **Ergebnis (Pakete der Distribution: labwc 0.20.3, niri 26.04, Wayfire 0.11.0):** Bei allen dreien wählt die
   Erkennung `wlroots` mit `Ebenen`. ext und wlr-screencopy liefern das Bild (1276 × 771), das Overlay erscheint über
   layer-shell. Die Monitore heißen `WL-1` (labwc, Wayfire) bzw. `winit` (niri). Unter labwc kommt das erste Bild des
   Overlays 40 px niedriger, das zweite füllt den Monitor. Grenzen wie in Nachtrag 3 Punkt 3.
3. **Hyprland (0.57.2) nicht verschachtelt:** Hyprland versucht zuerst das DRM-Backend über logind und wollte dabei die
   Kontrolle über die laufende Sitzung übernehmen. Das scheiterte nur an „Device or resource busy“. Danach scheiterte
   das Wayland-Backend: Mit pixman fehlt linux-dmabuf, mit gles2 „no allocator available“. Solche Läufe gibt es nicht
   wieder, und das Drehbuch kennt Hyprland nicht. Hyprland und GNOME bleiben für eine Echtprobe in einer echten
   Sitzung offen (Andi).
4. **Auf Rechnern mit Nix (Abstimmung mit dem Betreiber, 10.12.2026):** Dort wird nichts installiert. Die Sitzung
   holt die Compositoren nur für den Lauf, gepinnt auf das nixpkgs der Flake:
   `nix shell --inputs-from . nixpkgs#labwc nixpkgs#niri nixpkgs#wayfire nixpkgs#sway`. Es gibt keine GPU in der
   Sandbox (Software-Rendern), und der Lauf startet nicht neben einem langen KI-Lauf. Nur kopflos und verschachtelt.

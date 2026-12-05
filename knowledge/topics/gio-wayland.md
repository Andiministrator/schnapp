# Gio unter Wayland (KDE): Grenzen, Patch, Messen

Stand: 2026-11-21 (Gio-Patch-Restpunkte F-42/F-123), 2026-11-20 (Editor-Abschnitt Sprint 5/6, Zwischenablage im Patch) — aus dem Prototyp (`prototype/`, ADR-0003 Nachtrag 2; entfernt in Sprint 9, letzter Stand Commit `af7598a`), Gio v0.10.3, Plasma 6.8. Quelle ist der
Gio-Quelltext im Go-Modulcache (`go list -m -f '{{.Dir}}' gioui.org`) und eigene Messung.

## Was Gio unter Wayland nicht kann (v0.10.3)

- **Kein Monitor wählbar:** `app.Fullscreen` ruft `xdg_toplevel_set_fullscreen(…, nil)` auf — der Compositor
  entscheidet. `wl_output` wird nur in Version 2 gebunden, also ohne Namen. Ein Overlay je Monitor ist so nicht
  machbar.
- **Keine gebrochene Skalierung:** Gio rechnet mit ganzzahliger Skala (`w.scale int`, rund 25 Stellen in
  `app/os_wayland.go`). Bei Skala 1,6 rendert es in 2, KWin rechnet herunter → unscharf, nicht pixelgenau.
- **Jedes Fenster hat eine eigene Wayland-Verbindung** (`newWLWindow` → `newWLDisplay`); Ausgaben vor dem ersten
  Fenster aufzulisten heißt: eine kurze eigene Verbindung öffnen.

## Der Patch (`third_party/gio-ausgabe.patch`, angewendet in `third_party/gio/`)

- `app.FullscreenOn(name)` (Feld `Config.Output`) und `app.WaylandOutputs()`; `wl_output` in Version `min(v, 4)`,
  Ereignisse `name`/`description` (braucht wayland-client ≥ 1.20).
- `wp_fractional_scale_v1` + `wp_viewporter`: Puffer-Skala 1, Puffer in echter Pixelgröße
  (`round(logisch × Skala)`), Viewport-Ziel = logische Größe, gesetzt bei jedem `draw`. Zeiger, Metrik und Größen
  über `pxScale()`. Fehlen die Protokolle, bleibt alles wie vorher.
- Protokoll-Code mit `wayland-scanner` aus wayland-protocols 1.45 (XML aus dem öffentlichen Repo, das Paket
  `wayland-protocols` war nicht installiert). Upstream erzeugt Gio solchen Code per `go:generate`.
- `WaylandOutputs()` liefert nur benannte Ausgaben, nach Name sortiert, Ziffernfolgen nach Zahlenwert (`DP-2` vor
  `DP-10`, `sortedOutputs`/`naturalLess`, Test `os_wayland_test.go`; F-42, Sprint 10). Jeder Aufruf öffnet eine kurze
  eigene Verbindung (Gio hat je Fenster eine) — nicht in einer Schleife abfragen. `FullscreenOn` mit unbekanntem Namen schreibt `app: Wayland output "X" not found, the
  compositor chooses the output` ins Log und überlässt die Wahl dem Compositor; ein leerer Name bleibt ohne Meldung
  (F-33, 19.11.2026).
- Zeigerbild bei wechselnder Skala neu laden (F-78, ADR-0015 Nachtrag 1; jeder Skalenwechsel läuft über `updateOutputs` → `updateCursor`, auch bei ruhendem Zeiger im Fenster); ein Thema-Bild, dessen Größe nicht durch die Puffer-Skala teilbar ist, zeigt der Zeiger über einen eigenen `wp_viewport` in logischer Größe statt doppelt groß (F-123, Sprint 10; ohne Viewporter bleibt Puffer-Skala 1); `wp_viewporter` und `wp_fractional_scale_manager_v1` werden mit der Verbindung zerstört (F-42); Bild-MIME-Typen in der Zwischenablage
  (`writeClipboard` bietet bei `image/…` genau diesen Typ an, `gio_onDataSourceSend` schreibt in einer Schleife bis
  alles übergeben ist, ADR-0015 Nachtrag 2).
- **Minimieren (ADR-0046 Nachtrag 3, 03.12.2026):** Gio hob `Minimized` nur bei `wl_surface.enter` auf. KWin schickt
  das beim Zurückholen über die Taskleiste nicht, ein zweites `ActionMinimize` blieb wirkungslos. Der Patch setzt den
  Modus beim Tastaturfokus (`gio_onKeyboardEnter`) auf `Windowed`. KWin blendet ein minimiertes Fenster ohne
  merkliche Animation aus (< 150 ms gemessen) — **nur ohne Minimier-Animation**; mit „Squash“ oder „Magic Lamp“ stand
  es am 05.12. halb durchsichtig in der Aufnahme, seitdem wartet das Kind 600 ms (ADR-0046 Nachtrag 4; geschätzt, nicht gemessen, Echtprobe mit langsamerer Animation offen).
- **Multiplizieren (ADR-0048, 28.11.2026):** Gio mischt nur „über“. Eine Deckkraft-Ebene (`paint.PushOpacity`) zeichnet
  Gio aber erst in eine eigene Textur und blittet sie dann (`drawLayers` ersetzt die Ops der Ebene durch ein
  Textur-Op). Dort setzt der Patch an: `paint.PushMultiply` schreibt ein Byte mehr an den Deckkraft-Op
  (`TypePushOpacityLen` 1+4+1), `gpu` merkt es an der Ebene und blittet mit `BlendDesc{DstColor, OneMinusSrcAlpha}`
  — mit vormultiplizierter Quelle genau `dst·(1 − a·(1 − c))`. Der Treiber kennt `DstColor` schon (Schnittmasken in
  `path.go`), kein Shader nötig. Auf durchsichtigem Ziel ergibt das 0 (W3C wäre „über“); im Editor liegt immer ein
  deckender Grund darunter. Prüfung ohne Fenster: `internal/ui/textmarker_test.go`.
- Umfang (Stand 20.11.2026): von Hand 5 Dateien +465/−39 Zeilen (einschließlich 123 Zeilen Test in
  `app/os_wayland_test.go`), erzeugt 4 Dateien +811 Zeilen — zählen mit `git apply --numstat third_party/gio-ausgabe.patch`.
- Ablage (ADR-0015, seit 19.11.2026): gepatchte Kopie als Modul `third_party/gio/` im Repo, `replace gioui.org =>
  ../third_party/gio` im `go.mod` jedes Nutzers; `third_party/gio-patch.sh pruefen|erzeugen|anlegen` hält Kopie und Patch
  zusammen, die CI prüft beides. Vorher (Sprint 1) lag die Kopie gitignoriert unter `tmp/` — frische Klone und die CI
  bauten nicht.
- **Falle `-o` nach `cd`:** ein Bauskript, das erst in sein Verzeichnis wechselt, muss den Zielpfad vorher absolut
  machen (`realpath -m`), sonst landete das Programm unter `prototype/tmp/…` (Prototyp-Zeit) und man prüft die alte Datei.
- **`-trimpath`** gehört in jeden Bau: ohne stehen Modulcache- und Projektpfade des Rechners im Programm.

## Bauen und Abhängigkeiten

- Gio braucht unter Linux **cgo**: libwayland-client, libwayland-egl, libwayland-cursor, libEGL, libxkbcommon.
- Build-Tags: `novulkan` (sonst werden `vulkan/vulkan.h`-Header verlangt), `nox11` (nur Wayland, ADR-0007; spart die
  X11-Bibliotheken).
- `ldd` auf die Binärdatei zeigt, was wirklich gelinkt ist.

## Eingabe-API (v0.10)

- Ereignisse holen mit `gtx.Event(filter…)` in jedem Frame; registriert wird mit `event.Op(gtx.Ops, tag)` unter einem
  `clip`-Bereich — Ereignisse kommen aus der Registrierung des **vorigen** Frames.
- Tasten: `key.Filter{Name: key.NameEscape}`, Kürzel `key.Filter{Name: "Z", Required: key.ModShortcut}` (Strg unter
  Linux). Buchstaben heißen groß („Z“). Ohne `Focus` greift der Filter fensterweit.
- Zeiger: `pointer.Filter{Target, Kinds, ScrollY: pointer.ScrollRange{…}}` — ohne ScrollRange kommt kein Mausrad an.
  Positionen in Pixeln. Ein Mausrad-Rasterschritt ergab im Handtest 2 genau 25 % Zoom bei Faktor 1,0015 je Einheit,
  also ≈ 150 Einheiten je Raster (1,0015¹⁵⁰ ≈ 1,25) — Maus und Treiber-abhängig.
- Bild: `paint.NewImageOp` einmal anlegen und wiederverwenden (Textur bleibt auf der GPU); `Filter = FilterNearest`
  beim Hineinzoomen.

## Messen

- Gio zeichnet im Takt der Wayland-Frame-Callbacks: Die Bildrate im Dauerlauf entspricht der Bildwiederholrate des
  Monitors (Messmodus `-messen`: 73,5 fps).
- **Bildrate beim Ziehen von Hand täuscht:** Gio zeichnet nur bei Ereignissen, Mauspausen zählen als lange Frames.
  Aussagekräftig ist der **Stau**: Zieh-Ereignisse je Frame. 1–2 sind normales Zusammenfassen (Handtest 3: 289
  Ereignisse in 3,07 s ≈ 94 je Sekunde, schneller als der Bildtakt); einzelne Frames mit 3–4 Ereignissen heißen: ein
  Frame kam einen Takt zu spät — bei ≤ 10 % der Frames nicht sichtbar. Dauerhaft mehr wäre Ruckeln.
  Quelle der Zahlen: Ausgaben der Handtests 1–3 vom 19.11.2026 (Protokolle nicht versioniert, ADR-0003 Nachtrag 2).
- Startzeit ab `main` bis zum ersten übergebenen Frame; das Laden vor `main` und die Darstellung durch KWin fehlen.

## Fallen

- Overlay-Testläufe öffnen Vollbildfenster auf allen Monitoren — vorher ankündigen.
- Der erste Frame kommt oft noch in der Skala, die Gio vorab aus allen Ausgaben schätzt (ungepatcht: die größte der von
  allen Ausgaben gemeldeten Ganzzahl-Skalen — hier 2, weil 1,6 als 2 gemeldet wird; Handtest 1: 7680×3200 px für einen 3840×1600-Monitor mit Skala 1); erst die Konfiguration danach
  stimmt. Abbildungen deshalb bei jeder Größenänderung neu berechnen.
- **Mehrere Fenster, je eine Goroutine** (Overlay, Karte #34, erster echter Lauf 19.11.2026):
  - `text.Shaper` ist nicht nebenläufig nutzbar. Ein gemeinsames `material.Theme` für alle Fenster stürzt im
    Text-Setzer ab (`bidi … slice bounds out of range`). Je Fenster ein eigenes Thema samt Shaper.
  - `Window.Perform(system.ActionClose)` aus einer **fremden** Goroutine läuft in v0.10.3 in einen Datenwettlauf
    (`processEvent` gegen `nextEvent`, `go build -race`), danach kam kein `DestroyEvent` mehr — das Programm hing.
    Unter Wayland führt Gio `Perform` aber im aufrufenden Goroutine aus (`window.Run` ruft `f()` direkt): Jedes Fenster schließt sich deshalb **selbst** in seiner eigenen Ereignisschleife (Flag setzen, `Invalidate`, im nächsten `FrameEvent` `Perform(ActionClose)`) — wettlauffrei, gemessen mit `-race` (F-77 behoben).
  - Echte Läufe mit `go build -race` bauen und fahren: Der Detector fand den Wettlauf im ersten Versuch.
  - **Zeigerbild versetzt bei gemischter Skala (F-78, im Patch behoben 19.11.2026):** Ungepatcht lädt Gio das
    Cursor-Thema einmal in der vorab geschätzten Skala (größte Monitorskala) und teilt den Hotspot später durch die
    aktuelle. Der Patch merkt sich die Skala des Themas, lädt es bei Skalenwechsel neu (`reloadCursorTheme`, auch
    sofort aus `updateOutputs`) und teilt den Hotspot durch die Skala des Themas. Fallen beim Nachladen (Kritik
    B-1/B-2/B-13): `loadCursor` fällt auf `cursors.pointer` zurück — vor dem Laden leeren, sonst zeigt der Zeiger ins
    zerstörte alte Thema; Wayland verlangt Puffergröße teilbar durch die Puffer-Skala (sonst Protokollfehler, das
    Thema liefert nicht immer die angeforderte Größe → dann Skala 1); alten Puffer vor dem Zerstören lösen. Das
    Overlay blendet den Zeiger aus
    (`pointer.CursorNone`) und zeichnet ein eigenes Fadenkreuz; nach `pointer.Leave` neu zeichnen lassen
    (`op.InvalidateCmd`), sonst bleibt es am Rand des alten Monitors stehen.
  - **Kein `pointer.Leave` beim Verlassen des Fensters:** `gio_onPointerLeave` schickt nur bei Compositor-Zügen ein
    `Cancel`, sonst nichts. Wer wissen muss, dass der Zeiger auf ein anderes Fenster gewechselt ist, koordiniert das
    selbst (Overlay: gemeinsamer „aktiver Monitor“, das alte Fenster per `Window.Invalidate` neu zeichnen lassen —
    `Invalidate` ist aus jeder Goroutine erlaubt, `Perform` nicht).
  - **Ein zweites `Invalidate` verpufft bis zur leeren Ereignisschlange:** `mayInvalidate` wird wahr, sobald die
    Schlange leer ist (`app/window.go` um Z. 604), und ein angenommenes `Window.Invalidate` setzt es wieder falsch
    (Z. 287). Verworfen wird also jedes **weitere** `Invalidate`, nachdem seit der letzten leeren Schlange schon eines
    angenommen wurde — in einem Bild, das eine Eingabe ausgelöst hat, wirkt `Invalidate` dagegen (der Editor nutzt das
    nach Meldungen). Wer im eigenen Frame etwas auslöst, das einen weiteren Frame braucht, fordert ihn mit
    `gtx.Execute(op.InvalidateCmd{})` an (Overlay: Schließen des auslösenden Fensters, F-79). Die Antwort einer
    Goroutine, die selbst per `Invalidate` geweckt hat, gehört an den **Anfang** des Frames, den sie anstößt — danach
    abgeholt, wäre ein erneutes `Invalidate` das zweite und verpuffte (F-216). Was im Frame **nach** dem Zeichnen eines
    Widgets geändert wird (Zeigerereignisse der Leinwand ändern die schon gezeichnete Leiste), braucht ein
    `op.InvalidateCmd` (F-217). Beide fielen erst im Probelauf mit Fotos auf, nicht in Tests; die Drehbücher dazu liegen
    unter `scripts/drehbuecher/` (Rückfallprobe, kein automatischer Test). Für Antworten aus Goroutinen und Signale
    genügt ein einzelnes `Invalidate` nie sicher (F-231): `canvas.Wecker` wiederholt das Wecken (Takt 50 ms, höchstens
    1 min), bis die Ereignisschleife quittiert — Antwort vorher ablegen, dann `Anfordern`; die Schleife quittiert nur bei
    einem `FrameEvent` (`ui.quittiere`; ein Fokus-`ConfigEvent` ohne Bild nähme sonst die Antwort an, ohne dass ein Bild
    sie zeigt, F-239) und holt zusätzlich nach jedem Ereignis ab (Weckereignisse ohne Bild kommen nicht durch
    `frame()`). Das Folgebild je Zeigerereignis (F-217) kostet nichts Messbares: 4K, rund 1200 Ereignisse, mit und ohne
    Folgebild je rund 840 Bilder, Streuung größer als der Unterschied; Protokoll in
    [`../messungen/f-235.md`](../messungen/f-235.md) (F-235, F-246).
  - **Tasten kommen im Fenster mit dem Tastaturfokus an,** nicht in dem unter dem Zeiger. Bei mehreren Vollbild-
    Fenstern bezieht sich Enter deshalb auf den gemeinsamen „aktiven Monitor“ (F-80); Rechtsklick bricht ab, falls
    kein Fenster den Fokus hat (F-81).
  - Diagnose bei echten Läufen: `SCHNAPP_DEBUG=1` schreibt Fenstergröße, PxPerDp, Abbildung, Druck/Loslassen je
    Monitor auf stderr (ohne Monitornamen). Gemessen 19.11.2026: auf allen drei Monitoren Fenster = Bild, Zoom 1,
    auch bei Skala 1,6 (PxPerDp 1,600).
  - Gemessen 19.11.2026 (ohne `-race`): drei Monitore aufnehmen 71 ms, Bereich speichern (Arbeitsdatei, Vorschau,
    Index) 56 ms. Mit `-race` 1,2 s bzw. 1,8 s — Zeiten nie mit dem Race-Build messen.

## Editor (Sprint 5/6)

- **`app.ClosingEvent` kommt vor dem Zerstören und ist abbrechbar** (`Abort()`; unter Wayland aus `xdg_toplevel.close`
  und `Perform(ActionClose)`). Dort speichern, nicht erst im `DestroyEvent` (F-107, ADR-0020 Nachtrag 2).
- **Signale:** Die Signal-Goroutine weckt nur per `Window.Invalidate` (wirkungslos vor dem Fensteraufbau, die Marke
  bleibt); gespeichert wird in der eigenen Ereignisschleife (F-77, F-152, `internal/canvas/signal.go`).
- **Texteingabe:** `key.EditEvent` geht nur an den fokussierten Bereich. Tab muss während der Eingabe im Tastenfilter
  abgefangen werden, sonst wandert der Fokus und Zeichen verschwinden; Enter sonst vor den Knöpfen verbraucht (F-153).
- **Fokus bleibt nur, solange das Ziel in jedem Bild seinen `key.FocusFilter` meldet:** `keyQueue.Frame`
  (`io/input/key.go`) nimmt den Fokus weg, sobald das fokussierte Ziel in einem Bild nicht mehr „focusable“ ist.
  Eine Sperre (Speichern läuft, Menü offen) ruft `gtx.Event` deshalb weiter mit allen Filtern auf und verwirft, was
  kommt. Filter, die erst ein Bild nach einem Zustandswechsel angemeldet werden, verlieren die Taste dazwischen
  (Enter, sofort Runter: F-278) — immer anmelden und beim Auswerten entscheiden.
- **Zwischenablage mit Bild (Karte #39):** Gio v0.10.3 bot unter Wayland beim Schreiben nur Text-MIME-Typen an und
  ignorierte `clipboard.WriteCmd.Type`. Der Patch (`app/os_wayland.go`, ADR-0015 Nachtrag 2) bietet bei `image/…` genau
  diesen Typ an. Der Inhalt gehört dem Fenster; nach dem Schließen des Editors bleibt er nur, wenn ein
  Zwischenablage-Verwalter ihn übernimmt — **bei Andi tut Klipper das nicht**: nach dem Schließen war das Bild weg
  (20.11.2026; ein früherer Test lief bei noch offenem Editor). Abhilfe ADR-0024: Halter-Prozess `wlclip` über
  `ext_data_control_manager_v1` (KWin 6.8 bietet es jedem Client an), Gio nur noch als Rückfall. Ein PNG ist größer
  als der Pipe-Puffer: das Senden muss Teilschreiben fortsetzen (Kritik Fable, F-176). Prüfen:
  `wl-paste --list-types` im Terminal zeigt `image/png`.
- **Wayland ohne libwayland (`wlclip`, ADR-0024):** Für einen Client ohne Fenster reicht das Leitungsformat in Go
  (Kopf Objekt-ID + Größe<<16|Opcode, Zeichenketten mit Nullbyte auf 4 Byte gepolstert, Dateideskriptoren per
  SCM_RIGHTS). Eine Auswahl ohne Fokus setzt nur data-control; `wl_data_device.set_selection` braucht ein Eingabe-Serial.
  Falle: `net.UnixConn.ReadMsgUnix` liefert bei Fehler (etwa abgelaufener Lesefrist) `n = -1` — vor dem Schneiden
  auf 0 setzen. Prüfen ohne Andis Sitzung: `scripts/probe.sh --zwischenablage BILD.png` (wl-paste/wl-copy nur gegen
  den virtuellen KWin).
- **Klipper-Verlauf (Meta+V):** Klipper übernimmt ein reines Bild (ohne Text) nur mit „Image data copied explicitly“
  (`SaveImages`, Voreinstellung aus) oder wenn der Inhalt zusätzlich den leeren MIME-Typ `x-kde-force-image-copy`
  anbietet — so macht es Spectacle. Der Halter bietet ihn an (ADR-0024 Nachtrag 2).

## Ziehen nach außen (Patch, ADR-0061)

- `app.Window.StartDrag(DragSource)` im Patch (`third_party/gio/app/drag.go`): eigene `wl_data_source`, Aktion copy,
  Serial des gehaltenen Drückens; danach `inCompositor = true` (das Verlassen kommt als `pointer.Cancel`) und
  `pointerBtns = 0` (kein Loslassen folgt). Ziehsymbol: eigene `wl_surface` mit `wl_shm`-Puffer ARGB8888 aus memfd.
- Gio kennt sonst nur `io/transfer` innerhalb eines Fensters; `pointer.Drag` lässt sich im Router nicht einspeisen —
  Tests schicken Move mit gedrückter Taste.
- Ziele in einer Sandbox (Flatpak) brauchen die Portal-Dateiübergabe (`internal/portal/uebergabe.go`).
- `app.ID` ist ohne Vorgabe der Name der Programmdatei; Schnapp setzt `schnapp` (`internal/ui/appid.go`).

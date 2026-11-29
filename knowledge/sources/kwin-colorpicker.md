# KWin: Farbwähler `org.kde.kwin.ColorPicker` (Effekt colorpicker)

- URL: https://invent.kde.org/plasma/kwin — `src/plugins/colorpicker/colorpicker.cpp` und `colorpicker.h`, gelesen
  über `-/raw/master/…`, `-/raw/v6.2.0/…`, `-/raw/v6.5.0/…`; dazu KDE-Bugs 387720, 454974, 518770 (Suchergebnisse)
- Abgerufen: 2026-11-29
- Herausgeber / Stand: KDE, KWin master vom 29.11.2026
- Verlässlichkeit: offiziell (Quelltext des Herstellers); Laufprobe im virtuellen KWin von `scripts/probe.sh`

## Kernaussagen

- Objekt `/ColorPicker`, Schnittstelle `org.kde.kwin.ColorPicker`, Methode `pick()` mit verzögerter Antwort. Die
  Introspektion zeigt `pick(out (u) arg_0)` mit `QtTypeName.Out0 = QColor`. Gemarshallt wird ein Struct mit
  `QColor::rgba()`, also 0xAARRGGBB.
- KWin zeigt „Select a position for color picking with left click or enter. Escape or right click to cancel.“ und
  startet `startInteractivePositionSelection`. Ein Abbruch liefert den Fehler
  `org.kde.kwin.ColorPicker.Error.Cancelled`, ein zweiter Aufruf währenddessen `QDBusError::Failed` mit „Color picking
  is already in progress“.
- `ColorPickerEffect::supported()` verlangt OpenGL-Compositing. Ohne OpenGL gibt es das Objekt nicht.
- In 6.2.0, 6.5.0 und master gibt es keine Berechtigungsprüfung (kein `X-KDE-DBUS-Restricted-Interfaces`, anders als
  ScreenShot2 bis 6.7).
- Der virtuelle KWin (`kwin_wayland --virtual`) lädt den Effekt `colorpicker` mit Compositing `gl2`. Ein Klick über
  `org_kde_kwin_fake_input` wählt die Farbe (Sichtprobe `scripts/drehbuecher/bildschirmfarbe-360.txt`, 29.11.2026).

## Verwendet in

ADR-0054, `internal/capture/farbe.go` (Karte #360).

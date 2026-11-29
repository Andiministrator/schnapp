# ADR-0054: Farbe vom Bildschirm — Pipette außerhalb des Schnapp-Fensters

## Status
Akzeptiert (Claude Opus 5.5, 29.11.2026, Karte #360 in Sprint 14; Andi 26.11.2026: „könnte die pipette auch farben
außerhalb des schnapp fensters aufnehmen?“, 29.11.: „arbeite selbstständig und ziehe auch selbstständig karten usw.“).
Ergänzt ADR-0021 Nachtrag 9 (Pipette im Bild) und ADR-0007 (austauschbare Aufnahmeschicht).

## Kontext
Die Pipette nimmt heute eine Farbe aus dem Bild im Editor (`canvas.Sitzung.pipetteKlick`). Unter Wayland sieht ein
Programm außerhalb seiner Fenster weder Zeiger noch Pixel; eine Farbe vom übrigen Bildschirm kann nur der Compositor
liefern. Wege:

- **KWin `org.kde.kwin.ColorPicker.pick`** auf `/ColorPicker` (Effekt `colorpicker`): KWin zeigt einen Hinweis und
  ein Fadenkreuz, der Nutzer klickt (oder Enter), die Antwort ist `(u)` mit dem Wert `QColor::rgba()`, also
  0xAARRGGBB. Esc oder Rechtsklick liefern den Fehler `org.kde.kwin.ColorPicker.Error.Cancelled`, ein zweiter Aufruf
  während eines laufenden `org.freedesktop.DBus.Error.Failed` („already in progress“). Der Effekt verlangt OpenGL
  (`ColorPickerEffect::supported`); ohne ihn fehlt das Objekt. Eine Berechtigung (`X-KDE-DBUS-Restricted-Interfaces`)
  verlangt KWin dafür nicht (Quellen 6.2, 6.5 und master geprüft, 29.11.2026). Der virtuelle KWin von
  `scripts/probe.sh` lädt den Effekt (`gl2`), der Weg ist also im Probelauf prüfbar.
- **Portal `org.freedesktop.portal.Screenshot.PickColor`**: gehört zur späteren Portal-Schicht (ADR-0007), unter KDE
  ruft es denselben KWin-Effekt.
- **Rückfall über eine Aufnahme**: den Bildschirm aufnehmen und im Overlay mit Lupe wählen lassen — eigener Aufwand,
  nur nötig ohne OpenGL-Compositing.

## Entscheidung
1. **KWin-ColorPicker als Teil der Aufnahmeschicht.** `capture.FarbeVomBildschirm(ctx)` ruft `pick` über eine eigene,
   kurze Verbindung zum Sitzungsbus (Naht `rufeFarbwahl` für Tests) und liefert `color.NRGBA` (deckend, wie KWin sie
   liefert). Fehlerwerte: `ErrAbgebrochen` (Esc, Rechtsklick), `ErrKeinFarbwaehler` (Objekt oder Methode fehlt, kein
   KWin), `ErrFarbwahlLaeuft` (ein anderer wählt gerade). Frist 5 Minuten wie bei `CaptureInteractive`.
2. **Bedienung.** Menü Bearbeiten → „Pick color from screen“ (Strg+Umschalt+P) und Umschalt+Klick auf die Pipette.
   Ein gewöhnlicher Klick auf die Pipette nimmt weiter eine Farbe aus dem Bild. Die Farbe gilt dem aktiven Feld wie
   bei der Pipette im Bild (`canvas.Sitzung.UebernimmFarbe`: bestätigt eine Texteingabe, setzt die Farbe, merkt sie
   unter den zuletzt benutzten). Eine laufende Pipette im Bild endet beim Start.
3. **Im Hintergrund.** Der Aufruf läuft in einer Goroutine (`internal/ui/bildschirmfarbe.go`), die Antwort holt das
   nächste Bild ab; währenddessen sperrt nichts. Ein zweiter Start während eines laufenden tut nichts. Kommt die
   Antwort, wenn Bearbeiten ruht (Speichern, Laden, Zug), meldet die Fußzeile, dass die Farbe nicht übernommen wurde.
   Schließen des Fensters bricht den Aufruf ab (Kontext); KWin beendet seine Auswahl dann beim nächsten Klick selbst.
4. **Meldungen.** Erfolg: die Fußzeile nennt die Farbe als Hex. Abbruch: nichts. Kein Farbwähler: Erklärung, dass
   KWin mit OpenGL-Compositing ihn anbietet. Der Menüeintrag bleibt an: Ob KWin ihn hat, zeigt erst der Aufruf.
5. **Nicht in dieser Entscheidung:** Rückfall über Aufnahme und Overlay (eigene Karte, falls ohne OpenGL gebraucht),
   Portal-Weg (mit der Portal-Schicht, ADR-0007).

## Folgen
- Neue Funktion in `capture`, neue Datei in `ui`, ein Menüeintrag und ein Kürzel; Übersicht F1 bekommt eine Zeile.
- Echtlauf in Plasma (Hinweistext und Fadenkreuz von KWin) bei Andi gebündelt am Sprintende; der virtuelle KWin prüft
  den Weg mit Klick per Fernbedienung.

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
   kurze Verbindung zum Sitzungsbus (Naht `rufeFarbwahl` für Tests) und liefert `color.NRGBA` (deckend; *seit Nachtrag 1
   erzwungen*). Fehlerwerte: `ErrAbgebrochen` (Esc, Rechtsklick), `ErrKeinFarbwaehler` (Objekt oder Methode fehlt, kein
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

## Nachtrag 1 (29.11.2026): Kritik #360 (F-1133 bis F-1140, Karte #413)
**Status:** Akzeptiert (Claude Opus 5.5). Grundlage: Kritik zu d168aa6 (Fable, K-1 bis K-8).

1. **Deckend (F-1134):** `FarbeVomBildschirm` liefert immer Deckkraft 255, wie die Pipette im Bild; ein Bildschirmpunkt
   hat keine Deckkraft, und ein Alpha von KWin (fehlerhafte Fassungen lieferten Schwarz mit 0) würde sonst zu „Keine“.
2. **Antwort nach Wechsel (F-1135):** Die Oberfläche merkt die Sitzung beim Start; ist beim Abholen eine andere offen
   (Wechsel der Aufnahme), wird die Farbe still verworfen (nur Diagnose). Sie war für die alte Aufnahme gedacht.
3. **Meldungen (F-1138, F-1140):** übersetzte Texte je Fehlerwert (`bildschirmFarbeFehlerText`), ohne Paketpräfix;
   nach Ablauf der Frist eigener Text mit dem Hinweis, KWins Fadenkreuz mit Esc zu beenden; „läuft schon“ neutral
   (es kann Schnapps eigene, verlassene Auswahl sein).
4. **Bedienung (F-1139):** Die Pipette nennt in der Fußzeile beim Überfahren oder mit Fokus Umschalt+Klick und
   Strg+Umschalt+P (`pipHinweis`, tritt hinter den Hinweis der laufenden Pipette zurück) und ist während der Farbwahl
   hervorgehoben.
5. **Verbinden mit Frist (F-1137):** Anmeldung und Hello beim Aufbau der Busverbindung laufen unter dem Kontext
   (`dbus.WithContext`, Naht `verbindeFarbwahl`; das Wählen des lokalen Sockets selbst nicht). Endet der Kontext beim Verbinden oder während `pick` (Frist, Schließen), liefert `rufeFarbwahl` den eingewickelten Kontextfehler, nie `ErrKeinFarbwaehler` und nie den Lesefehler der vom Kontext geschlossenen Verbindung (F-1149, Kritik #414; Tests `TestFarbwahlVerbindungEndetMitKontext`, `TestFarbwahlFristBeimVerbindenIstKeinFehlenderFarbwaehler`, `TestFarbwahlFristWaehrendPick`, Mutanten BF38, BF40, BF41 in `scripts/mutanten/bildschirmfarbe.json`). Der echte Aufruf ist auf einem eigenen dbus-daemon mit einer
   Attrappe von `/ColorPicker` getestet (abstrakter Socket, weil der Pfad im Laufordner der Mutationsprobe zu lang wird).
6. **Tests (F-1133, F-1136):** Die Antwort wird im Test über `nachEreignis` abgeholt wie im Programm; Wecken,
   Schließen, Texteingabe, Speichern und die Fehlernamen sind getestet, Mutanten BF20–BF34.

## Nachtrag 2 (05.12.2026): Klick auf die Pipette wählt vom ganzen Bildschirm (Karte #450)

**Status:** Akzeptiert (Claude Opus 5.5; Andi 05.12.2026 auf der Karte: „Die Tastenkombination … merkt man sich
nicht“, „arbeite selbstständig und ziehe auch selbstständig karten usw.“). Ersetzt Punkt 2 Satz 2.

1. **Rollen getauscht:** Ein Klick auf die Pipette (auch Leertaste oder Enter mit Fokus) startet die Farbwahl über
   KWin für den ganzen Bildschirm, alle Monitore, auch über Schnapps eigenem Fenster. **Umschalt+Klick** nimmt die
   Farbe genau aus dem Bild (`SchaltePipette`, wie bisher der gewöhnliche Klick). Läuft die Pipette im Bild schon,
   beendet ein Klick sie (wie bisher). Menü Bearbeiten → „Pick color from screen“ und Strg+Umschalt+P bleiben.
2. **Genauigkeit:** Über dem eigenen Bild liefert KWin die angezeigte Farbe, nicht das Pixel des Originals (Zoom,
   Glättung beim Verkleinern, abgedunkelte Teile). Wer den genauen Bildpunkt braucht, nimmt Umschalt+Klick; der
   Hinweis an der Pipette sagt es.
3. **Ohne KWin-Farbwähler** (`ErrKeinFarbwaehler`, etwa ohne OpenGL-Compositing): Kam der Start von einem Klick auf
   die Pipette, startet statt der Fehlermeldung die Pipette im Bild, die Fußzeile sagt einmal, dass KWin hier keinen
   Farbwähler anbietet; das Fenster merkt es sich (`bildschirmFarbeZustand.ohne`), weitere Klicks gehen gleich ins
   Bild. Menü und Kürzel melden den Fehler weiter wie bisher.
4. **Prüfung:** Tests in `internal/ui/bildschirmfarbe_test.go` (Naht `farbeVomBildschirm`), Mutanten in
   `scripts/mutanten/bildschirmfarbe.json` (BF50 ff.).

## Nachtrag 3 (05.12.2026): Kritik 61dcdf48 (Fable; F-1510)

**Status:** Akzeptiert (Claude Opus 5.5).

1. **„Kein Farbwähler“ nicht für immer** (F-1510): Gelingt eine Farbwahl über KWin später (Menü, Kürzel), hebt das die
   gemerkte Lage `ohne` auf; `ErrKeinFarbwaehler` kann auch vorübergehend sein (KWin startet neu).
2. **Rückfall bei ruhender Sitzung:** Lässt sich die Pipette im Bild nicht scharf schalten (Speichern, Laden), sagt die
   Fußzeile „Please wait…“ statt „click in the image“.

# ADR-0069: Fürs Web exportieren — Original und komprimiertes Bild nebeneinander

## Status
Akzeptiert (Claude Opus 5.5, 06.12.2026, Karte #455 in Sprint 15; Wunsch von Andi am 05.12.2026, Entscheidung Andi
05.12.2026: „eigener Menüpunkt, nicht Teil des normalen Exports“; „arbeite selbstständig und ziehe auch selbstständig
karten usw.“). Ergänzt ADR-0025 (Export, Nachträge 5 bis 7: Exporttafel), ADR-0057 Nachträge 3 und 4 (Sperren der
Tafeln, ein Vorschau-Rendern zugleich), ADR-0067 (GIF, Palette) und ADR-0068 (Webformate).

## Kontext
Die Exporttafel (ADR-0025 Nachtrag 5) zeigt eine verkleinerte Vorschau und die Dateigröße. Wer ein Bild fürs Web
klein bekommen will, will aber Artefakte beurteilen: JPEG-Blöcke an Schrift, Farbbänder eines GIF, Dithering-Rauschen.
Dafür braucht es das Bild in Originalgröße und daneben die komprimierte Fassung, im selben Ausschnitt und Zoom, und
einen Regler, dessen Wirkung man beim Ziehen sieht (Vorbild: „Für Web speichern“ in Bildbearbeitungen). Andi will das
als eigenen Menüpunkt, damit die normale Exporttafel schlicht bleibt.

## Entscheidung
1. **Eigener Weg:** Menü Datei → „Export for web…“ direkt unter „Export…“, Strg+Alt+Umschalt+E (frei; Strg+Umschalt+E
   bleibt Export; das Kürzel steht im Menü, nicht in der Übersicht F1 — eine Zeile mehr rollte sie im Startfenster,
   F-705, und als Paar mit „Export“ wäre die Tastenspalte zu breit). Er öffnet die modale Tafel „Export for web“ (`internal/ui/webexport.go`, Logik
   `webexport_logik.go`, Zustand `editor.web`). Sie zählt in `tafelOffen` und sperrt wie Druck- und Exporttafel den
   Wechsel der Aufnahme und das Einfügen (ADR-0057 Nachtrag 3); grau aus denselben Gründen (`exportGrau`).
2. **Zwei Hälften:** links „Original“ (das gerenderte Bild, wie PNG mit allen Farben), rechts die komprimierte
   Fassung — das kodierte Bild **wieder gelesen**, in voller Auflösung, also genau das, was in die Datei geht. Über jeder
   Hälfte Format und Dateigröße, rechts dazu der Anteil am Original in Prozent. Die Größe des Originals ist die eines
   PNG mit allen Farben (einmal im Hintergrund kodiert). Unter 640 dp Tafelbreite stehen die Hälften übereinander.
3. **Gemeinsame Ansicht:** Beide Hälften zeigen denselben Ausschnitt im selben Zoom (`webAnsicht`: Zoom und Mitte in
   Bildpixeln). Ziehen in einer Hälfte verschiebt beide, Mausrad rollt, Strg+Mausrad zoomt zum Zeiger, „+“/„−“ zoomen,
   „0“ passt ein, „1“ zeigt 100 %. Voreinstellung 100 % (Artefakte sieht man nur 1:1), ein Bild kleiner als die Hälfte
   steht mittig. Stufen wie die Leinwand (`canvas.ZoomStufen`), Ausschnitt bleibt im Bild. Ab 100 % nächster Nachbar,
   darunter verkleinert; gezeichnet wird je Hälfte nur der sichtbare Ausschnitt, auf Fenstergröße gebracht und je
   Ansicht und Kodierung gemerkt (kein Bild über die Grenze der GPU-Textur).
4. **Formate und Regler:** JPEG (Qualität 1–100, Voreinstellung `export.JPGQualitaet`), PNG mit Palette und GIF
   (Farben 2–256 und Dithering, `palette.Wahl` ohne feste oder gestrichene Farben — die bleiben der Exporttafel).
   WebP kommt mit Karte #479 dazu (ADR-0068 Punkt 2). SVG und PDF fehlen: sie sind keine Rasterkompression. Der Regler
   ist der Baustein der Leiste (`zeichneWertRegler` mit − / +); Tastatur: Pfeile ±1, Umschalt ±10, Ziffern tippen.
5. **Kodieren gedrosselt:** höchstens ein Kodieren zugleich, mit Zähler (`gen`) wie die Exporttafel. Ändert sich die
   Wahl während eines Laufs, startet nach seinem Ende genau ein neues mit der jüngsten Wahl; bis dahin bleibt das letzte
   Ergebnis stehen, die Größe ist als veraltet gekennzeichnet („…“). So folgt die rechte Hälfte dem Regler, ohne dass
   sich Läufe stapeln.
6. **Rendern geteilt:** Die Tafel bekommt ihr Bild über das eine Vorschau-Rendern des Fensters (`editor.vl`,
   `vorschauFuer`; ADR-0057 Nachtrag 4) — `vorschauTafeln` kennt drei Tafeln.
7. **Exportieren:** „Export…“ schließt die Tafel und öffnet den Dateidialog mit dem Filter des gewählten Formats
   (PNG mit Palette: Filter PNG). Geschrieben wird genau dieser Abzug mit genau dieser Wahl (`exportAuftrag`, wie die
   Exporttafel, ADR-0025 Nachtrag 5). Die Wahl merkt sich das Fenster getrennt von der Exporttafel.
8. **[S]-Pfad unverändert:** Die Tafel zeigt und schreibt nur den Abzug des aktuellen Stands mit allen Schwärzungen,
   wie Export und Drucken; kein Weg führt an `render.Bild` vorbei.
9. Kommandozeile, MCP und Export mehrerer bekommen nichts Neues.

## Folgen
- Speicher: zwei Vollbilder (gerendert und wieder gelesen) plus die Ausschnitte; für das größte erlaubte Bild rund
  2 × 256 MiB, wie Export und Drucken zusammen. Die Tafel gibt beim Schließen alles frei.
- Die Exporttafel bleibt, wie sie ist; Kodieren und Optionen teilen sich beide über `export.Kodiere`.
- Die Echtprobe mit dem Portal-Dialog gehört in die gebündelte Echtprobe am Sprintende.

## Nachtrag 1 (06.12.2026, Sitzungs-Kritik A, F-1548 bis F-1557)
1. **[S]-Pfad beim Export nach einer Tafel (F-1548):** Zwischen „Export…“ und der Antwort des Dateidialogs bleibt das
   Fenster bedienbar. Hat sich der Schwärzstand seit dem Abzug der Tafel geändert, rendert `exportFertig` frisch aus dem
   jetzigen Stand, mit der Wahl der Tafel; sonst bleibt es beim Bild der Tafel (geschrieben wird, was sie zeigte). Gilt
   für Export- und Web-Tafel. Punkt 8 oben ist damit erst vollständig.
2. Eine geänderte Wahl kodiert im selben Bild; die untere Zoomgrenze ist der
   Einpass-Zoom, wenn das Bild erst unter 25 % passt; Enter mit ungültigem Wert exportiert nicht; „Export…“ schließt die
   Tafel nur, wenn der Dialog auch kommt (sonst Meldung, Tafel bleibt) — auch in der Exporttafel (F-1549).
3. Berichtigungen: Der Regler ist ein eigener Baustein der Tafel ohne − / + (Punkt 4); Pfeile ±1, Umschalt ±10 und das
   Wertfeld ersetzen sie. Neben dem einen Kodieren der Wahl läuft je Öffnung einmal das Kodieren der Originalgröße
   (PNG), nach Schließen und Wiederöffnen kann ein Altlauf noch zu Ende laufen (Punkt 5). Der Speicher in „Folgen“
   rechnet den Puffer der Kodierung und einen Altlauf nicht mit; WebP verlustfrei braucht dazu rund 39 Byte je Pixel
   (F-1555, offen).
4. Offen: sehr niedrige Fenster (F-1553), Testlücken (F-1554).


## Nachtrag 2 (06.12.2026, Karte #483, F-1553, F-1554)
1. **Niedrige Fenster (F-1553):** Die Hälften der Web-Tafel sind mindestens `webMinHalbeDp` = 80 dp hoch. Braucht die
   Anordnung mehr, als das Fenster bietet, rollt der Inhalt zwischen Kopf und Fuß (`webMinHoehe`): nebeneinander (Tafel
   ab 640 dp breit) ab 322 dp, übereinander mit eigener Dithering-Zeile ab 480 dp. Mausrad außerhalb der Hälften,
   Bild↑/↓ und der Fokuswechsel rollen; über einer Hälfte verschiebt das Rad weiter das Bild, Strg+Rad zoomt. Kopf und
   Fuß mit den Knöpfen bleiben stehen. Gerollt wird in Inhaltskoordinaten, die Lagen `halb`, `rahmen`, `regler`
   enthalten den Rollversatz. Das kleinste Fenster 480 × 320 ist abgedeckt (`webexport_niedrig_test.go`).
2. **Testlücken (F-1554)** geschlossen in `webexport_luecken_test.go` und `internal/export/webp_grenzen_test.go`
   (Rad und Zoom in der Hälfte, Zoom unter 100 %, Ausschnitt aus Paletted/YCbCr mit Versatz, Fehlerzweige des
   Kodierens, Altlauf des Originals, Esc im Reglerzug, Sperre über den echten Weg, Rad über der Vorschau der
   Exporttafel; WebP mit Qualität ohne Metadaten, 1 × 1, ganz durchsichtig).

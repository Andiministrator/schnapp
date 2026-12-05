# ADR-0067: GIF-Export mit Farbreduktion

## Status
Akzeptiert (Claude Opus 5.5, 05.12.2026, Karte #457 in Sprint 15; Wunsch von Andi am 05.12.2026: „Anzahl wählen,
Farben festhalten oder streichen, Dithering an/aus“; „arbeite selbstständig und ziehe auch selbstständig karten usw.“).
Ergänzt ADR-0025 (Export, Nachträge 5 und 6: Exporttafel) und ADR-0011 (Fremdpakete).

## Kontext
GIF trägt höchstens 256 Farben und eine durchsichtige Farbe. Für Bildschirmfotos (Flächen, Schrift, wenige
Farbverläufe) reicht das oft, und eine kleine Palette macht die Datei klein — wenn man sieht, welche Farben bleiben.
Snagit und Bildprogramme bieten dafür die Zahl der Farben, Dithering und eine bearbeitbare Palette.

Die Standardbibliothek kann GIF schreiben (`image/gif`) und Fehler verteilen (`image/draw.FloydSteinberg`), wählt die
Palette aber nicht selbst (gif.Encode ohne Palette nimmt die feste Web-Palette `palette.Plan9`). Die Suche der
nächsten Farbe in `color.Palette.Index` ist linear; für ein 4K-Bild mit 256 Farben sind das rund 2·10⁹ Vergleiche.

## Entscheidung
1. **Format GIF** als fünfter Exportfilter hinter PDF (Index 4; die Indizes der übrigen bleiben), Endung `.gif`,
   MIME `image/gif`. Gilt überall, wo ein Format gewählt wird: Exporttafel, Dateidialog, Export mehrerer (Wahl „gif“),
   `--export`/`--output`/MCP über die Endung. Eine Seite, keine Animation.
2. **Palette selbst gerechnet** in einem eigenen Paket `internal/palette` ohne Gio und ohne Fremdpaket:
   - **Durchsichtig:** Pixel mit Deckung unter 50 % werden durchsichtig, die übrigen deckend (GIF kennt nur ganz oder
     gar nicht). Gibt es durchsichtige Pixel, belegt die durchsichtige Farbe einen Platz der Palette (zählt mit).
   - **Automatisch:** Median-Cut über die deckenden Pixel (Kasten mit der größten Spannweite am Median teilen, Farbe
     eines Kastens = Mittel seiner Pixel). Große Bilder werden in festem Raster ausgedünnt (höchstens rund 10⁶ Proben),
     damit das Ergebnis für dasselbe Bild dasselbe ist.
   - **Festhalten:** festgehaltene Farben stehen immer in der Palette und zählen mit; der Median-Cut füllt den Rest.
   - **Streichen:** gestrichene Farben fallen aus dem Ergebnis des Median-Cut (jede Farbe der Palette, die einer
     gestrichenen bis auf 6 Stufen je Kanal gleicht); die Palette wird dadurch kleiner, nicht neu aufgefüllt — „diese
     Farbe nicht“ heißt, ihre Pixel gehen an die nächste verbleibende. Festhalten geht vor Streichen.
   - **Zuordnung:** ohne Dithering die nächste Farbe (euklidisch in sRGB), je vorkommender Farbe einmal gerechnet und
     gemerkt; mit Dithering Floyd–Steinberg (eigene Schleife), die nächste Farbe über eine Tabelle mit 6 Bit je Kanal,
     bei Bedarf gefüllt.
3. **Zahl der Farben** 2 bis 256, Voreinstellung 256; **Dithering** an/aus, Voreinstellung **aus** (Bildschirmfotos
   sind meist Flächen: Dithering rauscht dort und macht die Datei größer). `--export`, MCP und Export mehrerer nehmen
   die Voreinstellung.
4. **Exporttafel:** Bei GIF zeigt sie die Zeilen „Colors“ (Zahl, tippen oder ↑/↓, Umschalt ±10) und „Dithering“
   (Off/On) und darunter die Palette als Farbfelder. Ein Klick auf ein Feld schaltet reihum: festhalten (Schloss) →
   streichen (Kreuz) → wieder frei. Ein Klick in die Vorschau hält die Farbe des Pixels darunter fest (Pipette).
   Höchstens 32 Farben je Liste. Die Vorschau zeigt das reduzierte Bild, die Dateigröße das kodierte GIF.
   Wahl, festgehaltene und gestrichene Farben merkt das Fenster bis zum Schließen, wie die Qualität des JPEG.
5. **PNG mit Palette** (Karte #456) nimmt später dieselbe Palette (`internal/palette`); hier nicht.

## Folgen
- Kein Fremdpaket; `image/gif` und eigener Code (ADR-0011).
- Die Reduktion kostet Zeit nach dem Rendern: ohne Dithering ein Merker je vorkommender Farbe, mit Dithering eine
  Tabelle mit 2¹⁸ Einträgen. Gemessen (`TestReduziereZeit`): ein 4K-Bild mit lauter verschiedenen Farben rund 1,6 s
  mit und ohne Dithering; Bildschirmfotos mit wenigen Farben deutlich weniger. Fortschritt meldet `saveprogress.Puls`
  je Zeile.
- Die Farbfelder sind auch per Tastatur erreichbar (Tab auf die Palette, Pfeile wählen, Leertaste schaltet).
- Halbdurchsichtige Kanten (Schatten, Kantenglättung auf durchsichtigem Grund) werden hart; das ist die Grenze von GIF.

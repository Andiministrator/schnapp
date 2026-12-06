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

## Nachtrag 1 (06.12.2026, Sitzungs-Kritik sk2-b, F-1538 bis F-1546)
1. **Palette aus der Berechnung (F-1538):** Die Tafel zeigt die Palette, die `palette.Berechne` liefert
   (`export.Optionen.PaletteAus`), nicht die Farbtabelle des wieder gelesenen GIF — `image/gif` füllt sie bis zur
   nächsten Zweierpotenz mit Schwarz auf.
2. **Feste Plätze (F-1539, präzisiert Punkt 4):** Jede Farbe behält ihren Platz unter den Feldern, solange sie in der
   Palette, festgehalten oder gestrichen ist; neue Farben füllen frei gewordene Plätze (`ordnePalette`). So trifft
   „Klick, noch einmal, ein drittes Mal“ an derselben Stelle dieselbe Farbe. Festgehaltene Farben stehen immer als Feld
   da, auch wenn die Zahl der Farben sie nicht mehr fasst.
3. **Festhalten und Streichen je Aufnahme (F-1541, ändert Punkt 4 „merkt das Fenster“):** Die Listen gelten für das
   Dokument und seinen Schwärzstand, für die sie entstanden; der Wechsel der Aufnahme oder eine neue Schwärzung leert
   sie beim nächsten Öffnen der Tafel (`listenStand`). Zahl der Farben und Dithering merkt das Fenster weiter. Sonst
   trügen Farbwerte einer anderen Aufnahme oder eines inzwischen geschwärzten Bereichs in die Palette der Datei
   (Kernprinzipien 2 und 3).
4. **Zuordnung (F-1540, F-1542, ersetzt den Merker und die 6-Bit-Tabelle aus Punkt 2):** Je Zelle von 4×4×4 Farbstufen
   werden einmal die Farben bestimmt, die für irgendeine Farbe der Zelle die nächste sein können; jede Farbe sucht nur
   unter ihnen, genau, mit und ohne Dithering. Fehler werden symmetrisch gerundet. Bleibt nach dem Streichen keine
   deckende Farbe, kommt Schwarz dazu (sonst würde alles durchsichtig). Gemessen: 32768×2100 mit zufälligen Farben
   rund 3,4 s ohne und 4,5 s mit Dithering (vorher 26,5 s ohne), 4K rund 2,6 s.
5. **Kein Fortschritt aus der Vorschau (F-1545):** Das Kodieren meldet keinen Fortschritt des Speicherns.
6. **Tastatur (F-1544):** ↑/↓ springen eine Reihe der Farbfelder, Pos1/Ende an die Enden. Bei PNG schaltet ein zweiter
   Klick auf „Colors“ zwischen allen Farben und der Palette; erst eine gültige Zahl schaltet die Palette an.
7. **Offen (F-1543), erledigt in Nachtrag 2:** In niedrigen Fenstern fielen Farbfelder und Angaben aus der Tafel.

## Nachtrag 2 (06.12.2026, Karte #482, F-1543)
1. **Der Inhalt der Exporttafel rollt (löst Nachtrag 1 Punkt 7):** Wie die Einstellungstafel und die Übersicht F1
   (ADR-0031 Nachtrag 10) rollt der Bereich zwischen Kopf und Fuß, wenn er nicht in die Tafel passt: Mausrad, Bild
   auf/ab, Balken rechts; Kopf und Fuß mit „Cancel“ und „Export…“ bleiben stehen. Die Rechnung teilen sich die Tafeln
   über `tafelrollen.go`. Der Vorschaukasten rollt mit (eine eigene Rollfläche nur für die rechte Spalte war nicht
   nötig: die Widerlegungsbedingung des Findings trifft nicht zu); sein Kasten schrumpft in niedrigen Fenstern bis auf
   96 dp.
2. **Höhe gemessen statt geschätzt:** Die Tafel ist so hoch wie ihr Inhalt, höchstens das Fenster minus 16 dp. Die
   Pauschale von 150 dp für die Angaben entfällt: `exportRechtsHoehe` misst Wahlfelder, Farbfelder und jede Angabe mit
   demselben Text und derselben Breite wie das Zeichnen (`exportAngaben` ist die gemeinsame Liste), so reicht die Höhe
   auch bei PNG mit Palette.
3. **Fokus rollt ins Bild:** Das Wahlfeld mit Tastaturfokus und das fokussierte Farbfeld melden ihre Lage
   (`rollZustand.fokus`); nur ein Fokuswechsel rollt, das Mausrad wird nicht bekämpft. Klicks rechnen den Versatz des
   letzten Zeichnens ein (`exportTafel.rollGez`); `rahmen`, `felderR` und `bildR` sind echte Fensterlagen.
4. **Tasten:** Bild auf/ab rollen seitenweise; Pfeile, Pos1 und Ende gehören weiter den Wahlfeldern und Farbfeldern.
5. **Grenze:** Unter etwa 240 dp Fensterhöhe ist die Tafel selbst 240 dp hoch und ragt über das Fenster hinaus
   (unverändert); die Zusage gilt ab 420 dp, geprüft bis 300 dp.
Tests `internal/ui/exporttafel_rollen_test.go`, Mutanten `scripts/mutanten/exporttafel-rollen.json` (ER1–ER10).

# ADR-0068: Exportformate fürs Web — PNG mit Palette, WebP, AVIF

## Status
Akzeptiert (Claude Opus 5.5, 05.12.2026, Karte #456 in Sprint 15; Wunsch von Andi am 05.12.2026, Recherche in
`knowledge/sources-visited.md`; „arbeite selbstständig und ziehe auch selbstständig karten usw.“). Ergänzt ADR-0025
(Export), ADR-0067 (GIF, Palette) und ADR-0011 (Fremdpakete).

## Kontext
Bildschirmfotos landen oft im Web (Doku, Tickets, Chats). Kleinere Dateien bringen dort mehr als bei PNG/JPEG:
- **PNG mit Palette** (PNG-8, Farbtyp 3 mit `tRNS`) ist für Flächen und Schrift oft halb so groß wie PNG mit 32 Bit
  und überall lesbar. `image/png` schreibt ein `*image.Paletted` schon so; die Palette rechnet seit ADR-0067
  `internal/palette`.
- **WebP** wird von rund 96 % der Browser gelesen. Verlustfreies WebP (VP8L) gibt es in reinem Go von mehreren
  Gemeinschaftsprojekten (u. a. HugoSmits86/nativewebp, deepteams/webp, lEx0/gowebp), verlustbehaftetes (VP8) nur
  bei deepteams/webp; Reife, Lizenz und Tests sind ungeprüft.
- **AVIF** (rund 93–95 %) gibt es ohne cgo nur als WASM (gen2brain/avif: libavif und aom unter wazero), wie
  schnapp-ocr tesseract einbindet (ADR-0035 Nachtrag 1); ein Kodierer in reinem Go ist unfertig.
- **JPEG XL** lesen bisher nur wenige Browser.

## Entscheidung
1. **PNG mit Palette jetzt:** In der Exporttafel bekommt PNG die Zeile „Colors“ mit „All“ (Voreinstellung, 32 Bit wie
   bisher) oder 2 bis 256; mit einer Zahl gelten Dithering und die Farbfelder wie beim GIF (ADR-0067 Punkt 4) — eine
   Wahl für beide Formate. Geschrieben wird ein `*image.Paletted` über `image/png` (`export.Optionen.PNGPalette`).
   Durchsichtig wie beim GIF: unter 50 % Deckung durchsichtig, sonst deckend. `--export`, `--output`, MCP und Export
   mehrerer bleiben bei PNG mit allen Farben (kein Schalter auf der Kommandozeile).
2. **WebP als eigene Karte:** verlustfrei und verlustbehaftet über ein Paket in reinem Go, nachdem eins geprüft ist:
   Lizenz verträglich mit GPL-3.0-or-later, gepflegt, eigene Tests, Ausgabe von `golang.org/x/image/webp` und `dwebp`
   gelesen, Fuzz-Lauf ohne Absturz, Laufzeit für 4K unter dem Zeitversprechen. Besteht keins, ein eigener
   VP8L-Kodierer (nur verlustfrei). Formatfilter `.webp` hinter GIF.
3. **AVIF als eigene Karte, später:** über WASM wie schnapp-ocr (eigenes Programm oder Modul, damit das Wurzelmodul
   keine Laufzeit von mehreren MiB trägt); erst nach WebP.
4. **JPEG XL** wird beobachtet, nicht umgesetzt.

## Folgen
- Kein neues Fremdpaket mit dieser Karte; die Prüfung für WebP steht in ihrer Karte.
- PNG mit Palette verliert Halbdurchsichtiges (wie GIF); die Tafel nennt es in der Angabe.

## Nachtrag 1 (06.12.2026, Karte #479): WebP über deepteams/webp
Geprüft nach Punkt 2 (Messung in `tmp/s15/479/`, nicht versioniert; Modulversionen über den Go-Modulproxy):
- **deepteams/webp v1.2.9** (MIT, verträglich mit GPL-3.0-or-later; keine Abhängigkeiten, kein cgo im Paket — cgo nur
  in Vergleichsprogrammen unter `testc/`, die nicht eingebunden werden; letzte Version 10.11.2026): eigene Tests aller
  Pakete grün; je 45 s Fuzz von `FuzzEncodeLossless`, `FuzzEncodeLossy`, `FuzzRoundtrip` ohne Befund. Auf einem
  synthetischen Bildschirmfoto (Flächen, Glyphen, Foto-Ausschnitt, halbdurchsichtige Fläche): verlustfrei 4K in
  0,94 s, 67 % der PNG-Größe, von `golang.org/x/image/webp` gelesen ohne ein abweichendes Pixel; verlustbehaftet
  Qualität 75 in 0,63 s, 27 % der PNG-Größe, ebenfalls lesbar. `dwebp` ist auf dem Rechner nicht installiert; der
  Lesetest mit libwebp läuft in der CI (Paket `webp` der Distribution) oder entfällt mit Begründung im Test.
- **HugoSmits86/nativewebp v1.3.0** (MIT, nur verlustfrei): 4K in 2,4 s, 75 % der PNG-Größe — langsamer und größer.
- **lEx0/gowebp**: ohne Versionsstand (Pseudo-Version), nicht weiter geprüft.

Entscheidung:
1. WebP über `github.com/deepteams/webp` (ADR-0011: spürbarer Nutzen — kein eigener VP8/VP8L-Kodierer, beide
   Arten). Das Paket meldet beim Laden einen WebP-Leser bei `image` an; Schnapp ruft `image.Decode` nirgends
   generisch auf, die Anmeldung öffnet also keinen neuen Lesepfad.
2. Format `export.WEBP` als sechster Filter (Index 5, `.webp`, `image/webp`); Kommandozeile, MCP und Export mehrerer
   schreiben **verlustfrei** (wie PNG ohne Schalter). In der Exporttafel die Zeile „Quality“ mit „Lossless“
   (Voreinstellung) oder 1 bis 100, wie „Colors“ beim PNG; Halbdurchsichtiges bleibt erhalten (Alpha verlustfrei).
3. In der Web-Tafel (ADR-0069) zwei Formate: „WebP“ (Qualität 1–100) und „WebP lossless“ (ohne Regler).
4. Grenze: Der Kodierer liest das Bild vormultipliziert. Ein halbdurchsichtiges Pixel kann deshalb auch verlustfrei in
   seiner Farbe um eine Stufe abweichen (vormultipliziert ist es gleich, sichtbar also nicht); deckende Pixel stimmen
   genau (`TestWebPVerlustfrei`).

## Nachtrag 2 (06.12.2026, Sitzungs-Kritik B, F-1551, F-1555 bis F-1557)
1. **Grenze:** WebP fasst höchstens 16383 Pixel je Seite. Darüber meldet der Export `export.ErrWebPZuGross` mit einem
   übersetzten Text, statt des rohen Fehlers des Kodierers (F-1551).
2. **Speicher (offen, F-1555):** verlustfrei rund 39 Byte je Pixel (8000² ≈ 2,5 GiB, 6 s), mit Qualität rund 10 Byte je
   Pixel. Eine Pixelgrenze oder ein Budget ist noch zu entscheiden.
3. **Berichtigung zu Nachtrag 1 Punkt 1:** Schnapp ruft `image.Decode` nicht selbst auf, aber Gio tut es für
   Bitmap-Glyphen von Schriften; Overlay und Bestätigungsdialog laden Systemschriften. Die angemeldeten WebP-Leser
   (deepteams/webp, golang.org/x/image/webp) sind darüber mit einer untergeschobenen Schrift erreichbar (F-1556, offen).
4. **Berichtigung zur Art des Pakets:** deepteams/webp ist Go mit Assembler (SSE2/AVX2/NEON, 26 Dateien) und `unsafe` an
   zwei Stellen, ohne cgo; der Race-Detektor sieht den Assembler nicht. Die Lizenzdatei enthält neben MIT die
   BSD-3-Clause von libwebp (Tabelle in `THIRD-PARTY-LICENSES/README.md` nachgezogen).


## Nachtrag 3 (06.12.2026, Karte #484, F-1555, F-1556)
1. **Speicher (F-1555):** gemessen mit `TestWebPSpeicher` (`SCHNAPP_MESSUNG=1`, Bildschirmfoto-ähnliches Bild):
   verlustfrei rund 28 Byte je Pixel (2000² 114 MiB in 0,5 s, 4000² 429 MiB in 2,3 s, 8000² 1,7 GiB in 11 s), mit
   Qualität 75 rund 6 Byte je Pixel (8000² 354 MiB in 1 s). Das liegt weit über dem Rendern selbst (4 Byte je Pixel).
   Entscheidung: eine **Pixelgrenze** statt eines Budgets, damit der Kodierer höchstens rund 1 GiB belegt —
   verlustfrei `export.MaxWebPPixelVerlustfrei` = 2^25 (33,5 Mpx, fasst 8K UHD 7680 × 4320), mit Qualität
   `export.MaxWebPPixel` = 2^27 (134 Mpx). `export.WebPPasst` prüft beides samt 16383 je Seite, darüber meldet jeder
   Exportweg `ErrWebPZuGross` vor dem Kodieren, ohne ein Byte zu schreiben; die Fußzeile nennt beide Grenzen. Die
   Tafeln kodieren beim Durchblättern also höchstens bis zu dieser Größe.
2. **Bildleser über Schriften (F-1556):** Overlay und Bestätigungsdialog setzen wie der Editor `text.NoSystemFonts()`;
   sie zeigen nur eigene Texte und brauchen keine Systemschriften. Damit lädt keine Oberfläche Schnapps eine fremde
   Schrift, und Gios `image.Decode` für Bitmap-Glyphen erreicht nur die eingebauten Go-Schriften (ohne Bitmaps).
   `TestShaperOhneSystemschriften` hält jeden Text-Setzer in `internal/ui` dabei.
3. **Nach der Sitzungs-Kritik (F-1560, F-1561):** `export.Kodiere` prüft die Grenze schon vor dem Rendern, wenn kein
   fertiges Bild übergeben wird (`--export`, `--output`, MCP `export`, Export mehrerer; `d.AusgabeGroesse()`, Naht
   `renderBild`, Test `TestWebPGrenzeVorDemRendern`). Kommandozeile (`schreibFehler`, übersetzt) und MCP
   (`mcpSchreibFehler`, englisch) nennen die drei Grenzen (`TestWebPGrenzeGemeldet`). Bei `--output` ist die Aufnahme
   dann nicht abgelegt (wie bei jedem Schreibfehler mit `--output`).
4. **Offen (F-1568):** Die Messung mit einem Rauschbild (`TestWebPSpeicher`, 2000²) ergab verlustfrei rund 100 Byte je
   Pixel, mit Qualität rund 24. Die Grenze von Punkt 1 hält die 1 GiB also nur für bildschirmfotoartige Inhalte; für
   fotoartige wären es an der Grenze über 3 GiB. Entschieden in Nachtrag 4.

## Nachtrag 4 (06.12.2026, Karte #492, F-1568)
1. **Niedrigere feste Grenze:** verlustfrei `export.MaxWebPPixelVerlustfrei` = 2^23 (8,4 Mpx, fasst 4K UHD
   3840 × 2160), mit Qualität `export.MaxWebPPixel` = 2^25 (33,5 Mpx, fasst 8K UHD). Gemessen mit einem Rauschbild genau
   an den Grenzen (`TestWebPSpeicher`): verlustfrei 4096 × 2048 523 MiB (65 Byte je Pixel), mit Qualität 75
   8192 × 4096 769 MiB (24 Byte je Pixel). Damit hält die Grenze rund 1 GiB für jeden Inhalt.
2. **Verworfen:** eine Grenze nach Bildinhalt (Schätzung vor dem Kodieren braucht einen eigenen Durchlauf über das Bild
   und bleibt eine Schätzung) und ein gemeinsames Budget (der Kodierer liegt außerhalb von `render.Pruefe`). Die feste
   Grenze ist einfach, vorab prüfbar und in allen Meldungen nennbar.
3. **Folge:** Zwei 4K-Monitore oder ein 5K-Bild gehen verlustfrei nicht mehr als WebP; mit Qualität oder als PNG
   weiterhin. Meldungen, Anleitung und `docs/agents.md` nennen 8 bzw. 33 Megapixel (abgerundet).

## Nachtrag 5 (06.12.2026, Sprint-Abschluss 15, Kritik A-2 und A-5, F-1570, F-1573)
1. **Eine Grenze für jede Qualität:** Nachtrag 4 Punkt 1 („hält rund 1 GiB für jeden Inhalt“) galt nur für die
   gemessenen Fälle. Die Kritik maß an 2^25 mit Qualität bis 3,2 GiB (Qualität 75 mit unruhigem Alphakanal, den der
   Kodierer verlustfrei neben den Farben schreibt) und 1,4 GiB (Qualität 100). Seitdem gilt `export.MaxWebPPixel` =
   2^23 (8,4 Mpx, 4K UHD) für verlustfrei und mit Qualität; `export.MaxWebPPixelVerlustfrei` entfällt, `WebPPasst`
   übergeht die Qualität. Gemessen an 4096 × 2048 mit Rauschen in Farben bzw. Farben und Alpha bei Qualität 0, 1, 75,
   100: in Einzelläufen 520 bis 560 MiB (`TestWebPSpeicher`); der schlechteste gemessene Wert der Kritik (rund 100 Byte je Pixel)
   ergäbe dort rund 840 MiB. Meldungen nennen nur noch Seite und Megapixel.
2. **Tafeln:** Liegt das gerenderte Bild über der Grenze, bieten Export- und Web-Tafel „Export…“ für WebP nicht an
   (`webpZuGross` in `bereit`), statt erst nach dem Dateidialog zu scheitern.
3. **Kommandozeile und MCP** (Kritik A-4, F-1572): Sie schreiben WebP nur verlustfrei; eine Aufnahme über der Grenze
   scheitert erst nach der Aufnahme (bei `--output` ist sie dann nicht abgelegt, Nachtrag 3 Punkt 3). Das bleibt so;
   `docs/agents.md` nennt den Ausweg `.png`.


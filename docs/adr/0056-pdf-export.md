# ADR-0056: PDF-Export — eigener kleiner Schreiber, eine Seite mit dem gerenderten Bild

## Status
Akzeptiert (Claude Opus 5.5, 29.11.2026, Karte #339 in Sprint 14; Vorschlag Claude, von Andi am 25.11.2026 übernommen;
29.11.: „arbeite selbstständig und ziehe auch selbstständig karten usw.“). Ergänzt ADR-0025 (Export, A-50: „PDF folgt“)
und ADR-0055 (Export mehrerer). Grundlage für das Drucken (Karte #327).

## Kontext
Der Export kennt PNG, JPG und SVG. Ein PDF ist das übliche Format zum Weitergeben an Leute, die „ein Dokument“ wollen,
und der Weg zum Drucken: Das Druck-Portal (`org.freedesktop.portal.Print`) nimmt einen Deskriptor auf ein PDF.

Wege:
- **Fremdpaket** (gofpdf — archiviert, gopdf, pdfcpu — groß): können Schrift, Vektoren, Seiten. Für ein Bild auf einer
  Seite brauchen wir davon nichts; jedes bringt Metadaten (Producer, CreationDate), die wir abschalten müssten
  (Kernprinzip 3), und ADR-0011 verlangt spürbaren Nutzen.
- **Eigener Schreiber**: Ein PDF mit einer Seite und einem Bild sind sechs Objekte (Katalog, Seitenbaum, Seite, Inhalt,
  Bild, Maske) und eine Querverweistabelle, rund 200 Zeilen mit `compress/zlib` aus der Standardbibliothek.
- **Vektor-PDF** (Beschriftungen als Pfade, Text als Schrift): schärfer beim Zoomen, aber ein zweiter Renderer neben
  `render` und dem SVG-Export, mit Schrifteinbettung. Nicht jetzt.

## Entscheidung
1. **Paket `internal/pdf`**, eigener Schreiber ohne Fremdpaket: `pdf.SchreibeBild(w, bild, seite)` schreibt PDF 1.4
   mit genau einer Seite. Das Bild ist ein Image-XObject `DeviceRGB`, 8 Bit, `FlateDecode`; ist es nicht ganz deckend,
   trägt ein zweites XObject (`DeviceGray`) die Deckung als `SMask`. Unvormultiplizierte Werte (wie PNG).
2. **Keine Metadaten** (Kernprinzip 3): kein `/Info`, kein XMP, keine `/ID`, kein Producer, kein Datum. Die Datei ist
   bei gleichem Bild bytegleich (prüfbar, keine Spur des Rechners).
3. **Seitengröße.** Export: die Seite ist so groß wie das Bild bei 96 dpi mal `document.KantenFaktor` (ein
   4K-Bildschirmfoto mit Faktor 2 wird so groß wie dasselbe Bild in Full HD; 1 px = 0,75 pt / Faktor), ohne Rand.
   Für das Drucken (#327) gibt es `pdf.Seite` mit fester Größe (`pdf.A4`; andere Papiere und die Ausrichtung liefert der Druckdialog, `ui.druckSeite`) und Rand; das Bild wird
   eingepasst und zentriert, nie vergrößert über 96 dpi hinaus. Grenzen: PDF-Seiten dürfen höchstens 14 400 pt lang sein
   (Acrobat-Grenze, ISO 32000 Anhang C); ein längeres Bild wird auf diese Seite verkleinert (UserUnit nicht genutzt).
4. **Inhalt wie PNG:** gerendert von `render` (`export.Schreibe` mit `Format PDF`), also mit endgültigen Schwärzungen,
   ohne Arbeitsdaten. Transparenz bleibt (Maske), der Spalt einer Stauchnaht ist durchsichtig wie im PNG.
5. **Einbindung:** `export.PDF` (Endung `.pdf`, `application/pdf`) als vierter Filter im Export-Dialog (Index 3, die
   Indizes von PNG/JPEG/SVG bleiben), als Wahl „PDF document“ im Export mehrerer (ADR-0055) und für `--export=ZIEL.pdf`
   und MCP `export` (Endung). Das Budget gilt wie beim PNG.
6. **Prüfung:** Tests lesen das eigene PDF zurück (Querverweise zeigen auf `n 0 obj`, Längen stimmen, Bildstrom
   entpackt = Pixel), dazu, wo vorhanden, `pdftoppm` als fremder Leser (Test überspringt ohne; in der CI installiert).

## Nachtrag 1 (29.11.2026): nach der Kritik (Fable, Commit f81ecde, F-1172 bis F-1177)
- **Faktor des Originals (K-1):** Die Seitengröße folgt `document.KantenFaktor(d.OriginalGroesse())`, nicht dem durch
  die Ansicht gedeckelten `d.KantenFaktor()` (der hält nur die Bandhöhe der Naht klein). Ein schmaler Zuschnitt einer
  4K-Aufnahme behält so die Dichte; vorher sprang die Seite bei kurzer Seite unter 256 px auf das Doppelte.
- **Mindestseite (K-3):** 3 pt je Seite (ISO 32000-1 Anhang C); ein kleineres Bild steht zentriert darauf.
- **Maske nur bei Bedarf (K-4):** erst geprüft, ob ein Pixel nicht deckend ist, dann gepackt.
- **Seite geprüft (K-5):** nur Breite oder nur Höhe, negative, NaN- oder unendliche Werte, ein Rand ohne Fläche: Fehler.
- **Tests (K-2):** feste Seite mit Rand im echten PDF (qpdf, pdftoppm), Schreibfehler an jeder Stelle, langsamer Weg
  und Teilbild, Trailer und Eintrag 0; Filter 3 im Editor; Mutanten PD14–PD29. Fremde Leser in Punkt 6: `pdftoppm` und
  `qpdf --check`.
- **Texte (K-6):** Hinweis bei zu vielen Lupenpixeln nennt PDF; `docs/agents.md`: PDF behält die Transparenz (Maske).

## Erwogene Alternativen
- Fremdpaket (oben): verworfen nach ADR-0011.
- **JPEG im PDF (`DCTDecode`)**: kleiner bei Fotos, aber Bildschirmfotos sind meist Flächen und Text, dort ist Flate
  kleiner und verlustfrei; verworfen.
- **Vektor-PDF**: später, eigene Karte, wenn jemand es vermisst.

## Konsequenzen
- Neue Texte: Filtername „PDF document“.
- `TestSVGWieEingecheckt`/Formattests unberührt; das PDF ist kein Arbeitsformat und trägt keine `snAP`-Daten.
- Drucken (#327) baut auf `pdf.SchreibeBild` mit `pdf.Seite` auf.

## Hinweis (30.11.2026): Ausgabeskala (ADR-0059 Nachträge 3 und 4)

Punkt 3 bezieht sich auf die **Ansicht**: Die Seite ist so groß wie die Ansicht bei 96 dpi mal Faktor des Originals.
Hat das Dokument eine Ausgabeskala, trägt das PDF das skalierte Bild, und die Auflösung wächst mit der wirksamen Skala
(`document.Dokument.AusgabeFaktor`); die Seitengröße bleibt.

## Hinweis (30.11.2026): Bildeffekte (ADR-0060)

Mit Bildeffekten (Rahmen, Schlagschatten) gilt die Effektgröße statt der Ansicht, siehe ADR-0060 Punkte 4 bis 6 und
Nachtrag 1.

## Nachtrag 2 (08.12.2026, ADR-0077, QA Q-1): `/Info` und XMP nur mit „Include metadata“

Punkt 2 gilt weiter für jedes PDF ohne das Kästchen „Include metadata“ (Drucken, `--export`, MCP, Export ohne Haken).
Mit dem Kästchen schreibt `pdf.SchreibeBildMit` `/Info` (Titel, Autor, Thema, Schlagworte) und einen XMP-Strom
`/Metadata`, weiterhin ohne Producer, Datum und `/ID` (ADR-0077 Punkt 5).

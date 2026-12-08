# ADR-0077: Angaben zum Bild und Metadaten im Export

## Status
Akzeptiert (Andi, 06./07.12.2026: „ok, so machen“, E-29; aufgeschrieben und in den Einzelheiten entschieden von
Claude Opus 5.5 am 08.12.2026, Karte #487). Ergänzt ADR-0008 (Dateiformat), ADR-0025 (Export), ADR-0056 Punkt 2
(PDF ohne Metadaten) und ADR-0018 (Einstellungen). Kernprinzip 3 gilt weiter.

## Kontext
Exporte schreiben bisher keine Metadaten. Das sichert Kernprinzip 3 ab, lässt aber keinen Weg, Titel, Urheber oder
Rechte mitzugeben. Andi hat am 06.12.2026 gefragt, ob eine Option zum Entfernen der Metadaten fehlt und ob es einen
Editor dafür gibt. E-29 legt den Rahmen fest:
1. Angaben je Bild in der Arbeitsdatei, gepflegt in der Tafel „Properties…“.
2. Ein Kästchen „Include metadata“ in Export- und Web-Tafel, Voreinstellung aus.
3. Geschrieben wird je Format in der üblichen Form.
4. Vorgaben für Autor und Copyright kommen aus `settings.ini`.

Kamera- und Fotodaten eines geöffneten JPEG fallen weiter weg. Der Autor kommt nur aus der Einstellung.

## Entscheidung
1. **Angaben im Dokument.** `document.Eigenschaften` (der Name `Angaben` steht schon für das Laden) hat die Felder Titel, Autor, Copyright und Beschreibung und gehört zum
   Dokument, nicht zu den Dateiangaben der Bibliothek. Damit gelten Rückgängig, die Markierung „ungesichert“, die
   Rettungskopie (sie schreibt und liest die Angaben mit) und der Export ohne Umweg über die Datei. Ändern geht nur über einen Befehl mit Verlaufseintrag.
   - Grenzen: Titel, Autor und Copyright je höchstens 200 Zeichen in einer Zeile, Beschreibung höchstens 2000 Zeichen
     mit Zeilenumbrüchen.
   - Steuerzeichen (außer dem Umbruch in der Beschreibung) und Leerraum am Rand fallen beim Setzen weg.
   - Die Schlagworte bleiben, was sie sind: Dateiangaben, gepflegt in der Bibliothek (ADR-0016). In den Export kommen
     die Schlagworte der Arbeitsdatei, die der Editor gerade zeigt, gelesen beim Exportieren. Die Tafel zeigt sie
     nicht. Abweichung von E-29 Punkt 1: Eine zweite Stelle zum Bearbeiten der Schlagworte gäbe zwei Wahrheiten, ein
     Speichern im Editor und ein Ändern in der Bibliotheksansicht überschrieben einander.
2. **Arbeitsdatei, Format 15.** `s:meta` trägt dazu die Attribute `s:titel`, `s:copyright` und `s:beschreibung`;
   `s:autor` gibt es schon. Der Autor kommt beim Schreiben aus dem Dokument. `Metadaten.Autor` bleibt nur zum Lesen
   für den Index. `s:format="15"` steht genau dann in der Datei, wenn eines der drei neuen Attribute dasteht
   (Regel 12.7). Ein älterer Leser meldet die Datei dann als neuer statt als beschädigt. Leser prüfen die Grenzen aus
   Punkt 1; eine Überschreitung heißt beschädigt.
3. **Vorgaben:** `[general] author` und `[general] copyright` in `settings.ini` (leer: nichts). Sie gelten nur für eine
   neue Aufnahme, nicht für eine geöffnete Datei, und kommen nie aus dem Benutzer- oder Anmeldenamen.
4. **Tafel „Properties…“** im Menü Datei (nicht in der Übersicht F1, F-705). Sie ist modal wie die Größentafel und hat
   vier Felder und die Knöpfe „Cancel“ und „Apply“. Bedienung:
   - Tab und die Pfeiltasten wechseln das Feld, ebenso ein Klick in ein Feld.
   - Enter übernimmt, Umschalt+Enter macht in der Beschreibung einen Umbruch, Esc schließt.
   - Die Felder hängen an und löschen am Ende, wie die übrigen Felder der Tafeln. Sie nehmen nicht mehr als die
     Grenze aus Punkt 1 an.
   - Einfügen aus der Zwischenablage gibt es dort nicht; für feste Werte gelten die Vorgaben aus Punkt 3.
   - „Apply“ setzt die Angaben als einen Schritt im Verlauf, wenn sich etwas geändert hat.
5. **Export:** In Export- und Web-Tafel stehen links in der Fußzeile das Kästchen „Include metadata“ (Voreinstellung
   aus, für das Fenster gemerkt, nicht in `settings.ini`) und der Knopf „Properties…“. In der Fußzeile verändern sie
   die Höhe des Inhalts nicht, sonst rollte die Exporttafel schon in einem 900 dp hohen Fenster. Ist die Tafel zu
   schmal für den Knopf, fällt er weg; die Tab-Folge übergeht ihn, und das Menü Datei bleibt. Der Knopf öffnet die
   Tafel aus Punkt 4 über der Exporttafel; danach hat die Exporttafel wieder den Fokus. Der Export nimmt die Angaben beim Schreiben der Datei, auch solche, die während des Dateidialogs geändert
   wurden (Nachtrag 1). Die Größenangabe der Vorschau zählt sie nicht mit: meist wenige hundert Byte, mit langer
   Beschreibung (sie steht je nach Format zweimal in der Datei) und vielen Schlagworten bis rund 70 KB.
   - Ist das Kästchen aus oder sind alle Angaben und Schlagworte leer, ist der Export Byte für Byte wie bisher.
   - Ist es an, schreibt der Export nur diese fünf Angaben. Nie stehen dort Pfade, Rechner-, Benutzer- oder
     Programmnamen, Zeiten oder Geräte (Kernprinzip 3, `docs/format.md` Abschnitt 13).
   - Die Formen je Format:
     - **PNG:** `iTXt` mit den Schlüsselwörtern `Title`, `Author`, `Copyright` und `Description` (unkomprimiert, UTF-8),
       dazu `iTXt` `XML:com.adobe.xmp` mit XMP. Beides steht direkt hinter `IHDR`.
     - **JPEG:** APP1 mit EXIF (IFD0: `ImageDescription`, `Artist`, `Copyright`, UTF-8) und APP1 mit XMP, direkt hinter
       SOI bzw. hinter einem APP0.
     - **WebP:** XMP und EXIF über die Optionen des Kodierers (VP8X).
     - **PDF:** `/Info` mit `/Title`, `/Author`, `/Subject` (Beschreibung) und `/Keywords` (UTF-16BE mit BOM), dazu ein
       XMP-Strom `/Metadata` im Katalog. Das ist eine Ausnahme von ADR-0056 Punkt 2, nur mit dem Kästchen. Weiterhin gibt
       es keinen Producer, kein Datum und keine `/ID`.
     - **GIF:** eine Comment Extension, eine Zeile je Angabe („Title: …“).
     - **SVG:** `<title>`, `<desc>` und `<metadata>` mit RDF/Dublin Core. Der Namensraum von Schnapp bleibt draußen.
   - Im XMP stehen nur `dc:title`, `dc:creator`, `dc:rights`, `dc:description` und `dc:subject`, ohne `xmp:CreatorTool`
     und ohne Zeiten.
6. **Nicht jetzt:** Metadaten bei `--export` und im MCP-Werkzeug, Zwischenablage, Export mehrerer Aufnahmen aus der
   Bibliothek (Nachtrag 2), Schlagworte in der Tafel und Fremd-Metadaten aus geöffneten Dateien. Diese bleiben weg wie bisher.

## Folgen
- Eine Arbeitsdatei mit Titel, Copyright oder Beschreibung ist Format 15. Die Beispiele unter `testdata/format/` und
  `docs/format.md` ändern sich im selben Commit.
- Wer das Kästchen anhakt, gibt bewusst Angaben weiter. Ohne Haken bleibt alles wie vorher.
- Die Schreiber je Format sind eigener Code ohne neue Fremdpakete. Ihre Ausgabe prüfen Tests: wieder lesen und dabei
  Pfade und Namen ausschließen.

## Nachtrag 1 (08.12.2026, QA und Kritik der Sitzung)

1. **Schlagworte sichtbar (K-1):** Der Hinweis der Tafel „Properties…“ sagt, dass Exporte mit „Include metadata“ auch
   die Schlagworte der Aufnahme enthalten. Bewusste Entscheidung bleibt Punkt 1 (Pflege in der Bibliothek).
2. **Angaben beim Schreiben (K-2):** Die Eigenschaften kommen beim Schreiben frisch aus dem Dokument; die Schlagworte
   bleiben die vom Klick. Test `TestExportAngabenBeimSchreiben`.
3. **Alter `s:autor` (K-5):** Unter Version 15 war `s:autor` freier Text. Leser bereinigen und kürzen ihn dort, statt
   die Datei als beschädigt abzulehnen (`docs/format.md` Abschnitt 6).
4. **Rettungskopie ein Schritt (K-6):** `document.SetzeAngabenMit` nimmt die Eigenschaften in den einen
   Rückgängig-Schritt des Wiederherstellens (ADR-0029 Punkt 6).
5. **Fehler der Vorschau (K-8):** Hat die Vorschau einen Fehler, bekommt sein Text die ganze Fußzeile; Kästchen und
   Knopf fallen dann weg, auch aus der Tab-Folge.
6. **MCP (K-10 a):** Auch Aufnahmen über das MCP-Werkzeug bekommen `[general] author/copyright`.
7. **Leertaste (K-10 b):** Auf „Cancel“ und „Apply“ der Tafel löst die Leertaste aus (sie kommt nur als getippter Text).

## Nachtrag 2 (08.12.2026, Kritik zum Abschluss von Sprint 17)

1. **Nur sichtbar wirksam (F-1639):** Der Schalter „Include metadata“ gilt weiter für das Fenster (Punkt 5). Ein
   Export nimmt die Angaben aber nur mit, wenn das Kästchen beim Auslösen gezeichnet war. Heute fehlt es nur bei einem
   Vorschaufehler, und dann ist „Export…“ ohnehin gesperrt; die Prüfung am Aufrufort ist eine zweite Sicherung für
   jeden künftigen Weg, auf dem das Kästchen wegfällt (Tests `TestExportOhneGezeichnetesKaestchen`,
   `TestWebExportOhneGezeichnetesKaestchen`, F-1645). Fällt das fokussierte Ziel weg,
   wirken Enter und Leertaste nicht; der Fokus geht sichtbar zurück auf das Format. Tests
   `TestExporttafelFehlerVorMetadaten`, `TestWebTafelFehlerVorMetadaten`, `TestExportAngabenNurGezeigt`.
2. **Grenze der Schlagworte (F-1640):** Die Schlagworte eines Exports sind auf 16 000 Byte begrenzt (je Schlagwort
   zwei Byte für „, “ mitgezählt), in jedem Format dieselben; was darüber hinausgeht, fällt weg. Im XMP gilt zusätzlich
   die Segmentgrenze aus Punkt 5. In GIF-Kommentar und PDF-`/Keywords` stehen die Schlagworte als ein Text mit „, “
   dazwischen; ein Komma in einem Schlagwort ist dort nicht von der Trennung zu unterscheiden. Das bleibt so, weil
   beide Formate nur einen Text kennen; XMP und SVG tragen jedes Schlagwort einzeln. Test `TestAngabenXMPGrenze`.
3. **Leerraum (F-1641):** `docs/format.md` Abschnitt 6 nennt die Zeichen, die als Leerraum am Rand gelten (Unicode
   White_Space), und wie Leser ein altes `s:autor` bereinigen (Tab und Umbruch werden zum Leerzeichen).
4. **Punkt 6 ergänzt (F-1644):** Auch der Export mehrerer Aufnahmen aus der Bibliothek schreibt keine Metadaten.

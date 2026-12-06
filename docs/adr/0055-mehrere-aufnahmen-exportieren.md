# ADR-0055: Mehrere Aufnahmen exportieren — in einen Ordner, kein Kopieren mehrerer

## Status
Akzeptiert (Claude Opus 5.5, 29.11.2026, Karte #373 Teil b in Sprint 14; Andi 29.11.: „arbeite selbstständig und
ziehe auch selbstständig karten usw.“). Ergänzt ADR-0025 (Export aus dem Editor), ADR-0036 Zusätze Karten #361 und
#373 (Markieren mehrerer Vorschauen).

## Kontext
Markierte Vorschauen (Leiste und volle Ansicht) lassen sich in den Papierkorb legen, im Dateimanager zeigen und (in
der Ansicht) mit Schlagworten versehen. Offen aus Karte #373 ist Teil b: **exportieren** und **kopieren** mehrerer.

- Die Arbeitsdateien tragen das Original ohne Zuschnitt und alle Beschriftungen als Vektoren (ADR-0008). Wer sie
  weitergibt, gibt mehr weiter, als er sieht. Weitergegeben wird deshalb immer der **gerenderte** Export (wie
  `--export` und der Export des Editors), nie die Arbeitsdatei.
- Die Zwischenablage trägt unter Wayland einen Inhalt in mehreren MIME-Typen, aber nur **ein** Bild. Mehrere Bilder
  gingen nur als `text/uri-list` von Dateien. Arbeitsdateien scheiden aus (oben); gerenderte Dateien müssten irgendwo
  liegen, solange die Zwischenablage sie anbietet, und niemand räumte sie ab (ein Ordner unter `XDG_CACHE_HOME`, der
  wächst, oder Dateien, die verschwinden, während der Empfänger noch liest).
- Das Portal `FileChooser.OpenFile` wählt mit `directory: true` einen Ordner (Portal-Version 3, KDE seit Plasma 5.x).
  Über `choices` lässt sich im Dialog eine Auswahlliste zeigen; ob ein Portal sie zeigt, ist nicht zugesagt.

## Entscheidung
1. **Export mehrerer in einen Ordner.** Kontextmenü einer markierten Vorschau (Leiste und Ansicht) und Menü
   Bearbeiten der Ansicht: „Export N captures…“ (ohne Tastenkürzel; im Menü grau, solange nichts markiert ist). Der Dialog wählt einen Ordner (`portal.Dialog.Ordner`, OpenFile mit
   `directory`), dazu eine Auswahl „Format“ PNG/JPEG/SVG, seit ADR-0056 auch PDF (`choices`, Voreinstellung PNG). Liefert das Portal keine
   Wahl, gilt PNG; die Schlussmeldung nennt das Format.
2. **Inhalt wie `--export`.** Jede Aufnahme wird aus ihrer Datei geladen (`fileformat.Oeffne`), gegen das Rechenbudget
   geprüft (`render.Pruefe`, beim SVG auch `fileformat.PruefeSVGExport`) und gerendert (`export.Schreibe`). Über dem
   Budget wird sie übersprungen und gezählt; `--ignore-limit` gilt hier nicht (es gilt nur der offenen Datei, mit der
   der Editor gestartet wurde). Die **offene** Aufnahme wird mit dem Stand exportiert, den das Fenster zeigt (ein
   Abzug des Dokuments wie beim Speichern im Hintergrund, eine laufende Texteingabe zuvor bestätigt), auch ungespeichert.
3. **Namen und Schreiben.** Name = Dateiname der Aufnahme ohne Endung plus Endung des Formats. Gibt es ihn im Ordner
   schon, folgt „-2“, „-3“ … bis „-99“; nie wird eine vorhandene Datei ersetzt (exklusiv neu, `export.
   SchreibeOhneErsetzen`; gerendert wird einmal in den Speicher, dann der Name gesucht). Rechte wie beim Export aus dem
   Editor (Umask), keine Metadaten (Kernprinzip 3).
4. **Kein Export in die Bibliothek.** Liegt der gewählte Ordner in der Ablage (auch über einen Verweis), lehnt der
   Export ab: Die Dateien sähen dort wie Aufnahmen aus, der Abgleich trüge sie ein (wie „Save As…“, F-1018).
5. **Im Hintergrund, abbrechbar.** Exportiert wird in einer Goroutine nacheinander. Die Startmeldung nennt die Zahl
   und dass Esc anhält; Esc an der Leinwand oder in der Ansicht hält zwischen zwei Aufnahmen an (vor allen anderen
   Bedeutungen von Esc außer laufendem Zug, Texteingabe, Lesen der Zwischenablage und Texterkennung). Die Schlussmeldung nennt
   exportierte, übersprungene (Budget) und gescheiterte mit dem ersten Grund, nie einen Pfad (F-661), nur den Namen
   des Ordners. Schließen des Fensters hält an und wartet höchstens auf die laufende Aufnahme (5 s). Nur ein Export
   mehrerer zugleich; währenddessen bleibt alles andere bedienbar (er liest nur und schreibt außerhalb der Ablage).
6. **Kein Kopieren mehrerer.** Strg+C mit mehreren markierten Vorschauen bleibt beim heutigen Verhalten (Leinwand),
   das Kontextmenü bietet kein „Copy N captures“. Grund: Kontext oben — eine `text/uri-list` von Arbeitsdateien gäbe
   das Original preis, eine von gerenderten Dateien hinterließe Dateien ohne Eigentümer. Wer mehrere weitergeben will,
   exportiert in einen Ordner. Eine einzelne Vorschau lässt sich wie bisher öffnen und kopieren.

## Nach der Kritik (Fable, Commit 7eb99f1, 29.11.2026, F-1164 bis F-1171)
- **Ordner mit Schrägstrich (K-1, P1):** KDE liefert den Ordner als `file:///…/ordner/`, wenn man im Zielordner „OK“
  drückt (`KDirOperator` hängt den Schrägstrich an). `portal.URIZuOrdner` nimmt ihn an, die Wurzel nicht; danach prüft
  der Export, dass das Ziel ein Ordner ist (ein altes Portal ohne `directory` lieferte eine Datei).
- **Meldungen beim Anhalten (K-2):** Esc meldet über `meldeNebenbei`; eine haltende Meldung (Verwerfen-Warnung,
  Fenster-Warnung) bleibt stehen. Ebenso das Anhalten der Schlagworte vieler.
- **Schließen (K-3):** Das Warten auf den Export steht am Ende von `zerstoert`, nach dem Notspeichern (wie
  „Save As…“, F-1016).
- **Ein Dateidialog zugleich (K-5):** Ordnerdialog, Export, Öffnen und „Save As…“ sperren sich gegenseitig; der
  Menüeintrag sagt „Another file dialog is open.“
- **Esc in Feldern der Ansicht (K-6):** Im Schlagwort- oder Suchfeld gehört Esc dem Feld, der Export läuft weiter.
- **Abzug der offenen gescheitert (K-7):** zählt als gescheitert, nie Rückfall auf die Datei (die trüge eine
  ungespeicherte Schwärzung nicht).
- **Meldungstexte (K-8):** Zahl des Verbs nach den gescheiterten; nach Esc vor der ersten Aufnahme kein „Exported 0“.
- **Tests (K-4):** EM12, EM14 und die Verdrahtung (Zerstören, Esc-Vorrang der Texteingabe, Menü der Ansicht) und
  Fehlerwege getestet; Mutanten EM15–EM24.

## Erwogene Alternativen
- **Kopieren als `text/uri-list` gerenderter Dateien unter `XDG_CACHE_HOME/schnapp/clipboard/`**, geräumt beim
  nächsten Kopieren: verworfen (Punkt 6), der Empfänger liest womöglich später, und die Dateien überleben einen Absturz.
- **Format über drei Menüeinträge** („Export N captures as PNG…“ usw.): verworfen, drei Einträge je Kontextmenü für eine
  seltene Wahl; die Auswahl im Dialog ist der übliche Ort.
- **Ersetzen gleichnamiger Dateien**: verworfen, ein Export soll nichts vernichten; „-2“ ist leicht umzubenennen.

## Konsequenzen
- `internal/portal`: `Dialog.Ordner`, `Anfrage.Auswahl`, `Ergebnis.Auswahl`, `URIZuOrdner`.
- `internal/ui/export_mehrere.go`: Ablauf, Nähte `mehrExportDialog`, `schreibeNeu`, `pruefeBudget`, Meldungen; Tests
  `internal/ui/export_mehrere_test.go`, `internal/portal/portal_test.go` (`TestOrdnerMitAuswahl`); Mutanten
  `scripts/mutanten/export-mehrere.json` und OR1–OR3 in `oeffnen.json`.
- Echtprobe mit dem KDE-Portal (Ordnerwahl, Auswahl „Format“) gehört auf die Liste der Echtproben am Sprintende (Karte
  #309); im virtuellen KWin gibt es kein Portal.

## Nachtrag 1 (06.12.2026, Sitzungs-QA, F-1547)
Die Auswahl „Format“ im Ordnerdialog kennt seit ADR-0067 auch „gif“ (256 Farben, Median-Cut, ohne Dithering).

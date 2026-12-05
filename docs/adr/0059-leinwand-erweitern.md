# ADR-0059: Leinwand erweitern (Rand um das Bild) und Bildgröße ändern

## Status
Akzeptiert (Claude Opus 5.5, 30.11.2026, Karte #337 in Sprint 14; Vorschlag Claude, von Andi am 25.11.2026
übernommen; 30.11.: „arbeite selbstständig und ziehe auch selbstständig karten usw.“). Baut auf ADR-0008 (nicht
zerstörend), ADR-0023 (Zuschneiden und Stauchen, Vollansicht nach Nachtrag 5) und docs/format.md §7 auf.

## Kontext
Beschriftungen brauchen oft Platz **neben** dem Screenshot: ein Text links vom Fenster, ein Pfeil, der von außen auf
einen Knopf zeigt. Heute endet die Ansicht am Rand des Originals; Objekte dürfen zwar außerhalb liegen, sind dort aber
verborgen (ADR-0023 Punkt 7). Bildprogramme lösen das mit „Arbeitsfläche erweitern“ (Photoshop: Zuschneiden über den
Bildrand hinaus, Snagit: Effekt „Canvas“).

Die Ansicht ist in Schnapp schon eine Angabe: Zuschnitt und Streifen bilden das Original auf die Ansicht ab
(`document.abbildung`). Zwischen zwei Nähten ist die Abbildung eine reine Verschiebung; sie lässt sich ohne Änderung
über das Original hinaus fortsetzen. Ein Zuschnitt, der über das Original hinausreicht, **ist** also eine erweiterte
Leinwand — dieselbe Rechnung für Renderer, Editor, Export, Treffer und Einrasten.

„Bildgröße ändern“ (die Ausgabe kleiner oder größer rechnen, etwa eine HiDPI-Aufnahme auf 50 % für eine Anleitung) ist
eine andere Frage: Sie betrifft nur das gerenderte Ergebnis, nicht die Lage von irgendetwas.

## Entscheidung

### Teil 1: Leinwand erweitern

1. **Modell:** Der Zuschnitt darf über das Original hinausreichen. Was dort in der Ansicht liegt, ist **Rand**. Die
   Streifen bleiben im Original (ein Rand lässt sich nicht stauchen); Objekte im Rand sind sichtbar wie überall im
   Zuschnitt. Grenzen: Der Zuschnitt schneidet das Original mit positiver Fläche (ein Bild ohne Bild gibt es nicht),
   die Ansicht bleibt höchstens `MaxSeite` breit und hoch und höchstens `MaxPixel` groß (wie ein Original).
2. **Leinwandfarbe** am Dokument (`document.Dokument.Leinwand`, `color.NRGBA`, Nullwert = durchsichtig), ein
   Rückgängig-Schritt (`SetzeLeinwand`). Sie füllt nur den Rand — nicht den Spalt einer Naht (bleibt durchsichtig,
   ADR-0023 Nachtrag 7) und nicht durchsichtige Pixel des Originals.
3. **Bedienung:**
   - Menü Bild → **„Add margin“**: erweitert den Zuschnitt um `RandSchritt` = ein Zehntel der kürzeren Seite der
     Ansicht, mindestens 8 Pixel mal Faktor des Originals, auf ganze Pixel; ein Rückgängig-Schritt. Erweitert wird
     jede Seite, die am Rand des Originals liegt oder schon Rand hat; eine weggeschnittene Seite bleibt, denn ein Rand
     soll nie verborgenen Inhalt wieder zeigen (dafür gibt es „Ganzes Bild“). Mehrfach wählen gibt mehr Rand. Was die
     Grenzen (Punkt 1) überschritte, wird gekürzt; geht nichts mehr oder ist jede Seite weggeschnitten, ist der
     Eintrag grau.
   - Menü Bild → **„Canvas: …“** reihum durchsichtig → weiß → schwarz → durchsichtig (wie „Seam style“,
     ADR-0023 Nachtrag 6); der Eintrag nennt die jetzige Farbe, die Fußzeile die neue. Grau ohne Rand: sonst gälte ein
     nur angesehenes Bild nach einem Wechsel als geändert, ohne dass sich etwas Sichtbares ändert (wie F-426).
   - **Zuschneiden** zeigt als Vollansicht Original **und** Zuschnitt (das kleinste Rechteck um beide): Mit den Griffen
     lässt sich der Rand je Seite verkleinern oder ins Bild hinein schneiden. Über die Vollansicht hinaus ziehen die
     Griffe nicht — ein Rahmen, der grob über die Bildkante gezogen wird, soll wie bisher an der Kante enden und
     nicht still einen Rand anlegen. Mehr Rand gibt „Add margin“. (Ein Ziehen mit Strg über die Kante hinaus ist eine
     mögliche Erweiterung, nicht Teil dieser Entscheidung.)
   - **„Ganzes Bild“** nimmt auch den Rand zurück (Zuschnitt = Original, wie bisher).
4. **Darstellung:** Ansichtsbild und Renderer füllen den Rand mit der Leinwandfarbe. Der Editor zeigt einen
   durchsichtigen Rand als Schachbrett (`internal/ui/schachbrett.go`), wie den Spalt. Die Kanten einer Naht laufen wie
   bisher über die ganze Ansicht, also auch durch den Rand. Exporte ohne Alpha (JPEG) füllen Durchsichtiges weiß, wie
   den Spalt.
5. **Was am Original hängt, bleibt am Original:**
   - Schwärzen, Verpixeln und Weichzeichnen überschreiben nur Pixel des Originals (unverändert begrenzt); im Rand gibt
     es nichts zu verbergen.
   - Die **Lupe** zeigt die Ansicht: Im Rand zeigt sie die Leinwandfarbe (`LupenQuelle`).
   - Das **Spotlight** dunkelt bis an den Rand der Leinwand ab (Original vereint mit dem Zuschnitt), sonst stünde der
     Rand hell neben dem abgedunkelten Bild.
   - Die **Pipette** auf dem Bild liest im Rand die Leinwandfarbe, wie sie die Ansicht zeigt.
   - Der **Kantenfaktor** (Maße der Naht, Voreinstellungen) folgt weiter dem Original.
6. **Format (FormatVersion 6, `versionLeinwand`):** `s:zuschnitt` darf über das Original hinausreichen; in einer Datei
   der Versionen 1 bis 5 ist das beschädigt. Neues Attribut `s:leinwand="#RRGGBBAA"` an `s:ansicht`: Schreiber setzen es
   bei jeder nicht durchsichtigen Farbe (auch ohne Rand, Nachtrag 1 Punkt 5); fehlt es, ist es ungültig oder steht es
   in einer älteren Version, gilt durchsichtig (Darstellung, kein Schaden). Geschrieben wird Version 6 nur mit Rand oder
   Leinwandfarbe (`dokumentVersion`).
   Beispiel `testdata/format/canvas`, Spezifikation docs/format.md §7.1 und §12.
   - **SVG-Export:** je Kachel ein `<rect>` in der Leinwandfarbe unter dem eingebetteten Bild (nur bei nicht
     durchsichtiger Farbe), das Bild nur aus dem Schnitt der Kachel mit dem Original.
   - Die Arbeitsdatei trägt im sichtbaren Bild den Rand (es ist das gerenderte Bild); das Original bleibt unverändert.
   - Rettungskopie (`fileformat.Angaben`, `document.SetzeAngaben`) trägt Rand und Farbe mit.
7. **Nicht in diesem Schritt:** `--annotate` und MCP kennen den Rand nicht (sie beschriften im sichtbaren Bild, ein
   vorhandener Rand gilt dort als Bild).

### Teil 2: Bildgröße ändern (eigene Karte)

8. Die Bildgröße ist eine **Angabe am Dokument** (Ausgabeskala in Prozent), nicht nur eine Wahl beim Export: Sie soll
   für alles gelten, was ein Bild nach außen gibt (sichtbares Bild der Arbeitsdatei, Export PNG/JPG/PDF, Kopieren,
   Drucken), sonst hätte die Aufnahme in der Bibliothek eine andere Größe als ihre Kopie. Der Editor zeigt weiter die
   Ansicht in Ansichtspixeln, die Fußzeile nennt die Ausgabegröße. Skaliert wird am Ende des Renderns; der SVG-Export
   setzt nur `width`/`height` (die `viewBox` bleibt). Einzelheiten (Stufen, Filter, Format-Attribut) entscheidet ein
   Nachtrag bei der Umsetzung.

## Folgen
- Eine Aufnahme kann ohne Bildbearbeitung Platz für Beschriftungen bekommen, nicht zerstörend und rückgängig.
- Jede Stelle, die annahm, der Zuschnitt liege im Original, muss den Rand kennen: `bildAus`, Vollansicht, Lupe,
  Spotlight, SVG-Export, Pipette, Prüfungen beim Laden. Ältere Leser melden eine Datei mit Rand als neuere Fassung.
- Ein großer Rand vergrößert die Ansicht und damit das Rechenbudget; die Grenzen der Ansicht und der Vollansicht
  (Punkt 1, Nachtrag 2) halten es so klein wie ein großes Original.

## Umsetzung (Teil 1)
- `internal/document/leinwand.go` (Rand, Grenzen, Farbe, `MitRand`, `Raender`), `bildAus` und Vollansicht in
  `dokument.go`, Lupe in `lupe.go`; `internal/canvas/leinwand.go` (Menüaktionen, `Sitzung.Raender`), Pipette in
  `farbwahl.go`; Oberfläche: Menü Bild (`aktRandErweitern`, `aktLeinwand`), Schachbrett `randBretter` in
  `internal/ui/schachbrett.go`; Format in `internal/fileformat/svg.go`, `arbeitsdatei.go`, `angaben.go`, Export in
  `export.go` und `spotlight.go`; Renderer über `zeichner.leinwandRahmen`.
- Grenze der Bedienung: Ein Rahmen im Werkzeug Zuschneiden kann den Rand verkleinern, nicht vergrößern (Punkt 3).
- Tests `internal/{document,fileformat,canvas,render,ui}/leinwand_test.go` (Export gegen Renderer gerastert mit
  rsvg-convert, Editor über Gio headless), Mutanten `scripts/mutanten/leinwand.json`, Sichtprobe
  `scripts/drehbuecher/leinwand-337.txt`.

## Nachtrag 1 (30.11.2026): Kritik cd4bc0d (Fable; F-1217 bis F-1224)

**Status:** Akzeptiert (Claude Opus 5.5).

1. **Schwärzen über die Bildkante** (F-1217): Ein Rahmen zum Schwärzen, Verpixeln oder Weichzeichnen gilt nur im
   Bildanteil der Ansicht (`document.Dokument.BildInAnsicht`); Mindestgröße, Blockgröße und σ messen dort. Ein Rahmen
   ganz im Rand tut nichts.
2. **Ansicht mit Rand und Streifen** (F-1218): Alle Lesewege setzen Zuschnitt und Streifen in einem Schritt
   (`SetzeAnsicht`); nur so prüft die Größe der Ansicht das, was gilt. Was die Grenze überschritte (Gestauchtes
   zurückholen, Naht entfernen), meldet „Das Bild würde zu groß; erst etwas Rand entfernen.“
3. **Kein Bild ohne Bild** (F-1219, F-1220): Streifen müssen mindestens eine Spalte und eine Zeile des Originals
   sichtbar lassen (`pruefeAnsicht`, docs/format.md §7.4). Das Stauch-Band liegt nur im Bildanteil, sein Mindestrest
   zählt ab der Bildkante; ein Band über das ganze Bild meldet „nichts übrig“. Ein Band, das an der Bildkante neben
   einem Rand endet, wird ein Streifen an der Kante des Originals (mit Naht zum Rand); „Ganzes Bild“ nimmt ihn mit dem
   Rand zurück.
4. **Große Ansicht aus kleiner Datei** (F-1222): Eine Datei mit winzigem Original und großem Rand öffnet eine Ansicht
   bis `MaxPixel`. Das bleibt: Ein einfarbiges PNG dieser Größe ist ebenso klein, die Grenze ist dieselbe.
5. **Farbe ohne Rand** (F-1223): `s:leinwand` steht bei jeder nicht durchsichtigen Farbe, auch ohne Rand (dann
   Version 6), damit ein späterer Rand nach dem Laden dieselbe Farbe hat wie in der Sitzung. Punkt 6 oben ist insoweit
   ersetzt.
6. **Zuschnitt ganz im Rand** (F-1224): meldet „Der Zuschnitt muss einen Teil des Bilds enthalten.“

## Nachtrag 2 (30.11.2026): Prüfung von 0d0ac9e (Fable; F-1225 bis F-1230)

**Status:** Akzeptiert (Claude Opus 5.5).

1. **Schwärzen über eine Naht an der Bildkante** (F-1225, Regression aus Nachtrag 1 Punkt 1): Der Bereich im Original
   kommt wieder aus dem ganzen Rahmen, aufs Original begrenzt; nur Mindestgröße, Blockgröße und σ messen am Bildanteil.
   Beginnt ein Rahmen im Rand vor einer Naht an der Bildkante, wird der verborgene Streifen dahinter mitgeschwärzt
   (F-223).
2. **Meldung „zu groß“ im Menü** (F-1226): „Gestauchtes zurückholen“ zeigt sie sofort, auch wenn nichts geändert wurde.
3. **Vollansicht begrenzt** (F-1227): Auch die Vollansicht des Zuschneidens (kleinstes Rechteck um Original und
   Zuschnitt, ohne die Streifen) hält `MaxSeite`/`MaxPixel` (`pruefeVollansicht`, docs/format.md §7.1). Ein Rahmen des
   Werkzeugs Zuschneiden liegt in ihr und kann deshalb nur scheitern, wenn er das Bild nicht trifft.
4. **Farbe ohne Rand zurücksetzbar** (F-1228): „Canvas: …“ ist auch ohne Rand an, solange die Farbe nicht durchsichtig
   ist; so lässt sich eine Datei zurück auf eine niedrigere Version bringen.
5. **Tests und Mutanten** (F-1229) für rechts und unten, die Meldungen in der Fußzeile und die Vollansicht. Gleichwertig
   und nicht als Mutant geführt: „jeder Fehler beim Zurückholen bzw. Naht entfernen heißt zu groß“ — weniger Streifen
   können nur an der Größe scheitern. Ebenso gestrichen: LW12 („Add margin“ rechnet die Ansicht selbst — `MitRand`
   prüft jetzt über `pruefeAnsicht`) und LW68 (ein Band in den rechten Rand landet über den Mindestrest ohnehin an
   der Bildkante); LW57 entfiel mit der Fehlerzuordnung beim Zuschneiden.
6. **Doku** (F-1230): README en/de, Glossar („Rand“, „Leinwandfarbe“), docs/agents.md (Rand und Schwärzen;
   `--annotate` meldet einen Bereich ganz im Rand als „the area lies only in the margin, outside the image“), CLAUDE.md.

## Nachtrag 3 (30.11.2026): Bildgröße ändern — Teil 2 umgesetzt (Karte #419)

**Status:** Akzeptiert (Claude Opus 5.5; Andi 30.11.: „arbeite selbstständig und ziehe auch selbstständig karten usw.“).
Setzt Punkt 8 um und legt die dort offenen Einzelheiten fest.

1. **Modell:** `document.Dokument` trägt die **Ausgabeskala** in ganzen Prozent (`Skala()`, Nullwert = 100 %),
   `SetzeSkala` ist ein Rückgängig-Schritt, gültig sind `MinSkala` = 10 bis `MaxSkala` = 400. Die Ausgabegröße
   (`AusgabeGroesse`) ist die Ansicht mal Skala, je Achse gerundet, mindestens 1 Pixel; überschritte sie `MaxSeite`
   oder `MaxPixel`, wird sie unter Erhalt des Seitenverhältnisses auf die Grenze verkleinert (die Skala bleibt
   gespeichert; ein späterer Zuschnitt kann sie wieder voll wirken lassen). So bleibt jede Änderung der Ansicht
   unabhängig von der Skala erlaubt.
2. **Filter** (Umsetzung ersetzt durch Nachtrag 4 Punkt 2: eigener Catmull-Rom in Bändern): Verkleinern und nicht
   ganzzahliges Vergrößern über Catmull-Rom aus `golang.org/x/image/draw` (schon
   Abhängigkeit, ADR-0011; der Kern wird beim Verkleinern verbreitert, also flächentreu, und rechnet vormultipliziert,
   der durchsichtige Spalt färbt nicht ab). Ganzzahliges Vergrößern (200 %, 300 %, 400 %) wiederholt die Pixel:
   Screenshots bleiben scharf. Kein Zufall, bitgleich bei gleichem Eingang. Skalieren zeigt nichts Verborgenes: Es
   arbeitet auf dem fertig gerenderten, geschwärzten Bild.
3. **Wo es wirkt:** `render.Bild` skaliert am Ende (`render.Ansicht` liefert das Bild in Ansichtspixeln, für die
   Texterkennung, die an der vollen Auflösung besser liest). Damit folgen sichtbares Bild der Arbeitsdatei, Export
   PNG/JPG/PDF, Kopieren des Bilds, Drucken, „Save As…“, `--export` und MCP. **SVG-Export:** nur `width`/`height` der
   Wurzel, die `viewBox` bleibt. **PDF und Drucken:** Die Seite bleibt so groß wie die Ansicht bei 96 dpi mal Faktor
   des Originals; die Auflösung folgt der Skala (dpi mal Skala). Bildgröße ändert die Pixel, nicht die Seite.
   Unverändert: Editor (Ansichtspixel), Objekte in der Zwischenablage (`render.ObjektePNG`), Koordinaten von
   `--annotate`/MCP (Ansicht).
4. **Budget:** `render.Pruefe` zählt das Skalieren als Fläche (Ansicht plus Ausgabe) mal `skalierGewicht`, gemessen
   mit `BenchmarkSkalieren`.
5. **Bedienung:** Menü Bild → „Scale down“, „Scale up“ (eine Stufe aus `canvas.SkalaStufen` = 25, 33, 50, 67, 75,
   100, 150, 200, 300, 400 %; ein Wert aus einer Datei zwischen zwei Stufen springt auf die nächste in der Richtung)
   und „Original size“ (zurück auf 100 %, grau bei 100 %); grau am Ende der Stufen und während Zug oder Speichern.
   Die Fußzeile meldet nach jeder Änderung Prozent und Ausgabegröße; das Feld Bildgröße zeigt bei einer anderen Skala
   „Ansicht → Ausgabe“. 33 und 67 % sind für Aufnahmen mit Skalierung 300 % bzw. 150 % (logische Größe). *Überholt
   durch Nachtrag 6 Punkte 5 und 6: Dialog „Image size…“, die Stufen und „Scale down/up“ entfallen.*
6. **Format (FormatVersion 7, `versionSkala`):** Attribut `s:skala` an `s:ansicht`, ganze Zahl in Prozent, nur
   geschrieben, wenn es nicht 100 ist; dann `s:format="7"`. Fehlt es, ist es keine ganze Zahl, liegt es außerhalb
   10 bis 400 oder steht es in einer Datei unter Version 7, gilt 100 (Darstellung, kein Schaden, wie `s:kante`). Die
   neue Version verhindert, dass ein älteres Schnapp die Skala beim Speichern still verliert (es meldet die Datei als
   neuer). Konstanten `min_scale`/`max_scale` in docs/format.md §10, Beispiel `testdata/format/scale`.
7. **Rettungskopie** (`fileformat.Angaben.Skala`, `document.SetzeAngaben`) und `Abzug` tragen die Skala mit.

## Nachtrag 4 (30.11.2026): Kritik 8d09c20 (Fable; F-1231 bis F-1234)

**Status:** Akzeptiert (Claude Opus 5.5).

1. **Agenten und Skala** (F-1231): Agenten beschriften in Ansichtspixeln. Deshalb liefert MCP `library_read` das Bild
   in Ansichtspixeln (`render.Ansicht`) mit `width`/`height` der Ansicht und, bei einer Skala außer 100 %, dem Feld
   `scale` (Prozent); ebenso `--annotate --json` und das MCP-Werkzeug `annotate`. Wo eine Datei entsteht
   (`--export --json`, MCP `export`), nennen `width`/`height` die Größe der geschriebenen Datei, also die
   Ausgabegröße. Der Index der Bibliothek (`library_search`, Leiste der letzten Aufnahmen) bleibt bei der Ansicht —
   dieselbe Zahl wie `library_read`; im Dateimanager zeigt das sichtbare Bild die Ausgabegröße.
2. **Speicher beim Skalieren** (F-1232): Statt `x/image/draw` rechnet ein eigener, trennbarer Catmull-Rom
   (`render.skalierenCR`) in waagerechten Bändern mit einem Zwischenpuffer von rund 8 MiB je Band auf bis zu 8 Kernen,
   bitgleich unabhängig von Bandgröße und Kernzahl; Ergebnis im Inneren höchstens 2 Stufen von `x/image/draw` entfernt
   (Test). 4K auf 150 % fordert unter 200 MiB an (vorher 522 MiB), die größte Ansicht rund 1 GiB Ergebnis plus
   64 MiB Puffer statt bis zu 8 GiB. Auf einem Kern rund 9 bis 13 ns je Pixel, `skalierGewicht` damit 50.
3. **Rundung** (F-1233): Die Ausgabegröße rechnet ganzzahlig, Halbe aufwärts (`(g·p + 50) / 100`, docs/format.md §7.5);
   auch eine nach dem Runden über `MaxPixel` liegende Größe wird auf die Grenze verkleinert.
4. **Bewusste Grenzen** (F-1234): (a) `Pruefe` zählt das Skalieren auch für Wege ohne Skalieren (SVG-Export,
   Texterkennung, Einfügen) — zur sicheren Seite. (b) `AusgabeFaktor` nimmt die Breite: Bei winzigen Ansichten (eine
   Achse wenige Pixel) weicht die PDF-Seite in der anderen Achse ab. (c) Die Vorschau der Bibliothek entsteht aus dem
   sichtbaren Bild und wird bei kleiner Skala entsprechend gröber.
5. **Skala auch beim Export** (Prüfung cc46e89, F-1235): `--export --json` und MCP `export` nennen neben der
   Dateigröße das Feld `scale`. So erfährt auch ein Agent ohne `library_read` die Skala vor dem Beschriften;
   docs/agents.md sagt, dass Koordinaten aus einem exportierten Bild oder dem sichtbaren Bild der Arbeitsdatei durch
   `scale / 100` zu teilen sind.
6. **Sitzungs-QA** (Fable, F-1236 bis F-1238): Die MCP-Beschreibungen von `annotate`, `library_read` und `export`
   nennen den Koordinatenraum (100 %) und `scale`; ein Test hält sie (F-1236). docs/agents.md erklärt, dass `scale` die
   gespeicherte Skala ist und eine begrenzte Ausgabegröße davon abweicht: Faktor = exportierte Breite / `width` aus
   `library_read`. Der Signalweg von `--export` meldet ebenfalls Dateigröße und `scale` (F-1237). §7.5 nennt die
   Rundung ausdrücklich, ADR-0030, ADR-0035, ADR-0056 und ADR-0057 tragen einen Hinweis auf die Ausgabeskala (F-1238).

## Hinweis (30.11.2026): Bildeffekte (ADR-0060)

`AusgabeGroesse` (Nachtrag 3 Punkt 1) rechnet seit ADR-0060 Punkt 4 von der Effektgröße aus (ohne Rahmen und Schatten
die Ansicht) und ist auch bei 100 % auf `MaxSeite`/`MaxPixel` begrenzt.

## Nachtrag 5 (05.12.2026, Sprint-Abschluss 14, Kritik A K-3, F-1483): Beschriftungen im Rand nach „Ganzes Bild“

**Status:** Akzeptiert (Andi, 05.12.2026: „b“).

1. **Anlass:** Wer Rand anlegt, darunter beschriftet und später „Ganzes Bild“ wählt, verliert Rand und Beschriftung aus
   der Ansicht; die Meldung sagte, sie kämen zurück, „wenn Zuschnitt oder Stauchung entfallen“ — das stimmt für den Rand
   nicht.
2. **Entscheidung:** „Ganzes Bild“ nimmt den Rand weiter weg (Punkt 3 bleibt). Lagen Beschriftungen im Rand, nennt die
   Fußzeile den Weg zurück: „Bild → Rand hinzufügen holt den Rand zurück“ (`canvas.AnsichtRandVerborgen`).
3. **Folgearbeit (Andi):** „Rand hinzufügen“ soll die Breite in Pixeln je Seite wählen lassen, statt fest ein Zehntel
   der kürzeren Seite rundum — eigene Karte, gemeinsam mit dem Dialog der Bildgröße (Karte #444).
4. **Prüfung:** `TestGanzesBildMeldetBeschriftungImRand`, Mutant LW71.
5. **Nach der Sitzungs-Kritik (05.12.2026 abends, SK-3, F-1492):** Die Meldung gilt für jeden Weg, der Beschriftungen im
   Rand verbirgt (auch Zuschneiden, und wenn zugleich eine weggeschnittene zurückkehrt), und zählt nur die neu
   verborgenen, deren Gestalt das Original nicht berührt (`verborgenZahlen`, `RandVerborgenNeu`). Sie nennt Rückgängig und
   „Rand hinzufügen (bei Bedarf mehrmals)“, weil ein Schritt einen breiteren Rand nicht zurückholt. Tests
   `ganzesbild_rand_faelle_test.go`, Mutanten LW71–LW73.

## Nachtrag 6 (05.12.2026): Bildgröße und Rand per Dialog (Karten #444 und #475)

**Status:** Akzeptiert (Claude Opus 5.5; Andi 05.12.2026: „arbeite selbstständig und ziehe auch selbstständig karten
usw.“; Wünsche Andis vom 05.12. auf den Karten). Erweitert Nachtrag 3 Punkte 1, 5 und 6 und Punkt 3 von Teil 1.

1. **Anlass:** Andi will die Bildgröße in Pixeln eingeben, zusätzlich in Prozent und per Regler, und gängige Größen
   über einen Klick auf das Feld Bild der Fußzeile wählen (#444). Beim Rand will er die Breite je Seite in Pixeln wählen
   statt fest ein Zehntel rundum (#475, Folge von F-1483).
2. **Feinere Skala:** Ganze Prozent treffen eine Pixelbreite nicht (2880 px auf 1920 px sind 66,67 %; 67 % gibt
   1930 px). Die Ausgabeskala wird deshalb in **Millionsteln** geführt (`document.Skala`, Struktur mit Nullwert 100 %,
   `SkalaProzent`, `SkalaMillionstel`, `Millionstel()`, `Prozent()`, `Text()`); Grenzen bleiben 10 bis 400 %. Die
   Ausgabegröße rechnet ganzzahlig `(g·m + 500 000) / 1 000 000` (für ganze Prozent dieselbe Zahl wie bisher, §7.5).
   Eine Zielbreite w (bzw. -höhe) wird zur Skala mit den wenigsten Nachkommastellen in Prozent, die genau w ergibt
   und bei der die andere Achse dem Seitenverhältnis folgt (gerundet w · andere / Länge); davon die nächste an w/Länge
   (`document.SkalaFuer`; 2880 → 1920 sind 66,67 %, 1366 → 1920 sind 140,55 %, weil 140,56 % die Höhe auf 1080 statt
   1079 höbe). Die Menge der passenden Millionstel ist mindestens 1 000 000 / Länge ≥ 30 breit, es gibt also immer
   eine. Eine Skala gilt für beide Achsen (Seitenverhältnis bleibt).
3. **Format (FormatVersion 14, `versionSkalaGenau`):** `s:skala` ist eine Dezimalzahl in Prozent mit höchstens vier
   Nachkommastellen, Punkt als Trenner, ohne Exponent („66.67“, „62.5“). Ganze Prozent schreiben wie bisher Version 7; erst ein
   Wert mit Nachkommastellen hebt auf Version 14, damit ein älteres Schnapp die Datei als neuer meldet, statt die Skala
   still auf 100 % zu setzen. Ein Leser unter Version 14 nimmt nur ganze Zahlen (sonst 100 %, wie bisher). Rettungskopie
   und `Abzug` tragen die genaue Skala.
4. **Agenten:** Das Feld `scale` (Nachtrag 4) ist eine Zahl in Prozent und darf Nachkommastellen tragen (`66.67`);
   ganze Prozent stehen weiter ohne. docs/agents.md sagt es.
5. **Dialog „Image size…“** (Menü Bild, ersetzt „Scale down“/„Scale up“; „Original size“ bleibt als Schnellweg):
   modale Tafel wie die Einstellungen (ADR-0034), aber klein. Felder Breite und Höhe in Pixeln (Ausgabegröße, also mit
   Bildeffekten), Prozent (höchstens zwei Nachkommastellen getippt) und ein Regler 10 bis 400 % (logarithmisch, auf
   ganze Prozent). Eine Änderung in einem Feld rechnet die anderen nach. ↑/↓ ändern ein Feld um 1 (Umschalt 10), Tab
   wandert, Enter übernimmt, Esc verwirft. Ein Wert außerhalb der Grenzen färbt das Feld rot und sperrt „Apply“ mit
   einem Satz im Fuß; begrenzen `MaxSeite`/`MaxPixel` die Ausgabe (Punkt 1 von Nachtrag 3), sagt der Fuß die wirkliche
   Größe. Übernehmen ist ein Rückgängig-Schritt (`canvas.Sitzung.SetzeSkala`), gleiche Skala keiner.
6. **Gängige Größen:** Ein Klick auf das Feld Bild der Fußzeile (Druck und Loslassen unter der Ziehschwelle; darüber
   bleibt es der Griff zum Ziehen nach außen, ADR-0061 Nachtrag 2) öffnet eine Liste: „Original size“, 1920, 1280,
   1024 und 800 px breit, 50 %, „Image size…“. Einträge außerhalb 10 bis 400 % sind grau; aktiv ist der, der zur
   jetzigen Ausgabe passt. Dieselbe Liste steht hinter „Image size …“ der Werkzeuggruppe Zuschneiden (statt der Stufen).
   Die Stufen `SkalaStufen`, „Scale down“ und „Scale up“ entfallen. Per Tastatur ist die Liste über das Menü Bild bzw.
   die Werkzeuggruppe erreichbar, nicht über das Feld der Fußzeile (es bleibt ein Griff ohne Fokus).
7. **Dialog „Margin…“** (Menü Bild unter „Add margin“, das als Schnellweg bleibt): vier Felder Oben, Rechts, Unten,
   Links in Pixeln (Ansichtspixel = Pixel des Originals), jeweils die **ganze** Breite des Rands dieser Seite (vorbelegt
   mit dem jetzigen Rand, 0 nimmt ihn weg); ein Kettenschalter (an, wenn alle gleich vorbelegt sind) setzt bei jeder
   Eingabe alle vier gleich. Eine weggeschnittene Seite (Zuschnitt im Original) hat kein Feld („Cropped“): Ein Rand
   zeigt nie verborgenen Inhalt (Punkt 3). Darunter die Leinwandfarbe als Wahl durchsichtig, weiß, schwarz (und die
   Farbe aus einer Datei, wenn sie keine davon ist) und die neue Größe der Ansicht. Was die Grenzen (Punkt 1) überschritte,
   färbt die Felder rot und sperrt „Apply“. Übernehmen setzt Zuschnitt und Farbe in **einem** Rückgängig-Schritt
   (`document.SetzeRand`); die Meldung zu Beschriftungen im Rand (Nachtrag 5) gilt auch hier. Ein Anker-Raster wie in
   GIMP entfällt: Vier Felder sagen dasselbe genauer.
8. **Umsetzung:** Logik ohne Gio in `internal/canvas/groesse_dialog.go` (`Bildgroesse`,
   `RandStand`), Felder und Tasten in `internal/ui/groessentafel_logik.go`, Zeichnen in
   `internal/ui/groessentafel.go`; die Tafel hält wie die Einstellungen den Fokus selbst und läuft vor `tasten`.

## Nachtrag 7 (05.12.2026): Kritik 447dfab0 (Fable; F-1496 bis F-1503)

**Status:** Akzeptiert (Claude Opus 5.5).

1. **Offener Rahmen** (F-1496): Ein offener Zuschnitt- oder Stauchrahmen wird beim Öffnen der Größentafel übernommen
   (`groessenOeffnen`), nicht erst beim Anwenden; die Tafel rechnet mit dem Stand, den sie zeigt.
2. **Wechsel und Ruhe** (F-1497): `uebernimm` schließt die Tafel. Ruht das Bearbeiten (Speichern, Laden, Zug), bleibt
   die Tafel bei „Apply“ mit ihrer Eingabe offen und die Fußzeile bittet zu warten.
3. **Grenzbreiten** (F-1498): `SkalaFuer` sucht nur zwischen 10 und 400 %; trifft dort keine Skala die Länge, ist das
   Ergebnis ungültig. Die kleinste und die größte erlaubte Breite sind damit immer erreichbar.
4. **Kleinere Punkte** (F-1499 bis F-1501): ↑/↓ am Prozentfeld runden aus den Millionsteln; null und negative Skalen
   sind ungültig statt 100 %; ein zu großer Rand färbt die Seitenfelder rot; nur eine geänderte Farbe meldet die
   Farbe statt „Canvas size“. Die Rechnungen heißen im Code `canvas.Bildgroesse` und `canvas.RandStand` (Punkt 8 von
   Nachtrag 6 ist berichtigt).
5. **64 Bit** (F-1503, akzeptiert): Die Skala-Rechnung braucht ein 64-Bit-`int`; Schnapp baut nur für amd64/arm64.

## Nachtrag 8 (05.12.2026): Kritik 258309ad (Fable; F-1504, F-1505)

**Status:** Akzeptiert (Claude Opus 5.5).

1. **Vorbedingung nach dem Übernehmen** (F-1504): Übernimmt `groessenOeffnen` einen offenen Rahmen und bleibt danach
   keine Seite für einen Rand (bzw. kein Skalieren möglich), öffnet die Tafel nicht; die Fußzeile sagt, dass
   „Ganzes Bild“ die Kanten zurückholt.
2. **Meldung nach dem Rand** (F-1505): „Canvas size …“ steht, sobald sich der Zuschnitt geändert hat, auch bei gleicher
   Größe (Rand verlegt); nur bei unverändertem Zuschnitt nennt die Fußzeile die Farbe.

## Nachtrag 9 (05.12.2026): Sitzungs-Kritik (Fable; F-1513)

**Status:** Akzeptiert (Claude Opus 5.5).

1. **Vorbedingung nach Ursache** (F-1513): Kann die Tafel wegen Zug oder Sperre nicht öffnen, sagt die Fußzeile
   „Please wait…“; der Satz zu weggeschnittenen Kanten gilt nur für „Margin…“ ohne freie Seite.

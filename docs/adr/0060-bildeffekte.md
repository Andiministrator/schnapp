# ADR-0060: Bildeffekte — Rahmen, abgerundete Ecken und Schlagschatten um das ganze Bild

## Status
Akzeptiert (Claude Opus 5.5, 30.11.2026, Karte #336 in Sprint 14; Vorschlag Claude, von Andi am 25.11.2026
übernommen; 30.11.: „arbeite selbstständig und ziehe auch selbstständig karten usw.“). Baut auf ADR-0008 (nicht
zerstörend), ADR-0059 (Rand und Ausgabeskala) und ADR-0021 Nachtrag 26 (Schatten einer Ebene) auf.

## Kontext
Snagit und macOS-Werkzeuge setzen Screenshots für Anleitungen gern ab: ein schmaler Rahmen, runde Ecken, ein weicher
Schatten. Heute geht das in Schnapp nur mit Umwegen (ein Kasten am Bildrand, ohne Schatten nach außen). Die Effekte
betreffen nur das fertige Bild, nicht die Lage von irgendetwas: Sie sind wie die Ausgabeskala (ADR-0059 Nachtrag 3)
eine Angabe am Dokument, angewendet, wenn ein Bild nach außen geht.

## Entscheidung

1. **Modell:** `document.Bildeffekte` am Dokument (`Dokument.Bildeffekte()`, Nullwert = keine Effekte),
   `SetzeBildeffekte` ist ein Rückgängig-Schritt. Felder, alle in Ansichtspixeln:
   - `Rahmen` (Breite, ganze Pixel, 0 = keiner) und `RahmenFarbe` (mit Deckkraft);
   - `Ecken` (Radius der äußeren Kontur, ganze Pixel, 0 = eckig);
   - `Schatten` (`document.Schatten` wie bei den Ebenen: Winkel, Länge, Weich, Farbe; `An` schaltet).
   Grenzen: `MaxRahmen` = 500, `MaxEcken` = 4000, Schatten wie bei den Ebenen (Länge ≤ 1000, Weich ≤ 200).
2. **Geometrie:** Der Rahmen liegt **außen** um die Ansicht (die Ansicht der Größe W×H liegt bei (0, 0), der Rahmen
   reicht von −Rahmen bis W+Rahmen). Die äußere Kontur ist ein Rechteck mit dem Eckradius `Ecken`, höchstens der
   halben kürzeren Seite; die innere Kontur (Bildkante) hat den Radius max(Ecken − Rahmen, 0), wie `border-radius` in
   CSS. Das Bild wird an der inneren Kontur abgeschnitten, der Rahmen füllt das Band dazwischen. Kanten sind geglättet
   (Abtasten 8×8 je Pixel nur in den Ecken; gerade Kanten liegen auf ganzen Pixeln und bleiben scharf).
3. **Schlagschatten:** wie der Schatten einer Ebene: die Deckung von Bild und Rahmen, um ganze Pixel versetzt,
   weichgezeichnet (σ = Weich/2), in der Schattenfarbe darunter (`render.schattenUnter`). Durchsichtige Stellen des
   Bilds (Spalt einer Naht, durchsichtiger Rand) werfen keinen Schatten, lassen aber den Schatten daneben durchscheinen.
3a. **Größe:** Rahmen und Schatten vergrößern das Bild: `Dokument.EffektRahmen()` ist das kleinste Rechteck um Bild,
   Rahmen und Schatten (Versatz plus ⌈1,5 · Weich⌉ + 1 Pixel, wie `render.schattenRahmen`), `EffektGroesse()` seine
   Größe, `EffektVersatz()` die Lage der Ansicht darin. Abgerundete Ecken allein ändern die Größe nicht.
4. **Reihenfolge:** Ansicht rendern → Effekte → Ausgabeskala. Die Effekte wachsen also mit der Skala mit (ein
   Rahmen von 4 Pixeln ist bei 50 % 2 Pixel breit), so wie Beschriftungen. `AusgabeGroesse` = Effektgröße mal Skala;
   die Begrenzung auf `MaxSeite`/`MaxPixel` gilt jetzt auch bei 100 % (die Effekte können eine Ansicht an der Grenze
   darüber heben; das Bild wird dann verkleinert). `AusgabeFaktor` = Ausgabebreite / Effektbreite.
5. **Wo es wirkt:** alles über `render.Bild`: sichtbares Bild der Arbeitsdatei, Export PNG/JPG/PDF, Kopieren des
   Bilds, Drucken, „Save As…“, `--export`, MCP `export`. Nicht: `render.Ansicht` (Texterkennung, MCP `library_read`,
   `--annotate` — Agenten beschriften in Ansichtspixeln), Objekte in der Zwischenablage, Index der Bibliothek. JPEG
   legt Durchsichtiges (runde Ecken, Schatten) wie bisher auf Weiß. **PDF und Drucken:** Die Seite ist die
   Effektgröße bei 96 dpi mal Faktor des Originals.
6. **Agenten:** `--export --json` und MCP `export` nennen bei Effekten zusätzlich `offset: [x, y]` — die Lage der
   Ansicht im exportierten Bild in Ansichtspixeln (vor der Skala). Koordinaten aus einer exportierten Datei: erst durch
   `scale / 100` teilen, dann `offset` abziehen (docs/agents.md). `--annotate` und MCP setzen keine Effekte.
7. **SVG-Export:** `viewBox` beginnt bei (−x, −y) des Versatzes und umfasst die Effektgröße (die Inhalte behalten ihre
   Koordinaten), `width`/`height` die Ausgabegröße. Die Kacheln liegen in einer Gruppe mit `clip-path` (innere
   Kontur), der Rahmen ist ein Pfad mit `fill-rule="evenodd"`, der Schatten ein `<filter>` (Gauß über `SourceAlpha`,
   Versatz, Farbe) an der Gruppe um beides.
8. **Format (FormatVersion 8, `versionEffekte`):** Attribute an `s:ansicht`, nur geschrieben, wenn gesetzt:
   `s:rahmen="BREITE #RRGGBBAA"`, `s:ecken="RADIUS"`, `s:bildschatten="WINKEL LÄNGE WEICH #RRGGBBAA"` (Schreibweise wie
   `s:schatten`, §8.5). Fehlt eines, ist es ungültig oder steht es in einer Datei unter Version 8, gilt es als nicht
   gesetzt (Darstellung, kein Schaden). Ein ganz durchsichtiger Schatten wird beim Setzen zum Nullwert und nicht
   geschrieben. Die neue Version verhindert, dass ein älteres Schnapp die Effekte beim
   Speichern still verliert. Beispiel `testdata/format/effects`, docs/format.md §7.6, Grenzen §10.
   Rettungskopie (`fileformat.Angaben`, `SetzeAngaben`) und `Abzug` tragen die Effekte mit.
9. **Editor:** Die Leinwand zeigt die Effekte als Vorschau um das Bild: Rahmen und Schatten als ein Bild des
   Renderers (`render.Effektrand`, ohne die Ansicht), darüber die Ansicht, an der inneren Kontur abgeschnitten (auch
   die Objekte, wie im Ergebnis). Beim Zuschneiden (Vollansicht) zeigt er sie nicht. Einpassen umfasst die Effekte.
   Treffer, Griffe und Einrasten bleiben in der Ansicht. Unter der ganzen Effektfläche liegt das Schachbrett des
   durchsichtigen Rands (ADR-0059 Punkt 4): Auf dem dunklen Grund des Editors wäre ein schwarzer Schatten sonst nicht
   zu sehen. Abweichung vom Ergebnis: Den Schatten der Vorschau wirft die ganze Kontur, als wäre das Bild deckend;
   unter durchsichtigen Stellen der Ansicht zeigt der Editor das Schachbrett bzw. den Grund.
10. **Bedienung (Teil 1):** Menü Bild, eigene Gruppe: „Border“, „Rounded corners“, „Drop shadow“ als Schalter mit
    Haken, je ein Rückgängig-Schritt; Einschalten setzt die Voreinstellung mal Faktor des Originals
    (`document.KantenFaktor`): Rahmen 4 Pixel dunkelgrau (#333333), Ecken 12 Pixel, Schatten 135°, Länge 6, Weich 16,
    Schwarz 50 %; Ausschalten setzt den Nullwert. Grau während eines Zugs, beim Speichern und beim Zuschneiden nicht
    (wirkt auch dort). Die Fußzeile meldet, was geschah. Feineinstellung (Breite, Farbe, Radius, Richtung, Weichheit)
    in der rechten Leiste ist eine eigene Karte (Teil 2).
11. **Budget:** `render.Pruefe` zählt die Fläche des Effektbilds mal `fuellGewicht` (Ecken und Rahmen), mit Schatten
    zusätzlich mal `schattenGewicht`, und das Skalieren von der Effektgröße aus.

**Nicht Teil dieser Entscheidung:** eine Abriss-Kante am Bildrand (die Kantenformen der Nähte am Rand des ganzen
Bilds) — eigene Karte; Effekte in Schnellstilen oder Voreinstellungen je Aufnahme.

## Folgen
- Ein Screenshot lässt sich ohne Bildbearbeitung für eine Anleitung absetzen, nicht zerstörend und rückgängig.
- Das sichtbare Bild der Arbeitsdatei ist größer als die Ansicht; der Leser verlässt sich ohnehin nicht darauf
  (docs/format.md §2.3). Ein älteres Schnapp meldet eine Datei mit Effekten als neuere Fassung.
- Jeder Weg, der aus dem exportierten Bild auf Ansichtskoordinaten schließt, muss den Versatz kennen (Agenten,
  Punkt 6).

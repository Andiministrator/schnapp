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
   `scale / 100` teilen, dann `offset` abziehen (docs/agents.md; Nachtrag 1 Punkt 4: dazu `effect_size`). `--annotate`
   und MCP setzen keine Effekte.
7. **SVG-Export:** `viewBox` beginnt bei (−x, −y) des Versatzes und umfasst die Effektgröße (die Inhalte behalten ihre
   Koordinaten), `width`/`height` die Ausgabegröße. Die Kacheln liegen in einer Gruppe mit einer Maske der inneren
   Kontur (kein `clip-path`: rsvg/cairo schneidet damit jede Ebene für sich geglättet, übereinanderliegende Kanten
   decken dann doppelt), der Rahmen ist ein Pfad mit `fill-rule="evenodd"`, der Schatten ein `<filter>` an der Gruppe
   um beides: `SourceAlpha` erst versetzt, dann weichgezeichnet (Nachtrag 1 Punkt 1), dann gefärbt.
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

## Nachtrag 1 (30.11.2026): Kritik 88ed9135 (Fable; F-1239 bis F-1246)

**Status:** Akzeptiert (Claude Opus 5.5).

1. **SVG-Schatten** (F-1239): Der Filter versetzt `SourceAlpha` erst und zeichnet dann weich. Umgekehrt fehlte oben
   und links, was die Unschärfe außerhalb der Filterfläche (= Effektrahmen) gehabt hätte; sichtbar unter einem
   halbdurchsichtigen Rahmen.
2. **Vorschau und Speicher** (F-1240, F-1241, offen, Karte #421 „Bildeffekte: Vorschau nur als Ring“): `render.Effektrand`
   rechnet die ganze Effektfläche im Bild des Editors (8K rund 0,75 s, eine präparierte Datei an der Budgetgrenze rund
   24 s), und `render.Bild` hält mit Effekten bis zu vier Vollbilder zugleich; das Budget zählt nur Zeit. Bis zur
   Behebung bewusst so: Alltagsgrößen (bis 4K) bleiben unter 0,2 s.
3. **Voreinstellung des Schattens** (F-1242): `StandardBildschatten` bleibt in den Grenzen (Länge ≤ 1000, Weich ≤ 200);
   ab Faktor 13 tat „Drop shadow“ sonst still nichts.
4. **Agenten** (F-1243): Neben `offset` nennen `--export --json` und MCP `export` `effect_size` (Größe mit Effekten bei
   100 %); der wirksame Faktor auch einer begrenzten Ausgabe ist je Achse `width / effect_size[0]` bzw.
   `height / effect_size[1]`. Beide Felder stehen, sobald Rahmen oder Schatten das Bild größer machen als die Ansicht,
   auch bei Versatz (0, 0) (Sitzungs-QA Q-7, Verify V-1, V-2). Punkt 6 ist insoweit ergänzt.
5. **Doku** (F-1244): Punkt 7 nennt die Maske statt `clip-path`.
6. **Drucken** (F-1245): Die Ausrichtung folgt der Effektgröße.
7. **Tests und Mutanten** (F-1246): Zeichnen der Vorschau ohne Fenster (`TestEditorZeichnetBildeffekte`), Kosten mit
   Sollwerten, Prüfung der Rettungskopie am Abzug mit Effekten, Rundung des Versatzes, `s:rahmen` mit Anhängsel;
   Mutanten BE51 bis BE63.

## Nachtrag 2 (30.11.2026): Verify b85c80e und Sitzungs-QA (Fable; F-1247 bis F-1252)

**Status:** Akzeptiert (Claude Opus 5.5).

1. **`offset` und `effect_size` auch bei Versatz (0, 0)** (F-1249): Beide stehen, sobald Rahmen oder Schatten das Bild
   größer machen als die Ansicht, nicht erst bei verschobener Ansicht.
2. **Umrechnung je Achse** (F-1250): `x · effect_size[0] / width − offset[0]`, `y · effect_size[1] / height −
   offset[1]`; jede Achse wird für sich gerundet.
3. **Drucken hochkant** (F-1251) mit Test; Drehbuch `stauchkante-formen-96` auf die längere Liste im Menü Bild
   umgestellt (F-1247); Doku-Nachzug (F-1248, F-1252). Mutanten BE64, BE65.


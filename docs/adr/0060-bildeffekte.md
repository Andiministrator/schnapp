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


## Nachtrag 3 (30.11.2026): Vorschau nur als Ring, Rendern ohne Zwischenbilder (Karte #421; F-1240, F-1241)

**Status:** Akzeptiert (Claude Opus 5.5).

1. **Ganzzahliger Schatten der Bildeffekte** (`internal/render/effektschatten.go`): dieselben Durchgänge wie bisher
   (drei Kastenfilter aus `KastenBreiten`, unter σ = 2 ein Gaußkern, hier auf die Summe 4096 gerundet), aber in ganzen
   Zahlen ohne Teilen zwischen den Durchgängen; geteilt wird einmal am Ende (`effektSchatten.deckung`, gerundet). Eine
   Summe ganzer Zahlen hängt nicht von der Reihenfolge ab: Jedes Rechteck lässt sich für sich rechnen (mit der
   Reichweite als Rand) und ergibt dieselben Bits wie die ganze Fläche. Die Gleitkomma-Fassung (`schattenUnter`) wich
   davon um höchstens eine Stufe der Deckkraft des Schattens ab (unter durchscheinenden Bildpixeln können die
   Farbkanäle des gemischten Pixels bei kleiner Deckkraft stärker abweichen, gemessen bis 13 Stufen bei Deckkraft
   16 bis 45, F-1256); die Bildeffekte rechnen ab jetzt nur noch ganzzahlig, die
   Ebenenschatten bleiben bei `schattenUnter`. Größte Werte (Weich 200, Kästen 199/199/201) bleiben unter 2⁶⁴.
   Gewählt statt eines Rings in Gleitkomma: Eine laufende Summe in Gleitkomma hängt von ihrem Anfang ab, ein Ring wäre
   nicht bitgleich zur ganzen Fläche zu bekommen (Widerlegungsbedingung von F-1240).
2. **Renderer** (F-1241): `mitEffekten` legt nur das Ergebnis an. Bild und Rahmen kommen pixelweise aus der Kontur
   (`kontur.pixel`, `kontur.zeile`, dieselbe Rechnung wie das frühere Zwischenbild), der Schatten in Kacheln (höchstens
   1024 Zeilen, Zwischenspeicher rund 8 MiB je Kachel, bis zu 8 Kerne, Puffer je Kern wiederverwendet); unter dem
   größeren Balken des Kreuzes aus deckenden Bildpixeln rechnet er keinen Schatten und kopiert das Bild (Over mit
   Deckkraft 255 ergibt genau das Bildpixel). Gemessen (16 Kerne): 8K mit den Voreinstellungen 0,52 s → 0,07 s;
   16384² mit den größten Effekten 20 s → 9,6 s, HeapSys 7843 → 4867 MiB bei 3575 MiB ohne Effekte. Neben dem
   Ergebnis legt ein Aufruf auf einem Kern höchstens 3 × 8 MiB an (`TestMitEffektenSpeicher`).
3. **Editor** (F-1240): `render.Effektrand` rechnet den Schatten nur im Ring um `EffektrandInnen` (so weit innen,
   dass die Unschärfe nur voll gedeckte Pixel der Kontur sieht), füllt das Innere mit der Farbe des Schattens und legt
   den Rahmen danach pixelweise darüber, auch wo er im Inneren liegt (ein Schnitt mit dem glatten Teil war gleichwertig
   und entfiel mit dem Mutanten BE73); bitgleich zur ganzen Fläche (`TestEffektrandWieGanzeFlaeche`). Ab einer Effektfläche über
   `effektSofort` (4 Mi Pixel) rechnet eine Goroutine; bis ihr Bild da ist, zeigt die Leinwand Schachbrett und
   Kontur ohne Rahmen und Schatten. Jede Rechnung hat einen eigenen Kanal; eine überholte endet, ohne ihr Bild zu
   setzen. Abgeholt wird im Bild (`effektPruefen`) und nach jedem Ereignis (`nachEreignis`). Gemessen: 1080p 8 ms
   (vorher 43 ms), 4K 22 ms, 8K 72 ms im Hintergrund (vorher 746 ms im Bild), 16384² mit den größten Effekten 2,3 s im
   Hintergrund (vorher 24 s im Bild). Eine Rechnung im Hintergrund läuft beim Schließen zu Ende; sie schreibt nichts.
4. **`RundDeckung`** tastet nur noch Pixel auf dem Bogen ab: Liegt der fernste der 64 Abtastpunkte im Kreis, ist das
   Pixel voll, liegt schon der nächste draußen, leer — dasselbe Ergebnis (`TestRundDeckungAbkuerzungGleich`).
5. **Budget unverändert:** Die Kosten der Effekte (Punkt 11) zählen weiter die ganze Effektfläche; die Rechnung ist
   jetzt billiger, die Schätzung damit vorsichtig. Der Nebenbefund aus F-1241 (32768×8192 mit den größten Effekten:
   `Pruefe` lehnt ab, `SetzeBildeffekte` nimmt an) bleibt für Teil 2 (Karte #420), wo die Werte in der Leiste frei
   wählbar werden.
6. **Mutanten** BE21 bis BE24 und BE29 auf den neuen Code nachgezogen, neu BE66 bis BE82 ohne BE73 (gleichwertig,
   gestrichen mit dem Schnitt); 81/81 rot.

## Nachtrag 4 (30.11.2026): Kritik f4691c24 (Fable; F-1253 bis F-1256)

**Status:** Akzeptiert (Claude Opus 5.5).

1. **Höchstens eine Rechnung im Hintergrund** (F-1253): Ändert sich der Schlüssel, während eine Rechnung läuft, startet
   keine weitere; beim Abholen ihres überholten Bilds startet die Rechnung des dann aktuellen Schlüssels. Das zuletzt
   gerechnete Bild bleibt stehen, bis das neue da ist, solange die Ansicht gleich groß ist (auch über Zuschneiden
   hinweg, dort nur nicht gezeigt). Vorher stapelten 20 Wechsel 21 Goroutinen, und die Vorschau verschwand bis zur
   Antwort — mit Karte #420 (Regler) je Bild. Tests `TestEffektVorschauStapeltNicht`, `TestEffektVorschauAndereGroesse`.
2. **Deckung je Kachel** (F-1254): Statt eines deckenden Inneren für die ganze Ansicht prüft der Renderer jede Kachel
   im größeren glatten Balken (eigene Kacheln, damit keine über den Rand der Ansicht reicht); `ueber` kopiert Läufe
   deckender Pixel und mischt nur die übrigen. 8K mit einem durchsichtigen Pixel 567 → 86 ms; ganz durchsichtig oder
   überall Deckkraft 254 bleibt bei rund 0,55 s (der Schatten ist dort unter jedem Pixel sichtbar). Die Zahlen in
   Nachtrag 3 Punkt 2 galten nur für ganz deckende Ansichten. Neu gemessen (16 Kerne, `TestEffektMessung`, deckend):
   8K 85 ms, 16384² mit den größten Effekten 5,6 s, HeapSys 4915 MiB bei 3623 MiB ohne Effekte.
3. **Wecken und Abholen getestet** (F-1255): `TestEffektVorschauWecktUndHoltAb` verlangt ein Wecken am Ende der
   Rechnung und das Abholen in `nachEreignis`; Mutanten BE83, BE84.
4. **Doku** (F-1256): Nachtrag 3 Punkt 1 nennt die Schranke für die Deckkraft des Schattens, nicht für das gemischte
   Pixel. `falte32` nennt seine Reserve (47 % von 2³² bei Weich 200, Überlauf ab Weich 257).
5. **Bewusst offen:** `Effektrand` legt weiter ein Vollbild der Effektfläche an (8K 137 MiB, größte Effekte 233 MiB);
   vier Ringstreifen als eigene Bilder brächten an den Stoßkanten Haarlinien bei gebrochenem Zoom (wie die Bretter,
   `randBretter`). Die Schwelle `effektSofort` misst Fläche, nicht Arbeit: Rahmen 500 mit Ecken 4000 auf 1000×1000
   rechnet 65 ms im Bild — mit #420 (Regler) neu zu bewerten.
6. **Mutanten** BE69 und BE75 auf den neuen Code umgestellt, neu BE83 bis BE89.

## Nachtrag 5 (30.11.2026): Verify 72db1250 (Fable; F-1257 bis F-1260)

**Status:** Akzeptiert (Claude Opus 5.5).

1. **Gleicher Schlüssel ohne Neurechnung** (F-1257): Gehört das gehaltene Bild schon zum neuen Schlüssel (Zuschneiden an
   und aus, Hin und Her zwischen zwei Effektständen), rechnet die Vorschau nicht neu; kommt danach ein überholtes Bild
   an, startet keine Rechnung für einen Schlüssel, dessen Bild schon da ist.
2. **Bild nur halten, wenn es wieder gezeigt werden kann** (F-1258): Das Bild wandert nur bei gleicher Ansichtsgröße und
   einem Schlüssel mit Rahmen oder Schatten bzw. beim Zuschneiden mit; ohne Effekte oder bei anderer Größe gibt die
   Vorschau es frei. Während einer Neurechnung liegen altes und neues Bild zugleich im Speicher (16384² mit den größten
   Effekten rund 2,6 GiB) — bewusst, sonst verschwände die Vorschau bis zur Antwort.
3. **Tests** (F-1259): `TestEffektVorschauRechnetNichtDoppelt` zählt die Rechnungen; Mutanten BE90 bis BE92. BE89
   entfällt mit der Größenprüfung bei `da` (doppelt seit Punkt 2).
4. **Doku** (F-1260): CLAUDE.md nennt den Mutantenbereich und die ganzzahlige Unschärfe statt `schattenUnter`.

## Nachtrag 6 (30.11.2026): Verify 85018d14 (Fable; F-1268)

**Status:** Akzeptiert (Claude Opus 5.5).

Kommt eine Rechnung der Vorschau während des Zuschneidens an und gehört zu denselben Effekten, hält die Vorschau ihr
Bild (nicht gezeigt) und zeigt es nach dem Zuschneiden ohne neue Rechnung (`effektAbholen`); vorher wurde es verworfen
und neu gerechnet. Test `TestEffektVorschauZuschneidenWaehrendRechnung`, Mutanten BE93, BE94. Die Verify-Befunde
F-1257 bis F-1260 sind damit abgenommen.

## Nachtrag 7 (02.12.2026): Feineinstellung in der rechten Leiste (Teil 2, Karte #420)

> **Geändert durch ADR-0031 Nachtrag 17 Punkt 12** (Karte #428): Rahmen und Schlagschatten schalten und färben die Zeilen *Border* und *Shadow* im Kopf der Farbe; die Einzelheiten des Schattens stehen unter „▸“. Der Abschnitt trägt nur noch Rahmenbreite und „Rounded corners“.

**Status:** Akzeptiert (Claude Opus 5.5; Punkt 10 sah Teil 2 vor, Andi 30.11.: „arbeite selbstständig“).

1. **Abschnitt „Image effects“** (deutsch „Bildeffekte“) der rechten Leiste, solange das Werkzeug Auswählen ohne
   gewähltes Objekt und ohne Texteingabe aktiv ist (`canvas.SeitenInhalt.Bildeffekte`), unter dem Hinweis „Nothing
   selected“. Drei Kästchen wie „Shadow“ der Ebenen: „Border“, „Rounded corners“, „Drop shadow“; ein Kästchen schaltet
   wie der Menüeintrag (`SchalteBildeffekt`, Voreinstellung mal Faktor). Ist ein Effekt an, stehen darunter:
   - Border: „Width“ (− , Regler, +, Wert in px) und „Color“ (Farbfeld);
   - Rounded corners: „Radius“ (− , Regler, +);
   - Drop shadow: „Direction“ (Scheibe wie beim Ebenenschatten, 15°-Raster, Umschalt frei, Pfeile mit Fokus),
     „Distance“, „Softness“ (− , Regler, +) und „Color“.
   Regler und Felder sind dieselben Bausteine wie beim Schatten der Ebenen (`zeichneWertRegler`, `zeichneScheibe`).
2. **Bereiche** bei Faktor 1, mal Faktor des Originals wie die Voreinstellungen: Breite 1 bis 40 px, Radius 1 bis
   80 px, Länge 0 bis 40 px, Weich 0 bis 20 px, je höchstens `MaxRahmen`, `MaxEcken`, `MaxSchattenLaenge`,
   `MaxSchattenWeich`. Breite und Radius beginnen bei 1: 0 hieße „aus“, und der Abschnitt klappte mitten im Ziehen zu;
   ausschalten geht über das Kästchen. Größere Werte aus einer Datei stehen am Ende des Reglers. − / + ändern um einen
   ganzen Pixel (Tastaturweg).
3. **Farbe über den Farbwähler:** zwei neue Farbziele `canvas.FeldRahmen` und `canvas.FeldBildschatten`. Ein Klick auf
   „Color“ eines Effekts wählt sein Ziel, klappt den Abschnitt „Color“ auf und rollt ihn ins Bild (wie beim Schatten
   der Ebenen). Der Abschnitt erscheint bei den Bildeffekten erst dann (`SeitenInhalt.Farbe`) und zeigt als Reiter
   „Border“ und „Shadow“, soweit an; „Keine“ und Tauschen gibt es dort nicht (ein durchsichtiger Rahmen vergrößerte das
   Bild unsichtbar). Fläche, Regler, Hex, Deckkraft, Pipette, zuletzt benutzte und eigene Farbfelder wirken auf das
   gewählte Ziel; das Farbpaar eines Werkzeugs bleibt unberührt.
4. **Ein Schritt je Änderung, ein Zug je Ziehen:** Kästchen, − / +, Pfeile und Farbfelder setzen die Effekte als einen
   Rückgängig-Schritt. Ziehen an Regler, Scheibe oder im Farbwähler ist ein Zug am Dokument
   (`Dokument.BeginneEffektZug`, `EffektZugSetze`, beendet und abgebrochen wie der Zug eines Objekts mit `BeendeZug`
   bzw. `BrecheZugAb`): Die Vorschau ändert sich mit, Loslassen ergibt einen Schritt (keinen, wenn alles gleich blieb),
   Esc und Zeiger-Cancel stellen her. Rettungskopie und Speichern sehen den Stand vor dem Zug
   (`Dokument.BildeffekteOhneZug`, wie `ObjekteOhneZug`, F-409); Rückgängig, Abzug und `SetzeBildeffekte` warten wie
   bei jedem Zug.
5. **Budget** (Nebenbefund aus F-1241): Effekte, deren Kosten mit der Ausgabeskala allein das Budget des Renderers
   überschreiten (`render.EffektePassen`, nur Rechnen, kein Trockenlauf), nimmt die Sitzung nicht an
   (`Sitzung.EffektePassen`, von der Oberfläche gesetzt; ohne: keine Prüfung). Ein Kästchen, − / + oder Menüeintrag
   tut dann nichts, und die Fußzeile sagt „The effects would be too large for this image.“; im Zug bleibt der letzte
   passende Wert stehen, der Regler hält an. Was erst zusammen mit den Objekten über das Budget kommt, meldet wie
   bisher der Export.
6. **Begriffe** (Sitzungs-QA 30.11. Q-11): „Border“/„Rahmen“ gehört dem Bildeffekt, „Rand“ bleibt „margin“
   (ADR-0059). Der Hinweis am Feld „Keine“ des Spotlights heißt künftig „No outline“/„Kein Umriss“ statt „No
   border“/„Kein Rand“.
7. **Sichtprobe der Vorschau im Hintergrund** (F-1274): Drehbuch `scripts/drehbuecher/bildeffekte-gross-421.txt` mit
   einem Testbild 2600 × 1800, das `go run ./scripts/testbild-gross ZIEL.png` erzeugt (kein großes PNG im Repo);
   gefahren am 02.12.: Rahmen, Ecken und Schatten erscheinen ohne weitere Eingabe, Zuschneiden zeigt keine Effekte,
   Rückgängig nimmt den Schatten. Sichtprobe der Leiste: `scripts/drehbuecher/bildeffekte-leiste-420.txt`.
8. **Vorschau beim Ziehen** (gemessen 02.12., `TestEffektMessung` mit `SCHNAPP_MESSUNG=1`): Unter `effektSofort`
   (4 Mi Pixel) rechnet die Vorschau im Bild. An den Enden aller Regler (Rahmen 40, Ecken 80, Schatten 40/20 mal
   Faktor) kostet `render.Effektrand` 8 ms bei 1000 × 1000, 9 ms bei 1920 × 1080 und 13 ms bei 2400 × 1600; Ziehen
   bleibt flüssig, eine Drossel ist nicht nötig. Darüber rechnet die Vorschau wie bisher im Hintergrund, höchstens
   eine Rechnung zugleich (Nachtrag 4): Beim Ziehen springt sie dort zum jeweils letzten fertigen Stand.
9. **Tests und Mutanten:** `internal/canvas/bildeffekteleiste_test.go`, `internal/document/effektzug_test.go`,
   `internal/render/effektepassen_test.go`, `TestBildeffekteImZugNichtGeschrieben` (fileformat),
   `internal/ui/bildeffekteleiste_test.go`; Mutanten BE96 bis BE147 ohne BE102 und BE117 in `scripts/mutanten/bildeffekte.json` (gleichwertig: Kennungen beginnen bei 1, und das Dokument prüft `MaxRahmen` ein zweites Mal).

## Nachtrag 8 (02.12.2026): Kritik zu Nachtrag 7 (Fable, F-1275 bis F-1278)

**Status:** Akzeptiert (Claude Opus 5.5, Kritik durch Fable 5.2).

1. **Deckkraft der Effektfarben mindestens 1/255** (F-1275, F-1276): Ganz durchsichtig schaltete sich der
   Schlagschatten über `norm` ab und verlor Richtung, Länge und Weichheit; im Farbzug sprang das Farbziel dann auf den
   Rahmen und färbte ihn um. Ein ganz durchsichtiger Rahmen vergrößerte das Bild unsichtbar (gegen Nachtrag 7
   Punkt 3). `mitEffektFarbe` klemmt die Deckkraft beider Ziele auf mindestens 1; „0 %“ im Feld ergibt 1/255.
   Zusätzlich hält ein Farbzug sein Ziel ab dem Beginn fest (`Sitzung.farbZugFeld`), als zweite Sicherung.
2. **Über dem Budget verkleinern** (F-1277): Die Sitzung nimmt einen Wechsel an, wenn die neuen Effekte ins Budget
   passen oder nicht teurer sind als die jetzigen (`render.EffekteAnnehmbar`, `Sitzung.EffektePassen` mit altem und
   neuem Stand). Wer über dem Budget steht (größere Ausgabeskala, `--ignore-limit`), kann mit − und Ziehen verkleinern.
3. **Farbziel nicht kleben lassen** (F-1278): Ein Werkzeugwechsel und die Wahl eines Felds des Werkzeugs (Farbpaar
   links, Reiter eines Objekts) geben das Farbziel der Bildeffekte auf, wie beim Schatten der Ebenen (Sichtprobe
   #363). Danach wirken Hex, Pipette und Farbliste wieder auf das Werkzeug.
4. Tests `internal/canvas/bildeffekte_farbziel_test.go`, `TestEffekteAnnehmbar`; Mutanten BE148 bis BE154 ohne BE151
   (zunächst als gleichwertig gestrichen; die Begründung trug nicht, siehe Nachtrag 9 Punkt 4).

## Nachtrag 9 (02.12.2026): Verify zu Nachtrag 8 (Fable, F-1279 bis F-1282)

**Status:** Akzeptiert (Claude Opus 5.5, Verify durch Fable 5.2).

1. **Drehen und Umfärben über dem Budget** (F-1280): Die Kosten hängen über den Rahmen des Schattens schwach von der
   Richtung ab (am kleinsten bei 45°, 135° …); „nicht teurer“ lehnte deshalb jeden Drehschritt in eine Richtung ab, ab
   135° in beide. `render.EffekteAnnehmbar` nimmt einen Wechsel, der nur Farben oder die Richtung ändert, immer an
   (`nurRichtungOderFarbe`); Einschalten, Länge, Weichheit, Breite und Radius bleiben an den Kosten gemessen.
2. **Im Zug gegen den Stand davor** (F-1281): `Sitzung.effektePassen` vergleicht mit `BildeffekteOhneZug`, nicht mit dem
   laufenden Zugwert. Wer über dem Budget den Regler zu weit zurückzieht, kann im selben Zug bis zum Stand vor dem Zug
   zurück; nach dem Loslassen gilt der neue Stand.
3. **Objektwahl gibt das Farbziel auf** (F-1279): Wählt man ein Objekt (`setzeAuswahl` mit Hauptauswahl), endet das
   Farbziel der Bildeffekte wie beim Werkzeugwechsel; nach dem Abwählen färben Hex, Pipette und Farbliste nicht wieder
   ungefragt den Rahmen.
4. **Strg+A im Zug gesperrt, BE151 zurück** (F-1282): `KannAlleWaehlen` verlangt `!Zieht()` und keine Texteingabe. Ein
   Wechsel der Auswahl im Farbzug (vorher über Strg+A) ließ das aktive Feld wechseln; `farbZugFeld` hält das Ziel, der
   Mutant BE151 ist nicht gleichwertig und wieder aufgenommen.
5. Durchsichtige Effektfarben aus einer Datei oder Rettungskopie bleiben lesbar wie bisher; die Klemme gilt in der
   Bedienung (Punkt 1 von Nachtrag 8), ein Hex-Eintrag macht sie wieder deckend. Tests `TestEffektFarbzielObjektwahl`,
   `TestEffektFarbzugZielBeiAuswahl`, `TestEffekteUeberBudgetVerkleinern`, `TestEffekteAnnehmbar`; Mutanten BE151,
   BE155, BE156, BE158, BE159 (BE157 gleichwertig: ein ein- oder ausgeschalteter Schatten unterscheidet sich in `An`).

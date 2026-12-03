# ADR-0062: Beschriftungen drehen

## Status
Akzeptiert (Andi, 03.12.2026: „ich folge deinen empfehlungen, aber die kurzbefehle für 90° hätte ich schon gern jetzt“;
Fragen 1 und 2 wie empfohlen, Frage 3 siehe Punkt 5). Vorgeschlagen von Claude Opus 5.5, 03.12.2026, Karte #324 in Sprint 14. Wunsch Andi, 25.11.2026: Objekte nicht nur in
der Form ändern, sondern auch drehen, wie bei Snagit. Abnahme der Bedienung über das Muster
`docs/adr/bilder/0062-drehen-muster.png` (Fragen am Ende, beantwortet).

## Kontext
Alle Beschriftungen liegen achsparallel im Original: Kasten und Ellipse (`document.Kasten`, auch Spotlight), Text und
Sprechblase (`document.Text`), Nummer, Stempel, Lupe als Rechtecke; Pfeil, Linie, Textmarker und Freihand als Punkte.
Wer einen Hinweis schräg an eine schräge Kante legen oder einen Stempel „aufdrücken“ will, kann es nicht. Pfeile und
Freihand drehen sich heute schon über ihre Punkte (Griffe an den Enden), nicht aber als Ganzes.

Die Rechnungen hängen an der Achsparallelität: Treffer, Griffe, Einrasten, `Grenzen`/`Reichweite`/`Huelle`, die
Sichtbarkeitsprüfungen je Stück (Nähte, Zuschnitt, ADR-0023 Nachträge 13 bis 22), der Renderer (Vielecke in
Originalkoordinaten, je Stück verschoben), der Editor (Gio, gleiche Teile), der SVG-Export (Elemente je Kachel) und das
Format. Die Abbildung Original → Ansicht ist je Stück eine reine Verschiebung; eine Drehung in Originalkoordinaten
verträgt sich damit (das Stück schneidet das gedrehte Vieleck wie heute ein achsparalleles).

## Entscheidung

1. **Was sich dreht:**
   - **Mit Winkel am Objekt:** Kasten und Ellipse, Text und Sprechblase (auch Textfeld mit fester Breite), Nummer
     (die Ziffer dreht mit), Stempel.
   - **Über die Punkte:** Pfeil, Linie, Textmarker, Freihand. Drehen rechnet die Punkte (beim gebogenen Pfeil auch
     den Biegepunkt) um die Mitte ihrer Grenzen neu; kein neues Attribut, kein Formatwechsel. Freihand rundet wie
     beim Verschieben auf 1/100 px (ADR-0049 Nachtrag 2).
   - **Nicht:** Schwärzen, Verpixeln, Weichzeichnen (Pixel, ADR-0008), Lupe (Quelle und Ziel bleiben Bildausschnitte
     in Bildrichtung), Spotlight (die Fläche außen hängt am Bildrand; später möglich, nicht jetzt).
2. **Modell:** Feld `Drehung float64` an Kasten, Text, Nummer, Stempel — Grad im
   Uhrzeigersinn um die Mitte des ungedrehten Rahmens, Nullwert 0, gespeichert in (−180, 180], auf 1/100 Grad
   gerundet. Ort, Größe und Griffe bleiben im ungedrehten Rahmen („lokal“); eine Rechnung `document.Drehung`
   (Matrix hin und zurück, `Gedreht(p)`, `Lokal(p)`) gilt für Treffer, Hülle, Renderer, Editor und Export.
   - `Grenzen` (Treffer-Rahmen, Einrasten, Auswahlrahmen mehrerer) wird bei Drehung ≠ 0 das achsparallele Rechteck um
     die gedrehte Gestalt; `Reichweite`/`Huelle` ebenso. Treffer prüfen den Punkt **lokal** (zurückgedreht).
   - Die Sprechblase dreht den Körper; die Spitze bleibt ein Punkt im Original (`Text.Spitze`) und wird beim
     **Drehen** mitgedreht (der Punkt wandert um die Mitte), sonst nicht angefasst. Das Dreieck setzt auf dem gedrehten
     Körper an (`spitzeAufUmriss` rechnet lokal, Spitze lokal zurückgedreht).
   - Der Ebenenschatten bleibt in Bildrichtung (Licht von oben links bleibt oben links), weil er aus der Deckung der
     fertigen Ebene entsteht (`render.schattenEbene`), nicht aus dem Objekt.
3. **Zeichnen, eine Rechnung:** Alle drehbaren Objekte liefern ihre Teile schon als Vielecke (Kasten-Strich
   `NeuerKastenStrich`, Ellipse `ZerlegeEllipse`, Stempel `StempelTeile`, Glyphen über `KernPaar`/Umrisse, Schild,
   Blasenkörper). Gedreht wird **nach** dem Zerlegen: jeder Punkt geht durch `Drehung.Gedreht`. Strichart-Stücke,
   Ecken und Umbruch bleiben damit lokal gleich. Renderer und Editor füllen dieselben gedrehten Teile (der Editor wie
   heute aus Teilen, kein `op.Affine` über einer anderen Geometrie), je Stück beschnitten wie bisher.
   - **Sichtbarkeit** (Text an der Naht, `TextSichtbar`, `koerperSichtbar`, `EllipseSichtbar`, Sprechblasen-Spitze):
     bei Drehung ≠ 0 prüft eine Rechnung das gedrehte Vieleck der Gestalt (Rahmen bzw. Umriss) gegen die sichtbaren
     Rechtecke (`Stuecke`); genauer als die Hülle, damit ein ganz verborgener gedrehter Text nicht im SVG landet
     (Rekonstruktionsregel wie F-760).
   - **SVG-Export und Arbeitsdatei:** Element mit `transform="rotate(W CX CY)"`; der Export schreibt je Kachel wie
     bisher. Text bleibt `<text>` (Suchbarkeit); die Glyphen-Darstellung im Editor und Renderer stimmt mit rsvg bis auf
     die bekannte Schrift-Abweichung überein.
   - **Budget:** gedrehte Teile kosten gleich viel wie ungedrehte; die Füllkosten zählen die Fläche der Hülle
     (Trockenlauf wie heute).
4. **Format:** `s:drehung="GRAD"` an `kasten`, `text`, `nummer`, `stempel` (docs/format.md §8, neuer Absatz),
   **FormatVersion 10** nur mit einer Drehung ≠ 0 (`versionDrehung`); ältere Leser melden die Datei als neuer
   (§ Versionsregel), statt sie ungedreht zu zeigen oder beim Speichern die Drehung zu verlieren. Ein Wert außerhalb
   (−180, 180] oder nicht endlich ist beschädigt. Beispiel `testdata/format/rotation`.
5. **Bedienung (Muster):**
   - **Drehgriff:** ein runder Griff 24 dp über der Mitte der Oberkante des (gedrehten) Auswahlrahmens, verbunden
     durch eine kurze Linie. Ziehen dreht um die Mitte; **Umschalt** rastet in 15°-Schritten ein, nahe 0/90/180/270°
     rastet es ohne Umschalt auf 2° Nähe ein (wie Einrasten, Alt schaltet es ab). Zeiger: Drehpfeil
     (`canvas.ZeigerDrehen`; Breeze hat keinen, eigener Zeiger nach ADR-0021 Nachtrag 18 Ausweichliste). Während des
     Ziehens zeigt die Fußzeile den Winkel.
   - **Griffe am gedrehten Objekt** stehen an den gedrehten Ecken und Seitenmitten und ändern die Größe lokal (die
     gegenüberliegende Kante bleibt im Bild stehen); der Größen-Zeiger dreht mit (nächster der vier Pfeilzeiger).
     Einrasten wirkt beim Verschieben über die Hülle, beim Ändern der Größe eines gedrehten Objekts nicht.
   - **Leiste:** Feld „Drehung“ (Grad, eintippbar, Pfeil hoch/runter ±1°, mit Umschalt ±15°) mit den Knöpfen ↺ ↻
     (90°) und „0°“ (zurücksetzen) im Abschnitt der Eigenschaften des gewählten Objekts, bei mehreren „Gemischt“.
   - **Menü Ebene:** „Um 90° rechts drehen“ (**Strg+R**), „Um 90° links drehen“ (**Strg+Alt+R**), „Drehung
     zurücksetzen“ (ohne Kürzel); Strg+R ist frei (R allein ist das Rechteck, Strg+Umschalt+R die Leiste der
     Aufnahmen), F1-Paar „Drehen 90° rechts / links“. Wirkt auf alle gewählten (mehrere um die gemeinsame Mitte).
   - **Mehrere / Gruppe:** Der Drehgriff am gemeinsamen Rahmen dreht alle um dessen Mitte: Winkel-Objekte bekommen
     Winkel **und** neue Lage, Punkt-Objekte neue Punkte; ein Rückgängig-Schritt.
   - **Texteingabe** an einem gedrehten Text läuft gedreht an Ort und Stelle (Schreibmarke und Markierung gedreht).
6. **Agenten:** `--annotate`/MCP `rotation` (Grad) bei `rect`, `ellipse`, `text`, `step`, `stamp`; Pfeil, Freihand und
   Textmarker drehen über ihre Punkte (der Agent gibt die Punkte schon gedreht an).
7. **Umsetzung in Teilen:** (a) Modell, Renderer, Format, Export, `--annotate` (ohne Oberfläche, Mutanten,
   Rastervergleich Renderer gegen rsvg je Art bei 0°, 30°, 90°); (b) Editor: Zeichnen, Treffer, Griffe, Drehgriff,
   Zeiger, Leiste, Menü Ebene mit den 90°-Kürzeln Strg+R/Strg+Alt+R (Andi wollte sie „jetzt“: mit Teil b, dem
   ersten Teil, in dem Winkel-Objekte im Editor drehen), Sichtprobe; (c) Drehen mehrerer und von Gruppen, Texteingabe gedreht.

## Konsequenzen
- Viele Stellen rechnen künftig „lokal“: jede neue Objektart muss sagen, ob sie dreht. Ein Test zählt die Arten
  (wie `annotate.Typen`) und verlangt die Entscheidung.
- Sichtbarkeit gedrehter Objekte an Nähten ist genauer als die Hülle, aber eine neue Rechnung (Vieleck gegen Rechteck);
  sie braucht eigene Mutanten.
- Der Editor zeichnet Text heute aus Glyphenumrissen (`internal/ui/textsatz.go`); gedrehter Text bleibt auf diesem Weg,
  nicht über den Gio-Shaper.
- Kein Weg zurück ohne Formatsprung: Dateien mit Drehung lesen nur Versionen ab 10.

## Fragen an Andi (beantwortet 03.12.2026)
1. Nummer und Stempel drehbar: ja. 2. Leichtes Einrasten bei 0/90/180/270° ohne Umschalt: ja. 3. Kurzbefehle für 90°:
   jetzt — Strg+R und Strg+Alt+R (Punkt 5, Teil b).

## Nachtrag 1 (03.12.2026, vor der Umsetzung): FormatVersion 11

**Status:** Akzeptiert (Claude Opus 5.5; reine Nummernfolge, keine Entscheidung in der Sache).

Punkt 4 nannte FormatVersion 10; die hat inzwischen der Objektrand belegt (`versionRand`, ADR-0021 Nachtrag 31,
Karten #429/#430). Die Drehung bekommt **FormatVersion 11** (`versionDrehung`), sonst gilt Punkt 4 unverändert;
„Dateien mit Drehung lesen nur Versionen ab 11“ (Konsequenzen).

## Nachtrag 2 (03.12.2026, Teil a umgesetzt): Festlegungen bei der Umsetzung

**Status:** Akzeptiert (Claude Opus 5.5, Karte #324 Teil a; Festlegungen im Rahmen von Punkt 2 bis 6, keine neue Weiche).

1. **Mitte der Drehung:** Kasten und Stempel die Mitte des Bereichs, Nummer die Mitte des Kreises, Text die Mitte des
   **Schilds** (gemessene Tinte samt Innenabstand, beim Textfeld über die feste Breite), unabhängig von der Form der
   Blase (der Körperrahmen einer runden Blase ist zum Schild mittig, die Wolke nicht genau). Folge: Die Mitte hängt an
   der Schriftmessung wie das Schild selbst; ein Leser mit anderer Schrift dreht um einen leicht anderen Punkt, und ein
   geänderter Inhalt verschiebt die Mitte (die Texteingabe gedreht, Teil c, muss das berücksichtigen).
2. **Lokal und global:** Alle Rechnungen der Gestalt (`Spitzendreieck`, `Sprechblase`, `Blasenkoerper`,
   `Gedankenkreise`, `TextGestalt`, `StempelTeile`, `Zeilen`, `Striche`, `EllipsenUmriss`, `NeuerKastenStrich` …)
   liefern auch für ein gedrehtes Objekt den **ungedrehten** Rahmen (beim Text mit zurückgedrehter Spitze,
   `Text.lokal`); wer zeichnet, dreht danach mit `DrehungVon(o).Gedreht`. Global (gedreht) sind nur `Grenzen`,
   `Huelle`, `Reichweite`, die Treffer `Enthaelt`/`ImKoerper`/`ImGedankenkreis` und die Sichtbarkeit
   (`TextSichtbar`, `NurSpitzeSichtbar`, `EllipseSichtbar`, `ObjektSichtbar`). `document.Lokal(o)` liefert das
   ungedrehte Objekt für Zerlegen und Export.
3. **Spotlight:** `pruefe` lehnt ein Spotlight mit Drehung ≠ 0 ab, `DrehungVon` liefert dort immer die Nulldrehung,
   der Leser übergeht `s:drehung` an `s:aussen="true"`, `--annotate` kennt `rotation` am Spotlight nicht.
4. **Hüllen:** `Grenzen` der Ellipse ist die genaue Hülle der gedrehten Ellipse (Halbachsen plus halber Strich), sonst
   die Hülle des gedrehten ungedrehten Rahmens; Nummer: Kreis vereint mit den gedrehten Ziffern. `Reichweite` gedreht
   ist die Hülle der gedrehten Reichweite des ungedrehten Objekts (großzügig; `ObjektSichtbar` damit auch). Genau ist
   nur, was Klartext in den Export bringt: Text, Schild, Körper, Dreieck, Kreise (`TextSichtbar`). Grenze: Eine
   gedrehte Nummer, die nur mit der Ecke ihrer Hülle ins Bild ragt, steht mit ihrer Ziffer im SVG-Export (eine Zahl,
   kein Text; ungedreht ist die Reichweite eng).
5. **Sichtbarkeit:** neue Rechnung `konvexSichtbar` (je senkrechtem sichtbaren Abschnitt die Ausdehnung des konvexen
   Vielecks gegen die waagerechten, wie `koerperSichtbar`, F-1075) für das gedrehte Rechteck der Tinte bzw. des
   Schilds und die gedrehten Teile des Körpers; Dreieck und Kreise gedreht über die vorhandenen Rechnungen.
   `EllipseSichtbar` gedreht bleibt konservativ: unsichtbar nur außerhalb der gedrehten Hülle oder mit allen vier
   zurückgedrehten Ecken in der verkleinerten Ellipse.
6. **Renderer:** Ein gedrehter eckiger Kasten läuft wie der runde über die Bereiche (`jeStueck`) statt über
   abgebildete Ecken. Text und Ziffern kommen gedreht aus den Glyphenumrissen (`glyphUmrisse`: Ursprung, Vorschub und
   Paarunterschneidung wie `textBaender`, Kurven in Strecken bis 0,05 px Abweichung, höchstens 64 je Kurve), gefüllt
   mit Richtung (Löcher, nonzero), ohne die Füllungen zu zählen: Sie kosten wie ungedreht (`glyphKostenIn` je Zeile,
   deren gedrehte Hülle sichtbar ist). Ungedrehte Objekte zeichnen unverändert (bitgleich). Vielfache von 90° rechnen
   mit genauen Werten; um 90° gedreht ist das Bild von Kasten, Ellipse, Stempel und Kreis bitgleich zum gedrehten
   ungedrehten Bild (`TestDrehung90WieGedrehtesBild`).
7. **Format:** `s:drehung` am Objektelement, die Darstellung ungedreht in einer **inneren** Gruppe mit
   `transform="rotate(W CX CY)"`, nicht am Objektelement: Dort steht der `filter` des Schattens, der in Bildrichtung
   fallen soll (Punkt 2). Ein gedrehter Kasten wird deshalb ein `<g>` mit dem ungedrehten `<rect>`/`<ellipse>` ohne
   Angaben darin. Der Leser rundet einen gültigen Wert auf 1/100 Grad (`NormDrehung`); ±Inf, NaN, Text und Werte
   außerhalb (−180, 180] sind beschädigt.
8. **`--annotate`/MCP:** `rotation` nimmt jede endliche Zahl und normiert sie (270 → −90); die Spitze einer
   Sprechblase bleibt am angegebenen Punkt. Ein Test hält die Schlüssel des MCP-Schemas gleich denen von
   `annotate` (`TestMcpAnnotateSchluesselWieAnnotate`).
9. **Offen für Teil b:** Der Editor zeichnet gedrehte Objekte noch ungedreht (seine Rechnungen holen die lokale
   Gestalt); Treffer, Griffe und Einrasten der Leinwand (`canvas`) rechnen ungedreht, Auswahlrahmen über `Grenzen`
   zeigen schon die Hülle.

## Nachtrag 3 (03.12.2026, Kritik an Teil a): Sichtbarkeit, nur Spitze, Glyphen je Bereich

**Status:** Akzeptiert (Claude Opus 5.5 nach Kritik und Verify von Fable 5.2, Karte #324; F-1373, F-1375 bis F-1378, F-1382, F-1383).

1. **Sichtbarkeit gedrehter Objekte** (F-1373): `ObjektSichtbar` prüft bei Drehung ≠ 0 das gedrehte Viereck der
   Reichweite des ungedrehten Objekts (`rechteckSichtbar`), nicht die achsparallele Hülle. Ragt nur eine leere Ecke der
   Hülle ins Bild, schreibt der Export nichts (Nummer, Stempel, Kasten, Ellipse). Nachtrag 2 Punkt 4 „Grenze“ entfällt.
2. **Nur die Spitze sichtbar** (F-1376, F-1377): Der Export schreibt dann keine `rotate`-Gruppe (deren Mitte ist die
   des verborgenen Schilds), sondern Dreieck, Kreise und Rand der Spitze schon gedreht; die Filterfläche eines Schattens
   rechnet mit denselben gedrehten Punkten.
3. **Glyphen je Bereich** (F-1375): Gedrehter Text und gedrehte Ziffern füllen je Glyphe nur die Bereiche ihrer
   gedrehten Hülle (Binärsuche über die Abschnitte wie beim ungedrehten Text), nicht die Zeile je Bereich der
   Zeilenhülle. Jeder weitere Bereich einer Glyphe kostet im Trockenlauf eine Glyphe und einen Aufruf
   (`glyphBereichKosten`; Lage je Glyphe aus dem Vorschub der Schrift samt Unterschneidung über sfnt, ohne Umrisse und
   ohne Face; gleich breite Zellen über den Vorschub der Zeile ließen sich mit gestapelten Zeichen ohne Vorschub
   unterlaufen, Verify V-1, F-1382). Die Schätzung liegt bewusst über den echten Füllungen (Zelle seitlich um die Hülle
   der Schrift geweitet).

## Nachtrag 4 (03.12.2026, Teil b umgesetzt): Festlegungen der Oberfläche

**Status:** Akzeptiert (Claude Opus 5.5, Karte #324 Teil b; Festlegungen im Rahmen von Punkt 5, dazu die zwei Fragen,
die der Auftrag offen ließ: mehrere gewählt, Punkt 1). Die Nummer folgt auf Nachtrag 3 (Nacharbeit der Kritik an
Teil a).

1. **Mehrere gewählt (Teil b):** Menü „Rotate 90° right/left“, Strg+R, Strg+Alt+R und „Reset rotation“ sind **grau mit
   Erklärung** („Select a single object to rotate it.“), das Feld „Rotation“ zeigt den Winkel bzw. „Mixed“, ist aber
   gesperrt (grau, kein Fokusziel), ↺ ↻ 0° wirken nicht, und es gibt keinen Drehgriff. Begründung: Jedes um seine eigene
   Mitte zu drehen, bekäme in Teil c eine andere Bedeutung (gemeinsame Mitte, Punkt 5); eine Bedienung, die später
   still ihre Wirkung ändert, ist schlechter als eine, die bis dahin fehlt. Eine gewählte Gruppe zählt als mehrere.
2. **Was dreht wo:** Drehgriff, Feld und Knöpfe nur an Objekten mit Winkel (Kasten, Ellipse, Text, Sprechblase, Nummer,
   Stempel); Menü und Kürzel auch an Pfeil, Linie, Textmarker und Freihand (`document.DreheUm`: Punkte samt Biegepunkt
   um die Mitte der Grenzen, Freihand auf 1/100 px); „Reset rotation“ nur bei einem Winkel ≠ 0 (sonst grau, „The object
   is not rotated.“). Lupe und Spotlight grau („Magnifiers and spotlights cannot be rotated.“), gesperrte oder
   ausgeblendete Ebene grau. Drehen bestätigt eine laufende Texteingabe vorher. Jedes Drehen ist ein Rückgängig-Schritt
   (`Dokument.Ersetzen`, am Drehgriff ein Zug am Dokument); die Spitze einer Sprechblase wandert um den gespeicherten
   Winkelunterschied mit (`DrehMitte`).
3. **Drehgriff:** `canvas.Sitzung.Drehgriff` (Fensterpunkte): Mitte der Oberkante des gedrehten Auswahlrahmens
   (`drehRahmen`: Grenzen des ungedrehten Objekts, beim Text dessen `Huelle`), 24 dp plus 2 dp Rahmenabstand nach außen
   (`SetzeDrehgriffAbstand`), Fangradius max(Toleranz, Abstand/4), geprüft vor den Griffen. Ziehen (`zugDrehen`):
   Winkel beim Druck plus überstrichener Winkel um `document.DrehMitte`; Umschalt rastet auf 15°, sonst nahe einem
   Vielfachen von 90° auf 2°; **nur Alt** schaltet diesen Fang ab, der Menüschalter „Snap to objects“ nicht (er gilt
   Objekten). Alt wirkt sofort (`AltTaste` rechnet auch den Drehzug neu). Die Fußzeile zeigt im Feld Auswahl
   „Rotation N°“, solange gezogen wird (`FussFeld.Dreht`). Gezeichnet: Linie und heller Kreis 6 dp, unter den Griffen.
4. **Zeiger des Drehgriffs:** Gio hat keinen solchen Zeiger, Breeze keinen Namen dafür; ein neuer Name hieße den
   Gio-Patch ändern. Stattdessen verbirgt die Leinwand den Systemzeiger (`pointer.CursorNone` für
   `canvas.ZeigerDrehen`) und zeichnet den Drehpfeil `icons.DrehenRechts` selbst am Zeiger (`zeichneDrehzeiger`).
   Grenze: Er folgt dem Bildtakt des Editors, nicht dem Compositor; ein echter Zeigername über den Gio-Patch bleibt
   möglich.
5. **Griffe und Größe:** `canvas.Griffe` setzt am gedrehten Objekt die Griffe des ungedrehten (`document.Lokal`) an die
   gedrehten Orte; `ZieheGriff` dreht den gezogenen Punkt zurück, ändert die Größe lokal und verschiebt danach so, dass
   der gegenüberliegende Griff (beim Text die obere Ecke der Gegenseite) im Bild stehen bleibt (`zieheGriffGedreht`);
   die Spitze wird direkt gesetzt. Der Größen-Zeiger ist der nächste der vier Pfeilzeiger zur gedrehten Richtung des
   Griffs (`drehZeiger`), beim Zeigen und beim Ziehen. Beim Ändern der Größe eines gedrehten Objekts rastet nichts ein
   (keine Hilfslinien); die Spitze rastet weiter, Verschieben rastet über die Hülle wie bisher.
6. **Treffer:** `canvas.trifft` prüft den zurückgedrehten Punkt gegen das ungedrehte Objekt (ebenso `seitengriffGilt`).
7. **Zeichnen:** `internal/ui/drehung.go` zeichnet Kasten, Ellipse, Text, Sprechblase und Stempel gedreht aus
   denselben Teilen wie `render/drehung.go` (Ellipse `ZerlegeEllipse`, runder Strich `NeuerKastenStrich`, gemustert
   `ZerlegeRundenRahmen`/`RahmenTeile`, Glyphen über `render.GlyphUmrisse`, je Zeile gemerkt und gerichtet gefüllt),
   je sichtbarem Bereich der Hülle beschnitten (`fuelleGedreht` über `jeStueck`), auch in der Vorschau der
   Ebenenliste; der Kreis der Nummer bleibt wie ungedreht, ihre Ziffern kommen aus `render.NummerZiffern`. Der Rand
   dreht über `ZerlegeRand(Lokal(o))` mit gedrehten Punkten. Der Auswahlrahmen eines gedrehten Objekts ist das gedrehte
   Viereck (`canvas.AuswahlUmriss`), 2 dp nach außen. Vergleich mit dem Renderer ohne Fenster bei 0°, 30°, 90°
   (`TestEditorZeichnetGedrehtWieRenderer`: bei 30° und 90° kein grob abweichendes Pixel; bei 0° ohne die Ziffern der
   Nummer, die der Editor ungedreht weiter über Gio setzt).
8. **Texteingabe an einem gedrehten Text (bis Teil c):** Der Text steht während der Eingabe **ungedreht** an seinem
   lokalen Ort (samt zurückgedrehter Spitze und Rand), wie die Einfügemarke; nach dem Bestätigen dreht er wieder. Der
   Drehgriff fehlt in der Eingabe.
9. **Leiste:** Zeile „Rotation“ (Feld, ↺ −90°, ↻ +90°, „0°“) am Ende der Eigenschaften vor „More options“
   (`SeitenInhalt.Drehung`/`DrehungAn`); das Feld nimmt Zahlen mit Komma oder Punkt, „°“ und „−“
   (`canvas.DrehungAusText`), normiert wie gespeichert (370 → 10); Pfeil hoch/runter ±1°, mit Umschalt ±15°, eine
   angefangene Eingabe wird vorher übernommen.
10. **Menü und Übersicht:** Menü Ebene trägt die drei Einträge nach „Ungroup“, die Fußzeile nennt nach dem Drehen
    „Rotation N°“. Die Übersicht F1 hat das Paar „Rotate 90° right / left“ und, damit sie im Startfenster 1200×800
    weiter nicht rollt, das neue Paar „Edit text / select all“.
11. **Offen für Teil c:** Drehen mehrerer und von Gruppen um die gemeinsame Mitte (Drehgriff am gemeinsamen Rahmen,
    Menü, Feld für alle); Texteingabe gedreht an Ort und Stelle; Griffquadrate selbst gedreht zeichnen (heute
    achsparallel an den gedrehten Orten).

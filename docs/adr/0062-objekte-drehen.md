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
   **FormatVersion 10** (seit Nachtrag 1: **11**) nur mit einer Drehung ≠ 0 (`versionDrehung`); ältere Leser melden die Datei als neuer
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
- Kein Weg zurück ohne Formatsprung: Dateien mit Drehung lesen nur Versionen ab 11 (Nachtrag 1; Punkt 4 nannte 10).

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
   *Für Punkt-Objekte überholt durch Nachträge 11 und 12 (Drehgriff und Feld im Werkzeug Auswählen, feste Mitte).*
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
   der lokale Rahmen im Bild starr bleibt — was der Griff nicht bewegt, auch der gegenüberliegende Griff, bleibt stehen
   (`zieheGriffGedreht`; berichtigt in Nachtrag 5 Punkt 7);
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
   Viereck (`canvas.AuswahlUmriss`), 2 dp nach außen. Vergleich mit dem Renderer ohne Fenster
   (`TestEditorZeichnetGedrehtWieRenderer`, seit Nachtrag 5 Punkt 8 je Objekt bei 0°, 30°, 90° und −135°; bei 0° ohne
   die Ziffern der Nummer, die der Editor ungedreht weiter über Gio setzt).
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

## Nachtrag 5 (04.12.2026, Kritik an Teil b): Festlegungen

**Status:** Akzeptiert (Claude Opus 5.5 nach der Kritik von Fable 5.2, Karte #324 Teil b; F-1384 bis F-1391).

1. **Drehen bleibt im sichtbaren Bild** (F-1384): Es gilt die Regel von F-160 (`MinSichtbar`): Menü, Kürzel, Feld,
   ↺ ↻ und „Reset rotation“ drehen nicht, wenn das Objekt danach auf einer Achse nicht mehr sichtbar wäre, auf der es
   vorher sichtbar war (`canvas.Sitzung.drehungSichtbar`; ein schon unsichtbar geladenes Objekt lässt sich so weiter
   drehen, wie beim Verschieben). Die Ablehnung ist `AblehnungSichtbar`; die Fußzeile sagt „Not rotated: the object
   would leave the visible image.“, das Feld zeigt den Fehler (`ui.drehungAbgelehnt`). Der Drehgriff hält am letzten
   gültigen Winkel an (keine Suche nach dem Grenzwinkel). Die Spitze einer Sprechblase wird beim Drehen wie beim Griff
   der Spitze in das gezeigte Bild geklemmt (`spitzeImBild`); eine Spitze im Bild bleibt, wo die Drehung sie hinträgt.
2. **Gedrehter Text bleibt stehen** (F-1385): Ändert sich das Schild eines gedrehten Texts (Inhalt, Schriftgrad,
   Schrift, Schnitt, Ausrichtung, feste Breite, Spitze, Form, Schnellstil, Farben), bleibt die **gedrehte obere linke
   Ecke des Schilds** im Bild stehen (`document.SchildEcke`, `document.MitFesterEcke`: verschiebt den Ort um den
   Unterschied, die Spitze bleibt im Original). Eine Stelle je Weg: `canvas.Sitzung.ersetze` für alle Setter eines
   Objekts, `setzeMehrere` für mehrere, `textBestaetigen` gegen den Stand beim Beginn der Eingabe (`textVor`). In
   der Eingabe selbst steht der Text ungedreht (Nachtrag 4 Punkt 8), die Ecke wird beim Bestätigen festgehalten. Das
   Schild, nicht der Rahmen des runden Körpers: Eine andere Blasenform verschiebt den Text nicht. Die Abhängigkeit der
   Drehmitte von der Schriftmessung (F-1374) bleibt offen.
3. **Bestätigender Druck** (F-1386): Ein Druck, der eine Texteingabe bestätigt, beginnt keinen Drehzug (in der
   Eingabe war kein Drehgriff zu sehen); er wirkt danach wie jeder Druck daneben.
4. **Drehzeiger** (F-1387): Solange die Zeigerform `ZeigerDrehen` ist, verlangt jede Bewegung des Zeigers ein
   Folgebild (`merkeZeiger`), sonst bliebe der selbst gezeichnete Pfeil stehen.
5. **Rahmen in der Eingabe und Hervorhebung** (F-1388): In der Texteingabe stehen Auswahlrahmen und Griffe am
   ungedreht gezeichneten Text (`ui.auswahlZiel` = `document.Lokal`); die orange Hervorhebung aus der Ebenenliste
   zeigt ein gedrehtes Objekt als gedrehtes Viereck (`gedrehteEcken`, 4 dp nach außen).
6. **Drehgriff weicht aus** (F-1389): Läge der Drehgriff außerhalb der Leinwandfläche (`SetzeFenster`), steht er
   gegenüber unter der Mitte der gedrehten Unterkante, im selben Abstand; liegt auch dieser Ort außerhalb, bleibt er
   oben. `Drehgriff` liefert die eine Lage für Zeichnen, Treffer und Zeiger.
7. **Größe am gedrehten Objekt** (F-1390): Die Verschiebung nach dem Ändern der Größe hängt nicht vom Gegengriff ab:
   Der lokale Rahmen bleibt starr, d = R(M′ − M) − (M′ − M) = `dr.Gedreht(M′) − M′` mit der neuen Mitte M′. Die Suche
   nach dem Gegengriff (und `gegenGriff`) entfällt; Nachtrag 4 Punkt 5 ist berichtigt.
8. **Prüfung** (F-1390): Editor gegen Renderer je Objekt (27 Fälle: Blasenformen mit und ohne Füllung, Ränder,
   Textfeld, Striche, gemusterte Kästen und Ellipsen, flache Kästen, Deckkraft, Schatten, Stempel, Nummer) bei 0°,
   30°, 90° und −135°, höchstens 0,2 % (mindestens 4) grob abweichende Pixel je Objekt; dazu je Objekt über zwei
   Nähten. Verglichen werden nur deckende Pixel des Renderers (im durchsichtigen Spalt zeigt der Editor sein
   Schachbrett). Die überlebenden Handmutanten der Kritik stehen als DH1–DH12 in `drehung-ui.json`, die Korrekturen
   als DX1–DX24.
9. **Anzeige** (F-1391): Der Winkel steht mit dem Dezimaltrenner der Sprache (Kontext `decimal separator`, deutsch
   Komma) in Feld, Fußzeile und Meldung; das Feld nimmt weiter Komma und Punkt. Die Fußzeile nennt bei einem einzeln
   gewählten gedrehten Objekt seine eigene Größe (lokal), nicht die Hülle.

## Nachtrag 6 (04.12.2026, Teil c umgesetzt): mehrere und Gruppen drehen, Texteingabe gedreht

**Status:** Akzeptiert (Claude Opus 5.5, Karte #324 Teil c; Festlegungen im Rahmen von Punkt 5, die offenen Fragen des
Auftrags entschieden wie unten; F-1374, F-1379, F-1381, F-1392; aus dem Verify zu Teil b F-1393, F-1394). Nachtrag 4 Punkte 1, 8 und 11 sind damit abgelöst.

1. **Mehrere gewählt und Gruppen** (eine gewählte Gruppe ist mehrere): Menü „Rotate 90° right/left“, Strg+R,
   Strg+Alt+R, die Knöpfe ↺ ↻ und Pfeil hoch/runter im Feld (±1°, Umschalt ±15°) drehen **alle gewählten, die drehen,
   gemeinsam um die Mitte ihres gemeinsamen Rahmens** (Hülle ihrer `Grenzen`, `canvas.drehRahmenMehrerer`), ein
   Rückgängig-Schritt (`Dokument.ErsetzeMehrere`). Eine Rechnung `document.DreheUmPunkt(o, delta, m)`: Objekte mit
   Winkel bekommen den Winkel w+delta (normiert) **und** eine neue Lage — ihre eigene Mitte (`DrehMitte`) wandert um m,
   um den tatsächlich gespeicherten Unterschied, die Spitze einer Sprechblase mit; Pfeil (samt Biegepunkt), Linie,
   Textmarker und Freihand drehen ihre Punkte um m (Freihand auf 1/100 px). Die Gruppenzugehörigkeit bleibt.
2. **Was nicht dreht, bleibt stehen:** Lupe und Spotlight unter den gewählten drehen nicht mit und zählen nicht zum
   gemeinsamen Rahmen (`drehObjekte`); erst wenn **nur** solche gewählt sind, ist Drehen grau („Magnifiers and
   spotlights cannot be rotated.“, `DrehGrundArt`). Begründung: Eine Gruppe aus Pfeil, Text und Lupe soll sich drehen
   lassen; die Lupe ist ein Bildausschnitt in Bildrichtung (Punkt 1). Die Erklärung „Select a single object to rotate
   it.“ und `DrehGrundMehrere` entfallen.
3. **Drehgriff mehrerer:** über der Mitte der Oberkante des gemeinsamen Rahmens (achsparallel), im selben Abstand wie am
   einzelnen Objekt, mit derselben Ausweichregel (Nachtrag 5 Punkt 6); der gemeinsame Rahmen wird 4 dp außen um die
   Rahmen der einzelnen gezeichnet (`canvas.Sitzung.RahmenMehrerer`, `ui.zeichneRahmenMehrerer`). Ziehen ist ein Zug
   des Dokuments über alle drehenden (`BeginneZugMehrere`), gedreht wird um die Mitte beim Druck; der Winkel des Zugs
   beginnt bei 0 und rastet wie beim einzelnen (Umschalt 15°, sonst 2° Fang an Vielfachen von 90°, Alt aus), auf
   1/100 Grad. Rahmen und Drehgriff drehen im Zug mit (`drehMehrZug`, `drehgriffRahmen`), die Fußzeile nennt den
   gezogenen Winkel. Verließe ein Objekt das sichtbare Bild, hält der Griff am letzten gültigen Winkel an; Menü und
   Kürzel drehen dann keins (`AblehnungSichtbar`, Nachtrag 5 Punkt 1, `drehungSichtbar` für jedes Objekt).
4. **Feld „Rotation“ bei mehreren:** zeigt den Winkel der Hauptauswahl (trägt sie keinen, den eines anderen gewählten Objekts
   mit Winkel), „Mixed“ bei verschiedenen, und ist bedienbar, sobald ein Objekt mit Winkel gewählt ist. Ein **eingetippter** Winkel setzt jedes
   gewählte Objekt mit Winkel auf diesen Wert **um seine eigene Mitte** (absolut, wie „alle auf 0°/30° ausrichten“),
   Pfeile und Freihand bleiben; „Reset rotation“ ist dasselbe mit 0 (grau, wenn keins gedreht ist). Die Pfeiltasten im
   Feld und ↺ ↻ drehen dagegen relativ um die gemeinsame Mitte wie das Menü. Begründung: Ein Wert im Feld ist bei
   „Mixed“ nur als absoluter Wert je Objekt eindeutig; ein relatives Feld hinge am angezeigten Winkel eines einzelnen.
5. **Texteingabe gedreht an Ort und Stelle:** Ein gedrehter Text steht während der Eingabe gedreht, gezeichnet aus
   denselben gedrehten Teilen wie sonst (je sichtbarem Bereich beschnitten; der ungeschnittene Weg von F-752 gilt nur
   ungedreht). Die Einfügemarke ist die gedrehte Strecke am Ende der letzten Zeile (`ui.einfuegemarkeLokal`),
   Auswahlrahmen, Griffe und die Hervorhebung der Ebenenliste stehen gedreht wie der Text (`ui.auswahlZiel` und die
   Ausnahme in `gedrehteEcken` entfallen). Die gedrehte Ecke des Schilds bleibt **schon beim Tippen** stehen: jede
   Änderung am Text in der Eingabe (Tippen, Rücktaste, Zeilenumbruch, Schrift, Schriftgrad, Schnitt, Ausrichtung,
   Spitze, Form, Rand, Farbe, Schatten, Schnellstil) geht über `canvas.Sitzung.zugSetzeText` (`MitFesterEcke` gegen den
   Stand davor). Der Drehgriff fehlt in der Eingabe weiter (Nachtrag 5 Punkt 3).
6. **Marke und Markierung im Text:** Die Texteingabe kennt nur das Anhängen am Ende (Tippen, Rücktaste, Umschalt+Enter);
   eine Marke im Text, eine Markierung oder ein Klick in den Text, der die Marke setzt, gibt es ungedreht nicht, also
   auch gedreht nicht. Ein Klick bestätigt die Eingabe wie bisher. Kommt eine Marke im Text, rechnet sie lokal
   (`Drehung.Lokal` des Klickpunkts, dann wie ungedreht).
7. **Drehmitte und Schriftmessung (F-1374), entschieden: bleibt so.** Die Mitte ist die des gemessenen Schilds
   (Nachtrag 2 Punkt 1). Gespeichert sind Ort (ungedrehte obere linke Ecke der Tinte) und Winkel. Ein Leser, dessen
   Schrift anders misst (Schrift fehlt, Ersatz Go), legt den Text ungedreht an denselben Ort, dreht ihn aber um die
   Mitte seines eigenen Schilds c′: Der gedrehte Text steht um (R − I)(c′ − c) verschoben, also um höchstens
   |c′ − c| · 2 · sin(|w|/2) — bei 30° rund die Hälfte des Messunterschieds, bei 180° das Doppelte; Winkel, Inhalt und
   Format bleiben. Formatverträglich stabil wäre die Lage nur mit einem neuen Attribut (Mitte oder gedrehte Ecke im
   Format, FormatVersion 12); das lohnt für eine fehlende Schrift nicht. Innerhalb einer Sitzung hält `MitFesterEcke`
   die Lage bei jeder Änderung fest (Punkt 5).
8. **Messung (F-1379):** 50 gedrehte Texte zu vier Zeilen über 300 Spaltennähten zeichnet der Editor ohne Fenster in
   rund 0,05 s je Bild (erstes Bild 0,1 s), weit unter `editorBildZeit`
   (`TestEditorGedrehteTexteUeberVielenNaehten`); ein Füllen je Glyphe wie im Renderer (`render.glyphenGedreht`) ist
   im Editor nicht nötig.
9. **Prüfung:** `TestSeitengriffGedrehtesTextfeldUmbruch` (F-1381: Textfeld drei Zeilen auf eine, 30°, obere linke
   Ecke und linke Kante bleiben stehen), `internal/canvas/drehung_mehrere_test.go`, `TestDreheUmPunkt`,
   `TestTexteingabeGedrehtAnOrt`, `TestRahmenMehrererGezeichnet`; Mutanten DM1–DM17 und DI1–DI8 in
   `drehung-ui.json`, dafür entfallen DC6, DH3, DH11 und DX18 (sie hielten das Verhalten von Teil b fest). Sichtprobe
   `drehen-324` hält beim Ziehen Umschalt (genau 30°, F-1392) und zeigt Eingabe, Mehrere und Gruppe (Fotos 06 bis 10).
10. **Sichtbarkeit über das gedrehte Viereck (F-1393, Verify zu Teil b):** `canvas.sichtbarIn` prüfte nur die
    achsparallele Hülle (`gestalt` = `Grenzen`); ein um 45° gedrehter Balken, dessen Ende ins Bild ragt, ließ sich so
    um −90° drehen, bis nur noch eine leere Ecke der Hülle das Bild schnitt. Jetzt gilt: Sagt die Hülle eines gedrehten
    Objekts „auf beiden Achsen sichtbar“, muss auch sein gedrehtes Viereck einen sichtbaren Bereich schneiden
    (`document.ObjektSichtbar`, das gedrehte Viereck der lokalen Reichweite), sonst ist es auf keiner Achse sichtbar.
    Das wirkt in einer Rechnung für Drehen (einzeln, mehrere, Drehgriff, Feld), Verschieben und Griffe;
    `begrenzeVerschieben` rechnet gedreht mit dem verschobenen Objekt statt der verschobenen Hülle, und Verschieben wie
    Griffe nehmen gedreht beide Achsen zusammen zurück, wenn jede für sich gilt, beide zusammen aber das Viereck über
    eine Ecke aus dem Bild trügen. Grenze: Für das Viereck reicht ein sichtbarer Schnitt mit positiver Fläche; das Maß
    `MinSichtbar` (8 Fensterpixel) gilt weiter je Achse an der Hülle. Ein Objekt, das schon mit leerer Hüllenecke
    geladen wurde, bleibt so bedienbar wie ein unsichtbar geladenes (Nachtrag 5 Punkt 1). Tests
    `TestDrehenViereckStattHuelle`, Mutanten DV1–DV4.
11. **Überlebende Handmutanten der Nacharbeit (F-1394):** (a) Spitze im Drehzug: `TestDrehgriffSpitzeImBild`, DH13;
    (b) seitliches Ausweichen des Drehgriffs (Kasten 90° am rechten Rand weicht nach links aus):
    `TestDrehgriffWeichtSeitlichAus`, DH14; (c) Meldung der Ablehnung an ↺ ↻ 0° und den Pfeiltasten:
    `TestDrehenAblehnungPfeilUndKnoepfe` (Pfeil ±15° und Knöpfe werden wirklich abgelehnt, die Meldung muss stehen),
    DH15, DH16; die wirkungslose Pfeil-Zusicherung in `TestDrehenAblehnungInDerFusszeile` entfällt. DC7 (Drehgriff
    bei mehreren) ist seit Punkt 3 gleichwertig und gestrichen, ebenso DX13 (feste Ecke beim Bestätigen): Sie hält
    seit Punkt 5 schon jeder Schritt der Eingabe, der Ausgleich beim Bestätigen bleibt als Netz für künftige Setter; DC10 (Feld wirkt immer) fängt jetzt die Zusicherung
    „Feld am Pfeil nicht bedienbar“ in `TestDreheMenue`.
12. **Offen:** Griffquadrate selbst gedreht zeichnen (Nachtrag 4 Punkt 11) bleibt offen; sie stehen achsparallel an den
    gedrehten Orten.

## Nachtrag 7 (04.12.2026, Kritik an Teil c): feste Breite in der Eingabe, ganzes Ziel zuerst, Eingabe am Streifen

**Status:** Akzeptiert (Claude Opus 5.5 nach Kritik und Verify von Fable 5.2, Karte #324; F-1398 bis F-1403).

1. **Feste Breite in der Eingabe** (F-1398): „Fixed width“ in der Eingabe eines gedrehten Texts geht wie jeder andere
   Setter der Eingabe über `zugSetzeText` (Nachtrag 6 Punkt 5 gilt damit ohne Ausnahme). Der Ausgleich beim Bestätigen
   bleibt als Netz für künftige Setter; der Mutant DX13 ist deshalb gleichwertig.
2. **Ganzes Ziel zuerst** (F-1399): `begrenzeVerschieben` und `begrenzeGriff` nehmen gedreht ein Ziel, das als Ganzes
   sichtbar bleibt, unverändert; erst ein ungültiges Ziel wird je Achse und danach gemeinsam gekürzt (Nachtrag 6
   Punkt 10). Ein schräger Balken an der Bildecke folgt so dem Zeiger entlang seiner Achse.
3. **Texteingabe gedreht am Streifen** (F-1400, Grenze): Gedreht wird auch der Text in der Eingabe je sichtbarem Bereich
   beschnitten (Nachtrag 6 Punkt 5); liegt sein Ende in einem gestauchten Streifen, ist das dort Getippte nicht zu
   sehen und die Einfügemarke steht an der Naht. Ungedreht zeigt der Editor den Text in der Eingabe ungeschnitten
   (F-752); gedreht würde das die eine Rechnung des Zeichnens (Punkt 3) für die Eingabe aufgeben. Bewusst so gelassen.
   Folge: Wer an einem gedrehten Text tippt, dessen Ende im Streifen liegt, tippt dort blind; auch nach dem Bestätigen
   bleibt der Teil im Streifen beschnitten wie jeder Text an der Naht (ADR-0023 Nachträge 13 und 15) und erscheint erst
   mit „Gestauchtes zurückholen“ (Verify V-3, F-1403).
4. **Stetig an der Grenze** (F-1401, Verify V-1): Ist das ganze Ziel ungültig, nehmen `begrenzeVerschieben` und
   `begrenzeGriff` gedreht erst den Weg entlang der Geraden vom Start bis zur ersten ungültigen Stelle, dann von dort je
   Achse weiter (`begrenzeStetig`: 64 Schritte vom Start, erst darin halbieren, keine Abkürzung über das Ende — an einem
   Griff wechselt die Gültigkeit beim Umklappen über die Gegenkante mehrfach). Das ganze gültige Ziel gilt weiter zuerst
   (Punkt 2); dorthin folgt das Objekt dem Zeiger, auch über einen Streifen hinweg.
5. **Mehrere** (F-1402, Verify V-2): `zieheMehrere` mischt die Begrenzung je Achse über alle gewählten; diese gemischte
   Verschiebung prüft es für jedes gedrehte Objekt als Ganzes (`gedrehteSichtbar`) und nimmt sie sonst gemeinsam
   zurück.

## Nachtrag 8 (04.12.2026, Karte #435): Setter der Leiste halten MinSichtbar (F-1395)

1. **Entscheidung:** Die Regel F-160 („wer im sichtbaren Bild ist, bleibt es um mindestens `MinSichtbar`“) gilt nicht
   nur für Zeigerwege und Drehen, sondern für jeden Setter der Leiste, der ein Objekt ersetzt: Schrift, Schriftgrad,
   feste Breite, Strich, Strichart, Spitzen, Formen, Rand, Schatten, Schnellstil. Sonst ließ ein kleinerer
   Schriftgrad einen Text am Bildrand ganz verschwinden (gedreht wie ungedreht), und er war nur noch über die
   Ebenenliste greifbar.
2. **Ort:** zentral in `canvas.Sitzung.ersetze` (ein Objekt) und `setzeMehrere` (alle gewählten, ein Schritt; bleibt
   eins nicht sichtbar, geschieht für keins etwas), dazu in der Texteingabe für Stiländerungen (`textAendern`; Tippen
   selbst prüft nicht). Maßstab ist `drehungSichtbar`: Ein schon unsichtbares Objekt (etwa aus einer Datei) bleibt
   setzbar. Der Stil des Werkzeugs übernimmt die Wahl trotzdem (sie gilt für neue Objekte).
3. **Meldung:** Die Ablehnung setzt `AblehnungSichtbar` und zählt `SetterAbgelehnt`; der Editor meldet jede neue
   Ablehnung einmal nach dem Ereignis in der Fußzeile („Not done: an object would leave the visible image.“,
   `editor.setterAblehnungMelden`), weil die Setter an vielen Stellen der Leiste aufgerufen werden.
4. Tests `internal/canvas/setter_sichtbar_test.go`, `internal/ui/setter_sichtbar_test.go`, Mutanten
   `scripts/mutanten/setter-sichtbar.json` (SV1–SV8); DX11, DI3, T190-16 nachgezogen.

## Nachtrag 9 (04.12.2026, Karte #436): Griffquadrate gedreht, Viereck mit Mindestmaß (F-1396, F-1397)

1. **Griffquadrate (F-1396):** Am gedrehten Objekt stehen die Griffquadrate mitgedreht (`ui.griffQuadrat`,
   `griffEcken`, Winkel aus `document.WinkelVon`); ungedreht bleiben sie pixelgenau achsparallel wie vorher. Pfeil,
   Linie und Freihand drehen über ihre Punkte und tragen keinen Winkel, ihre Griffe bleiben achsparallel.
2. **Sichtbarkeit (F-1397):** `sichtbarIn` verlangt am gedrehten Objekt, dass das gedrehte Viereck einen sichtbaren
   Bereich auf beiden Achsen um mindestens min(`MinSichtbar`, eigene Ausdehnung) schneidet
   (`document.ObjektSichtbarMin`: Viereck je sichtbarem Bereich nach Sutherland–Hodgman beschnitten, Hülle des Rests
   gegen das Maß). Vorher genügte positive Fläche; ein Splitter unter 8 px an einer Bildecke blieb erlaubt. Je Bereich
   gezählt, nicht über Nähte summiert (sicher zur strengen Seite).
3. Tests `internal/ui/griff_gedreht_test.go` (auch headless gezeichnet), `internal/canvas/sichtbar_viereck_test.go`;
   Mutanten `scripts/mutanten/griff-viereck.json` (GV1–GV5), DV1 nachgezogen. F-1380 (Drehzeiger, Echtprobe) bleibt
   für die gesammelten Echtproben am Sprintende.

## Nachtrag 10 (04.12.2026): Nach der Kritik an Nachträgen 8 und 9 (F-1425 bis F-1428)

1. **Weitere Setter-Wege (F-1425, Kritik K-1 bis K-3):** Auch Größe des Stempels (`StempelGroessenStufe`), der
   Strichregler (`BreiteZugSetze`, auch über mehrere in `mehrZugSetze`: der Zug hält am letzten sichtbaren Wert) und ein
   Schnellstil in der Texteingabe halten `MinSichtbar` über `bleibtSichtbar`.
2. **Abschnitte schmaler als das Maß (F-1426, Kritik K-4):** `ObjektSichtbarMin` verlangt je sichtbarem Abschnitt
   höchstens dessen eigene Ausdehnung; sonst galt über schmalen Abschnitten zwischen Nähten bei kleinem Zoom ein
   Objekt mitten im Bild als unsichtbar und ließ sich ganz hinausziehen.
3. **Folgerichtig (F-1427, Kritik K-5, K-6):** Bei mehreren übernimmt der Werkzeugstil die Wahl auch bei Ablehnung,
   wie bei einem Objekt; `bleibtSichtbar` zählt nur (`SetterAbgelehnt`) und lässt `abgelehnt` nicht für spätere
   Aufrufer stehen.
4. **Tests (F-1428, Kritik V-1, V-2):** `setter_wege_test.go`, `setter_wege2_test.go` (aus der Kritik), Mutanten SV9–SV14,
   GV6; SV5 entfällt mit dem Setzen von `abgelehnt`.

## Nachtrag 11 (05.12.2026, Karte #446): Punkt-Objekte einzeln frei drehen

**Status:** Akzeptiert (Claude Opus 5.5). Echtprobe Andi, 05.12.2026: „warum kann ich vielecke und so nicht drehen?“
Pfeil, Linie, Textmarker, Freihand und Vieleck (`DrehtUeberPunkte`) drehten einzeln nur um 90° (Strg+R) und frei nur
zusammen mit anderen.

1. **Drehgriff:** Ein einzeln gewähltes, bearbeitbares Punkt-Objekt (`punktObjektEinzeln`) zeigt den Drehgriff über
   der Mitte der Oberkante seines Rahmens und dreht daran über denselben Zug wie mehrere gewählte (`drehMehrZug`,
   `DreheUmPunkt` um die Mitte des Rahmens beim Druck, eingerastet wie dort, MinSichtbar wie dort). Im Zug zeigt die
   Leinwand den gedrehten Rahmen, die Fußzeile den gezogenen Winkel; in Ruhe bleibt es beim Auswahlrahmen.
2. **Leiste:** Die Zeile „Rotation“ erscheint, sobald ein gewähltes Objekt dreht (`DrehungZeigen`, `KannDrehungSetzen`
   über `drehObjekte`). Ohne gespeicherten Winkel zeigt das Feld „0 °“; ±1°/±15° und ↺ ↻ drehen um die Mitte, ein
   eingetippter Winkel dreht um so viel (danach wieder „0 °“), 0 tut nichts. „Reset rotation“ bleibt grau: Es gibt
   keinen Winkel, auf den zurückgesetzt werden könnte. Sind Objekte mit Winkel dabei, gilt Nachtrag 6 unverändert.
3. **Kein Formatwechsel:** Es drehen weiter die Punkte (Nachtrag 4).
4. **Prüfung:** `internal/canvas/drehung_punkte_test.go` (alle fünf Arten am Drehgriff, Feld am Pfeil, gesperrt),
   angepasst `TestDrehgriffNurWoErGilt`, `TestDreheMenue`; Mutanten DP1–DP6 in `scripts/mutanten/drehung-ui.json`.

## Nachtrag 12 (05.12.2026): Nach der Kritik an Nachtrag 11 (Kritik Fable, Karte #446)

**Status:** Akzeptiert (Claude Opus 5.5).

1. **Feste Drehmitte (K-1):** Punkt-Objekte drehen einzeln um `document.PunktMitte` statt um die Mitte ihrer Grenzen:
   Pfeil, Linie, Textmarker um die Mitte von A und B (der Biegepunkt dreht mit), Freihand und Vieleck um den
   Schwerpunkt ihrer Punkte bzw. Ecken (Freihand nach Punkt 5 nach Bogenlänge). Diese Mitte bleibt beim Drehen an ihrem Ort; die Mitte der Grenzen wanderte
   mit Biegung, Gehrung und Form, sodass +45° und −45° das Objekt versetzt stehen ließen und 45 Schritte zu 1° etwas
   anderes ergaben als ein Schritt zu 45°. Gilt für Menü, Kürzel, Feld, Knöpfe und den Drehgriff (der Rahmen dreht im
   Zug um dieselbe Mitte). Das Vieleck drehte vorher um die Mitte der Hülle seiner Ecken (ADR-0065 Nachtrag 1); auch
   sie wanderte. Mehrere gewählte drehen weiter um die Mitte ihres gemeinsamen Rahmens (Nachtrag 6); dort bleibt die
   Grenze, dass hin und zurück nicht genau zurückführt, wenn die Hülle sich ändert.
2. **Drehgriff und Zeile nur im Werkzeug Auswählen (K-2, K-4):** Nach dem Zeichnen bleibt ein Strich gewählt; mit
   aktivem Werkzeug fing sein Drehgriff den Druck für den nächsten Strich ab, und die Zeile „Rotation“ verschob nach
   jedem Strich die Leiste darunter. Beides gilt bei Punkt-Objekten deshalb nur im Werkzeug Auswählen. Objekte mit
   Winkel behalten Drehgriff und Zeile in jedem Werkzeug mit Griffen (wie bisher).
3. **Texte (K-3):** „Reset rotation“ erklärt an Punkt-Objekten grau „This object has no stored angle; undo turns it
   back.“ Das Feld dreht dort relativ; ein Hinweis am Feld fehlt noch (die Leiste hat keine Hinweise an Feldern).
   Einen gespeicherten Winkel für Punkt-Objekte gibt es nicht (wäre ein Formatwechsel).
4. **Prüfung:** `internal/canvas/drehung_punktmitte_test.go` (Testvorschlag der Kritik: hin und zurück, Schritte gleich Sprung,
   Freihand zeichnet weiter, zwei Pfeile, Esc), `TestDrehfeldPfeil` (ui), angepasst `TestDreheUm`,
   `TestVieleckDrehenUeberPunkte`, `TestDrehgriffEinzelnesPunktObjekt`; Mutanten DP7–DP13, DD2/DD3/DM2/DM3/DP5 und VE28
   nachgezogen.
5. **Nach dem Verify (Fable):** Ist unter mehreren gewählten nur ein Objekt drehbar (neben Lupe oder Spotlight), drehen
   Menü, Kürzel, Feld und Drehgriff es gleich um `PunktMitte` (`drehMitteFuer`, V-4). Freihand dreht um den Schwerpunkt
   ihrer Linie nach Bogenlänge, nicht der Punkte (V-5: Punkte stehen dicht in Kurven). Grenze (V-6): Freihand und
   Vieleck runden je Schritt auf 1/100 px; eine Umdrehung in 1°-Schritten verformt um höchstens rund 0,16 px, erst
   tausende Schritte sichtbar. Offen (V-7, F-1479): Der Drehgriff von Nummer und Stempel fängt im eigenen Werkzeug den
   Klick für das nächste Objekt ab — Entscheidung Andi. Tests `drehung_punktobjekt_lagen_test.go`.
6. **Nach der Kritik am Orchestrator (Fable, orch3):** Flächen-Freihand (Lasso-Abdeckung) dreht um den Schwerpunkt ihres
   geschlossenen Umrisses (die Schlussstrecke zählt mit, K-3). Die übernommenen Tests der Kritik und des Verify prüfen
   Sollwerte statt nur zu loggen; der Test zum Werkzeug Freihand übersprang sich nach dem Fix selbst und machte die CI
   rot (F-1480, behoben). Tests `drehung_flaeche_test.go`, `drehung_punktobjekt_lagen_test.go`.

## Nachtrag 13 (05.12.2026, Karte #471): Drehgriff nur im Werkzeug Auswählen (F-1479)

**Status:** Akzeptiert (Claude Opus 5.5 im Auftrag Andis: „entscheide du das“).

1. **Anlass (Verify S14 V-7):** Mit Nummer, Stempel, Kasten oder Ellipse bleibt das eben gesetzte Objekt gewählt und trug
   24 dp darüber einen Drehgriff. Ein Klick dort setzte keine neue Nummer und keinen Stempel, ein Zug drehte das vorige
   Objekt — derselbe abgefangene Druck wie bei den Punkt-Objekten (Nachtrag 12 Punkt 2).
2. **Entscheidung:** Der Drehgriff erscheint für alle Objekte nur im Werkzeug Auswählen (`drehgriffObjekt`). Wer im
   Zeichenwerkzeug drehen will, nimmt Strg+R/Strg+Alt+R, das Menü oder die Zeile „Rotation“ der Leiste (sie bleibt bei
   Objekten mit Winkel in jedem Werkzeug; Drehen dort fängt keinen Klick auf der Leinwand ab) oder wechselt mit V.
   Einheitlich mit den Punkt-Objekten; ein Werkzeug setzt, Auswählen bearbeitet.
3. **Prüfung:** `TestDrehgriffNichtImZeichenwerkzeug` (Nummer, Stempel, Kasten, Ellipse: kein Griff, an seiner Stelle
   entsteht ein neues Objekt, im Werkzeug Auswählen ist er da), Mutant DP15, DH6 nachgezogen. README en/de nennen das
   Werkzeug Auswählen beim runden Griff.

4. **Mehrere gewählte (Sprint-Abschluss 14, Kritik A K-1, F-1481):** Ein Rechtsklick auf ein Gruppenmitglied wählt die
   Gruppe auch mit einem Zeichenwerkzeug (ADR-0031 Nachtrag 22); der Drehgriff am gemeinsamen Rahmen stand dann weiter
   und fing den Klick ab. `drehgriffRahmen` verlangt nun auch für mehrere das Werkzeug Auswählen. Prüfung
   `TestDrehgriffGruppeNichtImZeichenwerkzeug`, Mutant DP16.

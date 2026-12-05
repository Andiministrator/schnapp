# ADR-0065: Werkzeug Vieleck (geschlossene Form aus Ecken)

## Status
Akzeptiert (Claude Opus 5.5, 04.12.2026, Karte #437 in Sprint 14; Wunsch Andi 04.12.2026 bei Karte #223: „ein Werkzeug,
mit dem man selbst Formen machen kann — so Striche ziehen und damit eine Form bauen“, bestätigt als Vieleck; Andi
03./04.12.: „arbeite selbstständig“). Ergänzt ADR-0021 (Zeichenwerkzeuge), ADR-0031 Nachträge 19 bis 21 (Werkzeugleiste
mit Gruppen), ADR-0008 (Format), ADR-0047 (Ellipse), ADR-0049 (Freihand), ADR-0062 (Drehen).

## Kontext
Die Gruppe „Form“ der Werkzeugleiste hat Rechteck und Ellipse. Für Pfeilformen, Dreiecke, Sterne oder das Nachziehen
eines unregelmäßigen Bereichs fehlt eine freie, geschlossene Form mit Füllung und Rand. Snagit, Inkscape, GIMP und
Figma setzen dafür Ecken per Klick.

Vorhanden sind zwei Linienzüge, die beide nicht passen: **Freihand** (ADR-0049) ist ein offener, geglätteter Strich
ohne Punktgriffe; seit ADR-0063 Nachtrag 4 kann er als Abdeckung des Lassos eine Fläche ohne Strich tragen
(`s:flaeche`). Der **Kasten** trägt Füllung und Strich, aber nur als Rechteck oder Ellipse. Ein Vieleck braucht beides
zugleich, dazu genaue Ecken (nicht geglättet) und einen Griff je Ecke.

## Entscheidung
1. **Neuer Objekttyp `document.Vieleck`** mit `Ebene`, `ID`, `Strich` (Farbe, Breite, Strichart), `Fuellung`
   (`color.NRGBA`, Alpha 0 = keine) und `Ecken *[]Punkt` (Original; wie bei Freihand nie durchgeschrieben, sondern neu
   gesetzt, `Gleich` vergleicht dem Wert nach, Lagen auf 1/100 px gerundet). Immer geschlossen. Mindestens 3, höchstens
   `MaxVieleckEcken` = 1024 Ecken, alle endlich und im Größenrahmen des Dokuments; der Rahmen der Ecken muss in der
   Ansicht mindestens `MinObjekt` messen (nur beim Schließen im Werkzeug und nur, wenn beide Richtungen kleiner sind, Nachtrag 1 Punkt 7). Selbstüberschneidungen sind erlaubt, die Füllung gilt nach der
   **Windungszahl** (nonzero) wie Lasso, Renderer und Gio. Die Gesamtzahl der Ecken je Datei zählt zur Grenze der
   Freihand-Punkte (`MaxFreihandGesamt`, `Dokument.FreihandPlatz`), damit es eine Grenze für Punktlisten gibt.
2. **Eine Rechnung für alle** (`internal/document/vieleck.go`): Umriss, Treffer (mit Füllung im Inneren nach der
   Windungszahl, sonst am Strich), `Grenzen`/`Reichweite` (Hülle der Ecken um die halbe Strichbreite bzw. die
   Gehrungslänge). Der Strich ist **eckig**: Gehrung an jeder Ecke wie der Kasten mit Eckradius 0 (ADR-0021 Nachträge 4
   und 5), über dem Gehrungsgrenzwert 4 (wie SVG `stroke-miterlimit` Voreinstellung) abgeschrägt. Renderer und Editor
   füllen dieselben überlappungsfreien Teile (geschlossener Linienstrich mit Gehrung statt Fächer; Strichart über
   `document.StrichAbschnitte` je Seite wie `EckigerRahmenMuster`); je sichtbarem Bereich beschnitten wie Kasten und
   Freihand. Der Trockenlauf zählt Ecken und Teile.
3. **Werkzeug Vieleck**, Taste **G** (allein frei; Strg+G bleibt Gruppieren), Symbol `icons.Vieleck`, in der Gruppe
   „Form“ nach der Ellipse (Rechteck · Ellipse · Vieleck). Bedienung:
   - Jeder Klick setzt eine Ecke; zwischen der letzten Ecke und dem Zeiger zeigt der Editor eine Gummilinie, die
     entstehende Form wird schon gefüllt gezeigt.
   - **Schließen:** Doppelklick (setzt die Ecke des Doppelklicks nur einmal), Klick auf die erste Ecke (Fangweite
     `FangWeite` 6 Fensterpixel) oder Enter. Unter drei verschiedenen Ecken schließt nichts.
   - **Esc** verwirft die Form im Aufbau, **Rücktaste** nimmt die letzte Ecke weg.
   - **Umschalt:** die neue Ecke liegt im 45°-Raster zur vorigen. Einrasten an Objekten und Bild wie bei den anderen
     Werkzeugen (Alt schaltet ab).
   - Ziehen statt Klicken setzt die Ecke beim Loslassen (kein Freihand-Zug).
   - Ein Wechsel des Werkzeugs, Speichern, Kopieren oder ein anderer bestätigender Weg übernimmt eine Form mit
     mindestens drei Ecken wie eine Texteingabe (`TextBestaetigen`), sonst wird sie verworfen.
   - Die Form im Aufbau ist kein Rückgängig-Schritt; das Schließen ist genau einer.
4. **Bearbeiten:** Ein gewähltes Vieleck hat **einen Punktgriff je Ecke** (Ziehen verschiebt die Ecke, rastet ein,
   bleibt im Bild nach `MinSichtbar`), Ziehen im Inneren bzw. am Strich verschiebt das Ganze. Kein Rahmen zum Skalieren;
   Ecken einfügen oder löschen ist eine eigene Karte. Drehen wie Pfeil und Freihand **über die Punkte**
   (`DrehartVon` = Punkte, ADR-0062).
5. **Stil:** Farbpaar wie der Kasten (Rand = Strich, Füllung), Strichstärke, Strichart, Schatten (Ebene); kein
   Objektrand (ADR-0021 Nachtrag 31 gilt wie beim Kasten nicht). Eigener Stil `[polygon]` in `tools.ini` (Voreinstellung
   wie das Rechteck), Schnellstil-Art `polygon` mit den eingebauten Stilen des Kastens. Ebenenname „Polygon“ bzw.
   „Vieleck“.
6. **Format:** Objekttyp `s:typ="vieleck"` mit `s:ecken` (Punkte nach 5.2, durch Leerzeichen getrennt), `s:strich`,
   `s:strichart`, `s:fuellung`; Darstellung als `<path>` mit `M`, `l` relativ in Hundertsteln und `Z`,
   `stroke-linejoin="miter"`, `fill-rule="nonzero"`. Ein neuer Objekttyp verlangt nach §11 Regel 2 eine neue Version:
   **die nächste freie FormatVersion** (bei Abfassung 13; braucht #325 Teil c vorher selbst eine, die darauf folgende),
   nur mit einem Vieleck geschrieben (`versionVieleck`), sonst wie bisher; in jeder älteren Version ist ein Vieleck ein unbekannter Objekttyp und die Datei beschädigt. Beispiel `testdata/format/polygon`, Spezifikation
   §8.13.
7. **Bedienung ohne Fenster:** `--annotate`/MCP Typ `polygon` mit `points` (3 bis 1024 Punkte, Koordinaten in der
   Ansicht), `color`, `fill`, `width`, `line_style`, `shadow`. Die Punkte werden übernommen wie gegeben, gerundet auf Hundertstel (Nachtrag 1 Punkt 13; Mindestform Nachtrag 2 Punkt 5).

## Erwogene Alternativen
- **Freihand erweitern** (geschlossen, mit Füllung und Strich): spart den Formatwechsel, aber Freihand ist geglättet,
  hat keine Punktgriffe und rundet Ecken; die Fläche des Lassos ist ausdrücklich ohne Strich. Zwei Bedeutungen in einem
  Typ machten Leiste, Ebenen und Schnellstile (`objektWerkzeug`) unübersichtlich.
- **Kasten mit Form „Vieleck“**: der Kasten ist an `Bereich` (Rechteck) gebunden; Griffe, Drehung und Einrasten setzen
  den Rahmen voraus.
- **Offener Linienzug als Variante:** nicht verlangt; Freihand mit Umschalt deckt gerade Strecken ab. Später möglich als
  Schalter am selben Typ.
- **Runde Ecken des Strichs** (vorhandener Linienstrich mit Fächer außen): weniger Code, aber die Form sähe anders aus
  als der eckige Kasten daneben; Schnapp ist eckig (ADR-0021 Nachtrag 4).

## Konsequenzen
- Schnapp liest und schreibt die neue Version; Dateien ohne Vieleck bleiben bei ihrer bisherigen Version.
- Die Werkzeugleiste bekommt in der Gruppe „Form“ eine dritte Variante; Menü Werkzeuge und F1-Übersicht wachsen um eine
  Zeile (die Übersicht muss weiter ins Startfenster 1200×800 passen).
- Drehbücher mit festen Koordinaten in der ausgeklappten Werkzeugleiste unterhalb der Gruppe „Form“ sind nachzuziehen.

## Nachtrag 1 (04.12.2026, umgesetzt): Festlegungen bei der Umsetzung

Was die Entscheidung offen ließ, ist so entschieden; Punkt 7 ändert Punkt 1 (Mindestgröße), Punkt 13 ändert Punkt 7 (Runden) (Claude Opus 5.5, Karte #437):

1. **Ort der Rechnung.** `internal/document/vieleck.go` trägt schon die Vielecke der Bereiche in Form (Windungszahl,
   Zeilen); das Objekt steht in `internal/document/vieleckobjekt.go` und teilt sich mit ihnen `VieleckEnthaelt` und
   `VieleckHuelle`. Den Strich zerlegt der Renderer (`render.ZerlegeVieleck`), die Gehrung legt `document` fest
   (`VieleckGehrungsGrenze` = 4, `VieleckGehrung`): Grenzen und Zeichnen fragen dieselbe Zahl.
2. **Eckiger Strich.** `render.zerlegeLinieMit(…, eckig)` setzt an jedes Gelenk statt des Fächers die Gehrung als
   Viereck (Punkt, beide äußeren Enden, Spitze), über dem Grenzwert bzw. an einer Kehrtwende die Abschrägung als
   Dreieck; die Sechsecke der Seiten bleiben, die Teile überlappen so wenig wie beim runden Strich (bewusste Grenze:
   gefaltete Gelenke wie F-814). Die Suche nach Bereichen über Nähten reicht 4 halbe Breiten + 1 px weit (`Suche`), so
   weit wie eine Spitze. Die Grenzen sind genau: Ecken plus Gehrungspunkte, ohne Strich die Hülle der Ecken.
3. **Strichart.** `document.VieleckAbschnitte` teilt je Seite wie der eckige Rahmen (`rahmenMuster`: halber Strich
   bzw. Punkt an jeder Ecke, Striche über eine Ecke als ein Linienzug); diese Linienzüge bekommen dieselbe Gehrung.
   Über `MaxMusterStuecke` wird der Strich voll gezeichnet. Der SVG-Export schreibt die Stücke mit
   `stroke-linejoin="miter"` und `stroke-miterlimit="4"` (`musterSVGMit`).
4. **Format.** `s:ecken` hat die Schreibweise von `s:punkte` der Freihand (erster Punkt absolut, die übrigen als
   Abstand in Hundertsteln; ein Leser `punkteZahl` mit 3 bis 1024); `s:fuellung` ist Pflicht wie beim Kasten.
   FormatVersion **13** (`versionVieleck`, `internal/fileformat/vieleck.go`), docs/format.md §8.13, Konstante
   `max_polygon_corners`, Beispiel `testdata/format/polygon`. Darstellung ein `path` mit denselben Zahlen und `Z`.
5. **Form im Aufbau.** Sie gehört der Sitzung (`canvas.vieleckAufbau` in `internal/canvas/vieleck.go`), nicht dem
   Dokument: kein Zug, kein Schritt. Eine Ecke entsteht beim Loslassen (auch nach Ziehen); dieselbe Lage zweimal
   hintereinander zählt einmal. **Rücktaste und Rückgängig** nehmen die letzte Ecke weg, ohne Ecke endet der Aufbau
   (Rückgängig wirkt also wie beim offenen Rahmen des Zuschneidens zuerst auf den Aufbau). **Esc** verwirft ihn als
   Stufe nach einem laufenden Zug und vor Rahmen, Bereich und Auswahl; das Werkzeug bleibt.
6. **Schließen.** Klick auf die erste Ecke: Abstand des Fensterpunkts beim Loslassen (bzw. des letzten Ziehens) zur
   ersten Ecke höchstens `FangWeite`, ab drei verschiedenen Ecken. Doppelklick: die Oberfläche meldet den zweiten
   Druck als Doppelklick, die Ecke hat der erste Klick gesetzt. Enter, Werkzeugwechsel und jeder Weg über
   `TextBestaetigen` (Speichern, Kopieren, Export, Kontextmenü …) schließen; unter drei verschiedenen Ecken verwerfen
   letztere die Form, Enter und Doppelklick tun dann nichts.
7. **Mindestgröße.** Verworfen wird eine geschlossene Form nur, wenn ihr Rahmen in der Ansicht in **beiden**
   Richtungen kleiner als `MinObjekt` Fensterpixel ist; eine lange, flache Form bleibt (der Kasten verlangt beide
   Seiten, ein Vieleck ist auch als schmaler Keil sinnvoll).
8. **Einrasten und Umschalt.** Jede neue Ecke rastet an Objekten und Bild wie ein Pfeilende (`rastePunkt`), nicht an
   den eigenen Ecken im Aufbau; Umschalt geht vor (45°-Raster in der Ansicht, entlang der Richtung im Bild gekürzt) und
   rastet nicht ein. Hilfslinien zeigt nur ein gezogener Druck, nicht die Gummilinie.
9. **Gummilinie und Vorschau.** Zeigerbewegungen ohne Druck setzen den Zeigerort (`VieleckZeiger`, mit Umschalt und
   Alt); ab drei Ecken zeichnet der Editor die Form geschlossen und gefüllt mit dem Stil des Werkzeugs, mit zwei Ecken
   den Strich der ersten Seite, ohne Schatten und ohne Schnitt an Nähten; die gesetzten Ecken als kleine Quadrate, die
   erste ab drei Ecken als Rahmen in der Fangweite.
10. **Grenze der Punkte.** Die Ecken aller Vielecke zählen zu `MaxFreihandGesamt` (`FreihandPunkteGesamt`) und zum
    Speicherbedarf. Das Werkzeug meldet `AblehnungFreihand`, wenn keine drei Plätze frei sind, und setzt keine Ecke
    über `min(MaxVieleckEcken, FreihandPlatz)`.
11. **Drehen.** Über die Ecken um die Mitte ihrer Hülle, nicht um die Mitte der Grenzen (die Gehrung macht diese
    schief; vier Drehungen um 90° kämen sonst nicht zurück). Um einen gemeinsamen Punkt wie Pfeil und Freihand.
    *Überholt durch Nachtrag 4: um den Schwerpunkt der Ecken.*
12. **Leiste und Stile.** Werkzeug, Stil (`[polygon]`, Schlüssel wie die Ellipse), Farbpaar, Farbzeilen „Rand“ und
    „Füllung“, Strichstärke, Strichart, Schatten und Schnellstile (eingebaut die des Kastens, Kachel als Fünfeck) wie
    beim Kasten; kein Eckradius, kein Rand nach ADR-0021 Nachtrag 31, kein Feld Drehung. Ebenenname „Polygon“ bzw.
    „Vieleck“ aus dem Namen des Werkzeugs.
13. **Ohne Fenster.** `--annotate`/MCP `polygon`: `color` darf `none` sein; die Ecken müssen nach dem Runden auf
    Hundertstel drei verschiedene sein. Das MCP-Schema begrenzt `points` beim Typ `polygon` auf 3 bis 1024.
14. **Offen** (eigene Karten): Ecken einfügen und löschen, Einrasten an den eigenen Ecken im Aufbau, Hilfslinien an
    der Gummilinie, Echtlauf mit Doppelklick am echten Zeigegerät.

## Nachtrag 2 (04.12.2026): Nach der Kritik (F-1466 bis F-1472)

Kritik Claude Fable 5.2 (`tmp/s14/bericht-kritik-437.md`): kein P0/P1, kein [S]. Umgesetzt:

1. **Übernehmen über den gemeinsamen Weg (F-1466).** `canvas.Sitzung.RahmenUebernehmen` übernimmt jetzt auch die Form
   im Aufbau (`VieleckUebernehmen`); damit tun es alle Wege, die schon den offenen Rahmen des Zuschneidens übernehmen:
   Kopieren (Strg+C ohne Auswahl, Strg+Umschalt+C), „Add margin“, Skala, Leinwandfarbe, Bildeffekte, „Ganzes Bild“,
   Einfügen und über `TextBestaetigen` Werkzeugwechsel, Speichern, Export. `TextBestaetigen` ruft das Vieleck nicht mehr
   eigens. Menüeinträge per Maus, die den Stand nicht brauchen, bestätigen weiter nur Text (`EingabeBestaetigen`).
   Unter drei gültigen Ecken verwirft dieser Weg die Form wie bisher.
2. **Wiederholen im Aufbau (F-1467).** Wiederholen wirkt nicht, solange eine Form im Aufbau ist (Rückgängig nimmt dort
   die letzte Ecke; Wiederholen änderte sonst die Ansicht unter ihr). Zusätzlich legt `VieleckSchliessen` keine Form
   an, die ganz im Verborgenen läge (`ObjektSichtbar`), sondern verwirft sie.
3. **Grenzen gepunktet (F-1468).** Gepunktet liegt an jeder Ecke eine Scheibe vom Radius der halben Breite; `Grenzen`
   (und damit Reichweite, Auswahlrahmen, Sichtbarkeit) umfasst sie. Die zwei Pixel an gefalteten kurzen Seiten bleiben
   die bekannte Grenze (wie F-814).
4. **annotate unsichtbar (F-1469).** `polygon` mit `color` none (bzw. Deckkraft 0) und ohne `fill` wird mit englischem
   Fehler abgelehnt, wie der Editor das letzte Sichtbare von Rand und Füllung sperrt.
5. **Mindestform (F-1470).** Gültig ist ein Vieleck mit mindestens drei nach dem Runden paarweise verschiedenen Ecken,
   die nicht alle auf einer Geraden liegen (`document.VieleckFormGueltig`, in ganzen Hundertsteln gerechnet). A, B, A, B
   oder drei Punkte auf einer Strecke sind beschädigt (Leser), werden abgelehnt (annotate) bzw. schließen nicht
   (Editor). docs/format.md §8.13 und docs/agents.md sagen es so; „covered once“ nennt die Ausnahme der Kehrtwende und
   sich überlappender Seiten. Keine neue FormatVersion: solche Dateien schrieb Schnapp nie.
6. **Merker im Editor (F-1471).** `internal/ui/vieleckmerker.go`: Zerlegung, aufgezeichnete Pfade von Füllung und
   Strich und die Bereiche je Objekt gemerkt wie bei Freihand (`freihandmerker.go`), 64 MiB, Leinwand und Vorschau
   getrennt, nach jedem Bild aufgeräumt, beim Wechsel der Aufnahme geleert. Die Form im Aufbau (ohne Kennung) wird nicht
   gemerkt.
7. **Tests und Mutanten (F-1472).** Tests für Rücktaste und Gummilinie im Fenster (Router), Kopieren, Merker,
   Trockenlauf (Ecken und Teile), Gehrungsspitze hinter einer Naht, gepunktete Grenzen, Abbrechen im Druck, Gesamtgrenze,
   Zeiger, tools.ini, Schatten des Stils, MCP-Schema; Mutanten VE36–VE57 in `scripts/mutanten/vieleck.json`.

## Nachtrag 3 (05.12.2026): Verify der Nacharbeit (Fable)

1. **Weitere Wege übernehmen die Form im Aufbau** (Verify V-1): „Ganzes Bild“ (`HebeZuschnittAuf`), „Gestauchtes zurückholen“ (`HoleGestauchtesZurueck`) und „Kantenform“ (`WechsleKante`) legen einen eigenen Schritt an und rufen vorher `VieleckUebernehmen`; ohne das blieb die Form offen und Strg+Z nahm eine Ecke statt des Schritts. Nachtrag 2 Punkt 1 nannte „Ganzes Bild“ schon als behoben, das galt nur für den Weg über `RahmenUebernehmen`.
2. **Rechtsklick auf die Leinwand schließt die Form** (Verify V-2), wie Umschalt+F10 und wie eine Texteingabe (`kontextVorbereiten`); Nachtrag 1 Punkt 6 hatte das so festgelegt, der Code tat es nur über die Taste. Ob der Rechtsklick die Form stattdessen stehen lassen soll, ist offene Entscheidung E-28 (Andi).
3. **VE48 ist nicht gleichwertig** (Verify V-3): Ohne den Gehrungsrand im Ebenenrahmen schneidet die Deckkraft-Ebene an gefalteten kurzen Seiten mit breitem Strich gedeckte Pixel ab. Test `TestVieleckEbeneSchneidetNicht` (`internal/render/vieleck_ebene_test.go`), VE48 wieder scharf. Tests der Wege `internal/canvas/vieleck_aufbau_wege_test.go`, Mutanten VE58–VE61.

4. **E-28 entschieden (Andi, 05.12.2026):** Der Rechtsklick im Aufbau schließt die Form, wie gebaut („schließen ist ok, so lassen“).

## Nachtrag 4 (05.12.2026): Drehmitte (ADR-0062 Nachtrag 12)

**Status:** Akzeptiert (Claude Opus 5.5). Das Vieleck dreht um den Schwerpunkt seiner Ecken (`document.PunktMitte`), nicht
mehr um die Mitte ihrer Hülle (Nachtrag 1): Die Hülle wanderte beim Drehen, sodass hin und zurück das Vieleck versetzt
stehen ließ. Einzeln dreht es am Drehgriff im Werkzeug Auswählen (ADR-0062 Nachträge 11 und 12).

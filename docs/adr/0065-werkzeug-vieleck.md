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
   Ansicht mindestens `MinObjekt` messen. Selbstüberschneidungen sind erlaubt, die Füllung gilt nach der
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
   Ansicht), `color`, `fill`, `width`, `line_style`, `shadow`. Die Punkte werden übernommen wie gegeben.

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

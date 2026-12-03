# ADR-0053: Spotlight — Bereich hervorheben, den Rest des Bilds abdunkeln

## Status
Akzeptiert (Claude Opus 5.5, 29.11.2026, Karte #330 in Sprint 14; Vorschlag Claude, von Andi am 25.11.2026 übernommen:
„Rechteck oder Ellipse aufziehen, außerhalb wird das Bild abgedunkelt (Deckkraft einstellbar) oder weichgezeichnet;
nicht zerstörend als Objekt“; Andi 29.11.: „arbeite selbstständig und ziehe auch selbstständig karten usw.“).
Grundlage: Anforderung A-22 (`docs/anforderungen.md`). Ergänzt ADR-0021 (Zeichenwerkzeuge), ADR-0047 (Ellipse als Form
des Kastens), ADR-0050 (Formen der Lupe), ADR-0008 (Format), ADR-0041 (Stil je Werkzeug).

## Kontext
In Anleitungen soll der Blick auf einen Knopf oder ein Feld fallen: Der Rest des Bilds wird dunkler, der Bereich bleibt
hell (Snagit „Spotlight“, ShareX „Spotlight“). Der Bereich ist ein Rechteck, abgerundet oder eine Ellipse — dieselben
Formen wie bei der Lupe. Weichzeichnen außerhalb ist eine zweite Wirkung, braucht einen Weichzeichner im Renderer und
im Editor und hängt fachlich an Karte #331 (Weichzeichnen als dritte Art des Schwärzens); ein nicht zerstörendes
Weichzeichnen als Objekt ließe die Pixel im Original, das ist für das Hervorheben in Ordnung, aber eine eigene Arbeit.

## Entscheidung
1. **Daten: ein Kasten mit Füllung außen.** `document.Kasten` bekommt `Aussen` (bool). Ein solcher Kasten ist ein
   Spotlight: Seine **Füllung** liegt **außerhalb** des Umrisses bis an den Rand des Bilds, innen bleibt das Bild
   unberührt; der Strich (wenn sichtbar) umrandet den hellen Bereich. Form wie jeder Kasten: Rechteck, mit Eckradius
   oder Ellipse (`Form`). Alles, was am Kasten über `Bereich` hängt — acht Griffe, Verschieben, Einrasten, Ausrichten,
   Gruppen, Kopieren, Deckkraft, Schatten, Mehrfachstil —, gilt unverändert. *Seit Nachtrag 1 ohne Schatten.* Vorbild ist der Textmarker (ein Pfeil mit
   Mischung, ADR-0048).
2. **Abdunkeln = Füllfarbe mit Deckkraft.** Voreinstellung Schwarz mit 50 % Deckkraft, ohne Rand. Die Deckkraft der
   Farbe stellt die Stärke ein (Farbwähler, Feld Füllung), die Deckkraft der Ebene wirkt zusätzlich wie bei jedem Objekt.
3. **Eine Fläche je sichtbarem Bereich.** Gezeichnet wird je Stück der Ansicht (`Stuecke`, Nähte und Zuschnitt wie bei
   jedem Objekt): ein Rechteck aus dem Original-Rahmen und der Hülle des Umrisses, darin der Umriss in Gegenrichtung
   (`document.SpotlightFlaeche`), gefüllt nach der Regel „nonzero“ — innen ist die Windungszahl 0. Renderer, Editor und
   SVG-Export nehmen dieselbe Fläche; der SVG-Export schreibt einen `<path>` mit beiden Ringen, den Umriss als Bögen und
   mit `fill-rule="evenodd"` (der Umriss liegt ganz im äußeren Ring, das gleicht nonzero mit Gegenrichtung). Der Umriss
   ist der des Kastens: Ecken, `RundesRechteck`, `EllipsenUmriss`. Der Renderer dreht dafür Polygone nicht mehr auf
   positive Fläche (`zeichner.gerichtet`); Gio füllt im Editor ebenfalls nach der Windungszahl.
4. **Reichweite: das ganze Bild.** `document.Reichweite` eines Spotlights ist die ganze Ebene (±`MaxKoordinate`): Er ist
   sichtbar, solange etwas vom Bild sichtbar ist, auch wenn der helle Bereich in einem Streifen oder außerhalb des
   Zuschnitts liegt. `Grenzen` bleibt der Bereich (Auswahlrahmen, Griffe, Einrasten). Der Trockenlauf zählt die Füllung
   über ihre Fläche wie jede Füllung, die Punkte des Umrisses wie bei der Ellipse.
5. **Treffer im hellen Bereich.** Ein Klick im Umriss (oder auf dem Rand) wählt das Spotlight; ein Klick in die dunkle
   Fläche wählt es nicht — sonst läge es über allem, was darunter gezeichnet ist. *Seit Nachtrag 4 kommen Spotlights
   im Treffer nach allen übrigen Objekten.*
6. **Mehrere Spotlights wirken jedes für sich:** Jedes dunkelt außerhalb seines Bereichs ab, zwei überlappen sich zu
   doppeltem Abdunkeln, und der helle Bereich des einen liegt im Dunkel des anderen. Mehrere helle Bereiche in einem
   Spotlight sind eine spätere Erweiterung (eigene Karte, wenn gewünscht). Was über dem Spotlight liegt (Pfeile, Text),
   bleibt hell; was darunter liegt, wird mit abgedunkelt.
7. **Werkzeug Spotlight**, Taste **L** (allein frei; Strg+L bleibt Sperren), Symbol `icons.Spotlight`, in der
   Werkzeugleiste nach der Lupe. Aufziehen wie der Kasten, Umschalt = Quadrat bzw. Kreis. Leiste: Abschnitt „Shape“ wie
   bei der Lupe (Rechteck, abgerundet, Ellipse; `Stil.Lupenform`); „abgerundet“ setzt beim Aufziehen und beim Wechsel der
   Form den Eckradius 0,2 × kürzere Seite (`LupenRundung`), danach ist er ein fester Radius wie beim Kasten. Farbpaar:
   Farbe = Rand, Füllung = Abdunkeln. Eigener Stil `[spotlight]` in `tools.ini` mit den Schlüsseln der Ellipse und
   `shape`; Schnellstile tragen kein Spotlight. Die Übersicht F1 fasst „Doppeln / löschen“ zusammen, damit sie mit der
   neuen Zeile ins Startfenster passt.
8. **Format:** `s:aussen="true"` am Kasten (§8.2), **FormatVersion 5** (`versionSpotlight`, nur mit einem Spotlight).
   In einer Datei der Version 1 bis 4 ist das Attribut unbekannter Inhalt und wird übergangen (der Kasten ist dann ein
   gewöhnlicher, wie `s:form` in Version 1). Darstellung: `<path>` mit der Fläche aus Punkt 3 über dem Original-Rahmen,
   `fill-rule="evenodd"`, dazu der Rand wie beim Kasten, ohne `s:`-Angaben.
9. **`--annotate`/MCP:** Typ `spotlight` mit `from`/`to` (wie `rect`), `shape` (`rectangle`, `rounded`, `ellipse`), `fill` (Abdunkeln),
   `color`, `width` und `line_style` (Rand, Voreinstellung ohne; `width`/`line_style` nur mit `color`, Nachträge 1 und 2).
10. **Nicht in dieser Entscheidung:** Weichzeichnen außerhalb (bei #331 oder eigener Karte), mehrere helle Bereiche in
    einem Spotlight, weiche Kante des hellen Bereichs.

## Folgen
- Neues Feld am Kasten in `document`, `render`, `fileformat` (Version 5), `canvas`, `ui`, `annotate`, `settings`.
- Die Werkzeugleiste hat sechzehn Werkzeuge; sie schrumpft im kleinsten Fenster bis 13 dp (`werkzeugKnopfMinDp`), bis
  #223 die Werkzeuge gruppiert.

## Nachtrag 1 (29.11.2026): Kritik #330 (F-1103 bis F-1110)
**Status:** Akzeptiert (Claude Opus 5.5). Grundlage: Kritik zu 529dd68 (Fable, K-1 bis K-8).

1. **Kein Schatten am Spotlight (F-1103 bis F-1105).** Seine Fläche reicht bis an den Bildrand: Der Schatten lief dort
   hell aus (Deckung außerhalb des Zwischenbilds 0), verdoppelte nur die Abdunklung, kostete im Editor je Zug ein
   Schattenbild über das ganze Bild, und im SVG-Export schnitt die Filterfläche (Grenzen) die Abdunklung ab. Renderer,
   Editor und Export fragen `document.SchattenWirkt`; die Leiste zeigt keinen Abschnitt „Shadow“
   (`SeitenInhalt.OhneSchatten`), ein Stil gibt ihm keinen, `tools.ini` `[spotlight]` und `--annotate` kennen keinen.
   Ein `s:schatten` in einer Datei bleibt erhalten, wirkt aber nicht.
2. **Rand in der Arbeitsdatei als Näherung (F-1106):** Der Rand im `<g>` entsteht mit `schreiber.ohneAngaben` (keine
   `s:`-Attribute), nicht mehr mit `rundlauf = false`, das auch die Näherung des Musters abschaltete.
3. **Verborgener heller Bereich im Export (F-1107):** Liegt der Bereich samt halbem Rand nicht in der Ansicht, schreibt
   der Export nur den äußeren Ring, ohne Loch und Rand.
4. **`--annotate` (F-1108, F-1109):** `color` darf `none` sein, `width` ohne `color` ist ein Fehler, der Bereich braucht
   Breite und Höhe; ein Griff zieht ein Spotlight nicht flach.
5. **F-1110 (Karte #411):** verborgener Bereich nicht greifbar, heller Bereich fängt Klicks, Rand nicht auf
   „Keine“ zurückstellbar — entschieden und umgesetzt in Nachtrag 4.

## Nachtrag 2 (29.11.2026): Verify der Nacharbeit (F-1111 bis F-1115)
**Status:** Akzeptiert (Claude Opus 5.5). Grundlage: Verify zu 3cd40e4 (Fable, V-1 bis V-5).

1. **Verborgener Bereich (F-1111):** Die Reserve um den Bereich zählt nur bei sichtbarem Rand; ein unsichtbarer Rand
   (Voreinstellung) verriet sonst einen knapp verborgenen Bereich.
2. **Doku (F-1115):** Ein `s:schatten` am Spotlight bleibt erhalten und wird nicht gezeichnet; `line_style` ohne `color`
   ist in `--annotate` ein Fehler wie `width`.
3. **Offen (F-1112 bis F-1114, Karte #412):** Schatten-Schalter der Mehrfachauswahl und Reiter „Shadow“ des
   Farbwählers behandeln Spotlights als Träger; ein Griff springt auf der Gegenkante zurück.

## Nachtrag 3 (29.11.2026): #412 und Sitzungs-QA (F-1112 bis F-1118)
**Status:** Akzeptiert (Claude Opus 5.5). Grundlage: Verify V-2 bis V-4 (Karte #412) und Sitzungs-QA 29.11. (Fable).

1. **Kein Schatten auch in der Bedienung (F-1112, F-1113):** Spotlights tragen weder `EigSchatten` noch
   `EigSchattenFarbe`; Schalter, Regler und das Merken im Werkzeugstil übergehen sie, `Sitzung.Schatten()` liefert für
   sie den Nullwert (kein Reiter „Shadow“ im Farbwähler, das Feld Schatten ist nicht wählbar).
2. **Griff (F-1114):** Auf der Gegenkante hält der Griff das Spotlight 1 px breit bzw. hoch, statt zurückzuspringen.
3. **Sichtbarkeit am Umriss (F-1117):** Ohne sichtbaren Rand entscheidet `Dokument.SpotlightBereichSichtbar` am Umriss
   selbst (Ecken des Stücks im Umriss, Punkte des Umrisses im Stück, Kanten quer hindurch), mit Rand an der Hülle samt
   halbem Strich.


## Nachtrag 4 (29.11.2026): Treffer, verborgener Bereich, Rand „Keine“ (F-1110, Karte #411)

> **Geändert durch ADR-0031 Nachtrag 17** (Karte #428): Punkt 3 — „Keine“ für den Rand steht nicht mehr in den Farbfeldern, das Kästchen der Zeile *Rand* schaltet ihn ab.
**Status:** Akzeptiert (Claude Opus 5.5; Teil 1 im Auftrag Andis: „keine ahnung - einstellbar? entscheide du das“).

1. **Spotlights zuletzt im Treffer (ersetzt Punkt 5 in einem Fall).** `canvas.Treffer` prüft erst alle übrigen
   Objekte von oben nach unten, dann die Spotlights. Ein Klick in den hellen Bereich trifft also zuerst, was dort liegt,
   auch unter dem Spotlight in der Ebenenfolge („erst beschriften, dann hervorheben“); das Spotlight nur, wo sonst nichts
   liegt, auch am Rand erst nach den übrigen Objekten (liegt das Spotlight ganz über einem gefüllten Objekt, ist es
   per Linksklick nur über Ebenenliste, Strg+A oder den Auswahlrahmen zu wählen), sonst über die Ebenenliste. Nicht
   einstellbar: Eine Einstellung verschöbe die Frage nur, und
   die Ebenenliste erreicht jedes Objekt. Rechtsklick, Doppelklick, Zeigerform und Texteingabe nehmen denselben Treffer.
2. **Verborgener heller Bereich.** Liegt der helle Bereich ganz im Verborgenen (`Dokument.SpotlightBereichSichtbar`
   falsch: außerhalb des Zuschnitts oder in Streifen), dunkelt das Spotlight weiter ab (Punkt 4), zählt aber zu den
   verborgenen Beschriftungen (`Sitzung.VerborgeneObjekte`, Meldung nach Zuschneiden und Stauchen). Greifbar bleibt es
   über den **Rechtsklick**: Er trifft es an jedem Punkt im sichtbaren Bild, an dem sonst nichts liegt
   (`Sitzung.trefferKontext`), das Kontextmenü bietet Löschen, Ausblenden, Sperren. Der Linksklick bleibt beim Treffer
   aus Teil 1; sonst nähme ein verborgenes Spotlight auf freier Fläche den Auswahlrahmen weg. Weil der Rechtsklick
   damit das Bild-Menü verdrängt, trägt das Kontextmenü eines so gewählten Spotlights nach seinen eigenen Einträgen
   auch die des Bilds („Copy image“, Einfügen, Export, Text aus Bild, Einpassen, 1:1, „Ganzes Bild“;
   `Sitzung.VerborgenesSpotlight`, Kritik K-1; „Copy“ kopiert dort das Spotlight, Verify V-3). Ein verborgenes
   Spotlight kommt erst in einer dritten Runde, nach jedem getroffenen Spotlight (Verify V-2). „Im sichtbaren Bild“ ist halboffen wie die Pixel: Die obere und linke Kante eines sichtbaren Bereichs
   zählen dazu, die untere und rechte nicht (K-3). Ein gewähltes Spotlight bleibt nach Zuschneiden oder Stauchen
   gewählt, auch wenn sein Bereich dabei verschwindet: Entf und die Leiste wirken weiter auf es.
3. **Rand auf „Keine“.** Ist die Farbe (Feld Vordergrund) das Ziel und gilt sie nur Spotlights — das gewählte Objekt,
   bei mehreren alle Träger der Farbe, ohne Objekt das Werkzeug —, steht „Keine“ vorn in den Farbfeldern wie bei der
   Füllung (`Sitzung.KeineMoeglich`, `KeineFarbe`; Hinweis „No border“). Ein Klick setzt die Deckkraft des Rands auf 0,
   das Feld bleibt die Farbe. Andere Objekte behalten „Keine“ nur bei der Füllung: Ein Pfeil ohne Farbe wäre
   unsichtbar.

# ADR-0050: Formen der Lupe — Rechteck, abgerundet, Ellipse

## Status
Akzeptiert (Claude Opus 5.5, 29.11.2026, Karte #322 in Sprint 14, im Auftrag Andis: „arbeite selbstständig und ziehe
auch selbstständig karten“). Grundlage: Wunsch Andi vom 25.11.2026 auf der Karte: „Bei der Lupe fehlen Form-Vorgaben wie
bei der Sprechblase. Vorschlag: Rechteck (heute), abgerundet, Kreis/Ellipse — für Quelle und Ziel gleich;
Verbindungslinie an der Form abschneiden.“ Ergänzt ADR-0033 (Lupe), ADR-0047 (Ellipse als Form des Kastens), ADR-0041
(Stil je Werkzeug) und ADR-0039 Nachtrag 4 (Stil für mehrere).

## Kontext
Die Lupe (ADR-0033) hat zwei eckige Rahmen. ADR-0033 ließ „runde Lupe“ ausdrücklich offen. Der Kasten kennt inzwischen
Eckradius und Ellipse (ADR-0047) mit einer Rechnung für Renderer, Editor, SVG-Export und Strichart. Offen ist, wie die
Form ins Objekt kommt, was die Form mit dem Inhalt macht, wo die Linie endet und wie die Arbeitsdatei sie trägt.

## Entscheidung

1. **Eine Angabe am Objekt:** `document.Lupe.Form` (`Lupenform`: `LupeRechteck` = Nullwert, `LupeAbgerundet`,
   `LupeEllipse`; Namen `rectangle`, `rounded`, `ellipse`). Sie gilt für Quelle und Ziel gleich. Eine unbekannte Form
   ist beim Prüfen ungültig.
2. **Abgerundet** heißt: Eckradius je Rechteck = `LupenRundung` (0,2) mal seine kürzere Seite. Kein eigener Wert: Bei
   gleicher Vergrößerung sind Quelle und Ziel so ähnliche Figuren, und eine Lupe braucht keinen Regler mehr. **Ellipse**
   ist die eingeschriebene Ellipse des Rechtecks wie beim Kasten (ADR-0047).
3. **Rahmen wie der Kasten:** Ein Rahmen der Lupe ist ein Kasten derselben Form ohne Füllung (`Lupe.Rahmen(r)`).
   Renderer, Editor, Vorschau der Ebenenliste und SVG-Export zeichnen ihn über den Weg des Kastens: gleiche Teile,
   gleiche Strichart, gleiche Kosten im Rechenbudget, gleiches Abschneiden je sichtbarem Bereich an Nähten. Das Rechteck
   bleibt wie bisher (`EckigerRahmen`).
4. **Inhalt in der Form:** Ein Zielpixel zeigt nur dann etwas, wenn sein Mittelpunkt (Original) in der Form des Ziels
   liegt (`Lupe.ZielEnthaelt`). Die Prüfung steht in `LupenQuelle.Abtasten`, damit Renderer, Editor, Vorschau und das
   fertige Zielbild des SVG-Exports dieselben Pixel zeigen. Weil das Ziel ein gestrecktes Abbild der Quelle ist, zeigt
   die Form des Ziels genau den Inhalt der Form der Quelle (bei gleichem Faktor je Achse). Der Rand ist nicht
   geglättet; der Rahmen liegt mittig auf der Kante und deckt ihn.
5. **Linie:** Sie läuft weiter auf der Geraden zwischen den Mittelpunkten und endet am Rand der Form, nicht am Rechteck
   (Ellipse: Schnitt mit der Ellipse; abgerundet: mit dem Rechteck, in einer Ecke mit dem Viertelkreis). Wie bisher gibt
   es keine Linie, wenn sich die umschließenden Rechtecke überlappen.
6. **Bedienung am umschließenden Rechteck:** Treffer, Griffe (acht Ecken), Auswahlrahmen, Einrasten und der Platz eines
   neuen Ziels (`ZielPlatz`) bleiben am Rechteck. So bleibt die Lupe greifbar wie bisher und die Griffe stehen, wo sie
   bei der Ellipse des Kastens auch stehen.
7. **SVG-Export:** Die Rahmen schreibt er wie den Kasten (`<rect rx>` bzw. `<ellipse>`, gemustert in Stücken). Das Bild
   im Ziel liegt in einer Gruppe mit `clip-path` auf die Form des Ziels (`<clipPath id="lupenform-N">` in Koordinaten
   des Originals). Der Betrachter glättet diesen Rand, der Renderer nicht; der Unterschied liegt unter dem Rahmen
   (bewusste Grenze, ohne Strich sichtbar als glatter statt gestufter Rand).
8. **Arbeitsdatei:** Attribut `s:form` am Objekt `lupe` (§8.7), Werte `rounded` und `ellipse`; fehlend oder unbekannt
   heißt Rechteck. Die Lupe gehört schon zu Version 2, die Form hebt die Version also nicht. Ein Schnapp, der die Lupe,
   aber nicht `s:form` kennt (v0.7.0), zeigt sie eckig — wie `s:form` am Kasten (ADR-0047). Die Darstellung im
   `snAP`-Dokument zeigt Rahmen in der Form, weiter ohne Pixel. Spezifikation, Beispiel
   `testdata/format/magnifier-shapes` und Leser/Schreiber ändern sich im selben Commit (ADR-0008 Nachtrag 3).
9. **Rechte Leiste:** Abschnitt „Shape“ mit drei Knöpfen (Symbole Rechteck, abgerundet, Ellipse) beim Werkzeug Lupe
   und bei einer gewählten Lupe. Ein Klick ändert die gewählte Lupe als einen Rückgängig-Schritt und merkt die Form im
   Stil des Werkzeugs (ADR-0041); sind mehrere gewählt, ändert er alle gewählten Lupen in einem Schritt (ADR-0039
   Nachtrag 4), haben sie verschiedene Formen, ist kein Knopf hervorgehoben. `tools.ini` merkt sie als
   `[magnifier] shape = rectangle|rounded|ellipse`. Schnellstile tragen die Form nicht (wie die Strichart).
10. `--annotate` und MCP kennen die Lupe weiterhin nicht (ADR-0033, nicht Teil dieser Karte).

## Folgen
- `document` (Form, Rahmen, Enthält, Linie), `render` und `ui` (Rahmen über den Kasten, Inhalt über `Abtasten`),
  `fileformat` (Attribut, Darstellung, `clipPath` im Export), `canvas` (Stil, Setzer, Leiste), `settings` (`shape`),
  Übersetzungen.
- Eine runde Lupe kostet je Zielpixel eine Prüfung der Form; das Rechteck prüft nichts.
- Die Lupe zeigt mit einer Form weniger als vorher (die Ecken außerhalb der Form bleiben durchsichtig), nie mehr.

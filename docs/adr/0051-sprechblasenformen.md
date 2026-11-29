# ADR-0051: Formen der Sprechblase — eckig, abgerundet, Pille, Ellipse

## Status
Akzeptiert (Claude Opus 5.5, 29.11.2026, Karte #321 in Sprint 14, im Auftrag Andis: „arbeite selbstständig und ziehe
auch selbstständig karten“). Grundlage: Wunsch Andi vom 25.11.2026 auf der Karte: „Mehr Optionen zur Form der
Sprechblase. Vorschlag: eckig, abgerundet (Eckradius), Pille, Ellipse, Gedankenblase (Wolke mit Kreisen als Spitze).
Wahl in der rechten Leiste, später auch über Werkzeug-Varianten (#223). Eine Rechnung in document für Renderer, SVG,
Treffer; Format-Attribut.“ Ergänzt ADR-0021 Nachträge 13 und 14 (Sprechblase), ADR-0050 (Formen der Lupe), ADR-0041
(Stil je Werkzeug).

## Kontext
Die Sprechblase ist ein Text mit Spitze; ihr Körper ist das Text-Schild (`Text.Grenzen`), das Dreieck sitzt auf der
Seite, auf die die Spitze zeigt. Alle Ausgänge rechnen mit `Sprechblase`, `Spitzendreieck`, `Huelle`, `Enthaelt` und
`Grenzen`, auch die Sichtbarkeit an Nähten (`Reichweite`, `TextSichtbar`). Eine runde Form muss den Text weiter ganz
einschließen, und die Spitze muss auf einem gekrümmten Rand sitzen.

## Entscheidung

1. **Angabe am Text:** `document.Text.Blasenform` (`Blasenform`: `BlaseEckig` = Nullwert, `BlaseAbgerundet`,
   `BlasePille`, `BlaseEllipse`; Namen `rectangle`, `rounded`, `pill`, `ellipse`). Sie wirkt nur mit Spitze; ein Text
   ohne Spitze behält sein eckiges Schild und die Angabe für das spätere Wiedereinschalten der Spitze.
2. **Körper schließt den Text ein.** `Grenzen` ist bei einer Sprechblase mit runder Form der Rahmen des Körpers, nicht
   mehr das Schild; damit gelten Auswahl, Treffer, Hülle, Reichweite und Sichtbarkeit an Nähten ohne eigene Wege. Das
   Schild (Tinte plus `TextInnenabstand`) bleibt der Ausgangspunkt, der Text steht unverändert am `Ort`:
   - **abgerundet:** derselbe Rahmen, Eckradius 0,75 Schriftgrad (`BlasenRundung`, höchstens die halbe kürzere Seite).
     Die Ecke schneidet so nicht in die Tinte, die um den Innenabstand (0,25 Grad) eingerückt ist.
   - **Pille:** gleiche Höhe, Radius die halbe Höhe; so viel breiter, dass die Ecken der Tinte (Schild ohne
     Innenabstand) mit 0,1 Grad Luft (`pillenRand`) im Halbkreis liegen. Bei einer Zeile ist das kaum breiter als das Schild.
   - **Ellipse:** die Ellipse durch die um √2 vergrößerten Ecken der Tinte, um den Innenabstand geweitet.
3. **Umriss und Spitze generisch:** Der Körper ist ein Vieleck (`Blasenkoerper`: abgerundet und Pille aus
   `RundesRechteck`, Ellipse aus `EllipsenUmriss`). Die Basis des Dreiecks liegt auf dem Umriss, mittig am Schnitt des
   Strahls von der Körpermitte zur Spitze, `SpitzeBasis` Schriftgrade lang (höchstens ein Achtel des Umfangs), entlang
   des Umrisses gemessen. Das Dreieck entfällt wie bisher, wenn die Spitze im Körper oder näher als `SpitzeAbstand`
   Schriftgrade an seinem Rand liegt. `Sprechblase` ist der Umriss mit dem Dreieck anstelle des Bogens zwischen den
   Basispunkten; vom Körper fehlt dabei nur die schmale Kappe zwischen Basis und Bogen. Die eckige Form rechnet
   unverändert wie bisher (gleiche Punkte, gleiche Dateien).
4. **Zeichnen:** Renderer, Editor und SVG-Export füllen `Sprechblase` wie bisher; ohne Dreieck (Spitze zu nah) füllen
   sie den Körper statt des Rechtecks. Ohne Füllung bleiben es die zwei Schenkel.
5. **Arbeitsdatei:** Attribut `s:form` am `text` (§8.3), Werte `rounded`, `pill`, `ellipse`; fehlend oder unbekannt:
   eckig. Version 2 (wie `s:spitze`); ein Schreiber schreibt es nur mit einer anderen Form als eckig und hebt dann die
   Version auf 2. In Version 1 wird es ignoriert. Beispiel `testdata/format/callout-shapes`.
6. **Bedienung:** Abschnitt „Shape“ mit vier Knöpfen unter dem Schalter „Spitze“, sobald die Leiste den Schalter zeigt
   und der Text eine Spitze hat bzw. beim Werkzeug Sprechblase. Ein Klick ändert die gewählte Sprechblase als einen
   Rückgängig-Schritt (mehrere gewählte in einem) und merkt die Form im Stil des Werkzeugs (Text und Sprechblase teilen
   ihn, ADR-0041); `tools.ini` `[text] shape`. Schnellstile tragen die Form nicht.
7. **Gedankenblase (Wolke mit Kreisen als Spitze)** ist nicht Teil dieser Entscheidung: Sie ändert die Spitze selbst
   (Kreise statt Dreieck, Schenkel ohne Füllung) und bekommt eine eigene Karte.
8. `--annotate` und MCP kennen die Form noch nicht (eigene Karte, falls gewünscht).

## Folgen
- `document` (Form, Körper, generische Spitze), `render`, `ui`, `fileformat` (Attribut, Pfad aus vielen Punkten),
  `canvas`, `settings`, Übersetzungen.
- Eine Sprechblase mit runder Form ist größer als ihr Schild; Umschalten der Spitze ändert dann die Größe des Rahmens.
- Der SVG-Pfad einer runden Blase trägt die abgetasteten Punkte (Sehne ≤ 0,02 px wie die Ellipse), keine Bögen.

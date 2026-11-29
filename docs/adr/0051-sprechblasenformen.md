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
   - **Pille:** gleiche Höhe, Radius die halbe kürzere Seite (meist die halbe Höhe); so viel breiter, dass die Ecken der Tinte (Schild ohne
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
- Der SVG-Pfad einer runden Blase trägt die abgetasteten Punkte, keine Bögen (Punktzahl begrenzt durch Nachtrag 1 Punkt 3).

## Nachtrag 1 (29.11.2026): Kritik #321 (F-1069 bis F-1074)
**Status:** Akzeptiert (Claude Opus 5.5, im Auftrag Andis: „beseitige die findings“). Grundlage: Kritik zu e43b00f
(Fable, K-1 bis K-6). Ändert Punkt 1, 5 und die Folgen.

1. **Sichtbarkeit nach dem Körper (F-1069, [S]).** Ob Schrift oder Schild einer runden Blase sichtbar sind, prüft
   `TextSichtbar` an der Tinte und am Körper selbst (Vieleck gegen jedes sichtbare Stück, `koerperSichtbar`), nicht am
   Körperrahmen: Dessen Ecken liegen außerhalb des Körpers, und ein Zuschnitt, der nur eine solche Ecke übrig ließ,
   brachte den Text im Klartext in den SVG-Export, obwohl nichts zu sehen war.
2. **Geometrie gemerkt und gezählt (F-1070, [S]).** Umriss, Dreieck und Blase einer runden Blase rechnet `document`
   einmal je Schlüssel (Form, Körperrahmen, Grad, Spitze) und merkt sie (`blasenMerker`, höchstens 2048 Einträge);
   alle Ausgänge teilen das Ergebnis und lesen es nur. Der Trockenlauf zählt die Punkte des Körpers wie die einer Ellipse
   (`BlasenPunkte`, `ellipsenKosten`).
3. **Punkte gedeckelt.** Eine Ellipsen-Blase hat höchstens 128 Schritte je Viertel (`blasenViertelMax`, bis rund
   1000 px Halbachse Sehne ≤ 0,02 px, darüber gröber); die abgerundeten Formen 13 Punkte je Ecke. Die Spezifikation sagt
   das informativ (§8.3, F-1073), auch dass die Pille mit der halben kürzeren Seite rundet.
4. **Treffer nach dem Körper (F-1071).** Ein Klick in die leere Ecke des Rahmens trifft eine runde Blase nicht mehr
   (`Text.ImKoerper` mit Toleranz, dazu Dreieck und Spitze).
5. **Form nur an Sprechblasen (F-1074, ändert Punkt 1 und 5).** Neue Texte ohne Spitze bekommen keine Form; eine neue
   Sprechblase und das Einschalten der Spitze nehmen sie aus dem Stil des Werkzeugs Sprechblase, das Ausschalten setzt
   sie auf eckig zurück. Der Schreiber schreibt `s:form` nur mit `s:spitze`, der Leser liest es nur dort; ein Text ohne
   Spitze hebt die Datei also nicht mehr auf Version 2.

## Nachtrag 2 (29.11.2026): Verify der Nacharbeit (F-1075 bis F-1077)
**Status:** Akzeptiert (Claude Opus 5.5). Grundlage: Verify zu c7139c6 (Fable, V-1 bis V-3). Ändert Nachtrag 1 Punkt 1.

1. **Sichtbarkeit je Abschnitt (F-1075, [S]).** `koerperSichtbar` prüfte das Vieleck gegen jedes sichtbare Stück
   (Stücke · Punkte, bei vielen Nähten Sekunden je Blase, ungezählt). Jetzt rechnet es je senkrechtem sichtbaren
   Abschnitt einmal die Ausdehnung des konvexen Körpers in y (`ausdehnungInStreifen`) und hält sie gegen die
   waagerechten Abschnitte; der Trockenlauf zählt Punkte · Abschnitte (`BlasenSichtAufwand`).
2. **Nur echte Fläche (F-1076).** Ein Abschnitt, den der Körper nur berührt (Ecke auf dem Rand, Streifen der Breite 0),
   gilt nicht als sichtbar; `vieleckSchneidet` entfällt.
3. Kommentare zu Radius der Pille und Punktzahl berichtigt (F-1077).

## Nachtrag 3 (29.11.2026): Gedankenblase (Karte #408)
**Status:** Akzeptiert (Claude Opus 5.5, im Auftrag Andis: „arbeite selbstständig und ziehe auch selbstständig karten
usw.“). Grundlage: Punkt 7 und der Wunsch vom 25.11.2026 („Gedankenblase (Wolke mit Kreisen als Spitze)“). Ändert
Punkt 1, 5, 6 und 7.

1. **Fünfte Form `BlaseWolke`** (Name `cloud`, in der Oberfläche „Thought (cloud)“ / „Gedanke (Wolke)“), wie die
   anderen nur mit Spitze, `s:form="cloud"` (§8.3, Version 2), `tools.ini` `[text] shape = cloud`, fünfter Knopf im
   Abschnitt „Shape“ (Symbol: kleine Wolke mit einem Kreis, aus derselben Rechnung).
2. **Körper** (`internal/document/wolke.go`, `rechneWolke`): Kreisbögen, deren Mitten auf einer Ellipse um die Tinte
   liegen (Ausgang wie `ellipse`; Halbachsen nicht flacher als 0,3 und nicht schmaler als 0,8 zueinander, sonst
   ergäben eine lange Zeile bzw. ein einzelnes Zeichen eine Wurst bzw. einen Turm). Je Viertel gleich viele Mitten,
   eine auf jedem Scheitel, gleich weit entlang des Bogens, etwa 2,2 Schriftgrade auseinander (2 bis 12 je Viertel,
   also höchstens 48 Bögen; ein größerer Körper bekommt größere Bögen). Radius 0,55 · größter Abstand benachbarter
   Mitten; jeder Bogen läuft zwischen den äußeren Schnittpunkten mit seinen Nachbarn (Fugen), höchstens 16 Schritte.
   Die Ellipse wächst in Schritten von 8 %, bis das Vieleck der Mitten die Tinte enthält; die Wolke enthält dieses
   Vieleck. `Grenzen` ist der Rahmen des Umrisses; Umriss und Teile sind je (Schild, Grad) gemerkt (`wolkenMerker`).
3. **Spitze als Kreise** (`gedankenKreise`): kein Dreieck (`Spitzendreieck` meldet keins). Auf der Strecke vom letzten
   Austritt des Strahls Mitte → Spitze aus dem Umriss bis zur Spitze liegen drei Kreise (Radien 0,45 / 0,3 / 0,18
   Schriftgrad, ab 2,5 Grad Weg mitwachsend bis aufs Doppelte), der letzte mit der Mitte auf der Spitze, in gleichen
   Lücken ≥ 0,15 Grad, jeder mindestens 0,075 Grad vom ganzen Umriss entfernt; passen drei nicht, zwei, dann einer, sonst
   keiner (Spitze im Körper oder zu nah). Mit Füllung sind Körper und Kreise gefüllt, ohne Füllung nur die Kreise als
   Umriss in der Schriftfarbe mit der Breite der Schenkel (statt der Schenkel). `Text.Gedankenkreise` liefert Kreise
   und abgetastete Umrisse (höchstens 16 Schritte je Viertel) für Renderer und Editor; der SVG-Export schreibt
   `<circle>`.
4. **Alle Stellen, die bisher am Dreieck hingen, kennen die Kreise:** `Huelle` umfasst sie (Auswahl, Reichweite,
   Ebenen-Zwischenbild, Schattenfilter), `TextSichtbar` meldet sie wie das Dreieck (`dreieck`), Treffer über
   `ImGedankenkreis`, `StandardSpitze` über `SpitzeGezeichnet`, `BlasenPunkte` zählt ihre Punkte im Trockenlauf.
   Sind nur die Kreise sichtbar, schreibt der Export weder Text noch Körper und der Schattenfilter umfasst nur die
   Kreise (Klasse F-728, F-842).
5. **Sichtbarkeit des Körpers:** Die Wolke ist nicht konvex; `koerperSichtbar` prüft ihre konvexen Teile (Vieleck der
   Mitten, je Fuge ein Dreieck, je Bogen ein Fächer von seiner Mitte, über 180° in zwei Hälften), deren Vereinigung
   genau ihre Fläche ist; `BlasenSichtAufwand` zählt deren Punkte.
6. `--annotate` und MCP kennen die Formen weiterhin nicht (Punkt 8).
7. **Standard-Spitze nach dem Inhalt.** Ein Klick ohne Zug setzt die Standard-Spitze für den noch leeren Text; die
   Wolke wächst mit dem Inhalt weit über sie hinaus. Wird sie beim Bestätigen der neuen Blase nicht mehr gezeichnet
   (kein Dreieck, keine Kreise), rechnet `TextBestaetigen` sie für den fertigen Text neu (`spitzeStandard`; gilt für
   alle Formen). `StandardSpitze` rechnet nach der Form (der Stil setzt sie vorher, in `beendeBlase` und
   `SchalteSpitze` war die Reihenfolge umgekehrt); mit der Form gerechnet finden die vier Ecken überall im Bild
   Platz für die Kreise (gemessen für Texte bis drei Zeilen und Grad 10 bis 30 auf 400 × 300).

## Nachtrag 4 (29.11.2026): Kritik #408 (F-1079 bis F-1083)
**Status:** Akzeptiert (Claude Opus 5.5). Grundlage: Kritik zu 7a1644a (Fable, K-1 bis K-4, V-1, V-2). Ändert
Nachtrag 3 Punkt 4.

1. **Nur Spitze sichtbar heißt: weder Körper noch Schild, in keiner Gestalt (F-1079, [S]).** Der SVG-Export wertet
   `ohneText` einmal aus (`nurSpitze`) und sperrt damit Dreieck-Umriss, Körper **und** den Rechteck-Zweig; bei der
   Wolke fiel die Kette sonst ins `<rect>` mit dem Rahmen des verborgenen Körpers.
2. **Kreise am Kreis geprüft (F-1083, [S]).** `TextSichtbar` meldet die Kreise der Spitze nur, wenn die um den Rand
   geweitete Scheibe einen sichtbaren Bereich mit Fläche schneidet (`kreisSichtbar`: Abstand der Mitte zum sichtbaren
   Rechteck kleiner als der Radius), nicht schon die leere Ecke ihres Rechtecks.
3. **Entartete Wolke (F-1080).** Fallen die Bogenmitten in Gleitkommazahlen zusammen (winziger Schriftgrad), ist die
   Wolke das Rechteck des Schilds (`entarteteWolke`); Grenzen, Sichtbarkeit und Merker bleiben endlich.
4. **Merker (F-1082):** `wolkenMerker` höchstens 512 Einträge zu höchstens rund 1 800 Punkten (gemessen), rund 15 MiB.
5. **Bewusst so (V-1):** Während der Eingabe einer per Klick angelegten Gedankenblase kann die wachsende Wolke ihre
   Standard-Spitze verdecken; erst das Bestätigen rechnet sie neu (Punkt 7 von Nachtrag 3). Ein Neurechnen bei jedem
   Tastendruck ließe die Spitze unter dem Tippen springen.

## Nachtrag 5 (29.11.2026): Verify der Nacharbeit (F-1084 bis F-1089)
**Status:** Akzeptiert (Claude Opus 5.5). Grundlage: Verify zu 66a14c5 (Fable, V-1 bis V-4). Ändert Nachtrag 4 Punkt 2
und Nachtrag 1 (Sichtbarkeit der Spitze).

1. **Die Spitze am Gezeichneten (F-1084, F-1085, [S]).** `TextSichtbar` meldet die Spitze nur, wenn das wirklich
   Gezeichnete, um den Rand (halbe Schenkelbreite plus 1 px) geweitet, eine sichtbare Fläche schneidet: gefülltes
   Dreieck als Dreieck (`dreieckSichtbar`), ohne Füllung nur die zwei Schenkel; Kreise der Gedankenblase gefüllt als
   Scheibe, ohne Füllung nur der Ring (`kreisSichtbar` mit Innenradius). Geprüft wird je sichtbarem Rechteck aus
   senkrechtem und waagerechtem Abschnitt (`sichtbareRechtecke`). Das schließt auch den Altbestand beim Dreieck der
   eckigen Sprechblase, dessen Rechteck Punkte der Unterkante des verborgenen Schilds in den Export brachte.
2. **Nie strenger als das Gezeichnete:** `TestSpitzeSichtbarWennGezeichnet` (render) prüft für zufällige Zuschnitte
   und Streifen, dass alles, was der Renderer von der Blase zeichnet, als sichtbar gemeldet wird.
3. **Entartung nur bei NaN/Inf (F-1086):** Eine gesunde Wolke nahe `MaxKoordinate` bleibt eine Wolke.
4. **Rand nach dem Gezeichneten (F-1088, Verify 2):** Ohne Füllung gilt halbe Schenkelbreite plus 1 px, mit Füllung
   (kein Strich) nur 1 px Kantenglättung. Gemessen über alle Formen, mit und ohne Schatten, Grad 20 und 150: nichts
   Gezeichnetes bleibt ungemeldet, gemeldet ohne Pixel höchstens 1 px neben der Spitze.

# ADR-0042: Aufnahme mit Verzögerung

## Status
Akzeptiert (Claude Opus 5.5, 27.11.2026, Karte #338 in Sprint 14; Vorschlag Claude, von Andi am 25.11.2026 übernommen;
Andi 27.11.: „arbeite selbstständig“). Ergänzt ADR-0017 (Aufruf) und ADR-0018 (Einstellungen), Anforderung A-11.

## Kontext
Aufgeklappte Menüs, Tooltips und Hover-Zustände schließen sich, sobald man das Tastenkürzel drückt oder ins Overlay
klickt. Snagit, Spectacle und Flameshot bieten deshalb eine Wartezeit vor der Aufnahme.

## Entscheidung
1. **Befehlszeile `--delay=SEK`** (nur mit Gleichheitszeichen, ganze Sekunden 0 bis 60) für alle Aufnahmearten
   (`--region`, `--screen`, `--window`, `--repeat`); mit einer Datei, `--list-screens`, `--help` usw. ein Fehler.
   Mehrfach nur mit demselben Wert.
2. **Einstellung `[capture] delay`** (0 bis 60, Voreinstellung 0); `--delay` geht vor, `--delay=0` hebt sie auf.
   Die Einstellungstafel (Reiter Capture) bietet „Keine“, 3, 5 und 10 Sekunden; ein anderer Wert aus der Datei bleibt
   und wird als Zahl gezeigt.
3. **Gewartet wird vor der Verbindung zu KWin**, also bevor das Bild entsteht; beim Bereich zeigt das Overlay danach
   das eingefrorene Bild wie sonst. Ein Abbruch während der Wartezeit (Strg+C) hinterlässt nichts.
4. **Countdown als Benachrichtigung** (Dringlichkeit normal): „Aufnahme in N Sekunden“, jede Sekunde ersetzt
   (`replaces_id`, `notify.Ersetze`). Der letzte Hinweis wird 600 ms vor der Aufnahme geschlossen (Plasma blendet aus,
   F-490), damit er nicht im Bild steht; die Gesamtzeit bleibt N Sekunden. Gibt es keinen Benachrichtigungsdienst, wird
   trotzdem gewartet.
5. **MCP und Editor:** Der MCP-Server kennt keine Verzögerung; „Neue Aufnahme“ im Editor (Karte #341) soll die Stufen
   später anbieten (erledigt mit Nachtrag 2, Karte #396).

## Erwogene Alternativen
- **Eigenes Countdown-Fenster:** braucht ein zweites Gio-Fenster vor der Aufnahme und müsste ebenso verschwinden; die
  Benachrichtigung gibt es schon (MCP-Hinweis).
- **Gebrochene Sekunden:** keine Vorbilder, unnötig.

## Konsequenzen
`cmd/schnapp/argumente.go`, `main.go` (`plane`), `aufnehmen.go` (`anschluesse.warte`), `countdown.go`;
`internal/notify` (`Ersetze`); `internal/settings` (`Verzoegerung`, `MaxVerzoegerung`); Tafel
`internal/ui/einstellungen_logik.go`. Tests und Mutanten `scripts/mutanten/verzoegerung.json`. Echtlauf mit
Benachrichtigung in der Plasma-Sitzung offen. Seit Nachtrag 2 dazu: `internal/notify` (`ErsetzeMitAktion`,
`Aktionen`, Test auf eigenem Bus `abo_bus_test.go`), `internal/ui/neueaufnahme.go`, `oberflaeche.go`, `menue.go`,
`cmd/schnapp/main.go` (`neueAufnahmeArgs`), Mutanten `scripts/mutanten/verzoegerung-menue.json`.

## Nachtrag 1 (27.11.2026, Kritik #338, F-938, F-939, F-941)
1. **Wartezeit hängt nur an der Uhr (F-938):** Jeder Hinweis hat eine Frist von 800 ms; nach dem ersten Fehler gibt der
   Countdown die Hinweise auf und wartet nur noch. Die angezeigte Zahl ist die aufgerundete Restzeit, ein Hinweis wird
   nur ersetzt, wenn sie sich ändert. Vorher verlängerte ein hängender Dienst `--delay=3` auf 15 s.
2. **Abstand zum Schließen (F-939):** Kam das Schließen des letzten Hinweises später als 600 ms vor dem Ende (langsamer
   Dienst), wartet der Countdown 600 ms ab dem Schließen; ein sauberes Bild geht vor der genauen Gesamtzeit.
3. **Abbrechen (F-941, Entscheidung Claude):** Ein laufender Countdown lässt sich nur mit Strg+C im Terminal abbrechen;
   vom Tastenkürzel gestartet wartet er ab, beim Bereich führt Esc im Overlay heraus. Eine Aktion „Abbrechen“ am
   Hinweis (`ActionInvoked`) kommt erst mit dem Menü „Neue Aufnahme“ (#341) in Betracht; bis dahin bleibt es so. (Abgelöst durch Nachtrag 2
   Punkt 3, Karte #396.)

## Nachtrag 2 (28.11.2026, Karte #396; ADR-0046 Nachtrag 1 Punkt 9, F-941)
1. **Verzögerung im Menü:** Datei → „New capture“ (Strg+N) nimmt wie bisher mit `[capture] delay` auf. Darunter stehen
   drei Einträge „New capture in 3 s“, „… 5 s“, „… 10 s“ (ohne Kürzel, grau wie „New capture“). Die Menüzeile kennt
   keine Untermenüs; drei Einträge bleiben per Tastatur und Maus gleich erreichbar, und die Stufen sind die der
   Einstellungstafel (Punkt 2).
2. **Übergabe an den neuen Prozess:** Der Editor startet das eigene Programm mit `--internal-new-capture --delay=SEK`.
   `cmd/schnapp` nimmt nach dem Schließen der geerbten Deskriptoren genau diese zweite Form an und reicht sie an die
   gewöhnliche Prüfung der Befehlszeile weiter (`--delay` geht vor `[capture] delay`, Punkt 2); jedes andere zweite
   Argument bleibt ein gewöhnlicher Aufruf (kein Schließen).
3. **„Abbrechen“ am Hinweis (löst Nachtrag 1 Punkt 3 ab):** Der Countdown-Hinweis trägt die Aktion `cancel` mit der
   Beschriftung „Cancel“. Der Countdown abonniert vor dem ersten Hinweis das Signal `ActionInvoked` des
   Benachrichtigungsdienstes; kommt es für einen seiner Hinweise mit `cancel`, schließt er den Hinweis und die Aufnahme
   endet wie ein Abbruch im Overlay (Exit 3, nichts abgelegt, kein Editor). Gelingt das Abonnement nicht (kein Dienst,
   Frist), wartet der Countdown wie bisher; Strg+C im Terminal bleibt. Das gilt für jeden Countdown, auch vom
   Tastenkürzel oder aus dem Terminal.
4. **Nach der Kritik der Sitzung (28.11.2026, Fable):** Das Abonnement lebt bis zum Ende des Countdowns; die Frist von
   800 ms gilt nur für das Anmelden beim Bus (`notify.Aktionen(ctx, aufbau)`). Die erste Fassung band die Lebensdauer
   an die Frist, und kein Klick kam an (F-1052). Die Regel nimmt nur gestreute Signale des Inhabers von
   `org.freedesktop.Notifications` an (`WithMatchSender`, F-1054); ein an die eigene Verbindung gerichtetes Signal
   stellt der Bus ohne Regel zu, deshalb vergleicht das Abonnement jeden Absender mit dem Inhaber (`GetNameOwner`,
   bei Abweichung einmal neu gefragt, F-1058). Steht das Abonnement nicht, trägt der Hinweis keinen Knopf (F-1060).
   Die Regel wird auch nach einer überschrittenen Aufbaufrist abgemeldet, das Abmelden hat eine Frist (F-1061). Geprüft auf
   einem eigenen, leeren Bus (`internal/notify/abo_bus_test.go`, startet `dbus-daemon`).

## Nachtrag 3 (05.12.2026, Karte #449; Echtprobe Andi zu #396)
Andi nach der Echtprobe: Bei „Neue Aufnahme in N s“ soll sofort der Bereichswähler kommen, erst danach läuft der
Countdown, und er soll sichtbar über dem gewählten Bereich stehen statt als Benachrichtigung.

1. **Erst wählen, dann warten (löst Punkt 3 für Aufnahmen mit Ziel ab):** Hat die Aufnahme ein Ziel, das vor dem
   Warten feststeht, wird zuerst gewählt und dann gewartet: `--region` (Overlay mit eingefrorenem Bild wie sonst),
   `--screen` mit `pick` (Monitor per Klick), `--repeat` (der gemerkte Bereich) und `--screen=NAME` (der ganze
   Monitor). Nach dem Countdown nimmt Schnapp den Monitor des Ziels **frisch** auf und schneidet den gewählten Bereich
   aus dem neuen Bild; das eingefrorene Bild dient nur der Wahl. Hat sich der Monitor dazwischen geändert (andere
   Größe oder Skala), endet die Aufnahme mit Exit 1 und der Meldung „The monitor changed during the countdown. Nothing
   was captured.“, nichts wird abgelegt (Kritik A-7). `--screen` mit `all`/`pointer` und `--window` haben kein Ziel vor der Aufnahme und warten wie bisher
   vorher mit der Benachrichtigung (Punkt 4, Nachträge 1 und 2).
2. **Sichtbarer Countdown:** eine eigene Fläche über dem Ziel, `zwlr_layer_shell_v1` auf der Ebene *overlay*,
   verankert am Monitor des Ziels (Ausgang über `wl_output.name`, logische Größe über `zxdg_output_v1`), Exklusivzone
   −1 (Leisten verschieben sie nicht), **ohne Tastaturfokus** (`keyboard_interactivity` none). Eigenes Paket
   `internal/countdown`, reines Go über `internal/wlwire` wie `wlclip`, ohne Gio, ohne zweites Fenster im
   Fenstermanager. Zwei Flächen:
   - **Rahmen** um den gewählten Bereich: 2 px gruen-500 außen am Bereich mit Eckwinkeln in orange-500 (wie die Auswahl
     im Editor, `brand/corporate-design.md`), leere Eingaberegion — Klicks gehen an das Programm darunter. Beim ganzen
     Monitor (`pick`, `NAME`) entfällt er; liegt der Bereich am Monitorrand, sitzt der Rahmen dort innen.
   - **Plakette** in der Mitte des Bereichs (an den Monitor geklemmt), 144 × 144 logische Pixel: Fläche grau-900 mit
     1-px-Rand grau-700, darin ein Ring (Spur grau-700, Rest orange-500), der sich über die ganze Wartezeit gleichmäßig
     leert, und in der Mitte die verbleibenden Sekunden in eigens gezeichneten Monoline-Ziffern (runde Enden, Bögen als
     abgerundete Rechtecke, Formsprache des Schriftzugs) in grau-100. Beim Wechsel der Zahl wächst die neue in 200 ms
     von 85 % auf volle Größe und blendet ein. Gezeichnet in physischen Pixeln (`wp_viewporter`, sonst ganzzahlige
     Pufferskala), etwa 30 Bilder je Sekunde.
   - **Bewegung reduzieren:** Steht in `kdeglobals` `[KDE] AnimationDurationFactor=0`, entfallen Wachsen und Einblenden,
     und der Ring springt je Sekunde statt zu gleiten (Regel „Bewegungen abschaltbar“ der Marke).
3. **Abbrechen:** Ein Klick auf die Plakette bricht ab (Exit 3, nichts abgelegt, kein Editor), ebenso Strg+C im
   Terminal. **Esc gibt es während des Countdowns nicht:** Die Wartezeit ist dafür da, im Programm darunter Menüs und
   Hover-Zustände herzustellen; eine Fläche mit Tastaturfokus schlösse genau diese Menüs. Esc bleibt im Overlay (vor
   dem Countdown). Die Plakette nimmt Klicks nur auf ihrer eigenen Fläche an, der Rahmen keine.
4. **Verschwinden vor der Aufnahme:** Die Flächen werden nicht zerstört, sondern bekommen einen ganz durchsichtigen
   Puffer; Schnapp wartet, bis der Compositor diesen Stand gezeichnet hat (Rückruf `wl_surface.frame`, höchstens
   250 ms), und danach 50 ms. Erst dann wird aufgenommen; zerstört werden die Flächen nach der Aufnahme. Ein Zerstören
   vorher könnte eine Ausblend-Animation des Compositors auslösen, die dann im Bild stünde (vgl. F-490 bei der
   Benachrichtigung).
5. **Rückfall:** Fehlt `zwlr_layer_shell_v1`, `zxdg_output_manager_v1` oder der Ausgang des Ziels, oder scheitert der
   Aufbau, zählt Schnapp wie bisher über die Benachrichtigung herunter (mit „Cancel“), aber ebenfalls erst nach der
   Wahl und vor der frischen Aufnahme. Bricht die Verbindung während des Countdowns ab, wird bis zum Ende ohne Anzeige
   weiter gewartet (Ausfall in Richtung Nichtstun, keine zweite Anzeige mitten im Lauf).
6. **Strg+N mit Verzögerung:** Weil jetzt zuerst das Overlay kommt, wartet auch eine verzögerte neue Aufnahme aus dem
   Editor, bis das minimierte Fenster ausgeblendet ist (`nachMinimieren`, ADR-0046 Nachtrag 4); nur der Weg ohne Ziel
   (Punkt 1) wartet weiter allein über den Countdown.

## Nachtrag 4 (05.12.2026, Sitzungs-Kritik zu Karte #449, F-1517 bis F-1524)
1. **Verschwinden mit eigener Frist (A-1):** `Verbirg` setzt eine eigene Schreibfrist; jedes Bild sendet mit einer
   Frist, die danach aufgehoben wird (`mitFrist`). Vorher konnte die abgelaufene Frist des letzten Bilds das
   Verschwinden scheitern lassen, und die Plakette stand im Bild.
2. **Aufgeben heißt schließen (A-2, ergänzt Punkt 5 von Nachtrag 3):** Bei jedem Fehler während des Countdowns
   (Fläche geschlossen, Schreibfehler, Lesefehler) schließt die Anzeige sofort die Verbindung, der Compositor räumt die
   Flächen ab; der Lauf wartet ohne Anzeige weiter und hält vor der Aufnahme mindestens 300 ms Abstand zum Schließen.
3. **Unsichtbar heißt auch klickdurchlässig (A-4):** Beim Verschwinden bekommen beide Flächen eine leere
   Eingaberegion, damit das Programm darunter im Moment der Aufnahme den Zeiger hat (Hover-Zustände).
4. **Ausgelassene Bilder** (kein Puffer frei) werden im nächsten Takt nachgeholt (A-5).
5. **Gesamtfrist des Aufbaus 2 s (A-6)** über alle Rundläufe; danach Rückfall auf die Benachrichtigung.
6. **Sitz ohne Zeiger (A-8):** `wl_seat.capabilities` wird gelesen, `get_pointer` nur mit Zeiger. Abbruch per Touch
   gibt es nicht (Grenze); Strg+C im Terminal bleibt, Esc gibt es bewusst nicht (Nachtrag 3 Punkt 3).
7. **Offen (Karte):** Zeigerform über der Plakette (der Client setzt keine), Lage der Plakette bei Bereichen kleiner
   als sie (sie deckt dann den ganzen Bereich, ein Klick dort bricht ab), Sichtprobe auf hellem Grund mit Pixelvergleich. Erledigt mit Nachtrag 5.

## Nachtrag 5 (05.12.2026, Karte #476, F-1519, F-1520)
1. **Zeigerform:** Bietet der Compositor `wp_cursor_shape_manager_v1` (KWin ab 6.0), legt die Anzeige am Zeiger ein
   Formgerät an und setzt beim Betreten der Plakette mit dem Serial des Betretens die Hand (`pointer`), denn ein Klick
   bricht ab. Ohne den Manager bleibt die Form des Compositors (ein eigenes Zeigerbild hieße ein Zeigerthema laden —
   der Aufwand lohnt nicht). Der Rahmen hat keine Eingaberegion, der Zeiger betritt ihn nie.
2. **Lage bei kleinen Bereichen:** Ist der Bereich in einer Richtung kleiner als die Plakette plus 16 dp Luft je
   Seite, steht sie 16 dp außerhalb des Rahmens — darunter, sonst darüber, rechts, links, jeweils an die Mitte des
   Bereichs ausgerichtet und an den Ausgang geklemmt (`Lage`, `neben`). Passt sie nirgends, bleibt sie in der Mitte.
   So verdeckt sie den Bereich nicht, und ein Klick in den Bereich bricht nicht ab.
3. **Sichtprobe auf hellem Grund:** `scripts/drehbuecher/countdown-449.sh` Lauf 5 stellt eine hellgrüne Fläche hinter
   den Bereich und vergleicht die Aufnahme mit Countdown bytegleich mit der ohne (`--output`); die schwarze Aufnahme
   ohne Fläche muss sich unterscheiden. Der Weg ohne `wp_viewporter` bleibt nur im Nachbau geprüft (der virtuelle KWin
   bietet ihn an; Grenze).
4. **Nachgeholtes Bild im reduzierten Modus** ist mit einem verspäteten Freigeben im Nachbau getestet
   (`TestReduziertHoltAusgelassenesBildNach`, Mutant CP20).

## Nachtrag 5 (06.12.2026, Karte #505; Echtprobe Andi zu #449/#476: „der Rest (außer dem Rahmeninhalt) könnte abgedunkelt bleiben“)
**Status:** Akzeptiert (Claude Opus 5.5).

1. Bei einem Bereich (nicht beim ganzen Monitor) deckt die Rahmen-Fläche den ganzen Ausgang des Ziels und zeichnet
   außerhalb des Rahmens dieselbe Abdunklung wie das Overlay (grau-950, Deckkraft 0x5D, vormultipliziert;
   `countdown.Abdunkeln`); der Bereich selbst bleibt unberührt. `Lage` liefert dafür `Rahmen` = ganzer Ausgang und
   `Linie` = Band um den Bereich.
2. Die Eingaberegion der Fläche bleibt leer: Klicks und Menüs im Programm darunter gehen weiter (Punkt 3 von
   Nachtrag 3). Vor der Aufnahme verschwindet die Fläche wie bisher (Punkt 4); Sichtprobe
   `scripts/drehbuecher/countdown-449.sh` Lauf 5: Aufnahme mit Countdown bytegleich zu der ohne.
3. **Grenze:** Abgedunkelt wird nur der Monitor des Ziels, nicht weitere Monitore.
4. Tests `TestAbdunkeln`, `TestLage` (Linie bei Skala 1 und 1,25), `TestZeigeAufbau` (Fläche und Puffer über den
   ganzen Ausgang). Dass `zeichneRahmen` `Abdunkeln` ruft, prüft nur die Sichtprobe (der nachgebaute Compositor liest
   keine Pufferinhalte).

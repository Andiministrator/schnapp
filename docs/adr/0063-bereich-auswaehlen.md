# ADR-0063: Bildbereiche auswählen (Rechteck, Ellipse, Lasso)

## Status
Akzeptiert (Andi, 03.12.2026: „ich folge deiner empfehlung, aber ‚Bereich ausschneiden‘ und/oder ‚Bereich
löschen‘/Entf wären schon schön“ — dafür Punkt 3a). Vorgeschlagen von Claude Opus 5.5, 03.12.2026, Karte #325 in Sprint 14. Wunsch Andi, 25.11.2026: ein Werkzeug, mit dem
man einen Bereich des Bilds markiert, und danach etwas damit tut. Abnahme über das Muster
`docs/adr/bilder/0063-bereich-muster.png` (Fragen am Ende, beantwortet). Nachtrag 2 (04.12.2026) nach der Kritik.
Nachtrag 4 (04.12.2026): Teil b umgesetzt. Nachtrag 7 (04.12.2026): Teil c umgesetzt.

## Kontext
Heute markiert jedes Werkzeug seinen Bereich selbst: Schwärzen, Verpixeln, Weichzeichnen (Rechteck, ADR-0022,
ADR-0058), Zuschneiden (offener Rahmen, ADR-0023 Nachtrag 23), Spotlight (Kasten mit `Aussen`, ADR-0053), Text aus dem
Bild (einmaliger Bereichsmodus `internal/canvas/textbereich.go`, ADR-0035). Wer erst markieren und dann entscheiden
will — „diesen Teil kopieren“, „hier verpixeln, nein doch schwärzen“, eine runde oder freie Form —, kann es nicht.

Zwei Grundsätze begrenzen, was ein Bereich darf: **nicht zerstörend** (Prinzip 1: das Original bleibt, alles andere
ist Angabe) und **Schwärzen ist endgültig** (Prinzip 2: geschwärzte Pixel sind auch im Original weg). Ein „Löschen“
von Pixeln wie in GIMP oder Snagit (Bereich durchsichtig oder in Hintergrundfarbe) gibt es deshalb nicht als stillen
Pixelschnitt.

## Entscheidung

1. **Werkzeug „Bereich“** (Taste **Q**, Symbol gestrichelter Rahmen, nach Auswählen in der Werkzeugleiste). Form über
   den Abschnitt „Shape“ der Leiste wie bei Lupe und Spotlight: **Rechteck** (Voreinstellung), **Ellipse**, **Lasso**
   (frei gezogen, beim Loslassen geschlossen). Umschalt: Quadrat bzw. Kreis; beim Lasso gerade Strecken (Klickpunkte)
   solange Umschalt gehalten ist.
2. **Der Bereich ist Zustand der Sitzung, kein Objekt:** nicht gespeichert, kein Rückgängig-Schritt, nicht in der
   Rettungskopie; gezeigt als „Ameisenlinie“ (schwarz-weiß gestrichelt, nicht animiert) mit Griffen bei Rechteck und
   Ellipse (Lasso: neu ziehen). Koordinaten in **Ansichtspixeln** wie der Bereichsmodus der Texterkennung; Rand der
   Leinwand und Streifen gelten wie dort. Esc, ein Klick daneben oder ein Werkzeugwechsel verwirft ihn; ein neuer Zug
   ersetzt ihn (Hinzufügen in Teil c mit Strg beim Ziehen; Umschalt bleibt Quadrat bzw. Kreis).
3. **Was man damit tut** (Leiste „Bereich“, Kontextmenü auf dem Bereich, Tasten):
   - **Kopieren** (Strg+C): das, was man sieht — Bild **mit** Beschriftungen, gerendert wie „Bild kopieren“, auf den
     Bereich beschnitten; außerhalb von Ellipse und Lasso durchsichtig. Strg+C mit Bereich kopiert nie Objekte.
   - **Schwärzen / Verpixeln / Weichzeichnen** (B, P, U wirken auf den Bereich, solange er steht, statt das Werkzeug zu wechseln): wie die Werkzeuge,
     endgültig. Rechteck sofort (Teil a); Ellipse und Lasso nur über die Pixel, deren Mitte in der Form liegt (Teil b,
     braucht eine Form an `document.Schwaerzung` und in der Rettungskopie, `rescue.Format` 3).
   - **Zuschneiden** auf den umgebenden Rahmen des Bereichs (ein Rückgängig-Schritt, wie ein übernommener Rahmen).
   - **Spotlight** aus dem Bereich (Rechteck oder Ellipse; Lasso grau): legt ein Spotlight-Objekt an (ADR-0053).
   - **Text aus dem Bereich** (Strg+Umschalt+T): erkennt nur den Bereich, ohne den Bereichsmodus.
   - **Als Ausschnitt einfügen** (Teil c; Kürzel mit Teil c, Strg+D ist Doppeln): ein neues Objekt „Ausschnitt“ = eine Lupe mit Faktor 1 ohne
     Linie und ohne Rahmen (ADR-0033), verschiebbar; das Original bleibt. So geht „Teil des Bilds woandershin legen“
     nicht zerstörend, ohne neue Objektart im Format.
   - **Entf / „Bereich löschen“** und **Strg+X / „Bereich ausschneiden“** (= Kopieren, dann Löschen), Punkt 3a.
3a. **Löschen ohne Pixelschnitt (Andi, 03.12.2026):** Löschen legt eine **Abdeckung** in Form des Bereichs an — ein
    Objekt (Rechteck/Ellipse als Kasten ohne Rand, Lasso als geschlossene Fläche ab Teil b) mit der Farbe, die am Rand
    des Bereichs am häufigsten vorkommt (bei Bildschirmfotos der Hintergrund; bei durchsichtiger Leinwand am Bildrand
    durchsichtig ausgeschlossen, dann Weiß). Jeder Export zeigt den Bereich damit gelöscht; die Arbeitsdatei behält das
    Original (Prinzip 1), die Abdeckung lässt sich wieder entfernen oder umfärben. Die Fußzeile sagt einmal: „Erased
    as a cover — the original stays in the Schnapp file. Use Redact (B) for secrets.“ Ein Schritt rückgängig.
4. **Grenzen:** Ellipse und Lasso haben je Bereich höchstens 4096 Punkte (wie Freihand, vereinfacht beim Loslassen);
   ein Bereich unter `MinObjekt` in der Ansicht verfällt. Budget: Kopieren und Schwärzen prüfen wie bisher
   (`render.Pruefe`, Flächenbudget der Schwärzungen).
5. **Agenten:** keine Änderung — `--annotate` und MCP haben schon `redact`, `pixelate`, `blur` mit Rechteck; Formen
   folgen mit Teil b, wenn sie im Dokument stehen.
6. **Umsetzung in Teilen:** (a) Werkzeug mit Rechteck und Ellipse, Ameisenlinie, Griffe, Kopieren, Zuschneiden,
   Schwärzen-Arten mit Rechteck, Text aus dem Bereich, Löschen und Ausschneiden als Abdeckung (Punkt 3a) für Rechteck
   und Ellipse; (b) Lasso (auch als Abdeckung), Schwärzen in Form (Dokument, Rettungskopie), Spotlight aus dem Bereich; (c) Ausschnitt als Lupe, Bereiche addieren.

## Konsequenzen
- Strg+C, Strg+X, Entf, B, P, U und Strg+Umschalt+T wirken auf den Bereich, solange er steht; die Fußzeile nennt es,
  das Menü Bearbeiten zeigt „Bereich kopieren/ausschneiden/löschen“ (umgesetzt in Nachtrag 1 als „Copy area“, „Cut area“, „Delete area“ und „Copy text from area“, deutsch über die PO-Datei).
- Schwärzen in Form ändert die Rettungskopie (Format 3) und braucht eigene Mutanten am [S]-Pfad.
- Q ist vergeben.

## Fragen an Andi (beantwortet 03.12.2026: „ich folge deiner empfehlung, aber …“)
1. Taste Q: ja. 2. Kopieren mit Beschriftungen: ja. 3. Entf: löscht als Abdeckung, dazu Ausschneiden (Punkt 3a).
4. Teil c: ja.

## Nachtrag 1 (04.12.2026, Teil a umgesetzt): Festlegungen bei der Umsetzung

Teil a (Karte #325) steht in `internal/canvas/bereich.go` (Sitzung) und `internal/ui/bereich.go` (Leinwand, Leiste,
Kontextmenü, Zwischenablage). Was die Entscheidung offen ließ:

1. **Bedienung des Bereichs:** Ziehen im stehenden Bereich verschiebt ihn, auf das gezeigte Bild begrenzt; acht
   Punktgriffe an Ecken und Kantenmitten des umgebenden Rahmens (auch bei der Ellipse), greifbar innerhalb `Toleranz`
   (6 Fensterpixel), über die Gegenkante gezogen klappt er um. Ein Klick ohne Ziehen in den Bereich lässt ihn stehen,
   ein Klick daneben im Bild oder neben das Bild verwirft ihn. Esc im Zug stellt den Bereich von vorher her. Ein
   Rechtsklick wählt mit dem Werkzeug Bereich keine Objekte (`ohneGriffe` wie Zuschneiden und Stauchen).
2. **Form:** Die Knöpfe „Shape“ setzen die Form neuer Bereiche und die des stehenden (sein Rahmen bleibt). Die Form ist
   Zustand der Sitzung, nicht in `tools.ini`; jedes Fenster beginnt mit dem Rechteck.
3. **Ende des Bereichs:** Werkzeugwechsel, Esc und jede Änderung der Ansicht (`ansichtGeaendert`: Zuschneiden,
   Stauchen, Rand, deren Rückgängig) verwerfen ihn, weil er in Ansichtskoordinaten steht. Schwärzen, Kopieren,
   Ausschneiden und Löschen lassen ihn stehen („hier verpixeln, nein doch schwärzen“ geht über Rückgängig und B).
4. **Ellipse in Teil a:** Schwärzen, Verpixeln, Weichzeichnen sind bei der Ellipse grau mit Erklärung; B, P, U sagen
   in der Fußzeile, warum nichts geschieht. Kein Ersatz durch den umgebenden Rahmen: mehr zu schwärzen als gewählt
   überraschte, weniger wäre ein Leck. Teil b bringt die Form an `document.Schwaerzung`.
5. **Kopieren:** `render.Ansicht` (Beschriftungen und Schwärzungen, ohne Bildeffekte und Ausgabeskala) eines Abzugs in
   einer Goroutine, beschnitten auf die Ansichtspixel des Bereichs (nach außen gerundet); bei der Ellipse werden Pixel,
   deren Mitte außerhalb liegt, durchsichtig (ohne Kantenglättung). PNG ohne Metadaten über den Halter wie „Bild
   kopieren“ (`wlclip.ArtBild`). Ein Bereich im Rand der Leinwand kopiert deren Farbe.
6. **Text aus dem Bereich:** erkennt den umgebenden Rahmen, auch bei der Ellipse (`ocrStarten` mit den Pixeln des
   Bereichs).
7. **Abdeckung (Punkt 3a):** Rechteck nach außen auf ganze Ansichtspixel (deckt jedes angeschnittene Pixel ohne
   geglättete Kante), Ellipse auf ihrem Rahmen; beides ins Original umgerechnet (`ZuOriginal`, über einer Naht reicht
   sie in den Streifen). Ohne Rand (Strich 0, durchsichtig), Ebenenname „Erased area“ (übersetzt), nicht ausgewählt.
   Farbe (`canvas.RandFarbe`): im Ansichtsbild **ohne Objekte** die häufigste Farbe der Pixel, die die Umrisslinie innen
   berühren (Rechteck: der Pixelring; Ellipse: Punkte auf der Ellipse ein halbes Pixel innen); ganz durchsichtige
   zählen nicht, keine übrig → Weiß; Gleichstand → kleinerer RGB-Wert; die Abdeckung ist immer deckend. Die Meldung
   steht nach jedem Löschen, nicht nur dem ersten (ein Hinweis auf Geheimes darf nicht verschwinden).
8. **Ausschneiden:** wie bei Objekten (F-989) erst nach gelungenem Kopieren und nur, wenn sich der Stand seit dem
   Auslösen nicht geändert hat; abgedeckt wird der Bereich vom Auslösen, auch wenn er inzwischen verschoben oder
   verworfen ist. Sonst sagt die Fußzeile, dass nicht gelöscht wurde.
9. **Menüs und Kürzel:** Das Menü Bearbeiten heißt mit Bereich „Copy area“, „Cut area“, „Delete area“, „Copy text from
   area“. „Crop to area“, „Redact“, „Pixelate“, „Blur“ stehen in der Leiste und im Kontextmenü, ohne eigenes Kürzel
   (B, P, U wirken über die Werkzeugtasten). Rechtsklick in den Bereich öffnet sein Menü am Punkt, Umschalt+F10 an
   seiner Mitte; daneben das Menü des Bilds.
10. **Leiste „Area“:** Kopf „Tool: Area“, Zeile „Shape“ (Rechteck, Ellipse), darunter acht Knöpfe in zwei Spalten
    (grau ohne Bereich bzw. mit Grund, Hinweis in der Fußzeile), ein Nebentext.
11. **Werkzeugleiste und Übersicht:** Knopf nach Auswählen (Symbol `icons.Bereich`), Taste Q. Die Übersicht F1 führt
    Auswählen und Bereich auf einer Zeile („Select / area — V / Q“), sonst rollte sie im Startfenster (F-705). Drehbücher
    mit festen Koordinaten der Werkzeugleiste sind nachgezogen.
12. Mutanten `scripts/mutanten/bereich.json` (BR, BW, BU), Sichtprobe `scripts/drehbuecher/bereich-325.txt`.

## Nachtrag 2 (04.12.2026): Nach der Kritik (F-1406 bis F-1410)

1. **Keine Wiederholung derselben Handlung (F-1406):** Weil der Bereich nach Löschen und Schwärzen stehen bleibt
   (Nachtrag 1 Punkt 3), legte jede Tastenwiederholung von Entf, Rücktaste oder Strg+X eine weitere deckungsgleiche
   Abdeckung an und jede von B/P/U einen weiteren Schwärz-Schritt (U zeichnete immer weicher, der Verlauf lief über
   seine 512 MiB voll). Die Sitzung merkt sich die letzte Handlung, die das Dokument am stehenden Bereich änderte —
   Art (Abdecken bzw. Schwärzen in einer der drei Arten), Bereich und Stand danach (`bereichZustand.getan`). Dieselbe
   Handlung am selben Bereich bei diesem Stand lehnt sie mit `BereichSchonGetan` ab; die Fußzeile sagt „Already done
   to this area. Move or resize the area, or undo, to do it again.“, Leiste und Menüs zeigen den Eintrag grau mit
   dieser Erklärung. Strg+X auf einem schon abgedeckten Bereich kopiert dann auch nicht (die Vorabprüfung sagt
   es). Eine andere Art („hier verpixeln, nein doch schwärzen“), ein verschobener oder geänderter Bereich, Rückgängig
   und jede andere Änderung geben die Handlung wieder frei; den Bereich nach dem Löschen zu verwerfen, hätte dagegen
   Nachtrag 1 Punkt 3 aufgehoben. Gios Tastenwiederholung selbst zu unterdrücken genügte nicht: Auch zwei einzelne
   Drücke stapelten, und `key.Event` unterscheidet die Wiederholung nicht.
2. **Bildmenü neben dem Bereich (F-1408):** Solange ein Bereich steht, wirken Strg+C und Strg+Umschalt+T auf ihn —
   überall, wo sie stehen. Das Kontextmenü des Bilds neben dem Bereich und an der Zeile „Bild“ der Ebenenliste
   benennt die Einträge deshalb wie das Menü Bearbeiten („Copy area“, „Copy text from area“, über `bereichOder`),
   statt eine Ausnahme einzuführen, nach der dieselbe Aktion je nach Menü aufs Bild wirkte. Das ganze Bild kopiert
   weiter „Copy image“ (Strg+Umschalt+C, Menü Datei).
3. **Sperre (F-1409):** Während Speichern, Laden oder eines Zugs am Dokument liefern die Handlungen den Grund
   `BereichGesperrt` statt `BereichFehlt`; Strg+X, Entf und B/P/U sagen in der Fußzeile „Finish the current action
   first.“ (B/P/U wechseln dann weiter nicht das Werkzeug). `BereichFehlt` bleibt für „kein Bereich“ und sagt
   nichts. Haltend ist nur noch die Meldung der Objektgrenze.
4. **Tests (F-1407):** Für die zwölf überlebenden Handmutanten der Kritik je ein Test (`internal/canvas/bereich_grenzen_test.go`,
   `internal/ui/bereich_grenzen_test.go`: pixelgenaues Schwärzen an allen vier Kanten auch im Zuschnitt, Sperre, Rand
   der Leinwand, alle acht Griffe, Form im Zug, Objektgrenze, Bildänderung und neues Leinwandbild, Kopie mit
   Bildeffekten und Skala, Vorabprüfung beim Ausschneiden); Mutanten BR25–BR33 und BU21–BU23, zu den Punkten 1 bis 3
   BR34–BR41 und BU24–BU27.
5. **Zählung (F-1410):** Die Werkzeugleiste hat siebzehn Knöpfe (die Sprechblase hat seit #320 keinen eigenen).

## Nachtrag 3 (04.12.2026): Offene Befunde aus der Nacharbeit (F-1404, F-1411, F-1412)

1. **Ersatz-Schwärzung (F-1411):** Ist der Bereich zu schmal zum Verpixeln oder Weichzeichnen, wird geschwärzt
   (Nachtrag 1). Gemerkt wird seitdem die ausgeführte Handlung „Schwärzen“ und dazu die gewollte Art
   (`bereichGetan.auch`): Ein folgendes B und eine Wiederholung von P bzw. U am selben Bereich und Stand legen keinen
   weiteren Schritt an. Nach einem echten Verpixeln bleibt Schwärzen frei (eine andere Handlung).
2. **Kopie und Budget (F-1404):** Bereich kopieren und ausschneiden prüfen vor dem Rendern das Rechenbudget wie Export
   und Drucken (`editor.kopierBudgetPasst` über `pruefeBudget`); darüber sagt die Fußzeile „Could not copy: the image
   has too many or too large annotations. Remove some first.“, mit `--ignore-limit` geöffnet wird trotzdem kopiert.
   Dasselbe gilt seitdem für „Copy image“ (Strg+C ohne Auswahl, Strg+Umschalt+C), das bisher ebenfalls ohne Prüfung
   renderte. Ausschneiden schneidet über dem Budget nichts.
3. **Naht (F-1412):** Schwärzen am Bereich über einer Stauch-Naht schwärzt im Original auch den verborgenen Streifen
   zwischen den sichtbaren Teilen (wie das Werkzeug Schwärzen, ADR-0059 Nachtrag 2 Punkt 1); ein Pixeltest hält es
   für Spalten- und Zeilenstreifen fest (`TestBereichSchwaerzenUeberNaht`).
4. **Mutanten:** BR42–BR44, BU28–BU30; BR39–BR41 auf das neue Muster von `bereichSchonGetan` nachgezogen.
5. **Nach dem Verify (F-1413, F-1414):** Die Sitzung merkt nicht nur die letzte Handlung am Bereich, sondern bis zu 32
   (`bereichZustand.getan` als Liste, `bereichGetanGrenze`), jede mit dem Stand danach. Nimmt Rückgängig eine andere
   Handlung zurück, gilt die frühere am selben Bereich und Stand wieder als getan (Entf, B, Strg+Z, Entf stapelt keine
   zweite Abdeckung). Tests halten fest, dass jeder Eintrag der Schwärz-Arten seine eigene Art fragt und Ablehnungen
   bei Entf und Strg+X nur an der Objektgrenze halten; Mutanten BR45, BR46, BU31–BU34, BR39–BR41 erneut nachgezogen.

## Nachtrag 4 (04.12.2026, Teil b umgesetzt): Lasso, Schwärzen in Form, Spotlight aus dem Bereich

Teil b (Karte #325) steht in `internal/canvas/bereich.go`, `internal/ui/bereich.go`, `internal/document/vieleck.go`
(Vielecke), `internal/document/dokument.go`/`weich.go` (Schwärzen mit Maske), `internal/rescue/rescue.go` (Fassung 3)
und `internal/fileformat/flaeche.go` (Format 12). Was die Entscheidung offen ließ:

1. **Lasso** (`canvas.BereichLasso`, dritte Form der Leiste mit eigenem Symbol `icons.Lasso`): frei gezogen, ein
   neuer Punkt ab 2 Fensterpixeln wie die Freihand (`freiAbstand`), der Zeiger gehört immer dazu; beim Loslassen
   geschlossen und mit 0,5 Fensterpixeln vereinfacht (`document.Vereinfacht`), höchstens 4096 Punkte
   (`document.Ausgeduennt`; im Zug verdichtet `rohVerdichtet` wie bei der Freihand). Unter drei Punkten oder unter
   `MinObjekt` in einer Richtung verfällt es. **Umschalt** zieht eine gerade Strecke vom letzten festen Punkt zum Zeiger;
   wird Umschalt losgelassen, ist das Ende der Strecke eine Ecke („Klickpunkte“ sind also die Lagen beim Loslassen von
   Umschalt, ohne eigenen Klickmodus: der Bereich bleibt ein Zug). Keine Griffe; Ziehen im Inneren verschiebt den
   Linienzug, im Bild begrenzt. Innen heißt Windungszahl ungleich 0 (wie die Füllungen von Renderer und Gio): eine Acht
   ist in beiden Schlingen innen. Ameisenlinie entlang des Linienzugs.
2. **Formwechsel am stehenden Bereich:** Zum Lasso wird der Umriss der alten Form der Linienzug (Rechteck: vier Ecken,
   Ellipse: `document.EllipsenUmriss`); vom Lasso zu Rechteck oder Ellipse bleibt der umgebende Rahmen.
3. **Schwärzen in Form — die Form steht im Original** (`document.Schwaerzung.Form *[]Punkt`, ein Vieleck in
   Originalpixeln auf Hundertsteln, Windungszahl). Nicht in Ansichtspixeln: Die Ansicht ändert sich nach dem Schwärzen
   (Zuschnitt, Stauchen, deren Rückgängig), und die Rettungskopie wendet die Schwärzungen nach den Angaben an, die beim
   Wiederherstellen gelten — eine Form in Ansichtspixeln träfe dann andere Pixel. Umgerechnet wird beim Schwärzen
   (`Dokument.VieleckZuOriginal`): Die Abbildung ist je Achse eine stückweise Verschiebung; an jeder Naht, die eine
   Kante kreuzt oder an der eine Ecke liegt, stehen zwei Punkte, die Lage vor und die nach dem verborgenen Streifen. So
   ist jedes sichtbare Stück der Form im Original genau das gezeigte, und der verborgene Streifen zwischen zwei
   sichtbaren Teilen gehört dazu (wie beim Rechteck, Nachtrag 3 Punkt 3). Die **Ellipse** wird als umschriebenes
   Vieleck geschwärzt (`document.EllipsenVieleck`: n-Eck um den Kreis, affin abgebildet, höchstens 0,05 px plus
   0,01 px Rundung über der Ellipse): nie weniger als jedes Pixel, dessen Mitte in der Ellipse liegt. Höchstens
   `document.MaxFormPunkte` (65 536) Punkte; mehr (sehr viele Nähte unter einem Zickzack) ist grau mit
   „The area is too complex here. Draw it with fewer turns.“ (`BereichZuKomplex`).
4. **[S] Was hinein- und hinauswirkt:** Überschrieben werden nur Pixel, deren Mitte in der Form liegt
   (`maske`, über die Zeilen des Vielecks `document.VieleckZeilen`); außerhalb bleibt jedes Byte. Das Mittel des
   Mosaiks und der Blöcke nimmt nur Pixel der Form (und davon die sichtbaren, F-1212); Weichzeichnen ist eine
   **normierte Faltung**: gefaltet werden die Pixel der Form (außen 0) und ihr Gewicht, jedes Pixel der Form bekommt
   Summe durch Gewicht — eine einfarbige Form bleibt einfarbig, nichts von außen wirkt hinein, nichts von innen läuft
   hinaus. Rundet das Gewicht eines Pixels auf 0 (winzige Insel bei großem σ), bekommt es das Mittel der Form im Stück,
   nie seinen alten Wert. Die Mindestgröße fürs Verpixeln und Weichzeichnen misst wie bisher am umgebenden Rahmen;
   eine dünne Stelle eines Lassos wird dort nur entlang weichgezeichnet (Weichzeichnen ist ohnehin keine sichere
   Unkenntlichmachung, ADR-0058), das Mosaik trägt keinen Bezug zum Inhalt.
5. **Rettungskopie Fassung 3** (`rescue.Format`): Feld `form` je Schwärzung (x, y, … in Hundertsteln); nur eine
   Kopie mit Form wird als 3 geschrieben, mit Weichzeichnen ohne Form 2 (`FormatOhneForm`), sonst 1. Ältere Fassungen
   von Schnapp lehnen eine Kopie der Fassung 3 ab (`ErrNeuer`), statt die Form zu übergehen und das ganze Rechteck zu
   schwärzen. Eine Form in einer Kopie unter Fassung 3, eine ungerade Zahl von Werten oder eine Form ohne Pixel im Bild
   lehnt `Anwenden` ab, ohne etwas anzuwenden.
6. **Abdeckung des Lassos (Punkt 3a):** eine `document.Freihand` mit `Flaeche` — der Linienzug als geschlossene
   Fläche, gefüllt in der Farbe des Strichs (Windungszahl), ohne Strich und ohne Rand. Kein neuer Objekttyp: Treffer,
   Verschieben, Drehen über die Punkte, Ebenen, Schatten und das Umfärben über das Farbfeld der Freihand gelten
   unverändert; neu sind nur das Füllen in Renderer und Editor (je sichtbarem Stück wie die Ellipse) und ein Treffer im
   Inneren. Ein Kasten mit Vieleck hätte jede Stelle berührt, die die Form eines Kastens kennt (Strichart, Spotlight,
   Ellipse, Drehung). Im Format `s:flaeche="true"` an freihand (docs/format.md §8.9), **FormatVersion 12**; darunter
   ist die Angabe unbekannter Inhalt (ein offener Strich). Mehr als 4096 Punkte im Original (Nähte) bzw. über der
   Gesamtgrenze der Freihand-Punkte: `BereichZuKomplex`.
7. **Spotlight aus dem Bereich** (`Sitzung.BereichSpotlight`, Handlung `aktBereichSpotlight`): Rechteck oder Ellipse
   werden ein Spotlight (Kasten mit `Aussen`) mit Füllung und Rand aus dem Stil des Werkzeugs Spotlight, Rechteck
   ohne Rundung; ein Schritt, der Bereich bleibt stehen, eine Wiederholung am selben Bereich und Stand ist gesperrt wie
   die übrigen Handlungen (Nachtrag 2). Beim Lasso grau mit „A spotlight needs a rectangle or ellipse area.“
   (`BereichKeinLasso`). Leiste (neunter Knopf „Spotlight“), Kontextmenü auf dem Bereich und Menü Bearbeiten nach
   „Delete“ („Spotlight from area“; ohne Bereich grau ohne Erklärung, die Tastatur überspringt ihn). Kein Kürzel: S ist
   der Stempel, L das Werkzeug Spotlight.
8. **Kopieren** (Punkt 3): außerhalb von Ellipse und Lasso durchsichtig; die Maske des Lassos über die Zeilen des
   Vielecks (`Bereich.PixelMaske`), nicht je Pixel.
9. **Agenten** (Punkt 5): `--annotate` und MCP bleiben beim Rechteck; die Form an `document.Schwaerzung` stünde
   bereit, ein Schlüssel dafür ist nicht Teil von Teil b.
10. **Übersicht F1:** keine neue Taste, keine neue Zeile.
11. Mutanten `scripts/mutanten/bereich.json` (BR47–BR78, BU35–BU42) und `scripts/mutanten/bereich-form.json` (FS1–FS29,
    [S]-Pfad), Sichtprobe `scripts/drehbuecher/bereich-b-325.txt`.

## Nachtrag 5 (04.12.2026): Nach der Kritik an Teil b (F-1418 bis F-1420)

1. **Form an der Naht (F-1418, Kritik B-1):** Lag die rechte oder untere Kante einer Ellipse oder eines Lassos genau
   auf einer Naht, schwärzte Schnapp den verborgenen Streifen dahinter mit (Lasso über eine Kante auf der Naht,
   Ellipse über den Überstand des umschriebenen Vielecks). `nahtEinfuegen` entscheidet bei einer Kante, die auf der
   Naht entlangläuft, nach dem anderen Nachbarn; das umschriebene Vieleck der Ellipse wird auf ihren Rahmen
   beschnitten, nach außen auf Hundertstel gerundet (Schwaerzen rundet die Form auf Hundertstel; ohne die Rundung
   fiele eine Pixelmitte knapp hinter der Kante heraus). Reicht die Form über die Naht, gehört der Streifen weiter
   dazu (F-1412).
2. **Tests (F-1419, Kritik B-2):** Halbe Lagen und überlappende Schlingen (`TestVieleckHalbeLagen`), Rückfall des
   Mittels bei Formen ganz im Streifen, Ersatzmittel des Weichzeichnens, Zufallsprobe über Nähte, Zuschnitt und Rand
   (`TestZufallFormDeckt`, 400 Fälle). Mutanten FS30–FS34. Der Ersatzzweig des Weichzeichnens ist im Test nicht
   erreichbar (auch ein einzelnes Pixel bei σ = 64 behält Gewicht); er bleibt als Absicherung, sein Mutant (Kritik
   M5) gilt als gleichwertig.
3. **Fremde Kapazität (F-1420, Kritik B-3):** `zeichneBereich` hängt den Schlusspunkt an eine Kopie ohne freie
   Kapazität an (`slices.Clip`).

## Nachtrag 6 (04.12.2026): Nach dem Verify der Nacharbeit zu Teil b (F-1429 bis F-1431)

1. **Läufe von Punkten auf der Naht (F-1429, Verify V-1):** Liegen mehrere Ecken in Folge auf derselben Naht (Lasso,
   Ellipse nach dem Beschnitt, Nähte auf beiden Achsen), entscheidet `nahtEinfuegen` für jeden Punkt nach den ersten
   Punkten davor bzw. danach, die nicht auf der Naht liegen; vorher landete ein Punkt mit beiden Nachbarn auf der Naht
   hinter dem Streifen und nahm ihn mit. Tests `bereich_form_naht_lauf_test.go` (aus dem Verify), Mutant FS35.
2. **Ellipse auf halben Koordinaten (F-1430, Verify V-2, [S]):** Liegt eine Kante des Rahmens nicht auf einer ganzen
   Zahl (Zoom 2: x,5), wird der Beschnitt 0,01 hinausgeschoben, damit eine Pixelmitte genau auf der Kante wie in
   `PixelDrin` zur Ellipse zählt. Kanten auf ganzen Zahlen (mögliche Nähte) bleiben genau. Mutant FS36.
3. **Kommentar (F-1431):** Der Test des Ersatzmittels sagt richtig, dass er den Ersatzzweig nicht erreicht.

## Nachtrag 7 (04.12.2026, Teil c umgesetzt): Bereiche addieren, Ausschnitt, F-1415, F-1416

Teil c (Karte #325) steht in `internal/canvas/bereich.go`, `internal/canvas/bereich_teile.go` (Vereinigung),
`internal/canvas/bereich_ausschnitt.go` (Ausschnitt) und `internal/ui/bereich.go`. Was die Entscheidung offen ließ:

1. **Modell:** Ein Bereich aus mehreren Teilen ist eine Liste einfacher Bereiche (`Bereich.Teile` ab zwei, jeder mit
   eigener Form: Rechteck, Ellipse, Lasso gemischt); `Rahmen` ist die Hülle aller Teile. Gemeint ist die
   **Vereinigung**; abziehen gibt es nicht. Höchstens 64 Teile (`BereichTeileGrenze`), darüber fügt Strg nichts hinzu.
2. **Bedienung:** Strg beim Druck (Zeigerereignis mit `ModShortcut`, `Sitzung.Strg`) zieht einen weiteren Teil auf —
   überall im Bild, auch im Bereich und an einem Griff (Strg heißt „hinzufügen“, nicht „verschieben“). Umschalt bleibt
   Quadrat/Kreis bzw. gerade Strecken. Ein Strg-Klick ohne Ziehen und ein Strg-Druck neben das Bild lassen den Bereich
   stehen; ein zu kleiner neuer Teil verfällt allein (gemessen wird der Teil, nicht die Vereinigung); Esc im Zug stellt
   den Bereich davor her. Strg ist auf der Leinwand sonst nur am Rad belegt (Zoom, ein anderes Ereignis). Mit Strg zeigt
   der Zeiger über dem Bereich das Fadenkreuz statt „Verschieben“.
3. **Formen mischen:** Ein Klick auf eine Form formt einen stehenden einfachen Bereich weiter um (Nachtrag 1 Punkt 2);
   **Strg+Klick** setzt nur die Form des nächsten Teils (`SetzeBereichFormNeu`; der Hinweis am Knopf sagt es, solange
   ein Bereich steht). Ein mehrteiliger Bereich behält beim Formwechsel seine Teile.
4. **Mehrteilig:** keine Griffe (nur Verschieben, alle Teile zusammen, an der Hülle im Bild begrenzt); Ameisenlinie je
   Teil, auch wo Teile sich überlappen (eine Umrisslinie der Vereinigung bräuchte eine Konturverfolgung ohne Nutzen für
   die Handlungen); die Fußzeile nennt die Zahl der Teile.
5. **Handlungen am mehrteiligen Bereich:** Kopieren über die Maske der Vereinigung (je Teil die Maske des einfachen
   Bereichs, Rechteck-Teile mit jedem angeschnittenen Pixel), außen durchsichtig. Zuschneiden auf den umgebenden Rahmen.
   Text aus dem Bereich am umgebenden Rahmen. Abdecken je Teil (Kasten, Ellipse, Fläche) in **einer** Farbe (gezählt am
   Rand aller Teile), als **Gruppe** in einem Schritt; auch ein Teil ganz im Rand der Leinwand bekommt seine Abdeckung (wie der
   einfache Bereich dort; Punkt 17). Spotlight und
   Ausschnitt **grau** mit „This needs a single area; this one has several parts.“ (`BereichMehrteilig`): Mehrere
   Spotlights verdunkelten einander die hellen Teile, mehrere Ausschnitte wären mehrere Objekte ohne gemeinsamen Ort.
   „Dieselbe Handlung einmal“ vergleicht den ganzen Bereich samt Teilen (`Bereich.Gleich`).
6. **[S] Schwärzen der Vereinigung — ein Vieleck aus Rechtecken im Original** (`VereinigungImOriginal`): Die Maske der
   Vereinigung in Ansichtspixeln (dieselbe wie beim Kopieren) wird zeilenweise in Läufe zerlegt, jeder Lauf ins Original
   umgerechnet (Anfang und Ende als Pixel, ein Lauf über eine Naht nimmt den verborgenen Streifen dazwischen mit, einer,
   der an der Naht endet, nicht); zwischen zwei Ansichtszeilen über einer waagrechten Naht gehören die Spalten des
   Streifens dazu, die beide Zeilen bedecken. Gleiche Läufe anschließender Zeilen werden ein Rechteck. Die Rechtecke
   (ganze Zahlen, nie überlappend, alle gleich umlaufen) werden zu **einem** Vieleck verbunden, die Verbindungen hin und
   auf demselben Weg zurück, so heben sie sich in der Windungszahl auf. Ein einziges Vieleck aus den Teilformen ginge
   nicht: Zwei verschieden umlaufene Lassos (oder die zwei Schlingen einer Acht) höben einander in der Windungszahl auf,
   eine Überlappung bliebe ungeschwärzt. So ist die Schwärzung eine gewöhnliche `document.Schwaerzung` mit Form (kein
   neues Format, keine neue Fassung der Rettungskopie, ein Schritt), und jedes Pixel der Maske ist im Original genau
   getroffen; das Mosaik nimmt sein Mittel aus der ganzen Vereinigung, Weichzeichnen faltet über sie (normiert,
   Nachtrag 4). Die Zahl der Punkte (etwa sechs je Rechteck) steht unter `MaxFormPunkte`, sonst grau
   (`BereichZuKomplex`). Das Ergebnis ist nie nil (nil hieße „das ganze Rechteck“). Gemerkt je Bereich und Ansicht
   (Leiste und Menüs fragen in jedem Bild).
7. **Ausschnitt** (Punkt 3; `BereichAusschnitt`): eine Lupe mit **Strich 0** — der Renderer, der Editor und der
   SVG-Export zeichnen Linie und Rahmen schon heute nur mit Breite > 0, also kein neues Attribut und kein Formatwechsel.
   Quelle sind die ganzen Ansichtspixel unter dem Bereich (nach außen gerundet wie das Kopieren), ins Original
   umgerechnet (über einer Naht breiter, die Lupe zeigt die Ansicht); das Ziel ist in der Ansicht gleich groß (Faktor 1)
   und liegt nach `ZielPlatz` neben der Quelle, auf ganzen Ansichtspixeln. Rechteck → `LupeRechteck`, Ellipse →
   `LupeEllipse` (über dem nach außen gerundeten Rahmen); **Lasso grau** („An excerpt needs a rectangle or ellipse
   area.“, `BereichAusschnittLasso`): Eine Lupe hat keine freie Form, und ein umgebendes Rechteck zeigte mehr als
   gewählt. Ebenenname „Excerpt“ (übersetzt „Ausschnitt“). Ein Schritt; danach ist das Werkzeug Auswählen und der
   Ausschnitt gewählt (sofort verschiebbar), der Bereich endet mit dem Werkzeugwechsel (eine Wiederholung ist damit
   ausgeschlossen). Ändert man Strichbreite oder Vergrößerung, wird er eine gewöhnliche Lupe.
8. **[S] Ausschnitt und Schwärzungen:** Der Ausschnitt zeigt wie jede Lupe die Pixel des Originals samt aller
   Schwärzungen, nur soweit die Ansicht sie zeigt (`LupenQuelle`): Geschwärztes bleibt geschwärzt, verborgene Streifen
   fallen heraus, der Spalt einer Naht ist durchsichtig (Test `TestBereichAusschnittZeigtGeschwaerztes`). Beschriftungen
   und **Abdeckungen** (Punkt 3a) liegen nicht im Ausschnitt: Ein Ausschnitt über einer Abdeckung zeigt das Bild darunter
   — die Abdeckung ist ausdrücklich kein Schutz für Geheimes (Fußzeile beim Löschen); dafür ist Schwärzen da.
9. **Kürzel:** **Strg+D** wirkt mit stehendem Bereich auf ihn (Ausschnitt) statt Doppeln, wie Strg+C und Strg+X
   (`aktDoppeln` in `bereichWirkung`); mit dem Werkzeug Bereich ist ohnehin kein Objekt gewählt. Der Eintrag heißt in
   der Leiste (zehnter Knopf „Excerpt“), im Kontextmenü, im Menü Bearbeiten (nach „Spotlight from area“) und am Platz
   von „Duplicate“ im Menü Ebene „Excerpt from area“ mit Strg+D. Die Übersicht F1 übergeht den Eintrag im Menü
   Bearbeiten (`menueEintrag.nichtInHilfe`; Strg+D steht dort schon als „Duplicate / delete“), sie passt weiter ins
   Startfenster.
10. **F-1415 (Mindestgröße an der Form):** Für Ellipse, Lasso und mehrteilige Bereiche misst die Mindestgröße fürs
    Verpixeln und Weichzeichnen an der Form statt am Rahmen: Passt in die Pixel der Form (im Bildanteil der Ansicht)
    kein Quadrat von `MinBlock` (8) Pixeln, wird geschwärzt und die Fußzeile sagt es wie bisher; beim Verpixeln gilt der
    große Block (12) nur, wenn ein Quadrat seiner Größe passt (`formStaerke`, `quadratStaerke`). Ein dünner Ausläufer
    einer sonst dicken Form wird weiter verpixelt bzw. nur entlang weichgezeichnet (Nachtrag 4 Punkt 4): Das Mosaik
    trägt keinen Bezug zum Inhalt, Weichzeichnen gilt ohnehin nicht als sicher (ADR-0058).
11. **F-1416:** An einer gewählten Freihand-Fläche (Abdeckung eines Lassos) zeigt die rechte Leiste weder Strichstärke
    noch Strichart noch „More options“ (`istFlaeche`); Farbe und Schatten bleiben. Bei mehreren gewählten zählt nur ein
    Träger mit Strich.
12. **Lasso auf Hundertsteln:** Die Punkte eines Lassos werden beim Loslassen und nach dem Verschieben auf Hundertstel
    gerundet. Schwaerzen rundet die Form im Original auf Hundertstel; ohne Rundung in der Ansicht fiel eine Pixelmitte,
    die weniger als 0,005 px innerhalb einer Kante liegt, beim Schwärzen heraus, obwohl Kopie und Ameisenlinie sie zur
    Form zählen (gefunden von der Zufallsprobe dieses Teils). An Nähten eingefügte Punkte rundet Schwaerzen weiter
    (F-1450, Punkt 14).
13. Mutanten `scripts/mutanten/bereich.json` (BR79–BR112, BU43–BU50; BR10, BR12, BR16, BR17, BU7, BR31, BR33,
    BR48–BR51, BR54, BR55, BR59–BR61, BU38 auf den neuen Code nachgezogen) und `scripts/mutanten/bereich-form.json`
    (FS37–FS44, [S]-Pfad), Sichtprobe `scripts/drehbuecher/bereich-c-325.txt`.
14. **Nach dem Rebase auf F-1417 (ADR-0030 Nachtrag 17):** Vereinigung und Mindestgröße an der Form laufen über
    `canvas.SchwaerzForm`, die eine Rechnung von Editor und `--annotate`: `formImOriginal(d, b)` liefert für einen
    mehrteiligen Bereich `VereinigungImOriginal` (die Sitzung merkt sie sich weiter für Leiste und Menüs),
    `formStaerke(d, …)` prüft die Mindestgröße für Ellipse, Lasso und mehrteilige Bereiche (`--annotate` hat
    Ellipse und Vieleck und bekommt F-1415 damit auch). Die Rundung auf Hundertstel vor der Prüfung (F-1440) ist für die
    Vereinigung ohne Wirkung: Sie besteht aus ganzen Zahlen und trifft genau die Pixel der Maske. **F-1450** (einfaches
    Lasso über Nähten, an der Naht eingefügte Punkte gerundet) ist durch die Zusage von Nachtrag 17 Punkt 5 gedeckt:
    Geschwärzt wird genau jedes Pixel, dessen Mitte im gespeicherten, gerundeten Vieleck liegt — auch im verborgenen
    Streifen. Gegenüber Ameisenlinie und Kopie weicht das nur an Pixelmitten ab, die höchstens 0,01 px vom Umriss
    liegen (`TestLassoUeberNahtGerundeteZusage`, 300 Zufallsfälle über Nähten beider Achsen: das Original geändert
    genau im gerundeten Vieleck; in der Ansicht 47 Abweichungen, alle näher als 0,01 px am Umriss). Den exakten Weg der
    Vereinigung auch für das einfache Lasso zu nehmen, hätte die Zusage für `--annotate` an Nähten anders gemacht als
    ohne Naht; das bleibt so.
15. **F-1451, F-1452:** An einer gewählten Freihand-Fläche zeigt die Leiste keine Schnellstile (`SchnellArt` ohne
    Art; auch „Save style as quick style“ ist dort grau; `stilObjekt` liefert sie nicht, ein Stand der Art Freihand
    kommt dann aus dem Werkzeug, `Sitzung.stand` aus #439 passt dazu). Ein Ausschnitt (Lupe mit Strich 0, `istAusschnitt`) heißt im
    Kopf der Leiste „Selection: Excerpt“ (`SeitenInhalt.Ausschnitt`); mit einer Strichbreite ist er wieder eine Lupe.
16. **F-1448 (Mutant FS32):** Seit Nachtrag 6 (F-1429) wählt `nahtEinfuegen` für `nach` und `sonst` die ersten
    Punkte, die nicht auf der Naht liegen. `nach == v` bleibt nur, wenn alle Punkte auf der Naht liegen — dann ist auch
    `sonst == v`, der Zweig `case sonst < v` ist unerreichbar und FS32 gleichwertig; gestrichen. Mutanten nach dem
    Rebase: BR104 und FS43 nachgezogen, neu BR113–BR115, BU51, FS45.
17. **Nach der Kritik an Teil c (Fable 5.2, F-1459 bis F-1463):**
    - **Leer vor der Mindestgröße (F-1459):** `SchwaerzForm` prüft zuerst, ob die gerundete Form eine Pixelmitte trägt
      (als Schwärzen ohne Mindestgröße), dann erst die Mindestgröße an der Form (`formStaerke`, kostet die Hüllfläche).
      Scheitert die Prüfung danach nur noch an `MinBlock` der gerundeten Hülle, wird geschwärzt (Ersatz, F-1454).
      `--annotate` zählt `FormStaerkeAufwand` (Bildanteil der Hülle, ein Achtel je Pixel) mit dem Aufwand der
      Zeilenfahrt gegen `MaxFormAufwand`, auch für Einträge, die später leer sind: 200 leere Splitter mit
      Bildhülle bei blur/pixelate enden nach wenigen Millisekunden.
    - **Ausschnitt über einer Naht (F-1460, Grenze):** `ZielPlatz` sucht ein Ziel, das keine Naht kreuzt. Gibt es keins
      (die Quelle ist größer als jedes nahtfreie Stück der Ansicht), liegt ein verborgener Streifen im Ziel; der
      Ausschnitt ist dann in der Ansicht schmaler bzw. niedriger als die Quelle: der Teil der Quelle, dessen Ziel im Streifen
      liegt, fehlt (Maßstab bleibt 1), wie bei jeder Lupe, deren Ziel über einer Naht liegt (ADR-0033 Nachtrag 5 Punkt 4). Gezeigt wird nie mehr als die Quelle. Verschieben
      an eine nahtfreie Stelle stellt Faktor 1 her.
    - **Strg+D gehalten (F-1461; abgelöst durch Punkt 18):** Nach einem Ausschnitt sperrt der Editor Doppeln, bis D losgelassen wird oder eine
      Sekunde lang kein Strg+D kommt (`doppelnSperre`, jede gesperrte Wiederholung verlängert sie; länger als die
      Verzögerung der Tastenwiederholung). Gios Tastenereignis unterscheidet die Wiederholung nicht (Nachtrag 2 Punkt 1).
    - **Teil im Leinwandrand (F-1462):** Abdecken legt auch für einen Teil ganz im Rand eine Abdeckung an, wie für den
      einfachen Bereich dort (der Rahmen ist in der Ansicht samt Rand gemessen); der Zweig, der ihn auslassen sollte,
      war unerreichbar und ist entfernt (Punkt 5 berichtigt).
    - **Vereinigung über einer Naht:** Zwei Teile, die beidseits einer Naht an sie stoßen, bilden in jeder Zeile einen
      Lauf über die Naht und nehmen den verborgenen Streifen dazwischen mit, obwohl jeder Teil für sich an der Naht
      endete (F-1418) — wie ein Rechteck über beide. Ein getrennter dünner Teil neben einem dicken wird verpixelt bzw.
      weichgezeichnet wie ein dünner Ausläufer (Punkt 10; die Stärke σ folgt der Hülle).
    - **Mutanten (F-1463):** Mindestgröße am Bildanteil (`TestBereichMindestgroesseNurImBild`, [S]-Pfad: am Bildanteil
      gemessen ist es richtig, der Mutant „ganze Ansicht samt Rand“ wäre ein Leck), Randfarbe aller Teile
      (`TestRandFarbeAllerTeile`), Freihand-Platz aller Teile zusammen (`TestBereichAbdeckenFreihandSumme`); Mutanten
      BR117, BR118, BU52–BU56, FS46, FS47, AF32–AF34; BR101 und AF23 nachgezogen. Ein Mutant, der den Ersatz nach
      der Rundung („zu schmal an der gerundeten Hülle“, Rückfall in `SchwaerzForm`) streicht, ist gleichwertig und
      nicht aufgenommen: Hat die Form ein Quadrat von `MinBlock` Pixelmitten (sonst schwärzt schon `formStaerke`),
      ist auch der Pixelrahmen der gerundeten Form mindestens so groß; der Rückfall sichert nur ab.
18. **Nach dem Verify an Teil c (Fable 5.2, F-1464, F-1465):**
    - **Strg+D gehalten, ohne Frist (F-1464, ersetzt die Sekundenfrist aus Punkt 17):** Die Sperre schluckt nur die
      Wiederholungen des gehaltenen Strg+D, das den Ausschnitt anlegte. Gio wiederholt eine Taste nur, solange kein
      anderes Tastenereignis kommt (jedes Drücken oder Loslassen und der Verlust des Tastaturfokus beenden die
      Wiederholung); also gilt nach einem Ausschnitt **per Taste** jedes weitere Strg+D als Wiederholung, bis ein anderes
      Tastenereignis ankommt — das Loslassen von D (mit oder ohne Strg), Loslassen oder Drücken von Strg, eine andere
      Taste — oder das Fenster den Fokus verliert (`bereichZustand.doppelnHaelt`, `doppelnPerTaste`,
      `doppelnHaltenFolgen`). Damit das Loslassen ohne Strg ankommt, meldet der Editor während der Sperre Filter für D
      und Strg mit jedem Umschalter an (`doppelnHaltenFilter`), sonst keine. Ausschnitt per Leiste, Menü oder
      Kontextmenü setzt keine Sperre, der Menüeintrag „Duplicate“ wird nie gesperrt (die Sperre sitzt im Tastenweg von
      `tasten`, nicht in `wirkung`). Keine Zeitfrist mehr: Die Verzögerung der Wiederholung ist frei einstellbar, eine
      Frist wäre bei über einer Sekunde umgangen worden. Bleibt ein Loslassen aus (es ginge an einen anderen Empfänger),
      hebt der nächste Druck von Strg die Sperre auf. Test `TestDoppelnSperreNurGehaltenesStrgD` (aus dem Belegtest des
      Verify), Mutanten BU57–BU70; BU52–BU56 sind mit der Frist entfallen.
    - **Fehlertext „too costly“ (F-1465):** Text an den Agenten und Kommentar an `MaxFormAufwand` nennen beide Teile des
      Aufwands: Punkte mal überspannte Zeilen und bei blur/pixelate die Hüllfläche (`FormStaerkeAufwand`); Rat „use
      fewer points, smaller shapes or several lists“; `docs/agents.md` ebenso.

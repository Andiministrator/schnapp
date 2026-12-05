# ADR-0031: Neue Oberfläche des Editors — Menüzeile, Werkzeugleiste links, rechte Leiste, Fußzeile

## Status
Akzeptiert (Claude Opus 5.5, 23.11.2026, Karte #187 in Sprint 12). Grundlage: Wunsch Andi vom 22.11.2026 („das menü
oben möglichst minimieren …, links eine leiste mit werkzeugen …, rechts eine leiste mit status-infos, den details …
des jeweiligen werkzeugs“), Muster a/b („das menu oben passt“) und Muster v2 (`tmp/sprint12/muster/bilder/
187-oberflaeche-v2.png`, Andi: „perfekt“). Ändert ADR-0026 Punkt 1 und 3 (Knopf „Menü“, Hinweise unter den Knöpfen);
die übrigen Regeln von ADR-0026 (jede Taste auch per Maus, Kürzel sichtbar, allein per Tastatur bedienbar,
Tastentabelle mit Test) gelten weiter.

## Kontext
Die Leiste oben trägt heute neun Werkzeuge als Textknöpfe, Farbe, Rückgängig/Wiederholen, Ganzes Bild, Einpassen,
1:1, Exportieren, „Menü“ und „Speichern“. Sie bricht schon bei mittlerer Fensterbreite um (F-148) und lässt keinen
Platz für die Eigenschaften der Werkzeuge (Schrift, Farbe mit Deckkraft, Strichstärke), für Ebenen und für
Bildangaben. Die Statusleiste unten ist eine einzige Textzeile. Folgekarten brauchen Platz: Farbwähler (#189), Schrift
(#190), Ebenen (#191), Schnellstile (#192), Bibliothek (#174), Einstellungen (#175).

Gio hat kein natives Menü und kein globales Menü (dbusmenu); Menüzeile, Aufklapplisten und Hinweise zeichnet Schnapp
selbst (wie schon das Menü nach ADR-0026).

## Entscheidung

1. **Menüzeile oben**, eine Textzeile wie unter KDE und Windows, selbst gezeichnet, Höhe 30 dp:
   - ganz links das „s“ des Logos (nur das Zeichen, aus `brand/werkzeug/` erzeugt, nie nachgesetzt); es ist kein
     Knopf;
   - danach die Menüs **Datei, Bearbeiten, Ansicht, Bild, Werkzeuge, Hilfe**; ein Klick klappt die Liste darunter auf,
     solange eine offen ist, wechselt das Überfahren eines anderen Titels die Liste (wie in Qt);
   - rechts der Dateiname (Nebentext, gekürzt in der Mitte).
   Die Einträge sind die heutigen aus ADR-0026 Punkt 2, nach Menüs geordnet:
   - **Datei:** Speichern (Strg+S), Exportieren … (Strg+Umschalt+E), Kopieren (Strg+C), Schließen (Strg+W)
   - **Bearbeiten:** Rückgängig (Strg+Z), Wiederholen (Strg+Umschalt+Z, Strg+Y), Text bearbeiten (Enter), Löschen
     (Entf)
   - **Ansicht:** Einpassen (Strg+0), 1:1 (Strg+1)
   - **Bild:** Ganzes Bild, Gestauchtes zurückholen, Kantenform (mit der aktuellen Form im Text, F-425)
   - **Werkzeuge:** die neun Werkzeuge mit ihrem Buchstaben (das aktive markiert)
   - **Hilfe:** Tastenkürzel (zeigt die Tabelle aus `kuerzel.go`), Über Schnapp (Version)
   „Drehen/Spiegeln“ und „Bildgröße“ aus Muster a sind Ideen, nicht beauftragt.
   **Tastatur:** F10 öffnet das erste Menü mit Fokus auf dem ersten Eintrag (KDE-Gewohnheit); Pfeil links/rechts
   wechselt das Menü, hoch/runter/Pos1/Ende wie ADR-0026 Nachträge 2 bis 4, Esc schließt. Alt+Buchstabe
   (Mnemonics) gibt es nicht: Sie kollidierten mit den Werkzeugbuchstaben und müssten je Sprache gepflegt werden.
   F10 und die Pfeile links/rechts sind Menü-Navigation im Sinn von ADR-0026 Nachtrag 4 (benannte Ausnahme, Test).
2. **Werkzeugleiste links**, eine Spalte, Breite 52 dp: die neun Werkzeuge als Symbole (Karte #188) in
   Knöpfen mit Rand und Grund (Andi: „mit Umrandung und Hintergrund“), das aktive grün hinterlegt; Gruppen durch Abstand
   (Auswählen | Pfeil, Rechteck, Text, Nummer | Schwärzen, Verpixeln | Zuschneiden, Stauchen); darunter das Farbfeld
   (Vorder-/Hintergrund wie im Muster, Klick öffnet die Farbe in der rechten Leiste). Hinweis mit Name und Kürzel beim
   Überfahren und bei Tastaturfokus **rechts neben** dem Knopf (ersetzt ADR-0026 Punkt 3 „unter dem Knopf“). Bis die
   Symbole abgenommen sind (#188), stehen Buchstaben-Platzhalter in den Knöpfen; Bedienung und Test hängen nicht am
   Bild.
3. **Rechte Leiste**, Breite 300 dp, einklappbar (Ansicht → „Seitenleiste“, Strg+Umschalt+B — Kürzel in der Tabelle):
   - oben **Werkzeug bzw. Auswahl:** Überschrift „Werkzeug: Text“ bzw. „Auswahl: Pfeil“, darunter die Eigenschaften
     des Werkzeugs oder des gewählten Objekts (heute: Farbe; bei Stauchen die Kantenform). Weitere Eigenschaften kommen
     mit ihren Karten (Schrift #190, Strichstärke);
   - darunter **Farbe** (heute die Farbfelder des Knopfs „Farbe“; Farbfläche, Hex und Deckkraft mit #189);
   - darunter **Ebenen** (Liste der Objekte von oben nach unten, mit #191; bis dahin nur die Überschrift nicht — der
     Abschnitt erscheint erst mit #191);
   - Abschnitte haben eine Überschrift in Versalien (Nebentext), getrennt durch 1-px-Linien; keine Karten, keine
     Schatten (Karte #186).
4. **Fußzeile unten**, Höhe 30 dp, ersetzt die Statusleiste und den Block „Bild“ aus Muster a:
   - links die **Meldung** (Hinweise, Warnungen, Fehler; haltende Meldungen nach ADR-0024 Nachtrag 7 unverändert),
     sie nimmt den übrigen Platz und wird gekürzt;
   - rechts **Felder** von links nach rechts: Auswahlgröße (nur mit Auswahl), Zeigerort im Bild, Farbe mit Deckkraft,
     Schriftgröße (nur Text), Bildgröße (mit „gestaucht“), Zoom, Speicherstand („ungesichert“ in Orange,
     „gespeichert“). Felder mit Auswahl (Farbe, Schriftgröße, Zoom) sind anklickbar und klappen eine kleine Liste auf;
     die übrigen sind reine Anzeige. Ein Feld verschwindet, wenn es nichts zu sagen hat.
   Die Logik der Felder liegt ohne Gio in `canvas` (wie heute `StatusZeile`), damit sie ohne Fenster testbar ist.
5. **Leinwand** ist die Fläche dazwischen; Einpassen und Zoom zum Zeiger beziehen sich auf sie (`canvas.SetzeFenster`).
   Die Rechte Leiste ein- und ausklappen passt die Ansicht wie eine Größenänderung des Fensters an.
6. **Aktionen bleiben eine Liste:** Menüzeile, Werkzeugleiste, Fußzeile und Tasten führen dieselben `aktion`en über
   `editor.fuehreAus` aus. Der Test aus ADR-0026 Punkt 6 verlangt für jede Taste weiter einen Eintrag in einem Menü
   oder einen Knopf; er prüft jetzt alle Menüs der Zeile.
7. **Fokus:** F10 öffnet die Menüzeile wie in KDE; die Menütitel sind zudem per Tab erreichbar (Gio-Knöpfe sind
   fokussierbar), Enter und Leertaste öffnen dann das Menü wie der frühere Menüknopf (ADR-0026 Nachträge 2 und 3).
   Fokusring 2 px orange, eckig.
8. **Gestaltung:** eckig (Karte #186: kein Radius an Knöpfen, Feldern, Listen, Hinweisen), Farben aus dem Corporate
   Design, Grün für das aktive Werkzeug und die Hauptaktion, Orange nur als Akzent (Fokus, „ungesichert“, „s“).
   Schrift wie bisher (Go-Schriften bis zum Wechsel auf Open Sans, eigener Schritt). Kein Speichern-Knopf mehr in einer
   Leiste: Speichern steht im Menü Datei und als Strg+S, der Stand steht in der Fußzeile; Exportieren ebenso.
9. **Umsetzung in Schritten**, jeder mit Tests und Sichtprobe im virtuellen KWin (`scripts/probe.sh`):
   (a) Rahmen: Menüzeile, Werkzeugleiste links mit Platzhaltern, Fußzeile mit Feldern, alte Leiste weg;
   (b) rechte Leiste mit Werkzeug/Auswahl und Farbe (heutige Farbwahl); (c) Symbole (#188) nach Abnahme;
   (d) Folgekarten füllen die Leiste (#189 Farbe, #190 Schrift, #191 Ebenen).
   Drehbücher mit festen Koordinaten (Menü, Rückfall, Kanten) werden in Schritt (a) neu gefahren und angepasst.

## Konsequenzen
- `internal/ui/editor.go` verliert `leistenKnoepfe`/`ordneLeiste`/`zeichneLeiste` und die Umbruch-Logik der Leiste
  (`canvas.LeisteAnordnen`, F-148); neu: `menuezeile.go`, `werkzeugleiste.go`, `fusszeile.go`, `seitenleiste.go` in
  `internal/ui`, Logik ohne Gio in `internal/canvas` (Fußzeilenfelder, Menüstruktur).
- Neue Oberflächentexte (Menütitel, Abschnitte, Felder) mit `de.po`.
- F-425 (aktuelle Kantenform sichtbar) wird mit dem Menü „Bild“ und der rechten Leiste gelöst; F-411 (Ort der
  Rettungskopie lesbar) hat seit ADR-0029 Nachtrag 8 eine kurze Form und braucht hier nichts mehr.
- Probe-Drehbücher mit festen Koordinaten brechen und werden nachgezogen (`knowledge/topics/lehren.md`: feste
  Koordinaten nach jeder Leistenänderung neu fahren).
- ADR-0026 Punkte 1 und 3 sind durch Punkte 1 und 2 hier ersetzt.

## Nachtrag 1 (23.11.2026): Schritt (a) umgesetzt

**Status:** Akzeptiert (Claude Opus 5.5, Karte #187).

- Menüzeile mit „s“ (Maße aus `internal/icons/logo.go`, gegen `brand/logo/svg/schnapp-s-dunkel.svg` getestet), sechs
  Menüs **Datei, Bearbeiten, Ansicht, Bild, Werkzeuge, Hilfe**; „Hilfe“ führt die Übersicht der Tastenkürzel (F1,
  aus Tastentabelle und Menüeinträgen erzeugt, Esc oder Klick schließt) und „Über Schnapp“ (Version als Meldung). Der Eintrag „Kantenform“ nennt die aktuelle Form (F-425, Teil 2). Werkzeugleiste
  links mit den Symbolen aus `internal/icons` (Karte #188, Muster noch nicht abgenommen; Änderungen dort wirken ohne
  Umbau). Fußzeile mit Feldern aus `canvas.FussFelder`; das Farbfeld nimmt bis Schritt (b) die nächste Farbe, das
  Zoomfeld wechselt zwischen Einpassen und 1:1 (statt einer Liste).
- Reihenfolge im Bild: Menü vor Leisten ausgewertet, damit ein Menüeintrag, der das Speichern startet, Klicks auf
  Leisten im selben Bild sperrt (F-280).
- `canvas.LeisteAnordnen` (Umbruch der alten Leiste, F-148) ist entfallen.
- Drehbücher mit festen Koordinaten der alten Leiste (`rueckfall-menue*.txt`, `rueckfall-leiste-schmal.txt` u. a.)
  sind noch nicht nachgezogen; Sichtprobe des neuen Rahmens: `scripts/drehbuecher/oberflaeche-187.txt`.

## Nachtrag 2 (23.11.2026): Stand nach der Sitzungs-QA, Abweichungen vom Entwurf (Karte #213, F-515)

**Status:** Akzeptiert (Claude Sonnet 5.5, Karte #213). Hält fest, was Schritt (a) tatsächlich tut, wo es vom Wortlaut
oben abweicht und was beim Prüfen als Fehler behoben wurde. Gilt neben Nachtrag 1.

**Dateien.** Die Konsequenzen oben nennen `menuezeile.go`, `werkzeugleiste.go`, `fusszeile.go`, `seitenleiste.go`; sie
sind **nicht** entstanden. Es gilt: Menüzeile, Werkzeugleiste, Fußzeile, Hinweise und das „s“ in
`internal/ui/oberflaeche.go`; Liste, Tastatur und Handlungen des Menüs in `internal/ui/menue.go`; Übersicht der Kürzel
in `internal/ui/hilfe.go`; Tastentabelle in `internal/ui/kuerzel.go`; Logik der Fußfelder ohne Gio in
`internal/canvas/fusszeile.go` (`FussFelder`, `ZeigerOrt`). Eine rechte Leiste gibt es noch nicht (Schritt b).

**Als Stand beschrieben (gewollt oder hingenommen):**
- **Überfahren wechselt die Liste nur bei einem per Maus geöffneten Menü.** Ein per Taste (F10, Enter, Leertaste)
  geöffnetes Menü bleibt, auch wenn der Zeiger ruhend über einem anderen Titel liegt; sonst sprängen Tastaturnutzer
  unfreiwillig um. Pfeil links/rechts wechselt dort das Menü.
- **Schriftfeld nicht anklickbar.** Oben steht „Felder mit Auswahl (Farbe, Schriftgröße, Zoom) sind anklickbar“. Heute
  sind es Farbe (nächste Farbe) und Zoom (Einpassen oder 1:1); die Schriftgröße ist nur Anzeige, bis es die Schrift-Liste
  gibt (Karte #190). Auch Farbe und Zoom klappen noch keine Liste auf (Schritt b).
- **Meldung vor Feldern.** Eine Meldung (Speichern, Warnung, Fehler) behält ihren Text bis zu zwei Dritteln der
  Breite, die Felder weichen von links her; der bloße Bedienhinweis des Werkzeugs weicht den Feldern (mindestens ein
  Drittel bleibt ihm). Ein Feld, das nicht mehr passt, fällt ganz weg, statt gekürzt zu werden.
- **Zeigerort in Pixeln des Originals** (wie Auswahlgröße und Objektkoordinaten), nicht der Ansicht: Bei Zuschnitt ab
  (10,10) liegt Ansichtspunkt (2,2) bei Original (12,12). Beim Zuschneiden, wo die Leinwand die Vollansicht zeigt, gilt
  deren Fläche, das Feld steht auch über dem abgedunkelten Teil. Das Feld rechnet bei jedem Bild aus der Fensterposition
  des Zeigers und veraltet nach Zoom per Taste nicht (F-513).
- **Werkzeugleiste in kleinen Fenstern** schneidet Knöpfe ab: eigenes Finding F-516, noch offen (Entscheidung mit
  Schritt b).

**Beim Prüfen als Fehler behoben:**
- **Enter im Bild eines Menüwechsels** (F-512): Pfeil rechts und Enter im selben Bild lösten den Eintrag des
  Nachbarmenüs an derselben Stelle aus, weil der Fokus noch auf der Klickfläche des alten Menüs lag. Nach einem Wechsel
  wirkt Enter erst im nächsten Bild (`menue.gewechselt`).
- **Klick in die Menüzeile** abseits der Titel („s“, leere Fläche, Dateiname) schließt eine offene Liste wie ein Klick
  daneben (bisher blieb sie offen); ein Klick auf einen Titel bleibt, was er war: öffnen, wechseln oder schließen.
- **Hinweis am Farbfeld** erscheint, wie die Hinweise der Werkzeuge, nicht über einer offenen Liste.
- **Tab-Reihenfolge der Fußfelder:** Die Felder werden von rechts her gelegt, die Klickflächen kommen dennoch von links
  nach rechts an die Reihe. Tab geht damit Menütitel, Werkzeuge, Farbfeld der Leiste, Fußfeld Farbe, Fußfeld Zoom;
  vorher besuchte er Zoom vor Farbe.
- Kommentare im Code sagen „Menütitel“ und „Fußzeile“ statt „Menüknopf“ und „Statusleiste“; F-438 steht dort als
  ADR-0023 Nachtrag 9.

## Nachtrag 3 (23.11.2026): Schritt (b) umgesetzt — rechte Leiste, Listen der Fußzeile, kleine Fenster (F-516)

**Status:** Akzeptiert (Claude Opus 5.5, Karte #187).

- **Rechte Leiste** (`internal/ui/seitenleiste.go`, Inhalt ohne Gio in `canvas.Sitzung.Seitenleiste`), 300 dp:
  - Kopf in Versalien: „Auswahl: <Art>“, wenn ein Objekt gewählt ist (es geht dem Werkzeug vor, denn die Farbwahl färbt
    es um), sonst „Werkzeug: <Name>“.
  - Eigenschaften heute: beim Stauchen die **Kantenform** als drei Knöpfe Abriss/Welle/Zacken (aktive grün; ohne Naht
    grau wie der Menüeintrag, F-426), gesetzt über `canvas.Sitzung.SetzeKante` als ein Rückgängig-Schritt, dieselbe
    Form erneut ist kein Schritt. Darunter ein Hinweis im Nebentext: nichts ausgewählt (Auswählen), Pixel endgültig
    (Schwärzen, Verpixeln), Weggenommenes bleibt in der Arbeitsdatei (Zuschneiden, Stauchen), Kantenform wirkt erst mit
    einer Naht.
  - Abschnitt **Farbe** nur, wo eine Farbe wirkt (Pfeil, Kasten, Text, Nummer oder ein gewähltes solches Objekt): die
    vier Beschriftungsfarben als Felder (gewählte mit grünem Rand), Hex und Deckkraft als Anzeige. Farbfläche, Hex-Eingabe
    und Deckkraft-Regler kommen mit #189.
  - Ebenen (#191), Schrift (#190) und Strichstärke fehlen noch; die Leiste wächst mit ihren Karten.
- **Einklappen:** Ansicht → „Seitenleiste“ (Haken als grüner Text) und Strg+Umschalt+B (Tastentabelle; Strg+Umschalt
  unterscheidet es vom Werkzeug B). Die Leinwand wird um die Breite der Leiste schmaler oder breiter, Einpassen folgt.
  **Abweichung:** Ist das Fenster schmaler als Werkzeugleiste + 300 dp + 400 dp Leinwand (752 dp), bleibt die Leiste
  eingeklappt, ohne die Einstellung zu ändern; wird das Fenster breiter, erscheint sie wieder. Die Einstellung gilt je
  Fenster und wird nicht gespeichert (später mit #175).
- **Farbfeld der Werkzeugleiste:** Ein Klick klappt die eingeklappte Leiste auf, wenn sie Platz hat und die Farbe zeigt;
  sonst (Leiste schon offen, Fenster zu schmal, Werkzeug ohne Farbe) öffnet er die Farbliste am Farbfeld. Per Tastatur
  (Enter) öffnet es immer die Liste mit Fokus auf dem ersten Eintrag. Die Liste ersetzt das bisherige Weiterschalten
  der Farbe. *Seit Nachtrag 12:* per Maus zeigt der Klick den Farbwähler der Leiste, die Liste nur noch, wo die Leiste
  die Farbe nicht zeigen kann. *Seit ADR-0021 Nachtrag 11 (#219):* Das Farbfeld ist ein Farbpaar (Vordergrund oben links, Füllung unten
  rechts, ⇄ oben rechts); ein Klick auf ein Feld macht es aktiv und wirkt dann wie hier beschrieben, das graue Feld
  Füllung tut nichts. Tab: Vordergrund, Füllung, ⇄; in der rechten Leiste steht unter der Überschrift „Farbe“ die Zeile
  Vordergrund, Füllung, ⇄, „Keine“ vor den Farbfeldern. *Seit ADR-0021 Nachtrag 23:* ohne Füllung nur das Feld des
  Vordergrunds, „Keine“ als Feld mit Schrägstrich. *Abgelöst durch Nachtrag 17 Punkte 8 und 14 (#428):* Farbpaar und
  Farbliste entfallen; bei nicht angedockter Leiste steht dort eine Vorschau, ein Klick (auch Enter/Leertaste) zeigt
  den Abschnitt Farbe der Leiste, unter 752 dp als Überlagerung über der Leinwand.
- **Listen der Fußzeile:** Farbe und Zoom klappen eine Liste über dem Feld auf (▾ am Feld): Farbe mit Farbquadrat,
  Name und Hex; Zoom mit Einpassen (Strg+0), 25, 50, 100 (Strg+1), 200, 400 % (`canvas.ZoomStufen`,
  `canvas.Sitzung.SetzeZoom` um die Fenstermitte). Die aktuelle Wahl ist grün. Die Listen laufen über dieselbe
  Liste wie die Menüs (`menue.welches` = `listeFarbe`/`listeZoom` hinter den Menüs): Tastatur (hoch/runter/Pos1/Ende,
  Enter, Esc gibt den Fokus an das Feld zurück), Klick daneben, Sperre beim Speichern. Pfeil links/rechts wechselt dort
  kein Menü. Enter auf dem fokussierten Feld öffnet die Liste mit Fokus auf dem ersten Eintrag. Damit ist
  Nachtrag 2 „Farbe und Zoom klappen noch keine Liste auf“ erledigt; die Schriftgröße bleibt Anzeige bis #190.
- **Tab-Reihenfolge:** Menütitel, Werkzeuge, Farbfeld links, Farben (und Kantenknöpfe) der rechten Leiste, Fußfeld Farbe,
  Fußfeld Zoom.
- **Kleine Fenster (F-516):** Passt die Werkzeugleiste nicht zwischen Menüzeile und Fußzeile, werden Knöpfe, Abstände,
  Symbol und Farbquadrat gleichmäßig kleiner, bis zu Knöpfen von 20 dp; bei 480 × 320 passen damit alle neun Werkzeuge
  und das Farbfeld. *Seit Karte #194 (elf Werkzeuge mit Lupe und Sprechblase) bis zu 18 dp (`werkzeugKnopfMinDp`),
  ADR-0021 Nachtrag 13 „Ergänzt (Teil 2)“; seit Karte #328 (zwölf Werkzeuge mit der Ellipse, ADR-0047) bis zu 16 dp.* Erst unter 244 dp Leistenhöhe (Fenster unter 304 dp hoch, also unter der Mindesthöhe von 320 dp, F-252) schneidet sie unten ab; Werkzeuge und Farbe bleiben dann über das
  Menü „Werkzeuge“, die Buchstaben und die Fußzeile erreichbar. Hohe Fenster behalten die Maße aus Schritt (a).
- **Drehbücher:** Die Drehbücher mit festen Koordinaten klappen die Leiste am Anfang mit Strg+Umschalt+B ein; damit gilt
  die Lage der Leinwand aus Schritt (a) weiter. Sichtprobe von Schritt (b): `scripts/drehbuecher/oberflaeche-187b.txt`
  und `oberflaeche-187b-klein.txt` (480 × 320).

## Nachtrag 4 (23.11.2026): Strichstärke, Tastatur und Kleinkram nach der Sitzungs-QA (Kritiker A, A-1 bis A-11)

**Status:** Akzeptiert (Claude Opus 5.5). Ergänzt Nachtrag 3.

- **Strichstärke** steht seit #216 in der Leiste (− / + für Pfeil und Kasten, ADR-0021 Nachträge 7 und 8); der Satz in
  Nachtrag 3 „Ebenen, Schrift und Strichstärke fehlen noch“ gilt nur noch für Ebenen (#191) und Schrift (#190).
- **Tab-Reihenfolge:** Menütitel, Werkzeuge, Farbfeld links, Strich − und + (Pfeil, Kasten), Kantenknöpfe (Stauchen),
  Farben der rechten Leiste, Fußfeld Farbe, Fußfeld Zoom.
- **Anker der Listen (A-1):** Die Zoomliste hängt immer am Zoomfeld; nur die Farbliste kann am Farbfeld links hängen.
  *Seit Nachtrag 17 Punkt 14 gibt es Farbfeld links und Farbliste nicht mehr* (Vorschau ohne Liste; Tab: Vorschau,
  nur bei nicht angedockter Leiste).
- **Tastatur (A-5, A-6):** Ein grauer Stufenknopf und ein grauer Kantenknopf bleiben fokussierbar (ein Klick tut dort nichts; Kantenknöpfe seit dem Verify, N-9), damit der Fokus
  nach dem Schritt auf die letzte Stufe nicht ins Leere fällt. Strg+Umschalt+B gibt beim Einklappen den Fokus an die
  Leinwand. Die Leertaste an den Feldern mit Liste (Fußfelder Farbe und Zoom, Farbfeld links) öffnet die Liste wie
  Enter, mit Fokus auf dem ersten Eintrag; Esc gibt ihn ans Feld zurück (`editor.leertastenZiele`).
- **Hilfetafel (A-8):** Solange die Übersicht der Tastenkürzel offen ist, wirken Klicks in die rechte Leiste nicht.
- **Sichtbarkeit (A-9):** Die Farbfelder der Leiste haben einen hellen 1-px-Rand (Dunkelgrau auf grau-800).
- **Drehbücher (A-11):** Die Zeile „taste Strg+Umschalt+B“ am Anfang der Drehbücher ist ein Umschalter und gilt, weil
  die Leiste beim Start immer offen ist (die Einstellung wird nicht gespeichert). Speichert #175 die Einstellung, muss
  sie durch ein Zustandssetzen ersetzt werden (Karte #175).

## Nachtrag 5 (23.11.2026): Farbwähler in der rechten Leiste (Karte #189)

**Status:** Akzeptiert (Claude Opus 5.5). Füllt den Abschnitt „Farbe“ aus Nachtrag 3 nach dem Muster v2; Bedeutung der
Farbe und der Deckkraft in ADR-0021 Nachtrag 9.

- **Aufbau** (von oben): links die **Farbfläche** (Sättigung nach rechts, Hellwert nach oben, zum Farbton des Reglers),
  rechts daneben ein Raster aus 2 × 4 Feldern: die vier Beschriftungsfarben, bis zu drei zuletzt benutzte Farben (leere
  Plätze bleiben leer) und als letztes Feld die **Pipette** (*seit ADR-0021 Nachtrag 17:* vier zuletzt benutzte, die
  Pipette rechts in der Zeile des Farbpaars, Hex immer sechsstellig; *seit ADR-0021 Nachtrag 24:* das Raster zeigt nur
  die acht zuletzt benutzten, eigene Farbfelder stehen unter Hex und Deckkraft). Darunter über die volle Breite der **Farbton-Regler** und
  der **Deckkraft-Regler** (Schachbrett unter einem Verlauf von durchsichtig zur Farbe), darunter die Felder **Hex**
  (`#RRGGBB`, bei Deckkraft unter 100 % `#RRGGBBAA`) und **Deckkraft** (`100 %`).
- **Maus:** Drücken und Ziehen in Fläche oder Regler setzt die Farbe laufend (Marke folgt dem Zeiger, auch außerhalb
  begrenzt auf den Rand), Loslassen schließt den Schritt ab. Die gewählte Farbe hat einen grünen Rand; ein Feld, das
  halbdurchsichtig ist, zeigt das Schachbrett darunter.
- **Eingabefelder:** Ein Klick oder Tab fokussiert das Feld (orangefarbener Rand, Schreibmarke am Ende, der Text wird
  beim Fokussieren ersetzt, sobald getippt wird). Enter übernimmt, Esc verwirft und gibt den Fokus an die Leinwand, Tab
  oder ein Klick woanders übernimmt ebenfalls — der Klick übernimmt, **bevor** er selbst wirkt (eine durchlässige
  Fläche über dem Fenster sieht jeden Druck; danach liegt der Fokus an der Leinwand). Ein Klick auf ein Farbfeld, die
  Pipette, die Farbfläche oder einen Regler **verwirft** die schwebende Eingabe dagegen, denn diese setzen selbst eine
  Farbe; übernommen rückte die Eingabe vorn in die zuletzt benutzten Farben und verschöbe das Feld unter dem Klick
  (Sitzungs-QA A-2, Verify V-1). Verliert nur das Fenster den Fokus, bleibt die Eingabe
  unverändert stehen. Bei offenem Menü oder offener Hilfetafel gehören Esc und Enter diesen (A-3, A-7); Umschalt+Enter
  wirkt im Feld wie Enter (A-5); die Rücktaste auf dem unberührten Feld beginnt beim Wert ohne Einheit (A-8). Rücktaste löscht ein Zeichen. Solange ein Feld den Fokus hat, sind
  Buchstaben, Ziffern, Entf und die Rücktaste Eingabe, keine Kürzel (wie in der Texteingabe, ADR-0021 Nachtrag 1); eine
  ungültige Eingabe zeigt den Rand rot, bis sie korrigiert oder verworfen ist.
- **Tastatur:** Farbfläche und Regler sind nur mit der Maus zu bedienen; per Tastatur gehen Farbfelder, Pipette (Enter)
  und die beiden Eingabefelder. **Tab-Reihenfolge** (ersetzt die Liste aus Nachtrag 4 ab „Farben der rechten Leiste“):
  … Farbfelder der Leiste (Beschriftungsfarben, dann zuletzt benutzte), Pipette, Hex, Deckkraft, Fußfeld Farbe, Fußfeld
  Zoom. *Seit ADR-0021 Nachtrag 17:* Pipette nach „Keine“, vor den Farbfeldern. *Seit ADR-0021 Nachtrag 24 Punkt 5:*
  Farbpaar, Pipette, zuletzt benutzte, Hex, Deckkraft, eigene Farbfelder, „+“.
- **Pipette:** Solange sie an ist, ist ihr Feld grün, der Zeiger ein Fadenkreuz und die Statuszeile sagt „Click in the
  image to pick its color. Esc cancels.“.
- **Eine Farbe überall:** Leiste, Farbfeld links, Farbliste und Fußzeile zeigen dieselbe Farbe — die des gewählten
  Objekts, sonst die des Werkzeugs (`canvas.Sitzung.AktuelleFarbe`). Vorher zeigten Farbfeld und Fußzeile immer die
  Werkzeugfarbe; nach Rückgängig an einem gewählten Objekt wichen sie von der Leiste ab (Sichtprobe #189,
  `scripts/drehbuecher/farbwaehler-189.txt`).

## Nachtrag 6 (23.11.2026): Schrift in der rechten Leiste (Karte #190)

**Status:** Akzeptiert (Claude Opus 5.5). Füllt den Block „Werkzeug: Text“ des Musters v2; Bedeutung in ADR-0021
Nachtrag 10.

  *Seit Nachtrag 17 Punkt 14 gibt es Farbfeld links und Farbliste nicht mehr; die Farbe steht im Kopf der Farbe und,
  bei nicht angedockter Leiste, als Vorschau in der Werkzeugleiste.*
- **Aufbau** (beim Text-Werkzeug oder gewählten Text, über der Farbe): Zeile **Schrift** mit einem Feld (Name, ▾;
  fehlt die Familie hier, „Name (missing)“), Zeile **Größe** mit − / + und der Größe in px wie bei der Strichstärke,
  Zeile **Stil** mit vier Umschaltern (F, K, U, S auf Deutsch; B, I, U, S auf Englisch; an = grün) und Zeile
  **Ausrichtung** mit drei Knöpfen (links, Mitte, rechts). Abweichung vom Muster: Die Ausrichtung steht in einer
  eigenen Zeile, weil sieben Knöpfe neben der Beschriftungsspalte nicht in 300 dp passen; die Größe hat keine Liste
  (− / + genügt, die Stufen stehen in `canvas.SchriftStufen`). „Schild: gefüllt, eckig“ aus dem Muster gehört zur
  zweiten Farbe (#219).
- **Schriftliste:** Ein Klick oder Enter auf das Feld öffnet unter ihm eine Liste mit allen Familien (Go und Go Mono
  zuerst, dann die gefundenen nach Namen), höchstens 320 dp hoch, mit dem Mausrad zu blättern; die gezeigte Familie
  ist grün markiert. Ein Klick auf einen Eintrag wählt ihn, ein Klick daneben schließt ohne Wahl. Per Tastatur:
  Pfeil hoch und runter, Pos1, Ende, Enter wählt, Esc schließt; getippte Buchstaben springen zur ersten Familie mit
  diesem Anfang (nach einer Sekunde Pause beginnt ein neuer Anfang). Solange die Liste offen ist, wirken andere
  Tasten nicht (kein Werkzeugkürzel hinter der Liste); danach liegt der Fokus wieder auf dem Feld, während einer
  Texteingabe an der Leinwand (Sitzungs-QA B-1). Verschwindet die Leiste (schmales Fenster), schließt die Liste (B-6). Die Namen stehen in
  der Schrift der Oberfläche, nicht in ihrer eigenen.
- **Tab-Reihenfolge** (beim Text): … Farbfeld links, Schrift, Größe − und +, die vier Umschalter, die drei
  Ausrichtungen, dann die Farbe wie in Nachtrag 5.
- **Suche:** Der Editor startet die Suche nach Systemschriften beim Öffnen im Hintergrund und zeichnet neu, wenn sie
  fertig ist; bis dahin enthält die Liste nur Go und Go Mono.
- Sichtprobe: `scripts/drehbuecher/schrift-190.txt`.

## Nachtrag 7 (23.11.2026): Abschnitt „Ebenen“ und Menü „Ebene“ (Karte #191)

**Status:** Akzeptiert (Claude Opus 5.5). Einzelheiten in ADR-0032. Ändert Punkt 1 und Punkt 3:

1. Die Menüzeile hat **sieben** Menüs: „Ebene“ steht zwischen „Werkzeuge“ und „Hilfe“ (die Titel davor behalten ihre
   Lage).
2. Die rechte Leiste trägt unter der Farbe den Abschnitt **Ebenen**; er hängt am unteren Rand der Leiste, damit die
   Liste beim Wählen nicht springt. Die Überschriften „Farbe“ und „Ebenen“ sind Knöpfe, die ihren Abschnitt ein- und
   ausklappen (Tab-Reihenfolge: Überschrift vor dem Inhalt).

## Nachtrag 8 (23.11.2026): Die rechte Leiste rollt bei wenig Höhe (Karte #225, F-598)

**Status:** Akzeptiert (Claude Opus 5.5). Ergänzt Nachtrag 3, Nachtrag 5 und Nachtrag 7.

**Problem.** In niedrigen Fenstern mit sichtbarer Leiste lagen Hex und Deckkraft des Farbwählers unter der Fußzeile
(Fenster 320 px hoch, Text gewählt: Hex bis y 504, Fußzeile ab 290). Die Einklapp-Logik kann nur die Ebenen einklappen;
die Farbe von selbst einzuklappen sperrte den Farbwähler aus (F-592) und ist ausgeschlossen.

**Erwogen.**
1. *Kompakter Wähler* (kleinere Farbfläche bei wenig Höhe): spart höchstens rund 70 dp. Der Inhalt über dem Wähler
   (Schrift, Größe, Stil, Ausrichtung, Strichstärke) und der Wähler selbst ergeben bei gewähltem Text über 480 dp; das
   Mindestmaß wäre nie erreicht, und die Farbfläche würde für genaue Wahl zu klein.
2. *Eigener rollbarer Abschnitt nur für die Farbe*: zwei verschachtelte Rolllisten (Farbe, Ebenen, Schriftliste) mit
   getrennten Fokus- und Zeigerräumen; mehr Zustand, mehr Sonderfälle.
3. *Die ganze Leiste rollt* (gewählt): Alles wird wie bisher in Inhaltskoordinaten gezeichnet und mit einem Versatz
   verschoben; nichts wird ein- oder ausgeblendet. Ein kompakter Wähler bleibt bei Bedarf später möglich, ändert aber
   nichts an dieser Regel.

**Entscheidung.**
- Reicht die Höhe nicht (Inhalt endet unter der Leiste), rollt die Leiste senkrecht: Mausrad über der Leiste, dazu ein
  schmaler eckiger Balken am rechten Rand. Passt alles, ist der Versatz 0 und nichts ist sichtbar anders (hohe Fenster
  zeichnen wie zuvor). Die Listen der Ebenen und der Schriften behalten ihr eigenes Mausrad.
- Die Farbe klappt nie von selbst ein (F-592); der Vorrang der Ebenen (ADR-0032 Punkt 6, Klick auf „Ebenen“ klappt die
  Farbe ein, Klick auf „Farbe“ gibt ihn zurück) und die Schwelle `farbwaehlerHoeheDp + ebenenMindestDp` bleiben. Das
  Rollen ist das Netz darunter: Was trotz Einklappen nicht passt, ist erreichbar.
- **Tab-Weg:** Die Reihenfolge der Felder und Knöpfe bleibt (`editor.eingaben()`, `fokusFeld`, `seitenKnoepfe.alle`).
  Wechselt der Tastaturfokus auf ein Element, das nicht ganz sichtbar ist, rollt die Leiste es mit 8 dp Rand ins Bild
  (`rollZeige`, nur beim Wechsel, damit das Mausrad nicht dagegen arbeitet).
- **Koordinaten:** Die Lagen in den Zustandsstrukturen (`hex.rahmen`, `knopfRahmen` usw.) und die Lagen der Zeigerereignisse
  in der Leiste sind Inhaltskoordinaten (Versatz 0 = Fensterkoordinaten); wer Fensterkoordinaten dagegen hält
  (`inFarbwahl`, die Fokuswache), addiert `roll.rollen`. Rechnung ohne Gio in `internal/ui/seitenrollen.go`
  (`rollEnde`, `rollBegrenze`, `rollZeige`, `rollDaumen`).
- **Mausrad-Anmeldung (Sichtprobe):** Die Anmeldung der Leiste für das Mausrad steht im Ausschnitt der Leiste selbst
  (`zeichneSeitenleiste`, vor dem Inhalt), nicht in einem eigenen, wieder abgelegten Ausschnitt. Gio überspringt
  Bereiche unter einem undurchlässigen Treffer, es sei denn, der Eintrag ist ein Vorfahre; in einem eigenen Ausschnitt
  stand das Rad deshalb nach 75 px still, sobald Knopf, Feld oder Farbfläche unter den Zeiger wanderte. So behalten
  Ebenen- und Schriftliste ihr Rad (tiefere Einträge werden zuerst bedient), alles andere rollt die Leiste.
- **Nachbesserung (Karte #235, F-611, F-612):** Die Ebenenliste meldet als Rad-Bereich nur den Weg, den sie selbst noch
  blättern kann (`Min: -versatz`, `Max: inhaltH - Höhe - versatz`); am Anschlag oder ohne Überstand reicht Gio den
  Rest an die Leiste weiter, die Schriftliste (`layout.List`) tut das ohnehin. Radwege unter 1 px (Touchpad) sammelt
  `rollRad` als Rest (`rollZustand.rest`), am Anschlag verfällt er. Die Schriftliste liegt außerhalb der Leiste in
  Fensterkoordinaten: `zeichneSchriftliste` rechnet das Feld um den Versatz zurück, hängt die Liste an das sichtbare Feld
  und schließt sie, wenn das Feld ganz aus der Sicht ist oder unter ihm keine Zeile mehr Platz hat. Offen: die echte
  Schrittweite eines Mausrads (Gio multipliziert diskrete Schritte mit 10, rund 150 px je Raste) steht in Andis gebündelter
  Echtprobe.
- Tests: `internal/ui/seitenrollen_test.go` (Sonde aus der Kritik zu #219 über alle Höhen 320 bis 800 in 2-px-Schritten,
  Tab-Weg, Klicks im gerollten Bild, Ebenen-Vorrang, Zeichnen ohne Fenster), Mutanten KU225-1 bis KU225-8 und KU235-1 bis KU235-13
  (Nachbesserung, Karte #235) in `scripts/mutanten/ui-seitenleiste.json`.

## Nachtrag 9 (24.11.2026): Navigator — Mini-Übersicht bei starkem Zoom (Karte #197)

Wunsch des Maintainers: Bei starkem Zoom soll eine kleine Übersicht des ganzen Bilds zeigen, welcher Ausschnitt gerade
im Fenster liegt, und sich per Klick und Ziehen verschieben lassen. Entscheidung des Orchestrators:

- **Ort:** schwebend unten rechts auf der Leinwand, über dem Bild (nicht in der rechten Leiste). Eckiger Kasten mit
  1-dp-Rand in `farbeLinie`, Grund `farbeLeisteVoll`, 12 dp Abstand zu den Leinwandkanten (die Fußzeile liegt unter der
  Leinwand), längste Seite 160 dp, Seitenverhältnis der gezeigten Bildfläche (`Sitzung.Bildflaeche`, beim Zuschneiden
  die Vollansicht).
- **Wann:** nur, wenn das Bild bei der Zoomstufe nicht ganz ins Fenster passt (eine Achse ragt hinaus, Toleranz ein
  halbes Pixel); beim Einpassen und bei kleinerem Zoom verschwindet er. Er verschwindet auch, wenn er nicht in die
  Leinwand passt. Menü Ansicht → „Navigator“ (Schalter, Voreinstellung an, nicht gespeichert, ohne Kürzel) blendet ihn
  ganz aus.
- **Inhalt:** das Leinwandbild samt Objekten und Nähten, auf die Kastengröße verkleinert (dieselben Zeichenaufrufe wie
  die Leinwand unter einer Verkleinerung, keine zweite Renderkette). Darüber ein 2-dp-Rechteck in `farbeAkzent` (orange
  wie die Hilfslinien) für den sichtbaren Ausschnitt, auf das Bild begrenzt.
- **Bedienung:** Klick zentriert die Ansicht auf die Stelle, Ziehen führt die Mitte des Ausschnitts live mit dem Zeiger
  (der Zeiger darf den Kasten verlassen, die Stelle wird auf den Kasten begrenzt); die Ansicht bleibt dabei so
  begrenzt, dass der Ausschnitt im Bild liegt (ist das Bild in einer Achse kleiner als das Fenster, steht es dort
  mittig). Das Mausrad über dem Navigator zoomt wie über der Leinwand (seit ADR-0040 dort nur noch mit Strg; über dem
  Navigator weiter ohne), nur um die Fenstermitte statt um den Zeiger (der
  Zeiger steht in der Ecke, ein Zoom um ihn schöbe das Bild aus dem Fenster). Der Navigator meldet sich mit eigenem
  Zeigerziel über der Leinwand an: Klicks, Ziehen und Rad erreichen die Werkzeuge nicht. Ein Klick darin nimmt dem
  laufenden Zug nichts weg; während eines Zugs (Ziehen eines Objekts, Zuschneiden, Verschieben mit der mittleren
  Taste) ändert der Navigator die Ansicht nicht (wie Zoom und Einpassen).
- **Umsetzung:** Logik ohne Gio in `internal/canvas/navigator.go` (Sichtbarkeitsregel, Größe, Lage, Abbildung Bild ↔
  Kasten, Ausschnitt, Zentrieren mit Begrenzung; `Sitzung.NavigatorZu`, `Sitzung.NavigatorZoom`); Zeichnen und
  Ereignisse in `internal/ui/navigator.go`. Tests `internal/canvas/navigator_test.go`, `internal/ui/navigator_test.go`,
  Mutanten `scripts/mutanten/navigator.json`, Sichtprobe `scripts/drehbuecher/navigator-197.txt`.
- **Ergänzung — flache und schmale Bilder, Zeiger (F-613, Karte #236):** Die kurze Seite des Kastens ist mindestens
  16 dp dick (`NavigatorMinSeite`, ein Zehntel der langen Seite, bei Skala 2 also 32 px). Das Bild behält seinen
  Maßstab (Faktor aus der langen Seite, Seitenverhältnis gewahrt) und steht in der dünnen Achse mittig im Kasten
  (`Navigator.Inhalt`; `ZuKasten` und `ZuAnsicht` rechnen mit dieser Lage, `Enthaelt` und das Zeigerziel mit dem ganzen
  Kasten). Deckt der Ausschnitt das Bild in der dünnen Achse ganz, füllt das orange Rechteck dort den Kasten, statt als
  Strich im Bildstreifen zu verschwinden. Für die Zeigerereignisse gilt: Nur die linke Taste führt den Ausschnitt (jeder
  andere Druck beendet ein Ziehen); Loslassen und Abbruch (`Cancel`) gelten immer, auch während des Speicherns, denn sie
  ändern nichts am Dokument, während Druck und Ziehen dann ruhen. Tests `internal/canvas/navigator_flach_test.go`,
  `internal/ui/navigator_flach_test.go`, `internal/ui/navigator_grenzfaelle_test.go`.

## Nachtrag 10 (24.11.2026): Tafeln rollen in kleinen Fenstern — Übersicht F1 und Einstellungstafel (Karte #272, F-705, F-709)

**Befund.** Die Übersicht der Tastenkürzel zeigte im Startfenster 1200×800 nur 31 von 48 Zeilen (eine Spalte, weil zwei
Spalten 1004 dp Leinwandbreite brauchten, die Leinwand aber 848 dp breit ist), und die Einstellungstafel ließ in
kleinen Fenstern Felder im Fuß verschwinden. Beide schnitten ab, ohne dass man den Rest erreichen konnte.

**Regel.** Eine modale Tafel zeigt nie weniger, als sie hat: **Passt der Inhalt nicht, rollt er** — nicht die Tafel als
Ganzes, sondern ihr Inhaltsbereich, der Kopf (Überschrift bzw. Titel und Reiter) und der Fuß (Save/Cancel, Fehlertext)
bleiben stehen. Dieselbe Rechnung wie die rechte Leiste (Nachtrag 8: `rollEnde`, `rollZeige`, `rollRad`, `rollDaumen` in
`internal/ui/seitenrollen.go`), die gemeinsamen Teile der Tafeln in `internal/ui/tafelrollen.go`:

- **Bedienung:** Mausrad über dem Inhalt (die Anmeldung steht im Ausschnitt des Inhalts vor diesem, wie in Nachtrag 8),
  Bild auf/ab (eine Seite minus eine Zeile), in der Übersicht zusätzlich Pfeil auf/ab, Pos1 und Ende (die Einstellungstafel
  braucht Pfeile und Pos1/Ende für Zahlfelder); ein eckiger Balken rechts im Inhalt, wenn gerollt werden kann
  (`rollZustand.balken`). Ein Klick oder Esc schließt die Übersicht weiter; Rolltasten schließen sie nicht.
- **Tastaturfokus rollt ins Bild:** in der Einstellungstafel rollt Tab das fokussierte Feld samt 8 dp Rand in den
  sichtbaren Bereich (nur bei einem Fokuswechsel, damit das Mausrad nichts bekämpft). Die Lagen in `tafelRahmen` sind
  Fensterpixel **mit** Versatz (`fensterR`), Klicks, Tests und Drehbücher treffen also, was man sieht; ein
  weggerolltes Feld hat eine Lage außerhalb der Inhaltsfläche. Jeder Reiter und jedes Öffnen beginnt oben.
- **Übersicht dichter:** Zeilen 20 dp, Schrift 12 sp, Spalten 220 + 170 dp, Rand 12 dp; zwei Spalten ab 800 dp
  Leinwandbreite (`hilfeAufteilung`), wenn eine nicht in die Höhe passt. Im Startfenster stehen damit alle 48 Zeilen
  ohne Rollen da, mit und ohne Leiste der letzten Aufnahmen (848 × 636 dp). Der Text „Cancel, deselect, back to Select“
  wurde zu „Cancel, deselect, Select tool“ gekürzt (die Spalte kürzt sonst mit „…“).
- **Untergrenze:** Das Fenster ist mindestens 480×320 dp (`app.MinSize`); bis dahin sind alle Zeilen und Felder
  erreichbar. Was kleiner ist, ist nicht unterstützt.

Tests `internal/ui/hilfe_rollen_test.go`, `internal/ui/einstellungen_rollen_test.go` (Felder per Tab erreichbar bei
1200×800 bis 480×320, Fuß bleibt, Klick auf ein gerolltes Feld, Reiterwechsel), Mutanten
`scripts/mutanten/tafeln-rollen.json` (T1–T7, E1–E7), Sichtprobe `scripts/drehbuecher/tafeln-klein-272.txt` (1200×800,
640×480, 480×320). ADR-0034 gilt unverändert; die Tafel rollt, ihre Maße (800×640) bleiben.

## Nachtrag 11 (24.11.2026): Die Übersicht F1 ist modal wie die Einstellungstafel (Karte #274, F-707)

**Status:** Akzeptiert (Claude Sonnet 5.5). Ersetzt aus Nachtrag 4 den Satz „Klicks in der rechten Leiste ruhen bei offener Hilfetafel“.

**Befund.** Das Zeigerziel der Übersicht deckte nur die Leinwand. Linke Werkzeugleiste, Farbfelder samt ⇄, Fußfelder und
Menüzeile blieben bedienbar, ein Klick auf ⇄ tauschte die Farben des Objekts hinter der Tafel (Abschluss-Kritik C-3).

**Regel.** Die Übersicht ist **konsequent modal**: ihr Zeigerziel deckt das ganze Fenster (`zeichneHilfe`, wie die
Einstellungstafel, ADR-0034). Menüzeile, Werkzeugleiste, Farbfelder, rechte Leiste, Leiste der letzten Aufnahmen und Fußfelder
bekommen keinen Klick; **ein Klick irgendwo schließt nur die Tafel** und löst dahinter nichts aus. **Menüzeile:** auch sie
schließt nur die Tafel (kein Menü öffnet sich im selben Klick). Begründung: eine Ausnahme für die Menüzeile bräuchte eine
zweite Regel, F10 öffnet das Menü weiter über die Tastatur, und ein Klick, der zwei Dinge tut, ist schwerer vorherzusagen.
Das Mausrad rollt die Tafel weiter (Nachtrag 10), die Tastatur bleibt unverändert (Esc/F1 schließen, Rolltasten rollen).
Tests `internal/ui/hilfe_modal_test.go`, Mutanten `scripts/mutanten/hilfe-modal.json`, Sichtprobe
`scripts/drehbuecher/hilfe-modal-274.txt`.

## Nachtrag 12 (25.11.2026): Ein Klick aufs Farbpaar zeigt den Farbwähler (Karte #310, F-817)

**Status:** Akzeptiert (Claude Opus 5.5). Ersetzt aus Nachtrag 3 den Teilsatz „sonst (Leiste schon offen, …) öffnet er
die Farbliste am Farbfeld“ für die Maus; die Tastatur bleibt, wie sie ist.

> **Abgelöst durch Nachtrag 17 Punkte 8 und 14** (Karte #428): Das Farbpaar entfällt. Bei nicht angedockter Leiste
> steht eine Vorschau in der Werkzeugleiste; Maus, Enter und Leertaste zeigen gleich den Abschnitt Farbe (aufgeklappt,
> Vorrang vor den Ebenen, ins Bild gerollt wie hier), unter 752 dp als Überlagerung. Eine Farbliste gibt es nicht mehr.

**Befund.** Andi (25.11.2026): „die farbauswahl unter der werkzeugleiste funktioniert nicht“. Die Klicks kamen an
(Sichtprobe im virtuellen KWin bei Skala 1 und 1,25), aber bei offener Leiste öffnete ein Klick nur die kleine Liste mit
den vier Beschriftungsfarben statt des Farbwählers daneben, und ein eingeklappter Abschnitt „Farbe“ oder eine nach unten
gerollte Leiste blieben, wie sie waren. Der Klick wirkte also, als täte er nichts Brauchbares.

**Regel.** Ein **Mausklick** auf Vordergrund oder Füllung des Farbpaars macht das Feld aktiv und zeigt den
**Farbwähler der rechten Leiste**, sobald die Leiste die Farbe zeigen kann (Platz für die Leiste, Werkzeug oder Auswahl mit
Farbe): Leiste aufklappen, Abschnitt „Farbe“ aufklappen, den Ebenen den Vorrang nehmen (Platzmangel, ADR-0032 Punkt 6),
den Abschnitt von der Überschrift bis unter Hex/Deckkraft einmal ins Bild rollen (`seitenKnoepfe.farbeZeigen`,
`rollZustand.ziel`; ist er höher als die Leiste, gilt seine Oberkante). Die **Farbliste** am Farbfeld öffnet ein Klick
nur noch, wo die Leiste die Farbe nicht zeigen kann (Fenster unter 752 dp, Werkzeug ohne Farbe). **Enter/Leertaste** am
Farbfeld öffnen weiter die Liste (Nachträge 3 und 4): Die Tastatur bleibt bei der Werkzeugleiste, statt in die rechte
Leiste zu springen.

Tests `internal/ui/farbpaar_klick_test.go`, Mutanten `scripts/mutanten/farbpaar-klick.json` (FK1–FK8) und die
nachgezogenen S187-11, QA-U4a/b in `ui-seitenleiste.json`. Die deutlichere Darstellung von Vorder- und Füllfarbe folgt
mit Karte #317.

## Nachtrag 13 (26.11.2026): Farbziel als Auswahl, Schatten als Kästchen, Richtung als Scheibe (Karte #369)

> **Abgelöst durch Nachtrag 17** (Karte #428): Die Reiter der Farbziele und der eigene Abschnitt „Shadow“ entfallen; die Zeilen im Kopf der Farbe sind die Reiter, die Einzelheiten des Schattens klappt „▸“ der Zeile Schatten auf. Scheibe, Regler und Kästchen-Form bleiben.

**Status:** Akzeptiert (Claude Opus 5.5 im Auftrag Andis: „arbeite selbstständig“). Ändert die Bedienung aus ADR-0021
Nachträge 11, 23 und 26 Punkt 7; das Farbmodell (Felder Vordergrund, Füllung, Schatten in `canvas`) bleibt.

**Befund.** Andi (26.11.2026): „Das mit Pfeil-Farbe und Schatten-Farbe ist usabilitytechnisch sehr ungünstig“. Heute
bearbeitet der Farbwähler ein unsichtbares „aktives Feld“: Wer im Abschnitt Schatten auf dessen Farbfeld klickt, färbt
ab dann den Schatten, obwohl oben im Abschnitt Farbe weiter das rote Farbpaar steht und nur ein kleines Wort
(„Schatten“) neben dem Paar den Wechsel verrät. Der Schalter „Schatten“ sieht aus wie ein Farbfeld, die Richtung
verstellt man nur mit − / + in 15°.

**Regel.**
1. **Farbziel sichtbar wählen.** Der Abschnitt „Farbe“ beginnt mit einer Reihe Reiter, je Feld einer mit Farbmuster
   und Namen: **Farbe** · **Füllung** (nur, wo es eine gibt) · **Schatten** (nur, wenn er an ist). Der Reiter des Felds,
   das der Farbwähler bearbeitet, ist hervorgehoben (helle Fläche, grüner Rand und grüne Unterkante; Grün heißt aktiv,
   Orange bleibt dem Fokus); Hex, Deckkraft, Fläche, Ton und Farbfelder darunter gelten genau ihm. Tauschen
   (Strg+Umschalt+X) steht als kleines Symbol zwischen Farbe und Füllung, rechts die Pipette. „Keine“ steht als erstes
   Feld vorn in den eigenen Farbfeldern, solange die Füllung das Ziel ist. Das Wort neben dem Farbpaar entfällt. Jeder
   Reiter bekommt die Breite, die sein Name braucht, der Rest der Zeile verteilt sich gleich (`farbReiterBreiten`);
   reicht sie nicht, sind alle gleich breit und die Namen gekürzt. Die Reiter sind Knöpfe der Tab-Folge (Farbe,
   Tauschen, Füllung, Schatten), Enter oder Leertaste wählt.
2. **Schatten an/aus ist ein Kästchen** („☐ Schatten“, Haken wie „Agenten-Aufnahmen zeigen“ der Bibliothek), Klick auf
   Kästchen oder Wort, Leertaste schaltet. Das Farbfeld im Abschnitt Schatten bleibt als Kurzweg: Ein Klick wählt den
   Reiter „Schatten“ und zeigt den Farbwähler (wie Nachtrag 12).
   Ebenso wird der Schalter „Spitze“ der Sprechblase (ADR-0021 Nachtrag 13) ein Kästchen mit Wort: Die beiden standen
   untereinander und sahen sonst verschieden aus.
3. **Richtung als Scheibe.** Eine runde Scheibe (Durchmesser 56 dp) zeigt in der Mitte ein kleines Quadrat und seinen
   Schatten in der eingestellten Richtung, dazu einen Punkt am Rand; Klicken oder Ziehen setzt die Richtung zum Zeiger hin
   (der Schatten fällt dorthin, wo man zeigt), rastet in 15°-Schritten ein, mit Umschalt frei in 1°. Hat die Scheibe den
   Tastaturfokus, drehen die Pfeile um 15° (rechts/hoch mehr, links/runter weniger); das Mausrad bleibt beim Rollen der
   Leiste. Ein Ziehen ist ein Rückgängig-Schritt (`BeginneSchattenZug`), die Rechnung `canvas.SchattenWinkelZu`.
   Daneben steht die Zahl; sie bleibt der Winkel des Lichts wie in Photoshop und im Format (`s:schatten`), also Fallrichtung + 180°. Die Knöpfe
   − / + der Richtung entfallen.
4. **Feinabstimmung** (Andis Frage, ob ein Kästchen „Feinabstimmung“ bei vielen Werkzeugen hilft): entschieden von
   Andi am 27.11.2026 („a“): ein Kästchen „Mehr Einstellungen“ je Werkzeug, das seltene Optionen (etwa Strichart,
   Pfeil-Stil, Weichheit und Abstand des Schattens) ein- und ausblendet; Muster und eigener Nachtrag folgen mit Karte
   #371. — *Umgesetzt in Nachtrag 18 als „More options“ / „Mehr Optionen“.*

Tests `internal/ui/farbpaar_einfach_test.go`, `schattenleiste_test.go`, `internal/canvas/schatten_test.go`
(`TestSchattenWinkelZu`), Mutanten `scripts/mutanten/farbziel-369.json` (FZ1–FZ27), Sichtprobe
`scripts/drehbuecher/farbziel-schatten-369.txt`; `farbwaehlerHoeheDp` 238 (Reiterzeile 28 + 10).

Nacharbeit nach Sitzungs-QA 26.11. (8) und 27.11. (9) (F-874, F-875, F-881, F-884): Ein Klick auf die Scheibe gibt ihr
den Tastaturfokus, aber nie während einer Texteingabe (dort sind Pfeile Teil des Texts); ein Winkel −0 wird +0
(`document.NormWinkel`); schon der Druck mit Umschalt setzt die Richtung frei.

**Erwogene Alternativen.** Farbwähler je Feld in jedem Abschnitt (doppelter Platz, drei Hex-Felder); Ziel nur über das
Farbpaar links (unsichtbar, wenn die Leiste offen ist); Richtung als Liste von acht Pfeilen (kein Zwischenwinkel).

## Nachtrag 14 (30.11.2026): Fußzeile ohne Doppelungen — Angaben, Ansichtsschalter, Zoom (Karte #319)

**Status:** Akzeptiert (Claude Opus 5.5; Vorschlag Andi 25.11.2026, „Vorbilder ansehen“).

**Vorbilder:** Paint.NET legt links den Hinweis des Werkzeugs, rechts Bildgröße, Zeigerort (mit Einheit), Auswahl und
Zoom ab; Krita zeigt Auswahlmodus, Pinselvorgabe, Farbraum, Bildgröße und Zoom; GIMP Zeigerort, Einheit, Zoom und
Meldung; Snagit unten die Leiste der letzten Aufnahmen und den Zoom (GIMP und Snagit aus der Erinnerung, nicht
nachgeschlagen; belegt sind Paint.NET und Krita, `knowledge/sources-visited.md`). Keines zeigt die Zeichenfarbe in der Statusleiste;
Ansichtsschalter (Raster, Einrasten) stehen bei einigen als Symbol am rechten Rand.

1. **Reihenfolge** von links: Meldung bzw. Hinweis des Werkzeugs; rechtsbündig die Angaben **Bild** (Ansicht → Ausgabe),
   **Zeiger** (Ort im Original), **Auswahl** (Größe des gewählten Objekts, bei mehreren die Größe ihres gemeinsamen
   Rahmens, auch während des Zugs), **Stand** (ungesichert/gespeichert); dann die **Ansichtsschalter** Einrasten,
   Navigator, Leiste der letzten Aufnahmen als Symbolknöpfe (an: grün gefüllt wie ein aktives Werkzeug); ganz rechts
   **Zoom** mit Liste. Wird es eng, fallen die Angaben von links her weg (zuerst Bild), Schalter und Zoom zuletzt.
2. **Farbe und Schriftgrad entfallen** in der Fußzeile: Die Farbe steht im Farbpaar unter der Werkzeugleiste und in der
   rechten Leiste, der Schriftgrad in der rechten Leiste. Die Farbliste (`listeFarbe`) bleibt am Farbknopf der
   Werkzeugleiste. *Seit Nachtrag 17 Punkt 14:* Farbpaar und Farbliste entfallen, die Farbe steht nur in der rechten
   Leiste (bei eingeklappter Leiste als Vorschau unten in der Werkzeugleiste). Ein Schnellstil-Umschalter an ihrer Stelle unterbleibt: Die Schnellstile stehen in der rechten
   Leiste, ein zweiter Ort wäre wieder eine Doppelung.
3. **Schalter** wirken wie die Einträge im Menü Ansicht (dieselben Aktionen, dieselben Bedingungen: grau, wenn der
   Menüeintrag grau ist); unter dem Zeiger oder mit Fokus nennt die linke Seite der Fußzeile Name, Zustand und Kürzel.
   Tab besucht sie in der Reihenfolge des Bildschirms.
4. Neue Symbole `icons.Einrasten` (Quadrat an zwei Hilfslinien) und `icons.Navigator` (Übersicht mit Ausschnitt) im
   bestehenden Raster; `icons.LeisteUnten` (Bild mit einer Reihe Vorschauen; `icons.Bibliothek` bleibt dem Knopf der vollen Ansicht).

## Nachtrag 15 (30.11.2026): Kritik 7df0392b (Fable; F-1261 bis F-1267)

**Status:** Akzeptiert (Claude Opus 5.5).

1. **Sperren der Schalter** (F-1261, F-1262): Ein Schalter wirkt nur, wenn sein Menüeintrag bedienbar ist und weder
   gespeichert wird noch die Übersicht F1, die Einstellungstafel oder die volle Ansicht der Bibliothek offen ist
   (`schalterBedienbar`), auf jedem Weg (Klick, Enter, Leertaste, die Gio am Knopf selbst bedient). Sonst ist er grau.
2. **Grauer Schalter erklärt sich** (F-1263): Trägt sein Menüeintrag eine Erklärung, ist er wie ein grauer Menüeintrag
   erreichbar (Zeiger, Tab), wirkt nicht und zeigt links die Erklärung.
3. **Zeiger vor Fokus** (F-1264): Der Hinweis links nennt den Schalter unter dem Zeiger vor dem mit Fokus; mit dem
   Tastaturfokus am Schalter bleibt sein Hinweis stehen, bis der Fokus geht (gewollt für die Bedienung per Tastatur).
   Eine Meldung oder ein Fehler weicht nie (`fussLinks`).
4. **Tests und Mutanten** (F-1265): `TestFussSchalterGesperrt`, `TestFussSchalterLeisteMitBibliothek`, erweiterter
   `TestFussSchalter`; Mutanten FS8 bis FS17. Doku-Reste (F-1266) und die Zahl der Werkzeuge in den README (F-1267).

## Nachtrag 16 (30.11.2026): Verify 0066146a (Fable; F-1269 bis F-1271)

**Status:** Akzeptiert (Claude Opus 5.5).

1. **Schalter immer angemeldet** (F-1269): Auch ein gesperrter oder grauer Schalter bleibt als Knopf angemeldet; so
   behält er den Tastaturfokus über F1 und das Speichern hinweg. Wirken lässt ihn allein `fussAuswerten` über
   `schalterBedienbar`; ein grauer Schalter ohne Erklärung zeigt links keinen Hinweis. Nachtrag 15 Punkt 2 („erreichbar,
   wenn sein Menüeintrag eine Erklärung trägt“) gilt damit für jeden Schalter; Mutant FS17 entfällt mit der Bedingung.
2. **Sperre hinter der Einstellungstafel getestet** (F-1270): `TestFussSchalterGesperrt`, Mutant FS18. `!e.bibl.offen`
   ist doppelte Sicherung (Menüeintrag dort grau), kommentiert.
3. CLAUDE.md nennt ADR-0060 Nachtrag 6 und F-1268 (F-1271).

## Nachtrag 17 (02.12.2026): Farbe kompakt — Vorschau in Werkzeugform, Haken und Farbfelder, Wähler und Schatten aufklappbar (Karten #428, #427)

**Status:** Akzeptiert (Andi, 02.12.2026, nach zwei Mustern: „Eine Mischung aus A und C: also die Haken rechts wie bei
C, aber … das Vorschaubild in form des gewählten werkzeugs“, dann „M2“, „nur die farben …, die beim werkzeug gesetzt
werden können“, Namensregel „ja“, Schatten-Einzelheiten „einklappbar und standardmäßig eingeklappt“, Vignette am
Schachbrett; Ausgestaltung Claude Opus 5.5). Punkt 8 (Farbpaar links) am selben Tag entschieden.

Ändert Nachtrag 13 (Reiter der Farbziele, eigener Abschnitt „Shadow“) und ADR-0021 Nachtrag 29 Punkt 2 (Namen). Vorher
nahm der Farbabschnitt mit offenem Wähler rund 380 dp ein, der Schatten weitere 120 dp, auch wenn man nur die Farbe
sehen wollte.

1. **Kopf des Abschnitts „Farbe“:** links eine **Vorschau** (64 dp) in der Form des Werkzeugs bzw. des gewählten
   Objekts (Rechteck, Ellipse, Pfeil, Linie, Textmarker, Freihand, „Aa“ auf Schild, Sprechblase, Nummer, Stempel,
   Lupe, Spotlight), gezeichnet mit Rand, Füllung und Schatten der aktuellen Werte; Grund ein dunkles Schachbrett in
   den Farben der Leiste mit dezenter Abdunklung zum Rand (Vignette). Rechts davon je **Farbziel eine Zeile**:
   Kästchen · Name · kleines Farbfeld (Schachbrett unter Durchsichtigem). Zwischen Vorschau und Zeilen ⇄ (tauscht
   Rand und Füllung, nur wo es beide gibt).
2. **Nur Ziele, die das Werkzeug setzen kann**, benannt nach der Regel *Rand = Umrandung, Füllung = Fläche innen*
   (dazu das Zeichen selbst bei Text, Stempel): Rechteck, Ellipse *Rand, Füllung*; Pfeil, Freihand, Textmarker
   *Füllung* (der Strich selbst); Text, Sprechblase *Schrift, Füllung*; Nummer *Füllung*; Stempel *Zeichen,
   Füllung*; Lupe *Rand*; Spotlight *Rand, Abdunklung*; dahinter bei allen außer dem Spotlight *Schatten*. Bildeffekte
   *Rahmen, Schatten*. Ränder an Pfeil (#429), Text-Schild und Nummer (#430) kommen mit ihren Karten als Zeile dazu.
3. **Kästchen:** aus = keine Farbe (bisher das Feld „Keine“), an = die Farbe, die das Ziel zuletzt hatte (die Sitzung
   merkt sie je Werkzeug und Ziel), sonst die Voreinstellung. Ziele, die nicht „keine“ sein können (der Strich eines
   Pfeils, Schrift, Zeichen, Rand der Lupe), haben kein Kästchen. Beim Schatten schaltet das Kästchen den Schatten
   (wie bisher „Shadow“). Ein Schalten ist ein Rückgängig-Schritt, in der Texteingabe Teil der Eingabe.
4. **Farbwähler aufklappbar:** Ein Klick auf eine Zeile (Name oder Farbfeld) wählt das Ziel (oranger Rahmen um die
   Zeile) und klappt den Wähler darunter auf (Fläche, zuletzt, Regler, Hex, Deckkraft, Palette, „Erweitert“, Pipette
   rechts über der Fläche); ein Klick auf die Zeile des schon gewählten Ziels oder Esc mit Fokus im Abschnitt klappt
   ihn zu. Zustand je Fenster, beim Start zu. Die Reiterzeile entfällt (die Zeilen sind die Reiter).
5. **Schatten-Einzelheiten (#427):** „▸“ am Ende der Schattenzeile klappt Richtung, Abstand und Weichheit unter den
   Zeilen auf, Voreinstellung zu, Zustand je Fenster. Der eigene Abschnitt „Shadow“ entfällt.
6. Farbe, Füllung und Schatten mehrerer gewählter Objekte wie bisher (gemischt: geteiltes Farbfeld, Kästchen halb).
7. Fokusfahrt: Zeilen (Kästchen, Zeile), ⇄, „▸“, dann der Wähler, wenn offen. Leertaste/Enter wie Klick.
8. **Farbpaar links unter der Werkzeugleiste entfällt** (Andi, 02.12.2026, auf Claudes Empfehlung: „ok, ich folge
   deiner empfehlung“): Es doppelt den Abschnitt, passt mit zwei Feldern nicht zu drei Farbzielen (Text) und nimmt der
   Werkzeugleiste in niedrigen Fenstern Platz (F-1034). Ist die rechte Leiste eingeklappt (Strg+Umschalt+B oder unter
   752 dp Fensterbreite), steht unten in der Werkzeugleiste stattdessen eine kleine Vorschau (wie Punkt 1); ein Klick
   öffnet die Leiste mit dem Farbabschnitt. Die Farbliste am Paar (`listeFarbe`) entfällt; Tauschen bleibt über ⇄ und
   Strg+Umschalt+X. Ändert ADR-0021 Nachträge 11 und 29 Punkt 1 sowie ADR-0031 Nachträge 3 (Leiste unter 752 dp),
   4 und 12 (Klick, Enter/Leertaste und Tab am Farbfeld links, F-817). **Unter 752 dp** öffnet ein Klick auf die
   Vorschau (oder Enter/Leertaste mit Fokus) die rechte Leiste als **Überlagerung** über der Leinwand mit offenem
   Farbabschnitt; Esc oder ein Klick daneben schließt sie (Sitzungs-QA 02.12., Q-2).
10. **Nach der Sitzungs-QA (02.12.2026, Fable, Q-1 bis Q-8) festgelegt:** (a) Das Kästchen setzt bei mehreren
    gewählten je Objekt nur die Deckkraft (aus 0, an deckend), der Farbton jedes Objekts bleibt (wie „Keine“ seit
    F-948). (b) „an“ nimmt die beim Ausschalten per Kästchen gemerkte Deckkraft und verbraucht sie; ohne Merker wird
    die Farbe **deckend** (nicht „Voreinstellung“ — ein geladenes Objekt hat keine). (c) Rand und Füllung von Rechteck
    und Ellipse sind nicht beide abschaltbar: Das Kästchen des letzten sichtbaren der beiden ist gesperrt (ändert
    ADR-0053 Nachtrag 4 Punkt 3 für den Rand des Rechtecks). (d) Das Kästchen lässt das aktive Feld samt gemerktem
    Farbton des Wählers stehen.
9. Umsetzung in Teilen: (a) Punkte 1 bis 4 und 6, 7; (b) Punkt 5; (c) Bildeffekte in derselben Form; (d) Punkt 8; danach die
   Drehbücher mit Leistenkoordinaten neu fahren. *Stand 03.12.2026:* a, b, c umgesetzt (Punkte 11 bis 13), d umgesetzt (Punkt 14).
   (Punkt 10 steht aus der Sitzungs-QA vor Punkt 9; die Zählung bleibt, damit Verweise gelten.)
11. **Umsetzung Teile a (Logik a, Oberfläche a2) und b (03.12.2026, Claude Opus 5.5):** `internal/ui/farbkopf.go` (`zeichneFarbkopf`,
    `zeichneFarbzeile`, Vorschau `zeichneFarbVorschau` über die Mini-Darstellung der Schnellstile `zeichneMini`, Stempel
    über `zeichneStempelSymbol`, Spotlight und Bildeffekte eigen; Schatten der Vorschau ohne Weichzeichnen, versetzt um
    höchstens 4 dp). Ausgestaltung: Zeilen 20 dp, drei Zeilen so hoch wie die Vorschau; rechts in jeder Zeile Platz
    für „▸“, damit die Farbfelder untereinander stehen. „▸“ steht nur bei eingeschaltetem Schatten (aus gibt es nichts
    einzustellen); die Einzelheiten (Richtung, Abstand, Weichheit) stehen zwischen Kopf und Wähler
    (`zeichneSchattenEinzelheiten`). Über der Farbfläche des offenen Wählers eine Zeile mit dem Namen des Ziels links
    und der Pipette rechts (`zeichnePipettenZeile`, statt der Reiter). `canvas.FarbZeile` trennt `Abschaltbar` (die
    Zeile hat ein Kästchen) von `Gesperrt` (Punkt 10 c). Esc an Kästchen, Zeile, ⇄ oder „▸“ klappt den Wähler zu, ist
    er schon zu, geht der Fokus an die Leinwand (`farbkopfTasten`, vor `tasten`). Der Wähler zählt für die Schwelle
    der Ebenen (`farbBedarf`) nur, wenn er offen ist. Die Bildeffekte zeigen ihre Zeilen Rahmen und Schatten im selben
    Kopf (Teil c, Punkt 12).
    Tests `internal/ui/farbpaar_einfach_test.go` und die angepassten der Leiste (die Wähler-Tests laufen mit
    aufgeklapptem Wähler, `neuerMenueLauf`), Mutanten `scripts/mutanten/farbkopf.json` (KF1–KF13) und angepasste in
    `farbpaar-klick`, `farbpaar-ring`, `farbziel-369`, `schatten`, `spotlight-treffer`, `ui-seitenleiste`,
    `bildeffekte`, `farbfelder`, `farbwaehler-318`, `farbwahl`; Sichtprobe `scripts/drehbuecher/farbkopf-428.txt`.
12. **Umsetzung Teil c (03.12.2026, Claude Opus 5.5):** Bei Auswählen ohne Auswahl steht der Abschnitt Farbe immer
    (`canvas.SeitenInhalt.Farbe`), mit den Zeilen *Border* und *Shadow*: ihre Kästchen schalten Rahmen und
    Schlagschatten (mit der Meldung des Menüs Bild, `bildeffektGeschaltet`), ihre Zeilen wählen das Farbziel; der Wähler
    klappt nur mit gewähltem Farbziel auf (`SeitenInhalt.EffektFarbe`), sonst färbte er das Werkzeug Auswählen. „▸“ der
    Zeile *Shadow* zeigt Richtung, Abstand und Weichheit des Schlagschattens (`zeichneEffektSchatten`). Der Abschnitt
    „Image effects“ trägt nur noch die Rahmenbreite (bei eingeschaltetem Rahmen, „Border width“) und das Kästchen
    „Rounded corners“ mit dem Radius; seine Kästchen Border und Drop shadow und die Farbfelder entfallen (ändert ADR-0060
    Nachtrag 7 Punkte 1 und 3). Die Vorschau zeigt ein kleines Bild mit Rahmen, Ecken und Schatten. Mutanten BE131,
    BE134, BE143, BE160, BE161, BE163 (`bildeffekte.json`), KF9, KF10 (`farbkopf.json`), SH41, SH45, SH47
    (`schatten.json`); Sichtprobe `scripts/drehbuecher/bildeffekte-kopf-428.txt`.
13. **Nach der Kritik (03.12.2026, Fable, F-1310 bis F-1318):** (a) Ob der Wähler steht, entscheidet eine Stelle
    (`editor.waehlerSteht`: aufgeklappt und, bei den Bildeffekten, mit gewähltem Farbziel) für Zeichnen, Platzrechnung
    und Esc. (b) „teils“ am Kästchen rechnet canvas über alle gewählten Träger (`FarbZeile.Teils`). (c) Aufgeklappte
    Schatten-Einzelheiten zählen zur Platzrechnung (`schattenEinzelDp`); ein Klick auf eine Zeile oder „▸“ rollt die
    Leiste nicht, weil das die geklickte Zeile unter dem Zeiger verschöbe — was unten nicht passt, erreicht das Mausrad
    (Nachtrag 8). (d) Verschwindet ein Knopf des Kopfs mit Fokus, geht der Fokus an die Leinwand (`hatteFokus`, wie
    F-574). (e) Esc klappt den Wähler auch mit Fokus an Pipette und Farbfeldern zu (Punkt 4 „im Abschnitt“). (f) Die
    Zeile eines ausgeschalteten Schattens, Rahmens oder Schlagschattens wählt nichts; der Hinweis sagt, dass erst das
    Kästchen einschaltet. (g) **Ausnahme zu Punkt 3:** Rahmen und Schlagschatten der Bildeffekte kommen beim Einschalten
    mit der Voreinstellung zurück, nicht mit der zuletzt gewählten Farbe (der Effekt liegt am Dokument; aus heißt nicht
    gesetzt, ADR-0060). Tests `internal/ui/farbkopf_zustand_test.go`, Mutanten KF14–KF20.
14. **Umsetzung Teil d (03.12.2026, Claude Opus 5.5; Punkt 8, F-1308):** Farbpaar (`farbpaarRahmen`, `paarRing`,
    `paarFeld`, Knöpfe `fuellung` und `tausch`) und Farbliste (`listeFarbe`, `menueEintrag.farbe`, `farbName`) sind
    entfernt. Steht die Leiste nicht angedockt (`seiteAngedockt`: eingeblendet und Platz genug) und hat das Werkzeug
    bzw. die Auswahl eine Farbe, zeichnet `farbKnopf` unten in der Werkzeugleiste die Vorschau des Kopfs
    (`zeichneFarbVorschau`) mit dem Hinweis „Color: show in the sidebar“. Ein Klick (Enter, Leertaste über Gio)
    ruft `farbKnopfGeklickt`: Passt die Leiste ins Fenster, klappt sie auf (`seiteZu = false`), sonst liegt sie als
    Überlagerung über der Leinwand (`seiteUeber`, gezeichnet nach der Leiste unten, die Leinwand behält ihre Breite);
    in beiden Fällen klappt der Abschnitt Farbe auf, mit Vorrang vor den Ebenen und ins Bild gerollt
    (`farbeAufklappen`, wie Nachtrag 12). Unter der Überlagerung meldet `ueberlagerungAnmelden` eine Fläche über dem
    Fenster unter der Menüzeile an: ein Druck daneben schließt sie und wirkt sonst nicht; Esc schließt sie ebenso
    (`ueberlagerungAuswerten`, vor `tasten`, nicht bei offener Liste oder Übersicht); beide geben den Fokus an die
    Leinwand. Wird das Fenster breit genug, endet die Überlagerung (`seiteUeberlagert`), dann gilt wieder `seiteZu`.
    `seiteSichtbar` = angedockt oder überlagert. Tests `internal/ui/farbpaar_klick_test.go`
    (`TestFarbpaarKlickSchmalUeberlagerung` u. a.), Mutanten FK4, FK5, FK10–FK15 (`farbpaar-klick.json`), QA-U4b,
    S187-11 (`ui-seitenleiste.json`); gestrichen mit dem Farbpaar FR1–FR3, F359-2, QA-U4a (gleichwertig: ohne Farbe
    keine Vorschau), QA-U7, QA-U15, QA-A6, N8, S187-8, U219-1, U219-2, KU219-1, KU219-2, KU219-4, KU219-6.
15. **Nach der Kritik zu Teil d (03.12.2026, Fable, F-1319 bis F-1322, Karte #433):** (a) Bei scharfer Pipette meldet
    die Überlagerung keine Fläche daneben an: der Klick ins Bild nimmt die Farbe, die Leiste bleibt offen. (b) Esc
    gehört zuerst Menüliste, Übersicht, Schriftliste, einem laufenden Zug (Farbfläche, Regler) und der Pipette —
    dort bricht `Sitzung.Esc` in Stufen ab, erst das nächste Esc schließt die Überlagerung. (c) **Strg+Umschalt+B**
    (Ansicht → Seitenleiste) öffnet und schließt unter 752 dp die Überlagerung, auch bei Werkzeugen ohne Farbe (dort
    gibt es keine Vorschau); der Haken folgt dem, was zu sehen ist (`seiteGezeigt`, Breite des letzten Bilds
    `seiteBreit`). (d) Klappt die Vorschau im breiten Fenster die Leiste auf, geht der Fokus an die Leinwand (die
    Vorschau verschwindet, wie F-574); Esc und ein Klick daneben geben ihn ebenfalls der Leinwand. (e) Hinter der
    Übersicht F1 und der Einstellungstafel wirken Werkzeugknöpfe und Vorschau nicht, auch nicht per Leertaste, die
    Gio am Knopf selbst bedient (F-1321, F-257). (f) Festlegung: ein Werkzeugwechsel lässt die Überlagerung stehen
    (sie zeigt dann das Werkzeug), Wechsel der Aufnahme und volle Bibliotheksansicht schließen sie. Tests
    `internal/ui/farbvorschau_ueberlagerung_test.go`, Mutanten FK16–FK29 (`farbpaar-klick.json`), nachgezogen
    S187-11, QA-U4b, QA-U5. **Nach dem Verify (03.12.2026, Fable, F-1323):** (g) Der Bereichsmodus der Texterkennung zählt wie
    die Pipette (keine Fläche daneben, Esc beendet zuerst ihn). (h) Auch die Überschriften Farbe, Ebenen, Schnellstile
    und „▸“ wirken nicht hinter der Übersicht. (i) F2 bzw. Umbenennen im schmalen Fenster öffnet die Überlagerung,
    statt mit „Fenster zu schmal“ abzulehnen. (j) Die Breite für den Haken (`seiteBreit`) gilt auch bei offener
    Bibliotheksansicht. Esc bei laufender Texteingabe schließt zuerst die Überlagerung, der Text bleibt (Stufen).
    Tests `TestUeberlagerungTextBereich`, `TestLeertasteUeberschriftHinterUebersicht`, `TestUmbenennenSchmalUeberlagerung`,
    `TestUeberlagerungWechselSchliesst`, Mutanten FK30–FK35.

## Nachtrag 18 (03.12.2026): Kästchen „More options“ je Werkzeug (Karte #371)

**Status:** Akzeptiert (Claude Opus 5.5). Andi, 27.11.2026, Antwort „a“ auf Nachtrag 13 Punkt 4: ein Kästchen je
Werkzeug, das seltene Einstellungen ein- und ausblendet, damit die Leiste kürzer wird. Muster
`tmp/sprint14/muster371/muster.png` abgenommen am 03.12.2026; das Kästchen steht nach Andis Hinweis am Ende des
Werkzeug-Abschnitts, nicht im Abschnitt Farbe.

1. **Name:** „More options“ / „Mehr Optionen“. „Erweitert“ heißt schon der Bereich unter der Palette im Abschnitt Farbe;
   zwei gleiche Namen mit verschiedener Wirkung verwirren. Der Arbeitsname „Mehr Einstellungen“ aus Nachtrag 13 Punkt 4
   ist damit ersetzt; Weichheit und Abstand des Schattens bleiben hinter „▸“ an der Zeile Schatten (Nachtrag 17
   Punkt 5), nicht hinter diesem Kästchen.
2. **Ort:** letzte Zeile des Werkzeug-Abschnitts, nach Vergrößerung und vor dem Hinweis und dem Abschnitt Farbe. Ein
   Kästchen wie „Fixed width“ (`zeichneKaestchen`), `internal/ui/mehroptionen.go`; in der Fokusfahrt nach „Fixed width“.
3. **Selten sind:** Strichart (Pfeil, Kasten, Ellipse, Lupe, Textmarker, Freihand, Spotlight), die Spitze am Anfang des
   Pfeils, Unterstrichen und Durchgestrichen (Fett und Kursiv bleiben), die Ausrichtung, „Fixed width“ eines gewählten
   Texts, die Form der Lupe. Beim Spotlight bleibt die Form sichtbar: Sie ist die Sache selbst (ADR-0053 Punkt 7).
4. **Je Werkzeug, Voreinstellung aus:** Das Kästchen zeigt sich nur bei Werkzeugen mit seltenen Einstellungen (Strich
   oder Text). Sein Zustand ist Teil des Stils je Werkzeug (`canvas.Stil.MehrOptionen`, Text und Sprechblase teilen
   sich einen); bei einer Auswahl gilt das Werkzeug des Objekts (bei mehreren das der Hauptauswahl). Gemerkt in
   `tools.ini` als `more_options = yes|no` (`settings.WerkzeugStil.MehrOptionen`). Kein Rückgängig-Schritt, keine
   Angabe am Objekt; Schnellstile tragen ihn nicht. Es wirkt auch während des Speicherns (Bedienung, kein Bearbeiten).
5. **Logik ohne Gio:** `canvas.SeitenInhalt` trägt `MehrOptionen`, `Mehr` und die seltenen Zeilen `Strichart`,
   `KopfAnfang`, `TextSelten`; ist `Mehr` aus, sind sie sowie `FesteBreite` und (bei der Lupe) `Lupenform` aus.
   Schalten über `Sitzung.SchalteMehrOptionen`.
6. **Bewusste Grenze:** Eine ausgeblendete Einstellung wirkt weiter. Ein gestrichelter Pfeil bleibt gestrichelt, auch
   wenn die Leiste die Strichart nicht zeigt; das Bild zeigt sie.
7. **Folgen für Drehbücher:** Sichtproben mit festen Leistenkoordinaten unter Pfeil, Text oder Lupe (etwa
   `pfeilform-351.txt`, `textfeld-320.txt`, `lupenform-322.txt`) brauchen jetzt erst einen Klick auf das Kästchen;
   sie werden beim nächsten Lauf nachgezogen (fahren, nicht umrechnen). Neue Sichtprobe
   `scripts/drehbuecher/mehr-optionen-371.txt`.
8. **Prüfung:** `TestMehrOptionenJeWerkzeug`, `TestMehrOptionenBeiAuswahl` (canvas), `TestMehrOptionenKaestchen` (ui),
   Fokusfahrt in `TestTabFolgtDerReihenfolgeDerFussfelder`; Mutanten `scripts/mutanten/mehr-optionen.json`.
9. **Nach der Kritik (Fable, F-1333, F-1334):** Das Kästchen wirkt nicht hinter der Übersicht F1. Bei mehreren
   gewählten gilt es für alle gewählten Arten mit seltenen Einstellungen: an, sobald eine davon an ist; Schalten setzt
   alle (`mehrWerkzeuge`). Die Form bleibt sichtbar, sobald ein Spotlight gewählt ist.

## Nachtrag 19 (04.12.2026): Werkzeugleiste mit Gruppen, ausklappbar mit Namen (Karte #223)

Muster: `docs/adr/bilder/0031-werkzeugleiste-gruppen-muster.png` (Muster 2). Entschieden von Andi am 04.12.2026
(„ich würde deiner Empfehlung folgen — also B für schmal und ausklappbar (C), dort aber die Werkzeuge einzeln
aufklappbar machen“; Fragen 2 und 3 „ja“, danach „ok“ zu Schwärzen als Voreinstellung und zum Zuschneiden-Menü).

1. **Einspaltig bleibt.** Zweispaltig ist verworfen: Es nimmt der Leinwand immer Breite und reißt zusammengehörige
   Werkzeuge auseinander.
2. **Eingeklappt (Voreinstellung): Gruppenknöpfe.** Neun Knöpfe statt siebzehn:
   - Auswählen (V) · Bereich (Q)
   - **Linie / Pfeil:** Pfeil (A) · **Linie (I, neu)** · Freihand (F)
   - **Form:** Rechteck (R) · Kreis / Ellipse (E) · **Vieleck (G, neu, eigene Karte und ADR)**
   - **Text:** Text (T) · Sprechblase (K) · Textmarker (H)
   - Nummer (N)
   - Stempel (S)
   - **Lupe:** Lupe (M) · Spotlight (L)
   - **Unkenntlich:** Schwärzen (B, Voreinstellung — Verpixeltes lässt sich bei bekannter Schrift teils zurückraten,
     Schwarz nicht) · Verpixeln (P) · Weichzeichnen (U)
   - **Zuschneiden:** Zuschneiden (C) · Stauchen (X) · unter einem Strich die Handlungen „Bildgröße …“ und „Rand
     hinzufügen“ (Menü Bild; keine Werkzeuge)

   Ein Knopf mit mehreren Varianten trägt unten rechts ein kleines Dreieck. Langer Druck (≈ 400 ms) oder Rechtsklick
   öffnet die Liste der Varianten (Symbol, Name, Kürzel) über die Menü-Mechanik; der Knopf zeigt danach die zuletzt
   gewählte Variante (gemerkt je Gruppe). Ein kurzer Klick wählt diese Variante. Jedes Kürzel wählt seine Variante
   direkt und macht sie zur gezeigten.
3. **Ausgeklappt: Namen und Kürzel.** Über „«/»“ unten in der Leiste und Menü Ansicht → „Tool names“ wird die Leiste
   etwa 150 dp breit und zeigt jede Gruppe mit Überschrift und kleinem Dreieck davor (▾ offen, ▸ zu); jede Gruppe
   klappt einzeln auf und zu, eine zugeklappte zeigt ihre gewählte Variante. Gruppen mit nur einem Werkzeug stehen
   ohne Überschrift. Ausgeklappt/eingeklappt und die zugeklappten Gruppen werden in `settings.ini` gemerkt.
4. **Neue Variante Linie:** ein Pfeil ohne Spitzen als eigenes Werkzeug mit eigenem Stil (`tools.ini` `[line]`); das
   Objekt bleibt ein `document.Pfeil` (kein Formatwechsel). Vieleck folgt mit eigener ADR.
5. Menü „Werkzeuge“ folgt denselben Gruppen (Trennstriche statt Überschriften) und wird damit kürzer (F-1034).
6. Die Leiste schrumpft weiter in niedrigen Fenstern (F-516); mit neun Knöpfen erst unter rund 400 dp Fensterhöhe.

## Nachtrag 20 (04.12.2026): Was Nachtrag 19 offenließ — umgesetzt (Karte #223)

Entschieden von Claude Opus 5.5 bei der Umsetzung (Auftrag: „was der Nachtrag offen lässt, entscheide selbst“). Code
`internal/ui/werkzeuggruppen.go` (Gruppen, Zustand `editor.wl`, Auswertung, ausgeklappte Leiste),
`werkzeugRahmen`/`zeichneWerkzeugleiste` in `internal/ui/oberflaeche.go`.

1. **Gezeigte Variante.** Je Gruppe gilt die zuletzt gewählte Variante (`werkzeugLeiste.gezeigt`), nur im Fenster,
   nicht in `settings.ini` — wer das Fenster neu öffnet, sieht die Voreinstellungen (erste Variante, beim
   Unkenntlichmachen Schwärzen). Sie folgt jedem Werkzeugwechsel, gleich auf welchem Weg (Kürzel, Menü, Liste, Zeile,
   die Spitze der Sprechblase), weil sie aus dem aktiven Werkzeug nachgeführt wird (`folge`). Der Hinweis am Knopf
   nennt die gezeigte Variante mit Kürzel und danach die übrigen der Gruppe („Arrow (A) · Line (I) · Freehand (F)“).
2. **Langer Druck und Rechtsklick.** Die Liste öffnet nach 400 ms noch während des Drucks (`variantenDruckZeit`,
   `langerGruppenDruck`, Wecken zum Zeitpunkt); das Loslassen danach wählt nichts (`langStart`). Rechtsklick über ein
   eigenes Zeigerziel mit PassOp (`rechtsAnmelden`, wie die Vorschauen der Leiste unten). Knöpfe ohne Varianten (Nummer,
   Stempel) haben kein Dreieck und keine Liste. Die Liste ist `listeVarianten` der Menü-Mechanik, rechts neben dem Knopf
   (Anker `wl.anker`, Fokus zurück an den Knopf), mit einer Spalte für das Symbol (auch im Menü Werkzeuge,
   `variantenSymbolDp`). Per Tastatur gibt es keinen eigenen Weg in die Liste: Die Buchstaben und das Menü Werkzeuge
   erreichen jede Variante; Enter am fokussierten Knopf wählt die gezeigte.
3. **Linie.** Neues Werkzeug `canvas.WerkzeugLinie` (am Ende der Aufzählung), Taste **I** (frei, auch Strg+I), Symbol
   `icons.Linie` (schräger Strich, Enden wie beim Pfeil). Ein Pfeil, dessen beide Enden „keine“ tragen und der nicht
   multipliziert, gilt für Leiste, Ebenenliste und Schnellstile als Linie (`canvas.istLinie`, `objektWerkzeug`) — ohne
   Formatwechsel, auch in älteren Dateien; ADR-0021 Nachtrag 20 nannte „beide keine“ schon eine Linie. Das Werkzeug
   Linie legt immer keine Spitze an und zeigt keinen Pfeil-Stil; eine gewählte Linie zeigt ihn, damit eine Spitze sie
   wieder zum Pfeil machen kann. Der Stil der Linie merkt dabei keine Spitze (einzeln und bei mehreren). Eigener Stil
   `tools.ini` `[line]` mit den Schlüsseln der Freihand (color, width, line_style, border, shadow_on, shadow,
   more_options), Rand wie am Pfeil. Eigene Schnellstil-Art `line` (`canvas.SchnellLinie`, `settings.ArtLinie`) mit den
   eingebauten Stilen des Pfeils, wie die Freihand — der Aufwand war gering. `--annotate`/MCP bleiben beim Typ `arrow`
   mit `start_head`/`end_head` `none`.
4. **Zuschneiden.** Unter dem Strich stehen „Image size …“ und „Add margin“. Weil das Menü Bild keinen Dialog für die
   Größe hat, öffnet „Image size …“ eine zweite Liste an derselben Stelle (`listeBildgroesse`) mit dem, was das Menü Bild
   für die Ausgabeskala bietet: „Scale down“, „Scale up“, „Original size“ (ADR-0059 Nachtrag 3 Punkt 5). Die
   ausgeklappte Leiste zeigt diese Handlungen nicht; sie stehen im Menü Bild.
5. **Gemerkt in `settings.ini`:** Abschnitt `[toolbar]` mit `names = yes|no` (Voreinstellung no) und je Gruppe mit
   Überschrift `open-select`, `open-lines`, `open-shapes`, `open-text`, `open-magnifier`, `open-redact`, `open-crop`
   (yes|no, Voreinstellung yes; `settings.WerkzeugGruppen`). Ein Schlüssel je Gruppe statt einer Liste, damit die
   Einstellungstafel sie als Schalter zeigen kann: im Reiter General unter der Sprache (in `settings.Werte` und
   `tafelZeilen` am Ende, damit die Stellen der übrigen Zeilen bleiben). „«/»“, Menü Ansicht → „Tool names“ und ▾/▸
   schreiben sofort über `merkeEinstellung` (`merkbar` um diese acht Schlüssel erweitert,
   `TestMCPErreichtDenSchreiberNicht` führt `werkzeuggruppen.go`); scheitert das Schreiben, bleibt die Ansicht und die
   Fußzeile sagt es. Die Tafel wirkt beim Speichern sofort, wenn sie `[toolbar]` geändert hat, ein Import ebenso
   (`werkzeugleisteUebernehmen`, die gezeigten Varianten bleiben). Im Drehbuch-Lauf beginnt die Leiste mit der
   Voreinstellung und schreibt nichts (wie die Leiste der letzten Aufnahmen). Für das Archiv der Einstellungen sind die
   Schlüssel unbedenklich (keine Freigabe).
6. **Maße.** Eingeklappt bleibt die Leiste 52 dp breit; unten steht der Umschalter „«/»“ (22 dp hoch), darüber neun
   Knöpfe zu 40 dp und die Vorschau der Farbe. Voll groß bleiben sie ab rund 570 dp Fensterhöhe (Knöpfe, Abstände,
   Farbe und Umschalter; Nachtrag 19 Punkt 6 schätzte 400 dp ohne Farbe und Umschalter); bei 420 dp sind sie noch rund
   27 dp, kleiner als `werkzeugKnopfMinDp` 12 werden sie wie bisher nicht. Ausgeklappt ist die Leiste **164 dp** breit
   (Nachtrag 19: „etwa 150“; „Weichzeichnen“ mit Einzug, Symbol und Kürzel passte darin nicht): Zeilen 26 dp, in
   niedrigen Fenstern bis 18 dp, reicht das nicht, rollt die Leiste mit dem Rad (Balken rechts, Anmeldung im
   Ausschnitt vor dem Inhalt wie `seitenrollen.go`). Die Schwelle für die rechte Leiste (`seitePasst`) rechnet weiter mit
   52 dp: Ausgeklappt bleibt bei Fenstern knapp über 752 dp weniger als `minLeinwandDp` Leinwand (bewusst, sonst klappte
   das Ausklappen links die Leiste rechts weg).
7. **Menü Werkzeuge** listet alle neunzehn Werkzeuge in den Gruppen der Leiste, ein Trennstrich vor jeder Gruppe
   (`werkzeugMenue`), mit Symbol. Die Übersicht F1 legt Pfeil und Linie auf eine Zeile („Arrow / line A / I“, wie
   „Select / area“; `hilfeWerkzeugPaare`), damit sie weiter ins Startfenster passt (F-705).
8. **Bedienung per Tastatur:** Tab läuft durch die neun Knöpfe, dann die Vorschau der Farbe, dann den Umschalter;
   ausgeklappt durch Überschriften und Zeilen. Die Knöpfe heißen im Code nach ihrer ersten Variante
   (`editor.knoepfe.auswahl`, `pfeil`, `kasten`, `text`, `nummer`, `stempel`, `lupe`, `schwaerzen`, `zuschneiden`;
   `gruppenKnopf`).
9. **Prüfung:** `internal/canvas/linie_test.go`, `internal/ui/werkzeuggruppen_test.go` (Gruppen decken alle Werkzeuge,
   gezeigte Variante, Rechtsklick, langer Druck mit eigener Uhr `menueLauf.jetzt`, Zuschneiden mit Handlungen,
   ausgeklappt mit Merken, niedriges Fenster und Rad, Tafel), `TestWerkzeugleisteImDrehbuchLaufSchreibtNicht` (Probe-Build),
   `TestWerkzeugGruppenImLeser` (settings); Mutanten
   `scripts/mutanten/werkzeugleiste.json` (WL1–WL35 ohne WL13, gleichwertig: Gio meldet das Loslassen über der Liste als Abbruch; WL34 und WL35 mit Tag probe); Sichtprobe `scripts/drehbuecher/werkzeugleiste-223.txt`. Drehbücher
   mit festen Knopf-Koordinaten der Leiste sind nachgezogen (`oberflaeche-187`, `hilfe-modal-274`, `farbvorschau-428`,
   `farbvorschau-428-breit`, `rueckfall-leiste-schmal`, `rueckfall-klick-ohne-zeiger`; `farbpaar-219` ist abgelöst).

## Nachtrag 21 (04.12.2026): Nach der Kritik an Karte #223 (F-1432 bis F-1437)

Kritik von Claude Fable 5.2 (`tmp/s14/bericht-kritik-223.md`), Nacharbeit und Entscheidungen von Claude Opus 5.5
(Auftrag: „entscheide, begründe“).

1. **Werkzeug Pfeil mit beiden Spitzen „keine“ (F-1432).** Bisher galt ein Pfeil ohne Spitzen überall als Linie; war
   das aktive Werkzeug der Pfeil mit „keine/keine“ (über die Leiste oder aus einer älteren `tools.ini`, in der so
   Linien gezeichnet wurden), merkte das eben gezeichnete und gewählte Objekt Breite und Farbe im Stil `[line]`, und eine
   Spitze am Objekt kehrte nicht ins Werkzeug zurück. **Entscheidung:** Ist das aktive Werkzeug der Pfeil, gilt ein
   Pfeil ohne Spitzen für Stil-Ziel, rechte Leiste, Farbziele und Schnellstile als Pfeil (`canvas.Sitzung.werkzeugVon`
   statt `objektWerkzeug` an allen Stellen, die einen Stil merken oder die Leiste füllen). Mit Auswählen, dem Werkzeug
   Linie und in der Ebenenliste bleibt er eine Linie (Nachtrag 20 Punkt 3 gilt dort unverändert). **Verworfen:** „Linie
   nur, wenn das Objekt mit dem Werkzeug Linie entstand“ bräuchte eine Herkunft am Objekt (Formatwechsel oder Merker,
   der Rückgängig und Wechsel überdauern müsste); „das Werkzeug Pfeil lässt keine/keine nicht zu“ bzw. eine alte
   `tools.ini` beim Laden auf die Voreinstellung setzen änderte gespeicherte Stile still und nähme den bisherigen Weg
   zu Linien. Alte `tools.ini` und `styles.ini` bleiben so unverändert gültig: `[arrow] end_head = none` zeichnet
   weiter Pfeile ohne Spitzen, und deren Änderungen bleiben im Werkzeug Pfeil. Tests
   `internal/canvas/pfeil_ohne_spitzen_test.go`, Mutanten WL36–WL40.
2. **Tests der Leiste (F-1433).** Die 13 überlebenden Handmutanten der Kritik sind Mutanten in
   `scripts/mutanten/werkzeugleiste.json` (WL41–WL51) mit Tests in `internal/ui/werkzeuggruppen_sperren_test.go`:
   Leertaste an Zeile, Überschrift und Umschalter hinter Übersicht und Tafel, Rechtsklick und langer Druck während des
   Speicherns (die Sperre `an()` ist dort die einzige: hinter Übersicht und Tafel erreicht kein Zeiger den Knopf),
   „Add margin“ und „Image size …“ grau, Import übernimmt `[toolbar]`, Schreibfehler in der Fußzeile, langer Druck an
   Nummer und Stempel ohne Liste, Ausklappen beginnt oben. M9 (weggerollte Zeilen angemeldet) ist mit Punkt 3 jetzt
   gewollt; M11 (`p.Cancelled`) ist mit der Zeile gestrichen: ein beendeter oder abgebrochener Druck ist nicht mehr
   `Pressed()`, die Prüfung war unerreichbar.
3. **Ausgeklappt im niedrigen Fenster (F-1434).** Nach einem Werkzeugwechsel (gleich auf welchem Weg) und nach dem
   Ausklappen rollt die Zeile des aktiven Werkzeugs ins Bild (bei zugeklappter Gruppe ihre Überschrift); eine Zeile oder
   Überschrift, die eben den Tastaturfokus bekommen hat, ebenso (`werkzeugNamenZeigen`, Vorbild `menue.aktivZeigen`).
   Gerollt wird nur beim Wechsel, damit das Rad nicht gegen einen stehenden Fokus kämpft. Weggerollte Zeilen bleiben im
   Ausschnitt ohne Fläche angemeldet, damit Tab sie erreicht; ihre Rahmen (`zeileRahmen`, `kopfRahmen`) bleiben leer.
   Mutanten WL52–WL56.
4. **Zweiter Rechtsklick (F-1435).** Ist eine Liste offen (Varianten, „Image size …“, Kontextmenü der Leinwand oder
   jede andere), öffnet ein Rechtsklick auf einen anderen Gruppenknopf mit Varianten dessen Liste direkt (wie
   `kontextErneut`, Kritik K-6 #313a); auf den Knopf der eigenen Liste schließt er nur. Die Lagen der Knöpfe gelten
   nicht hinter Bibliothek, Tafel und Übersicht und nicht ausgeklappt (`gruppenKnopfBei`). Ein Linksklick schließt
   weiter nur, wie bei Menütiteln. Mutanten WL57–WL60.
5. **Langer Druck (F-1436)** öffnet nur, solange der Zeiger auf dem Knopf steht (`c.Hovered()`): Gio hält den Druck am
   Knopf, auch wenn der Zeiger ihn verlassen hat. Kehrt der Zeiger gedrückt zurück, öffnet die Liste dann. Mutant WL61.
6. **Berichtigung zu Nachtrag 19 Punkt 5 (F-1437).** Das Menü „Werkzeuge“ wird mit den Gruppen nicht kürzer: Es hat
   neunzehn Einträge (die Linie ist neu, die Trennstriche ersetzen keine Einträge) und acht Trennstriche, ist also
   länger als vorher. F-1034 ist über das Rollen langer Listen (Karte #426)
   erledigt, nicht über die Gruppen; Nachtrag 20 Punkt 7 nennt die Zahl richtig.

## Nachtrag 22 (04.12.2026): Nachlauf zum Verify an Karte #223 (F-1444 bis F-1447, F-1421, F-1422)

Verify von Claude Fable 5.2 (`tmp/s14/bericht-verify-223.md`), Umsetzung und Entscheidungen von Claude Opus 5.5
(Karte #439).

1. **Schnellstile am Pfeil ohne Spitzen (F-1444).** Nachtrag 21 Punkt 1 hatte Leiste und `SchnellArt` auf das Werkzeug
   Pfeil umgestellt, der Stand des Objekts (`objektStand`) trug aber weiter die Art Linie: keine Kachel wurde orange,
   „+“ legte den Stil unsichtbar unter den Linien ab, beliebig oft. **Entscheidung:** `Sitzung.stand(a)` gibt dem Stand
   eines gewählten Objekts die Art a; `stilObjekt` liefert das Objekt nur, wenn `werkzeugVon` diese Art ergibt. Damit
   gelten „passend“, „+“, „doppelt“ und die Grenze von 16 eigenen für die Art, deren Kacheln die Leiste zeigt.
   `objektStand` selbst bleibt ohne Sitzung (Art nach dem Objekt allein). Test
   `internal/canvas/pfeil_ohne_spitzen_stile_test.go` (`TestSchnellstilPfeilOhneSpitzen`), Mutanten WL62, WL63.
2. **Zweige für mehrere gewählte (F-1445).** Der Verify hielt sie mit aktivem Werkzeug Pfeil für unerreichbar. Sie sind
   erreichbar: Ein Rechtsklick auf ein Mitglied einer Gruppe wählt die ganze Gruppe und lässt das Werkzeug stehen
   (`KontextBei` → `waehleHaupt` → `waehleGruppe`). Deshalb gibt es Tests statt einer Begründung: In einer Gruppe aus
   Pfeil ohne Spitzen und Pfeil gilt der Pfeil ohne Spitzen mit Werkzeug Pfeil auch für mehrere als Pfeil — Farbziele
   heißen nach dem Pfeil, Breite und „More options“ merkt `[arrow]`, Ersatzwerte von Schatten und Rand kommen aus
   `[arrow]`, ein Schnellstil des Pfeils trifft ihn (`TestPfeilOhneSpitzenInGruppeGiltAlsPfeil`,
   `TestFarbzielArtPfeilOhneSpitzen`; Mutanten WL64–WL70). Gleichwertig bleibt nur die Stelle in `seitenleisteRoh`,
   die die Abschnitte mehrerer sammelt (WL71): Pfeil und Linie haben dieselben Abschnitte. In der Oberfläche decken
   neue Tests den zweiten Rechtsklick während des Speicherns (WL72), Fokus und aktives Werkzeug an einer zugeklappten
   Gruppe (WL73, WL74) und den leeren Rahmen einer weggerollten Überschrift (WL75), Datei
   `internal/ui/werkzeuggruppen_nachlauf_test.go`.
3. **„Tool names“ über Tafel oder Import (F-1446).** `werkzeugleisteUebernehmen` setzt beim Wechsel der Namen Versatz
   und `aktivGezeigt` zurück wie der Umschalter «/»: Die Leiste beginnt oben und zeigt das aktive Werkzeug. Bleiben die
   Namen (die Tafel speichert etwas anderes), bleibt der Versatz. Mutant WL76.
4. **Rechtsklick auf einen Gruppenknopf bei offener Überlagerung der rechten Leiste (F-1447).** Ohne Liste schließt er
   nur die Überlagerung (Klick daneben); mit offener Liste öffnete er die Varianten und ließ die Überlagerung stehen.
   **Entscheidung:** Bei stehender Überlagerung gibt es keinen Gruppenknopf unter dem Zeiger (`gruppenKnopfBei` wie
   hinter Bibliothek, Tafel, Übersicht): Ein Rechtsklick dort schließt die offene Liste bzw. die Überlagerung und
   öffnet keine Varianten. Erst der nächste Rechtsklick tut es. Mutant WL77 (WL60 nachgezogen).
5. **Schwelle der rechten Leiste (F-1421).** `seitePasst` rechnet weiter mit der eingeklappten Werkzeugleiste
   (52 dp, Schwelle 752 dp), nicht mit 164 dp. **Begründung:** Die Schwelle ist eine feste Fensterbreite; hinge sie an
   „Tool names“, wechselte das Ausklappen zugleich die rechte Leiste zwischen angedockt und Überlagerung — zwei
   Umbauten auf einen Klick, und das Zurückklappen holte die Leiste unerwartet zurück. Wer die Namen ausklappt, gibt
   der Leiste bewusst Breite; im schmalsten angedockten Fenster (752 dp) bleiben 288 dp Leinwand, und die rechte Leiste
   lässt sich mit Strg+Umschalt+B einklappen. `seitePasst` bleibt eine Funktion ohne Editor (neun Aufrufer).
6. **Varianten per Tastatur (F-1422).** Umschalt+F10 an einem Gruppenknopf mit Fokus öffnet seine Varianten per Taste
   (erster Eintrag mit Fokus, Pfeile und Enter wählen, Esc gibt den Fokus an den Knopf zurück) — wie das Kontextmenü
   per Taste, denn die Liste ist das Kontextmenü des Knopfs. An Knöpfen ohne Varianten (Nummer, Stempel) und
   ausgeklappt bleibt Umschalt+F10 beim Kontextmenü der Leinwand (ausgeklappt sind die Gruppenknöpfe nicht gezeichnet
   und nehmen keinen Fokus; eine eigene Prüfung dafür ist mit Punkt 7 gestrichen). Pfeil ↓ ist
   verworfen: In der Leiste ist er keine übliche Taste, und die Kürzel wählen jede Variante ohnehin direkt
   (Nachtrag 20). Die Übersicht F1 bekommt keine Zeile (Umschalt+F10 steht dort als Kontextmenü). Tests
   `TestVariantenPerTaste`, Mutanten WL78–WL80, KV15 nachgezogen.
7. **Nach dem Verify an Karte #439 (Claude Fable 5.2, `tmp/s14/bericht-verify-439.md`; F-1456 bis F-1458).**
   (a) Steht die rechte Leiste als Überlagerung, schließt Umschalt+F10 an einem Gruppenknopf wie der Rechtsklick
   (Punkt 4) nur sie und öffnet keine Varianten; der Fokus bleibt am Knopf, ein zweites Umschalt+F10 öffnet sie (F-1456,
   `TestUmschaltF10MitUeberlagerung`, WL81). (b) „Image size …“ aus per Taste geöffneten Varianten öffnet die
   Unterliste ebenfalls per Taste: erster Eintrag mit Fokus, Esc gibt den Fokus an den Gruppenknopf zurück
   (`menueSchliesse` lässt `perTasteOffen` stehen; F-1457, `TestBildgroessePerTaste`, WL82, WL17 nachgezogen). (c) Die
   Prüfung `if e.wl.namen` in `variantenPerTaste` war unerreichbar und ist gestrichen; dass ausgeklappt kein
   Gruppenknopf den Fokus nimmt, hält `TestAusgeklapptKeinGruppenknopfMitFokus` fest (F-1458).
8. **Fensterhöhe bei ausgeklappter Leiste (F-1455).** Ändert sich die Höhe der Sicht (Fenster höher oder niedriger),
   rollt die Zeile des aktiven Werkzeugs ins Bild (`werkzeugLeiste.sichtZuletzt` setzt `aktivGezeigt` zurück). Mit dem
   Rad kollidiert das nicht: Das Rad ändert die Höhe nicht, gerollt wird nur im Bild nach einer Höhenänderung, und
   `rollZeige` verschiebt nur so weit wie nötig. Beim Ziehen am Fensterrand folgt die Leiste in jedem Bild dem aktiven
   Werkzeug — gewollt, sonst verschwände es beim Verkleinern. `TestFensterhoeheRolltZumAktiven`, WL83.

## Nachtrag 23 (05.12.2026): Unterstrichen und Durchgestrichen immer (Karte #447)

**Status:** Akzeptiert (Claude Opus 5.5). Echtprobe Andi 05.12.: „Warum gibt es beim Schriftstil nicht unterstrichen und
durchgestrichen?“ Beides stand nach Nachtrag 18 hinter „More options“ und wurde dort nicht gefunden.

1. Die Zeile „Style“ zeigt beim Text immer F K U S. Die vier Knöpfe passen in dieselbe Zeile; die Leiste wird dadurch
   nicht höher, Drehbücher mit festen Leistenkoordinaten bleiben gültig.
2. Hinter „More options“ bleibt beim Text nur die Ausrichtung (und „Fixed width“). `SeitenInhalt.TextSelten` steuert
   nur noch sie.
3. Prüfung: `TestMehrOptionenKaestchen` (U S ohne Kästchen da, Ausrichtung erst mit), Mutant MO13 in
   `scripts/mutanten/mehr-optionen.json` (neu gefasst).

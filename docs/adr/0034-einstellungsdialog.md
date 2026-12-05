# ADR-0034: Einstellungsdialog im Editor

## Status
Akzeptiert (Claude Opus 5.5, 24.11.2026, Karte #175 in Sprint 12, im Auftrag Andis: „arbeite selbstständig“).
Gestaltung nach Muster `tmp/sprint12/muster/bilder/175-einstellungen-{a-aufnahme,b-agenten,c-bibliothek}.png`;
Andi nimmt sie mit der fertigen Umsetzung ab (gebündelt am Sprint-Ende), Änderungswünsche gehen als Nachtrag ein.
Grundlage: Wunsch Andis vom 22.11.2026 („die settings sollten auch als einstellungsdialog im programm einstellbar
sein“). Löst den Satz „nur ein künftiger Einstellungsdialog schreibt“ aus ADR-0018 ein; ergänzt ADR-0026 (Menü und
Kürzel), ADR-0030 (Einwilligung der Agenten) und ADR-0031 (Oberfläche).

## Kontext
Alle Einstellungen stehen bisher nur in `settings.ini` (ADR-0018 mit Nachträgen 1 bis 4): `[general] language`;
`[capture] screen`, `open-editor`, `seam`; `[library] cleanup`, `cleanup-days`; `[agents] capture`, `library`,
`confirm`, `image`, `edit`. Wer sie ändern will, muss die Datei kennen und von Hand bearbeiten. Die Datei darf dabei
nicht verlieren, was der Nutzer von Hand hineingeschrieben hat (Kommentare, Reihenfolge, unbekannte Schlüssel), und die
Einwilligungen der Agenten (`[agents]`) dürfen nur vom Menschen kommen (ADR-0030 Nachtrag 2 Punkt 7).

## Entscheidung

1. **Tafel im Editor-Fenster, kein eigenes Fenster.** Menü Datei → „Settings…“/„Einstellungen…“, Kürzel **Strg+,**
   (Komma; frei, in Bildprogrammen und Editoren üblich). Die Tafel liegt modal über dem Editor wie die Hilfe (F1,
   ADR-0031 Punkt 1); der Editor darunter ist abgedunkelt und nimmt keine Eingaben an. Eckig, Farben nach
   `brand/corporate-design.md`. Ein eigener Prozess oder ein zweites Fenster bringt nichts, was die Tafel nicht kann,
   und kostet unter Wayland eine zweite Oberfläche.
2. **Aufbau:** Kopf „Settings“ mit Schließen-Kreuz; links Reiter **General**, **Capture**, **Library**, **Agents**;
   rechts die Zeilen des Reiters (Beschriftung links, Feld rechts, kurze Erklärung darunter in Grau); Fuß mit dem Hinweis,
   wann die Änderung wirkt, und den Knöpfen „Cancel“ und „Save“. Felder: **Auswahl** (Liste über die Menü-Mechanik wie
   Schrift und Zoom), **Schalter** (eckiges Kästchen mit Haken), **Zahl** (− Wert +, Wert auch tippbar).
   | Reiter | Zeile | Schlüssel | Feld |
   |---|---|---|---|
   | General | Language | `[general] language` | Auswahl: „Like the system“ (`auto`) und die eingebauten Sprachen |
   | Capture | Capture screen | `[capture] screen` | Auswahl: pick / pointer / all |
   | Capture | After capture: open editor | `[capture] open-editor` | Schalter |
   | Capture | Seam edge | `[capture] seam` | Auswahl: tear / wave / zigzag |
   | Library | Clean up | `[library] cleanup` | Schalter |
   | Library | After days | `[library] cleanup-days` | Zahl 1 … 36500 |
   | Agents | Capture screen | `[agents] capture` | Schalter, mit Warnung |
   | Agents | Ask before each capture | `[agents] confirm` | Schalter |
   | Agents | Send the image | `[agents] image` | Schalter |
   | Agents | Read the library | `[agents] library` | Schalter, mit Warnung |
   | Agents | Annotate and redact files | `[agents] edit` | Schalter, mit Warnung |

   **Jeder neue Schlüssel in `settings.ini` bekommt im selben Commit seine Zeile in der Tafel** (Regel für Nachträge zu
   ADR-0018); ein Test vergleicht die Schlüssel des Lesers mit den Zeilen der Tafel.
3. **Wirkung:** Erst „Save“ übernimmt, „Cancel“, Esc und das Kreuz verwerfen ohne Rückfrage. Es gilt: Sprache nach
   dem nächsten Start (ein Wechsel mitten im Fenster ließe Texte halb alt; der Fuß sagt es); Aufnahme-Schlüssel ab der
   nächsten Aufnahme (die Kantenform gilt für neue Dokumente, das offene Dokument behält seine, ADR-0018 Nachtrag 3);
   Aufräumen beim nächsten Start; `[agents]` sofort, weil der MCP-Server die Datei bei jedem Aufruf liest.
4. **Tastatur:** Tab/Umschalt+Tab durch alle Felder und Knöpfe (Fokusrahmen orange wie in der rechten Leiste),
   Strg+Bild↑/↓ wechselt den Reiter, Leertaste schaltet einen Schalter oder öffnet eine Auswahl, Pfeiltasten wählen in
   der offenen Liste, − und + bzw. Pfeil auf/ab ändern eine Zahl, Enter speichert (auch aus einem Feld), Esc bricht ab
   (bei offener Liste schließt Esc erst die Liste). Solange die Tafel offen ist, greift keine Taste des Editors.
5. **Schreiben (`settings.Schreibe`, ohne Gio):** Die Tafel übergibt nur die Schlüssel, deren Wert sie geändert hat.
   - Die Datei wird beim Speichern **neu gelesen** (nicht der Stand beim Öffnen); so überlebt eine Handänderung, die
     zwischen Öffnen und Speichern geschah, sofern sie nicht denselben Schlüssel betrifft.
   - Steht der Schlüssel im Abschnitt, wird **nur seine letzte Zeile** im **letzten** gleichnamigen Abschnitt ersetzt
     (die letzte gilt, ADR-0018); Einrückung und ein Kommentar am Zeilenende bleiben nicht erhalten, die Form ist
     `schlüssel = wert`. Fehlt er, kommt er hinter die letzte Schlüsselzeile dieses Abschnitts; fehlt der Abschnitt, wird
     er am Dateiende angehängt (mit Leerzeile davor). Alle übrigen Zeilen bleiben Byte für Byte, auch ungültige,
     unbekannte und Kommentare; das Zeilenende (LF oder CRLF) folgt der Datei.
   - Steht ein Schlüssel nur in einem Abschnitt, den der Leser nicht kennt, wird nichts dort geändert.
   - Geschrieben werden nur Normalformen (`yes`/`no` in `[agents]`, `true`/`false` in `[capture] open-editor` und
     `[library] cleanup`, Zahlen ohne Vorzeichen).
   - **Atomar:** temporäre Datei `.settings.ini.schnapp-tmp-*` im selben Ordner (0600), `Sync`, umbenennen, Ordner `Sync`.
     Die Rechte einer vorhandenen Datei bleiben (nie lockerer als 0600 angelegt). Fehlt die Datei, wird sie mit 0600 in
     einem Ordner 0700 angelegt, mit einer Kopfzeile `# Schnapp settings (see the documentation); edited by hand or in
     Settings`.
   - **Verweis (Symlink):** Ist `settings.ini` ein Verweis (häufig bei Dotfile-Sammlungen), wird das Ziel geschrieben —
     atomar neben dem Ziel —, der Verweis bleibt. Ist das Ziel kein reguläres File, wird nicht geschrieben.
   - **Nicht schreiben, sondern melden:** Datei größer als 64 KiB (die Grenze des Lesers), unlesbar, kein reguläres File,
     kein gültiges UTF-8, Ordner nicht beschreibbar. Die Tafel bleibt dann offen und zeigt die Meldung im Fuß in Rot; es
     wird nichts halb geschrieben.
6. **Agenten:** Die Schalter in „Agents“ schreibt nur die Tafel des Editors — ein Mensch klickt „Save“. `schnapp mcp`
   bekommt keinen Weg zum Schreiben: Ein Test prüft, dass `cmd/schnapp/mcp.go` und `internal/mcp` `settings.Schreibe`
   nicht erreichen. Steht `capture`, `library` oder `edit` auf an, zeigt die Tafel unter dem Schalter eine Warnung, was ein
   Agent dann sieht oder darf (Text im Muster b). Voreinstellung bleibt „aus“ (ADR-0018 Nachtrag 4).
7. **Ungültige Zeilen:** Meldet der Leser Warnungen, nennt der Fuß ihre Zahl („2 lines in settings.ini are invalid and
   stay as they are“). Ein Feld zeigt dann den wirksamen Wert (Voreinstellung oder früherer gültiger Wert); speichert
   man es, ersetzt die neue Zeile die ungültige, wenn diese die letzte des Schlüssels ist.
8. **Was nicht in die Einstellungen kommt:** Was Schnapp sich selbst merkt (Zustand der rechten Leiste, Navigator,
   Einrasten, Fenstergröße) bleibt nach ADR-0018 „Abgrenzung“ Zustand und wird nicht gespeichert. F-539 (Drehbücher
   schalten die Leiste mit einem Umschalter ein) entfällt damit; wird der Zustand der Leiste je gespeichert, gilt
   F-539 wieder und die Drehbücher bekommen einen Befehl, der den Zustand setzt.
9. **Umsetzung:** `internal/settings/schreiben.go` (Schreiber, Tests mit eigenem `XDG_CONFIG_HOME`), Logik der Tafel
   ohne Gio (Felder, Fokus, Reiter, Änderungen, Warnungen) testbar über `input.Router` wie Menü und Hilfe, Zeichnen in
   `internal/ui/einstellungen.go`; Texte über `i18n.T` mit deutschem Eintrag; Mutanten-Gruppe `einstellungen`;
   Sichtprobe per Drehbuch `scripts/drehbuecher/einstellungen-175.txt`. Eine Bibliotheksleiste (#174) bringt ihren
   Schlüssel samt Tafelzeile selbst mit.

## Erwogene Alternativen
- **Eigenes Fenster/Prozess `schnapp --settings`:** auch ohne offenen Editor erreichbar, aber zweite Oberfläche,
  zweiter Start von Gio, und ohne Aufnahme hat Schnapp heute kein Hauptfenster. Kann später als Aufruf dazukommen, der
  dieselbe Tafel in einem leeren Fenster zeigt.
- **Datei ganz neu schreiben (aus den Werten):** einfach, verliert aber Kommentare und Handänderungen (gegen ADR-0018).
- **Sofort übernehmen ohne „Save“:** spart einen Klick, aber jede Zwischenstellung eines Schalters (etwa
  Agenten-Einwilligung) stünde kurz in der Datei, und der MCP-Server liest sie sofort.

## Konsequenzen
- ADR-0018: „Schreiben“ ist umgesetzt; neue Schlüssel brauchen eine Tafelzeile.
- ADR-0026: neuer Menüeintrag Datei → „Settings…“ mit Strg+, in der Tastentabelle.
- F-539 entfällt (Punkt 8).
- Andi nimmt die Gestaltung am Sprint-Ende an der Umsetzung ab.

## Ergänzt bei der Umsetzung (24.11.2026, Karte #175, Claude Opus 5.5)

Die Entscheidung gilt unverändert; diese Punkte legen fest, was sie offen ließ:

1. **Beschriftungen nach dem Muster:** Ein Schalter trägt links die Zeilenbeschriftung und rechts neben dem Kästchen einen
   kurzen Text (Muster a und b). Aus „After capture: open editor“ wird so „After capture“ / „Open the editor“, aus „Ask
   before each capture“ „Before each capture“ / „Ask“, aus „Send the image“ „Image to the agent“ / „Send along“; die
   Agenten-Schalter heißen „Allowed“. Die Zeile „Leiste unten (Karte #174)“ aus Muster c fehlt, sie kommt mit #174
   (Punkt 9).
2. **Tastatur:** Tab läuft durch die Felder des Reiters, dann „Cancel“ und „Save“, und an den Enden um; Reiter und Kreuz
   stehen nicht in der Tab-Folge (Reiter: Strg+Bild↑/↓, läuft ebenfalls um; Kreuz: Esc). Enter auf dem fokussierten
   „Cancel“ bricht ab statt zu speichern, sonst speichert Enter. Die Tafel hält den Tastaturfokus selbst, damit Tab nicht
   in die Leisten darunter läuft.
3. **Klick neben die Tafel** wirkt nicht (die Tafel bleibt offen, anders als die Hilfe): Ein versehentlicher Klick soll
   keine Eingaben verwerfen.
4. **Warnung zur ganzen Datei:** Ist die Datei unlesbar, zu groß oder kein reguläres File, zeigt der Fuß die Warnung des
   Lesers wörtlich (ohne den Pfad, „settings.ini: …“) statt einer Zeilenzahl; Save scheitert dann am Schreiber und zeigt
   dessen Fehler rot. Über der Grenze des Lesers (20 Warnungen) sagt der Fuß „More than 20 lines …“.
5. **Ohne Änderung** schließt Save die Tafel, ohne die Datei anzulegen oder anzufassen, und ohne Meldung.

## Nachtrag 1 (24.11.2026): Reiter Agents am Ort des MCP-Servers, kein Speichern ungültiger Zahlen (Karte #243)

Entscheidung des Orchestrators (Claude Opus 5.5) nach der Sitzungs-Kritik A (Claude Fable 5.2), Befunde F-625, F-626,
F-629, F-630. Ändert Punkte 3, 5 und 6.

1. **Ort der Agenten (F-625, Punkte 3 und 6):** `schnapp mcp` liest `<Heim der Benutzerdatenbank>/.config/schnapp/
   settings.ini`, nie `XDG_CONFIG_HOME` (ADR-0030 Nachtrag 4 Punkt 1). Die Tafel schrieb dagegen nach `settings.Pfad()`
   (XDG). Mit abweichendem `XDG_CONFIG_HOME` hätte „Capture screen“ aus in der Tafel beim Agenten nicht gewirkt, obwohl
   der Fuß „Applies immediately“ sagt. Seitdem **liest und schreibt der Reiter Agents die Datei des Servers**; die
   übrigen Reiter bleiben bei `settings.Pfad()`. Beide bestimmen den Ort über dieselben Funktionen:
   `settings.BenutzerHeim` (Benutzerdatenbank per `user.LookupId`, im Probe-Build `HOME`; vorher `benutzerHeim` in
   `cmd/schnapp/mcp.go`) und `settings.AgentenPfadIn(heim)`/`settings.AgentenPfad()`. Ist es dieselbe Datei (gleicher
   Pfad oder derselbe Ordner über einen Verweis), ändert sich nichts. Weichen die Orte ab, zeigt der Reiter Agents
   einen Hinweis mit beiden Orten; Save schreibt zuerst die Datei der Agenten (scheitert sie, bleibt auch die andere
   unberührt), dann die übrigen Schlüssel. Kennt die Benutzerdatenbank kein Heim, nimmt der Server die
   Voreinstellungen: Der Reiter schreibt dann nach XDG und sagt, dass Agenten davon nichts sehen.
2. **Ungültiges Zahlfeld (F-626, Punkt 5):** Solange der Text im Feld „After days“ keine Zahl von 1 bis 36500 ist,
   gilt der Wert vor dem Tippen, kein Zwischenstand (aus 90 wird beim Leerlöschen nicht 9). Save und Enter speichern
   dann nicht: Der Fuß nennt den Fehler rot, die Tafel bleibt offen. Wer das Feld verlässt, sieht wieder den Wert.
3. **Größe (F-629 a, Punkt 5):** Wüchse die Datei durch das Schreiben über 64 KiB (die Grenze des Lesers), schreibt
   der Schreiber nichts und meldet `ErrZuGross`; sonst verwürfe der Leser danach die ganze Datei.
4. **Prüfung (F-630, Punkt 6):** `TestMCPErreichtDenSchreiberNicht` sucht über alle Pakete des Moduls jeden Selektor
   `settings.Schreibe…` (Paket über den Import aufgelöst, auch unter anderem Namen oder als Punkt-Import); erlaubt
   sind nur `internal/ui/einstellungen.go` und `SchreibeStile` in `internal/ui/schnellstile.go`.

## Nachtrag 2 (24.11.2026): Zeile „Recent captures“, wirkt sofort (ADR-0036 Punkt 2, Karte #174)

**Status:** Akzeptiert (Claude Opus 5.5, Karte #174 Teil 1). Löst Punkt 1 der Ergänzungen ein („kommt mit #174“).

1. **Zeile:** Reiter Library, vor „Clean up“: „Recent captures“ mit Schalter „Show below the image“ und der Erklärung
   „The bar with the latest captures; also View → Recent captures.“ (`[library] bar`, ADR-0018 Nachtrag 6).
2. **Ausnahme von Punkt 3:** Speichert die Tafel diesen Schlüssel, folgt die Leiste im laufenden Editor sofort — wie
   der Menüschalter, der dasselbe tut. Der Fuß des Reiters sagt deshalb „Recent captures apply immediately, clean-up at
   the next start.“ statt „Applies at the next start.“.
3. **Schreiber (Punkt 6):** Der Menüschalter merkt `[library] bar` über `merkeEinstellung` in
   `internal/ui/einstellungen.go` mit dem Schreiber der Tafel (`schreibeEinstellungen`, Ort `settings.Pfad`); damit bleibt
   die Tafel-Datei der einzige Ort, der `settings.Schreibe…` für `settings.ini` ruft (`TestMCPErreichtDenSchreiberNicht`; die Stil-Schreiber `SchreibeStile`/`AendereStile` ruft daneben `internal/ui/schnellstile.go`, ADR-0037, und `AendereFarben` für `colors.ini` `internal/ui/farbfelder.go`, ADR-0021 Nachtrag 24).
4. **Präzisiert (24.11.2026, Sitzungs-QA, Karte #252):** „Speichert die Tafel diesen Schlüssel“ heißt: Der Wert in
   der Tafel weicht von dem beim Öffnen gelesenen ab (F-655). Ein Speichern ohne Änderung an `bar` lässt die Leiste,
   wie sie ist, auch wenn das Fenster von der Datei abweicht (Probe-Lauf, gescheitertes Merken, zweites Fenster).
   `merkeEinstellung` nimmt nur die Schlüssel aus `merkbar` an (heute `library.bar` und `capture.cursor`, ADR-0043 Nachtrag 1) und lehnt jeden anderen ab;
   `TestMCPErreichtDenSchreiberNicht` lässt den Namen nur in `einstellungen.go` und `leiste_unten.go` zu, nie neben
   `Bestaetige` (F-658).

## Nachtrag 3 (05.12.2026): Doppelte Schlüssel heilen beim Schreiben (F-1477, Karte #451)

**Status:** Akzeptiert (Claude Opus 5.5), nach der Kritik Fable K-2 an 3bef49f0.

1. **Anlass:** Der Schreiber kannte `[toolbar]` nicht und hängte den Abschnitt bei jedem Schalter neu an (F-1477,
   behoben über `bekannterAbschnitt`). Dateien mit dieser Altlast warnten bei jeder Aufnahme („set again“), und der
   Export der Einstellungen (ADR-0064) lehnte sie ab.
2. **Regel:** `setzeZeilen` lässt beim Schreiben frühere Zeilen eines Schlüssels weg, den ein bekannter Abschnitt
   später noch einmal setzt (gewirkt hat ohnehin die letzte), und einen dadurch leeren Abschnitt, dessen Name später
   noch einmal kommt (Kopf und Leerzeilen; Zeile 0 bleibt wegen der BOM, ein Kommentar hält den Abschnitt). Punkt 5
   („alle übrigen Zeilen bleiben Byte für Byte“) gilt sonst weiter.
3. **Prüfung:** `TestSetzeZeilen` (zwei Fälle), `internal/settings/altlast_test.go` (Testvorschlag der Kritik).
4. **Nach dem Verify (Fable, V-1 bis V-3, F-1478):** Frühere Zeilen fallen nur weg, wenn die letzte Zeile des Schlüssels
   gültig ist oder der Schlüssel eben neu gesetzt wird (`zeileGueltig`): Der Leser nimmt die letzte *gültige* Zeile
   (F-93); vor einer ungültigen letzten wirkt die frühere, und sie zu löschen hätte still Einstellungen geändert
   (`cleanup = false` vor `cleanup = no`, `[agents] image = no` vor `image = nein`). Grenze: Ein leerer Doppel-Abschnitt
   in Zeile 0 bleibt stehen (BOM), harmlos. Tests `schreiben_heilung_test.go` (auch ein Zufallstest über 200 000 Dateien),
   Mutanten HE1–HE5 in `scripts/mutanten/einstellungen.json`.
5. **Export (Kritik orch3 K-2):** Der Export der Einstellungen (ADR-0064) heilt `settings.ini` im exportierten Text
   ebenso (`setzeZeilen(inhalt, nil)`), sonst lehnte er eine Datei mit der Altlast aus F-1477 ab, solange niemand
   geschrieben hatte — je nachdem, ob die Agentendatei dieselbe war, uneinheitlich. Test `TestOrch3ExportAltlast`.


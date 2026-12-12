# ADR-0076: Mutationsprobe — Schnellweg mit Zuordnung und Rückfall

## Status
Akzeptiert (Claude Opus 5.5, 08.12.2026, Karte #525, F-1634; Zuschnitt nach QA und Kritik vom 07.12.2026, Andi hat die
Reihenfolge der Sprintkarten abgenickt und „arbeite selbstständig“ gesagt). Ergänzt die Mutationsprobe
`scripts/mutanten/` (F-371, F-478, F-489, F-833).

## Kontext
Die Probe hat 4957 Mutanten (Stand 08.12.2026), davon 1846 in `./internal/ui`. Je Mutant läuft das ganze Paket. Die
Messung vom 08.12.2026 für `./internal/ui`: Bau nach einer Änderung rund 4,4 s, `go vet` rund 0,6 s, Testlauf rund
48,7 s. Allein `internal/ui` dauert seriell also rund 28 h. Den Testlauf zahlt man, Bau und vet fallen kaum ins
Gewicht. Parallel laufen lassen kommt nicht in Frage (Andi, Rechner ausgelastet). Die UI-Wartezeiten zu kürzen ist
gestrichen, das Risiko wäre wie bei 308c8958. Außerdem legt keine QA-Datei fest, welche Mutanten vor einem Release laufen
müssen (F-1634). Die README versprach „einige Minuten“.

Fast jeder rote Mutant wird von wenigen Tests getötet, oft immer von denselben. Wer sich diese Tests merkt, kann sie
beim nächsten Mal zuerst allein laufen lassen.

## Entscheidung
1. **Testaufruf:** `go test -count=1 -failfast -vet=off`. Mit `-failfast` endet der Lauf nach dem ersten roten Test, denn
   ein roter Test genügt. Mit `-vet=off` beurteilen die Tests den Mutanten, nicht vet. Vorher galt ein Mutant, den nur
   vet bemängelte, als FEHLER „kein FAIL-Name“.
2. **Zweistufiger Lauf.** Die Datei `<wurzel>/tmp/mutanten/zuordnung.json` ist gitignoriert und wird nicht von Hand
   gepflegt. Sie merkt sich je Mutant die Tests, die ihn zuletzt getötet haben (nur die Namen der obersten Ebene). Der
   Schlüssel ist `Gruppe/Name#Hash`, der Hash geht über `datei`, `paket`, `modul`, `tags`, `alt` und `neu`. Ändert sich
   der Mutant, ändert sich der Schlüssel, und der alte Eintrag zählt nicht mehr.
   - **Stufe 1 „(Muster)“:** Gibt es einen Eintrag, läuft nur `-run '^(TestA|TestB)$'`. Ist das ROT oder HÄNGT, ist der
     Mutant fertig.
   - **Stufe 2 „(voll)“:** ÜBERLEBT oder FEHLER in Stufe 1 führen automatisch zum Lauf über das ganze Paket. Das gilt
     auch, wenn ein gemerkter Test umbenannt wurde, denn dann läuft kein Test und der Mutant überlebt. Ohne Eintrag läuft
     gleich Stufe 2.
   - Nach jedem Mutanten wird die Datei geschrieben: ROT oder HÄNGT setzt die tötenden Tests ein, jeder andere Ausgang
     löscht den Eintrag. Geschrieben wird unter `flock` und mit Umbenennen, damit ein abgebrochener Lauf das Gelernte
     behält und zwei Läufe nichts zerreißen.
   - Als äquivalent markierte Mutanten laufen immer voll, denn sie sollen überleben.
   - Mit dem Schalter `-voll` läuft jeder Mutant über das ganze Paket. Die Zuordnung wird dabei trotzdem gefüllt.
3. **Grundlauf je Muster.** Ein Test, der allein rot ist, im ganzen Paket aber grün (Reihenfolge, gemeinsamer Zustand),
   ließe in Stufe 1 jeden Mutanten als getötet gelten. Deshalb wird ein ROT oder HÄNGT aus Stufe 1 nur angenommen, wenn
   derselbe Aufruf ohne Mutation grün ist: gleiches Paket, gleicher `timeout`, gleiche `tags` und gleiches `-run`-Muster.
   Dieser Grundlauf läuft erst, wenn er gebraucht wird, und je Muster nur einmal pro Lauf. Ist er rot, meldet das
   Programm das und läuft voll. Auch der volle Grundlauf des Pakets (F-489, Q-3) läuft erst vor dem ersten vollen Lauf
   eines Mutanten. Läuft jeder Mutant über Stufe 1, entfällt er.
4. **Auswahl nach Änderung:** `-seit REV` wählt die Mutanten, deren `datei` sich seit `REV` geändert hat
   (`git diff --name-only REV` in der Wurzel, mit dem Arbeitsbaum). Lässt sich damit kombinieren mit `-gruppe`.
5. **Regel für den Sprint-Abschluss** (`docs/qa/sprint-abschluss.md` Phase 3; ersetzt durch Nachtrag 3 Punkt 6):
   - Der Trockenlauf läuft über alle Gruppen.
   - Echt laufen mindestens die Mutanten der im Sprint geänderten Produktdateien: `-seit <letzter Tag>`, mit Schnellweg.
   - Jeder Mutant, der überlebt oder FEHLER meldet, bekommt einen Test, ein Finding oder eine begründete Markierung als
     äquivalent.
   - Ein Volllauf über alle Gruppen ist nicht Pflicht.

## Folgen
- Messung am 08.12.2026 mit der Gruppe `ui-fehlergruende` (6 Mutanten):
  - Erster Lauf (voll, mit `-failfast`): 168 s, darin der volle Grundlauf des Pakets (rund 50 s); also rund 20 s je
    Mutant statt rund 50 s vorher.
  - Zweiter Lauf (Stufe 1): 6 s, der Grundlauf je Muster eingeschlossen.
- Neue Mutanten und der erste Lauf auf einem Rechner laufen voll; sie profitieren nur von `-failfast`.
- `-seit v0.10.0` wählte am 08.12.2026 502 der 4957 Mutanten aus.
- Ein Mutant, den in Stufe 1 die gemerkten Tests töten, wird nicht mehr gegen die übrigen Tests geprüft. Für die Probe
  genügt das, denn sie fragt nur, ob irgendein Test ihn bemerkt.
- Ein Test, der geschwächt wurde, fällt im Schnellweg erst auf, wenn die gemerkten Tests ihn nicht mehr töten. Dann
  greift die volle Stufe 2; der Schnellweg macht die Probe nicht blind. Die Auswahl `-seit` sähe einen geschwächten
  Test einer unveränderten Datei nicht — darum nimmt sie seit Nachtrag 1 auch die Mutanten von Ordnern mit geänderter
  Testdatei.
- Die Zuordnung liegt unter `tmp/`. Geht sie verloren, kostet das nur Zeit.

## Nachtrag 1 (08.12.2026, Kritik der Sitzung, K-3, K-4, K-10 c)

1. `-seit` wählt zusätzlich die Mutanten, in deren Ordner sich eine `*_test.go` geändert hat, und zählt neue, noch
   nicht versionierte Dateien mit (`git ls-files --others --exclude-standard`). Pfade kommen mit `--relative` (auch
   wenn `-wurzel` nicht die git-Wurzel ist) und `-z` (Namen ohne Anführungszeichen).
2. Ein Tippfehler in `-gruppe` oder `-nur` ist auch mit `-seit` ein Fehler (Exit 2); nur eine leere Auswahl durch
   `-seit` selbst endet mit Exit 0.
3. Eine Zuordnung mit dem Inhalt `null` beginnt leer statt abzustürzen.

## Nachtrag 2 (08.12.2026, Kritik zum Abschluss von Sprint 17, F-1642)

`-seit` wählt zusätzlich alle Mutanten einer Gruppe, deren Datei `scripts/mutanten/<gruppe>.json` sich seit der
Revision geändert hat. Sonst liefe ein neuer oder geänderter Mutant einer unveränderten Produktdatei vor dem Release
nie echt. Test `TestNurGeaendert`.

## Nachtrag 3 (10.12.2026, Karte #539, F-1651)

Die Mutationsprobe läuft in der CI, nicht mehr auf Andis Rechner.

1. **Workflow `.github/workflows/mutanten.yml`:** montags und donnerstags um 02:17 UTC, von Hand
   (`workflow_dispatch`, wahlweise mit `seit` und `voll`) und bei einem Push auf `main`, der das Werkzeug
   (`scripts/mutanten/*.go`) oder den Workflow ändert. Höchstens 12 Teile laufen gleichzeitig (`max-parallel`):
   Im Plan Free teilen sich alle Workflows 20 Plätze, und mit 20 Teilen wartete die übrige CI stundenlang. 20 Matrix-Jobs auf `ubuntu-latest`, jeder mit
   `-teil K/20`. Standard-Runner sind für öffentliche Repos kostenlos (4 CPU, 16 GB). Ein Job darf 6 Stunden laufen,
   eine Matrix hat höchstens 256 Jobs, im Plan Free laufen 20 Jobs gleichzeitig. Quelle:
   `knowledge/sources/github-actions-grenzen.md`.
2. **`-teil K/N`** wählt ganze Gruppen. Die Gruppen werden der Größe nach absteigend immer dem bisher kleinsten Teil
   zugeschlagen. Am 10.12.2026 ergab das für 5109 Mutanten 255 bis 257 je Teil. Der erste Lauf ohne Zuordnung braucht
   je Teil höchstens rund 3,5 Stunden.
3. **Zuordnung im Actions-Cache, eine für alle Teile:** Jeder Teil lädt den jüngsten Cache `mutanten-zuordnung-…`
   (`actions/cache/restore`) und gibt seine Zuordnung danach als Artefakt weiter, auch nach Beanstandungen. Der Job
   `zuordnung` vereinigt den vorigen Stand mit allen Teilen (`jq -s add`) und sichert einmal, Schlüssel mit `run_id` und
   `run_attempt`. Anfangs hatte jeder Teil einen eigenen Cache. Das half nicht: Die Verteilung verschiebt sich, sobald
   eine Gruppe wächst oder schrumpft (6 Mutanten weniger verschoben 73 von 155 Gruppen), und `restore-keys` nimmt das
   erste Präfix mit Treffer, also immer den eigenen Teil (Kritik 2 vom 10.12., K2-1). Einträge, die ein Teil löscht
   (der Mutant überlebt jetzt), hält der vorige Stand fest. Das kostet höchstens einen Lauf der Stufe 1, dann folgt
   der volle Lauf. GitHub entfernt Caches ohne Zugriff nach 7 Tagen, darum gibt es zwei Läufe je Woche.
4. **`-annotationen`** gibt jeden Mutanten mit ÜBERLEBT oder FEHLER zusätzlich als `::error` an seiner Produktdatei aus.
   Ein als äquivalent markierter Mutant, der rot wird, erscheint als `::warning`. Annotationen sind ohne Anmeldung
   lesbar, das Protokoll nicht (F-1489).
5. **F-1651:** Der Trockenlauf zählt weiter nur die Muster. Der Lauf in der CI baut aber jeden Mutanten echt, und ein
   Mutant, der nicht baut, ist dort FEHLER „Bau“ (Test `TestNichtBauenderMutantIstFehlerMitAnnotation`). Veraltete
   Muster fallen damit spätestens im nächsten Lauf auf.
6. **Sprint-Abschluss** (ersetzt Punkt 5 der Entscheidung): Der jüngste Lauf von `mutanten` muss ohne Beanstandung sein, und
   sein Commit muss alle Änderungen des Sprints an Produkt- und Testcode enthalten (`git merge-base --is-ancestor
   <letzter Produkt-Commit> <SHA des Laufs>`). Gibt es keinen solchen Lauf, startet Andi ihn auf der Seite des Workflows
   von Hand (`workflow_dispatch`; ohne Anmeldung geht es nicht). Jeder beanstandete Mutant bekommt einen Test, ein Finding oder, mit Grund, die Markierung als
   äquivalent. Lokal läuft nur noch, was eine Nacharbeit prüft (`-nur`, `-gruppe`).
7. Der Trockenlauf bleibt Schritt der CI (`test.yml`, Job `wurzel`) und Teil des Abschlusses.

## Nachtrag 4 (11.12.2026, Karte #560, F-1712)

Punkt 5 von Nachtrag 3 ließ eine Lücke: Ein Muster, das passt, aber nicht baut, fiel erst im vollen Lauf der CI auf
(H490-1 im Lauf 48671294547). Das kostete einen Lauf von rund zwei Stunden und hielt den Sprint-Abschluss auf.

1. **`-trocken -bau`** setzt jeden Mutanten mit passendem Muster in einer Kopie ein und baut das Paket samt Tests
   (`go test -c -vet=off`, Flags, Tags und Build-Cache wie der echte Lauf), ohne Testlauf. Ausgang `BAU OK` oder FEHLER
   „Bau“. `-bau` ohne `-trocken` ist ein Aufruffehler.
2. **Eingrenzen statt alles:** Ein Mutant kostet gut eine Sekunde, alle rund zwei Stunden. Vor dem Push genügt
   `-seit origin/main`. Der reine Trockenlauf über alle Gruppen (Sekunden) bleibt in der CI und im Abschluss.
3. **Vor dem Push** von Hand (`docs/qa/sprint-abschluss.md`, README) und **in der CI** im Job `wurzel` (`test.yml`,
   volle Geschichte): `-trocken -bau -seit <github.event.before>`, ohne gültiges `before` gegen `HEAD~1`. So wird der
   Workflow test rot, Minuten statt Stunden nach dem Push, und ein solcher Commit kommt nicht durch die Freigabe-Prüfung.
4. **Auswahl für den Bau enger als für den echten Lauf** (Kritik 11.12. K-3, gemessen: eine geänderte Testdatei in
   `cmd/schnapp` wählte 346 Mutanten, der Schritt lief im Runner 20 Minuten, rund 3 s je Mutant): Ein Baufehler hängt
   an Produktdatei und Mustertext. Mit `-bau` zählt ein geänderter Testordner nicht, und aus einer geänderten
   Gruppendatei kommen nur die Einträge, die es im Stand von `-seit` nicht wortgleich gab (`waehleGeaendert`,
   `alteGruppen`). Eine geänderte Produktdatei wählt weiter alle ihre Mutanten.
5. **Ausgangslage:** Je Test-Aufruf (Paket, Tags, Modul) baut der Lauf einmal ohne Mutation. Scheitert das, ist jeder
   Mutant des Pakets FEHLER „Ausgangslage baut nicht“, ohne eigenen Bau (K-5). Die Meldung zeigt den Anfang der
   Compilerausgabe, dort steht der erste Fehler. In der CI mit `-annotationen` (K-4).

## Nachtrag 5 (12.12.2026, Andi: „run-name einbauen und pushen“)

Ein Start von Hand zählte für den Sprint-Abschluss nicht (F-1671, Sitzungskritik 10.12. K-4): Die API zeigt die
Eingaben `seit` und `voll` nicht, ein eingeschränkter Lauf sah aus wie ein voller. So hätte der Abschluss von
Sprint 20 ohne neuen Anlass bis zum nächsten Plan-Lauf am Montag gewartet.

1. **`run-name`** in `mutanten.yml` schreibt die Eingaben in den Laufnamen: `mutanten (von Hand, seit="…",
   voll=…)`, sonst `mutanten (<Ereignis>)`. Die API liefert ihn als `display_title`. Der Name entsteht aus dem
   Workflow, nicht aus der Commit-Nachricht.
2. **Für den Abschluss zählt** neben Plan und Push ein Start von Hand mit leerem `seit` (`voll` gleich, beides prüft
   alle Mutanten). Ein `seit` aus Leerzeichen steht im Namen und zählt nicht. Starts von Hand vor diesem Nachtrag
   heißen nur `mutanten` und zählen weiter nicht. Abfrage in `docs/qa/sprint-abschluss.md` Phase 3. Sie prüft den
   Laufnamen auf Gleichheit mit `mutanten (von Hand, seit="", voll=false)` oder `… voll=true)`, nicht auf den Anfang
   (ein `seit` wie `",x` ergäbe sonst einen passenden Anfang), und verlangt für jedes Ereignis den Zweig `main`
   (Kritik 12.12. K-2).
3. Punkt 6 von Nachtrag 3 gilt wieder: Fehlt ein zählender Lauf, startet Andi ihn auf der Seite des Workflows.
   Claude kann ihn nicht starten (`gh` ist abgemeldet, F-376).

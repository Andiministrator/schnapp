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
5. **Regel für den Sprint-Abschluss** (`docs/qa/sprint-abschluss.md` Phase 3):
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

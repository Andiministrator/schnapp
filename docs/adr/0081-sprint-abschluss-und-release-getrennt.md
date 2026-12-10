# ADR-0081: Sprint-Abschluss und Release getrennt

## Status
Akzeptiert (Claude Opus 5.5, 10.12.2026, Karte #539 Punkt 5). Andi am 08.12.2026 zum Vorschlag „Sprint-Abschluss und
Release trennen“: „gefällt“; am 10.12.2026 „arbeite selbstständig“. Ergänzt ADR-0062 (Arbeits-Framework: kein Tag
ohne bestandenen Sprint-Abschluss), ADR-0074 (Release-Workflow) und ADR-0076 (Mutationsprobe).

## Kontext
Bis Sprint 18 hing an jedem Sprint-Abschluss das volle Freigabe-Programm aus `docs/qa/sprint-abschluss.md`: Paketbau
in vier Containern, AppImage, Probelauf des Workflows `release`, Klon-Probe des Tags, Mutationsprobe über alle seit dem
letzten Tag geänderten Dateien. Sprint 17 brauchte dafür rund 19 Stunden Rechenzeit auf Andis Rechner. Nicht jeder
Sprint soll ein Release werden (Sprint 19 etwa wartet auf Echtproben anderer Desktops). Ohne Release ist der Paketbau
eine Prüfung ohne Gegenstand. Ein Sprint ohne Release hatte trotzdem keinen leichteren Weg.

## Entscheidung
1. **Ob ein Sprint ein Release wird, steht in der Beschreibung der 📋-Sprint-Start-Karte:** eine Zeile
   `Release: vX.Y.Z` oder `Release: keins`. Die Zeile setzt Claude beim Sprint-Start (Meta-Karten dürfen ihre
   Beschreibung ändern). Sie lässt sich bis zum Abschluss ändern; eine Änderung steht als Kommentar an der Karte.
   Fehlt die Zeile, gilt „keins“.
2. **Jeder Sprint-Abschluss** fährt Phase 1 (Abhängigkeiten), Phase 2 (Kritik), Phase 2b (Verify) und Phase 3
   (Aufräumen, Triage, Findings-Karten, Mutationsprobe aus der CI nach ADR-0076 Nachtrag 3, CI-Pins, CI grün für den
   letzten Commit von `main`). Die Freigabekriterien des Frameworks für offene Findings (P0, `[S]`, `[K]` P0/P1, `[B]`)
   gelten auch ohne Release: Ein Sprint, der sie nicht erfüllt, ist nicht abgeschlossen.
3. **Nur bei `Release: vX.Y.Z`** kommt das Freigabe-Programm dazu: Abschnitt „Freigabe (nur mit Release)“ in
   `docs/qa/sprint-abschluss.md` (Notizen, README-Version, Flake `freigabe`, Paketbau und AppImage, Probelauf
   `release`, Klon-Probe des Tags, govulncheck für den Tag-Kandidaten, Paketdateien nach dem Tag).
4. **Ein Tag setzt einen Sprint mit `Release: vX.Y.Z` voraus**, dessen Abschluss das Freigabe-Programm bestanden hat
   (ADR-0062 bleibt). Wer nach einem Abschluss ohne Release doch taggen will, fährt das Freigabe-Programm nach und
   ändert die Zeile auf der 📋-Karte; der Recap der 🏁-Karte bekommt einen Nachtrag.
5. **Der Recap** der 🏁-Karte nennt in der ersten Zeile `Release: vX.Y.Z` oder `Release: keins`.

## Folgen
- Ein Abschluss ohne Release braucht keinen Container- und keinen AppImage-Bau und keinen langen Mutantenlauf auf
  Andis Rechner; die Kritik bleibt gleich streng.
- Mehrere Sprints können in ein Release münden. Der Release-Sprint prüft dann alles seit dem letzten Tag: Die
  Mutationsprobe aus der CI deckt ohnehin alle Mutanten ab, Kritik und Verify des Release-Sprints sehen den Diff seit
  dem letzten Tag (`git diff vLETZTER..HEAD --stat` im Prompt).
- Die Notizen eines Release (`docs/releases/vX.Y.Z.md`) fassen alle Sprints seit dem letzten Tag zusammen.

# ADR-0074: Release-Workflow auf GitHub bei einem v-Tag

## Status
Akzeptiert (Claude Opus 5.5, 06.12.2026, Karte #306 in Sprint 16). Grundlage ist Andis Entscheidung vom 06.12.2026
(Kommentar an #306: „so bauen“). Ergänzt ADR-0006 (Versionierung), ADR-0010 (Repos und CI), ADR-0071 (deb, rpm, Arch)
und ADR-0072 (AppImage; Punkt 6 verweist hierher).

## Kontext
Bis v0.9.0 hat Andi jede Release von Hand auf der GitHub-Seite angelegt, ohne Anhänge; den Text hat Claude unter
`tmp/release/` geschrieben. Seit Sprint 16 gibt es Pakete (deb, rpm, Arch) und ein AppImage. Sie sollen an der Release
hängen. Auf dem Rechner soll dafür weder ein Token liegen noch `gh` angemeldet sein (F-376).

Dazu kommt F-1589: Die AppImage-Laufzeit (type2-runtime 20251108) ist per SHA-256 festgelegt, aber ihre Signatur wurde
nie geprüft. Das Prüfen braucht gpg, und gpg ist für Sitzungen auf dem Rechner tabu. Im Runner von GitHub gilt das
Tabu nicht: Dort liegen keine Schlüssel und keine Daten des Maintainers.

## Entscheidung
1. **Auslöser:** Ein gepushter Tag `v*` startet `.github/workflows/release.yml`. Der Workflow bricht ab, wenn
   - der Tag nicht genau `vX.Y.Z` ist (ADR-0006, wie `packaging/version.sh`),
   - der getaggte Commit nicht auf `main` liegt,
   - die Notizdatei fehlt (Punkt 3).
2. **Bauen** (Job `bauen`, nur `contents: read`):
   - `packaging/bauen.sh` baut deb, rpm und Arch, `packaging/appimage/bauen.sh` baut das AppImage im Container wie lokal.
   - Dazu kommt eine Datei `SHA256SUMS` über alle Anhänge.
   - Ergebnisse gehen per Artefakt an den zweiten Job.
   - Die Pins aller Aktionen sind Commit-SHAs, wie in `test.yml`.
3. **Text:** Die Notizen stehen in `docs/releases/vX.Y.Z.md`, englisch. Claude schreibt sie vor dem Tag im
   Freigabe-Commit, Andi liest sie. Die erste Zeile ist der Einleitungssatz, wie bei den Notizen bis v0.9.0.
4. **Anlegen** (Job `veroeffentlichen`, nur dieser Job hat `contents: write`, über den `GITHUB_TOKEN` des Laufs):
   - `gh release create` **im Runner** legt einen **Entwurf** mit Pre-release-Kennzeichen an, Titel „Schnapp X.Y.Z“, und
     hängt die Dateien an. Mit `--verify-tag` legt `gh` keinen eigenen Tag an.
   - Veröffentlichen klickt Andi auf der Release-Seite.
   - Gibt es zum Tag schon eine Release, bricht der Job ab, statt sie zu überschreiben.
5. **Signatur der Laufzeit (F-1589):** `packaging/appimage/laufzeit-signatur.sh` lädt Laufzeit, Signatur und
   öffentlichen Schlüssel des AppImage-Projekts.
   - **Laufzeit:** Prüfsumme wie in `bauen.sh`.
   - **Schlüssel:** `signing-pubkey.asc`, festgelegt per SHA-256. Er stammt aus dem Repo `AppImage/type2-runtime`,
     Commit `177b3204` vom 05.05.2024 („Sign builds with GnuPG“), und ist unverändert der Anhang der Release 20251108.
   - **Prüfung:** `gpgv` mit einem Schlüsselbund nur aus diesem Schlüssel, in einem frischen `GNUPGHOME` unter
     `$RUNNER_TEMP`.
   - **Ort:** im Runner, im CI-Job `appimage-laufzeit` bei jedem Push und im Release-Workflow vor dem AppImage-Bau. Der
     Fingerabdruck steht als `::notice`-Annotation im Lauf.
   - **Lokal:** Das Skript bricht außerhalb von GitHub Actions ab, außer mit `SCHNAPP_GPG_LOKAL=1`. Das setzt nur Andi.
   - Die Vertrauenswurzel bleibt das GitHub-Repo des Projekts. Die Prüfung belegt, dass die geladene Laufzeit vom
     Inhaber des Schlüssels signiert ist, den das Projekt seit 2024 in seinem Quellbaum führt. Ein ausgetauschter
     Release-Anhang allein fällt damit auf.
6. **Nicht enthalten:**
   - keine Signatur der eigenen Anhänge (dafür bräuchte es einen Schlüssel im Runner, das wäre ein eigenes ADR),
   - keine zsync-Aktualisierungsangabe im AppImage,
   - kein Flatpak-Bundle (Flathub-Einreichung macht Andi, #134; überholt, siehe Nachtrag 4),
   - kein AUR-Upload.

   Ein Probelauf mit Test-Tag braucht Andis Freigabe. Der erste echte Lauf ist der Tag v0.10.0. *Überholt durch
   Nachtrag 1 Punkt 1: Probelauf ohne Tag bei jedem Push auf den Paketbau.*

**Ergebnis 06.12.2026** (CI-Lauf zu bd15763a): Signatur gültig, Schlüssel
`570C77ACEA40C0F1B758902CBF96CCA56490F695`. Eine zweite, unabhängige Quelle für diesen Fingerabdruck fand eine
Websuche nicht. Die Vertrauenswurzel bleibt deshalb wie oben der Quellbaum des Projekts.

## Folgen
- Andi legt keine Releases mehr von Hand an, er liest den Entwurf und veröffentlicht. Ein Token auf dem Rechner gibt es
  dafür nicht, `gh` bleibt lokal abgemeldet.
- Zur Freigabe-Checkliste (`docs/qa/sprint-abschluss.md`) kommt die Notizdatei. Nach dem Tag gehört der Lauf von
  `release` zur Abfrage wie der von `test`.
- F-1589 ist behoben, sobald der Job `appimage-laufzeit` grün ist. Wechselt das Projekt seinen Schlüssel, scheitert
  der Job. Dann ist der neue Schlüssel gegen den Quellbaum des Projekts zu prüfen und neu festzulegen.
- Läuft der Workflow mit einem Fehler ab, bleibt höchstens ein unvollständiger Entwurf liegen, nie eine
  veröffentlichte Release. Andi löscht ihn auf der Seite. Danach den Lauf neu starten, den Tag nicht verschieben.

## Nachtrag 1 (07.12.2026, Kritik zum Abschluss Sprint 16)
**Status:** Akzeptiert (Claude Opus 5.5).

1. **Probelauf (F-1603):** Ein Push nach `main`, der `packaging/**` oder `release.yml` ändert, fährt nur den Job
   `bauen`. Er nimmt die Version aus `version.sh` und überspringt die Tag-Prüfungen, `veroeffentlichen` läuft nur bei
   Tags. So läuft der Workflow vor dem ersten Tag und nach jeder Änderung am Paketbau. Punkt 6 („Probelauf mit
   Test-Tag“) entfällt, denn ein Test-Tag scheitert an der strikten Tag-Prüfung.
2. **Flake am Tag (F-1602):**
   - Der Prüfschritt verlangt `basis = "X.Y.Z"` und `freigabe = true` in `flake.nix`.
   - `TestPaketstand` verlangt dasselbe schon vor dem Tag, sobald `docs/releases/vX.Y.Z.md` über der Basis liegt.
     Umgekehrt braucht `freigabe = true` die Notizen zu `basis`. Das geht ohne git, also auch im flachen Klon der CI.
3. **Schlüsselzustand (F-1606):** `laufzeit-signatur.sh` verlangt `GOODSIG`. `BADSIG`, `ERRSIG`, `EXPSIG`,
   `EXPKEYSIG`, `REVKEYSIG` und `NO_PUBKEY` brechen ab. Der Exit-Code von gpgv und `VALIDSIG` allein lassen einen
   abgelaufenen oder widerrufenen Schlüssel durch.
4. **Restpunkte (F-1607):**
   - Downloads wiederholen bei Netzfehlern, der Job `appimage-laufzeit` hat eine Zeitgrenze von 10 min.
   - Eine vorhandene Release samt Entwürfen wird über die API gelesen; scheitert die Abfrage, bricht der Job ab.
   - `packaging/appimage/pruefen.sh` vergleicht Dateiname und `--version` mit `version.sh` und hält glibc ≤ 2.34
     (zugesagt in README und ADR-0072).
   - Offen sind ein Test für `version.sh` und die Kopplung an den Lauf von `test` desselben Commits. Der Release
     bleibt ein Entwurf, bis Andi ihn veröffentlicht; vorher den Lauf `test` zum Tag abfragen
     (`docs/qa/sprint-abschluss.md`).

## Nachtrag 2 (07.12.2026, Verify der Nacharbeit zum Abschluss Sprint 16)
**Status:** Akzeptiert (Claude Opus 5.5).

1. **Tag-Prüfung als Skript (F-1609):** `packaging/freigabe-pruefen.sh vX.Y.Z` prüft Tag, `main`, Notizen,
   `version.sh` und Flake (ganze Zeilen per awk verglichen, Punkte sind keine Joker, `#`-Kommentare zählen nicht;
   seit F-1613, vorher `grep -F`). Der Workflow ruft es auf. Vor dem Tag wird es in
   einem Wegwerf-Klon unter `tmp/` mit einem dort lokal gesetzten Tag geprobt (`docs/qa/sprint-abschluss.md`). So ist
   die Prüfung des Tag-Zweigs vor dem Tag gelaufen, ohne dass im Repo ein Tag entsteht.
2. **Abfrage im Probelauf (F-1609):** Der Probelauf fährt die Release-Abfrage aus `veroeffentlichen` lesend mit
   einem Tag, den es nicht gibt. Ungeprobt bleibt nur `gh release create` selbst. Scheitert es am Tag, bleibt der
   Weg von Hand wie bis v0.9.0.
3. **Auslöser (F-1610):** Der Probelauf läuft bei Änderungen an allem, was Paketbau und Paketprüfung lesen
   (`packaging/**`, `data/**`, Symbol, Lizenztexte, `go.mod`/`go.sum` beider Module, `flake.nix`), an den Notizen
   (`docs/releases/**`, so probt der Freigabe-Commit) und von Hand (`workflow_dispatch`).
4. **Artefakt (F-1611):** Im Probelauf liegen die Pakete einen Tag als Artefakt, nur für Angemeldete abrufbar; am Tag
   sieben Tage.
5. **Flake mit Tags (F-1608):** Der CI-Job `wurzel` klont mit Tags (`fetch-depth: 0`). Damit prüft `TestPaketstand`
   auch in der CI `freigabe` gegen den letzten Tag. Der git-freie Teil verlangt nur „Notizen ≤ basis“, weil
   `freigabe = false` mit Notizen nach dem Tag ein gültiger Stand ist.


## Nachtrag 3 (10.12.2026, Karte #511, F-1607)

1. **Kopplung an den Testlauf:** Der Job `veroeffentlichen` legt den Entwurf erst an, wenn der Workflow `test` für
   denselben Commit grün ist. Er fragt dazu die Läufe über die API ab (`actions: read`). Ein grüner Lauf genügt. Läuft
   noch einer oder ist keiner da, wartet der Job bis zu 45 Minuten (Job-Grenze 60). Ist jeder fertige Lauf rot und
   keiner mehr unterwegs, endet er ohne Entwurf. Der Bau der Pakete läuft davor unabhängig.
2. **Flake-Prüfung in `packaging/freigabe-pruefen.sh`:** `basis` und `freigabe` müssen je genau einmal als Zuweisung
   `NAME = WERT;` in `flake.nix` stehen. Kommentare (`#` bis zum Zeilenende, `/* … */` auch über Zeilen) zählen nicht,
   CRLF ist erlaubt. Der Wert wird als feste Zeichenkette verglichen. Vorher bestand eine Datei mit einem Blockkommentar
   `/* freigabe = true; */` oder mit doppelter Zuweisung, und CRLF scheiterte (Sitzungs-QA 07.12.2026 Q-12).
3. **Tests:** `scripts/paketstand/freigabe_test.go` fährt `version.sh` und `freigabe-pruefen.sh` in Wegwerf-Repos
   unter `t.TempDir()` mit eigenem HOME:
   - `version.sh`: auf dem Tag, nach dem Tag, schmutzig, ohne Tag, Vorab-Tag, Quellen in einem fremden Repo, flacher
     Klon.
   - `freigabe-pruefen.sh`: die Kommentar-, CRLF- und Doppelfälle, fehlende Notizen, Commit nicht auf `main`.
   Gegenprobe: Mit dem alten Skript scheitern vier der Fälle.

## Nachtrag 4 (13.12.2026, Karte #596): Flatpak-Datei und eigenes Repo

Punkt 6 „kein Flatpak-Bundle“ ist überholt (ADR-0082). Der Job `flatpak` baut nach `bauen` im Container
`ghcr.io/flathub-infra/flatpak-github-actions:freedesktop-26.08` aus den Quellen, die `bauen` vorbereitet
(`packaging/flatpak/flatpak.sh vorbereiten`: Manifest, `git archive`, Vendor-Archiv), eine
`schnapp-X.Y.Z-x86_64.flatpak`. `veroeffentlichen` wartet auf beide Jobs, nimmt die Datei in die Anhänge und bildet
`SHA256SUMS` neu. Bei einem Tag ist der öffentliche Repo-Schlüssel `packaging/flatpak/schnapp-flatpak.gpg` Pflicht
(`SCHLUESSEL_PFLICHT=1`), im Probelauf entsteht ohne ihn eine Datei ohne Update-Quelle. Signiert wird nicht hier,
sondern erst im Workflow `flatpak-repo` beim Veröffentlichen (ADR-0082 Punkt 3); dieser Workflow hat als einziger
den privaten Schlüssel (Secret `FLATPAK_GPG_PRIVATE_KEY`). Die eigenen Anhänge bleiben unsigniert (Punkt 6).

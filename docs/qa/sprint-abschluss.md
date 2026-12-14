# Sprint-Abschluss

Maßgeblich ist der Command `/sprint-abschluss` (`~/.claude/commands/sprint-abschluss.md`). Diese Datei nennt, was für
Schnapp zusätzlich gilt.

**Mit oder ohne Release (ADR-0081):** Die Beschreibung der 📋-Sprint-Start-Karte trägt `Release: vX.Y.Z` oder
`Release: keins` (fehlt die Zeile: keins). Phasen 1 bis 3 und die Kriterien für offene Findings gelten für jeden
Abschluss. Der Abschnitt „Freigabe (nur mit Release)“ unten kommt nur bei `Release: vX.Y.Z` dazu. Die erste Zeile des
Recaps nennt die Release-Zeile.

## Phase 1 — Abhängigkeits-Check
- Welche Karten und Pakete hängen an den Änderungen? Aufnahme ↔ Dokument ↔ Datei ↔ Zeichenpakete ↔ Oberfläche.
- Ändert sich eine öffentliche Schnittstelle von `svg`/`raster`/`geo`? Dann ist das Schwesterprojekt betroffen (ADR-0012).
- Ändert sich das Dateiformat? Dann Formatversion und Lesbarkeit alter Dateien (ADR-0006, ADR-0008).

## Phase 2 — Kritiker-Lauf (Sub-Agent)
Als Sub-Agent mit selbst-enthaltendem Prompt (kein Memory: Dateipfade, Regeln, ADR-Bezüge explizit).
Der Auflagen-Block steht im Command `sprint-abschluss` (Phase 2) und wird von dort in jeden Prompt kopiert, zusammen
mit „Nichts nach /tmp" und dem Ort `tmp/<sprint>/<lauf>/`.

Der Kritiker prüft aktiv:
- **Sicherheit [S]:** Überlebt Geschwärztes irgendwo (sichtbares Bild, SVG-Block, Original, Vorschaubild der
  Bibliothek, Zwischenablage, Exporte SVG/PDF/JPG)? Metadaten mit Pfaden, Benutzer-, Rechner-, Programmnamen? Rechte
  der Bibliotheksdateien? Eingelesene Dateien (SVG, PNG-Block) als Angriffsfläche (übergroße Werte, externe
  Verweise in `<image>`)?
- **Stabilität [K]:** Absturz bei fehlender KWin-Schnittstelle, mehreren Monitoren, HiDPI-Skalierung, leerem Bereich;
  Datenverlust beim Speichern (atomar schreiben).
- **ADR-Verstöße:** X11-Wege, unbegründete Fremdpakete, zerstörendes Bearbeiten außer Schwärzen.
- **Öffentliches Repo:** Kunden-/Firmenbezug, lokale Pfade, Mailadressen, Hausnetz-Angaben, echte Screenshots.
- **Regression und Vollständigkeit:** Rundlauf Datei speichern/laden, Rückgängig über alle neuen Werkzeuge.

## Phase 2b — Verify-Lauf über die Nacharbeit
Nachdem die Kritiker-Findings behoben sind: ein zweiter Sub-Agent mit **frischem Kontext** (nicht dasselbe Modell, das
die Nacharbeit gemacht hat) prüft **nur den Nacharbeits-Diff** — und ob Commit-Message, Findings-Status und
Kartenkommentare vom Code gedeckt sind. Entfällt, wenn der Kritiker nichts gefunden hat oder alle Findings ohne
Code-Änderung triagiert wurden (im Recap vermerken). Ein **zweiter** Durchlauf ist Pflicht, wenn die Behebung der
2b-Findings einen `[S]`- oder `[K]`-Pfad anfasst — sonst nicht. Ob ein Pfad `[S]` oder `[K]` ist, entscheidet der Diff,
nicht der Typ des Findings: Eine `[D]`-Behebung, die Verhalten auf dem Pfad eines `[K]`-Findings ändert (Exit-Code,
Signalbehandlung), verlangt den zweiten Durchlauf (Sitzungskritik 09.12.2026 K-2: im Abschluss von Sprint 17
ausgelassen, der Fehler F-1650 steckte genau dort).

## Phase 3 — Aufräumen & Triage
- `tmp/` aufgeräumt (nur ausgeschriebene Pfade), Knowledge und Glossar aktuell.
- Alle Findings triagieren: sofort · eingeplant · backlog · akzeptiert. Jedes offene Finding hat eine Board-Karte.
- Schwachstellen der Go-Module (F-718): der CI-Job `govulncheck` muss für den letzten Commit von `main` grün sein (mit
  Release: für den Tag-Kandidaten); dazu die
  Fassung von govulncheck selbst prüfen (`curl -s -A ci-check https://proxy.golang.org/golang.org/x/vuln/@latest | jq -r .Version`)
  und neuere Fassungen der direkt eingebundenen Module ansehen (`go list -m -u golang.org/x/image golang.org/x/sys
  github.com/godbus/dbus/v5`). Ein Modul mit erreichbarer Schwachstelle wird vor dem Abschluss gehoben, mit Release vor dem Tag (Beispiel F-744).
- Mutationsprobe (F-1634, ADR-0076 Nachtrag 3):
  - Der Trockenlauf über alle Gruppen muss grün sein: `cd scripts/mutanten && go run . -wurzel ../.. -trocken`.
    Vor jedem Push, der Mutanten oder ihre Produktdateien ändert, zusätzlich mit Bau (F-1712):
    `go run . -wurzel ../.. -trocken -bau -seit origin/main`.
  - Echt laufen alle Mutanten in der CI (Workflow `mutanten`, montags und donnerstags, 20 Teile). Es zählt nur der
    jüngste **abgeschlossene volle** Lauf: Plan, Push oder ein Start von Hand mit leerem `seit` (ADR-0076 Nachtrag 5:
    der Laufname trägt die Eingaben; Starts von Hand vor diesem Nachtrag zählen nicht, Sitzungskritik 10.12. K-4). Er
    muss ohne Beanstandung sein, und sein Commit muss alle Änderungen des Sprints an Produkt- und Testcode enthalten.
    Abfrage:
    `curl -s -A ci-check "https://api.github.com/repos/Andiministrator/schnapp/actions/workflows/mutanten.yml/runs?status=completed&per_page=20" | jq -r '[.workflow_runs[] | select(.head_branch == "main" and (.event == "schedule" or .event == "push" or (.event == "workflow_dispatch" and (.display_title == "mutanten (von Hand, seit=\"\", voll=false)" or .display_title == "mutanten (von Hand, seit=\"\", voll=true)"))))][0] | .head_sha+" "+.conclusion+" "+.display_title'`,
    dann `git merge-base --is-ancestor <letzter Produkt-Commit> <head_sha>`. Fehlt ein solcher Lauf, startet ihn Andi
    auf der Seite des Workflows von Hand (`seit` leer lassen), oder ein Push mit einer nötigen Änderung an
    `scripts/mutanten/*.go` oder `mutanten.yml`, sonst der nächste Plan-Lauf. Ein Start mit `seit` zählt nie
    (Kritik Abschluss S19 B-1, F-1671). Der Filter vergleicht den ganzen Laufnamen, nicht nur seinen Anfang (ein
    `seit` wie `",x` ist ein gültiger Ref-Name und ergäbe sonst einen passenden Anfang), und verlangt `main`, weil ein
    Start von Hand auf jedem Zweig geht (Kritik 12.12. K-2).
  - Bei Rot die Annotationen der Jobs lesen (`…/actions/runs/<id>/jobs`, dann `…/check-runs/<Job-Id>/annotations`):
    Jeder Mutant mit ÜBERLEBT oder FEHLER bekommt einen Test, ein Finding oder, mit Grund, die Markierung als
    äquivalent. Lokal nur die Nacharbeit prüfen (`-nur`, `-gruppe`).
  - Ergebnis eine Zeile im Recap: Lauf-Id, SHA, Summe über die 20 Teile (Step-Summary je Teil).
  - Schwere Läufe nicht parallel zu anderen Prüfungen starten.
- Übersprungene Tests (F-714): Der CI-Schritt „go test (Sprünge sichtbar)“ listet jeden Sprung; die Liste
  `scripts/testsprung/erlaubt.txt` enthält nur Messungen und Tests, die ein anderer Job fährt. Ein Eintrag dort braucht
  einen Grund.
- CI-Pins prüfen (F-316): für jede gepinnte Aktion in allen Dateien unter `.github/workflows/` (test, release, mutanten) die neueste Version über die öffentliche API ansehen (`curl -s -A ci-pin-check https://api.github.com/repos/<besitzer>/<aktion>/releases/latest | jq -r .tag_name`, SHA des Tags über `…/git/ref/tags/<tag>`). Ist sie neuer, Pin und Versionskommentar heben, CI-Lauf abwarten, Annotationen ansehen. Ergebnis eine Zeile im Recap.
- CI-Lauf des letzten Commits von `main` (mit Release: des Tag-Kandidaten) abfragen (F-1489): `curl -s -A ci-check "https://api.github.com/repos/Andiministrator/schnapp/actions/workflows/test.yml/runs?head_sha=<SHA>" | jq -r '.workflow_runs[0].conclusion'` muss `success` sein; bei Rot die Annotationen des scheiternden Jobs lesen (Jobs über `…/actions/runs/<id>/jobs`, dann `…/check-runs/<Job-Id>/annotations`; das Protokoll gibt die API nur angemeldet heraus). Vor dem Push CI-nah prüfen: `LIBGL_ALWAYS_SOFTWARE=1 taskset -c 0-3 go test ./internal/...` und rsvg-Vergleiche mit `FONTCONFIG_FILE` auf eine `fonts.conf` mit DejaVu Sans vorn. Ein Test, der sich je nach Lage überspringt, ist dort ein Fehlschlag.

## Kriterien für offene Findings (jeder Abschluss)
Alle P0 behoben · alle `[S]` behoben (jede Priorität; Ausnahmepfad unten) · alle `[K]` P0/P1
behoben · alle `[B]` behoben · Sprint-Definition erfüllt. Maßgeblich: `~/.claude/commands/sprint-abschluss.md`
§Sprint-Release-Check. Das gilt auch für einen Abschluss ohne Release (ADR-0081 Punkt 2).

## Freigabe (nur mit Release, ADR-0081)
Vor dem Tag-Vorschlag: `README.md`, `README.de.md` und `docs/architektur.md` (Zeile „Produktcode (Stand …)“, bis 06.12.2026 in `CLAUDE.md`) nennen die neue Version, und genau dieser Commit wird
getaggt (v0.2.0 und v0.3.0 tragen im getaggten Baum noch die README der Vorversion). Prüfung:
`git show vX.Y.Z:README.md | grep -c 'Version X.Y.Z'` → 1.
Im selben Commit bekommt `data/io.github.andiministrator.Schnapp.metainfo.xml` oben einen Eintrag
`<release version="X.Y.Z" date="JJJJ-MM-TT">` mit kurzer Beschreibung (Flatpak und Software-Zentren, ADR-0082; `TestPaketstand` prüft
Version gegen `basis`, F-1679). Im selben Commit setzt `flake.nix` `basis = "X.Y.Z"` und `freigabe = true` (ADR-0070 Punkt 4); Prüfung
`git show vX.Y.Z:flake.nix | grep -c -E '^\s*(basis = "X.Y.Z"|freigabe = true);'` → 2 (ohne Anker zählt die Kommentarzeile darüber mit: 3, so bei v0.10.0 und v0.11.0). Im ersten Commit nach dem Tag
`freigabe = false`, sonst nennt jeder spätere Bau die Tag-Version. Der CI-Job `nix` muss für den Tag-Kandidaten grün sein.
Nach dem Tag `packaging/aur/PKGBUILD` auf den neuen Tag heben (`pkgver`, `pkgrel=1`, `sha256sums` des Tarballs
`…/archive/refs/tags/vX.Y.Z.tar.gz`, `.SRCINFO` per `makepkg --printsrcinfo`; in `packaging/nixpkgs/package.nix` `version` und Quell-`hash` aus der Meldung „got:“ von
`packaging/nixpkgs/pruefen.sh`; in `packaging/copr/schnapp.spec` `Version` und ein neuer `%changelog`-Eintrag; in
`packaging/obs/PKGBUILD` `pkgver`, beide `sha256sums`, die zweite aus dem Release-Asset `schnapp-X.Y.Z-vendor.tar.gz` — erst, nachdem Andi die Release veröffentlicht hat, vorher ist sie ein Entwurf und das Asset nicht ladbar; ab dem ersten Tag mit Asset steht dort kein `VENDOR_SUMME` mehr),
dann `packaging/aur/pruefen.sh`, `packaging/nixpkgs/pruefen.sh`, `packaging/copr/pruefen.sh` und
`packaging/obs/pruefen.sh` (ADR-0071 Punkt 5, ADR-0075 Nachtrag 5; die OBS-Datei lädt Andi hoch); danach überträgt Andi die Dateien ins AUR (`packaging/aur/uebertragen.sh <AUR-Klon>`, dann eigener Commit und Push; `docs/betrieb.md` Abschnitt „AUR“) und stößt den COPR-Bau zum
Tag an (Paket „Rebuild“, `docs/betrieb.md` Abschnitt „COPR“; ADR-0075 Nachtrag 3). Der Baum des Tags selbst trägt deshalb immer das PKGBUILD der Vorversion (die Prüfsumme gibt es erst
nach dem Tag); der Test `TestPaketstand` hält Flake, PKGBUILD, `.SRCINFO`, `package.nix`, die COPR-Spec und das OBS-PKGBUILD untereinander stimmig (nach einem Modul-Update oder einer Änderung unter `third_party/gio` auch die `vendorHash` in `package.nix` heben, Meldung „got:“ von `packaging/nixpkgs/pruefen.sh`). Vor dem Tag `packaging/bauen.sh && packaging/pruefen.sh` (alle vier Container grün) und
`packaging/appimage/bauen.sh && packaging/appimage/pruefen.sh` (ADR-0072).
Release (ADR-0074): Im Freigabe-Commit liegen die Notizen `docs/releases/vX.Y.Z.md` (englisch, erste Zeile ist der
Einleitungssatz, Andi liest sie vor dem Tag), und die Abschnitte zu Paketen und AppImage in `README.md`/`README.de.md`
verweisen auf die Release-Seite statt „noch nicht veröffentlicht“. Der CI-Job `appimage-laufzeit` ist grün (F-1589).
Vor dem Tag, **nachdem der Freigabe-Commit committet und gepusht ist** (der Klon sieht nur Committetes): Der Lauf
`release` (Probelauf) zu diesem Commit ist grün, der Schritt „Abfrage vorhandener Releases proben“ darin `success`
(die Notizen unter `docs/releases/` lösen den Lauf aus), und die Tag-Prüfung ist geprobt:
`git clone -q . tmp/<sprint>/freigabe && git -C tmp/<sprint>/freigabe tag -a vX.Y.Z -m "Schnapp X.Y.Z" &&
tmp/<sprint>/freigabe/packaging/freigabe-pruefen.sh vX.Y.Z` → „Freigabe vX.Y.Z in Ordnung“. Der Tag entsteht nur im
Wegwerf-Klon (ADR-0074 Nachtrag 2). Der echte Tag ist annotiert wie v0.10.0 und v0.11.0: die `!`-Zeile für Andi lautet
`git tag -a vX.Y.Z -m "Schnapp X.Y.Z" <Freigabe-SHA> && git push origin vX.Y.Z` (v0.12.0 ist versehentlich
leichtgewichtig, Sitzungs-QA 10.12.2026 Q-2; Tags werden nie verschoben). Prüfreihenfolge: Tag-Form, `main`, Notizen, `version.sh`, Flake. **Der Tag gehört auf
den Freigabe-Commit**; kommt danach noch ein Commit dazu und soll der Tag dorthin, Probelauf (`workflow_dispatch`) und
Klon-Probe für genau diesen Commit wiederholen (Sitzungs-QA 07.12., Q-5). Nach dem Tag und Andis Klick zeigt
`curl -s -A ci-check https://api.github.com/repos/Andiministrator/schnapp/releases | jq -r '.[0].tag_name'` den neuen
Tag, sobald die Release veröffentlicht ist (ohne Anmeldung listet die API keine Entwürfe); `…/releases/latest` liefert
404, solange jede Release Pre-release ist (bis v1.0, ADR-0075). Der Tag startet `.github/workflows/release.yml`; dessen Lauf abfragen wie den von `test` (Workflow `release`, gleicher
SHA). Grün heißt: Entwurf mit Pre-release-Kennzeichen und sieben Anhängen (deb, rpm, Arch, AppImage, `schnapp-X.Y.Z-x86_64.flatpak`, Vendor-Archiv `schnapp-X.Y.Z-vendor.tar.gz`, `SHA256SUMS`; seit v0.14.1, ADR-0082) liegt
auf der Release-Seite; veröffentlichen klickt Andi. Danach muss der Workflow `flatpak-repo` zum Tag grün sein, und
`curl -s -o /dev/null -w '%{http_code}' https://andiministrator.github.io/schnapp/schnapp.flatpakref` liefert 200;
die neue Fassung ist im Repo: `FLATPAK_USER_DIR=$PWD/tmp/flatpak/probe flatpak --user remote-add --if-not-exists probe https://andiministrator.github.io/schnapp/schnapp.flatpakrepo`, dann mit derselben Variable `flatpak --user remote-info probe io.github.andiministrator.Schnapp` zeigt „Built from <Freigabe-SHA>“ (`remote-ls` mit bloßer URL kennt flatpak nicht, F-1849) (`docs/betrieb.md`, Abschnitt Flatpak). Rot: Annotationen lesen, einen liegengebliebenen Entwurf löscht
Andi, dann den Lauf neu starten — den Tag nie verschieben.

## Vorgezogener Code ohne Aufrufer (`[K]` P0/P1, F-1614)

Entschieden von Claude im Auftrag Andis („entscheide du das“, 07.12.2026). Ein offenes `[K]` P0/P1 blockiert den
Sprint-Release nicht, wenn ALLE Bedingungen erfüllt sind:

1. Der betroffene Code ist im ausgelieferten Programm **nicht erreichbar**: kein Aufrufer außerhalb seines Pakets
   (Nachweis im Recap, z. B. `git grep -n '<paket>\.' -- cmd internal ':!internal/<paket>'` ohne Treffer), keine
   Kommandozeilen-Option, kein Menüpunkt.
2. Das Finding gehört zu einem späteren Sprint, und seine Karte liegt dort **vor** der Karte, die den ersten Aufrufer
   bringt (Verweis `blocks`).
3. Der Recap nennt das Finding und den Nachweis aus Punkt 1 ausdrücklich.

Sobald der erste Aufrufer kommt, gilt die normale Regel wieder. `[S]` und `[B]` sind davon nie erfasst.

## Einzelentscheidung für ein `[B]`

Einen eigenen Ausnahmepfad für `[B]` gibt es nicht. Ein offenes `[B]` darf einen Release nur mit Andis ausdrücklicher
Entscheidung für genau diesen Release passieren. Dann steht im Finding: die gestellte Frage mit ihren Varianten,
Andis Antwort wörtlich mit Datum, der Release, für den sie gilt, und die Karte, die es vor dem nächsten Release
behebt. Ein weiterer Release vorher, auch ein Hotfix, braucht eine neue Entscheidung. Der Recap nennt das Finding unter
„Einzelentscheidung [B]“. Bisher einziger Fall: F-1638 für v0.11.0 (Sitzungs-QA 09.12.2026 Q-2, Kritik K-4).

## Ausnahmepfad für `[S]` P2/P3

**Ausnahmepfad für `[S]` P2/P3** — ein offenes `[S]`-Finding blockiert den Sprint-Release ausnahmsweise nicht, wenn ALLE vier Bedingungen erfüllt sind:

1. Es ist eine bewusste Design-Entscheidung (kein vergessener Fehler) — mit Verweis auf das ADR oder den Nachtrag, der sie trägt.
2. Priorität P2 oder P3. `[S]` P0/P1 blockiert ausnahmslos.
3. Die Begründung steht am Fundort im Register (Status-Spalte des Findings in `docs/findings.md`: „Ausnahmepfad Sprint N“ plus Grund, und bis wann bzw. mit welcher Karte es gelöst wird).
4. Das Finding wird im Recap der 🏁-Sprint-Abschluss-Karte unter „Ausnahmepfad [S]“ namentlich genannt.

Fehlt eine Bedingung, blockiert das Finding.

**Dauerhaft akzeptiert** (F-742): Ist die Entscheidung nicht vorläufig, sondern endgültig (der ADR-Nachtrag sagt
„bleibt so“, keine Karte, kein Termin), steht das Finding mit Status `akzeptiert` und dem ADR-Verweis im Register und
darf ins Archiv. Bedingung 3 heißt dann: Status „akzeptiert (Ausnahmepfad [S] Sprint N, dauerhaft: ADR-…)“. Beispiel:
F-736 (ADR-0021 Nachtrag 14 Punkt 5).

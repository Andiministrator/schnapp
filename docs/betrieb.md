# Betrieb — Bauen, Prüfen, Installieren, Ausliefern

Kurzanleitung für die wiederkehrenden Handgriffe. Begründungen stehen in den ADRs, die Regeln für Arbeit und QA in
`CLAUDE.md` und `docs/qa/`. Diese Datei sammelt nur, **was man tut**, und verweist für das Warum.

## Bauen und Testen

Wurzelmodul (Gio braucht cgo und die Bibliotheken `libwayland-dev libegl-dev libxkbcommon-dev`, ADR-0003 Nachtrag 2):

```bash
export GOFLAGS=-tags=novulkan,nox11
go vet ./... && go test ./...
go build -trimpath -o schnapp ./cmd/schnapp
```

Probe-Builds (Fernbedienung und Probe-Tests sieht der Normalbau nicht):

```bash
GOFLAGS=-tags=novulkan,nox11,probe go vet ./cmd/... ./internal/ui
GOFLAGS=-tags=novulkan,nox11,probe go test ./cmd/schnapp-fernbedienung ./cmd/schnapp ./internal/probeguard
```

Weitere Module, je mit eigenem `go.mod`:

| Modul | Prüfung |
|---|---|
| `draw/` (Zeichenpakete, ADR-0012) | `cd draw && go vet ./... && go test ./...` |
| `ocr/` (schnapp-ocr, tesseract als WebAssembly, ADR-0035 Nachtrag 1) | `cd ocr && go vet ./... && go test ./...` (echte Erkennung, einige Sekunden) |
| `scripts/mutanten/` (Mutationsprobe, F-371) | `cd scripts/mutanten && go vet . && go test . && go run . -wurzel ../.. -trocken`; vor dem Push dazu `go run . -wurzel ../.. -trocken -bau -seit origin/main` (F-1712) |
| `brand/werkzeug/` (Logo und CD, erzeugt) | `cd brand/werkzeug && go vet . && go test .` |
| `third_party/gio/` (gepatchtes Gio, ADR-0015) | `third_party/gio-patch.sh pruefen` |

**Probeläufe der Oberfläche** ohne echten Bildschirm: `scripts/probe.sh` startet einen virtuellen KWin, Drehbücher
liegen unter `scripts/drehbuecher/` (Anleitung in `knowledge/topics/lehren.md`). Probe-Builds laufen nur dort
(`internal/probeguard`, F-229) und werden nie ausgeliefert.

## CI

GitHub Actions, `.github/workflows/test.yml` (ADR-0010), läuft bei jedem Push und Pull-Request. Vier Jobs:

| Job | Inhalt |
|---|---|
| `wurzel` | gofmt (auch mit Tag `probe`), vet, test, Zeichnen des Editors ohne Fenster (Protokoll), `go test -race ./internal/...`, Mutanten-Trockenlauf, `brand/werkzeug`, `scripts/install-test.sh`, Programm bauen; dazu vet/test mit Tag `probe` |
| `draw` | gofmt, vet, test im Modul `draw/` |
| `gio-patch` | Patch passt zu `third_party/gio/` |
| `ocr` | gofmt, vet, test im Modul `ocr/` (echte Erkennung deu und eng), dann `internal/ocr` gegen das gebaute schnapp-ocr |

Workflow `.github/workflows/mutanten.yml` (ADR-0076 Nachtrag 3): alle Mutanten echt, montags und donnerstags 02:17 UTC, bei Änderungen am Werkzeug
und von Hand (`workflow_dispatch`, wahlweise `seit`, `voll`), 20 Jobs mit `-teil K/20`, Zuordnung im Actions-Cache,
Beanstandungen als Annotation an der Produktdatei. Beim Sprint-Abschluss zählt sein jüngster voller Lauf (Plan, Push oder von
Hand mit leerem `seit`, jeweils auf `main`; der Laufname trägt die Eingaben, ADR-0076 Nachtrag 5).

Nach einem Push den Lauf ansehen, auch auf **Annotationen** (Abkündigungen kommen dort, solange der Lauf grün ist;
F-309; öffentliche Check-Run-API je Job, `knowledge/topics/lehren.md` Sprint 9). Die Aktionen sind per Commit-SHA gepinnt (F-43). Die Pins werden beim Sprint-Abschluss geprüft (Punkt „CI-Pins prüfen“ in `docs/qa/sprint-abschluss.md`, F-316). Kein Dependabot: Dessen Pull Requests würden im öffentlichen Repo auflaufen.

## Installieren

```bash
./install.sh              # baut und installiert nach ~/.local (PREFIX, XDG_DATA_HOME einstellbar)
./install.sh --uninstall  # entfernt genau die vier installierten Dateien (schnapp, schnapp-ocr, Desktop-Datei, Symbol)
```

Installiert werden Programm, schnapp-ocr (scheitert sein Bau, nur eine Warnung, ADR-0035 Nachtrag 2), Desktop-Datei (aus `data/schnapp.desktop.in`, ADR-0017; mit `MimeType` für PNG und JPEG
und `%f`, also „Öffnen mit“ im Dateimanager) und Symbol. Die Version kommt aus `git describe`; ohne erreichbaren Tag
`0.0.0-dev+<Kurzhash>` (geänderter Baum `.dirty`), ohne git oder in einem fremden Repo `0.0.0-dev` (F-113). Fehlt in
der Vorlage die Zeile `[Desktop Entry]`, bricht `install.sh` vor dem Bau ab (F-122).

## Ausliefern (Release)

Versionen nach SemVer mit `v`-Präfix (ADR-0006). Release-gebundene Arbeit läuft in einer Sprint-Swimlane.

1. Sprint-Abschluss nach `docs/qa/sprint-abschluss.md` bestehen, einschließlich Kritiker-Lauf. Blockierend: alle P0,
   alle [S], [K] P0/P1, alle [B].
2. **Vor dem Tag** `README.md`, `README.de.md` und `docs/architektur.md` (Zeile „Produktcode (Stand …)“, bis 06.12.2026 in `CLAUDE.md`) auf die neue Version bringen; genau dieser Commit wird
   getaggt. Prüfung: `git show vX.Y.Z:README.md | grep -c 'Version X.Y.Z'` → 1.
3. Den Tag schlägt Claude vor, gesetzt wird er nur auf ausdrückliche Ansage des Maintainers.
4. Vor jedem Push den Diff auf Pfade, Namen, Mailadressen und interne Angaben prüfen — das Repo ist öffentlich
   (Prüfmuster außerhalb des Repos, F-1).
5. Nie `git push --all`, `--mirror` oder `--tags`; den Tag einzeln pushen.

## AUR (Paket `schnapp`, ADR-0075 Nachtrag 1)

Konto und Upload gehören dem Maintainer; Claude hält `packaging/aur/` nach jedem Tag aktuell und prüft es mit
`packaging/aur/pruefen.sh`.

> **Wartet** (Stand 09.12.2026, nachgeprüft; zuvor 07.12.): Das AUR nimmt derzeit keine neuen Konten an (Registrierung geschlossen, Ankündigung
> der Öffnung auf aur-general und in den Arch-News; ADR-0075 Nachtrag 1 Punkt 5, Karte #512). Bis dahin nur
> `packaging/aur/` je Tag nachziehen; die Schritte unten gelten dann.

**Einmalig einrichten (Maintainer):**

1. Konto auf https://aur.archlinux.org/register anlegen.
2. Eigenes Schlüsselpaar nur fürs AUR: `ssh-keygen -f ~/.ssh/aur`; den Inhalt von `~/.ssh/aur.pub` unter „My Account“
   → „SSH Public Key“ eintragen.
3. In `~/.ssh/config`:
   ```
   Host aur.archlinux.org
     IdentityFile ~/.ssh/aur
     User aur
   ```
4. Klon anlegen (der Name ist frei, das Repo ist anfangs leer; die Warnung „cloned an empty repository“ ist erwartet):
   `git -c init.defaultBranch=master clone ssh://aur@aur.archlinux.org/schnapp.git ~/aur/schnapp`

**Je Tag (erstmals nach der Kontoanlage, mit dem dann aktuellen Tag):**

1. `packaging/aur/uebertragen.sh ~/aur/schnapp` — kopiert die Dateien aus `packaging/aur/dateien.txt`, stellt die
   Git-Identität des Klons auf die noreply-Adresse und staged.
2. Diff lesen (`git -C ~/aur/schnapp diff --cached`), selbst committen (eigene Nachricht) und `git -C ~/aur/schnapp push`.
   Das AUR nimmt nur `master` und lehnt einen Commit ohne `.SRCINFO` ab.
3. Kommentare und „out-of-date“-Meldungen auf https://aur.archlinux.org/packages/schnapp gelegentlich ansehen; keinen
   Kommentar „neue Version“ schreiben (AUR-Regel).

## nixpkgs (Paket `schnapp`, ADR-0075 Nachtrag 2)

> **Zurückgestellt** (Andi, 07.12.2026): eingereicht wird frühestens nach Sprint 18, besser mit v1.0 (ADR-0075
> Nachtrag 2 Punkt 5, Karte #499). Bis dahin nur `package.nix` je Tag nachziehen; die Schritte unten gelten dann.

Claude hält `packaging/nixpkgs/package.nix` und `maintainer.nix` aktuell und prüft sie mit
`packaging/nixpkgs/pruefen.sh` gegen nixpkgs master (nixfmt, `nix-build -A schnapp`, beide Programme starten).
nixpkgs verlangt (CONTRIBUTING.md, „Automation/AI policy“): eine verantwortliche Person, die den Beitrag geprüft hat
und Fragen dazu selbst beantworten kann; **kein KI-Text in PR-Beschreibung, Kommentaren, Reviews und im Rumpf der
Commit-Nachricht** (die erste Zeile und Trailer dürfen erzeugt sein); einen Trailer `Assisted-by:` mit Werkzeug und
Modell an jedem Commit, `Co-authored-by` genügt nicht; die Offenlegung im PR-Text zusätzlich.

**Einmalig (Maintainer):**

1. `package.nix` lesen, bis jede Zeile verständlich ist; Fragen an Claude vorher, nicht im PR. Die englischen
   Kommentare darin stammen von Claude — beim Lesen in eigene Worte fassen oder streichen (Kritik K-A8).
2. nixpkgs auf GitHub forken, flach klonen: `git clone --depth 1 git@github.com:Andiministrator/nixpkgs.git ~/nixpkgs`
   (bzw. über einen eigenen Alias in `~/.ssh/config`), Zweig anlegen: `git -C ~/nixpkgs switch -c schnapp-init`.
3. `packaging/nixpkgs/uebertragen.sh ~/nixpkgs` — legt das Paket nach `pkgs/by-name/sc/schnapp/`, trägt den
   Maintainer alphabetisch ein und stellt die Git-Identität des Forks auf die noreply-Adresse (sonst stünde die globale,
   womöglich private Adresse dauerhaft in nixpkgs). Auf `master` des Forks verweigert es die Arbeit.
4. Zwei Commits, in dieser Reihenfolge (Rumpf leer oder selbst geschrieben):
   - `git -C ~/nixpkgs commit maintainers/maintainer-list.nix` mit Betreff `maintainers: add andiministrator`
   - `git -C ~/nixpkgs add pkgs/by-name/sc/schnapp && git -C ~/nixpkgs commit` mit Betreff `schnapp: init at <Version>` (die `version` aus `packaging/nixpkgs/package.nix`, seit 09.12.2026 0.11.0)

   jeweils mit der Zeile `Assisted-by: Claude Code (Claude Opus 5.5)` am Ende.
5. Pushen und den PR gegen `master` öffnen; Titel wie der Paket-Commit, Text und Vorlage-Haken selbst. Antworten auf
   Reviews ebenfalls selbst. Stützt sich die Prüfung auf `packaging/nixpkgs/pruefen.sh`, gehört dieses Skript in die
   Offenlegung (die Policy verlangt, dass auch das Prüfwerkzeug genannt wird).

**Nach jedem Tag:** Der Update-Bot von nixpkgs (r-ryantm) schlägt neue Versionen meist selbst vor (`updateScript`);
Andi bestätigt als Maintainer im PR. `packaging/nixpkgs/package.nix` zieht Claude trotzdem mit nach (Version, Quell-Hash
aus der Meldung „got:“ von `pruefen.sh`, ebenso die beiden `vendorHash` nach einem Modul-Update; `TestPaketstand`
hält die Version gleich dem PKGBUILD).

## COPR (Fedora und EPEL, ADR-0075 Nachtrag 3)

Claude hält `packaging/copr/schnapp.spec` aktuell und prüft den ganzen Weg mit `packaging/copr/pruefen.sh` (SRPM wie
COPR, Bau ohne Modul-Download und Installation in Fedora aktuell, Rawhide, CentOS Stream 9 und 10). COPR baut das SRPM
selbst aus dem GitHub-Repo (Quelltyp SCM, Methode „make srpm“, `.copr/Makefile`).

**Einmalig eingerichtet (Maintainer, 07.12.2026 — erledigt; die Schritte bleiben als Protokoll und für ein neues
Chroot):**

1. Fedora-Konto anlegen (https://accounts.fedoraproject.org), damit auf https://copr.fedorainfracloud.org anmelden.
2. „New Project“: Name `schnapp`; Chroots (nur `x86_64`, die Spec hat `ExclusiveArch: x86_64`):

   | Chroot | baut gegen | geprüft mit `pruefen.sh` |
   |---|---|---|
   | `fedora-45-x86_64` | Fedora 45 | ja (`fedora:latest`) |
   | `fedora-rawhide-x86_64` | Rawhide | ja |
   | `epel-10-x86_64` | CentOS Stream 10 + EPEL | ja (`centos:stream10`) |
   | `epel-9-x86_64` | RHEL 9 + EPEL | nein — nur CentOS Stream 9; im COPR-Bau grün (07.12.2026), installiert unter AlmaLinux 9 und Rocky 9 |
   | `centos-stream-9-x86_64` | CentOS Stream 9 | ja (`centos:stream9`), Rückfall für `epel-9` |

   Go-Mindestfassung: `%global go_min` in der Spec, gleich der `toolchain` aus `go.mod` (seit 0.13.0 Go 1.27.5, F-1713).
   Hat ein Chroot ein älteres Go (am 12.12.2026 CentOS Stream 9 und 10 mit 1.27.4), baut die Spec mit dem offiziellen Go
   aus Source2 (Prüfsumme wie im AppImage-Bau, ADR-0075 Nachtrag 7); `pruefen.sh` zeigt je Ziel, welches Go gebaut hat.
   Nicht anhaken: `fedora-44-x86_64` (nur Go 1.26, Schnapp braucht 1.27.5), `rhel+epel-10-x86_64` (echtes RHEL 10,
   ungeprüft; `epel-10` deckt RHEL-10-Abkömmlinge über CentOS Stream ab), die `alma*`-, `rhel-*`- und
   `centos-stream+epel-next`-Chroots (COPR rät selbst zu `epel-*`). Unter „Other options“ Internetzugriff aus (die Spec
   baut mit vendorten Modulen), „Follow Fedora branching“ an. Beschreibung und Installationshinweis selbst schreiben
   (`dnf copr enable andiministrator/schnapp`, dann `dnf install schnapp`); als Kontakt die Issues-Seite, keine Mailadresse.
   Erster Bau 07.12.2026 (v0.10.0): alle fünf grün, ADR-0075 Nachtrag 3 Punkt 6. Projekt: `andiministrator/schnapp`.
3. „Packages“ → „New Package“ → „SCM“: Paketname `schnapp`, Clone URL `https://github.com/Andiministrator/schnapp.git`,
   Committish `main`, Subdirectory leer, Spec File `packaging/copr/schnapp.spec`, SRPM build method `make srpm`.
   „Auto-rebuild“ aus lassen (sonst baut jeder Push dieselbe Version neu).
4. Beim Paket „Rebuild“ klicken. Erledigt am 07.12.2026 (Bau 11446680, alle Chroots grün); README und Anleitung nennen
   das Repo.

**Je Tag:** Nach dem Tag hebt Claude `Version` und `%changelog` der Spec (im selben Commit wie PKGBUILD und
`package.nix`) und lässt `packaging/copr/pruefen.sh` laufen; danach klickt Andi beim Paket „Rebuild“.

## openSUSE Build Service (Arch, ADR-0075 Nachtrag 5)

> **Bereit ab dem nächsten Tag** (Stand 10.12.2026, Karte #551): Der Release-Workflow hängt je Tag
> `schnapp-X.Y.Z-vendor.tar.gz` an; `packaging/obs/PKGBUILD` und `_service` liegen bereit. Für v0.12.0 gibt es das
> Asset nicht, OBS beginnt also mit dem nächsten Tag.

Claude hält `packaging/obs/PKGBUILD` nach jedem Tag aktuell (im selben Schritt wie `packaging/aur/PKGBUILD`: Version,
Tarball-Summe und die Summe des Vendor-Assets, `sha256sum` der von der Release-Seite geladenen Datei — erst nach dem Veröffentlichen der Release, ein Entwurf liefert das Asset nicht) und prüft es mit
`packaging/obs/pruefen.sh` (makepkg im Arch-Container, Bau mit `--network none`).

**Einmalig (Maintainer):**

1. Konto auf https://build.opensuse.org anlegen (openSUSE-Konto). Das Heimprojekt heißt dann `home:<Konto>`.
2. Im Heimprojekt „Repositories“ → „Add from a Distribution“ ist für Arch nicht vorgesehen; stattdessen „Expert Mode“
   bzw. „Meta“ des Projekts öffnen und ein Repository eintragen:
   `<repository name="Arch_Extra"><path project="Arch:Extra" repository="standard"/><arch>x86_64</arch></repository>`
   (`Arch:Extra` hat das Repository `standard`, x86_64, „Download on Demand“ vom Arch-Spiegel `extra`; nachgesehen
   10.12.2026 unter https://build.opensuse.org/project/repositories/Arch:Extra).
3. Paket `schnapp` anlegen und die beiden Dateien `packaging/obs/_service` und `packaging/obs/PKGBUILD` hochladen
   (Weboberfläche „Add file“ oder `osc`). Der Dienst `download_files` lädt Tarball und Vendor-Archiv, dann baut OBS.
4. Nach dem ersten grünen Bau: Unter „Download package“ bzw.
   `https://download.opensuse.org/repositories/home:/<Konto>/Arch_Extra/x86_64/` liegen Pakete, `.db` und
   `home_<Konto>_Arch_Extra.key`. Claude schreibt daraus die Anleitung zum Einbinden (`docs/guide.md`, `.de.md`).

**Je Tag:** Andi veröffentlicht die Release; danach hebt Claude `packaging/obs/PKGBUILD`, und Andi lädt die neue Datei hoch (die alte ersetzen). OBS baut neu.

## Flatpak: eigenes Repo auf GitHub Pages (ADR-0082)

Je Tag baut der Workflow `release` (Job `flatpak`) `schnapp-X.Y.Z-x86_64.flatpak` und legt sie zu den Anhängen. Sobald
Andi die Release veröffentlicht, legt der Workflow `flatpak-repo` daraus ein signiertes Repo an und stellt es unter
`https://andiministrator.github.io/schnapp/` online (`flatpak/`, `schnapp.flatpakref`, `schnapp.flatpakrepo`). Lokal
baut `packaging/flatpak/flatpak.sh lokal` dasselbe (ohne Signatur).

**Einmalig (Maintainer).** Claude ruft gpg nie auf, die Befehle tippt Andi in seinem Terminal:

1. Signierschlüssel nur für dieses Repo, ohne Passphrase (das Secret schützt GitHub; mit Passphrase könnte der
   Runner nicht signieren), RSA 4096, drei Jahre gültig:
   `gpg --quick-gen-key "Schnapp Flatpak <355946+Andiministrator@users.noreply.github.com>" rsa4096 sign 3y`
   (beim Passphrase-Dialog leer lassen und bestätigen).
2. Fingerabdruck merken: `FPR=$(gpg --list-keys --with-colons "Schnapp Flatpak" | awk -F: '$1=="fpr"{print $10; exit}')`
3. Öffentlichen Teil ins Repo legen: `gpg --export "$FPR" > packaging/flatpak/schnapp-flatpak.gpg` — Claude committet.
4. Privaten Teil als Secret der **Umgebung** `github-pages` (nicht des Repos, F-1822; die Umgebung legt Schritt 5 an,
   also nach Schritt 5 und 6): `gpg --armor --export-secret-keys "$FPR" | wl-copy`, dann auf GitHub *Settings →
   Environments → github-pages → Environment secrets → Add environment secret*, Name `FLATPAK_GPG_PRIVATE_KEY`,
   einfügen, speichern; danach `wl-copy --clear`. Ein gleichnamiges Repo-Secret (*Settings → Secrets and variables →
   Actions*) gibt es dann nicht.
5. *Settings → Pages → Build and deployment → Source*: **GitHub Actions**.
6. *Settings → Environments → github-pages → Deployment branches and tags*: eine Regel für Tags `v*` ergänzen (sonst
   lehnt GitHub das Ausrollen aus dem Release-Lauf ab). Keine „Required reviewers“ und keine Wartezeit setzen: beide
   Jobs von `flatpak-repo` nennen die Umgebung, jede Release bräuchte sonst zwei Freigaben.
7. Den Schlüssel sichern (er liegt in Andis Schlüsselbund). Geht er verloren, braucht es einen neuen, und Nutzer
   müssen die Quelle einmal neu hinzufügen.

**Vor Ablauf (drei Jahre):** Gültigkeit verlängern (`gpg --quick-set-expire "$FPR" 3y`), Schritt 3 und 4 wiederholen.

**Je Tag:** nichts von Hand. Nach dem Veröffentlichen prüft Claude, ob `flatpak-repo` grün ist und
eine abgetrennte Abfrage die neue Fassung zeigt: `FLATPAK_USER_DIR=$PWD/tmp/flatpak/probe flatpak --user remote-add --if-not-exists probe https://andiministrator.github.io/schnapp/schnapp.flatpakrepo`, dann mit derselben Variable `flatpak --user remote-info probe io.github.andiministrator.Schnapp` zeigt „Built from <Freigabe-SHA>“ (`remote-ls` mit bloßer URL kennt flatpak nicht, F-1849). Schlägt der Lauf fehl,
startet man ihn nach der Behebung von Hand (*Actions → flatpak-repo → Run workflow*, Tag angeben).

## CachyOS (Paketwunsch, ADR-0075 Nachtrag 5 Punkt 5)

> **Wartet auf das AUR-Paket** (Karte #512): CachyOS übernimmt bevorzugt Pakete, die es im AUR gibt.

Andi stellt die Anfrage im Forum, Kategorie „Feedback → Repository“ (https://discuss.cachyos.org/c/feedback/repository/11),
Titel und Text (englisch, nach Belieben kürzen):

> **[Package Request] schnapp — screenshot and annotation tool for Wayland**
>
> Hi! Could you consider adding `schnapp` to the CachyOS repositories? It is a screenshot and annotation tool for
> Wayland (KDE Plasma first, also wlroots compositors and the desktop portal): region capture with one shortcut,
> arrows, boxes, step numbers, redaction that really removes the pixels, and a small image library. GPL-3.0-or-later,
> written in Go, few runtime dependencies (glibc, wayland, libxkbcommon, libglvnd).
>
> - AUR: https://aur.archlinux.org/packages/schnapp (maintained by me, updated with every release)
> - Upstream: https://github.com/Andiministrator/schnapp
>
> Disclosure: I am the upstream author, and the code and the PKGBUILD were written with an AI assistant.

Vor dem Abschicken prüfen: AUR-Link erreichbar, Versionsstand im AUR gleich dem letzten Tag.

## Zuständigkeiten

| Was | Wer |
|---|---|
| Code, Tests, Doku, Commits, Pushes, Board-Pflege | Claude (selbstständig) |
| Probeläufe im virtuellen KWin | Claude |
| Echte Läufe: Portal-Dialog, Klipper, fremde Programme, echte Monitore | Maintainer, per `!`-Befehl nach Anleitung |
| CI-Läufe und Annotationen ansehen | Claude, über die öffentliche API (`commits/<sha>/check-runs`, dann `check-runs/<id>/annotations`) |
| Release-Tag setzen, Force-Push, Löschen von Dateien oder Branches | nur auf Ansage des Maintainers |
| AUR-Konto, Commit und Push ins AUR, COPR-Konto und -Bau, nixpkgs-PR | Maintainer (ADR-0075) |
| Änderungen an öffentlichen Schnittstellen von `draw/` | nach Abstimmung mit dem einbindenden Schwesterprojekt |

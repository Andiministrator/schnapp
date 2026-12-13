# Pakete: Nix-Flake, deb, rpm, Arch, AUR

Stand 06.12.2026, Sprint 16 (Karten #465, #464; ADR-0070, ADR-0071). Quellen: `knowledge/sources-visited.md`
(Zeilen vom 06.12.2026), eigene Proben in Containern.

## Kernaussagen

- **Kein Wrapper um `schnapp`.** KWin bis 6.7 vergleicht den aufgelösten Pfad des aufrufenden Programms mit `Exec=`
  der Desktop-Datei (`kwin-screenshot.md`). `makeWrapper`/`wrapProgram` startet `.schnapp-wrapped` — die Aufnahme
  wäre verweigert. Zusatzpfade (tesseract) deshalb per `-ldflags -X` ins Programm (`internal/ocr.paketTesseract`).
- **Nix im Container prüfen:** `nixos/nix` mit `experimental-features = nix-command flakes` in `/etc/nix/nix.conf`;
  `nix flake check path:/src`. `path:` kopiert den ganzen Ordner in den Store — im Arbeitsbaum mit `tmp/` (viele GB)
  nicht, sondern eine Kopie der eingecheckten Dateien (`git ls-files -z | tar --null -T - -cf - | tar -x -C …`).
  Mit `path:` fehlt `self.shortRev` (Version `+git.dirty`).
- **`vendorHash`:** erst `sha256-AAAA…` eintragen, bauen, den `got:`-Wert übernehmen; je Go-Modul einer. Jede Änderung
  an `go.sum` macht ihn ungültig — der CI-Job `nix` meldet das. **Auch jede Änderung unter `third_party/gio`** (das
  `replace` auf einen lokalen Pfad wird mitvendort; 80df93bd änderte den Gio-Patch, der Job war bis zur Berichtigung 49bb1a58 rot,
  10.12.2026). Lokal nachstellen: denselben `docker run` wie die CI auf einem sauberen Klon unter `tmp/` (im
  Arbeitsbaum bricht `path:/src` an Sockets aus Proben ab, „file … has an unsupported type“).
- **`buildGoModule` benennt das Programm nach dem Ordner:** `modRoot = "ocr"` ergibt `bin/ocr`, nicht `schnapp-ocr`.
- **SIGPIPE in Rauchproben:** `befehl | grep -q` lässt den Schreiber mit 141 enden, `set -e` bricht dann ab. Erst in eine
  Datei schreiben, dann `grep -q` auf die Datei.
- **nfpm ersetzt in `contents[].src` keine Umgebungsvariablen** (nur in Feldern wie `version`). Lösung: alles ins
  Bauverzeichnis legen und nfpm dort mit relativen Pfaden aufrufen.
- **nfpm und Arch:** `overrides.archlinux` kennt kein `optdepends`; `recommends` und `suggests` werden zu `optdepend`.
  Mit `version_schema: semver` fällt beim Arch-Paket die Baumetadaten-Angabe weg (`0.9.0+git…` → `0.9.0`); deshalb
  `version_schema: none` und die Version je Format setzen (Arch `0.9.0.r1.g<hash>`, kein `+`).
- **rpm-Abhängigkeiten über sonames** (`libEGL.so.1()(64bit)`) statt Paketnamen: Fedora und openSUSE benennen die Pakete
  verschieden, die Fähigkeiten sind gleich.
- **Lizenzordner mit `cp -R` kopieren** übernimmt schreibgeschützte Modi; der zweite Lauf scheitert dann am
  Überschreiben. Nach dem Kopieren `chmod -R u+w`.
- **pacman:** `--quiet` gibt es bei `-S`/`-U` nicht; zwei Pakete gleichen Namens in einem `-U` heißen „duplicate
  target“ (alte Bauten im Ordner — das jüngste nehmen). `makepkg` läuft nur als Benutzer ohne sudo: Abhängigkeiten
  vorher als root installieren. Die Meldung „error: command failed to execute correctly“ beim Installieren im Container
  kommt von einem Hook und ist harmlos.
- **`desktop-file-validate`:** `Categories=Graphics;Utility;` sind zwei Hauptkategorien (Programm erscheint doppelt im
  Menü); seit Karte #464 `Graphics;2DGraphics;`.

## AppImage (Karte #466, ADR-0072)

- **Typ 2 = Laufzeit + SquashFS.** `cat runtime-x86_64 app.squashfs > x.AppImage` genügt; appimagetool fügt nur
  Aktualisierungsangabe und Signatur hinzu. `mksquashfs AppDir app.squashfs -root-owned -noappend -comp zstd
  -mkfs-time 0`. Prüfen ohne FUSE und ohne die Laufzeit zu starten: `unsquashfs -o <Größe der Laufzeit> -d out x.AppImage`.
- **Ein geladenes Programm (appimagetool) auszuführen lehnt der Auto-Modus ab** — nicht umgehen; der Weg oben braucht es
  nicht.
- **Ein im Container gemountetes Werkzeugverzeichnis ist nur lesend:** Ausführrechte vorher auf dem Wirt setzen; im
  Container entstandene Dateien gehören root — am Ende `chown -R` auf die Kennung des Aufrufers.
- **glibc-Untergrenze messen:** `objdump -T programm | grep -o 'GLIBC_[0-9.]*' | sort -V | tail -1` (Bau in ubuntu:22.04
  ergab 2.34).
- Unter Plasma ≤ 6.7 nimmt das AppImage nicht auf (Einhängepunkt wechselt, KWin prüft den Programmpfad).

## AUR, nixpkgs, COPR (07.12.2026, ADR-0075 Nachträge 1 bis 3)

- **AUR:** Paketquellen sollen unter 0BSD stehen (`LICENSE`, `LICENSES/0BSD.txt`, `REUSE.toml`); nur `master`, ohne
  `.SRCINFO` lehnt das AUR den Push ab; das AUR zeigt Name und Mail jedes Commits dauerhaft (Identität im Klon setzen).
  wiki.archlinux.org weist automatische Abrufe ab — das Paket `arch-wiki-docs` (Arch-Spiegel) enthält das Wiki als HTML.
- **nixpkgs:** das nixos/nix-Abbild hat weder sed noch awk (aus dem entpackten nixpkgs per `nix-build -A gnused` holen);
  `vendorHash` des Flakes passt auch für `fetchFromGitHub` (gleiche Module); Quell-Hash per Platzhalter und „got:“.
  Einträge in `maintainer-list.nix` sortieren die Felder alphabetisch.
- **COPR/Fedora:** Fedora 44 hat Go 1.26, erst Fedora 45 und CentOS Stream 9/10 haben 1.27.4. „make srpm“ darf Netz
  nutzen, der Bau nicht nötig (`go mod vendor` ins SRPM). rpmlint lehnt statisch gelinkte Programme ab (Fehler), daher
  `schnapp-ocr` im RPM dynamisch; Go braucht `-B gobuildid -compressdwarf=false` für debuginfo. Auf CentOS Stream
  braucht der Bau CRB. `desktopfile-without-binary` ist eine Fehlmeldung von rpmlint wegen des gequoteten `Exec=`.

## Distributionen mit eigener grafischer Paketverwaltung (07.12.2026, Frage Andi zu Octopi; nachbelegt 08.12.)

Belegstand: was als „belegt“ steht, ist gelesen; „Suchtreffer“ heißt nur aus Suchergebnissen (Kritik 08.12. K-4).

- **CachyOS:** Seit 26.04 ist **Shelly** die grafische Paketverwaltung, nicht mehr Octopi (CachyOS-Changelog 26.04,
  Suchtreffer); Shelly verwaltet auch AUR, Flatpak und AppImage (Suchtreffer). `paru` ist seit 26.06 nicht mehr
  vorinstalliert (Changelog, Suchtreffer). Octopi auf älteren Installationen zeigt nur die eingetragenen Quellen,
  das AUR nur mit Helfer. Ein Paketwunsch für die `cachyos`-Quellen geht über das Forum (Feedback → Repository);
  die Wiki-Seite `support/submitting_package_requests` ist seit 29.10.2025 entfernt (**belegt**, Commit c90e7614 in
  CachyOS/wiki), der Tracker CachyOS/distribution nimmt per Vorlage keine neuen Pakete (**belegt**). Das Team übernimmt
  bevorzugt AUR-Pakete mit Nachfrage (Forum, 10.12.2026); die Repos gelten nur für CachyOS und Arch, nicht Manjaro
  oder EndeavourOS (**belegt**, Repository-Richtlinie); ein PKGBUILD per Fork und PR an `CachyOS/CachyOS-PKGBUILDS` nach den Arch
  Packaging Guidelines (**belegt**, README gelesen). Folgerung: Auf aktuellem CachyOS reicht das AUR (Karte #512), damit Schnapp in der grafischen Verwaltung
  erscheint (Flathub am 13.12.2026 verworfen, ADR-0082; das eigene Flatpak-Repo erscheint dort erst nach einmaligem Hinzufügen).
- **Arch `[extra]`:** ein Package Maintainer übernimmt ein AUR-Paket; die Leitlinien nennen als Richtwert 1 % in
  pkgstats oder 10 Stimmen im AUR (Suchtreffer zu den Package Maintainer guidelines; das ArchWiki war gesperrt).
  Ein eigener Antrag ist nicht vorgesehen (Vermutung, keine Quelle).
- **Manjaro (Pamac):** Pamac zeigt AUR und Flatpak nach dem Einschalten unter Einstellungen → Drittanbieter; Flatpak
  braucht `libpamac-flatpak-plugin` (Manjaro-Wiki und -Forum, Suchtreffer). Dass Manjaro Arch `[extra]` zeitversetzt
  übernimmt, ist **unbelegt** (Allgemeinwissen).
- **Linux Mint (Anwendungsverwaltung):** deb aus Ubuntu/Mint plus Flathub; seit Mint 22 zeigt sie **in der
  Voreinstellung** nur verifizierte Flatpaks, abschaltbar (omgubuntu, itsfoss, linuxiac 2024, Suchtreffer; spätere
  Mint-Fassungen ungeprüft). Flathub ist seit 13.12.2026 verworfen (ADR-0082): Unter Mint bleibt das eigene Flatpak-Repo (Quelle einmal
  hinzufügen; ob die Anwendungsverwaltung unverifizierte Flatpaks aus fremden Quellen zeigt, ist ungeprüft) oder das deb. Die App-ID ist nicht festgelegt: ADR-0013 und `docs/flatpak-hinweise.md` schlagen
  `io.github.andiministrator.Schnapp` vor, ein lokaler Testbau vom 07.12. lief als `io.github.andiministrator.schnapp`.
  Ein deb über Debian → Ubuntu erst ab v1.0 (Karte Debian).

## openSUSE Build Service für Arch (10.12.2026, Karte #542, ADR-0075 Nachtrag 5)

- **OBS baut Arch-Pakete** gegen `Arch:Extra` und signiert Pakete und Datenbank mit einem Schlüssel je Projekt
  (**belegt**: drei Repos aus der ArchWiki-Liste, Stand 22.11. bis 09.12.2026, je `.sig` und `.key`). Kein eigener
  Schlüssel nötig.
- **Bau ohne Netz:** Module als Vendor-Archiv in `source=()`; `download_files` liest PKGBUILD samt `name::url`
  (**belegt**, Quelltext des Dienstes). Das AUR-PKGBUILD (`go mod download` in `prepare()`) baut dort nicht.
- **ArchWiki im Rohtext** lädt per `index.php?title=<Seite>&action=raw` (die Webansicht war früher gesperrt).
- **CachyOS-Wiki** liegt im Repo CachyOS/wiki, Zweig `next`, unter `src/content/docs/`; gelöschte Seiten findet man
  über die Commits zum Pfad (GitHub-API `commits?path=`).

## Void Linux und Alpine (10.12.2026, Frage Andi)

- **Void (`void-packages`), belegt (CONTRIBUTING.md des Repos und globale CONTRIBUTING.md der Organisation, gelesen):**
  „All contributions are expected to be made by humans“, KI nur für Recherche und Lernen, jede Nutzung offenlegen;
  das gilt für Template, PR-Text und Kommentare. Dazu: Pakete sollen **nicht vom Entwickler selbst** eingereicht
  werden (Ausnahme für bekannte Beitragende), Software braucht eine „established and mature release history“, neue
  Projekte sind „not good candidates“, Laufzeittest vor der Annahme Pflicht. Folgerung: offizielles Void-Paket vor
  v1.0 und durch uns nicht realistisch; ein Template, das Claude schreibt, darf dort nicht eingereicht werden.
  Weg für Nutzer: Flatpak (eigenes Repo, ADR-0082), auf Void-glibc das AppImage (glibc ≥ 2.34), Nix; ein Template im eigenen Repo
  für `xbps-src` wäre möglich, aber Pflegeaufwand ohne Reichweite.
- **Alpine (`aports`), belegt (`AI-policy.md` im Repo, gelesen über die GitLab-API, die Webansicht hat eine
  Bot-Sperre):** KI erlaubt, der Einreichende muss verstehen und prüfen; Maintainer schließen, wenn „no person is
  behind it“ (auch: Nachrichten nur zwischen Maintainer und KI hin- und herreichen); Beschreibung der KI-Nutzung
  im MR freiwillig; **keine** `Co-authored-by`/`Assisted-by` für KI in Commits. Neue Pakete gehen nach `testing/`
  (Wiki „Creating an Alpine package“), MR auf gitlab.alpinelinux.org, Commit `testing/schnapp: new aport`.
  Folgerung: Ein APKBUILD ist möglich; Andi reicht ein und beantwortet Reviews selbst.
- **musl:** Alpine und Void-musl haben kein glibc — das AppImage läuft dort nicht. Ob Schnapp (cgo: wayland, EGL,
  xkbcommon) unter musl baut und läuft, ist **ungeprüft**; Probe im Container `alpine:edge` wäre der erste Schritt.

## Paketnamen (geprüft 06.12.2026)

| Bibliothek / Zweck | Debian/Ubuntu | Fedora | Arch |
|---|---|---|---|
| wayland-client, -cursor, -egl | libwayland-client0, libwayland-cursor0, libwayland-egl1 | (soname) | wayland |
| EGL | libegl1 | (soname) | libglvnd |
| xkbcommon | libxkbcommon0 | (soname) | libxkbcommon |
| tesseract + Englisch/Deutsch | tesseract-ocr, tesseract-ocr-eng/-deu | tesseract, tesseract-langpack-eng/-deu | tesseract, tesseract-data-eng/-deu |
| Klang | sound-theme-freedesktop, pipewire-bin, gnome-session-canberra | sound-theme-freedesktop, pipewire-utils, libcanberra-gtk3 | sound-theme-freedesktop, pipewire, libcanberra |

## Signatur der AppImage-Laufzeit und Release-Workflow (06.12.2026, ADR-0074)

- type2-runtime veröffentlicht je Release `runtime-<arch>.sig` (gpg, abgetrennt) und `signing-pubkey.asc`, aber keine
  Prüfsummen. Der Schlüssel liegt seit Commit `177b3204` (05.05.2024, „Sign builds with GnuPG“) unverändert im
  Quellbaum; der Release-Anhang ist byte-gleich (SHA-256 `db8b615e…`). Prüfen mit `gpgv --keyring <dearmorter Bund>`.
- gpg ist für Sitzungen auf Andis Rechner tabu: Prüfen im Runner von GitHub (CI-Job `appimage-laufzeit`), Ergebnis als
  `::notice`-Annotation, die ohne Anmeldung lesbar ist.
- Ein geladenes Programm lokal auszuführen (z. B. `actionlint` per `go install`) lehnt der Auto-Modus ab; Workflows
  dann nur per YAML-Parser und `bash -n` der `run:`-Blöcke vorprüfen, den Rest zeigt der CI-Lauf.
- `gh release create` läuft im Runner mit `GH_TOKEN: ${{ github.token }}` und `GH_REPO` ohne Checkout; `--verify-tag`
  verhindert, dass gh einen Tag anlegt.
- **GitHub Actions: Das `env` eines Schritts gilt schon in seinem eigenen `if`.** `if: env.TAG == ''` neben
  `env: TAG: v0.0.0` im selben Schritt ist immer falsch, der Schritt steht still auf `skipped`, und der Lauf ist grün
  (F-1613). Bedingungen über Kontexte wie `github.ref_type` formulieren und nach dem Lauf **den Schritt** ansehen,
  nicht nur das Ergebnis des Laufs.
- **Pfadfilter gelten nicht für Tag-Pushes.** Ein `push:` mit `tags` und `branches`+`paths` startet bei jedem Tag. So
  läuft derselbe Workflow als Probelauf auf `main` (nur bei Änderungen am Paketbau) und als Release am Tag.
- **Tag-Zweige vor dem Tag proben:** die Tag-Prüfung als Skript (`packaging/freigabe-pruefen.sh`) und im Wegwerf-Klon
  unter `tmp/` mit lokal gesetztem Tag fahren. Der Klon sieht nur Committetes, also erst nach dem Freigabe-Commit.
- **Arch-Paketname nach einem Tag** ist `<tag>.r<N>.g<hash>`, nicht `+git.<N>.g<hash>` wie bei deb und rpm.
  Sammelmuster brauchen beide Formen.

- **`…/releases/latest` liefert 404, solange alle Releases Pre-release sind** (bis v1.0, ADR-0075). Den Stand zeigt
  `…/releases` mit `.[0]` (Felder `tag_name`, `draft`, `prerelease`). Ein `null` heißt dort nicht „nicht veröffentlicht“.
- **Tag auf den Freigabe-Commit:** Proben (Probelauf, Klon-Probe) gelten für genau einen Commit; ein Commit danach ohne
  Pfadtreffer löst keinen Probelauf aus (Sitzungs-QA 07.12., Q-5).

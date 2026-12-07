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
  an `go.sum` macht ihn ungültig — der CI-Job `nix` meldet das.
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

## Distributionen mit eigener grafischer Paketverwaltung (07.12.2026, Frage Andi zu Octopi)

- **CachyOS (Octopi, pacman):** zeigt nur Pakete aus den eingetragenen Quellen (`core`, `extra`, `cachyos*`), das AUR nur
  über einen Helfer. In die `cachyos`-Quellen kommt ein Paket per Wunsch im Tracker `github.com/CachyOS/distribution`
  oder im Forum (Feedback → Repository), das PKGBUILD per PR an `CachyOS/CachyOS-PKGBUILDS`; Aufnahme liegt beim Team.
  Kommt ein Paket nach Arch `[extra]`, hat es CachyOS ohnehin (spiegelt Arch).
- **Arch `[extra]`:** nicht beantragbar; ein Package Maintainer übernimmt ein beliebtes, gut gepacktes AUR-Paket (Stimmen
  zählen). Der Weg dahin führt also über das AUR (Karte #512).
- **Manjaro (Pamac):** übernimmt Arch `[extra]` zeitversetzt; Pamac kann AUR und Flatpak (Flathub) anzeigen, wenn
  eingeschaltet.
- **Linux Mint (Anwendungsverwaltung):** deb aus Ubuntu/Mint plus Flathub; seit Mint 22 nur **verifizierte** Flatpaks
  sichtbar. Für Mint führt der Weg über Flathub mit Verifizierung (ID `io.github.andiministrator.schnapp`, Nachweis über
  das GitHub-Konto) oder langfristig über Debian → Ubuntu (ab v1.0).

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

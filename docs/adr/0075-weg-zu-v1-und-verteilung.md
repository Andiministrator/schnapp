# ADR-0075: Weg zu v1.0 und Verteilung über Distributionen

## Status
Akzeptiert (Andi, 07.12.2026: „1.) passt. 2.) AUR + nixpkgs + COPR jetzt, Flathub nach Sprint 18, Debian/Fedora ab
v1.0“; aufgeschrieben von Claude Opus 5.5). Ergänzt ADR-0006 (Versionierung), ADR-0070 bis ADR-0072 (Pakete) und
ADR-0074 (Release-Workflow).

## Kontext
v0.10.0 ist die erste Release mit Paketen (Pre-release). ADR-0006 bindet v1.0 an ein Versprechen: Ab v1.0 muss jede
Version alle früheren Arbeitsdateien lesen können. Die Distributionen haben eigene Wege und eigene Regeln zu
KI-erzeugtem Code; der Stand vom 07.12.2026 steht in `knowledge/topics/plattformen-und-ki-regeln.md`.

## Entscheidung
1. **v1.0 nach Sprint 18.** Vorher erledigt:
   - Sprint 17 (Metadaten beim Export ändern voraussichtlich das Dateiformat; das soll vor dem Festschreiben
     geschehen);
   - Sprint 18 (andere Desktops; die Aufnahmeschicht ändert sich);
   - mindestens ein Kanal, über den Fremde Schnapp leicht bekommen, und einige Wochen ohne neue Fehlerberichte.

   Bis dahin bleibt jede Release Pre-release (v0.11, v0.12 …). Die Freigabe von v1.0 bekommt einen eigenen Sprint.
2. **Jetzt (Sprint 17): AUR, nixpkgs, COPR.** (Stand 07.12.2026: COPR läuft, Nachtrag 3 Punkt 6; nixpkgs
   zurückgestellt, Nachtrag 2 Punkt 5; AUR wartet auf die Registrierung, Nachtrag 1 Punkt 5.)
   - **AUR:** `packaging/aur/PKGBUILD` und `.SRCINFO` gibt es schon (ADR-0071 Punkt 5). Andi legt das Konto an und lädt
     hoch; nach jedem Tag zieht Claude beide Dateien nach (wie bisher), Andi lädt die neue Fassung hoch.
   - **nixpkgs:** Claude schreibt `pkgs/by-name/sc/schnapp/package.nix` und prüft den Bau. PR-Text, Commit-Nachricht und
     Antworten auf Reviews schreibt Andi selbst (nixpkgs-Policy: menschliche Kommunikation), mit Offenlegung des
     KI-Anteils. Andi wird Maintainer.
   - **COPR** (Fedora, ohne Review): Claude schreibt eine RPM-Spec (`packaging/copr/schnapp.spec`) und prüft sie im
     Container; Andi legt Konto und Projekt an und stößt den Bau an. Builds je Tag.
3. **Flathub nach Sprint 18.** Manifest und Einreichung macht nur Andi (Flathub-Regel); Claude liefert nur Hinweise
   (`docs/flatpak-hinweise.md`) und prüft Bündel.
4. **Debian und Fedora offiziell ab v1.0.** Beide brauchen einen Sponsor und eine Review über Wochen bis Monate; bis
   dahin decken die deb auf der Release-Seite und COPR diese Nutzer ab. RHEL nur über EPEL, nach dem Fedora-Paket.
5. **Offenlegung überall:** Jede Einreichung nennt den KI-Anteil wie das README. Schreibende Aktionen in fremden
   Projekten (PRs, Uploads, Kommentare) macht Andi oder sie geschehen nur nach seiner Freigabe mit gezeigtem Text
   (CLAUDE.md, Abschnitt Repos und Remotes).

## Folgen
- Je Kanal eine Karte: AUR, nixpkgs (#499) und COPR in Sprint 17, Flathub in Sprint 18, Debian und Fedora im Backlog
  mit Bezug auf v1.0. (nixpkgs seit 07.12.2026 im Backlog, Nachtrag 2 Punkt 5.)
- Nach jedem Tag kommen zu den bisherigen Schritten AUR-Upload und COPR-Bau dazu (`docs/qa/sprint-abschluss.md`).
- Ab v1.0 ist das Dateiformat festgeschrieben; Formatänderungen danach brauchen Lesewege für alle Vorgänger.

## Nachtrag 1 (07.12.2026, Karte #512): AUR — Quell-Lizenz, Offenlegung, Übertragung

Entschieden von Claude (Andi: „arbeite selbstständig“), nach dem Wortlaut der ArchWiki-Seiten „AUR submission
guidelines“ (Stand 27.10.2026) und „Arch package guidelines“, Abschnitt „Package sources licenses“ (gelesen aus dem
Wiki-Abzug `arch-wiki-docs` 20261101, weil wiki.archlinux.org automatische Abrufe abweist):

1. **Keine KI-Regel im AUR.** Die Einreichungsregeln nennen KI nicht; sie warnen nur, dass Automatik die Handarbeit des
   Maintainers nicht ersetzt. Offengelegt wird trotzdem (Punkt 5): eine Zeile im Kopf des PKGBUILD.
2. **Quell-Lizenz 0BSD.** Arch empfiehlt für Paketquellen 0BSD mit `LICENSE` und `REUSE.toml` im AUR-Repo. Die Dateien
   unter `packaging/aur/` (PKGBUILD, `.SRCINFO`, `LICENSE`, `LICENSES/0BSD.txt`, `REUSE.toml`) stehen deshalb unter
   0BSD, abweichend vom GPL-3.0-or-later des übrigen Repos; Schnapp selbst bleibt GPL (`license=` im PKGBUILD). Die
   Skripte daneben (`pruefen.sh`, `uebertragen.sh`) gehen nicht ins AUR und bleiben GPL.
3. **Kommentare im PKGBUILD englisch**, weil sie im AUR öffentlich gelesen werden (wie die Nutzer-Doku, ADR-0014).
4. **Welche Dateien hochgehen**, steht in `packaging/aur/dateien.txt`. `packaging/aur/pruefen.sh` prüft genau diese
   Dateien mit `reuse lint`; `packaging/aur/uebertragen.sh KLON` kopiert sie in Andis AUR-Klon und stellt dort die
   Git-Identität auf die noreply-Adresse (das AUR zeigt Name und Mail jedes Commits dauerhaft). Commit-Nachricht,
   Commit und Push macht Andi.
5. **Stand 07.12.2026:** Das AUR nimmt derzeit keine neuen Konten an (Registrierung geschlossen); der Upload wartet,
   `packaging/aur/` wird je Tag weiter nachgezogen. Das README nennt das AUR deshalb unter „Geplant“ (Karte #512).

## Nachtrag 2 (07.12.2026, Karte #499): nixpkgs — package.nix, Prüfung, Weg der Einreichung

Entschieden von Claude (Andi: „arbeite selbstständig“), nach dem Wortlaut von nixpkgs `CONTRIBUTING.md` (Abschnitt
„Automation/AI policy“) und `pkgs/README.md` (Stand master 07.12.2026):

1. **`packaging/nixpkgs/package.nix`** ist die Datei für `pkgs/by-name/sc/schnapp/package.nix`, abgeleitet aus
   `flake.nix`: `buildGoModule` mit `finalAttrs`, Quelle per `fetchFromGitHub` vom Tag, schnapp-ocr als
   `passthru.schnapp-ocr` (eigenes Go-Modul, eigener `vendorHash`, `nix-update-script --subpackage`), tesseract mit
   deu/eng per `-ldflags` statt Wrapper (KWin ≤ 6.7), `versionCheckHook`, `meta.platforms` nur x86_64-linux (nur dort
   gebaut und geprüft). Kommentare englisch. Die Datei geht nach nixpkgs und steht dort unter MIT (nixpkgs/COPYING).
2. **`maintainer.nix`** ist der Eintrag `andiministrator` (GitHub-Id 355946) für `maintainers/maintainer-list.nix`.
3. **Prüfung** `packaging/nixpkgs/pruefen.sh [COMMIT]` im Container nixos/nix gegen einen nixpkgs-Stand (Voreinstellung
   master): nixfmt, `nix-build -A schnapp`, Programme, Desktop-Datei, tesseract-Pfad; `TestPaketstand` hält die Version
   gleich dem PKGBUILD. Die nixpkgs-eigene CI (nixpkgs-vet u. a.) läuft erst am PR.
4. **Einreichung macht Andi** (`docs/betrieb.md`, Abschnitt „nixpkgs“): `uebertragen.sh` in seinen Fork, zwei Commits
   (`maintainers: add andiministrator`, `schnapp: init at <Version>`, die jeweils aktuelle aus `package.nix`; Nachtrag 09.12.2026) mit `Assisted-by:`-Trailer, Rumpf und PR-Text von
   ihm. Claude entwirft weder Rumpf noch PR-Text noch Review-Antworten (F-1615).
5. **Hinweis aus `pkgs/README.md`:** nixpkgs fragt, ob ein Paket „ready for general use“ ist, und merkt an, dass
   Einreichungen durch die Upstream-Entwickler selbst oft ein Zeichen zu kleiner Nutzerschaft seien („consider waiting
   for another user“). Das ist eine Empfehlung, kein Verbot; ob Andi vor v1.0 einreicht, entscheidet er (Karte #499).
   **Entschieden 07.12.2026** (Andi: „ich folge deiner empfehlung“): Einreichung zurückgestellt, frühestens nach
   Sprint 18 (erst dann nimmt Schnapp auch unter GNOME und wlroots auf), besser mit v1.0. Für NixOS gilt bis dahin die
   Flake im Repo. `packaging/nixpkgs/package.nix` wird je Tag weiter nachgezogen. Karte #499 liegt im Backlog und
   hängt an der Desktop-Erkennung (Sprint 18).

## Nachtrag 3 (07.12.2026, Karte #513): COPR — Spec, SRPM per „make srpm“, Ziele

Entschieden von Claude (Andi: „arbeite selbstständig“), nach der COPR-Nutzerdoku (docs.copr.fedorainfracloud.org,
Abschnitte „SCM“ und „Webhooks“) und der Fedora-Richtlinie „AI-Assisted Contributions Policy“ (Version 1.0):

1. **Module gevendort statt Netz im Bau.** COPR baut aus dem GitHub-Repo (Quelltyp SCM, Methode „make srpm“): Der
   Schritt `.copr/Makefile` darf Netz nutzen; `packaging/copr/srpm.sh` lädt dort den Tarball des Tags und packt
   `vendor/` und `ocr/vendor/` (`go mod vendor`, Prüfsummen aus `go.sum`) als Source1 ins SRPM. Der eigentliche Bau läuft
   mit `-mod=vendor`, `GOPROXY=off` und `GOTOOLCHAIN=local`. Damit braucht das Projekt keine Option „Internet im Bau“, und
   der Weg ist der, den das offizielle Fedora-Paket ab v1.0 ohnehin braucht.
2. **Bau nach Fedora-Art:** Flags der Distribution an cgo, PIE, `-B gobuildid` und unkomprimiertes DWARF für das
   debuginfo-Paket. `schnapp-ocr` wird im RPM, anders als upstream, dynamisch als PIE gelinkt (rpmlint lehnt statische
   Programme ab). `License:` nennt alle SPDX-Ausdrücke aus den beiden Drittlizenz-Tabellen.
3. **Ziele:** Fedora 45 und Rawhide, EPEL 9 und 10, nur x86_64 (im Projekt dazu `centos-stream-9`, Punkt 6). Fedora 44 fällt weg, weil es nur Go 1.26 hat und
   `go.mod` 1.27.4 verlangt. Geprüft mit `packaging/copr/pruefen.sh` (Stand 07.12.2026: alle vier grün, rpmlint ohne
   Fehler; EPEL vertreten durch CentOS Stream 9 und 10 mit CRB).
4. **Offenlegung:** Fedora verlangt sie, wenn wesentliche Teile ohne Änderung aus einem KI-Werkzeug stammen, und
   empfiehlt einen `Assisted-by:`-Trailer bzw. einen Vorspann; die Spec trägt einen Satz im Kopf.
5. **Andi** legt Konto, Projekt und Paket an und stößt je Tag den Bau an (`docs/betrieb.md`, Abschnitt „COPR“); keine
   Auto-Rebuilds per Webhook, weil jeder Push sonst dieselbe Version neu baute.
6. **Erster Bau (07.12.2026, COPR-Bau 11446680, v0.10.0):** Projekt `andiministrator/schnapp` mit den Chroots
   `fedora-45`, `fedora-rawhide`, `epel-9` (baut gegen RHEL 9 + EPEL), `epel-10` (CentOS Stream 10 + EPEL) und
   `centos-stream-9`, alle `x86_64` — alle fünf grün; RHEL 9 hat also Go ≥ 1.27.4. Gegenprobe: aus dem Repo in frischen
   Containern `fedora:latest` und `centos:stream9` (mit EPEL) installiert, beide Programme melden 0.10.0. Nach der
   Doku-Kritik derselbe Weg in `centos:stream10`, `almalinux:9`, `almalinux:10` und `rockylinux:9`: überall installiert
   und gestartet, auch ohne EPEL (unter AlmaLinux 9 und CentOS Stream 10 eigens ohne geprüft); nötig ist nur
   `dnf-plugins-core` für `dnf copr`. Echtes RHEL bleibt ungeprüft.

## Nachtrag 4 (07.12.2026, Sitzungs-QA, Kritik A): Nachschärfungen

1. **nixpkgs:** `uebertragen.sh` stellt im Fork die noreply-Identität ein und verweigert `master` (K-A1, K-A11);
   `meta.license` nennt alle Lizenzen der eingebauten Teile, `meta.sourceProvenance` das vorgebaute WebAssembly von
   schnapp-ocr (K-A9). Für das offizielle Debian- und Fedora-Paket ab v1.0 ist das WebAssembly ein Hindernis (dort
   sind vorgebaute Binärteile verboten): schnapp-ocr entfällt dort oder entsteht aus Quellen.
2. **COPR:** „make srpm“ läuft im Chroot der Fedora-Fassung des Builders, der Vendor-Schritt darf deshalb die
   Go-Werkzeugkette nachladen (`GOTOOLCHAIN=auto`; geprüft unter Fedora 44 mit Go 1.26), der Bau bleibt bei
   `GOTOOLCHAIN=local` (K-A2). `srpm.sh` prüft den Tarball gegen die Prüfsumme des PKGBUILD (K-A3), `pruefen.sh`
   scheitert an rpmlint-Fehlern (K-A4), die Spec listet die Lizenzen einmal und verlangt `hicolor-icon-theme` (K-A10).
   EPEL ist nur über CentOS Stream geprüft (K-A5, `docs/betrieb.md`). Der COPR-Bau gegen RHEL 9 + EPEL ist seit
   Nachtrag 3 Punkt 6 grün; installiert ist unter AlmaLinux und Rocky geprüft, unter RHEL nicht.
3. **AUR:** Module lädt `prepare()` (Go-Richtlinie von Arch), `build()` nimmt sie aus dem Cache (K-A12).


## Nachtrag 5 (10.12.2026, Karte #542): Arch-Abkömmlinge ohne AUR — openSUSE Build Service, CachyOS

Entschieden von Claude (Andi: „arbeite selbstständig“). Anlass: Das AUR nimmt keine Konten an (Nachtrag 1 Punkt 5);
Arch, CachyOS, Manjaro und EndeavourOS sollen Schnapp trotzdem mit `pacman -Syu` aktuell halten. Quellen in
`knowledge/sources-visited.md` (10.12.2026).

1. **openSUSE Build Service (OBS) taugt.** Er baut Arch-Pakete aus einem PKGBUILD gegen das Projekt `Arch:Extra` (die
   laufende Arch-Basis) und veröffentlicht ein pacman-Repo unter `download.opensuse.org/repositories/<Projekt>/Arch_Extra/`
   (Repo-Name im Projekt frei, üblich `Arch_Extra` oder `Arch`). **Signiert wird mit einem Schlüssel je Projekt, den OBS
   hält:** Pakete (`.pkg.tar.zst.sig`) und Datenbank (`.db.sig`), der öffentliche Schlüssel liegt als `.key` daneben.
   Andi braucht also keinen eigenen Schlüssel, wie bei COPR. Belegt an drei Projekten aus der ArchWiki-Liste
   „Unofficial user repositories“, alle mit frischen, signierten Paketen und Datenbanken (22.11. bis 09.12.2026).
   Die Störungen mit `%PGPSIG%` aus 2016 und 2019 (Mailingliste, Forum) sind damit überholt.
2. **Ohne Netz im Bau, wie bei COPR (Nachtrag 3 Punkt 1).** OBS baut offline. Das AUR-PKGBUILD lädt die Module in
   `prepare()` (Nachtrag 4 Punkt 3) und taugt dafür nicht. Weg: Der Release-Workflow hängt je Tag ein reproduzierbares
   `schnapp-X.Y.Z-vendor.tar.gz` an (Inhalt wie Source1 von COPR, `packaging/copr/srpm.sh`), ein eigenes
   `packaging/obs/PKGBUILD` nennt Tarball und Vendor-Archiv in `source=()` und baut mit `-mod=vendor`, `GOPROXY=off`.
   Die Quellen holt der OBS-Dienst `download_files` (`_service`); er liest auch PKGBUILD samt `name::url` (belegt im
   Quelltext des Dienstes, Repo openSUSE/obs-service-download_files). Prüfung lokal mit `makepkg` im Container mit
   `--network none` für den Bau.
3. **Einbinden beim Nutzer** (Text für `docs/guide.md` und `docs/betrieb.md`, sobald das Repo steht): Schlüssel holen,
   `pacman-key --add` und `pacman-key --lsign-key <Fingerabdruck>`, dann in `/etc/pacman.conf` ein Abschnitt mit
   `Server = https://download.opensuse.org/repositories/home:/<Konto>/Arch_Extra/$arch`. Nur `x86_64`.
4. **Grenzen:** Gebaut wird gegen das laufende Arch. Manjaro hält seine stabile Linie Wochen hinter Arch (Allgemeinwissen, unbelegt); ein Paket,
   das gegen neuere Bibliotheken gelinkt ist, kann dort ein Teil-Update verlangen. Schnapp hängt nur an glibc,
   wayland, libxkbcommon und libglvnd, das Risiko ist klein, aber ungeprüft. EndeavourOS folgt Arch direkt.
5. **CachyOS:** Die Wiki-Seite „Submitting package requests“ ist seit 29.10.2025 entfernt (Commit c90e7614 im
   Repo CachyOS/wiki). Neue Pakete wünscht man im Forum, Kategorie Feedback → Repository (discuss.cachyos.org); der
   Tracker CachyOS/distribution nimmt per Vorlage nur Fehler, Verbesserungen ohne Paketbezug und Paket-Updates.
   Beobachtet: Das Team übernimmt bevorzugt Pakete, die es im AUR schon gibt und nach denen gefragt wird; ein Paket
   ohne AUR hat wenig Aussicht. Die Repos von CachyOS sind laut ihrer Repository-Richtlinie nur für CachyOS und Arch,
   Manjaro und EndeavourOS ausdrücklich nicht. Ein PR an CachyOS/CachyOS-PKGBUILDS (README: Fork, PR, Arch-Richtlinien)
   bleibt möglich, ersetzt die Anfrage aber nicht. **Folge:** Der Paketwunsch kommt erst, wenn das AUR-Paket steht
   (Karte #512); Andi schickt ihn ab, Text in `docs/betrieb.md` (Abschnitt CachyOS).
6. **Wer was tut:** Konto und Projekt auf build.opensuse.org legt Andi an (Repo `Arch_Extra`, Architektur `x86_64`);
   Claude baut `packaging/obs/`, das Vendor-Asset im Release-Workflow und die Prüfung (eigene Karte). Taugt der Weg
   beim ersten echten Bau nicht, bleibt als Ersatz ein eigenes signiertes pacman-Repo (Schlüssel bei Andi, Signatur in
   der CI) — mehr Pflege, deshalb nur als Rückfall.

## Nachtrag 6 (11.12.2026): Zeitplan bis v1.0

Andi, 11.12.2026: „ja, passt, wobei wir gern vorziehen können, was sich vorziehen lässt“. Stand der Bedingungen aus
Punkt 1: Sprint 17 bis 19 sind erledigt (v0.13.0 als Pre-release veröffentlicht); ein Kanal für Fremde fehlt noch
(COPR baut, das AUR-Paket ist nicht hochgeladen, Flathub nicht eingereicht); Wochen ohne neue Fehlerberichte gab es
noch nicht, Releases kamen alle ein bis zwei Tage.

1. **Sprint 20 (bis etwa 20.12.2026):** einstellbare Ablage und Dateinamen (#562), offene Befunde schließen (F-1475,
   F-1484, F-1490, F-1643, F-1686, F-1689, F-1707), Echtproben GNOME und Hyprland in der Test-VM (#553), AUR hochladen
   (#512), Flathub vorbereiten (#514), COPR-Bau 0.13.0 (#561), langsame UI-Tests (#527). Abschluss mit einer letzten
   0.x-Release (voraussichtlich v0.14.0). Was sich vorziehen lässt, wird vorgezogen.
2. **Ruhephase bis Anfang Januar 2027:** keine neuen Funktionen, nur Fehlerbehebungen (Patch-Releases 0.14.x). Sie
   erfüllt die Bedingung „einige Wochen ohne neue Fehlerberichte“.
3. **Freigabe-Sprint v1.0 (Mitte Januar 2027):** Dateiformat festschreiben (ADR-0006), erste Release ohne
   Pre-release-Kennzeichen; danach Einreichungen bei Debian, Fedora und nixpkgs (Punkt 4, Karten #515, #516, #499).

## Nachtrag 7 (12.12.2026, Karte #571): COPR — offizielles Go, wo die Distribution nachhinkt

Anlass: Die COPR-Bauten 11473628 und 11476691 (0.13.0) scheiterten in `epel-9`, `epel-10` und `centos-stream-9` an
„No matching package to install: 'golang >= 1.27.5'“. CentOS Stream 9 und 10 hatten am 12.12.2026 noch Go 1.27.4,
das GO-2026-7038 trägt (F-1709, F-1713). Andi, 12.12.2026: „die 0.14 sollten wir dort wieder grün bekommen“.
Entschieden von Claude („arbeite selbstständig“), nach dem Vorbild der Flake (F-1711) und des AppImage-Baus.

1. **Source2 = offizielles Go der Mindestfassung.** Die Spec nennt `%global go_min` (die `toolchain` aus `go.mod`) und
   `%global go_sha256` (dieselbe Summe wie `packaging/appimage/bauen.sh`, Quelle go.dev). `srpm.sh` lädt
   `go<go_min>.linux-amd64.tar.gz` im Netz-Schritt „make srpm“ und prüft die Summe; das SRPM trägt das Archiv.
2. **Wahl im Bau:** `BuildRequires: golang` ohne Mindestfassung. Ist das Go der Distribution älter als `go_min`, prüft
   `%build` die Summe erneut, packt Source2 im Bauordner aus und stellt es vorn in den `PATH`. Sonst baut das Go der
   Distribution, Source2 bleibt ungenutzt. Der Bau bleibt offline (`GOPROXY=off`, `GOTOOLCHAIN=local`), Punkt 1 aus
   Nachtrag 3 gilt weiter. Zieht CentOS nach, entfällt der Umweg von selbst.
3. **Kein Netz im Bau, kein eigenes golang-Paket im Repo.** Verworfen: „Internet im Bau“ mit `GOTOOLCHAIN=auto`
   (Projekteinstellung bei Andi, macht jeden Bau netzabhängig) und ein eigenes golang 1.27.5 im COPR-Projekt (überschriebe
   bei Nutzern das golang der Distribution). Das offizielle Fedora-Paket ab v1.0 darf keine Werkzeugkette mitbringen;
   dort gilt dann das Go der Distribution.
4. **Prüfung:** `scripts/paketstand` hält `go_min` gleich der `toolchain`, Archivname und Summe gleich dem AppImage-Bau und
   verbietet eine Mindestfassung an `BuildRequires: golang`. `packaging/copr/pruefen.sh` überspringt kein Ziel mehr und
   zeigt je Ziel die Zeile `go version` aus dem Bau. Release 0.13.0-2 trägt die Änderung; Andi stößt danach einen Bau an.

## Nachtrag 8 (13.12.2026, Karten #514 und #596): Flathub verworfen, eigenes Flatpak-Repo

Punkt 3 (Flathub) entfällt. Andi hat die Einreichung am 13.12.2026 nach dem Prüfbau abgebrochen (Manifest und alle
Texte ohne KI-Hilfe, Video in der PR-Vorlage, kurze Entwicklungsgeschichte). An ihre Stelle tritt ADR-0082: eine
`.flatpak`-Datei an jeder Release und ein signiertes Flatpak-Repo auf GitHub Pages, beides von Claude gepflegt.

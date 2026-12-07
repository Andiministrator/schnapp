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
2. **Jetzt (Sprint 17): AUR, nixpkgs, COPR.**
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
  mit Bezug auf v1.0.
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

# Plattformen und ihre Regeln zu KI-erzeugtem Code

Stand: 2026-12-07 (Distributionen), 2026-11-22 (Gio-Patch eingereicht, PR #204 und #205), 2026-11-21, 2026-11-19

Schnapp wird überwiegend von Claude geschrieben; das schließt manche Plattformen aus oder bindet sie
an Auflagen. Quellen: `sources-visited.md` (Einträge vom 19.11.2026; Distributionen 07.12.2026 nur aus Websuchen,
keine Primärquelle geöffnet — vor jeder Einreichung den Wortlaut selbst lesen).

## Codeberg — ausgeschlossen

Nutzungsbedingungen § 2 Abs. 1 Nr. 7 (seit Juli 2026, Mitgliederabstimmung 358:144): „You must not share projects
that mostly consist of code written by "generative AI"-tools" — ausdrücklich mit Claude und OpenAI Codex als Beispiel.
Begründung: unklarer Urheberrechtsstatus, kaum Schutz gegen schädlichen Code. Erlaubt bleibt nur geringe KI-Hilfe.
**Folge:** Schnapp kann nicht auf Codeberg liegen (Andi, 19.11.2026; ADR-0010).

## Flathub — erlaubt mit Offenlegung, aber mit harten Grenzen

**Verworfen am 13.12.2026 (Andi, ADR-0082):** Nach grünem Prüfbau abgebrochen. Gründe: Manifest und alle Texte der
Einreichung ohne KI-Hilfe (die `AGENTS.md` im Repo flathub/flathub weist Agenten an, beim Ausfüllen nicht zu helfen),
PR-Vorlage verlangt ein Video der App als Flatpak, Apps mit kurzer Geschichte werden „in der Regel“ nicht angenommen.
Statt dessen eigenes Flatpak-Repo auf GitHub Pages. Die Regeln unten bleiben als Stand für eine spätere Neubewertung.

Verlauf: Mai 2026 Verbot fast aller KI-erzeugten Apps, Oktober 2026 zurückgenommen und durch eine Offenlegungspflicht
ersetzt (laut GamingOnLinux und Linuxiac; Wortlaut vor einer Einreichung in Flathubs Doku selbst prüfen).
- KI-erzeugten Code, Doku, Paketierung **offenlegen** (welche Teile, ungefährer Umfang).
- Das **Flathub-Manifest darf nicht KI-erzeugt oder KI-unterstützt** sein — Andi schreibt es selbst.
- **KI-Werkzeuge dürfen keine Einreichungs-PRs öffnen** oder deren Commit-Nachrichten, Beschreibungen, Antworten
  verfassen. Das macht Andi.
- Prüfer dürfen nach Umfang der KI-Anteile ablehnen; Offenlegung ist keine Zusage.
- **Wortlaut geprüft am 10.12.2026** (flathub-infra/documentation, `docs/02-for-app-authors/02-requirements.md`,
  Abschnitt „Generative AI policy“, Stand 04.10.2026): „Flathub manifests must not contain AI-generated or AI-assisted
  content. Disclosure does not exempt manifests from this restriction.“ Erlaubt ist KI „only for research,
  discussion, or debugging“, wenn nichts Erzeugtes in App oder Paketierung landet.
- **Erneut geprüft am 13.12.2026** (docs.flathub.org/docs/for-app-authors/requirements, Anker `#generative-ai-policy`;
  letzter Commit der Quelldatei 04.10.2026): unverändert. Dazu: „AI tools or agents must not open or automate Flathub
  submission pull requests“, „Submitters must not request AI-agent reviews“, die Offenlegung muss „the affected parts
  and approximate extent“ nennen. Einen festen Ort für die Offenlegung (Formularfeld, PR-Vorlage) nennen weder
  `requirements` noch `submission`; der PR geht über die Weboberfläche gegen den Zweig `new-pr`, Titel
  „Add <App-ID>“. Naheliegend ist die Offenlegung im PR-Text, den Andi schreibt.
- **Folge für die Zusammenarbeit (Karte #514):** Claude schreibt keine Manifest-Zeilen, auch nicht als
  Vorschlag zum Umschreiben (das wäre „AI-assisted“). Claude darf erklären, auf Doku zeigen, Fakten über Schnapp
  liefern (`docs/flatpak-hinweise.md`), Fragen beantworten und Fehlermeldungen deuten; formulieren muss Andi.
- **Metainfo ist kein Manifest** (Wortlaut geprüft am 10.12.2026, `requirements`): Das Verbot nennt nur „Flathub
  manifests“; die Metainfo „must be integrated in the upstream project“ und fällt als Teil der App unter die
  Offenlegung. Sie liegt in `data/io.github.andiministrator.Schnapp.metainfo.xml`. Claude hat das leere XML-Gerüst
  angelegt, die ersten Inhalte schrieb Andi. Die `<release>`-Einträge ab 0.13.0 schreibt Claude (Andi, 10.12.2026: kein
  Vorteil, wenn er sie schreibt; das Verbot gilt nur dem Manifest). In der Offenlegung nennen.
**Folge:** Flathub bleibt möglich, aber nur mit Andis Handarbeit an Manifest und Einreichung und ohne Garantie.
Alternative: eigenes Flatpak-Repo oder Pakete (AUR, eigene Releases).

## Gio — Patch einreichen (Stand 22.11.2026, Karten #17 und #157)

Quelle: https://gioui.org/doc/contribute, am 21.11.2026 geöffnet und gelesen (Zitate gekürzt):

- **Hauptweg Mailingliste:** „Patches should be sent to ~eliasnaur/gio-patches@lists.sr.ht mailing list with the
  `git send-email` command.“ Kein SourceHut-Konto nötig („No Sourcehut account is required and you can post without
  being subscribed“). Betreff-Präfix per `git config format.subjectPrefix "PATCH gio"`, sonst greifen die
  automatischen Tests nicht; Neufassungen mit `-v2` usw.
- **GitHub nur als Ersatzweg:** „If using sourcehut is problematic the project is mirrored on Github and does accept
  pull-requests.“
- **Sign-off ist Pflicht**, auch für Pull Requests („signing the commits with --signoff is still required“, DCO,
  Kompatibilität mit MIT und UNLICENSE). Der Sign-off läuft unter Andis GitHub-Namen; eingereicht wird nur mit seiner Zustimmung (siehe unten).
- **Bitte des Betreuers (PR #205, Ende November 2026):** Elias Naur schrieb nach der Offenlegung im ersten Beitrag: „Please leave out Co-Authored-By trailers and mention of tooling use.“ Seitdem: keine `Co-Authored-By`-Zeilen in Gio-Commits und keine Erwähnung von KI-Werkzeugen in Antworten und Beschreibungen bei Gio. Die Offenlegung ist mit #205 einmal erfolgt (F-375 geschlossen 09.12.2026). Antworten dort schlicht schreiben: kurze Sätze, keine Semikolons oder Gedankenstriche (Andi 09.12.2026).
- **Zu KI-erzeugtem Code sagt die Seite nichts.** Offenlegung im Anschreiben ist trotzdem der ehrliche Weg
  (eigene Abwägung, keine Gio-Regel).
- ⚠️ unbelegt (nur Suchtreffer, Newsletter nicht geöffnet): Gio v0.10.3 ist die aktuelle Fassung (September 2026).
- **Entscheidung (Claude im Auftrag Andis, 21.11.2026):** Pull Request am GitHub-Spiegel `gioui/gio` — Andis
  GitHub-Konto ist eingerichtet, `git send-email` wäre neu einzurichten. Gio nimmt PRs als Ersatzweg ausdrücklich an;
  im PR-Text kurz sagen, warum nicht per Mail. Die Mailingliste bleibt der Weg, wenn die Gio-Leute darum bitten.
- Vorbereitung (Karte #17): Patch in zwei Teile (FullscreenOn/WaylandOutputs; fractional-scale + viewporter samt
  Zeiger), Protokoll-Code per `go:generate` statt erzeugter Dateien, `log.Printf` in `outputByName` als offene Frage.
- **Umgesetzt 21.11.2026 abends (Claude):** zwei PRs gegen Gio `main` (nicht v0.10.3; `main` hatte 36 Commits mehr, die
  Serie ließ sich ohne Konflikt umsetzen). PR 1 in drei Commits (Ausgaben, gebrochene Skalierung, Zeigerbild), PR 2 in
  zwei (alles in die Pipe schreiben, Bildtyp anbieten). Der Schnapp-eigene Haken `ClipboardWriteError` geht nicht
  hinaus (API nur für Schnapp). Gio legt erzeugten Protokoll-Code **neben** den `go:generate`-Zeilen ins Repo; also
  beides. Neu erzeugt mit wayland-scanner 1.26.0 aus `wayland-protocols` (Git, freedesktop): bitgleich zu unseren
  Dateien bis auf einen behobenen Tippfehler im Kommentar („the the“). Mehrere Hunks mit gemischten Themen ließen sich
  mit `patch` nicht sauber zerlegen; von Hand nachgezogen, danach Vergleich des Endstands mit `third_party/gio` (nur
  Kommentare, `go:generate` und Zwischenablage weichen ab). Vorbereitung und Anleitung lagen unter
  `tmp/sprint10/gio-einreichung/` (`ANLEITUNG.md`).
- **Eingereicht 22.11.2026** (Andi bestätigt; `gh`-Anmeldung durch Andi, Fork, Push und PRs durch Claude):
  PR 1 https://github.com/gioui/gio/pull/204 (drei Commits), PR 2 https://github.com/gioui/gio/pull/205 (zwei Commits),
  aus dem Fork `Andiministrator/gio`. Sign-off `Andiministrator` mit der GitHub-noreply-Adresse (kein Klarname).
  Offenlegung im PR-Text: KI schrieb Code, Tests und Text, Andi nutzt den gepatchten Gio täglich — nicht „reviewed and
  tested by me“ (stimmte nicht). Begleitung der Reviews: Karte #157; Antworten vorher Andi zeigen.

## Distributionen (Stand 07.12.2026, nur Websuche — Wortlaut vor einer Einreichung selbst lesen)

- **nixpkgs:** am 07.12.2026 im Wortlaut gelesen (`CONTRIBUTING.md` auf master, Abschnitt „Automation/AI policy“): eine
  verantwortliche Person prüft vor der Einreichung und beantwortet Rückfragen selbst („without simply forwarding
  messages back and forth to automated tools“); KI-Ausgabe ist in PR-Texten, Kommentaren, Reviews und im Rumpf von
  Commit-Nachrichten verboten (erste Zeile und Trailer dürfen erzeugt sein); Pflicht ist ein Trailer `Assisted-by:` mit
  Werkzeug und Modell samt Version, `Co-authored-by` genügt nicht; Verstöße können zum Schließen des PRs führen. Die
  Ankündigung „ban most LLM prose“ (PR #581542) ist damit Regel. `pkgs/README.md` rät Upstream-Entwicklern, für die
  eigene Software eher auf einen anderen Einreicher zu warten (Nutzerschaft). **Folge für #499:** ADR-0075 Nachtrag 2,
  Ablauf in `docs/betrieb.md`.
- **Debian:** Allgemeine Abstimmung „LLM usage in Debian“ (Wahl bis 28.08.2026): Verbot abgelehnt, Offenlegung
  erwünscht, ungeprüftes Hochladen KI-erzeugten Materials widerspricht der Praxis. Neue Pakete brauchen ohnehin ITP,
  Mentors-Upload und einen Sponsor (Debian Developer); Go-Programme laufen über das Go-Team mit einzeln paketierten
  Abhängigkeiten.
- **Fedora:** AI-Assisted Contributions Policy v1.0 (Council, 24.10.2025; Wortlaut am 07.12.2026 gelesen): KI „MAY“,
  Verantwortung beim Beitragenden; Offenlegung „MUST“, wenn wesentliche Teile unverändert aus dem Werkzeug stammen,
  sonst „SHOULD“; empfohlen `Assisted-by:`-Trailer bzw. Vorspann. Kurz: erlaubt mit Offenlegung
  (`Assisted-by:`-Trailer), KI entscheidet keine Reviews. Neue Paketierer brauchen Review (Bugzilla, `FE-NEEDSPONSOR`)
  und einen Sponsor. Ohne Sponsor geht COPR (eigenes Repo bei Fedora). RHEL nimmt keine Fremdpakete; der Weg dorthin
  ist EPEL (aus einem Fedora-Paket).
- **Arch:** keine eigene KI-Regel zum AUR — am 07.12.2026 im Wortlaut der „AUR submission guidelines“ (Stand
  27.10.2026, aus dem Wiki-Abzug `arch-wiki-docs`) bestätigt; dort steht nur, Automatik ersetze die Handarbeit des
  Maintainers nicht. Arch empfiehlt 0BSD mit `LICENSE` und `REUSE.toml` für Paketquellen (ADR-0075 Nachtrag 1).
  wiki.archlinux.org weist automatische Abrufe ab (Anubis); der Weg ist das Paket `arch-wiki-docs`. AUR-Upload macht
  jeder mit Konto. Offizielle Repos nur, wenn ein
  Package Maintainer das Paket übernimmt (nicht beantragbar).
- **Gentoo, NetBSD:** verbieten LLM-erzeugten Code (Forenaussage, nicht nachgeprüft).

## Für alle öffentlichen Orte

KI-Anteil in der README offen nennen (passt zu Flathub-Pflicht und schafft Vertrauen). Vor jeder neuen Plattform deren
aktuelle Regeln zu KI-Code prüfen und hier nachtragen.

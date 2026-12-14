# ADR-0082: Eigenes Flatpak-Repo statt Flathub

## Status
Akzeptiert (Andi, 13.12.2026, Karte #596). Auf die Frage, wie es Schnapp ohne Flathub als Flatpak geben soll, wählte
Andi „Eigenes Repo + Bundle“. Ersetzt ADR-0075 Punkt 3 (Flathub), siehe dort Nachtrag 8.

## Kontext
ADR-0075 Punkt 3 sah Flathub vor. Bis zur Einreichung war alles bereit: Andis Manifest an v0.14.0, Prüfbau mit
`flathub-build`, Linter grün (Karte #514). Beim Ausfüllen der PR-Vorlage zeigte sich der Aufwand:

- Das Manifest und jeder Text der Einreichung (PR, Commit, Antworten an die Prüfer) müssen ohne KI-Hilfe entstehen
  (Generative AI policy, `knowledge/topics/plattformen-und-ki-regeln.md`). Bei einem Projekt, das überwiegend mit
  Claude entsteht, fällt jede Pflege nach jedem Tag an Andi.
- Die PR-Vorlage verlangt ein Video der App als Flatpak.
- Flathub nimmt Apps mit kurzer Entwicklungsgeschichte „in der Regel“ nicht an; Schnapp ist keine vier Wochen alt.

Andi am 13.12.2026: „das ist mir echt zu doof“. Flatpak als Weg bleibt trotzdem wertvoll: eine Datei für alle
Distributionen, Sandkasten, Updates über Discover und GNOME Software. Schnapp kann im Flatpak schon alles, was es
braucht (Freigaben aus `/.flatpak-info`, Papierkorb über das Portal, ADR-0016 Nachträge 16 und 17).

## Entscheidung
1. **Manifest im Schnapp-Repo** unter `packaging/flatpak/`, geschrieben und gepflegt von Claude wie jede andere
   Paketierung. Quellen sind das Quellarchiv des Commits (`git archive`) und das Vendor-Archiv
   (`packaging/vendor-archiv.sh`), gebaut ohne Netz; die Version setzt das Skript ein. Runtime
   `org.freedesktop.Platform` mit der Go-Erweiterung aus dem SDK, Zweig `stable`, nur x86_64.
2. **Jeder Tag liefert eine `.flatpak`-Datei** als Anhang der Release (`schnapp-X.Y.Z-x86_64.flatpak`, in
   `SHA256SUMS`). Gebaut im Workflow `release`, Job `flatpak`, im Container
   `ghcr.io/flathub-infra/flatpak-github-actions` mit der Action `flatpak/flatpak-github-actions/flatpak-builder`.
   Die Datei trägt Adresse und öffentlichen Schlüssel des eigenen Repos (`build-bundle --repo-url --gpg-keys`): Wer sie
   installiert, bekommt danach Updates aus dem Repo. Die Runtime kommt von Flathub (`--runtime-repo`).
3. **Ein signiertes Flatpak-Repo auf GitHub Pages** unter `https://andiministrator.github.io/schnapp/flatpak/`, dazu
   `schnapp.flatpakref` (Installieren mit einem Klick) und `schnapp.flatpakrepo` (Quelle hinzufügen). Der Workflow
   `flatpak-repo` läuft, wenn Andi eine Release veröffentlicht: Er lädt die `.flatpak`-Datei dieser Release, prüft sie
   gegen `SHA256SUMS`, importiert sie in ein frisches Repo, signiert Commit und Zusammenfassung und stellt das Ganze
   mit `actions/deploy-pages` online. Das Repo hält nur die jüngste Fassung (alte Commits braucht ein Update nicht).
4. **Schlüssel:** ein eigener Signierschlüssel nur für dieses Repo. Andi legt ihn selbst an (gpg ruft Claude nicht
   auf), der private Teil liegt nur als Secret `FLATPAK_GPG_PRIVATE_KEY` bei GitHub, der öffentliche als
   `packaging/flatpak/schnapp-flatpak.gpg` im Repo. Signiert wird nur im Runner.
5. **Kein Flathub**, auch nicht später ohne neue Entscheidung. Die Flathub-Teile in Doku und Wissensbasis werden auf
   „verworfen“ gestellt; `flathub/` (Andis Manifest) hat Andi am 13.12.2026 gelöscht.

## Folgen
- Installieren: `flatpak install https://andiministrator.github.io/schnapp/schnapp.flatpakref` oder die
  `.flatpak`-Datei von der Release-Seite. Danach kommen Updates mit `flatpak update` und in Discover/GNOME Software.
- Anders als bei Flathub findet man Schnapp nicht in der Suche der Software-Zentren, bevor man die Quelle einmal
  hinzugefügt hat. Bekanntmachung läuft über README, Release-Seite und Vorstellungen (Karten #594, #595).
- GitHub Pages trägt bis auf Weiteres nur dieses Repo. `deploy-pages` ersetzt die ganze Seite: Eine spätere Website
  muss im selben Workflow entstehen und das Repo unter `/flatpak/` mitnehmen.
- Geht der Schlüssel verloren, braucht es einen neuen; Nutzer müssen die Quelle dann einmal neu hinzufügen. Andi
  sichert den privaten Teil.
- Das Repo steht erst mit dem ersten Tag nach dieser Entscheidung, der die `.flatpak`-Datei mitbringt.

## Nachtrag 1 (13.12.2026, Kritik zum Abschluss Sprint 22)

1. **Die `.flatpak`-Datei trägt keine Update-Quelle (F-1819, ändert Punkt 2).** Mit `--repo-url` und `--gpg-keys`
   legt flatpak beim Installieren eine Quelle mit Signaturprüfung an und verlangt dann eine Signatur des Commits; das
   Bau-Repo im Job `flatpak` ist unsigniert, die Installation brach ab („GPG verification enabled, but no signatures
   found“, lokal nachgemessen). Signieren im Job `flatpak` hieße den Schlüssel in einen zweiten Workflow legen. Die
   Datei ist deshalb nur zum Installieren ohne Repo da und bekommt keine Updates; Updates gibt es über die
   `.flatpakref`. Der Job `flatpak` probt jetzt die Installation der Datei und den Repo-Schritt unsigniert (F-1820).
2. **Container per Digest (F-1821).** Beide Workflows nehmen das Abbild
   `ghcr.io/flathub-infra/flatpak-github-actions:freedesktop-26.08` fest per `sha256`; heben heißt Digest ändern und
   neu proben.
3. **Secret an der Umgebung (F-1822, ändert Punkt 4).** `FLATPAK_GPG_PRIVATE_KEY` gehört als Secret an die Umgebung
   `github-pages` (lässt nur `main` und Tags `v*` zu), der Job `repo` nennt die Umgebung; der gpg-agent wird nach dem
   Signieren beendet. Andi hat das Secret am 13.12.2026 an die Umgebung verlegt und das Repo-Secret gelöscht
   (`docs/betrieb.md` Schritt 4). Nachgewiesen am ersten Lauf von `flatpak-repo` zu v0.14.1 (13.12.2026, grün, Karte #602).
4. **Go-Fassung im Bau (F-1824).** `packaging/flatpak/go-fassung-pruefen.sh` bricht den Bau ab, wenn das Go der
   SDK-Erweiterung älter ist als die `toolchain` aus `go.mod` und `ocr/go.mod` (13.12.: Erweiterung 26.08 mit 1.27.5).
5. **Fensterkennung (F-1825).** Im Flatpak ist `xdg_toplevel.app_id` die App-ID aus `/.flatpak-info`, ebenso Symbol und
   `desktop-entry` der Hinweise (ADR-0017 Nachträge 11 und 12).
6. **Offen, im Backlog:** Agenten-Einwilligung im Flatpak unlesbar (F-1846, Karte #604, Weg: `~/.config/schnapp` nur
   lesend freigeben), danach MCP-Bestätigung im Flatpak (F-1823, ADR-0030), Verlängerung des Schlüssels und Schutz vor älterem Tag (F-1827), Vendor-Archiv nur einmal (F-1831). Zwischenablage unter KDE im Flatpak gemessen
   14.12.2026: Kopiertes bleibt nach dem Schließen (F-1826, `docs/flatpak-hinweise.md` Punkt 12).

# Findings

Typen: `[S]` Sicherheit · `[K]` Stabilität · `[B]` Blockierend · `[V]` Verbesserung · `[D]` Konsistenz.
Priorität: P0 (sofort) · P1 (diesen Sprint) · P2 (nächsten Sprint) · P3 (irgendwann).
Schulden-Grenze: > 10 offene `[K]`-Findings → Hygiene-Sprint einplanen.

**Jedes offene Finding hat eine offene Board-Karte** mit seiner F-Nummer in Titel oder Beschreibung.

**Pflichtangaben für offen eingetragene Befunde:**
- **Prüfbefehl** — ein Aufruf mit erwartetem Wert, an dem sich ablesen lässt, ob die Lücke noch besteht. Am besten
  eine Verhaltensprobe (Test, Aufruf, Messung); ein Wort-`grep` nur für reine Doku-Befunde.
- **Widerlegungsbedingung** — nur bei Befunden, deren Fix-Richtung Code ändert: woran sich zeigt, dass der notierte Weg
  nicht trägt. Für `[D]` freiwillig.

Im selben Zug gefundene und behobene Befunde brauchen beides nicht; dort steht der Test im Fix-Commit.

## Offen

| ID | Typ | P | Sprint | Beschreibung | Status |
|---|---|---|---|---|---|
| F-1819 | [B] | P1 | Sprint 22 | **Die `.flatpak`-Datei der Release ließ sich nicht installieren** (Kritik Abschluss S22 B-2, Fable): `buendeln` bettete mit `--gpg-keys` den Schlüssel ein, der Commit im Bau-Repo ist unsigniert; flatpak legt dann eine Quelle mit Signaturprüfung an und bricht ab („GPG verification enabled, but no signatures found“, lokal nachgemessen). | behoben (Karte #598, 74a6e7b0): Datei ohne Update-Quelle, Updates über die `.flatpakref` (ADR-0082 Nachtrag 1) |
| F-1820 | [K] | P2 | Sprint 22 | **Probelauf probte weder Repo-Schritt noch Installation** (Kritik S22 K-1): F-1819 und der Repo-Schritt wären erst nach dem Veröffentlichen aufgefallen. | behoben (Karte #598, 74a6e7b0): Job `flatpak` installiert die Datei (`--no-deps`) und fährt `flatpak.sh repo` unsigniert |
| F-1821 | [S] | P2 | Sprint 22 | **Flatpak-Container nur per Tag** (Kritik S22 S-1): Das Abbild baut die Datei (`--privileged`) und liest in `flatpak-repo` den privaten Schlüssel; ein neu geschobenes Abbild könnte ihn ausschleusen oder eine veränderte App signieren lassen. | behoben (Karte #598, 74a6e7b0): beide Workflows per `sha256:4af4be93…` |
| F-1822 | [S] | P3 | Sprint 22 | **Schlüssel als Repo-Secret, gpg-agent bleibt** (Kritik S22 S-2, dazu K-5 Tag-Muster): Jeder Workflow auf jedem Zweig sah `FLATPAK_GPG_PRIVATE_KEY`; das Tag-Muster war ein Glob. | teilweise: Code behoben (Karte #598, 74a6e7b0: Job `repo` mit `environment: github-pages`, `gpgconf --kill gpg-agent`, Tag per Regex); offen bis Andi das Secret an die Umgebung verlegt (`docs/betrieb.md` Schritt 4). **Prüfbefehl:** Lauf `flatpak-repo` grün, Repo-Secret gelöscht |
| F-1823 | [D] | P3 | Sprint 22 | **MCP-Bestätigung im Flatpak ungeprüft** (Kritik S22 S-3, als `[S]` gemeldet, herabgestuft): Die Prozessbindung (ADR-0030 Nachtrag 5) vergleicht PIDs aus verschiedenen Namensräumen. `pruefeSitzung` verlangt `w > 0`, SO_PEERCRED liefert für einen Compositor außerhalb des Namensraums 0: die Prüfung scheitert sicher, `confirm` nimmt im Flatpak nicht auf. Grenze dokumentiert (ADR-0030, `docs/flatpak-hinweise.md` Punkt 13, Release-Notizen). **Prüfbefehl:** im Flatpak `schnapp mcp` mit `confirm` aufrufen, erwartet Ablehnung „fremde Sitzung“. | backlog (Karte #600) |
| F-1824 | [S] | P3 | Sprint 22 | **Go-Fassung im Flatpak-Bau ungeprüft** (Kritik S22 S-4): `GOTOOLCHAIN=local` mit dem Go der SDK-Erweiterung, nichts hielt es auf der `toolchain` aus `go.mod`. | behoben (Karte #598, 74a6e7b0): `packaging/flatpak/go-fassung-pruefen.sh` im Bau; Erweiterung 26.08 hat 1.27.5 |
| F-1825 | [K] | P2 | Sprint 22 | **Fensterkennung passte im Flatpak nicht zur Desktop-Datei** (Kritik S22 K-2): app_id fest `schnapp`, Desktop-Datei und Symbol dort `io.github.andiministrator.Schnapp`. | behoben (Karte #598, 74a6e7b0): `ui.AppID` aus `FLATPAK_ID`, `TestAppIDImFlatpak`, ADR-0017 Nachtrag 11; Echtprobe der Taskleiste auf Karte #600 |
| F-1826 | [K] | P2 | Sprint 22 | **Zwischenablage im Flatpak unter KDE ungeklärt** (Kritik S22 K-3): KWin bietet Sandkasten-Clients kein `ext_data_control_manager_v1` an; Kopiertes bleibt dann vermutlich nur, solange der Editor offen ist, Einfügen über data-control scheitert. Dokumentiert in `docs/flatpak-hinweise.md` Punkt 12 und den Release-Notizen. **Prüfbefehl:** im Flatpak kopieren, Editor schließen, in einem anderen Programm einfügen. **Widerlegungsbedingung:** bleibt das Bild nach dem Schließen, trifft die Annahme nicht zu. | backlog (Karte #600) |
| F-1827 | [K] | P3 | Sprint 22 | **Schlüsselverlängerung und älterer Tag** (Kritik S22 K-4, K-5): Verlängern erneuert nur Repo und Secret, alte Installationen behalten den alten Schlüssel; ein Start von Hand mit älterem Tag ersetzt das Repo durch die ältere Fassung. **Prüfbefehl:** `grep -c gpg-import docs/betrieb.md` → mindestens 1; `flatpak-repo.yml` vergleicht den Tag mit der jüngsten Release. | backlog (Karte #601) |
| F-1828 | [D] | P2 | Sprint 22 | **sprint-abschluss.md: sechs Anhänge, kein Schritt flatpak-repo** (Kritik S22 D-1). | behoben (Karte #598, 74a6e7b0) |
| F-1829 | [D] | P2 | Sprint 22 | **Zusage „Flathub folgt“ in den Notizen v0.14.0** (Kritik S22 D-2): Datei und veröffentlichte Release-Seite. Die Seite ändert nur Andi. **Prüfbefehl:** `curl -s -A ci-check https://api.github.com/repos/Andiministrator/schnapp/releases/tags/v0.14.0 \| jq -r .body \| grep -c Flathub` → 0. | teilweise: Datei behoben (74a6e7b0), Seite offen (Karte #599) |
| F-1830 | [D] | P3 | Sprint 22 | **Flathub-Reste und falsche Verweise** (Kritik S22 D-3): ADR-0082 Punkt 5 und flatpak-hinweise nannten `flathub/` gitignoriert, open-decisions, ADR-0035 (tesseract gebündelt), ADR-0016 (Echtprobe vor Flathub), flatpak-hinweise Punkte 7, 10, 11. | behoben (Karte #598, 74a6e7b0) |
| F-1831 | [V] | P3 | Sprint 22 | **Vendor-Archiv zweimal, `lokal` nimmt Quelle aus HEAD** (Kritik S22 V-1): `bauen` erzeugt das Archiv für Anhänge und `flatpak-quellen` getrennt; `flatpak.sh lokal` packt `git archive HEAD`, Uncommittetes fehlt (am 13.12. selbst darüber gestolpert). **Prüfbefehl:** `grep -c vendor-archiv.sh .github/workflows/release.yml` → 1. | backlog (Karte #601) |

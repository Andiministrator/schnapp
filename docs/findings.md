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
| F-1833 | [K] | P3 | Sprint 22 | **`sort -V` und Vorabversionen in go-fassung-pruefen.sh** (Verify S22 Fund 3): „1.28“ sortiert vor „1.28rc1“; mit einer toolchain `go1.28rc1` bräche der Bau falsch ab oder bestünde falsch. Derzeit keine Vorabversion in go.mod. **Prüfbefehl:** `printf '1.28rc1\n1.28\n' \| sort -V \| head -1` → 1.28 (falsch). **Widerlegungsbedingung:** Vergleich über `go` selbst (etwa `go version -m` oder ein Go-Hilfsprogramm) ordnet rc vor final. | backlog (Karte #601) |
| F-1823 | [D] | P3 | Sprint 22 | **MCP-Bestätigung im Flatpak ungeprüft** (Kritik S22 S-3, als `[S]` gemeldet, herabgestuft): Die Prozessbindung (ADR-0030 Nachtrag 5) vergleicht PIDs aus verschiedenen Namensräumen. `pruefeSitzung` verlangt `w > 0`, SO_PEERCRED liefert für einen Compositor außerhalb des Namensraums 0: die Prüfung scheitert sicher, `confirm` nimmt im Flatpak nicht auf. Grenze dokumentiert (ADR-0030, `docs/flatpak-hinweise.md` Punkt 13, Release-Notizen). **Prüfbefehl:** im Flatpak `schnapp mcp` mit `confirm` aufrufen, erwartet Ablehnung „fremde Sitzung“. | backlog (Karte #600) |
| F-1826 | [K] | P2 | Sprint 22 | **Zwischenablage im Flatpak unter KDE ungeklärt** (Kritik S22 K-3): KWin bietet Sandkasten-Clients kein `ext_data_control_manager_v1` an; Kopiertes bleibt dann vermutlich nur, solange der Editor offen ist, Einfügen über data-control scheitert. Dokumentiert in `docs/flatpak-hinweise.md` Punkt 12 und den Release-Notizen. **Prüfbefehl:** im Flatpak kopieren, Editor schließen, in einem anderen Programm einfügen. **Widerlegungsbedingung:** bleibt das Bild nach dem Schließen, trifft die Annahme nicht zu. | backlog (Karte #600) |
| F-1827 | [K] | P3 | Sprint 22 | **Schlüsselverlängerung und älterer Tag** (Kritik S22 K-4, K-5): Verlängern erneuert nur Repo und Secret, alte Installationen behalten den alten Schlüssel; ein Start von Hand mit älterem Tag ersetzt das Repo durch die ältere Fassung. **Prüfbefehl:** `grep -c gpg-import docs/betrieb.md` → mindestens 1; `flatpak-repo.yml` vergleicht den Tag mit der jüngsten Release. | backlog (Karte #601) |
| F-1831 | [V] | P3 | Sprint 22 | **Vendor-Archiv zweimal, `lokal` nimmt Quelle aus HEAD** (Kritik S22 V-1): `bauen` erzeugt das Archiv für Anhänge und `flatpak-quellen` getrennt; `flatpak.sh lokal` packt `git archive HEAD`, Uncommittetes fehlt (am 13.12. selbst darüber gestolpert). **Prüfbefehl:** `grep -c vendor-archiv.sh .github/workflows/release.yml` → 1. | backlog (Karte #601) |

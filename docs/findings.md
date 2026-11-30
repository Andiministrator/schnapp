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
| F-1034 | [V] | P3 | Sprint 14 | **Menü „Werkzeuge“ deckt im kleinsten Fenster Menü- und Fußzeile ab** (Kritik #329 K-6): Mit sechzehn Einträgen (seit #330; fünfzehn seit #332) ist die Liste 332 px hoch und ragt 12 px unter das 320 hohe Fenster: Auswählen y 16 … Stauchen y 316, davon 14 px sichtbar (Sitzungs-QA 29.11. Q-1); Menülisten rollen nicht. **Prüfbefehl:** `scripts/probe.sh --drehbuch scripts/drehbuecher/rueckfall-menue-klein.txt --bild scripts/drehbuecher/testbild-1200x800.png --breite 480 --hoehe 320`, Foto 01: Liste über der Menüzeile. **Widerlegungsbedingung:** Werkzeug-Gruppen (#223) kürzen die Liste nicht. | offen (Karte #223) |
| F-196 | [D] | P3 | Sprint 6 | **Export unter Flatpak: Temporärdatei neben der gewählten Datei und angehängte Endung liegen außerhalb des Schreibrechts des Dokumenten-Portals** (Kritik Fable A-9; ADR-0025 Nachtrag 1). **Prüfbefehl:** Export im Flatpak-Bau. **Widerlegungsbedingung:** das Portal gewährt den Ordner. | teilweise behoben c6b0c1f: erlaubt der Ordner keine neue Datei (EACCES, EPERM, EROFS), schreibt der Export ein vorhandenes, reguläres Ziel direkt (vorher vollständig im Speicher gerendert); ADR-0025 Nachträge 3 und 4. Offen, nur im Flatpak-Bau prüfbar: unter dem Dokumenten-Portal keine Endung anhängen, current_name mit Endung je Filter; dazu prüfen, ob der Rückfall (ein Deskriptor mit `O_RDWR` und `O_NONBLOCK`, `Truncate(0)`, F-330, F-338) auf dem FUSE des Portals geht — vor einer Flathub-Einreichung (Karte #134) |
| F-375 | [D] | P3 | Sprint 10 | **Gio-Sign-off unter Pseudonym, Offenlegung weich** (Sitzungs-QA 22.11., Fable, Q-12): `Signed-off-by: Andiministrator <…noreply…>`; DCO-Projekte erwarten oft einen Klarnamen. „written with an AI assistant“ sagt nicht, dass die KI alles schrieb und niemand den Code Zeile für Zeile durchsah. **Prüfbefehl:** erste Review-Antwort in PR #204/#205 enthält die Klarstellung; Klarname nur auf Andis Entscheidung. | backlog (Karte #157; Andi 22.11.2026: Klarname im Sign-off ja, falls Gio danach fragt) |
| F-1240 | [K] | P2 | Sprint 14 | **Editor-Vorschau der Bildeffekte rechnet im Bild, in voller Größe und ohne Budget** (Kritik 88ed9135 K-2): `effektPruefen` ruft `render.Effektrand` im Fensterthread; Ring und Schatten über die ganze Effektfläche. Gemessen (16 Kerne): 1080p 43 ms, 4K 193 ms, 8K 746 ms, 16384² mit größten Effekten 24,2 s und rund 3,9 GiB — die Datei besteht `render.Pruefe` (1,22e11). **Prüfbefehl:** `GOFLAGS=-tags=novulkan,nox11 go test -overlay tmp/sprint14/kritik-336/overlay-render.json ./internal/render -run TestKritikZeitVorschau -v -count=1` (Messtest der Kritik, liegt nur lokal und gitignoriert unter `tmp/sprint14/kritik-336/`; beim Beheben in #421 als echten Test anlegen), Soll 8K unter 50 ms bzw. Rechnung außerhalb des Frames. **Widerlegungsbedingung:** ein Ring aus vier Streifen ist nicht bitgleich zum heutigen Rand zu bekommen, ohne die Unschärfe der ganzen Kontur zu rechnen. | offen (Karte #421; ADR-0060 Nachtrag 1 Punkt 2) |
| F-1241 | [K] | P3 | Sprint 14 | **`render.Bild` mit Effekten hält bis zu vier Vollbilder** (Kritik 88ed9135 K-3): Ansicht, Kontur, float32-Maske, Ergebnis; 16384² mit größten Effekten 19,9 s und HeapSys 7843 MiB statt 3079 MiB ohne Effekte; das Budget zählt nur Zeit. Nebenbefund: 32768×8192 mit denselben Effekten lehnt `Pruefe` ab, `SetzeBildeffekte` nimmt sie an (relevant mit Teil 2, Karte #420). **Prüfbefehl:** `KRITIK_GROSS=1 GOFLAGS=-tags=novulkan,nox11 go test -overlay tmp/sprint14/kritik-336/overlay-render.json ./internal/render -run TestKritikGross -v -count=1 -timeout 20m` (lokaler Messtest wie bei F-1240), Soll HeapSys unter dem Doppelten des Laufs ohne Effekte. **Widerlegungsbedingung:** Maske in Bändern ist nicht bitgleich zur heutigen Unschärfe. | offen (Karte #421; ADR-0060 Nachtrag 1 Punkt 2) |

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
| F-1537 | [K] | P3 | Sprint 15 | **Countdown: Hand über der Plakette in der Aufnahme mit Mauszeiger** (Sitzungs-Kritik sk2-a A-6 Teil 1, Hypothese): Steht der Zeiger beim Ablauf über der Plakette und nimmt Schnapp mit Zeiger auf (ADR-0043), hängt das aufgenommene Zeigerbild davon ab, dass das Programm darunter nach dem Verschwinden rechtzeitig seine Form setzt; vorher galt dort die Form von vorher, jetzt die Hand. **Prüfbefehl:** Drehbuch `--repeat --delay=2 --cursor --output=…` mit `bewege` auf die Plakettenmitte, Vergleich mit einer Aufnahme ohne Countdown bei gleicher Zeigerlage; sonst Echtprobe. **Widerlegungsbedingung:** Die Aufnahme zeigt den Zeiger des Programms darunter. | offen (Karte „Countdown: Zeigerform in der Aufnahme mit --cursor prüfen (F-1537)“) |
| F-1490 | [V] | P3 | Sprint 14 | **Verify Sprint-Abschluss 14: Testlücken der Nacharbeit F-1482 und Hangup-Sprung** (V-1, V-3): Sechs eigene Mutanten des Verify überleben (Nachprüfung in `insBild`, zu großes Einzelobjekt, Rückfall ohne Versatz beim Doppeln mehrerer, `sichtbarWie` nur am ersten Objekt, belegte Ecken in `weiterRuecken`; Muster in `tmp/s14/abschluss/verify/mut/v1.json`); Verhalten laut Proben richtig. Der Hangup-Sprung unter nohup (F-1487) steht nicht in `scripts/testsprung/erlaubt.txt` — nur Läufe unter nohup scheitern daran, die CI nicht. **Prüfbefehl:** `cd scripts/mutanten && go run . -gruppe doppelversatz` mit DV8–DV13 → alle rot. | backlog (Karte #474) |
| F-1484 | [V] | P3 | Sprint 14 | **Kombinationsproben der Sprint-Kritik nur in der Kopie des Kritikers** (Kritik A V-1): Mutation der Format-Beispiele, Zufallsbedienung und Rastervergleich Drehung × Naht × Rand × Effekte fanden nichts, laufen aber in keiner Testkette. **Prüfbefehl:** `go test ./internal/canvas ./internal/fileformat -run 'Zufall\|Kombi' -v` findet die übernommenen Tests. | backlog (Karte #474) |
| F-1475 | [K] | P3 | Sprint 14 | **Zeitversprechen unter 4 Kernen: bildgroße Vielecke, Textmarker und Lupen an der Budgetgrenze 23 bis 50 s** (Karte #441, ADR-0020 Nachtrag 15, Kritik #441 D-1): Ab 4 Kernen bleiben alle gemessenen Fälle unter 18 s; mit 2 Kernen Vielecke 27,6 s, Textmarker 23,5 s, Lupen 23 bis 27 s; mit `GOMAXPROCS=1` Vielecke 26,8/37,1 s, Textmarker 40,4 s, Lupen bis 49,5 s (vorher ebenso oder schlechter). Ursache: `fuellGewicht` misst einkernig rund 7 ns je Pixel, ein Dokument aus lauter ungespeicherten Füllungen braucht dort rund 35 s; ein höheres Gewicht rückte das Alltagsdokument an die Grenze (F-131). **Prüfbefehl:** `GOMAXPROCS=2 SCHNAPP_MESSUNG=1 go test ./internal/render -run TestDeckkraftMessung -v` — alle Fälle unter rund 21 s. **Widerlegungsbedingung:** Rechner mit weniger als 4 Kernen sind kein Ziel von Schnapp (dann akzeptiert). | offen (Karte #443) |
| F-196 | [D] | P3 | Sprint 6 | **Export unter Flatpak: Temporärdatei neben der gewählten Datei und angehängte Endung liegen außerhalb des Schreibrechts des Dokumenten-Portals** (Kritik Fable A-9; ADR-0025 Nachtrag 1). **Prüfbefehl:** Export im Flatpak-Bau. **Widerlegungsbedingung:** das Portal gewährt den Ordner. | teilweise behoben c6b0c1f: erlaubt der Ordner keine neue Datei (EACCES, EPERM, EROFS), schreibt der Export ein vorhandenes, reguläres Ziel direkt (vorher vollständig im Speicher gerendert); ADR-0025 Nachträge 3 und 4. Offen, nur im Flatpak-Bau prüfbar: unter dem Dokumenten-Portal keine Endung anhängen, current_name mit Endung je Filter; dazu prüfen, ob der Rückfall (ein Deskriptor mit `O_RDWR` und `O_NONBLOCK`, `Truncate(0)`, F-330, F-338) auf dem FUSE des Portals geht — vor einer Flathub-Einreichung (Karte #134) |
| F-375 | [D] | P3 | Sprint 10 | **Gio-Sign-off unter Pseudonym, Offenlegung weich** (Sitzungs-QA 22.11., Fable, Q-12): `Signed-off-by: Andiministrator <…noreply…>`; DCO-Projekte erwarten oft einen Klarnamen. „written with an AI assistant“ sagt nicht, dass die KI alles schrieb und niemand den Code Zeile für Zeile durchsah. **Prüfbefehl:** erste Review-Antwort in PR #204/#205 enthält die Klarstellung; Klarname nur auf Andis Entscheidung. | backlog (Karte #157; Andi 22.11.2026: Klarname im Sign-off ja, falls Gio danach fragt) |

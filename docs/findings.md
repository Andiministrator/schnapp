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
| F-1746 | [D] | P3 | Sprint 20 | **Objektebene über dem Ansichtsbild weicht bei halbdurchsichtigem Schatten um 3 statt 2 Stufen vom Bild ab** (Verify aec6ad6c V-4, älter als der Commit): Dokument ohne Naht mit Schatten {Winkel 250, Länge 60, Weich 30, A 200}: 2 Kanäle weichen um 3 ab, die Grenze in `TestObjektebeneUeberAnsichtWieBild` und ADR-0023 Nachtrag 20 Punkt 3 ist 2; gleich bei 1 und 8 Bändern. Vermutung: Mischen in zwei Schritten. Vorlage `tmp/s20/569-verify/verify569_w_test.go` (`v569Dokument`). **Prüfbefehl:** `objektebene(d, 1)` über `d.Ansichtsbild()` gegen `Bild` für dieses Dokument → höchstens 2 je Kanal. **Widerlegungsbedingung:** Die Grenze 2 gilt nur für das Dokument des bestehenden Tests; dann die Grenze für Schatten im ADR nennen. | offen (Karte im Sprint 20) |

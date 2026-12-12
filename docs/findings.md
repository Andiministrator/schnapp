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
| F-1798 | [V] | P3 | Sprint 21 | **{n} mit Herkunft: Lücken-Schutz ungetestet** (Bericht des Umsetzungs-Agenten zu Karte #566): Nimmt `ablegen` in `internal/library/bibliothek.go` für `mu.ErsteFreieNummer` die leere Herkunft statt `h`, merkt es kein Test, weil das exklusive Anlegen trotzdem hochzählt; ein Muster wie `{app}-{n}` füllte dann Lücken (Kritik 11.12. K-7). **Prüfbefehl:** Test in `internal/library`: Ablage mit Muster `{app}-{n}`, Herkunft `Programm: "x"`, vorhanden `x-1.png` und `x-3.png` → neue Aufnahme heißt `x-4.png`; Mutant „ErsteFreieNummer mit Herkunft{}“ wird rot. **Widerlegungsbedingung:** —. | behoben (Karte #587): `TestAblegenNummerNachHerkunftOhneLuecke` in `internal/library/muster_herkunft_test.go`, Mutant HK18 in `scripts/mutanten/dateiname-herkunft.json` rot (12.12.2026) |

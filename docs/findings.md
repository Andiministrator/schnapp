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
| F-1818 | [K] | P1 | Sprint 22 | **Workflow test auf main rot seit 9fc0ce28: Data Race in `internal/portal`** (bemerkt 13.12. beim Abfragen der CI zu 7e2adcd7): `verbindeMitFrist` liest die Naht `verbindePapierkorb` in einer Goroutine, die den Ruf nach Ablauf der Frist überlebt; `TestPapierkorbVerbindungMitFrist` und `TestPapierkorbFristNieAlsKeinPortal` setzen die Naht im Cleanup zurück, während sie noch läuft. `go test -race ./internal/portal` scheitert sporadisch (lokal 1 von 5). Die CI zu 9fc0ce28, 4ccd6a6e, ba89d453 und 7e2adcd7 war rot, ohne dass es auffiel. | behoben (Karte folgt im selben Zug): Naht vor dem Start der Goroutine gelesen; `go test -race -count=20 ./internal/portal` grün |

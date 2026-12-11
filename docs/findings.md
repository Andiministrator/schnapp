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
| F-1740 | [V] | P3 | Sprint 20 | **Rücknahme am Serverende nur für das Ende der Eingabe getestet** (Verify 4502bb5b V-7, Mutanten V5/V6 des Verify überleben): Frist der Rücknahme, Ende durch Schreibfehler oder Signal und der Weg mit Helfer (`zurueck != nil`) ohne Test; die Attrappe `schliesse` prüft den Context nicht. **Prüfbefehl:** Mutant „`helferEndeFrist+kopieAufbau)` → `helferEndeFrist)`“ und „`an.ruecknahmeAmEnde()` nur bei `err == nil`“ werden rot. **Widerlegungsbedingung:** —. | offen (Karte im Sprint 20) |
| F-1739 | [K] | P3 | Sprint 20 | **Liste der Übernahmen zeigt nach Wiedervergabe einer Nummer auf ein fremdes Bild** (Verify 4502bb5b V-1, Rest aus K-4): Löscht der Nutzer die höchste `{n}`, bekommt die nächste Aufnahme dieselbe Nummer; `Importiert` prüft nur, ob unter dem Pfad eine Datei liegt. **Prüfbefehl:** Test: Übernahme als `2.png` merken, `2.png` löschen, neue Aufnahme ablegen → `Importiert` liefert nichts. **Widerlegungsbedingung:** Stand (Größe, Zeit) der abgelegten Datei ist beim Merken nicht verlässlich bekannt; dann die Summe der Datei. | offen (Karte im Sprint 20) |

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
| F-1807 | [K] | P3 | Sprint 21 | **Portal-Zeitgrenze lief auf der Wanduhr** (Verify S21 V-1, Sonnet): Beim Aufräumen zählte das Lesen der Kandidaten mit; nach 5 s Lesen gingen die übrigen als „Portal versagt“ zurück, obwohl das Portal gesund war. | behoben (Karte #588, 2055309b): `portalVerbraucht` zählt nur die Dauer um `ueberPortal`; `TestPortalZeitgrenzeJeLauf`, Mutant PP-S21-7; ADR-0016 Nachtrag 19 Punkte 7 und 11 |
| F-1808 | [K] | P3 | Sprint 21 | **Aufbau der Bus-Verbindung ohne Frist** (V-2): `dbus.ConnectSessionBus` kennt keinen Kontext; ein Bus, der beim Aufbau nicht antwortet, hielt den Ruf und die Sperre der Bibliothek unbegrenzt, gegen die Aussage „höchstens etwa 15 s“. | behoben (Karte #588, 2055309b): `verbindeMitFrist` (verspätete Verbindung wird geschlossen); `TestPapierkorbVerbindungMitFrist`, Mutant PP-S21-10; Nachtrag 19 Punkt 11 |
| F-1809 | [V] | P3 | Sprint 21 | **Test- und Mutantenlücken der Nacharbeit** (V-3): `portalNeu` in `Aufraeumen` und der Wert von `portalZeit` ungeprüft; PP-S21-2 prüfte etwas anderes als sein Name; HK19 falsch benannt. | behoben (Karte #588, 2055309b): `TestAufraeumenBeginntNeuenPortalLauf`, Wertprüfung in `TestPortalZeitgrenzeJeLauf`, Mutanten PP-S21-2 neu gefasst, PP-S21-8, PP-S21-9, HK19 umbenannt |
| F-1810 | [K] | P3 | Sprint 21 | **Führender Bindestrich im eigenen Muster wurde still entfernt** (V-4): `-{n}` war gültig und ergab nach der Nacharbeit `5.png`, vorhandene `-3.png` zählten nicht mehr; die Doku nannte den Bindestrich nicht unter „Not allowed“. | behoben (Karte #588, 2055309b): `LeseMuster` lehnt ihn ab wie einen Punkt, `docs/settings.md`; `TestMusterUngueltig`, Mutant AM-S21-2; Nachtrag 19 Punkt 11 |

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
| F-1811 | [V] | P3 | Sprint 21 | **Test für F-1807 unterschied Portalzeit nicht von Wanduhr** (Verify 2 S21 W-1, Fable): Die Testuhr rückte nur im Ruf vor; eine Grenze nach Wanduhr blieb grün. | behoben (Karte #588, 48a8ea4e): Uhr läuft im Test auch zwischen den Rufen, Mutant PP-S21-12; ADR-0016 Nachtrag 19 Punkt 12 |
| F-1812 | [V] | P3 | Sprint 21 | **Schließen der verspäteten Verbindung und Zweig `context.Canceled` ungeprüft** (W-2): Die Test-Naht lieferte nie eine Verbindung. | behoben (Karte #588, 48a8ea4e): Bus-Test mit echter verspäteter Verbindung und Zeitprüfung, Mutanten PP-S21-10 (angepasst), PP-S21-11; Canceled-Zweig entfällt |
| F-1813 | [K] | P3 | Sprint 21 | **Hängender Bus ließ je Lauf zwei Goroutinen und einen Socket zurück** (W-3): `ConnectSessionBus` lief ohne Kontext weiter, obwohl godbus `WithContext` kennt. | behoben (Karte #588, 48a8ea4e): `dbus.WithContext(ctx)` beim Aufbau; Aussage zu F-1808 und Nachtrag 19 Punkt 11 berichtigt; ohne Mutant (begründet in Punkt 12) |
| F-1814 | [D] | P3 | Sprint 21 | **„Sperre höchstens etwa 15 s“ galt nur für die Portalzeit** (W-4): Seit F-1807 zählt das Lesen der Kandidaten nicht mit, die Texte sprachen von der ganzen Sperre. | behoben (Karte #588, 48a8ea4e): Wortlaut in ADR Punkt 7, `aufraeumen.go`, `bibliothek.go` und Testkommentar |
| F-1807 | [K] | P3 | Sprint 21 | **Portal-Zeitgrenze lief auf der Wanduhr** (Verify S21 V-1, Sonnet): Beim Aufräumen zählte das Lesen der Kandidaten mit; nach 5 s Lesen gingen die übrigen als „Portal versagt“ zurück, obwohl das Portal gesund war. | behoben (Karte #588, 2055309b): `portalVerbraucht` zählt nur die Dauer um `ueberPortal`; `TestPortalZeitgrenzeJeLauf`, Mutant PP-S21-7; ADR-0016 Nachtrag 19 Punkte 7 und 11 |
| F-1808 | [K] | P3 | Sprint 21 | **Aufbau der Bus-Verbindung ohne Frist** (V-2): `dbus.ConnectSessionBus` kennt keinen Kontext; ein Bus, der beim Aufbau nicht antwortet, hielt den Ruf und die Sperre der Bibliothek unbegrenzt, gegen die Aussage „höchstens etwa 15 s“. | behoben (Karte #588, 2055309b): `verbindeMitFrist` (verspätete Verbindung wird geschlossen; die Aussage „kennt keinen Kontext“ galt nur für Adresssuche und Verbinden, `WithContext` kam mit F-1813 dazu); `TestPapierkorbVerbindungMitFrist`, Mutant PP-S21-10; Nachtrag 19 Punkt 11 |
| F-1809 | [V] | P3 | Sprint 21 | **Test- und Mutantenlücken der Nacharbeit** (V-3): `portalNeu` in `Aufraeumen` und der Wert von `portalZeit` ungeprüft; PP-S21-2 prüfte etwas anderes als sein Name; HK19 falsch benannt. | behoben (Karte #588, 2055309b): `TestAufraeumenBeginntNeuenPortalLauf`, Wertprüfung in `TestPortalZeitgrenzeJeLauf`, Mutanten PP-S21-2 neu gefasst, PP-S21-8, PP-S21-9, HK19 umbenannt |
| F-1810 | [K] | P3 | Sprint 21 | **Führender Bindestrich im eigenen Muster wurde still entfernt** (V-4): `-{n}` war gültig und ergab nach der Nacharbeit `5.png`, vorhandene `-3.png` zählten nicht mehr; die Doku nannte den Bindestrich nicht unter „Not allowed“. | behoben (Karte #588, 2055309b): `LeseMuster` lehnt ihn ab wie einen Punkt, `docs/settings.md`; `TestMusterUngueltig`, Mutant AM-S21-2; Nachtrag 19 Punkt 11 |

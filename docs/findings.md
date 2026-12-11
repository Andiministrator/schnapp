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
| F-1744 | [D] | P3 | Sprint 20 | **Objektebene: Schatten über Bandgrenzen** (Nebenbefund Verify 85a9d74f, älter als der Commit): `render.objektebene(d, 4)` und `objektebene(d, 1)` unterscheiden sich bei einem Objekt mit Schatten um rund 2000 bis 3000 Bytes; jedes Band rechnet den Schatten nur aus dem Teil des Objekts in seinem Band. Sichtbar nur, wenn der Editor die Objektebene nimmt (viele Nähte, ADR-0023 Nachtrag 20). **Prüfbefehl:** Test: Pfeil mit Schatten, `objektebene(d, 4)` gegen `objektebene(d, 1)` → gleiche Pixel (Toleranz 2 Stufen). **Widerlegungsbedingung:** Die Bänder sind für den Schatten bewusst unabhängig (Laufzeit); dann als Grenze in Nachtrag 20 nennen. | behoben 11.12.2026 (Karte #569: Zeichner kennt die ganze Ansicht `zeichner.voll`, Umriss mit Schatten in der ganzen Ansicht, Objekt und Schatten im Fenster Band ± ⌈1,5·Weich⌉+1, gerastert nur im Fenster, eingemischt nur das Band; ADR-0023 Nachtrag 20 Zusatz 11.12.; Test `TestObjektebeneSchattenUeberBaender`, vorher bis 239 Stufen, jetzt ≤ 2; Mutanten SH70–SH74 rot; Verify aec6ad6c (Fable) bestanden, Nacharbeit V-1/V-3, V-4 als F-1746) |

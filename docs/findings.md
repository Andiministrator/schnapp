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
| F-1744 | [D] | P3 | Sprint 20 | **Objektebene: Schatten über Bandgrenzen** (Nebenbefund Verify 85a9d74f, älter als der Commit): `render.objektebene(d, 4)` und `objektebene(d, 1)` unterscheiden sich bei einem Objekt mit Schatten um rund 2000 bis 3000 Bytes; jedes Band rechnet den Schatten nur aus dem Teil des Objekts in seinem Band. Sichtbar nur, wenn der Editor die Objektebene nimmt (viele Nähte, ADR-0023 Nachtrag 20). **Prüfbefehl:** Test: Pfeil mit Schatten, `objektebene(d, 4)` gegen `objektebene(d, 1)` → gleiche Pixel (Toleranz 2 Stufen). **Widerlegungsbedingung:** Die Bänder sind für den Schatten bewusst unabhängig (Laufzeit); dann als Grenze in Nachtrag 20 nennen. | behoben 11.12.2026 (Karte #569: Zeichner kennt die ganze Ansicht `zeichner.voll`, Umriss mit Schatten in der ganzen Ansicht, Objekt und Schatten im Fenster Band ± 2·Reichweite der Unschärfe, eingemischt nur das Band; ADR-0023 Nachtrag 20 Zusatz 11.12.; Test `TestObjektebeneSchattenUeberBaender`, vorher bis 239 Stufen, jetzt ≤ 2; Mutanten SH70–SH73 rot) |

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
| F-1750 | [B] | P2 | Sprint 20 | **Flatpak: `[library] folder` führt aus der Sandbox, Aufnahmen landen im flüchtigen Heim (nicht gemessen)** (Kritik Abschluss S20 A-4): Der Manifest-Entwurf gibt nur `xdg-pictures/schnapp:create` frei; die Tafel nimmt `~/Dokumente/shots` an, `MkdirAll` gelingt im Sandbox-Heim, die Aufnahmen verschwinden mit der Sandbox. Trifft erst den Flathub-Sprint. **Prüfbefehl:** im Flatpak-Bau `folder = ~/x`, aufnehmen, Sandbox beenden: Datei im echten Heim, oder die Tafel lehnt den Ordner ab. **Widerlegungsbedingung:** Flatpak zeigt nicht freigegebene Heimpfade gar nicht (dann scheitert `MkdirAll`); es bleibt F-1748. | offen (Karte im Sprint 20) |

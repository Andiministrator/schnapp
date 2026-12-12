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
| F-1797 | [B] | P2 | Sprint 21 | **Flatpak: Wegwerfen geht nicht (EXDEV zwischen Einhängungen), Papierkorb-Portal fehlt** (aus F-1786): Im Flatpak meldet „In den Papierkorb“ immer „another file system“. **Prüfbefehl:** im Flatpak-Bau eine Aufnahme wegwerfen, sie liegt im Papierkorb des Desktops (Portal `org.freedesktop.portal.Trash`). | behoben (Karte #514, e9368a14: ADR-0016 Nachtrag 17, `library.PortalPapierkorb`, `portal.InDenPapierkorb`, Mutanten PP1 bis PP7; Echtprobe 12.12. aus dem Flatpak-Bau: Ergebnis 1, Datei im Papierkorb, Nachtrag 17 Punkt 6; das Portal verlangt `~/.local/share/Trash` mit 0700) |

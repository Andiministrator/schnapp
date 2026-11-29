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
| F-1150 | [V] | P3 | Sprint 14 | **Schlagworte mehrerer: Testlücken und Unschärfen nach dem Verify 59d3e4c** (V-1, V-3, V-5): überleben VX1/VX20 (`errprefix` in `AendereSchlagworte`/`SetzeSchlagworte`, library ohne eigenen Test), VX2 (`ErrIndex`-Zweig), VX3 (Abgleich), VX4 (Meldung „selection changed“), VX6 (Zählung im Teilfehler); V-3 Klick ins offene Feld leert die Markierung und macht die Eingabe wertlos (Entscheidung: Markierung behalten oder Feld mit Meldung schließen); V-5.1 „saved for 1 of 2“ zählt Unveränderte; V-5.2 „open capture was left out“ hängt am Stand beim Öffnen. **Prüfbefehl:** je ein Test/Mutant rot. **Widerlegungsbedingung:** Entscheidung im ADR-0036 Zusatz #373. | offen (Karte #373) |
| F-1142 | [V] | P2 | Sprint 14 | **Schlagworte für viele: keine Rückfrage, kein Fortschritt, kein Abbruch** (Prüfung 29.11. K-3, Fable): Strg+A, F2, „-wort“, Enter schreibt jede Arbeitsdatei neu (nicht rückholbar); gemessen 0,12 s je Aufnahme bei 1920×1080, 0,55 s bei 4K; währenddessen ist die Ansicht gesperrt. **Prüfbefehl:** Test mit `mitSchwelle`: F2 und Enter ab 20 schreiben erst nach Bestätigung; eine Arbeit über N meldet Zwischenstand oder bricht bei Esc ab. **Widerlegungsbedingung:** Entscheidung „bewusst ohne Rückfrage“ im ADR mit Messwert. | offen (Karte #373) |
| F-1147 | [V] | P3 | Sprint 14 | **Reste der Prüfung 29.11. (Schlagworte mehrerer, Rückfrage)**: K-5 Feld rollt weg und Enter wirkt weiter (`bibliothek.go` Rad bei offenem Feld); K-6.5 Zahl im Kontextmenü zählt die offene mit (`kontext_vorschau.go`); K-6.7 Menü Bearbeiten → „Edit keywords“ bei offenem Feld leert die Eingabe (`menue.go`); K-7 Mutanten QK2–QK6 überleben (Eintrag immer an, `UmDatei`-Zweig, `Vergiss`, `b.ziel`, „N of M“ bei allen gescheitert); V-4 haltende Rückfrage verdrängt `haltFenster`/`haltHinweis`, die nach Ablauf nicht zurückkommen. **Prüfbefehl:** je Punkt ein Test bzw. Mutant rot. **Widerlegungsbedingung:** Entscheidung je Punkt im ADR-0036 Zusatz #373. | offen (Karte #373) |
| F-1034 | [V] | P3 | Sprint 14 | **Menü „Werkzeuge“ deckt im kleinsten Fenster Menü- und Fußzeile ab** (Kritik #329 K-6): Mit sechzehn Einträgen (seit #330; fünfzehn seit #332) ist die Liste 332 px hoch und ragt 12 px unter das 320 hohe Fenster: Auswählen y 16 … Stauchen y 316, davon 14 px sichtbar (Sitzungs-QA 29.11. Q-1); Menülisten rollen nicht. **Prüfbefehl:** `scripts/probe.sh --drehbuch scripts/drehbuecher/rueckfall-menue-klein.txt --bild scripts/drehbuecher/testbild-1200x800.png --breite 480 --hoehe 320`, Foto 01: Liste über der Menüzeile. **Widerlegungsbedingung:** Werkzeug-Gruppen (#223) kürzen die Liste nicht. | offen (Karte #223) |
| F-196 | [D] | P3 | Sprint 6 | **Export unter Flatpak: Temporärdatei neben der gewählten Datei und angehängte Endung liegen außerhalb des Schreibrechts des Dokumenten-Portals** (Kritik Fable A-9; ADR-0025 Nachtrag 1). **Prüfbefehl:** Export im Flatpak-Bau. **Widerlegungsbedingung:** das Portal gewährt den Ordner. | teilweise behoben c6b0c1f: erlaubt der Ordner keine neue Datei (EACCES, EPERM, EROFS), schreibt der Export ein vorhandenes, reguläres Ziel direkt (vorher vollständig im Speicher gerendert); ADR-0025 Nachträge 3 und 4. Offen, nur im Flatpak-Bau prüfbar: unter dem Dokumenten-Portal keine Endung anhängen, current_name mit Endung je Filter; dazu prüfen, ob der Rückfall (ein Deskriptor mit `O_RDWR` und `O_NONBLOCK`, `Truncate(0)`, F-330, F-338) auf dem FUSE des Portals geht — vor einer Flathub-Einreichung (Karte #134) |
| F-375 | [D] | P3 | Sprint 10 | **Gio-Sign-off unter Pseudonym, Offenlegung weich** (Sitzungs-QA 22.11., Fable, Q-12): `Signed-off-by: Andiministrator <…noreply…>`; DCO-Projekte erwarten oft einen Klarnamen. „written with an AI assistant“ sagt nicht, dass die KI alles schrieb und niemand den Code Zeile für Zeile durchsah. **Prüfbefehl:** erste Review-Antwort in PR #204/#205 enthält die Klarstellung; Klarname nur auf Andis Entscheidung. | backlog (Karte #157; Andi 22.11.2026: Klarname im Sign-off ja, falls Gio danach fragt) |

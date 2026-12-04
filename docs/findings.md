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
| F-1466 | [K] | P2 | Sprint 14 | **Kopieren und Maus-Setter übernehmen die Vieleck-Form im Aufbau nicht** (Kritik Fable #437 K-1, `internal/ui/editor.go` ~1205 ruft nur `RahmenUebernehmen`): Strg+C ohne Auswahl, Strg+Umschalt+C und Setter per Menü (Rand, Skala, Leinwand, Bildeffekte, Ganzes Bild, Einfügen) lassen die sichtbare Form weg, das nächste Strg+Z nimmt eine Ecke. **Prüfbefehl:** Test: Aufbau mit 3 Ecken, Strg+C → Kopie enthält das Vieleck. | offen (Karte #437) |
| F-1467 | [K] | P3 | Sprint 14 | **Wiederholen im Aufbau plus Enter legt ein Vieleck ganz im Verborgenen an** (Kritik Fable #437 K-2). **Prüfbefehl:** Test: Ergebnis erfüllt `ObjektSichtbar` oder wird abgelehnt. | offen (Karte #437) |
| F-1468 | [K] | P3 | Sprint 14 | **Grenzen/Reichweite des gepunkteten Vielecks an abgeschrägten Ecken zu klein** (Kritik Fable #437 K-3): 6976 gezeichnete Pixel außerhalb in 400 Zufallsläufen. **Prüfbefehl:** Zufallstest aus `tmp/kritik-437` übernehmen. | offen (Karte #437) |
| F-1469 | [K] | P3 | Sprint 14 | **annotate `polygon` mit `color: none` ohne `fill` legt ein unsichtbares Objekt an und meldet Erfolg** (Kritik Fable #437 K-4). **Prüfbefehl:** Fehler statt Erfolg. | offen (Karte #437) |
| F-1470 | [K] | P3 | Sprint 14 | **„Drei verschiedene Ecken“ zählt nur Nachbarn; A,B,A,B wird gelesen; §8.13 und agents.md stimmen dann nicht** (Kritik Fable #437 K-5). **Prüfbefehl:** Leser lehnt A,B,A,B ab oder Text angepasst. | offen (Karte #437) |
| F-1471 | [K] | P3 | Sprint 14 | **Editor zerlegt jedes Vieleck in jedem Bild neu** (Kritik Fable #437 K-6): 50 × 1024 Ecken 38 ms je Bild, als Freihand 0,5 ms (Merker wie `freihandmerker`). **Prüfbefehl:** Messung unter 5 ms je Bild. | offen (Karte #437) |
| F-1472 | [V] | P3 | Sprint 14 | **12 von 17 Handmutanten überleben am Vieleck** (Kritik Fable #437 V-1: Rücktaste, Gummilinie, Zählen im Trockenlauf, Suche, `ebenenRahmen` an der Naht, `Voll`, tools.ini `[polygon]`). **Prüfbefehl:** Handmutanten aus `tmp/s14/bericht-kritik-437.md` als VE-Mutanten ROT. | offen (Karte #437) |
| F-1473 | [K] | P2 | Sprint 14 | **Deckkraft-Ebene sprengt an der Budgetgrenze die Renderzeit** (Kritik Fable #437 N-1, nicht aus #437): 138 bildgroße Kästen mit Deckkraft 50 % 69 s, 208 deckende 16 s; Zeitversprechen rund 21 s (ADR-0020). **Prüfbefehl:** Messung aus `tmp/kritik-437` unter 21 s oder Budget zählt die Zwischenbilder der Gruppendeckkraft. | offen (Karte #441) |
| F-1449 | [K] | P3 | Sprint 14 | **Aufwandsgrenze der Form-Schwärzung zählt das Sortieren ungünstiger Kreuzungsfolgen nicht** (Bau-Agent Nacharbeit F-1417). **Prüfbefehl:** Messung mit Zickzack, dessen Kreuzungen je Zeile umgekehrt sortiert anfallen; bleibt unter 1 s je Datei. | offen (Karte #440) |
| F-196 | [D] | P3 | Sprint 6 | **Export unter Flatpak: Temporärdatei neben der gewählten Datei und angehängte Endung liegen außerhalb des Schreibrechts des Dokumenten-Portals** (Kritik Fable A-9; ADR-0025 Nachtrag 1). **Prüfbefehl:** Export im Flatpak-Bau. **Widerlegungsbedingung:** das Portal gewährt den Ordner. | teilweise behoben c6b0c1f: erlaubt der Ordner keine neue Datei (EACCES, EPERM, EROFS), schreibt der Export ein vorhandenes, reguläres Ziel direkt (vorher vollständig im Speicher gerendert); ADR-0025 Nachträge 3 und 4. Offen, nur im Flatpak-Bau prüfbar: unter dem Dokumenten-Portal keine Endung anhängen, current_name mit Endung je Filter; dazu prüfen, ob der Rückfall (ein Deskriptor mit `O_RDWR` und `O_NONBLOCK`, `Truncate(0)`, F-330, F-338) auf dem FUSE des Portals geht — vor einer Flathub-Einreichung (Karte #134) |
| F-375 | [D] | P3 | Sprint 10 | **Gio-Sign-off unter Pseudonym, Offenlegung weich** (Sitzungs-QA 22.11., Fable, Q-12): `Signed-off-by: Andiministrator <…noreply…>`; DCO-Projekte erwarten oft einen Klarnamen. „written with an AI assistant“ sagt nicht, dass die KI alles schrieb und niemand den Code Zeile für Zeile durchsah. **Prüfbefehl:** erste Review-Antwort in PR #204/#205 enthält die Klarstellung; Klarname nur auf Andis Entscheidung. | backlog (Karte #157; Andi 22.11.2026: Klarname im Sign-off ja, falls Gio danach fragt) |
| F-1380 | [K] | P3 | Sprint 14 | **Drehzeiger selbst gezeichnet, folgt dem Bildtakt statt dem Compositor** (Befundvorschlag Bau-Agent #324 Teil b): Gio kennt keinen Drehzeiger, der Editor blendet den Systemzeiger aus und zeichnet `icons.DrehenRechts`. **Prüfbefehl:** Echtlauf in Plasma, Zeiger über dem Drehgriff schnell bewegen. **Widerlegungsbedingung:** kein sichtbares Nachziehen; sonst Zeigername über den Gio-Patch. | offen (Karte #436 „F-1380: Echtprobe Drehzeiger“, gesammelt mit den Echtproben am Sprintende) |
| F-1405 | [D] | P3 | Sprint 14 | **Echtlauf Zwischenablage für den Bereich offen** (Befundvorschlag Bau-Agent #325 Teil a): ob Klipper/die echte Sitzung das PNG einer Ellipse mit Durchsichtigkeit annimmt, ist im virtuellen KWin nicht prüfbar. **Prüfbefehl:** Echtprobe (gesammelt mit 🏁 #309). **Widerlegungsbedingung:** Einfügen in ein fremdes Programm zeigt die Ellipse durchsichtig. | offen (Karte #436, Echtproben am Sprintende) |
| F-1423 | [V] | P3 | Sprint 14 | **Langer Druck der Werkzeuggruppen im echten Compositor und per Touch ungeprüft** (Befundvorschlag Bau #223; trägt auch die Annahme hinter dem gleichwertigen Mutanten WL13). **Prüfbefehl:** Echtprobe gesammelt mit den Echtproben am Sprintende. **Widerlegungsbedingung:** Echtprobe bestanden. | offen (Karte #436, Echtproben am Sprintende) |

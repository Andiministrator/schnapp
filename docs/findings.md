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
| F-1475 | [K] | P3 | Sprint 14 | **Zeitversprechen auf einem Kern: bildgroße Vielecke und Textmarker an der Budgetgrenze 27 bis 40 s** (Karte #441, ADR-0020 Nachtrag 15): Mit 4 und mehr Kernen bleiben alle gemessenen Fälle unter 18 s; mit `GOMAXPROCS=1` brauchen 347 Zickzack-Vielecke 26,8 s, 198 mit Deckkraft 50 % 37,1 s, 207 bildgroße Textmarker 40,4 s (vor F-1473 ebenso). Ursache: `fuellGewicht` misst einkernig rund 7 ns je Pixel, ein Dokument aus lauter ungespeicherten Füllungen braucht dort rund 35 s; ein höheres Gewicht rückte das Alltagsdokument an die Grenze (F-131). **Prüfbefehl:** `GOMAXPROCS=1 SCHNAPP_MESSUNG=1 go test ./internal/render -run TestDeckkraftMessung -v` — alle Fälle unter rund 21 s. **Widerlegungsbedingung:** Ein Einkern-Rechner ist kein Ziel von Schnapp (dann akzeptiert). | offen (Karte #443) |
| F-1474 | [V] | P3 | Sprint 14 | **Echtlauf Vieleck: Doppelklick und Gummilinie am echten Zeigegerät ungeprüft** (Kritik Fable Orchestrator B-5, Bau #437 Vorschlag 2; ADR-0065 Nachtrag 1 Punkt 14). **Prüfbefehl:** in Plasma mit echter Maus ein Vieleck per Doppelklick schließen, Gummilinie bei schneller Bewegung ansehen. **Widerlegungsbedingung:** Echtprobe bestanden. | offen (Karte #436, Echtproben am Sprintende) |
| F-1473 | [K] | P2 | Sprint 14 | **Deckkraft-Ebene sprengt an der Budgetgrenze die Renderzeit** (Kritik Fable #437 N-1, nicht aus #437): 138 bildgroße Kästen mit Deckkraft 50 % 69 s, 208 deckende 16 s; Zeitversprechen rund 21 s (ADR-0020). **Prüfbefehl:** Messung aus `tmp/kritik-437` unter 21 s oder Budget zählt die Zwischenbilder der Gruppendeckkraft. | offen (Karte #441) |
| F-1449 | [K] | P3 | Sprint 14 | **Aufwandsgrenze der Form-Schwärzung zählt das Sortieren ungünstiger Kreuzungsfolgen nicht** (Bau-Agent Nacharbeit F-1417). **Prüfbefehl:** Messung mit Zickzack, dessen Kreuzungen je Zeile umgekehrt sortiert anfallen; bleibt unter 1 s je Datei. | offen (Karte #440) |
| F-196 | [D] | P3 | Sprint 6 | **Export unter Flatpak: Temporärdatei neben der gewählten Datei und angehängte Endung liegen außerhalb des Schreibrechts des Dokumenten-Portals** (Kritik Fable A-9; ADR-0025 Nachtrag 1). **Prüfbefehl:** Export im Flatpak-Bau. **Widerlegungsbedingung:** das Portal gewährt den Ordner. | teilweise behoben c6b0c1f: erlaubt der Ordner keine neue Datei (EACCES, EPERM, EROFS), schreibt der Export ein vorhandenes, reguläres Ziel direkt (vorher vollständig im Speicher gerendert); ADR-0025 Nachträge 3 und 4. Offen, nur im Flatpak-Bau prüfbar: unter dem Dokumenten-Portal keine Endung anhängen, current_name mit Endung je Filter; dazu prüfen, ob der Rückfall (ein Deskriptor mit `O_RDWR` und `O_NONBLOCK`, `Truncate(0)`, F-330, F-338) auf dem FUSE des Portals geht — vor einer Flathub-Einreichung (Karte #134) |
| F-375 | [D] | P3 | Sprint 10 | **Gio-Sign-off unter Pseudonym, Offenlegung weich** (Sitzungs-QA 22.11., Fable, Q-12): `Signed-off-by: Andiministrator <…noreply…>`; DCO-Projekte erwarten oft einen Klarnamen. „written with an AI assistant“ sagt nicht, dass die KI alles schrieb und niemand den Code Zeile für Zeile durchsah. **Prüfbefehl:** erste Review-Antwort in PR #204/#205 enthält die Klarstellung; Klarname nur auf Andis Entscheidung. | backlog (Karte #157; Andi 22.11.2026: Klarname im Sign-off ja, falls Gio danach fragt) |
| F-1380 | [K] | P3 | Sprint 14 | **Drehzeiger selbst gezeichnet, folgt dem Bildtakt statt dem Compositor** (Befundvorschlag Bau-Agent #324 Teil b): Gio kennt keinen Drehzeiger, der Editor blendet den Systemzeiger aus und zeichnet `icons.DrehenRechts`. **Prüfbefehl:** Echtlauf in Plasma, Zeiger über dem Drehgriff schnell bewegen. **Widerlegungsbedingung:** kein sichtbares Nachziehen; sonst Zeigername über den Gio-Patch. | offen (Karte #436 „F-1380: Echtprobe Drehzeiger“, gesammelt mit den Echtproben am Sprintende) |
| F-1405 | [D] | P3 | Sprint 14 | **Echtlauf Zwischenablage für den Bereich offen** (Befundvorschlag Bau-Agent #325 Teil a): ob Klipper/die echte Sitzung das PNG einer Ellipse mit Durchsichtigkeit annimmt, ist im virtuellen KWin nicht prüfbar. **Prüfbefehl:** Echtprobe (gesammelt mit 🏁 #309). **Widerlegungsbedingung:** Einfügen in ein fremdes Programm zeigt die Ellipse durchsichtig. | offen (Karte #436, Echtproben am Sprintende) |
| F-1423 | [V] | P3 | Sprint 14 | **Langer Druck der Werkzeuggruppen im echten Compositor und per Touch ungeprüft** (Befundvorschlag Bau #223; trägt auch die Annahme hinter dem gleichwertigen Mutanten WL13). **Prüfbefehl:** Echtprobe gesammelt mit den Echtproben am Sprintende. **Widerlegungsbedingung:** Echtprobe bestanden. | offen (Karte #436, Echtproben am Sprintende) |

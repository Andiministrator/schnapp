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
| F-196 | [D] | P3 | Sprint 6 | **Export unter Flatpak: Temporärdatei neben der gewählten Datei und angehängte Endung liegen außerhalb des Schreibrechts des Dokumenten-Portals** (Kritik Fable A-9; ADR-0025 Nachtrag 1). **Prüfbefehl:** Export im Flatpak-Bau. **Widerlegungsbedingung:** das Portal gewährt den Ordner. | teilweise behoben c6b0c1f: erlaubt der Ordner keine neue Datei (EACCES, EPERM, EROFS), schreibt der Export ein vorhandenes, reguläres Ziel direkt (vorher vollständig im Speicher gerendert); ADR-0025 Nachträge 3 und 4. Offen, nur im Flatpak-Bau prüfbar: unter dem Dokumenten-Portal keine Endung anhängen, current_name mit Endung je Filter; dazu prüfen, ob der Rückfall (ein Deskriptor mit `O_RDWR` und `O_NONBLOCK`, `Truncate(0)`, F-330, F-338) auf dem FUSE des Portals geht — vor einer Flathub-Einreichung (Karte #134) |
| F-375 | [D] | P3 | Sprint 10 | **Gio-Sign-off unter Pseudonym, Offenlegung weich** (Sitzungs-QA 22.11., Fable, Q-12): `Signed-off-by: Andiministrator <…noreply…>`; DCO-Projekte erwarten oft einen Klarnamen. „written with an AI assistant“ sagt nicht, dass die KI alles schrieb und niemand den Code Zeile für Zeile durchsah. **Prüfbefehl:** erste Review-Antwort in PR #204/#205 enthält die Klarstellung; Klarname nur auf Andis Entscheidung. | backlog (Karte #157; Andi 22.11.2026: Klarname im Sign-off ja, falls Gio danach fragt) |
| F-1380 | [K] | P3 | Sprint 14 | **Drehzeiger selbst gezeichnet, folgt dem Bildtakt statt dem Compositor** (Befundvorschlag Bau-Agent #324 Teil b): Gio kennt keinen Drehzeiger, der Editor blendet den Systemzeiger aus und zeichnet `icons.DrehenRechts`. **Prüfbefehl:** Echtlauf in Plasma, Zeiger über dem Drehgriff schnell bewegen. **Widerlegungsbedingung:** kein sichtbares Nachziehen; sonst Zeigername über den Gio-Patch. | offen (Folgekarte „Griffquadrate gedreht zeichnen“, Echtprobe mit #309) |
| F-1395 | [K] | P3 | Sprint 14 | **Leisten-Setter halten die Regel MinSichtbar nicht** (Verify #324 Teil b V-3, vorbestehend): `SetzeSchriftgrad` (auch Schrift, feste Breite) kann einen Text am Bildrand ganz unsichtbar machen, gedreht wie ungedreht (Grad 40 → 8: Hülle x 621..684 im 400er-Bild). **Prüfbefehl:** `sichtbarIn` vor und nach `SetzeSchriftgrad(8)` gleich (true, true) oder Ablehnung mit Meldung. **Widerlegungsbedingung:** F-160 gilt bewusst nur für Zeigerwege. | offen (Karte „Leisten-Setter halten MinSichtbar“) |
| F-1396 | [V] | P3 | Sprint 14 | **Griffquadrate am gedrehten Objekt stehen achsparallel** (ADR-0062 Nachtrag 4 Punkt 11, Befundvorschlag Teil c). **Prüfbefehl:** Sichtprobe `drehen-324` Foto 02: Griffquadrate mitgedreht. **Widerlegungsbedingung:** sie sind mitgedreht. | offen (Karte „Griffquadrate gedreht zeichnen“) |
| F-1397 | [V] | P3 | Sprint 14 | **Viereck-Sichtbarkeit verlangt nur positive Fläche, nicht `MinSichtbar`** (Befundvorschlag Teil c): ein gedrehtes Objekt kann mit einem Splitter unter 8 px im Bild bleiben, wenn die Hülle mehr zeigt. **Prüfbefehl:** Raute nach `begrenzeVerschieben` mit einer Spitze unter 8 Fensterpixeln im Bild → abgelehnt. **Widerlegungsbedingung:** mindestens 8 px des Vierecks bleiben sichtbar. | offen (Karte „Griffquadrate gedreht zeichnen“) |
| F-1404 | [K] | P3 | Sprint 14 | **Kopie des Bereichs nicht gegen das Render-Budget geprüft** (Befundvorschlag Bau-Agent #325 Teil a): `bereichPNG` ruft `render.Ansicht` ohne vorheriges `render.Pruefe`, wie das bestehende „Bild kopieren“ über `render.PNG`. **Prüfbefehl:** präparierte Datei über dem Budget, Bereich kopieren → Ablehnung mit Meldung. **Widerlegungsbedingung:** `render.Ansicht` prüft das Budget selbst. | offen (Karte #325) |
| F-1405 | [D] | P3 | Sprint 14 | **Echtlauf Zwischenablage für den Bereich offen** (Befundvorschlag Bau-Agent #325 Teil a): ob Klipper/die echte Sitzung das PNG einer Ellipse mit Durchsichtigkeit annimmt, ist im virtuellen KWin nicht prüfbar. **Prüfbefehl:** Echtprobe (gesammelt mit 🏁 #309). **Widerlegungsbedingung:** Einfügen in ein fremdes Programm zeigt die Ellipse durchsichtig. | offen (Karte #325) |
| F-1411 | [K] | P3 | Sprint 14 | **Ersatz-Schwärzung am Bereich merkt die gewollte statt der ausgeführten Art** (Befundvorschlag Nacharbeit #325 Teil a): zu schmal zum Verpixeln/Weichzeichnen wird geschwärzt, gemerkt wird Mosaik/Weich; ein folgendes B schwärzt denselben Bereich ein zweites Mal (überflüssiger Schritt, kein Leck). **Prüfbefehl:** schmaler Bereich, P, dann B → ein Schritt. **Widerlegungsbedingung:** gewollt. | offen (Karte #325) |
| F-1412 | [V] | P3 | Sprint 14 | **Schwärzen am Bereich über einer Stauch-Naht ohne eigenen Pixeltest** (Befundvorschlag Nacharbeit #325 Teil a; Zuschnitt hat einen). **Prüfbefehl:** Pixeltest Bereich über Naht, B. **Widerlegungsbedingung:** ein vorhandener Test deckt es. | offen (Karte #325) |

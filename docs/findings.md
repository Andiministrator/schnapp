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
| F-1374 | [V] | P3 | Sprint 14 | **Drehmitte eines Texts hängt an der Schriftmessung** (Befundvorschlag des Bau-Agenten zu #324 Teil a): ändert sich die Messung (andere Schrift geladen, Ersatz Go), wandert die Mitte und der gedrehte Text springt. **Prüfbefehl:** in Teil c (Texteingabe gedreht) Text mit fehlender Schrift drehen, speichern, mit vorhandener Schrift öffnen — Lage der Ecken vergleichen. **Widerlegungsbedingung:** die Mitte ist im Format festgehalten oder unabhängig von der Messung. | offen (Karte #324, Teil c) |
| F-1379 | [K] | P3 | Sprint 14 | **Editor: gedrehter Text über vielen Nähten ungemessen** (Befundvorschlag Bau-Agent #324 Teil b): der Editor zerlegt die Glyphen je Bild neu (nur je Zeile gemerkt, 512 Zeilen) und füllt je Bereich der Hülle; F-1375 betraf den Renderer. **Prüfbefehl:** Messlauf mit 300 Nähten und 50 gedrehten Texten im Headless-Editor gegen die Grenze in `internal/ui/zeitgrenze_test.go`. **Widerlegungsbedingung:** ein Bild bleibt unter der Grenze. | offen (Karte #324) |
| F-1380 | [K] | P3 | Sprint 14 | **Drehzeiger selbst gezeichnet, folgt dem Bildtakt statt dem Compositor** (Befundvorschlag Bau-Agent #324 Teil b): Gio kennt keinen Drehzeiger, der Editor blendet den Systemzeiger aus und zeichnet `icons.DrehenRechts`. **Prüfbefehl:** Echtlauf in Plasma, Zeiger über dem Drehgriff schnell bewegen. **Widerlegungsbedingung:** kein sichtbares Nachziehen; sonst Zeigername über den Gio-Patch. | offen (Karte #324, Echtprobe mit #309) |
| F-1381 | [V] | P3 | Sprint 14 | **Seitengriff am gedrehten Textfeld mit Umbruch ungetestet** (Befundvorschlag Bau-Agent #324 Teil b): ändert der Umbruch die Höhe, muss die Gegenkante trotzdem im Bild stehen bleiben. **Prüfbefehl:** Test mit `BreiteGrenze`, Text drei Zeilen, gedreht 30°, auf eine Zeile ziehen; die Ecke der Gegenseite bleibt im Original stehen. **Widerlegungsbedingung:** sie bleibt stehen. | offen (Karte #324) |
| F-1392 | [V] | P3 | Sprint 14 | **Sichtprobe `drehen-324` erreicht 30° nicht** (Befundvorschlag Nacharbeit #324 Teil b): das Drehbuch erwartet „Rotation 30°“, die Zeigerkoordinaten ergeben 29,92° (Fang nur an Vielfachen von 90°). **Prüfbefehl:** Sichtprobe fahren, Foto 02/03 zeigt 30. **Widerlegungsbedingung:** das Feld zeigt 30. | offen (Karte #324) |

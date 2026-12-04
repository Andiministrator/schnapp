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
| F-1380 | [K] | P3 | Sprint 14 | **Drehzeiger selbst gezeichnet, folgt dem Bildtakt statt dem Compositor** (Befundvorschlag Bau-Agent #324 Teil b): Gio kennt keinen Drehzeiger, der Editor blendet den Systemzeiger aus und zeichnet `icons.DrehenRechts`. **Prüfbefehl:** Echtlauf in Plasma, Zeiger über dem Drehgriff schnell bewegen. **Widerlegungsbedingung:** kein sichtbares Nachziehen; sonst Zeigername über den Gio-Patch. | offen (Karte #436 „F-1380: Echtprobe Drehzeiger“, gesammelt mit den Echtproben am Sprintende) |
| F-1405 | [D] | P3 | Sprint 14 | **Echtlauf Zwischenablage für den Bereich offen** (Befundvorschlag Bau-Agent #325 Teil a): ob Klipper/die echte Sitzung das PNG einer Ellipse mit Durchsichtigkeit annimmt, ist im virtuellen KWin nicht prüfbar. **Prüfbefehl:** Echtprobe (gesammelt mit 🏁 #309). **Widerlegungsbedingung:** Einfügen in ein fremdes Programm zeigt die Ellipse durchsichtig. | offen (Karte #325) |
| F-1415 | [V] | P3 | Sprint 14 | **Schwärzen in Form: Mindestgröße fürs Verpixeln/Weichzeichnen misst am Rahmen statt an der Form** (Befundvorschlag Bau #325 Teil b): ein dünnes Lasso mit großem Rahmen wird verpixelt bzw. weichgezeichnet statt geschwärzt; in schmalen Stellen wirkt Weichzeichnen nur entlang. **Prüfbefehl:** Lasso als 3 px breiter Streifen über 200 px, U, Ergebnis ansehen. **Widerlegungsbedingung:** Weichzeichnen gilt ohnehin nicht als sicher (ADR-0058) und das genügt. | offen (Karte #325) |
| F-1416 | [V] | P3 | Sprint 14 | **Leiste zeigt an einer gewählten Freihand-Fläche Strichfelder, die dort nicht wirken** (Befundvorschlag Bau #325 Teil b). **Prüfbefehl:** Lasso, Entf, Auswählen, Fläche anklicken, Leiste ansehen. **Widerlegungsbedingung:** die Leiste blendet die Felder dort aus. | offen (Karte #325) |
| F-1417 | [D] | P3 | Sprint 14 | **`--annotate` und MCP kennen keine Form beim Schwärzen** (Befundvorschlag Bau #325 Teil b; ADR-0063 Punkt 5 lässt es offen): redact/pixelate/blur nur als Rechteck. **Prüfbefehl:** `docs/agents.md`, `annotate.Typen`. **Widerlegungsbedingung:** bewusst beim Rechteck belassen und dokumentiert. | offen (Karte „annotate/MCP: Schwärzen mit Ellipse/Vieleck“) |
| F-1421 | [K] | P3 | Sprint 14 | **Schwelle der rechten Leiste kennt die ausgeklappte Werkzeugleiste nicht** (Befundvorschlag Bau #223): `seitePasst` rechnet mit 52 dp, ausgeklappt ist die Leiste 164 dp; bei 800 dp Fensterbreite bleiben 336 dp Leinwand. **Prüfbefehl:** Fenster 800 dp, Werkzeugnamen ausklappen, Leinwandbreite messen. **Widerlegungsbedingung:** gewollt (rechte Leiste bleibt angedockt). | offen (Karte #223) |
| F-1422 | [K] | P3 | Sprint 14 | **Varianten einer Werkzeuggruppe sind per Tastatur nicht zu öffnen** (Befundvorschlag Bau #223; Kürzel wählen jede Variante direkt). **Prüfbefehl:** Fokus auf einem Gruppenknopf, Umschalt+F10/Leertaste. **Widerlegungsbedingung:** die Kürzel genügen (ADR-0031 Nachtrag 20). | offen (Karte #223) |
| F-1423 | [V] | P3 | Sprint 14 | **Langer Druck der Werkzeuggruppen im echten Compositor und per Touch ungeprüft** (Befundvorschlag Bau #223; trägt auch die Annahme hinter dem gleichwertigen Mutanten WL13). **Prüfbefehl:** Echtprobe gesammelt mit den Echtproben am Sprintende. **Widerlegungsbedingung:** Echtprobe bestanden. | offen (Karte #223) |
| F-1424 | [D] | P3 | Sprint 14 | **Fünf nach #223 nachgezogene Drehbücher noch nicht gefahren** (Befundvorschlag Bau #223). **Prüfbefehl:** die Drehbücher aus dem Baubericht `tmp/s14/bericht-bau-223.md` mit `scripts/probe.sh` fahren, Fotos ansehen. **Widerlegungsbedingung:** alle Fotos stimmen. | offen (Karte #223) |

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
| F-1283 | [S] | P3 | Sprint 14 | **Zieh-Kopien überleben Schwärzen, Papierkorb und Schließen; das nächste Ziehen räumt die vorigen sofort** (Kritik #340 K-5, Fable): Kopien unter `$XDG_CACHE_HOME/schnapp/drag/` bleiben nach dem Schließen bis zum nächsten Start, der sie erst nach 24 h räumt; wer nach dem Ziehen schwärzt oder die Aufnahme in den Papierkorb legt, hat dort den alten Stand weiter. Umgekehrt löscht das nächste Ziehen die Kopien des vorigen sofort: ein Ziel, das spät liest (Mail beim Senden, Chat beim Hochladen), verliert sie. Abwägung nötig (ADR-0061 Punkt 5). **Prüfbefehl:** Echtprobe: zwei Bilder nacheinander in dieselbe Thunderbird-Mail ziehen, dann senden — beide Anhänge vorhanden? Und: Aufnahme ziehen, danach schwärzen und speichern — liegt die alte Kopie noch unter `drag/`? **Widerlegungsbedingung:** Ziele kopieren beim Ablegen sofort (dann reicht Räumen beim Schwärzen, Papierkorb und Schließen). | offen (Karte #340) |
| F-1296 | [B] | P3 | Sprint 14 | **Menülisten rollen nicht: die Auswahl der Palette mit vielen eigenen Paletten ragt in niedrigen Fenstern über den Rand** (Kritik #317 K-10, Fable): bis 38 Einträge, Mindestzeile 20 dp; bei 600 dp Fensterhöhe sind die untersten neun Paletten per Maus unerreichbar (Tastatur geht). Gleiche Ursache wie F-1034. **Prüfbefehl:** Test mit 32 eigenen Paletten bei 1200×600: `menue.rahmen[37].Max.Y <= 600`. **Widerlegungsbedingung:** eine zweispaltige Liste reicht nicht für 320 dp Mindesthöhe. | behoben (Karte #426, ADR-0026 Nachtrag 13: Listen rollen, Tests `menue_rollen_test.go`, Mutanten `menue-rollen.json`) |
| F-1034 | [V] | P3 | Sprint 14 | **Menü „Werkzeuge“ deckt im kleinsten Fenster Menü- und Fußzeile ab** (Kritik #329 K-6): Mit sechzehn Einträgen (seit #330; fünfzehn seit #332) ist die Liste 332 px hoch und ragt 12 px unter das 320 hohe Fenster: Auswählen y 16 … Stauchen y 316, davon 14 px sichtbar (Sitzungs-QA 29.11. Q-1); Menülisten rollen nicht. **Prüfbefehl:** `scripts/probe.sh --drehbuch scripts/drehbuecher/rueckfall-menue-klein.txt --bild scripts/drehbuecher/testbild-1200x800.png --breite 480 --hoehe 320`, Foto 01: Liste über der Menüzeile. **Widerlegungsbedingung:** Werkzeug-Gruppen (#223) kürzen die Liste nicht. | behoben (Karte #426, ADR-0026 Nachtrag 13: die Liste rollt über die ganze Fensterhöhe, jeder Eintrag per Rad, Pfeilfeld oder Tastatur erreichbar; Sichtprobe `rueckfall-menue-klein.txt`) |
| F-196 | [D] | P3 | Sprint 6 | **Export unter Flatpak: Temporärdatei neben der gewählten Datei und angehängte Endung liegen außerhalb des Schreibrechts des Dokumenten-Portals** (Kritik Fable A-9; ADR-0025 Nachtrag 1). **Prüfbefehl:** Export im Flatpak-Bau. **Widerlegungsbedingung:** das Portal gewährt den Ordner. | teilweise behoben c6b0c1f: erlaubt der Ordner keine neue Datei (EACCES, EPERM, EROFS), schreibt der Export ein vorhandenes, reguläres Ziel direkt (vorher vollständig im Speicher gerendert); ADR-0025 Nachträge 3 und 4. Offen, nur im Flatpak-Bau prüfbar: unter dem Dokumenten-Portal keine Endung anhängen, current_name mit Endung je Filter; dazu prüfen, ob der Rückfall (ein Deskriptor mit `O_RDWR` und `O_NONBLOCK`, `Truncate(0)`, F-330, F-338) auf dem FUSE des Portals geht — vor einer Flathub-Einreichung (Karte #134) |
| F-375 | [D] | P3 | Sprint 10 | **Gio-Sign-off unter Pseudonym, Offenlegung weich** (Sitzungs-QA 22.11., Fable, Q-12): `Signed-off-by: Andiministrator <…noreply…>`; DCO-Projekte erwarten oft einen Klarnamen. „written with an AI assistant“ sagt nicht, dass die KI alles schrieb und niemand den Code Zeile für Zeile durchsah. **Prüfbefehl:** erste Review-Antwort in PR #204/#205 enthält die Klarstellung; Klarname nur auf Andis Entscheidung. | backlog (Karte #157; Andi 22.11.2026: Klarname im Sign-off ja, falls Gio danach fragt) |

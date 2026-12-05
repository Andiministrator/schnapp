# ADR-0043: Mauszeiger mit aufnehmen

## Status
Akzeptiert für Teil 1 (Claude Opus 5.5, 27.11.2026, Karte #343 in Sprint 14; Andi 25.11.2026: „wir brauchen eine
schnell-setting – ob man den mauszeiger mit aufnehmen will“; Andi 27.11.: „arbeite selbstständig“). Ergänzt ADR-0007
(KWin-Schnittstelle), ADR-0017 (Aufruf) und ADR-0018 (Einstellungen). Teil 2 entschieden in Nachtrag 1 (03.12.2026, Karte #386):
Schalter im Menü Datei statt im Overlay.

## Kontext
KWin ScreenShot2/3 kennen die Option `include-cursor`; `capture.Optionen.Mauszeiger` reicht sie schon durch, gesetzt
wurde sie bisher nie. Für Anleitungen will man den Zeiger oft im Bild haben, für die meisten Bildschirmfotos nicht.

## Entscheidung
1. **Einstellung `[capture] cursor`** (yes/no, auch true/false; Voreinstellung no), Zeile „Mauszeiger — Mit aufnehmen“
   im Reiter Capture der Einstellungstafel.
2. **Befehlszeile `--cursor` / `--no-cursor`** für eine Aufnahme, vor der Einstellung; beide zusammen sind ein Fehler,
   ebenso mit einer Datei oder ohne Aufnahme.
3. **Gilt für jede Aufnahmeart**: Bildschirm, alle Monitore, Fenster, Wiederholen und Bereich. Beim Bereich steht der
   Zeiger im eingefrorenen Bild dort, wo er beim Auslösen war (KWin nimmt vor dem Overlay auf).
4. **Teil 2 (überholt durch Nachtrag 1):** ein Schalter im Overlay (Taste, Hinweis unten) und im Menü „Neue Aufnahme“ (#341). Der Overlay-
   Schalter bräuchte je Monitor zwei Aufnahmen (mit und ohne Zeiger) vor dem Overlay, also doppelte Zeit und doppelten
   Speicher, bevor das Overlay erscheint — erst in der echten Sitzung messen, dann entscheiden. Der MCP-Server nimmt
   weiter ohne Zeiger auf.

## Konsequenzen
`internal/settings` (`Einstellungen.Mauszeiger`), `cmd/schnapp` (`Aufruf.Mauszeiger`, `Auftrag.Mauszeiger`,
`capture.Optionen` in `aufnehmen`), Tafel `internal/ui/einstellungen_logik.go`; Tests, Mutanten
`scripts/mutanten/mauszeiger.json`. Echtlauf (Zeiger wirklich im Bild) nur in der Plasma-Sitzung prüfbar.

## Nachtrag 1 (03.12.2026, Karte #386): Schalter im Menü Datei statt im Overlay

**Status:** Akzeptiert (Claude Opus 5.5; Andi 03.12.2026: „ich folge deiner empfehlung“).

**Messung** in der echten Plasma-Sitzung (Andi, 03.12.2026, alle Monitore vor dem Overlay, je dreimal): ohne Zeiger
84/79/79 ms, mit Zeiger 79/71/77 ms. Der Zeiger kostet nichts Messbares; ein Overlay-Schalter bräuchte aber zwei
Aufnahmen je Monitor vorab, also bei **jeder** Aufnahme rund +80 ms bis zum Overlay und den doppelten Bildspeicher.
Eine zweite Aufnahme erst beim Umschalten im Overlay nähme das Overlay selbst mit ins Bild.

1. **Kein Schalter im Overlay.** Punkt 4 (Teil 2) entfällt in dieser Form.
2. **Menü Datei → „Include mouse pointer“** als Schalter (eingeschaltet grün hervorgehoben wie die Schalter im Menü Ansicht), unter den Einträgen „New capture …“, ohne Kürzel.
   Er schaltet `[capture] cursor` und schreibt die Datei sofort über `merkeEinstellung` (`merkbar` um
   `capture.cursor` erweitert, ADR-0034 Punkt 6 bleibt: der MCP-Server erreicht den Schreiber nicht). Er wirkt ab der
   nächsten Aufnahme, gleich wie ausgelöst (Tastenkürzel des Systems, Strg+N, „New capture in N s“): jede Aufnahme
   liest die Einstellung frisch, das Kind von Strg+N ebenso.
3. **Stand im Fenster:** Der Schalter liest `[capture] cursor` beim Öffnen des Fensters, bei jedem Öffnen des Menüs
   Datei (auch beim Wechsel per Überfahren) und nach dem Speichern der Einstellungstafel frisch aus der Datei: Nach
   Strg+N gibt es regelmäßig zwei Fenster, und der Wert wirkt auf jede nächste Aufnahme, gleich aus welchem
   (Kritik #386 K-1, F-1349; anders als `[library] bar`, das nur das eigene Fenster betrifft). Scheitert das Schreiben,
   bleibt der Schalter beim alten Wert und die Fußzeile meldet den Grund.
4. **Bedienbar auch bei offener voller Ansicht der Bibliothek** (gehört zu den Aufnahme-Einträgen, nicht zum Bild).
5. `--cursor`/`--no-cursor` (Punkt 2) gehen weiter vor; der MCP-Server nimmt weiter ohne Zeiger auf.
6. **Drehbuch-Lauf** (`probeLeisteAus`, nur Probe-Build): Der Schalter beginnt aus, schaltet nur das Fenster und
   schreibt nichts, wie die Leiste (Lehre F-539; Kritik #386 K-4, F-1352). Sonst erbte jeder spätere Probe-Lauf den
   Zeiger.
7. **Menü mit Schaltern beginnt oben:** Zum aktiven Eintrag rollen beim Öffnen nur Listen mit einer Wahl
   (Auswahllisten, Menü Werkzeuge), nicht Datei, Ansicht oder Bild (Kritik #386 K-6, F-1354).

## Nachtrag 2 (05.12.2026, Karte #451): Wo der Zeiger im Bild steht

**Status:** Akzeptiert (Claude Opus 5.5). Echtprobe Andi 05.12.: Schalter an, Strg+N, Bereich gewählt — kein Zeiger im
Bild. Schnapps Weg bis `include-cursor` ist durchgängig (Kritik Fable an 3bef49f0 bestätigt); im virtuellen KWin sind
Aufnahmen mit und ohne Option gleich, dort also nicht entscheidbar.

1. **Eingefroren beim Auslösen (bestätigt durch die Echtprobe Andi 05.12.2026, Teil A):** Der Bereichsmodus nimmt alle Monitore vor dem
   Overlay auf. Zeichnet KWin den Zeiger ein (Punkt 3), steht er im Bild dort, wo er beim Auslösen war (bei Strg+N meist über dem eben minimierten Editorfenster), nicht im später gezogenen
   Bereich; mit wirksamer Option zeigte das Overlay zwei Zeiger, den eingefrorenen und den lebenden. Die Fußzeile sagt
   es beim Einschalten („… where it is when the capture starts“). Wer den Zeiger an einer bestimmten Stelle braucht,
   nimmt „New capture in 3 s“ und stellt ihn während des Countdowns hin.
2. **Diagnose:** Mit `SCHNAPP_DEBUG=1` nennt jede Aufnahme, ob sie `include-cursor` setzt (aus einem Terminal ohne Pipe
   gestartet, sonst sieht man die Zeile des Kinds nicht).
3. **Offen bis zur Echtprobe:** ob KWin 6.8 den Zeiger bei `CaptureScreen` mit `native-resolution` einzeichnet.
4. **Echtprobe Andi 05.12.2026, Teil A:** `schnapp --screen --cursor --output=…` (KWin 6.8.3, drei Monitore, Bereich per
   Overlay, weil `[capture] screen` auf Klick steht): Die Diagnose meldet `include-cursor: true`, die Datei zeigt den
   Zeiger, und zwar an der Stelle beim Auslösen (im Debug-Log „Zeiger kommt an bei 1876,770“ = Lage im Bild), nicht am
   Rand des später gezogenen Bereichs. KWin zeichnet den Zeiger also bei `CaptureScreen` mit `native-resolution` ein;
   Punkt 3 ist damit beantwortet. Andis `settings.ini` trug kein `[capture] cursor`: Der Schalter aus der ersten
   Echtprobe kam nie in der Datei an. Teil B (Schalter im Menü, dann Strg+N) klärt, ob er heute geschrieben wird.


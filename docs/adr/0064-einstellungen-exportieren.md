# ADR-0064: Einstellungen exportieren und importieren

## Status
Akzeptiert (Andi, 03.12.2026: JSON, Knöpfe in der Einstellungstafel, Agenten-Freigaben „exportieren, Import fragt“ —
Punkte 2 und 3 entsprechend). Vorgeschlagen von Claude Opus 5.5, 03.12.2026, Karte #425 in Sprint 14. Wunsch Andi, 02.12.2026 (statt eines
`.gpl`-Imports bei #317): ein Knopf, der alle Einstellungen samt Farbpaletten, Schnellstilen, Werkzeugstilen und
später eigenen Stempeln in **eine** Datei schreibt und wieder einliest. Abnahme der Fragen am Ende; Umsetzung in den Nachträgen 1 und 2
(Karte #425).

## Kontext
Schnapp verteilt seine Einstellungen auf vier Dateien unter `$XDG_CONFIG_HOME/schnapp/`:

| Datei | Inhalt | Leser/Schreiber |
|---|---|---|
| `settings.ini` | Sprache, Aufnahme, Bibliothek, **Agenten-Freigaben** | `settings.Lade`, `settings.Schreibe` (ADR-0018, ADR-0034) |
| `tools.ini` | Stil je Werkzeug | `settings.WerkzeugStile` (ADR-0041) |
| `styles.ini` | eigene Schnellstile | `settings.LadeStile`/`SchreibeStile` (ADR-0037) |
| `colors.ini` | eigene Paletten, gewählte Palette | `settings.LadePaletten`/`AenderePaletten` (ADR-0021 Nachtrag 29) |

Jede Datei hat ihren Leser mit Grenzen (64 KiB, Warnungen statt Abbruch, ungültige Einträge fallen einzeln weg). Wer
auf einen zweiten Rechner umzieht oder seine Paletten weitergibt, muss heute vier Dateien von Hand kopieren. Eine
fremde Datei darf dabei nichts freischalten: Die Agenten-Freigaben (`[agents] capture/library/edit`, ADR-0030) sind
eine Sicherheitsentscheidung des Menschen am eigenen Rechner.

## Entscheidung

1. **Ein Archiv als JSON** (`*.schnapp-settings.json`, nur Standardbibliothek): `{"format": "schnapp-settings",
   "version": 1, "files": {"settings.ini": "…", "tools.ini": "…", "styles.ini": "…", "colors.ini": "…"}}`. Die
   Dateien stehen als Text darin, wie sie auf der Platte liegen; lesbar, vergleichbar, ohne zweite Syntax. Höchstens
   1 MiB, jede Datei höchstens ihre eigene Grenze; unbekannte Schlüssel in `files` werden mit Hinweis übergangen
   (Stempel kommen später als `stamps/…` dazu, eine ältere Version überspringt sie).
2. **Export** (Einstellungstafel, Fuß: „Export…“; Portal-Dialog `SaveFile`, Vorschlag `schnapp-settings.json`):
   schreibt die vier Dateien, wie sie gerade auf der Platte stehen, **mit** dem Abschnitt `[agents]` von
   `settings.ini` (Andi, 03.12.2026). Neue Datei 0600, atomar, nie in die Ablage. Keine Pfade,
   keine Rechner- oder Benutzernamen (die Einstellungen tragen keine; ein Test hält das fest).
3. **Import** (Fuß: „Import…“; Portal-Dialog `OpenFile`):
   - Liest und prüft **alles vorher** mit den vorhandenen Lesern; eine Datei, die ihr Leser nicht annimmt, verhindert
     den ganzen Import (alles oder nichts), die Tafel nennt die Datei und den Grund.
   - Zeigt vorher in der Tafel, **was sich ändert** (je Datei: „ersetzt“, „gleich“, „fehlt im Archiv – bleibt“) und
     wartet auf „Import“ oder „Abbrechen“.
   - Legt von jeder ersetzten Datei vorher eine Sicherung `<datei>.vor-import` daneben (überschreibt eine ältere).
   - **`[agents]` nur nach eigener Bestätigung:** Trägt das Archiv Agenten-Freigaben, die von den eigenen abweichen,
     zeigt die Vorschau sie Schlüssel für Schlüssel (alt → neu) mit einem eigenen Kästchen „Also import agent
     permissions“, **Voreinstellung aus**. Ohne Haken bleiben die eigenen Freigaben, und die Vorschau sagt es. Mit Haken
     gilt die Sperre des Bestätigens wie im Agenten-Dialog (Knopf erst nach 600 ms, nur per Zeiger, ADR-0030
     Nachtrag 4), damit kein Tastendruck die Freigaben unbemerkt übernimmt.
   - Schreibt unter den vorhandenen Sperren (`colors.ini.lock` usw.) und atomar je Datei; scheitert eine, stellt der
     Import die schon ersetzten aus den Sicherungen wieder her.
   - Wirkung im laufenden Editor: Paletten, Schnellstile und Werkzeugstile lädt er sofort neu; Sprache und Werte, die
     nur beim Start gelten, wirken ab dem nächsten Fenster (wie die Tafel heute, ADR-0034).
4. **Nicht über MCP und nicht per Kommandozeile** (zum Start): Ein Agent soll keine Einstellungen schreiben;
   `TestMCPErreichtDenSchreiberNicht` bekommt die neuen Schreiber als Ausnahme nur für die Tafel.
5. **Umsetzung:** `internal/settings/archiv.go` (Packen, Prüfen, Vorschau, Schreiben mit Sicherung; Tests mit eigenem
   `XDG_CONFIG_HOME`), Tafel-Knöpfe und Vorschau in `internal/ui/einstellungen_archiv.go` (Verdrahtung in `einstellungen.go`), Mutanten, Sichtprobe; Format in
   `docs/format.md` nicht (kein Bildformat), sondern in `docs/settings.md` (englisch, Nutzer-Doku).

## Konsequenzen
- Ein neuer Schlüssel in `[agents]` fällt automatisch unter die eigene Bestätigung (Abschnitt, nicht Schlüssel); ein
  neuer Sicherheitsschalter an anderer Stelle braucht eine Zeile in dieser Liste — ein Test zählt sie gegen
  `settings.Werte`.
- Eigene Stempel (#A-31) gehen erst mit ihrer Karte ins Archiv.

## Fragen an Andi (beantwortet 03.12.2026)
1. JSON statt ZIP: ja. 2. `[agents]`: exportieren, beim Import nur nach eigener Bestätigung. 3. Knöpfe in der
   Einstellungstafel: ja.

## Nachtrag 1 (03.12.2026, Umsetzung Karte #425)

**Status:** Akzeptiert (Claude Opus 5.5; Andi 03.12.2026: „arbeite selbstständig“). Hält fest, wo die Umsetzung den
Punkten oben eine Form gibt.

1. **Ort der Knöpfe:** „Export…“ und „Import…“ stehen unten in der Spalte der Reiter, nicht im Fuß: Der Fuß trägt
   links den Hinweis bzw. Fehler und rechts „Cancel“/„Save“; zwei weitere Knöpfe ließen dem Text im kleinsten Fenster
   keinen Platz. Ist die Tafel so niedrig, dass sie unter den Reitern nicht passen, fehlen sie.
2. **Strenge Prüfung (zu Punkt 3):** „nimmt der Leser nicht an“ heißt: mindestens eine Warnung (unbekannter Schlüssel,
   ungültiger Wert, über einer Grenze). Ein Archiv einer neueren Version mit neuen Schlüsseln lehnt eine ältere also
   ganz ab; der Fuß nennt die Warnung des Lesers wörtlich (`settings.ArchivDateiFehler`). Ein Archiv ohne eine einzige
   bekannte Datei ist ungültig (`ErrArchivLeer`).
3. **Freigaben ohne Kästchen:** Nur die **abweichenden** Schlüssel aus `[agents]` werden vor dem Schreiben im Text
   des Archivs auf den eigenen Wert gesetzt (`setzeZeilen`); kein Augenblick, in dem fremde Freigaben auf der Platte
   stehen. Liegt die Datei des MCP-Servers (`AgentenPfad`) anderswo als `settings.ini`, schreibt der Import mit
   Kästchen die abweichenden Freigaben zusätzlich dorthin, ohne Kästchen bleibt sie unberührt.
4. **Schreiber:** `settings.SchreibeImport` (Name mit „Schreibe“, damit `TestMCPErreichtDenSchreiberNicht` ihn
   bewacht), Aufrufer nur `internal/ui/einstellungen_archiv.go`. `settings.ini` und `tools.ini` haben keine Sperre;
   `styles.ini` und `colors.ini` werden unter ihrer `.lock`-Sperre ersetzt.
5. **Exportziel:** nicht im Ordner der Einstellungen (dort ersetzte JSON eine Einstellungsdatei) und nicht in der
   Ablage der Bibliothek; ohne Endung wird `.json` angehängt und ein vorhandenes Ziel nicht still ersetzt.
6. **Bedienung der Vorschau:** Tab/Umschalt+Tab wandern zwischen Kästchen, „Cancel“ und „Import“, Leertaste schaltet
   das Kästchen, Enter löst aus, Esc schließt nur die Vorschau. Mit Kästchen nimmt „Import“ keine Taste an und einen
   Klick erst, wenn Drücken und Loslassen nach der Sperre (`bestaetigenSperre`, ab dem Einschalten) liegen.
7. **Nach dem Import** liest die Tafel ihre Werte frisch; das Fenster lädt Schnellstile, Paletten, Werkzeugstile und
   die Schalter „Include mouse pointer“ und „Recent captures“ neu.

## Nachtrag 2 (03.12.2026, Kritik zu #425, F-1355 bis F-1365)

**Status:** Akzeptiert (Claude Opus 5.5 nach der Kritik von Fable).

1. **Vorschau:** Freigaben stehen zuerst, der Inhalt ist auf die Tafel beschnitten; das Kästchen schaltet nur, wenn der
   Kasten der Freigaben ganz zu sehen ist (sonst sagt der Fuß, das Fenster zu vergrößern). Startfokus „Cancel“.
   Unbekannte Namen maskiert, gekürzt, höchstens fünf, der Rest gezählt.
2. **Sperre** wie im Agenten-Dialog: Neustart beim Einschalten des Kästchens und nach jedem Fokus-Erhalt des Fensters
   (`fensterFokus`).
3. **Export** schreibt vorher den Stil je Werkzeug des Fensters (`werkzeugStileSichern`), prüft jede Datei mit ihrem
   Leser (eine eigene Datei mit Warnung wird nicht exportiert, der Fuß nennt sie), lehnt ein leeres Archiv ab und nimmt
   `[agents]` aus der Datei des MCP-Servers, wenn sie woanders liegt. Eine späte Dialogantwort nach dem Schließen der
   Tafel schreibt trotzdem und meldet sich in der Fußzeile; ein später Import sagt, dass er neu zu starten ist.
4. **Import:** eigene Dateien roh bis 1 MiB vergleichen und sichern (eine kaputte wird ersetzt, statt zu sperren),
   Warnungen der eigenen `settings.ini` halten nicht auf (Unlesbares gilt als Voreinstellung, Freigaben aus); vor dem
   Schreiben wird die Vorschau neu gerechnet und bei Abweichung neu gezeigt. Mit Kästchen und eigener Datei des
   MCP-Servers wird diese gesichert und in der Vorschau genannt. Sperren von `styles.ini`/`colors.ini` gelten über den
   ganzen Lauf samt Zurückrollen; scheitert das Zurückrollen, meldet `ErrWiederherstellen` es. `SchreibeImport` liefert
   die Zahl der Sicherungen (Meldung mit oder ohne Hinweis auf `*.vor-import`).
5. **Offen:** Echtprobe mit dem Portal-Dialog (Karte #309), da der virtuelle KWin keinen hat; das Bild der Vorschau
   prüft `TestArchivVorschauGezeichnet` headless.

## Nachtrag 3 (03.12.2026, Verify zu #425, F-1367 bis F-1372)

**Status:** Akzeptiert (Claude Opus 5.5 nach dem Verify von Fable).

1. **Neurechnen vor dem Schreiben** (zu Nachtrag 2 Punkt 4): Weicht die frische Vorschau ab, geht das Kästchen aus,
   die Vorschau ohne fremde Freigaben gilt und die Sperre beginnt neu; wer die Freigaben übernehmen will, schaltet es
   bewusst neu ein (mit Sichtprüfung und Sperre). Scheitert das Neurechnen, schreibt der Import nichts.
2. **Dieselbe Datei über zwei Pfade** (Ordner aus `XDG_CONFIG_HOME`/`HOME`, Datei des MCP-Servers aus der
   Benutzerdatenbank) gilt als eine Datei (`os.SameFile`); sie wird einmal gesichert und geschrieben.
3. **Export bei nicht schreibbarer `tools.ini`:** Er exportiert den Stand der Platte und sagt im Fuß, dass der Stil je
   Werkzeug des Fensters nicht vorher gesichert werden konnte. Der Import bricht in diesem Fall weiter ab (er schreibt).

4. **Unter dem Dokumenten-Portal** (Flatpak) hängt der Export keine `.json`-Endung an, der Pfad bleibt unverändert (F-1604, ADR-0025 Nachtrag 10).

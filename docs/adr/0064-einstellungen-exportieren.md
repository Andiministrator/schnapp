# ADR-0064: Einstellungen exportieren und importieren

## Status
Vorgeschlagen (Claude Opus 5.5, 03.12.2026, Karte #425 in Sprint 14). Wunsch Andi, 02.12.2026 (statt eines
`.gpl`-Imports bei #317): ein Knopf, der alle Einstellungen samt Farbpaletten, Schnellstilen, Werkzeugstilen und
später eigenen Stempeln in **eine** Datei schreibt und wieder einliest. Abnahme der Fragen am Ende; Umsetzung erst nach
Annahme.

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
   schreibt die vier Dateien, wie sie gerade auf der Platte stehen — **ohne den Abschnitt `[agents]`** von
   `settings.ini` (er gehört dem Rechner, nicht dem Menschen). Neue Datei 0600, atomar, nie in die Ablage. Keine Pfade,
   keine Rechner- oder Benutzernamen (die Einstellungen tragen keine; ein Test hält das fest).
3. **Import** (Fuß: „Import…“; Portal-Dialog `OpenFile`):
   - Liest und prüft **alles vorher** mit den vorhandenen Lesern; eine Datei, die ihr Leser nicht annimmt, verhindert
     den ganzen Import (alles oder nichts), die Tafel nennt die Datei und den Grund.
   - Zeigt vorher in der Tafel, **was sich ändert** (je Datei: „ersetzt“, „gleich“, „fehlt im Archiv – bleibt“) und
     wartet auf „Import“ oder „Abbrechen“.
   - Legt von jeder ersetzten Datei vorher eine Sicherung `<datei>.vor-import` daneben (überschreibt eine ältere).
   - **`[agents]` wird nie übernommen**, auch wenn ein Archiv ihn trägt; die Vorschau sagt es ausdrücklich
     („Agent permissions are not imported and stay as they are“).
   - Schreibt unter den vorhandenen Sperren (`colors.ini.lock` usw.) und atomar je Datei; scheitert eine, stellt der
     Import die schon ersetzten aus den Sicherungen wieder her.
   - Wirkung im laufenden Editor: Paletten, Schnellstile und Werkzeugstile lädt er sofort neu; Sprache und Werte, die
     nur beim Start gelten, wirken ab dem nächsten Fenster (wie die Tafel heute, ADR-0034).
4. **Nicht über MCP und nicht per Kommandozeile** (zum Start): Ein Agent soll keine Einstellungen schreiben;
   `TestMCPErreichtDenSchreiberNicht` bekommt die neuen Schreiber als Ausnahme nur für die Tafel.
5. **Umsetzung:** `internal/settings/archiv.go` (Packen, Prüfen, Vorschau, Schreiben mit Sicherung; Tests mit eigenem
   `XDG_CONFIG_HOME`), Tafel-Knöpfe und Vorschau in `internal/ui/einstellungen.go`, Mutanten, Sichtprobe; Format in
   `docs/format.md` nicht (kein Bildformat), sondern in `docs/settings.md` (englisch, Nutzer-Doku).

## Konsequenzen
- Ein neuer Schlüssel in `[agents]` ist automatisch ausgenommen (Abschnitt, nicht Schlüssel); ein neuer
  Sicherheitsschalter an anderer Stelle braucht eine Zeile in der Ausnahmeliste — ein Test zählt sie gegen
  `settings.Werte`.
- Eigene Stempel (#A-31) gehen erst mit ihrer Karte ins Archiv.

## Offene Fragen an Andi
1. JSON-Datei (lesbar) statt ZIP? Empfehlung: JSON.
2. `[agents]` weder exportieren noch importieren? Empfehlung: ja, beides nicht.
3. Knöpfe im Fuß der Einstellungstafel (statt im Menü Datei)? Empfehlung: Tafel.

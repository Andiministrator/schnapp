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
| F-1748 | [K] | P2 | Sprint 20 | **Unerlaubter Ordner oder ungültiges Muster fällt erst nach der Aufnahme auf** (Kritik Abschluss S20 A-2): `bibliotheksOrte()` läuft nur im Anschluss `ablegen` (`cmd/schnapp/aufnehmen.go:117`, `:563`; `cmd/schnapp/mcp.go:210`), gegen ADR-0016 Nachtrag 13 Punkt 1 und `docs/settings.md:38`. Overlay, Countdown oder Scroll-Aufnahme laufen durch, dann „not allowed“, die Pixel sind weg. **Prüfbefehl:** Test mit Attrappe: `folder = /`, `Ausfuehren` endet mit Exit 1 und Meldung, ohne dass Monitore, Overlay oder Quelle gerufen wurden. **Widerlegungsbedingung:** Die Vorabprüfung kostet messbar Startzeit; dann ADR und Doku an den Code anpassen. | offen (Karte im Sprint 20) |
| F-1749 | [K] | P2 | Sprint 20 | **Ungültige Ablage sperrt den Editor aus, die Einstellungstafel ist unerreichbar; Meldung nennt den falschen Grund** (Kritik Abschluss S20 A-3): `cmd/schnapp/editor.go:41` (`oeffneImEditor`), `:195`, Texte `:561`/`:651`. Mit hängendem Symlink als `folder` meldet `schnapp DATEI` „Cannot open …“ und nennt Heim, eigene Ordner, Papierkorb, nicht den Symlink. **Prüfbefehl:** Test: hängender Symlink als `folder`, `oeffneImEditor` startet den Editor (Attrappe), `nutzerFehler` nennt den Symlink. **Widerlegungsbedingung:** Ohne Bibliothek kann der Editor nicht speichern; dann nur die Tafel erreichbar machen und Speichern sperren. | offen (Karte im Sprint 20) |
| F-1750 | [B] | P2 | Sprint 20 | **Flatpak: `[library] folder` führt aus der Sandbox, Aufnahmen landen im flüchtigen Heim (nicht gemessen)** (Kritik Abschluss S20 A-4): Der Manifest-Entwurf gibt nur `xdg-pictures/schnapp:create` frei; die Tafel nimmt `~/Dokumente/shots` an, `MkdirAll` gelingt im Sandbox-Heim, die Aufnahmen verschwinden mit der Sandbox. Trifft erst den Flathub-Sprint. **Prüfbefehl:** im Flatpak-Bau `folder = ~/x`, aufnehmen, Sandbox beenden: Datei im echten Heim, oder die Tafel lehnt den Ordner ab. **Widerlegungsbedingung:** Flatpak zeigt nicht freigegebene Heimpfade gar nicht (dann scheitert `MkdirAll`); es bleibt F-1748. | offen (Karte im Sprint 20) |
| F-1754 | [K] | P3 | Sprint 20 | **Ablageordner auf einem anderen Dateisystem: Papierkorb und Aufräumen wirken nie, die Doku schweigt** (Kritik Abschluss S20 A-12): `internal/library/aufraeumen.go:255` macht aus `EXDEV` `ErrAnderesDateisystem` und kennt nur den Heim-Papierkorb; mit `[library] folder` auf zweiter Platte oder NAS meldet „In den Papierkorb“ immer „another file system“, das Aufräumen bleibt still. **Prüfbefehl:** `grep -n -i "file system" docs/settings.md` trifft bei `folder`, oder ein Test mit EXDEV-Attrappe legt nach `$topdir/.Trash-$uid`. | offen (Karte im Sprint 20) |
| F-1757 | [D] | P3 | Sprint 20 | **MCP liest `[library] folder`/`name` aus `~/.config`, die Tafel schreibt nach `XDG_CONFIG_HOME`** (Kritik Abschluss S20 A-9): `cmd/schnapp/mcp.go:208–211`; bei abweichendem `XDG_CONFIG_HOME` legt der Agent weiter in der Vorgabe ab (Klasse F-625, dort nur für `[agents]` gelöst). **Prüfbefehl:** Test: Tafel mit abweichendem `XDG_CONFIG_HOME` speichert `folder`, `an.orte()` liefert denselben Ordner, oder `docs/agents.md` nennt die Grenze. **Widerlegungsbedingung:** ADR-0030 Nachtrag 4 will den Ort bewusst nicht aus der Umgebung; dann `library.*` wie `agents.*` in die Agenten-Datei schreiben. | offen (Karte im Sprint 20) |
| F-1758 | [D] | P3 | Sprint 20 | **MCP-Anleitung nennt nur KDE Plasma** (Kritik Abschluss S20 A-11): `cmd/schnapp/mcp.go:303` „Schnapp takes screenshots on a KDE Plasma (Wayland) desktop.“, `docs/agents.md:7` nennt wlroots und Portal. **Prüfbefehl:** `grep -n "KDE Plasma (Wayland) desktop" cmd/schnapp/mcp.go` ohne Treffer. | offen (Karte im Sprint 20) |

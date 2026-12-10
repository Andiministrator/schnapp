# ADR-0078: Aufnahmeschicht wählen und Fähigkeiten je Schicht

## Status
Akzeptiert (Claude Opus 5.5, 09.12.2026, Karte #462; Andi 09.12.2026: „ich folge euren Empfehlungen“ zur Reihenfolge
#462 → #531 → Tag). Ergänzt ADR-0007 (austauschbare Aufnahmeschicht) und ADR-0018 (Einstellungen). Grundlage für
#460 (GNOME über das Portal), #461 (wlroots- und Smithay-Compositoren) und #531 (F-1638, Scroll-Aufnahme je Desktop,
ADR-0073 Nachtrag 12).

## Kontext
Bis v0.11.0 gibt es genau eine Aufnahmeschicht: KWin über D-Bus (ScreenShot3, sonst ScreenShot2). Fehlt KWin,
scheitert jede Aufnahme mit „no screenshot interface“. Sprint 18 bringt weitere Schichten. Dafür braucht es drei
Dinge, bevor die erste davon gebaut wird:
1. eine Regel, welche Schicht gilt, wenn mehrere da sind,
2. eine Einstellung, um eine Schicht zu erzwingen,
3. eine Beschreibung dessen, was eine Schicht kann. Oberfläche und Kommandozeile graut aus oder lehnt ab, was die
   gewählte Schicht nicht trägt, statt mitten im Ablauf zu scheitern (F-1638: Die Scroll-Aufnahme braucht Aufnahmen
   im Takt ohne Dialog und eine Plakette über layer-shell).

## Entscheidung
1. **Drei Schichten:** `kwin` (D-Bus `org.kde.KWin.ScreenShot3`/`ScreenShot2`), `wlroots` (Wayland-Protokolle
   `ext_image_copy_capture_manager_v1` oder `zwlr_screencopy_manager_v1`; gilt auch für Smithay-Compositoren wie
   COSMIC und niri, der Name steht für den Weg, nicht für die Bibliothek), `portal`
   (`org.freedesktop.portal.Screenshot`).
2. **Erkennung nach Angebot, nie nach Namen.** Weder `XDG_CURRENT_DESKTOP` noch der Prozessname des Compositors
   entscheiden. Geprüft wird in dieser Reihenfolge, die erste vorhandene gilt:
   1. `kwin`: Die Eigenschaft `Version` von ScreenShot3 oder ScreenShot2 ist lesbar.
   2. `wlroots`: Die Wayland-Registry meldet eines der beiden Aufnahme-Protokolle.
   3. `portal`: Der Dienst `org.freedesktop.portal.Desktop` ist auf dem Sitzungsbus da und meldet die Schnittstelle
      `Screenshot` (Eigenschaft `version` lesbar).

   KWin steht vorn, weil es ohne Dialog, mit Fensterwahl und Farbwähler aufnimmt. wlroots steht vor dem Portal, weil
   die Protokolle ohne Dialog aufnehmen; das Portal ist der Weg, der überall geht, aber fragt.
3. **Einstellung `[capture] backend`** in `settings.ini`: `auto` (Voreinstellung), `kwin`, `wlroots`, `portal`.
   Ein unbekannter Wert gilt als `auto` (wie bei den übrigen Aufzählungen, ADR-0018). Eine erzwungene Schicht, die
   nicht da ist, ist ein Fehler mit Meldung, kein stiller Rückfall: Wer erzwingt, will wissen, dass es nicht geht.
   Die Einstellung hat wie jeder Schlüssel eine Zeile in der Einstellungstafel (ADR-0034 Punkt 2), als letzte Zeile
   im Reiter Capture („Capture backend“). Angeboten werden nur die Werte, die die Fassung kann: bis #460/#461
   „Automatic“ und „KWin“. Steht in der Datei `wlroots` oder `portal`, zeigt die Tafel ihn mit „(not supported yet)“,
   damit sie ihn nicht stillschweigend ändert (Kritik Abschluss S18 K-2). Eine erzwungene, nicht gebaute Schicht meldet
   die Einstellung und den Ausweg („Set it to auto or kwin“). Die Einstellung steht auch in
   `docs/settings.md`. Im Archiv der Einstellungen (ADR-0064) gilt sie als unbedenklich: Sie wählt nur den Weg zum
   Bild und gibt nichts frei.
4. **Keine Schicht da:** Meldung „No supported way to take screenshots on this desktop (KWin, wlroots protocols or
   desktop portal).“ und Exit 1. Ist eine Schicht erkannt, aber in dieser Fassung noch nicht gebaut (bis #460/#461:
   `wlroots`, `portal`), sagt die Meldung das mit dem Namen der Schicht, statt „nichts gefunden“ zu behaupten.
5. **Fähigkeiten** (`capture.Faehigkeiten`) beschreiben, was die gewählte Schicht kann. Werte für die drei
   Schichten, soweit heute bekannt; #460 und #461 legen ihre Spalte beim Bau fest:

   | Fähigkeit | kwin | wlroots | portal |
   |---|---|---|---|
   | `Still`: Aufnahme ohne Dialog, Blitz oder Ton des Desktops, auch im Takt (Scroll-Aufnahme) | ja | ja | nein |
   | `Fenster`: Fenster per Klick wählen | ja | nein (offen in #461) | nein (offen in #460) |
   | `Alle`: alle Monitore als ein Bild | ja (bei ScreenShot2 vor v3 Fehler beim Aufruf) | ja (zusammensetzen) | ja |
   | `Mauszeiger` wählbar | ja | ja | nein |
   | `Farbe`: Farbwähler des Compositors (ADR-0054) | ja (ohne Effekt Fehler beim Aufruf) | nein | ja (`PickColor`) |

   Dazu eine Fähigkeit des Compositors, nicht der Aufnahmeschicht: **`Ebenen`**, ob die Registry `zwlr_layer_shell_v1`
   meldet (Overlay, Countdown und Plakette über allen Fenstern). Sie wird getrennt erkannt, weil sie bei jeder
   Aufnahmeschicht fehlen kann (GNOME hat kein layer-shell).
6. **Was die Schicht nicht trägt, ist grau mit Erklärung** (Menü des Editors, wie `neueAufnahmeGrau`; das
   Tastenkürzel wirkt dann nicht und nennt den Grund in der Fußzeile, Nachtrag 1 Punkt 6). Auf der Kommandozeile endet der Aufruf vor der Aufnahme mit einer Meldung, die die fehlende
   Fähigkeit nennt, und Exit 1. Desktop-Aktionen in `schnapp.desktop` lassen sich nicht je Desktop ein- und
   ausblenden; sie rufen die Kommandozeile auf und enden mit derselben Meldung. Weil ein Aufruf aus dem Menü kein
   Terminal hat, zeigt Schnapp diese Meldung zusätzlich als Benachrichtigung, wenn stderr kein Terminal ist (geprüft
   per TCGETS, `/dev/null` zählt nicht als Terminal), aus dem Editor gestartet (Strg+N) immer, bei Agenten-Aufrufen mit
   `--json` oder `--output` nie (Kritik Abschluss S18 K-1). Das ist
   neu und gilt nur für die fehlende Fähigkeit und die fehlende Schicht; die übrigen Fehler gehen bis v0.11.0 nur
   nach stderr.
7. **Erkennung einmal je Lauf**, vor der ersten Aufnahme, mit einer Frist von 2 s je Prüfung. Eine Prüfung, die in
   der Frist nicht antwortet, gilt als „nicht da“, und die nächste Schicht wird geprüft. Der Editor erkennt beim
   Öffnen des Menüs nicht neu; er übernimmt das Ergebnis der Aufnahme, die ihn geöffnet hat, oder erkennt einmal beim
   Start, wenn er ohne Aufnahme geöffnet wurde (nebenläufig, Nachtrag 1 Punkt 7).
8. **Diagnose:** Mit `SCHNAPP_DEBUG=1` schreibt Schnapp eine Zeile `[capture] backend=<schicht> erzwungen=<true/false>`
   mit den erkannten Fähigkeiten und dem Fehler der Erkennung.
9. **Unbekannt ist nicht nein** (Kritik Abschluss S18 K-3): Ist die Wayland-Registry nicht lesbar, gilt `Ebenen` als
   vorhanden; gesperrt wird nur, was sicher fehlt. Scheitert die Erkennung vor einem Editor ohne Aufnahme, übernimmt
   der Editor nichts; die neue Aufnahme meldet den Grund selbst. Ausnahme: Eine automatisch erkannte, aber noch nicht
   gebaute Schicht (etwa das Portal unter GNOME) hat bekannte Fähigkeiten; die übernimmt der Editor und graut danach
   aus (Verify Abschluss S18 N-2).
10. **Ausnahme `schnapp mcp`** (Kritik Abschluss S18 D-1; *aufgehoben durch Nachtrag 1 Punkt 1*): Der Agenten-Server nimmt bis #460/#461 weiter direkt über
    KWin auf und wertet `[capture] backend` nicht aus. Ihn an die Erkennung zu hängen, gehört zum Bau der ersten
    weiteren Schicht (F-1654).

## Folgen
- Bis #460/#461 ändert sich für Nutzer unter KDE nichts. Unter anderen Desktops kommt statt „no screenshot interface“
  eine Meldung, die den erkannten Weg nennt.
- Jede neue Schicht trägt ihre Spalte der Tabelle als Wert in `Faehigkeiten` ein; Oberfläche und Kommandozeile
  fragen nur die Fähigkeit ab, nie den Namen der Schicht.
- F-1638 wird mit ADR-0073 Nachtrag 12 über `Still` und `Ebenen` gelöst.
- Die Werte der Spalten `wlroots` und `portal` sind Annahmen aus den Protokoll-Beschreibungen, nicht gemessen (die
  Spalte `portal` legt ADR-0079 Punkt 4 neu fest, nach dem Quellcode der Backends). Sie
  gelten erst, wenn #461 bzw. #460 sie im echten Compositor bestätigt.
- Umgesetzt mit Karte #462 (09.12.2026): Erkennung, Einstellung samt Tafelzeile, Meldungen, Benachrichtigung ohne
  Terminal, Ausgrauen der Scroll-Aufnahme (Editor und Kommandozeile) und Ablehnen von `--window` ohne Fensterwahl.
  Noch nicht nach der Fähigkeit ausgegraut sind der Farbwähler im Editor und der Schalter „Include mouse pointer“:
  Unter KWin, der einzigen gebauten Schicht, sind beide immer da. Das ziehen #460 und #461 mit ihrer Schicht nach.
- Probe im virtuellen KWin (09.12.2026, Skript nicht versioniert; versioniert ist nur das Drehbuch der Tafelzeile
  `scripts/drehbuecher/aufnahmeschicht-462.txt`): erkannt `kwin` mit `Ebenen`, Aufnahme wie bisher; `backend =
  portal` und `backend = wlroots` enden dort mit „gibt es auf diesem Desktop nicht“ und Exit 1.

## Nachtrag 1 (10.12.2026, Claude Opus 5.5, Karte #546): Naht vervollständigen vor #460/#461

Anlass: Kritik und Verify Abschluss Sprint 18 (F-1654, F-1655, F-1656, F-1658, F-1662), Sitzungs-QA 10.12. (F-1664,
F-1665). Beide weiteren Schichten brauchen dieselbe Naht; sie wird vorher geschlossen.

1. **Punkt 10 ist aufgehoben.** `schnapp mcp` erkennt vor jeder Aufnahme (`capture_screen`, `capture_repeat`)
   nach `[capture] backend` aus der Einstellungsdatei des Servers. Erkannt wird je Aufruf, nicht einmal je
   Serverlauf: Der Server läuft lange, die Einstellung kann sich ändern, und unter KWin kostet die Erkennung wenige
   Millisekunden. Fehlt die Schicht oder ist sie nicht gebaut, bekommt der Agent dieselbe Meldung wie die
   Kommandozeile als Fehlerergebnis, ohne Benachrichtigung (Punkt 6 gilt für Agenten unverändert).
2. **Die Quelle folgt der Erkennung.** `capture.Oeffne(Erkannt)` öffnet die Quelle der erkannten Schicht;
   Kommandozeile und MCP öffnen nie mehr fest KWin. Bis #460/#461 öffnet sie nur `kwin`, für die übrigen meldet sie
   `ErrSchichtNichtGebaut`.
3. **Werteliste an einer Stelle:** `capture.Schichten` (alle gültigen Werte von `[capture] backend`) und
   `capture.Gebaut` (die Schichten dieser Fassung). Einstellungen und Tafel lesen nur diese. Die Tafel bietet
   „Automatic“, jede gebaute Schicht und den Wert der Datei, wenn er nicht gebaut ist; maßgeblich ist der Wert beim
   Öffnen der Tafel, nicht der eben gewählte (Verify Abschluss S18: wer von `portal` auf `auto` wechselte, konnte
   `portal` nicht mehr wählen).
4. **Fähigkeit `Alle`** wird jetzt abgefragt: `--screen` mit „alle Monitore“ und `capture_screen` mit `all` enden auf
   einer Schicht ohne `Alle` mit Meldung. `Farbe` und `Mauszeiger` bleiben ungelesen, bis #460/#461 eine Schicht
   bauen, auf der sie fehlen; unter KWin sind beide immer da, und der Farbwähler des Editors ruft heute KWin direkt.
5. **Unsichere Erkennung** (Rest F-1655): Lief eine Prüfung vor der gewählten Schicht in ihre Frist, trägt das
   Ergebnis `Unsicher`. Ein Editor ohne Aufnahme übernimmt ein unsicheres Ergebnis nicht; sonst bliebe ein einmal
   langsamer Bus für die ganze Sitzung als falsch grauer Eintrag stehen. Die neue Aufnahme erkennt in ihrem eigenen
   Aufruf neu.
6. **Kürzel auf grauem Eintrag:** Strg+Umschalt+N bei grauer „Scrolling capture“ schreibt den Grund in die Fußzeile,
   statt still nichts zu tun.
7. **Erkennung vor dem Editor blockiert nicht** (Rest F-1656): Vor `schnapp DATEI` läuft die Erkennung nebenläufig;
   das Fenster öffnet sofort, die Einträge grauen aus, sobald das Ergebnis da ist.
8. **Portal-Aktivierung:** Die Prüfung `portal` fragt erst, ob der Dienst läuft (`NameHasOwner`) oder starten kann
   (`ListActivatableNames`). Läuft er nicht und kann nicht starten, ist das sofort „nicht da“. Muss er erst starten,
   gilt für die Prüfung die längere Frist `PortalFrist` (10 s), weil die Aktivierung auf einem kalten Desktop
   länger als 2 s dauern kann.
9. **Verbindungsaufbau unter der Frist, über die Naht** (F-1662): Die Prüfungen verbinden über dieselbe Naht wie die
   Aufnahme (`verbindeTransport` mit Kontext); ein Test mit einem Socket, der nie antwortet, belegt die Frist.
10. **Mutantengruppe `aufnahmeschicht`** (F-1664) für `internal/capture/schicht.go`, `cmd/schnapp/schicht.go` und
    `internal/ui/aufnahmeschicht.go`.
11. **Notizen v0.13.0** stellen richtig (F-1665), dass 0.12.0 auf Desktops ohne KWin nur „does not support yet“
    meldete; die fähigkeitsbezogenen Meldungen gibt es dort erst mit #460/#461.

## Nachtrag 2 (10.12.2026, Claude Opus 5.5, Karte #548; Kritik und Sitzungs-QA 10.12.): Stand nach dem Bau des Portals

1. **Gebaut sind `kwin` und `portal`** (ADR-0079). Wo Haupttext und Nachtrag 1 „bis #460/#461“ sagen, gilt jetzt „bis
   ADR-0080 umgesetzt ist“ und nur noch für `wlroots`: Die Tafel bietet „Automatic“, „KWin“ und „Desktop portal“;
   `wlroots` aus der Datei steht mit „(not supported yet)“.
2. **Spalte `portal` der Tabelle in Punkt 5** gilt nach ADR-0079 Punkt 4: `Still` nein, `Fenster` ja (Wahl im Dialog
   des Desktops), `Alle` ja, `Mauszeiger` nein, `Farbe` ja. Farbwähler und Mauszeiger werden nach der Fähigkeit
   ausgegraut (`farbeGrau`, `mauszeigerGrau`); Nachtrag 1 Punkt 4 ist damit für das Portal überholt.
3. **Automatische Wahl überspringt nicht gebaute Schichten** (Kritik 10.12. Befund 1): Ist eine Schicht erkannt, aber
   nicht gebaut (bis ADR-0080 `wlroots`), und danach eine gebaute da, gilt die gebaute (auf Sway oder Labwc mit Portal
   also `portal`). Nur wenn keine gebaute folgt, meldet Schnapp die erste nicht gebaute; die Meldung nennt
   `backend = portal` als Ausweg statt „needs KDE Plasma“. Ergänzt Punkt 2.


## Nachtrag 3 (10.12.2026, Claude Opus 5.5, Karte #461; Sitzungs-QA 10.12. Q-1): Stand nach ADR-0080

1. **Gebaut sind alle drei Schichten** (`kwin`, `wlroots`, `portal`); die Tafel bietet sie ohne Zusatz an. Der Weg
   „erkannt, nicht gebaut“ (Nachtrag 2 Punkt 3) bleibt im Code für spätere Schichten; Tests prüfen ihn, indem sie eine
   Schicht aus der Tabelle `gebaut` nehmen.
2. **Erkennung `wlroots`** (ändert Punkt 2.2): ext-image-copy-capture zählt nur, wenn auch
   `ext_output_image_capture_source_manager_v1` da ist; sonst genügt `zwlr_screencopy_manager_v1`.
3. **Spalte `wlroots` in Punkt 5 bestätigt** (ADR-0080 Punkt 5, Probe in sway 1.12): `Still`, `Alle`, `Mauszeiger`
   ja; `Fenster` und `Farbe` nein. Damit gilt `auto` auf wlroots-Desktops wieder in der Reihenfolge von Punkt 2
   (KWin, wlroots, Portal); Nachtrag 2 Punkt 3 greift dort nicht mehr.

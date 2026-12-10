# ADR-0066: Auslösegeräusch bei der Aufnahme

## Status
Akzeptiert (Claude Opus 5.5, 05.12.2026, Karte #458 in Sprint 15; Wunsch und Voreinstellung „an“ von Andi am
05.12.2026; „arbeite selbstständig und ziehe auch selbstständig karten usw.“). Ergänzt ADR-0018 (Einstellungen) und
ADR-0011 (Fremdpakete).

## Kontext
Andi möchte bei jeder Aufnahme ein Kamera-Geräusch hören, abschaltbar. Schnapp hat keine Audio-Ausgabe; ein Weg mit
cgo (libcanberra, libpulse) erschwert Flatpak und Kreuzbau (CLAUDE.md), ein reiner Go-Weg bräuchte einen
PulseAudio/PipeWire-Client und einen Vorbis-Dekoder als Fremdpakete. Linux-Desktops bringen das Nötige schon mit:

- Die freedesktop-Klangbenennung kennt das Ereignis **`camera-shutter`**; das Klangthema `freedesktop` liefert es als
  `stereo/camera-shutter.oga` (Paket sound-theme-freedesktop, unter KDE und GNOME üblich installiert).
- **`canberra-gtk-play -i camera-shutter`** spielt ein Ereignis aus dem eingestellten Klangthema und beachtet, ob
  Ereignisklänge abgeschaltet sind.
- **`pw-play DATEI`** (PipeWire) bzw. **`paplay DATEI`** (PulseAudio, auch pipewire-pulse) spielen eine Datei.
- Ein Hinweis mit `sound-name` über `org.freedesktop.Notifications` zeigte zugleich eine Blase; das will niemand bei
  jeder Aufnahme.

## Entscheidung
1. **Einstellung** `[capture] sound = yes|no`, Voreinstellung **yes**, Zeile „Shutter sound“ im Reiter Capture der
   Einstellungstafel. Gilt für Aufnahmen in die Bibliothek (Overlay, Bildschirm, Fenster, Wiederholen, auch „New
   capture“ aus dem Editor); nicht für `--output` (Skripte), nicht für MCP-Aufnahmen von Agenten.
2. **Zeitpunkt:** sobald das Bild aufgenommen und der Bereich gewählt ist, vor dem Ablegen (`anschluesse.speichere`).
3. **Abspielen ohne cgo und ohne Fremdpaket** über ein vorhandenes Programm (`internal/sound`), in dieser Reihenfolge:
   `canberra-gtk-play -i camera-shutter -d Schnapp`; sonst die Datei `camera-shutter.{oga,ogg,wav}` aus `sounds/<thema>/stereo/`
   in den XDG-Datenordnern (Themen `freedesktop`, dann jedes andere gefundene) mit `pw-play`, sonst `paplay`. Gestartet
   wird abgelöst (eigene Sitzung, ohne Ein- und Ausgaben, kein Warten): Schnapp endet nicht später, und das Geräusch
   läuft zu Ende, auch wenn `schnapp --no-editor` sofort endet. Fehlt alles, bleibt es still; mit `SCHNAPP_DEBUG` steht
   der Grund im Protokoll. Kein Wächter, kein Beenden des Kindes: Die Programme enden nach dem kurzen Geräusch selbst.
4. **Flatpak (später, Sprint 16):** in der Sandbox fehlen die Programme meist; dann still, bis ein Portal- oder
   Pulse-Weg entschieden ist.

## Folgen
- Kein neues Fremdpaket, keine neue Bibliothek; abhängig von installierten Desktop-Programmen.
- Im Probe-Build ist das Geräusch abgeschaltet (`cmd/schnapp/klang_probe.go`): Der virtuelle KWin läuft in der
  echten Sitzung, ein Geräusch käme aus deren Lautsprechern.
- Im virtuellen KWin gibt es ohnehin keinen eigenen Ton: Der Weg ist per Test (Naht `sound.starte`) geprüft, das Hören bleibt der
  Echtprobe bei Andi.
- Umsetzung: `internal/sound`, `internal/settings` (`Klang`), `cmd/schnapp` (`Auftrag.Klang`, `anschluesse.klang`),
  Tafelzeile in `internal/ui/einstellungen_logik.go`, README (Einstellungen).

## Nachtrag 1 (05.12.2026): Kritik 43953f64 (Fable; F-1506 bis F-1509)

**Status:** Akzeptiert (Claude Opus 5.5).

1. **Kein Zombie** (F-1506): Das Kind wird in einer Goroutine abgeholt (`Wait`), Arbeitsverzeichnis `/`, wie beim
   Start einer neuen Aufnahme (`internal/ui/neueaufnahme.go`).
2. **Rückfall nach dem Start** (F-1507): Endet `canberra-gtk-play` mit Fehler (Ereignis fehlt im Thema, keine
   Ausgabe), spielt die Datei des Themas mit `pw-play` bzw. `paplay`. Endet Schnapp vorher (`--no-editor`), bleibt es
   dann still (Grenze). Das Kind erbt `WAYLAND_SOCKET` nicht.
3. **Doppelter Schutz bei `--output`** (F-1508): auch `anschluesse.speichere` spielt bei `--output` nie.
4. **Suche** (F-1509): Themenordner über `os.ReadDir` statt `filepath.Glob` (Musterzeichen im Pfad). Nutzer-Doku steht
   in der README; Punkt „docs/settings.md“ unter Folgen ist berichtigt.

## Nachtrag 2 (05.12.2026): Sitzungs-Kritik (Fable; F-1511, F-1512)

**Status:** Akzeptiert (Claude Opus 5.5). Ersetzt Nachtrag 1 Punkt 2 Satz 1.

1. **canberra entscheidet allein** (F-1511): Startet `canberra-gtk-play`, gibt es keinen Rückfall auf die Datei, auch
   wenn es mit Fehler endet — dieses Ende heißt auch „Ereignisklänge abgeschaltet“, und diese Wahl gilt. Die Datei
   mit `pw-play`/`paplay` spielt nur, wenn canberra fehlt oder nicht startet. Grenze: Kennt das Thema
   `camera-shutter` nicht und erbt nicht von `freedesktop`, bleibt es still.
2. **Test des echten Startwegs** (F-1512): `TestStarteEcht` startet `true` über die echte Naht.

## Nachtrag 3 (06.12.2026, Rückmeldung Andi aus der Echtprobe: „das Auslösegeräusch kommt manchmal leicht verzögert“)
**Status:** Akzeptiert (Claude Opus 5.5).

1. **Ursache:** Beim Bereich spielte das Geräusch erst in `speichere`, also nachdem `ui.Overlay` zurückgekehrt war. Das
   Overlay wartet nach der Wahl bis zu `fensterFrist` (1 s) darauf, dass sich seine Fenster schließen (ein Invalidate
   verpufft, solange ein Fenster einen Frame bearbeitet, F-79) — daher „manchmal“. `canberra-gtk-play` selbst startet
   in rund 50 ms (gemessen mit einem unbekannten Ereignis, ohne Ton).
2. **Entscheidung:** `ui.OverlayMit(bilder, modus, beiErgebnis)` ruft `beiErgebnis`, sobald die Auswahl feststeht,
   vor dem Schließen der Fenster (nicht bei Abbruch oder Fehler). `cmd/schnapp` spielt dort das Geräusch und
   `speichere` danach nicht noch einmal. Mit Countdown (`nachWahl`) bleibt es beim Geräusch nach dem Countdown, zur
   eigentlichen Aufnahme. Monitor, Fenster und `--repeat` ohne Overlay spielen wie bisher in `speichere`.
3. Test `TestBereichKlangImOverlay` (einmal, im Overlay, nicht bei Abbruch; zwei Gegenproben rot).
4. **Nach der Sitzungs-Kritik (F-1562, F-1563):** Der Rückruf bekommt die Auswahl (`beiErgebnis func(OverlayErgebnis)`,
   gerufen über `ui.rufeBeiErgebnis` nur ohne Fehler und Abbruch); `cmd/schnapp` spielt nur zu einer gültigen Auswahl
   (`auswahlGueltig`, dieselbe Prüfung wie danach „The selection is outside the captured image.“). Tests
   `TestRufeBeiErgebnis`, `TestKlangNachDemCountdown`, Erweiterung von `TestBereichKlangImOverlay`; Mutanten KL13–KL16.

## Nachtrag 4 (06.12.2026, Echtprobe Andi: „zuerst kommt das Fenster, dann das Geräusch“; „der Ton darf erst kommen, wenn ich den Bereich ausgewählt habe und es weiter geht — wenn ich die Maustaste loslasse, bei Timern am Ende des Zählens“)
**Status:** Akzeptiert (Claude Opus 5.5).

1. **Befund:** Mit `SCHNAPP_DEBUG=1` startete `canberra-gtk-play` vor dem Schließen des Overlays; der Tonstrom stand
   nach 49 ms (pw-play 6 ms, gemessen über `pactl subscribe`). Alle Audioausgaben standen aber auf `SUSPENDED`:
   PipeWire legt sie schlafen, solange nichts spielt, und das USB-Audio der Voreinstellung wacht erst nach einer Weile
   auf — der Ton kam deshalb hinter dem Editor-Fenster. Die Datei (freedesktop `camera-shutter.oga`) beginnt mit nur
   65 ms Stille.
2. **Zeitpunkt bleibt nach Nachtrag 3:** beim Loslassen der Maustaste (Auswahl steht fest), mit Countdown am Ende des
   Zählens; eine verworfene Auswahl klickt nicht (F-1563). (Ein kurzer Versuch, den Ton schon beim Einfrieren zu
   spielen, klang vor der Auswahl und ist verworfen.)
3. **Neu: die Ausgabe wecken.** Sobald die Monitore eingefroren sind (vor dem Overlay), startet `sound.Wecke` einen
   stillen Strom (Rohdaten 48 kHz Stereo s16 über die Standardeingabe von `pw-play`, sonst `paplay`); er endet, wenn
   der Aufruf zurückkehrt (nach dem Geräusch, auch bei Abbruch), spätestens nach `sound.WeckDauer` (90 s, länger als
   der längste Countdown) oder wenn das Programm nicht mehr liest. Endet Schnapp, schließt sich die Leitung und das
   Programm endet mit. Ohne Programm bleibt es beim alten Verhalten. Nur mit `[capture] sound = yes`, nie im Probe-Bau.
4. Tests `TestBereichKlangImOverlay`, `TestBereichWecktAudioVorDemOverlay` (Folge wecke → overlay → klang → stopp),
   `TestKlangNachDemCountdown` (Stopp nach dem Geräusch), `internal/sound/wecken_test.go`; Mutanten KL18–KL27.
5. **Nach der Sitzungs-Kritik (06.12.2026 nachts):** Liest das Programm nicht (hängt, kein Ausgabegerät), blockiert das
   Schreiben; die Leitung wird deshalb von außen geschlossen (Stopp, Frist oder Schreibfehler), und endet das Programm
   danach nicht binnen 2 s (`weckNachlauf`), beendet Schnapp genau diesen beim Start erhaltenen Prozess
   (`TestWeckeBlockierteLeitung`, Kritik B-1). Der Probe-Bau weckt nicht (`TestProbeKlangStill`, B-7).
   **Grenzen** (offen, F-1594): Startet `pw-play`, endet aber sofort (alte Fassung ohne `--raw`, kein PipeWire), wird
   nicht auf `paplay` ausgewichen (B-5). Geweckt wird nur auf dem Weg mit Overlay; Monitor, Fenster und `--repeat`
   wecken nicht, und die 90 s zählen ab dem Einfrieren — eine lange Auswahl plus 60-s-Countdown lässt die Ausgabe
   wieder einschlafen (B-6).

## Nachtrag 5 (10.12.2026, Claude Opus 5.5, Karte #508, F-1594)

1. **Rückfall (Kritik B-5):** Endet ein Weckprogramm binnen `weckAnlauf` (1 s) von selbst, nimmt `sound.Wecke` das
   nächste aus der Liste (`pw-play`, dann `paplay`). So ein Programm ist etwa eine alte `pw-play`-Fassung ohne `--raw`,
   oder PipeWire läuft nicht. Die Obergrenze `WeckDauer` gilt für alle Programme zusammen. Endet ein Programm erst
   später oder nach Stopp, gibt es keinen Rückfall. Tests: `TestWeckeRueckfallWennProgrammSofortEndet`,
   `TestWeckeRueckfallInnerhalbDerFrist`, `TestWeckeKeinRueckfallNachStopp`, `TestWeckeGemeinsameFrist`.
2. **Countdown (Kritik B-6):** Vor jedem Countdown beginnt der Weckstrom neu. Das gilt mit Ziel (nach dem Overlay,
   `--repeat`, `--screen=NAME`) und ohne Ziel (vor der Aufnahme, etwa beim Fenster). Der alte Strom endet vorher, die
   90 s zählen ab dem Countdown. Eine lange Auswahl plus 60-s-Countdown lässt die Ausgabe nicht mehr einschlafen. Es
   läuft höchstens ein Strom. Tests: `TestKlangNachDemCountdown` (genaue Folge), `TestCountdownOhneZielWeckt`.
3. **Ohne Countdown kein Wecken auf den direkten Wegen** (Fenster, benannter Monitor, alle Monitore, `--repeat`): Dort
   folgt das Geräusch unmittelbar auf die Aufnahme, und ein Weckstrom hätte keinen Vorlauf. Das bleibt so.
4. Mutanten: KL24 und KL25 auf die neue Form gebracht, neu KL28 bis KL35 (Gruppe `sound`, 34 von 34 rot).

# ADR-0061: Aufnahmen per Ziehen und Ablegen an andere Programme geben

## Status
Akzeptiert (Claude Opus 5.5, 02.12.2026, Karte #340 in Sprint 14; Vorschlag Claude, von Andi am 25.11.2026
übernommen; Andi 02.12.: „arbeite selbstständig und ziehe auch karten selbstständig“). Baut auf ADR-0015 (Gio-Patch),
ADR-0036 (Bibliothek) und ADR-0055 (mehrere exportieren) auf. Teil 1 ist die Machbarkeit (diese Entscheidung), die
Umsetzung folgt in Teilen (Punkt 9).

## Kontext
Eine Vorschau der Bibliothek oder das Bild im Editor soll sich in ein anderes Programm ziehen lassen: Mail, Chat,
Dateimanager, Browser. Unter Wayland läuft das über `wl_data_device.start_drag(source, origin, icon, serial)`
(`wl_data_device_manager`, KWin bietet Version 3):

- `origin` ist die `wl_surface`, auf der die Taste gedrückt ist, `serial` der Serial **dieses** Drückens (implizite
  Zeigererfassung). Beides gibt es nur auf der Verbindung, die das Fenster besitzt — also in Gio, nicht auf einer
  eigenen Verbindung über `internal/wlwire` wie beim Halter der Zwischenablage (ADR-0024).
- Die Quelle (`wl_data_source`) bietet MIME-Typen an (`offer`), setzt die Handlungen (`set_actions`, v3) und bekommt
  beim Ablegen `send(mime, fd)`; danach `dnd_drop_performed`, `dnd_finished` oder `cancelled`.
- Mit `start_drag` nimmt der Compositor dem Fenster den Zeiger: Gio bekommt `wl_pointer.leave` und meldet dem Programm
  `pointer.Cancel` (`gio_onPointerLeave`), ein Loslassen kommt nicht mehr. Der laufende Zug einer Vorschau endet damit
  sauber.

Gio selbst kennt Ziehen und Ablegen nur innerhalb eines Fensters (`io/transfer`: `SourceFilter`, `TargetFilter`,
`OfferCmd`); die Wayland-Umsetzung legt für die Zwischenablage eine Quelle an (`wlSeat.source`, `gio_onDataSourceSend`)
und lässt die Ereignisse einer Ziehquelle leer (`gio_onDataSourceDNDFinished` usw.). Ein Ziehen nach außen gibt es
nicht. `wlSeat.serial` ist der Serial des **letzten** Eingabeereignisses (auch Tasten, Betreten), nicht des Drückens.

## Entscheidung
1. **Gio-Patch** (ADR-0015, wie Monitorwahl und Bild-Typ der Zwischenablage): `app.Window.StartDrag(DragSource)`
   übergibt dem Treiber eine Ziehquelle mit MIME-Typen und einer Funktion, die je Typ die Daten liefert (blockierend,
   in einer Goroutine). Unter Wayland legt der Treiber eine **eigene** `wl_data_source` an (nie die der Zwischenablage),
   bietet die Typen an, setzt `set_actions(copy)` und ruft `start_drag` mit der Fläche des Fensters, ohne Symbol
   (`icon = NULL`, Teil 1) und dem Serial des letzten Tastendrucks der Maus (`wlSeat.pressSerial`, neu, gesetzt in
   `gio_onPointerButton` beim Drücken). Die Listener unterscheiden die Ziehquelle von der Quelle der Zwischenablage;
   `cancelled` und `dnd_finished` zerstören sie und melden das Ende (`DragEnded`, ohne/mit Erfolg). Andere Plattformen:
   `StartDrag` tut nichts und meldet „nicht unterstützt“. Kein neues Fremdpaket, cgo besteht bereits (ADR-0003
   Nachtrag 2).
2. **Auslöser:** Drücken auf einer Vorschau (Leiste der letzten Aufnahmen, volle Ansicht der Bibliothek) und Ziehen
   über eine Schwelle von 8 dp. Heute bewegt das Ziehen einer Vorschau nichts (Klick öffnet, langer Druck zeigt das ✕);
   ab der Schwelle beginnt das Ziehen nach außen, der lange Druck entfällt für diesen Druck. Ist die Vorschau markiert,
   gehen alle markierten mit (ADR-0036 Zusatz #361). Im Editor zieht man das Bild an einem Griff — dem Feld „Bild“ der
   Fußzeile —, nicht auf der Leinwand, wo Ziehen den Werkzeugen gehört (Teil 3).
3. **Inhalt: nur gerenderte Bilder, nie die Arbeitsdatei.** Die Arbeitsdatei trägt das Original ohne Zuschnitt
   (ADR-0055 Punkt 6). Angeboten werden:
   - `image/png`: das gerenderte Bild (wie Export PNG, `render.Bild` des Abzugs bzw. der gelesenen Aufnahme), nur bei
     genau einer Aufnahme;
   - `text/uri-list`: `file://`-Adressen auf gerenderte PNG-Kopien unter `$XDG_CACHE_HOME/schnapp/drag/` (0700/0600),
     Name wie beim Export mehrerer (`<Aufnahme>.png`, ohne Pfad- und Rechnerangaben, Prinzip 3).
   Mail, Chat und Browser nehmen meist die Datei, Bildprogramme das PNG.
4. **Wann gerendert wird:** beim Beginn des Ziehens in einer Goroutine (Budget wie `--export`, über dem Budget fällt
   die Aufnahme weg und die Fußzeile sagt es). `send` wartet höchstens 20 s auf das Ergebnis, sonst schließt es den
   Deskriptor ohne Daten. Der Editor zieht einen Abzug des Fensterstands (auch ungespeichert, wie Export).
5. **Lebensdauer der Kopien:** Anders als beim Kopieren (ADR-0055, erwogene Alternative 1) liest der Empfänger beim
   Ablegen sofort, Dateimanager kopieren, Mailprogramme hängen an. Eine Kopie bleibt trotzdem eine Weile liegen: Sie
   wird beim nächsten Ziehen ersetzt, und der Start des Editors räumt Kopien älter als einen Tag. Sie trägt keine
   Schwärzung im Klartext und keine Metadaten außer denen des Exports — derselbe Stand wie eine exportierte Datei.
   — *Seit Nachtrag 7 ersetzt das nächste Ziehen sie nicht mehr: je Ziehen ein eigener Unterordner, bis zu 20 Ziehen
   bleiben, sofort geräumt wird bei neuer Schwärzung der Quelle und beim Papierkorb.*
6. **Handlung nur „kopieren“.** Verschieben in den Papierkorb über ein Ziel (Dolphin „Move here“) gibt es nicht; die
   Bibliothek bleibt unberührt.
7. **Ablegen auf Schnapp selbst** tut nichts (Gio verwirft fremde Angebote außer der Zwischenablage); ein Öffnen per
   Ablegen ist eine eigene Karte.
8. **Prüfung:** Der Patch bekommt einen Test der Zustandsführung ohne Compositor (Quelle anlegen, Ereignisse
   einspielen, Ende melden). Im virtuellen KWin zieht die Fernbedienung aus der Leiste auf einen Empfänger, den ein
   Probe-Programm auf eigener Verbindung stellt (`wl_data_device` mit Fläche, nimmt `text/uri-list` und `image/png`
   an und schreibt das Empfangene nach `tmp/probe/`); gegen Dolphin, Thunderbird und einen Browser prüft Andi in der
   echten Sitzung (gebündelt).
9. **Teile:** (a) Gio-Patch mit Test; (b) Leiste und volle Ansicht samt Kopien und Aufräumen, Empfänger für die Probe;
   (c) Griff im Editor; (d) Ziehsymbol (Vorschau als `icon`-Fläche), sobald (a) bis (c) laufen.

## Erwogene Alternativen
- **Eigene Verbindung über `internal/wlwire`:** geht nicht, `start_drag` braucht Fläche und Serial des Fensters.
- **Portal (`org.freedesktop.portal.FileTransfer`):** reicht Dateien zwischen Sandboxen weiter, startet aber kein
  Ziehen; unter Flatpak wird es für `text/uri-list` zusätzlich nötig (`application/vnd.portal.filetransfer`), Teil
  einer späteren Flatpak-Karte.
- **Nur `image/png`:** Dateimanager und viele Mailprogramme nehmen keine Rohdaten; ohne Datei hieße das „geht nicht“.
- **Arbeitsdatei als `text/uri-list`:** verworfen (Punkt 3, ADR-0055 Punkt 6).

## Konsequenzen
- `third_party/gio`: `Window.StartDrag`, `DragSource`, Ziehquelle in `os_wayland.go` (Patch neu erzeugen,
  `third_party/gio-patch.sh erzeugen`).
- `internal/ui`: Schwelle und Auslöser an den Vorschauen, Ziehen im Hintergrund, Kopien unter `XDG_CACHE_HOME`.
- Upstream-Vorschlag an Gio möglich (Karte #157), nach dem Echtlauf.

## Nachtrag 1 (02.12.2026): Umsetzung der Teile a und b

**Status:** Akzeptiert (Claude Opus 5.5).

1. **Gio-Patch** (`third_party/gio/app/drag.go`, `os_wayland.go`): `Window.StartDrag(DragSource{MIMETypes, Data,
   Ended})`, Buchführung `dragState` (Schlüssel ist die `wl_data_source`, ein Ende nur einmal, eine ersetzte Quelle
   endet als abgebrochen), `wlSeat.pressSerial` (gesetzt beim Drücken der linken Taste, gelöscht beim Loslassen und
   beim Verlassen). Nach `start_drag` setzt der Treiber `inCompositor` wie beim Verschieben des Fensters: Das folgende
   `wl_pointer.leave` meldet `pointer.Cancel`, sonst bliebe der Druck im Router ohne Loslassen stehen.
2. **Auslöser** (`internal/ui/ziehen.go`): Leiste über das Zeigerziel `rechts` je Vorschau (Druck, Ziehen, Loslassen,
   Abbruch; `untenLeiste.druck`), volle Ansicht über `bibliothekZeiger` (`bibAnsicht.zdruck`). Schwelle
   `ziehSchwelleDp` = 8. In der vollen Ansicht hebt ein Druck ohne Umschalter auf eine **markierte** Kachel die
   Markierung erst beim Loslassen ohne Ziehen auf (`ziehDruck.leeren`), damit sich eine Markierung ziehen lässt; die
   Leiste markiert ohnehin erst beim Loslassen.
3. **Inhalt** (`ziehenVorschauen`, `rendereZiehen`): Aufträge wie beim Export mehrerer (`mehrExportAuftrag`, die
   offene als Abzug), gerendert in einer Goroutine nach `$XDG_CACHE_HOME/schnapp/drag/` (`ziehOrdnerFuer`, 0700,
   Kopien 0600 über `export.SchreibeOhneErsetzenPrivat`, bei Belegung `-2` …); `ziehInhalt.daten` wartet höchstens
   `ziehWarten` = 20 s. Das nächste Ziehen räumt die Kopien des vorigen (`raeumeKopien`, nur `.png` direkt im Ordner;
   *überholt durch Nachtrag 7: `ziehKopienRaeumen`, `raeumeZiehOrdner`*),
   der Start des Editors solche älter als `ziehAlter` (`raeumeAlteKopien`). Über dem Budget oder gescheitert: Meldung
   in der Fußzeile (`ziehenAbholen`). Naht `starteZiehen` für Tests.
4. **Offen in Teil b:** der Empfänger für die Probe im virtuellen KWin (Punkt 8) und die Echtprobe gegen Dolphin,
   Thunderbird und einen Browser. Tests `internal/ui/ziehen_test.go`, `third_party/gio/app/drag_test.go`; Mutanten
   `scripts/mutanten/ziehen.json` (Z1–Z17).

## Nachtrag 2 (02.12.2026): Teil c — Griff im Editor

**Status:** Akzeptiert (Claude Opus 5.5).

1. Das Feld „Bild“ der Fußzeile (Größe der Ansicht) ist der Griff: Zeigerziel `editor.griff` mit Greifzeiger,
   hervorgehoben unter dem Zeiger, Hinweis in der Fußzeile („Drag the image size field into another program …“).
   Ziehen über `ziehSchwelleDp` gibt einen Abzug des Fensterstands (`ziehenBild`, laufende Texteingabe bestätigt),
   nicht während Zug, Ruhe (Laden, Speichern) oder offener Bibliothek.
2. Name der Kopie ist der Titel ohne Endung. Ohne Bibliothek (kein Ordner der Kopien) wird nur `image/png`
   angeboten (`ziehenAuftraege`, `rendereZiehen` ohne Ordner).
3. Tests `TestZiehenBildGriff`; Mutanten Z18–Z23.

## Nachtrag 3 (02.12.2026): Teil d — Ziehsymbol

**Status:** Akzeptiert (Claude Opus 5.5).

1. **Gio-Patch:** `DragSource.Icon` (`image.Image`, freiwillig). Unter Wayland legt `startDrag` dafür eine eigene
   `wl_surface` an und gibt sie `start_drag` als `icon`; Inhalt ist ein `wl_shm`-Puffer ARGB8888 (vormultipliziert)
   aus einem memfd, links oben am Zeiger (`attach` bei 0, 0), Pufferskala 1. Fläche und Puffer gehören dem Sitz
   (`wlSeat.dragIcon`) und werden beim Ende des Ziehens, beim nächsten Ziehen und beim Abbau des Fensters freigegeben.
   Größer als `maxDragIcon` = 512 je Seite, leer oder misslingt der Puffer: Ziehen ohne Symbol, kein Fehler.
2. **Schnapp:** Das Symbol ist die Vorschau der ersten gezogenen Aufnahme (`libview.Vorschauen.Bild`, liegt schon im
   Speicher), beim Griff „Bild“ das Leinwandbild (`editor.bildPixel`), verkleinert auf höchstens `ziehSymbolPx` = 128
   je Seite (Kastenmittel), mit 85 % Deckkraft und hellem Rand. Bei mehreren liegt ein zweiter Rahmen versetzt
   dahinter (`ziehSymbol`). Fehlt die Vorschau noch, zieht Schnapp ohne Symbol.
3. Tests `ziehSymbol` ohne Fenster; der Weg durch den Compositor nur in der Probe (Foto während des Ziehens:
   `druecke`/`bewege` statt `ziehe`). Unter gebrochener oder doppelter Skalierung erscheint das Symbol in
   Pufferpixeln (Grenze, wie bei KDE-Programmen mit Pufferskala 1).

## Nachtrag 4 (02.12.2026): Kritik Fable zu den Teilen a bis d

**Status:** Akzeptiert (Claude Opus 5.5; Kritik Claude Fable 5.2).

1. **Gio-Patch:** `startDrag` vergisst die gehaltene Taste (`pointerBtns = 0`), sonst trug der nächste Rechtsklick
   nach einem Ziehen `Primary|Secondary` und das Kontextmenü blieb aus (K-1). `wlSeat.destroy` beendet ein laufendes
   Ziehen (`dragState.abort`, Quelle frei, `Ended(false)`), sonst träfe ein spätes `cancelled` einen gelöschten Sitz (K-6).
2. **Ende und Frist:** Schnapp setzt `DragSource.Ended`; ein Ziehen ohne Ablage hört nach der laufenden Aufnahme mit
   dem Rendern auf. Bleibt eine Anfrage des Ziels nach `ziehWarten` leer, sagt es die Fußzeile. Höchstens
   `ziehGrenze` = 100 Aufnahmen je Ziehen, darüber eine Meldung (K-2).
3. **Ordner:** `ziehOrdnerBereit` verlangt einen echten Ordner des eigenen Benutzers (kein Verweis) und setzt 0700;
   das Räumen beim Start folgt keinem Verweis (K-4).
4. **Sperre:** `ziehenGesperrt` gilt für alle drei Auslöser: Zug, Ruhe, Speichern, Laden, Einstellungstafel, Arbeit
   der Bibliothek, Ruhe nach dem Löschen (K-7). Der Druck merkt den Pfad der Vorschau; rückt bis zum Ziehen eine andere
   an die Stelle, gilt er nicht (K-8).
5. **Symbol:** höchstens 4 × 4 Proben je Pixel des Symbols, auch aus sehr großen Leinwandbildern (K-9).
6. Offen als F-1283: Lebensdauer der Kopien (Räumen bei Schwärzen, Papierkorb, Schließen gegen spät lesende Ziele);
   entschieden in Nachtrag 7.

## Nachtrag 5 (02.12.2026): Programme in einer Sandbox

**Status:** Akzeptiert (Claude Opus 5.5). Anlass: Echtprobe Andi: Ablegen in Gmail im Browser kam mit 0 Bytes an.
Chrome und Vivaldi laufen als Flatpak und dürfen `~/.cache/schnapp/drag/` nicht lesen; eine Datei-Adresse allein
reicht dort nicht.

1. Mit Kopien bietet Schnapp zusätzlich `application/vnd.portal.filetransfer` und den älteren Namen
   `application/vnd.portal.files` an (Reihenfolge: uri-list, Portal, PNG). Fragt das Ziel danach, meldet Schnapp die
   Kopien beim Dokumenten-Portal an (`portal.StarteUebergabe`: `StartTransfer` mit `writable` aus und `autostop` an,
   `AddFiles` mit O_PATH-Deskriptoren in Stücken zu 16) und gibt den Schlüssel mit NUL zurück wie GTK. Das Ziel holt die
   Dateien mit `RetrieveFiles`; das Portal blendet sie ihm nur lesbar ein.
2. Die Übergabe entsteht einmal je Ziehen, auf eigener Verbindung, die offen bleibt, bis das nächste Ziehen oder das
   Schließen des Fensters sie beendet (`StopTransfer`, wie die Kopien, F-1283). Ohne Portal liefert der Typ nichts, die
   übrigen bleiben. *Seit Nachträgen 7 und 8 endet sie zusätzlich, wenn die Kopien wegen Schwärzen oder Papierkorb
   geräumt werden (`ziehInhalt.verwerfe`).*
3. Geprüft: Attrappe in `internal/portal/uebergabe_test.go`, Handprobe `TestUebergabeEcht` gegen das Portal der
   Sitzung (bestanden 02.12.2026). Echtprobe Andi 02.12.2026: Gmail in Chrome und Vivaldi (beide Flatpak) nimmt das
   Bild an und zeigt es; Dolphin, Ziehsymbol, Rechtsklick danach, volle Ansicht mit Markierung und Feld „Bild“ ebenso.
   Nicht geprüft: Thunderbird (nicht installiert), damit auch F-1283 offen.

## Nachtrag 6 (02.12.2026): Kritik zu Nachtrag 5 und Verify von Nachtrag 4

**Status:** Akzeptiert (Kritik Claude Fable 5.2, Umsetzung Claude Opus 5.5).

1. **Je Anfrage eine Übergabe:** Mit `autostop` endet eine Übergabe beim ersten Abholen; ein überstrichenes Programm
   verbrauchte sie sonst für das Ziel. Jede Anfrage meldet neu an, eine gescheiterte Anmeldung blockiert die nächste
   nicht (A-2, A-3).
2. **Keine Sperre über dem Portal-Aufruf:** Schließen bricht laufende Anmeldungen ab und beendet die Übergaben im
   Hintergrund; das Fenster wartet nicht auf ein hängendes Portal (A-1).
3. `O_NOFOLLOW` beim Anmelden der Kopien (A-4). Bewusste Grenze: Wayland erlaubt `receive` vor der Ablage — ein
   überstrichenes Programm kann den Schlüssel (wie bisher das PNG) bekommen, nur für gerenderte Kopien, nie die
   Arbeitsdatei. Zufallsordner je Ziehen gegen eine dauerhafte Portal-Freigabe desselben Pfads: mit F-1283 (Karte #423).
4. Ein Ende ohne Ablage bricht das Rendern nicht ab, wenn das Ziel schon angefragt hat (C-1). Der Ordner wird vor dem
   Räumen geprüft; ohne brauchbaren Ordner gibt es das PNG einer Aufnahme trotzdem (C-2). Ein gesperrtes Ziehen sagt
   es in der Fußzeile (C-3). Das Ziehsymbol rundet die Schrittweite auf (höchstens 4 × 4 Proben).
5. Verify Nachtrag 4: alle sieben Behebungen tragen.

## Nachtrag 7 (03.12.2026): Lebensdauer der Kopien (F-1283, Karte #423)

**Status:** Akzeptiert (Claude Opus 5.5). Anlass: Kritik #340 K-5 und Portal A-4. Punkt 5 galt in zwei Richtungen
nicht: Kopien blieben nach Schwärzen und Papierkorb liegen, und das nächste Ziehen löschte die vorigen sofort, auch
wenn ein Ziel erst spät liest. Echtprobe Andi 03.12.2026: zwei Ziehen nacheinander in dieselbe Gmail-Mail kommen an
(Gmail lädt beim Ablegen hoch); Thunderbird ungeprüft, liest Anhänge aber womöglich erst beim Senden.

1. **Ein Unterordner je Ziehen:** `drag/z-<Zufall>/` (`os.MkdirTemp`, 0700), darin `<Aufnahme>.png` wie bisher. Kein
   Pfad wird je wiederverwendet: Eine dauerhafte Freigabe des Portals für einen Pfad gibt nie eine spätere Kopie
   preis (A-4), und Ziehen stören einander nicht.
2. **Das nächste Ziehen räumt nicht mehr.** Ein Ziel, das spät liest, behält seine Kopien. Das Fenster merkt sich
   höchstens `ziehBehalten` = 20 Ziehen; das 21. räumt das älteste.
3. **Sofort räumen, wenn die Quelle es verlangt:**
   - **Schwärzen:** In jedem Bild prüft das Fenster, ob die offene Aufnahme Quelle eines Ziehens ist und seitdem neu
     geschwärzt wurde (`SchwaerzStand` anders als beim Ziehen). Geprüft wird auch ungespeichert und für Ziehen, die
     andere Aufnahmen mitnahmen und die jetzt offen sind. Ein neu geladenes Dokument vergleicht gegen 0. Rückgängig
     bis zum Stand des Ziehens räumt nicht.
   - **Papierkorb:** Kopien gehen in jedem Weg des Papierkorbs mit (✕, Entf, Markierung, offene über den Wechsel),
     schon bei der Anfrage. Scheitert das Verschieben, sind nur die Kopien weg.
4. **Alter:** Der Start des Editors und jedes neue Ziehen räumen Unterordner (und lose `.png` älterer Fassungen),
   die älter als `ziehAlter` = 24 h sind. Geräumt werden nur reguläre `.png` in Unterordnern mit dem Präfix `z-`
   direkt unter `drag/`, keinem Verweis folgend, danach der leere Ordner.
5. **Schließen räumt nicht.** Die Kopien tragen denselben Stand wie ein Export (Punkt 5). Was bis zum Schließen
   geschwärzt oder weggeworfen wurde, räumt das Schließen noch im Aufruf (`ziehKopienRaeumen(true)`). Die Übergaben
   über das Portal enden wie bisher mit dem nächsten Ziehen bzw. dem Fenster.
6. **Bewusste Grenzen:**
   - Ein anderes Fenster (oder ein anderer Prozess), das die Quelle schwärzt, sieht die Kopien dieses Fensters nicht;
     sie gehen nach Punkt 4.
   - Ein Ziel, das erst nach einer neuen Schwärzung liest, bekommt nichts. Das ist gewollt: Der ungeschwärzte Stand
     soll nicht mehr hinausgehen.
   Prüfung: `TestZiehKopienGehenMitDerQuelle`, `TestZiehKopienNeuGeladen`, `TestZiehenFristUndAufraeumen`; Mutanten
   Z4–Z7, Z16 (neu gefasst), Z57–Z65 in `scripts/mutanten/ziehen.json`.

## Nachtrag 8 (03.12.2026): Kritik Fable zu Nachtrag 7 (F-1328 bis F-1331)

**Status:** Akzeptiert (Kritik Claude Fable 5.2, Umsetzung Claude Opus 5.5).

1. **Dokument vor Pfad (F-1328):** Ein Ziehen merkt das offene Dokument. Ist es noch offen, entscheidet sein
   `SchwaerzStand`, gleich welcher Pfad gerade gilt (Speichern als neue Aufnahme bei einer Datei von außen, einem
   einfachen Bild, dem Ausweichen). Den neuen Pfad hängt es an die Quellen, damit der Papierkorb ihn findet. Pfade
   vergleicht es wie `istOffen` auch über die Bibliothek (Verweise, F-657).
2. **Reste und Schließen (F-1329):** Das Räumen nimmt auch `.schnapp-export-*` (abgebrochenes Schreiben) im
   Unterordner mit. Das Schließen bricht laufendes Rendern ab und holt höchstens `ziehSchlussFrist` = 2 s die
   Antworten ab, dann räumt es (`ziehenAbwarten`).
3. **Inhalt im Speicher (F-1330):** Mit den Kopien geht auch das PNG im Speicher und die Übergabe über das Portal
   (`ziehInhalt.verwerfe`); eine spätere Anfrage des Ziels bekommt nichts. Das gilt auch für ein Ziehen ohne Kopien
   (ohne Bibliothek nur PNG): Es bleibt gemerkt.
4. **Bewusste Grenze (F-1331):** Ein anderes, neu geladenes oder über den Verlaufmerker fortgesetztes Dokument räumt,
   sobald sein `SchwaerzStand` nicht 0 ist, auch ohne neue Schwärzung seit dem Ziehen. Das ist die sichere Richtung:
   Eine Rettungskopie kann beim Öffnen Schwärzungen anwenden, die die Kopie aus der Datei nicht trägt.

## Nachtrag 9 (03.12.2026): Verify zu Nachtrag 8 (F-1335 bis F-1339)

**Status:** Akzeptiert (Verify Claude Fable 5.2, Umsetzung Claude Opus 5.5).

1. **Pfadwechsel für alle Ziehen (F-1335):** Das Fenster merkt das Paar (Dokument, Pfad) der letzten Prüfung. Wechselt
   beim selben Dokument der Pfad, bekommt jedes Ziehen mit dem alten Pfad auch den neuen, auch eines, das die Aufnahme
   nicht offen zog (aus Leiste oder Ansicht).
2. **Kein Dateizugriff je Bild (F-1336):** Die Prüfung der Ablagen läuft nur, wenn sich Dokument, Pfad,
   `SchwaerzStand` oder die Zahl der Ziehen geändert haben (`ziehPruefStand`); der Vergleich über Verweise kommt zuletzt.
   Der Papierkorb mehrerer räumt in einem Durchgang.
3. **Verworfenes Ziehen schreibt nicht mehr (F-1337):** `rendereZiehen` prüft `verworfen` vor dem Schreiben und
   entfernt eine eben geschriebene Kopie, wenn das Ziehen währenddessen verworfen wurde.
4. **Inhalt nur des laufenden Ziehens (F-1338):** Gio liefert nur das laufende Ziehen aus; ein neues Ziehen lässt die
   Inhalte der vorigen los, und ein Ziehen ohne Kopien und ohne Inhalt fällt aus der Liste.
5. **Tests (F-1339):** Verdrahtung des Schließens, Vergleich über Verweise, Ende der Übergabe und Abbruch beim Verwerfen
   (`TestZiehenSchliessenRaeumtNachRendern`, `TestZiehQuelleVerweisUndVerwerfen`, `TestZiehKopienPfadwechselNichtOffen`;
   Mutanten Z72–Z76, Z67 gestrichen: gleichwertig mit der allgemeinen Weitergabe).

# Scroll-Aufnahme unter Wayland/KWin

Stand 07.12.2026 (Karten #488, #520, #503, #504, #522, #519, ADR-0073 bis Nachtrag 8). Quellen: `knowledge/sources-visited.md` (Zeilen vom 06.12.2026).

## Kernaussagen

- **Kein Programm-API zum Rollen fremder Fenster unter Wayland.** Wege: Nutzer rollt selbst (wayscrollshot), Eingabe-
  Emulation über das Desktop-Portal RemoteDesktop (mit Freigabedialog), KWin `org_kde_kwin_fake_input` (nur Probe,
  braucht Freigabe in KWin), libei/EIS über `ConnectToEIS` (Portal Version 2; danach gehen die Notify*-Methoden nicht
  mehr).
- **RemoteDesktop-Portal, Version 2:** `SelectDevices` `types` 1 = Tastatur, 2 = Zeiger, 4 = Touchscreen (Voreinstellung
  alle — immer ausdrücklich 2 setzen). Ohne ScreenCast-Quelle startbar. `NotifyPointerAxisDiscrete(session, opts, axis
  u, steps i)`, Achse 0 senkrecht, 1 waagrecht. `NotifyPointerAxis(session, opts, dx, dy)`, Option `finish` beendet
  eine Serie (wie Finger vom Touchpad). `NotifyPointerMotionAbsolute` braucht einen PipeWire-Stream → ohne ScreenCast
  nur relativ (`NotifyPointerMotion`).
- **Persistenz:** `persist_mode` (0 nie, 1 solange das Programm läuft, 2 bis zum Widerruf) und `restore_token` in den
  Optionen von `SelectDevices`; das Token kommt in der Antwort von `Start`, gilt nur einmal, jede Antwort bringt ein
  neues. Ein unbrauchbares Token wird still ignoriert (Dialog kommt wieder). KDE: Bug 480235 (über Neustart) behoben,
  490988 (sporadisch) und 480432 (Haken „wiederherstellen“ abwählen wirkt nicht) offen; Bericht zu Plasma 6.7.2: Token
  ohne UUID-Form nach Neustart abgelehnt (unbestätigt).
- **wayscrollshot (MIT, Rust):** rollt nicht selbst; KDE über KWin-Screenshot; Ende nach 2 s ohne neue Zeilen oder per
  Taste; Zusammensetzen „band“: acht schmale Bänder, fast unveränderte Bänder = feste Seitenleiste, oben/unten gleich
  bleibende Zeilen = fester Kopf/Fuß; Grenzen: jeder Schritt braucht Überlappung, bewegte Inhalte erzeugen Brüche, nur
  senkrecht.
- **Spectacle und Flameshot** haben keine Scroll-Aufnahme (KDE-Bug 450719).

## Zusammensetzen: Regeln nur mit Probe alt gegen neu ändern (Karte #520, 07.12.2026)

- **Werkzeug:** ein Wegwerf-Modul unter `tmp/<sprint>/<lauf>/` mit `alt/` (`git show <rev>:internal/stitch/stitch.go`,
  Paketname umbenannt), `neu/` (Arbeitsfassung) und einem `main.go`, das den Generator aus
  `internal/stitch/zufallsprobe_test.go` aufruft und je Fall beide Fassungen anhängen lässt. Gezählt wird „richtig“
  (Versatz gleich dem wahren oder ein ununterscheidbares neues Bild), dazu „nur alt“ und „nur neu“ mit Beispielen.
  20 000 Fälle je Saat, mindestens zwei Saaten. Ein Rückschritt („nur alt“) wird angesehen, nicht weggezählt.
- **Was die Probe gezeigt hat:** Drei Ansätze, die an den Gegenproben der Kritik plausibel waren, waren insgesamt
  schlechter — Zeilen unter dem Zeiger ganz ausnehmen (kleine Bilder), Bandfehler absolut zählen (kurze Überlappungen
  gewinnen), Toleranz an der kleineren Überlappung (wie die Widerlegungsbedingung von F-1623 vorhersagte). Ein
  scheinbarer Rückschritt stammte vom Generator selbst (Zeilenfarben aus `uint8` wiederholten sich alle 256 Zeilen):
  Zeilen im Generator mit einer Mischfunktion färben.
- **Feste Fälle für Tests** findet eine Suche über einfache Seiten (Text, Leerraum, Text, Leerraum; Versatz, Vermutung),
  die die Arbeitsfassung gegen einen Mutanten laufen lässt und den ersten Unterschied meldet — so entstanden die Tests
  gegen ST28, ST33, ST34 und ST31.
- **Der eigene Generator ist blind für die eigenen Annahmen (Verify #520, 07.12.2026):** Im Generator des Autors war
  jede Textzeile eindeutig, der Rollbalken je Zeile verschieden und die Hover-Zeile immer im Zeigerband — genau die
  Annahmen, auf denen die neuen Regeln ruhten. Die eigene Probe zeigte rund 2300 Treffer mehr je 20 000 und fünf
  Rückschritte; der Verify mit einem zweiten, unabhängig geschriebenen Generator (anderes Modell) fand 1679 Gewinne
  gegen 369 Rückschritte je 60 000 und einen echten Fehler (F-1624: Rollbalken-Daumenkante oder kurze Zeile machte
  Leerraum zu Inhalt), dazu F-1625 und F-1626. Deshalb: Zahlen einer Probe gelten nur für ihren Generator und stehen
  so im ADR; vor dem Commit einer Regeländerung läuft ein zweiter Generator von einem anderen Modell, der mindestens
  enthält: echten Rollbalken (Daumen mit Kanten, sonst gleiche Zeilen), kurze Zeilen in wenigen Bändern, Prosa und
  Listen mit wiederholten Zeilen, feste Seitenleiste, Hover innerhalb und höher als das Zeigerband sowie Läufe ohne
  Hover, und Folgen aus mehreren Schritten (Fehler eines Schritts wirken auf den nächsten), nicht nur Einzelpaare.
- **Selbstrollen (ADR-0073 Nachtrag 6):** ohne Vermutung und ohne Zeigerband anhängen; ein Bild ohne Überlappung
  verwirft nichts, der Lauf wartet, bis ein späteres wieder passt (innerhalb der Ruhe). Kein Hinweis per
  Desktop-Benachrichtigung — Schnapp kennt ihre Lage nicht, sie stünde womöglich im Bereich und damit in jedem
  Einzelbild.

## Bandfehler-Schutz und Zeigerband (Karte #522, 07.12.2026)

- Prüfstand `tmp/s17/p522/` (lokal; am 08.12. gelöscht, Nachfolger `tmp/s17/p523/stand/`): `alt/` HEAD, `neu/` über `neu_sync.sh` (mit Protokoll-Haken), `eigen/` (Generator aus
  `zufallsprobe_test.go`, Zufallsquelle je Fall `PCG(saat, nr*7919+3)` — dieselbe wie in `TestBandregelnZufallsfaelle`),
  `gen/` (Verify #520), `folge/`; dazu der Gegen-Generator des Verify #522 in `tmp/s17/verify-522/stand/gegen/`.
- **Drei Generatoren, nicht zwei.** Mit zwei Generatoren war die Regel „nur fehlerfreien Besten schützen“ ohne
  Rückschritt; erst der Gegen-Generator des Verify (Listen, deren Eintrag unter dem Zeiger hervorgehoben ist) zeigte
  24 Rückschritte. Ein neuer Verify-Lauf baut gezielt Gegenproben gegen die neue Regel, nicht nur Wiederholungen.
- **Feste Testfälle per Suche:** Was nur ein Generator unter `tmp/` unterscheidet, gehört als fester Fall in den Test;
  gefunden mit einer Suche über einfache Szenen (Höhe, Versatz, Raster, Leerraum, Leiste) gegen den Mutanten
  (`tmp/s17/p522/liste3`, `suche3`). Mutanten ohne Unterschied in 120 000 Fällen sind als praktisch gleichwertig
  markiert (ST42, ST48), mit Begründung im Namen.

## Fehlerfrei vor Fehlzeilen (Karte #523, 07.12.2026)

- **Eine Variante mehr proben, als man vorhat.** Geplant war „nur gegen eine doppelt so lange Folge“; der Mutant
  ohne Faktor (Suche nach einem festen Fall) zeigte, dass die einfachere Regel fünfmal so viele Gewinne bringt. Wer
  einen Mutanten mit dem Prüfstand gegen die Arbeitsfassung fährt, findet so nebenbei bessere Regeln.
- **„Kein Unterschied in 180 000 Fällen“ beweist kein Überflüssigsein.** Der alte Schutz aus #522 sah in drei
  Generatoren überflüssig aus und wurde gestrichen; der Verify fand in Folgen und dann als feste Szene den Fall, den
  er noch trägt (Leerraum, Fehlzeilen nur unter dem Zeiger). Code nur streichen, wenn man den Grund kennt, warum er
  nichts mehr tut, nicht nur die Zahl.
- **„Fehlerfrei“ ist eine Mehrheitsaussage.** Ein Rollbalken weicht beim wahren Versatz in jeder Zeile ab; kommt eine
  schmale wechselnde Stelle dazu, kippt die Zeile, während ein im Raster verschobener falscher Versatz passt
  (F-1633). Generatoren brauchen deshalb Wiederholseiten mit Rollbalken plus wechselnde Teilbreiten-Stellen.
- Prüfstand (lokal unter `tmp/`, nicht im Repo; Karte #526 macht ihn bei Bedarf zum Werkzeug) `tmp/s17/p523/stand/` (`sync.sh`: alt = HEAD, neu = Arbeitsfassung; `bin/vp`, `bin/vf`, `bin/folge`;
  Varianten in die Slots `qa/`, `quo/` legen und `-a neu -b qa` vergleichen); Verify-Generator in
  `tmp/s17/verify-523/` (`szene/`, `paar/`, `folge/`, `suche/`).

## Grenze F-1633 akzeptiert (Karte #528, 08.12.2026)

- **Eine Szene von Hand ist kein Generator.** Die Variante, die die Szene des Befunds löste (weniger Bandfehler über
  die ganze Überlappung schlagen den fehlerfreien Besten), gewann im Generator, aus dem der Befund stammt, keinen
  einzigen Fall. Vor jeder Regel prüfen, ob der Mechanismus der Handszene auch der der Generatorfälle ist: die
  Rückschritte des Generators einzeln mit `-fall N` ansehen, nicht nur die Szene.
- **Den Zweig treffen, in dem der Fall entschieden wird.** Die erste Fassung saß im Fehlzeilen-Vergleich außerhalb der
  Toleranz. Laut Befund lag der Fall innerhalb der Toleranz und wurde von der Regel aus #523 gesperrt. Ein Protokoll
  des Kandidaten (Prüfstand, `-fall N`) sagt, welcher `case` greift.
- Die Szene des Befunds steht als `TestF1633GrenzeBekannt` in `internal/stitch/liste_uhr_test.go`. Die Varianten
  lagen lokal (nicht versioniert) als Erzeuger (Python-Einzeiler über `internal/stitch/stitch.go`) in `tmp/s17/p523/stand/v2.py`
  und `v3.py`; sie schreiben in die Slots `qa/` (Prüfstand) und `nachmb/` (Verify #523).

## Probe im virtuellen KWin (Karte #504, 07.12.2026)

- `scripts/drehbuecher/scroll-504.sh` (Aufruf im Kopf): Rollfläche 600×800 mit 4000 Zeilen, Ergebnis Pixel für Pixel
  gegen die Seite. Erster Lauf: a (Schnapp rollt über fake_input, 16 Schritte) und c (Esc nach 3 s, 890 Zeilen)
  gleich der Seite; b (Selbstrollen) begann 270 Zeilen zu tief, weil die Fernbedienung rollte, bevor Schnapp sein
  erstes Bild hatte — ein Fehler der Probe, nicht des Zusammensetzens. Das Skript wartet seitdem auf die Hinweiszeile
  (Muster `RemoteDesktop`, sie kommt übersetzt: ein englisches Muster wartete 20 s, und Schnapp legte nach 10 s ohne
  Rollen richtig nichts ab). Danach alle drei gleich der Seite.
- **Tastaturfokus (F-1618):** Die Fläche meldet „tastatur an/weg“. Schon das Overlay der Bereichswahl nimmt der Seite
  den Fokus; er kommt kurz zurück, die Plakette nimmt ihn für den ganzen Lauf und gibt ihn am Ende zurück. Was auf
  Fokusverlust reagiert (Menüs, Tooltips), hat also schon bei der Bereichswahl reagiert; die exklusive Tastatur der
  Plakette ändert daran nichts, sie hält Esc bei Schnapp. KWin ehrt `exclusive` auf der Ebene overlay (Esc kam an).
- Nach der Sitzungs-QA (Fernsteuerung vor der Bereichswahl, Wartezeit nach dem Dialog, Countdown-Hinweis) erneut
  gefahren, 07.12.2026 abends: a, b, c gleich der Seite bzw. ihrem Anfang (c: 1010 Zeilen nach 3 Schritten).
- Was die Probe nicht zeigt: echtes Portal (Dialog, Token), echte Programme mit eigenem Verhalten beim Rollen
  (verzögertes Nachladen, feste Kopfzeilen) — das bleibt Echtprobe (F-1619, Karte #519).

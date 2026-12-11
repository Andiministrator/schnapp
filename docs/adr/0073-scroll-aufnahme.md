# ADR-0073: Lange Seiten aufnehmen — Schnapp rollt selbst (Scroll-Aufnahme)

## Status
Akzeptiert (Claude Opus 5.5, 06.12.2026, Karte #488 in Sprint 17; Entscheidung Andi 06.12.2026: „Weg b — Schnapp
rollt selbst“, Rückfall Weg a; „arbeite selbstständig und ziehe selbstständig karten“). Ergänzt ADR-0007
(Aufnahmeschicht), ADR-0017 (Aufnahmearten), ADR-0023 (Stauchen und Naht) und ADR-0008 (Dokument).

## Kontext
Lange Webseiten, Chatverläufe oder Listen passen nicht auf einen Bildschirm. Unter Wayland gibt es kein Programm-API,
um ein fremdes Fenster zu rollen oder seinen ganzen Inhalt zu lesen. Spectacle kann es nicht (KDE-Bug 450719 offen),
Flameshot auch nicht. wayscrollshot (MIT) nimmt unter KDE über KWin auf und setzt zusammen, **rollen muss der Nutzer
selbst**; es vergleicht acht schmale Bänder, lässt fast unveränderte Bänder (feste Seitenleisten) beim Abgleich weg und
wiederholt oben oder unten gleich bleibende Zeilen (fester Kopf, feste Fußzeile) nicht. Quellen:
`knowledge/sources-visited.md` (06.12.2026), `knowledge/topics/scroll-aufnahme.md`.

Das Desktop-Portal `org.freedesktop.portal.RemoteDesktop` (Version 2) erlaubt eine Sitzung **nur für den Zeiger**
(`SelectDevices` mit `types` = 2, ohne ScreenCast-Quelle) und darin `NotifyPointerAxisDiscrete` (Achse 0 = senkrecht,
`steps`), `NotifyPointerAxis` (dx, dy, Option `finish`) und relative Bewegung `NotifyPointerMotion`; absolute Bewegung
braucht einen PipeWire-Stream und fällt aus. `Start` zeigt einen Freigabedialog. Mit `persist_mode` = 2 und dem
`restore_token` aus der Antwort von `Start` entfällt der Dialog beim nächsten Mal; das Token gilt **einmal**, jede
Antwort bringt ein neues. Unter KDE gab es Fehler mit der Persistenz (Bugs 480235 behoben, 490988 und 480432 offen).

## Entscheidung
1. **Neue Aufnahmeart „Scrolling capture“** (Menü/Bereich, Kommandozeile `--scroll`, Desktop-Aktion): erst den Bereich
   wählen wie bei `--region`, dann rollt Schnapp den Inhalt unter dem Bereich und setzt ihn zu einem Bild zusammen. Das
   Ergebnis ist eine gewöhnliche Aufnahme (Original im Dokument, Bibliothek, Editor).
2. **Rollen über das RemoteDesktop-Portal, nur Zeiger:** Sitzung mit `types` = 2, `persist_mode` = 2; das Token liegt in
   `$XDG_STATE_HOME/schnapp/remote-desktop-token` (0600) und wird nach jedem `Start` ersetzt. Vor dem Rollen bewegt
   Schnapp den Zeiger relativ in die Mitte des Bereichs (vom Ende der Auswahl aus, logische Pixel), dann je Schritt
   `NotifyPointerAxisDiscrete` senkrecht. Nie Tastatur, nie Klicks; die Sitzung endet mit der Aufnahme (`Close`).
   Einstellung `[capture] scroll-input = portal | manual` (Voreinstellung `portal`). Gewährt das Portal mehr als den
   Zeiger (etwa aus einem alten Token auch die Tastatur), nimmt Schnapp die Sitzung nicht an (`ErrZuVielFreigabe`,
   Kritik B-4). Mausbewegung, Hover, verbrauchtes Token, Ende der Sitzung und Abbruch statt Bruch: Nachtrag 1.
3. **Rückfall Weg a (Nutzer rollt selbst):** verweigert der Nutzer den Dialog, fehlt das Portal oder steht
   `scroll-input = manual`, nimmt Schnapp den Bereich in kurzen Abständen auf (250 ms) und hängt neue Zeilen an, während
   der Nutzer rollt; Ende über die Plakette (Klick) oder nach 2 s ohne neue Zeilen. Einzelheiten (10 s vor den ersten
   Zeilen, Ablehnung ohne Rollen, zu weit gerollt): Nachtrag 6.
4. **Takt:** nach jedem Rollschritt aufnehmen, bis zwei Bilder hintereinander gleich sind (Inhalt steht, sanftes Rollen
   und Nachladen abgewartet; höchstens 1,5 s je Schritt). Schrittweite anpassen: Ziel ist ein Versatz von 30 bis 70 %
   der Bereichshöhe. Begonnen wird mit einer Stufe; liegt der gemessene Versatz darunter, nimmt der nächste Schritt
   mehr Stufen, liegt er darüber, weniger. Ein Schritt ohne gefundene Überlappung lässt sich nicht wiederholen (der
   Inhalt ist schon weiter) und beendet die Aufnahme mit Hinweis (Punkt 6).
5. **Ende:** Das Bild ändert sich nach einem Schritt nicht mehr (Seitenende), der Nutzer klickt die Plakette oder
   drückt Esc, oder eine Grenze greift: Höhe `document.MaxSeite` (32 768 px), Pixel `document.MaxPixel`, höchstens 200
   Schritte. Die Plakette (wie die des Countdowns, `internal/countdown`, ADR-0042 Nachtrag 3; nie im Bild) zeigt die bisherige Höhe.
6. **Zusammensetzen** in einem eigenen Paket ohne Gio (`internal/stitch`): Zeilen je Bild als Hashes über acht Bänder;
   Bänder, in denen sich weniger als 5 % der Zeilen geändert haben, zählen nicht (feste Seitenleisten, Hover); oben und
   unten gleich bleibende Zeilen sind Kopf und Fußzeile des Paars — der Kopf bleibt nur im ersten Bild, die Fußzeile nur
   im letzten. Der Versatz braucht eine zusammenhängende Übereinstimmung von mindestens 24 Zeilen und der halben
   Überlappung (sonst „keine Überlappung“ → Abbruch mit Hinweis, das bisherige Bild bleibt). Einzelheiten und Auswahl
   unter mehreren passenden Versätzen: Nachtrag 1. Nur senkrecht, nur nach unten.
7. **Aufnahme der Einzelbilder** über die Aufnahmeschicht (KWin ScreenShot2/3, ohne Mauszeiger), immer derselbe
   Bereich in Originalauflösung; das eigene Overlay ist dabei nicht sichtbar, die Plakette liegt außerhalb des Bereichs
   oder wird vor jeder Aufnahme ausgeblendet. Der Auslöseton (ADR-0066) klingt einmal am Ende.
8. **Proben:** `internal/stitch` mit synthetischen Bildern (fester Kopf, feste Seitenleiste, Ende, keine Überlappung,
   Wiederholmuster). Rollen im virtuellen KWin über `org_kde_kwin_fake_input` nur im Probe-Bau (Build-Tag `probe`, nie
   ausgeliefert); das Portal selbst und echte Programme (Browser) prüft Andi.

## Folgen
- Schnapp kann lange Seiten aufnehmen, ohne Erweiterung im Browser und ohne Headless-Browser.
- Einmal Freigabe im Portal-Dialog („Fernsteuerung“ — der Dialog klingt größer, als die Nutzung ist; die Oberfläche
  sagt vorher, dass nur gerollt wird).
- Grenzen: bewegte Inhalte (Videos, Animationen) und Elemente, die beim Rollen ihre Form ändern, erzeugen Brüche;
  schwebende Elemente mitten im Bereich (Chat-Knopf) wiederholen sich; Seiten mit unendlichem Nachladen enden an der
  Grenze aus Punkt 5.
- Umsetzung in Karten: Zusammensetzen (`internal/stitch`), Portal-Sitzung mit Token, Ablauf und Oberfläche samt
  Kommandozeile, Rückfall Weg a, Probe mit fake_input.

## Nachtrag 1 (07.12.2026, Karte #507, F-1591 bis F-1593): Toleranz beim Zusammensetzen, Schärfungen für den Ablauf

Entschieden von Claude (Andi: „arbeite selbstständig“), nach der Kritik zum Abschluss von Sprint 16 (B-2, B-3, B-9,
B-12): Der genaue Abgleich brach an üblichen Inhalten ab (Rollbalken, ein geändertes Pixel, ein später erscheinender
Kopf), und Leerraum im ersten Paar wurde zu festem Kopf oder Fuß.

1. **Zeile passt bei Mehrheit:** Eine Zeile passt, wenn mehr als die Hälfte der bewegten Bänder übereinstimmt. Ein
   Rollbalken oder ein Hover-Pixel im Band kippt sie nicht.
2. **Bewegt erst ab 5 %:** Ein Band zählt nur als bewegt, wenn sich mindestens 5 % der Bildhöhe darin geändert haben.
   Eine blinkende Textmarke oder ein Hover-Effekt verhindert so auch das Ende nicht.
3. **Längste zusammenhängende Übereinstimmung:** Ein Versatz passt, wenn die längste Folge passender Zeilen mindestens 24
   Zeilen und die Hälfte der Überlappung deckt. Fehlzeilen oben (Kopf erscheint später) und unten (Fußzeile wechselt)
   sind damit erlaubt; Leerraum, der nur stellenweise auf Leerraum trifft, reicht nicht.
4. **Auswahl** (geschärft in Nachtrag 3): Mit Vermutung (Rollweite aus dem Takt, Punkt 4) gilt unter den passenden Versätzen der ihr nächste —
   bei Wiederholmustern und ganz leerer Überlappung ist nur sie eindeutig. Ohne Vermutung gilt der mit den wenigsten
   Fehlzeilen (Überlappung ohne die längste Folge), dann die längere Folge, dann der kleinere Versatz. „Längste
   Übereinstimmung“ in Punkt 6 der ursprünglichen Fassung war ungenau: Bei großem Leerraum hat ein falscher Versatz die
   längere Folge, aber mit Brüchen.
5. **Ränder je Paar:** Kopf und Fußzeile begrenzen nur den Abgleich ihres Paars. Das Ergebnis nimmt den Kopf aus dem
   ersten Bild und die Fußzeile des jüngsten Paars aus dem letzten; wächst die Fußzeile (erscheint sie erst später),
   gehen die entsprechenden Zeilen aus dem Körper zurück in die Fußzeile, schrumpft sie, kommen die Zeilen aus dem
   letzten Bild in den Körper. Leerraum, der in einem Paar wie ein Rand aussieht, sperrt so keine späteren Schritte. Ein
   Rand lässt zwischen sich Platz für 24 Zeilen plus die vermutete Rollweite.
6. **Abbruch statt Bruch:** Ohne gefundene Überlappung endet die Aufnahme mit Hinweis, das bisherige Bild bleibt. Ein
   Weitermachen mit sichtbarem Bruch (neues Bild ohne Überlappung angehängt) hätte Inhalt doppelt oder lückenhaft und
   sähe aus wie ein Erfolg; mit der Toleranz ist der Abbruch selten, und Weg a (Punkt 3) bleibt für schwierige Seiten.
7. **Mausbewegung während der Aufnahme:** Das Portal kennt nur relative Bewegung, Schnapp weiß nach einer Bewegung des
   Nutzers nicht, wo der Zeiger steht. Die Plakette sagt „Maus nicht bewegen, Klick oder Esc beendet“ (überholt durch Nachtrag 4: Der Satz steht im Overlay der Bereichswahl, nicht auf der Plakette) (Esc beendet und legt das Bisherige ab). Rollt danach ein anderes
   Fenster, bleibt der Bereich gleich, und die Aufnahme endet regulär (Punkt 5); rollt der Bereich trotzdem, ist das
   Ergebnis gültig.
8. **Hover durch den Zeiger in der Mitte:** Der Zeiger steht zum Rollen in der Mitte des Bereichs und ist auf den
   Bildern nicht zu sehen (Punkt 7); kleine Hover-Effekte dort fängt die Toleranz (1 bis 3). Eine über die ganze
   Breite hervorgehobene Zeile (Listen, Tabellen) teilt die Überlappung und bricht kleine Versätze ab (Kritik K-B3,
   F-1620 — für eine Hover-Zeile im Zeigerband behoben mit Nachtrag 5 Punkt 1, Rest F-1625). Große Hover-Flächen (Tooltips)
   können Brüche erzeugen — eine Grenze wie die bewegten Inhalte unter „Folgen“.
9. **Verbrauchtes Token:** Das `restore_token` gilt einmal. Der Ablauf leert die Token-Datei vor `Start`
   (`SchreibeFernToken` mit leerem Token) und schreibt nach einem erfolgreichen `Start` das neue; scheitert `Start` oder
   lehnt der Nutzer ab, liegt kein verbrauchtes Token mehr herum.
10. **Ende der Sitzung:** Schließt das Portal die Sitzung (`Session.Closed`, etwa weil der Nutzer die Freigabe
    widerruft) oder scheitert `Rolle`, endet die Aufnahme wie am Seitenende mit dem bisherigen Bild und einem Hinweis,
    nicht mit einem Fehler ohne Ergebnis. Umsetzung (Karte #502): ohne eigenes Abo auf `Session.Closed` — ein
    `Notify*` auf eine geschlossene Sitzung scheitert (Ende „Rollen gescheitert“) oder wirkt nicht (das Bild bleibt
    gleich, Ende „Seitenende“); beides behält das bisherige Bild.

## Nachtrag 2 (07.12.2026, Karte #502): Plakette, Kommandozeile, Desktop-Aktion

1. **Plakette** (`countdown.ZeigeScroll`) ohne Rahmen: Das Band des Countdowns läge an den Kanten des Ausgangs im
   Bereich. Sie steht außerhalb des Bereichs, mit mindestens 2 dp Abstand, und wird bei Platzmangel bis auf 64 dp
   kleiner. Nur wenn der Bereich fast den ganzen Monitor deckt, steht sie in der Ecke mit dem geringsten Überlapp und
   wird vor jeder Aufnahme verborgen. Für Esc nimmt sie die Tastatur exklusiv; der Countdown bleibt ohne Tastaturfokus
   (Wirkung auf das gerollte Fenster: F-1618). Den Hinweistext aus Nachtrag 1 Punkt 7 kann sie noch nicht zeigen
   (F-1617; gelöst im Overlay, Nachtrag 4).
2. **Kommandozeile** `--scroll` ist eine Aufnahme wie `--region` (`--no-editor`, `--delay` mit Countdown über dem
   Bereich, `--output`, `--json`); `--cursor` gilt nicht, die Einzelbilder sind immer ohne Mauszeiger. Desktop-Aktion
   „Scrolling Capture“ / „Lange Seite aufnehmen“. Exit 3, wenn der Nutzer die Freigabe im Portal verweigert (noch ohne
   Rückfall auf Weg a, Karte #503; überholt durch Nachtrag 6 Punkt 5).
3. **Der Takt** liegt Gio-frei in `internal/scroll`; Aufnahme, Rollen und Plakette kommen über Schnittstellen, im
   Probe-Bau später fake_input statt Portal (Karte #504).

## Nachtrag 3 (07.12.2026, Sitzungs-QA, Kritik B): Auswahl des Versatzes und Takt geschärft

1. **Güte vor Vermutung:** Unter den passenden Versätzen entscheiden zuerst die Fehlzeilen (tatsächlich abweichende
   Zeilen, absolut verglichen; gleich gut, wenn sie sich um höchstens 5 % der größeren Überlappung, mindestens zwei
   Zeilen, unterscheiden — nach dem Verify V-1/V-2: ein spät erscheinender Kopf kostet jeden Versatz gleich viele
   Zeilen), erst bei gleicher Güte die Vermutung (seit Nachtrag 5 davor noch Bandfehler und Inhalt vor Leerraum) — am Seitenende rollt der
   letzte Schritt weniger als vermutet, und ein über Leerraum halb passender Versatz nahe der Vermutung lieferte
   doppelte Zeilen (K-B4). Danach die Wertung „Folge minus zehn je Fehlzeile“ (eine kurze Überlappung aus Leerraum
   verliert gegen den wahren Versatz mit einer gestörten Zeile, K-B6), dann der kleinere Versatz.
2. **Fußzeile schrumpft:** Die Zeilen bis zum Kopf des Paars kommen aus dem letzten Bild, nie der feste Kopf des neuen
   Bilds (K-B1).
3. **Takt:** Die Rasten wachsen je Schritt höchstens auf das Doppelte (K-B7); die Fernsteuerung schließt direkt nach dem
   Lauf, vor dem Ablegen.
4. **Grenzen (Verify V-3, W-1 bis W-3, F-1623):** Passt nahe einer zu großen Vermutung (Seitenende) eine kurze
   Überlappung fast nur aus Leerraum, gilt sie innerhalb der Toleranz als gleich gut und gewinnt über die Vermutung;
   der Inhalt steht dann doppelt. Ohne Vermutung stimmt es. Die Toleranz misst sich an der größeren Überlappung; die
   kleinere würde einen Teil dieser Fälle retten (Probe des Verify), braucht aber eine eigene Prüfung. „Gleich gut“
   gilt nur gegen den laufenden Besten (nicht transitiv). Karte #520.
5. **Offen mit Karte:** Zeiger nach Portal-Dialog oder Countdown nicht mehr am Loslass-Punkt (F-1619), Hover-Zeile in
   der Mitte (F-1620), Mehrheit der Bänder bei Wiederholmuster (F-1621) und Tests für `cmd/schnapp/scroll.go` (F-1622).
   Die Einstellung `[capture] scroll-input` aus Punkt 2 kam mit dem Rückfall Weg a (Karte #503, Nachtrag 6). F-1620, F-1621 und
   F-1623 (reiner Leerraum) sind mit Nachtrag 5 behoben (F-1620 nur für Hover im Band, Rest F-1625).


## Nachtrag 4 (07.12.2026, Karte #518, F-1617): Hinweis „Maus nicht bewegen“ im Overlay statt auf der Plakette

Entschieden von Claude (Andi: „mach selbstständig weiter“). Nachtrag 1 Punkt 7 sah den Satz auf der Plakette vor.
Dort passt er nicht: Die Plakette ist quadratisch, 64 bis 144 dp, und zeichnet Ziffern als Striche ohne Schrift; ein
breites Schild bräuchte eine eigene Lage-Rechnung außerhalb des Bereichs. Eine Desktop-Benachrichtigung schied aus,
weil Schnapp ihre Lage nicht kennt — sie läge womöglich im Bereich und stünde dann in jedem Einzelbild.

1. **Ort:** Das Overlay der Bereichswahl hat einen eigenen Modus `selection.ModusScroll` (wählt wie `ModusBereich`)
   und zeigt unter der Bedienhilfe ein zweites Schild „While scrolling, do not move the mouse. Click the badge or press
   Esc to stop.“ Der Hinweis steht damit vor der ersten Aufnahme da, nie im Bild.
2. **Die Plakette** bleibt bei Höhe und Pfeil; Klick und Esc beenden wie bisher. (Beim Selbstrollen Maus statt Pfeil,
   Nachtrag 6 Punkt 2.)

## Nachtrag 5 (07.12.2026, Karte #520, F-1620, F-1621, F-1623): Zeiger, Bandfehler, Leerraum

Entschieden von Claude (Andi: „mach selbstständig weiter“). Jede Regel ist gegen die vorige Fassung auf denselben
Fällen geprüft (Zufallsprobe: Seiten aus Text, Leerraum und Wiederholmustern, fester und später Kopf, Rollbalken,
Hover-Zeile, Vermutungen richtig, daneben und zu groß; 60 000 Fälle mit drei Saaten: rund 2300 Treffer mehr je
20 000, fünf Rückschritte, alle bei Bildern unter 160 Zeilen). Diese Zahlen gelten nur für den Generator des Autors:
Dort ist jede Textzeile eindeutig, der Rollbalken je Zeile verschieden und die Hover-Zeile immer im Band. Der Verify
(Claude Fable 5.2, eigener Generator mit Prosa, Listen, echtem Rollbalken, Seitenleiste, vier Hover-Arten und Folgen
aus mehreren Schritten) fand je 60 000 Fälle 1679 Gewinne gegen 369 Rückschritte, 261 davon bei mindestens 160
Zeilen; im Mehrschritt-Kreislauf 247 gegen 34 je 3000 Folgen. Als Test bleibt der Generator mit fester Saat und
Untergrenze je Familie (`internal/stitch/zufallsprobe_test.go`).

1. **Zeilen unter dem Zeiger** (`Zusammensetzer.Ausblenden`, `scroll.Takt.ZeigerVon/ZeigerBis`): Der Ablauf kennt die
   Zeigerzeile (Mitte des Bereichs, sofern der Zeiger dorthin bewegt wurde) und nennt ±40 logische Pixel um sie,
   je Seite höchstens ein Achtel der Bildhöhe, das Band also höchstens ein Viertel (`zeigerBand` in
   `cmd/schnapp/scroll.go`). Eine abweichende Zeile dort bricht die
   Folge nicht, zählt aber als Fehlzeile; eine passende zählt wie jede. Für bewegte Bänder und das Seitenende zählen
   die Zeilen mit — bewegt sich nur dort Inhalt, rollt die Seite noch. Verworfen: die Zeilen ganz ausnehmen (kleinen
   Bereichen bleibt zu wenig Vergleich) und abweichende Zeilen nicht als Fehler zählen (falsche Versätze, deren
   Abweichungen zufällig unter dem Zeiger liegen, gewannen). Ist der Zeiger unbekannt (Enter), wird nichts
   ausgeblendet.
2. **Bandfehler:** Nach der Güte und vor der Vermutung zählen die abweichenden Bänder je passender Zeile; zwei Bänder
   je Zeile mehr machen einen Versatz schlechter (`mehrBaender`, `BaenderMehr`). Ein Wiederholmuster in fünf oder
   sechs von acht Bändern passt so nicht mehr beim falschen Versatz. Eins wäre zu streng: Ein Rollbalken weicht beim
   wahren Versatz in jeder Zeile in einem Band ab. Absolute Zahlen (statt je Zeile) begünstigten kurze Überlappungen.
3. **Leerraum:** Sind alle passenden Zeilen eines Versatzes gleich — gleich wie beim Abgleich, also in der Mehrheit der
   bewegten Bänder (nach Verify V-1, F-1624: der volle Zeilen-Hash machte eine Rollbalken-Daumenkante oder eine kurze
   Zeile in drei Bändern zu „Inhalt“) —, sagt seine Überlappung nichts; bei
   gleicher Güte gewinnt er nicht über die Vermutung gegen einen Versatz mit Inhalt. Damit greift die Grenze aus
   Nachtrag 3 Punkt 4 nicht mehr für reinen Leerraum. Sind beide Überlappungen nur Leerraum, entscheidet weiter die
   Vermutung. Verworfen: die Toleranz an der kleineren Überlappung messen (in der Probe schlechter, wie die
   Widerlegungsbedingung von F-1623 vorhersagte) und eine Auswahl in zwei Durchgängen gegen den besten statt den
   laufenden Kandidaten (ohne Gewinn, ein Nachbar mit 13 Fehlzeilen mehr blieb „gleich gut“).
4. **Grenzen:** Eine kurze Überlappung, die fast nur Leerraum trifft (ein, zwei Zeilen Text über die Mehrheit der
   Bänder), zählt als Inhalt; nahe einer zu großen Vermutung kann sie weiter gewinnen. Der paarweise Vergleich gegen
   den laufenden Besten bleibt nicht transitiv; über weniger Bandfehler kann ein kurzer Versatz mit mehr Fehlzeilen
   innerhalb der Toleranz gewinnen (Verify V-4, F-1626). Das Zeigerband wirkt bei jedem Lauf mit bekanntem Zeiger,
   auch ohne Hover, und ist bis zu zweimal so breit nachsichtig; das kostet Fälle ohne Hover, und eine Hover-Fläche
   höher als das Band bleibt ungeschützt (Verify V-2, F-1625). F-1620 ist damit für eine Hover-Zeile im Band
   behoben, für höhere gemildert.

## Nachtrag 6 (07.12.2026, Karte #503): Rückfall Weg a — der Nutzer rollt selbst

Entschieden von Claude (Andi: „mach selbstständig weiter“), Umsetzung von Punkt 3.

1. **Wann:** `[capture] scroll-input = manual` (Einstellungen → Capture → „Scrolling capture“: „Schnapp scrolls“ /
   „I scroll myself“), oder der Nutzer lehnt den Dialog der Fernsteuerung ab (`portal.ErrAbgebrochen`), oder das Portal
   gewährt keinen Zeiger (`portal.ErrKeinZeiger`, der Sache nach eine Ablehnung; nach der Sitzungs-QA, Kritik K-4),
   oder das Portal fehlt (`portal.ErrKeinPortal`, auch ein Bau ohne Fernsteuerung). Gewährt das Portal mehr als den Zeiger (`ErrZuVielFreigabe`), bleibt es beim Fehler
   mit dem Rat, die Freigabe zu widerrufen — das ist ein Zustand, den der Nutzer bereinigen soll, kein Wunsch nach
   Selbstrollen. Für das Archiv der Einstellungen ist der Schlüssel unbedenklich: Die Fernsteuerung gibt erst der
   Dialog des Desktops frei.
2. **Hinweis:** Mit `manual` sagt das Overlay schon bei der Bereichswahl „Then scroll the page yourself, slowly. Click
   the badge or press Esc to stop.“ (`selection.ModusScrollSelbst`). Nach einer Ablehnung kennt Schnapp den Weg erst
   nach der Wahl; dann zeigt nur die Plakette ihn: eine Maus mit Rad statt des Pfeils (`countdown.Optionen.Selbst`,
   `ScrollPlaketteSelbst`), dazu eine Zeile auf stderr. Keine Desktop-Benachrichtigung: Schnapp kennt ihre Lage nicht,
   sie stünde womöglich im Bereich und damit in jedem Einzelbild.
3. **Takt** (`scroll.LaufeSelbst`): alle 250 ms aufnehmen (`Takt.SelbstAbstand`); ein Bild gleich dem zuletzt
   aufgenommenen bringt nichts; sonst ohne Vermutung anhängen (der Nutzer rollt unterschiedlich weit) und ohne
   Zeigerzeilen (der Zeiger ist der des Nutzers). Ende nach 2 s ohne neue Zeilen (`Takt.SelbstRuhe`, Ende
   `Stillstand`), vor den ersten neuen Zeilen nach 10 s (`Takt.SelbstStart`, Zeit zum Ansetzen nach einem Dialog), per
   Plakette, Esc, Kontext oder an den Grenzen. `MaxSchritte` gilt nicht, die Höhe begrenzt. Ein Bild, das sich nur in
   Kopf, Fußzeile oder einzelnen Pixeln ändert (Textmarke), bringt keine neuen Zeilen und hält den Lauf nicht am Leben.
   Passt vor dem ersten Schritt ein Bild nicht zum ersten, wird neu geankert (Kritik K-5): Ein vorübergehender Inhalt
   des ersten Bilds (ein ausblendender Dialog) bleibt so nicht der Anker, und wer zu Beginn zu weit rollt, fängt dort
   an. Selbst gerollt wird mit Mausrad oder Touchpad; die Tastatur hat die Plakette (für Esc), Bild-ab und Pfeiltasten
   gehen also nicht an die Seite (Kritik K-6, F-1618).
4. **Zu schnell gerollt:** Findet ein Bild keine Überlappung mit dem zuletzt angehängten, bleibt das Ergebnis, und der
   Lauf wartet weiter — rollt der Nutzer ein Stück zurück, passt ein späteres Bild wieder. Beim ersten Verlust nach
   einem Schritt beginnt die Ruhe neu (Zeit zum Zurückrollen); ein Bild deckungsgleich mit dem zuletzt angehängten
   hebt den Verlust auf (Kritik K-2). Läuft die Ruhe im Verlust ab, endet er mit `KeineUeberlappung` und dem neutralen
   Hinweis „auf einmal zu weit gerollt, oder der Inhalt bewegte sich“ — auch Hochrollen am Ende oder eine Animation
   führen dorthin, das Ergebnis bleibt.
5. **Exit-Code** (geschärft nach der Sitzungs-QA, Kritik K-1): Nach einer Ablehnung (oder ohne Portal) führt der
   Rückfall zur Aufnahme, wenn der Nutzer rollt; dann gilt Exit 0 wie bei jeder Aufnahme. Rollt er nicht (kein Schritt,
   Ende durch Ruhe, Esc oder Plakette), wird nichts abgelegt: „Nothing was scrolled, so nothing was captured.“ und
   Exit 3 wie vor dem Rückfall — eine Ablehnung ohne Rollen ist ein Abbruch. Mit eingestelltem `manual` bleibt das
   Ergebnis aus einem Bild (der Nutzer hat das Selbstrollen gewählt). Der Overlay-Hinweis steht nach einer Ablehnung
   noch auf „Maus nicht bewegen“ (der Weg ist erst nach der Wahl bekannt); den Wechsel zeigt die Plakette.

## Nachtrag 7 (07.12.2026, Karte #522, F-1625, F-1626): Bandfehler gegen einen fehlerfreien Versatz, Zeigerband bleibt

Entschieden von Claude (Andi: „arbeite selbstständig“), geprüft mit drei Generatoren: dem des Autors, dem des Verify
#520 und einem Gegen-Generator des Verify #522 (beide Claude Fable 5.2: Prosa, Listen, Leisten, Hover-Arten,
hervorgehobene Listeneinträge, Folgen aus mehreren Schritten). Die Zahlen gelten nur für diese Generatoren.

1. **Bandfehler (F-1626):** Über weniger Bandfehler (Nachtrag 5 Punkt 2) gewinnt ein Versatz aus Leerraum mit
   Fehlzeilen nicht mehr gegen einen fehlerfreien laufenden Besten; er fällt zu Leerraum, Vermutung und Wertung durch.
   Ein Versatz mit Inhalt oder ohne Fehlzeilen gewinnt wie vorher. Gegen die Fassung davor je 3 × 20 000 Paare und
   Folgen: 6 Gewinne, 1 Rückschritt (Gegen-Generator), Folgen +1. Verworfen, je gegen die Fassung davor: der Schutz
   auch gegen Inhalt (Listen mit hervorgehobenem Eintrag unter dem Zeiger: 24 Rückschritte je 3 × 6000 Paare im
   Gegen-Generator, Verify #522 V-1), ohne „mit Fehlzeilen“ (8 Rückschritte je 3 × 20 000 im Generator des Verify #520),
   Vergleich über eine Fehlquote mit 5 Prozentpunkten Spielraum (dort 2 statt 10 Gewinne je 5 × 20 000), über absolute
   Fehlzeilen oder nur außerhalb des Zeigerbands (Rückschritte beim Hover, der über das Band ragt), Schutz in beiden
   Richtungen (ohne Wirkung). Grenze: Liegt die Vermutung über dem wahren Versatz und trägt die kurze Überlappung Inhalt, gewinnt der
   kurze weiter über die Vermutung, wie vorher (Verify #522 V-2, F-1632). *Seit Nachtrag 9 behoben.*
2. **Zeigerband (F-1625):** bleibt bei jedem Lauf mit bekanntem Zeiger. Die Zeilen nur in einem zweiten Durchgang
   auszublenden (wenn ohne sie kein Versatz passt), verlor in Folgen 67 Fälle und gewann 40 je 6000, im Generator des
   Autors 205 gegen 8 je 40 000; nur der Generator des Verify #520 gewann (140 gegen 104). Die Widerlegungsbedingung
   des Befunds trifft zu; F-1625 ist akzeptiert.

## Nachtrag 8 (07.12.2026, Karte #519, F-1619): Fernsteuerung vor der Bereichswahl, Zeiger nach dem Countdown

Entschieden von Claude (Andi: „arbeite selbstständig“), nach der Sitzungs-QA (Kritik K-B2).

1. **Reihenfolge:** Die Portal-Sitzung startet vor der Aufnahme der Monitore für die Bereichswahl
   (`starteRollen` in `cmd/schnapp/scroll.go`, aufgerufen in `aufnehmen`). Der Freigabedialog kommt damit vor der
   Wahl; der Zeiger steht beim Loslassen dort, von wo `Bewege` rechnet. Nach dem Start und nach einer Ablehnung wartet
   Schnapp 300 ms (`nachDialog`), damit der ausblendende Dialog nicht im eingefrorenen Bild steht — auch wenn ein
   gespeichertes Token den Dialog erspart (300 ms gegen die Sekunden des Rollens; Sitzungs-QA, Kritik A-2). Esc in der
   Bereichswahl und jeder Fehler danach schließen die Sitzung. Der Weg zum Rollen steht so vor dem Overlay fest: Nach
   einer Ablehnung oder ohne Portal zeigt schon das Overlay „selbst rollen“ (ersetzt Nachtrag 6 Punkt 2 Satz 2 und den
   letzten Satz von Punkt 5).
2. **Countdown:** Mit `--delay` gilt der Loslass-Punkt nach dem Countdown nicht mehr als Ort des Zeigers
   (`ZeigerBekannt` false): Schnapp bewegt den Zeiger nicht und rollt, wo er steht, ohne Zeigerband. Das Overlay sagt es
   dann (`selection.ModusScrollVerzoegert`: „During the countdown, put the pointer over the page, then do not move the
   mouse.“), sonst bliebe der Zeiger am Loslass-Punkt, einer Ecke des Bereichs (Kritik A-3).
3. **Hinweis:** Endet der Lauf schon beim ersten Schritt am Seitenende (nichts bewegte sich), sagt Schnapp es („The
   content did not scroll, so only one image was captured. Is the area over a scrollable page?“) und legt das eine
   Bild ab. Rollt der Nutzer selbst, gilt Nachtrag 6 Punkt 5.
4. **Offen:** Der Echtlauf mit dem Portal-Dialog (Widerlegungsbedingung von F-1619: Die Sitzung vor dem Overlay
   braucht einen zweiten Dialog oder bricht die Persistenz) — Karte #519.

## Nachtrag 9 (07.12.2026, Karte #523, F-1632, F-1633): Fehlerfrei vor Fehlzeilen außerhalb des Zeigerbands

Entschieden von Claude (Andi: „arbeite selbstständig“), geprüft mit vier Generatoren: dem des Autors, dem des Verify
#520, dem Gegen-Generator des Verify #522 und einem neuen des Verify #523 (Claude Fable 5.2: Listen, Gitter, Code,
Prosa, Karten, Leerraum; Hover auch über das Zeigerband hinaus, Tooltip, Animation, Nachladen, Uhr/Zähler,
Textmarke, Rauschen, später und haftender Kopf; Lage „Seitenende mit zu großer Vermutung“; dazu eine gezielt gegen
die Regel gebaute Familie). Die Zahlen gelten nur für diese Generatoren.

1. **Regel (F-1632):** Unter gleich guten Versätzen (Toleranz nach Nachtrag 3) verliert ein Versatz mit Fehlzeilen
   außerhalb des Zeigerbands gegen einen fehlerfreien laufenden Besten — vor Bandfehlern, Leerraum, Vermutung und
   Wertung, ob er Inhalt trägt oder nicht. Beim Kandidaten zählen Fehlzeilen unter dem Zeiger dafür nicht (dort weicht
   auch der wahre ab, hervorgehobener Eintrag); der Beste ist nur geschützt, wenn er ganz fehlerfrei ist, auch unter
   dem Zeiger. Der Schutz aus Nachtrag 7 Punkt 1 bleibt daneben: Leerraum, dessen Fehlzeilen alle
   unter dem Zeiger liegen (Verify #523 V-1, Test `TestLeisteLeerraumFehlzeilenUnterZeiger`).
2. **Probe gegen die Fassung davor:** je 3 × 20 000 Paare — Autor 19 Gewinne/0 Rückschritte, Verify #520 444/6,
   Gegen-Generator #522 91/4; Folgen 3 × 3000 je Generator: 177/0; Verify #523: Paare allgemein 299/7 (Lage
   Seitenende 217/0), gezielt 359/19, Folgen 66/2 und 49/2. Die Gewinne sind meist letzte Schritte, bei denen die
   Vermutung über dem wahren Versatz liegt und ein falscher nahe der Vermutung Fehlzeilen hat.
3. **Verworfen:** die Regel nur gegen eine mehr als doppelt so lange Folge (Verify #520 59/0, Gegen #522 31/1 — ein
   Fünftel der Gewinne); Fehlzeilen unter dem Zeiger mitzählen (bricht die Liste mit hervorgehobenem Eintrag); die
   Regel nicht für den Kandidaten genau auf der Vermutung (Verify #523: etwa so viele Gewinne verloren wie
   Rückschritte gespart, bricht den Fall F-1632); die Gegenrichtung (125/96 und 213/241).
4. **Grenze (F-1633):** „Fehlerfrei“ heißt Mehrheit der bewegten Bänder je Zeile. Auf einer Wiederholseite mit
   Rollbalken oder Leiste kippt beim wahren Versatz eine Zeile, wenn eine schmale, wechselnde Stelle außerhalb des
   Zeigerbands (Uhr, Zähler, Teilbreiten-Hover) drei Bänder trifft; ein im Raster verschobener falscher Versatz bleibt
   fehlerfrei und gewinnt, auch bei genauer Vermutung. Vorher entschied die Vermutung. Im Generator des Verify #523
   7 Rückschritte je 60 000 (gezielt 19), gegenüber 299 und 359 Gewinnen; akzeptiert (Nachtrag 10).

## Nachtrag 10 (08.12.2026, Karte #528, F-1633): Grenze aus Nachtrag 9 Punkt 4 akzeptiert

Entschieden von Claude (Andi: „arbeite selbstständig“), nach der Probe alt gegen neu: je 3 × 20 000 Paare im
Generator des Autors, im fremden Generator (Verify #520), im Gegen-Generator (Verify #522, allgemein und gezielt) und im
Generator des Verify #523 (allgemein und gezielt). Der Zusammensetzer bleibt, wie er ist. Die drei Varianten:

1. **Gleichstand zählt als passend** (eine Zeile, in der genau die Hälfte der bewegten Bänder abweicht): Das ist der
   Mechanismus der Szene, denn Uhr und Rollbalken treffen zusammen vier von acht Bändern. Ergebnis: deutlich
   schlechter, im Gegen-Generator 1348 Rückschritte gegen 149 Gewinne je 20 000. Verworfen.
2. **Weniger Bandfehler über die ganze Überlappung** schlagen beim Fehlzeilen-Vergleich außerhalb der Toleranz:
   Bei Schwelle 2 Bänder je Zeile ändert sich nichts. Bei 1,5 gibt es 6 Rückschritte und keinen Gewinn. Verworfen.
3. **Dasselbe an der Regel aus Nachtrag 9** (F-1632-Fall): Ein Versatz mit Fehlzeilen schlägt einen fehlerfreien
   Besten, wenn über die ganze Überlappung mindestens 1,5 Bänder je Zeile weniger abweichen. Das löst die Szene des
   Befunds, über alle Generatoren aber 6 Rückschritte gegen 4 Gewinne. Im Generator des Verify #523, aus dem F-1633
   stammt, gibt es keinen Gewinn. Bei Schwelle 1 sind es 14 Rückschritte gegen 4 Gewinne. Verworfen.

Die Widerlegungsbedingung des Befunds trifft zu: F-1633 ist akzeptiert. Wieder öffnen, wenn eine echte
Scroll-Aufnahme den Fall zeigt (Wiederholseite, Rollbalken und eine Uhr oder ein Zähler am Rand), dann mit dieser
Seite als Generator. Die Szene hält `internal/stitch/liste_uhr_test.go` fest (`TestF1633GrenzeBekannt`, erwartet
den falschen Versatz 163 statt 203). Prüfstand und Erzeuger der Varianten lagen nur lokal unter `tmp/` (nicht
versioniert); die Varianten sind oben so beschrieben, dass sie sich nachbauen lassen (Kritik 08.12. K-11).

## Nachtrag 11 (08.12.2026, Kritik und Verify zum Abschluss von Sprint 17, F-1636, F-1648)

1. **Frist je Aufruf der Fernsteuerung:** Rollen und Zeiger-Bewegen warten höchstens 5 s (`rollFrist`). Antwortet das
   Portal nicht, endet der Lauf mit „vorzeitig beendet“ und legt das Bild bis dahin ab (Exit 0). Der Aufbau der
   Sitzung vor der Bereichswahl bleibt ohne Frist: Dort wartet ein Dialog auf den Nutzer, die Plakette hält die
   Tastatur noch nicht.
2. **Signale:** SIGTERM, SIGINT und SIGHUP beenden den Lauf wie Esc. Das Bild bis dahin wird abgelegt und sein Pfad
   genannt; der Aufruf endet mit Exit 1 und der Meldung „Interrupted by a signal after … was written completely.“,
   wie bei der Signalwache von `--output` (ADR-0030 Nachtrag 1), damit ein Skript das Signal sieht. Ein Editor öffnet
   sich danach nicht (Sitzungskritik 09.12. K-1, F-1650, Test `TestScrollSignalOhneEditor`). Im Rückfall „selbst
   rollen“ ohne einen gerollten Schritt gilt weiter: nichts abgelegt, Exit 3 (nur im Rückfall; mit
   `[capture] scroll-input = manual` wird auch ohne Schritt abgelegt). Bei `--output` nennt die Meldung den Pfad, wie
   er übergeben wurde, wie die Signalwache (`cmd/schnapp/signalwache.go`); stdout nennt den absoluten (zweiter Verify
   09.12.2026, bewusst gleich). Schon ignorierte Signale (nohup) bleiben ignoriert. Nach dem Lauf, beim Ablegen, wirkt ein Signal
   wie sonst. Tests `TestScrollPortalHaengt`, `TestScrollSignalBeendet`, `TestScrollKontextSignal`,
   `TestScrollKontextIgnoriert`.

## Nachtrag 12 (09.12.2026, Karte #531, F-1638): Scroll-Aufnahme je Desktop

Grundlage ist ADR-0078 (Aufnahmeschicht wählen, Fähigkeiten je Schicht).

1. **Die Scroll-Aufnahme braucht zwei Fähigkeiten:** `Still` (die Aufnahmeschicht nimmt im Takt ohne Dialog, Blitz
   oder Ton auf) und `Ebenen` (der Compositor bietet layer-shell für Overlay und Plakette). Fehlt eine, wird die
   Scroll-Aufnahme nicht angeboten. Getragen heißt nach ADR-0078 Punkt 5 heute: KWin ja; wlroots- und
   Smithay-Compositoren mit layer-shell ja, sobald #461 die Schicht baut; GNOME über das Portal nein (jede
   Einzelaufnahme fragte oder blitzte, eine Plakette zum Beenden fehlte).
2. **Ausgrauen statt Scheitern:** Im Editor ist „Scrolling capture“ (Menü Datei, Strg+Umschalt+N) grau, mit der
   Erklärung, welche Fähigkeit fehlt. `--scroll` endet vor der Bereichswahl mit dieser Meldung und Exit 1; ohne
   Terminal zusätzlich als Benachrichtigung (ADR-0078 Punkt 6). Die Desktop-Aktion „Scrolling Capture“ bleibt in
   `schnapp.desktop`, weil sie sich nicht je Desktop ausblenden lässt; sie endet mit derselben Meldung.
3. **Rollen je Desktop:** Schnapp rollt weiter nur über das Portal RemoteDesktop (Punkt 2). Wo das Portal fehlt
   (etwa xdg-desktop-portal-wlr, das RemoteDesktop nicht anbietet), gilt der Rückfall aus Nachtrag 6: Der Nutzer
   rollt selbst. Das ist kein Grund zum Ausgrauen.
4. **Die stille Plakette bleibt** (`stilleAnzeige`): Sie fängt den Fall, dass layer-shell gemeldet wird, die Plakette
   aber zur Laufzeit nicht aufgeht. Sie ist kein Weg für Compositoren ohne layer-shell.
5. **Tests:** `TestScrollOhneStill`, `TestScrollOhneEbenen` (Kommandozeile), `TestLangeSeiteGrau` (Menü).

## Nachtrag 13 (11.12.2026, Claude Opus 5.5, Karte #536): Speicher und Ablegen eines hohen Ergebnisses (F-1643)

1. **Spitze bleibt beim Doppelten:** `stitch` hält den Körper zeilenweise; `Bild()` baut daraus das zusammenhängende
   Ergebnis, beide liegen kurz zugleich im Speicher. Ein zusammenhängender Puffer, der selbst das Ergebnis wird, wächst
   über Umkopieren und erreicht dabei bis zu 2,25-fach; kleiner geht es nur mit Speicher außerhalb des Go-Heaps
   (`mremap`), den nach der Aufnahme niemand freigibt. Das lohnt nicht: Die größte Seite (1920 × 32 768) hat 252 MB
   Rohgröße, die Spitze liegt bei rund 500 MB. Die frühere dritte Kopie entfällt seit `alsNRGBA` (Sprint 17).
2. **Keine eigene Rückmeldung beim Ablegen:** Ablegen des größten Ergebnisses (Arbeitsdatei mit Original und Ansicht,
   Vorschau) dauert gemessen 2 s auf vier Kernen. Danach steht der Pfad auf stdout, der Auslöser klingt und der Editor
   öffnet. Eine Anzeige für diese Zeit wäre eine weitere Benachrichtigung, die kurz darauf wieder verschwindet.

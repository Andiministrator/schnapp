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
   Kritik B-4). Weitere Schärfungen aus der Kritik (Mausbewegung während der Aufnahme, Hover durch den Zeiger in der
   Mitte, verbrauchtes Token, Abbruch statt Bruch) stehen als F-1593 offen.
3. **Rückfall Weg a (Nutzer rollt selbst):** verweigert der Nutzer den Dialog, fehlt das Portal oder steht
   `scroll-input = manual`, nimmt Schnapp den Bereich in kurzen Abständen auf (250 ms) und hängt neue Zeilen an, während
   der Nutzer rollt; Ende über die Plakette (Klick) oder nach 2 s ohne neue Zeilen.
4. **Takt:** nach jedem Rollschritt aufnehmen, bis zwei Bilder hintereinander gleich sind (Inhalt steht, sanftes Rollen
   und Nachladen abgewartet; höchstens 1,5 s je Schritt). Schrittweite anpassen: Ziel ist ein Versatz von 30 bis 70 %
   der Bereichshöhe. Begonnen wird mit einer Stufe; liegt der gemessene Versatz darunter, nimmt der nächste Schritt
   mehr Stufen, liegt er darüber, weniger. Ein Schritt ohne gefundene Überlappung lässt sich nicht wiederholen (der
   Inhalt ist schon weiter) und beendet die Aufnahme mit Hinweis (Punkt 6).
5. **Ende:** Das Bild ändert sich nach einem Schritt nicht mehr (Seitenende), der Nutzer klickt die Plakette oder
   drückt Esc, oder eine Grenze greift: Höhe `document.MaxSeite` (32 768 px), Pixel `document.MaxPixel`, höchstens 200
   Schritte. Die Plakette (wie die des Countdowns, `internal/countdown`, ADR-0042 Nachtrag 3; nie im Bild) zeigt die bisherige Höhe.
6. **Zusammensetzen** in einem eigenen Paket ohne Gio (`internal/stitch`): Zeilen je Bild als Hashes über acht Bänder;
   Bänder ohne Änderung zwischen zwei Bildern zählen nicht (feste Seitenleisten); oben und unten gleich bleibende
   Zeilen sind fester Kopf und feste Fußzeile — der Kopf bleibt nur im ersten Bild, die Fußzeile nur im letzten. Der
   Versatz ist der mit der längsten genauen Übereinstimmung der bewegten Zeilen (mindestens 24 Zeilen, sonst „keine
   Überlappung“ → Abbruch mit Hinweis, das bisherige Bild bleibt). Nur senkrecht, nur nach unten.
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

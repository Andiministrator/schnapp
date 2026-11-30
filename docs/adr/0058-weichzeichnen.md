# ADR-0058: Weichzeichnen als dritte Art neben Schwärzen und Verpixeln

## Status
Akzeptiert (Claude Opus 5.5, 30.11.2026, Karte #331 in Sprint 14; Vorschlag Claude, von Andi am 25.11.2026 in die
Anforderungen übernommen; Andi 30.11.: „arbeite selbstständig und ziehe auch selbstständig karten usw.“). Ergänzt
ADR-0022 (Schwärzen und Verpixeln) und hält Kernprinzip 2.

## Kontext
Schwärzen und Verpixeln (ADR-0022 mit Nachtrag 1) überschreiben die Pixel des Originals endgültig. Viele Werkzeuge
bieten daneben Weichzeichnen an: Es sieht ruhiger aus als ein schwarzer Balken oder ein Mosaik und lässt erkennen,
dass dort etwas war (ein Gesicht, eine Zeile, ein Fenster). Weichzeichnen ist aber **keine sichere Unkenntlichmachung**:

- Wer den Text vermutet, kann Kandidaten in derselben Schrift setzen, gleich weichzeichnen und vergleichen (wie Depix
  beim Verpixeln, F-163). Das Rauschen einzelner Pixel mittelt sich bei diesem Vergleich heraus.
- Eine Entfaltung (Dekonvolution) holt bei schwachem Weichzeichnen Kanten zurück; bei starkem verhindern das die
  8-Bit-Rundung und der kleine Bereich weitgehend, nicht beweisbar.

Die Karte nennt als Ort `draw/` („geplant: Weichzeichnen“ in der CLAUDE.md). `draw/` ist aber das öffentliche Modul,
das ein Schwesterprojekt einbindet; eine neue Funktion dort wäre eine Schnittstellen-Änderung mit Abstimmung. Das
Mosaik liegt in `internal/document`.

## Entscheidung
1. **Eigenes Werkzeug „Blur“** (Weichzeichnen), Taste **U** (allein frei; B ist Schwärzen), in der Werkzeugleiste und
   im Menü „Werkzeuge“ hinter Verpixeln. Bedienung wie Verpixeln: Rahmen ziehen, beim Loslassen werden die Pixel des
   Originals überschrieben, ein Rückgängig-Schritt, nach dem Speichern mit Schwärzung leert der Editor den Verlauf
   (ADR-0022 Punkt 3), alle Regeln zu Rahmen, Streifen und Zuschnitt gelten unverändert (`canvas.SchwaerzBereich`).
   Die Gruppe Schwärzen/Verpixeln/Weichzeichnen zu einem Knopf mit Varianten zusammenzufassen, ist Sache der Karte
   #223 (Werkzeugleiste mit Varianten).
2. **Rechnung:** Gauß-Weichzeichnen, angenähert durch drei Kastenfilter je Achse (Breiten nach der üblichen Formel für
   drei Kästen), in vormultiplizierter Deckung mit 16 Bit je Kanal, damit durchsichtige Pixel keine Farbe
   einschleppen. **Gelesen werden nur Pixel im Bereich**: Am Rand des Bereichs gilt das Randpixel weiter (Klemmen).
   Das Ergebnis hängt also nur vom Inhalt des Bereichs ab, nichts von außen läuft hinein, und außerhalb ändert sich
   kein Pixel. Die Rechnung ist ohne Zufall: Wiederholen ergibt dieselben Pixel (anders als das Mosaik, F-711).
3. **Stärke:** σ = max(6 · Faktor, kürzere Seite / 6) Pixel des Originals, höchstens `document.MaxWeich` = 64.
   Faktor ist `document.KantenFaktor` (1 bis 1080 Pixel kürzere Bildseite, 2 bei 4K): Auf einem HiDPI-Bild ist die
   Schrift doppelt so groß. Ein Bereich über einer Zeile wird so unlesbar, eine große Überschrift bekommt mehr. Eine
   Stärkewahl in der Leiste gibt es nicht (später möglich, dann als Nachtrag).
4. **Zu schmal:** Unter `document.MinBlock` (8 Pixel) je Seite schwärzt Schnapp statt weichzuzeichnen und sagt es in
   der Fußzeile, wie beim Verpixeln (ADR-0022 Punkt 2).
5. **Ehrlicher Hinweis:** Die rechte Leiste zeigt beim Werkzeug Blur statt des Hinweises „endgültig“: „Pixels are
   overwritten for good once saved. Blurred text can sometimes be guessed back — use Redact for secrets.“ Die
   Fußzeile sagt dasselbe kürzer. README und `docs/agents.md` nennen die Grenze. Zufallsrauschen je Pixel wird
   **nicht** hinzugefügt: Es mittelt sich beim Kandidatenvergleich heraus und gäbe eine Sicherheit vor, die es nicht
   gibt.
6. **Daten:** `document.Schwaerzung.Weich` (σ in Pixeln, 0 = nicht weich; `Block` muss dann 0 sein, sonst Fehler).
   Die Arbeitsdatei kennt Schwärzungen nur als Pixel: **kein neues Format, keine FormatVersion**. Die Rettungskopie
   trägt das Feld als `weich` (ADR-0029); eine ältere Schnapp-Fassung liest dort eine durchsichtige Füllfarbe und legt
   die Kopie als nicht anwendbar beiseite — ungeschwärzt bleibt dabei nichts liegen, das nicht schon in der
   Ausgangsdatei stand.
7. **Ort:** `internal/document` (`weich.go`), nicht `draw/` (siehe Kontext). Die CLAUDE.md wird richtiggestellt.
8. **Agenten:** `--annotate`/MCP-Typ `blur` mit `from`, `to` wie `pixelate`; zählt zum Flächenbudget der
   Schwärzungen (Kritik #202 B-3).
9. **Prüfung:** Der Test über alle Ausgänge (ADR-0022 Punkt 5, `TestSchwaerzenInKeinemAusgang`) bekommt den Fall
   Weichzeichnen; dazu Tests für Rand, Durchsichtigkeit, Ruhe außerhalb, Gleichheit beim Wiederholen.

## Konsequenzen
- Die Werkzeugleiste hat siebzehn Werkzeuge; das Menü „Werkzeuge“ wird eine Zeile länger (F-1034 bleibt bei #223).
- Ganzflächig auf einem 4K-Bild braucht das Weichzeichnen rund 0,1 s im Vordergrund (Kasten-Mittel über den
  Kehrwert statt Division, senkrecht zeilenweise, bis zu 8 Kerne) und rund 63 MiB Zwischenspeicher (16 Bit × 4
  Kanäle); der Verlauf hält wie bei jeder Schwärzung die alten Pixel.
- Die Kastenbreiten (`document.KastenBreiten`) teilt das Weichzeichnen mit dem Schatten des Renderers; vorher stand
  dieselbe Rechnung in `render` allein.
- Wer Weichzeichnen für Geheimes nimmt, verlässt sich auf etwas, das Schnapp ausdrücklich nicht verspricht.

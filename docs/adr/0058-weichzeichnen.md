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
- Die Werkzeugleiste hat siebzehn Werkzeuge (seit ADR-0021 Nachtrag 30 sechzehn: die Sprechblase hat keinen Knopf mehr); das Menü „Werkzeuge“ wird eine Zeile länger (F-1034 behoben mit Karte #426: die Liste rollt, ADR-0026 Nachtrag 13).
- Ganzflächig auf einem 4K-Bild braucht das Weichzeichnen rund 0,1 s im Vordergrund (Kasten-Mittel über den
  Kehrwert statt Division, senkrecht zeilenweise, bis zu 8 Kerne) und rund 63 MiB Zwischenspeicher (16 Bit × 4
  Kanäle); der Verlauf hält wie bei jeder Schwärzung die alten Pixel.
- Die Kastenbreiten (`document.KastenBreiten`) teilt das Weichzeichnen mit dem Schatten des Renderers; vorher stand
  dieselbe Rechnung in `render` allein.
- Wer Weichzeichnen für Geheimes nimmt, verlässt sich auf etwas, das Schnapp ausdrücklich nicht verspricht.

## Nachtrag 1 (30.11.2026): Nacharbeit aus der Kritik (Fable, Commit 6a3410e; F-1197 bis F-1205)

**Status:** Akzeptiert (Claude Opus 5.5, nach dem Kritiker-Lauf Fable zu Karte #331).

1. **σ folgt der Pixeldichte des Originals** (F-1197): Faktor `document.KantenFaktor(d.OriginalGroesse())`, nicht der
   der Ansicht — auf einen kleinen Ausschnitt zugeschnitten halbierte sich σ auf einem 4K-Bild.
2. **Nichts aus einem verborgenen Streifen ins Sichtbare** (F-1198): Ein Rahmen über einer Naht ergibt im Original
   einen Bereich samt Streifen (wie beim Schwärzen, F-223). Das Weichzeichnen teilt ihn an den Kanten der Streifen und
   zeichnet jedes Stück für sich weich (`streifenTeile`); der verborgene Teil wird ebenfalls für sich weichgezeichnet.
   Die kürzere Seite für σ ist die der Ansicht. Die Rettungskopie setzt deshalb erst die Angaben (Streifen) und dann
   die Schwärzungen; sie teilt an den Streifen des wiederhergestellten Stands. Waren die Streifen beim Weichzeichnen
   andere, weichen die Pixel dort ab, es läuft aber auch dann nichts aus einem Streifen des gezeigten Stands ins
   Sichtbare. Wer erst ohne Naht weichzeichnet und danach staucht, hat den später verborgenen Teil sichtbar
   eingemischt — das ist sein eigener, gesehener Stand.
3. **Stärke** (V-1, Messung mit tesseract und Sichtprobe): σ = max(6 · Faktor, kürzere Seite / **4**) statt / 6. Bei
   / 6 erkannte tesseract nichts mehr, große Schrift (rund 30 px) war mit dem Auge aber noch zu erahnen; bei / 4
   nicht mehr.
4. **Speicher begrenzt** (F-1200): Gerechnet wird in Bändern aus höchstens 64 MiB (mindestens 128 Zeilen), jedes Band
   liest oben und unten die Reichweite der drei Kästen mit (Summe der Radien); die schon überschriebenen Zeilen über
   einem Band kommen aus einer Kopie. Das Ergebnis ist bitgleich zum Rechnen in einem Stück (Test). 4K ganzflächig
   rund 0,1 s.
5. **Doku** (F-1199): Weichzeichnen überschreibt endgültig, ist aber die benannte Ausnahme vom
   Rekonstruktionsverbot — README (beide Sprachen), `docs/format.md` §9 (normativ: SHOULD nur Pixel im Bereich, SHOULD
   NOT über eine Streifenkante mischen), CONTRIBUTING (beide Sprachen), Kernprinzip 2 in der CLAUDE.md, Glossar,
   Anforderung A-01, Schritt-QA.
6. **Rettungskopie Fassung 2** (F-1202): Punkt 6 oben irrte im Mechanismus — eine ältere Fassung scheitert schon am
   unbekannten Feld (`DisallowUnknownFields`) und meldete „unlesbar“. Jetzt trägt eine Kopie mit Weichzeichnen
   `format` 2, eine ältere Fassung meldet „neuer“; Kopien ohne Weichzeichnen bleiben 1.
7. **Meldung „zu schmal“ nach der Art des Zugs** (F-1204): `canvas.Sitzung.NimmErsetzt` liefert die gewollte Art,
   nicht das Werkzeug beim Abholen.
8. Kleineres (F-1201, F-1203, F-1205): Testlücken geschlossen (Rundung der Vormultiplikation, Grenze genau `MinBlock`,
   Kehrwert über alle σ), Musterblatt `icons.Gruppen` mit allen Werkzeugen, Fehlertext von `--annotate` nennt
   `spotlight`. Mutanten WZ30 bis WZ40.

## Nachtrag 2 (30.11.2026): Sitzungskritik (Fable; F-1206 bis F-1212)

**Status:** Akzeptiert (Claude Opus 5.5).

1. **Rettungskopie nach geänderten Streifen** (F-1206, F-1207): bewusste Grenze, festgehalten in ADR-0029 Nachtrag 14;
   Kommentar von `rescue.Anwenden` nennt die neue Reihenfolge.
2. **Zahlen zu den Bändern** (F-1208): Nachtrag 1 Punkt 4 meinte 64 MiB je Band **ohne** Rand. Gemessen: 4K liegt in
   einem Band (rund 75 MiB samt Rand); bei 32767 Pixeln Breite 256 Zeilen je Band, Spitze rund 220 MiB samt Rand und
   Kopie der Randzeilen. Die Untergrenze von 128 Zeilen griff bei keiner zulässigen Breite und ist weg.
3. **Streifen beider Achsen, Kanten am Bereichsrand** (F-1209): Test gegen die Rechnung je Feld; `weichzeichneStueck`
   übergeht ein leeres Stück. Mutant WZ41; WZ42/WZ43 (Kante gleich Rand) sind seitdem gleichwertig und gestrichen.
4. **Mindestgröße am Sichtbaren** (F-1210): Zu schmal heißt beim Weichzeichnen: die kürzere Seite **in der Ansicht**
   unter `MinBlock` — über einem verborgenen Streifen ist der Bereich im Original breiter. Mutant WZ44. Ein sichtbares
   Stück neben der Naht kann trotzdem schmaler sein; es wird dann in dieser Richtung kaum gemittelt, in der anderen
   voll. Das bleibt so.
5. **Mosaik über einer Naht** (F-1212, aus ADR-0022, nicht aus dieser Karte): Das Mittel des Mosaiks nimmt nur noch
   die sichtbaren Teile (`mittelSichtbar`), wie das Weichzeichnen. Mutant WZ45.

## Nachtrag 3 (30.11.2026): Prüfung von 0cdf621 (Fable; F-1213 bis F-1216)

**Status:** Akzeptiert (Claude Opus 5.5).

1. Der Test zu F-1212 deckte nur Zeilenstreifen ab (F-1213): jetzt beide Achsen, Mosaik und Blockmittel, mit
   absolutem Sollwert (Mittel der sichtbaren Pixel); Mutanten WZ45–WZ51.
2. Der Rückfall „Bereich ganz im Streifen“ ist getestet (F-1214).
3. Auch das Mosaik misst „zu schmal“ am Sichtbaren (F-1215), siehe ADR-0022 Nachtrag 4.
4. Das reine Blockmittel (ohne Mosaik; nur über alte oder Beispiel-Daten und Rettungskopien erreichbar) teilt ebenfalls
   an Streifen (F-1216).

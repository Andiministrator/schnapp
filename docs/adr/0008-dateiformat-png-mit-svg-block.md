# ADR-0008: Dateiformat PNG mit eingebettetem SVG-Block

## Status
Akzeptiert (Andi, 18.11.2026; übernommen am 19.11.2026)

## Kontext
Snagit speichert in einem eigenen Format, das andere Programme nicht anzeigen. Fireworks speicherte dagegen PNGs, die
überall als fertiges Bild erscheinen und die Ebenen zusätzlich mitführen. Andi will dieses Prinzip: eine Datei, die
man überall verschicken kann und die in Schnapp voll bearbeitbar bleibt.

## Entscheidung
- Die Arbeitsdatei ist ein **PNG**: sichtbar das fertige Bild.
- In einem **eigenen PNG-Block** (privater Chunk, Name in E-03 festzulegen) liegt ein **vollständiges SVG** mit allen
  Ebenen: Screenshot als Pixelebene, Beschriftungen als Vektorebenen, das **unbeschnittene Original** und die
  **Angaben zum Stauchen** und Zuschneiden.
- Exporte: reines **SVG**, **PDF**, flaches **PNG/JPG**.
- **Schwärzen und Verpixeln überschreiben die Pixel im mitgespeicherten Original.** Das ist die einzige Stelle, an der
  Schnapp absichtlich zerstörend arbeitet. Ein geschwärzter Inhalt darf in keinem Teil der Datei rekonstruierbar sein.
- **Weitergeben ohne Bearbeitungsdaten** ist wählbar (flaches PNG ohne Block).
- **Keine Metadaten** mit lokalen Pfaden, Programm- oder Rechnernamen; der Autor ist einstellbar.
- Der Block trägt eine eigene Formatversion (ADR-0006).

## Konsequenzen
- Manche Dienste rechnen Bilder neu und werfen den Block weg; die Datei bleibt dann ein normales Bild. Das ist
  hinzunehmen und in der Oberfläche/Doku zu erwähnen.
- Das eingebettete Original kann die Datei groß machen; Kompression und ggf. Verzicht auf Original bei unbeschnittenen
  Bildern prüfen.
- Tests: Rundlauf (speichern → laden → identische Ebenen), Schwärzen-Test über alle Exportwege (ADR-0004),
  Metadaten-Test (keine Pfade, keine Rechnernamen).

## Nachtrag 1 (19.11.2026): Blöcke festgelegt (E-03)

**Status:** Akzeptiert (Andi, 19.11.2026: „ja, passt“ zum Vorschlag zwei Blöcke).

- **Zwei private PNG-Blöcke:**
  - `snAP` — das SVG mit allen Ebenen, zlib-komprimiert (wie `zTXt`), mit Formatversion.
  - `snAO` — das Original als PNG-Daten (binär, unverändert komprimiert); das SVG verweist auf diesen Block statt das
    Original als Base64 einzubetten. Spart rund ein Drittel der Originalgröße (Base64 vergrößert bereits komprimierte
    Daten um 4/3, zlib holt das nicht zurück). Umgesetzt: Schnapp schreibt immer beide Blöcke; fehlt einer, gilt die
    Datei als beschädigt und lässt sich nur als Bild öffnen (Nachtrag 2).
- **Groß-/Kleinschreibung nach PNG-Spezifikation:** 1. Buchstabe klein = zusätzlicher Block (Betrachter ignorieren
  ihn, das Bild erscheint überall), 2. klein = privat, 3. groß = vorgeschrieben, 4. **groß = nicht kopiersicher**:
  Ein fremdes Programm, das die Pixel ändert, muss die Blöcke verwerfen — sonst lägen beim Öffnen in Schnapp alte
  Ebenen über einem fremd bearbeiteten Bild.
- Export als reines SVG bettet das Original als Daten-URI ein. Schwärzen überschreibt die Pixel im `snAO`-Original
  wie zuvor im eingebetteten (Kernprinzip 2); der [S]-Test deckt beide Blöcke ab.

## Nachtrag 2 (19.11.2026): Umsetzung und Kritiker-Befunde (Sprint 3, `datei/`)

**Status:** Akzeptiert (Umsetzung Karte #32, Nacharbeit Sitzungs-QA F-59, F-60, F-63, F-64).

- **Immer beide Blöcke.** Ein Verzicht auf `snAO` bei unbeschnittenen Bildern ist nicht umgesetzt: das sichtbare Bild
  trägt die gerenderten Beschriftungen und taugt nicht als Original. Fehlt ein Block, ist er doppelt oder stehen Daten
  nach `IEND`, ist die Arbeitsdatei beschädigt (`ErrBeschaedigt`); eine neuere Formatversion meldet `ErrFormatNeuer`.
  Beides lässt sich mit `LeseBild` als einfaches Bild öffnen; fremde PNG mit Daten nach `IEND` liest Schnapp wie jeder
  Bildbetrachter (F-65).
- **Grenzen beim Lesen:** Seite ≤ 32768, Fläche ≤ 2^28 Pixel (1 GiB als NRGBA, wie die Aufnahmeschicht), Block ≤ 512
  MiB, Datei ≤ 1 GiB, entpacktes SVG ≤ 64 MiB, SVG-Tiefe ≤ 64, ≤ 200 000 Elemente, XML streng ohne Entitäten, ≤ 1024 Stauch-Streifen (`document.MaxStreifen`, F-136) und (Zeilenstreifen+1)×(Spaltenstreifen+1) ≤ 4096
  Kacheln (`document.MaxKacheln`, F-141); Überschreitung ist ein Fehler, auch beim Setzen.
- **SVG-Export ohne Weggeschnittenes:** Der Export bettet je sichtbarer Kachel nur deren Pixelausschnitt ein, nie das
  ganze Original, und Beschriftungen ganz außerhalb der Ansicht entfallen (F-66) — Zuschnitt und Stauchen sind beim
  Weitergeben endgültig (die Arbeitsdatei bleibt nicht zerstörend).
  Wer die Arbeitsdatei weitergibt, gibt das ganze Original mit; die Oberfläche weist darauf hin (Karte Export, #39).
- **Lesen großer Blöcke wächst mit dem Gelieferten (F-273, Z-5):** `leseDaten` reserviert die angekündigte Länge nie vorab;
  oberhalb von 1 MiB liest es in Stücken zu 1 MiB und kopiert am Ende in einen Puffer genau der Länge. Spitzenbedarf bei
  einem wirklich vorhandenen Block: höchstens das Doppelte seiner Länge (früher das 2,6- bis 4-Fache), behalten wird genau
  die Länge.
- **PDF-Export:** noch nicht umgesetzt (Karte #39).

## Nachtrag 3 (22.11.2026): Öffentliche Spezifikation (E-15, Karte #44)

**Status:** Akzeptiert (E-15, Andi 19.11.2026).

- Die normative Beschreibung für Außenstehende steht in `docs/format.md` (Englisch, ohne deutsche Fassung) mit Beispieldateien unter `testdata/format/`. Diese ADR bleibt die Entscheidung; die Spezifikation beschreibt, was der Code tut.
- Spezifikation und `FormatVersion` ändern sich immer im selben Commit. Der Konformitätstest (`internal/fileformat/format_konform_test.go`) erzeugt die Beispiele mit dem Schreiber (`-update`), liest sie mit dem Leser und gleicht die Konstanten der Tabelle „Limits and constants“ mit dem Code ab.

## Nachtrag 4 (08.12.2026, ADR-0077, QA Q-1): Angaben zum Bild in `s:meta`, Format 15

Titel, Copyright und Beschreibung stehen seit ADR-0077 als `s:titel`, `s:copyright`, `s:beschreibung` an `s:meta`
(Format 15, nur wenn eines davon gesetzt ist); `s:autor` schreibt der Schreiber aus dem Dokument. Einzelheiten und
Grenzen: ADR-0077 Punkt 2 und `docs/format.md` Abschnitt 6.

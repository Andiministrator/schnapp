# ADR-0052: Stempel — Haken, Kreuz, Warnung, Info und weitere Symbole als Beschriftung

## Status
Akzeptiert (Claude Opus 5.5, 29.11.2026, Karte #332 in Sprint 14, im Auftrag Andis: „arbeite selbstständig und ziehe
auch selbstständig karten usw.“). Grundlage: Anforderungen A-30/A-31 (`docs/anforderungen.md`, Abschnitt Stempel) und
der Kartentext, von Andi am 25.11.2026 übernommen: „Eigene eckige Symbole im Stil von internal/icons, als Vektorobjekt
mit Farbe und Größe; Auswahl über Varianten (#223) oder Liste in der rechten Leiste. Format: Symbolname statt Pfad.“
Ergänzt ADR-0021 (Zeichenwerkzeuge), ADR-0041 (Stil je Werkzeug), ADR-0008 (Format).

## Kontext
Snagit bietet eine große, durchsuchbare Stempelsammlung. Schnapp braucht zuerst die häufigen Zeichen einer
Anleitung: richtig/falsch, Achtung, Hinweis, Frage. Fremde Icon-Sets (A-30: Tabler, Lucide, OpenMoji) brauchen eine
Lizenzprüfung und eine Suche; eigene Stempel per Ziehen und Ablegen (A-31) brauchen eine Ablage. Beides ist größer als
diese Karte. Die Oberfläche hat schon ein eigenes eckiges Symbolset (`internal/icons`, Raster 24, gefüllte Vielecke).

## Entscheidung

1. **Objekt `document.Stempel`:** `Ebene`, `ID`, `Name` (stabiler englischer Name), `Bereich` (Rechteck im Original),
   `Farbe` (das Zeichen), `Grund` (Plakette dahinter; Alpha 0 = keine). Zeichen und Plakette füllen den Bereich; das
   Seitenverhältnis gilt, wie es im Bereich steht (die Bedienung hält es quadratisch). Kleinste Seite 4 px, größte wie
   bei allen Objekten `MaxKoordinate`.
2. **Eigene Zeichen** in `internal/icons/stempel.go` (Raster 24, gefüllte Vielecke wie die Oberflächensymbole, keine
   Fremd-Icons, ADR-0011): `check`, `cross`, `warning`, `info`, `question`, `exclamation`, `star`, `plus`, `minus`,
   `heart`, `idea`, `flag`. Jedes hat ein Standard-Farbpaar (z. B. Haken weiß auf Grün). Die Plakette ist ein Kreis
   (Warnung: ein Dreieck, das Zeichen bleibt dort unverkleinert), auf dem Kreis steht das Zeichen auf 60 % verkleinert in ihrer Mitte; ohne Plakette füllt das Zeichen
   den Bereich. **Eine Rechnung** `document.StempelTeile(s)` liefert Plakette und Zeichen als Vielecke im Original für
   Renderer, Editor, SVG-Export und Budget; der Treffer ist der ganze Bereich (Punkt 6).
3. **Unbekannter Name** (Datei einer neueren Fassung): Der Leser behält den Namen und zeichnet das Zeichen
   `question`; die Datei ist nicht beschädigt. So kommen neue Zeichen ohne neue Formatversion dazu.
4. **Format:** `s:typ="stempel"` mit `s:zeichen` (`s:name` ist schon der Name der Ebene), `s:bereich`, `s:farbe`, `s:grund` (§8.10), **FormatVersion 4**
   (`versionStempel`, nur mit einem Stempel; in Version 1 bis 3 ist ein Stempel beschädigt wie die Lupe in Version 1).
   Darstellung: `<g>` mit der Plakette und einem `<path>` für alle Vielecke des Zeichens (Nachtrag 1).
5. **Zeichnen an Nähten** wie die Schritt-Nummer: je sichtbarem Bereich und darauf beschnitten (`jeStueck`).
   Sichtbarkeit und Reichweite am Bereich (die Plakette füllt ihn bis an den Rand, Zeichen ohne Plakette fast). Der
   Trockenlauf zählt die Punkte und die gefüllte Fläche wie bei Kasten und Ellipse.
6. **Werkzeug Stempel** (Taste S, Symbol `icons.StempelWerkzeug`, nach der Schritt-Nummer): wie die Schritt-Nummer
   — ein Druck setzt den gewählten Stempel mit der Größe aus dem Stil (Voreinstellung 48 px mal Faktor) mittig auf den
   Zeiger, Ziehen bis zum Loslassen verschiebt ihn (mit Einrasten). Die Größe ändern die vier Eckgriffe, die das
   Seitenverhältnis halten (wie das Ziel der Lupe), und das Feld „Size“ der Leiste. Treffer im Bereich.
7. **Rechte Leiste:** Abschnitt „Stamp“ mit einem Raster aller Zeichen (Kacheln in der Art der Schnellstile); ein
   Klick wählt das Zeichen für folgende Stempel und ändert einen gewählten Stempel (ein Rückgängig-Schritt, mehrere
   gewählte in einem) und setzt das Farbpaar des Werkzeugs auf das Standardpaar des Zeichens. Farbe = Zeichen,
   Füllung = Plakette („Keine“ = ohne Plakette). Stil je Werkzeug `[stamp]` in `tools.ini` mit `stamp` und `stamp_size`.
   Schnellstile tragen keinen Stempel.
8. **`--annotate`/MCP:** Typ `stamp` mit `stamp` (Name), `at` (Mitte), `size` (Kantenlänge), `color`, `fill`.
9. **Nicht in dieser Entscheidung:** Suche und Fremd-Sets (A-30), eigene Stempel per Ziehen und Ablegen (A-31),
   Stempel als Werkzeug-Variante (#223). Je eigene Karte.

## Folgen
- Neuer Objekttyp in `document`, `render`, `fileformat` (Version 4), `canvas`, `ui`, `annotate`, `settings`;
  Übersetzungen der Zeichennamen.
- Die Werkzeugleiste hat fünfzehn Werkzeuge; sie schrumpft weiter (`werkzeugKnopfMinDp`), #223 ordnet sie neu.

## Nachtrag 1 (29.11.2026): Kritik #332 (F-1090 bis F-1096)
**Status:** Akzeptiert (Claude Opus 5.5). Grundlage: Kritik zu b7de2d6/ab16e53 (Fable, K-1 bis K-7).

1. **Zeichen als Vereinigung (F-1090).** Die Darstellung im SVG schreibt die Plakette und **einen** Pfad mit allen
   Vielecken des Zeichens (gleich gerichtet, Füllregel nonzero): Eine durchscheinende Farbe deckt Überlappungen
   einmal, wie Renderer und Editor. §8.10 sagt das normativ.
2. **Kompakte Darstellung (F-1091).** Die runde Plakette steht als `<ellipse>` in der Darstellung, die Punkte auf
   Hundertstel; abgetastet (Renderer, Editor, Budget) hat sie höchstens 64 Schritte je Viertel. 500 riesige Stempel
   ergeben so unter 1 MiB statt 75 MiB, die Arbeitsdatei bleibt schreibbar.
3. **Namen (F-1095):** `s:zeichen` und `tools.ini` nur aus `a`–`z`, `0`–`9`, `-`, 1 bis 64 Zeichen
   (`document.StempelNameGueltig`, `max_stamp_name_bytes`); `min_stamp_side` = 4 in §10.
4. **Größe mit Faktor (F-1094):** Die Stufe hält mindestens 4 px mal Faktor; auf Faktor 1 steht in `tools.ini` also
   nie weniger als 4, der Leser verlangt mindestens 4.
5. **Mehrfachauswahl (F-1096):** Die Leiste zeigt Zeichen und Größe aller gewählten Stempel, bei verschiedenen keine
   hervorgehobene Kachel bzw. „gemischt“.
6. Spezifikation §11 Regel 2 und §12 Regel 7 nennen Version 4 (F-1092).

## Nachtrag 2 (29.11.2026): Verify der Nacharbeit (F-1097 bis F-1100)
**Status:** Akzeptiert (Claude Opus 5.5). Grundlage: Verify zu e3ff375 (Fable, V-1 bis V-4).

1. **Keine überlappenden Teile (F-1097).** Haken und Frage sind je ein Vieleck mit Gehrung an den Gelenken
   (`dickZug`), Plus und Kreuz je ein Zwölfeck (`kreuzVieleck`); der Punkt der Warnung liegt nicht mehr im Rahmen.
   Überlappende Teile zählten im Renderer die Kantenglättung an deckungsgleichen Kanten doppelt (bis 61 Stufen gegen
   das SVG). Ein Test hält fest, dass kein Punkt im Inneren zweier Teile liegt; der Rastervergleich aller Zeichen
   (durchscheinend, an gebrochener Lage) bleibt unter 24 Stufen.
2. Der Renderer rechnet die Teile je Stempel und Bild einmal (F-1100); Doku-Reste berichtigt (F-1098); Tests für das
   Runden der Darstellung und den Text „gemischt“ (F-1099).



## Nachtrag 4 (30.11.2026): Verpixeln über einer Naht (F-1212, F-1213, F-1215, F-1216)

**Status:** Akzeptiert (Claude Opus 5.5, Kritiken zu Karte #331, ADR-0058 Nachträge 2 und 3).

- Das Mittel des Mosaiks und das Blockmittel ohne Mosaik nehmen nur die sichtbaren Teile des Bereichs bzw. Blocks
  (`document.Dokument.mittelSichtbar`): Ein Rahmen über einer Stauch-Naht reicht im Original über den verborgenen
  Streifen (F-223), dessen Inhalt soll aber in keinem sichtbaren Block stecken. Liegt ein Bereich ganz in Streifen,
  gilt sein eigenes Mittel (es überschreibt nur Verborgenes). Ohne Streifen ist alles bitgleich wie vorher.
- „Zu schmal zum Verpixeln“ misst die kürzere Seite **in der Ansicht**, wie beim Weichzeichnen (F-1215); die
  Blockgröße folgt ebenfalls dem Sichtbaren.

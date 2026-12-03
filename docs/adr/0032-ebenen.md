# ADR-0032: Ebenen — jede Beschriftung eine Ebene, Leiste mit Liste, Sichtbarkeit, Sperre, Deckkraft und Namen

## Status
Akzeptiert (Claude Opus 5.5, 23.11.2026, Karte #191 in Sprint 12). Grundlage: Wunsch Andi vom 22.11.2026 („die ebenen
sollten sich etwas mehr an normalen ebenen-programmen orientieren, gern aber einfacher bedienbar sein (… keine
unter-/masken-ebenen …, aber vielleicht sichtbar/nicht-sichtbar?)“) und Muster v2
(`tmp/sprint12/muster/bilder/187-oberflaeche-v2.png`, Block „Ebenen“, abgenommen mit ADR-0031). Ergänzt ADR-0031
Punkt 3 (rechte Leiste) und Punkt 1 (Menüzeile), ADR-0021 (Objekte) und ADR-0008 (Arbeitsdatei).

## Kontext
Die Beschriftungen liegen im Dokument schon als geordnete Liste über dem Bild (`document.Dokument.objekte`, unten
zuerst). Es gibt aber keinen Weg, die Reihenfolge zu ändern, ein Objekt zu verbergen, vor versehentlichem Verschieben zu
schützen oder halbdurchsichtig zu machen; ein Objekt unter einem anderen ist auf der Leinwand kaum zu greifen. Echte
Ebenenprogramme (GIMP, Krita, Photoshop) kennen dazu Gruppen, Masken und Mischmodi — das will Andi ausdrücklich nicht.

Offene Fragen aus der Karte: Werden unsichtbare Ebenen exportiert? Gibt es eine Deckkraft je Ebene neben der Deckkraft
der Farbe? Folgen für Dokumentmodell, Rückgängig, Arbeitsdatei und Rettungskopie.

## Entscheidung

1. **Jede Beschriftung ist eine Ebene**, das Bild ist die unterste. Die Reihenfolge der Ebenen ist die Zeichenreihenfolge
   der Objekte. Das Bild ist immer gesperrt und hat keine Aktionen; **Schwärzungen gehören zum Bild** (endgültig,
   ADR-0022) und erscheinen nicht als eigene Ebene. Gruppen, Masken, Mischmodi und Ebenen mit eigenen Pixeln gibt es
   nicht.
2. **Angaben je Ebene** (`document.Ebene`, in jedes Objekt eingebettet):
   - `Name` — leer heißt: die Oberfläche zeigt einen Namen aus Art und Inhalt („Text „Hier klicken““, „Nummer 1“,
     „Pfeil“, „Rechteck“). Höchstens 100 Zeichen, gültiges UTF-8, keine Steuerzeichen.
   - `Ausgeblendet` — siehe Punkt 4.
   - `Gesperrt` — siehe Punkt 5.
   - **Deckkraft** in ganzen Prozent 0 bis 100, gespeichert als `Transparenz` = 100 − Deckkraft, damit der Nullwert
     eines Objekts deckend ist und kein bestehender Aufrufer sich ändert. Sie wirkt **zusätzlich** zur Deckkraft der
     Farbe und **auf das Objekt als Ganzes** (Gruppendeckkraft): Schaft und Spitze eines Pfeils, Schild und Schrift eines
     Texts überlagern sich nicht doppelt.
3. **Rückgängig:** jede Aktion der Leiste ist genau ein Schritt — Umbenennen, Aus-/Einblenden, Sperren, Deckkraft
   (Ersetzen), Umordnen (neuer Befehl), Doppeln (Einfügen), Löschen (Entfernen).
4. **Ausgeblendete Ebenen** zeichnet weder der Editor noch der Renderer; Treffer auf der Leinwand übergehen sie. Sie
   fehlen in Export (PNG, JPG, SVG), Zwischenablage, sichtbarem Bild der Arbeitsdatei und Vorschau der Bibliothek.
   **Arbeitsdatei und Rettungskopie behalten sie** (sonst wäre Ausblenden Löschen). Ausblenden ist kein Schwärzen:
   Der Inhalt steht weiter im Block `snAP`; die Leiste sagt das in ihrem Hinweis.
5. **Gesperrte Ebenen** sind auf der Leinwand nicht zu treffen, zeigen keine Griffe, lassen sich dort nicht verschieben, und ein gesperrter Text lässt sich nicht tippen (Enter, „Text bearbeiten“; F-587).
   In der Liste bleiben sie wählbar; was man dort bewusst tut (Eigenschaften in der Leiste, Umbenennen, Umordnen, Doppeln,
   Löschen, Entsperren), wirkt weiter.
6. **Abschnitt „Ebenen“ der rechten Leiste** (unter Farbe, Muster v2):
   - Feld **Deckkraft** der gewählten Ebene (Prozent, wie das Feld beim Farbwähler; ohne Auswahl grau).
   - **Liste** von oben (vorderste Ebene) nach unten, zuletzt die Zeile **Bild** mit Schloss. Je Zeile: Auge
     (Klick blendet aus/ein), **Vorschau** (das Objekt verkleinert in ein Feld eingepasst, mit seinen eigenen
     Zeichenwegen), Name, Schloss (Klick sperrt/entsperrt; bei offenen Ebenen blass, bei gesperrten hell).
     Ausgeblendete Zeilen stehen im Nebentext. Ein Klick auf die Zeile wählt das Objekt (und das Werkzeug Auswählen).
   - **Ziehen** einer Zeile ordnet um; eine Linie zeigt die Einfügestelle. **Doppelklick** auf den Namen oder F2 benennt
     um (Eingabefeld in der Zeile, Enter übernimmt, Esc verwirft, Klick daneben übernimmt).
   - Darunter die Knöpfe **↑ ↓ Doppeln Löschen** und der Hinweis „Schwärzen ist Teil des Bilds (endgültig).
     Ausgeblendetes bleibt in der Arbeitsdatei.“
   - Der Abschnitt hängt am **unteren Rand** der Leiste (höchstens acht Zeilen, dann blättert die Liste): Ein Klick auf
     eine Zeile wählt das Objekt und ändert den Inhalt darüber (Schrift, Strichstärke, Farbe); hinge die Liste daran,
     spränge sie unter dem Zeiger weg, und der zweite Klick eines Doppelklicks oder ein Ziehen träfe eine andere Zeile.
     Fehlt Platz, rückt er nach oben und die Liste schrumpft.
   - Die Liste blättert, wenn sie nicht passt, auch beim Ziehen an ihrem Rand. Reicht die Leiste nicht für Farbwähler
     und Ebenen, klappen die **Ebenen** in diesem Bild ein (die Farbe braucht man öfter); ein Klick auf ihre
     Überschrift gibt ihnen den Vorrang und klappt dafür die Farbe ein, ein Klick auf „Farbe“ gibt ihn zurück (F-586,
     Verify V23-2; die Schwelle rechnet in dp, auch bei gebrochener Skalierung). Ausblenden meldet in der Fußzeile, dass der Inhalt
     in der Arbeitsdatei bleibt. Die Überschriften **FARBE** und **EBENEN** klappen ihren Abschnitt per
     Klick ein und aus (für niedrige Fenster; der Zustand gilt für das Fenster und wird nicht gespeichert).
7. **Doppeln** legt eine Kopie direkt über das Original, um 10 Fensterpixel nach rechts unten versetzt, und wählt sie.
   Die Kopie übernimmt alle Angaben der Ebene (Name, Sperre, Deckkraft), wie in Ebenenprogrammen üblich.
8. **Menü „Ebene“** zwischen Werkzeuge und Hilfe (ändert ADR-0031 Punkt 1: sieben Menüs; die Titel davor behalten
   ihre Lage, Drehbücher mit Menü-Koordinaten bleiben gültig), mit Kürzeln in der
   Tastentabelle: Doppeln (Strg+D), Umbenennen (F2), Ausblenden/Einblenden (Strg+H), Sperren/Entsperren (Strg+L), Nach
   vorn (Strg+Bild↑), Nach hinten (Strg+Bild↓), Ebene darüber wählen (Alt+Bild↑), Ebene darunter wählen (Alt+Bild↓).
   Damit ist die Liste allein per Tastatur bedienbar (ADR-0026). Ohne Auswahl sind die Einträge grau.
9. **Arbeitsdatei** (`docs/format.md` §8.5): vier freiwillige Attribute an jedem Objekt — `s:name`, `s:ausgeblendet`
   (`true`), `s:gesperrt` (`true`), `s:deckkraft` (ganze Zahl 0 bis 100); geschrieben nur, wo sie von der Voreinstellung
   abweichen. Fehlend oder ungültig heißt: kein Name, sichtbar, offen, 100 % — kein Schaden. Für Betrachter trägt
   ein ausgeblendetes Objekt zusätzlich `display="none"`, eine Deckkraft unter 100 % `opacity`. Wie `s:schrift`
   (ADR-0021 Nachtrag 10) ändert das die `FormatVersion` nicht; ein älterer Leser zeigt alle Objekte sichtbar, offen und
   deckend. Der SVG-Export lässt ausgeblendete Objekte weg und schreibt die Deckkraft als `opacity`.
10. **Mischen:** Der Renderer zeichnet ein Objekt mit Deckkraft unter 100 % erst in ein durchsichtiges Zwischenbild in
    der Größe seines gezeichneten Umrisses (Grenzen in der Ansicht, beim Kasten mit halber Strichbreite Rand, bei Text und Nummer zusätzlich um die Verschiebung
    jedes starr gezeichneten Ankers durch Stauch-Nähte versetzt, F-583; Rand für die Pfeilspitze) und mischt dieses
    dann mit der Deckkraft ein (gleiche sRGB-Rechnung wie jede Füllung). Deckkraft 0 % zeichnet nichts; der SVG-Export
    lässt solche Ebenen wie ausgeblendete weg (F-585).
    Der Editor nimmt Gios Deckkraft-Ebene (`paint.PushOpacity`); Gio mischte linear, die bekannte Abweichung F-520 galt
    auch hier. *Überholt durch ADR-0020 Nachtrag 14 (24.11.2026): Gio mischt seither in sRGB, die Abweichung F-520 ist behoben.*

## Begründung
- Die Angaben am Objekt statt in einer eigenen Ebenenliste halten Kopien (`Abzug`), Rettungskopie und Format ohne
  zweite Buchführung stimmig: Ein Objekt ist eine Ebene, Rückgängig geht über die bestehenden Befehle.
- Gruppendeckkraft ist, was man von „Deckkraft einer Ebene“ erwartet; das Multiplizieren der Farbdeckkraft zeigte
  Überlappungen dunkler (Pfeilspitze, Schrift auf dem Schild).
- Ausgeblendetes nicht exportieren entspricht jedem Ebenenprogramm und ist der sichere Fall (nichts Verborgenes geht
  hinaus); es in der Arbeitsdatei zu behalten ist der Sinn des Ausblendens.

## Folgen
- `document`: `Ebene` in Pfeil, Kasten, Text, Nummer; `Objekt` bekommt `Ebenenwerte()`/`mitEbene`; neue Befehle
  `umordnen`; `MitEbene`, `FuegeEin`, `Umordnen`, `Stelle`.
- `render`, `fileformat` (SVG schreiben/lesen, Export), Editor-Zeichnen, `canvas` (Treffer, Griffe, Leiste, Menü),
  `ui` (Leiste, Menü „Ebene“, Tasten), `docs/format.md` §8.5 mit Beispiel `testdata/format/layers`.
- Die Leiste wird höher; die einklappbaren Abschnitte fangen niedrige Fenster ab. Die Überschrift „Farbe“ ist jetzt ein
  Knopf und steht in der Tab-Reihenfolge vor den Farbfeldern; danach folgen Überschrift „Ebenen“, Deckkraft und die vier
  Knöpfe, dann die Fußzeile.
- Die Vorschau zeichnet Striche mindestens 1,5 Pixel breit, sonst verschwänden Pfeil und Rechteck in der Verkleinerung.
- Sichtprobe: `scripts/drehbuecher/ebenen-191.txt`. Drehbücher mit festen
  Leisten-Koordinaten (`farbwaehler-189.txt`, `schrift-190.txt`) verschieben sich nicht, weil Ebenen unter der Farbe
  stehen.

## Verweis (28.11.2026)
ADR-0039 Nachtrag 4 Punkt 5 erweitert die Ebenenliste um Strg-/Umschalt-Klick (mehrere Zeilen, Hauptauswahl kräftig, weitere schwächer); ADR-0044 (Gruppen) lässt Strg+H und Strg+L an einer gewählten Gruppe auf alle Mitglieder wirken (Auge und Schloss der Liste bleiben zeilenweise) und zeigt Mitglieder mit einem farbigen Streifen.

## Nachtrag 1 (02.12.2026): Übersichtlichere Liste (Karte #314)

**Status:** Akzeptiert (Andi, 02.12.2026: Muster 2 „ja“, alle Vorschläge umsetzen; Claude Opus 5.5).

Anlass: Andi, 25.11.2026: „Die Ebenen sind sehr unübersichtlich.“ Vorbilder Photoshop, Krita, Fireworks, Snagit:
jede Ebene als eigene Zeile mit fester Spaltenordnung, Miniatur, Kennzeichen der Art und Effekte, Aktionen als Symbole.

1. **Zeilen als Karten:** jede Ebene auf eigenem Grund (heller als die Leiste) mit feiner Umrandung, 3 dp Abstand,
   einheitlich 40 dp hoch. Gewählt: Grün mit hellgrünem Rand; weitere gewählte: Grün halb durchscheinend.
   Ausgeblendet: die ganze Zeile blass, Auge durchgestrichen.
2. **Spalten:** Auge links, Miniatur 48 × 32, Symbol der Art (dasselbe wie in der Werkzeugleiste), Name, rechts
   Merkzeichen und Schloss (Andi: Schloss rechts lassen). Offenes Schloss nur angedeutet, gesperrtes hell.
3. **Merkzeichen:** „fx“, wenn die Ebene einen Schatten trägt; die Deckkraft, wenn sie unter 100 % liegt. Die Mischart
   Multiplizieren zeigt das Symbol der Art (Textmarker).
4. **Kopf:** Überschrift „Ebenen“ und rechts in derselben Zeile das Feld Deckkraft der gewählten Ebene.
5. **Gruppen als Kasten** (ADR-0044 Nachtrag 4): zusammenhängende Mitglieder einer Gruppe stehen in einem Kasten in
   der Farbe der Gruppe mit Kopfzeile „Gruppe · N Objekte“: Klick wählt die ganze Gruppe, Auge und Schloss der
   Kopfzeile schalten alle Mitglieder (ein Schritt), ▾ klappt den Kasten ein (nicht gespeichert), Ziehen am Kopf
   verschiebt die Gruppe als Ganzes. Die Mitglieder stehen eingerückt darunter; ein Klick wählt wie bisher nur sie.
   Liegen Mitglieder getrennt (ältere Dateien, einzeln weggezogen), bekommt jeder zusammenhängende Teil seinen Kasten.
6. **Bild** unten abgesetzt, ohne Auge, mit Zusatz „Hintergrund“, Schloss immer zu.
7. **Fuß:** Symbolknöpfe ↑ ↓ Doppeln Löschen, rechts die Zahl der Ebenen, darunter ein Satz Hinweis
   („Schwärzen ist Teil des Bilds (endgültig).“; dass Ausgeblendetes in der Datei bleibt, sagt die Fußzeile beim
   Ausblenden).
8. **Zeigen ↔ Zeile:** Steht der Zeiger über einer Zeile, zeigt die Leinwand das Objekt mit dünnem orangem Rahmen
   (über der Kopfzeile alle Mitglieder). Wählt ein Klick auf der Leinwand ein anderes Objekt, rollt die Liste zu
   dessen Zeile (bei eingeklappter Gruppe zur Kopfzeile).
9. Abgespalten nach Karte #424: Rechtsklick auf eine Zeile (Kontextmenü), Einfügelinie, Ablegen in eine Gruppe —
   umgesetzt in Nachtrag 3.

## Nachtrag 2 (02.12.2026): Kritik zu Nachtrag 1 (Karte #314)

**Status:** Akzeptiert (Kritik Claude Fable 5.2, Umsetzung Claude Opus 5.5).

1. Strg+G mitten in einer fremden Gruppe holt deren Rest im selben Schritt wieder zusammen (B-1,
   `zusammenholenMitResten`).
2. ↑/↓ an einem Objekt außerhalb von Gruppen springt über einen benachbarten Gruppenblock ganz hinweg; ein Zeilenzug
   bietet keine Stellen im Inneren fremder Kästen an (B-2).
3. F2 klappt den Kasten der gewählten Ebene auf (B-3). Der Kopf wählt mit dem obersten wählbaren Mitglied als
   Hauptauswahl (B-4).
4. „Zeigen“ wird nach jedem Aufbau aus der letzten Zeigerlage neu bestimmt (B-5); eingeklappte Kästen gelten nur für
   Gruppen, die es gibt, und nicht über einen Wechsel der Aufnahme (B-6); jede Wahl aus der Liste blättert nicht weg
   vom Zeiger (P-1); der Kopf liest denselben Stand wie die Zeilen (P-3).
5. Offen: Einfügelinie eines Blockzugs (B-7) mit Karte #424; Speicher des Neuordnens im Verlauf (P-2) als F-1285.
   Erledigt in Nachtrag 3 (Karte #424): B-7 (F-1284) und P-2 (F-1285).

## Nachtrag 3 (03.12.2026): Kontextmenü, Einfügelinie, Ablegen in eine Gruppe (Karte #424)

**Status:** Akzeptiert (Claude Opus 5.5; Umfang aus Nachtrag 1 Punkt 9, von Andi am 02.12.2026 mit „alle Vorschläge
umsetzen“ abgenommen).

1. **Rechtsklick auf eine Zeile** wählt sie wie ein Klick in die Liste: eine schon gewählte wird Hauptauswahl und die
   übrigen bleiben gewählt (wie auf der Leinwand, ADR-0038), sonst steht sie allein — anders als auf der Leinwand ohne
   ihre Gruppe, denn die Liste zeigt Mitglieder einzeln; das Werkzeug wird Auswählen. Danach öffnet
   dasselbe Kontextmenü wie auf der Leinwand (`listeKontext`, Einträge des Objekts) am Klickpunkt. Rechtsklick auf
   eine Kopfzeile wählt die Gruppe und öffnet das Menü des Objekts (mit „Ungroup“), auf das Bild das Menü des Bilds
   ohne Auswahl. Eine laufende Texteingabe wird bestätigt, Pipette und Bereichsmodus enden wie beim Rechtsklick auf
   der Leinwand. Gesperrte und ausgeblendete Zeilen öffnen ihr Menü ebenso (Entsperren, Einblenden stehen darin). Ein
   zweiter Rechtsklick auf die Liste bei offenem Menü öffnet es für die neue Zeile (wie ADR-0038, Kritik K-2).
2. **Einfügelinie:** Beim Ziehen steht eine orange Linie an der Stelle, an der die Zeile bzw. der Block landet. Die
   möglichen Stellen sind ausdrücklich aufgezählt (`ebenenZiele`), der Zeiger nimmt die nächste. **Würde das Ablegen
   nichts ändern** (eigene Stelle, gleiche Gruppe), steht keine Linie da (F-1284).
3. **Ablegen in eine Gruppe** (ADR-0044): Eine einzelne Zeile hat im Inneren jedes offenen Kastens Stellen über jedem
   Mitglied und unter dem letzten; dort abgelegt wird sie Mitglied dieser Gruppe. Über einer eingeklappten Kopfzeile
   abgelegt (die Mitte des Kopfs ist die nächste Fangstelle) kommt sie zuoberst in die Gruppe. Stellen über dem Kopf und unter dem Kasten liegen
   außerhalb: dort abgelegt verlässt ein Mitglied seine Gruppe. Bleibt eine Gruppe dabei mit einem Mitglied zurück,
   verliert es die Kennung im selben Schritt (wie F-962). Der Zielkasten trägt während des Ziehens einen orangen
   Rahmen. Ein Block (Kopfzeile) landet weiter nur zwischen Einheiten; Gruppen in Gruppen gibt es nicht.
   Umordnen und Gruppenwechsel sind **ein** Rückgängig-Schritt (`canvas.Sitzung.OrdneEbeneIn`). Eine verwaiste Gruppenkennung (Partner gelöscht) zählt dabei nicht als Gruppe (Kritik K-1).
   Bewusst eng: Unter dem letzten Mitglied liegt die Grenze zwischen „im Kasten“ und „heraus“ knapp unter dessen
   Unterkante; der orange Kastenrahmen zeigt, welche gilt, und Strg+Z holt eine aufgelöste Gruppe zurück (Kritik K-4).
   Blättert die Liste beim Ziehen am Rand mit, bestimmt das nächste Bild das Ziel aus der neuen Lage (Kritik K-3).
4. **Neuordnen hält nur den geänderten Abschnitt** (F-1285): Der Schritt von `document.Neuordnen` merkt sich die
   Spanne `[von, bis)` der Stapelfolge, in der sich Stelle oder Objekt ändern, und nur deren Objekte vorher und
   nachher. Ein Blockschritt einer Gruppe (Strg+Bild↑ in Tastenwiederholung) hält damit Gruppe plus Nachbarn statt
   zweimal die ganze Liste. Ein Zug von ganz oben nach ganz unten hält weiterhin die ganze Spanne — das ist die
   Änderung selbst.
5. **Nach dem Verify (03.12.2026, Claude Fable 5.2, F-1327):** Eine eingeklappte oder ausgeblendete Leiste leert den
   Zustand der Ebenenliste, ein zweiter Rechtsklick trifft keine verschwundene Zeile mehr (V-1); in der Überlagerung
   öffnet ein zweiter Rechtsklick auf die Leiste neben der Liste kein Menü für die verdeckte Leinwand (V-2); ein
   Rückgängig während des Ziehens prüft das Ziel neu (V-4).

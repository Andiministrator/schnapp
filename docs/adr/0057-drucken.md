# ADR-0057: Drucken über das Druck-Portal mit dem PDF-Schreiber

## Status
Akzeptiert (Claude Opus 5.5, 29.11.2026, Karte #327 in Sprint 14; Andi 25.11.2026: „Druck-Eintrag, Symbol und
Druckansicht fehlen“; 29.11.: „arbeite selbstständig und ziehe auch selbstständig karten usw.“). Baut auf ADR-0056
(PDF-Schreiber) und ADR-0025 (Portal-Dialoge) auf.

## Kontext
Unter Wayland druckt ein Programm ohne eigenen Druckdialog über das Desktop-Portal `org.freedesktop.portal.Print`
(Version 4): `PreparePrint(parent, title, settings, page_setup, options)` zeigt den Druckdialog des Desktops und
antwortet über `Request.Response` mit `settings`, `page-setup` (Papier `Width`/`Height` und Ränder `Margin*` in mm,
`Orientation` portrait | landscape | reverse-portrait | reverse-landscape) und einem `token`; `Print(parent, title,
fd, options)` druckt die Datei hinter dem Deskriptor, mit `token` ohne zweiten Dialog. Das Format der Datei legt die
Schnittstelle nicht fest; die Umsetzungen (GTK, KDE) nehmen PDF. Eine Vorschau zeigt das Portal selbst nicht vor
`PreparePrint`, weil es den Inhalt erst danach bekommt; KDEs Dialog hat eine eigene Vorschau, die ohne Inhalt leer
bleibt. Die „Druckansicht“ der Karte ist deshalb die Vorschau des Desktops, soweit er eine hat — eine eigene
Vorschau im Editor ist nicht Teil dieser Entscheidung.

## Entscheidung
1. **Auslöser:** Menü Datei → „Print…“ mit **Strg+P** (wie überall), unter „Export…“. Ein eigenes Symbol in der
   Werkzeugleiste gibt es nicht: Die Leiste trägt seit ADR-0031 nur Werkzeuge, und die Menüs zeigen keine Symbole
   (auch Speichern und Export nicht). Kommt eine Knopfleiste für Datei-Handlungen, gehört Drucken dorthin. Grau mit
   Erklärung, solange Speichern, Laden, ein Zug oder ein anderer Dateidialog läuft (wie Export).
2. **Ablauf in einer Goroutine:** Beim Auslösen bestätigt der Editor eine laufende Texteingabe, prüft das Rechenbudget
   (`render.Pruefe`) und nimmt einen Abzug des Dokuments (der Stand, den das Fenster zeigt, auch ungespeichert). Dann
   `PreparePrint` mit Titel = Name der Aufnahme (ohne Pfad), `settings.orientation` vorbelegt nach dem Bild
   (breiter als hoch: landscape), `modal`, `supported_output_file_formats = ["pdf"]`. Antwortet der Dialog mit OK,
   rendert die Goroutine das Bild (`render.Bild`), schreibt das PDF (`pdf.SchreibeBild`) in eine anonyme
   Speicherdatei (`memfd_create`, keine Datei auf der Platte) und ruft `Print` mit dem Deskriptor und dem `token`.
3. **Seite:** aus `page-setup`: Papier in mm → pt (× 72/25,4), bei landscape/reverse-landscape Breite und Höhe
   getauscht, falls das Portal sie hochkant meldet; Rand = größter der vier Ränder (mindestens 0), das Bild eingepasst
   und zentriert, nie größer als bei 96 dpi mal Faktor des Originals (wie der PDF-Export: ein kleines Bildschirmfoto
   erscheint in Bildschirmgröße, ein großes wird verkleinert). Fehlt `page-setup` oder ist es unbrauchbar: A4 hoch bzw.
   quer nach dem Bild, Rand 10 mm.
4. **Meldungen:** Abbruch im Dialog: nichts. Erfolg: „Sent to the printer.“ Kein Portal: „No print dialog available
   (desktop portal missing).“ Fehler: „Could not print: …“ ohne Pfad. Während des Druckens bleibt das Bearbeiten
   möglich; ein zweites Strg+P wartet, bis der erste fertig ist (grau). Schließen des Fensters bricht einen offenen
   Dialog ab (Kontext), ein schon gesendeter Druck läuft beim Desktop weiter.
5. **Keine Spuren** (Kernprinzip 3): Das PDF trägt keine Metadaten (ADR-0056), der Titel nur den Dateinamen der
   Aufnahme; geschwärzter Inhalt ist endgültig, weil das Bild aus `render.Bild` stammt.
6. **Prüfbarkeit:** `internal/portal` bekommt `Dialog.DruckVorbereiten`/`Dialog.Drucke` (Attrappe wie bei den
   Dateidialogen); `internal/ui/drucken.go` mit Nähten `druckVorbereiten`/`druckSenden`. Den echten Dialog prüft nur
   Andi (Echtprobe am Sprintende, Karte #309); im virtuellen KWin gibt es kein Portal.

## Erwogene Alternativen
- **Eigener Druckdialog mit CUPS/IPP**: verworfen, Wayland-fremd, Flatpak-feindlich, viel Arbeit.
- **Datei unter `tmp` statt memfd**: verworfen, eine Kopie des Bilds auf der Platte, die jemand aufräumen muss.
- **Eigene Vorschau vor dem Dialog**: später, eigene Karte, falls die Vorschau des Desktops nicht reicht.

## Konsequenzen
- Neue Texte: „Print…“, Meldungen; neue Taste Strg+P in `tastenTabelle` und Übersicht F1.
- Echtprobe gehört auf die Liste an Karte #309.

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

## Nachtrag 1 (29.11.2026): nach der Kritik (Fable, Commit 3245c15, F-1178 bis F-1186)
- **Antwort von Print (K-1):** xdg-desktop-portal-kde (`src/print.cpp`) gibt nach dem Druck auf einen Drucker den
  Exit-Code von `lpr` so zurück, dass ein Erfolg (0) als Code 2 („anderer Fehler“) ankommt und ein Fehler von `lpr`
  (1) als Code 1. Schnapp wertet Print deshalb eigens aus: 0 „Sent to the printer.“; 2 Hinweis „Handed over to the
  printer; the desktop did not confirm it …“ (kein Fehler, `portal.ErrDruckUnbestaetigt`); 1 nach bestätigtem Dialog
  Fehler „the desktop reported that the print job failed“ (`ErrDruckGescheitert`), nicht Abbruch. Ein Code ≠ 0 von
  PreparePrint heißt „the print dialog ended without a result“ (vorher stand dort „file dialog“). Bei der Echtprobe
  auf einen echten Drucker drucken, nicht in eine Datei.
- **Sperre in beide Richtungen (K-2):** Solange der Druckdialog offen ist (`druckDialogOffen`, die Goroutine setzt
  die Phase nach der Antwort zurück), öffnen Export, Speichern unter, Öffnen und Export mehrerer keinen Dialog, ihre
  Einträge sind grau; Rendern und Senden danach sperren nichts.
- **Schließen (K-3):** Ist der Dialog bestätigt, wartet `zerstoert` nach dem Notspeichern höchstens 10 s auf das
  Senden (`druckAbwarten`); was nicht mehr hinausgeht oder scheitert, steht auf der Fehlerausgabe. Ein offener Dialog
  endet mit dem Kontext des Fensters.
- **Seite (K-5, K-8):** Getauscht wird nur bei quer gewählt und hochkant gemeldet (KDE meldet die Papiergröße
  ungedreht); breit definiertes Papier (Ledger) bleibt. Längen über 14 400 pt werden vor der Prüfung des Rands
  begrenzt; eine unbrauchbare Seite meldet „the page from the print dialog cannot be used“ ohne inneren Text.
- **Bedienung (K-6):** Strg+P wirkt in der Texteingabe nicht (wie Strg+Umschalt+E); per Menü bestätigt `fuehreAus` den
  Text zuvor (Punkt 2 gilt damit für den Menüweg). Der Eintrag ist während eines Zugs, Ladens oder Speicherns grau mit
  Erklärung („Finish the current action first.“), bei offenem Druckdialog „The print dialog is open.“
- **Orientation (K-7):** `reverse_landscape` mit Unterstrich gilt ebenfalls als quer.
- **Keine Datei auf der Platte (K-9):** gilt für Schnapp; KDE kopiert den Inhalt des Deskriptors für `lpr` in eine
  eigene temporäre Datei. Den Namen des Druckauftrags bestimmt KDE, der Titel dient dem Dialog.
- **Tests (K-4):** Budget, Abzug (Änderung während des offenen Dialogs gehört nicht in den Druck), Kontext des
  Fensters, Titel ohne Aufnahme, Faktor des Originals, Antwortcodes, Sperren, Zerstören; dazu ein Bus-Test des echten
  Transports gegen eine Portal-Attrappe auf eigenem `dbus-daemon` (`TestDruckAufEigenemBus`: Signaturen, Deskriptor mit
  Inhalt, Token); Mutanten DR20–DR41.

## Erwogene Alternativen
- **Eigener Druckdialog mit CUPS/IPP**: verworfen, Wayland-fremd, Flatpak-feindlich, viel Arbeit.
- **Datei unter `tmp` statt memfd**: verworfen, eine Kopie des Bilds auf der Platte, die jemand aufräumen muss.
- **Eigene Vorschau vor dem Dialog**: später, eigene Karte, falls die Vorschau des Desktops nicht reicht.

## Konsequenzen
- Neue Texte: „Print…“, Meldungen; neue Taste Strg+P in `tastenTabelle` und Übersicht F1.
- Echtprobe gehört auf die Liste an Karte #309.

## Hinweis (30.11.2026): Ausgabeskala (ADR-0059 Nachträge 3 und 4)

„Nie größer als bei 96 dpi mal Faktor des Originals“ gilt für die Ansicht: Mit Ausgabeskala druckt Schnapp das
skalierte Bild bei 96 dpi mal Faktor mal wirksamer Skala (`druckFaktor`), die größte Druckgröße bleibt also gleich.

## Hinweis (30.11.2026): Bildeffekte (ADR-0060)

Mit Bildeffekten (Rahmen, Schlagschatten) gilt die Effektgröße statt der Ansicht, siehe ADR-0060 Punkte 4 bis 6 und
Nachtrag 1.

## Nachtrag 2 (05.12.2026, Karte #445): eigene Vorschau vor dem Druckdialog
Andi nach der Echtprobe: Der Druckdialog von KDE zeigt keine Vorschau. Schnapp zeigt deshalb vor dem Dialog eine eigene
(löst „Eigene Vorschau vor dem Dialog: später“ unter Erwogene Alternativen ab).

1. **Tafel „Print“:** Strg+P bzw. Datei → „Print…“ öffnet eine modale Tafel wie „Image size…“ (ADR-0059 Nachtrag 6:
   abgedunkelt, Zeigerziel über dem ganzen Fenster, die Tafel hält den Tastaturfokus). Links die Seite: weißes Papier
   im richtigen Seitenverhältnis, der Rand als gestrichelte Linie in grau-400, darin das Bild, so wie es gedruckt
   wird. Rechts die Wahl:
   - **Paper:** A4, A5, A3, Letter, Legal. Voreinstellung Letter, wenn das Land der Sprache (`LC_PAPER`, sonst
     `LC_ALL`, sonst `LANG`) US oder CA ist, sonst A4.
   - **Orientation:** Automatic (quer, wenn das gedruckte Bild breiter als hoch ist; bisheriges Verhalten), Portrait,
     Landscape.
   - **Size:** „Shrink to fit“ (Voreinstellung, bisheriges Verhalten: eingepasst, nie größer als 96 dpi mal Faktor,
     Punkt 3) oder „Fit to page“ (füllt die bedruckbare Fläche, auch größer).
   - **Margin:** Millimeter, 0 bis 50, Voreinstellung 10.
   Darunter Bildgröße auf dem Papier in mm und der Satz „The print dialog that follows chooses the printer and can
   still change paper and orientation.“ Knöpfe „Cancel“ und „Print…“ (Hauptaktion). Enter druckt, Esc schließt,
   Tab wandert; Paper/Orientation/Size schalten mit Pfeil links/rechts bzw. Leertaste reihum.
2. **Ein Abzug, einmal gerendert:** Beim Öffnen prüft die Tafel das Budget, nimmt den Abzug und rendert das Bild
   (`render.Bild`) in einer Goroutine; bis dahin steht „Preparing preview…“ und „Print…“ ist grau. Gedruckt wird genau
   dieses Bild (kein zweites Rendern). Weil die Tafel modal ist, ändert sich das Dokument dazwischen nicht.
3. **Wahl als Vorbelegung:** „Print…“ schließt die Tafel und ruft PreparePrint wie bisher, aber mit der gewählten
   Ausrichtung (`orientation`) und dem Papier in `page_setup` (`PPDName`/`Name`, `Width`/`Height` in mm, die vier
   Ränder) — ob KDE das übernimmt, klärt die Echtprobe. Für die Seite gilt danach: Papier und Ausrichtung aus der
   Antwort des Dialogs (wie bisher), sonst die der Tafel; Rand = größerer aus Tafel und Dialog; Size aus der Tafel.
4. **Gemerkt** wird die Wahl nur im Fenster (bis zum Schließen), nicht in den Einstellungen.
5. **Sperren** wie bisher (Punkt 1, Nachtrag 1): Die Tafel öffnet nicht, solange Speichern, Laden, ein Zug, ein Druck
   oder ein Dateidialog läuft; während sie offen ist, sperrt sie wie die übrigen Tafeln.

## Nachtrag 3 (05.12.2026, Sitzungs-Kritik zu Karte #445, F-1525 bis F-1530)
1. **Keine Änderung hinter der Tafel (B-1):** Solange Druck- oder Exporttafel offen ist, wechselt die Aufnahme nicht
   (`wechselAnfrage` lehnt ab) und die Antwort eines Lesens der Zwischenablage wartet; ein laufendes Lesen sperrt das
   Öffnen der Tafeln. Ein Wechsel schließt beide Tafeln (`uebernimm`).
2. **Eine Größe für Automatic (B-3):** Vorbelegung, Anzeige und Seite richten sich nach dem gerenderten Bild
   (Ausgabegröße), nicht nach der Effektgröße.
3. **Rand begrenzen statt löschen (B-4):** Ein unsinniger Rand des Dialogs fällt allein weg; der Rand der Tafel gilt,
   höchstens ein Viertel der kürzeren Papierseite.
4. **Papier-Voreinstellung (B-6, löst die Reihenfolge in Nachtrag 2 Punkt 1 ab):** LC_ALL, dann LC_PAPER, dann LANG
   (POSIX); Letter in US, CA, MX, PH, CL, CO, VE, PR, CR, GT, PA, SV, DO, NI.
5. **Offen (Karte):** `druckStarten` ist nur noch der Weg der Tests (B-7); höchstens ein Vorschau-Rendern zugleich und
   die Tafel unter 400 dp Breite (B-9). Erledigt mit Nachtrag 4.

## Nachtrag 4 (05.12.2026, Karten #477 und #478, F-1531, F-1533)
1. **Ein Weg zum Druckdialog (F-1531):** `druckStarten` ist gestrichen; Strg+P und Menü öffnen immer die Tafel, die
   Tests drucken über sie (`druckUeberTafel`).
2. **Ein Vorschau-Rendern zugleich (F-1533, gilt für Druck- und Exporttafel):** Das Rendern gehört dem Fenster
   (`editor.vl`, `internal/ui/vorschaurender.go`), nicht der Tafel. Öffnet eine Tafel, während eins läuft, hängt sie
   sich an, wenn es dasselbe Dokument im selben Verlaufsstand (`Dokument.Stand`) ist, und nimmt dessen Abzug (kein
   zweiter); sonst nimmt sie ihren Abzug sofort, gerendert wird er erst, wenn das laufende endet („Preparing preview…“
   bleibt so lange stehen). Ein Ergebnis, auf das keine offene Tafel wartet, fällt weg. Ein laufendes Rendern lässt
   sich nicht abbrechen (`render.Bild` kennt keinen Kontext); die Wartezeit ist höchstens die eines Renderns.
3. **Ein Kodieren zugleich:** Das Kodieren der Exporttafel bleibt beim Schließen gemerkt; ein neues beginnt erst nach
   seinem Ende, sein Ergebnis trägt eine alte Nummer (`gen`) und fällt weg.
4. **Schmale Fenster:** Die Tafel ist nie breiter als das Fenster (`vorschauTafelBreite`). Das Wahlfeld bekommt
   mindestens 120 dp; dafür schrumpfen erst der Kasten der Vorschau, dann die Beschriftung (`vorschauSpalten`).
5. **Nachtrag aus der Sitzungs-QA (06.12.2026, F-1534, F-1535):** `druckSeite` lebt nur noch im Testpaket,
   `druckeDokument` bekommt immer das gerenderte Bild der Tafel. Nach dem Ende eines Renderns gibt das Fenster auch
   den Stand (Dokument) frei, sonst hielte es nach einem Wechsel das verlassene Dokument samt Verlauf.

## Nachtrag 5 (06.12.2026, Sprint-Abschluss 15, Kritik A-1, F-1569): Schwärzen bei offenem Druckdialog
Der Druckdialog des Portals ist kein modales Kind des Fensters; das Fenster bleibt bedienbar (gesperrt sind nur die
anderen Dateidialoge). Eine Schwärzung in dieser Zeit erreichte den Druck nicht, er trug das Bild der Tafel. Seitdem
merkt `druckLos` Dokument und Schwärzstand des Abzugs; `druckPruefen` setzt zu Beginn und am Ende jedes Bilds die Marke
`druck.veraltet`, sobald das Fenster ein anderes Dokument zeigt (Wechsel) oder der Schwärzstand abweicht. Die Goroutine
prüft die Marke nach der Antwort des Dialogs und druckt dann nicht (`errDruckVeraltet`); die Fußzeile sagt „Not
printed: … Print again.“, ein neuer Druck rendert den jetzigen Stand. Wie beim Export (Sitzungs-Kritik A-1) wird nicht
still neu gerendert: Der Dialog hat Ausrichtung und Papier nach dem alten Bild vorbelegt. Tests
`internal/ui/druck_schwaerzen_test.go`, Mutanten DR48–DR51.


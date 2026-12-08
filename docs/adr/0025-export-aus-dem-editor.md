# ADR-0025: Export aus dem Editor (PNG, JPG, SVG) über den Dateidialog des Portals

## Status
Akzeptiert (Claude Opus 5.5, 20.11.2026, Karte #90 in Sprint 6). Andi hat die Karte freigegeben („Export-Dialog im
Editor für PNG, JPG, SVG; weitergeben ohne Bearbeitungsdaten“), die Einzelheiten nicht vorgegeben. Setzt A-50 teilweise
um (PDF und Dateinamen-Schema folgen).

## Kontext
`fileformat` kann PNG, JPG und SVG ohne Bearbeitungsdaten schreiben (ADR-0008); der Editor speichert bisher nur die
Arbeitsdatei in die Bibliothek. Zum Weitergeben braucht es „Exportieren unter …“ mit Ort und Format. Gio hat keinen
Dateidialog. Unter Wayland ist der übliche Weg das Desktop-Portal `org.freedesktop.portal.FileChooser` über D-Bus: KDE
zeigt seinen eigenen Dialog (mit Rückfrage beim Überschreiben), Flatpak bekommt Schreibrecht genau für die gewählte
Datei. `godbus` ist schon Abhängigkeit (Aufnahme, ADR-0007/ADR-0011). Ein eigener Dialog in Gio wäre viel Arbeit und
fremd; `zenity`/`kdialog` wären Laufzeit-Fremdprogramme (ADR-0011).

## Entscheidung

1. **Auslöser:** Knopf „Export…“ in der Werkzeugleiste (vor „Speichern“, rechts außen bleibt „Speichern“; die Leiste
   bricht seit F-148 um) und Tastenkürzel **Strg+Umschalt+E** (wie „Exportieren als“ in GIMP). Während der Texteingabe
   wirkungslos (wie Strg+C).
2. **Dialog:** Portal `FileChooser.SaveFile` auf dem Sitzungsbus, Elternfenster leer (Gio gibt kein xdg-foreign-Handle
   heraus), `modal` wahr, `current_name` = Name des Dokuments mit `.png`, Filter in dieser Reihenfolge: PNG
   (`image/png`), JPEG (`image/jpeg`), SVG (`image/svg+xml`); `current_filter` PNG. Die Antwort kommt asynchron über das
   Signal `Request.Response`; der Editor wartet in einer Goroutine und weckt das Fenster per `Invalidate`, geschrieben
   wird in der eigenen Ereignisschleife (wie die Signalwache, F-77). Abbruch im Dialog (Antwort 1) tut nichts und meldet
   nichts.
3. **Format:** aus der Dateiendung der gewählten URI (`.png`, `.jpg`/`.jpeg`, `.svg`, Groß-/Kleinschreibung egal);
   ohne bekannte Endung aus dem gewählten Filter, und die passende Endung wird angehängt. Nur `file://`-URIs; andere
   lehnt der Editor mit Meldung ab.
4. **Inhalt:** PNG und JPG aus demselben Renderer wie Arbeitsdatei und Zwischenablage (ADR-0020), JPG mit Qualität 90
   (Transparenz auf Weiß); SVG über `fileformat.ExportiereSVG`. Keine `snAP`/`snAO`-Blöcke, keine Metadaten mit Pfaden,
   Programm- oder Rechnernamen (Kernprinzip 3). Geschwärztes ist darin endgültig wie in jedem Export (ADR-0008); der
   bestehende Test über alle Exporte muss den Editor-Weg mit abdecken.
5. **Schreiben:** in eine temporäre Datei im Zielordner, dann umbenennen (nie eine halbe Datei am Ziel); Rechte 0644.
   Das Überschreiben bestätigt der Dialog. Fehler erscheinen übersetzt in der Statusleiste, Erfolg als „Exported to
   <Dateiname>“ (nur Name, kein Ordner).
6. **Ohne Portal** (kein Dienst, Fehler beim Aufruf): Meldung in der Statusleiste, kein Rückfall auf eine
   Ersatzablage — still woanders hinzuschreiben wäre schlimmer als nicht zu exportieren.

## Konsequenzen
- Neue Oberflächentexte (Englisch, Deutsch in `po/de.po`): Knopf, Filter-Namen, Meldungen.
- Die Portal-Anbindung liegt außerhalb von `ui` in einem testbaren Paket (Aufbau der Anfrage, Auswertung der Antwort
  und der URI mit Attrappe statt echtem Bus); `ui` ruft nur auf.
- Rendern und Schreiben laufen im Fensterthread wie Speichern und Kopieren (F-143, F-178); große Dokumente frieren das
  Fenster kurz ein, bis die Karte zu F-143 das ändert.
- PDF-Export und ein Dateinamen-Schema bleiben offen (A-50).

## Nachtrag 1 (20.11.2026): Nacharbeit aus der Kritik (Fable)

- **Rechte (A-3), ersetzt Punkt 5 „Rechte 0644“:** Die temporäre Datei entsteht mit `O_EXCL` und Modus 0666; der Kern
  wendet die umask an. Ersetzt der Export eine vorhandene reguläre Datei, übernimmt die neue deren Rechte (eine 0600-Datei
  bleibt 0600). Ein Fehler beim Übernehmen der Rechte (etwa exFAT) bricht nicht ab, er erscheint nur im Debug-Log. Es gibt
  keinen festen Wert mehr.
- **Kein stilles Überschreiben bei angehängter Endung (A-1):** Hängt der Editor die Endung an (der Dialog bestätigte
  nur den Namen ohne Endung) und gibt es das Ziel schon, schreibt er nicht, sondern meldet „A file with this name
  already exists: <Dateiname>“. Bestätigt der Dialog den vollständigen Namen, bleibt das Ersetzen wie in Punkt 5.
- **Getrennte Busverbindung (A-2):** Schließt der Bus die Verbindung, während der Dialog offen ist, beendet das
  Abonnement seine Goroutine und liefert einen Fehler (`ErrVerbindung`); `Speichern` kehrt damit zurück, der
  Export-Knopf wird wieder bedienbar. Endet der Kontext, während `SaveFile` noch läuft, wird die Anfrage unter dem
  erwarteten Pfad geschlossen (A-8).
- **Absenderprüfung (A-7):** Die Match-Regel für `Request.Response` nennt den Absender `org.freedesktop.portal.Desktop`;
  zusätzlich verwirft der Filter Signale, deren Absender weder dieser Name noch dessen eindeutiger Besitzer ist
  (`GetNameOwner` beim Anmelden; scheitert das, gilt nur der Name).
- **Meldungen (A-6, A-12):** Fehler des Exports erscheinen übersetzt und ohne Pfad (bei Betriebssystemfehlern nur die
  Ursache). Solange der Dialog offen ist, zeigt die Statusleiste „File dialog is open.“; der Dialogtitel heißt „Export“
  ohne Auslassungspunkte. Ein laufender Text wird vor dem Schreiben bestätigt, ein laufendes Ziehen lehnt den Export
  ab (A-5).
- **Offen vor einer Flathub-Einreichung (A-9, nur Hinweis, nicht umgesetzt):** Unter Flatpak gibt das Dokumenten-Portal
  nur Schreibrecht auf die gewählte Datei. Die temporäre Datei daneben und die angehängte Endung liegen außerhalb
  dessen; Punkt 5 funktioniert dort so nicht und braucht dann einen anderen Weg (etwa direkt in die gewählte Datei
  schreiben oder den Dateideskriptor des Portals nutzen).

## Nachtrag 2 (20.11.2026): Verify der Nacharbeit (Fable)

- **Besitzer des Portals nachschlagen (N-1):** Der Bus nennt als Absender eines Signals immer den eindeutigen Namen
  (`:1.x`), nie `org.freedesktop.portal.Desktop`. Ist der Besitzer beim Anmelden noch unbekannt (das Portal startet
  erst mit `SaveFile` per Aktivierung), fragt die Prüfung ihn beim ersten fremden Absender erneut ab; sonst verwürfe
  sie die echte Antwort, und der Export hinge. Ersetzt den Satz „scheitert das, gilt nur der Name“ aus Nachtrag 1.
- **Rechte vor dem Schreiben (N-2):** Ersetzt der Export eine vorhandene Datei, bekommt die temporäre Datei deren
  Rechte, bevor der Inhalt geschrieben wird — sie ist nie offener als das Ziel.
- **Symbolischer Link als Ziel (N-3):** Geschrieben wird in die Datei, auf die der Link zeigt, mit deren Rechten; der
  Link bleibt. Ein Link ins Leere wird abgelehnt.
- **Angehängte Endung ohne Ersetzen (N-4):** Hat der Editor die Endung angehängt, legt er die Datei per hartem Link an,
  der an einem inzwischen entstandenen Ziel scheitert (`ErrZielVorhanden`), statt nur vorher zu prüfen. Kann das
  Dateisystem keine harten Links, wird bestmöglich vorher geprüft. Ein Prüffehler außer „nicht vorhanden“ (etwa keine
  Rechte) erscheint als solcher, nicht als „vorhanden“.

## Nachtrag 3 (21.11.2026): Rückfall ohne temporäre Datei (F-196, Karte #134)

**Status:** Akzeptiert (Claude, Andi informiert; umgesetzt von Claude Sonnet 5.5). *Karte berichtigt 21.11.2026 abends
(F-327): F-196 liegt auf #134, nicht auf #94.*

- Darf neben dem Ziel keine temporäre Datei entstehen (`EACCES`/`EPERM`/`EROFS`), schreibt `SchreibeAtomar` ein **vorhandenes, reguläres, beschreibbares** Ziel direkt (`O_TRUNC`), nachdem das Dokument vollständig in den Speicher gerendert wurde; ein Renderfehler lässt das Ziel unberührt. Das ist nicht atomar und steht im Debug-Log. *Seit Nachtrag 4 mit Sicherung des alten Inhalts und `O_NOFOLLOW`.* `SchreibeOhneErsetzen` und neue Ziele behalten den bisherigen Fehler.
- **Offen (nur unter Flatpak prüfbar):** Das Dokumenten-Portal gibt nur die gewählte Datei frei. Eine angehängte Endung führt zu einem anderen, nicht freigegebenen Namen. Die richtige Lösung ist, die Endung dem Dialog zu überlassen (Vorschlagsname `current_name` mit Endung je Filter) und unter `/run/user/<uid>/doc/` nie anzuhängen. Das braucht einen Flatpak-Bau zur Prüfung (Finding F-196 bleibt offen bis Flathub).

## Nachtrag 4 (21.11.2026): Rückfall mit Sicherung (F-322, Karte #136)

**Status:** Akzeptiert (Claude, Andi informiert).

- Der direkte Schreibweg aus Nachtrag 3 kürzt das Ziel, bevor der neue Inhalt steht. Er liest deshalb die vorhandene
  Datei vorher in den Speicher, höchstens `MaxRueckfallAlt` (256 MiB), und nur, wenn die gelesene Länge der Größe beim
  `Lstat` gleicht und es dieselbe Datei ist. Größere oder veränderte Dateien werden nicht direkt beschrieben, es gilt der
  ursprüngliche Fehler.
- Scheitern `Write`, `Sync` oder `Close`, schreibt er den alten Inhalt zurück und meldet den Schreibfehler. Misslingt
  auch das, endet der Export mit `ErrZielBeschaedigt`, und die Statusleiste nennt die Datei ausdrücklich als beschädigt.
- Ziel und Sicherung werden mit `O_NOFOLLOW` geöffnet.
- Der Rückfall bleibt auch im gewöhnlichen schreibgeschützten Ordner: Er greift dort nur, wenn die gewählte Datei selbst
  beschreibbar ist, und dann ist der Wunsch, genau diese Datei zu ersetzen, erfüllbar. Unter Flatpak (Dokumenten-Portal)
  ist er der einzige Weg.
- Nicht abgedeckt bleibt ein Prozessabbruch oder Stromausfall zwischen Kürzen und Zurückschreiben (nicht atomar, bewusst).
- *Ergänzt 21.11.2026 abends (F-330, Karte #144):* Das Ziel wird ohne `O_TRUNC` geöffnet (`O_NOFOLLOW`, `O_NONBLOCK`),
  über den geöffneten Deskriptor als reguläre Datei und mit `os.SameFile` gegen die gesicherte Datei geprüft und erst
  dann per `Truncate(0)` gekürzt; dasselbe beim Zurückschreiben. Tauscht jemand den Namen zwischen Sichern und Öffnen,
  bleibt die fremde Datei unverändert, ein untergeschobenes FIFO blockiert nicht. Offen und nur unter Flatpak prüfbar:
  ob `Truncate` nach dem Öffnen auf dem FUSE des Dokumenten-Portals geht (F-196).
- *Ergänzt 21.11.2026 abends (F-338, Karte #149):* Das Ziel wird **einmal** geöffnet (`O_RDWR|O_NOFOLLOW|O_NONBLOCK`);
  Sichern, Kürzen, Schreiben und Wiederherstellen laufen über diesen einen Deskriptor. Damit sichert der Rückfall genau
  den Inhalt, den er dann überschreibt, und stellt ihn in genau diese Datei wieder her — auch wenn der Name inzwischen
  woanders hinzeigt oder das Dateisystem die Inode einer gelöschten Datei wiederverwendet hat. Hält ein anderes
  Programm eine Lease, scheitert das Öffnen mit `O_NONBLOCK` sofort mit `EAGAIN`; es wird bis zu 20-mal im Abstand von
  50 ms wiederholt, danach gilt der Fehler der temporären Datei (Datei unverändert). Offen und nur unter Flatpak
  prüfbar: ob das Dokumenten-Portal `O_RDWR` zulässt (F-196).
- *Ergänzt (F-344, Karte #153):* `ErrZielBeschaedigt` nur, wenn die Datei verändert wurde (Kürzen gelang) und die
  Wiederherstellung scheiterte; scheitert schon das erste Kürzen, kommt die Ursache zurück. Ein `Close`-Fehler nach
  gelungenem `Sync` ist kein Exportfehler (der Inhalt steht vollständig), er geht in die Diagnose.

## Hinweis (25.11.2026): Dialog zum Öffnen

Das Paket `internal/portal` kennt seit Karte #326 auch `FileChooser.OpenFile` (`Dialog.Oeffnen`, gemeinsamer Ablauf
`Dialog.dialog`); Bedienung und Entscheidung stehen in ADR-0026 Nachtrag 11.

## Nachtrag 5 (05.12.2026, Karte #454): Export mit Vorschau
Andi: Beim Export soll vor dem Dateidialog eine Vorschau stehen — das Ergebnis so, wie es in die Datei geht. Der
Web-Vergleich (Original und komprimiertes Bild nebeneinander) wird ein eigener Menüpunkt (Karte #455) und baut auf
denselben Teilen auf.

1. **Tafel „Export“:** Strg+Umschalt+E bzw. Datei → „Export…“ öffnet eine modale Tafel wie „Print“ (ADR-0057
   Nachtrag 2). Links das Bild, wie es in die Datei geht (Ausgabeskala und Bildeffekte eingerechnet; bei JPEG das
   wieder gelesene JPEG, also mit seinen Artefakten, Durchsichtiges auf Weiß; SVG und PDF zeigen das gerenderte Bild),
   auf Schachbrett, eingepasst. Rechts **Format** (PNG, JPEG, SVG, PDF; reihum), bei JPEG **Quality** 1 bis 100
   (Voreinstellung 90 wie bisher, Punkt 4), darunter Größe in Pixeln und die **Dateigröße** (kodiert im Hintergrund;
   bis dahin „…“). Knöpfe „Cancel“ und „Export…“.
2. **Kodieren im Hintergrund:** Beim Öffnen wird der Abzug einmal gerendert; jede Änderung von Format oder Qualität
   kodiert das Bild neu in einer Goroutine, höchstens eine zugleich, die jüngste Wahl gewinnt (Zähler). Kodiert wird in
   den Speicher mit denselben Funktionen wie beim Schreiben.
3. **Danach der Dialog:** „Export…“ schließt die Tafel und öffnet den Dateidialog wie bisher, aber mit dem gewählten
   Format als aktuellem Filter und der passenden Endung im Namen. Geschrieben wird wie bisher nach der Endung der
   gewählten Datei (Punkt 3); die gewählte JPEG-Qualität gilt für JPEG. Wählt der Dialog ein anderes Format, gilt dieses.
4. **Gemerkt** wird die Wahl (Format, Qualität) nur im Fenster. `--export` und MCP bleiben bei Qualität 90.
5. **Sperren** wie bisher (Punkt 1 und Hinweise): nicht während Zug, Laden, Speichern oder eines anderen Dateidialogs;
   die Tafel ist modal.

## Nachtrag 6 (05.12.2026, Sitzungs-Kritik zu Karte #454, F-1525, F-1526, F-1529)
1. **Geschrieben wird das Bild der Tafel (B-2, präzisiert Nachtrag 5 Punkt 3):** Abzug, gerendertes Bild und Wahl der
   Tafel bleiben bis zur Antwort des Dateidialogs (`exportAuftrag`); geschrieben wird daraus (`export.Kodiere`, SVG aus
   dem Abzug), nicht aus dem Stand des Fensters und ohne zweites Rendern.
2. **Qualität nur bei JPEG in der Tafel (B-5):** Die gewählte Qualität gilt, wenn die Tafel beim Bestätigen JPEG zeigte;
   wählt erst der Dialog JPEG, gilt 90.
3. **Sperren (B-1):** wie ADR-0057 Nachtrag 3 Punkt 1; die Tafel öffnet auch nicht während des Speicherns.
4. **Dateigröße** in B, kB (Teilung durch 1000) und MB; das Schachbrett ist das der Leinwand (B-8).

## Nachtrag 7 (06.12.2026, Sitzungs-QA, F-1547)
GIF ist der fünfte Filter (ADR-0067), PNG kann eine Palette tragen (ADR-0068 Punkt 1); die Exporttafel zeigt dafür
„Colors“, „Dithering“ und die Farbfelder. Das Format von Nachtrag 5 Punkt 1 läuft reihum über PNG, JPEG, SVG, PDF und
GIF. Wählt der Dateidialog über die Endung ein anderes Format als die Tafel, gilt die Palette der Tafel für das
geschriebene Format (GIF immer, PNG mit gesetztem „Colors“; `exportAuftrag.optionen(f, …)`, F-1544).

## Nachtrag 8 (06.12.2026, Rückmeldung Andi aus der Echtprobe, Karte #486): Auswahllisten und Regler
**Status:** Akzeptiert (Claude Opus 5.5).

Andi: „könnten die Dialoge wie Format, Farben usw. beim Exportieren nicht Select-Menüs sein? und die Qualität beim
JPEG-Exportieren (vielleicht auch Farben bei GIF und andere) ein Slider?“ Die Felder mit „‹ ›“ zeigen nicht, was es
zur Wahl gibt, und eine Zahl von 1 bis 256 ist mit Pfeiltasten mühsam.

1. **Auswahlliste für „Format“** in Export- und Web-Tafel: Ein Klick auf das Feld (oder Leertaste/Enter mit Fokus
   darauf, Alt+↓) klappt eine Liste aller Formate auf, über dieselbe Menü-Mechanik wie die Auswahllisten der
   Einstellungstafel (eigene Liste der Menü-Mechanik mit Anker am Feld, Einträge mit `tu`, der aktuelle Eintrag
   markiert, Esc schließt, der Fokus geht zurück an die Tafel). ←/→ und ↑/↓ wechseln das Format weiter reihum, ohne
   die Liste. Das Feld zeigt statt „‹ ›“ ein Dreieck ▾ wie die übrigen Auswahlfelder.
2. **Regler mit Wertfeld** wie in der Web-Tafel (ADR-0069) für JPEG-Qualität (1–100), WebP-Qualität (1–100) und die
   Zahl der Farben bei GIF und PNG mit Palette (2–256): eine Zeile mit Titel, Wertfeld (Tippen, ←/→ ±1, Umschalt ±10
   wie bisher) und darunter bzw. daneben ein Regler; Ziehen ändert den Wert laufend, kodiert wird wie bisher im
   Hintergrund (die jüngste Wahl gewinnt).
3. **Schalter als Kästchen** statt umschaltender Felder: „Dithering“ (an/aus), „Lossless“ bei WebP (an: kein
   Qualitätsregler; aus: Regler 1–100, Voreinstellung 90) und „Reduce colors“ bei PNG (an: Farbregler und Palette;
   aus: alle Farben). Leertaste schaltet ein Kästchen mit Fokus.
4. Tab-Folge, Rollen der Tafel (F-1543, F-1553) und das Gedächtnis der Wahl im Fenster bleiben; Kommandozeile und MCP
   ändern sich nicht. Die Mutanten der Tafeln (`exportvorschau.json`, `gif.json`, `webp.json`, `webexport.json`)
   werden an die neue Bedienung angepasst, nicht gestrichen.
5. **Umgesetzt (Karte #486):** Liste `listeTafelWahl` (`internal/ui/tafelwahl.go`, Einträge mit `tu`, Anker am
   Formatfeld, Fokus beim Schließen zurück an die offene Tafel über `menueSchliesse`, auch in der Web-Tafel). Enter,
   Leertaste und Alt+↓ am Formatfeld öffnen die Liste; Enter exportiert dort nicht mehr. Werte über 256 bzw. 100 werden
   begrenzt; „alle Farben“ bzw. „verlustfrei“ gibt es nur über das Kästchen (`ezSchalter`; WebP merkt die zuletzt
   gewählte Qualität in `webpVerlust`, Voreinstellung 90). Das Kästchen Dithering schaltet nur per Klick oder Leertaste.
   Der Regler steht neben dem Wertfeld, unter 100 dp Platz darunter (`exportReglerUnten`), gezeichnet von
   `zeichneTafelRegler` (auch Web-Tafel). Die UI-Tests ersetzen den Exportdialog in `TestMain` durch eine Attrappe
   (F-1559). Tests `exporttafel_auswahl_test.go`, Mutanten EV14–EV28, WE24–WE28, Sichtprobe
   `scripts/drehbuecher/exporttafel-486.txt`.
6. **Nach der Sitzungs-Kritik (F-1564 bis F-1566):** Wurde nach „Export…“ geschwärzt, verwirft `exportFertig` mit dem
   alten Abzug auch die festgehaltenen und gestrichenen Farben ([S], wie F-1541); die gemerkte PNG-Palette gilt nur,
   wenn die Tafel PNG oder GIF zeigte; `uebernimm` schließt auch eine offene Liste der Formate. Tests
   `internal/ui/exportauftrag_test.go`, Mutanten EV29–EV31, WE29–WE32.

## Nachtrag 9 (06.12.2026, F-196, Karte #134): Keine Endung unter dem Dokumenten-Portal
Unter Flatpak liefert der Speichern-Dialog eine Adresse unter dem Dokumenten-Portal (`$XDG_RUNTIME_DIR/doc/…`,
`/run/user/<uid>/doc/…`, `/run/flatpak/doc/…`). Das Portal gewährt genau diese eine Datei; ein angehängtes `.png` ergäbe
einen neuen Namen ohne Schreibrecht, und der Export scheiterte.

1. **Erkennen:** `portal.UnterDokumentenPortal(pfad)` (nach `filepath.Clean`, komponentenweise; relative Pfade und ein
   leeres `XDG_RUNTIME_DIR` zählen nicht; Umgebung und Benutzerkennung über Nähte).
2. **Keine Endung anhängen:** `export.WaehleOrt(pfad, filter, imPortal)`: Unter dem Portal ohne bekannte Endung gilt das
   Format des Filters, der Pfad bleibt unverändert, `angehaengt` ist false (also auch kein `PruefeAngehaengt`; das Portal
   hat die Ersetzen-Rückfrage schon gestellt). Eine bekannte Endung entscheidet wie bisher; außerhalb des Portals gleicht
   `WaehleOrt` `Waehle`. `exportFertig` schreibt eine Diagnosezeile.
3. **`current_name`** trägt weiter die Endung des vorgewählten Filters (alle sechs Formate, Test).

**Grenze:** Der Rückfall aus Nachtrag 3 und 4 bleibt unverändert; ob er auf dem FUSE des Portals geht (Tausch per
`rename`), prüft die Echtprobe. Ein Portal-Pfad ohne Endung mit Filter und Inhalt ohne Endung bleibt eine Datei ohne Endung.

## Nachtrag 10 (07.12.2026, F-1604): Auch „Speichern unter“ und das Einstellungs-Archiv
Zwei weitere Wege hängten unter dem Dokumenten-Portal noch eine Endung an (Rest von F-196): „Kopie speichern unter“
(`internal/ui/speichernunter.go`, `.png`) und der Export des Einstellungs-Archivs (`internal/ui/einstellungen_archiv.go`,
`.json`, ADR-0064).

1. **Gleiche Regel wie Nachtrag 9:** Liegt der Pfad unter `portal.UnterDokumentenPortal`, bleibt er unverändert; es wird
   keine Endung angehängt und `PruefeAngehaengt` entfällt (das Portal hat die Ersetzen-Rückfrage schon gestellt). Beide
   Wege schreiben eine Diagnosezeile, wenn die Endung fehlt. Außerhalb des Portals bleibt alles wie bisher.
2. **Unverändert:** Sperren (offene Datei, Ablage, Einstellungsordner) und Symlink-Prüfung laufen auf dem Portal-Pfad wie
   auf jedem anderen.
3. Tests `TestSpeichernUnterUnterDokumentenPortalOhneEndung`, `TestArchivExportUnterDokumentenPortalOhneEndung`, Mutanten
   DR1–DR6 (`scripts/mutanten/dokumentenportal-rest.json`).

## Nachtrag 11 (08.12.2026, ADR-0077, QA Q-1): Metadaten nur mit „Include metadata“

Exporte aus Export- und Web-Tafel schreiben Titel, Autor, Copyright, Beschreibung und Schlagworte, wenn das Kästchen
„Include metadata“ gesetzt ist (Voreinstellung aus); ohne Kästchen bleibt jeder Export Byte für Byte wie bisher. Formen
je Format und Grenzen: ADR-0077 Punkt 5.

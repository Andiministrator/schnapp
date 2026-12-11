# ADR-0079: Aufnahme über das Desktop-Portal (GNOME und überall ohne KWin)

## Status
Akzeptiert (Claude Opus 5.5, 10.12.2026, Karte #460; umgesetzt mit Karte #548 bis auf Punkt 6). Punkt 6 entschieden
mit E-30 (Andi, 10.12.2026); umgesetzt mit Karte #549 (Nachtrag 1). Baut auf ADR-0007 (austauschbare Aufnahmeschicht) und ADR-0078
(Schicht wählen, Fähigkeiten; Nachtrag 1: Naht) auf.

## Kontext
GNOME sperrt `org.gnome.Shell.Screenshot` seit Version 41 für fremde Programme und kennt kein `wlr-layer-shell`
(Recherche 05.12.2026, `knowledge/sources-visited.md`). Der einzige Weg zum Bild ist
`org.freedesktop.portal.Screenshot`. Dasselbe Portal gibt es unter KDE (`xdg-desktop-portal-kde`) und als Rückfall auf
anderen Desktops. ADR-0078 erkennt die Schicht `portal` schon, baut sie aber nicht.

Was die Schnittstelle bietet (Doku Version 3, Quellcode der Backends am 10.12.2026 gelesen):
- `Screenshot(parent_window, {handle_token, modal, interactive, target})` liefert über `Request::Response` den Schlüssel
  `uri` (Code 0 Erfolg, 1 abgebrochen, 2 anders beendet). `interactive` (ab v2) ist ein Hinweis, vor der Aufnahme eine
  Auswahl anzubieten; `target` (ab v3: Bildschirm, Fenster, Bereich, aktives Fenster) bieten weder das GNOME- noch das
  KDE-Backend an (beide melden Version 2).
- **GNOME** (`xdg-desktop-portal-gnome`): `interactive=true` öffnet die Aufnahme-Oberfläche der Shell (Bereich, Fenster,
  Bildschirm). `interactive=false` nimmt den ganzen Desktop auf und fragt mit einem Dialog „Share this screenshot with
  …?“, außer das Frontend hat die Berechtigung `screenshot` schon im Permission Store gefunden
  (`permission_store_checked`); dann gibt es keinen Dialog. Die Datei schreibt gnome-shell: ein relativer Name
  („Screenshot“) landet im Bilderordner (XDG Pictures, sonst Home), bei Namensgleichheit mit Zähler.
- **KDE** (`xdg-desktop-portal-kde`): nicht interaktiv still über KWin `CaptureWorkspace`, interaktiv mit eigenem
  Dialog (ganzer Desktop, aktueller Bildschirm, aktives Fenster). Die Datei schreibt das Backend selbst nach
  `<Bilderordner>/Screenshot_JJJJMMTT_hhmmss.png`.
- `PickColor` liefert eine Farbe (`(ddd)`, sRGB 0…1); unter KDE ruft es KWins Farbwähler.

Damit ist klar: Über das Portal gibt es weder eine stille Aufnahme im Takt noch Schnapps eigenes Overlay, und jede
Aufnahme hinterlässt eine Datei im Bilderordner des Nutzers.

## Entscheidung
1. **Quelle `portal`** in `internal/capture`, über die Anfrage-Mechanik von `internal/portal` (`Request`-Pfad aus
   Absender und Token, Abo vor dem Aufruf, `Close` bei Abbruch). Gelesen wird nur eine `file://`-URI auf eine reguläre
   Datei, höchstens `capture.MaxBytes`, PNG oder JPEG; alles andere ist ein Fehler mit Meldung. Antwort 1 ist ein
   Abbruch wie Esc im Overlay (Exit 3), Antwort 2 ein Fehler.
2. **Auswahl beim Portal, nicht im Overlay.** Ohne `Ebenen` (GNOME) kann Schnapp kein Overlay zeigen. Bereich und
   Fenster laufen deshalb über `interactive=true`: Der Nutzer wählt in der Oberfläche des Desktops, Schnapp übernimmt
   das gelieferte Bild unverändert als Aufnahme (Bibliothek, Editor wie bisher). Gibt es `Ebenen` (KDE mit erzwungenem
   `portal`, wlroots-Desktops mit Portal), bleibt es beim eigenen Overlay über einem nicht interaktiven Bild des ganzen
   Desktops.
3. **Bildschirm und alle Monitore** nehmen nicht interaktiv den ganzen Desktop auf. Ein einzelner Monitor
   (`--screen NAME`, „Monitor unter dem Zeiger“) und `--repeat` schneiden daraus über die logische Lage der Monitore
   aus `internal/wloutputs` aus; der Maßstab ist Bildbreite durch logische Gesamtbreite. Ob GNOME bei gemischter
   Skalierung so rendert, ist nicht gemessen; bis zur Echtprobe gilt der Zuschnitt als Annahme. Weichen die Faktoren
   in Breite und Höhe um mehr als 2 % ab, schneidet Schnapp nicht und meldet es. Der Name wird vor der Aufnahme
   geprüft. „Monitor unter dem Zeiger“ ist bei einem Monitor dieser; bei mehreren verrät das Portal nicht, wo der
   Zeiger steht, und Schnapp meldet das, statt zu raten. Ein Bild des ganzen Desktops gilt für weitere Aufrufe derselben
   Aufnahme 2 s lang (die Bereichswahl fragt je Monitor, das soll eine Portal-Aufnahme bleiben).
4. **Fähigkeiten** (Spalte `portal` in ADR-0078 Punkt 5, ersetzt die Annahme dort): `Still` nein, `Fenster` ja (Wahl im
   Dialog des Desktops), `Alle` ja, `Mauszeiger` nein (die Wahl liegt im Dialog, Schnapps Schalter wirkt nicht und
   wird grau), `Farbe` ja (`PickColor`; der Farbwähler des Editors fragt die Schicht statt fest KWin). Die
   Scroll-Aufnahme bleibt über das Portal aus (ADR-0073 Nachtrag 12).
5. **Verzögerung** (`--delay`, „New capture in N s“): Mit `Ebenen` wie bisher mit Countdown; ohne wartet Schnapp
   sichtbar über eine Benachrichtigung („Capture in N s“) und ruft dann das Portal.
6. **Die Datei des Portals — entschieden (E-30, Andi 10.12.2026).** Schnapp löscht sie nicht still: Eine Meldung
   weist auf die Kopie im Bilderordner hin und bietet „Kopie löschen“ und „Behalten“ an (Karte #549). Gelöscht wird nur,
   wenn alles zutrifft: `file://`-URI, reguläre Datei ohne Symlink, Änderungszeit nach dem Beginn der Anfrage, nicht
   unter der Bibliothek, Lesen gelungen. Grund: Schwärzen ist endgültig (Kernprinzip 2). Auch die Agenten-Wege
   (Verwerfen nach Abbruch, `schnapp mcp`) regelt #549 (F-1668).
7. **Gebaut** (`capture.Gebaut`) gilt für `portal`, sobald 1 bis 5 umgesetzt sind; die Tafel bietet „Desktop portal“
   dann ohne Zusatz an. `schnapp mcp` nimmt über das Portal nicht interaktiv auf (Punkt 3); Schnapps eigener
   Bestätigungsdialog bleibt davor, ein Dialog des Portals kommt unter GNOME womöglich hinzu.
8. **Prüfung:** Attrappe des Portals auf eigenem dbus-daemon (Muster `internal/portal/fernsteuerung_bus_test.go`) für
   Request, Response, Abbruch, URI-Prüfung; Probe im virtuellen KWin mit `backend = portal` über
   `xdg-desktop-portal-kde`, soweit `scripts/probe.sh` das Portal starten kann. Eine Echtprobe unter GNOME entfällt
   vorerst (keine GNOME-Umgebung, Andi 10.12.2026); das Verhalten ist nur über die Attrappe und den virtuellen KWin
   belegt.
9. **Frist:** Jede Aufnahme über das Portal endet nach 5 Minuten (wie die Fensterwahl über KWin). Auch die nicht
   interaktive kann auf den Nutzer warten (Rückfrage oder Berechtigung).

10. **Nachträge aus der Kritik vom 10.12.2026:** Die Portal-Datei wird mit `O_NONBLOCK` geöffnet (eine FIFO hält das
    Lesen nicht fest). Nach dem Countdown über dem Ziel verwirft Schnapp das gemerkte Bild (`Vergiss`). Antwort 2 und
    Fristablauf kommen als übersetzte Meldung, beim Agenten als Hinweis. `--repeat` ohne layer-shell nennt, dass der
    Bereich dort vom Desktop gewählt wird, statt auf `--region` zu verweisen (ein letzter Bereich entsteht dort nicht).

## Folgen
- Unter GNOME nimmt Schnapp auf, aber mit der Oberfläche des Desktops statt der eigenen Bereichswahl; Pfeile,
  Schwärzen, Bibliothek und Export sind gleich.
- Einige Einträge sind auf dem Portal grau (Scroll-Aufnahme, Mauszeiger).
- Die Umsetzung läuft auf einer eigenen Karte (#548); Karte #460 lieferte Recherche und ADR.
- Probe im virtuellen KWin (10.12.2026, Skript nicht versioniert) mit `backend = portal` über `xdg-desktop-portal-kde`,
  Aktivierung auf dem privaten Bus: Ohne gespeicherte Berechtigung `screenshot` (Tabelle `screenshot`, App-Kennung leer
  für Programme ohne Flatpak) wartete die nicht interaktive Aufnahme auf eine Rückfrage, die niemand beantwortete;
  daraus Punkt 9. Mit Berechtigung: `--screen` (ein Monitor), `--screen=NAME` bei zwei Monitoren mit Skala 1,5 (je
  2400×1500, Zuschnitt stimmt), `--region` über das eigene Overlay, `--scroll` mit der Meldung „nicht ohne
  Rückfrage“; ein falscher Name endet ohne Aufnahme. Je Aufnahme lag danach eine `Screenshot_…png` im Bilderordner
  (Punkt 6). Nicht geprobt: interaktive Auswahl (Dialog des Desktops) und GNOME.

## Nachtrag 1 (10.12.2026, Claude Opus 5.5, Karte #549): Die Kopie des Portals (E-30, F-1668)

Setzt Punkt 6 um. Die Gestaltungsfrage aus E-30 (Benachrichtigung mit Knöpfen oder Hinweis im Editor) ist so
entschieden:

1. **Merken.** Die Quelle `portal` merkt sich jede gelesene Datei als Kopie (Pfad, Gerät, Inode, Größe,
   Änderungszeit aus dem geöffneten Deskriptor), wenn alles zutrifft: `file://`-URI, reguläre Datei, ohne Symlink
   geöffnet (`O_NOFOLLOW`), Änderungszeit nicht vor dem Beginn der Anfrage (auf ganze Sekunden abgerundet), Lesen
   gelungen. Gemerkt wird auch, wenn die Aufnahme danach scheitert oder abgebrochen wird (Ausschnitt passt nicht, Esc
   im Overlay, Monitor geändert): Auch dann liegt die Kopie im Bilderordner.
2. **Einstellung `[capture] portal-copy`:** `ask` (Voreinstellung), `keep`, `delete`. Die Tafel zeigt sie im Reiter
   Capture. `delete` löscht ohne Rückfrage, `keep` lässt die Kopie still liegen; beides wählt der Nutzer selbst, also
   löscht Schnapp nie ungefragt (E-30).
3. **Fragen über eine Benachrichtigung, nicht im Editor.** Nach der Aufnahme, vor dem Editor, startet Schnapp einen
   abgelösten Helfer (dasselbe Programm mit dem internen Argument `--internal-portal-copy`, wie der Halter der
   Zwischenablage, ADR-0024). Er zeigt eine Benachrichtigung ohne Ablaufzeit mit dem Dateinamen und den Knöpfen
   „Delete copy“ und „Keep“ und wartet auf einen Klick, höchstens 30 Minuten; danach, bei „Keep“ und wenn der Nutzer
   die Benachrichtigung schließt, endet er, ohne zu löschen (das Schließen bemerkt er seit Nachtrag 2). Grund: Mit `--no-editor`, `--output` und nach einem
   Abbruch endet Schnapp sofort, und der Editor soll nicht auf die Antwort warten. Ein Hinweis im Editor erreichte
   diese Wege nicht. Meldet der Helfer nicht binnen 5 s, dass die Benachrichtigung steht (kein
   Benachrichtigungsdienst), schreibt Schnapp den Pfad der Kopie auf stderr und lässt sie liegen.
4. **Löschen prüft unmittelbar davor erneut:** derselbe Pfad ist eine reguläre Datei (kein Symlink) mit demselben
   Gerät, Inode, derselben Größe und Änderungszeit, und weder der Pfad noch sein aufgelöster Ordner liegt unter der
   Ablage der Bibliothek. Sonst bleibt die Datei, und Schnapp meldet es. Gelöscht wird mit `unlink`, nicht in den
   Papierkorb: Dort wäre der ungeschwärzte Inhalt weiter lesbar (Kernprinzip 2).
5. **Mehrere Kopien** (Overlay und frische Aufnahme nach dem Countdown, zwei Anfragen): eine Benachrichtigung, ein
   Knopf für alle.
6. **Agenten (`schnapp mcp`):** dieselbe Einstellung. Bei `ask` fragt die Benachrichtigung den Menschen, nicht den
   Agenten. Der Ergebnistext an den Agenten nennt die Kopie ohne Pfad, auch beim Verwerfen nach einem Abbruch
   („The desktop portal saved its own copy of the screenshot; …“, gefolgt von „the user was asked whether to delete
   it“, „it was deleted“ oder „it was kept“). Damit meldet „discarded“ nichts Falsches mehr (F-1668).
7. **Prüfung:** Tests mit Attrappen für Portal, Benachrichtigung und Helferstart; das Löschen in eigenen Ordnern unter
   `t.TempDir()` mit vertauschter, ersetzter und verlinkter Datei; Mutanten in der Gruppe `aufnahmeschicht`.

## Nachtrag 2 (10.12.2026, Claude Opus 5.5; Sitzungskritik 10.12. K-1, K-3, K-4, K-6, K-8; Sitzungs-QA Q-3, Q-10)

1. **Keine toten Knöpfe:** Der Helfer endet, wenn der Nutzer die Benachrichtigung schließt (`NotificationClosed`), und
   nimmt sie beim Ablauf seiner 30 Minuten selbst zurück. Schnapp wartet 12 s auf seine Meldung (länger als Abonnement
   und Notify zusammen), damit keine Benachrichtigung stehen bleibt, deren Helfer schon beendet ist.
2. **Eine Frage im MCP-Server:** Vor jeder Aufnahme nimmt `schnapp mcp` seine offene Frage zurück (sonst stünde sie im
   Bild) und fragt danach einmal für alle Kopien, die noch da sind, samt der neuen. Wer „Keep“ gewählt hat, wird bei der
   nächsten Aufnahme desselben Servers noch einmal gefragt. Auf der Kommandozeile startet jede Aufnahme ihren eigenen
   Helfer; eine dort stehende Frage kann in einer gleich folgenden Aufnahme zu sehen sein.
3. **Löschen relativ zum Ordner:** Prüfen und Löschen laufen über den einmal geöffneten Ordner (`fstatat` ohne
   Symlink, `unlinkat` ohne `rmdir`); eine leere oder relative Ablage lehnt `LoescheKopie` ab.
4. **Zeitgrenze mit einer Sekunde Spielraum** unter der abgerundeten Sekunde des Anfragebeginns (FAT und exFAT
   speichern gerade Sekunden). Die Identität prüft das Löschen ohnehin erneut.
5. **Texte:** Die Benachrichtigung nennt den Ordner der Kopie (nicht jedes Portal legt in den Bilderordner) und die
   Gründe für ein Liegenbleiben getrennt (geändert, in der Bibliothek, nicht entfernbar). Kommt keine Frage zustande,
   meldet die Kommandozeile den Pfad zusätzlich über `melde` (Benachrichtigung, wenn stderr kein Terminal ist).
6. **Bekannte Grenze:** Scheitert das Lesen der Datei (zu groß, kein Bild), merkt Schnapp sie nicht als Kopie: Es
   weiß dann nicht sicher, ob sie die des Portals ist. Der Nutzer sieht den Aufnahmefehler.

## Nachtrag 3 (10.12.2026, Claude Opus 5.5; Kritik und Verify Abschluss S19: F-1672, F-1674, F-1684, F-1687, F-1694, F-1696, F-1702, F-1704)

1. **Ohne Knöpfe keine Frage (F-1672):** Zeigt der Benachrichtigungsdienst keine Knöpfe (Fähigkeit `actions` fehlt in
   `GetCapabilities`, oder die Abfrage scheitert), stellt der Helfer keine Frage. Schnapp nennt den Pfad dann wie ohne
   Helfer: die Kommandozeile auf stderr und, ohne Terminal, als Benachrichtigung; `schnapp mcp` immer als
   Benachrichtigung mit Ordner und Dateinamen (F-1684). Der Agent bekommt den Pfad nie.
2. **Hinweis wie Frage (F-1684):** Diesen Hinweis merkt sich `schnapp mcp` wie die Frage aus Nachtrag 2 Punkt 2, nimmt
   ihn vor der nächsten Aufnahme zurück und zeigt ihn danach für alle noch liegenden Kopien neu. Das gilt auch bei
   `delete`, wenn eine Kopie liegen blieb. Der Agent liest dann „it is still there“.
3. **Nur was liegt (F-1687):** Nach `delete` nennen Hinweis und gemerkte Liste nur die Kopien, die noch da sind. Sind
   alle neuen Kopien gelöscht und nur ältere geblieben, liest der Agent „it was deleted“. Die Kommandozeile nennt
   ebenso nur die gebliebenen.
4. **Zurücknehmen vor der Wartezeit, über den Helfer (F-1674):** Frage und Hinweis tragen Ordner und Dateinamen. Der
   Server nimmt sie deshalb vor der Wartezeit nach dem Schließen (600 ms, F-490) zurück, nicht erst danach, und wartet
   auch dann, wenn kein eigener Aufnahme-Hinweis offen war. Die Frage gehört der D-Bus-Verbindung des Helfers, und ein
   Dienst darf das Schließen fremder Benachrichtigungen ablehnen. Der Server schickt seinem eigenen Kind (Ziel steht
   beim Start fest) SIGTERM, der Helfer schließt die Frage über seine Verbindung und endet ohne zu löschen; der Server
   wartet höchstens 6 s auf sein Ende. Als geschlossen gilt die Frage nur bei Exit 0 des Helfers; den liefert er nur,
   wenn sein Schließen gelang oder die Frage vorher beantwortet, weggeklickt oder nach Ablauf geschlossen war. War er
   schon beendet, zählt dieser Ausgang; ohne Prozesszustand gilt er als unklar. Scheitert nach „Delete copy“ ein Löschen,
   zeigt der Helfer „Copy not deleted“ nur mit der Anzahl, ohne Ordner und Dateinamen, und endet mit Exit 0: Diese
   Meldung darf im nächsten Bild stehen, sie gehört nicht zur Rücknahme und bleibt beim Dienst, so lange er sie zeigt
   (F-1702, F-1704, F-1705; *geändert durch Nachtrag 5*). Bei jedem anderen Ausgang (Absturz, Dienst hängt
   oder lehnt ab, Frist, Abbruch)
   schließt der Server die Frage zusätzlich von seiner Verbindung aus; ein Dienst darf das ablehnen, mehr geht dann
   nicht (F-1694, F-1696, F-1702). Gewartet wird in jedem Fall. Bricht die Wartezeit ab, stellt der Server die Frage gleich
   wieder.
5. **Bekannte Grenze (F-1689):** Der Hinweis ohne Knöpfe läuft nach 8 s ab und kommt nach jeder Aufnahme desselben
   Servers wieder, solange die Kopie liegt. *Aufgehoben durch Nachtrag 4.*

## Nachtrag 4 (11.12.2026, Claude Opus 5.5, Karte #558): Hinweis auf die Kopie ohne Ablaufzeit (F-1689)

1. **Keine Ablaufzeit:** Den Hinweis aus Nachtrag 3 Punkt 1 und 2 (Dienst ohne Knöpfe, Helfer gescheitert, Kopie nach
   `delete` liegen geblieben) zeigt `schnapp mcp` mit `notify.ZeigeBleibend`: Ablaufzeit 0, Dringlichkeit kritisch wie
   der Aufnahme-Hinweis. Er steht, bis der Nutzer ihn schließt oder der Server ihn vor der nächsten Aufnahme
   zurücknimmt. Wer nicht am Rechner sitzt, sieht ihn später noch. Ein Dienst darf die Ablaufzeit trotzdem selbst
   wählen.
2. **Schließen ist die Antwort:** Vor dem ersten Hinweis abonniert der Server `NotificationClosed` (einmal, für seine
   Lebensdauer) und merkt sich, welchen seiner Hinweise der Nutzer selbst geschlossen hat (Grund 2). Die Kopien, die
   dieser Hinweis nannte, kommen in keinen späteren Hinweis dieses Servers. Neue Kopien werden wieder genannt.
   Abgelaufen (Grund 1, ein Dienst ohne Rücksicht auf die Ablaufzeit 0) und zurückgenommen (Grund 3, der Server selbst
   vor der Aufnahme) zählen nicht: Dann kommt der Hinweis nach der Aufnahme wieder. `notify.Aktion` trägt dazu den Grund.
3. **Ohne Abonnement** (Aufbau scheitert) bleibt es beim Verhalten aus Nachtrag 3: Der Hinweis kommt nach jeder
   Aufnahme wieder, solange die Kopie liegt. Der Server versucht das Abonnement beim nächsten Hinweis erneut.
4. **Abgrenzung zur Frage:** Die Frage mit Knöpfen bleibt wie in Nachtrag 2 Punkt 2; wer dort „Keep“ wählt, wird bei
   der nächsten Aufnahme noch einmal gefragt. Der Hinweis ohne Knöpfe hat keine andere Antwort als das Schließen,
   deshalb gilt sie hier als endgültig.

## Nachtrag 5 (11.12.2026, Claude Opus 5.5, Karte #559): „Copy not deleted“ mit Ort, als Teil der Frage (F-1707)

Nachtrag 3 Punkt 4 ließ die Meldung nach gescheitertem „Delete copy“ ohne Ordner und Dateinamen, weil sie nicht zur
Rücknahme gehörte und im nächsten Bild eines Agenten stehen konnte (F-1702, F-1704). Wer die Frage weggeklickt hatte,
wusste danach nicht mehr, wo die ungeschwärzte Kopie liegt; scheiterte das Zeigen, erfuhr er gar nichts (F-1707).

1. **Die Meldung ersetzt die Frage:** Bleibt nach „Delete copy“ eine Kopie liegen, ersetzt der Helfer seine Frage
   (seit Nachtrag 6: schließt sie und zeigt eine neue Meldung) durch „Copy not deleted“ mit Ordner, Dateinamen der gebliebenen Kopien und dem
   Hinweis, dass sie ohne Beschriftungen und Schwärzungen sind. Ohne Knöpfe, ohne Ablaufzeit (`notify.ErsetzeBleibend`).
2. **Sie gehört zur Rücknahme:** Der Helfer läuft danach weiter wie mit der Frage. Er endet, wenn der Nutzer die
   Meldung schließt, nimmt sie nach Ablauf seiner 30 Minuten zurück und schließt sie auf SIGTERM des MCP-Servers vor
   dessen nächster Aufnahme. Damit darf sie Ordner und Dateinamen tragen. Danach fragt der Server wie bisher für alle
   Kopien, die noch liegen. Hat der Dienst die Frage beim Klick schon geschlossen, legt er eine neue Benachrichtigung
   mit neuer Kennung an; der Helfer folgt ihr. (Überholt durch Nachtrag 6 Punkt 1: Nach der Spezifikation behält eine
   ersetzte Benachrichtigung ihre Kennung.) Der Rückfall des Servers aus Nachtrag 3 Punkt 4 (Schließen von seiner
   eigenen Verbindung, wenn der Helfer nicht sauber endet) kennt nur die alte Kennung und trifft sie dann nicht. Das
   ist eine bekannte Grenze: Der Rückfall greift nur bei Absturz oder Hängen des Helfers.
3. **Zeigefehler:** Scheitert das Ersetzen, versucht der Helfer die bisherige Meldung nur mit der Anzahl (sie steht
   nicht unter der Rücknahme, also ohne Ort) und endet. Scheitert auch sie, endet er mit Fehler: Der MCP-Server liest
   das beim nächsten Zurücknehmen als „unklar“, schließt selbst und fragt erneut mit Ordner und Dateinamen. Auf der
   Kommandozeile bleibt der Fehler ohne Anzeige, weil der Helfer abgelöst ohne Terminal läuft; die Kopie nennt dort
   schon die Frage.

## Nachtrag 6 (11.12.2026, Claude Opus 5.5; Kritik der Sitzung 11.12., Fable: K-1, K-2, K-9; F-1727, F-1728, F-1735)

1. **Neue Meldung statt `replaces_id` (K-1, F-1727):** Nach der Spezifikation behält eine ersetzte Benachrichtigung ihre
   Kennung. Hatte der Dienst die Frage beim Klick schon geschlossen, wartete dessen `NotificationClosed` bereits, und der
   Helfer hielt es für das Schließen der Meldung mit Ort; sie stand dann ohne Rücknahme. Der Helfer schließt jetzt die
   Frage und zeigt „Copy not deleted“ als neue Benachrichtigung (`replaces_id` 0). Vergibt der Dienst trotzdem die
   Kennung der Frage, nimmt der Helfer die Meldung gleich wieder zurück und zeigt nur die Anzahl (Rückfall aus
   Nachtrag 5 Punkt 3). Die Grenze aus Nachtrag 5 Punkt 2 (der Rückfall des Servers kennt nur die alte Kennung) bleibt.
2. **Rücknahme am Ende des Servers (K-2, F-1728):** Seit Nachtrag 4 läuft der Hinweis mit Ordner und Dateinamen nicht
   mehr ab. Endet `schnapp mcp` (Ende der Eingabe, Schreibfehler, Signal), nimmt er Frage und Hinweis zurück
   (`ruecknahmeAmEnde`, mit eigener Frist von 11 s, Punkt 4); ein späterer Server kennt ihre Kennung nicht, und seine
   erste Aufnahme zeigte sie sonst. Ein zweites Signal beendet sofort, dann bleibt die Rücknahme aus.
3. **Abonnement (K-9, F-1735):** Ein Schließen, das eintrifft, bevor der Server die Kennung seines Hinweises kennt,
   zählt trotzdem (die letzten acht fremden Kennungen werden gemerkt). Hat der Nutzer den Hinweis geschlossen, schließt
   der Server ihn vor der nächsten Aufnahme nicht noch einmal. Verliert der Prozess die Verbindung zum Bus, kommt kein
   Schließen mehr an; der Hinweis kommt dann wie ohne Abonnement nach jeder Aufnahme wieder (bekannte Grenze).
4. **Nach dem Verify (Fable, Commit 4502bb5b; F-1738):** Scheitert bei gleicher Kennung das Zurücknehmen der Meldung
   mit Ort, endet der Helfer mit Fehler, damit der Server sie über seine Verbindung schließt (V-2). Die Rücknahme am
   Serverende hat 6 s plus 5 s Frist, damit der Rückfall nach einem hängenden Helfer noch Zeit hat (V-3). Frühe
   Schließen gelten nur bis zum nächsten Hinweis und werden verbraucht, auch wenn ein Dienst Kennungen wieder vergibt
   (V-4). Bekannte Grenze: Schließt der Dienst die Frage weder beim Klick noch auf `CloseNotification`, bleibt sie mit
   Ort stehen, der Helfer folgt nur der neuen Meldung (braucht einen zweiten Fehler des Dienstes).
5. **Tests der Rücknahme am Serverende (F-1740, Karte #567):** `TestMcpRuecknahmeAmEndeJedesEnde` prüft Punkt 2 für
   jedes Ende (Eingabe, Schreibfehler, Signal), mit eigenem Hinweis und mit Helfer, und dass die Frist nach dem Warten
   auf den Helfer noch Zeit für den Rückfall lässt. Die Attrappe `schliesse` scheitert wie der echte Aufruf an einem
   abgelaufenen Kontext. Mutanten S20-40 bis S20-45 (F-1741).

# ADR-0016: Bibliothek — Ablage, Index, Aufräumen

## Status
Akzeptiert (Andi, 19.11.2026: E-09 „ja, passt so“; Kleinschreibung in Pfaden; „automatisch aufräumen ja (tage
einstellbar und die option komplett abschaltbar)“).

## Kontext
Jede Aufnahme landet sofort in einer Bibliothek (Anforderung A-02: Vorschau, Datum, Quellprogramm, Suche,
Schlagworte). Aufnahmen zeigen oft Vertrauliches. SQLite bräuchte cgo (ADR-0011), das Projekt meidet es.

## Entscheidung
- **Ablage sichtbar im Bilderordner:** `<XDG-Bilderordner>/schnapp/<JJJJ-MM>/<JJJJ-MM-TT_hh-mm-ss>.png`, z. B.
  `~/Bilder/schnapp/2026-11/2026-11-19_14-35-12.png`. Der Bilderordner kommt aus `user-dirs.dirs` (XDG), sonst
  `~/Pictures`. Zwei Aufnahmen in derselben Sekunde bekommen `-2`, `-3` angehängt. Die Datei ist die Arbeitsdatei
  nach ADR-0008 (PNG mit Blöcken).
- **Kleinschreibung:** In Pfaden und in Dateinamen, die Schnapp oder das Projekt anlegt, steht immer `schnapp`
  (Andi, 19.11.2026). Im Fließtext und in der Oberfläche bleibt der Name „Schnapp“.
- **Index als Cache:** `~/.local/share/schnapp/bibliothek.jsonl` (XDG-Datenverzeichnis), eine JSON-Zeile je
  Aufnahme (Pfad relativ zur Ablage, Datum, Größe, Schlagworte, Quellprogramm, Bearbeitet-Kennung), Vorschaubilder
  unter `~/.cache/schnapp/vorschau/`. Alle Angaben stehen auch im `snAP`-Block der Datei; fehlt oder zerbricht der
  Index, baut Schnapp ihn aus den Dateien neu auf. Kein cgo.
- **Rechte:** Ordner 0700, Dateien 0600; atomar schreiben (temporäre Datei im selben Ordner, dann umbenennen). *Neue Aufnahmen seit Nachtrag 4 exklusiv per Link.*
- **Quellprogramm:** nur verlässlich bei der Fenster-Aufnahme (KWin liefert das Fenster); bei Bereich und Bildschirm
  leer, von Hand ergänzbar.
- **Automatisch aufräumen:** einschaltbar und komplett abschaltbar, Frist in Tagen einstellbar. Voreinstellung: an,
  90 Tage. Erfasst nur Aufnahmen **ohne Schlagworte und ohne Bearbeitung**; sie gehen in den **Papierkorb**
  (freedesktop-Trash, wiederherstellbar), nie direkt gelöscht. Läuft beim Programmstart, nicht als Hintergrunddienst.

## Konsequenzen
- Tests: Index-Neuaufbau aus Dateien, Namenskollision in derselben Sekunde, Rechte 0600/0700, Aufräumen nur der
  passenden Aufnahmen (Schlagwort oder Bearbeitung schützt), Abschalten wirkt.
- Wer Aufnahmen per Dateimanager verschiebt oder löscht, bringt den Index nicht durcheinander: Fehlende Dateien
  fallen beim nächsten Abgleich heraus.
- Der Papierkorb-Weg braucht die freedesktop-Trash-Spezifikation (Ordner `~/.local/share/Trash/` mit `.trashinfo`);
  Aufnahmen auf anderen Dateisystemen erst bei Bedarf.

## Nachtrag 1 (19.11.2026): Umsetzung und Kritiker-Befunde (Sprint 3, `bibliothek/`)

**Status:** Akzeptiert (Umsetzung Karte #33, Nacharbeit Sitzungs-QA F-50 bis F-55).

- **Frist** 1 bis 36500 Tage (darüber liefe die Zeitrechnung über, F-50). Ob eine Aufnahme erfasst wird, entscheidet
  die Datei selbst (Schlagworte, Bearbeitet, Erstellt aus dem `snAP`-Block, sonst Änderungszeit), nie allein der Index
  (F-54).
- **Papierkorb nach freedesktop-Spezifikation:** zuerst die `.trashinfo` exklusiv anlegen (reserviert den Namen),
  dann die Aufnahme verschieben; scheitert das, nimmt Schnapp nur die eigene Reservierung zurück, die Aufnahme bleibt
  liegen. Fremde Einträge werden nie überschrieben (F-53).
- **Vorschaubilder** verlassen die Bibliothek mit ihrer Aufnahme (Aufräumen, Abgleich) und werden beim Neuaufbau
  nachgezogen, wenn sie fehlen (F-51, F-52). Das Löschen trifft nur die eigene Cache-Datei.
- **Rechte:** auch schon vorhandene eigene Ordner (Ablage, Index, Vorschau) werden auf 0700 gebracht (F-55); Bilder-
  und Papierkorb-Ordner des Nutzers bleiben unberührt.
- Offen: F-48 (zwei Prozesse gleichzeitig), schneller Neuaufbau nur aus `snAP` (Karte #45). *Erledigt 20.11.2026: Nachtrag 4.*

## Nachtrag 2 (19.11.2026): Wann aufgeräumt wird (F-88)

**Status:** Akzeptiert (Andi, 19.11.2026: „ja“).

Das automatische Aufräumen läuft, wenn Schnapp zum Aufnehmen startet, **nach dem Speichern** der neuen Aufnahme und
**höchstens einmal am Tag**; den Zeitpunkt des letzten Laufs merkt sich Schnapp im Zustandsordner
(`$XDG_STATE_HOME/schnapp/`, wie der letzte Bereich). Kein Timer, kein Hintergrunddienst. Einstellungen
`[library] cleanup` und `cleanup-days` (ADR-0018). Scheitert das Aufräumen, gibt es nur eine Warnung — die Aufnahme ist
dann schon gespeichert. Umsetzung: Karte #54.

## Nachtrag 3 (20.11.2026): Symlink-Ablage, leerer Einhängepunkt, liegen gebliebene temporäre Dateien (F-270, F-271, F-274)

**Status:** Akzeptiert (Claude Sonnet 5.5, Umsetzung Karte #114; Claudes Entscheidung, das Entfernen nach Alter ist als offene Frage an Andi vermerkt: E-22).

1. **Ablage wird vor dem Ablaufen aufgelöst** (`filepath.EvalSymlinks`, wie `Relativ`): Neuaufbau und
   `VerwaisteVorschauen` laufen sonst bei einer Ablage als Symlink gar nicht ab (F-271, F-270).
2. **`VerwaisteVorschauen` liefert `ErrAblageLeer` statt einer Liste**, wenn die Ablage keine einzige Aufnahme enthält,
   der Cache aber Vorschaubilder (leerer Einhängepunkt, verschobener Ordner). Gelöscht wird dort nichts.
3. **Temporäre Dateien (`.schnapp-tmp-*`)** sind nach dem Link-Weg ein zweiter Name der Aufnahme (Kernprinzip 2; ADR-0022 Nachtrag 2: liegen gebliebene Fassungen):
   Ein Fehler beim Entfernen nach dem Link wird als `ErrTempRest` gemeldet (Aufnahme bleibt gültig); Neuaufbau und
   Speichern räumen eigene Reste im Ordner, die älter als eine Minute sind (nur reguläre Dateien mit eigenem Präfix,
   nie Symlinks, nie Aufnahmen oder Vorschaubilder). Gewählt wurde das Entfernen nach Alter statt nur der Reste mit
   Aufnahme-Inode, weil auch ein halb geschriebener Rest Bildpunkte einer Aufnahme trägt. Nach Link und rename wird der
   Ordner gesynct (Best Effort).

## Nachtrag 4 (20.11.2026, nachgetragen zu c0d5238 und 5ee6d05): Exklusives Ablegen, Neuaufbau aus Metadaten (F-48, F-272, F-273)

**Status:** Akzeptiert (Claude, Umsetzung Karten #45 und #115; Verify Fable).

- **Neue Aufnahmen werden exklusiv angelegt, nie überschrieben** — auch nicht gegen einen zweiten Schnapp-Prozess
  (F-48). Die Datei wird einmal vollständig in eine temporäre Datei im selben Ordner geschrieben; der endgültige Name
  entsteht per Hardlink (`os.Link`), der bei belegtem Namen scheitert, dann folgt `-2`, `-3` …. Kann das Dateisystem
  oder die Stelle keine Hardlinks (FAT/exFAT, manche Netzfreigaben), reserviert ein mit `O_EXCL` angelegter leerer
  Platzhalter den Namen, und die temporäre Datei wird darüber umbenannt; zwischen Reservierung und Umbenennen ist
  kurz eine leere Datei sichtbar, ein Absturz genau dort lässt sie liegen (der Neuaufbau überspringt sie als
  beschädigt, die Aufnahme steckt noch in der temporären Datei). Das Zurückschreiben einer bestehenden Aufnahme bleibt
  beim Umbenennen.
- **Folge des Link-Wegs:** Bis zum Entfernen ist die temporäre Datei ein zweiter Name der Aufnahme (Nachtrag 3 Punkt 3).
- **Der Neuaufbau liest nur Metadaten** (`fileformat.LeseMetadaten`): `snAP` und die Köpfe, keine Pixel. Urteil und
  Größe sind dieselben wie beim vollen Lesen (`document.PruefeInhalt`, F-272); was nur das Dekodieren zeigt (kaputte
  Bilddaten), fällt erst beim Öffnen auf. Angekündigte Blocklängen reservieren keinen Speicher im Voraus (F-273).
- **`VerwaisteVorschauen` listet nur**, zu welchen Vorschaubildern keine Aufnahme mehr gehört; gelöscht wird dort
  nichts, ein Aufräumen ist eine eigene, freizugebende Aktion.

## Nachtrag 5 (20.11.2026): Temporäre Reste ohne Altersgrenze, beim Entfernen und im Vorschau-Ordner (Verify zu #114)

**Status:** Akzeptiert (Claude Sonnet 5.5, Nacharbeit Verify Fable zu #114). Ergänzt Nachtrag 3 Punkt 3.

1. **Gleicher Inode geht ohne Altersgrenze (Z-1).** Ein Rest aus dem Link-Weg trägt die Änderungszeit der Aufnahme: Wer
   binnen einer Minute nach dem Ablegen schwärzt, hätte ihn behalten, bei verstellter Uhr nie. `Speichern` und
   `Entfernen` entfernen deshalb jede eigene temporäre Datei im Ordner, die denselben Inode hat wie die Datei, die
   ersetzt oder entfernt wird (`os.SameFile`); sonst bleibt es bei „älter als eine Minute“. Weiterhin nur reguläre Dateien
   mit dem Präfix `.schnapp-tmp-` im selben Ordner, nie ein Symlink, nie eine Aufnahme, nie ein Vorschaubild. Was bleibt,
   weil es jünger ist, oder eine Zeit weit in der Zukunft trägt, wird nicht gelöscht, sondern als `ErrTempRest` gemeldet;
   der Neuaufbau meldet zukunftsdatierte Reste in `NeuaufbauErgebnis.TempReste`.
2. **`Entfernen` räumt mit (Z-2).** Nach dem Löschen der Aufnahme wären die Kopien mit gleichem Inode ihr letzter Name.
   `Entfernen` räumt sie nach Punkt 1 und meldet, was bleibt, als `ErrTempRest`; die Datei gilt dann trotzdem als entfernt.
   Der Editor nennt die Kopie zusätzlich im Hinweis (auch im Rückblick nach ADR-0022 Nachtrag 2).
3. **Vorschau-Ordner (Z-3).** `erneuereVorschau` (also Ablegen und Speichern) räumt dort eigene temporäre Dateien nach
   denselben Regeln (Altersgrenze, gleicher Inode wie das zu ersetzende Vorschaubild); ein Absturz zwischen Schreiben und
   Umbenennen ließ sonst ein verkleinertes Bild des alten Stands für immer liegen. Anders als im Ordner der Aufnahmen
   werden junge fremde Reste dort **nicht** gemeldet (jedes Ablegen eines zweiten Prozesses schreibt kurz eine solche
   Datei); gemeldet werden Reste mit Zeit weit in der Zukunft und solche, die sich nicht entfernen lassen (`ErrTempRest`).
4. **Aufrufer melden (Z-4).** Die Aufnahme (`cmd/schnapp`) warnt auf stderr, der Editor nennt die Kopie beim Speichern
   (auch zusammen mit der alten Vorschau), beim Ausweichen und beim Entfernen. `NeuaufbauErgebnis.TempReste` liest kein
   Programmteil: Es gibt keinen Befehl, der den Neuaufbau auslöst (nur die Bibliothek, für Tests und eine spätere
   Prüfroutine); bewusst kein Verbraucher, bis es einen Aufrufer gibt.


## Nachtrag 6 (24.11.2026): Index gegen zweiten Prozess, Abgleich bei fehlender Ablage, Wiederherstellen (F-673, F-675, F-678, F-685, F-686, F-689, F-690)

**Status:** Akzeptiert (Claude Opus 5.5, Sitzungs-QA zu Karte #174, Kritikberichte A und B vom 24.11.2026).

1. **Sperre des Index (F-686).** `b.mu` gilt nur im eigenen Prozess; ein zweites Editor-Fenster oder der MCP-Server
   konnte eine angehängte Indexzeile verlieren, wenn ein anderer Prozess den Index gerade gelesen hatte und danach per
   Umbenennen ersetzte. Jedes Lesen-Ändern-Schreiben (Abgleich, Speichern und SetzeSchlagworte über `ersetzeImIndex`,
   InPapierkorb, Entfernen, Aufräumen, Neuaufbau) und jedes Anhängen (`haengeAn`) läuft jetzt zusätzlich unter einer
   `flock`-Sperre auf `<Index>.lock` neben dem Index (0600, Ordner wie der Index, `internal/library/indexsperre.go`).
   Die Sperrdatei wird nie gelöscht. Lesen allein sperrt nicht. Kann das Dateisystem kein flock (ENOLCK,
   ENOTSUP/EOPNOTSUPP), geht es ohne Sperre weiter; hält ein anderer die Sperre länger als 10 s, scheitert nur der
   Indexschritt (`ErrIndex`), die Aufnahme bleibt. Aufräumen liest den Index unter der Sperre frisch, statt den Stand vom
   Anfang zu schreiben. Der Neuaufbau hält die Sperre über Ablaufen, Metadaten und
   Schreiben des Index; fehlende Vorschaubilder heilt er erst danach, nur unter `b.mu` (F-691: das volle Dekodieren je
   Bild hielt die Sperre bei großer Ablage sonst über die Frist; 10 000 Aufnahmen rund 0,8 s, `BenchmarkNeuaufbau10000`).
2. **Abgleich bei fehlender oder leerer Ablage (F-685).** Fehlen Einträge und enthält die Ablage keine einzige PNG-Datei
   (nicht eingehängt, leerer Einhängepunkt, umbenannt, Verweis ins Leere), schreibt `Abgleich` nichts und meldet
   `ErrAblageLeer`, wie `VerwaisteVorschauen` (Nachtrag 3 Punkt 2). Preis: Hat der Nutzer wirklich jede Aufnahme im
   Dateimanager gelöscht, bleiben ihre Einträge stehen, bis die nächste Aufnahme in der Ablage liegt; dann fallen sie
   beim nächsten Abgleich weg.
3. **Wiederherstellen des Index.** Fehlt die Indexdatei ganz und enthält die Ablage Aufnahmen, baut `Abgleich` den Index
   neu auf (`Neuaufbau`, unter b.mu und der Sperre; ein leerer, aber vorhandener Index löst nichts aus, ein erster Start
   ohne Ablage legt nichts an). Damit gibt es einen Weg für den Nutzer: **Indexdatei
   (`$XDG_DATA_HOME/schnapp/bibliothek.jsonl`, sonst `~/.local/share/schnapp/bibliothek.jsonl`) löschen oder beiseitelegen
   und Schnapp öffnen** — der Editor gleicht beim Start ab (ADR-0036 Zusatz F-672). Ergänzt Nachtrag 5 Punkt 4: Der
   Neuaufbau hat damit einen Aufrufer; `NeuaufbauErgebnis.TempReste` liest er weiterhin nicht.
4. **Abgleich prüft ohne Sperren (F-690).** Die Lstat je Eintrag laufen ohne `b.mu` und ohne die Sperre des Index. Danach
   wird unter beiden frisch gelesen; gestrichen wird nur, was beim Prüfen fehlte und auch jetzt noch fehlt, neu
   Hinzugekommenes bleibt. Messung `BenchmarkAbgleich10000` (10 000 vorhandene Dateien, nichts zu streichen, lokale
   SSD, drei Läufe): rund 31 ms je Abgleich, davon rund 15 ms das Lesen des Index (vgl. `BenchmarkSuchen10000`); `b.mu`
   ist davon nur für dieses Lesen belegt.
5. **SetzeSchlagworte (F-673, F-675).** Wie `Speichern`: Stand der Datei vor dem Lesen merken, direkt vor dem Umbenennen
   vergleichen, sonst `ErrGeaendert` (die Datei behält den neueren Stand, etwa eine Schwärzung aus einem zweiten
   Fenster; Kernprinzip 2). Ein Pfad, dessen Ordner als Verweis aus der Ablage führt, ist `ErrPfad`
   (`b.Relativ(voll) == rel`, Kritik A-11). Dieselbe Verweisprüfung hat jetzt `InPapierkorb`.
6. **InPapierkorb: Erfolg mit Indexwarnung (F-678).** `ErrIndex` kommt nur, wenn die Datei schon im Papierkorb liegt;
   dann ist auch `Verschoben` gefüllt. Jeder andere Fehler heißt „nicht verschoben“. Aufrufer unterscheiden mit
   `errors.Is(err, ErrIndex)`.
7. **Teilwort (F-689).** Die Teilwortsuche faltet wie `strings.EqualFold` (jedes Zeichen auf die kleinste Form seiner
   `unicode.SimpleFold`-Klasse): Schluss-Sigma, langes s und Kelvin-Zeichen treffen beim Teilwort genau dann, wenn sie
   beim ganzen Schlagwort treffen. Ein Teilwort nur aus Leerraum gilt als keins.

Tests in `internal/library/haertung_test.go`, Mutanten `scripts/mutanten/bibliothek-haertung.json` (HB1–HB23).

## Nachtrag 7 (24.11.2026): Aufnahmen ohne Indexzeile werden ergänzt (F-700)

**Status:** Akzeptiert (Claude Opus 5.5, Karte #269, Abschluss-Kritik Sprint 12 B-3).

1. **Ablegen an einen fehlenden Index.** Fehlt die Indexdatei, legte das Anhängen sie mit nur der neuen Zeile an; der
   Abgleich danach sah einen vorhandenen Index, und alle älteren Aufnahmen blieben unsichtbar. Der übliche Start ist die
   Aufnahme, der Weg „Index löschen, Schnapp öffnen“ aus Nachtrag 6 Punkt 3 trug also nicht. Jetzt baut `haengeAn` den
   Index in diesem Fall unter derselben Sperre aus der Ablage neu auf (die neue Datei liegt schon dort); scheitert der
   Neuaufbau, wird wie bisher nur angehängt. Fehlende Vorschaubilder heilt es danach ohne die Sperre (F-691), außer der
   neuen, die das Ablegen selbst schreibt. Die allererste Aufnahme kostet damit ein Ablaufen einer Ablage mit einer
   Datei.
2. **Abgleich ergänzt.** `Abgleich` läuft die Ablage zusätzlich ab (`ohneIndexzeile`, ohne `b.mu` und ohne Sperre wie
   die Dateiprüfung, Punkt 4 von Nachtrag 6) und liest die Metadaten jeder PNG-Datei, die keine Zeile hat. Unter beiden
   Sperren werden nur die ergänzt, die noch keine Zeile haben und deren Stand (Gerät, Inode, Größe, Zeit) seit dem Lesen
   gleich ist; eine inzwischen geänderte holt der nächste Abgleich. Der Index wird danach sortiert wie beim Neuaufbau
   geschrieben, fehlende Vorschaubilder der ergänzten heilen nach der Freigabe der Sperre. Eigene temporäre Reste,
   fremde und beschädigte PNG-Dateien zählen nicht. Damit holt der nächste Start einer Leiste oder Ansicht Aufnahmen
   nach, deren Zeile fehlt (Absturz zwischen Datei und Zeile, `ErrIndex` beim Ablegen, aus einer Sicherung
   zurückgespielter Ordner), und das Aufräumen sieht sie wieder. Der Rückgabewert bleibt die Zahl der entfernten
   Einträge.
3. **Leerer Index.** Ersetzt den Satz „ein leerer, aber vorhandener Index löst nichts aus“ in Nachtrag 6 Punkt 3: Ein
   leerer Index wird wie jeder andere ergänzt, einmal — danach ist er nicht mehr leer. Den Neuaufbau aus
   `neuaufbauOhneIndex` löst weiterhin nur das Fehlen der Datei aus.
4. **Kosten.** Das Ablaufen liest je Monatsordner das Verzeichnis, Metadaten nur für Dateien ohne Zeile. Fremde
   PNG-Dateien in der Ablage werden bei jedem Abgleich erneut gelesen (nur `snAP`-Suche und Kopf). Auf einer
   Netz-Ablage kostet das Ablaufen zusätzlich zu den Lstat je Eintrag; die Widerlegungsbedingung von F-700 (spürbar
   langsamer) ist mit einer lokalen Messung nicht zu prüfen und bleibt beobachtet.

Tests in `internal/library/index_ergaenzen_test.go`, Mutanten HB27–HB31 in `scripts/mutanten/bibliothek-haertung.json`
(HB4 seitdem äquivalent).

## Nachtrag 8 (25.11.2026): haengeAn hängt nicht doppelt an und heilt keine Vorschauen (F-755, F-756)

**Status:** Akzeptiert (Claude Sonnet 5.5, Karte #287, Sitzungs-Kritik 25.11.).

1. **Keine doppelte Zeile.** Hat ein zweiter Prozess die Datei einer neuen Aufnahme schon abgelegt, seine Zeile aber noch
   nicht angehängt, ergänzt der Abgleich des ersten sie (Nachtrag 7 Punkt 2); danach hängte `haengeAn` des zweiten sie
   nochmal an. Jetzt prüft `haengeAn` unter der Sperre des Index, ob der Pfad schon eine Zeile hat, und ersetzt sie
   dann mit den Angaben des neuen Eintrags, statt anzuhängen. Ersetzen statt Überspringen, weil die Zeile auch zu einer
   verschwundenen Datei gehören kann, deren Namen die neue Aufnahme wieder trägt (Speichern nach Wegfall der Datei,
   `TestSpeichernDateiWegWaehrendEditor`): Sie bliebe sonst mit den alten Angaben stehen (Nachbesserung Claude Opus 5.5).
2. **Kein Heilen im Vordergrund.** Ersetzt in Nachtrag 7 Punkt 1 den Satz über das Heilen: Baut `haengeAn` den fehlenden
   Index neu auf, heilt es die fehlenden Vorschaubilder der älteren Aufnahmen nicht mehr (41 Aufnahmen kosteten 1,58 s
   statt 53 ms). Leiste und Ansicht erzeugen Vorschauen bei Bedarf (`library.ErzeugeVorschau`); `Neuaufbau` und
   `Abgleich` heilen weiterhin nach der Freigabe der Sperre.

Tests in `internal/library/index_zweiter_prozess_test.go`, Mutanten HB32 bis HB35.

## Nachtrag 9 (25.11.2026): Abgleich heilt doppelte Indexzeilen (F-773, Karte #294)

**Status:** Akzeptiert (Claude Sonnet 5.5; Befund B-5 der Sitzungs-Kritik 25.11.).

- **Ergänzt Nachtrag 8.** Doppelte Zeilen, die `haengeAn` vor F-755 hinterlassen hat, blieben stehen: `Abgleich` stieg ohne Fehlendes früh aus, und `ersetzeImIndexGesperrt` ersetzt beide Doppel gleich. `Abgleich` erkennt nun mehrfach vorkommende Pfade, behält unter der Index-Sperre je Pfad nur die **letzte** Zeile (die jüngste Fassung) und schreibt den Index neu; `lade` bleibt lesend. Ein zweiter Abgleich findet nichts mehr zu tun.
- Test `internal/library/abgleich_doppel_test.go`, Mutanten HB36 bis HB38 in `scripts/mutanten/bibliothek-haertung.json`.

## Nachtrag 10 (26.11.2026): Eine Datei von außen wird beim Öffnen eine Aufnahme (Karte #345)

*Durch Nachtrag 11 abgelöst: Punkt 1 (Übernahme beim Öffnen, `importiere` gibt es nicht mehr), Punkt 3 (Scheitern der Übernahme beim Öffnen; heute scheitert höchstens das erste Speichern, Nachtrag 11 Punkt 2), Punkt 4 (Rettungskopie) und beide „Verworfen“. Es gelten weiter Punkt 2 (keine Doppelten, gemerkt erst beim ersten Speichern), Punkt 5 und Punkt 6.*

**Status:** Akzeptiert (Claude Opus 5.5, Andi: „arbeite selbstständig“).

Andi (25.11.2026, nach Datei → Öffnen…, Karte #326): „sie sollte aber dann auch unten in der bibliotheksleiste
auftauchen.“ Bisher wurde eine Datei außerhalb der Ablage erst beim ersten Speichern eine neue Aufnahme (Punkt 5,
E-16); bis dahin fehlte sie in der Leiste, und die Leiste umrandete nichts.

1. **Übernahme beim Öffnen:** Öffnet der Editor eine Datei außerhalb der Ablage (`schnapp DATEI`, „Öffnen mit“,
   Datei → Öffnen…), legt Schnapp zuerst eine Kopie als Aufnahme der Bibliothek ab und öffnet diese (`importiere` in
   `cmd/schnapp/importieren.go`). Zeitpunkt der Aufnahme ist der des Öffnens, sie steht also vorn in der Leiste und ist
   grün umrandet. Ein einfaches Bild bekommt die Kantenform aus `[capture] seam`; eine Arbeitsdatei behält Objekte,
   Kantenform und Schlagworte. **Die Datei von außen bleibt unberührt**, wie bisher.
2. **Keine Doppelten:** Die Bibliothek merkt sich je übernommene Datei die SHA-256-Summe ihres Inhalts und den Pfad
   der Aufnahme (`imports.jsonl` neben dem Index, 0600, nur lokal, nie in einer Bilddatei). Öffnet man dieselbe
   unveränderte Datei wieder, öffnet Schnapp die vorhandene Aufnahme samt ihren Beschriftungen, solange sie noch in der
   Ablage liegt; sonst wird neu übernommen. Geht die Liste verloren, entsteht höchstens eine weitere Kopie.
3. **Scheitert die Übernahme** (Ablage nicht beschreibbar, Datei über dem Rechenbudget, unlesbar, keine reguläre Datei
   oder größer als `fileformat.MaxDatei` — beides prüft sie vor dem Hashen), öffnet der Editor die Datei wie bisher.
   Mit `--ignore-limit` wird auch eine Datei über dem Budget übernommen; die Aufnahme öffnet sich später aus der Leiste
   nicht (Budgetmeldung), nur wieder mit `--ignore-limit`; das erste Speichern legt sie dann ab (Punkt 5 bleibt als Rückfall, auch für eine Aufnahme, die
   sich nicht zurückschreiben lässt). Einen Lade- oder Budgetfehler meldet der gewöhnliche Weg.
4. Die Rettungskopie einer früher außerhalb bearbeiteten Datei (ADR-0029) wird beim Übernehmen nicht angewandt; sie
   bleibt liegen und verfällt nach 30 Tagen. Neue Arbeit läuft immer an der Aufnahme.
5. Agenten-Wege (`--export`, `--annotate`, MCP) öffnen keinen Editor und übernehmen nichts. Im Drehbuch-Lauf des
   virtuellen KWin übernimmt der Probe-Build `--bild` nicht (`SCHNAPP_PROBE_LEISTE_AUS`), sonst öffnete der zweite Lauf
   die beschriftete Aufnahme des ersten (Kritik D-5).
6. **Schwärzen (ADR-0022 Punkt 4, F-221):** Die Datei von außen bleibt eine liegen gebliebene Fassung. Wird in der
   übernommenen Aufnahme geschwärzt, warnt das Speichern einmal je neuer Schwärzung mit ihrem Namen ohne Ordner („The
   original file %s is unchanged and still shows the unredacted content.“), auch wenn die Aufnahme über die Summe
   wiedergefunden wurde (`herkunftVon`, Sitzungs-Kritik 26.11. K-1/D-1). Gilt für die Laufzeit des Programms; nach
   einem Neustart weiß die Aufnahme nichts mehr von ihrer Herkunft.

Verworfen: die Datei nur als Verweis in der Leiste zeigen (die Leiste liest den Index der Ablage; ein Verweis bräuchte
eine zweite Liste und verschwände beim nächsten Start); die übernommene Kopie beim Schließen ohne Änderung wieder
entfernen (Andi hat sie geöffnet, um damit zu arbeiten; Löschen geht über ✕, Karte #347).

## Nachtrag 11 (26.11.2026): Übernahme erst mit der ersten Änderung (Karte #348, F-825)

**Status:** Akzeptiert (Andi, 26.11.2026: „vielleicht nur dann in die bibliothek übernehmen, wenn wir änderungen daran
durchführen, oder?“; Ausgestaltung Claude Opus 5.5, Andi: „arbeite selbstständig“).

Kritik K-2 (F-825): Nach Nachtrag 10 lag jede geöffnete Datei von außen danach still als Kopie samt Vorschau in der
Ablage, auch eine, die man nur ansehen wollte (etwa vom USB-Stick).

1. **Öffnen kopiert nicht.** Eine Datei außerhalb der Ablage öffnet sich selbst (`vorOeffnen` in
   `cmd/schnapp/importieren.go`, `ui.Geoeffnet.Aussen`); die Fußzeile sagt beim Öffnen, dass sie nicht in der
   Bibliothek liegt und mit der ersten Änderung hineinkommt. Wird sie ohne Änderung geschlossen oder gewechselt, bleibt
   die Bibliothek, wie sie war.
2. **Die erste Änderung speichert sofort.** Sobald das Dokument zum ersten Mal geändert ist, stößt der Editor ein
   Speichern wie Strg+S an (`uebernahmePruefen` in `internal/ui/uebernahme.go`), aber erst, wenn kein Zug, keine
   Texteingabe (Strg+S bestätigte sie), kein Bereich für den Text aus dem Bild, kein anderes Speichern, kein Wechsel und
   kein Schließen läuft. Das Speichern ist der bisherige Weg „erstes Speichern legt ab“ (Punkt 5, E-16): neue Aufnahme
   mit dem Zeitpunkt des Speicherns, vorn in der Leiste, grün umrandet; die Fußzeile nennt sie. Angestoßen wird einmal je
   geöffneter Datei; scheitert es, gilt das gewöhnliche Speichern (Strg+S, Schließen) mit seinen Meldungen. Während des
   Speicherns ruht das Bearbeiten wie bei Strg+S (ADR-0020 Nachtrag 6).
3. **Keine Doppelten** bleibt (Nachtrag 10 Punkt 2): Beim Öffnen wird die Summe des Inhalts gebildet; ist er schon
   übernommen und liegt die Aufnahme noch in der Ablage, öffnet sich diese. Gemerkt wird die Summe vom Öffnen erst, wenn
   das erste Speichern abgelegt hat (`merkeUebernahme` in `ablegenIn`, nicht für Agenten-Wege).
4. Die Rettungskopie (ADR-0029) gilt bis zur ersten Änderung für die Datei von außen, danach für die Aufnahme — wie vor
   Nachtrag 10. Punkt 4 von Nachtrag 10 entfällt damit.
5. Die Warnung beim Schwärzen (Nachtrag 10 Punkt 6) bleibt: beim ersten Speichern als „The original file is unchanged
   and still shows the unredacted content“, nach dem Wiederfinden über die Summe mit dem Namen der Datei.
6. Agenten-Wege und der Drehbuch-Lauf bleiben ohne Übernahme (Nachtrag 10 Punkt 5); mit `importBeimOeffnen` aus speichert
   der Editor auch nicht bei der ersten Änderung.
7. **Keine Übernahme von selbst nach einer Schwärzung** (Sitzungs-Kritik 26.11., K-1, K-2): Solange der Verlauf eine
   Schwärzung oder Verpixelung trägt, stößt die Änderung kein Speichern an. Sonst wäre eine versehentliche Schwärzung
   sofort endgültig (das Speichern leert den Verlauf, ADR-0022 Punkt 3), erneutes Öffnen führte zur geschwärzten
   Aufnahme, und die Warnung vor dem ungeschwärzten Original käme nur als flüchtige Meldung. Es gilt dann das
   gewöhnliche Speichern (Strg+S, Schließen mit haltender Warnung); wird die Schwärzung zurückgenommen, stößt die
   nächste Änderung wieder an.
8. Jedes gelungene Speichern hebt den Merker auf (K-4): Hat Strg+S die Datei schon abgelegt, stößt die nächste Änderung
   nichts mehr an. Eine Meldung der Rettungskopie beim Start geht dem Hinweis „not in the library“ vor (K-3).
9. `--ignore-limit DATEI` von außen: öffnet sich ohne Kopie; die erste Änderung legt sie wie jede andere als Aufnahme
   ab. Diese Aufnahme öffnet sich später aus der Leiste nicht (Budgetmeldung), nur wieder mit `--ignore-limit` (wie
   Nachtrag 10 Punkt 3; Test `TestUebernahmeMitIgnoreLimit`, F-831).

Tests der Randfälle (F-831, F-832, Karte #350): `cmd/schnapp/uebernahme_faelle_test.go` (`--ignore-limit`, gescheitertes
erstes Speichern — die Datei bleibt außen, nichts gemerkt, das nächste Speichern legt ab —, Rettungskopie vor und nach der
Übernahme); `internal/ui/uebernahme_test.go` (`TestUebernahmeVerdrahtung` über `editorFuer` und `nachEreignis`,
`TestUebernahmeWartetJeBedingung`, `TestUebernahmeNichtWaehrendSpeichern`); Mutanten UE-F832-1–9 und IO-F831-1 in
`scripts/mutanten/import-oeffnen.json` (UE-F832-4 „Signal“ äquivalent: ein Signal speichert selbst oder schließt).

Verworfen: eine vorläufige Kachel der offenen Datei in der Leiste (gestrichelt, „nicht in der Bibliothek“). Die Leiste
zählt Stellen, Fokus, ✕ und Papierkorb über Einträge des Index; eine Kachel ohne Eintrag hätte jeden dieser Wege
berührt. Die Fußzeile sagt dasselbe, und mit der ersten Änderung steht die echte Kachel da. Übernahme erst beim
Speichern (Strg+S oder Schließen): Dann fehlte die Aufnahme während der Arbeit in der Leiste, worum es in Karte #345 ging.


## Nachtrag 12 (29.11.2026): Abgleich erneuert veraltete Indexzeilen (F-1154, Karte #417)

**Status:** Akzeptiert (umgesetzt von Claude Opus 5.5; Befund K416-1 der Kritik zu Karte #416, Kritik #417 K417-1 bis K417-4 und Verify V-1 bis V-3, alle Fable).

- **Anlass:** Scheitert nach dem Schreiben der Schlagworte (oder dem Speichern) nur der Index (`ErrIndex` aus `ersetzeImIndex`), trägt die Datei den neuen, die Indexzeile den alten Stand. `Abgleich` strich nur fehlende Dateien, ergänzte fehlende Zeilen und entfernte Doppelzeilen; eine vorhandene veraltete Zeile blieb bis zu einem Neuaufbau stehen, Raster, Suche und das F2-Feld zeigten den alten Stand unter der Meldung „Keywords saved.“.
- **Zwei Merkmale.** (1) Ein Merker des Prozesses: `aendereSchlagworte` und `Speichern` merken den Pfad bei `ErrIndex` (`merkeVeraltet`, unter `b.mu`), ein gelungenes `ersetzeImIndex` oder Erneuern im Abgleich streicht ihn. Gemerkte Pfade liest `Abgleich` immer. (2) Für andere Prozesse die Änderungszeit: Dateien, die jünger als die Indexdatei sind, liest er nach Änderungszeit, die ältesten zuerst, höchstens `veraltetGrenze` = 500 je Lauf. Die Zeit allein genügte nicht: Jeder spätere gelungene Index-Schreiber (eine neue Aufnahme, die nächste Datei im Mehrfachweg) machte den Index jünger und verdeckte die veraltete Zeile (K417-1).
- **Ersetzen** einer abweichenden Zeile unter der Sperre nur bei unverändertem Stand (wie beim Ergänzen, F-691). Nur reguläre Dateien werden geöffnet (kein Verweis, keine FIFO). `Erstellt` kommt aus der Datei, wenn sie es trägt; ohne Angabe bleibt das der Zeile, denn sonst stammte es aus der Änderungszeit, die das Schreiben verschiebt (K417-2).
- **Wasserlinie.** Bleiben jüngere Dateien ungelesen (Grenze) oder nicht erneuert (Stand inzwischen anders), setzt `Abgleich` die Änderungszeit des geschriebenen Index knapp unter die älteste davon (bei nicht erneuerten an ihrer jetzigen Zeit, F-1155), damit der nächste Lauf sie wieder sieht. Sonst stellt er den Index auf die jüngste gelesene Datei, nie auf „jetzt“: Was während des Laufs geändert wird, bleibt jünger (Verify V-1). Waren alle gelesenen richtig und ist nichts zu schreiben, stempelt er ebenso, damit sie nicht bei jedem Lauf neu gelesen werden (K417-3). Gelesen wird nach Zeit, bei gleicher Zeit nach Pfad; an der Grenze geht es weiter, solange die Zeit gleich bleibt, sonst käme ein Lauf bei mehr als 500 gleich alten Dateien nie weiter (Verify V-3).
- **Grenzen:** Ablage und Index-Cache können auf Dateisystemen mit verschiedenen Uhren liegen. Geht die Uhr der Ablage vor, werden jüngere Dateien einmal gelesen, der Stempel folgt ihrer Zeit, danach sind sie nicht mehr jünger; geht sie nach, erkennt nur der Merker des Prozesses eine veraltete Zeile, für andere Prozesse bleibt der Neuaufbau (Indexdatei löschen, Nachtrag 6). Ein Prozess, der nach `ErrIndex` endet, verliert seinen Merker; dann gilt nur die Änderungszeit. Eine Datei, die in genau dem Augenblick zwischen ihrem Lesen und dem Stempel mit gescheitertem Index geschrieben wird und dabei die Zeit der jüngsten gelesenen nicht übersteigt, wird übersehen (Nanosekunden-Auflösung macht das praktisch unmöglich).
- Tests `internal/library/abgleich_veraltet_test.go`; Mutanten AV1 bis AV23 in `scripts/mutanten/bibliothek-haertung.json` (HB12, HB21, HB36, HB39 nachgezogen); Verify (Fable) V-1 bis V-3 eingearbeitet, V-4 mit F-1155; nach der Sitzungs-QA (29.11.) streicht der Abgleich einen Merker nur bei unverändertem Stand der Datei (Naht `nachLesenHaken`, AV23).

## Nachtrag 13 (11.12.2026, Claude Opus 5.5, Karte #562): Ablageordner und Dateinamen einstellbar (A-50)

Wunsch Andis (11.12.2026): Ordner und Muster der Dateinamen einstellbar, mit Platzhaltern. Entschieden von Claude.

1. **`[library] folder`:** der Ordner der Ablage. Leer (Voreinstellung) heißt `<Bilderordner>/schnapp` wie bisher.
   Sonst ein absoluter Pfad oder einer, der mit `~/` beginnt. Abgelehnt werden das Heimverzeichnis selbst, jeder Ordner
   darüber (auch `/`), Schnapps eigene Daten- und Cacheordner und der Papierkorb, auch jeder Ordner darin oder darüber. Die
   Datei prüft nur die Form (Warnung wie bei jedem ungültigen Wert); die Lage prüft `library.OrteMit` beim Start einer
   Aufnahme. Scheitert sie, nimmt Schnapp nicht auf und nennt den Grund, statt still in einen anderen Ordner zu legen.
2. **Ein Index je Ordner:** Die Indexzeilen sind relativ zur Ablage. Für einen anderen Ordner als den voreingestellten
   heißen Index und Vorschauordner `bibliothek-<Kennung>.jsonl` und `vorschau-<Kennung>` (seit Nachtrag 15 nur noch der
   Index; die Vorschaubilder teilen sich alle Bibliotheken), die Kennung sind 12
   Hexziffern aus SHA-256 des Ordners. Der voreingestellte Ordner behält die bisherigen Namen. Ein Wechsel verschiebt
   nichts: Alte Aufnahmen bleiben, wo sie sind; die Bibliothek zeigt die des eingestellten Ordners und baut ihren Index
   beim ersten Laden aus den Dateien auf. Wer zurückwechselt, findet die alte Bibliothek wieder.
3. **`[library] name`:** Muster des Dateinamens, relativ zur Ablage, ohne Endung (`.png` hängt Schnapp an; ein
   angegebenes `.png` am Ende fällt weg). Voreinstellung `{year}-{month}/{date}_{time}`, also das bisherige Schema.
   Platzhalter: `{year}`, `{month}`, `{day}`, `{hour}`, `{minute}`, `{second}`, `{date}` (`2026-12-11`), `{time}`
   (`14-35-12`), alle in der Ortszeit der Aufnahme, und `{n}`, ein Zähler ab 1. Ein `/` trennt Unterordner (höchstens
   vier Stufen). Ungültig: unbekannte Platzhalter, einzelne Klammern, Steuerzeichen, `\`, `/` am Anfang oder Ende, leere
   Stufen, Stufen, die mit `.` beginnen, `agents` als erste Stufe (Agenten-Ablage), `{n}` außerhalb der letzten Stufe,
   mehr als 200 Bytes je Stufe. Monitor-, Fenster- und Programmnamen gibt es noch nicht als Platzhalter: Die Aufnahme
   reicht sie nicht bis zur Ablage durch (Karte #566). Freitext aus Fenstertiteln bräuchte dann eine Bereinigung.
   (Seit Nachtrag 18 gibt es `{screen}`, `{window}` und `{app}`.)
4. **Zusammenstöße** wie bisher exklusiv (Nachtrag 4): Ohne `{n}` hängt Schnapp `-2`, `-3` … an, mit `{n}` zählt der
   Platzhalter selbst hoch.
5. **Agenten** legen wie bisher unter `agents/` ab, darunter nach demselben Muster.
6. **Aufräumen und Papierkorb** greifen nur innerhalb des eingestellten Ordners und nur an Aufnahmen (PNG mit
   `snAP`), wie bisher. Liegt die Ablage im Bilderordner selbst, zählen dort auch ältere Arbeitsdateien ohne
   Schlagworte und Bearbeitung zu den Aufnahmen. Das sagt die Tafel. Liegt die Kopie des Desktop-Portals in der Ablage,
   löscht Schnapp sie nicht (ADR-0079 Nachtrag 1).
7. **Tafel:** Im Reiter Library zwei Textzeilen, Ordner und Name; unter dem Namen eine Vorschau des nächsten Namens.
   Ein ungültiger Wert speichert nichts und nennt den Grund. Wirkung ab der nächsten Aufnahme; die offene Bibliothek
   zeigt den neuen Ordner nach einem Neustart.

## Nachtrag 14 (11.12.2026, Claude Opus 5.5; Kritik und QA der Sitzung 11.12.: K-3 bis K-8, K-10, Q-2, Q-3; F-1729 bis F-1734)

1. **Fremde Ordner behalten ihre Rechte (K-3, F-1729):** In einem eingestellten Ordner (`Orte.Fremd`) legt Schnapp
   fehlende Ordner mit 0700 an, stellt vorhandene aber nicht um; `~/Bilder` oder ein geteilter Ordner bleibt, wie er
   war. Der voreingestellte Ordner `<Bilderordner>/schnapp` wird wie bisher auf 0700 gestellt.
2. **Liste der Übernahmen je Ordner (K-4, F-1730):** Wie Index und Vorschau hat ein eingestellter Ordner eine eigene
   `imports-<Kennung>.jsonl`; sonst öffnete „Öffnen mit“ nach einem Wechsel eine gleichnamige fremde Aufnahme.
3. **Länge nach dem Einsetzen (K-5, F-1731):** `LeseMuster` rechnet jede Stufe mit der größten Breite der Platzhalter
   (`{date}` 10, `{time}` 8, `{n}` 6 Stellen …) plus `-10000.png` und lehnt ab, was über 255 Bytes käme. Ein solches
   Muster scheitert damit vor der Aufnahme, nicht erst beim Ablegen.
4. **Der Zähler füllt keine Lücken (K-7, F-1733):** `{n}` beginnt bei der höchsten Nummer, die im Zielordner nach dem
   Muster schon vergeben ist, plus eins (`Muster.ErsteFreieNummer`); Lücken bleiben (Einschränkung in Punkt 8). Mit
   mehreren `{n}` in einem Namen gilt der Start 1. Je Aufnahme probiert Schnapp höchstens 10 000 Namen.
5. **Symlinks (K-8, Q-3, F-1734):** Die Lageprüfung gilt für den geschriebenen und den aufgelösten Pfad (längster
   vorhandener Anfang über `EvalSymlinks`). Ein Symlink auf das Heim, den Papierkorb oder Schnapps Daten- und
   Cacheordner wird abgelehnt.
6. **Tests der Verdrahtung (K-6, F-1732):** `TestMcpOrteAusEinstellungen` liest Ordner und Muster aus der Datei des
   MCP-Servers; `TestOrteNurUeberEinstellungen` verlangt, dass kein Weg der Kommandozeile mehr `library.OrteAus` ruft.
7. **Doku (K-10, Q-2, Q-5, F-1736):** `docs/settings.md` nennt die Grenzen des Musters genau (höchstens vier Teile,
   Unterordner und Dateiname zusammen, je 200 Bytes), den Zähler, die Rechte, die Kopie des Portals im Bilderordner und
   dass ein offener Editor bis zum Neustart in den alten Ordner speichert. Die Vorschau der Tafel zählt `{n}` ab 1.
8. **Nach dem Verify (Fable, Commit 4502bb5b; F-1738, F-1739):** Die Grenze für den Namen liegt bei 245 Bytes, weil
   der Papierkorb `<Name>.trashinfo` anlegt (V-5). Ein Symlink ohne erreichbares Ziel (hängend, Schleife) wird
   abgelehnt (V-6). Zu Punkt 4: `{n}` füllt keine Lücken, aber nach dem Löschen der höchsten Nummer wird sie wieder
   vergeben; steht eine Zeit im Dateinamen, zählt `{n}` nur innerhalb derselben Zeit (V-1). Die Liste der Übernahmen
   kann dann auf eine neue Aufnahme gleichen Namens zeigen; das behebt Punkt 9 (F-1739).
   Weiter offen und als Grenze genannt: Die Kennung entsteht aus der geschriebenen Form des Ordners (zwei
   Schreibweisen, zwei Indizes), ein nicht eingehängtes Laufwerk wird angelegt, `~/.config/schnapp` ist nicht verboten.
9. **Stand je Zeile der Übernahmen (F-1739, Karte #567):** Jede neue Zeile der Liste trägt die Erstellzeit aus dem
   snAP-Block der abgelegten Aufnahme (`erstellt`, RFC 3339, UTC). `Importiert` nimmt eine Zeile mit Erstellzeit nur,
   wenn die Datei unter dem Pfad dieselbe trägt. Gewählt ist die Erstellzeit, nicht Größe und Änderungszeit oder die
   Summe der Datei: Speichern behält sie, die bearbeitete Übernahme bleibt also auffindbar; eine neue Aufnahme unter
   demselben Namen hat eine andere. Grenze: Eine neue Aufnahme aus derselben Sekunde gälte als dieselbe. Ältere Zeilen
   ohne Erstellzeit gelten wie bisher über den Pfad. Von mehreren Zeilen derselben Summe gilt die jüngste, die noch
   stimmt (höchstens 16 geprüft); so findet ein Inhalt nach Papierkorb und Wiederherstellen wieder seine ältere
   Aufnahme (Verify eb277ced W-4, F-1741).

## Nachtrag 15 (11.12.2026, Claude Opus 5.5; Kritik Abschluss Sprint 20 A-1 und A-7, F-1747, F-1755): ein Vorschau-Ordner für alle Bibliotheken

1. **Anlass:** Mit Nachtrag 13 Punkt 2 hatte jede Bibliothek ihren eigenen Vorschauordner `vorschau-<Kennung>`. Liegt
   die voreingestellte Ablage in einer eingestellten (`[library] folder = ~/Pictures`, die Tafel nennt den Fall),
   führen beide Indizes dieselbe Datei. Schwärzen oder Papierkorb über die eine ließ das Vorschaubild der anderen
   bytegleich liegen, bis 256 px groß (Kernprinzip 2, Klasse F-51/F-115). Die Vorschaubilder einer verlassenen
   Bibliothek glich niemand mehr ab.
2. **Ein Ordner, Schlüssel nach dem Ort der Datei:** Alle Bibliotheken nehmen `<Cacheordner>/schnapp/vorschau`. Der
   Name eines Vorschaubilds ist der Hash seines Schlüssels: Liegt die Datei in der voreingestellten Ablage, ist der
   Schlüssel ihr Pfad relativ zu dieser (für die voreingestellte Bibliothek also wie bisher, kein Neuaufbau nötig);
   sonst ihr absoluter Pfad, mit über Symlinks aufgelöster Ablage. Dieselbe Datei hat so in jeder Bibliothek dasselbe
   Vorschaubild; Schwärzen erneuert es, der Papierkorb entfernt es, gleich über welche Bibliothek.
3. **Abgleich:** `VerwaisteVorschauen` der aktiven Bibliothek listet jedes Vorschaubild, das keiner ihrer Aufnahmen
   gehört, auch die einer verlassenen Bibliothek; geräumt wird damit nur, wo ein Aufrufer die Liste löscht (im
   Programm derzeit keiner, Nachtrag 3). Grenze: Vorschaubilder einer verlassenen Bibliothek bleiben liegen. Ein
   geschwärztes Doppel entsteht dadurch nicht mehr, denn jede Datei hat genau ein Vorschaubild; liegen bleibt nur das
   Bild einer Datei, die unverändert noch da ist oder von außen gelöscht wurde. Wer zurückwechselt, findet sie unter
   ihren Namen; fehlende rechnet die Bibliothek beim Anzeigen und beim Abgleich neu. Index-Kennung und Index-Dateien
   ändern sich nicht (Verify Sitzung 11.12. V-4).
4. **Agenten-Aufnahmen:** Liegt die voreingestellte Ablage in der eingestellten, sind auch ihre Agenten-Aufnahmen
   (`schnapp/agents/…`) Agenten-Aufnahmen (`Bibliothek.IstAgent`): Die Leiste und `OhneAgenten` blenden sie aus,
   MCP meldet `agent: true` (F-1755).
5. **Grenze, bleibt so:** Eine eigene ältere Aufnahme aus einem anderen Ordner gilt nach einem Wechsel als Datei von
   außen (Nachtrag 13 Punkt 2). Schwärzen speichert eine geschwärzte Kopie in der eingestellten Ablage; die ältere Datei
   bleibt unverändert. Die Tafel sagt das. Zwei Schreibweisen desselben Ordners ohne Symlink (etwa ein Bind-Mount)
   ergeben weiter zwei Schlüssel (Nachtrag 14 Punkt 8).
6. **Tests und Mutanten:** `TestVorschauGeteiltZwischenBibliotheken`, `TestVorschauEigeneAblageImGemeinsamenOrdner`,
   `TestAgentenAufnahmeInUmfassenderBibliothek`, `TestVorschauSchluesselVorgabeUnveraendert`,
   `TestVorschauSymlinkAufVorgabe` (`internal/library/vorschau_bibliotheken_test.go`), `TestMcpAgentInUmfassenderBibliothek`
   (`cmd/schnapp/mcp_test.go`); Mutanten AM-V1 bis AM-V5 (`scripts/mutanten/ablage-muster.json`) und M-V6
   (`cmd-mcp.json`).
7. **Unlesbare Teile beim Neuaufbau (F-1752):** Ein unlesbarer Unterordner im eingestellten Ordner (etwa `lost+found`)
   hält den Neuaufbau nicht auf; seine Aufnahmen fehlen im Index. `NeuaufbauErgebnis.Uebergangen` nennt ihn, gemeldet
   wird er dem Nutzer nicht (Grenze, Verify Sitzung 11.12. V-6). Eine unlesbare Ablage selbst bleibt ein Fehler.

## Nachtrag 16 (12.12.2026, Claude Opus 5.5; Kritik Abschluss Sprint 20 A-2, A-3, A-4, A-9, A-11, A-12: F-1748, F-1749, F-1750, F-1754, F-1757, F-1758; Verify 1 bis 4: F-1762 bis F-1785; Sitzungskritik und QA: F-1786 bis F-1797): Ablage vor der Aufnahme prüfen, Editor ohne Bibliothek, Agenten-Datei, Papierkorb des Datenträgers, Flatpak-Freigabe

1. **Prüfung vor der Aufnahme (F-1748):** Nachtrag 13 Punkt 1 verlangt die Prüfung „beim Start einer Aufnahme“; sie lief
   aber erst beim Ablegen, nach Countdown, Overlay oder Scroll-Aufnahme. Jetzt prüft `anschluesse.Ausfuehren` Ordner und
   Muster (`bibliotheksOrte`) vor allem anderen; scheitert sie, endet der Lauf mit Exit 1 und Meldung (ohne Terminal als
   Benachrichtigung), ohne dass Monitore, Overlay oder Quelle gerufen werden. Mit `--output` gilt die Bibliothek nicht,
   dort wird nicht geprüft. `schnapp mcp` prüft ohne `output` ebenso vor Dialog und Aufnahme. Die Prüfung liest nur
   `settings.ini` und löst Symlinks auf, dieselbe Arbeit, die vorher beim Ablegen lief (Kernprinzip 4; nicht gemessen).
2. **Der wahre Grund (F-1749):** Statt der Aufzählung aller Verbote nennt die Meldung den Grund, aus dem der Ordner
   abgelehnt wurde: Symlink ohne erreichbares Ziel, kein absoluter Pfad, Heimverzeichnis oder darüber, eigener Ordner
   oder Papierkorb (`library.ErrAblageSymlink`, `…Relativ`, `…Heim`, `…Eigen`, alle auch `ErrAblage`). So auch in der
   Einstellungstafel (`ui.AblageGrund`) und für Agenten (`agentAblageGrund`, englisch).
3. **Editor ohne Bibliothek (F-1749):** Ist `[library] folder` oder `name` ungültig, öffnet `schnapp DATEI` den Editor
   trotzdem, sonst wäre die Einstellungstafel unerreichbar, in der sich der Wert berichtigen lässt. Ohne gültige Ablage
   gibt es keine Leiste der letzten Aufnahmen, kein Ablegen aus der Zwischenablage und keinen Wechsel; Speichern scheitert
   mit dem wahren Grund (gilt als ungesichert, ADR-0020 Nachtrag 7), die Rettungskopie hält die Änderungen, Export und
   Kopieren gehen. Beim Öffnen warnt Schnapp auf stderr und ohne Terminal als Benachrichtigung. Der Wert gilt erst nach
   einem Neustart, wie jede Änderung von `folder` für ein offenes Fenster (Nachtrag 13). Kein stiller Rückfall auf den
   voreingestellten Ordner.
4. **Prüfung:** `cmd/schnapp/ablage_vorab_test.go` (Vorabprüfung je Modus, `--output` ohne Prüfung, Editor mit hängendem
   Symlink, Gründe auf allen Wegen, MCP mit und ohne `output`).
5. **Agenten-Datei (F-1757):** `schnapp mcp` liest `[library] folder` und `name` aus seiner Datei im echten Heim
   (ADR-0030 Nachtrag 4: nicht aus der Umgebung). Zeigt `XDG_CONFIG_HOME` auf eine andere Datei, schreibt die
   Einstellungstafel diese beiden Schlüssel in beide Dateien, wie den Reiter Agents in die Agenten-Datei; die übrigen
   Schlüssel der Bibliothek bleiben in der eigenen. Gelesen werden sie in der Tafel aus der eigenen Datei. Test
   `TestTafelAblageAuchFuerAgenten`, Mutant AM-A8. Die Anleitung des Servers an den Client nennt alle Aufnahmeschichten
   (F-1758, `mcpAnleitung`, `TestMcpAnleitungAlleDesktops`).
6. **Papierkorb auf einem anderen Dateisystem (F-1754):** ADR-0016 hatte andere Dateisysteme „erst bei Bedarf“
   vorgesehen; mit `[library] folder` auf einer zweiten Platte ist der Bedarf da. Scheitert das Verschieben in den
   Papierkorb im Heim mit EXDEV, nimmt `verschiebe` den Papierkorb an der Wurzel jenes Dateisystems nach der
   freedesktop-Spezifikation: `$topdir/.Trash/$uid`, wenn `$topdir/.Trash` ein echter Ordner mit Sticky-Bit ist, sonst
   `$topdir/.Trash-$uid` (angelegt mit 0700). Beide müssen echte Ordner des Benutzers sein, kein Verweis. `Path` in der
   `.trashinfo` steht dort relativ zu `$topdir`. `$topdir` ist der oberste Ordner auf demselben Gerät (`st_dev`).
   Geht das nicht (keine Schreibrechte an der Wurzel, Verweis), bleibt die Aufnahme liegen: `ErrAnderesDateisystem`
   wie bisher. Kein Kopieren und Löschen. Tests `papierkorb_datentraeger_test.go` (TestMain sperrt die echte Wurzel),
   Mutanten AM-P1 bis AM-P5. Grenze: Bind-Mounts auf demselben Gerät sieht die Suche der Wurzel nicht; dann bleibt es
   bei `ErrAnderesDateisystem`. *(Berichtigt durch Punkte 7, 9, 10 und 12: `.Trash` darf auch root gehören, eigene Fehler `ErrKorbUnsicher` und `ErrKorbNichtAnlegbar`; die Grenze zu Bind-Mounts gilt nicht für das Flatpak, dort ist der Papierkorb des Datenträgers abgeschaltet.)*
7. **Nachträge aus dem Verify-Lauf (Sonnet, F-1762 bis F-1767):** Die echte Verdrahtung ist getestet
   (`TestAblageVorabpruefungEchtVerdrahtet`, auch `ModusScroll`). Im Editor ohne Bibliothek ist „New capture“ grau mit
   Grund (`ui.SetzeOhneAblage`), sonst minimierte sich das Fenster und die neue Aufnahme scheiterte an der
   Vorabprüfung. Weicht die Agenten-Datei bei `folder`/`name` von der eigenen ab (vor F-1757 gespeichert), gleicht
   Save sie an, auch ohne Änderung in der Tafel. Der Datenträger-Papierkorb verlangt eine Wurzel, in der niemand sonst
   Einträge tauschen kann (nicht für Gruppe oder andere beschreibbar, oder mit Sticky-Bit), und Papierkorb, `files`
   und `info` als echte eigene Ordner ohne Schreibrecht für andere; die Besitzerprüfung hat eine Naht (`eigeneUid`),
   die Wurzelsuche einen Test ohne Naht. Restgrenze: Zwischen Prüfung und Umbenennen bleibt ein Fenster, in dem nur
   der Benutzer selbst oder root den Papierkorb tauschen kann. *(Berichtigt durch Punkt 9: Restfenster auch für den Besitzer eines Sticky-Ordners, behoben; Angleichen nur mit gültigen Werten.)*
8. **Flatpak (F-1750):** Im Flatpak (`FLATPAK_ID` oder `/.flatpak-info`, das zweite auch für den MCP-Server, der seine
   Umgebung nicht nimmt) gilt ein eingestellter Ordner nur, wenn er schon als Ordner vorhanden ist
   (`library.ErrAblageSandbox`). Nicht freigegebene Heimpfade legte `MkdirAll` sonst im flüchtigen Heim der Sandbox an,
   und die Aufnahmen verschwänden mit ihr. Gewählt statt eines Portal-Dialogs (Dokumenten-Portal gibt nur Pfade unter
   `/run/user/…/doc`, die Bibliothek bräuchte eine dauerhafte Freigabe) und statt eines gesperrten Felds (ein mit
   `flatpak override` freigegebener Ordner soll gehen). Der voreingestellte Ordner (`xdg-pictures/schnapp:create`) gilt
   immer. Test `TestAblageImSandkasten`, Mutanten AM-S1 und AM-S2; `docs/flatpak-hinweise.md`, `docs/settings.md`. *(Ersetzt durch Punkt 9: „vorhanden“ reicht nicht, maßgeblich sind die Freigaben in `/.flatpak-info`.)*
9. **Zweiter Verify-Lauf (Fable, F-1768 bis F-1773), berichtigt Punkte 7 und 8:**
   - **Flatpak (F-1768, F-1772):** „vorhanden“ heißt nicht „freigegeben“: Der Bilderordner ist als Elternordner von
     `xdg-pictures/schnapp` in der Sandbox da, aber flüchtig. Punkt 8 ist ersetzt: Ein eingestellter Ordner gilt im
     Flatpak nur unter einer beschreibbaren Freigabe aus `[Context] filesystems` in `/.flatpak-info` (`host`, `home`,
     `~/…`, absolut, `xdg-<Benutzerordner>[/…]` nach `user-dirs.dirs`; `:ro` zählt nicht, eine Verneinung `!…` über dem
     Ordner sperrt; Unlesbares gilt als nicht freigegeben). Unter einer Freigabe darf er fehlen und wird angelegt.
     `library.freigegeben`, Test `TestAblageImSandkasten`. Annahme, nicht gemessen: `flatpak override` erscheint in
     `/.flatpak-info` (gemessen am 12.12.2026 im Flatpak-Bau, ce7b6fda; Flathub seit 13.12.2026 verworfen, ADR-0082).
   - **Sticky-Besitzer (F-1769):** Punkt 7 nannte als Restfenster „nur Benutzer und root“; in einem Sticky-Ordner darf
     aber auch dessen Besitzer Einträge tauschen. Jetzt gelten `$topdir/.Trash` und eine für andere beschreibbare
     Sticky-Wurzel nur, wenn sie root oder dem Benutzer gehören (`vertraut`, Naht `vertrauterBesitzer`). Damit stimmt
     die Restgrenze von Punkt 7.
   - **Grund nennen (F-1770):** `library.ErrKorbUnsicher` neben `ErrAnderesDateisystem`; die Oberfläche nennt die
     Einhängeoptionen, `docs/settings.md` die Folge (ntfs ohne `uid`/`umask`, `umask=000`). Nach außen nur blanke
     Fehlerwerte (`datentraegerFehler`): Die Oberfläche hängt den Text hinter einem Fehlerwert an.
   - **Angleichen (F-1771):** nur gültige Werte (`ablageGueltig`), und der Reiter Agents kündigt es an.
   - **Tests (F-1773):** Gruppen-Schreibrecht für Wurzel und Papierkorb.
10. **Dritter Verify-Lauf (Sonnet, F-1774 bis F-1780):** In `freigegeben` gilt der genaueste Eintrag über dem Ordner
    (längster Pfad, bei gleichem Pfad der spätere): `:ro` oder `!…` dort sperren auch unter `home` oder `host`, eine
    beschreibbare Freigabe unter `:ro` gibt frei (F-1774, F-1776). `:reset` zählt nicht (setzt Geerbtes zurück;
    ob es in `/.flatpak-info` steht, prüft die Echtprobe vor der Einreichung). Ein Verweis muss geschrieben und aufgelöst
    freigegeben sein (F-1775). Kein Schreibrecht an der Wurzel oder nur lesbar eingehängt heißt
    `library.ErrKorbNichtAnlegbar` mit eigenem Text in der Oberfläche (F-1777); ein Test hält fest, dass Fehler nach
    außen nur die Fehlerwerte tragen (F-1779). `ablageGueltig` merkt sich die letzte Antwort je Wertpaar, der Reiter
    Agents prüft nicht mehr bei jedem Bild (F-1778). Die Voreinstellung gilt im Flatpak auch ganz ohne Freigaben (Test,
    F-1780). Mutanten AM-S8 bis AM-S12, AM-V21 bis AM-V24. *(Verfeinert durch Punkt 11: geschrieben gegen geschriebene, aufgelöst gegen aufgelöste Freigaben.)*
11. **Vierter Verify-Lauf (Fable, F-1781 bis F-1785):** Der Fix von F-1775 brach ein Heim hinter einem Verweis
    (`/home` → `/var/home`): Jetzt wird der geschriebene Ordner gegen die geschriebenen und der aufgelöste gegen die
    aufgelösten Freigaben gehalten (F-1781). `host` schließt nach flatpak-metadata(5) `/app`, `/bin`, `/boot`, `/efi`,
    `/etc`, `/lib*`, `/proc`, `/root`, `/run` (außer `/run/media`), `/sbin`, `/tmp`, `/usr` und `/var` aus; `home/…`
    ist `~/…` (F-1782). Save prüft die Ablage frisch, statt die für den Hinweis gemerkte Antwort zu nehmen (F-1783).
    Systemfehler des Datenträger-Papierkorbs (kein Platz, Ordner weg, E/A-Fehler) kommen ohne Pfad als dieser Fehler
    heraus, die Oberfläche nennt ihn (F-1784). Tests `TestAblageImSandkastenHeimHinterVerweis`,
    `TestDatentraegerFehlerSystemfehlerOhnePfad`, `TestTafelAblageGueltigFrischBeimSpeichern`; Mutanten AM-S13 bis
    AM-S16, AM-V25 bis AM-V28.
12. **Sitzungskritik (Fable) und QA (Sonnet), F-1786 bis F-1797:**
    - **Papierkorb in der Ablage (F-1786):** Ist die Ablage selbst die Wurzel ihres Dateisystems, liegt `.Trash-$uid`
      in ihr; Neuaufbau, Abgleich und die Prüfung auf eine leere Ablage übergehen jetzt `.Trash` und `.Trash-*`
      (`istPapierkorbOrdner`), sonst kam eine weggeworfene Aufnahme beim nächsten Abgleich zurück. Im Flatpak ist der
      Papierkorb des Datenträgers abgeschaltet: Freigaben sind eigene Einhängungen, jedes Wegwerfen liefe dorthin, und
      der Papierkorb läge unsichtbar in der Freigabe. Dort bleibt es bei `ErrAnderesDateisystem`, bis das Portal
      `org.freedesktop.portal.Trash` angebunden ist (F-1797, Sprint 21).
    - **Freigabe ohne Ordner (F-1787):** Ohne `:create` bindet Flatpak nur vorhandene Pfade ein; eine solche Freigabe
      zählt nur, wenn ihr Ordner da ist.
    - **host auf Fedora Atomic (F-1788):** `host` gibt `/home`, `/media`, `/mnt`, `/opt`, `/run/media`, `/srv` auch als
      Verweise unter `/var` frei (`hostFreigaben`, geschrieben und aufgelöst eingetragen).
    - **Texte (F-1790):** Der Grund im Flatpak sagt „nicht zum Schreiben freigegeben; anlegen und freigeben“.
    - Gemessen am 12.12.2026 im Flatpak-Bau (ce7b6fda, Nachtrag 17): `flatpak override` in `/.flatpak-info`, `:reset`,
      `:create`; EXDEV beim Wegwerfen behebt Nachtrag 17 (Portal). Offen: `host` auf Fedora Atomic (zurückgestellt).
    - Tests `TestPapierkorbInDerAblageBleibtDraussen`, `TestPapierkorbDesDatentraegersNichtImFlatpak`,
      `TestAblageImSandkasten`; Mutanten AM-K1 bis AM-K5.

## Nachtrag 17 (12.12.2026, Claude Opus 5.5; Karte #514, F-1797): Wegwerfen im Flatpak über das Papierkorb-Portal

Im Flatpak scheiterte jedes Wegwerfen: Der Papierkorb im Heim der Sandbox (`~/.var/app/…/data/Trash`) ist eine eigene
Einhängung, `rename` liefert EXDEV, und selbst ein gelungenes Verschieben läge in einem Papierkorb, den der Desktop nicht
zeigt. Nachtrag 16 Punkt 12 hat den Datenträger-Papierkorb dort abgeschaltet.

1. **Portal `org.freedesktop.portal.Trash`, Methode `TrashFile(h fd) → u`** (Version 1; 1 heißt verschoben, jeder andere
   Wert gescheitert). xdg-desktop-portal setzt es selbst um, ohne Backend des Desktops: Es sucht den Pfad des
   Deskriptors auf dem Rechner, prüft per statx, dass dort dieselbe Datei liegt, und legt sie nach freedesktop in den
   Papierkorb ihres Datenträgers oder des Heims (Quelle: `desktop-portal/trash.c`, `data/org.freedesktop.portal.Trash.xml`
   im Repo flatpak/xdg-desktop-portal, gelesen 12.12.2026). Verlangt ist ein zum Schreiben geöffneter Deskriptor.
2. **Im Flatpak immer das Portal**, nie der eigene Papierkorb: `verschiebe` öffnet die Aufnahme mit
   `O_RDWR|O_NOFOLLOW|O_NONBLOCK` (kein Verweis wird verfolgt, ein FIFO blockiert das Öffnen nicht), prüft am offenen
   Deskriptor, dass es eine gewöhnliche Datei ist, und reicht ihn an die Naht `library.PortalPapierkorb`. Gesetzt wird
   sie beim Laden von `cmd/schnapp` (`init`, Nachtrag 19) auf `portal.InDenPapierkorb` (eigener Ruf auf dem Sitzungsbus, Frist 10 s). Die Bibliothek kennt D-Bus
   nicht.
3. **Fehler:** Fehlt das Portal oder lehnt es ab, bleibt die Aufnahme liegen: `library.ErrPapierkorbPortal`, eigener
   Text in der Oberfläche („the trash portal of the desktop did not take the file“). Kein Rückfall auf den Papierkorb
   der Sandbox. Außerhalb des Flatpaks bleibt alles wie bisher.
4. **`Verschoben.Papierkorb`** bleibt beim Portal leer: Das Portal sagt nicht, wohin es die Datei gelegt hat. Kein
   Aufrufer liest den Wert außerhalb der Tests.
5. **Prüfung:** Bus-Test mit einem nachgebauten Portal auf eigenem Bus (`internal/portal/papierkorb_bus_test.go`:
   Deskriptor zeigt auf die Datei, ist zum Schreiben offen, Ergebnis 0 und fehlender Dienst), Tests der Bibliothek mit
   Naht (`TestPapierkorbImFlatpakUeberPortal`), Mutanten PP1 bis PP7 (`scripts/mutanten/papierkorb-portal.json`; AM-K2 aus
   Nachtrag 16 Punkt 12 entfällt, PP1 ersetzt ihn). Echtprobe im Flatpak-Bau: Punkt 6.
6. **Echtprobe (12.12.2026, xdg-desktop-portal 1.22.1):** Gemessen zuerst mit einem eigenen Portal auf eigenem Bus und
   mit eigenem `XDG_DATA_HOME` (der Papierkorb des Testrechners hatte 0755), danach, nach `chmod 700` auf Wunsch des
   Nutzers, mit dem echten Portal der Sitzung: Aus dem Flatpak-Bau wirft das Portal eine freigegebene Datei weg
   (Ergebnis 1, Datei und `.trashinfo` im Papierkorb). Das Portal verlangt `~/.local/share/Trash` mit 0700
   und lehnt sonst jede Datei ab („Directory already exists with bad permissions“); Schnapp meldet dann
   `ErrPapierkorbPortal`, die Doku nennt die Ursache. Dazu gemessen, für Nachtrag 16 Punkte 9 bis 12:
   `flatpak override` erscheint in `/.flatpak-info`; dort steht die aufgelöste Liste, `!…` und `:reset` erscheinen
   nicht, `:ro` und `:create` wörtlich. `freigegeben` braucht keine Änderung. Nicht gemessen: `host` auf Fedora Atomic (zurückgestellt, Andi 12.12.2026;
   die GNOME-VM ist kein Atomic).
7. **Nachprüfung (Kritik 12.12.2026 abends, K-3 bis K-5, K-9):** Meldet das Portal Erfolg, prüft `ueberPortal` mit
   `Lstat`, dass die Datei weg ist; liegt sie noch da, kommt `ErrPapierkorbPortal`, Index und Vorschau bleiben.
   Eine schreibgeschützte Aufnahme (Rechte 0444, Freigabe mit `:ro`) lässt sich im Flatpak nicht wegwerfen, weil das
   Portal einen beschreibbaren Deskriptor verlangt; das Öffnen scheitert mit EACCES, EPERM oder EROFS, Schnapp meldet
   `library.ErrPapierkorbSchreibschutz` („in the Flatpak only writable captures can be moved to the trash“). Versagt
   das Portal selbst (fehlt, Frist, Ablehnung), fragt ein Lauf von `Aufraeumen` oder `InPapierkorbMehrere` es für die
   übrigen Aufnahmen nicht mehr; sie bleiben liegen und werden gemeldet (sonst wartete das tägliche Aufräumen vor dem
   Editor N × 10 s). Tests `internal/library/papierkorb_portal_test.go`, Mutanten PP8 bis PP14.

## Nachtrag 18 (12.12.2026, Claude Opus 5.5; Karte #566): Platzhalter {screen}, {window}, {app}

Nachtrag 13 Punkt 3 hatte Monitor-, Fenster- und Programmnamen zurückgestellt. Entschieden vom Orchestrator der Sitzung.

1. **Woher die Angaben kommen:** `capture.Bild` trägt neben `Bildschirm` die Felder `Fenster` (Titel) und `Programm`.
   Nur die KWin-Schicht füllt sie: Meldet KWin in der Antwort einer Aufnahme `windowId` (ScreenShot2/3 bei
   `CaptureInteractive` kind 0), fragt `KWin.fensterAngaben` über die Naht `transport.fensterInfo` die Methode
   `org.kde.KWin.getWindowInfo(s)` auf `/KWin` (Dienst `org.kde.KWin`; Antwort `a{sv}`, leer bei unbekannter Kennung;
   Quelle: invent.kde.org/plasma/kwin `src/dbusinterface.cpp`, `src/org.kde.KWin.xml`). `Fenster` ist `caption`,
   `Programm` ist `desktopFile` ohne Ordner (KWin kann einen absoluten Pfad liefern, Kritik 12.12. K-7) und ohne
   `.desktop`, sonst `resourceClass`. Fehler, Zeitgrenze (2 s) oder leere Antwort lassen
   beide leer; die Aufnahme gilt trotzdem (nur eine Zeile mit `SCHNAPP_DEBUG`). Portal und wlroots haben keine
   Fensteraufnahme mit Titel; dort bleiben die Felder leer.
2. **Platzhalter:** `{screen}` (Name des Monitors, etwa `DP-1`), `{window}` (Fenstertitel), `{app}` (Programm), in jeder
   Stufe erlaubt. `library.Herkunft{Bildschirm, Fenster, Programm}` trägt die Werte; `Muster.Name` und
   `Muster.ErsteFreieNummer` bekommen sie als Argument. Die Längenprüfung von `LeseMuster` rechnet mit der größten
   eingesetzten Breite: 32, 60 und 40 Bytes.
3. **Freitext bereinigen** (`bereinigeFreitext`): ungültiges UTF-8 fällt weg; Leerraum, Steuerzeichen, unsichtbare Format-
   und Trennzeichen (Cf, Zl, Zp) sowie `/` und `\` werden zu einem Leerzeichen, Folgen davon zu einem; Leerzeichen und
   Punkte am Rand fallen weg; dann auf die Breite aus Punkt 2 gekürzt, an einer Zeichengrenze, und der Rand erneut
   bereinigt. Leer heißt: Der Platzhalter fällt weg.
4. **Nach dem Einsetzen** (`stufeBereinigen`, `Muster.Name`): je Stufe Leerraum am Rand weg, Folgen zu einem
   Leerzeichen, Punkte am Anfang weg. Das letzte geht über die Vorgabe hinaus: Ein leerer Platzhalter vor einem Punkt
   (`{app}.{n}`) ließe sonst einen versteckten Namen entstehen; die Bereinigung des Freitexts allein schließt das nicht
   aus. Eine leere Ordner-Stufe fällt weg, ein leerer Dateiname heißt `capture`. Ist die erste Ordner-Stufe danach gleich
   `agents` (`library.AgentenOrdner`), bekommt sie ein `_` vorangestellt, sonst hielte die Bibliothek die Aufnahme für
   die eines Agenten. Liegt der eingestellte Ordner über der voreingestellten Ablage, prüft `ablegen` zusätzlich den
   ganzen Ordnerpfad einer Nutzer-Aufnahme gegen deren Agenten-Ordner (`schnapp/agents/`, ohne Beachtung der
   Groß-/Kleinschreibung); trifft er ihn, bekommt die Stufe `agents` ein `_` (Kritik 12.12. K-6).
   `ErsteFreieNummer` rechnet mit derselben Bereinigung (NUL statt der Zahl).
5. **Durchreichen:** `anschluesse.speichere` und `anschluesse.ablegen` bekommen die Herkunft; die Bibliothek legt mit
   `AblegenMit` und `AblegenAgentMit` ab, `Ablegen` und `AblegenAgent` bleiben als Hülle mit leerer Herkunft (Editor,
   Zwischenablage, Übernahme). Werte: benannter Monitor der angefragte Name; Monitor am Zeiger und Auswahl im Dialog
   des Desktops `Bild.Bildschirm`; Bereich und Monitor per Klick im Overlay der Monitor der Wahl; Wiederholen der
   gemerkte Monitor; alle Monitore leer; Fenster `Bildschirm`, `Fenster`, `Programm` des Bilds; Scroll-Aufnahme der
   Monitor der Bereichswahl; MCP (`capture_screen`, `capture_repeat`) `Bild.Bildschirm`. Mit `--output` gilt kein
   Muster.
6. **Kernprinzip 3:** Fenstertitel und Programm stehen nie in den Metadaten der Datei (`snAP`, `fileformat.Metadaten`),
   nur im Namen, wenn der Nutzer das Muster so einstellt.
7. **Tafel:** Die Vorschau des nächsten Namens setzt Beispielwerte ein (`DP-1`, „Example window“ übersetzt, `firefox`).
   Enthält das Muster `{window}`, sagt die Tafel, dass Fenstertitel Privates enthalten können, etwa den Betreff einer
   Mail. Enthält es `{window}` oder `{app}`, sagt sie, dass beide nur bei Fensteraufnahmen unter KDE bekannt sind und
   sonst wegfallen (Kritik 12.12. K-8).
8. **Prüfung:** `TestBereinigeFreitext`, `TestMusterHerkunft`, `TestAblegenMitHerkunft` (auch: nichts davon in den
   Metadaten), `TestFensterAngaben` (Attrappe: Werte, Fehler, Vorrang der Desktop-Datei, keine Frage ohne `windowId`),
   `TestHerkunftDurchgereicht`, `TestMcpHerkunft`, `TestScrollAufnahme`, `TestTafelBibliothekOrt`; Mutanten HK1 bis
   HK17 (`scripts/mutanten/dateiname-herkunft.json`; HK15 bis HK17 und `TestAblegenMeidetAgentenordnerDerVorgabe` aus
   der Kritik 12.12. abends), HK18 und `TestAblegenNummerNachHerkunftOhneLuecke` (F-1798). Echtprobe gegen KWin:
   `scripts/drehbuecher/fenster-587.sh` (12.12.2026, Karte #587; Programm und Titel kamen an).

## Nachtrag 19 (12.12.2026, Claude Opus 5.5; Kritik Abschluss Sprint 21 K-1 bis K-8: F-1799 bis F-1806): Freitext härter, Papierkorb-Portal mit Zeitgrenze

Kritiker Fable 5.2 über `cbdc9701..48592f95`. Entschieden vom Orchestrator; alle acht Funde vor v0.14.0 behoben.

1. **Zeichen, die Dateisysteme ablehnen** (K-1): `bereinigeFreitext` macht zusätzlich `< > : " | ? *` (FAT, exFAT, NTFS,
   SMB lehnen sie ab; ein Fenstertitel mit `:` oder `|` ließ das Ablegen auf einem Stick scheitern) sowie `$` und Backtick
   (K-4: setzen in Skripten etwas ein) zu Leerzeichen. Nur der eingesetzte Freitext; was der Nutzer selbst ins Muster
   schreibt, bleibt seine Wahl.
2. **Kein Bindestrich am Anfang einer Stufe** (K-4): `stufeBereinigen` nimmt nach Punkten auch Bindestriche am Anfang
   weg (`{app}-{n}` ohne Programm ergab `-1.png`, ein Titel `-rf ~` den Namen `-rf ~.png`, den Programme als Option
   lesen). `ErsteFreieNummer` nutzt dieselbe Bereinigung und bleibt damit gleich.
3. **Fensterklasse ohne Ordner** (K-5): Wie bei der Desktop-Datei (Nachtrag 18 Punkt 1) zählt bei `resourceClass` nur
   der letzte Bestandteil; ein Pfad trüge sonst Ordner- und Benutzernamen in `{app}`.
4. **Formatzeichen fallen weg** (K-8): Unsichtbare Formatzeichen (Cf: weiches Trennzeichen, Richtungszeichen, Breite
   null) werden entfernt statt zu Leerzeichen (Nachtrag 18 Punkt 3); sie zerrissen sonst Wörter. Zeilen- und
   Absatztrenner zählen weiter als Leerraum (`unicode.IsSpace`).
5. **Agenten-Ordner in jeder Schreibung** (K-8): `LeseMuster` lehnt `agents` als erste Stufe in jeder Schreibung ab,
   `Muster.Name` stellt einer ersten Stufe, die so heißt, in jeder Schreibung `_` voran — wie `agentenordnerMeiden`.
   Ein Programm `Agents` landet so auf einem Dateisystem ohne Groß-/Kleinschreibung nicht im Agenten-Ordner.
6. **Verdrahtung und Frist geprüft** (K-2): `cmd/schnapp` setzt `library.PortalPapierkorb` in `init` statt in `main`;
   `TestPapierkorbPortalVerdrahtet` prüft Anbindung, Deskriptor und Frist (`fristPapierkorb`, 10 s). Der Bus-Test
   prüft ein Portal, das nicht antwortet: Die Frist des Aufrufers beendet den Ruf mit Fehler.
7. **Zeitgrenze je Lauf** (K-3): Ein Lauf von `Aufraeumen`, `InPapierkorb` oder `InPapierkorbMehrere` gibt dem Portal
   insgesamt `portalZeit` (5 s) in Rufen (gezählt wird die Dauer um `ueberPortal`, nicht die Wanduhr, sonst zählte das
   Lesen der Kandidaten beim Aufräumen mit; Verify V-1); danach geht keine Aufnahme mehr ans Portal, die übrigen bleiben liegen
   (`ErrPapierkorbPortal`). Mit der Frist eines Rufs verbringt ein Lauf unter der Sperre der Bibliothek so höchstens etwa
   15 s in Portal-Rufen, so lange wie das Speichern beim Beenden wartet (ADR-0020 Nachtrag 2); das Lesen der Kandidaten
   beim Aufräumen kommt dazu wie außerhalb des Flatpaks (Verify 2 W-4). Eine eigene Bus-Verbindung je Ruf bleibt: Sie
   kostet Millisekunden und hält die Naht schlicht. Zu Nachtrag 17 Punkt 7 und zur Commit-Message von 218875b9: Bei
   `InPapierkorb` (eine Datei) wirkt `portalAus` nicht über den Lauf hinaus; jeder Aufruf beginnt neu.
8. **Nach einem Portal-Fehler nachgeprüft** (K-7): Meldet das Portal einen Fehler (etwa die Frist), ist die Datei aber
   schon weg, gilt sie als verschoben; Index und Vorschau gehen. Wirft das Portal sie erst nach der Nachprüfung weg,
   räumt der nächste Abgleich den Eintrag auf.
9. **Kein Leck in Rohbytes** (K-6): `TestAblegenMitHerkunft` sucht Titel, Programm und Monitor auch in den Bytes der
   Datei und der Vorschau, nicht nur in den gelesenen Metadaten.
10. **Prüfung:** `TestBereinigeFreitext`, `TestMusterHerkunft`, `TestFensterAngaben` (Klasse als Pfad),
    `TestPortalFehlerAberDateiWeg`, `TestPortalZeitgrenzeJeLauf`, `TestPapierkorbPortalVerdrahtet`,
    `TestPapierkorbAufEigenemBus`; Mutanten HK19 bis HK23, AM-S21, PP-S21-1 bis PP-S21-6. HK2 entfällt: Zeilen- und
    Absatztrenner deckt schon `unicode.IsSpace`, der Mutant war gleichwertig.
11. **Verify-Lauf über die Nacharbeit** (Sonnet 5.5, `48592f95..4f901326`, V-1 bis V-4, F-1807 bis F-1810): Die
    Zeitgrenze zählt nur die Portal-Rufe (`portalVerbraucht`, Punkt 7). Der Aufbau der Bus-Verbindung läuft ebenfalls
    unter der Frist (`verbindeMitFrist`: Adresssuche und Verbinden kennen keine, ein Bus, der dabei nicht antwortet,
    hielt sonst unbegrenzt; eine verspätete Verbindung wird geschlossen). `LeseMuster` lehnt eine Stufe mit führendem
    Bindestrich ab wie eine mit Punkt, statt ihn still wegzunehmen (`-{n}` war bis dahin gültig und ergab danach
    `5.png`; eine solche Einstellung gilt jetzt als ungültig wie jede andere). Tests
    `TestAufraeumenBeginntNeuenPortalLauf`, `TestPapierkorbVerbindungMitFrist`, `TestPortalZeitgrenzeJeLauf` (auch der
    Wert von `portalZeit`); Mutanten PP-S21-2 (neu gefasst), PP-S21-7 bis PP-S21-10, AM-S21-2; HK19 umbenannt.
12. **Zweiter Verify-Lauf** (Fable 5.2, `4f901326..acbfb915`, W-1 bis W-4, F-1811 bis F-1814): `verbindePapierkorb`
    gibt `dbus.WithContext(ctx)` mit; godbus schließt damit eine Verbindung, deren Anmeldung oder Hello bei Ablauf der
    Frist noch hängt, selbst, und es bleibt keine Goroutine mit offenem Socket liegen (die Aussage in Punkt 11, die
    Verbindung kenne keine Frist, galt nur für Adresssuche und Verbinden). Der Zweig für einen abgebrochenen Kontext
    entfällt (`cmd/schnapp` gibt nur eine Frist). Der Test der Zeitgrenze lässt die Uhr auch zwischen den Rufen laufen
    (eine Wanduhr-Grenze fiele auf), der Bus-Test prüft, dass die verspätete Verbindung geschlossen wird und die Frist
    den Ruf beendet, nicht die Verbindung. Die Aussage „höchstens etwa 15 s“ gilt für die Zeit in Portal-Rufen (Punkt
    7). Mutanten PP-S21-11, PP-S21-12; PP-S21-10 an die neue Naht angepasst. Ohne Mutant bleibt `WithContext` selbst (ein Bus, der bei der Anmeldung hängt, lässt sich nur mit eigenem Socket
    nachbauen); die Folge für Schnapp, die Einordnung des Fehlers, prüft Punkt 13.
13. **Sitzungskritik 13.12.** (Fable 5.2, `acbfb915..a5104ace`, K-1 bis K-7; Sitzungs-QA Sonnet 5.5, Q-1 bis Q-3;
    F-1815 bis F-1817): Schließt godbus die hängende Verbindung bei Fristablauf selbst, kann deren Lesefehler vor
    `ctx.Done` ankommen; `papierkorbRuf` meldet deshalb bei jedem Fehler mit abgelaufenem oder abgebrochenem Kontext
    `ctx.Err()`, nie `ErrKeinPortal` (`TestPapierkorbFristNieAlsKeinPortal`, Mutant PP-S21-13). Dazu Doku: README
    (GNOME und Hyprland in Testmaschinen erprobt, Flatpak vorbereitet statt „läuft“), Release-Notizen im Repo
    (Vorschau zeigt ein Beispiel, `{n}` füllt keine Lücken), Metainfo-Datum 2026-12-13, Lehren-Stand, Quellenlog,
    `docs/architektur.md`.

# Lehren aus der Arbeit an Schnapp

Stand: 2026-12-13 (laufend ergänzt, zuletzt 12.12. spät: fremder Text im Dateinamen für FAT und NTFS, Verdrahtung in init, Frist je Lauf, offizielles Go im SRPM, pgrep-Warteschleife findet sich selbst; davor 12.12. abends: Erfolg von außen nachprüfen, Laufnamen-Filter auf Gleichheit; davor 12.12.: neuer Zeichenweg nimmt alten Tests ihren Weg, Umgebungsgrenze braucht Naht, Aufrufe an Nähten zählen, fremde Formate erst gegen die Spezifikation, Fix bricht Nachbarfall, Fehlerwerte blank nach außen, ungemessene Plattform-Annahmen brauchen eine Karte, Papierkorb in der Ablage; davor 11.12. nachmittags: replaces_id behält die Kennung, Rücknahme bei jedem Ende, eingestellter Ordner ist fremd, Symlinks, Grenzen nach dem Einsetzen, Mutanten-Platzhalter, Signal nach exec, Verdrahtungstest; davor 11.12. mittags: alle Ausgänge nur nach Liste, Auswahlregel je Zweck, Benachrichtigung ist Markup, Schlüssel in Containern verdecken, curl ist nicht der Browser, ISA-Marke lokaler Bauten; davor 11.12. früh: Verify-Kette und Freigabe S19 — Verify hebt Finding-Typ, Benachrichtigung gehört ihrer Verbindung, nach Löschen nur nennen was liegt, Kette am [S]-Pfad durch Weglassen beenden, Distro-Go macht govulncheck blind, toolchain-Zeile gilt nicht bei GOTOOLCHAIN=local, Werkzeugketten nur mit &&; davor 10.12. nachts: Abschluss Sprint 19 — Absicherung nimmt Information weg, Push als zählender Lauf, Prüfmuster im Kritiker-Prompt; davor 10.12. abends: Mutanten in der CI, Testattrappen; davor 10.12.: Mutanten-Überlebende schließen; davor 10.12.: Kopie des Portals; davor 07.12. abends: Probe der Scroll-Aufnahme, Wettlauf im Testnachbau, Regeln aus Varianten; davor 07.12.: Pakete einreichen, Toleranz beim Zusammensetzen; davor Sitzungs-QA 05.12. abends: Countdown, Druck- und Exporttafel (F-1516 bis F-1533), davor Sprint-Abschluss 14 (CI zwei Tage rot, F-1481 bis F-1495), davor Sprint 14, Karten #451, #448, #446, #447 (Altlast heilen, Drehmitte, Drehgriff im Zeichenwerkzeug, Messbedingungen, übernommene Testvorschläge), davor Karten #441 und #440 (Rendern an der Budgetgrenze, Zeilenfahrt), davor Karten #386 und #425 (Mauszeiger-Schalter, Einstellungsarchiv, F-1349 bis F-1365), davor Karten #424 und #426 (Ebenenliste: Kontextmenü, Ablegen in Gruppen, F-1284, F-1285, F-1325; rollende Menülisten, F-1296, F-1034, F-1326) und die Messungen zu #386/#395; davor Karte #428 Teil d/#433 (F-1319 bis F-1324); davor Karte #320 (Textfeld, Text und Sprechblase in einem Werkzeug); davor Karte #317 (Farbpaar, Paletten, „Erweitert“); davor Karte #336 (Bildeffekte, F-1239 bis F-1246); davor Karte #419 (Bildgröße ändern, F-1231 bis F-1238); davor Karten #373, #339, #327 (Export mehrerer, PDF, Drucken, F-1159 bis F-1186, Sitzungs-QA 30.11.); davor Karten #373, #414 bis #418 (Rettungskopie nach ErrIndex, veraltete Indexzeilen, Schlagworte für viele, F-1142, F-1149 bis F-1155); davor Karten #360, #373, #411, #413 (Papierkorb vieler, Rückfrage, Schlagworte mehrerer, Farbe vom Bildschirm, F-1120 bis F-1148); davor Karte #330 (Spotlight, F-1103 bis F-1119); davor Karten #408 (Gedankenblase, F-1079 bis F-1089) und #332 (Stempel, F-1090 bis F-1100); davor Karten #403 bis #405 und #396 mit Kritik (F-1052 bis F-1056); davor Karten #329 und #333 mit Kritik, Verify und Doku-QA (F-1029 bis F-1050); davor Karten #341 und #328 mit Kritik, Verify und Doku-QA (F-1007 bis F-1028); davor Karten #335/#393 mit Kritik (F-984 bis F-993); davor Karten #377/#389 und #354/#390 mit Kritik und Verify (F-943 bis F-969); davor Karten #361 und #334 Teil 1 mit Kritik (F-887 bis F-893); davor Karten #313 Teil 2 und #369 mit Sitzungs-QA (F-873 bis F-880); davor #313 Teil 1 und Sitzungs-QA (F-860 bis F-872); davor #363 Teil 2 und Sitzungs-Kritik (6); davor #353 bis #364 und Sitzungs-Kritik (4); davor #349 bis #352, #358). Kurze Regeln aus Fehlern und Befunden; Einzelheiten in `docs/findings.md`.

## Sitzung 11.12.2026 nachmittags: Ablage, Portal-Kopie, Mutanten (F-1689, F-1707, #562, F-1727 bis F-1737)

- **`replaces_id` behält nach der Spezifikation die Kennung.** Wer eine Benachrichtigung ersetzt, die der Dienst beim
  Klick schon geschlossen hat, bekommt nach der Spezifikation dieselbe Kennung zurück (am echten Plasma noch nicht
  geprüft), und das schon wartende
  `NotificationClosed` sieht aus wie das Schließen der neuen Meldung. Sicher ist nur: alte schließen, neue mit
  `replaces_id` 0 zeigen und an der Kennung unterscheiden (F-1727, ADR-0079 Nachtrag 6). Die Attrappe im Test muss beide
  Verhalten können, sonst prüft sie nur die eigene Annahme.
- **Was ohne Ablaufzeit steht, braucht eine Rücknahme bei jedem Ende.** Ein Hinweis, der nur „vor der nächsten Aufnahme“
  zurückgenommen wird, überlebt das Ende des Prozesses; der nächste kennt die Kennung nicht (F-1728).
- **Ein einstellbarer Ordner ist nicht mehr Schnapps Ordner.** Rechte nachziehen, Listen neben dem Index, Annahmen über
  den Inhalt galten nur, solange Schnapp den Ordner selbst anlegte. Beim Einstellbar-Machen jede Stelle suchen, die den
  alten Ort voraussetzt (`eigenerOrdner`, `imports.jsonl`; F-1729, F-1730).
- **Eine Pfadprüfung auf Text lässt Symlinks durch.** Den längsten vorhandenen Anfang mit `EvalSymlinks` auflösen und
  beide Fassungen prüfen (F-1734).
- **Grenzen nach dem Einsetzen rechnen.** Ein Muster mit 200 Bytes kann nach dem Einsetzen über NAME_MAX liegen; dann
  scheitert erst das Ablegen nach der Aufnahme (F-1731).
- **Ein Mutant, der Code löscht, braucht einen Platzhalter.** Fällt die einzige Verwendung einer Variablen oder eines
  Imports weg, baut er nicht und zählt als FEHLER. `_ = x` oder `&& false` behalten die Namen; vorab `-trocken -bau`.
- **Der Bau-Trockenlauf deckt verschobene Muster auf.** Nach einem Umbau zeigt erst `go run . -trocken -bau -seit
  origin/main`, dass ältere Mutanten (M33, E25) ihre Stelle verloren haben.
- **Ein gefangenes Signal steht nach `exec` wieder auf der Voreinstellung.** Unter `nohup` erben Kinder das Ignorieren
  von SIGHUP; ein eigener `signal.Notify` im Testprozess hebt es für sie auf, statt den Test springen zu lassen (F-1490).
- **Verdrahtung braucht einen eigenen Test.** Fünf Aufrufstellen konnten wieder `library.OrteAus` rufen, ohne dass ein
  Test rot wurde; ein Strukturtest (`TestOrteNurUeberEinstellungen`) und ein Test je Sonderweg (MCP-Heim) schließen das
  (F-1732).

## Sitzung 11.12.2026: Trockenlauf mit Bau, Fehlerausgänge, Test-VM (F-1712, F-1686, F-1718 bis F-1726)

- **„Alle Ausgänge“ erst nach einer vollständigen Liste behaupten.** F-1686 wurde als „alle Ausgänge mit Exit ≠ 0“
  archiviert, zwei in `scroll.go` liefen weiter nur nach stderr (Kritik K-1). Vor so einem Satz die Liste aus
  `grep -n 'exitFehler' DATEI…` abhaken, und je Stelle ein Testfall oder ein Mutant, sonst zählt sie nicht als geprüft (K-2).
- **Eine Auswahlregel gehört zum Zweck.** Die Regel „geänderter Testordner wählt alle Mutanten“ ist für den echten Lauf
  richtig (ein geschwächter Test lässt Mutanten überleben). Für den Bau ist sie falsch und machte aus einem Testcommit
  20 Minuten CI (K-3). Wer eine Funktion für einen zweiten Zweck wiederverwendet, prüft jede ihrer Regeln gegen den
  neuen Zweck.
- **Benachrichtigungstext ist Markup.** Plasma meldet `body-markup`; ein Dateiname mit `<a href=…>` wurde zum Verweis.
  Seit F-1723 maskiert `notify.schicke`, wenn der Dienst Markup kann.
- **Ein Schlüssel im Projektordner ist in jedem Container sichtbar, der die Wurzel einhängt.** `ssh/` wird bei
  `bauen.sh` und `copr/pruefen.sh` mit einem leeren tmpfs verdeckt (F-1724). Wer einen neuen Container-Aufruf mit
  der Wurzel baut, verdeckt ihn ebenso.
- **Öffentliche Kommentare tragen keine Gerätenamen.** Ein `.gitignore`-Kommentar nannte die Test-VM mit Gerätenamen;
  die automatische Prüfung hielt den Commit an. Vor jedem Commit den Diff auf die Muster aus `CLAUDE.local.md`.
- **Ein HTTP 200 per curl sagt nichts über die Seite im Browser.** Die AUR-Registrierung antwortete per curl 200 ohne
  Sperrtext, im Browser weiter 503 „temporarily closed“. Solche Seiten nicht per Skript prüfen; der Status kommt von
  Andi oder aus der Ankündigung.
- **Lokale Bauten laufen nicht auf jeder CPU.** CachyOS-Pakete sind für x86-64-v3 gebaut; ein lokal gelinktes Binary
  erbt die ISA-Marke. Für Proben in fremden VMs das Fedora-RPM aus `packaging/copr/pruefen.sh` nehmen.
- **Ein Tastenkürzel erst im Code nachsehen, dann behaupten.** Strg+Q gibt es in Schnapp nicht (Schließen: Strg+W);
  ein Kartenkommentar behauptete das Gegenteil und musste berichtigt werden.

## Abschluss Sprint 19: Verify-Kette und Freigabe (10.12.2026 spät bis 11.12. früh, F-1674, F-1687 bis F-1717)

- **Ein Verify kann den Typ eines geparkten Findings heben.** F-1674 lag als [K] P3 im Backlog. Der zweite Verify
  zeigte, dass der neue Hinweis aus F-1684 dieselbe Lücke hat und Ordner und Dateinamen ins Bild des Agenten tragen
  kann: [S], damit release-blockierend. Wer einen neuen Text mit Pfad auf einen bestehenden Weg legt, liest die offenen
  Findings dieses Wegs mit und ordnet sie neu ein.
- **Eine Benachrichtigung gehört ihrer Verbindung.** Ein Dienst darf das Schließen von einer fremden Verbindung
  ablehnen. Der Besitzer (hier der Helferprozess) schließt sie; der Server schickt seinem eigenen Kind ein Signal über
  `cmd.Process` (Ziel fest, nach `Wait` liefert Go `ErrProcessDone`), statt die Kennung selbst zu schließen.
- **Eine Verify-Kette am [S]-Pfad endet erst, wenn der Pfad kleiner wird, nicht schlauer.** Sechs Läufe fanden je
  einen neuen Randfall der Rücknahme (toter Helfer, hängender Dienst, falsche Kennung, Fristen). Erst als die Meldung
  „Copy not deleted“ zeitweise keine Dateinamen mehr trug, entfiel der ganze Zweig; F-1707 holte den Ort später zurück,
  indem die Meldung an die Stelle der Frage trat und damit unter dieselbe Rücknahme fiel (ADR-0079 Nachträge 5 und 6).
  Vor der dritten Runde am selben Pfad fragen: Lässt sich das Schutzwürdige weglassen oder an einen Ort hängen, der
  ohnehin zuverlässig zurückgenommen wird?
- **Distro-Go macht govulncheck blind für die Standardbibliothek.** Ein Distro-Go mit Zusatz in der Kennung (`go1.27.4-X:nodwarf5`); govulncheck
  erkennt darin keine Version und prüft `stdlib` still nicht. Lokal „0 vulnerabilities“, die CI fand GO-2026-7038.
  Lokal nur mit der offiziellen Toolchain prüfen (`toolchain` in `go.mod`, kein `GOTOOLCHAIN=local`) und im
  JSON-Ausgang `config.go_version` ansehen. Das gilt je Modul: Eine `toolchain`-Zeile nur im Wurzelmodul lässt `ocr`,
  `draw` und die Werkzeuge weiter blind (F-1714).
- **Die `toolchain`-Zeile wirkt nicht, wo `GOTOOLCHAIN=local` gesetzt ist.** COPR-Spec und Nix bauen so; dort baut das
  Go der Distribution. Wer `toolchain` wegen einer Schwachstelle hebt, hebt dort die Mindestfassung mit (F-1713),
  sonst trägt ein Paket die Lücke, die die Notizen als behoben melden.
- **Werkzeugketten vor einem Commit nur mit `&&`.** Ein Python-Skript für die Doku brach ab, der Commit in derselben
  Zeile lief trotzdem und nahm die Freigabezeile mit (vor dem Push mit `--amend` behoben). Wiederholt: dieselbe Lehre
  stand am 09.12. („Tests mit && vor den Commit“); ein Werkzeug fehlt noch.
- **Nach Löschen nur nennen, was liegt.** „Nicht alle gelöscht“ heißt nicht „keine gelöscht“: Hinweis, gemerkte
  Liste und Agententext werden aus dem Dateistand danach gebildet, nicht aus der Liste davor.

## Abschluss Sprint 19: Nacharbeit und Verify (10.12.2026 nachts, F-1671 bis F-1686)

- **Eine Absicherung kann auf einem anderen Weg Information wegnehmen.** F-1672 ließ den Kopie-Helfer ohne Knöpfe
  scheitern statt zu fragen. Im CLI-Weg meldet der Aufrufer dann den Pfad, im MCP-Weg nur auf stderr des Servers.
  Vorher stand dort wenigstens die Frage mit Ordner und Datei (F-1684, erst der Verify sah es). Wer einen Pfad in
  „Fehler“ umlenkt, prüft jeden Aufrufer dieses Fehlers auf das, was der Nutzer danach noch sieht.
- **Ein Test, der den Zustand selbst zurücksetzt, verdeckt den Fehler, den er prüfen soll.** `TestGrenzeGeladen`
  leerte die Fehlertabelle vor dem zweiten Laden (QA3-V2 überlebte). Ebenso fing eine neuere Vorprüfung den Abbruch,
  bevor die geprüfte Schleife ihn sah (K202-B3c). Nach einem Umbau die Tests eines Mutanten darauf ansehen, welcher
  Weg den Fall heute tatsächlich abfängt.
- **Zwei gleich große Summanden verdecken sich.** BF39 strich die Punkte des Körpers; die Sichtbarkeit zählt etwa
  ebenso viel, und die Schranke „mindestens die Punkte“ hielt weiter. Schranken über die Summe aller Teile legen.
- **Ein Push an `mutanten.yml` oder `scripts/mutanten/*.go` startet den zählenden Lauf.** Den Push mit so einer
  Änderung bewusst ans Ende der Nacharbeit legen, sonst prüft der Lauf einen Zwischenstand. Seit 12.12. (ADR-0076
  Nachtrag 5) zählt auch ein Start von Hand mit leerem `seit`, weil der Laufname die Eingaben trägt. Vorher war er
  über die API nicht von einem eingeschränkten Lauf zu unterscheiden. Eine Prüfregel, die an fehlender Sichtbarkeit
  scheitert, lässt sich oft heilen, indem man das Fehlende sichtbar macht.
- **Ändert sich eine Regel, ändert sich der Kritiker-Prompt mit.** Der Kritiker prüfte den Klarnamen mit dem alten
  Prüfmuster und meldete ihn als [S]; die Entscheidung stand nur in `CLAUDE.local.md`. Neue Entscheidungen, die ein
  Prüfmuster ändern, in den Prompt nehmen.
- **Ein Prüftext fängt Wörter, nicht Bedeutung.** Der Findings-Abgleich hält „Restrisiko“ in einer akzeptierten
  Statuszeile für ein Offen-Signal („Rest“). Statuszeilen akzeptierter Befunde ohne Wörter wie Rest, offen, noch.
- **Gerundete Lagen lassen Lücken.** Monitore an logischer Lage × gebrochene Skala: gerundete Anfänge
  (2560,5 → 2561) lassen eine durchsichtige Spalte; abgerundet stoßen sie aneinander, die Bildgröße folgt aus den
  echten Puffern (F-1675).

## Mutanten in der CI, Testattrappen, verschachtelte Compositoren (10.12.2026 abends, Karten #539, #508, #509, #550)

- **Eine Matrix teilt sich die Runner des Kontos.** Der Plan Free erlaubt 20 gleichzeitige Jobs für alle Workflows
  zusammen. 20 Mutanten-Teile belegten alles, und `test` und `release` warteten stundenlang. Deshalb gilt
  `max-parallel` unter der Grenze, mit Platz für die übrige CI.
- **`restore-keys` nimmt das erste Präfix mit Treffer.** Ein Rückfall „sonst irgendein Teil“ hinter dem eigenen Teil
  greift nie, sobald jeder Teil einen eigenen Cache hat. Eine Matrix mit wandernden Gruppen braucht einen gemeinsamen
  Stand: Artefakt je Teil, ein Abschluss-Job vereinigt (`jq -s add`) und sichert einmal (Kritik 2, K2-1).
- **Hyprland nie verschachtelt starten:** Es versucht zuerst DRM über logind, also die laufende Sitzung zu übernehmen.
  Neue Compositoren vor dem ersten Start auf ihr Backend-Verhalten prüfen (ADR-0080 Nachtrag 4).
- **Ersetzungen im Test brauchen den eindeutigen Kontext.** `strings.Replace(gut, "freigabe = true;\n", …, 1)` traf die
  Kommentarzeile des Beispiels. Der Fall bestand zufällig oder scheiterte aus dem falschen Grund. Deshalb mit
  Einrückung ersetzen und prüfen, dass jeder Fall das Beispiel wirklich ändert.
- **Eine Leitungs-Attrappe muss nach `Close` scheitern.** Ein Schreiber, der nach dem Schließen weiter Erfolg meldet,
  hält die Schleife ewig fest. Der Test hing 5 s, statt etwas zu prüfen.
- **Gegenprobe gehört zu jedem neuen Test:** altes Skript bzw. abgeschalteten Zweig einsetzen und Rot sehen (Kopie
  nach `tmp/`, zurückkopieren, `cmp`). Erst die Kritik zeigte zwei ungeprüfte Zusagen (Stopp vor Rückfall, gemeinsame
  Frist).
- **Ein Mutant, der nicht baut, ist ein Fund.** KL32 entfernte die einzige Verwendung von `start` und baute nicht. Der
  echte Lauf meldet das jetzt als FEHLER „Bau“ (F-1651). Den Mutanten so schreiben, dass alle Namen benutzt bleiben.
- **Compositoren verschachtelt im kopflosen sway:** ohne `DISPLAY` starten (sonst X11 über Xwayland). Den Socket am
  Zeitstempel erkennen, weil liegengebliebene `wayland-N` wiederverwendet werden.
- **Root-eigene Dateien im Projekt-`tmp/`** entstehen bei jedem Container, der als root schreibt. Wegräumen nur über
  einen Container mit ausgeschriebenem Pfad, vorbeugen mit `trap 'chown …' EXIT`. Unter rootlosem Docker oder Podman
  ist root im Container der Aufrufer, dort machte das chown die Dateien zu einer Sub-UID: chown nur, wenn der
  eingehängte Ordner nicht root gehört (`[ -O /aus ] || chown …`, F-1670).

## Mutanten-Überlebende schließen (10.12.2026, Karte #540, F-1649)

- **Ein Muster, das genau einmal passt, kann trotzdem die falsche Zeile treffen.** SU26 suchte `\tif !strings.EqualFold(…)`;
  seit F-1604 steht derselbe Ausdruck vorn im neuen Zweig des Dokumentenportals (nur eine Diagnosezeile), der gemeinte
  steht hinter `} else`. Der Trockenlauf zählt nur Treffer. Bei einem Überlebenden zuerst die mutierte Zeile in der Kopie
  ansehen (`-behalten`), dann den Test suchen; Muster mit dem unterscheidenden Kontext schreiben (`} else if …`).
- **Testpaket des Mutanten prüfen, bevor ein Test geschrieben wird.** AF24 mutierte `internal/document`, getestet wurde
  `./internal/annotate`; der tötende Test lag längst in `document`.
- **Verlorene Testwirkung sitzt oft in einer späteren Schutzregel, die denselben Zustand nebenbei zurücksetzt.** MU17:
  Das Loslassen weit vom letzten Druck setzt `hatDruck` zurück und verdeckte den Druck selbst; KU235-3: Beim Verkleinern
  schloss der Zweig „Feld außer Sicht“ die Liste, bevor der geprüfte Zweig an die Reihe kam. Prüfen, bevor der
  verdeckende Schritt läuft, oder den Fall danach noch einmal herstellen.
- **Zeichnen vor dem Neuaufbau:** Die Leinwand zeichnet im Bild vor der rechten Leiste (`frame`: `leinwand` vor
  `zeichneSeitenleiste`); was die Leiste erst beim Zeichnen neu bestimmt, sieht die Leinwand ein Bild zu spät. Darum
  merkt das Zeigerereignis der Ebenenliste die Zeile selbst (EB12).
- **Neue Testdateien nach dem Gegenstand benennen, nie nach der F-Nummer** (`ebenen_doppelklick_rand_test.go`, nicht
  `ebenen_f1649_test.go`), und vor dem Push `go test ./...` ganz fahren: `TestRepoRegelnSPDXUndTestnamen` in
  `cmd/schnapp` fängt den Namen erst dort (dritter Fall, CI in c8506832 rot).
- **Äquivalent heißt: kein beobachtbarer Unterschied, mit Weg.** Der Grund nennt die zweite Sicherung und den Test, der
  sie hält. Bleibt ein Wettlauffenster (WE3), steht im Grund, was darin höchstens geschieht. **Vor „äquivalent“ nach
  dem Ein-Bild-Fenster fragen:** F189-19 galt als äquivalent („die modale Übersicht fängt jeden Druck“), aber Tasten
  werden vor der Leiste ausgewertet, und das Zeigerziel der Übersicht steht erst im nächsten Bild — F1 und ein Druck im
  selben Bild trafen den Regler (Kritik 10.12. K-7, jetzt TestFarbflaecheMitF1ImSelbenBild).


## Kopie des Portals, wlroots-Quelle (10.12.2026, Karten #549, #461)

- **Eine fremde Datei löscht Schnapp nur nach einem Identitätsvergleich.** Pfad allein reicht nicht: Gerät, Inode,
  Größe und Änderungszeit aus dem Deskriptor, aus dem gelesen wurde, kurz vor dem Löschen per `Lstat` wieder
  vergleichen, und nie unter der eigenen Ablage (auch nicht über einen verlinkten Ordner). Im Zweifel liegen lassen
  und den Pfad nennen.
- **Je Mutant genau eine Bedingung im Test allein ändern.** Der Test „veränderte Datei“ hängte ein Byte an und änderte
  damit auch die Änderungszeit: Der Mutant „ohne Größenvergleich“ überlebte. Erst `Chtimes` zurück auf die alte Zeit
  lässt nur die Größe abweichen. Ebenso „ersetzte Datei“: gleiche Bytes, gleiche Zeit, nur ein neuer Inode.
- **Ein Knopf an einer Benachrichtigung braucht einen Prozess, der wartet.** Mit `--no-editor` endet Schnapp sofort;
  der abgelöste Helfer (wie der Halter der Zwischenablage) abonniert zuerst und zeigt dann, sonst geht ein schneller
  Klick verloren. Prüfbar ohne Desktop: Kindprozess über `TestMain` und eine Attrappe des Dienstes auf eigenem
  dbus-daemon, die `ActionInvoked` sendet.
- **Einen empfangenen Deskriptor nie in ein liegengelassenes `os.File` wickeln.** Dessen Finalizer schließt die Nummer
  irgendwann, wenn sie längst einem anderen Socket gehört: Der Compositor-Nachbau hing dadurch nur gelegentlich (im
  Mutanten-Grundlauf nach 600 s, sonst nie), Spur „bad file descriptor“. `syscall.Pwrite` oder ein `os.File` mit
  ausdrücklichem `Close`. Ein neuer Socket-Test läuft vor dem Commit mit `-count=100`.
- **sway trennt in `exec` an `;`** und wendet ein vor dem Einblenden angefordertes Vollbild erst nach dem ersten Puffer
  an (erste Konfiguration 0×0): Gio brauchte dafür zwei Korrekturen (ADR-0080 Nachtrag 1).
- **Ein Knopf, auf den niemand mehr hört, ist schlimmer als kein Knopf** (Kritik K-1): Wer eine Benachrichtigung ohne
  Ablaufzeit zeigt, nimmt sie zurück, wenn er selbst endet, und wartet als Aufrufer länger, als der Helfer für
  Abonnement und Anzeige braucht. Der ADR versprach „endet beim Schließen“, abonniert war nur `ActionInvoked`: ADR-Sätze
  über Verhalten gegen den Code lesen, nicht gegen die Absicht.
- **Je Aufnahme eine stehende Frage vervielfacht sich** (K-4): Ein Agent nimmt in Schleife auf. Eine offene Frage
  wird vor der nächsten Aufnahme zurückgenommen (sonst steht sie im Bild) und danach für alles Offene neu gestellt.
- **Gebrochene Skala rundet:** logische Größe mal Skala trifft die Pufferpixel nicht immer (135 × 1,5). Gleiche Skala
  1:1 zeichnen, nur kleinere hochrechnen (K-2). Testmonitore mit gebrochener Skala gehören in jeden Lage-Test.
- **`strings.Replace` auf einen Kommentaranfang trifft den ersten Treffer**, nicht den gemeinten: „// LoescheKopie
  löscht“ stand schon im Kommentar von `Kopie`, ein Bereichsersatz löschte alles dazwischen. Anker eindeutig machen
  (`s.count(a) == 1` prüfen) und nach jedem Skript-Umbau `git diff --stat` ansehen.
- **ADR-Gegenrichtung gilt auch für Nachbar-ADRs:** #461 änderte Verhalten, das ADR-0078 festschrieb (gebaut, Erkennung);
  nur ADR-0080 war nachgezogen (QA Q-1).
- **Eine Lage, aus der ein Monitor herausfällt, ist keine Lage.** Doppelt benannte Monitore fielen still weg, die Hülle
  wurde zu klein und der Zuschnitt traf die falsche Stelle; `wloutputs.Lagen` meldet das jetzt (F-1669).

## Aufnahmeschicht, NixOS-Probe, Abschluss Sprint 18 (09./10.12.2026, Karten #462, #531, #543)

- **Unbekannt ist nicht nein.** Eine Prüfung, die nicht antwortet (Registry unlesbar, Frist abgelaufen), darf nichts
  sperren, was vorher lief. Drei Zustände (ja, nein, unbekannt) statt zwei, sonst kommt eine falsche Begründung an den
  grauen Eintrag (F-1655).
- **`/dev/null` ist ein Zeichengerät, kein Terminal.** Ob jemand stderr liest, sagt nur `TCGETS`; der Editor startet
  Kindprozesse mit stderr auf `/dev/null` (F-1652).
- **Unter einer Standard-ACL gilt die umask nicht.** `t.TempDir` legt Unterordner mit 0777 an, neue Dateien bekommen
  die Rechte der ACL. Tests vergleichen Rechte deshalb mit einer gewöhnlich angelegten Datei im selben Umfeld und
  setzen private Ordner ausdrücklich auf 0700. Nachstellen: `setfacl -d -m u::rwx,g::rwx,o::---` auf einem eigenen
  Ordner unter `tmp/`, `TMPDIR` dorthin.
- **Ein Optionsmenü bietet nur an, was die Fassung kann.** Eine Einstellung, die jede Aufnahme stilllegt, ist schlimmer
  als eine fehlende (F-1653).
- **Mutanten-Muster nach jedem Umbau trocken prüfen, vor dem Push.** Die Regel stand schon hier und wurde trotzdem
  vergessen: Eine geänderte Menüzeile ließ den CI-Schritt `scripts/mutanten` scheitern (NA25).
- **Zwischen Freigabe-Commit und `freigabe = false` keine weiteren Commits.** Ein Commit dazwischen (hier die Lehren)
  baut unter Nix als Tag-Version. Lehren und Doku vor den Freigabe-Commit oder in den Commit nach dem Tag.
- **Die `!`-Zeile für den Tag immer mit `-a`** (v0.12.0 wurde leichtgewichtig, F-1666); die Regel stand im Memory und
  wurde trotzdem nicht befolgt, jetzt auch in docs/qa/sprint-abschluss.md.
- **Fremde Betreuer haben eigene Regeln.** Gio bat ausdrücklich, Werkzeuge nicht zu erwähnen; vor jeder Antwort in
  einem fremden Repo die Kommentare des Betreuers lesen, nicht nur die eigene Offenlegungsregel (F-375).

## Probe der Scroll-Aufnahme, Testnachbau, Regeln aus Varianten (07.12.2026 abends, Karten #521, #504, #522)

- **Eine Probe, die auf eine Ausgabe wartet, wartet auf ein Muster, das in jeder Sprache gleich ist.** Der Hinweis
  „selbst rollen“ kam im virtuellen KWin übersetzt; das englische Muster wartete 20 s, Schnapp legte nach 10 s ohne
  Rollen richtig nichts ab — der Befund sah wie ein Fehler des Programms aus (`RemoteDesktop` steht in beiden
  Sprachen). Zuvor rollte die Fernbedienung, bevor Schnapp sein erstes Bild hatte: Ergebnis 270 Zeilen zu tief. Bei
  einer abweichenden Probe zuerst das Ergebnisbild gegen die Vorlage legen, dann den Code verdächtigen.
- **Ein Testnachbau schließt erst, wenn seine Lese-Goroutine fertig ist.** `wlwire.Verbindung.Close` liest die Liste
  der Deskriptoren, die `NimmFD` in der Goroutine schreibt; die CI meldete den Wettlauf nur unter `-race` und nur
  manchmal (drei rote Läufe am 07.12.). Lesefrist sofort setzen, auf das Ende warten, dann schließen.
- **Eine neue Regel aus Varianten, nicht aus der ersten Idee.** Für F-1626 waren vier Fassungen netto schlechter
  (absolute Fehlzeilen, Fehlzeilen außerhalb des Zeigerbands, Fehlquote mit Spielraum, nur Quote), die einfachste
  („gegen einen fehlerfreien gewinnt über die Bänder nur ein fehlerfreier“) schien die beste, bis der Gegen-Generator
  des Verify #522 bei Listen mit hervorgehobenem Eintrag 24 Rückschritte zeigte; geblieben ist der Schutz nur gegen
  Leerraum mit Fehlzeilen (ADR-0073 Nachtrag 7). Die Mutanten der Gruppe
  haben dabei geholfen: Ein überlebender Mutant zeigte eine überflüssige Bedingung (`f1 <= f2` neben `f2 > 0`), ein
  anderer, dass der Spielraum schadete (ohne ihn +4). Feste Testfälle liefert der Generator im Testpaket selbst
  (Zufallsquelle je Fall), gesucht mit einem Programm, das Arbeitsfassung und Mutant auf denselben Fällen vergleicht.

## Pakete einreichen und Toleranz beim Zusammensetzen (07.12.2026, Karten #512, #499, #513, #507)

- **Die Regeln einer Plattform im Wortlaut lesen, nicht aus der Websuche.** Die Websuche vom Vormittag hatte AUR
  (0BSD und REUSE für Paketquellen), nixpkgs (`Assisted-by:` Pflicht, `Co-authored-by` reicht nicht) und COPR (Netz
  nur in „make srpm“) jeweils nur halb. wiki.archlinux.org weist Abrufe ab — das Paket `arch-wiki-docs` enthält das
  Wiki; Tarnung des Abrufs (anderer User-Agent) ist keine Lösung.
- **Eine Spec, ein package.nix oder ein PKGBUILD ist erst geprüft, wenn es dort gebaut hat, wo es hingeht:** nixpkgs
  master in `pkgs/by-name` (nicht nur das Flake), SRPM wie COPR samt Bau ohne Netz, rpmlint (lehnte das statische
  `schnapp-ocr` ab). Fedora 44 hat Go 1.26 — eine Mindestversion in `go.mod` schneidet ganze Releases ab.
- **Mehrdeutigkeit ist kein Algorithmusfehler.** Ein Testfall, dessen Überlappung ganz leer ist oder dessen Muster sich
  alle 768 Zeilen wiederholt, hat keine eindeutige Antwort; erst prüfen, ob die Erwartung des Tests überhaupt bestimmt
  ist, dann den Code ändern. Für solche Fälle gibt es die Vermutung (Rollweite).
- **„Längste Übereinstimmung“ ist bei Leerraum das falsche Maß.** Leerraum trifft bei vielen Versätzen lange auf
  Leerraum, aber mit Brüchen; der richtige Versatz hat die wenigsten Fehlzeilen. Gefunden hat es ein Mutant (ST24),
  nicht die Gegenproben der Kritik.
- **Ein überlebender Mutant kann reine Buchführung zeigen.** Das Schrumpfen des Kopfs verschob Zeilen nur zwischen
  Kopf und Körper desselben ersten Bilds — dasselbe Bild. Code entfernt statt einen Test zu erfinden.
- **Sitzungs-QA 07.12. (Kritik A/B, Fable):** Die Vermutung darf nur zwischen gleich guten Versätzen entscheiden —
  am Seitenende rollt der letzte Schritt weniger als vermutet (K-B4). „Fehlzeilen“ heißt abweichende Zeilen, nicht
  „alles außerhalb der längsten Folge“ (eine gestörte Zeile kostete sonst die halbe Überlappung). Jedes Skript, das in
  einem fremden Repo Commits vorbereitet (AUR, nixpkgs-Fork), stellt dort die noreply-Identität ein (K-A1). „make srpm“
  läuft auf der Fedora-Fassung des Builders, nicht des Ziels (K-A2). Den Trockenlauf aller Mutantengruppen vor dem Push
  wieder vergessen (CI rot nach b88f4728) — er gehört in jeden Commit, der fremden Code verschiebt.
- **Eine Invariante statt Fallunterscheidungen:** „Der Körper endet bei Zeile hoehe−fuss des letzten Bilds“ erledigt
  wachsende, schrumpfende und neu erscheinende Fußzeilen mit drei kurzen Schritten.

## Objektrand: eine Fläche, drei Zeichner (03.12.2026, Karten #429/#430, ADR-0021 Nachtrag 31)

- **Eine Minkowski-Summe nicht Teil für Teil bauen, wenn die Teile Nachbarn sind.** Jedes Teil eines Strichs samt
  Ring um b gewachsen ergibt geometrisch die richtige Fläche, aber die Außenkanten benachbarter Teile liegen fast
  übereinander; der Rasterizer addiert ihre Kantenglättung — gezackte Kante, im rsvg-Vergleich 677 Farbwerte bis
  156 Stufen daneben. Ein Linienstrich mit hw + b für den Schaft (genau dieselbe Fläche) hat eine Kante.
- **Ein Vergleich gegen einen zweiten Zeichner findet, was ein Pixeltest nicht findet.** Die gezackte Kante bestand
  alle eigenen Pixelproben; erst Editor gegen Renderer (headless) und SVG gegen Renderer (rsvg) zeigten sie, ebenso
  die um ein Pixel versetzte Kante des Schilds im Editor (`clip.Rect` auf ganzen Pixeln).
- **Der Nullwert einer Farbe ist Schwarz durchsichtig.** Ein Kästchen, das „nur die Deckkraft hochsetzt“, macht aus
  einem nie gesetzten Rand einen schwarzen; wer einschaltet, nimmt die gemerkte Farbe des Werkzeugs.
- **Tests in einem anderen Paket fängt der Mutantenlauf nicht.** Der rsvg-Vergleich liegt in fileformat; Mutanten in
  render sehen ihn nicht — Renderer-Eigenschaften brauchen Tests im eigenen Paket (RA2, RA4, RA10, RA11 überlebten).
- **Ein Lauf auf einer Kopie gilt für den Stand der Kopie.** Der Mutantenlauf startete vor drei neuen Tests; seine
  Überlebenden einzeln mit `-nur` nachfahren, nicht die ganze Gruppe.
- **Ein Tausch zwischen Feldern muss die Deckkraft beider Felder mitdenken.** ⇄ zwischen Strich und ausgeschaltetem
  Rand machte den Strich durchsichtig — und die Zeile „Füllung“ hat kein Kästchen zum Wiedereinschalten (F-1341). Wer
  einen Tausch anbietet, bietet ihn nur an, wo beide Seiten sichtbar sind.
- **Stufenknöpfe nie in einen Sonderwert laufen lassen.** „0 = automatisch“ ist für den Kästchen-Schalter da; „−“ bei
  1 px landete dort und machte den Rand breiter (F-1342). Stufen klemmen an die kleinste echte Stufe.
- **Ein Sonderweg für Teile über Nähten ist Leistung, nicht Schönheit.** Ohne Bereichssuche kopierte jeder Bereich
  alle Teile eines gemusterten Rands; erst ein Messlauf über 50 und 300 Nähten zeigte es (F-1343). Neue Zerlegungen
  von Strichen gehen über `strichJeStueckMit`, sonst nennt der Kommentar die Grenze.
- **Eine neue Zeile im Kopf verschiebt Tests, die nichts mit ihr zu tun haben:** Tab-Reihenfolge, Fokus beim
  Verschwinden einer Zeile, Rollen ins Bild. Vorrichtungen mit einem Text haben jetzt vier Zeilen; ein Test, der drei
  braucht, nimmt den Kasten.

## Farbkopf, Farbzeilen, Bildeffekte im Kopf (03.12.2026, Karte #428, ADR-0031 Nachtrag 17, Kritik F-1310 bis F-1318)

- **Ein neuer Start-Zustand wird von Test-Fixtures verdeckt.** `neuerMenueLauf` klappt den Farbwähler auf, damit die
  vielen Wähler-Tests gelten; deshalb prüft mindestens ein Test den Start ausdrücklich zugeklappt
  (`TestFarbkopfStartZuUndAufklappen`), und Tests, die den Zustand brauchen, setzen ihn selbst. Wer einen Startwert
  ändert, sucht die Fixture zuerst.
- **„Sichtbar“ und „wirkt“ getrennt, aber an einer Stelle entschieden.** Der Wähler hing an `fk.auf`; bei den
  Bildeffekten wird er nur mit gewähltem Farbziel gezeichnet. Zeichnen, Platzrechnung und Esc fragten verschieden —
  ein unsichtbarer Wähler klappte die Ebenen ein und schluckte ein Esc (F-1310). Eine Funktion (`waehlerSteht`) für
  alle Fragesteller.
- **„Teils“ über alle Träger rechnen, nicht über die zweite Farbe.** Zwei deckende verschiedene Füllungen neben einer
  ausgeschalteten ergeben keine durchsichtige zweite Farbe; die Schattenfarbe vergleicht nur Objekte mit Schatten
  (F-1311). Gemischt-Zustände gehören in canvas, wo die Träger bekannt sind.
- **Was eine Platzrechnung nicht kennt, rollt.** Die Schatten-Einzelheiten standen nach dem Umbau unter dem Kopf, die
  Schwelle der Ebenen kannte nur Kopf und Wähler (F-1312). Jede Höhenkonstante per Test an die gezeichnete Höhe binden
  (`TestFarbkopfZustandSchattenEinzelHoehe`, Vorbild `TestFarbwaehlerHoehe`). Daten, die erst beim Zeichnen gesetzt
  werden (`fk.zeilen`), stehen der Rechnung davor nicht zur Verfügung: sie fragt canvas direkt.
- **Kein Rollen auf einen Klick in einer rollenden Leiste.** Ein Rollen ins Bild nach dem Klick auf eine Zeile
  verschob die geklickte Zeile unter dem Zeiger, und die Tests mit Inhaltskoordinaten trafen danach Falsches.
- **Ein verschwundener Knopf hinterlässt keinen Fokus und kein Ereignis.** Gio setzt den Fokus still auf nil; die
  Wache merkt den Knopf mit Fokus vom letzten Bild und seine Lage (`hatteFokus`, `knopfGezeigt`, F-1313, wie F-574).
- **Neue Knöpfe ändern die Tab-Reihenfolge aller folgenden.** Gio fährt in der Reihenfolge der Anmeldung; ⇄ wurde
  deshalb nach den Zeilen angemeldet, „▸“ nach ⇄. Tab-Tests nennen die Ziele, nicht die Schrittzahl.
- **Leertaste an Knöpfen im Test drücken und loslassen.** Gio löst sie beim Loslassen aus; `menueLauf.taste` sendet nur
  das Drücken (Kritik K12).
- **Mutanten-Namen je Gruppe eindeutig halten.** `-trocken` meldet Dubletten nicht; prüfen mit
  `jq -r '.[].name|split(" ")[0]' scripts/mutanten/<gruppe>.json | sort | uniq -d`. Ein doppelter Mutant (BE162 neben
  KF14) wird gestrichen, nicht umbenannt.
- **Beim Ablösen den alten Text ersetzen oder mit „vorher:“ kennzeichnen, nicht den neuen davorhängen.** Vor dem Commit
  nach den alten Wörtern suchen (Reiter, „Keine“, Abschnitt „Shadow“) — QA fand drei Absätze in CLAUDE.md, die sich
  sonst selbst widersprachen (F-1318).
- **Halbe Arbeit vor einem Chatwechsel auf einen eigenen Zweig.** Teil d lag mit nicht bauenden Tests vor; `wip-428-d`
  hält ihn, main bleibt grün. Der Zweig muss nach Änderungen auf main neu aufgesetzt werden (rebase).

## Textfeld und ein Werkzeug für Text und Sprechblase (02.12.2026, Karte #320, ADR-0021 Nachtrag 30)

- **Ein Absatz „gespeichert, aber nicht angewendet“ ist ein Versprechen an ältere Leser.** `s:umbruch` stand seit
  Nachtrag 10 im Format; ihn anzuwenden heißt: neue FormatVersion, und ältere Dateien lesen den Wert als 0 — sonst
  sähe eine Datei je nach Programmstand verschieden aus.
- **Zeilen, die irgendwo am Inhalt geteilt werden, über eine Funktion holen.** Alle Wege (Renderer, Editor, SVG,
  Schild, Striche) liefen schon über `Zeilen()`/`textZeilen`; der Umbruch war deshalb eine Ersetzung von `t.Inhalt`
  durch `t.gesetzt(s)` an vier Stellen. Vor so einer Änderung `git grep '\.Inhalt'` über alle Pakete.
- **Tests, die drücken und tippen, ohne loszulassen, binden das Anlegen an den Druck.** Das Textfeld entsteht deshalb
  weiter beim Druck und wird beim Ziehen zum Feld (`textZieht`) — ein Umbau auf „anlegen beim Loslassen“ hätte Dutzende
  Tests umgeworfen und ein verlorenes Loslassen (Zeiger-Cancel) offen gelassen. Der Merker braucht ein Zurücksetzen bei
  jedem Druck und beim Abbrechen.
- **Zufallstests für Umbruch prüfen die Eigenschaft, nicht die Vermutung.** Drei Fehlschläge waren Testfehler:
  zerteilte lange Wörter, doppelte Leerzeichen, ein Satzteil zweimal im Inhalt. „Gierig“ ist nur mit einfachen
  Leerzeichen und ganzen Wörtern eindeutig prüfbar.
- **Mutanten auf Hilfslinien brauchen eine Lage, an der die Linie wirklich entstünde.** `linienAmGriff` filtert schon
  nach der Lage des Griffs; der erste Test zog nur in die Nähe einer Kante und ließ den Mutanten überleben.
- **Absolute Pfade in Kommentaren von Drehbüchern sind ein Leck.** Der Hinweis „vorher colors.ini entfernen“ stand mit
  `/home/<name>/…` im Kopf und fiel erst beim Prüfmuster vor dem Push auf; im Repo immer relativ zum Projekt.
- **Neue Griffe verdrängen alte Gesten.** Seitengriffe mit 6 px Toleranz deckten das ganze Schild kurzer Texte und
  stahlen Verschieben und Klick-zum-Bearbeiten (F-1297). Wer einem Objekt Griffe gibt, das vorher keine hatte, prüft
  den kleinsten Fall (ein Zeichen, kleiner Grad, herausgezoomt) und lässt im Inneren dem Objekt den Vorrang.
- **Ein Kästchen für mehrere gewählte setzt nur das, was es schaltet.** `SetzeFarbe` über die Hauptauswahl gab allen
  den Farbton des Trägers (F-1303) — derselbe Fehler war mit F-948 schon einmal behoben. Neue Setter für mehrere über
  `setzeMehrere` je Objekt, nie über einen Wert der Hauptauswahl.
- **Umlenken über `SetzeFeld` hat Nebenwirkungen:** es löscht `hsvGemerkt` und das Farbziel der Bildeffekte (F-1304).
  Wer das aktive Feld nur kurz wechselt, sichert den ganzen Zustand des Wählers, nicht nur das Feld.
- **Mutanten bauen nicht, wenn sie eine Variable verwaisen lassen** — dreimal in einer Sitzung (TF9, TF17, TF29, TF31):
  `neu` benutzt jede Variable weiter (`_ = x`, `x+0*y`). Vor dem Lauf immer `-trocken`; erst der echte Lauf zeigt
  „declared and not used“.
- **`-trocken` über alle Gruppen, nicht nur die eigene.** Teil c von #320 verschob Code, auf den fremde Mutanten
  (UB39, U9) zeigten; die CI war ab 13eef72a fünf Pushes lang rot (Schritt `scripts/mutanten`), weil nach dem Push nur
  „in_progress“ zu sehen war. Vor jedem Push `cd scripts/mutanten && go run . -wurzel ../.. -trocken`, und den Ausgang
  der CI beim nächsten Halt nachsehen.
- **Eine Sperre im Produkt kann Tests leer laufen lassen.** Nach „letztes Sichtbares gesperrt“ (F-1306) schaltete G5
  nichts mehr aus und blieb grün; erst der überlebende Mutant FZ2 zeigte es. Nach jeder neuen Sperre die Tests des
  Gebiets mit Mutanten nachfahren.
- **Ein Werkzeug ohne Knopf braucht trotzdem einen Weg per Maus:** `TestJedeTasteAuchPerMaus` zählt Knöpfe; die
  Sprechblase (K) behält ihren Eintrag im Menü „Werkzeuge“ und damit auch ihre Zeile in der Übersicht F1.

## Farbpaar und Paletten (02.12.2026, Karte #317, ADR-0021 Nachtrag 29)

- **Gio vergibt die Tab-Reihenfolge nach der ersten Anmeldung eines Ziels, den Zeiger nach der letzten.** Wer zwei
  Knöpfe überlappend zeichnet (Ring vorn über Quadrat hinten), meldet den hinteren zuerst an, damit der vordere im
  Überlapp den Klick bekommt — und meldet den vorderen vorab mit einer leeren Fläche an
  (`clip.Rect(image.Rectangle{})` + `event.Op`), sonst kippt Tab. Grundlage: `keyQueue.inputOp` merkt nur die erste
  Stelle (`third_party/gio/io/input/key.go`).
- **Tab im Testlauf ist `Router.MoveFocus`, kein `key.Event`.** Den Tastendruck setzt erst das Fenster in eine
  Fokusfahrt um; im `menueLauf` bleibt der Fokus sonst stehen und der Test misst nichts.
- **Reihenfolge im Bild: `feldTasten` → `tasten` (Entf) → `menueAuswerten` → `seiteAuswerten`.** Ein Schutz „Länge
  zu Beginn der Auswertung gleich“ hilft nicht gegen Entf im selben Bild, weil Entf schon vorher lief. Klicks auf
  Felder einer Reihe gelten deshalb dem Wert, der beim letzten Zeichnen dort stand (`ff.gezeigt`, F-836).
- **Das Probe-Heim merkt Oberflächenzustand über Läufe hinweg.** `tmp/probe/home/.config/schnapp/colors.ini` hielt
  „Erweitert“ offen; der nächste Drehbuch-Lauf klickte dadurch den Kopf statt eines Farbfelds, und die Diagnose kostete
  einen Lauf auf dem alten Stand. Vor Drehbüchern mit festen Leistenkoordinaten die Datei mit vollem Pfad entfernen.
- **Neue Klapplisten brauchen Platz in den festen Feldern des Menüs** (`menue.eintraege`, `menue.rahmen`): Die
  Palettenauswahl hat bis 38 Einträge; beide Felder stehen seitdem auf 40.
- **Ein Teil einer Karte allein committen: die Dateien des nächsten Teils nach `tmp/<sprint>/<karte>/` parken.**
  Der Mutantenlauf kopiert den Baum beim Start; danach darf im Baum weitergearbeitet werden.
- **Höhere Leiste verschiebt fremde Drehbücher und Tests.** Zeile „Palette“ und Kopf „Erweitert“ machten die Farbe
  62 dp höher: Tests mit Klicks in die Farbfelder brauchen 900 px, bei 1000 px klappen die Ebenen öfter ein, sechs
  Drehbücher waren nachzufahren. Vor dem Einbau einer Zeile nach Klicks unterhalb suchen:
  `awk '$1=="klick" && $2>1290 && $3>600' scripts/drehbuecher/*.txt`.
- **`leertastenZiele` meldet die Leertaste nur an; auslösen muss sie ein eigener Zweig in `tasten`** (F-1293).
  Strichart und Pfeil-Stil standen in der Liste, fehlten im Zweig: Die Leertaste tat dort nichts, und Gio bekam sie
  auch nicht mehr. Wer ein Feld in die Liste nimmt, nimmt es in den Zweig auf und testet die Leertaste.
- **Eine Regel für Eingabefelder gilt für jedes neue Feld mit** (F-1286): „Klick auf ein Farbziel verwirft“ stammte
  vom Hex-Feld und verwarf plötzlich einen getippten Namen. Beim Einhängen eines Felds in `eingaben()` jede Sonderregel
  in `feldTasten` gegen seinen Zweck prüfen.
- **Ein Push im Hintergrund kann am zweiten Ziel minutenlang hängen** und erscheint dann als `git`/`ssh` unter dem
  eigenen `claude`-Prozess, auch wenn dieser älter wirkt als die Sitzung. Vor einer Aussage „läuft nicht von mir“ die
  eigenen Hintergrundaufträge abwarten bzw. ihre Benachrichtigung abwarten.

## Freihand-Grenzen und Countdown (28.11.2026 abends, Karten #403 bis #405, #396, Kritik F-1052 bis F-1056)

- **Eine Testattrappe muss die Lebensdauer des Echten nachbilden (F-1052).** Der Countdown übergab dem Abonnement
  einen Kontext mit 800 ms Frist und beendete ihn sofort; das echte Abo hängt seine Lebensdauer an diesen Kontext,
  „Cancel“ kam nie an. Alle Tests liefen mit einer Attrappe, die den Kontext ignorierte. Abhilfe: Frist für den Aufbau
  und Lebensdauer getrennt übergeben, die Attrappe prüft den lebenden Kontext, und ein Test fährt den echten Weg auf
  einem eigenen, leeren Bus (`dbus-daemon --session --nofork --print-address=1`, nie der Bus der Sitzung).
- **Hundertstel plus Hundertstel ist im Gleitkomma kein Hundertstel (F-1053).** Wer eine Invariante „liegt auf
  1/100 px“ verspricht, rundet nach jeder Rechnung, nicht nur beim Anlegen; sonst ist das Objekt nach Speichern und
  Lesen nicht mehr `Gleich`.
- **Eine Grenze gilt erst, wenn jeder Weg sie prüft, der die Größe ändern kann (F-1055)** — Hinzufügen reicht nicht,
  Ersetzen und Züge gehören dazu. Erst dann darf eine Prüfung weiter hinten (Schreiber) entfallen.
- **Eine Absenderregel beim Bus schützt nur vor gestreuten Signalen (F-1058).** Ein an die eigene Verbindung gerichtetes
  Signal stellt der Bus ohne Regel zu; wer nur einem Dienst glauben will, vergleicht `sig.Sender` selbst mit
  `GetNameOwner`. `dbus.SessionBus()` merkt die Verbindung je Prozess: Tests auf eigenem Bus gehören in einen Test.
- **CI-Logs von GitHub Actions brauchen eine Anmeldung (F-1064).** Ohne `gh`-Anmeldung liefert die API nur Job,
  Schritt und eine leere Annotation („exit code 1“). Tests, die ein fremdes Programm starten (hier `dbus-daemon`),
  geben deshalb dessen Fehlerausgabe in ihrer eigenen Meldung aus und verlassen sich nicht auf Dateien aus
  Nachbarpaketen (eigene Minimal-Konfiguration statt `--session`).
- **`grep … | head -1 || sed …` ergänzt nie etwas:** Der Status der Pipe ist der von `head` (immer 0). Für „fehlt,
  dann ergänzen“ `grep -q … || …` ohne Pipe.

## Textmarker und Freihand (28.11.2026, Karten #329, #333, F-1029 bis F-1044)

- **Mutanten-Muster nach jeder Änderung trocken prüfen, auch nach einer kleinen Nacharbeit (F-1044).** Die Nacharbeit
  zu F-1029 änderte eine Zeile, auf die ein fremder Mutant (SH25) zeigte; ohne `cd scripts/mutanten && GOFLAGS= go run
  . -wurzel ../.. -trocken` vor dem Commit blieb die CI zwei Commits lang rot. Jede neue Fallunterscheidung (ein
  weiteres `case` in einer Liste, eine zweite gleiche Zeile) bricht Muster anderer Gruppen.
- **Eine Ebene neu bauen löscht ihre übrigen Felder (F-1029).** `MitEbene(o, Ebene{Schatten: sch})` verlor die Mischung;
  immer `o.Ebenenwerte()` kopieren und ein Feld setzen.
- **Gio kann mischen, was sein Treiber kann.** Deckkraft-Ebenen laufen über eine eigene Textur; dort ergibt
  `BlendDesc{DstColor, OneMinusSrcAlpha}` Multiplizieren ohne neuen Shader (`knowledge/topics/gio-wayland.md`). In einer
  anderen Ebene ist der Grund durchsichtig — dort ergibt es nichts (F-1031).
- **Glätten ist kein Vereinfachen (F-1036).** Chaikin vervierfacht die Punkte; wer „Punktzahl begrenzt“ verspricht, misst
  die gespeicherten Punkte gegen die rohen und die Bytes je Punkt.
- **Listen aus Dateiwerten erst zählen, dann teilen (F-1035).** `strings.Split`/`Fields` legen das Feld vor jeder
  Prüfung an; eine kleine Datei aus Leerzeichen fordert Gigabytes.
- **Ein Merker braucht im Schlüssel jeden Aufrufer, der anders zeichnet (F-1046).** Leinwand und Ebenen-Vorschau
  reichten denselben Strich mit verschiedener Breite hinein und verdrängten sich gegenseitig in jedem Bild; der Test,
  der nur die Leinwand zeichnete, sah es nicht.
- **„Gleichwertig“ an einem Mutanten erst nach dem Gegenversuch (F-1047).** FH10 war als doppelter Schutz markiert, war
  aber genau die Regression des [S]-Fix; der Test hätte ihn getötet, die Probe fuhr ihn nie.
- **Runden beim Ändern nur am Versatz, nicht an den Daten (F-1048).** Punktweises Runden machte sehr kurze Striche
  ungültig und Verschieben um 0 zu einer Änderung.
- **Tests nur bei Zoom 1 decken keine Umrechnung (F-1043).** Wer in Fensterpixeln misst und im Original speichert,
  braucht einen Testfall mit anderem Zoom.

## Öffentliches Repo

- **Vor dem ersten öffentlichen Push die ganze Geschichte prüfen**, nicht nur den Arbeitsbaum: Autor-Mailadresse
  (`git log --format=%ae`), Namen, Pfade, Hausnetz (F-1). Ein privates Zweit-Repo mit Schreibsperre gegen Force-Push
  macht spätere Korrekturen unmöglich — dort erst pushen, wenn die Geschichte veröffentlichungsreif ist.
- **Interne Angaben gehören in `CLAUDE.local.md`** (gitignoriert), nicht in versionierte Dateien. Auch Namen anderer
  eigener Projekte zählen dazu (F-6).
- **Binärdateien vor dem Push eigens prüfen** (F-16): `git diff` zeigt sie nur als „Binary files differ“, ein `grep`
  über den Diff findet darin nichts. Python-Bytecode (`.pyc`), PDFs und Bilder können Pfade und Namen tragen —
  `git diff --cached --name-only` ansehen, Binäres mit `strings` gegen die Begriffsliste prüfen; Bytecode und
  Build-Reste gehören in `.gitignore`.
- **`git filter-branch` hinterlässt `refs/original/…`** mit der alten Geschichte (F-2). Push-Varianten `--all`,
  `--mirror`, `--tags`, Force und Refspecs sind in `.claude/settings.json` gesperrt (F-3).

## Sitzung 27.11. (#361, #334 Teil 1, Kritik F-887 bis F-893)

- **Was ein asynchroner Ablauf beim Auslösen einfriert, wird beim Abholen gegen den aktuellen Stand geschnitten**
  (F-887): Der Papierkorb mehrerer merkte die übrigen markierten beim Entf und warf sie nach Speichern und Laden der
  Nachbarin weg — auch wenn der Nutzer die Markierung inzwischen mit Esc aufgehoben hatte. Jede Liste, die über einen
  Wechsel (Speichern, Laden, Goroutine) getragen wird, beim Abholen mit dem gezeigten Stand schneiden oder die Eingabe
  so lange sperren.
- **Tasten und Klicks an derselben Stelle über dieselbe Quelle führen** (F-888): Der Klick nahm `gezeigt[i]` (Stand
  des letzten Bilds), die Taste `Eintraege()[i]` (Stand nach dem Neulesen); zwischen beiden kann der Index neu gelesen
  sein.
- **Gios `widget.Clickable.Update` liefert die Umschalter** (`Click.Modifiers`), `Clicked` nicht. Wer Strg/Umschalt am
  Knopf braucht, liest `Update` in einer Schleife. Und: Der Leertasten-Zweig in `tasten` muss Umschalter ausschließen,
  sonst wirkt Strg+Leertaste wie Enter.
- **Doppelter Schutz macht einen Mutanten grün** (MK25): Die Markierung der Ansicht wurde beim Öffnen und beim Schließen
  geleert; der Mutant „Öffnen leert nicht“ überlebte. Einen der beiden Wege streichen oder den Test über den anderen Weg
  führen (hier: Schließen per Strg+Umschalt+L statt Esc, weil Esc die Markierung zuerst leert).
- **Ein Mutant mit unbenutzter Variable baut nicht** (MA21, MK4): `x + 0*luecke` bzw. `false && …` statt die Zeile zu
  streichen.
- **Bevor eine gewohnte Bedienung kippt, die Vorbilder nennen** (ADR-0039 Nachtrag 1): Ziehen im Bild wurde zum
  Auswahlrahmen; Inkscape, Krita, GIMP, Photoshop und Figma verschieben die Ansicht dann mit Leertaste+Ziehen. Andi
  entschied nach dem Vergleich in einem Satz.
- **Halbe Arbeit über einen Chat-Wechsel auf einem eigenen Zweig sichern** (`wip-334-mehrfachauswahl`), nicht halb auf
  main: Die Logik veränderte schon das Ziehen im Bild, das Zeichnen des Rahmens fehlte noch — auf main wäre das ein
  sichtbarer Rückschritt gewesen.

## Sitzung 26.11. spät (#313 Teil 2, #369, F-873 bis F-880)

- **`gofmt -l` vor jedem Commit.** Ein neues Feld in einem ausgerichteten Struct-Block (`editor`) verschiebt die
  Spalten; `go vet` und `go test` merken das nicht, die CI bricht im ersten Schritt ab (f4c6b9e, rot gemeldet an 47a0c1e). Die Prüfliste vor dem
  Commit beginnt mit `gofmt -l $(git ls-files '*.go' | grep -v '^third_party/')`.
- **Ein Rechtsklick, der Fokus setzt, und eine offene Liste vertragen sich nur, wenn Enter/Leertaste bei offener Liste
  auf deren Knöpfe beschränkt sind** (F-873). Die Leertaste bedient Gio an jedem fokussierten `widget.Clickable` selbst;
  der Editor erreicht sie nur an den Knöpfen in `leertastenZiele`. Deshalb nimmt eine per Maus geöffnete Liste anderen
  Knöpfen den Fokus (F-883). Wer einem Knopf hinter einer Liste den Fokus gibt, prüft Enter und Leertaste.
- **Mutanten auf Platzrechnungen überleben, wenn kein Test die Lage misst** (FZ13, F359-1): Ein unsichtbarer Reiter
  nahm nur Breite weg. Bei neuen Zeilen der Leiste eine Lage-Prüfung (füllt die Zeile, endet vor X) mitschreiben.
- **Gios `widget.Clickable` setzt bei einem Mausklick nie den Tastaturfokus**; wer nach einem Klick Tasten erwartet (die
  Richtungsscheibe, F-875), schickt `key.FocusCmd` selbst — aber **nie während einer Texteingabe**: Dann landen getippte
  Zeichen beim Knopf und gehen verloren (F-881). Ebenso bestätigt jeder Rechtsklick, der ein Menü öffnet, die
  Texteingabe (F-882).
- **`math.Mod` und `math.Round` behalten −0**; was in eine Datei geschrieben wird, vorher auf +0 bringen (F-874).
- **Kritiker-Gegenproben laufen zuverlässig über „sichern → anhängen → testen → zurückkopieren“**; ein Mutantenlauf
  zeigt dagegen nur, was die Mutantenliste kennt — die Kritik fand fünf Zweige ohne Mutanten.
- **Verify nach jeder Nacharbeit lohnt sich auch bei P3** (Sitzungs-QA (9)): Der Fix F-875 (Fokus per Klick) brachte
  den P2-Rückschritt F-881; ein „gleichwertig“ markierter Mutant (FZ25) war es nicht, weil der Zwischenstand während des
  Ziehens sichtbar ist. „Gleichwertig“ erst nach einem Gegenbeispiel-Versuch am Zwischenzustand setzen.

## Go-Tests

- **Konstante Ausdrücke rechnet Go exakt:** `0.1 + 0.2` ist im Test `0.3`, nicht `0.30000000000000004`; ebenso
  `-0.0` ist `0`. Für Gleitkomma-Grenzfälle den Wert direkt als Literal oder per `math.Copysign` angeben.
- **Ein Rauchtest beweist wenig:** Für Raster-Ergebnisse Sollwerte (Pixelzahl, Kanalsummen) festhalten und mit einem
  verfälschten Sollwert gegenprüfen, dass der Test rot wird (F-12).

- **Fehlerfälle bis auf den geprüften Punkt gültig machen** (Sprint 3, datei): Ein Testfall „zu tief“ oder „Entität“
  scheiterte schon an einer fehlenden Pflichtangabe — die Gegenprobe (Grenze entfernt) blieb grün. Je Fehlerfall ein
  gültiges Gegenstück daneben, das nur den einen Punkt nicht hat.
- **Verpixeln einer einfarbigen Fläche behält die Farbe** — für Schwärzen-Tests ein Muster mit Struktur (Schachbrett)
  nehmen, sonst meldet der Test ein Leck, das keins ist.

- **Fehlschläge im eigenen Code nachbauen** (Sprint 3, bibliothek): Systemaufrufe als Paketvariable halten
  (`var umbenenne = os.Rename`) und im Test durch eine Attrappe ersetzen, die gezielt scheitert (z. B. EXDEV). So
  lassen sich „atomar ohne Restdatei“ und „Rückweg ohne Löschen“ prüfen, ohne Prozesse zu beobachten.
- **Einem Index als Cache nie trauen:** Vor jedem Eingriff in eine Datei die maßgeblichen Angaben aus der Datei selbst
  lesen; ein Test mit absichtlich veraltetem Index belegt das.
- **`O_WRONLY|O_APPEND` erlaubt kein `ReadAt`** — wer vor dem Anhängen das letzte Byte prüft, braucht `O_RDWR`.

- **Kritiker nach Autor aufteilen** (Sitzungs-QA Sprint 3): Je Teil ein Kritiker aus einer anderen Modellfamilie als
  der Autor, parallel und mit getrennten Dateien. Gefunden wurden so zwei echte Lecks, die alle eigenen Tests bestanden
  hatten: der SVG-Export trug das ganze Original samt weggeschnittenen Bereichen (F-60), und ein Vorschaubild überlebte
  seine Aufnahme (F-51).
- **Weggeschnitten ist beim Weitergeben auch ein [S]-Fall**, nicht nur geschwärzt: Jeder Export-Weg braucht einen Test,
  dass Pixel außerhalb der Ansicht fehlen.
- **Ein [S]-Test, der den Bereich zusätzlich wegstaucht, prüft die sichtbaren Wege nicht** — sie sind dann trivial
  sauber. Die Gegenprobe (Schwärzen wirkungslos) muss in jedem geprüften Weg rot werden.

- **Eine Gegenprobe, die nicht baut, ist kein roter Test** (Sitzungs-QA Sprint 3): Wer nur `--- FAIL` zählt,
  übersieht Baufehler (ungenutzte Variable nach dem Rückbau) und hält einen ungeprüften Fix für belegt — oder umgekehrt.
  Die Ausgabe lesen; die Mutation so wählen, dass sie baut (z. B. `return true` statt Zeile löschen).
- **Ein Filter auf geschätzten Grenzen braucht ein Obermaß** (F-70): Wer anhand einer Schätzung löscht oder weglässt,
  muss die Schätzung großzügig nach außen runden.

## Recherche

- **KWin ScreenShot2** gibt Pixel roh über eine Pipe; eine Berechtigung (installierte `.desktop`-Datei mit absolutem
  `Exec=`) verlangt KWin nur bis Plasma 6.7 — ab 6.8 ist die Prüfung entfernt (F-15, `topics/kwin-screenshot.md`).
  Lehre: Weicht ein Messwert von der Doku ab, im Quelltext-Verlauf (Commits, Tags) suchen, nicht nur in der Doku.
- **Plattformregeln zu KI-Code ändern sich schnell** (Codeberg Verbot Juli 2026, Flathub Offenlegung Okt. 2026) — vor
  jeder neuen Plattform aktuell prüfen (`topics/plattformen-und-ki-regeln.md`).

## Prüfen und Belegen (Sprint 1)

- **Zahlen in ADRs und Findings nur mit Zählbefehl** eintragen und den Befehl daneben nennen (F-20 → F-27: der
  Patch-Umfang war zweimal falsch, weil aus dem Gedächtnis eines Zwischenstands übernommen).
- **Messgröße passend zur Frage wählen:** Bildrate beim Ziehen von Hand enthält Mauspausen; Ruckeln zeigt der Stau
  (Ereignisse je Frame) — `topics/gio-wayland.md`.
- **Statusspalte im Findings-Register beginnt mit dem Status** („behoben …“, „akzeptiert …“, „backlog …“) — die
  Werkzeuge (`findings-karten-abgleich`, `findings-rotate`) erkennen ihn nur am Anfang. Register nur über
  `register-schreiben.mjs` ändern; das Register braucht die Abschnitte `## Offen` (und optional `## Behoben / Akzeptiert`).
- **Verify-Kette beenden:** Berührt die Behebung eines Verify-Befunds wieder einen `[S]`-/`[K]`-Weg, ist ein weiterer
  Lauf Pflicht; Kleinstbefunde danach lieber ohne Code-Änderung triagieren (backlog mit Karte), statt eine neue Runde
  auszulösen.

## Arbeiten am Rechner des Maintainers

- **Löschen:** eigener Werkzeugaufruf, vorher `ls`, Ziel im Chat nennen, `rm -rv --one-file-system -- /voller/pfad`
  (nicht `-rf`); in Skripten statt Löschen nach `tmp/papierkorb/` verschieben (`third_party/gio-patch.sh`).
- **Vollbild- und Aufnahme-Tests** vorher ankündigen — sie liegen über allen Monitoren und nehmen echte Inhalte auf;
  Aufnahmen nur im Speicher oder unter `tmp/`, nie im Repo.
- **Rechte-Prüfung lehnt ab, was Berechtigungen erweitert** (z. B. eine `.desktop`-Datei mit
  ScreenShot2-Freigabe): nicht umgehen, Vorlage im Repo ablegen und Andi fragen.
- **Board:** alles selbst erledigen (auch Sprints anlegen) — nie „Andi: im Browser anlegen“.
- **Echte Läufe mit Andi (Overlay, Sprint 4; geändert 19.11.2026 abends):** Andi startet selbst — Claude gibt einen
  fertigen `!`-Befehl und schreibt **davor** nummeriert, was er tun und worauf er achten soll (je Lauf eine Sache) und
  wie er beendet. Grund: Ein von Claude gestartetes Fenster lief schon, bevor er die Anleitung gelesen hatte, das
  Ergebnis blieb unsicher (F-78). Weil ein `!`-Befehl nach 120 s in den Hintergrund wandert, den Lauf mit
  `timeout 110` begrenzen und stderr in eine Datei unter `tmp/` leiten; die wertet Claude danach aus. Inhalte seiner
  Aufnahmen nie ansehen, nur Größe (`file`).
- **Probeläufe ohne Andi (20.11.2026, Andi: „ich muss eigentlich arbeiten“):** Was ohne Augen prüfbar ist (Aufnahme
  über D-Bus, Overlay-Weg, Ablegen, stdout/stderr, Exit-Codes, Bibliothek), fährt Claude selbst mit
  `scripts/probe.sh [--monitore N] [--skala S] [-- ARGUMENTE]`: virtueller KWin auf privatem D-Bus; KWin und Schnapp
  mit HOME, XDG-Ordnern und Laufzeitordner unter `tmp/probe/` (die echte KWin-Konfiguration bleibt unberührt), Build-Tag
  `probe` (Overlay wählt den ersten Monitor ohne Eingabe; nie ausliefern), Zeitgrenze `timeout -k 5 90`. Der echte
  Desktop wird dabei nie aufgenommen; der innere Teil bricht ab, wenn er nicht auf dem privaten Bus läuft. Ergebnisse
  werden vor jedem Lauf geleert — ein Ergebnis ohne frischen Lauf war ein angreifbarer Beleg (Kritik Fable, F-175).
  Die Probe-Programme selbst (Schnapp mit Tag `probe`, Fernbedienung) verweigern außerhalb des virtuellen KWin den
  Start vor Aufnahme, Editor und Zwischenablage-Halter (`--version`, `--help` und `--list-screens` laufen ohne Prüfung;
  `--list-screens` fragt dann den echten Compositor nach Monitornamen, nimmt aber nichts auf) (`internal/probeguard.NurVirtuell`: Marke, privater Bus, Socket `schnapp-probe`, Laufzeitordner unter
  `tmp/probe/run`, alle zugleich; F-229) — ein liegen gebliebenes `tmp/probe/schnapp` nimmt so nie den echten Monitor
  auf. Trotzdem nie von Hand starten. `probe.sh` biegt auch `XDG_STATE_HOME` um und entfernt `WAYLAND_SOCKET` (F-230).
  Andi bleibt für das, was nur auf seinem Rechner geht: Aussehen, echte Monitore mit gemischter Skala, Klipper,
  Tastatur im Editor — gebündelt (Karte #92), nicht Lauf für Lauf.
- **Tests, die Claude selbst fahren kann, fährt Claude selbst (Andi, 20.11.2026, zum zweiten Mal gefragt: „kannst du
  die tests nicht selbst machen?“ — „merke dir mal, dass das geht“):** Vor jeder Prüfliste für Andi jeden Punkt
  einteilen in „fahre ich selbst“ und „braucht Andi“; die eigenen zuerst fahren und auswerten, Andi bekommt nur den
  Rest. Auch der Editor ist selbst prüfbar: Der virtuelle KWin bietet `org_kde_kwin_fake_input` an, und KWin winkt
  `authenticate` ohne Prüfung durch (`kwin/src/backends/fakeinput/fakeinputbackend.cpp`, „TODO: make secure“). Damit
  spielt die Probe-Fernbedienung (Karte #95, `scripts/probe.sh --drehbuch`) Zeiger, Klicks, Ziehen, Tasten und Text
  gegen den echten Editor; Bildschirmfotos (ScreenShot2) sieht Claude mit dem Read-Werkzeug an und prüft Pixel per
  Einzeiler. `wl-paste`/`wl-copy` gehen gegen die Zwischenablage des virtuellen KWin (`--zwischenablage`), eigene
  Prüfskripte laufen mit `--innen SKRIPT`. Für Andi bleibt, was der virtuelle KWin nicht hat: Desktop-Portal-Dialoge,
  Klipper und Plasma, Einfügen in andere Programme, seine echten Monitore und Skalen, rein subjektives Aussehen.
  **Fernbedienung (Karte #95):** `scripts/probe.sh --drehbuch DATEI [--bild BILD] [--breite W --hoehe H] [--zeit S]`
  spielt ein Drehbuch (`warte`, `zeiger`, `klick`, `doppelklick`, `ziehe`, `taste Strg+Z`, `schreibe`, `rad`, `foto`;
  Beispiel `scripts/drehbuecher/beispiel-schwaerzen.txt`) gegen den Editor, der im Probe-Build im Vollbild öffnet
  (Fensterkoordinaten = Bildschirmkoordinaten, Bild bei 100 % mittig); Fotos unter `tmp/probe/fotos/<Zeitstempel>/`.
  ⚠️ Der virtuelle KWin erbt sonst das Tastaturlayout des Rechners (de: Y/Z vertauscht, Strg+Z blieb still wirkungslos);
  `probe.sh` setzt `XKB_DEFAULT_LAYOUT=us`, die Codes der Fernbedienung sind US-evdev. Die Oberfläche erscheint in der
  Sprache des Rechners. Kein Portal-Dialog, keine fremden Programme im virtuellen KWin.
  **Rückfallproben:** die Drehbücher des Echtlaufs #92 liegen als `scripts/drehbuecher/rueckfall-*.txt` mit dem
  synthetischen `testbild-1200x800.png` im Repo (Aufruf steht im Kopf jeder Datei) — nach Umbauten an `frame()`,
  `zeiger()` oder der Statusleiste fahren. **Drehbuch-Fallen (Echtlauf #92):** ein Zug, der außerhalb des Bilds beginnt, startet absichtlich nichts (F-150) —
  Bänder und Rahmen im Bild beginnen; `taste Esc` verwirft einen laufenden Text, bestätigt wird mit `taste Enter`;
  Rahmen unter 6 Fensterpixeln tun nichts (`MinObjekt`); im 4K-Lauf (Race-Build) braucht ein Neuaufbau über eine
  Sekunde — `warte 3000` vor dem Foto, sonst zeigt es den alten Stand. Ein „falsches“ Foto erst gegen das Drehbuch
  prüfen, dann gegen den Code; umgekehrt zeigt ein Foto, das nach einer Taste plötzlich stimmt, ein fehlendes
  Neuzeichnen (F-216, F-217). Was die Fernbedienung nicht kann: Maustaste halten und fotografieren (Rahmen beim
  Ziehen). Ein `rad`-Schritt zoomt nur um rund 3,5 % (30 Schritte: 99 % → 34 %). **Feste Klickkoordinaten veralten
  mit jeder Änderung an der Leiste** (nach „Ganzes Bild“ trafen zwei Drehbücher „Einpassen“ statt „Exportieren“): nach
  einem neuen Knopf alle Drehbücher in `scripts/drehbuecher/` fahren und per Foto prüfen — die `klick`-Zeilen auf
  Knöpfe ebenso wie `ziehe`/`doppelklick` auf der Leinwand: Bricht die Leiste in eine weitere Zeile um, rückt das Bild
  nach unten (1600 px: 22 px, Bild ab y=136), und ein Zug über der ersten Bildzeile startet still nichts (F-150, F-238). Beim Verschieben nicht mechanisch
  aufschlagen: Ein Zug, der schon vorher außerhalb lag, bleibt es (Schritt 8 von `rueckfall-zuschnitt-stauchen`, F-248);
  zwei byte-gleiche Fotos hintereinander (`cmp`) zeigen, dass ein Schritt nichts bewirkt hat.
- **Belege aus Sub-Agent-Worktrees sichern, bevor der Worktree abgeräumt wird (F-246, 20.11.2026):** `git worktree
  remove` nimmt das gitignorierte `tmp/` des Worktrees mit — Messprotokolle, Fotos, Gegenproben. Vor dem Abräumen
  nach `tmp/<sprint>/` im Hauptbaum kopieren oder den Agenten anweisen, Belege dort abzulegen.
- **Schutz messen, nicht annehmen (Sprint 6, F-163):** Verpixeln mit Blockmittel plus Zufallsrauschen sah sicher aus;
  der Kritiker hat es mit einem Toleranzvergleich gegen Kandidaten nachgerechnet und eine vierstellige Zahl in 193 von
  200 Läufen zurückgewonnen. Was vertraulichen Inhalt unkenntlich machen soll, trägt keine Information des Inhalts
  (Mosaik aus dem Gesamtmittel, ADR-0022 Nachtrag 1) — und der Test belegt das (gleiches Mittel → gleiches Mosaik).
- **Großzügig ist nicht immer die sichere Seite (Sprint 6, F-181):** Eine zu große Schätzung der Textfläche ist sicher
  fürs Rechenbudget, aber unsicher fürs Weglassen — der SVG-Export hielt einen unsichtbaren Text für sichtbar und schrieb
  ihn im Klartext hinein. Wo eine Grenze über Weglassen entscheidet, die echte Fläche messen (`internal/document/schrift.go`).
- **Sub-Agent-Karten bekommen einen Kritiker (Sprint 6):** #38 kam grün und mit vielen Tests zurück und hatte trotzdem
  einen [S]-Rückschritt (F-181); erst der Fable-Lauf fand ihn. Grün heißt nicht geprüft.
- **Löschen nur nach Stand-Prüfung (Sprint 6, F-167):** Mit fester Uhr bekam eine neue Aufnahme den Namen einer
  verschobenen alten Datei; nur der Vergleich von Gerät, Inode, Größe und Zeit hat verhindert, dass `Entfernen` die neue
  Datei löscht. Wer löscht, prüft die Identität der Datei, nicht ihren Namen.
- **Nebenläufigkeit erst im echten Lauf sichtbar:** Unit-Tests ohne Fenster fanden weder den geteilten Text-Setzer
  noch den Wettlauf beim Schließen; ein `go build -race`-Lauf fand ihn sofort. Zeiten aber nie mit `-race` messen
  (Faktor 10–30).
- **Rastern nur im Ausschnitt** (Renderer #58, 19.11.2026): `vector.NewRasterizer` in Bildgröße je Objekt kostete
  beim Speichern Sekunden; das umschließende Rechteck je Füllung reicht (4K, 20 Objekte ~80 ms). Ein Benchmark
  (`BenchmarkGrossesBild`) hält das fest. Speichern beim Schließen läuft nach dem Fensterschluss weiter — ein zu
  knapper `timeout` im Testbefehl bricht es ab, ohne dass man es sieht.
- **Worktree-Agenten können `HOME` nicht setzen** (Sandbox): Installations- und Bibliothekstests dort über
  `PREFIX`/`XDG_DATA_HOME` bzw. eigene Umgebung im Testcode, Läufe mit Test-HOME macht der Orchestrator.
- **Register-Status nur aus dem Vokabular** (`sofort`, `eingeplant`, `backlog`, `akzeptiert`, `behoben`; dazu
  `teilweise behoben <Commit>: … Offen: …` für ein Finding mit benanntem Rest, das offen bleibt, sowie `hinfällig
  <Datum>: <Grund>` und `geschlossen <Datum>, <Grund>` für Funde ohne Code-Änderung — Nachtrag Sprint 10, F-326):
  `findings-rotate.mjs` rotiert „widerlegt“ nicht; die Nuance gehört in den Text. Senkrechte Striche im Prüfbefehl
  zerreißen die Tabelle — umformulieren.
- **Kritiker mit anderem Modell lohnt sich** (Fable, Sitzungs-QA Sprint 4 Teil 2): fand einen Datenverlust (Datei
  während des Editierens weg) und eine Speicherfalle (Schriftgrad 1e5) trotz grüner Tests — Proben im eigenen
  `tmp/`-Modul mit `GOPROXY=off` statt Änderungen im Repo.

## Sprint-Abschluss 4 (19.11.2026)

- **Ein Schutz darf keine echte Arbeit blockieren:** Ein Rechenbudget gegen präparierte Dateien, das beim *Speichern*
  abbrach, lehnte schon 9 lange Pfeile auf zwei 4K-Monitoren ab — mit dem Speichern beim Schließen (F-107) drohte
  Verlust (F-131). Schutz gegen fremde Eingaben gehört an den Eingang (Öffnen), nie an den Ausgang einer Bearbeitung.
  Testfälle für „realistisch“ müssen alle Objektarten enthalten, nicht nur die billigen.
- **Ein Kostenmodell braucht Grundkosten:** Grad² je Glyphe und Fläche je Füllung übersehen feste Kosten (winzige
  Glyphen ~0,5 µs, Polygone mit riesigen Koordinaten). Kostenmodell und Rendern über denselben Code (Trockenlauf)
  führen, sonst laufen sie auseinander.
- **Jede Nacharbeit an [S]/[K] braucht einen eigenen Verify-Lauf:** Kritiker → Nacharbeit → Verify → Nacharbeit →
  Verify fand in jeder Runde echte Fehler in der *Nacharbeit* (Vorschub bei Emoji, Budget-Lücken, zu enges Budget).
  Die Kette endet erst, wenn eine Runde nur Doku/Tests anfasst — im Sprint-Abschluss 4 brauchte es vier Runden
  und eine offene fünfte (F-136).
- **„Gegenproben rot“ je Fix-Zeile belegen:** Ein Sammelsatz im Commit deckte drei von sieben Fix-Zeilen nicht
  (Verify V-4, V2-6). Gegenprobe heißt: genau die eine Zeile zurückbauen, prüfen, dass der Test den Zweig betritt.
- **`Co-Authored-By` ohne Leerzeile dazwischen:** Eine Leerzeile beendet den Trailer-Block; git liest dann nur die
  letzte Zeile. Prüfen: `git log -1 --format='%(trailers:key=Co-Authored-By,valueonly)'`. Ungepushte Commits lassen
  sich mit gleichem Baum per `git commit-tree` neu bauen.
- **`eigenerOrdner` heilt Rechte:** Ein Test, der einen Monatsordner auf 0500 setzt, um das Zurückschreiben scheitern
  zu lassen, sieht das Ausweichen trotzdem gelingen — `Ablegen` bringt den Ordner wieder auf 0700 (ADR-0016).
- **Messfälle auf winzigen Bildern unterschätzen sichtbare Arbeit:** Glyphen auf 10×10 kosten nur das Rastern der
  Maske; sichtbar aufs Bild gezeichnet kosten sie bis 20- bis 30-mal mehr (Sitzungs-QA). Kostenmodelle immer auch mit
  sichtbaren Objekten auf großem Bild messen.
- **Ein Trockenlauf zählt nur, was im Zeichner liegt:** Die Abbildung `ZuAnsicht` mit vielen Streifen kostet je Punkt
  O(Streifen) und taucht im Modell nicht auf (F-136). Kosten vorgelagerter Schritte gesondert prüfen.
- **Agenten schreiben Testdateien gern per Heredoc** (`cat > datei <<EOF`), obwohl der Prompt es verbietet: Das
  Verbot ausdrücklich auch für Quelltext nennen und den Weg (Write-Werkzeug) dazu.
- **… und `sed -i` auf Quelltext ebenso** (Sprint 5: in fast jedem Agentenlauf trotz Verbot). Im Prompt beides
  nennen samt erlaubtem Weg (Edit/Write), im Bericht den Abschnitt „Lokale Befehle“ daraufhin lesen.

## Sprint 5 (20.11.2026)

- **Ein Echtlauf belegt nur den Stand, auf dem er lief.** Nach einer Nacharbeit an der Gio-Schicht (Tasten, Fokus,
  Statusleiste) den Lauf wiederholen oder den Prüfpunkt als Karte führen — „behoben, Echtlauf offen“ im Archiv geht
  verloren (F-151, F-153).
- **Belege offener Befunde gehören ins Repo.** Ein Prüfbefehl, der auf `tmp/…` zeigt, ist nach dem Aufräumen wertlos
  (F-140, wieder F-150/F-156/F-157/F-159). Roten Beleg-Test eines Kritikers im Fix-Commit als Test übernehmen oder den
  Prüfbefehl als Verhalten formulieren; kein `<Name>`-Platzhalter.
- **`git cherry` zeigt „+“ nach Zusammenführen.** Musste der Cherry-Pick mit anderer Arbeit zusammengeführt werden,
  bleibt die Patch-ID anders. Nachweis dann: geänderte Zeilen beider Commits vergleichen
  (`diff <(git show --format= ALT | grep '^[+-]' | grep -v '^+++\|^---') <(… NEU …)` leer).
- **Echtlauf-Anleitung: stderr nicht verstecken.** `2> tmp/…log` verbirgt genau die Meldungen, die der Lauf prüfen soll
  (Ablageort, Warnungen). Dann `2>&1 | tee tmp/…log` nehmen oder Andi sagen, dass die Meldung in der Datei steht.
- **Strg+C-Proben nur im eigenen Terminal.** Ein per `!` gestartetes Programm hat kein eigenes Terminal; Signalproben
  (F-152) fährt Andi in einer eigenen Konsole. Im Test: injizierter Kanal statt echter Signale.
- **Speichern an anderem Ort muss am Ort der Handlung sichtbar sein.** „Datei von außen wird neue Aufnahme“ stand in
  ADR und README und verwirrte trotzdem („Bild war weg“, F-155). Jeden Speicherweg (Strg+S, Schließen, Signal) einzeln
  durchgehen (F-158).
- **Register-Werkzeug und `|`:** `register-schreiben.mjs` bricht bei unmaskiertem `|` in einer Zelle ab. Mit `\|`
  maskiert ist die Tabelle heil, aber der Prüfbefehl falsch: Aus der Rohdatei kopiert führt `go test -run 'A\|B'` null
  Tests aus und meldet „ok“, `grep -E 'a\|b'` sucht einen wörtlichen Strich (nachgefahren 21.11.2026 an F-284). Prüfbefehle
  deshalb ohne Strich schreiben: gemeinsamer Test-Präfix oder zwei Aufrufe, bei grep mehrere `-e` (Hinweis im Kopf von
  `docs/findings.archive.md` für die älteren). Neuen Text als Datei unter `tmp/` ablegen (`--neu @datei`), nie über die
  Shell quoten.
- **Eine Karte, die auf eine Entscheidung wartet, startet nicht** — oder die Entscheidung wird ausdrücklich getroffen
  und in ADR und `docs/open-decisions.md` als „Claudes Entscheidung, Andi informiert“ vermerkt (#85).
- **Schulden-Grenze im Blick:** Kritiker- und Verify-Läufe erzeugen P3-[K] im Dutzend (Sprint 5: Stand 10/10). Vor dem
  Eintragen prüfen, ob [K] oder eher [V]/[D], und `schulden-grenze.mjs` nach jedem Register-Commit laufen lassen.
- **Lange verkettete Bash-Befehle mit Push oder Löschen** lehnt die Berechtigungsprüfung ab: Push und Löschen je in
  einem eigenen Aufruf, vor dem Push die Heikle-Begriffe-Prüfung.
- **Sitzungs-QA Sprint 6, zweiter Teil (20.11.2026, Kritik Fable A/B, F-190 bis F-208):**
  - *Worktree-Agenten starten vom gepushten Stand* (origin/main), nicht vom lokalen HEAD: vor jedem Worktree-Agenten
    pushen, sonst fehlt ihm der eigene letzte Commit (#95, erster Anlauf abgebrochen).
  - *Eine Gegenprobe deckt nur den Fehlerweg, den sie nachbaut.* „Scheibe rot“ prüfte die Obergrenze; das vorzeitige
    Ende des Halters (1 min statt 12 h) blieb grün (F-199). Zeitgrenzen immer mit Unter- und Obergrenze und
    einspeisbarer Uhr testen.
  - *Wächter: Identität beim Start, nicht nach der Wartezeit,* und vor jedem Eingriff den Namen gegen das Literal
    prüfen (F-200). Ein Werkzeug, das Eingaben einspeist, prüft selbst, dass es im virtuellen KWin läuft — der Schutz
    der Hülle allein reicht nicht, das gebaute Programm bleibt liegen (F-201).
  - *„Der Dialog bestätigt das Überschreiben“ gilt nur für den Namen, den er zurückgibt* — wer danach eine Endung
    anhängt, muss selbst prüfen (F-190). Feste Dateirechte (`Chmod 0644`) umgehen die umask (F-192).
  - *Geschlossene Kanäle aus Bibliotheken* (godbus schließt Signalkanäle beim Verbindungsende) mit `v, ok := <-ch`
    lesen, sonst Dauerschleife (F-191).
  - *D-Bus-Signale tragen als Absender immer den eindeutigen Namen* (`:1.x`), nie den Wellknown-Namen — eine
    Absenderprüfung braucht den Besitzer, und der kann beim Anmelden noch fehlen (Aktivierung erst durch den Aufruf):
    nachschlagen statt verwerfen (F-209). Der Verify-Lauf nach der Nacharbeit fand 6 neue Befunde in 16 Behebungen —
    er ist nicht verzichtbar.
  - *Doppelter Schutz macht den Rückbau einer Zeile grün* (Sprint 7, #106): Beim Schwärzen klemmen `klemmeAnsicht` und
    die Rundung in `schwaerzeRahmen` den Rahmen beide auf die Ansicht; nimmt die Gegenprobe nur eine zurück, bleibt der
    Test grün, ohne dass er wertlos wäre. Dann gegen den Stand vor dem Fix zurückbauen (`git show <fix>`), nicht gegen
    eine einzelne Zeile. Und: Ein Zug, der außerhalb des Fensters beginnt, startet nicht — Drehbuch und Test drücken im
    Bild und ziehen hinaus, nicht umgekehrt.
  - *Ein einzelner „wirkungsloser“ Klick im Foto ist noch kein Befund — wiederholen und eingrenzen:* In Sprint 7
    schien ein Druck direkt nach einem Zeigersprung an einem Leistenknopf nicht anzukommen (F-251); in Sprint 8 war das
    nicht nachzustellen (`scripts/drehbuecher/rueckfall-klick-ohne-zeiger.txt`, 5 von 5, `knowledge/messungen/f-251.md`).
    Die Ursache blieb unbelegt: `klick X Y` sendet selbst eine Bewegung vor dem Druck, und das schon damals (Fernbedienung
    unverändert seit 026b4ad); offen ist der Zeitabstand (15 ms). Deshalb vor einem Register-Eintrag mehrfach fahren, bei
    Wiederkehr zuerst `zeiger X Y` und `warte 200` vor dem Klick probieren (schadet nie, bleibt in den älteren
    Drehbüchern) und gegen den alten Stand eingrenzen per `git worktree add --detach tmp/<sprint>/<lauf>/alt <commit>` und
    dessen eigenem `scripts/probe.sh`.
  - *Eine Sperre prüft jeden Eingabeweg* (Sprint 7, F-257/F-261/F-263): Die Nacharbeit sperrte bei offenem Menü die
    Tasten (`key.Event`), der Zweig für getippten Text (`key.EditEvent`) lag davor und blieb offen; gefunden hat es erst
    der Verify-Lauf. Wer eine Eingabe sperrt, testet Taste, getippten Text und Maus einzeln; Gio-Tastenlogik ist mit
    `input.Router` ohne Fenster testbar (Vorbild `internal/ui/menue_tastatur_test.go`, Karte #110).

## Sprint 8 (20.11.2026)

- **Eine Sperre in Gio holt Ereignisse ab und verwirft sie — sie hört nicht auf zu fragen** (F-143, c28c793): Wer
  während einer Sperre `gtx.Event` gar nicht mehr aufruft, meldet in diesem Bild keine Filter. Gio nimmt einem Ziel
  am Bildende den Tastaturfokus, wenn es keinen `key.FocusFilter` mehr gemeldet hat (`keyQueue.Frame`,
  `third_party/gio/io/input/key.go`); nicht abgeholte Ereignisse verwirft `Router.Frame` am Bildende
  (`third_party/gio/io/input/router.go`). Also Filter wie immer anmelden, Ereignis abholen, dann `continue`. Der Test
  prüft nach dem Ende der Sperre, dass die Leinwand den Fokus noch hat und eine Taste wieder wirkt
  (`internal/ui/hintergrund_test.go`).
- **Zustand, der je Bild einmal gelesen wird, gilt nicht für das ganze Bild** (F-280): `an := !SpeichernLaeuft()` am
  Anfang der Knopfauswertung war schon falsch, als der erste Knopf im selben Bild das Speichern startete — der zweite
  Knopf änderte noch. Sperren je Ereignis frisch lesen, und die Sperre gehört in die Logikschicht (`canvas`), nicht
  nur in die Oberfläche.
- **Arbeit im Hintergrund nur an einem Abzug, und der Verlauf entscheidet mit** (ADR-0020 Nachtrag 6, ADR-0022
  Punkt 3): Speichern in einer Goroutine braucht eine unabhängige Kopie (`document.Dokument.Abzug`) und eine
  Bearbeitungssperre. Nach einem Speichern mit Schwärzung wird der Verlauf geleert; liefe daneben eine Bearbeitung,
  gälte das Leeren für einen anderen Stand, und ein Rückgängig holte das Geschwärzte zurück. Bei jedem Schritt ins
  Nebenläufige zuerst fragen: Welche Zusage hängt am „gespeicherten Stand“?
- **Aus synchron wird asynchron: Was wartet jetzt nicht mehr?** (F-281, F-283) Das synchrone Kopieren war vor dem
  Schließen fertig, das asynchrone nicht — die Kopie ging still verloren. Umgekehrt wartete das Schließen ohne Frist
  auf ein hängendes Speichern. Für jede Hintergrundarbeit festlegen: Wer wartet beim Schließen, beim Signal, beim
  Zerstören, und wie lange?
- **Ein Hardlink ist ein zweiter Name, kein Zwischenschritt** (F-48, F-274): Exklusives Anlegen per `os.Link` ist
  atomar, aber bis zum Entfernen zeigt die temporäre Datei auf denselben Inhalt. Bleibt sie liegen (Absturz,
  scheiterndes Entfernen), übersteht sie ein späteres Schwärzen, weil Speichern per Umbenennen einen neuen Inode
  anlegt. Wer einen [K]-Befund mit einer neuen Dateisystem-Technik behebt, prüft im selben Zug den [S]-Pfad:
  Welche Namen und Kopien des Inhalts gibt es jetzt, und wer räumt sie?
- **Ein schneller Leser urteilt wie der volle, oder er sagt, wo nicht** (F-272, F-273): `LeseMetadaten` nahm Dateien
  an, die das volle Lesen ablehnt, und meldete eine andere Größe. Gleiche Grenzen heißt: derselbe Prüfcode
  (`document.PruefeInhalt`), nicht ein Nachbau. Und: Eine angekündigte Länge reserviert nie Speicher, bevor die
  Bytes da sind — auch nicht in einem Leser, der „nur Köpfe“ liest.
- **„Alles verwaist“ ist fast immer ein fehlender Ordner** (F-270, F-271): `filepath.WalkDir` steigt an einer Wurzel,
  die ein Symlink ist, nicht ab, und ein ausgehängtes Laufwerk hinterlässt einen leeren Einhängepunkt. Listen, auf
  denen später gelöscht wird, liefern bei leerer Quelle einen Fehler statt „alles“ (`ErrAblageLeer`); die Wurzel
  vorher mit `filepath.EvalSymlinks` auflösen.
- **Ein Test, der sich selbst überspringt, belegt nichts**: `t.Skip`, wenn die Vorbedingung nicht eintritt („Lage
  geschätzt“), sieht in der Ausgabe wie grün aus. Die Vorbedingung herstellen (Knopfmitte messen) und mit `t.Fatal`
  verlangen; nach neuen Tests `go test -v` nach `SKIP` durchsehen.
- **Worktree-Agenten: Auch nach dem Push den Stand im Prompt nennen** (Ergänzung zur Lehre aus Sprint 6): Der Worktree
  lag in dieser Sitzung nicht immer auf dem aktuellen main. Im Prompt den erwarteten Commit nennen (`git log -1`
  als erste Handlung, bei Abweichung die genannten Commits per Cherry-Pick holen) und im Bericht die Basis ausweisen.
- **Heredoc-Verbot: am Diff prüfen, nicht am Bericht** (Ergänzung, Sprint 8): Sonnet-Agenten haben es in drei von fünf
  Läufen versucht, zwei haben es ausgeführt und selbst gemeldet, einen Versuch lehnte der Hook ab. Das Verbot im Prompt zweimal nennen (Auflagen und Arbeitsweise), den Abschnitt
  „Lokale Befehle“ nach `<<` durchsuchen und jede so entstandene Datei am Diff auf verstümmelte Zeichen prüfen.

## Sprint-Abschluss 8 und Sitzungs-QA (21.11.2026)

- **Eine Zusage im ADR gilt erst, wenn jeder Weg dorthin getestet ist:** „Schließen-Anfragen gehen weiter“ stimmte für
  den Fensterknopf, nicht für Strg+W und den Menüeintrag (F-299); „der Exit-Code ist ein Fehler“ stimmte für
  `schnapp DATEI`, nicht nach einer Aufnahme (F-302). Beim Schreiben eines ADR-Satzes die Wege aufzählen (Taste, Menü,
  Fensterknopf, Signal; jeder Aufrufweg in `cmd/schnapp`) und je Weg einen Test nennen.
- **Eine Frist gegen die schon gemessenen Höchstwerte halten:** Die 15-s-Frist für „Speichern antwortet nicht“ stand
  zwei Nachträge unter „Dokument am Budget: 35–45 s“ (ADR-0020 Nachtrag 3); 4K braucht 8,8 s. „Hängt“ ist nicht „dauert
  lange“ — eine Frist braucht ein Lebenszeichen (Fortschritt), keine Stoppuhr (F-298, Nachtrag 9). Vor jeder neuen Frist
  im selben ADR nach Zeitangaben suchen.
- **Meldet das Prüfwerkzeug einen Fehler, zuerst seine Frist gegen die Dauer halten:** „schnapp reagiert nicht auf
  SIGTERM“ kam von der festen 5-s-Grenze in `scripts/probe.sh`, nicht von Schnapp (F-249, F-296). Erst die Dauer messen
  (`SCHNAPP_DEBUG`, „Speichern im Hintergrund“), dann den Befund schreiben.
- **Mutationsnachweis je Zweig, nicht je Fix:** Ein neuer Zweig, den kein Produktpfad erreicht, bleibt beim Rückbau grün
  (F-306); ein Test, der eine Größe zählt, die der Fall nie ändert, ebenso (F-307). Für jeden neuen Zweig: Welcher
  Aufruf erreicht ihn, und welcher Test wird rot, wenn er fehlt?
- **Zahlen in Recap und Kartenkommentar aus dem Beleg zählen, und den Beleg aufheben:** In einer Sitzung dreimal falsch
  (Mutationen, Heredoc-Läufe, Kartenzahl im Recap). Karten per `jq`, Commits per `git log --oneline … | wc -l`; die
  Mutationsliste eines Verify-Laufs als Kommentar an die Folgekarte, bevor `tmp/<sprint>/` geräumt wird.
- **Versionsangaben vor dem Tag nachziehen:** v0.2.0 und v0.3.0 tragen im getaggten Baum die README der Vorversion,
  weil „docs: vX in README“ erst nach dem Tag kam. Reihenfolge: Sprint-Abschluss bestanden → README, README.de,
  `docs/architektur.md` (früher `CLAUDE.md`) auf die neue Version → dieser Commit wird getaggt (`docs/qa/sprint-abschluss.md`).
- **Anführungszeichen in ADR und Register nur für wörtlich Kopiertes:** Ein sinngemäßes „Zitat“ aus einem anderen
  Nachtrag fiel dem Verify auf (Nachtrag 8) und stand im nächsten Nachtrag wieder (Nachtrag 9). Sinngemäß ohne
  Anführungszeichen, wörtlich per Kopie. Ein neuer Nachtrag setzt kursive Vorwärtsmarker an den Stellen, die er ändert.
- **Grün heißt nicht ohne Befund:** Der CI-Lauf nach v0.3.0 war grün und trug vier Abkündigungs-Annotationen (Node 20,
  F-309). Nach einem Release-Push die Lauf-Seite auf Annotationen ansehen, nicht nur den Status (`gh` ist nicht
  angemeldet: Andi schaut im Browser).
- **Worktree-Agenten sehen `tmp/` des Hauptbaums nicht:** Vorlagen und Prüftests mit absolutem Pfad nennen und vor dem
  Start schreiben. ADR-Nachträge zweier Stränge landen beide am Dateiende — beim Cherry-Pick beide behalten.
- **Was der virtuelle KWin nicht herstellen kann, an der Logik mit Attrappe messen und das sagen:** Ein unsichtbares
  Fenster gibt die Fernbedienung nicht her; die Weckrufe wurden am `Wecker` mit Attrappe gezählt
  (`knowledge/messungen/f-258.md`). Die Messung nennt, was sie nicht belegt (das Verhalten von Gio bei unsichtbarem
  Fenster).
- **Board-JSON mit `jq` lesen, nicht mit `node -e`:** Schnapp hat kein JavaScript; die aBoard-Werkzeuge laufen mit Node,
  weil die Anleitung es so vorgibt — eigene Einzeiler brauchen es nicht (Andi, 21.11.2026).
- **Der Tabu-Hook prüft auch Text, der nur einen Prozesspfad erwähnt:** Ein Kartentext mit dem Pfad der Befehlszeile
  eines Prozesses ließ den Aufruf ablehnen, obwohl nichts gelesen wurde. Op-Nutzlasten mit dem Write-Werkzeug anlegen
  und solche Hinweise umschreiben („keine Befehlszeile lesen“).
- **Probelauf mit `--bild`: ein fremdes PNG hält das Fenster beim Schließen offen.** Es wird beim Speichern als neue
  Aufnahme abgelegt, und der Hinweis darauf verlangt eine zweite Schließen-Anfrage (Nachtrag 4) — ein Drehbuch, das
  „schließt von selbst“ prüft, braucht eine Datei aus der Probe-Bibliothek. Ein nach SIGKILL liegen gebliebenes
  `.schnapp-tmp-*` im selben Ordner löst ebenfalls einen Hinweis aus (`scripts/drehbuecher/rueckfall-schliessen-waehrend-speichern.txt`).
- **Messbilder bestimmen die Messung:** Ein Verlauf speicherte in 4K in 8,8 s, ein verrauschtes Bild in 19–24 s
  (`messungen/f-249.md`, `messungen/f-299-probe.md`). Im Messprotokoll die Art des Bildes nennen und für Fristen den
  ungünstigen Fall (Rauschen, Foto) messen.

## Sprint 9 (21.11.2026)

- **Dauern aus `scripts/probe.sh` sind Race-Zahlen.** Der Probe-Build läuft mit `-race`; Speichern in 4K braucht dort
  8–24 s, im Normalbau 0,4–1,5 s (Faktor 9–22, `messungen/f-297.md`). `f-249.md` nannte fälschlich „Bau ohne
  `-race`“. Dauern im Normalbau per Go-Benchmark messen (`go test -run '^$' -bench Speichern4K ./internal/library`) oder
  ausdrücklich als Race-Zahl führen; die Bauart steht im Messprotokoll, geprüft am Build-Befehl, nicht aus dem Gedächtnis.
- **CI-Annotationen gibt es über die öffentliche API**, ohne Anmeldung: `commits/<sha>/check-runs`, dann
  `check-runs/<id>/annotations`. Gegenprobe gegen den Vorlauf (F-309: vorher 1, nachher 0).
- **Fortschritt dort melden, wo die Zeit vergeht, nicht nur zwischen Schritten.** Zwischen zwei Speicher-Marken lagen im
  Probe-Build bis zu 8 s (eine PNG-Kodierung); erst Pulse aus Schreiber, Leser und Rasterschleife machen eine Frist
  von 15 s tragfähig (F-298, `messungen/f-298-probe.md`). Pulse in heißen Schleifen messen: je Pixel kostete 7 %, je
  64 Zeilen rund 3 % (1,87 statt 1,82 s).
- **Ein zweiter Puls überdeckt den ersten:** Nach dem Puls je Füllung und beim Dekodieren blieben die Mutationen „kein
  Zeilenpuls“ und „kein Leser beim Lesen der Datei“ grün, obwohl beide Wege gebraucht werden (hohe Füllung, langsames
  Medium). Jede Meldestelle braucht einen Test, den nur sie grün hält. Verify F-298: 8 von 20 Mutationen grün trotz
  „Gegenprobe je Zweig“ im eigenen Bericht — die eigene Gegenprobe deckte nur die Zweige, an die man gedacht hatte.
- **Vor einem Wächter-Test die Sperren dahinter zählen.** F-307: Hinter dem Enter-Wächter lagen zwei weitere Sperren
  (`an()` und `canvas.Sitzung.gesperrt`); ein Test kann die äußerste allein nicht rot machen. Dann die Wirkung über
  alle Ebenen prüfen und die Redundanz im Code benennen, statt eine Testnaht ins Produkt zu bauen.
- **bash rechnet eine Zahl mit führender Null oktal.** `case … *[!0-9]*` lässt „08“ durch, `$(( ))` scheitert daran
  oder liest „010“ als 8 (K9-1: `probe.sh --ende 08` schickte sofort SIGKILL). Nach der Prüfung `$((10#$wert))`.
- **Nach einem Umbau der Verzeichnisse auch die Prüfbefehle umziehen.** ADR-0027 stellte Beschreibungen und Code um,
  aber nicht die Prüfbefehle offener Findings, Aufrufbeispiele in Kommentaren und die Kontexte der Board-Karten
  (Kritik Sitzung Sprint 9: fünf Prüfbefehle, 16 Karten). Suche nach `\./<altes paket>\b` und `<altes paket>/` ohne
  `internal/` davor gehört in jeden Umbau.

## Sprint 10 (21.11.2026)

- **Lange TMPDIR-Pfade sprengen die Grenze für Unix-Sockets (107 Byte).** Ein Fernbedienungs-Test und Chromium
  brachen in Worktrees unter `.claude/worktrees/…` mit „bind: invalid argument“ bzw. SIGABRT ab. In Worktrees ein
  kurzes `TMPDIR` nehmen (`tmp/sprint10/<k>/g`, für Chromium relativ); seit F-319 zeigt `cd.py` die Ursache.
- **Schnapp liest keine Prozessverzeichnisse, auch nicht das eigene.** Der Halter fand geerbte Deskriptoren zuerst
  über das proc-Dateisystem; jetzt per fcntl (F-189, f4dacbd). Der Hook lehnt schon Befehle ab, die den Pfad nur nennen.
- **`spectacle -b -c` verliert unter Wayland die Zwischenablage**, weil das Programm sofort endet (F-220-Test). Für
  Vergleiche das Spectacle-Fenster offen lassen — derselbe Grund, aus dem Schnapp den Halter hat.
- **Sub-Agent-Worktrees zweigen vom gepushten Stand ab**, nicht von `main` im Arbeitsbaum. Vor dem Start pushen, sonst
  arbeitet der Agent auf altem Stand (Sprint 10: drei Agenten auf dem Stand vor der Paket-Umbenennung).
- **Sub-Agents setzen trotz Verbot Heredocs ab** (Sprint 10 fünfmal, harmlos; in der Sitzung vom 21.11. nachmittags
  bei vier von vier Sonnet-Karten, sechs Aufrufe, meist Python-Heredocs für Code-Änderungen, obwohl der Prompt es
  ausdrücklich und mit Begründung verbot; die Fable-Kritiker hielten sich daran). Berichte und Diffs darauf lesen (siehe
  „Heredoc-Verbot: am Diff prüfen“ oben); das Verbot steht im Prompt, wirkt aber nicht verlässlich — verlässlich wäre nur ein Hook, der den Aufruf abweist.
- **Wer „behoben“ schreibt, braucht den Beleg im Repo.** Eine Messung des Maintainers (F-295) oder ein Wegwerf-Prüfskript
  unter `tmp/` (F-29, F-319) ist nach dem Aufräumen weg; Zahlen und Ablauf gehören nach `knowledge/messungen/`.
- **Eine Quelle, die nur als Suchtreffer bekannt ist, ist nicht belegt.** Der Gio-Einreichungsweg stand zuerst nach
  Suchschnipseln im Wissen („PR ersatzweise“ klang gleichrangig); erst die geöffnete Seite zeigte, dass die Mailingliste
  der Hauptweg ist (Kritik Sitzungs-QA Sprint 10, C-1).

### Sitzung 21.11.2026 nachmittags (Karten #135, #136, #127, #125, #78, Sitzungs-QA)

- **Im Register den Commit auf `main` nennen, nicht den des Worktrees.** Nach `git cherry-pick` hat der Commit einen
  neuen Hash; der Worktree-Commit verschwindet mit dem Zweig und war nie auf `origin` (Archiv F-313, Doku-Kritik A-1).
  Den Status erst nach dem Cherry-Pick setzen und den Hash aus `git log --oneline -1` nehmen.
- **Backticks in `python3 -c "…"` wertet die Shell aus.** Ein ``` `O_NOFOLLOW` ``` im Ersetzungstext wurde still zu nichts.
  Ersetzungen mit Markdown-Code gehören in eine Skriptdatei (Write nach `tmp/<sprint>/…`, dann `python3 -I -B`), mit
  `assert s.count(alt) == 1` je Ersetzung.
- **Bitgleich zu Fremdcode heißt: dieselbe Rechenreihenfolge.** float32-Addition ist nicht assoziativ; x/image/vector
  akkumuliert auf amd64 per SIMD in Viererblöcken, eine skalare Nachbildung wich in einzelnen Pixeln ab (#78). Feste
  Testfälle fingen eine vertauschte Klammer nicht, erst 600 Zufallsfälle (Code-Kritik K-4). Bei jeder Nachbildung
  Wert-für-Wert-Test gegen die Referenz, mit Zufallsfällen, und die Mutation einer Klammer als Gegenprobe.
- **CPU-Abfragen über `golang.org/x/sys/cpu` folgen `GODEBUG`,** Assembler-Code, der CPUID selbst fragt, nicht (K-3).
  Wer das Verhalten eines Fremdpakets nachbildet, übernimmt dessen Bedingung, nicht eine bequemere.
- **Kritiker im Worktree: Zusatztests als Text in den Bericht.** Dateien, die ein Kritiker unter `tmp/` seines Worktrees
  anlegt, verschwinden mit dem Worktree, bevor der Orchestrator sie übernehmen kann (Zusatzprobe K-4).
- **Bei mehreren parallelen Läufen messen alle schlechter.** Benchmarks des Orchestrators liefen neben den Benchmarks
  eines Sub-Agents; die Vergleichszahlen für ADR-0028 sind deshalb auf `main` und auf dem Zweig zur selben ruhigen Zeit
  nachgemessen worden, nicht aus verschiedenen Zwischenständen zusammengesetzt.

### Sitzung 21./22.11.2026 (Karten #154, #155, #152, #133, #17, Sprint-Abschluss 10)

- **Ein Zustand aus mehreren Merkern verlangt einen Prüflauf je Runde und eine Grenze.** Der Kopierfehler-Halt (drei
  Merker: `kopierFehlerHaelt`, `schliessenNachKopie`, `schliessenNachSpeichern`) bekam in drei Verify-Runden je neue
  Reihenfolgen (F-346 bis F-359). Was half: die roten Prüfer-Tests als echte Tests übernehmen, je geänderte Zeile einen
  Mutanten in ein Skript (damals `tmp/sprint10/k154/mutanten.py`, heute `scripts/mutanten`, Gruppe `ui-kopieren`) und die Reste ab P2/P3 auf eine Karte
  statt in eine weitere Runde. Die Reste zeigen das fehlende Konzept („haltende Meldung“, Karte #156) — ein vierter
  Merker hätte es nicht gelöst.
- **Belege aus Agenten-Worktrees vor dem Abräumen sichern und vergleichen.** Prüfer-Tests und Mutantenskripte nach
  `tmp/<sprint>/verifyN/` kopieren, mit `cmp` gegen das Original prüfen, mit `git cherry main <zweig>` zeigen, dass kein
  Commit verloren geht; erst dann `git worktree remove` und `git branch -D` (ausgeschriebene Pfade).
- **Register-Status nur aus dem Vokabular** (`sofort`, `eingeplant (Sprint N, …)`, `backlog (…)`, `akzeptiert (…)`,
  `behoben …`). „umgesetzt …“ rotiert nie und zählt weder als offen noch als erledigt; `findings-rotate.mjs` meldet es
  mit Exit 2. `register-schreiben.mjs einfuege-nach` verlangt bei mehr als fünf neuen Zeilen `--erwarte-zeilen-delta N`.
- **Erst der Fix-Commit, dann das Register mit dessen Hash.** Ein Status „behoben (Commit mit diesem Eintrag)“ ist nicht
  prüfbar; zwei Commits kosten nichts.
- **Nichts im Namen des Maintainers behaupten, was er nicht getan hat.** Die vorbereiteten Gio-PR-Texte sagten „reviewed
  and tested by me“; Andi hatte den Code nicht durchgesehen. Vor dem Einreichen umformuliert auf das, was stimmt (KI
  schrieb Code, Tests und Text; Andi nutzt den gepatchten Gio täglich).
- **Einen Fork legt `gh repo fork --remote --remote-name fork` im Klon an** (mit Repo-Argument lehnt `gh` `--remote`
  ab). Anmeldung und Push-Weg sind Betriebsdetails (`CLAUDE.local.md`).
- **Einen Sprint planen, ohne ihn zu starten:** Karten in die Spalte Backlog der neuen Sprint-Swimlane legen. Eine Karte
  außerhalb von Backlog lässt den Sprint als „läuft, aber nicht aktiviert“ gelten (`/projekt-start`).
- **`git rev-parse --short` nimmt genau ein Argument**; mit zweien bricht es ab („Benötigte einen einzelnen Commit“),
  und die Ausgabe sieht aus wie ein Fehler des folgenden Befehls.
- **Zahlen aus dem Beleg, auch die eigenen** (Sitzungs-QA 22.11., Q-1, Q-6, Q-7): „25 Mutanten“ (es waren 23), „37
  Arbeitskarten“ (36; #77 war verschoben, nicht erledigt) und „2 offene [K]“ (3; F-361 kam im selben Recap dazu) standen
  in Commit, Archiv und Recap. Zahl unmittelbar vor dem Schreiben mit dem Prüfbefehl erheben (`grep -c`, `jq … | length`,
  `schulden-grenze.mjs`), nicht aus der Erinnerung an einen früheren Lauf.
- **Eine Testaussage in einem PR-Text braucht je Commit einen Beleg** (Q-11). „Tested on KDE Plasma with outputs at
  integer and fractional scales“ galt für den Patch auf v0.10.3 im täglichen Gebrauch, nicht für die von Hand auf Gio
  `main` umgesetzte Serie und nicht für das Zeigerbild (F-123-Echttest nie gefahren). Vor dem Einreichen jede Aussage
  im Text gegen die Akte halten; offene Andi-Tests einer geschlossenen Karte auf eine offene Karte umhängen.
- **Rote Prüfvorlagen offener Findings liegen nur einmal** (Q-3): unter `tmp/` gitignoriert, auf dem Laptop. Beim
  Kartenstart als Erstes in Tests übernehmen; `tmp/sprint10/verify5`, `kritiker`, `k154`, `gio-einreichung` erst
  räumen, wenn die zugehörigen Karten erledigt sind.
- **Wer eine Karte in einen neuen Sprint legt, zieht Titel, Beschreibung und agentContext nach** (Q-9): #77 hieß noch
  „… erwägen“, obwohl ADR-0029 akzeptiert war; die Entscheidung stand nur in Kommentaren, die ein Sub-Agent nicht sieht.
- **Nach jedem Commit hinter dem ▶-Kommentar diesen erneuern** (Q-8); er nennt Hash und Stand, die sonst veralten.
- **Eine Sperre per Hook schützt nur vor Versehen** (Q-13, F-376): Schreibende `gh`-Befehle brauchen Andis Freigabe
  (CLAUDE.md §Repos und Remotes); die eigentliche Grenze ist, dass `gh` im Normalfall gar nicht angemeldet ist.
- **Tag-Nachricht aus dem README-Satz der Version bilden** (Q-16): v0.5.0 trägt nur „Schnapp 0.5.0 (Sprint 10)“, v0.1.0
  bis v0.4.0 nennen den Inhalt. Ein Tag lässt sich nicht ohne Force nachbessern.

## Sprint 11, erste Sitzung (22.11.2026)

- **Nach jedem Push den CI-Lauf ansehen, nicht erst am Sprint-Ende** (F-380): Der neue `-race`-Schritt (F-368) war ab
  827c9c0 sechs Pushes lang rot, ohne dass es auffiel. Status über die öffentliche API
  (`api.github.com/repos/<owner>/<repo>/actions/runs`, ohne Anmeldung); die Annotation sagt nur „exit code 1“, das
  Job-Log liefert die API nur angemeldet (403). Das Log steht ohne Anmeldung auf der öffentlichen Job-Seite
  (`github.com/<owner>/<repo>/actions/runs/<run>/job/<job>`), lesbar über Andis Chrome (nur lesen, Tab danach zu).
- **`NumGoroutine` direkt nach einem `<-fertig` zählt die Goroutine noch mit**, wenn sie mit `defer close(fertig)`
  endet: Sie lebt nach dem Signal noch einen Augenblick. Lokal fällt das nie auf, auf dem CI-Rechner mit `-race` schon.
  Kurzes Nachlauffenster (Abfrage bis 20 ms) und Gegenprobe ohne das Warten.
- **Tests, die ein Ergebnis-Struct als Ganzes vergleichen** (`erg != (ui.Gespeichert{})`, 28 Stellen), brechen bei
  jedem neuen Feld. Eine Zusatzangabe, die nur ein Aufrufer braucht (Pfad für die Rettungskopie), geht als Rückruf
  (`speichernMitNachher`), nicht als Feld.
- **Parallel arbeiten mit Worktree-Agenten trägt**, wenn die Konfliktprüfung vorher stimmt: Haiku (#160, #162),
  Sonnet (#151/#161, #159, #165) und Fable-Verify liefen neben der eigenen Arbeit; übernommen per Cherry-Pick, danach
  `git cherry` (nur „-“) und Worktree samt Zweig weg. Volle Testkette erst im Hauptbaum nach allen Cherry-Picks.
- **Verify-Reste derselben Karte sofort beheben** statt neue Karten: V6-1 bis V6-5 lagen alle in der Datei, die die
  Karte ohnehin änderte; als ein Finding (F-378) mit Hash geführt, Prüfer-Tests ins Repo übernommen.
- **Mutationsprobe ist jetzt ein Go-Werkzeug** (`scripts/mutanten`, F-371): arbeitet in einer Kopie unter
  `tmp/mutanten/`, nie im Arbeitsbaum. Nach Umbauten an `internal/ui/editor.go` zuerst `-trocken`: Muster, die nicht
  mehr genau einmal vorkommen, an die neue Stelle ziehen, Absicht beibehalten.
- **Sonnet-Agenten setzen trotz Verbot Heredocs ab** (zweimal in dieser Sitzung, folgenlos) — im Bericht nach
  „Heredoc“ suchen und Diffs lesen; dasselbe gilt für eigene Einzeiler (`python3 - <<` ist auch ein Heredoc).
- **Was eine Meldung zusagt, muss der Code halten** (Verify 7, V7-1): „kept for 30 days“ stand in der Statusleiste,
  aber das Schließen ohne Änderung löschte die Kopie und die erste neue überschrieb sie. Bei jeder Zusage in einem
  Oberflächentext den Weg suchen, der sie bricht (gleicher Dateiname, Aufräumen beim Schließen).
- **„Ruht während X“ braucht eine Obergrenze** (V7-2, V7-7): Eine Bündelung, die bei Zug oder Speichern einfach
  aussetzt, lässt eine fertige Änderung beliebig lange ungesichert. Lieber vor dem Ereignis sofort sichern.
- **Jede Stelle, die eine Meldung löscht, ist ein Weg, eine haltende Meldung zu verlieren** (Q-1): `e.meldung =
  canvas.Meldung{}` beim Export-Start lag neben allen geschützten Wegen. Bei einer Schutzregel nach allen Schreibern des
  Felds suchen (`grep 'e.meldung ='`), nicht nur nach `melde(`.
- **Backticks in einem doppelt gequoteten Einzeiler führt die Shell aus** (22.11., eigener Fehler, folgenlos):
  Markdown mit Code-Spannen nie über `python3 -c "…"` schreiben, sondern mit dem Write- oder Edit-Werkzeug oder aus einer
  Skriptdatei unter `tmp/`.
- **Ein Prüfwerkzeug prüft zuerst seine Ausgangslage** (Q-3): Ohne grünen Lauf ohne Mutation gilt jeder Mutant als
  getötet.

## Sprint 11, zweite Sitzung (22.11.2026)

- **Ein Test-Auslöser am ersten Pixelzugriff wackelt, sobald jemand das Bild nebenläufig liest** (CI-Rot zu e9b4cef,
  5ff47d0): Die Vorschau-Goroutine (F-310) las `sichtbar` mitunter vor dem Lesen der Altdatei. Zeitpunkte im Ablauf
  des Speicherns über `saveprogress.SetzeHaken` auf eine Marke legen, nicht über Seiteneffekte eines Datenzugriffs.
- **Verdrahtung in der Gio-Schleife ist ohne Fenster prüfbar, wenn sie in einer Methode steht** (F-385): `neuerEditor`
  und `nachEreignis` herausgelöst, dann trugen Tests die Mutanten „Aufruf fehlt“. Eine Zeile mitten in `laufen()`
  oder `Editor()` erreicht nur der virtuelle KWin.
- **Speicherbefunde messen statt rechnen** (F-361): `TotalAlloc` mit abgeschaltetem GC um den Dekoder; ein von Hand
  gebautes JPEG (nur DC-Scan, Koeffizienten 0) braucht wenige Bytes je Block. Die Schätzung im Code dann gegen dieselbe
  Messung im Test halten (Spiel 2 % + 64 KiB), sonst überleben Mutanten am Rechenweg.
- **Ein Befehl mit Platzhalter geht nicht an den Browser** (22.11., eigener Fehler, folgenlos): Eine URL mit `RUNID`
  statt der Nummer wurde aufgerufen. Werte erst holen, dann einsetzen.
- **Eine Schutzprüfung fällt geschlossen aus** (F-389, Kritiker A): Kann der eigene Leser die Eingabe nicht deuten,
  die Bibliothek dahinter aber schon, muss die Prüfung mit dem ungünstigsten Fall rechnen, nicht durchwinken. Gegenprobe:
  „Was macht der nachgelagerte Dekoder mit dem, was mein Leser ablehnt?“ — Go überspringt Fremdbytes vor Markern.
- **Probe-Skripte schützen sich selbst** (F-390): Ein Skript, das nur in einer Sandbox laufen darf, prüft die Sandbox
  (`PROBE_INNEN`, HOME und XDG unter `tmp/probe`) vor dem ersten Schreiben, trägt kein Ausführbit und fällt ein Urteil
  mit Exit-Code statt nur `ls`-Ausgaben.
- **Nach jeder Übernahme die Trockenprobe über alle Mutantengruppen** (K14/K20 nach F-391): Eine Änderung für eine
  Gruppe verschiebt Muster einer anderen; die CI prüft `-trocken` über alle und wäre rot geworden.
- **Erwartete Werte gegen die Referenz prüfen, nicht gegen das Gedächtnis** (brand/werkzeug, QB-4): Ein eigener
  Testwert widersprach dem Code; fontTools selbst gab dem Code recht (SVGPathPen merkt „M“ bis zum nächsten Befehl).
- **Kritiker aus anderer Familie lohnen sich auch nach eigenen Mutationsproben** (Sitzungs-QA 22.11.): Die eigene
  Gruppe `fileformat-jpeg` war 9/9 rot und F-361 trotzdem mit einem Byte umgehbar — Mutanten prüfen die Tests gegen den
  Code, nicht den Code gegen die Wirklichkeit.

## Sprint 11, dritte Sitzung (22.11.2026, Karten #169, #43, #28, #172)

- **Eine Ansicht nach dem Zuschnitt ist ein verschobener Ausschnitt der Vollansicht** (F-386, ADR-0023 Nachtrag 5):
  Streifen vor dem Zuschnittsanfang verschieben nur. Statt eines zweiten Koordinatensystems reicht ein Versatz
  (`VollVersatz`) und eine größere Bildfläche; ein Zufallstest über Zuschnitt und Streifen (auch Kanten mitten im
  Streifen) belegt die Gleichung, bevor die Oberfläche darauf baut.
- **Neue Griffe verschieben den Sinn alter Tests** (F-386): Fünf Tests zogen einen „neuen Rahmen“ ab der Bildecke —
  genau dort sitzt jetzt der Griff. Nicht die Tests „reparieren“, bis sie grün sind, sondern jeden Fall auf die neue
  Regel umschreiben und den alten Sinn mit einem Griff-Zug abdecken.
- **Der virtuelle KWin ist das echte KWin**: `kwin_wayland --virtual` hat dieselben Protokolle. Den Rückfall ohne
  Halter erzwingt eine geerbte Verbindung (`WAYLAND_SOCKET`, kleiner Python-Starter unter `tmp/`, nicht im Repo); so
  ließ sich F-392 bis auf Klipper vorab prüfen. Was nur der echte Desktop hat (Klipper, echte Monitore, Portal), bleibt
  Andis Handprobe.
- **`strings` findet keine Texte mit Umlauten**: Es sucht nur ASCII-Folgen. Für einen Nachweis im Programm
  `grep -a -c` mit einem ASCII-Stück des Texts.
- **Ein Diagnosebefehl gehört vor die Handprobe, nicht danach**: Ohne Zeile für `cancelled` hätte die Handprobe F-392
  nur „Warnung ja/nein“ geliefert, nicht wann KWin meldet. Nach dem Ergänzen das Probe-Programm neu bauen.
- **Eigene Abweichungen dieser Sitzung** (folgenlos, als Erinnerung): `rm -f schnapp` mit relativem Pfad im
  Projektordner (gelöscht war womöglich ein altes, gebautes Programm); Commit-Nachrichten per Heredoc statt per Datei;
  Register per Python-Splice statt mit `register-schreiben.mjs`; Karte #43 erst nach Arbeitsbeginn übernommen;
  Probe-Skript mit Ausführbit angelegt (F-390).
- **Sitzungs-QA 22.11. abends (Kritiker Fable, F-394 bis F-405):** Esc setzte das Werkzeug an `SetzeWerkzeug` vorbei
  — jede Zustandsumschaltung, die an einem Werkzeug hängt, braucht genau einen Weg (`grep '\.Werkzeug = '`). Ein neuer
  Schalter wie `--export=ZIEL DATEI` braucht den Fall „Ziel ist die Quelle“ (`os.SameFile`, auch Symlink/Hardlink).
- **Ein Mutant streicht eine Prüfung mit `if false && …`, nicht durch Löschen**: Sonst bleiben Variablen unbenutzt,
  der Bau bricht, und das Werkzeug meldet FEHLER statt ROT.
- **Eine Probe darf nicht von Resten früherer Läufe leben** (F-403): Jede Probe schreibt ihre `settings.ini` selbst
  und hat eine Positivkontrolle für jede „bleibt gleich“-Prüfung.
- **Öffentliche Doku verweist nicht auf `tmp/`** (F-404): Ein Referenzbild für einen ADR gehört nach
  `docs/adr/bilder/`, sonst existiert die Vorgabe nur lokal.
- **Sammelbefehle mit `git commit`/`git push` und `aboard-op` in einer Kette lehnt die Rechteprüfung ab**: Schritte
  einzeln ausführen.

## Sprint 11 Abschluss und Sprint 12, erste Sitzung (22.11.2026 abends, Karten #96, #176, #179, #183)

- **Worktree-Agenten starten auf `origin/main`, nicht auf dem lokalen HEAD:** Zwei Agenten bekamen den vorletzten
  Commit, weil der jüngste noch nicht gepusht war. Vor jedem Worktree-Agenten pushen, die erwartete Basis in den
  Prompt schreiben und `git log --oneline -1` prüfen lassen. Gesperrte Worktrees nach dem Lauf mit
  `git worktree unlock`, dann `remove --force`; das Material unter `tmp/` vorher in den Hauptbaum kopieren.
- **Muster für Andi aus dem echten Renderer, ohne den Baum zu berühren:** eine Wegwerf-Testdatei unter `tmp/…`
  per `go test -overlay <json> ./internal/render -run …` einblenden; sie sieht Paketinterna, Schriften
  (`golang.org/x/image/font/gofont`) und `document`. Namen mit Präfix (`mu…`), sonst kollidieren sie mit dem Paket.
  So entstanden Oberflächen-, Ecken- und Naht-Muster (`tmp/sprint12/muster/`) und ein fairer Vergleich A/B.
- **Fragen an Andi nur mit Bild:** „Wie nehme ich das ab?“ — eine Gestaltungsfrage ohne Musterbild ist nicht
  beantwortbar. Je Frage ein Bild mit Pfad an der Karte, die Frage auf dem Bild selbst.
- **Fix-Commits zu Kritiker-Befunden tragen das Kritiker-Modell im Trailer** (F-435): Der Fix-Prompt gibt die
  Trailer-Zeilen wörtlich vor; nachträglich umschreiben hieße Force-Push.
- **Register per Einzeiler ändern, dann `register-schreiben.mjs pruefe --gegen-git HEAD`:** `einfuege-nach` mit
  `--erwarte-aenderung` scheitert, wenn die Änderungen schon vorher im Arbeitsbaum stehen (Mengenprobe gegen die
  Datei, nicht gegen git). „Rest …“ in einer Statuszelle liest der Abgleich als offen — „Folgebefund F-…“ schreiben.
- **Agenten brechen das Heredoc-Verbot trotz Prompt** (leere oder Python-Heredocs für eigene Dateien): im Bericht
  ausdrücklich nachsehen; der Prompt nennt das Write-Werkzeug als erlaubten Weg.
- **Durchsicht ändert Bildpfade:** Sobald `render.Bild` Alpha liefert, jeden Ausgang prüfen (PNG, Zwischenablage,
  JPEG auf Weiß, Vorschau vormultipliziert mitteln, SVG-Maske) — ein Spalt mit Alpha 0 ist sonst je nach Ausgang
  schwarz oder weiß.
- **Nebenläufige Ketten: Zustand, der beim Aufruf gesetzt und erst im Auftrag gelesen wird, ist ein Rückschritt-Muster**
  (F-446 → F-456): Die Nacharbeit zu einem Befund baute genau diese Klasse an anderer Stelle neu ein; erst ein zweiter
  Verify-Lauf fand sie. Jeder Auftrag liest den Stand der Kette oder einen mitgegebenen Wert, nie das Feld, das der
  Aufrufer gerade umsetzt — und der Verify-Prompt fragt danach ausdrücklich.
- **Overlay-Gegenproben, die ganze Dateien ersetzen, veralten mit dem Code:** Ein „FAIL“ nach einer Änderung kann ein
  Baufehler sein und belegt dann nichts. Verbindlich sind Mutanten im Mutanten-Werkzeug (`if false &&`), die an der
  aktuellen Zeile hängen.

- **Protokoll-Spezifikationen vor der Umsetzung frisch lesen** (Karte #173): Die MCP-Revision 2026-07-28 hat den
  `initialize`-Handshake abgeschafft (`server/discover`, `_meta` je Anfrage). Aus dem Gedächtnis gebaut, hätte der
  Server nur die Altform gesprochen. Quelle in `knowledge/sources/`, beide Epochen getestet.
- **Probe-Skripte prüfen JSON nicht über die Feldreihenfolge und Oberflächentexte nicht wörtlich:** Go schreibt
  `content` vor `isError`, und der virtuelle KWin läuft in der Systemsprache (deutscher Benachrichtigungstitel).
  Muster je Feld einzeln prüfen (`urteil` in `scripts/drehbuecher/agenten-mcp.sh`).
- **Ein Werkzeug, das bei EOF auf stdin seine laufende Anfrage abbricht, braucht im Probe-Skript offenes stdin:**
  `{ printf …; sleep N; } | schnapp mcp`, sonst endet jede lange Anfrage als „Cancelled“.
- **Benachrichtigungen im virtuellen KWin:** Der private D-Bus hat keinen Dienst; `scripts/fake-notifications`
  stellt ihn mit eigener Zeitgrenze, so prüft der Lauf auch die echte D-Bus-Signatur von `Notify`.
- **Eine Anzeige „wieder X“ braucht den Auslöser der Änderung, nicht nur einen Zähler** (F-472): Ein Zähler erzählte in
  drei Lagen die falsche Geschichte („anderes Fenster hat losgelassen“ nach Speichern als andere Datei, bei `aus`).
- **Einmal nach festem Abstand wecken ist eine Annahme über die Dauer der Kette** (F-474): im Takt bis zu einer Grenze
  wecken.
- **Nach jedem Umbau einer Produktzeile `-trocken` fahren:** Vier Mutanten-Muster (M5, M12b, T5, Q5) waren durch die
  Nacharbeit ungültig; das Werkzeug lehnt seit F-478 auch unbekannte Schlüssel und ungültige `timeout` ab.
- **Sicherheitsgrenzen eines Servers, den ein Agent startet, hängen nie an dessen Umgebung** (F-461): `HOME` und
  `XDG_*` setzt der Client; Einwilligung und Ablageort kommen aus dem Heim der Benutzerdatenbank.
- **Mutanten eines Kritikers können Dateien in den Quellbaum schreiben**, wenn ein Test relative Pfade nutzt und die
  Prüfung mutiert ist (`rel.png`, F-471): Tests mit relativen Pfaden laufen in `t.Chdir(t.TempDir())`.
- **Ein Dialog-Kind testet man, indem `TestMain` das Testprogramm selbst als Kind spielen lässt** (Umgebungsvariable,
  Naht `kindProgramm`, Karte #203): ohne Wayland, ohne Tracing.
- **Pipe-Tests gegen einen Zeilen-Server:** Kehrt das Schreiben der übernächsten Zeile zurück, ist die vorletzte
  verarbeitet — das ersetzt Wartezeiten; EOF erst nach der Antwort, sonst bricht der Server den Aufruf ab.
- **Attrappen in Tests bekommen eine eigene Ausweichzeit:** Ein Mutant, der einen Test hängen lässt, lieferte sonst
  FEHLER statt ROT (seit F-478 eigener Status HÄNGT).

## Sprint 12, zweite Sitzung (23.11.2026, Karten #205, #206, #207)

- **Ein Sicherheitsnetz hinter dem eigentlichen Schutz verdeckt dessen Mutanten** (M41, F-483): Seit der Server eine
  nach dem Abbruch geschriebene Datei wieder entfernt, überlebte der Mutant, der die Prüfung *vor* dem Schreiben
  strich. Der Test muss den Schreibversuch selbst beobachten (Naht), nicht nur das Ergebnis im Dateisystem.
- **Unix-Sockets in Tests nie unter `t.TempDir()` mit absolutem Pfad:** Im Mutantenlauf ist `TMPDIR` lang, der Pfad
  sprengt die 108 Zeichen von `sun_path` („bind: invalid argument“). Relativ in `t.Chdir(t.TempDir())`.
- **Den Dialog im Probelauf vor dem Urteil sichtbar machen** (F-491): Nach der Sitzungsbindung scheiterte das Kind an der
  Probe-Sperre (absoluter `WAYLAND_DISPLAY`); D und F („Esc lehnt ab“, „Tastatur erlaubt nicht“) waren trotzdem grün,
  weil auch ein gescheitertes Kind „nicht erlaubt“ heißt. Erst E (Erlauben) fiel. Ablehnungs-Proben brauchen einen
  Beleg, dass der Dialog da war (Diagnosezeile `[bestaetigen] erstes Bild`, Foto).
- **Zeitkritische Drehbuch-Schritte am Ereignis ausrichten, nicht an einer Wartezeit:** Teil G klickt, sobald das Kind
  sein erstes Bild meldet, und zählt nur als bestanden, wenn der Dialog ein Drücken *in* der Sperre meldet — sonst
  „nicht aussagekräftig“ statt still grün.
- **Agenten-Fehlertexte nicht über die Oberflächen-Übersetzung führen** (F-492): `nutzerFehler` übersetzt; was an einen
  Agenten geht, braucht eigene englische Sätze ohne Pfade (`agentGrund`).
- **Worktree eines Agenten mit eigenem HOME lässt sich nicht entfernen,** wenn darin ein Go-Modulcache liegt (Go legt ihn schreibgeschützt an): erst `GOMODCACHE=<voller Pfad> go clean -modcache`, dann `git worktree remove --force`.
- **Agenten setzen trotz Verbot leere Heredocs ab** (vier von fünf Berichten am 23.11.); harmlos, aber im Bericht nachsehen. Einmal lag dadurch eine leere Datei im Worktree-Wurzelordner.
- **Der virtuelle KWin ist nicht die echte Plasma-Sitzung** (F-500): `probe.sh` startet `kwin_wayland --virtual` ohne
  `kwin_wayland_wrapper`. Eine Prüfung, die am Prozess hinter dem Wayland-Socket hängt, bestand jede Probe und lehnte
  jede echte Sitzung ab. Was an Prozess- oder Socket-Struktur hängt, braucht eine Gegenprobe in der echten Sitzung
  (lesend: verbinden ohne Byte, Bus-Abfrage) — der Kritiker hat sie gemacht, nicht die Umsetzung.
- **Einen Pfad nicht zweimal auflösen:** Wer einen Socket prüft und dann einem Kind den Pfad gibt, prüft etwas anderes,
  als das Kind benutzt (`..`, Symlink, Umhängen, F-501). Die geprüfte Verbindung vererben (`WAYLAND_SOCKET`).
- **Eine Tafel über der Leinwand braucht dieselbe Tastensperre wie das Menü** (F-508): sonst wirken Entf und
  Werkzeugbuchstaben unsichtbar dahinter.
- **Kritiker-Proben, die Formeln nachrechnen, bleiben nach dem Fix rot bzw. grün wie vorher** — sie messen das alte
  Layout. Nach der Nacharbeit mit einer Sichtprobe oder einem Test gegen den echten Code prüfen.


## Drehbücher nach der neuen Oberfläche (Karte #210, 23.11.2026)

- **Pfeiltasten im Menü überspringen graue Einträge.** Wer im Drehbuch mit „Runter“ zählt, prüft die Reihenfolge im
  Foto; zwei Runter statt einem löschten den Text (`rueckfall-menue-tastatur.txt`).
- **Ein Knopf-Klick ohne Zeiger beweist nur etwas an einem Knopf, der noch nicht aktiv ist** (Stauchen war schon
  gewählt; jetzt Verpixeln).
- **4K-Drehbücher im Race-Build brauchen `--ende 90`**, sonst beendet `probe.sh` Schnapp nach 5 s mitten im Speichern.
- **Kopfkommentare gegen das Foto halten:** `rueckfall-schwaerzen.txt` behauptete „4 px → schwarz“; tatsächlich lehnt
  der Editor unter `MinObjekt` ab und meldet „zu klein“.
- **Gio nimmt die Tab-Reihenfolge aus der Anmeldung der Klickflächen im Bild,** nicht aus der Zeichenreihenfolge —
  Felder von rechts legen, Klickflächen von links anmelden geht ohne Layoutänderung. Im Test bewegt
  `key.Event{Name: key.NameTab}` den Fokus nicht, nur `MoveFocus(key.FocusForward)` (Karte #213).
- **Ein Zustandswechsel und eine Taste im selben Bild sehen denselben Gio-Fokus:** Pfeil rechts wechselt das Menü,
  Enter wertet danach noch den alten Fokus-Index aus. Was im selben Bild auf dem Fokus aufbaut, braucht eine
  „gerade gewechselt“-Marke (`menue.gewechselt`, F-512).
- **Gios Strich (`clip.Stroke`) kennt nur runde Ecken.** Spitze Ecken im Editor gehen nur über gefüllte Flächen
  (`document.EckigerRahmen`, F-498).
- **Ein Test, der die gerade zu ändernde Eigenschaft festschreibt, wird nicht gelöscht,** sondern bekommt die
  Voraussetzung der alten Eigenschaft (`TestKastenEckeRund` jetzt mit Radius 6).
- **API-Abbrüche (529) treffen Agenten kurz vor dem Commit:** Beim Fortsetzen zuerst committen lassen, dann prüfen
  und berichten (Karte #211, zwei Abbrüche).
- **Nach jeder Übernahme den Mutanten-Trockenlauf fahren, nicht nur `go test`** (`cd scripts/mutanten && go run . -wurzel ../.. -trocken`):
  #213 änderte den Code unter O6/O7, die Muster fanden nichts mehr, und die CI war von 93ae780 bis 4ce56c3 rot. Die
  Orchestrator-Prüfkette ist die CI-Kette (`.github/workflows/`), auch `go test -race ./internal/...`.
- **Vor einer Umbenennung `git grep` auch über `scripts/mutanten/*.json`, `draw/` und `docs/format.md`** — Mutanten-Muster
  tragen Bezeichner als Text (Karte #182).
- **Gleichfarbige Halbtransparenzen lassen sich in überlappungsfreie Stücke mit zusammengesetzter Deckkraft
  (1 − Π(1 − aᵢ)) umrechnen;** gleich breite Stücke teilen dann einen SVG-Pfad per `<use>` (F-422: Abriss-Naht +557 kB
  → +85 kB).
- **Chromium/Aboard: leere Board-Seite ohne Konsolenmeldung** kam von gespeicherten Ordner-Handles, deren
  `queryPermission` nie antwortete (alle 25, auch lokale; frisch gewählter Ordner ging). Abhilfe: IndexedDB
  `aboard-handles` gezielt entfernen, Ordner neu wählen; hält über Neustart (23.11.2026, aBoard F-3106/#1179).
- **Messen vor Optimieren, und den Benchmark über alle Grenzen mitlaufen lassen** (Karte #212): Der Verdacht
  „Rasterkern“ war falsch, teuer waren das wiederholte Pfad-Rastern gleicher Nähte (gemerkte Masken lösen es) und
  das Mischen der Randpixel. Eine verallgemeinerte Viererschleife machte `BenchmarkNaehteAlleGrenzen` von 14 s auf
  21,6 s langsamer, weil der Schnellpfad „volle Deckung, deckende Quelle“ wegfiel.
- **Ein Cache über Pfadkoordinaten ist nur bitgleich, wenn der Schlüssel vollständig verglichen wird** (Hash nur zur
  Vorsortierung). Eine Maske in Spaltenstreifen abspielen ist bitgleich; eine Füllung in Kacheln rastern nicht
  (float32-Summen im Rasterkern).
- **~~Gio mischt halbdurchsichtig linear~~ — überholt seit 24.11.2026** (ADR-0020 Nachtrag 14, F-520): Das gepatchte
  Gio mischt im sRGB-Raum wie `render`. Vorrastern für Farbgleichheit ist nicht mehr nötig (die Nähte bleiben
  vorgerastert, F-407). Deckkräfte der Oberfläche gelten jetzt als Anteil der Zahlenwerte: 60 % Dunkel ist `0x99`, nicht
  mehr „deckender, weil Gio linear mischt“.

## Sitzungs-QA 23.11.2026 nachmittags (Kritiker A/B, Fable)

- **Nach einer Übernahme die berührten Mutanten-Gruppen scharf fahren, nicht nur trocken:** O2 endete seit b2bb31e
  scharf mit Panik („kein FAIL-Name“) statt ROT; der Trockenlauf der CI sieht das nicht. Ein Panik-FEHLER ohne
  Testnamen ist meist ein nil-Rückruf in einer Hintergrund-Goroutine — der Testlauf-Helfer braucht Attrappen.
- **Herausgelöste Teilfunktionen getestet heißt nicht Verdrahtung getestet:** Nach F-407 waren `KantenOhneSchatten`,
  `kantenBildStand` und `fuehreNahtAblaufAus` geprüft, aber `bildNeu`/`leinwand` riefen sie ungeprüft auf (Q2/Q3,
  E14 bis E17). Den Bau ohne Gio herauslösen (`leinwandBild`, `bildPruefen`) und die Entscheidung testen.
- **Kritiker-Worktrees ohne Änderung verschwinden sofort beim Ende des Agenten** — Belege unter `tmp/` sind dann weg.
  Zusatztests und Mutationsmuster gehören wörtlich in den Bericht (beide Kritiker haben es so gemacht); der
  Orchestrator schreibt die Muster aus dem Bericht nach `tmp/<sprint>/qa-…/`.
- **Teilüberdeckung halbdurchsichtiger Rechtecke zeigt sich nur mit halben Pixeln:** Die 16-Bit-Maske klemmt
  Überlappung bei voller Deckung weg; ein Test auf doppelte Mischung braucht Koordinaten auf .5.
- **Mutanten, die eine Variable unbenutzt lassen, bauen nicht** (`declared and not used` → FEHLER): im Muster
  `_ = x` mitschreiben (L5, M32).

## CI zu e08a477 (23.11.2026 abends, F-527)

- **Ein Test, der stdin nach einem Ereignis schließt, muss auf die erwartete Antwort warten, nicht auf das Ereignis.**
  Der Server darf ein EOF vor dem Abholen des Werkzeug-Endes vertragsgemäß als Ende nehmen; lokal 300× grün, in der CI
  unter `-race` rot. Nachstellen gelang erst mit einer erzwungenen Pause im Test-Werkzeug (Fenster vergrößern statt
  Wiederholungen zählen).
- **Testhilfen mit träge angelegtem Schloss sind selbst ein Datenrennen** (`if p.mu == nil { p.mu = … }`). Ein
  `sync.Mutex` als Nullwert braucht keine Anlage. Aufgefallen erst, als der Test den Puffer während des Laufs las.

## Rechte Leiste (Karte #187 b, 23.11.2026)

- **Eine neue, einklappbare Leiste verschiebt die Leinwand aller Drehbücher.** Statt 17 Drehbücher neu auszumessen,
  klappen sie die Leiste am Anfang per Taste ein (Strg+Umschalt+B); damit gilt die alte Lage, und ihr Prüfgegenstand
  bleibt derselbe. Die neue Leiste bekommt eigene Drehbücher. Gegenprobe: alle Drehbücher mit Testbild gefahren, Fotos
  der lagerempfindlichen (Schwärzen, Stauchen, Kantenform) angesehen.
- **Neue Aufklapplisten über die vorhandene Menü-Mechanik führen** (eine Nummer hinter den Menüs statt eines zweiten
  Listensystems): Tastatur, Klick daneben und Sperre beim Speichern kommen mit, nur Lage, Rückgabe des Fokus und die
  Pfeile links/rechts brauchen eine Ausnahme.
- **Gio-Knöpfe nehmen beim Mausklick keinen Fokus** (`widget.Clickable`): Ein Klick auf eine Farbe während der
  Texteingabe lässt die Eingabe weiterlaufen. Vor einem Fokus-Umbau im Gio-Quelltext nachsehen statt vermuten.

## Sitzungs-QA 23.11.2026 spätnachmittags (Kritiker A/B, Fable)

- **Ein Fix, der etwas Sichtbares wegnimmt, braucht einen Rückweg für jeden Fehlerweg** (F-528): Das Schließen des
  vorigen Hinweises vor dem Dialog ließ einen Agenten den Hinweis seiner Aufnahme mit einem Fehlversuch verschwinden
  lassen. Erst nach dem letzten Ablehnungspunkt schließen und bei jedem späteren Fehler wiederherstellen.
- **Ein Echtlauf vor dem Fix belegt den Befund, nicht den Fix** (F-490 wieder offen): Nach dem Fix gehört derselbe
  Echtlauf wiederholt, bevor das Finding ins Archiv geht.
- **Skripte, die echte Einstellungen ändern, stellen nach jedem Teil zurück und hinterlassen eine Laufmarke**
  (F-529): Wartet ein Skript zwischen zwei Teilen auf Enter, steht die Erlaubnis sonst unbegrenzt offen; ein harter
  Abbruch hinterließe sie dauerhaft, und der nächste Lauf sicherte den veränderten Stand als „Original“.
- **Merker für eine Liste nur für diese Liste auswerten** (F-534): `listeAmFarbKnopf` galt auch für die Zoomliste.
- **Mutanten in `canvas`, deren Tests in `ui` liegen, brauchen `paket: ./internal/ui`**: Das Werkzeug fährt nur die
  Tests des genannten Pakets; sonst „überlebt“ der Mutant, obwohl ein Test ihn fängt.
- **Doppelter Schutz (UI-Sperre und canvas-Sperre) macht den Mutanten einer Schicht grün**: Einen Einzelmutanten der
  äußeren Schicht nicht als Lücke werten; geprüft wird die innere Schicht (wie F-307).
- **Ein Skript-Test mit eigenem `HOME` braucht `GOMODCACHE` und `GOCACHE` bei JEDEM Aufruf** (23.11.): Ein zweiter
  Aufruf ohne sie lud alle Module neu in den Sandkasten (schreibgeschützt, `rm` scheitert); Abräumen mit
  `GOMODCACHE=<voller Pfad> go clean -modcache`, dann `rm`. Billige Prüfungen (Symlink, Laufmarke) gehören vor den Bau.


## Farbwähler und Schrift (Karten #189, #190, 23.11.2026 abends)

- **Gio gibt ein Tastenereignis dem ersten passenden `gtx.Event`-Aufruf des Bildes** (Tastenereignisse tragen kein
  Ziel; maßgeblich ist die Reihenfolge der Aufrufe). Ein eigenes Eingabefeld holt Enter, Esc und die Rücktaste deshalb
  **vor** der allgemeinen Tastenauswertung ab (`feldTasten` vor `tasten`), sonst löscht die Rücktaste das gewählte
  Objekt. Getippter Text kommt unter Wayland getrennt als `EditEvent` an das fokussierte Ziel; die zugehörige Taste
  läuft trotzdem durch die Kürzel — Buchstaben-Kürzel müssen bei fokussiertem Feld ausdrücklich übergangen werden.
- **Tab fährt den Fokus nur, wenn kein Filter die Taste nimmt**: Ein Feld darf keinen Filter ohne Namen
  (`key.Filter{Focus: f}`) anmelden, sonst bleibt der Fokus im Feld stecken.
- **Im Test lässt sich `pointer.Drag` nicht einspeisen** (Gio-Router: Panik „unsupported pointer event type“); Ziehen
  ist `Move` mit gedrückter Taste, Gio macht daraus `Drag`. Ein Druck genau auf `Max` eines Rechtecks liegt außerhalb.
- **Gleiche Maße in Editor und Export gibt es nur mit demselben Satz** (#190): Der Gio-Shaper setzt mit eigenem Shaping,
  und `opentype.Face.Kern` skaliert die Unterschneidung nicht mit der Größe; bei fremden Schriften liefen Schild und
  Glyphen auseinander. Gemeinsam gilt jetzt `document.KernPaar` (GPOS, sonst kern, im Grad). Der Editor zeichnet
  Text deshalb aus den Glyphenumrissen derselben Datei (`internal/ui/textsatz.go`) mit denselben Orten wie der Renderer.
- **Systemschriften ohne fontconfig**: `sfnt.ParseReaderAt` liest nur Tabellenverzeichnis und Namen; auf dem
  Entwicklungsrechner 297 Familien in rund 0,6 s. Gios eigene Systemschrift-Suche (go-text/fontscan) legt einen Index
  im Cache an — deshalb `text.NoSystemFonts()` und eigene Suche (Kernprinzip 3).
- **Ein Testablauf kann einen Mutanten zufällig verdecken** (F189-6): Eine Beschriftungsfarbe, die fälschlich in die
  zuletzt benutzten Farben rutschte, wurde vom weiteren Ablauf wieder hinausgeschoben. Zwischenzustände prüfen, nicht
  nur das Endergebnis.
- **Im Auto-Modus lehnt die Freigabe ein rekursives Löschen von Ordnern mit Bildschirmfotos ab**: Solche Ordner löscht
  Andi selbst per `!`-Befehl (am 23.11. so geschehen); nicht wiederholt versuchen.

## Ebenen-Leiste (Karte #191, 23.11.2026 abends)

- **Ein `FocusCmd` wirkt nur auf ein Ziel, dessen `key.FocusFilter` Gio schon kennt.** Ein Feld, das erst in diesem Bild
  gezeichnet wird (Namensfeld beim Umbenennen), bekommt den Fokus deshalb erst im nächsten Bild, und zwar dort, wo seine
  Filter angemeldet werden (`feldTasten`, per `defer` nach dem Anmelden). Vorher liefert Gio dem frisch angemeldeten Ziel
  ein `FocusEvent{Focus: false}` — das darf nicht als „Fokus verloren“ gelten, sonst endet das Umbenennen sofort
  (`nameHatteFokus`).
- **Eine Deckkraft je Objekt ist Gruppendeckkraft**, nicht ein Faktor auf jede Farbe: sonst sind Pfeilspitze über dem
  Schaft und Schrift auf dem Schild dunkler. Renderer: Objekt in ein durchsichtiges Zwischenbild, dann mit einer Deckung
  einmischen (`render.ebene`); Gio: `paint.PushOpacity`. Prüfen an einer Stelle, wo sich zwei Teile überlagern.
- **Vorschauen verkleinern Striche bis zur Unsichtbarkeit**: in der Vorschau eine Mindestbreite in Vorschau-Pixeln
  setzen, nicht im Dokument.
- **Drehbuch-Koordinaten der Liste hängen an der Zahl der Zeilen** (Doppeln schiebt alles): Leiste per Tastatur bedienen,
  wo es geht, und Koordinaten aus dem Foto davor lesen.
- **Ein Zwischenbild für ein Objekt muss so groß sein wie das GEZEICHNETE, nicht wie die abgebildeten Grenzen**
  (F-583): Text und Nummer werden starr ab einem abgebildeten Anker gezeichnet; hinter einer Stauch-Naht liegt ihre Tinte
  weiter rechts/unten als `ZuAnsicht(Grenzen.Max)`. Prüfen mit „Tinte bei 100 % ⊆ Tinte bei 50 %“ auf gestauchtem Bild.
- **Platz in der Leiste: zuerst den größten Block einklappen, nicht Kleinkram weglassen** (F-586): Das Weglassen des
  Hinweises half in keiner geprüften Fensterhöhe; der überlebende Mutant zeigte, dass der Code tot war — entfernt.
- **Kritik-Worktrees ohne Commit räumt die Laufzeit selbst weg**: Testvorlagen der Kritik sind danach verloren. Im
  Prompt verlangen, dass jede belegende Testvorlage als Code-Block im Bericht steht.
- **`register-schreiben.mjs einfuege-nach`**: Anker muss eindeutig sein (bei gleichen Statusspalten das Zeilenende
  mehrerer Zeilen gleich → längeren Anker nehmen); endet der Anker am Zeilenende, beginnt `--neu` mit einem
  Zeilenumbruch; eine führende Leerzeile zerreißt die Tabelle (Abgleich Exit 2).
- **Bei Platzmangel nicht den meistgenutzten Block opfern** (Verify V23-2): Das erste Auto-Einklappen nahm die Farbe weg
  und sperrte den Farbwähler unter 690 dp aus; richtig ist, den seltener gebrauchten Abschnitt einzuklappen und einen
  Klick auf die Überschrift als Vorrang zu werten. Schwellen in dp mit `gtx.Dp(unit.Dp(a+b))` rechnen, nie
  `a*gtx.Dp(1)` (rundet 1,25 auf 1 und 1,5 auf 2).
- **`sfnt.Font.Bounds` rechnet in int32**: mit ppem = unitsPerEm läuft es bei großen Schriften über; festen ppem nehmen.

## Füllfarbe, `--annotate`, Einrasten, Glyphkosten (Karten #219, #202, #196, #224, 23.11.2026 nachts)

- **Speicherfunktion vor der ersten Änderung anlegen** (#202): `ablegenIn` merkt sich den Schwärzungsstand der gelesenen
  Datei beim Anlegen. Wer sie erst nach dem Anwenden der Schwärzungen baut, verliert die Warnung „Ausgangsdatei zeigt
  noch den Klartext“ — ein Test mit einer Datei von außen hat es gefangen.
- **`encoding/json` füllt `[2]float64` still auf** (`[1]` wird `[1, 0]`) und vergleicht Feldnamen ohne Groß-/
  Kleinschreibung; doppelte Schlüssel gewinnt der letzte. Strenge Eingaben brauchen eigenes `UnmarshalJSON` und eine
  Schlüsselprüfung über die Rohdaten.
- **Neuer Code darf alte Mutanten-Muster nicht verdoppeln**: `-trocken` meldet „Muster 2-mal gefunden“, wenn eine neue
  Funktion eine vorhandene Zeile wörtlich wiederholt (cmd-mcp M38, M66). Nach jedem größeren Commit `-trocken` fahren.
- **Ein „aktives Feld“ braucht eine einzige Quelle**: `Fuellbar()` (Werkzeug des Paars) und `Seitenleiste().Fuellung`
  (aktuelles Werkzeug) liefen auseinander; „Tauschen“ war bei Schwärzen an (Kritik #219 B-4).
- **Ganz durchsichtig ist ein Sonderfall der Farbwahl**: HSV von Alpha 0 ist Schwarz; Regler und Hex auf „Keine“ müssen
  sichtbar machen, Zuletzt-Farben nehmen Alpha 0 nicht auf.
- **Gio `gpu/headless` (EGL) läuft auf dem Arbeitsrechner** (#224): Editor-Zeichnen lässt sich ohne Fenster testen
  (`internal/ui/zeichnen_headless_test.go`, `EGL_PLATFORM=surfaceless`; `SCHNAPP_HEADLESS_PFLICHT=1` macht das Überspringen zum Fehler). Für F-520 und Hilfslinien nutzbar.
- **Alt beim Ziehen unter KDE**: Plasma 5 verschob Fenster mit Alt+Ziehen, Plasma 6 nimmt Meta als Voreinstellung — Alt
  erreicht Schnapp, solange niemand KWin umstellt (Annahme, ADR-0021 Nachtrag 12); der Menüschalter bleibt der Ausweg.
- **Agenten-Berichte sichern, bevor der Chat wechselt**: Kritiker ohne Commit verlieren ihren Worktree; Berichte gehören
  vor einem Chat-Wechsel nach `tmp/sprint12/berichte/` (gitignoriert) und die Übergabe nennt die Pfade. Langen Berichten
  vorbeugen: Ausführliches in eine Datei im Worktree, Antwort an den Orchestrator kurz.
- **Ein Sub-Agent kann von einem Sicherheitsfilter der API abgebrochen werden** (Sonnet, #224), auch bei harmloser
  Arbeit. Commit und Bericht waren schon da; nichts wiederholen, Lage im Bericht an Andi weitergeben.

## Nachlauf Sprint 12 (Karten #226, #227, #228, #225, #220, #197, #233, 23./24.11.2026 nachts)

- **Was nur während eines Zugs zu sehen ist, fotografiert das Drehbuch mit `druecke` … `foto` … `loslassen`** (F-599,
  `einrasten-196-halten.txt`). Alt loslassen wirkt mitten im Zug sofort, ohne Zeigerbewegung.
- **Ein vermuteter Hänger bei Signalen gehört mit echten Signalen im Kindprozess geprüft** (F-603): Die Nähte
  `meldeAn`/`meldeAb` ersetzen gerade das, worum es geht (`signal.Stop` stellt das Standardverhalten wieder her). Muster:
  `cmd/schnapp/beschriften_signal_kind_test.go` (Kind über Umgebungsvariable, Heim vom Elternprozess, Ende per
  `WaitStatus.Signal()`); die Gegenprobe ohne Abmelden muss hängen.
- **SKIP in der CI ist kein PASS**: Der headless-Zeichentest sprang im Runner, weil `libGLESv2.so.2` fehlte (Paket
  `libgles2`), obwohl EGL da war. Der Grund steht nur im Log mit `-v`; die Pflicht-Variable macht es zum Fehler (F-602).
- **Worktree-Agenten können nicht in den Hauptbaum schreiben** (Isolation): Berichte landen in ihrem Worktree unter
  `tmp/…` und müssen vor dem Abräumen herüberkopiert werden; im Prompt den Worktree-Pfad statt des Hauptbaums nennen.
- **Messungen nicht neben anderen Läufen**: Eine Zeitmessung parallel zu Tests oder Mutanten (#227) streut um 20 %;
  Zahlen für ein Versprechen nur in ruhiger Zeit, mehrfach (`-count 3`).
- **Grüne Sonde, falscher Fix** (#225, F-598): Die Sonde schickte ein einziges großes Radereignis; das echte Rad kommt in
  15-px-Stufen, und nach fünf Stufen lag ein Knopf unter dem Zeiger, der das Rad schluckte (Gio `hitTest`: eine
  Anmeldung in einem eigenen, sofort abgelegten Clip-Ausschnitt verliert gegen jeden undurchlässigen Bereich darüber).
  Erst die Sichtprobe im virtuellen KWin fand es. Eingaben im Test so zerlegen, wie das System sie liefert.
- **Ein globales `op.Offset` um einen gerollten Inhalt** hält Zeichnung, gemerkte Rahmen und Ereignislagen deckungsgleich;
  Fensterkoordinaten (Wachen über dem ganzen Fenster) müssen umgerechnet werden.
- **Gio setzt den Fokus eines Tags, das aus dem Bild verschwindet, ohne FocusEvent auf nil** (#220): Wer ihn halten will,
  merkt sich das Feld und prüft im Folgebild (`farbwaehler.hatteFokus`). Tab im Test als `input.SystemEvent` schicken und
  bei nicht behandeltem Ereignis `MoveFocus` rufen wie `app/window.go`; ein nacktes `key.Event` bewegt den Fokus nicht.
- **Ein Filter mit `Focus: tag` fängt eine Taste nur, solange dieses Tag den Fokus hat** — so bleibt Tab in Feldern der
  Leiste frei. Wer Tasten freigibt, prüft, wohin die nächsten Zeichen gehen (F-608).
- **Gio reicht ein Zeigerereignis an Ziele weiter, die im selben offenen `clip`-Scope davor angemeldet sind** (#197):
  Ein schwebendes Element über der Leinwand (Navigator) wird **nach** dem `Pop()` des Leinwand-Ausschnitts angemeldet,
  sonst erreicht der Druck auch die Werkzeuge. Test prüft, dass kein Objekt entsteht.
- **Ein Test „Klick zentriert“ ist leer, wenn die Ansicht vorher schon mittig stand**: Zielpunkt abseits der Mitte wählen.

## Sitzungs-QA und Aufräumen (24.11.2026 früh)

- **Ein Fix, den die Kritik „halb“ nennt, braucht eine zweite Prüfung** (F-609 → F-620): Das Budget zählte die Quelle,
  aber viele gleiche Lupen unter dem Budget bauten den Export trotzdem auf Gigabyte. Grenzen gehören an die Stelle, die
  den Speicher belegt (Export), nicht nur ans Rechenmodell.
- **Eine Meldung vor dem Beenden kann selbst blockieren** (QS-1): Wer beim zweiten Signal erst auf stderr schreibt und
  dann beendet, hängt an einer vollen Pipe. Meldung mit Frist (200 ms), Beenden unabhängig davon.
- **Mutanten, die Speicher fressen, früh abbrechen lassen**: Ein Mutant der Exportgrenze wollte 9 GiB belegen; der
  Test begrenzt jetzt selbst und bricht ab, bevor der Rechner leidet.
- **Worktree-Agenten mit eigenem HOME legen den Go-Modulcache schreibgeschützt in den Worktree**: HOME für go-Befehle
  nicht umsetzen; vor dem Abräumen `GOMODCACHE=<pfad> go clean -modcache`, sonst scheitert `git worktree remove`.
- **Prüfmuster F-1 trifft auch Bezeichner** (eine Testvariable mit dem Kürzel aus dem Muster, `-i`): Variablen in Tests so benennen, dass das Muster sauber bleibt.
- **Cherry-Pick-Konflikt am Ende eines ADR**: Zwei Stränge hängen Nachträge an dieselbe Stelle; beide behalten,
  Nachtragsnummern prüfen.
- **Wer eine Grundannahme umstellt, sucht ihre Spuren im ganzen Repo, nicht nur im Code** (Sitzungs-QA 24.11., F-635):
  Nach der Umstellung der Gio-Mischung auf sRGB standen „Gio mischt linear“ noch in einer Lehre, zwei Kommentaren und
  einem ADR, und auf Sicht abgestimmte Deckkräfte (Overlay, Einstellungstafel) waren falsch. Vor dem Commit `git grep -i`
  nach dem Stichwort über `internal`, `docs`, `knowledge`, `third_party/README.md`, und jede auf Sicht abgestimmte
  Konstante einmal ansehen.
- **Ein Agent auf alter Basis stimmt Werte auf den alten Stand ab**: Die Einstellungstafel entstand parallel zur
  sRGB-Umstellung und bekam eine „deckendere“ Abdunklung, die nach dem Zusammenführen zu dunkel war. Nach jedem
  Cherry-Pick, der eine Grundannahme kreuzt, die Werte des Agenten gegen den neuen Stand halten (Sichtprobe).
- **Ein überlebender Mutant an einer Zwischenstufe kann echt äquivalent sein**: Eine sRGB-Zwischenebene kodiert beim
  Schreiben und dekodiert beim Lesen; das hebt sich auf, nur die Enden einer Kette ändern das Bild (F-621). Erst die
  Umrechnung zu Ende denken, dann Tests nachschärfen.
- **Ein neues Kürzel oder ein neuer Menüeintrag ist erst fertig mit der Anleitung `docs/guide.md` und `docs/guide.de.md` (seit Karte #459; README en/de nur, wenn es die Übersicht dort berührt), Glossar, Vermerk im eingelösten
  Alt-ADR und den Zählern in CLAUDE.md** („Nachträge 2 bis N“, ADR-Spanne) — in der Sitzung vom 24.11. fehlte das für
  die Einstellungstafel und ADR-0018.
- **Regeln in CLAUDE.md nennen fremde Skripte mit Herkunft**: `install.sh` gibt es im Projekt und im Framework; eine
  Regel ohne Herkunft trifft das falsche Skript.
- **Mutanten-Muster nicht mit einem Tabulator-Escape direkt vor einem Wort beginnen**: Das Escape plus Wortanfang kann
  das Prüfmuster aus CLAUDE.local.md als Wort treffen (Fehlalarm in schnellstile.json); Muster ohne führenden Tabulator
  sind ebenso eindeutig.
- **Parallele Kritiker brauchen getrennte Probeorte**: Drei Kritiker liefen gleichzeitig nur lesend im Hauptbaum; jeder
  bekam `tmp/sprint12/kritik-<x>/` und blendete Probetests per `go test -overlay` ein, statt Dateien in Pakete zu legen.
  Kein `./...`-Build und kein `probe.sh` bei parallelen Kritikern.
- **Einstellungen mit Sicherheitsbezug müssen am Ort des Lesers geschrieben werden** (F-625): Der MCP-Server liest
  bewusst nie aus `XDG_*`; eine Tafel, die nach `XDG_CONFIG_HOME` schreibt, schaltet bei abweichender Umgebung die
  Agenten-Einwilligung nur scheinbar ab. Wer schreibt, nimmt den Ort dessen, der die Einstellung auswertet.

## Sprint 12, Sitzung 24.11. nachmittags (Karten #242, #241, #157, #248)

- **Eine Werkzeugoption, die nie geprüft wurde, wirkt womöglich nicht** (F-636): `probe.sh --skala` reichte
  `--scale` an `kwin_wayland --virtual` weiter, das die Option übergeht und die Skala aus
  `tmp/probe/home/.config/kwinoutputconfig.json` nimmt. Aufgefallen erst, als ein Foto „Skala 1.00“ meldete. Bei einer
  Probe die Messgröße im Ergebnis gegenlesen (Foto-Zeile, `preferred_scale` im `WAYLAND_DEBUG`), nicht nur den Aufruf.
- **WASM-Bausteine binden die Laufzeitfassung** (Karte #242): Das mit gogosseract gelieferte tesseract-WASM läuft nur
  bis wazero 1.7.3; ab 1.8 fehlt der Export `emscripten_stack_get_current`. Ein `go get …@latest` baut, scheitert aber
  erst zur Laufzeit; deshalb ein Test mit echter Erkennung im Modul, nicht nur `go build`.
- **Maintainer-Wünsche zu Form gehen vor eigene Gewohnheit** (Karte #157): Gio will keine Co-Authored-By-Trailer und
  keine Werkzeughinweise in Commits und Kommentaren, und kurze Kommentare. Die Offenlegung steht im PR-Text, nicht in
  jedem Commit.
- **Sitzungs-QA mit drei Kritikern nach drei Karten an einem Nachmittag** (F-640 bis F-666, 27 Befunde, keiner P0):
  Die Kritiker fanden genau dort Fehler, wo die eigenen Tests an der falschen Stelle prüften — `ocrHinweis` statt der
  gezeichneten Fußzeile (F-640), „Text ≠ englisch“ statt Sollwert je Fehlerwert (F-660), Wechsel ohne Sperren für
  Export, Texteingabe und Vorschau (F-651 bis F-654). Lehre: Tests gegen das prüfen, was der Nutzer sieht oder was auf
  der Platte landet, nicht gegen eine Zwischenfunktion; je neuer Zustandswechsel (Laden, Wechsel) eine Liste „was darf
  währenddessen nicht passieren“ mit je einem Test.
- **Agenten-Übernahmen formatieren und Muster prüfen** (#174 Teil 1): Ein Agent lieferte gofmt-fremde Dateien; nach jeder
  Übernahme `gofmt -l` über alle Pakete und danach den Mutanten-Trockenlauf, weil Ausrichtung Muster verschiebt.
- **Zwei parallele Fix-Agenten konfliktfrei:** Dateien vorher fest aufteilen (probe.sh nur bei einem), gemeinsame
  Dateien (README, CLAUDE.md, Register) nur der Orchestrator; `de.po`/`schnapp.pot` ließen sich per Cherry-Pick ohne
  Konflikt zusammenführen, danach `TestVorlage` ohne `-update` als Probe.

## Sitzung 24.11. abends (Karten #174 Teil 2, #249, #250, #254 bis #257, #217, F-672, Sitzungs-QA)

- **Echtlauf-Heim vorher mit einem Ladetest prüfen:** Ein Probe-Heim ohne `.config/user-dirs.dirs` hat als Bilderordner
  `Pictures`, `scripts/probelibrary` legt aber nach `Bilder` ab (wie `probe.sh`). Der Index zeigte dann auf Dateien,
  die Schnapp nicht findet; im Echtlauf „gingen nur die grün umrandeten auf“. Vor einem Echtlauf mit eigenem Heim die
  `user-dirs.dirs` anlegen und eine Probe-Datei per `--export` laden.
- **Echtläufe finden nie gerufene Funktionen:** `library.Abgleich` war getestet, aber im Programm nirgends aufgerufen
  (F-672). Beim Echtlauf einmal eine Datei außerhalb von Schnapp löschen/verschieben und die Oberfläche ansehen.
- **Register-Status nur aus dem Vokabular:** `widerlegt …` rotiert nie (findings-rotate meldet „HINSEHEN“); „behoben …
  (widerlegt durch Messung)“ schreiben.
- **`register-schreiben einfuege-nach`: Anker ohne Zeilenumbruch** (`printf '%s' "$(grep …)" > anker.txt`), sonst „Anker
  kommt nicht vor“.
- **aboard-op:** neue Karte per `card.upsert` braucht `card.id` (UUID selbst setzen); `--value @datei` liest keine
  Datei, Freitext über `--payload @datei.json` (`{"cardId","field","value"}`).
- **Testnotbremse bei hängenden Pfaden:** Ein Test, der prüft, dass etwas NICHT in der Ereignisschleife wartet, braucht
  eine Goroutine, die das Tor nach wenigen Sekunden öffnet; sonst hängt der Mutant bis zum Timeout (WR1: 242 s statt
  17 s).
- **Mutant überlebt → Testfall betritt den Zweig nicht:** W1 (Reihenfolge der Modi: der letzte gewann zufällig), BS2
  (Groß/Klein: Testwort ohne Großbuchstaben im Schlagwort). Testdaten so wählen, dass nur der richtige Code besteht.
- **Shell:** `cat > datei` ohne Eingabe blockiert den Aufruf bis zum Timeout; Dateien mit dem Write-Werkzeug anlegen.
- **Agenten-Worktree-Abgabe:** Bericht und Fotos vor `git worktree remove` in den Hauptbaum kopieren und mit
  `cmp`/`diff -rq` gegenprüfen; `git cherry main <branch>` muss nur „-“ zeigen, dann Branch löschen.
- **Lizenzprüfung eines eingebetteten WASM:** Quellpfade im Debug-Modul (`strings … | grep system/lib`, `ports/`)
  zeigen die Bestandteile; Meldungstexte im Release-Modul bestätigen sie. Gekürzte Lizenztexte sind kein Original.

- **Sitzungs-QA 24.11. abends (18 Befunde F-673 bis F-690, drei Fable-Kritiker):** Neue Funktionen öffnen alte
  Lücken: `SetzeSchlagworte` und `InPapierkorb` gab es schon, erst die Ansicht machte sie per Taste erreichbar —
  und damit fehlende Standvergleiche (F-673), Verweis-Ordner (F-675) und Prozesswettläufe (F-686). Lehre: Wird eine
  Bibliotheksfunktion neu von der Oberfläche gerufen, ihre Schutzregeln gegen `Speichern` halten (Standvergleich,
  `Relativ`, Sperre), nicht nur gegen ihre eigenen Tests.
- **Ein neuer Aufrufer macht eine harmlose Funktion gefährlich:** `Abgleich` war ungenutzt und deshalb harmlos; mit
  dem Aufruf bei jedem Start leerte eine nicht eingehängte Ablage den ganzen Index (F-685). Vor dem ersten Aufruf
  einer bisher toten Funktion fragen: was tut sie, wenn ihre Eingabe (Ordner, Datei, Netz) gerade fehlt?
- **Sperre der Ansicht über JEDEN Eingabeweg:** Klick gesperrt, aber F10 → Tab → Enter öffnete die Fußliste (F-674).
  Die Sperre gehört an die Stelle, die die Wirkung auslöst (`menueOeffne`), nicht an einen Eingabeweg.
- **`sed` mit Freitext:** Kommt im Ersatztext der Trenner vor (`/` in „Farb-/Zoom“, `#` in „Karte #259“), bricht
  `sed` ab, und `register-schreiben` schreibt nichts. Registerzeilen mit Freitext aus Python setzen.
- **`ohnePaketpraefix` entfernt alle Präfixe:** Ein Vergleich mit `err.Error()` des Fehlerwerts scheitert dann; beide
  Seiten gleich kürzen (F-678/fehlergruende).
- **Kritiker-Arbeitskopien und Probetests:** Kritiker legen Probetests in ihre Kopie; vor `git worktree remove` nach
  `tmp/…/proben/` kopieren — sie sind die Vorlage der Regressionstests.

## Sprint-Abschluss 12 (24.11.2026 nachts, F-691, F-692 bis F-740, Tag v0.6.0)

- **Kritiker nach Bereichen teilen:** Über 360 Commits und rund 29 000 Zeilen Produktcode trägt ein Kritiker nicht.
  Vier parallele Fable-Kritiker (Modell/Format/Render, Programm/MCP/Bibliothek, Oberfläche, Doku/CI/Repo) mit je
  eigenem Laufordner unter `tmp/sprint12/abschluss/<Teil>/` fanden 35 Befunde, davon sechs Release-Blocker.
- **Belege per `go test -overlay`:** Kritiker und Verify-Läufe legen Probetests und geänderte Kopien unter ihren
  Laufordner und blenden sie mit `-overlay` ein. Der Arbeitsbaum bleibt unberührt, mehrere Läufe können parallel lesen,
  und die Probetests taugen als Vorlage der Regressionstests.
- **Jede [S]-Behebung verlangt einen weiteren Verify-Lauf — die Kette endet erst mit einer Entscheidung:** V1 fand am
  Fix F-692 ein Restleck (F-728), V2 einen alten Nachbarfall auf dem Pixelweg (F-735), V3 dessen Nachbarn (F-739).
  Ein P3, das im Editor genauso sichtbar ist (kein verdecktes Leck), wird als bewusste Grenze im ADR festgehalten
  (Ausnahmepfad), sonst läuft die Kette weiter. Ein Fix am SVG ist zu Ende gedacht erst, wenn Renderer und Editor
  dieselbe Regel haben („eine Rechnung“ gilt auch für Sichtbarkeit).
- **Signaturänderung bricht Mutanten:** `ablegenIn`/`beschrifteDatei` bekamen einen Parameter; die `alt`-Muster von
  C202-2 und K202-M3 passten nicht mehr. Nach jeder Signaturänderung `go run . -wurzel ../.. -trocken` vor dem Commit.
- **Prüfbefehle im Register roh lesbar halten:** In der Tabelle wird `|` als `\|` maskiert; unter `grep -E` ist `\|`
  ein wörtlicher Strich, der Befehl schlug nie an (F-737). Prüfbefehle ohne Alternation schreiben (`[a-z]+` statt
  `(yes|no)`) oder BRE nehmen.
- **Behauptungen über Trailer und Zahlen veralten im nächsten Commit:** „die folgenden Commits tragen beide Zeilen“
  stimmte einen Commit später nicht mehr (F-738). Nacharbeit an Befunden eines Fable-Laufs trägt die Fable- und die
  Opus-Zeile, auch reine Doku-Nachzüge.
- **Abschnitts-Sammelkarten statt einer Karte je Befund:** 35 Befunde → 4 Nacharbeits- und 12 Backlog-Karten, nach
  gemeinsamer Handlung gebündelt; der Abgleich `findings-karten-abgleich.mjs` blieb grün.
- **Worktree-Agent und Cherry-Pick mit Konflikt in CLAUDE.md:** Beide Seiten änderten dieselbe lange Zeile. Die Seite
  des Agenten nehmen und die eigenen Zahlen nachtragen; danach weicht der Branch ab und fällt nicht unter die
  Löschregel ohne Rückfrage.

## Sprint 13 (24.11.2026 abends, Karten #269 bis #284)

- **Headless-Zeichentests nie pixelgenau gegen sich selbst verschoben vergleichen:** Die CI rastert mit llvmpipe; an
  anderer Lage glättet Gio Kanten um eine Stufe anders (lokal mit GPU exakt gleich). Toleranz 2 Stufen je Kanal; lokal
  nachstellen mit `LIBGL_ALWAYS_SOFTWARE=1 GALLIUM_DRIVER=llvmpipe SCHNAPP_HEADLESS_PFLICHT=1`.
- **„Je Bereich zeichnen“ vervielfacht die Arbeit über vielen Nähten:** Bis `MaxStreifen` Nähte heißt bis zu 1025 Bereiche
  je Objekt. Der Prüflauf beim Öffnen (F-136, `TestPruefeVieleStreifenUndPfeile`) wurde in der CI unter `-race` zu langsam.
  Je Bereich nur, wo die Rechnungen außerhalb des Kantenbands wirklich verschieden sind (Text, Nummer, schräge Kanten
  eines Dreiecks); Kosten im Trockenlauf einmal zählen, nicht je Bereich.
- **CI-Protokoll lesen ohne `gh`:** Die API liefert Job-Logs nur mit Admin-Rechten; Schritte und Ergebnis gibt
  `api.github.com/repos/<o>/<r>/actions/jobs/<id>` öffentlich. Den Text liefert im Browser
  `github.com/<o>/<r>/commit/<sha>/checks/<job>/logs` (leitet auf eine Blob-Adresse um), gefiltert per JavaScript auf
  `--- FAIL`/`DATA RACE`; Tab danach schließen.
- **`git --work-tree=… checkout REV -- pfad` ändert auch den Index:** Danach `git restore --staged pfad`. Für einen alten
  Stand zum Vergleich besser `git show REV:datei > tmp/…` je Datei oder `go test -overlay` mit einer Ersetzungsliste.
- **govulncheck findet echte Treffer:** `golang.org/x/image` v0.26.0 hatte fünf erreichbare Schwachstellen (SFNT, TIFF,
  F-744). Ein neuer Prüfschritt in der CI ist erst fertig, wenn sein erster Lauf ausgewertet ist.
- **Worktree-Agenten parallel nach Dateien schneiden:** sechs Sonnet-Karten in Worktrees, je eine Welle ohne gemeinsame
  Dateien; Cherry-Picks liefen ohne Konflikt. Sonnet hielt sich trotz Verbot nicht immer an „keine Heredocs“ — es meldete
  es aber; der Diff war jeweils sauber.
- **Trailer-Block braucht eine Leerzeile davor:** Hängen die `Co-Authored-By`-Zeilen direkt am Fließtext (abe287c, aus
  einem Worktree-Commit übernommen), erkennt git keinen Trailer, und der Modell-Abgleich aus dem Repo greift nicht.
  Nach jedem Cherry-Pick prüfen: `git log -1 --format='%(trailers:key=Co-Authored-By,valueonly)'`.
- **Sitzungs-Kritik nach Sprint 13 (drei Fable-Kritiker, 23 Befunde):** „je Bereich zeichnen“ hatte ein Loch bei genau
  einem Bereich (Text endet im Streifen, [S]) und vervielfacht Aufwand, den das Budget nicht zählt (Zeilen × Bereiche,
  Glyphen je Bereich). Eine Behauptung im ADR („außerhalb des Kantenbands gleich“) gilt nur für die gemessenen Fälle —
  Grenzfälle (lange Pfeile, breite Striche, Rundung) mitmessen, bevor sie im ADR steht. CI-Shell ohne `shell: bash`
  heißt `bash -e` ohne pipefail.

## Sprint 13, Restkarten und Abschluss-Kritik (25.11.2026, Karten #285 bis #295)

- **Rasterkern nicht verschiebungsfest (F-764):** Der Festkomma-Weg aus `x/image/vector` summiert x je Zeile mit
  Abschneiden; `dxdy` in float32 hängt von der Lage des Ausschnitts ab. Dieselbe Form wich je nach Ausschnitt um bis
  22 % Deckung entlang langer Kanten ab — sichtbar erst, als ein beschnittener Bereich mit dem ungestauchten Bild
  verglichen wurde. Erster Verdacht war die eigene Änderung; die Gegenprobe mit reinem Zuschnitt auf dem alten Stand
  (`go test -overlay` mit `git show HEAD:… > tmp/…`) zeigte die Altlast. Zufallsformen fanden sie nicht; der Test
  braucht den gemessenen Fall und Koordinaten wie im Renderer (float64 verschieben, dann float32).
- **Referenz für Bitgleichheit muss denselben Weg rechnen:** `vector` wählt den Gleitkomma-Weg über Breite **oder Höhe**
  > 512. Mit gleicher Breite und Höhe ≥ 513 rechnet die Referenz in derselben Speicheranordnung; eine größere Breite
  verschiebt den Übertrag über Zeilenenden und rundet anders.
- **Mutanten nach jedem Umbau trocken prüfen:** Ein Umbau verschiebt Muster anderer Gruppen (`schrift`, `text-naht`); `cd
  scripts/mutanten && go run . -wurzel ../.. -trocken` über alle Gruppen findet sie in Sekunden (eigenes Modul: `go run
  ./scripts/mutanten` aus der Wurzel findet es nicht). Ein Mutant, dessen Ersetzung eine Variable
  ungenutzt lässt, baut nicht (FEHLER, nicht ROT) — im Muster `_ = x` ergänzen.
- **Überlebende Mutanten zeigen Testlücken genau:** N3/N3b (Text über einer Naht nie pixelweise verglichen), P5/P6
  (Editor-Pfeil und -Kasten nur in Fällen getestet, in denen die alte Abbildung zufällig gleich aussah). Testfall so
  wählen, dass alt und neu außerhalb des Kantenbands sichtbar verschieden sind (breiter Strich, Rundung im Streifen).
- **Eine bestehende Datei nicht mit Write überschreiben:** `naht_aufwand_test.go` gab es schon; Write meldete „updated“
  statt „created“ — vor dem Anlegen `ls` auf den Namen.
- **Integration von Agenten-Commits braucht die volle Kette:** `TestSpeichernDateiWegWaehrendEditor` (cmd/schnapp) fing
  eine Folge des F-755-Fixes, die der Agent im Paket `library` nicht sehen konnte; der gofmt-Schritt der CI fing eine
  unformatierte Testdatei aus einem Agenten-Worktree. Vor dem Push `gofmt -l` über beide Build-Varianten wie in der CI.
- **Sichtprobe statt Raten bei Drehbuch-Koordinaten:** Die Fußzeile („bei X, Y“) im Foto zeigt, wo der Zeiger im Bild
  lag. Im 1600 breiten Probefenster steht ein 1200 breites Bild ab x = 226; nach dem Stauchen wird es neu zentriert
  (1010 breit ab x = 321). Klicks vor dem Stauchen rechnen mit 226, danach mit der neuen Lage (Kritik 2 C, C2-1: der
  erste Eintrag hier verwechselte beides).
- **Eine Datei lesen und neu schreiben, in dieser Reihenfolge (F-778):** `open(a,'w').write(open(a).read()+…)` öffnet
  zum Schreiben (und kürzt), bevor gelesen wird — das Finding-Archiv schrumpfte so auf 5 Zeilen und wurde gepusht.
  Erst lesen, dann schreiben; nach jedem Register-Schreiben `grep -c '^| F-'` gegen den Stand davor halten
  (`register-schreiben.mjs pruefe` prüft nur `docs/findings.md`, nicht das Archiv).
- **Verify über die Nacharbeit findet Regressionen in „behoben“-Fixes:** Das Entdoppeln der Indexzeilen (F-773) machte
  „gleiche Zeilenzahl“ zu einem falschen Beleg für „nichts zu tun“ (F-781). Wer eine Bedingung um einen Fall erweitert,
  prüft jeden Ausstieg, der auf dem alten Zusammenhang beruht.
- **Hochrechnungen ohne Grundlast täuschen:** Die Kritik rechnete „mit Streifen“ auf 46 s hoch; rund 2,5 s davon waren
  die Kanten der 1023 Nähte selbst, die auch ohne Text anfallen (F-766). Erst die Grundlast ohne Objekte messen.
- **Editor-Zeit über ganze Bilder messen, nicht über den Befehlsaufbau:** 4 ms Befehlsaufbau waren 3,5 s je Bild mit
  llvmpipe (F-765). Gio rechnet jede beschnittene Füllung einzeln; ein Pfad mit vielen kleinen, selbst beschnittenen
  Trapezen statt vieler Schnitte war 40-mal schneller.
- **Trailer bei Nacharbeit nach Kritik:** Fix-Commits, die Befunde eines Fable-Kritikers beheben, tragen Fable mit
  (CLAUDE.md §Commit-Konvention, dritter Fall) — auch wenn ein Agent den Commit schreibt: im Agenten-Prompt vorgeben
  (F-780, F-786).

## Sprint 13, Verify 2 bis 5, Karten #299 bis #306 und Sitzungs-Kritik (25.11.2026, F-787 bis F-816)

- **Fehlermails der CI sind ein Befund, kein Rauschen** (F-791, F-812): Der Job `wurzel` war am 25.11. von 09:40 bis
  16:08 Uhr bei sieben Pushes in Folge rot (gofmt, viermal eine feste Zeitgrenze von 2 s unter `-race` mit 4,8–5,7 s,
  F-798, F-802); schon am 24.11. gab es zehn rote Läufe, seit dem 24.11. 18 von 89. Danach wackelte noch Lauf #389
  bei unverändertem Code (Grenzfall 2,12 s gegen 2 s auf dem Runner, F-812) — „grün ab …“ erst nach mehreren Läufen
  schreiben, und jeden roten Lauf eintragen, auch zwischen zwei grünen. Zeitgrenzen gehören in
  Konstanten mit Build-Tag `race`/`!race` (Muster `zeitgrenze_test.go` in `render`, `fileformat`, `ui`); nach jedem Push
  die check-runs ansehen, nicht nur bei Verdacht. Lokal nachfahren ist schneller als das Protokoll zu holen.
- **Erst messen, wohin die Zeit geht** (F-787): 90 % der Bildzeit über vielen Kacheln war das Abspielen einer leeren
  Füllung (Alpha 0) in 4096 Bereichen, nicht der vermutete Strich.
- **Bänder eines Rasters vergleicht man mit ±1, nicht bitgleich**: Der Rasterizer rechnet float32 relativ zum Ausschnitt.
- **Eine Zahl im ADR veraltet mit dem nächsten Umbau** (F-795): Die Budgetgrenze „Strich 41“ galt nur bis Nachtrag 21;
  vor dem Berichtigen auf dem aktuellen Stand nachmessen und beide Stände nennen.
- **Mutanten-Namen in Commit, ADR und Testkopf wörtlich aus der JSON übernehmen** (F-794), nicht als Bereich „A1 bis A8“.
- **Grenzfälle der Geometrie gezielt treffen** (F-792): sechs Testfälle verfehlten genau Strich = 2·Radius; Fälle
  an den Umschaltpunkten der Rechnung (Gehrung erreicht Mittelpunkt) gehören in die Tabelle.
- **Ein abgelaufener Login beendet Agenten mitten im Lauf**: Sie lassen sich mit SendMessage an derselben Stelle
  fortsetzen; vorher Hauptbaum und Worktree auf Zwischenstände prüfen.
- **Eine summierende Füllung deckt nur dann wie die Fläche, wenn sich die Teile nicht überlappen** (F-788, F-796):
  Rechteck plus Kreis je Gelenk addiert die Glättung an jedem Gelenk (bis 0,63 Abweichung). Gilt für jeden Strich.
- **Eine billigere Zerlegung senkt die gezählten Kosten**: Dann nimmt `Pruefe` mehr Objekte an (breite Pfeile 171 → 429);
  die Zeit an der Grenze nachmessen, nicht nur je Objekt.
- **Zeittests knapp unter ihrer Grenze sind Wackelkandidaten** (F-802): 0,8–1,0 s unter `-race` gegen 1 s kippt unter
  Last. Jede Rechenzeit-Grenze gehört in `zeitgrenze_test.go`/`zeitgrenze_race_test.go`; einen rot gewordenen Lauf
  immer mit `tee` sichern, sonst bleibt die Ursache Vermutung.
- **Vorzeichen-Entscheidung und Atan2 widersprechen sich bei −0** (F-803): `sin < 0` ist für −0 falsch, `Atan2(−0, −1)`
  liefert −π. An exakten Sonderfällen (Kehrtwende) Seite und Winkel aus einer Entscheidung setzen und alle vier
  Achsrichtungen testen.
- **Ein Fang gegen Splitter zieht nur die Punkte, die ihn brauchen** (F-804): Den Zielpunkt auf den wahren Rand legen,
  nicht auf einen bequemen Punkt (Mittelpunkt), sonst wandert eine exakte Kante mit; analytische Tests brauchen Fälle
  im Band des Fangs, sonst bleibt selbst `mittelpunktFang = 2.0` grün.
- **Jede Verify-Runde nach [K]-Nacharbeit fand neue Fehler der Nacharbeit** (Runden 2 bis 4): Die Kette endet erst,
  Fixes kleiner schneiden verkürzt die Kette; wie sie endet, steht im nächsten Punkt.
- **Die Verify-Kette endet mit einer Entscheidung, nicht mit null Befunden** (Verify 5): Ein [K]-P3-Altbestand, den die
  Nacharbeit verkleinert hat und der höchstens ein Pixel betrifft, wird als bewusste Grenze mit Messwert ins ADR und als
  „akzeptiert“ ins Register geschrieben, statt einen geprüften Pfad ein weiteres Mal umzubauen (F-807, F-809).
- **Ein Mutant, den `klemme` o. ä. verdeckt, braucht einen Geometrietest statt eines Deckungstests** (F-811): Die
  Deckung blieb ohne die Regel in der Toleranz; erst die Prüfung der kürzesten Teilkante machte ihn rot.
- **Jedes Finding bekommt eine Karte, auch eines, das im selben Zug behoben oder akzeptiert wird** (Sitzungs-Kritik,
  F-815): F-807 bis F-811 gingen ohne Karte direkt ins Archiv; der Abgleich prüft nur offene Findings und blieb grün.
- **Agenten-Prompts nennen die Trailer-Zeile des Befund-Modells** (F-816, wie F-780): Fix-Commits zu Fable-Befunden
  trugen nur „Opus“ bzw. „Sonnet“; gepusht ist das nicht mehr heilbar.
- **Öffentliche Release-Notizen vergleichen mit dem vorigen Tag, nicht mit Zwischenständen des Sprints** (F-813): Ein
  im Sprint eingebauter und wieder behobener Fehler (8 s je Bild, fehlende Kappe) ist keine Verbesserung gegenüber
  v0.6.0; jede Zeile gegen `git log v<vorher>..v<neu>` und den Code des vorigen Tags prüfen.

- **„Funktioniert nicht“ heißt erst nachstellen, dann deuten** (F-817, Sprint 14): Im virtuellen KWin kamen alle Klicks
  aufs Farbpaar an; der Mangel war die Wirkung (kleine Liste statt Farbwähler). Drehbuch mit Fotos je Klick klärt in
  Minuten, ob Zeigerziel oder Verhalten fehlt — und das Ergebnis gehört als Frage in den Schlussblock an Andi.
- **Was der virtuelle KWin nicht fotografiert, ist ungeprüft** (F-818): Zeigerformen sind in Screenshots unsichtbar;
  grüne Tests von `canvas.Sitzung.Zeiger` belegen die Entscheidung, nicht die Anzeige. Solche Karten gehen erst nach
  Andis Echtlauf auf erledigt — oder mit dem Vermerk „Echtlauf offen“.
- **`… | grep … | head; echo $?` misst `head`, nicht `grep`** (Sprint 14): zweimal ging rot als grün durch. Vor dem
  Commit `go test ./...` ohne Pipe-Ende oder mit `PIPESTATUS` auswerten; Pakete einzeln testen ersetzt den vollen Lauf
  nicht (TestVorlage in i18n und TestRepoRegeln in cmd/schnapp prüfen andere Pakete mit).
- **Eine Änderung der Voreinstellung zieht alle eingebauten Stile und Vorgaben mit** (#316): Strich 4 → 6 berührte
  `StandardStil`, die Schnellstil-Tabelle, `settings.stilBreite` und ~20 Testerwartungen; Tests mit „eine Breite, die
  keine Kachel hat“ (6) wurden still zu Doppelten.
- **Ein Klick-Mutant, der den Zweig nur über den Nebeneffekt eines anderen Tests betritt, überlebt** (OF4, ZF9):
  Vorher stehende Meldungen und gleichzeitig wechselnde Pixel verdecken die geprüfte Wirkung; Meldung vor dem Schritt
  leeren bzw. den Fall so bauen (starker Zoom), dass nur die geprüfte Größe sich ändert.

## Sprint 14, Karten #347, #315, #345 und Sitzungs-Kritik (26.11.2026, F-825 bis F-831)

- **Wer einen Ablauf umlenkt, prüft die Schutzwarnungen des alten Wegs** (K-1/D-1, #345): Die Übernahme beim Öffnen
  machte jede Datei von außen zur Aufnahme — die Warnung „das Original zeigt das Geschwärzte noch“ hing am alten Weg und
  fiel still weg. Beide Kritiker fanden es unabhängig. Vor dem Commit nach `aussen`, `Warnung`, [S]-Pfaden im
  verlassenen Zweig suchen.
- **Ein Schalter, den `TestMain` für alte Tests abschaltet, lässt den Standardweg ungetestet** (K-8): `importBeimOeffnen
  = false` hielt die Rückfall-Tests richtig, aber nur zwei Tests fuhren das ausgelieferte Verhalten. Die wichtigsten
  Altfälle (Schwärzen, Budget) auch mit eingeschaltetem Schalter fahren.
- **Ein frisch gezeichnetes Objekt bleibt gewählt, und die Leiste ändert es** (#315 Sichtprobe): Ein Drehbuch, das nach
  dem Zeichnen die Spitzenart für den nächsten Pfeil wählt, änderte den eben gezeichneten. Vor jeder neuen Wahl `Esc`.
- **gofmt richtet Zeilenkommentare an der Nachbarzeile aus** (IM5): Ein Mutanten-Muster mit `… //` traf nach dem
  Formatieren nicht mehr. Muster ohne Zeilenkommentar wählen oder den Kommentar auf eine eigene Zeile setzen.
- **„Kürzer als der Kopf“ ist nach Abstand, nicht nach Bogenlänge, gemessen** (K-4): Bei einer Haarnadel verschwand der
  ganze Schaft. Geometrie-Rückfälle mit gebogenen und gefalteten Kurven prüfen, nicht nur mit geraden.
- **Ein neues Maß ersetzt alle alten Obermaße** (K-5): Die Ebenenvorschau wurde auf `Form().Huelle` umgestellt, der
  Rahmen des Zwischenbilds im Renderer nicht; bei Deckkraft unter 100 % fehlten Schenkel. Nach einer Maßänderung nach
  dem alten Ausdruck greppen (`max(8, 4`).
- **Ein Drehbuch-Lauf mit `--bild` darf keine Daten im Probe-Heim hinterlassen, die den nächsten Lauf ändern** (D-5):
  Die Übernahme legte das Testbild samt Beschriftungen ab, der zweite Lauf hätte es wiedergefunden. Der Probe-Build
  schaltet die Übernahme im Drehbuch-Lauf ab.

## Sprint 14, Karten #348, #351 und Sitzungs-Kritik (26.11.2026)

- **Eine Warteschleife mit `pgrep -f MUSTER` findet sich selbst** (#351): Die Befehlszeile der wartenden Shell enthält
  das Muster, die Schleife endet nie (zwei liefen fünf Stunden). Auf einen Hintergrundlauf nicht pollen, er meldet sich
  selbst; sonst auf eine Ergebniszeile in einer Datei warten, mit Zeitgrenze. Hängende Aufgaben mit TaskStop beenden.
- **Ein neuer Abschnitt in der rechten Leiste verschiebt jedes Drehbuch, das beim selben Werkzeug weiter unten klickt —
  und niemand merkt es** (#315 → #351): `farbwaehler-189.txt` klickte seit #315 um 90 px daneben; ein Drehbuch prüft
  nichts, der Lauf blieb „grün“. Nach jeder Änderung der Leistenhöhe `git grep -l -E '^(klick|ziehe) 1[3-5][0-9][0-9] '
  scripts/drehbuecher`, jedes Drehbuch mit demselben Werkzeug fahren und die Fotos ansehen; Maße im Kopfkommentar mit
  Karte und Datum der letzten Messung.
- **Zwei gleichartige Felder mit verschiedenen Voreinstellungen brauchen verschiedene Nullwerte** (#351,
  `Pfeil.Ende`/`Anfang`): Ende ohne Angabe = Dreieck, Anfang ohne Angabe = keine. Mit demselben Typ trüge jeder alte
  Pfeil (Nullwert) zwei Spitzen, und 40 Test-Literale samt Prüfsummen kippten. Lösung: eigener Typ `Anfangskopf`, um
  eins verschoben, Zugriff nur über `KopfAnfang()`/`MitKoepfen()`, gehalten von Mutant PF23. Vor jedem neuen Feld an
  einem gespeicherten Objekt fragen: Was zeigt der Nullwert in alten Dateien, Tests und Literalen?
- **Ein Vermerk „abgelöst durch Nachtrag N“ gehört an jede Stelle, die den alten Nachtrag zitiert** (#348): ADR-0020,
  ADR-0036 und E-16 trugen noch „seit Nachtrag 10 … beim Öffnen“. Nach einem ablösenden Nachtrag nach der alten Nummer
  greppen (`git grep -n 'Nachtrag 10' docs/`).
- **Was von selbst speichert, darf nichts Endgültiges auslösen** (Kritik K-1, K-2): Das automatische Speichern nach der
  ersten Änderung leerte bei einer Schwärzung den Verlauf und machte sie sofort unumkehrbar; die haltende Warnung beim
  Schließen wurde zur flüchtigen Meldung. Ein automatischer Auslöser prüft vorher, ob der Schritt Folgen hat, die der
  Nutzer sonst bewusst bestätigt (hier: `VerlaufMitSchwaerzung`).
- **Ein Ansatz, der eine Datei elffach vergrößert, ist kein Fix** (#349, F-826): Den Pfeil im SVG als einen Pfad aus den
  Teilen des Renderers zu schreiben, beseitigte die Fuge, blähte `arrow-heads.snap.svg` von 3 auf 38 KB und band
  `render` in `fileformat` ein (Importzyklus in render-Tests). Vor dem Bau die Größe als Grenze festlegen und messen.


## Sprint 14, Karten #349 bis #352 und #358 (26.11.2026, F-826 bis F-833)

- **Kopien eines Baums an wechselnden Orten füllen den Go-Build-Cache.** Ohne `-trimpath` steht der absolute Quellpfad in
  jedem Cache-Schlüssel; jeder Mutationslauf (neuer Ordner `lauf-…`, darin auch `third_party/gio` mit cgo) baute alles neu
  und legte es neu ab. `~/.cache/go-build` war am 26.11. 116 GB groß, `/home` voll (F-833). Seitdem: `-trimpath` und ein
  eigener Cache `tmp/mutanten/gocache`, über 8 GiB vor dem Lauf mit `go clean -cache` geleert (kein `rm`). Gemessen: zwei
  Läufe hintereinander, der Cache bleibt bei 181 MB. Lehre allgemein: Wer Werkzeug-Läufe in wechselnden Ordnern baut,
  prüft den Cache nach zwei Läufen (`du -sh $(go env GOCACHE)`), nicht erst, wenn die Platte voll ist.
- **Eine Wartebedingung im Test muss das Ende des ganzen Ablaufs treffen.** `!laedt` war schon vor dem Laden wahr (erst
  speichert der Wechsel); der alte Test bestand nur, weil das Speichern schnell war. Fertig ist ein Wechsel erst, wenn
  `wechsel.ziel` leer ist.
- **Ein Mutant, der in einer Goroutine eine nil-Funktion ruft, endet als Panik ohne Testnamen** (FEHLER statt ROT). Vor
  dem Aufruf im Test auf nil prüfen und mit `t.Fatal` benennen (N5 in `scripts/mutanten/rescue.json`).
- **Doppelter Schutz macht einen Mutanten gleichwertig** (BV21 in `scripts/mutanten/bibliothek-ansicht.json`: `menueOeffne` sperrt die Listen selbst): als äquivalent mit
  Grund vermerken, nicht den Test verbiegen.
- **Ein Merker richtet sich nach dem Ergebnis der Anfrage, nicht nach einem Zustandsvergleich danach** (Kritik 26.11.
  K-6): `if e.wechsel.ziel == x` nach `wechselAnfrage(x)` war auch wahr, wenn die Anfrage abgelehnt wurde und schon ein
  Wechsel zu x lief. Seitdem liefert `wechselAnfrage` ein `bool`.
- **Eine Grenze, die nur gegen endliche Daten getestet ist, ist nicht getestet** (K-8): `io.LimitReader` in
  `dateiSumme` überlebte die Mutation, bis ein Test mit endlos schreibender FIFO dazukam.
- **Ein gemeinsamer Cache mehrerer gleichzeitiger Läufe braucht eine Sperre vor dem Leeren** (K-2): geteilte flock je
  Lauf, Leeren nur mit exklusivem Griff ohne Warten (`scripts/mutanten`, `gocache.lock`).
- Vermutung widerlegt statt umgebaut (K-7): Gio liefert Loslassen auch an ein Ziel, das nach dem Einklappen nicht mehr
  gezeichnet wird; der Test `TestStrichReglerLeisteVerschwindetImZug` hält das fest.

## Sprint 14, Karten #353 bis #364 und Sitzungs-Kritik (4) (26.11.2026)

- **Wer ein Dokument über einen Wechsel hinweg aufhebt, braucht den Dateistand der eigenen Speicherfunktion, nicht den
  der Platte** (F-834, [S]): Der Stand beim Verlassen von der Platte zu lesen, nahm einen fremden Stand mit (ein anderes
  Fenster hatte geschwärzt), und der Rückwechsel hätte das Ungeschwärzte zurückgeschrieben. Der Stand, gegen den F-110
  schützt, ist der, den das eigene Schreiben zuletzt gesehen hat (`Geoeffnet.Stand`); nur wenn die Platte ihn noch
  trägt, ist das gemerkte Dokument aktuell.
- **Ein Zwischenspeicher wird erst verbraucht, wenn sein Inhalt wirklich übernommen ist** (F-838): beim Start eines
  Ladens herausnehmen verlor ihn bei jedem Fehlschlag. Holen ohne Entfernen, Entfernen in der Übernahme.
- **„Äquivalent“ nur nach dem Gegenbeispiel-Versuch:** V2 (Schwärzung im Verlauf) schien äquivalent, weil Speichern den
  Verlauf leert — aber Schwärzen und Rückgängig ohne Speichern ist ungeändert und hält die Schwärzung im Verlauf (F-835).
  Vor dem Markieren den Zustand suchen, in dem die Klausel allein entscheidet.
- **Eine Schleife, die ihren eigenen Gegenstand ändern kann, hört danach auf** (F-836): `for j := range f.farben` lief
  nach dem Entfernen mit der alten Länge weiter (Index hinter dem Ende). Nach einer Änderung verfallen weitere Klicks
  desselben Bilds.
- **Fehlerwerte eines geborgten Helfers tragen dessen Text** (F-837): `leseStileRoh` lieferte `ErrStileKeineDatei`, und
  `fehlerGrund` meldete „the styles file …“ für `colors.ini`. Ursache als Text anhängen, nicht mit `errors.Join`.
- **`testEditor` umgeht `neuerEditor`:** Was nur dort geschieht (`stileLaden`, `farbfelderLaden`), haben Tests nicht.
  Zustand, den das Zeichnen braucht, bekommt einen Ausweichwert am Ort des Lesens (`farbfeldLeiste.liste()`) und eine
  Naht für die Datei (`ladeFarben`/`aendereFarben`), statt im Test `neuerEditor` nachzubauen.
- **Ein neuer Schreiber im Paket `settings` braucht seine Ausnahme im Graph-Test** `TestMCPErreichtDenSchreiberNicht`
  (jeder Aufruf `settings.Schreibe…`/`Aendere…` außerhalb von `einstellungen.go` fällt sonst durch); die Ausnahme dort
  begründen (nur Farben, keine Einwilligung eines Agenten).
- **Vor einem neuen Begriff `git grep -i` über Code, ADRs und de.po:** „Farbfeld“ hieß in ADR-0021 Nachtrag 23 das Feld
  des Farbpaars, in Nachtrag 24 die eigene Palette. Glossar-Eintrag im selben Commit.
- **Oberflächentexte englisch amerikanisch** („color“, wie die übrigen msgids); die Nutzer-Doku darf britisch bleiben.
  Deutsch einheitlich „ungesichert“ und „ignoriert“ wie in den vorhandenen Einträgen.
- **Eine Leiste, die wächst, hat Nachbarn mit Schwellen:** Die Farbfelder verlängern den Farbabschnitt; die Schwelle für
  das Einklappen der Ebenen (`farbwaehlerHoehe`) muss mitwachsen, und Drehbücher mit Leistenkoordinaten gehören neu
  gefahren.
- **Testvorrichtungen müssen neue Pflichtangaben mitliefern:** Seit `Geoeffnet.Stand` merkt der Editor ohne Stand nichts;
  die Leisten-Tests bekamen `mitStand`, sonst wären die Verlaufs-Tests still grün geworden, ohne etwas zu prüfen.

## Sprint 14, Karte #362 Strichart (26.11.2026)

- **Wer Vielecke einer Zerlegung in Gio füllt, richtet sie gleich herum aus:** Der Renderer dreht jedes Vieleck auf
  positive Fläche (`render.raster`), `fuelleTeile` im Editor tat es nicht. Sechseck des Linienstrichs und Kappe bzw. Kopf
  laufen gegeneinander; Gio hob die gemeinsame Kante auf, am Ansatz jeder Pfeilspitze stand im Editor eine helle Fuge —
  unbemerkt, bis ein Pixelvergleich Editor gegen Renderer mit vollem Strich lief. Ein neuer Zeichenweg bekommt diesen
  Vergleich (`TestEditorZeichnetStrichartWieRenderer`), nicht nur Deckungstests im Renderer.
- **Gemusterte Striche aus derselben Rechnung wie der volle:** Die Stücke rechnet `document`, Renderer, Editor und SVG
  machen daraus Teile. Im SVG ausdrücklich statt `stroke-dasharray` (die Bogenlänge einer Bézier misst jeder Betrachter
  anders). Eine Lücke im zusammengesetzten Linienstrich ist eine Strecke ohne Teil (`strecke` −1), so bleibt die
  Bereichssuche über Nähte dieselbe.
- **Ein Mutant, der eine geänderte Zeile trifft, gehört mitgezogen** (Trockenlauf zeigt FEHLER, hier N13 in
  `text-naht.json`): Muster auf die neue Zeile setzen, Absicht des Mutanten behalten.

## Sprint 14, Karte #363 Teil 1 und Sitzungs-Kritik (5) (26.11.2026, F-840 bis F-848)

- **Geometrie, die aus Dateiwerten wächst, braucht eine Obergrenze vor dem Budget** (F-840, [S]): Gemusterte Striche
  erzeugten je Objekt so viele Stücke, wie die Länge hergab (±1e6 Koordinaten: 1,4 Mio. Scheiben, 0,35 s), und das schon
  im Trockenlauf von `render.Pruefe`, der nur die sichtbaren Teile zählte. Regel: Was eine Rechnung aus einer Länge
  vervielfacht, hat eine feste Obergrenze je Objekt (`MaxMusterStuecke`), und seine Kosten zählen, bevor gezeichnet wird.
- **Der Schreiber hält die Grenzen des Lesers** (F-841): Das SVG der Arbeitsdatei konnte über `maxSVG` wachsen; die
  Datei ließ sich danach nicht mehr öffnen. Jede Lesegrenze bekommt eine Prüfung im Schreibweg, bevor die alte Datei
  ersetzt wird — und Darstellung, die der Leser nicht braucht, bleibt in der Arbeitsdatei knapp.
- **Jede neue Angabe, die aus der Ausdehnung eines Objekts folgt, verrät, was die Ausdehnung verrät** (F-842, Klasse
  F-728): Die Filterfläche des Schattens trug die Breite des verborgenen Schilds. Bei einem neuen Attribut mit Maßen
  prüfen, ob der Export das Objekt nur teilweise schreibt (`ohneText`), und die Maße aus dem Geschriebenen nehmen.
- **Ein Zwischenspeicher je Objekt hängt nicht am Stand des ganzen Dokuments** (F-843): Sonst rechnet jede Änderung an
  einem Objekt alle Einträge neu. Schlüssel = das Objekt selbst plus genau das, was sein Bild außerdem bestimmt; dazu
  eine Speichergrenze und Leeren beim Wechsel der Aufnahme (Klasse F-799).
- **Kastenfilter-Näherungen haben eine Untergrenze** (F-846): Drei Kästen der Breite 1 tun nichts; unter σ = 2 rechnet
  ein echter Gaußkern.
- **Commit-Nachrichten per Datei, nie per Heredoc** (Projektkonvention, Kompaktblatt): In dieser Sitzung liefen die
  Commits mit `git commit -F -` und Heredoc; die Inhalte stimmen, die Regel nicht. Nachricht mit dem Write-Werkzeug nach
  `tmp/<lauf>/` schreiben und `git commit -F` darauf.
- **Wer einen Schlüssel schmaler macht, prüft, was der alte nebenbei abdeckte** (Verify V-2): `D.Stand()` im Schlüssel
  der Schattenbilder war zu grob (F-843), deckte aber Kantenform und Rückgängig einer Schwärzung mit ab, an denen der
  Lupeninhalt hängt. Vor dem Entfernen jede Eingabe der gemerkten Rechnung aufzählen.
- **Eine Speichergrenze verdrängt einzeln, nie das gerade Gebrauchte** (V-3): „über der Grenze alles leeren“ machte aus
  einem Speicher eine Dauer-Neuberechnung, sobald ein Bild allein über der Grenze lag.
- **Eine Obergrenze gilt erst, wenn jeder Weg sie zählt** (V-1, Rest F-840): Pfeil und runder Kasten zählten ihre
  Stücke, eckige Rahmen nicht, weil `fuelle` nur Teile im Bild zählt. Beim Schließen einer Budgetlücke alle Aufrufer der
  vervielfachenden Rechnung durchgehen (hier `RahmenTeile`: Kasten, beide Lupenrahmen, Editor).


## Sprint 14, Karte #363 Teil 2 und Sitzungs-Kritik (6) (26.11.2026, F-854 bis F-859)

- **Eine übernommene Sperrbedingung gilt nur für die Fälle des Vorbilds** (F-854): `zug == zugText` im Strichregler war
  harmlos, weil Text keinen Strich hat; im Schattenregler machte dieselbe Zeile den Regler beim Text stumm. Wer ein Muster
  kopiert, prüft jede Sperre gegen die Arten, für die das neue Element gilt.
- **Ein gemerkter Modus gehört dem Ziel, für das er gewählt wurde** (F-855): Ein Feld wie „Schatten“, das nur unter einer
  Bedingung wirkt, kehrt sonst bei einem anderen Objekt ungefragt zurück, sobald die Bedingung dort eintritt. Das Ziel
  mitmerken (`feldSchattenID`), statt nur den Modus.
- **Vor einer Teiländerung die Sperre prüfen** (F-858): Wer erst eine Nebenwirkung setzt (Feld zurück) und dann die
  eigentliche Änderung versucht, die abgelehnt wird, lässt Anzeige und Zustand auseinanderlaufen.
- **Eine neue Zeile in der rechten Leiste verschiebt alle Drehbücher darunter** — und kann Abschnitte in den Platzmangel
  schieben (Ebenen). Nach jeder Höhenänderung die Drehbücher mit Leistenkoordinaten fahren, nicht nur umrechnen: Ein
  verschobener Klick traf bei `ebenen-191` die Überschrift und klappte den Abschnitt zu.

## Sprint 14, Karte #313 Teil 1 und Sitzungs-QA (26.11.2026, F-860 bis F-872)

- **Ein neuer Eingabeweg erbt nicht die Wächter der alten** (F-862, F-863, F-864): Der Linksdruck beendet Pipette,
  Bereichsmodus und Ablehnung in `Druecken`; ein Rechtsklick, der daneben einsteigt, muss dieselben Modi selbst
  beenden, sonst wirkt der nächste Klick im alten Modus auf das neue Ziel. Und ein Zeiger, den die Leinwand vom
  Rechtsklick noch hält, liefert einen Linksdruck an die Leinwand, auch wenn die Liste offen ist.
- **Ein neuer Tastenfilter mit Umschalter trifft auch ältere Zweige, die den Namen ohne Umschalter prüfen** (F-860):
  `k.Name == key.NameF10` im Zweig der Bibliothek fing Umschalt+F10 ab, sobald der Filter dafür existierte. Beim
  Hinzufügen einer Tastenkombination alle Stellen suchen, die nur den Namen vergleichen.
- **Testhelfer, die „Ruhe“ abwarten, brauchen jede Hintergrundarbeit** (F-871): eine fehlende Flagge lässt eine
  Goroutine nach Testende in `t.TempDir` schreiben, und das Aufräumen scheitert nur gelegentlich (CI, 59515e4).

## Sprint 14, Karte #334 Oberfläche und Sitzungs-QA (12) (27.11.2026, F-905 bis F-911)
- **Gio prüft die Umschalter eines `key.Filter` auch beim Loslassen** (F-905): Wer einen Zustand „Taste gehalten“
  über Press/Release führt, erlaubt im Filter alle Umschalter (`Optional`), wertet Release immer und filtert erst beim
  Press. Sonst bleibt der Zustand hängen, sobald jemand beim Loslassen Strg hält.
- **Ein gehaltener Zustand muss jeden Eingabeweg umlenken, nicht nur den Hauptweg** (F-906): `Druecken` kannte die
  Leertaste, `Doppelklick` nicht — ein zweiter Druck hob einen Zuschnitt auf. Beim Einführen eines Modus alle Aufrufer
  der Zeigerbehandlung ablaufen (Druck, Doppelklick, Merker für den nächsten Doppelklick).
- **Fokusgebundene Filter wirken erst, wenn jemand den Fokus setzt** (F-907): Die Leinwand bekam ihn bisher nur per
  Klick. Ein Kürzel an `Focus: e` braucht einen Anfangsfokus beim Öffnen und nach jedem Dokumentwechsel.
- **Zeichentests prüfen den Ort, nicht nur die Farbe** (F-909): Ein Pixelzähler übersieht versetzte Rahmen und eine
  fehlende Kontur; ein Pixel an der erwarteten Stelle fängt beides.

## Sprint 14, Sitzungs-QA (13) und (14) (27.11.2026, F-912 bis F-922)
- **Fokus nach einem Merker nicht nach der Fokuslage entscheiden, sondern nach dem Auslöser** (F-912, F-918): „Hält
  ein Knopf der Leiste den Fokus?“ ist auch wahr, wenn er dort nur geparkt war und ein Mausklick den Wechsel auslöste.
  Der Auslöser (Taste an genau dieser Vorschau) gehört gemerkt und beim Verbrauch geprüft; Gio-Knöpfe nehmen bei
  Mausklick keinen Fokus.
- **Ein überlebender Mutant wird nicht still gestrichen** (MU43): Entweder fehlt ein Test, oder der Code ist überflüssig
  — dann Code und Mutant zusammen entfernen und den Grund in Doku oder Commit festhalten.
- **Python-Einzeiler: nie `open(p, 'w')` vor dem Lesen derselben Datei** — `open(p,'w').write(open(p).read()+…)`
  leert die Datei, bevor sie gelesen wird (Archiv einmal geleert, aus HEAD wiederhergestellt).
- **Eine Entscheidung „bevor sich etwas ändert“ als Parameter durchreichen** (F-914): `Doppelklick` bestätigte erst
  die Texteingabe und rief dann `Druecken`, das die Lage neu bewertete. `druecken(p, t, leertaste)` nimmt die
  Entscheidung vom Aufrufer.
- **Eine Mindeststufe je Ereignis vervielfacht sich am Touchpad** (F-923): `radSchritt` hob jedes Rad-Ereignis auf
  eine Viertelstufe — fürs Rad harmlos, am Touchpad (rund 100 kleine Ereignisse je Sekunde) elffacher Zoom je Sekunde.
  Umrechnungen von Eingabestrecken skalieren linear; nur eine Obergrenze gegen Ausreißer.
- **Nachlauf von Gio erkennt man an der Zeit** (ADR-0040 Nachtrag 1): `flushScroll` gibt Nachlauf-Ticks die Zeit des
  letzten echten Ereignisses, aber die Umschalter zum Zeitpunkt des Ticks; Art einer Geste daher über die Zeit merken.
- **Ein Test, der einen Vorzustand annimmt, erst gegen den Code prüfen** (#382): „das gerade gezeichnete Objekt ist
  gewählt“ stimmte nicht; der Test scheiterte an der Kontrolle, nicht an der neuen Regel.
- **Ein festgehaltener Faktor löst nicht, was an anderen Stellen weiter mit dem aktuellen rechnet** (F-934): F-927 hielt
  den Faktor der Stile fest, Schnellstile und Regler rechneten weiter mit dem des Dokuments. Bei zwei Größen, die
  auseinanderlaufen können, eine Quelle schaffen (Abgleich beim Zugriff), statt eine Seite einzufrieren.
- **Wartezeiten nur an der Uhr festmachen, nie an der Zahl der Runden** (F-938): Der Countdown lief `sek` Runden mit je
  einem synchronen D-Bus-Aufruf; ein hängender Dienst machte aus 3 s 15 s. Restzeit aus der Uhr, kurze Frist je Aufruf,
  nach dem ersten Fehler aufgeben.
- **Testdateien nach dem Gegenstand benennen, nicht nach dem Lauf** (`repo_regeln_test.go`): übernommene Kritik- und
  Verify-Tests vor dem Einchecken umbenennen (`…_kritik_test.go` → `…_dienst_test.go`).

## Sprint 14, Karten #377/#389 und #354/#390 mit Kritik und Verify (28.11.2026, F-943 bis F-969)

- **Eine Änderung an mehreren merkt nur das Werkzeug eines Objekts, das sich tatsächlich ändert** (F-943): Wer
  „setze X an allen gewählten“ baut, filtert die Träger über „ändert sich das Objekt?“, nicht über „gehört es zur
  Auswahl?“. Sonst schreibt ein unbeteiligtes Objekt seinem Werkzeug Werte in `tools.ini`.
- **Bestandteile statt Ganzes übertragen** (F-943, F-947): Am Schatten mehrerer setzt eine Änderung an der Leiste nur
  den gezogenen Bestandteil; im Zug gilt ein einmal gezogener Bestandteil bis zum Ende, auch zurück beim Ausgangswert.
  Ein Vergleich „neu ≠ vorher“ je Schritt verliert sonst den Ausgangswert.
- **Abfragen, die die Leiste je Bild Dutzende Male stellt, gehören in einen Merker** (F-944, F-953, F-961): Auswahl
  und Gruppen über einen Schlüssel aus Stand des Dokuments und einem Zähler je Auswahländerung; ein Durchgang durch
  den Stapel statt einer Suche je Kennung. Ein Zeittest mit 2000 Objekten deckt kubische Fälle auf.
- **Zeitgrenzen gelten nie unter `-race`** (Lauf eb7d08d bis 48778ea rot): Jeder neue Zeittest nimmt seine Grenze aus
  `zeitgrenze_test.go` (`//go:build !race`) und loggt unter `-race` nur (`zeitgrenze_race_test.go`). In `internal/ui`
  seit F-791, in `internal/canvas` seit 4303b6d. Lokal 4,2 s gegen 5 s Grenze hieß auf dem Runner rot.
- **Ein Schalter, der Objekte aus der Auswahl wirft, braucht ein Gedächtnis für den Rückweg** (F-958, F-964 bis
  F-966): Strg+H an einer Gruppe blendet aus, die Mitglieder fallen aus der Auswahl — der nächste Druck sieht nur noch
  die Hauptauswahl. Lösung: die geschaltete Menge und die Auswahl davor merken, solange die Auswahl sich nicht anders
  ändert, und genau sie zurückschalten (nie mehr: ein vorher einzeln ausgeblendetes Objekt bleibt).
- **„Gilt als gewählt“ nicht nur an wählbaren Objekten messen** (F-959, F-960): Sind die übrigen Mitglieder gesperrt
  oder ausgeblendet, sieht eine Einzelwahl wie eine Gruppenwahl aus. Mindestens zwei gewählte verlangen und beim
  Vergleich „ganze Gruppe“ dieselbe Menge (wählbare) auf beiden Seiten zählen.
- **Keine verwaisten Kennungen** (F-962): Wer eine Beziehung über eine geteilte Kennung führt, räumt im selben Schritt
  das letzte verbliebene Mitglied mit auf und schreibt in die Datei nur wirksame Kennungen — sonst hebt eine wirkungslose
  Angabe die Formatversion.
- **Ein Test über einen leeren Hilfszustand prüft nichts** (F-969): `schreiber{}` ohne `gruppen` ließ den Test
  „einzelne Kennung nicht geschrieben“ trivial bestehen. Schreibtests über den echten Weg (`AngabenSVG`) führen.
- **Mutanten müssen kompilieren**: Ein Mutant, der eine Zeile streicht oder `if false` setzt, lässt Variablen
  unbenutzt („declared and not used“) — das ist FEHLER, nicht ROT. `if false && <alte Bedingung>` oder `_ = x` erhält
  die Benutzung. Nach jedem Umbau den Trockenlauf aller Gruppen fahren: umgebaute Zeilen lassen Muster anderer Gruppen
  ins Leere laufen.
- **Drehbücher:** Esc schließt erst das offene Menü, ein zweites Esc hebt die Auswahl auf; die Mitte eines Pfeils ist
  sein Krümmungsgriff (Ziehen dort biegt, statt zu verschieben). Leistenkoordinaten hängen an der Art der Auswahl —
  vorher ein Foto der Lage machen.


## Zwischenablage für Objekte (28.11.2026, Sprint 14, ADR-0045, F-984 bis F-993)

- **Ein Rückfall hat mehr als eine Ursache** (F-984): „kein Halter“ hieß beim Entwurf „kein data-control“; der Halter
  scheitert aber auch an Frist, Start oder Ablösung, während Lesen geht. Ein Merker für den Rückfall gilt nach seinem
  eigenen Zustand (`fensterHaeltKopie`), nicht nach einer vermuteten Ursache.
- **Zerstörendes erst nach dem asynchronen Erfolg** (F-989): Strg+X löscht erst, wenn die Antwort des Kopierens ohne
  Fehler da ist, und nur bei unverändertem Stand — sonst wären die Objekte weg und nirgends.
- **Lage „im sichtbaren Bild“ heißt auch: nicht in einem Streifen** (F-985). Größenvergleiche gegen die Ansichtsgröße
  übersehen Streifen; die Probe ist, ob zwei Ecken in der Ansicht so weit auseinander liegen wie im Original.
- **Frist je Stück ist keine Gesamtfrist** (F-987): Ein tröpfelnder Lieferant hält ein „je 64 KiB höchstens 10 s“ ewig
  am Leben; Lesen braucht Kontext und Gesamtfrist, und die Oberfläche einen Abbruch.
- **Jede neue Goroutine der Oberfläche gehört in Esc, Wechsel und Schließen** (F-988, F-991): Was eine Antwort in die
  Sitzung schreibt, sperrt den Wechsel oder verwirft die Antwort danach, und `zerstoert` wartet auf alles, was Dateien
  schreibt.
- **Prüfen, wo es wirkt** (F-994, Verify): Eine Vorprüfung in der Goroutine kannte die Ziellage nicht und ließ zu
  teure Objekte durch, die erst beim Einfügen verschoben wurden. Eine Prüfung gilt nur für den Zustand, an dem sie
  gemacht wurde — Lage eingeschlossen, nicht nur der Stand des Dokuments.
- **Abbrechen braucht eine Phase** (F-995): „Abbrechen“ ohne Wissen, ob das Schreiben schon begonnen hat, meldet einen
  Abbruch, während die Datei doch entsteht. Ein atomarer Wechsel (lesen → ablegen bzw. → abgebrochen) entscheidet
  genau einmal.

## Speichern unter und Neue Aufnahme (28.11.2026, Sprint 14, ADR-0046, F-1007 bis F-1017)

- **Jeder lange lebende Kindprozess des Editors schließt geerbte Deskriptoren** (F-1013): Strg+N erbte im virtuellen
  KWin drei Deskriptoren ohne CLOEXEC (aus cgo-Bibliotheken; Go selbst setzt CLOEXEC). `exec` schließt sie nicht.
  Weg: internes Argument, und der neue Prozess schließt vor allem anderen ab 3 (`wlclip.SchliesseGeerbteAb`), wie
  der Halter (F-189). Und die Fehlerausgabe nie als Pipe weitergeben (F-325, F-1012).
- **Ein Menüpunkt, der einen Prozess startet, braucht eine Sperre** (F-1008): Gio wiederholt gehaltene Tasten als
  `key.Press`; ohne Zustand startet jede Wiederholung einen Prozess.
- **Eine Kopie mit dem ganzen Original ist privat** (F-1007): Was die Arbeitsdatei nach außen schreibt, bekommt 0600
  wie die Bibliothek (`export.…Privat`), der Export eines flachen Bilds bleibt bei der umask.
- **Ein Test, der Klartext in komprimierten Blöcken sucht, wird nie rot** (F-1014): Felder nach dem Lesen prüfen.
- **Jeder Dialog bekommt eine Naht** (Mutant SU23): Der Export rief das Portal direkt; ein Mutant, der ihn trotz Sperre
  startet, stürzte im Test ab (nil-Kontext, nil-Wecker) statt rot zu werden. Mit Naht `exportDialog` prüft der Test
  die Sperre wirklich.
- **Warten beim Schließen nach dem Wichtigen** (F-1016): Erst das ungesicherte Dokument notspeichern, dann auf
  Nebenarbeiten (Kopie) warten, mit einer Frist, die zur Arbeit passt (2 min wie das Speichern, nicht 5 s).

## Verify, Kritik und Doku-QA zu Speichern unter und Ellipse (28.11.2026, F-1018 bis F-1028)

- **Ein Abtasten ist Aufwand, auch wenn nichts sichtbar wird** (F-1023): Eine Form aus Tausenden Punkten kostet beim
  Zerlegen, nicht erst beim Füllen. Erst prüfen, ob sie das Bild berührt, dann zerlegen, und jedes Teil im Trockenlauf
  zählen — auch beim vollen Strich.
- **Suche im Linienzug binär** (F-1023): `teilzug`/`zugPunkt` liefen je Stück über alle Punkte; bei 14 Punkten des
  runden Kastens egal, bei 1024 je Viertel quadratisch.
- **Ein Ziel kann ein Verweis sein** (F-1018): Wer Orte ablehnt, löst vorhandene Ziele auf, bevor er prüft.
- **Warten beim Schließen braucht einen Ausweg und gehört ans Ende** (F-1019): Erst sichern, was verloren ginge, dann
  warten — und ein weiteres Signal beendet das Warten.
- **Ein neuer Menüeintrag verschiebt Koordinaten in Drehbüchern** (F-1028): Nach neuen Werkzeugen oder Menüeinträgen die
  Drehbücher mit festen Koordinaten nachziehen (`grep -n "klick 62 15\|klick 26 " scripts/drehbuecher/*.txt`).
- **Normative Aufzählungen mitpflegen** (F-1022, F-1025): Ein neues Attribut, das die Version hebt, gehört in jede
  Aufzählung von format.md, nicht nur in seinen Abschnitt.

## Formen von Lupe und Sprechblase (29.11.2026, Sprint 14, ADR-0050/0051, F-1065 bis F-1077)

- **Eine Hülle ist nicht der Körper** (F-1069): Wer bei einer runden Form `Grenzen` auf den Körperrahmen setzt, erbt
  für jede Sichtbarkeitsprüfung die leeren Ecken des Rahmens. Ein Zuschnitt, der nur eine Ecke übrig ließ, brachte den
  Text im Klartext in den SVG-Export, obwohl nichts zu sehen war. Sichtbarkeit (`TextSichtbar`) und Treffer
  (`ImKoerper`) prüfen am Körper selbst; jede neue Form gehört in einen Leck-Test wie
  `TestBlasenformEckeDesRahmensVerraetNichts`.
- **Die Behebung eines Budget-Befunds ist selbst ein Budget-Kandidat** (F-1075): Die Körperprüfung für F-1069 lief
  Stücke · Punkte und ungezählt — bei 60 Nähten je Achse 15 s. Jede neue Schleife über Stücke oder Punkte braucht eine
  Aufwandsklasse (je Achse statt je Stück) und eine Zählung im Trockenlauf, dazu einen Test mit vielen Nähten.
- **Eine neue Eigenschaft gehört in jeden Schlüssel eines Merkers** (F-1065): Das beschnittene Zielbild der Lupe wurde
  bei gleicher Quelle und gleichem Ziel zwischen eckiger und elliptischer Lupe geteilt. Wer eine Eigenschaft einführt,
  die ein Ergebnis ändert, sucht alle Merker und `<use>`-Wiederverwendungen.
- **Ein Abschnitt in der Leiste verschiebt fremde Drehbücher** (F-1067, F-1072): „Shape“ schob die Farbe um 36 px und
  klappte die Ebenen ein; ältere Schritte waren schon seit #369 verrutscht. Nach jedem neuen Leistenabschnitt alle
  Drehbücher mit Leistenkoordinaten im virtuellen KWin nachfahren (`grep -ln "klick 1[34]" scripts/drehbuecher/*.txt`),
  nicht nur umrechnen; Schritte, die einen Abschnitt brauchen, klappen ihn selbst auf.
- **Sollwerte nicht aus Konstanten des Codes ableiten** (F-1066, BF40): Ein Test, der `4*blasenViertelMax` als
  Obergrenze nimmt, sieht eine geänderte Konstante nie. Sollwerte als Zahlen hinschreiben.
- **Ein Wert gehört dahin, wo er wirkt** (F-1074): Eine Form, die nur mit der Spitze Bedeutung hat, gehört auch nur mit
  der Spitze ans Objekt, in die Datei und in die Version; sonst hebt ein Text ohne Spitze die Datei auf Format 2.
- **Aussagen über Rundungen nennen Radius und Abtastung** (F-1073): „Sehne ≤ 0,02 px“ galt nur für die Ellipse, nicht
  für `RundesRechteck` (13 Punkte je Ecke).

## Gedankenblase (29.11.2026, Sprint 14, ADR-0051 Nachträge 3 bis 5, F-1079 bis F-1089)

- **Eine Sperre an einem Zweig einer `else if`-Kette lässt in den nächsten Zweig fallen** (F-1079): `!ohneText` am
  Körper-Zweig schickte die Gedankenblase in den Rechteck-Zweig, der den Rahmen des verborgenen Körpers als `<rect>`
  schrieb. Eine Bedingung, die „nichts schreiben“ meint, einmal vor der Kette auswerten und an jedem Zweig prüfen;
  Leck-Tests prüfen jede Gestalt (`<rect`, `<path`, Text), nicht nur die erwartete.
- **Sichtbarkeit am Rechteck ist für runde Teile zu grob** (F-1083): Das Rechteck um einen Kreis hat leere Ecken wie
  der Rahmen eines runden Körpers (F-1069). Für Kreise reicht der Abstand der Mitte zum sichtbaren Rechteck.
- **Nicht konvexe Flächen über konvexe Teile prüfen**: Die Ausdehnung eines nicht konvexen Vielecks in einem Streifen
  überdeckt die Lücken zwischen seinen Ausbuchtungen. Die Wolke zerfällt exakt in Mitten-Vieleck, Fugendreiecke und
  Fächer (über 180° geteilt); ein Pixeltest über jede Zelle des Rahmens belegt die Gleichheit.
- **Was erst beim Tippen wächst, verdeckt, was beim Klick gesetzt wurde**: Die Standard-Spitze eines Klicks galt dem
  leeren Text; die Wolke wuchs mit dem Inhalt über sie. Vorgaben, die von der Größe abhängen, beim Bestätigen prüfen.
- **Gleitkomma-Entartung über die Endprüfung abfangen, nicht doppelt** (F-1080): Eine Prüfung je Zwischenschritt
  neben einer Endprüfung auf endliche Werte macht jeden Mutanten an einer der beiden grün. Eine Stelle genügt.
- **Eine Behebung schließt die ganze Klasse, nicht nur den gemeldeten Fall** (F-1084, F-1085): F-1083 prüfte die Kreise
  an der Scheibe, ließ aber den Ring ungefüllter Kreise und das Dreieck der eckigen Blase am Rechteck. Bei einer
  Sichtbarkeitslücke alle Schwestern suchen (gleiche Funktion, andere Form, gefüllt/ungefüllt) und gegen das Gezeichnete
  prüfen — in beide Richtungen: nichts gemeldet ohne Pixel, nichts verschwiegen mit Pixel.
- **Der Rand einer Sichtprüfung folgt dem Gezeichneten** (F-1088): Eine Füllung hat keinen Strich, ihr Rand ist nur die
  Kantenglättung (1 px); die halbe Strichbreite gilt nur für Gestrichenes. Ein zu weiter Rand meldet Sichtbares, wo
  kein Pixel ist, und bringt Lage und Maße in den Export.

## Stempel (29.11.2026, Sprint 14, ADR-0052, F-1090 bis F-1100)

- **Ein Attributname gehört schon jemandem** (vor dem Commit gefunden): `s:name` ist der Ebenenname (§8.5); der Name
  des Stempelzeichens kollidierte. Neue Attribute gegen die Ebenen-Attribute halten (`TestFormatSpezifikationAttribute`
  und der Rundlauf der Beispiele fanden es).
- **Überlappende Teile einer Form sind für jede Ausgabe ein Risiko** (F-1090, F-1097): Im SVG deckt eine durchscheinende
  Farbe jede Überlappung doppelt, im Renderer verdoppeln deckungsgleiche Außenkanten die Kantenglättung. Formen als
  ein Vieleck bauen (Gehrung statt überlappender Striche) und mit einem Rastervergleich aller Formen, durchscheinend
  und an gebrochener Lage, festhalten.
- **Abgetastete Kurven in der Darstellung sind Dateigröße aus dem Nichts** (F-1091): 60 KB Datei ergaben 75 MiB SVG.
  Wo SVG ein Element hat (`<ellipse>`), es nehmen; Punkte runden; die Abtastung deckeln.
- **Zwei Untergrenzen an zwei Stellen machen einen Mutanten grün** (F-1094, SP31): Die Stufe hält 4 px mal Faktor,
  der Leser 4 px — eine von beiden genügt.

## Spotlight (29.11.2026, Sprint 14, ADR-0053, F-1103 bis F-1119)

- **Ein Objekt, dessen Zeichnung über seine Grenzen hinausreicht, bricht jede Rechnung, die an `Grenzen` hängt.** Das
  Spotlight füllt das ganze Bild, `Grenzen` ist der helle Bereich (für Griffe und Auswahl richtig). Die Filterfläche des
  Schattens im SVG, das Zwischenbild des Schattens und dessen Kosten hingen an `Grenzen` bzw. am Bildrand (F-1103 bis
  F-1105). Beim nächsten solchen Objekt jede Stelle suchen, die `Grenzen()` für Zeichnen, Filter, Budget oder Export
  nimmt, nicht nur `Reichweite`.
- **Ein Schalter mit zwei Bedeutungen kippt die falsche mit (F-1106).** `schreiber.rundlauf = false` sollte nur die
  `s:`-Attribute weglassen, schaltete aber auch die Näherung des Strichmusters ab — 188 KB statt 700 Byte je Objekt.
  Für eine neue Teilwirkung einen eigenen Schalter (`ohneAngaben`) einführen.
- **Löcher brauchen eine Füllregel, die der Renderer nicht wegnormalisiert.** `raster` drehte jedes Polygon auf
  positive Fläche (gegen gleich gerichtete Teile); ein Loch braucht die Gegenrichtung (`zeichner.gerichtet`). Gio füllt
  im Editor nach der Windungszahl, das SVG nimmt `evenodd` mit dem Loch ganz im äußeren Ring.
- **Eine Erlaubnis im falschen Zweig ist toter Code (F-1108):** Bedingungen mit `e.Type == …` gehören in den Zweig des
  Typs; ein Test mit dem erlaubten Wert (`color: none`) hätte es gezeigt.
- **Eine Sicherheitsreserve gehört an die Bedingung, für die sie steht (F-1111).** `Strich.Breite/2 + 1` galt auch
  ohne sichtbaren Rand und machte einen verborgenen Bereich „sichtbar“. Prüfungen mit den Werten der Voreinstellung
  testen (hier: ohne Rand), nicht nur mit dem Fall der Kritik.
- **Sichtbarkeit runder Formen am Umriss, nicht an der Hülle (F-1117).** Eine Ecke der Hülle einer Ellipse kann im
  Zuschnitt liegen, ohne dass ein Pixel der Form sichtbar ist; `SpotlightBereichSichtbar` prüft Eckpunkte, Umrisspunkte
  und Kanten gegen jedes sichtbare Stück.
- **Ein neues Werkzeug verschiebt die Leiste — auch eine Stunde nach dem Nachziehen (F-1102, F-1116).** Die
  Drehbücher waren für den Stempel nachgezogen, der nächste Commit fügte das Spotlight ein. Zum Werkzeug-Commit gehört
  `grep -n 'klick [0-9]\{1,2\} ' scripts/drehbuecher/*.txt` und der Probelauf der Treffer.


## Papierkorb vieler, Rückfrage, Schlagworte mehrerer, Farbe vom Bildschirm (29.11.2026, Sprint 14, Karten #360, #373, #411, #413; F-1120 bis F-1148)

- **Eine Bestätigung per Wiederholung braucht eine untere Zeitgrenze, und die beginnt bei jedem Auslösen neu.** Entf
  wiederholt sich selbst; „zweimal dieselbe Taste“ bestätigte ohne Sperre sofort (F-1128), mit fester Sperre nach
  800 ms gehaltener Taste (F-1143). Der Test hält die Taste länger als die Sperre.
- **Was eine Frist hat, braucht einen Aufrufer, der in jedem Bild läuft.** `rueckfrageAblauf` hing am Zeichnen von
  Leiste und Ansicht; ohne beide blieb die Frage stehen und hielt die Fußzeile (F-1144). Ablauf-Prüfungen gehören in
  `editor.frame`, nicht in ein Teil, das sich ausblenden lässt.
- **Eine relative Änderung rechnet am Stand der Datei, nicht am Stand der Anzeige.** „Wort hinzufügen“ für mehrere nahm
  die alten Schlagworte aus der Liste der Ansicht; fehlte eine Aufnahme dort oder war die Liste alt, ersetzte die
  Eingabe alles (F-1141). Lesen, Ändern und Schreiben gehören unter dieselbe Sperre (`library.AendereSchlagworte`).
- **Eine gemerkte Menge altert wie eine Markierung.** Wer beim Öffnen eines Felds Pfade merkt, prüft sie beim
  Übernehmen (nur noch gezeigt und markiert, wie `nochMarkiert`, F-887).
- **Ein Fix an einem Zweig: den Geschwisterzweig mit ansehen.** `hsvGemerkt = false` fiel bei „Keine“ am Rand weg
  (F-1125), bei „Keine“ an der Füllung blieb es (F-1145).
- **Rangfolge in eigenen Schleifen, nicht in einem „oder“.** Wo Objekte, getroffene Spotlights und verborgene
  Spotlights nacheinander drankommen, bekommt jede Stufe ihre Schleife; `a || b` in einer Schleife mischt die Ränge nach
  Ebenenfolge (F-1126).
- **Eine haltende Meldung ersetzt die vorige haltende.** Vor einer neuen Halt-Art prüfen, welche Warnung sie verdrängt
  (erledigt: F-1147, 7318134).
- **Antworten aus Goroutinen holt `nachEreignis` ab, nicht `setle`.** Ein Testhelfer, der die Abholfunktion selbst
  ruft, deckt die Verdrahtung nicht (F-1133); der Test ruft `nachEreignis` und braucht dafür Signalwache und Wecker.
- **Eine Antwort, die später kommt, gehört zur Sitzung, die sie angefordert hat.** Beim Start `e.s` merken, beim
  Abholen vergleichen (F-1135) — `uebernimm` ersetzt die Sitzung.
- **Eigener D-Bus im Test mit abstraktem Socket.** `unix:dir=` unter `t.TempDir()` wird im Laufordner der
  Mutationsprobe zu lang („Socket name too long“); `unix:abstract=` hat keinen Pfad (F-1137).
- **Die Ausgangslage der Mutationsprobe zeigt Testfehler, die der normale Lauf nicht zeigt** (Pfadlänge, ein Hinweis,
  der einen älteren Test bricht). Nach neuen Tests die Gruppe fahren, bevor man Mutanten bewertet.

## Rettungskopie, veraltete Indexzeilen, Schlagworte für viele (29.11.2026 abends, Sprint 14, Karten #373, #414 bis #418; F-1142, F-1149 bis F-1155)

- **„Nach dem Fehler nachziehen“ braucht ein Merkmal vom Aufrufer, nicht vom Fehlerwert.** `rescue.UmDatei` sollte bei
  `ErrIndex` die Kopie nachziehen (die Datei ist schon geschrieben). Erste Fassung: bei jedem Fehler auf den Stand der
  Platte — dann auch bei `ErrGeaendert`, und die Kopie hinge an einem fremden Stand und würfe beim Anwenden dessen
  Beschriftungen weg (Kritik #415 K-1). Der Aufrufer, der den Fehlerwert kennt, kennzeichnet ihn
  (`rescue.NachSchreiben`); die tiefere Schicht unterscheidet nur „gekennzeichnet“ und „nicht“.
- **Die Änderungszeit einer Datei ist als Merkmal „veraltet“ schwach.** Jeder spätere gelungene Schreiber verdeckt sie
  (K417-1), ein Stempel „jetzt“ verdeckt, was während des Laufs geändert wurde (V-1), und eine Grenze je Lauf kommt
  bei gleichen Zeiten nie weiter (V-3). Abhilfe: Merker im Prozess für den eigenen Fall, Zeit nur für fremde
  Prozesse; nach Zeit sortiert lesen, bei Gleichstand weiter; die Wasserlinie knapp unter die erste ungelesene, nie
  auf „jetzt“.
- **Eine Zeit für die Wasserlinie unter der Sperre neu lesen.** Die Zeit beim Lesen kann später liegen als die jetzige
  (Datei inzwischen zurückdatiert); dann fiel sie unter den Index (gefunden vom Test zu F-1155).
- **`os.Chmod` auf einen Ordner taugt nicht, um einen Schreibfehler zu erzwingen, wenn der Code den Ordner selbst
  wieder einrichtet** (`eigenerOrdner` setzt 0700). Ein Ordner an der Stelle der Datei erzwingt den Fehler sicher.
- **Ein Abbruch, den die Meldung verspricht, muss auf jedem Weg erreichbar bleiben.** „Press Esc to stop“ galt nur in
  der Ansicht, die sich aber während der Arbeit schließen ließ (Kritik F-1142 Befund 1); das Fenster-Schließen wartete
  5 s und riss dann mitten in einer Datei ab (Befund 2). Esc-Ziel offen halten und den Abbruch auch beim Schließen
  setzen.
- **Eine Rückfrage hängt am Feld, das sie gestellt hat.** Jedes Schließen des Felds (Klick, Rechtsklick, Neulesen,
  Schließen der Ansicht, Esc) vergisst sie, sonst steht „Enter zum Bestätigen“ über einem Raster, in dem Enter etwas
  anderes tut (Befund 4). Ein Helfer für alle Wege (`feldSchliessen`).
- **Ein gesetzter, nie gelesener Merker ist ein überlebender Mutant mit Folgen.** `abgebrochen` wurde gesetzt, die
  Meldung erkannte den Abbruch aber nur indirekt und hielt ihn bei einem früheren Fehler für einen Fehlschlag
  (Befund 3).
- **Fristfehler beim Verbinden sind keine Aussage über den Dienst.** Scheitert das Verbinden, weil der Kontext endet,
  ist das Frist oder Abbruch, nicht „kein Farbwähler“; und der Lesefehler der vom Kontext geschlossenen Verbindung
  kann den Kontextfehler überholen — nach dem Aufruf `ctx.Err()` prüfen (F-1149, Kritik #414).
- **Fundstellen in der `.pot` verschieben sich mit jeder neuen Zeile vor einem übersetzten Text.** Nach jeder Änderung an
  einer Datei mit `i18n.T` die volle Suite fahren oder `TestVorlage` — der Commit 0d31700 brach die CI damit.
- **Zwei Commits aus einer Datei mit Änderungen beider Karten:** vorübergehend die fremden Zeilen auf HEAD zurück,
  committen, dann den vollen Stand aus der Kopie unter `tmp/` zurückholen — kein `git add -p` im Agentenbetrieb.
- **Wer einen verdrängten Zustand zurückholt, prüft seinen Grund, nicht nur sein Alter** (F-1159, Kritik 7318134 K-1).
  Die Rückfrage merkte die haltende Fenster-Warnung und holte sie zurück, solange `Meldung.Frisch` galt; dass inzwischen
  ein anderes Programm die Zwischenablage übernommen hatte, sah sie nicht. Die Stellen, die eine Meldung auflösen
  (`meldungHaelt == haltFenster`), erreichen eine gemerkte Kopie nicht — beim Zurückholen die Bedingung neu prüfen.
- **Jeder Weg, der ein Feld schließt, geht über den einen Helfer** (F-1163): ein direktes `b.bearbeite = ""` in einem
  Seitenzweig ließ die Rückfrage scharf, obwohl `feldSchliessen` genau dafür da war.
- **Portal-Antwortcodes nicht nach der Spezifikation allein deuten** (F-1178, Kritik 3245c15 K-1): xdg-desktop-portal-kde
  gibt bei `Print` auf einen Drucker den Exit-Code von `lpr` so zurück, dass Erfolg als Code 2 und ein `lpr`-Fehler als
  Code 1 („abgebrochen“) ankommt. Vor dem Auswerten den Quelltext des Backends lesen; Echtprobe auf echtem Drucker.
- **Bus-Tests mit eigenem `dbus-daemon` hören auf einem abstrakten Socket** (`unix:abstract=…`), nie auf `unix:dir=` unter
  `t.TempDir()`: Im Mutantenbaum wird der Pfad zu lang („Socket name too long“), und alle Mutanten des Pakets landen in
  FEHLER statt ROT.
- **Jedes Warten im Test hat eine Frist** (`select` mit `time.After`, Schleife mit Ende): Ein Mutant, der das Signal nie
  setzt, hängt sonst 10 Minuten bis zum Test-Timeout (HÄNGT zählt rot, kostet aber den Lauf).
- **Testgoroutinen enden vor dem Zurücksetzen der Nähte**: Startet ein Test eine Goroutine, die eine Naht erst später
  liest, und kehrt vorher zurück, ruft sie nach dem `Cleanup` die echte Funktion (hier: das echte Druck-Portal, Panic
  „nil context“). Auf ihr Ende warten (`<-fertig`).

## Weichzeichnen (30.11.2026, Sprint 14, ADR-0058, Karte #331)

- **Rechenkerne gegen eine einfache Referenz prüfen, nicht gegen Eigenschaften.** Die Tests „außen unverändert, innen
  grau, gleichmäßige Fläche bleibt gleich, mehrere Kerne wie einer“ ließen acht Mutanten durch, darunter eine
  senkrechte Summe, die schon überschriebene Zeilen abzog. Erst `referenzWeich` (je Wert das Fenster neu aus einer
  Kopie) mit Gleichheit auf Zufallswerten fängt sie.
- **Toleranz-Tests prüfen das Optimum, nicht nur „nah genug“.** `|σ_Kästen − σ| ≤ 0,6` hielt auch die falschen
  Kastenbreiten aus; der Vergleich mit allen Mischungen aus `wl` und `wl+2` fängt sie — die Basisbreite dafür im Test
  unabhängig rechnen, sonst prüft er den Fehler gegen sich selbst.
- **Ganzzahldivision je Wert ist teuer:** Kasten-Mittel über den Kehrwert (`teiler`, exakt für Breiten < 256 und
  16-Bit-Summen, Test über alle Zähler) und senkrecht zeilenweise mit Ring statt spaltenweise: 4K von 0,53 s auf 0,11 s.
- **Ein neues Werkzeug kostet eine Zeile in F1 und Platz in der Werkzeugleiste:** `TestHilfeZeigtImStartfensterAlleZeilen`
  verlangt ein neues Paar (`hilfePaare`), `werkzeugKnopfMinDp` sinkt (jetzt 12), Tests mit festen Fensterhöhen für die
  Farbliste rücken nach (#223 soll das mit Werkzeug-Gruppen beenden).
- **Was Pixel aus der Nachbarschaft mischt, teilt an Streifenkanten** (F-1198, F-1212): Ein Rahmen über einer Naht ist
  im Original breiter als das Gezeigte; Weichzeichnen und das Mittel des Mosaiks rechnen je sichtbarem Stück. Größen
  für Stärke und Mindestmaß kommen aus der Ansicht, die Pixeldichte aus dem Original (F-1197, F-1210).
- **Hängt eine Schwärzung von den Angaben ab, ist die Reihenfolge in der Rettung Teil der Sicherheit** (F-1198,
  ADR-0029 Nachtrag 14): erst Angaben, dann Schwärzungen.
- **Ein Schutz macht Mutanten gleichwertig:** Nach dem Gürtel `if r.Empty()` waren die Kanten-Mutanten WZ42/WZ43
  wirkungslos — streichen und im ADR sagen, warum, statt einen Test zu erzwingen, der den Schutz umgeht.

- **Nachträge an ADRs mit Edit anhängen, nie mit Write** (30.11.2026, gefunden beim Sitzungsstart): Commit 636b5f4 hatte
  ADR-0022 und ADR-0058 mit nur dem neuen Nachtrag überschrieben, über 200 Zeilen Entscheidung waren weg und die Prüfung
  sah es nicht. Vor jedem Doku-Commit `git diff --numstat` lesen: Ein Nachtrag löscht keine Zeilen.

## Leinwand erweitern (30.11.2026, Sprint 14, ADR-0059, Karte #337, F-1217 bis F-1224)

- **Eine neue Grenze, die von zwei Angaben zusammen abhängt, verlangt einen Schritt für beide** (F-1218): Die Größe
  der Ansicht hängt an Zuschnitt und Streifen; wer erst den Zuschnitt setzt, prüft einen Zwischenstand, der nie
  gespeichert war, und lehnt eine gültige Datei ab. Lesewege über `SetzeAnsicht`.
- **Wo eine Fläche dazukommt, die nicht zum Original gehört, gehören Maße ans Original** (F-1217, F-1219): Mindestgröße,
  σ und Mindestrest maßen an der Ansicht samt Rand. Jede Rechnung „am Sichtbaren“ hat zwei Teile: ohne Verborgenes
  (Streifen) und ohne Fremdes (Rand).
- **Testobjekte brauchen Abstand zu jeder Sichtbarkeitsgrenze** (LW47): Eine Ellipse, die 1 px vor dem Original endete,
  galt mit dem Saum von 1 px auch am Original gemessen als sichtbar; der Mutant überlebte.
- **Gio glättet Kanten von Ausschnitten**: Mehrere aneinanderstoßende Clip-Flächen zeigen bei gebrochenem Zoom
  Haarlinien des Grunds; die Flächen um 1 px überlappen lassen und auf die Bildfläche begrenzen.
- **Maß und Ort trennen** (F-1225): Die Behebung von F-1217 schnitt den Rahmen aufs Bild und rechnete daraus auch den
  Bereich — damit begann er an einer Naht an der Bildkante, und der verborgene Streifen fiel heraus (F-223). Wo eine
  Rechnung zwei Fragen beantwortet (wie groß? welche Pixel?), jede aus ihrer eigenen Größe rechnen. Ein Verify nach der
  Behebung durch ein anderes Modell hat das gefunden.
- **Abgeleitete Flächen brauchen dieselbe Grenze wie die Hauptfläche** (F-1227): Die Ansicht war begrenzt, die
  Vollansicht des Zuschneidens (Rechteck um Original und Zuschnitt) nicht — bis zum Vierfachen.

## Bildgröße ändern (30.11.2026, Sprint 14, ADR-0059 Nachträge 3 und 4, Karte #419, F-1231 bis F-1238)

- **Eine zweite Größe desselben Bilds verlangt, jede Zahl nach außen zu benennen** (F-1231, F-1235): Mit der
  Ausgabeskala gibt es Ansicht und Ausgabe. Jede Stelle, die width/height nennt oder Koordinaten erklärt (JSON,
  MCP-Ergebnis, MCP-Werkzeugbeschreibung, agents.md), braucht die Antwort „welche der beiden?“ — sonst trifft eine
  Schwärzung die falsche Stelle. Nach dem Verhalten suchen („width“, „visible image“, „reports“), nicht nach dem Feld.
- **Texte, die ein Agent liest, sind Schnittstelle** (F-1236): Die Beschreibung von `annotate` verwies auf die Größe
  von `export`, nachdem `export` auf die Ausgabegröße umgestellt war. Werkzeugbeschreibungen stehen im Code, nicht in
  docs/ — beim Doku-Nachzug mit durchsuchen und durch einen Test halten (`TestMcpBeschreibungenSkala`).
- **Eine Angabe, die begrenzt wirkt, hat zwei Werte** (F-1236): Die gespeicherte Skala (400 %) und die wirksame
  (363 % bei 6K) unterscheiden sich; wer zum Umrechnen einlädt, nennt den Weg über die wirklichen Größen.
- **Fremdbibliothek am Speicher messen, nicht nur an der Zeit** (F-1232): x/image/draw legte 32 Byte × Zielbreite ×
  Quellhöhe an; das Budget zählte Zeit, nicht Speicher. Eigener Filter in Bändern, bitgleich unabhängig von Band und
  Kernzahl, Fremdbibliothek als Bezug im Test. Bänder mit voller Quelle an x/image/draw zu geben spart nichts: es
  rechnet den waagerechten Durchgang je Band ganz.
- **Größen ganzzahlig rechnen, wenn eine Spezifikation sie nennt** (F-1233): Gleitkomma-Runden ergab 14 statt 15; die
  Formel `(g·p + 50) / 100` gehört wörtlich in die Spezifikation (Rundungsart nennen, nicht „round“).
- **Unerreichbaren Schutz entfernen und den Beweis in den Kommentar schreiben** (SK41): Die Abzugsschleife war nicht
  rot zu bekommen; statt eines erzwungenen Tests die Schranke beweisen (x·y ≤ gx·gy·f²) und zufällig nachprüfen.
- **Jede Aufrufstelle einer erweiterten Signatur braucht ihren Test** (F-1237): `gibPfadAus` bekam `skala`; der
  Fehlerpfad nach dem Schreiben (F-441) blieb ohne Test, ein Mutant dort überlebte.
- **Mutant, der abstürzt, ist kein roter Mutant** (SK49): Ein Indexfehler in einer Goroutine beendet das Testprogramm
  ohne `--- FAIL`, das Werkzeug meldet FEHLER. Mutanten so wählen, dass sie falsch rechnen statt abzustürzen.
- **Namen für `-nur` nie per Shell aus der JSON ziehen** (30.11.): Ein leerer Name ließ `scripts/mutanten -nur ""`
  alle 3235 Mutanten starten (13 min, 5,9 GB Laufordner). Namen wörtlich eintragen oder vorher auf leer prüfen.

## Bildeffekte (30.11.2026, Sprint 14, ADR-0060, Karte #336, F-1239 bis F-1246)

- **In rsvg/cairo schneidet `clip-path` jede Ebene für sich geglättet** (88ed9135, vor dem Commit gefunden): Zwei
  übereinanderliegende Ebenen am Rand einer runden Kontur deckten zusammen 0,55 statt 0,33. Eine `<mask>` wirkt auf
  die Gruppe als Ganzes. Wer einen SVG-Export gegen den Renderer rastert, legt ein Objekt über die Kante.
- **Eine Filterfläche schneidet nach jedem Schritt** (F-1239): Erst weichzeichnen, dann versetzen verliert, was die
  Unschärfe außerhalb der Fläche hatte, und der Schnitt wandert mit dem Versatz ins Bild. Erst versetzen, dann
  weichzeichnen — wie der Renderer. Ein Vergleichstest mit großer Toleranz und deckendem Rahmen sieht das nicht; ein
  halbdurchsichtiger Rahmen zeigt den Schatten darunter.
- **Voreinstellung mal Faktor braucht die Grenze** (F-1242): Was mit dem Faktor des Originals wächst, kommt bei
  Riesenbildern über die Prüfung, und ein Menüschalter tut dann still nichts. Klemmen und mit Faktor 15 testen.
- **Neue Menüeinträge verschieben Drehbücher, die mit „Ende“ navigieren** (88ed9135): `leinwand-337` traf seit
  #419 nicht mehr „Leinwand“, unbemerkt, weil keiner es nach #419 fuhr. Nach jedem neuen Eintrag in einem Menü alle
  Drehbücher suchen, die dieses Menü mit Pos1/Ende ansteuern, und fahren.
- **Größe nach außen heißt auch Lage** (F-1243): Wer das Bild nach außen vergrößert (Rahmen, Schatten), muss Agenten
  neben dem Versatz die Bezugsgröße nennen, sonst lässt sich der wirksame Faktor einer begrenzten Ausgabe nicht
  bestimmen.
- **Was im Frame rechnet, braucht eine Obergrenze wie das Speichern** (F-1240, behoben in #421): Die Vorschau lief durchs
  Budget, das nur für das Rendern im Hintergrund gedacht ist; eine präparierte Datei fror das Fenster 24 s ein. Heute:
  über 4 Mi Pixel rechnet eine Goroutine, höchstens eine zugleich; das alte Bild bleibt bis zum neuen stehen (siehe
  „Eine Rechnung im Hintergrund je Ergebnis“).
- **Stückweise rechnen und bitgleich bleiben geht mit ganzen Zahlen, nicht mit laufenden Summen in Gleitkomma** (#421,
  ADR-0060 Nachtrag 3): Ein Kastenfilter als laufende Summe in float32 hängt von ihrem Anfang ab — ein Ring oder eine
  Kachel ergibt andere Bits als die ganze Zeile. Ohne Teilen zwischen den Durchgängen bleibt alles ganzzahlig (Weich 200
  passt in uint64), geteilt wird einmal am Ende; dann ist jedes Rechteck mit der Reichweite als Rand exakt. Testen:
  ganze Fläche gegen Kacheln verschiedener Größe und gegen eine direkte 2D-Faltung ohne laufende Summen.
- **Over mit Deckkraft 255 ist eine Kopie** (#421): `draw.Over` auf `*image.NRGBA` läuft über den langsamen
  Allgemeinweg; unter geprüft deckenden Pixeln ergibt `draw.Src` dieselben Bits (8K 0,52 s → 0,07 s). Ohne Schatten
  darunter aber nie Over statt Src: der Umweg über vormultipliziert ändert durchscheinende Pixel. Und nie „alles oder
  nichts“ prüfen (F-1254): Ein einziges durchsichtiges Pixel (Naht-Spalt, Rand) kippte den schnellen Weg; je Kachel
  und je Lauf entscheiden, und Messungen mit dem Normalfall statt dem Bestfall nennen.
- **Ein neuer Knopf erbt keine Sperren** (Kritik #319, F-1261/F-1262): Die Schalter der Fußzeile wirkten hinter der
  Übersicht F1 und während des Speicherns, weil die Sperren am Menü hingen, nicht an der Handlung. Gio bedient die
  Leertaste am fokussierten Knopf selbst — die Sperre gehört in die Auswertung des Klicks, für alle Wege zugleich.
- **`go run ./scripts/testsprung` ohne die Build-Tags starten** (30.11. abends): Mit `GOFLAGS=-tags=novulkan,nox11` in
  der Umgebung lief es ohne Ausgabe durch, die Suite schien leer. `GOFLAGS= go run ./scripts/testsprung …` setzen.
- **Vorschau-Rechnungen melden keinen Speicherfortschritt** (F-1273): `saveprogress.Puls` gehört nur in Rechnungen fürs
  Speichern; eine Goroutine daneben hielte die Frist eines gleichzeitigen Speicherns künstlich am Leben.
- **Zwei Wege eines Umschalters nie ohne Prüfung dazwischen** (#319, Mutant FS8): Leertaste und Enter nacheinander auf
  denselben Schalter — schalten beide, steht er wieder wie vorher, und der Test ist grün. Nach jedem Weg prüfen.
- **Während ein Prüf-Agent läuft, keinen anderen Strang im selben Baum umbauen** (Verify 72db1250, F-790): Der Umbau der
  Fußzeile (#319) entfernte `canvas.FeldFarbe`, während der Verify `./internal/ui` im Hauptbaum testen wollte — der
  Baum baute nicht, der Prüfer musste eine Kopie per `git archive` anlegen. Entweder warten oder die zweite Karte in
  einem Worktree beginnen; Doku darf parallel laufen.
- **Eine Rechnung im Hintergrund je Ergebnis, nicht je Auslöser** (F-1253): Startet jede Änderung eine Goroutine,
  stapeln Tastenwiederholung und Regler sie ohne Grenze. Eine läuft, der jüngste Wunsch wartet, das alte Bild bleibt
  bis zum neuen stehen.
- **Mutantendateien nur über den Namen ändern, nie über die Stelle in der Liste** (Sitzungs-QA 30.11.): Ein
  Python-Nachzug über `m[49]` statt über den Namen überschrieb „Rettung ohne Effekte“ mit dem Muster von „export
  ohne offset“; erst der Trockenlauf fiel auf. Nach jedem Nachzug `-trocken` und `git diff` der JSON-Datei ansehen.
- **Ein Feld, das „mit Effekten“ verspricht, braucht die Bedingung „Größe weicht ab“, nicht „Lage weicht ab“**
  (F-1249): Ein Schatten nach rechts unten vergrößert das Bild, ohne die Ansicht zu verschieben.

## Ziehen nach außen, Zuschneiden mit Enter, Ebenenliste (02.12.2026, Sprint 14, ADR-0061, ADR-0023 Nachtrag 23, ADR-0032 Nachtrag 1, Karten #340, #422, #314)

- **Flatpak-Programme lesen keine Datei-Adressen außerhalb ihrer Freigaben** (Echtprobe #340): Gmail in Chrome/Vivaldi
  (Flatpak) bekam eine `text/uri-list` auf `~/.cache/…` und meldete 0 Bytes. Der Weg ist die Dateiübergabe des
  Dokumenten-Portals (`org.freedesktop.portal.FileTransfer`, MIME `application/vnd.portal.filetransfer`, Schlüssel mit
  NUL wie GTK). Vor einer Fehlersuche „andere Partition“ fragen: Läuft das Ziel als Flatpak (`flatpak list --app`)?
- **Gio setzt die Wayland-Kennung auf den Namen der Programmdatei** (Echtprobe #340): Ein Bau nach `tmp/schnapp-340`
  zeigte in KDE das Wayland-Ersatzsymbol. `app.ID` fest setzen und gegen den Namen der Desktop-Datei testen.
- **Nach `start_drag` gibt es kein Loslassen** (Kritik #340 K-1): Der Compositor nimmt den Zeiger; Gio behielt die
  gedrückte Taste in `pointerBtns`, der nächste Rechtsklick trug `Primary|Secondary`, Kontextmenüs blieben aus. Jeder
  Weg, der den Zeiger abgibt, vergisst die Tasten.
- **Ein Druck merkt seinen Gegenstand, nicht seine Stelle** (K-8): Zwischen Drücken und Ziehen kann eine Liste
  nachrücken; der Index trifft dann eine andere Aufnahme.
- **Ein Ordner im Cache kann ein Verweis sein** (K-4): Vor Schreiben und Räumen `Lstat`, eigener Benutzer, 0700 —
  sonst räumt ein Start fremde Dateien hinter einem Symlink.
- **Gruppen in einer Liste brauchen zusammenhängende Mitglieder** (#314): Ein Kasten pro Gruppe geht nur, wenn die
  Mitglieder im Stapel beieinander liegen; Strg+G holt sie zusammen (ein Schritt mit `document.Neuordnen`), und weil das
  die Stapelfolge ändert, sagt es die Fußzeile (Andi: „dezent, aber sichtbar“). Getrennte Teile (ältere Dateien) bekommen
  je einen Kasten statt einer Sonderregel.
- **Muster als SVG mit den echten Symbolen** (#314, #317): Die Pfade aus `internal/icons` über einen Overlay-Test
  (`go test -overlay`) holen, das Muster in Python als SVG setzen, mit `rsvg-convert` rastern — schnell, nichts im Repo,
  und Andi sieht die echten Symbole.
- **Mutanten mit „unbenutzter Variable“ bauen nicht** (#314): `if i == oben` → `if true` lässt `oben` unbenutzt; der
  Lauf meldet FEHLER statt ROT. Den Ausdruck erweitern (`if i == oben || i >= 0`), nicht ersetzen.
- **Ein offener Zustand gilt nur für den Stand, an dem er entstand** (#422): Der offene Zuschnittrahmen merkt den
  Dokumentstand; jede Änderung (Rückgängig, Wiederholen) macht ihn ungültig, statt ihn auf ein anderes Bild anzuwenden.

## Farbvorschau, Überlagerung der Leiste (03.12.2026, Sprint 14, ADR-0031 Nachtrag 17 Punkte 14 und 15, Karten #428 Teil d, #433, F-1308, F-1319 bis F-1324)

- **gofmt richtet Endkommentare benachbarter Zeilen aus und bricht damit fremde Mutanten-Muster** (#433): Eine neue
  Zeile mit Endkommentar neben `e.merkeVerlassene() // …` verschob dessen Leerzeichen; die Muster KM17 und V12 fanden
  die Zeile nicht mehr. Neue kommentierte Zeilen nicht direkt neben fremde kommentierte Zeilen setzen, und nach jedem
  `gofmt -w` alle Gruppen trocken prüfen (`scripts/mutanten -trocken`), nicht nur die eigene.
- **Gio bedient die Leertaste am Knopf mit Fokus selbst, beim Loslassen** (F-1321, F-1323): Wer einen Knopf aus
  `leertastenZiele` nimmt, verliert die Sperre in `tasten`; hinter Übersicht und Tafel wirkte er dann. Die Sperre gehört
  in die Auswertung des Klicks (`Clicked(gtx) && !e.hilfeOffen`), und jeder Test der Leertaste schickt Press **und**
  Release. Bei einer neuen Sperre alle Knöpfe derselben Art mitnehmen (Überschriften, „▸“), nicht nur den gemeldeten.
- **Eine Überlagerung über der Leinwand muss jeden Modus kennen, der im Bild gezogen wird** (F-1319, F-1323): Pipette
  und Bereich der Texterkennung brauchen den Klick daneben; die Fläche, die die Überlagerung schließt, fehlt dann, und
  Esc gehört zuerst dem Modus. Beim nächsten Bildmodus (Bereich, ADR-0063) dieselbe Ausnahme setzen.
- **Ein Testklick „daneben“ mit festen Koordinaten kann ein Feld der Leiste treffen** (#433): Der Klick über der Leiste
  der letzten Aufnahmen traf ein Feld mit Liste; ein Kürzel danach blieb wirkungslos, weil die Liste offen war. Nach
  einem Klick prüfen, dass keine Liste offen ist, und Punkte aus dem Aufbau rechnen.
- **Codearbeit, während ein Sub-Agent Drehbücher fährt, im Worktree** (F-790, #433): `probe.sh` baut den Hauptbaum;
  halbfertiger Code dort verfälscht seine Läufe. Fix im Worktree unter `tmp/sprint14/`, Mutanten dort fahren
  (`-wurzel ../..` aus dem Worktree), danach per Squash zurück. Drehbücher erst nach dem letzten Umbau nachziehen lassen.
- **Beim Streichen einer Oberfläche die Probedateien mitnehmen** (F-1324): Zwei Drehbücher beschrieben nach Teil d ein
  Farbpaar, das es nicht mehr gab. Beim Entfernen eines Bedienelements `git grep -l <Name>` über `scripts/drehbuecher`.
- **Nach einer Annahme den ganzen ADR nachziehen, nicht nur den Status** (F-1324): Fragen-Abschnitt, Teile und
  Konsequenzen widersprachen Andis Antworten. Mit der Annahme die Fragen als beantwortet umschreiben und jede neue
  Festlegung in Umsetzungsteile und Konsequenzen eintragen; Tastenkürzel gegen `internal/ui/kuerzel.go` prüfen.

## Ebenenliste: Kontextmenü, Ablegen in Gruppen (03.12.2026, Sprint 14, ADR-0032 Nachtrag 3, Karte #424, F-1284, F-1285, F-1325)

- **Zielstellen aufzählen statt aus der Zeigerlage ableiten** (#424): Mit Gruppen hat eine Lücke zwischen Zeilen zwei
  Bedeutungen (im Kasten / heraus). Eine Liste möglicher Stellen mit eigener Fanghöhe und eigener Linienlage
  (`ebenenZiele`, `zielBei`) macht jede Bedeutung prüfbar; „ändert das Ablegen etwas?“ fragt die Logik einmal je Ziel.
- **Die wirksame Gruppe vergleichen, nicht die rohe Kennung** (K-1): Löschen räumt die Kennung des Partners einer
  Zweiergruppe nicht ab; wer `Ebenenwerte().Gruppe` vergleicht, sieht eine Gruppe, die die Liste nicht zeigt.
- **Was im Ereignis die Lage verschiebt, gilt erst im nächsten Bild** (K-3): Mitblättern im Drag-Ereignis, Ziel aus
  den Zeilen des vorigen Bilds — das Ziel nach dem Aufbau aus der letzten Zeigerlage neu bestimmen (wie `ueber`, B-5).
- **Testereignisse ohne Zeit sind Doppelklicks** (#424): Zwei Drücke auf dieselbe Zeile mit `Time` 0 erfüllen die
  Doppelklick-Grenze; ein Ziehen im Test begann dann eine Umbenennung. Vor jedem Zug `letzter.id` zurücksetzen.
- **Ein Kontextmenü am rechten Rand deckt die rechte Leiste** (K-2): Der zweite Rechtsklick auf eine andere Zeile trifft
  meist das Menü selbst; erreichbar ist er nur außerhalb seiner Höhe. Tests dafür an einer Zeile unter dem Menü.
- **Ein Takt, der nichts bewirkt, darf nicht laufen** (#426 K-1): Das Überfahren eines blassen Pfeilfelds am Anschlag
  weckte das Fenster alle 60 ms. Wiederholte `InvalidateCmd{At}` nur, solange die Handlung noch etwas ändern kann.
- **Gio lässt den Fokus einer nicht angemeldeten Klickfläche fallen** (#426 K-2): Eine weggerollte Zeile mit Fokus bleibt
  im Ausschnitt ohne Fläche angemeldet (kein Klick möglich, Fokus und Enter bleiben).
- **Ein Ausschnitt, in dem Zeilen und Felder liegen, muss auch das Rad-Ziel tragen** (#426): Das Rad über einer Zeile
  erreicht die Listenfläche nur, wenn die Zeilen Kinder ihres Ausschnitts sind (Gio liefert an die Vorfahren im
  Trefferbaum, nicht an Geschwister).
- **Wer einen Teil nicht zeichnet, leert seinen Klickzustand** (Verify V-1, F-1327): `zeichneSeitenleiste` kehrte bei
  eingeklappter Leiste vor dem Leeren der Ebenenzeilen zurück; ein neuer Leser (`kontextErneut`) fand die alten Rahmen.
  Jeder frühe Ausstieg aus dem Zeichnen setzt die Rahmen der Teile zurück, die er überspringt.
- **Eine Überlagerung deckt die Leinwand auch für Zweitwege** (V-2): Neben dem Klick daneben gilt das für jeden Weg,
  der einen Punkt im Fenster der Leinwand zuordnet (zweiter Rechtsklick, Ziehen, Rad).

## Messungen in der echten Sitzung (03.12.2026, Karten #386, #395)

- **Messbau in einer Worktree-Kopie, nie im Hauptbaum** (`git worktree add --detach tmp/sprint14/messbau HEAD`, dort eine
  Datei mit der Messung, `go build` nach `tmp/`): Der Hauptbaum bleibt sauber, die Mutanten und Tests laufen weiter,
  und der Rückbau ist `git worktree remove --force <voller Pfad>`.
- **Ergebnisse:** Der Mauszeiger kostet bei der Aufnahme aller Monitore nichts Messbares (rund 80 ms mit und ohne);
  KWin blendet ein minimiertes Fenster in unter 150 ms aus (schon die erste Aufnahme nach `ActionMinimize` zeigt es
  nicht mehr) — gemessen ohne Minimier-Animation; mit Animation reicht das nicht (ADR-0046 Nachtrag 4, Karte #448).
  Lehre: Eine Messung von Zeiten in der echten Sitzung nennt die Einstellungen, unter denen sie lief. Eine Aufnahme des ganzen Bildschirms dauert rund 110 ms, das PNG-Kodieren rund 130 ms; wer in einem
  50-ms-Takt messen will, kodiert erst nach der Reihe.
- **Messbilder zeigen Andis echten Bildschirm**: nur unter `tmp/`, nach der Auswertung löschen, nie einchecken.
- **Ein Go-Modulcache ist schreibgeschützt**: Hat ein Kritik-Agent mit eigenem HOME Module nachgeladen, räumt
  `GOMODCACHE=<voller Pfad> go clean -modcache` ihn, nicht `rm -r`. Kritik-Agenten den Standard-Cache lassen (HOME und
  GOCACHE nicht umsetzen), sonst laden sie Module aus dem Netz nach.

## Zieh-Kopien, „More options“, Rand, Echtprobe Strg+N (03.12.2026, Sprint 14, Karten #423, #395, #371, #429)

- **Ein Pfad, den ein Portal einmal freigab, zeigt nie auf eine andere Kopie** (#423, ADR-0061 Nachtrag 7): je Ziehen ein
  eigener Unterordner `drag/z-<Zufall>/` (`os.MkdirTemp`), keine Datei wird neu beschrieben.
- **„Ist das noch die Quelle?“ fragt das Dokument, nicht den Pfad** (F-1328): Speichern als neue Aufnahme (Datei von
  außen, einfaches Bild, Ausweichen) ändert `e.pfad()`, das Dokument bleibt. Pfade zusätzlich über die Bibliothek
  vergleichen wie `istOffen` (Verweise).
- **Räumen nimmt Reste und Speicher mit** (F-1329, F-1330): `.schnapp-export-*` eines abgebrochenen Schreibens hielt den
  Ordner fest; das PNG im Speicher und die Portal-Übergabe gingen nach dem Räumen weiter hinaus. Wer Daten zurückzieht,
  zählt alle Kopien auf: Datei, Speicher, Übergabe.
- **Räumen im Hintergrund braucht im Test ein Warten** (`TestZiehKopienPfadwechsel`): `ziehKopienPruefen` räumt per
  Goroutine; nur `ziehKopienRaeumen(true)` räumt im Aufruf.
- **Ein Ausblende-Kästchen ändert nichts an der Wirkung, aber an allen Leistentests** (#371): Sieben bestehende Tests
  griffen auf jetzt verborgene Zeilen zu; der Testhelfer `mehrOptionenAn` schaltet es für alle Werkzeuge an. Neue
  Schalter brauchen den Test „hinter der Übersicht F1“ (F-1333) und eine Regel für die Mehrfachauswahl (F-1334).
- **Vollbild minimiert Gio nicht** (F-1332): Modus aus `app.ConfigEvent` merken (`editor.fensterModus`), sonst meldet die
  Fußzeile ein Minimieren, das nie stattfand. Gio führt „minimiert“ selbst und hob es nur bei `wl_surface.enter` auf;
  KWin schickt das beim Zurückholen nicht (Patch: beim Tastaturfokus). Echtprobe Andi: „beide male weg“.
- **Mutanten-Muster altern mit jeder Behebung** (`-trocken` nach jedem Umbau): Nach den Kritik-Fixes passten zwölf
  Muster nicht mehr, drei neue bauten nicht („declared and not used“). Ein Mutant, der eine Variable stilllegt, braucht
  `_ = x`. Der eigene Build-Cache der Mutanten wächst über 8 GiB: `GOCACHE=<voller Pfad>/tmp/mutanten/gocache go clean -cache`.
- **Warteschleifen auf eine Ausgabe-Datei nie mit `tail -1`** (Sitzung 03.12.): die letzte Zeile war „exit status 1“
  statt „Summe“, die Schleife lief weiter, bis sie per TaskStop beendet wurde. Auf Benachrichtigungen verlassen.
- **Große Querschnitts-Karten in Teile schneiden, bevor der Kontext knapp wird** (#429/#430): Erst ADR und Modell
  committen (keine halbe Wirkung, niemand schreibt den Rand), Format/Renderer/Editor in einem frischen Chat.

## Mauszeiger-Schalter, Einstellungsarchiv (03.12.2026 abends, Sprint 14, ADR-0043 Nachtrag 1, ADR-0064, Karten #386, #425, F-1349 bis F-1365)

- **Ein Schalter, der auf die nächste Aufnahme wirkt, gehört allen Fenstern** (F-1349): Nach Strg+N gibt es regelmäßig
  zwei Fenster. Anders als `[library] bar` (nur das eigene Fenster) liest der Schalter deshalb bei jedem Öffnen des
  Menüs frisch (`menueFrisch`), auch beim Wechsel per Überfahren — eine kleine Datei, nur beim Öffnen.
- **Titelmenüs mit Schaltern rollen nicht zum aktiven Eintrag** (F-1354): `aktivZeigen` war für Auswahllisten gedacht;
  ein Schalter im Menü Datei schob „Open…“ im niedrigen Fenster aus dem Bild. Zum aktiven Eintrag rollen nur Listen mit
  einer Wahl (Auswahllisten, Menü Werkzeuge). Ein Test dafür braucht ein Fenster, in dem der Eintrag wirklich außer
  Sicht liegt (150 px hoch statt 260), sonst überlebt der Mutant.
- **Was der Import ablehnt, darf der Export nicht schreiben** (F-1358): Packen und Lesen müssen dieselbe Prüfung haben;
  sonst meldet der Export Erfolg und das Archiv scheitert erst am Zielrechner. Umgekehrt darf eine kaputte **eigene**
  Datei den Import nicht sperren (roh vergleichen und sichern).
- **Vorschau und Schreiben auseinander = Zeitfenster** (F-1359): Vor dem Schreiben neu rechnen und bei Abweichung neu
  zeigen; sonst nimmt ein Import einen Widerruf aus einem zweiten Fenster zurück.
- **Eine Bestätigung ist nur so gut wie ihre Sichtbarkeit** (F-1355): Ein Kästchen, das außerhalb der Tafel liegt, aber
  den Fokus hat, ist per Leertaste schaltbar. Sicherheitsrelevantes zuerst zeichnen, Kästchen nur bei ganz sichtbarem
  Kasten, Startfokus auf „Cancel“; von außen kommende Namen maskieren und zählen statt auflisten.
- **Sperre „wie im Agenten-Dialog“ heißt: dieselbe Verdrahtung, nicht nur derselbe Typ** (F-1356): `freigabe` ohne
  `fokus()` startet nach einem Fokus-Erhalt nicht neu. Ein Test „Drücken in der Sperre, Loslassen danach“ gehört dazu.
- **Neue Schreiber heißen `Schreibe…`/`Aendere…`** (ADR-0064 Punkt 4): Nur dann bewacht `TestMCPErreichtDenSchreiberNicht`
  sie; ein Methodenaufruf (`v.Spiele(…)`) fiele durch.
- **ui-Mutanten brauchen einen kompilierenden, sauberen Baum**: Halbfertige Dateien eines zweiten Strangs lassen den
  Grundlauf scheitern. Prüfkopie `git archive HEAD | tar -x -C tmp/<lauf>/baum`, die geänderten Dateien hineinkopieren
  und `-wurzel` darauf richten.
- **Kritik-Agenten brauchen TMPDIR** (Kritik #425): `t.TempDir()` legt ohne `TMPDIR` Ordner unter `/tmp` an; im Prompt
  `TMPDIR`, `GOCACHE`, `HOME`, `XDG_CONFIG_HOME` unter `tmp/<lauf>/` vorgeben.
- **Wer eine bestätigte Vorschau neu rechnet, nimmt die Bestätigung zurück** (F-1367, Verify): Der Fix „vor dem
  Schreiben neu rechnen“ ließ das Kästchen an; der zweite Klick eines Doppelklicks schrieb neue Freigaben ohne Sperre.
  Jede Änderung dessen, was bestätigt wurde, setzt Kästchen und Sperre zurück. Ein Verify nach der Kritik findet genau
  solche Lücken in den Fixes selbst.
- **Formatversionen sind keine Reservierung** (ADR-0062 Nachtrag 1): Die ADR nannte Version 10, die hatte inzwischen der
  Objektrand. Vor der Umsetzung `FormatVersion` im Code nachsehen, wie die ADR-Nummern.

## Drehen (04.12.2026, Sprint 14, Karte #324, ADR-0062 Nachträge 2 bis 7, F-1373 bis F-1403)

- **Kosten schätzen, wo gefüllt wird** (F-1375, F-1382): Ein gedrehter Text füllte die ganze Zeile je Bereich der
  Zeilenhülle — bei 45° das ganze Bild —, gezählt war er einmal. Gefüllt wird je Glyphe nur in den berührten Bereichen,
  gezählt mit der echten Lage jeder Glyphe. Gleich breite Zellen über die Zeile ließen sich mit gestapelten Zeichen
  ohne Vorschub (kombinierende Marken einer Systemschrift) um das 265-Fache unterlaufen; ein Test braucht dafür eine
  präparierte Schrift (`fonttest.NullVorschubRoh`).
- **Transform-Gruppe verrät ihre Mitte** (F-1376): `rotate(W CX CY)` um die Mitte eines verborgenen Schilds trägt mit
  einem lokalen Dreieck dessen Maße in den Export. Was verborgen ist, schreibt man schon gedreht, ohne Gruppe.
- **Hülle ist nicht Gestalt** (F-1373, F-1393): Sichtbarkeit und „bleibt greifbar“ über die achsparallele Hülle eines
  gedrehten Objekts lassen leere Ecken zählen. Gedreht immer das gedrehte Viereck prüfen.
- **Halbieren setzt eine einzige Grenze voraus** (F-1401): Am Griff klappt ein Objekt über die Gegenkante um und wird
  wieder gültig; die Gültigkeit entlang des Wegs wechselt mehrfach. Halbierung und „Endpunkt gültig, also fertig“
  springen dann. Vom Start aus zur ersten ungültigen Stelle suchen (`begrenzeStetig`), erst darin halbieren.
- **Je Achse gemischt ist nie als Ganzes geprüft** (F-1402): Mehrere gewählt, je Achse das Kleinste — für ein gedrehtes
  Objekt hat diese Mischung niemand geprüft. Nach dem Mischen für jedes gedrehte noch einmal als Ganzes prüfen.
- **Ein Fix erzeugt die nächste Lücke**: „ganzes Ziel zuerst“ (F-1399) brachte den Sprung an der Grenze (F-1401) und
  die Mehrfach-Lücke (F-1402). Der Verify-Lauf nach der Kritik ist kein Formalismus.
- **Zentrale Ersetzung statt vieler Setter** (F-1385): Feste Ecke eines gedrehten Texts über eine Stelle
  (`canvas.Sitzung.ersetze`, in der Eingabe `zugSetzeText`); ein Setter, der direkt `D.ZugSetze` ruft (feste Breite,
  F-1398), fällt sonst durch.

## Bereich und Ablauf der Session (04.12.2026, Sprint 14, Karte #325 Teil a, ADR-0063 Nachtrag 1)

- **Auswahl als Sitzungszustand** (#325): Der Bereich ist kein Objekt, hat keinen Rückgängig-Schritt und verfällt bei jeder
  Änderung der Ansicht (`ansichtGeaendert`), sonst zeigt er nach Zuschnitt oder Stauchen auf andere Pixel. Nur seine
  Handlungen (Schwärzen, Abdeckung, Zuschneiden) sind Schritte am Dokument.
- **Ausschneiden = erst Kopieren, dann Löschen bei gleichem Stand** (wie F-989): sonst verschwindet Inhalt, dessen Kopie
  gescheitert ist. Gilt für Objekte wie für den Bereich.
- **Kürzel mit Vorrang bei stehender Auswahl** (B/P/U, Strg+C/X, Entf über `bereichWirkung`): Die Tastenbelegung hängt am
  Zustand; Tests müssen beide Fälle fahren (mit und ohne Bereich), sonst überlebt der Mutant, der den Vorrang streicht.
- **Neuer Werkzeugknopf verschiebt Drehbuch-Koordinaten**: Wer die Werkzeugleiste ändert, rechnet feste Koordinaten in
  allen Drehbüchern aus `werkzeugRahmen` nach (fünf Drehbücher bei #325).
- **Agenten-Ablauf, der getragen hat** (#324, #325): Bau im Worktree-Agenten (Basis vorher pushen, im Prompt prüfen),
  danach im Worktree `git rebase main`, dort voll prüfen, main `git merge --ff-only`; Kritik und Verify mit einem anderen
  Modell (Fable) auf einer `git archive`-Kopie; lange Aufträge als Datei unter `tmp/s14/`, im Agent-Prompt nur Auflage
  und Verbote inline, Berichte als Datei mit kurzer Rückmeldung — das spart dem Orchestrator Kontext. Aufräumen:
  `git worktree unlock`, `git worktree remove --force`, Zweig löschen; ein Agent mit eigenem HOME hinterlässt einen
  schreibgeschützten Modulcache (`GOMODCACHE=<pfad> GOFLAGS=-modcacherw go clean -modcache`, dann `rm` mit vollem Pfad),
  deshalb im Prompt „HOME nicht umsetzen“ bzw. `GOMODCACHE` vor dem Umsetzen und `GOPROXY=off`.
- **Fable-Limit**: Ein Fable-Lauf brach am 5-Stunden-Nutzungslimit ab (Kritik #324 Teil b). Der Agent behält seinen Stand;
  nach dem Zurücksetzen per `SendMessage` fortsetzen statt neu starten.

## Verify-Nacharbeit Bereich, Setter-Sichtbarkeit (04.12.2026 vormittags, Sprint 14, Karten #325, #435, F-1404, F-1411 bis F-1414, F-1395)

- **Vor jedem Commit der volle Lauf, nicht nur die berührten Pakete.** 8a85693b ging mit `go test ./internal/canvas
  ./internal/ui` hinaus; der volle Lauf fand danach zwei Fehler: `TestRepoRegelnSPDXUndTestnamen` (`cmd/schnapp`)
  verbietet Testdateien, die nach dem Arbeitsschritt heißen (`…_verify_test.go`, `…_kritik_test.go`), und
  `TestVorlage` (`internal/i18n`) scheitert, sobald sich die Zeile eines Oberflächentexts verschiebt — auch ohne neuen
  Text. Testdateien nach dem Gegenstand benennen (`bereich_eintrag_test.go`).
- **Ein Merker „letzte Handlung“ hält keine Regel „bei diesem Stand“.** Liegt eine andere Handlung dazwischen und wird
  zurückgenommen, kehrt der Stand zurück, der Merker nicht. Je Eintrag den Stand merken und eine kleine Liste führen
  (F-1413).
- **Ersatzhandlungen merken, was geschah, und was gewollt war** (zu schmal: Schwärzen statt Verpixeln, F-1411) — sonst
  sperrt die Wiederholsperre das Falsche.
- **Eine Regel für Zeigerwege gehört an die gemeinsame Ersetzung, nicht an jeden Setter** (F-1395): `ersetze` und
  `setzeMehrere` sind die zwei Engstellen aller Leisten-Setter; Meldung über einen Zähler, den der Editor einmal nach
  dem Ereignis abholt, statt an jedem Aufrufer.
- **Ein eingefügter Prüfblock bricht fremde Mutanten-Muster**, die die Nachbarzeilen wörtlich tragen (DX11, DI3,
  T190-16; BR39–BR41 gleich zweimal). Trockenlauf nach jeder Änderung an einer viel gemuteten Stelle; ein Mutant, der
  eine Variable unbenutzt lässt, baut nicht (FEHLER statt ROT).

## Bereich Teil b, Setter-Wege, Werkzeugleiste (04.12.2026 nachmittags, Sprint 14, Karten #325, #435, #436, #223, F-1418 bis F-1437)

- **Eine Form, die auf einer Naht endet, gehört der Seite ihres Inneren** (F-1418, F-1429): Bei einer Kante auf der
  Naht entscheidet nicht der direkte Nachbar, sondern der erste Punkt daneben, der nicht auf der Naht liegt — sonst
  schwärzt man den verborgenen Streifen mit. Formen mit Ecken auf Nähten auf beiden Achsen testen, nicht nur das
  Rechteck; die Zufallsprobe (`TestZufallFormDeckt`) fand nur die Hälfte, der Verify mit gezielten Läufen den Rest.
- **Am [S]-Pfad in die sichere Richtung runden — und an Pixelmitten denken** (F-1418, F-1430): Schwaerzen rundet die
  Form auf Hundertstel; ein beschnittenes Vieleck muss nach außen runden, und eine Kante genau auf einer Pixelmitte
  (Zoom 2) braucht eine Zugabe, damit Kopiermaske (`PixelDrin`) und Schwärzung dasselbe Pixel nehmen.
- **„Zentral“ heißt: alle Engstellen aufzählen, nicht die eine, die man kennt** (F-1425): Neben `ersetze` und
  `setzeMehrere` ändern Züge (`ZugSetze`, `ZugSetzeMehrere`), `ErsetzeMehrere` direkt und `zugSetzeText` Objekte. Vor
  einer zentralen Regel `grep` nach allen Schreibwegen des Dokuments.
- **Ein Maß je Abschnitt darf nicht größer sein als der Abschnitt** (F-1426): Bei kleinem Zoom sind Abschnitte zwischen
  Nähten schmaler als `MinSichtbar`; die Regel muss dort die ganze Deckung des Abschnitts genügen lassen.
- **Ein Zähler statt eines stehenbleibenden Grunds** (F-1427): Ein Ablehnungsgrund, den niemand zurücksetzt, meldet sich
  später an falscher Stelle; der Editor holt neue Ablehnungen über einen Zähler ab.
- **Varianten über eine Eigenschaft des Objekts erkennen ist riskant** (F-1432): „Pfeil ohne Spitzen = Linie“ macht
  jeden so eingestellten Pfeil zur Linie und lenkt den Werkzeugstil um; die Zuordnung braucht eine eindeutige Herkunft.
- **`append(feld, …)` auf einem Feld der Sitzung kann fremde Kapazität beschreiben** (F-1420): `slices.Clip` vorschalten.
- **`t.Skip` in übernommenen Kritik-Tests** wird von `scripts/testsprung` als nicht erlaubter Sprung gemeldet: beim
  Übernehmen in `t.Fatal` wandeln und Testdateien nach dem Gegenstand benennen.

## Schwärzen in Form, Teil c, Vieleck (04./05.12.2026, Sprint 14, Karten #325, #437, #439, #440, F-1417, F-1439 bis F-1473)

- **Am [S]-Pfad die Form vor Prüfen und Anwenden runden, nicht dazwischen** (F-1440): Die Vorprüfung sah die ungerundete
  Form (ein Splitter von 0,008 px bestand), `Schwaerzen` rundete danach auf Hundertstel und scheiterte erst beim
  Anwenden. Eine Funktion (`canvas.SchwaerzForm`) rundet einmal; die Zusage („Pixelmitte im gerundeten Vieleck, linke
  und obere Kante zählt“) wird an der gerundeten Form getestet, nicht an den Eingabepunkten.
- **„Leer“ vor „zu schmal“ prüfen** (F-1454 → F-1459): Der Fix, der die Mindestgröße an die Form legte (`formStaerke`,
  O(Hüllfläche)), lief vor der Leer-Prüfung; leere Splitter mit großer Hülle kosteten bei blur/pixelate je Eintrag
  30 ms und 36 MB ungezählt. Wer eine Prüfung verschiebt, zählt neu, was vor ihr passiert; billige
  Ausschlusskriterien zuerst.
- **Aufwandsgrenzen zählen auch, was am Ende abgelehnt wird** (F-1439, F-1453): Ein Eintrag, den ein späterer
  Durchgang überspringt, hat seine Arbeit schon gekostet. Die Vorprüfung zählt alle Formen in einem eigenen Durchgang
  vor der ersten Zeilenfahrt und schaut je Eintrag auf ctx; Gegenprobe mit 18 leeren Zickzacks (0,1 s statt 24 s).
  Der Zähler nennt, was er zählt (Punkte mal Zeilen, Hüllfläche): ein Fehlertext, der nur einen Teil nennt, schickt
  den Nutzer in die falsche Richtung (F-1465).
- **Eine Sperre gegen Tastenwiederholung folgt dem Ereignisstrom, nicht der Uhr** (F-1461 → F-1464): Die Sekundenfrist
  schluckte ein bewusstes Doppeln und war bei langer Wiederholverzögerung umgehbar. Gio beendet eine Wiederholung bei
  jedem anderen Tastenereignis und beim Fokusverlust; die Sperre gilt deshalb bis zu genau diesem Ereignis und nur
  nach einem Auslösen per Taste (Menü, Maus, Kontextmenü setzen keine). Dafür muss der Editor das Loslassen sehen
  (Filter für D und Strg mit jedem Umschalter, nur solange die Sperre steht).
- **„Unerreichbar“ ist eine Behauptung, die ein Test belegt** (F-1445, F-1462): Die Verify hielt Zweige für tot, die
  über einen Rechtsklick auf eine Gruppe erreichbar waren; umgekehrt war der Zweig „Teil im Leinwandrand lassen wir
  weg“ wirklich tot, und die Doku sagte das Gegenteil. Erst den Zweig erreichen oder entfernen, dann Doku und Mutant.
- **Eine Form im Aufbau braucht denselben Übernahmeweg wie der offene Zuschnitt** (F-1466): Kopieren, Setter, Skala,
  Leinwandfarbe und Export übernehmen den offenen Rahmen über `RahmenUebernehmen`; die Form im Aufbau hing nur an
  `TextBestaetigen` und ging beim Kopieren verloren. Neuer Sitzungszustand → alle Aufrufer der gemeinsamen Übernahme
  nachsehen (`grep RahmenUebernehmen`), und Wiederholen im Aufbau sperren (F-1467).
- **Die Mindestform gehört in Leser, Editor und Agenten-Schnittstelle zugleich** (F-1470): „Drei Ecken“ zählte nur
  aufeinanderfolgende; A, B, A, B und drei Punkte auf einer Geraden waren gültig. Eine Funktion
  (`VieleckFormGueltig`, in ganzen Hundertsteln) für Leser, Editor und annotate; die Spezifikation sagt das Gleiche.
- **Gepunktet, gedreht, abgeschrägt: Grenzen aus der Zerlegung ableiten, nicht aus der Gestalt** (F-1468): Die Scheiben
  an den Ecken lagen außerhalb der Grenzen; Reichweite, Auswahlrahmen und Sichtbarkeit rechnen mit dem, was gezeichnet
  wird.
- **Eine Messung an der Budgetgrenze gehört zu jedem neuen Objekttyp** (F-1473): 138 bildgroße Kästen mit 50 %
  Deckkraft brauchten 69 s statt der versprochenen 21 s; das Budget zählte die Zwischenbilder der Gruppendeckkraft
  nicht. Neue Objekte an der Grenze messen, nicht nur an der Mitte.
- **Ein Befund, der aus einem Fix folgt, gehört auf dieselbe Karte** (F-1459, F-1464): Beide kamen aus Nacharbeiten
  und wurden im selben Sprint geschlossen; offen blieb nur, was einen Umbau am [S]-Pfad bräuchte (F-1449: Sortieren
  der Kreuzungen je Zeile, aktive Kantenliste), mit Prüfbefehl und Karte.
- **Rebase zweier Zweige, die dieselbe lange CLAUDE.md-Zeile ändern:** Vorher prüfen, ob die Zeile in main
  unverändert blieb (`cmp` gegen den Stand der Basis); dann die eigene Seite nehmen und nur die Zahlen aus main
  nachtragen. Lange Absätze als eine Zeile machen jeden zweiten Worktree zum Konflikt; je Karte eine eigene Zeile
  (Absatz) halten.

## Rendern an der Budgetgrenze, Zeilenfahrt der Form-Schwärzung (05.12.2026, Sprint 14, Karten #441, #440)

- **Erst profilieren, dann am Gewicht drehen** (F-1473): Die Lücke lag nicht im Budget, sondern in einer einkernigen
  Schleife mit je Pixel neuem Einmischer (`mischeEbene`, 35 statt 7 ns je Pixel). Bänder auf mehreren Kernen und ein
  gemerkter Einmischer brachten 49 s → 7 s, bitgleich; ein höheres Gewicht hätte das Alltagsdokument an die Grenze
  gerückt.
- **Ein gefundenes Muster im ganzen Paket suchen** (F-1476): Die Kritik fand dasselbe Muster ein zweites Mal in der Lupe
  (71 s auch mit 16 Kernen). Nach einem Fix an einer Schleife nach Geschwistern suchen (`grep neuerEinmischer`).
- **Parallele Tests müssen die Kernzahl setzen** (Kritik #441 V-1): Bitgleich-Tests gegen „verteilt“ prüfen auf einem
  Einkern-Runner nur den einkernigen Weg. `defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(8))`; ein Vergleich „ein gegen
  acht Kerne“ allein sieht keinen Fehler, der in beiden Wegen steckt — dazu ein Vergleich gegen die alte Regel.
- **Zeitversprechen nennen die Kernzahl** (F-1475): „gilt ab 4 Kernen“ statt „gilt“; mit 2 Kernen gemessen, nicht nur 1
  und 16.
- **Eine Kostenschranke mit Gleitkomma-Schlüssel braucht den Fall „gleich bis aufs Rauschen“** (Kritik #440 K-1):
  Einfügesortieren über die Zeilen ist bei sich kreuzenden Geraden billig, aber kollineare Kanten kippen je Zeile im
  Rundungsrauschen. Abhilfe ohne Änderung der Läufe: nach dem Wert sortieren, der das Ergebnis bestimmt (Pixelgrenze
  ceil(x − 0,5)), dazu ein Deckel mit Rückfall — und für den Deckel einen Zähler, der beweist, dass er greift
  (Verify V-1: „Rückfall nie“ überlebte).

## Altlast heilen, Drehmitte, Drehgriff, Messbedingungen (05.12.2026 nachmittags, Sprint 14, Karten #451, #448, #446, #447, F-1477 bis F-1479)

- **Heilung einer Altlast entfernt nur, was nachweislich nicht wirkt.** Die erste Fassung von F-1477 löschte beim
  Schreiben frühere Zeilen eines doppelten Schlüssels. Der Leser nimmt aber die letzte *gültige* Zeile (F-93); vor einer
  ungültigen letzten wirkte die frühere, und ihr Löschen schaltete still Einstellungen um (`cleanup = no`, `image =
  nein`; F-1478, P1). Vor jeder Bereinigung die Regel des Lesers nachlesen und an ihr, nicht an der Dateiform, entscheiden;
  ein Zufallstest über viele Dateien (Schreiben, Lesen, gleiche Werte) hätte es gefunden.
- **Ein Schreiber, der den Abschnitt des Lesers nicht kennt, hängt an.** Wer im Leser einen Abschnitt einführt
  (`[toolbar]`), führt ihn im Schreiber in derselben Liste (`bekannterAbschnitt`) und prüft es mit einem Test über alle
  Schlüssel von `Werte` (zwei Änderungen, ein Abschnitt).
- **Eine Messung in der echten Sitzung nennt ihre Einstellungen.** „KWin blendet in unter 150 ms aus“ galt ohne
  Minimier-Animation; Andis Sitzung hatte „Squash“/„Magic Lamp“ (rund 250 ms), das Fenster stand halb durchsichtig im
  Bild (#448). Messprotokoll: Animationsgeschwindigkeit, Effekte, Skalierung, Kernzahl mitschreiben. Und: der Compositor
  meldet kein „fertig ausgeblendet“; eine feste Pause (600 ms) ist geschätzt und kein Beleg — Echtprobe eine Stufe
  langsamer.
- **Eine Drehmitte muss drehfest sein.** Die Mitte der Grenzen oder der Hülle ändert sich mit Biegung, Gehrung und Form;
  +45° und −45° ließen das Objekt versetzt stehen, 45 Schritte zu 1° ergaben etwas anderes als ein Schritt zu 45°.
  Mitte aus den Punkten rechnen (Mitte A–B, Linienschwerpunkt nach Bogenlänge, Schwerpunkt der Ecken), nicht aus dem
  gezeichneten Rahmen; Prüfung „hin und zurück“ und „viele kleine Schritte gleich ein großer“ (`drehung_punktmitte_test.go`).
  Der Schwerpunkt der *Punkte* eines Freihandzugs ist keine Mitte: Punkte stehen in Kurven dicht (V-5).
- **Ein neuer Bedienweg an einem Objekt, das im Zeichenwerkzeug gewählt bleibt, fängt Klicks ab.** Nach dem Zeichnen
  bleibt das Objekt gewählt; sein Drehgriff (24 dp darüber) schluckte den Druck für das nächste Objekt, und die Zeile
  „Rotation“ schob die Leiste nach jedem Strich. Neue Griffe und Leistenzeilen gleich mit Werkzeug-Bedingung
  entwerfen und im Zeichenwerkzeug nach einem Klick auf die Griffstelle zählen (Objekte vorher/nachher). Für Nummer,
  Stempel, Kasten, Ellipse offen (F-1479, Entscheidung Andi).
- **Drehbücher mit festen Leistenkoordinaten veralten still.** Eine Zeile mehr oder weniger in der Leiste (hier U S
  beim Text, #447) verschiebt jeden Klick; die Drehbücher laufen weiter und treffen etwas anderes. Nach jeder
  Änderung der Leiste `grep -ln "klick " scripts/drehbuecher/*.txt` und die betroffenen im virtuellen KWin fahren
  (K-4 an 689d0e52: mehrfachstil-377, pfeilform-351, schrift-190, mehr-optionen-371 nachgezogen).
- **Testdateien heißen nach dem Gegenstand, nicht nach dem Arbeitsschritt.** Entwürfe der Kritik und des Verify
  (`kritik446_test.go`, `canvas_verify2_test.go`) werden beim Übernehmen umbenannt (`drehung_punktmitte_test.go`,
  `drehung_punktobjekt_lagen_test.go`, `schreiben_heilung_test.go`); `TestRepoRegelnSPDXUndTestnamen` sagt es erst im
  vollen Lauf.
- **Eine Aussage zu einem Wert in der Oberfläche ist so genau wie der Wert — und eine Vermutung bleibt eine.**
  „Zeiger mit aufnehmen“ nimmt vermutlich den Zeiger des Auslösens, nicht den im gezogenen Bereich (Bild vor dem
  Overlay eingefroren); der Hinweistext sagt es seitdem (ADR-0043 Nachtrag 2), bestätigt ist es erst mit der Echtprobe. Wo der virtuelle KWin zwei Fälle nicht unterscheidet (mit/ohne `include-cursor`), die
  Diagnose (`SCHNAPP_DEBUG`) in den Code legen, damit die Echtprobe sie sieht.

- **Ein Test, der sich überspringt, wenn der Befund nicht mehr gilt, macht nach dem Fix die CI rot.** Der Testvorschlag
  der Kritik (`t.Skip("… Befund gilt nicht")`) landete nach dem Fix immer im Überspringen-Zweig; `scripts/testsprung`
  lehnt jeden unerlaubten Sprung ab (Kritik orch3 B-1, gepusht und erst im nächsten Lauf bemerkt). Übernommene
  Testvorschläge vor dem Commit umbauen: kein Skip, feste Lage statt aus dem Prüfling abgeleitet, und den vollen Lauf
  mit `testsprung` fahren, nicht nur die Pakete. Ebenso Tests, die nur loggen: Sie gehören erst mit Sollwert ins Repo.

## CI zwei Tage rot, Sprint-Abschluss 14 (05.12.2026, F-1481 bis F-1490)

- **„Lokal grün“ ist nicht „CI grün“ — den Lauf ansehen, nicht annehmen.** Die CI war vom 03.12. bis 05.12. 81 Läufe lang rot
  (19/41/21 je Tag); Übergaben und Commits meldeten „CI wieder grün“, gemeint war der lokale Lauf. Nach jedem Push den Lauf
  abfragen: `curl -s -A ci-check "https://api.github.com/repos/Andiministrator/schnapp/actions/runs?head_sha=<SHA>"
  | jq -r '.workflow_runs[0].conclusion'` (öffentlich, ohne Anmeldung). Das Protokoll selbst gibt die API nur mit
  Anmeldung heraus (403); die Jobs mit dem scheiternden Schritt schon (`…/runs/<id>/jobs`).
- **Der Runner hat keine GPU: Headless-Tests laufen dort auf llvmpipe.** Lokal nachstellen mit
  `LIBGL_ALWAYS_SOFTWARE=1` (dazu `taskset -c 0-3` für die 4 Kerne des Runners). llvmpipe mischt eine Stufe anders
  (235 statt 236): Pixelvergleiche auf exakte Farben brauchen eine Toleranz (F-1489,
  `TestGriffQuadrateGedrehtGezeichnet`). Leeres HOME, C-Sprache, fehlende Systemschriften waren es nicht.
- **rsvg setzt Text mit der Ersatzschrift von fontconfig**, Go ist dort selten installiert: lokal Noto Sans, auf
  Ubuntu DejaVu Sans (rund ein Viertel breiter). Nachstellen mit einer `fonts.conf`, die `DejaVu Sans` vorn einträgt
  (`FONTCONFIG_FILE=…`); Rastervergleiche nehmen Glyphen großzügig aus.
- **Ein Test, der sich je nach Lage überspringt, ist in der CI ein Fehlschlag.** Das Kontextmenü ist im Runner
  breiter (Ursache lokal nicht gefunden); `TestNachpruefungUeberlagerungZweiterRechtsklickZeile` sprang deshalb seit
  dem 03.12. Die Ursache (Sitzungs-Kritik SK-1, F-1491): 15 UI-Tests nahmen `material.NewTheme()` mit den
  Systemschriften des Rechners, der Editor setzt nur Go-Schriften — Menüs und Leisten lagen im Test anders als im
  Editor und als in der CI. Tests nehmen jetzt `editorThema()`; lageabhängige `t.Skip` sind `t.Fatal`. Nicht den Weg
  direkt aufrufen, um der Lage auszuweichen: das umgeht den Teil, den der Test absichern soll (SK-2).
- **Fehlschläge nur im Runner lesen:** `scripts/testsprung` schreibt sie unter `GITHUB_ACTIONS=true` als
  `::error`-Annotation; lesbar ohne Anmeldung über `…/check-runs/<Job-Id>/annotations`.
- **Doppeln und Einfügen sind auch Verschiebungen.** Die Regel `MinSichtbar` hielten Verschieben, Griffe, Drehen,
  Setter, Ausrichten — Doppeln und das Weiterrücken beim Einfügen nicht (F-1482). Wer eine neue Handlung baut, die Lagen
  ändert, prüft sie gegen `sichtbarIn`; die Liste der Wege steht in `internal/canvas/sichtbar.go`.

## Größentafel, Pipette, Auslösegeräusch (05.12.2026 abends, Sprint 15, Karten #444, #475, #450, #458, F-1496 bis F-1503)

- **Vorlage `schnapp.pot` nach jeder Textänderung neu erzeugen, nicht nur nach neuen Texten.** Die Vorlage trägt die
  Reihenfolge der Texte je Datei; ein verschobener Erklärsatz (gleicher Text, andere Stelle) machte 447dfab0 in der CI
  rot, lokal lief `TestVorlage` vorher grün. Vor jedem Commit mit geänderten Oberflächentexten:
  `go test ./internal/i18n -run TestVorlage -update` und danach `go test ./internal/i18n`.
- **Typwechsel statt Bedeutungswechsel:** Die Skala in Millionsteln bekam eine Struktur (`document.Skala`) statt einer
  anderen Einheit im selben `int`. So fiel jeder Vergleich `!= 100` beim Bauen auf; mit einem benannten `int` hätte er
  still weiter übersetzt. Tests ließen sich danach mit `gofmt -r` umschreiben (Wildcard-Muster, `0` gesondert, weil der
  Nullwert 100 % bedeutet).
- **Eine modale Tafel rechnet mit dem Stand beim Öffnen**: Alles, was ein Setter erst beim Anwenden übernimmt (offener
  Zuschnittrahmen), gehört vor das Öffnen; und ein Wechsel der Aufnahme muss sie schließen (Kritik B-1, B-2).
- **Suchfenster an den Grenzen schneiden:** „wenigste Nachkommastellen“ wich an der unteren Grenze auf 9,99 % aus,
  weil 10 % die andere Achse verfehlte. Fenster vorher auf den erlaubten Bereich begrenzen (F-1498).
- **Probe-Build und Ton:** Der virtuelle KWin läuft in der echten Sitzung; was dort Ton erzeugt, hört der Mensch. Das
  Auslösegeräusch ist im Probe-Build abgeschaltet (`klang_probe.go`). Ebenso gehört jeder Weg, der den echten
  Sitzungsbus fragt (KWin-Farbwahl), in Tests hinter eine Attrappe in `TestMain`.
- **Rote CI-Läufe kosten Andi je Push eine Mail.** Vor jedem Push: Trockenlauf der Mutanten über alle Gruppen, `TestVorlage`,
  und bei neuen Goroutinen `go test -race` des Pakets (die CI fährt `-race` über `internal/...`). Der Race-Schritt
  meldet keine Annotation; die Ursache zeigt die Schrittliste des Jobs (`/actions/jobs/<id>` → `steps`).
- **Testnähte nie aus einer Goroutine lesen:** Die Goroutine kann den Test überleben, der Nachfolger setzt die Naht
  um → Race. Naht vor `go func()` in eine lokale Variable (F-1515).
- **Rückfall nach einem Fehlerende kann eine Nutzerwahl übergehen:** `canberra-gtk-play` endet auch mit Fehler, wenn
  Ereignisklänge abgeschaltet sind; ein Rückfall auf `pw-play` hätte das ignoriert (F-1511).

## Sichtbarer Countdown, Druck- und Exporttafel (05.12.2026 abends, Sprint 15, Karten #449, #445, #454)

- **Eine Anzeige, die nicht ins Bild darf, wird vor der Aufnahme durchsichtig, nicht zerstört.** Ein Zerstören kann
  eine Ausblend-Animation des Compositors auslösen (vgl. F-490); ein durchsichtiger 1×1-Puffer bis zum Frame-Rückruf
  plus kurzer Nachlauf ist sicher, zerstört wird nach der Aufnahme. Die Probe im virtuellen KWin prüft das Bild auf
  schwarze Pixel (der virtuelle Bildschirm ist leer).
- **Layer-Shell geht ohne Gio über `internal/wlwire`.** Eigene Verbindung, `zwlr_layer_shell_v1` auf Ebene overlay,
  Ausgang über `wl_output.name`, logische Größe über `zxdg_output_v1`, Exklusivzone −1 (sonst schieben Leisten die
  Fläche), `keyboard_interactivity` none (sonst schließen Menüs des Programms darunter), leere Eingaberegion für reine
  Anzeigen. Gebrochene Skala über `wp_viewporter`. Ein nachgebauter Compositor im Test (Socketpair) prüft Lage,
  Ausgang, Puffergrößen und Klicks ohne Bildschirm.
- **Eine Lese-Goroutine braucht einen Ausgang, auch wenn niemand mehr liest.** Nach Close blockiert `ein <- e` sonst
  für immer; ein `fertig`-Kanal im select beendet sie. Und sie liest die Verbindung, die ihr beim Start gegeben wurde,
  nicht das Feld, das Close auf nil setzt (Race im Test gefunden).
- **`image.Rect(x0, y0, 0, 0)` sortiert Min und Max.** Wer ein Rechteck ab einem Punkt baut und danach `Max` setzt,
  bekommt (0,0) als Min — die Seite der Drucktafel lag in der Ecke. `image.Rectangle{Min: p, Max: p.Add(g)}` nehmen.
- **Ein Umbau verschiebt Mutantenmuster anderer Gruppen.** Vor jedem Push den Trockenlauf über ALLE Gruppen
  (`go run . -trocken`); diesmal brachen VZ1, NA15, NA16, DR1–DR34, BE65, SK75, X8, X10. Umgezogene Mutanten einzeln
  mit `-nur` nachfahren.
- **Ein Mutationslauf aus mehreren Aufrufen kopiert den Baum je Aufruf.** Wer zwischendurch Go-Dateien halbfertig
  liegen lässt, macht spätere Mutanten zu Bau-FEHLERN; während eines solchen Laufs nur Doku ändern.
- **Ein neuer `t.Skip` braucht eine Zeile in `scripts/testsprung/erlaubt.txt`.** Sonst ist die CI rot (diesmal ein
  Sichtprobe-Test, der nur mit `SCHNAPP_BILD_ORDNER` zeichnet).
- **Tafeln teilen ihren Rahmen.** Drucktafel und Exporttafel folgen der Größentafel (modal, Zeigerziel über allem,
  Fokus auf dem Zustand, Auswerten vor `feldTasten`/`tasten`, Eintrag in `tafelOffen`). Einmal rendern beim Öffnen,
  danach nur noch kodieren bzw. senden — das Bild der Tafel ist genau das, was gedruckt oder exportiert wird.
- **Eine modale Tafel schützt nur vor dem Nutzer, nicht vor Antworten im Hintergrund.** Das Lesen der Zwischenablage
  („New from clipboard“) kam hinter der offenen Tafel an und wechselte die Aufnahme; die Tafel zeigte die alte, der
  Export schrieb die neue (F-1525, P1). Jede neue Tafel prüft: Welche Goroutine-Antworten (Wechsel, Einfügen, Laden)
  ändern das Dokument, während sie offen ist? Sperren beim Öffnen, Antworten aufschieben, `uebernimm` schließt sie.
- **Was die Vorschau zeigt, muss das sein, was geschrieben wird.** Erst gerendert für die Tafel, dann beim Schreiben
  aus dem Fenster neu gerendert — zwei Renderläufe und ein anderer Stand (F-1526). Abzug und Bild bis zum Schreiben
  halten.
- **Eine Frist auf der Verbindung gilt, bis jemand sie aufhebt.** Die Schreibfrist des letzten Bilds lief ab und ließ
  das Verschwinden scheitern (F-1517); Frist nur um das Senden setzen (`mitFrist`).
- **„Verloren“ muss etwas abräumen.** Ein Fehler, der nur ein Merkzeichen setzt, lässt die Anzeige stehen; die
  Verbindung schließen, dann räumt der Compositor (F-1518).
- **Zwei Sicherungen derselben Sache machen jede einzelne zum gleichwertigen Mutanten** (CP15/CP16) — kennzeichnen,
  nicht wegwerfen; die Kombination steht im Grund.

## Tafeln aufgeräumt, Countdown, GIF und PNG mit Palette (05.12.2026 spätabends, Sprint 15, Karten #477, #478, #476, #457, #456)
- **Ein Weg, der nur noch in Tests lebt, verdeckt Lücken.** Über `druckStarten` waren Abzug-Probe und Dialogsperre
  grün, über die Tafel aber war das Bild schon gerendert, bevor sich etwas ändern konnte — DR28 wurde gleichwertig.
  Beim Umzug auf den echten Weg jeden Mutanten neu fahren und die Probe dorthin legen, wo der echte Weg verwundbar
  ist (Änderung, während das Rendern läuft).
- **Hintergrundarbeit gehört dem, der länger lebt als der Auslöser.** Gehört das Rendern der Tafel, stapelt Schließen
  und Wiederöffnen Läufe samt Abzug; gehört es dem Fenster, reicht ein Stand-Vergleich (`Dokument.Stand`), um
  anzuhängen oder zu warten.
- **Ein Test, der „nach dem Ende“ prüft, übersieht ein kurz falsches Zwischenbild.** VR3 gab der wartenden Tafel das
  alte Bild und gleich danach das richtige; erst ein getrennt angehaltenes zweites Rendern zeigt den Fehler.
- **Eine Bildschleife holt Antworten ab.** Wer nach `l.bild()` noch selbst `exportAbholen` in einer Schleife ruft,
  wartet ewig (der GIF-Test hing 10 min). Attrappe die Antwort mit Ziel geben lassen und auf die Wirkung warten.
- **Mutanten, die eine Verwendung streichen, bauen nicht** („declared and not used“): die Variable mit `_ = …`
  behalten oder das Muster auf den Wert setzen, nicht auf die ganze Zeile.
- **Tests mit Farbanzahl brauchen ein Bild mit mehr Farben als die Grenze.** Mit dem kleinen Testbild (wenige
  Farben) überlebten „Wahl nicht an den Kodierer“-Mutanten bei 4 bzw. 8 Farben; mit 2 Farben sind sie rot.
- **Fehlerverteilung prüft man in einer Zeile.** Floyd–Steinberg ohne den Fehler nach rechts mischt über die Zeile
  darunter weiter; erst ein Bild mit Höhe 1 macht den Verlust sichtbar (GF6).
- **Ein Foto der eigenen Fernbedienung zeigt ihre eigene Fläche nicht zuverlässig.** Für die Sichtprobe auf hellem
  Grund das Foto aus einer zweiten Fernbedienung nehmen; die Fläche hält die erste.

## Sitzungs-QA zu #477/#478/#476/#457/#456 (06.12.2026 früh, Sprint 15, F-1534 bis F-1547)
- **Ein Gedächtnis im Fenster braucht einen Schlüssel aus Dokument und Schwärzstand.** Festgehaltene Farben „merkt
  das Fenster bis zum Schließen“ — und trugen so Farbwerte einer anderen Aufnahme oder eines inzwischen geschwärzten
  Bereichs in die Palette der Datei (F-1541, [S]). Alles, was aus dem Bild stammt, gilt nur für dieses Dokument und
  diesen Schwärzstand.
- **Verlaufsstand allein unterscheidet keine Aufnahmen.** Zwei frisch geöffnete Dokumente haben beide Stand 1; der
  Vergleich braucht den Dokumentzeiger, und der Test einen Wechsel mitten im Rendern (F-1534).
- **Eine zurückgelesene Datei ist nicht die Rechnung.** `image/gif` füllt die Farbtabelle bis zur Zweierpotenz auf;
  wer die Palette zeigen will, reicht die berechnete durch (F-1538). Tests nur mit Zweierpotenzen sehen das nicht.
- **„Klick, noch einmal“ verlangt, dass das Ziel an seinem Platz bleibt.** Wird nach jedem Klick neu sortiert, trifft
  der zweite Klick eine andere Farbe; der Test muss wieder auf dieselbe Stelle klicken, nicht die Farbe neu suchen
  (F-1539).
- **Ein Merker mit `clear` ist bei vielen verschiedenen Werten eine lineare Suche.** Fotos, Verläufe und Schatten haben
  Millionen Farben; Kandidaten je Zelle halten die Zuordnung genau und schnell (26,5 s → 3,4 s, F-1540).
- **Go rundet bei der Division negative Zahlen zur Null.** Fehlerverteilung mit `(v+8)/16` wird so einseitig; symmetrisch
  runden (F-1542).
- **Mutantenläufe hinterließen je Lauf rund 70 MB** (119 Ordner, 8 GB). Das Werkzeug räumt jetzt selbst ab, mit
  Präfix- und Verweisprüfung (`scripts/mutanten/raeumen.go`); Löschen per Programm statt 119 einzelner `rm`-Aufrufe.

## Web-Export, WebP, Exporttafel rollt, Countdown-Zeiger (06.12.2026 vormittags, Sprint 15, Karten #455, #479, #482, #481)

- **Halbfertige Arbeit verdirbt den Mutantenlauf.** Ein Nachlauf einzelner Mutanten (`-nur`) kopierte den Baum mit dem
  halben WebP-Umbau (sechstes Format) und meldete „Ausgangslage rot“ für alle. Vor jedem Mutantenlauf ist der Baum
  der Stand, den man prüfen will: angefangene Arbeit vorher nach `tmp/` legen oder erst nach dem Lauf beginnen.
- **Tests, die Formate durch Tastendruck abzählen, brechen mit jedem neuen Format.** `gifTafelIn` drückte einmal ←
  „PNG → GIF“; mit WebP dahinter landete es auf WebP. Schleife bis zum Zielformat mit Obergrenze statt fester Schritte;
  Filterzahl gegen `len(export.Formate)` statt fester 5.
- **Ein Kodierer liest NRGBA oft vormultipliziert.** deepteams/webp verlustfrei: deckende Pixel genau, halbdurchsichtige
  ohne Vormultiplikation ±1 Stufe. Vergleiche für „verlustfrei“ vormultipliziert in 8 Bit und die Grenze ins ADR.
- **Mutant „Option fehlt in der Vorschau“ überlebt, wenn der Test nur „Bild da“ prüft** (WP11): die Vorschau wurde
  dann verlustfrei kodiert und trotzdem gelesen. Prüfen, dass die Option wirkt (Größe anders als ohne).
- **Der virtuelle KWin zeichnet bei `--cursor` einen Zeiger ein** (#481, Sonnet-Agent): Zeigerformen lassen sich im
  Drehbuch prüfen (`scripts/drehbuecher/countdown-zeiger-481.sh`). Eine Layer-Shell-Fläche, die per
  `wp_cursor_shape_manager_v1` eine Form setzt, setzt sie vor dem Verschwinden zurück; KWin tut es nicht.
- **Neue Taste in einer Tafel, aber F1 ist voll:** Eintrag mit `nichtInHilfe` im Menü plus `ausnahme` in der
  Tastentabelle (Begründung F-705), statt die Übersicht ins Rollen zu bringen; ein Paar mit langen Kürzeln sprengt die
  Tastenspalte.
- **Ein neues Menü Datei kann im kleinsten Fenster rollen**: `TestMenueKleinstesFensterLetzterEintragErreichbar` prüft
  seitdem sichtbare Zeilen und nach dem Rollen die letzte.

## Sitzungs-Kritik zu Web-Export, WebP, Countdown, CI (06.12.2026 mittags, F-1548 bis F-1557)

- **Ein Dateidialog ist nicht modal fürs Fenster.** Zwischen „Export…“ und der Antwort des Portals bleibt der Editor
  bedienbar; ein Auftrag, der vorher einen Abzug nahm, muss beim Schreiben den Schwärzstand vergleichen ([S], F-1548).
  Jede Stelle, die einen Abzug über eine Wartezeit hält, braucht diese Prüfung.
- **„CI rot seit Commit X“ erst an der Laufgeschichte prüfen.** Der Race-Schritt war schon vorher wackelig (rot bei
  7c10653b, grün bei 1ec53dba); Ursache war ein Zeittest im Countdown, nicht der neue Code. Annotationen mit Testnamen
  bekommt man nur über testsprung — deshalb läuft jetzt auch der Race-Schritt hindurch; Sprünge, die es nur unter
  -race gibt, gehören dann in `erlaubt.txt`.
- **Zähl- und Zeitschwellen in Tests brauchen eine Race-Variante** (`zeitgrenze_race_test.go` je Paket), auch wenn sie
  Bilder statt Millisekunden zählen.
- **Ein Kodierer aus einem Fremdpaket hat Grenzen, die Schnapp nicht hat** (WebP 16383 px gegen MaxSeite 32768):
  eigener Fehlerwert mit Übersetzung, bevor der rohe Text des Pakets in die Fußzeile kommt; Speicher je Pixel messen,
  nicht nur die Zeit für 4K.
- **„Wir rufen image.Decode nicht auf“ reicht nicht:** Gio dekodiert Bitmap-Glyphen damit; jedes Paket, das sich bei
  `image` anmeldet, ist über Schriften erreichbar (F-1556).
- **Testdateien nach dem Gegenstand benennen**, nicht nach dem Arbeitsschritt (`TestRepoRegelnSPDXUndTestnamen` lehnt
  „sitzungskritik_…“ ab).


## README, Restbefunde und Zeitgrenzen (06.12.2026 nachmittags, Sprint 15, Karten #459, #483, #484, #485)

- **README ist Übersicht, Einzelheiten in `docs/guide.md`/`guide.de.md`** (Karte #459): Ein neues Kürzel oder Werkzeug
  landet in der Anleitung; das README nur, wenn es die Featureliste oder die Tabelle der wichtigsten Tasten berührt.
  Bilder dafür synthetisch: `go run ./scripts/readmebild` und `scripts/drehbuecher/readme-459.txt` im virtuellen KWin,
  danach auf Text-Blöcke im PNG prüfen (die Fotos der Fernbedienung haben nur IHDR/IDAT/IEND).
- **Schätzung der Kritik vor der Grenze messen** (F-1555): Die Kritik nannte 39 Byte je Pixel, gemessen waren 28. Eine
  Grenze stützt sich auf den Messtest (`TestWebPSpeicher`), nicht auf die Hochrechnung im Befund.
- **Finding-Zeilen nicht am Spaltentrenner zerlegen:** `rsplit("| ", 2)` auf einer Registerzeile zerschnitt die
  Beschreibung, weil die Statusspalte ohne Leerzeichen hinter dem letzten `|` endet. Status nur über
  `rindex("| offen")` ersetzen und danach die Spaltenzahl jeder geänderten Zeile prüfen.
- **Zeitgrenze oder Frist?** (F-1558): Gedehnt wird unter `-race` nur, was eine Leistung zusagt (Rechenarbeit). Eine
  Grenze, die das Ende einer eingestellten Frist misst (Warten auf Sperre, Marke, Kind, Suche), bleibt ungedehnt —
  sonst prüft sie unter `-race` nichts mehr.
- **Wächtertest per Quelltext für eine Konstruktionsregel** (F-1556): `TestShaperOhneSystemschriften` liest die
  Dateien von `internal/ui` und verlangt `text.NoSystemFonts()` an jedem `text.NewShaper` — billig, und ein neues
  Fenster vergisst es nicht still.

## Sitzungs-Kritik zu #459 bis #486 (06.12.2026 abends, F-1559 bis F-1568)

- **Ein Fix am [S]-Pfad räumt alles, was am alten Stand hängt** (F-1564): Nach Schwärzen rendert der Export frisch,
  aber die gemerkten Palettenfarben stammten noch aus dem ungeschwärzten Bild. Wer den Abzug verwirft, prüft jede
  Wahl, die aus seinen Pixeln abgeleitet ist (feste/gestrichene Farben, Pipette).
- **Verdeckte Wahl wirkt nicht** (F-1565): Was die Tafel gerade nicht zeigt, darf beim Schreiben nicht greifen — für
  Qualität und WebP galt das schon, für die PNG-Palette nicht. Neue Optionen gegen dieselbe Regel halten.
- **Grenzen vor der teuren Arbeit prüfen, nicht im Kodierer** (F-1561): Eine Grenze im letzten Schritt stimmt
  wörtlich und lässt trotzdem Sekunden rendern. Prüfen, wo die Größe zuerst bekannt ist; Test über eine Naht, die die
  teure Arbeit zählt — eine Zeitgrenze trennte hier nicht (leeres Bild rendert schnell).
- **Messung mit dem schlechtesten Inhalt** (F-1568): Bildschirmfoto 28 B/px, Rauschen 100 B/px. Eine Grenze nach
  einem Motiv gilt nur für dieses Motiv.
- **Ein Rückruf aus einer UI-Schleife braucht eine Funktion ohne Fenster** (F-1562): `rufeBeiErgebnis` macht die
  Bedingung testbar; Attrappen, die die Bedingung selbst nachbauen, prüfen sie nicht.
- **Änderungen an Konstruktoren prüfen die Mutanten-Muster** (MU21): eine Zeile mehr in `neuerEditor` brach ein
  fremdes Muster; Trockenlauf aller Gruppen vor dem Commit (aus `scripts/mutanten`).

## Sprint-Abschluss 15: Kritik, Verify, Kontextgröße (06.12.2026 spätabends, F-1569 bis F-1587)

- **Ein Dialog des Portals ist nicht modal** (F-1569, [S]): Druck- und Dateidialog sperren nur die übrigen
  Dateidialoge, das Fenster bleibt bedienbar. Was die Goroutine nach der Antwort des Dialogs tut, muss gegen den Stand
  des Fensters geprüft werden (Schwärzstand und Dokument), nicht gegen den Stand beim Start. Prüfmarke je Bild am
  Anfang und am Ende (`defer`), weil die Änderung im Bild selbst entsteht.
- **Eine Grenze für alle Fälle, wenn die Fälle nicht vorab unterscheidbar sind** (F-1570): Messung je Qualität und
  mit Rauschen im Alphakanal; die schlechteste Kombination bestimmt die Grenze. „Höchstens N MiB“ aus einem Einzellauf
  als Spanne angeben (V-7).
- **Ein Ausschluss im „bereit“ darf die Anzeige nicht abschalten** (F-1583): Wer `bereit` erweitert, prüft jeden
  Aufrufer — Arbeit und Anzeige brauchen eine eigene Bedingung (`kodierBereit`), sonst bleibt das alte Ergebnis stehen.
- **Begrenzung je Tafel ist keine Begrenzung je Fenster** (F-1571): Zähler am Fenster, die Goroutine zählt herunter,
  bevor sie abgibt und weckt.
- **Neuer CI-Job erst grün, wenn er gelaufen ist** (F-1584): `qemu-user-static` ließ sich im Runner nicht
  installieren; `qemu-user` geht. Einen neuen Job nach dem Push abfragen, nicht als „behoben“ eintragen.
- **Zustand, der ein Dokument hält, wird auf jedem Endweg frei** (F-1585): sonst hält er nach einem Wechsel das
  verlassene Dokument samt Verlauf.
- **Drehbücher mit festen Leistenkoordinaten veralten still** (F-1575, F-1586): Jede neue Zeile in der rechten Leiste
  verschiebt alles darunter. Vor dem Umrechnen Foto 01 ansehen und die Lage je Bereich (Kopf, Wähler) getrennt
  bestimmen; danach jedes Foto prüfen, nicht nur das letzte.
- **Mutanten nach einer Bedienänderung können still überleben** (F-1587): Seit Strg+P die Drucktafel öffnet, prüfte
  der Test nur noch „druckt nicht“. Gruppenläufe nach einem Umbau der Bedienung fahren.
- **`CLAUDE.md` ist Startkosten jeder Sitzung**: 212 KB (Architektur 175 KB) kosteten geschätzt 60–80k Token, bevor
  irgendetwas geschah. Einzelheiten je Paket stehen seit 266dedf1 in `docs/architektur.md` und werden per `grep`
  gezielt gelesen; neue Funktionen ziehen dort ihren Eintrag nach, nicht in `CLAUDE.md`.
- **Kein `cat` ohne Datei in Befehlsketten**: wartet auf die Eingabe, der Lauf hing bis zum Abbruch.


## Pakete, Echtproben und Scroll-Grundlagen (06.12.2026 nachts, Sprint 16/17, Karten #463–#466, #488, #498, #500, #501, #505)

- **„Verzögert“ heißt nicht zwingend „zu spät ausgelöst“** (#498, ADR-0066 Nachtrag 4): Der Ton wurde rechtzeitig
  gestartet, aber PipeWire hatte alle Ausgaben auf `SUSPENDED`; das USB-Audio braucht zum Aufwachen eine Weile. Erst
  messen (`pactl list sinks short`, Tonstrom per `pactl subscribe`), dann den Auslösezeitpunkt anfassen. Der Schnellschuss
  „Ton schon beim Einfrieren“ war falsch verstanden (Andi: Ton beim Loslassen) und kostete einen Zwischen-Commit.
- **Bei einer Produktfrage den Satz des Nutzers wörtlich nehmen und die Folge zurückfragen:** „zusammen mit dem
  Aufnehmen“ meinte das Loslassen der Maustaste, nicht das technische Einfrieren. Die Rückfrage („auch bei Abbruch?“)
  war richtig, aber sie fragte nach dem Abbruch statt nach dem Zeitpunkt.
- **Kein Wrapper um ein Programm, dessen Pfad KWin prüft** (ADR-0070): Zusatzpfade per `-ldflags -X`.
- **Auto-Modus lehnt ab:** ein aus dem Netz geladenes Programm ausführen (appimagetool) und ins Board eines anderen
  Projekts schreiben. Nicht umgehen; einen Weg ohne das Programm suchen (AppImage = Laufzeit + SquashFS) bzw. den Text
  Andi geben.
- **Ein Test, der beim ersten Lauf grün ist, prüft vielleicht nichts** (#500): Die einfarbige Seitenleiste machte den
  Bänder-Ausschluss untestbar; mit Verlauf fand der neue Fußzeilen-Test einen echten Fehler (bewegte Bänder über das
  ganze Bild). Testdaten so bauen, dass genau die Eigenschaft zählt, die der Code behandelt.
- **Ein überlebender Mutant kann toten Code zeigen** (FS16): godbus legt einen Objektpfad auch in einen String ab, der
  Rückfallzweig wurde nie erreicht — Zweig streichen statt Mutant als äquivalent markieren.
- **Sub-Agent-Prompts brauchen den Auflagen-Block auch für den Abruf-Agenten** (web-fetch): Der Hook
  `agent-prompt-check.py` lehnt sonst ab; der Block steht in `~/.claude/commands/sprint-abschluss.md` Phase 2.
- **Ein Sprint mit Karten von Andi und blockierten Karten kommt allein nicht weiter:** Andi wollte Sprint 17 anhalten
  und Sprint 16 gemeinsam abschließen — früher fragen, statt in den nächsten Sprint auszuweichen.
- **Nach einer Codeänderung den Mutanten-Trockenlauf über alle Gruppen fahren, nicht nur über die eigene** (Karte
  #524, 07.12.2026): Die Erweiterung einer `case`-Liste in `internal/ui/bibliothek.go` verschob das Muster von VM12 in
  `verzoegerung-menue.json`; die eigene Gruppe war sauber, die CI (Job `wurzel`, Schritt `scripts/mutanten`) wurde
  rot, und die Annotation sagte nur „exit code 1“. Vor dem Push: `cd scripts/mutanten && go run . -wurzel ../.. -trocken`.
- **Mutantennamen sind nur innerhalb einer Gruppe eindeutig** (08.12.2026): Ein Skript, das Mutanten über alle
  `*.json` am Namensanfang („E26“) ändert, traf auch `ebenen.json` und `einrasten.json`. Gruppen gezielt ansprechen
  (Dateiname plus voller Name) und danach `git diff --stat -- scripts/mutanten/*.json` lesen.
- **Das Write-Werkzeug macht aus `﻿`, ` ` in Go-Quelltext echte Zeichen** (08.12.2026): Ein BOM in einem
  Stringliteral ist ein Baufehler („illegal byte order mark“), U+2028 baut, ist aber unsichtbar. Unsichtbare Zeichen
  danach per `sed` als Escape schreiben und mit `grep -n 'u2028'` nachsehen.
- **Gio liefert jede Taste doppelt: als `key.Event` (nur mit passendem Filter) und als `key.EditEvent` mit dem Text**
  (08.12.2026, `third_party/gio/app/internal/xkb/xkb_unix.go`): Eine Tafel mit Textfeldern meldet die Leertaste nicht
  als Taste an, sonst kommen Knopfdruck und Leerzeichen zugleich; Knöpfe reagieren dann auf das `EditEvent` „ “.
- **Ein Feld im Dokument statt in den Dateiangaben trägt Rückgängig, Rettungskopie und Abzug von selbst** (Karte #487):
  Aber jeder Weg, der Angaben gesammelt setzt (`SetzeAngaben` beim Wiederherstellen), muss das neue Feld in denselben
  Schritt nehmen (Kritik K-6), und jeder Test, der den Autor über `Metadaten` vorgab, gibt ihn jetzt über das Dokument.
- **Leere Auswahl ist nur dann Erfolg, wenn der Filter selbst sie leert** (Kritik K-3): `-seit` mit Tippfehler in
  `-gruppe` meldete Exit 0. Erst die Eingaben prüfen, dann filtern.

## Sprint-Abschluss 17 und Release v0.11.0 (08./09.12.2026, F-1636 bis F-1651)

- **Den zweiten Verify nach dem Diff bestimmen, nicht nach dem Typ des Findings** (Sitzungskritik K-2, F-1650): Eine
  als `[D]` eingetragene Behebung änderte den Exit-Code auf dem Signalpfad eines `[K]`-Findings. Der zweite Durchlauf
  entfiel mit der Begründung „am [K]-Pfad nur ein Test“, und genau dort öffnete sich nach einem Signal der Editor.
  Regel jetzt in `docs/qa/sprint-abschluss.md` Phase 2b.
- **Ein neuer Rückgabewert braucht einen Blick auf jeden Aufrufer** (F-1650): `scrolle` gab nach einem Signal Exit 1
  und die Ablage zurück; der Aufrufer fragte nur die Ablage ab und startete den Editor. Wer „Abbruch“ meldet, gibt nichts
  zum Weiterarbeiten zurück.
- **Der erste Mutantenlauf mit leerer Zuordnung dauert fast einen Tag** (4487 Mutanten, 4441 über das ganze Paket):
  vor einem Abschluss mit Termin einplanen oder auslagern (Karte #539). Danach ist `tmp/mutanten/zuordnung.json`
  gefüllt und wertvoll — nie mit aufräumen; `go run . -raeumen` entfernt nur `lauf-*`.
- **Der Trockenlauf prüft das Muster, nicht den Bau** (F-1651): Vier Mutanten bauten nach Typänderungen nicht mehr und
  galten als „MUSTER OK“. Nach einer Änderung an Signaturen oder Typen die betroffenen Gruppen einzeln echt fahren.
  Seit F-1712 (11.12.) baut `-trocken -bau -seit origin/main` die geänderten Mutanten ohne Testlauf; H490-1 („declared
  and not used“) wäre so vor dem Push aufgefallen. Die Auswahl muss dafür eng sein: Mit der Regel des echten Laufs
  (geänderter Testordner wählt alle Mutanten des Ordners) lief der CI-Schritt 20 Minuten (Kritik 11.12. K-3). Und die
  Ausgabe eines solchen Laufs nie nur mit `tail` ansehen: Die FEHLER-Zeile steht mitten drin.
- **„Alte Lücke“ erst nach einem Blick in alte Läufe behaupten** (K-3): MU17 und PU8 waren früher ROT; die Testwirkung
  ging durch spätere Codeänderungen verloren. Alte Ausgaben unter `tmp/` mit `grep -rh 'NAME: ROT' tmp` suchen.
- **Ein Test, der auf dem Tag-Commit läuft, sieht den Tag** (TestPaketstand): Auf dem getaggten HEAD mit schon
  zurückgesetztem `freigabe = false` ist er rot, nach dem Commit grün. Tests vor einem Commit immer mit `&&` in die
  Kette, damit Rot den Commit verhindert, statt danach zu erklären.
- **Eine Befehlskette darf nie auf Eingabe warten** (`cat >> /dev/null` ohne Umleitung hing 20 Minuten): Hintergrund-
  befehle ohne stdin-Bedarf schreiben; hängt ein Lauf ohne Ausgabe, zuerst den eigenen Befehl lesen.
- **Ausnahme für ein `[B]` ist Andis Einzelentscheidung, kein Pfad** (Q-2, K-4): Frage mit Varianten und Antwort wörtlich
  ins Finding, gilt für genau einen Release (`docs/qa/sprint-abschluss.md` „Einzelentscheidung für ein [B]“).
- **Öffentliche Wissensdateien neutral halten** (Q-3): Anlass einer Recherche nicht als „Kontaktanfrage an Andi“,
  fremde Projekte nur mit Beobachtbarem beschreiben.
- **`go build ./cmd/schnapp` legt die Programmdatei `schnapp` in die Wurzel** (gitignoriert): zum Prüfen, ob es baut,
  `go build -o /dev/null ./cmd/schnapp` oder `go vet` nehmen.


## Aufnahmeschicht, Portal und wlroots (10.12.2026, Karten #546, #460, #548, #461; Kritik und QA 10.12.)

- **Unsicher ist nicht nein** (ADR-0078 Nachtrag 1 Punkt 5): Läuft eine Prüfung der Erkennung in ihre Frist, ist das
  Ergebnis unsicher. Ein Editor ohne Aufnahme übernimmt es nicht, sonst bleibt ein einmal langsamer Bus für die ganze
  Sitzung als falsch grauer Eintrag stehen.
- **Eine Frist nur am Aufruf, nicht am Verbindungsaufbau, ist keine** (F-1656/F-1662): Gegenprobe ohne
  `dbus.WithContext` muss einen Test röten; der Test braucht einen Socket, der annimmt und nie antwortet (abstrakter
  Unix-Socket), und eine eigene Wachfrist im Test.
- **Die Quelle der Wahrheit für ein Portal ist der Quellcode der Backends, nicht die Schnittstellendoku:** Die Doku
  beschreibt Screenshot v3 (`target`), GNOME und KDE melden v2; zu Eigentum und Löschen der Datei sagt die Doku nichts,
  beide Backends schreiben in den Bilderordner.
- **Portal-Probe im virtuellen KWin:** Das Portal startet auf dem privaten Bus nur mit `dbus-update-activation-environment
  --all` und `XDG_CURRENT_DESKTOP=KDE`. Ohne gespeicherte Berechtigung `screenshot` (Permission Store, Tabelle und
  Kennung `screenshot`, App-Kennung leer für Programme ohne Flatpak) wartet die nicht interaktive Aufnahme auf eine
  Rückfrage, die niemand sieht — daraus die Frist von 5 Minuten (ADR-0079 Punkt 9).
- **Eine abgebrochene Probe stellt nichts zurück:** Ein Probeskript, das eine Einstellung umschreibt und am Ende
  zurückkopiert, verliert den Ursprung, wenn ein Lauf an der Zeitgrenze endet und der nächste den veränderten Stand als
  „vorher“ sichert. Ursprung einmal außerhalb sichern oder per `trap` zurückstellen.
- **Erst den Namen prüfen, dann aufnehmen:** Jede Portal-Aufnahme kostet eine Rückfrage und eine Datei; ein Tippfehler
  im Monitornamen darf beides nicht auslösen.
- **Automatische Wahl nicht an einer nicht gebauten Schicht enden lassen** (Kritik 10.12. Befund 1): Wer eine Schicht
  erkennt, die er noch nicht kann, prüft die nächste gebaute (ADR-0078 Nachtrag 2).
- **Eine Zeitspanne ist keine Klammer** (Befund 6): Das 2-s-Gedächtnis des Portals hätte nach einem kurzen Countdown
  das alte Bild geliefert; der Aufrufer verwirft es ausdrücklich (`Vergiss`).
- **Öffnen mit `O_NONBLOCK`, wenn die Datei von außen genannt wird** (Befund 5): Eine FIFO hinter der URI blockiert
  `open` sonst ohne Frist; erst `fstat` auf dem offenen Deskriptor entscheidet, ob es eine reguläre Datei ist.
- **Registerdateien mit `register-schreiben.mjs`, Commit-Nachricht per Datei:** In dieser Sitzung liefen Findings
  zuerst per Wegwerf-Skript und Commits per `-F -` mit Heredoc; das Kompaktblatt verlangt beides anders.

## Übernahmeliste, Pfeil über der Naht (11.12.2026 abends, Karten #567, #568, F-1739 bis F-1744)

- **Ein Stand je Zeile, der das Bearbeiten übersteht:** Größe und Änderungszeit ändern sich mit jedem Speichern; die
  Erstellzeit im snAP-Block bleibt. Wer eine Datei über einen Namen wiederfinden will, der neu vergeben werden kann,
  merkt sich ein Merkmal, das nur diese Datei trägt (F-1739).
- **„Jüngste noch gültige Zeile“, nicht „letzte passende“** (Verify W-4): Nach Papierkorb und Wiederherstellen kann
  eine ältere Zeile wieder stimmen. Rückwärts prüfen, mit Obergrenze.
- **Eine Darstellungsregel ändern heißt jede Stelle aufzählen, die die Lage braucht:** Renderer, Editor, SVG, Treffer,
  Griffe, Bogen-Ziehen, Auswahlrahmen, Drehgriff, Sichtbarkeitsgrenze, Fußzeile, Einrasten, Schatten, Rand. Bei F-1742
  fand jeder Prüflauf weitere (Verify W-1 bis W-5, Kritik K-1 bis K-3).
- **Ein Rechteck der Ansicht nie über `ZuOriginal` zurückrechnen und im Original weiterrechnen:** Eine Kante auf oder
  hinter einer Naht landet am fernen Rand des Streifens; das Rechteck wächst um die Streifenbreite (Kritik K-1: ein
  Pfeil ließ sich so aus dem Bild schieben). Zurückrechnen nur, wenn die Ecken sofort wieder mit `ZuAnsicht`
  abgebildet werden (Rahmen, Griffe).
- **Testfälle asymmetrisch anlegen:** Liegt der Streifen mittig unter dem Pfeil, fallen die Mitte im Original und die
  Mitte in der Ansicht zusammen; zwei Mutanten (PN3, PN-K3) überlebten nur deshalb.
- **Ein Test, der seine Erwartung aus der geprüften Funktion rechnet, prüft sie nicht:** Der Rendervergleich gegen
  `PfeilAnsicht` ließ einen Fehler in `PfeilAnsicht` selbst durch; dafür braucht es einen Test mit festen Zahlen.
- **Rastervergleich rsvg gegen Renderer als dauerhafter Test:** Die Gegenproben des Verify (`pfeil_naht_raster_test.go`)
  fanden den einzigen echten Unterschied im Export; als Test bleiben sie.
- **Eine Verify-Nacharbeit mit neuem Produktcode braucht je Stelle einen Test oder Mutanten**, sonst ist sie der
  ungeprüfteste Teil der Sitzung (K-1 kam aus der Nacharbeit 1ce71e6f).
- **Mit wenig Kontext gearbeitet, trotzdem die Werkzeuge nehmen:** Findings liefen auch hier per Wegwerf-Skript statt
  `register-schreiben.mjs`, Commits per Heredoc; beim nächsten Mal das Kompaktblatt befolgen.

## 11.12.2026 spät — Sprint-Abschluss 20, Schatten in Bändern, Hyprland-VM

- **Eine Kritiker-Probe kann eine Eigenschaft verlangen, die es nie gab:** F-1756 forderte `s:gruppe` im SVG-Export,
  der Export schreibt aber gar keine `s:`-Attribute (`schreiber.attr` bei `rundlauf = false`). Vor dem Fix eines
  „Rückschritts“ die Behauptung am alten Stand prüfen (`git show <tag>:<datei>`), sonst baut man totes Verhalten ein.
- **Bänder mit eigenem Ausschnitt brauchen für Nachbarschaftsfilter das Ganze:** Ein Weichzeichner je Band sieht am
  Bandrand Nullen; das Fenster muss um die Reichweite des Filters überstehen, und das Objekt muss auch außerhalb des
  Bands gezeichnet werden (F-1744). Die Reichweite nachrechnen statt doppelt nehmen (Verify V-1: Speicher ×3).
- **Abschneiden statt Runden summiert sich je Ebene:** Zwei Mischschritte in 8 Bit (Ebene auf durchsichtigem Grund,
  dann über das Bild) weichen um eine Stufe je Ebene ab (F-1746). Grenzen deshalb als „je Ebene“ formulieren, nicht
  als feste Zahl aus einem Testdokument.
- **Ein Cache je Ort verdoppelt Geschwärztes:** Zeigen zwei Bibliotheken dieselbe Datei, braucht das Vorschaubild
  einen Schlüssel nach dem Ort der Datei, nicht nach dem Pfad innerhalb der Bibliothek (F-1747). Bei jedem neuen
  Index oder Cache fragen: Kann dieselbe Datei zweimal darin stehen, und erreicht Schwärzen dann beide?
- **Stand einer Test-VM vor dem Start prüfen, nicht aus der Übergabe übernehmen:** Die Übergabe sagte „VM aus“, sie
  lief seit Stunden; ein zweiter Start scheiterte am Schreib-Lock und überschrieb dabei den QMP-Socket der laufenden.
  Erst `vm.sh status`, dann `start` (das neue `vm.sh` bricht bei laufender VM ab).
- **cloud-init Final Stage wartet auf `time-sync.target`:** Ohne erreichbares NTP (UDP/123 gesperrt) startet sie nie,
  die Einrichtung hängt ohne Fehlermeldung am Login-Prompt. `systemd-time-wait-sync` im Seed maskieren, die Uhr kommt
  von QEMU. Gemessen mit `systemctl list-jobs` und `/var/log/cloud-init.log`, ohne `journalctl`.
- **Prüfmuster und `git push` getrennt aufrufen:** Ein langer kombinierter Aufruf mit `push` wurde einmal abgelehnt;
  einzeln liefen beide.

- **Fremde Formate erst gegen die Spezifikation lesen, dann deuten:** Die Flatpak-Freigabe brauchte vier Verify-Läufe
  (F-1750, F-1768, F-1774, F-1781): „Ordner vorhanden“ statt „freigegeben“, dann „irgendein rw“ statt „genauester
  Eintrag“, dann Verweise nur einseitig, dann `host` als `/`. Alles stand in flatpak-metadata(5). Bei einem Parser für
  ein fremdes Format zuerst die Manpage ganz lesen und die Fälle als Testtabelle schreiben, dann bauen.
- **Ein Fix kann den Nachbarfall brechen:** Der Fix für Verweise (F-1775) brach ein Heim hinter einem Verweis (F-1781).
  Zu jedem Fix, der eine Bedingung verschärft, den legitimen Gegenfall als Test dazuschreiben.
- **Die Oberfläche hängt den Text hinter einem Fehlerwert an:** `fmt.Errorf("%w (%v)", Wert, err)` bringt Pfade und
  deutsche Innentexte in die Meldung (`ui.fehlerGrund`). Nach außen nur blanke Fehlerwerte oder Systemfehler ohne Pfad.
- **perl mit `|` als Trenner zerschießt Code mit `||`:** Für Ersetzungen in Go-Dateien das Edit-Werkzeug oder Python
  nehmen (orte.go am 12.12.).
- **Eine ungemessene Plattform-Annahme bekommt eine Karte, nicht nur einen Satz im ADR:** Ob `flatpak override` in
  `/.flatpak-info` erscheint, stand nur im ADR und an der Einstiegskarte, nicht auf der Flathub-Karte #514, die die
  Echtprobe machen muss (QA 12.12., F-1791). Annahme → Zeile im agentContext der Karte, die sie prüfen wird.
- **Ein neuer Ordner neben den Daten wird von jedem Durchlauf gefunden:** Der Papierkorb an der Wurzel eines
  Datenträgers lag in der Ablage, wenn sie selbst die Wurzel war; Abgleich trug die weggeworfene Aufnahme wieder ein
  (F-1786). Bei jedem Ort, den Schnapp neu anlegt, fragen: Liegt er unter einem Ordner, den ein Durchlauf liest?
- **Trailer auch für Nacharbeit aus der Abschluss-Kritik:** Ein Commit, der Befunde eines Kritikers behebt, nennt dessen Modell, auch wenn die Kritik in einer früheren Sitzung lief (F-1795: vier Commits nannten nur Opus).
- **Ein neuer Zeichenweg nimmt alten Tests ihren Weg** (Mutantenlauf 48977538649, RA2 und SG11): Seit F-1742 zeichnet
  der Renderer Pfeil und Linie über einer Naht flach in der Ansicht. Die Tests für Rand und Stützpunkte je Bereich
  arbeiteten mit Pfeilen und liefen weiter grün, prüften aber nichts mehr. Wer einen Objekttyp auf einen anderen Weg
  legt, sucht die Tests des alten Wegs (`grep` nach der Funktion, dann nach dem Objekttyp in den Tests) und stellt sie
  auf einen Typ um, der den alten Weg noch nimmt (hier Freihand).
- **Ein Test, der eine Umgebungsgrenze braucht, braucht eine Naht** (AM-V10): Der Test der echten Wurzelsuche tötete
  den Mutanten nur, wo das temporäre Verzeichnis auf einem anderen Gerät als `/` liegt (lokal tmpfs, im Runner nicht).
  Grenzen wie Gerät, Rechte oder Kernzahl mit erfundenen Werten über eine Funktionsnaht prüfen, den echten Test als
  Ergänzung behalten.
- **Ein neuer Aufruf vor dem alten verschiebt, was ein Test auslöst** (M61): Seit F-1748 fragt `capture_screen` die
  Orte schon vor der Aufnahme. Der Test, der beim Fragen der Orte abbrach, traf damit die Vorprüfung statt das Ablegen.
  Tests, die an einer Naht eingreifen, zählen die Aufrufe und prüfen die Zahl.
- **Testbilder an einer Naht brauchen Abstand zur ausgefransten Kante:** Die Naht zeichnet rund 8 Pixel zu jeder Seite
  einen durchsichtigen Rand. Prüfpunkte außerhalb wählen, sonst prüft man Durchsichtigkeit statt Strich.
- **Ein Erfolg von außen wird nachgeprüft** (Kritik 12.12. K-3): Meldete das Papierkorb-Portal 1, strich Schnapp die
  Aufnahme aus Index und Vorschau, ohne zu sehen, ob die Datei weg war. Wo ein fremder Dienst eine Datei bewegen oder
  löschen soll, prüft der eigene Code danach mit `Lstat`, und erst dann ändert er den eigenen Bestand.
- **Ein Laufnamen-Filter prüft auf Gleichheit, nicht auf den Anfang** (Kritik 12.12. K-2): Der jq-Filter der
  Mutantenläufe ließ mit `startswith` auch `seit="",x"` durch, denn `",x` ist ein gültiger Ref-Name, und er übersah
  Starts auf anderen Zweigen. Erlaubte Namen ganz ausschreiben, den Zweig dazu prüfen und den Filter gegen eine kleine
  Datei mit den Grenzfällen laufen lassen.

## 12.12.2026 abends — Sprint-Abschluss 21 (F-1799 bis F-1806, COPR mit offiziellem Go)

- **Fremder Text im Dateinamen muss auf jedem Dateisystem gültig sein** (K-1): Linux erlaubt `: ? * " < > |`, FAT,
  exFAT, NTFS und SMB nicht. Ein Fenstertitel mit `|` ließ das Ablegen auf einem Stick scheitern, die Aufnahme war weg.
  Wer fremden Text in einen Namen setzt, bereinigt für das strengste Ziel, und ein Name beginnt nie mit `-` (sonst liest
  ihn das nächste Programm als Option).
- **Was beim Paketladen verdrahtet wird, gehört in `init`, nicht mitten in `main`** (K-2): Eine Zuweisung in `main`
  sieht kein Test; fällt sie weg, bleibt alles grün und das Programm kaputt. In `init` prüft ein Test sie samt Frist.
- **Eine Frist je Ruf ist keine Frist je Lauf** (K-3): Zehn Sekunden je Ruf unter einer Sperre ergeben bei N Dateien
  N × 10 s. Wo eine Sperre gehalten wird, braucht der ganze Lauf eine eigene Grenze, abgestimmt auf die Fristen, die auf
  dieselbe Sperre warten.
- **Hinkt die Distribution mit Go nach, trägt das SRPM das offizielle Archiv** (ADR-0075 Nachtrag 7): Mindestfassung
  absenken hieße mit bekannter Schwachstelle bauen, Internet im Bau macht jeden Bau netzabhängig. Source2 mit Prüfsumme,
  im Bau nur genutzt, wenn das Distro-Go zu alt ist, hält den Bau offline und entfällt von selbst.
- **`until ! pgrep -f MUSTER` findet sich selbst**: Die Warteschleife trägt das Muster in der eigenen Befehlszeile und
  endet nie. Auf das Ende eines eigenen Hintergrundlaufs wartet man über dessen Benachrichtigung, nicht über pgrep.

## 13./14.12.2026 — Abschluss Sprint 22, v0.14.1, Echtproben im Flatpak (F-1835 bis F-1853)

- **Umgebungsvariablen sind bei `schnapp mcp` keine Vertrauensquelle, auch `FLATPAK_ID` nicht** (F-1835): Die Umgebung
  setzt der Agenten-Client, eine `.mcp.json` aus einem fremden Repo genügt. Was der Sandkasten ist, steht in
  `/.flatpak-info` (legt flatpak schreibgeschützt an); daraus liest `internal/appid` die App-ID. Wer im Code
  `os.Getenv` für etwas Sichtbares oder Sicherheitsrelevantes nimmt, fragt zuerst, wer die Umgebung setzt.
- **Zwei Kopien derselben Auswahl driften** (F-1838): Eine Paketvariable in einem kleinen gemeinsamen Paket, die Tests
  setzen und zurücksetzen dürfen, macht die Verdrahtung prüfbar (`setzeKennung`, `TestHinweisNenntKennung`).
- **Ein Test der Hilfsfunktion hält den Fix nicht** (F-1836, F-1837): Erst die Gegenprobe an genau den Fix-Zeilen zeigt,
  ob ein Test den Aufrufer prüft. Ein Test, der `x == x` vergleicht, weil `init` beide gleich setzt, prüft nichts.
- **Nacharbeit an Produktdateien bricht Mutanten-Muster still** (F-1841): Vor jedem Push mit geänderten Produktdateien
  `cd scripts/mutanten && go run . -wurzel ../.. -trocken -bau -seit origin/main`; der nächste CI-Lauf wäre sonst rot.
- **Nach einem Push auch den Probelauf `release` abfragen, wenn der Commit dessen `paths` berührt** (F-1847): Der Lauf zu
  4bcb5566 (nur Paketdateien) war rot (flatpak-builder, `xvfb-run` Exit 139), abgefragt war nur `test`.
- **Im Flatpak ist das echte `~/.config` unsichtbar** (F-1846): Was der Code aus dem Heim der Benutzerdatenbank liest
  (Einwilligung der Agenten), sieht der Sandkasten nicht, solange das Manifest es nicht freigibt. Eine Meldung, die auf
  eine solche Datei verweist, führt im Flatpak ins Leere.
- **Echtprobe belegt, was gemessen ist, nicht die Erklärung** (F-1850): „Das Bild bleibt nach dem Schließen“ ist
  gemessen; „KWin gibt dem Sandkasten data-control“ ist ein Schluss, solange keine `SCHNAPP_DEBUG`-Zeile das Protokoll
  zeigt.
- **`flatpak remote-ls <URL>` gibt es nicht** (F-1849): Abfragen eines Repos gehen über einen eingerichteten Remote, für
  Proben abgetrennt: `FLATPAK_USER_DIR=$PWD/tmp/flatpak/probe flatpak --user remote-add … .flatpakrepo`, dann
  `remote-info`; Andis Installation bleibt unberührt.

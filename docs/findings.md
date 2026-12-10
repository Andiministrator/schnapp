# Findings

Typen: `[S]` Sicherheit · `[K]` Stabilität · `[B]` Blockierend · `[V]` Verbesserung · `[D]` Konsistenz.
Priorität: P0 (sofort) · P1 (diesen Sprint) · P2 (nächsten Sprint) · P3 (irgendwann).
Schulden-Grenze: > 10 offene `[K]`-Findings → Hygiene-Sprint einplanen.

**Jedes offene Finding hat eine offene Board-Karte** mit seiner F-Nummer in Titel oder Beschreibung.

**Pflichtangaben für offen eingetragene Befunde:**
- **Prüfbefehl** — ein Aufruf mit erwartetem Wert, an dem sich ablesen lässt, ob die Lücke noch besteht. Am besten
  eine Verhaltensprobe (Test, Aufruf, Messung); ein Wort-`grep` nur für reine Doku-Befunde.
- **Widerlegungsbedingung** — nur bei Befunden, deren Fix-Richtung Code ändert: woran sich zeigt, dass der notierte Weg
  nicht trägt. Für `[D]` freiwillig.

Im selben Zug gefundene und behobene Befunde brauchen beides nicht; dort steht der Test im Fix-Commit.

## Offen

| ID | Typ | P | Sprint | Beschreibung | Status |
|---|---|---|---|---|---|
| F-1670 | [K] | P3 | Sprint 19 | **Paketprüfung unter rootlosem Docker/Podman** (Sitzungskritik 10.12. K-7): `packaging/copr/pruefen.sh`, `packaging/nixpkgs/pruefen.sh` und `packaging/appimage/bauen.sh` geben Dateien per `chown` auf `$(id -u):$(id -g)` zurück. Unter rootlosem Podman (Fedora, wo `docker` oft Podman ist) ist root im Container der Aufrufer selbst; das chown machte die Dateien zu einer Sub-UID, unlöschbar. Geprobt nur mit root-Docker. **Prüfbefehl:** Lauf unter `podman` rootless → `find tmp/copr -not -user "$(id -u)" \| head -1` leer. | offen (Karte „Paketprüfung: Rückgabe der Dateien unter rootlosem Podman“); Grenze im Kopf von copr/pruefen.sh genannt |
| F-1665 | [D] | P3 | Sprint 18 | **Freigabe-Notizen v0.12.0 versprechen für --scroll/--window fähigkeitsbezogene Meldungen, die 0.12.0 nicht erreicht** (Sitzungs-QA 10.12. Q-1): `pruefeSchicht` endet auf Nicht-KWin-Schichten schon an „does not support yet“; die Begründung „cannot pick a window“ usw. sieht man nur am grauen Editor-Eintrag. Tag-Baum unveränderlich. **Prüfbefehl:** Notizen v0.13.0 enthalten die Richtigstellung. | eingeplant Sprint 19, Karte #547 (Text dort fertig, Datei erst im Freigabe-Commit; Entscheidung Claude im Auftrag Andi: Richtigstellung in den Notizen der nächsten Version, Release-Seite bleibt) |
| F-1643 | [V] | P3 | Sprint 17 | **Scroll-Ergebnis mehrfach im Speicher, keine Rückmeldung beim Ablegen** (Kritik Abschluss S17, Fund 8): Messung 1920 × 32 400: Spitze rund 714 MB bei 249 MB Rohgröße (`stitch` Zeilen plus `Bild()` plus NRGBA-Kopie in `scrolle`); die Plakette schließt vor dem Ablegen, das Kodieren eines hohen Bilds bleibt ohne Anzeige. **Prüfbefehl:** `tmp/s17/abschluss/kritik/stitchmess` (`go run . 1920 1080`) → Heap unter dem Doppelten der Rohgröße. **Widerlegungsbedingung:** —. | teilweise behoben (Nacharbeit Abschluss S17): `alsNRGBA` übergibt das deckende Ergebnis ohne Kopie (`TestAlsNRGBA`). **Offen:** Spitze in `stitch.Bild()` (Zeilen und Ergebnis zugleich) und Rückmeldung beim Ablegen eines hohen Bilds (Karte #536, Backlog) |
| F-1490 | [V] | P3 | Sprint 14 | **Verify Sprint-Abschluss 14: Testlücken der Nacharbeit F-1482 und Hangup-Sprung** (V-1, V-3): Sechs eigene Mutanten des Verify überleben (Nachprüfung in `insBild`, zu großes Einzelobjekt, Rückfall ohne Versatz beim Doppeln mehrerer, `sichtbarWie` nur am ersten Objekt, belegte Ecken in `weiterRuecken`; Muster in `tmp/s14/abschluss/verify/mut/v1.json`); Verhalten laut Proben richtig. Der Hangup-Sprung unter nohup (F-1487) steht nicht in `scripts/testsprung/erlaubt.txt` — nur Läufe unter nohup scheitern daran, die CI nicht. **Prüfbefehl:** `cd scripts/mutanten && go run . -gruppe doppelversatz` mit DV8–DV13 → alle rot. | backlog (Karte #474) |
| F-1484 | [V] | P3 | Sprint 14 | **Kombinationsproben der Sprint-Kritik nur in der Kopie des Kritikers** (Kritik A V-1): Mutation der Format-Beispiele, Zufallsbedienung und Rastervergleich Drehung × Naht × Rand × Effekte fanden nichts, laufen aber in keiner Testkette. **Prüfbefehl:** `go test ./internal/canvas ./internal/fileformat -run 'Zufall\|Kombi' -v` findet die übernommenen Tests. | backlog (Karte #474) |
| F-1475 | [K] | P3 | Sprint 14 | **Zeitversprechen unter 4 Kernen: bildgroße Vielecke, Textmarker und Lupen an der Budgetgrenze 23 bis 50 s** (Karte #441, ADR-0020 Nachtrag 15, Kritik #441 D-1): Ab 4 Kernen bleiben alle gemessenen Fälle unter 18 s; mit 2 Kernen Vielecke 27,6 s, Textmarker 23,5 s, Lupen 23 bis 27 s; mit `GOMAXPROCS=1` Vielecke 26,8/37,1 s, Textmarker 40,4 s, Lupen bis 49,5 s (vorher ebenso oder schlechter). Ursache: `fuellGewicht` misst einkernig rund 7 ns je Pixel, ein Dokument aus lauter ungespeicherten Füllungen braucht dort rund 35 s; ein höheres Gewicht rückte das Alltagsdokument an die Grenze (F-131). **Prüfbefehl:** `GOMAXPROCS=2 SCHNAPP_MESSUNG=1 go test ./internal/render -run TestDeckkraftMessung -v` — alle Fälle unter rund 21 s. **Widerlegungsbedingung:** Rechner mit weniger als 4 Kernen sind kein Ziel von Schnapp (dann akzeptiert). | offen (Karte #443) |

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
| F-1799 | [K] | P2 | Sprint 21 | **Fenstertitel mit `: ? * " < > \|` ließ das Ablegen auf FAT/exFAT/NTFS/SMB scheitern** (Kritik Abschluss S21 K-1, Fable): `bereinigeFreitext` ersetzte nur Pfadtrenner, Steuer- und Formatzeichen; vfat/exfat lehnen solche Namen mit EINVAL ab, die Aufnahme ging verloren („Could not save“). | behoben (Karte #588, 29308982): `fremdZeichen` werden Leerzeichen; `TestBereinigeFreitext`, Mutant HK20; ADR-0016 Nachtrag 19 Punkt 1 |
| F-1800 | [V] | P2 | Sprint 21 | **Verdrahtung und Frist des Papierkorb-Portals ungetestet** (K-2): `library.PortalPapierkorb = portalPapierkorb` in `cmd/schnapp/main.go` und die 10-s-Frist hatten weder Test noch Mutant; der Bus-Test kannte kein hängendes Portal. | behoben (Karte #588, 29308982): Anbindung in `init`, `TestPapierkorbPortalVerdrahtet`, Bus-Test mit hängendem Portal, Mutanten PP-S21-4 bis 6; Nachtrag 19 Punkt 6 |
| F-1801 | [K] | P3 | Sprint 21 | **Portal-Rufe unter `b.mu` ohne Gesamtgrenze** (K-3): Ein langsames, aber erfolgreiches Portal hielt die Sperre beim Wegwerfen vieler Aufnahmen beliebig lange; das Speichern beim Beenden wartet höchstens 15 s. | behoben (Karte #588, 29308982): `portalZeit` 5 s je Lauf, `TestPortalZeitgrenzeJeLauf`, Mutanten PP-S21-1, PP-S21-2; Nachtrag 19 Punkt 7 (Verbindung je Ruf bleibt, begründet) |
| F-1802 | [S] | P3 | Sprint 21 | **Fremdbestimmter Text im Dateinamen: führendes `-`, `$`, Backtick** (K-4): `{app}-{n}` ohne Programm ergab `-1.png`, ein Titel `-rf ~` den Namen `-rf ~.png`; Shell-Zeichen blieben stehen. | behoben (Karte #588, 29308982): Bindestrich am Stufenanfang fällt weg, `$` und Backtick werden Leerzeichen; `TestMusterHerkunft`, Mutanten HK20, HK21; Nachtrag 19 Punkte 1 und 2 |
| F-1803 | [S] | P3 | Sprint 21 | **`resourceClass` ging unbeschnitten in `{app}`** (K-5): Eine Fensterklasse als Pfad trug Ordner- und Benutzernamen in den Dateinamen. | behoben (Karte #588, 29308982): nur der letzte Bestandteil; `TestFensterAngaben` „Klasse als Pfad“, Mutant HK23; Nachtrag 19 Punkt 3 |
| F-1804 | [V] | P3 | Sprint 21 | **Test „nichts in den Metadaten“ prüfte nur die gelesenen Metadaten** (K-6): ein künftiger Textblock oder die Vorschau fielen nicht auf. | behoben (Karte #588, 29308982): `TestAblegenMitHerkunft` sucht in den Rohbytes von Datei und Vorschau; Nachtrag 19 Punkt 9 |
| F-1805 | [K] | P3 | Sprint 21 | **Nach einem Portal-Fehler nicht nachgeprüft** (K-7): Warf das Portal die Datei trotz Fristablauf weg, blieben Index und Vorschau stehen. | behoben (Karte #588, 29308982): `Lstat` nach dem Fehler, `TestPortalFehlerAberDateiWeg`, Mutant PP-S21-3; Nachtrag 19 Punkt 8 |
| F-1806 | [D] | P3 | Sprint 21 | **Kleine Abweichungen Text/Code** (K-8): Nachtrag 17 Punkt 2 ohne `O_NONBLOCK`; Commit 218875b9 nannte `portalAus` auch bei `InPapierkorb`; `agents` nur in gleicher Schreibung verglichen; Formatzeichen zerrissen als Leerzeichen Wörter. | behoben (Karte #588, 29308982): ADR-Text berichtigt, `EqualFold` in `LeseMuster` und `Name`, Formatzeichen fallen weg; Mutanten HK19, HK22, AM-S21; Nachtrag 19 Punkte 4, 5, 7 |

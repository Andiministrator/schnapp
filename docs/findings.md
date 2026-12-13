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
| F-1815 | [K] | P3 | Sprint 21 | **Fristablauf beim Bus-Aufbau konnte als „kein Portal“ herauskommen** (Sitzungskritik 13.12. K-1 und K-6, Fable): Mit `WithContext` schließt godbus die hängende Verbindung selbst; deren Lesefehler konkurrierte im `select` mit `ctx.Done`, Ergebnis `ErrKeinPortal` statt Frist; die Begründung „ohne Mutant“ in Nachtrag 19 Punkt 12 trug nicht. | behoben (Karte #589, e8e66206): `papierkorbRuf` meldet bei abgelaufenem oder abgebrochenem Kontext `ctx.Err()`; `TestPapierkorbFristNieAlsKeinPortal`, Mutant PP-S21-13; ADR-0016 Nachtrag 19 Punkte 12 und 13 |
| F-1816 | [D] | P3 | Sprint 21 | **Doku v0.14.0 nicht stimmig** (K-2 bis K-5, K-7): README nannte GNOME und Hyprland unerprobt (beide in Test-VMs erprobt) und „läuft im Flatpak“ neben „Flatpak geplant“; Release-Notizen versprachen eine Vorschau des nächsten Namens und „gelöschte Nummern kommen nicht wieder“; Metainfo-Datum 12.12. statt Veröffentlichung 13.12.; Stand-Zeile der Lehren alt. Der veröffentlichte Text auf GitHub ist unverändert (Freigabe Andi). | behoben (Karte #589, e8e66206): README beider Sprachen, `docs/releases/v0.14.0.md`, Metainfo `date="2026-12-13"`, `knowledge/topics/lehren.md` |
| F-1817 | [D] | P3 | Sprint 21 | **Quellenlog und Architektur nicht nachgezogen** (Sitzungs-QA 13.12. Q-1, Q-2, Sonnet): COPR-API, Stream-Mirror, go.dev/dl, GitHub-API, godbus fehlten in `knowledge/sources-visited.md`; `docs/architektur.md` ohne Nachtrag 19 und ohne Papierkorb im portal-Absatz. | behoben (Karte #589, e8e66206) |

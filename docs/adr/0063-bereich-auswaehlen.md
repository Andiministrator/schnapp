# ADR-0063: Bildbereiche auswählen (Rechteck, Ellipse, Lasso)

## Status
Akzeptiert (Andi, 03.12.2026: „ich folge deiner empfehlung, aber ‚Bereich ausschneiden‘ und/oder ‚Bereich
löschen‘/Entf wären schon schön“ — dafür Punkt 3a). Vorgeschlagen von Claude Opus 5.5, 03.12.2026, Karte #325 in Sprint 14. Wunsch Andi, 25.11.2026: ein Werkzeug, mit dem
man einen Bereich des Bilds markiert, und danach etwas damit tut. Abnahme über das Muster
`docs/adr/bilder/0063-bereich-muster.png` (Fragen am Ende). Umsetzung erst nach Annahme.

## Kontext
Heute markiert jedes Werkzeug seinen Bereich selbst: Schwärzen, Verpixeln, Weichzeichnen (Rechteck, ADR-0022,
ADR-0058), Zuschneiden (offener Rahmen, ADR-0023 Nachtrag 23), Spotlight (Kasten mit `Aussen`, ADR-0053), Text aus dem
Bild (einmaliger Bereichsmodus `internal/canvas/textbereich.go`, ADR-0035). Wer erst markieren und dann entscheiden
will — „diesen Teil kopieren“, „hier verpixeln, nein doch schwärzen“, eine runde oder freie Form —, kann es nicht.

Zwei Grundsätze begrenzen, was ein Bereich darf: **nicht zerstörend** (Prinzip 1: das Original bleibt, alles andere
ist Angabe) und **Schwärzen ist endgültig** (Prinzip 2: geschwärzte Pixel sind auch im Original weg). Ein „Löschen“
von Pixeln wie in GIMP oder Snagit (Bereich durchsichtig oder in Hintergrundfarbe) gibt es deshalb nicht als stillen
Pixelschnitt.

## Entscheidung

1. **Werkzeug „Bereich“** (Taste **Q**, Symbol gestrichelter Rahmen, nach Auswählen in der Werkzeugleiste). Form über
   den Abschnitt „Shape“ der Leiste wie bei Lupe und Spotlight: **Rechteck** (Voreinstellung), **Ellipse**, **Lasso**
   (frei gezogen, beim Loslassen geschlossen). Umschalt: Quadrat bzw. Kreis; beim Lasso gerade Strecken (Klickpunkte)
   solange Umschalt gehalten ist.
2. **Der Bereich ist Zustand der Sitzung, kein Objekt:** nicht gespeichert, kein Rückgängig-Schritt, nicht in der
   Rettungskopie; gezeigt als „Ameisenlinie“ (schwarz-weiß gestrichelt, nicht animiert) mit Griffen bei Rechteck und
   Ellipse (Lasso: neu ziehen). Koordinaten in **Ansichtspixeln** wie der Bereichsmodus der Texterkennung; Rand der
   Leinwand und Streifen gelten wie dort. Esc, ein Klick daneben oder ein Werkzeugwechsel verwirft ihn; ein neuer Zug
   ersetzt ihn (Umschalt beim Ziehen: hinzufügen, erst Teil c).
3. **Was man damit tut** (Leiste „Bereich“, Kontextmenü auf dem Bereich, Tasten):
   - **Kopieren** (Strg+C): das, was man sieht — Bild **mit** Beschriftungen, gerendert wie „Bild kopieren“, auf den
     Bereich beschnitten; außerhalb von Ellipse und Lasso durchsichtig. Strg+C mit Bereich kopiert nie Objekte.
   - **Schwärzen / Verpixeln / Weichzeichnen** (B, P, U wirken auf den Bereich, solange er steht, statt das Werkzeug zu wechseln): wie die Werkzeuge,
     endgültig. Rechteck sofort (Teil a); Ellipse und Lasso nur über die Pixel, deren Mitte in der Form liegt (Teil b,
     braucht eine Form an `document.Schwaerzung` und in der Rettungskopie, `rescue.Format` 3).
   - **Zuschneiden** auf den umgebenden Rahmen des Bereichs (ein Rückgängig-Schritt, wie ein übernommener Rahmen).
   - **Spotlight** aus dem Bereich (Rechteck oder Ellipse; Lasso grau): legt ein Spotlight-Objekt an (ADR-0053).
   - **Text aus dem Bereich** (Strg+Umschalt+T): erkennt nur den Bereich, ohne den Bereichsmodus.
   - **Als Ausschnitt einfügen** (Strg+D, Teil c): ein neues Objekt „Ausschnitt“ = eine Lupe mit Faktor 1 ohne
     Linie und ohne Rahmen (ADR-0033), verschiebbar; das Original bleibt. So geht „Teil des Bilds woandershin legen“
     nicht zerstörend, ohne neue Objektart im Format.
   - **Entf / „Bereich löschen“** und **Strg+X / „Bereich ausschneiden“** (= Kopieren, dann Löschen), Punkt 3a.
3a. **Löschen ohne Pixelschnitt (Andi, 03.12.2026):** Löschen legt eine **Abdeckung** in Form des Bereichs an — ein
    Objekt (Rechteck/Ellipse als Kasten ohne Rand, Lasso als geschlossene Fläche ab Teil b) mit der Farbe, die am Rand
    des Bereichs am häufigsten vorkommt (bei Bildschirmfotos der Hintergrund; bei durchsichtiger Leinwand am Bildrand
    durchsichtig ausgeschlossen, dann Weiß). Jeder Export zeigt den Bereich damit gelöscht; die Arbeitsdatei behält das
    Original (Prinzip 1), die Abdeckung lässt sich wieder entfernen oder umfärben. Die Fußzeile sagt einmal: „Erased
    as a cover — the original stays in the Schnapp file. Use Redact (B) for secrets.“ Ein Schritt rückgängig.
4. **Grenzen:** Ellipse und Lasso haben je Bereich höchstens 4096 Punkte (wie Freihand, vereinfacht beim Loslassen);
   ein Bereich unter `MinObjekt` in der Ansicht verfällt. Budget: Kopieren und Schwärzen prüfen wie bisher
   (`render.Pruefe`, Flächenbudget der Schwärzungen).
5. **Agenten:** keine Änderung — `--annotate` und MCP haben schon `redact`, `pixelate`, `blur` mit Rechteck; Formen
   folgen mit Teil b, wenn sie im Dokument stehen.
6. **Umsetzung in Teilen:** (a) Werkzeug mit Rechteck und Ellipse, Ameisenlinie, Griffe, Kopieren, Zuschneiden,
   Schwärzen-Arten mit Rechteck, Text aus dem Bereich; (b) Lasso, Schwärzen in Form (Dokument, Rettungskopie),
   Spotlight aus dem Bereich; (c) Ausschnitt als Lupe, Bereiche addieren.

## Konsequenzen
- Strg+C, B, P, U und Strg+Umschalt+T wirken anders, solange ein Bereich steht; die Fußzeile nennt es, das Menü
  Bearbeiten zeigt „Bereich kopieren“.
- Schwärzen in Form ändert die Rettungskopie (Format 3) und braucht eigene Mutanten am [S]-Pfad.
- Q ist danach belegt.

## Offene Fragen an Andi (auf dem Muster)
1. Taste **Q** für das Werkzeug? (Frei sind G, I, J, O, Q, W, Y, Z; M und L sind Lupe und Spotlight.)
2. Kopieren mit Beschriftungen (was man sieht) — Empfehlung — oder nur die Pixel des Bilds?
3. Entf: ohne Wirkung mit Hinweis — Empfehlung — oder „abdecken“ (legt einen Kasten in der Leinwandfarbe darüber,
   entfernbar, ausdrücklich **kein** Schwärzen)?
4. Teil c (Ausschnitt als verschiebbares Objekt) gewünscht?

// SPDX-License-Identifier: GPL-3.0-or-later

// Package scroll ist der Takt der Scroll-Aufnahme (ADR-0073 Punkte 4 und 5, Nachtrag 1 Punkte 6 und 10), ohne Gio,
// Wayland und D-Bus: rollen, aufnehmen bis das Bild steht, über internal/stitch anhängen, die Schrittweite auf einen
// Versatz von 30 bis 70 % der Bereichshöhe einregeln, und an Seitenende, Nutzerabbruch, Grenzen oder fehlender
// Überlappung enden. Aufnahme, Rollen und Plakette kommen über Schnittstellen herein; die Tests spielen sie nach.
package scroll

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/draw"
	"time"

	"github.com/Andiministrator/schnapp/internal/stitch"
)

// Aufnehmer nimmt den Bereich auf (immer derselbe, Originalauflösung, ohne Plakette und Zeiger).
type Aufnehmer func(ctx context.Context) (image.Image, error)

// Roller rollt den Inhalt unter dem Bereich um stufen Rasten nach unten (Portal oder im Probe-Bau fake_input).
type Roller interface {
	Rolle(ctx context.Context, stufen int) error
}

// Anzeige ist die Plakette: zeigt die bisherige Höhe und meldet, ob der Nutzer beendet hat (Klick, Esc).
type Anzeige interface {
	Hoehe(px int)
	Beendet() bool
}

// Uhr trennt den Takt von der Wanduhr (Tests).
type Uhr interface {
	Jetzt() time.Time
	Schlafe(d time.Duration)
}

type wanduhr struct{}

func (wanduhr) Jetzt() time.Time        { return time.Now() }
func (wanduhr) Schlafe(d time.Duration) { time.Sleep(d) }

// Takt sind die Zeiten und Grenzen eines Laufs; Voreinstellung liefert die Werte aus ADR-0073.
type Takt struct {
	Abstand     time.Duration // zwischen zwei Aufnahmen beim Warten, bis das Bild steht
	Hoechstens  time.Duration // höchstens so lange je Schritt warten
	MaxSchritte int
	Grenzen     stitch.Grenzen
	StartStufen int
	MaxStufen   int
	Uhr         Uhr // nil: Wanduhr
	// ZeigerVon, ZeigerBis: Zeilen der Einzelbilder unter dem Zeiger (stitch.Ausblenden, F-1620); gleich: keine.
	ZeigerVon, ZeigerBis int
	// Rollt der Nutzer selbst (LaufeSelbst, ADR-0073 Punkt 3, Nachtrag 6): Abstand der Aufnahmen, Ruhe ohne neue
	// Zeilen bis zum Ende und die längere Frist vor den ersten neuen Zeilen.
	SelbstAbstand, SelbstRuhe, SelbstStart time.Duration
}

// Voreinstellung: 100 ms Abstand, 1,5 s je Schritt, 200 Schritte, eine Raste zu Beginn, höchstens 50; rollt der
// Nutzer selbst, alle 250 ms aufnehmen, Ende nach 2 s ohne neue Zeilen, vor den ersten nach 10 s.
func Voreinstellung(g stitch.Grenzen) Takt {
	return Takt{Abstand: 100 * time.Millisecond, Hoechstens: 1500 * time.Millisecond, MaxSchritte: 200, Grenzen: g,
		StartStufen: 1, MaxStufen: 50,
		SelbstAbstand: 250 * time.Millisecond, SelbstRuhe: 2 * time.Second, SelbstStart: 10 * time.Second}
}

// Ende sagt, warum der Lauf endete.
type Ende int

const (
	Seitenende          Ende = iota // das Bild ändert sich nach einem Schritt nicht mehr
	Beendet                         // der Nutzer hat beendet (Plakette, Esc) oder ctx endete (Signal, F-1636)
	GrenzeErreicht                  // Höhe, Pixel oder Zahl der Schritte
	KeineUeberlappung               // Schritt ohne gefundene Überlappung; das bisherige Bild bleibt (Nachtrag 1 Punkt 6)
	RollenGescheitert               // das Rollen scheiterte oder die Sitzung ist zu (Nachtrag 1 Punkt 10)
	AufnahmeGescheitert             // eine Aufnahme scheiterte; das bisherige Bild bleibt
	Stillstand                      // der Nutzer rollt selbst und hat aufgehört (LaufeSelbst, Ruhe ohne neue Zeilen)
)

// Ergebnis eines Laufs. Bild ist immer gesetzt (mindestens das erste Bild); Fehler nennt bei RollenGescheitert und
// AufnahmeGescheitert die Ursache.
type Ergebnis struct {
	Bild     *image.RGBA
	Ende     Ende
	Schritte int // angehängte Schritte
	Fehler   error
}

// Laufe setzt ab dem ersten Bild zusammen, bis ein Ende eintritt. Kein Ende ist ein Fehler ohne Bild: Das Ergebnis
// trägt immer das bis dahin Zusammengesetzte.
func Laufe(ctx context.Context, erstes image.Image, auf Aufnehmer, r Roller, a Anzeige, t Takt) Ergebnis {
	uhr := t.Uhr
	if uhr == nil {
		uhr = wanduhr{}
	}
	z := stitch.Neu(erstes, t.Grenzen)
	z.Ausblenden(t.ZeigerVon, t.ZeigerBis)
	hoehe := erstes.Bounds().Dy()
	stufen := max(1, t.StartStufen)
	maxStufen := max(stufen, t.MaxStufen)
	proStufe := 0.0 // gemessene Pixel je Raste, 0 = noch unbekannt
	vorher := rgba(erstes)
	a.Hoehe(z.Hoehe())
	fertig := func(e Ende, schritte int, err error) Ergebnis {
		return Ergebnis{Bild: z.Bild(), Ende: e, Schritte: schritte, Fehler: err}
	}
	schritte := 0
	for n := 0; n < t.MaxSchritte; n++ {
		if a.Beendet() || ctx.Err() != nil {
			return fertig(Beendet, schritte, nil)
		}
		if err := r.Rolle(ctx, stufen); err != nil {
			if ctx.Err() != nil {
				return fertig(Beendet, schritte, nil)
			}
			return fertig(RollenGescheitert, schritte, err)
		}
		bild, abbruch, err := ruhigesBild(ctx, auf, a, t, uhr, vorher)
		switch {
		case abbruch:
			return fertig(Beendet, schritte, nil)
		case err != nil:
			return fertig(AufnahmeGescheitert, schritte, err)
		}
		erwartet := 0
		if proStufe > 0 {
			erwartet = int(proStufe*float64(stufen) + 0.5)
		}
		sch, err := z.Haenge(bild, erwartet)
		switch {
		case errors.Is(err, stitch.ErrZuGross):
			return fertig(GrenzeErreicht, schritte, nil)
		case errors.Is(err, stitch.ErrKeineUeberlappung):
			return fertig(KeineUeberlappung, schritte, nil)
		case err != nil:
			return fertig(AufnahmeGescheitert, schritte, err)
		case sch.Ende:
			return fertig(Seitenende, schritte, nil)
		}
		schritte++
		vorher = bild
		a.Hoehe(z.Hoehe())
		proStufe = float64(sch.Versatz) / float64(stufen)
		stufen = naechsteStufen(stufen, sch.Versatz, proStufe, hoehe, maxStufen)
	}
	return fertig(GrenzeErreicht, schritte, nil)
}

// naechsteStufen regelt auf einen Versatz von 30 bis 70 % der Höhe: liegt er darin, bleibt die Zahl; sonst so viele
// Rasten, dass die Hälfte der Höhe erreicht wird (mindestens eine, höchstens maxStufen), aber höchstens doppelt so
// viele wie bisher — ein kleiner Versatz kann eine Nachladepause sein, kein Maß der Raste (Kritik K-B7).
func naechsteStufen(stufen, versatz int, proStufe float64, hoehe, maxStufen int) int {
	if versatz*100 >= 30*hoehe && versatz*100 <= 70*hoehe {
		return stufen
	}
	neu := int(float64(hoehe)/2/proStufe + 0.5)
	return min(max(neu, 1), maxStufen, 2*stufen)
}

// ruhigesBild nimmt auf, bis zwei Aufnahmen hintereinander gleich sind (sanftes Rollen, Nachladen), höchstens
// t.Hoechstens lang; dann gilt die letzte. Gleich dem Bild vor dem Rollen zählt nicht als ruhig, solange die Frist
// läuft (der Inhalt hat sich vielleicht noch nicht bewegt); nach der Frist entscheidet der Zusammensetzer (Seitenende).
func ruhigesBild(ctx context.Context, auf Aufnehmer, a Anzeige, t Takt, uhr Uhr, vorher *image.RGBA) (*image.RGBA, bool, error) {
	frist := uhr.Jetzt().Add(t.Hoechstens)
	var letztes *image.RGBA
	for {
		if a.Beendet() || ctx.Err() != nil {
			return nil, true, nil
		}
		b, err := auf(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil, true, nil
			}
			return nil, false, err
		}
		jetzt := rgba(b)
		if letztes != nil && gleich(jetzt, letztes) && !gleich(jetzt, vorher) {
			return jetzt, false, nil
		}
		if !uhr.Jetzt().Before(frist) {
			return jetzt, false, nil
		}
		letztes = jetzt
		uhr.Schlafe(t.Abstand)
	}
}

func rgba(b image.Image) *image.RGBA {
	r := b.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, r.Dx(), r.Dy()))
	draw.Draw(out, out.Rect, b, r.Min, draw.Src)
	return out
}

func gleich(a, b *image.RGBA) bool { return a.Rect == b.Rect && bytes.Equal(a.Pix, b.Pix) }

// SPDX-License-Identifier: GPL-3.0-or-later

// Package annotate liest eine Liste von Beschriftungen und Schwärzungen (JSON, ADR-0030 Nachtrag 10) und legt sie auf
// ein Dokument, ohne Fenster: für `schnapp --annotate=SPEC DATEI` und das MCP-Werkzeug `annotate`. Die Werte, die eine
// Liste offen lässt, und die Abbildung eines Schwärzungsrahmens aufs Original kommen aus canvas, damit Kommandozeile
// und Editor gleich rechnen. Fehlertexte sind englisch (sie gehen auch an Agenten, ADR-0030 Nachtrag 5 Punkt 6) und
// nennen den Index des Eintrags.
package annotate

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image/color"
	"io"
	"math"
	"slices"
	"strings"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/icons"
)

// Grenzen der Liste: MaxBytes für die JSON-Datei, MaxEintraege für die Zahl der Einträge (mehr Objekte nimmt ein
// Dokument ohnehin nicht, document.MaxObjekte).
const (
	MaxBytes     = 1 << 20
	MaxEintraege = document.MaxObjekte
)

// Fehler ist ein Fehler in der Liste; Index ist der Eintrag (ab 0), -1 die Liste als Ganzes.
type Fehler struct {
	Index int
	Grund string
}

func (f *Fehler) Error() string {
	if f.Index < 0 {
		return "annotation spec: " + f.Grund
	}
	return fmt.Sprintf("annotation %d: %s", f.Index, f.Grund)
}

// LeseFehler: Die Liste ließ sich nicht lesen (Ordner, E/A-Fehler auf stdin) — kein Fehler in der Liste, sondern einer
// der Umgebung (Exit 1 statt 2, Kritik #202 B-7). Err ist die Ursache.
type LeseFehler struct{ Err error }

func (l *LeseFehler) Error() string { return "annotation spec: cannot read: " + l.Err.Error() }
func (l *LeseFehler) Unwrap() error { return l.Err }

// Eintrag ist ein gelesener Eintrag der Liste. Zeiger sind „nicht angegeben“ (dann gilt die Voreinstellung).
type Eintrag struct {
	Type          string   `json:"type"`
	From          *Punkt   `json:"from,omitempty"`
	To            *Punkt   `json:"to,omitempty"`
	At            *Punkt   `json:"at,omitempty"`
	Tip           *Punkt   `json:"tip,omitempty"`
	Text          *string  `json:"text,omitempty"`
	Color         *string  `json:"color,omitempty"`
	Fill          *string  `json:"fill,omitempty"`
	Width         *float64 `json:"width,omitempty"`
	Size          *float64 `json:"size,omitempty"`
	Radius        *float64 `json:"radius,omitempty"`
	Font          *string  `json:"font,omitempty"`
	Bold          *bool    `json:"bold,omitempty"`
	Italic        *bool    `json:"italic,omitempty"`
	Underline     *bool    `json:"underline,omitempty"`
	Strikethrough *bool    `json:"strikethrough,omitempty"`
	Align         *string  `json:"align,omitempty"`
	StartHead     *string  `json:"start_head,omitempty"` // arrow: head at "from" (default none; ADR-0021 Nachtrag 20)
	EndHead       *string  `json:"end_head,omitempty"`   // arrow: head at "to" (default triangle)
	LineStyle     *string  `json:"line_style,omitempty"` // arrow, rect, ellipse: solid, dashed, dotted (ADR-0021 Nachtrag 25)
	Points        []Punkt  `json:"points,omitempty"`     // freehand, highlight: Linienzug (ADR-0049 Punkt 7)
	Stamp         *string  `json:"stamp,omitempty"`      // stamp: Name des Zeichens (ADR-0052 Punkt 8)
	Shape         *string  `json:"shape,omitempty"`      // spotlight: rectangle, rounded, ellipse (ADR-0053 Punkt 9)
	// Shadow: true, false oder {"angle", "distance", "softness", "color"} (ADR-0021 Nachtrag 26 Punkt 9).
	Shadow json.RawMessage `json:"shadow,omitempty"`
	// Border ist die Farbe des Rands, BorderWidth seine Breite in Pixeln der Ansicht (ohne: automatisch); arrow,
	// freehand, text, step (ADR-0021 Nachtrag 31 Punkt 8).
	Border      *string  `json:"border,omitempty"`
	BorderWidth *float64 `json:"border_width,omitempty"`
	// Rotation in Grad im Uhrzeigersinn um die Mitte (ADR-0062 Punkt 6): rect, ellipse, text, step, stamp.
	Rotation *float64 `json:"rotation,omitempty"`
}

// schattenAngabe ist die ausführliche Form von "shadow".
type schattenAngabe struct {
	Angle    *float64 `json:"angle"`
	Distance *float64 `json:"distance"`
	Softness *float64 `json:"softness"`
	Color    *string  `json:"color"`
}

// Punkt ist ein Punkt [x, y] im sichtbaren Bild; genau zwei Zahlen (encoding/json füllte ein kürzeres Array still mit
// Nullen auf).
type Punkt [2]float64

func (p *Punkt) UnmarshalJSON(b []byte) error {
	var l []float64
	if err := json.Unmarshal(b, &l); err != nil {
		return err
	}
	if len(l) != 2 {
		return fmt.Errorf("a point needs exactly two numbers [x, y], got %d", len(l))
	}
	*p = Punkt{l[0], l[1]}
	return nil
}

// erlaubt sind die Schlüssel je Typ; Pflicht die, ohne die ein Eintrag nicht geht.
var (
	erlaubt = map[string][]string{
		"arrow":     {"from", "to", "color", "width", "start_head", "end_head", "line_style", "shadow", "border", "border_width"},
		"rect":      {"from", "to", "color", "fill", "width", "line_style", "shadow", "rotation"},
		"ellipse":   {"from", "to", "color", "fill", "width", "line_style", "shadow", "rotation"},   // ADR-0047 Punkt 7
		"highlight": {"from", "to", "points", "color", "width", "line_style", "shadow"},             // ADR-0048 Punkt 8, ADR-0049 Punkt 7
		"freehand":  {"points", "color", "width", "line_style", "shadow", "border", "border_width"}, // ADR-0049 Punkt 7
		"polygon":   {"points", "color", "fill", "width", "line_style", "shadow"},                   // ADR-0065 Punkt 7
		"text":      {"at", "text", "size", "color", "fill", "font", "bold", "italic", "underline", "strikethrough", "align", "tip", "width", "shadow", "border", "border_width", "rotation"},
		"step":      {"at", "color", "radius", "shadow", "border", "border_width", "rotation"},
		"stamp":     {"at", "stamp", "size", "color", "fill", "shadow", "rotation"},  // ADR-0052 Punkt 8
		"spotlight": {"from", "to", "shape", "fill", "color", "width", "line_style"}, // ADR-0053 Punkt 9, ohne Schatten (Nachtrag 1)
		// Schwärzen in Form (ADR-0030 Nachtrag 17): "from"/"to" mit "shape" (rect, ellipse) oder "points" (Vieleck).
		"redact":   {"from", "to", "shape", "points"},
		"pixelate": {"from", "to", "shape", "points"},
		"blur":     {"from", "to", "shape", "points"}, // ADR-0058 Punkt 8
	}
	pflicht = map[string][]string{
		"arrow": {"from", "to"}, "rect": {"from", "to"}, "ellipse": {"from", "to"}, "freehand": {"points"},
		"polygon":   {"points"},
		"spotlight": {"from", "to"},
		"text":      {"at", "text"}, "step": {"at"}, "stamp": {"at", "stamp"},
		// redact, pixelate, blur: "from" und "to" oder "points", geprüft in Lies
	}
)

// Grenzen der Form einer Schwärzung mit "points" (ADR-0030 Nachtrag 17): so viele Punkte wie ein Lasso des Editors
// (ADR-0063 Nachtrag 4 Punkt 1).
const (
	MinFormPunkte = 3
	MaxFormPunkte = document.MaxFreihandPunkte
	// MaxFormAufwand begrenzt die Arbeit aller Formen einer Liste: die Zeilenfahrten (document.VieleckAufwand:
	// Kreuzungen über alle Zeilen, F-1439, wächst mit Punkten mal überspannten Zeilen) und bei blur und pixelate die
	// Mindestgröße an der Form (canvas.FormStaerkeAufwand: Bildanteil der Hüllfläche, ein Achtel je Pixel, F-1459,
	// F-1465).
	MaxFormAufwand = 1 << 28
)

// formZuTeuer ist der Fehlertext an den Agenten, wenn die Formen einer Liste MaxFormAufwand überschreiten; er nennt
// beide Teile des Aufwands (F-1465).
const formZuTeuer = "the shapes of this list are too costly together (many points spanning many rows, or with " +
	"blur and pixelate large bounding areas); use fewer points, smaller shapes or several lists"

// schwaerzFormen sind die Werte von "shape" bei redact, pixelate, blur; "rectangle" wie beim Spotlight.
var schwaerzFormen = map[string]canvas.BereichForm{
	"rect": canvas.BereichRechteck, "rectangle": canvas.BereichRechteck, "ellipse": canvas.BereichEllipse,
}

// Typen liefert die bekannten Typen sortiert (für das Schema des MCP-Werkzeugs, Kritik #329 K-2).
func Typen() []string {
	var t []string
	for k := range erlaubt {
		t = append(t, k)
	}
	slices.Sort(t)
	return t
}

// Schluessel liefert alle Schlüssel, die ein Eintrag tragen kann, sortiert („type“ und die erlaubten aller Typen; für
// das Schema des MCP-Werkzeugs, ADR-0062 Punkt 6).
func Schluessel() []string {
	k := []string{"type"}
	for _, l := range erlaubt {
		for _, n := range l {
			if !slices.Contains(k, n) {
				k = append(k, n)
			}
		}
	}
	slices.Sort(k)
	return k
}

// Lies liest die Liste aus r: ein Objekt mit genau dem Schlüssel "annotations" (ein nicht leeres Array). Unbekannte
// Schlüssel und Typen, fehlende Pflichtwerte, Schlüssel, die zum Typ nicht passen, und doppelte Schlüssel sind Fehler —
// ein Tippfehler soll nicht still wirken. Schlüssel gelten nur in genau dieser Schreibung (encoding/json nähme sonst
// "ANNOTATIONS" an und ließe bei doppelten den letzten still gewinnen, Kritik #202 B-6). Eine leere Liste ist ein
// Fehler: Sie speicherte sonst ohne Änderung eine neue Aufnahme (B-5). Lässt sich r nicht lesen, kommt *LeseFehler.
func Lies(r io.Reader) ([]Eintrag, error) {
	b, err := io.ReadAll(io.LimitReader(r, MaxBytes+1))
	if err != nil {
		return nil, &LeseFehler{err}
	}
	if len(b) > MaxBytes {
		return nil, &Fehler{-1, fmt.Sprintf("larger than %d bytes", MaxBytes)}
	}
	var huelle map[string]json.RawMessage
	if err := streng(b, &huelle); err != nil {
		return nil, &Fehler{-1, err.Error()}
	}
	if err := doppelte(b, false); err != nil { // die Einträge prüft die Schleife, mit ihrem Index
		return nil, &Fehler{-1, err.Error()}
	}
	for k := range huelle {
		if k != "annotations" {
			return nil, &Fehler{-1, fmt.Sprintf(`invalid JSON: unknown key %q (only "annotations")`, k)}
		}
	}
	var liste []json.RawMessage
	if roh, da := huelle["annotations"]; da {
		if err := json.Unmarshal(roh, &liste); err != nil {
			return nil, &Fehler{-1, `"annotations" must be an array`}
		}
	}
	if liste == nil {
		return nil, &Fehler{-1, `missing "annotations" array`}
	}
	if len(liste) == 0 {
		return nil, &Fehler{-1, `"annotations" is empty: nothing to do`}
	}
	if len(liste) > MaxEintraege {
		return nil, &Fehler{-1, fmt.Sprintf("more than %d annotations", MaxEintraege)}
	}
	es := make([]Eintrag, 0, len(liste))
	for i, roh := range liste {
		var e Eintrag
		if err := streng(roh, &e); err != nil {
			return nil, &Fehler{i, err.Error()}
		}
		if err := KeineDoppelten(roh); err != nil {
			return nil, &Fehler{i, err.Error()}
		}
		var schluessel map[string]json.RawMessage
		_ = json.Unmarshal(roh, &schluessel) // gelang eben als Eintrag, ist also ein Objekt
		if _, da := schluessel["type"]; !da {
			return nil, &Fehler{i, `missing key "type"`}
		}
		ok, bekannt := erlaubt[e.Type]
		if !bekannt {
			return nil, &Fehler{i, fmt.Sprintf("unknown type %q (arrow, highlight, freehand, rect, ellipse, text, step, stamp, spotlight, redact, pixelate, blur)", e.Type)}
		}
		for k, v := range schluessel {
			if k == "type" {
				continue
			}
			if !enthaelt(ok, k) {
				return nil, &Fehler{i, fmt.Sprintf("key %q does not apply to type %q", k, e.Type)}
			}
			if string(bytes.TrimSpace(v)) == "null" {
				return nil, &Fehler{i, fmt.Sprintf("key %q must not be null", k)}
			}
		}
		for _, k := range pflicht[e.Type] {
			if _, da := schluessel[k]; !da {
				return nil, &Fehler{i, fmt.Sprintf("type %q needs key %q", e.Type, k)}
			}
		}
		if e.Type == "highlight" { // gerade (from, to) oder frei (points), nicht beides (ADR-0049 Punkt 7)
			_, von := schluessel["from"]
			_, bis := schluessel["to"]
			_, pts := schluessel["points"]
			if pts == (von || bis) || (!pts && !(von && bis)) {
				return nil, &Fehler{i, `type "highlight" needs either "from" and "to" or "points"`}
			}
		}
		if schwaerzTyp(e.Type) { // Rahmen (from, to, dazu shape) oder Vieleck (points), nicht beides (ADR-0030 Nachtrag 17)
			_, von := schluessel["from"]
			_, bis := schluessel["to"]
			_, pts := schluessel["points"]
			_, form := schluessel["shape"]
			switch {
			case pts && (von || bis || form):
				return nil, &Fehler{i, fmt.Sprintf(`type %q takes "points" alone, without "from", "to" or "shape"`, e.Type)}
			case !pts && !(von && bis):
				return nil, &Fehler{i, fmt.Sprintf(`type %q needs either "from" and "to" or "points"`, e.Type)}
			}
		}
		es = append(es, e)
	}
	return es, nil
}

// streng dekodiert genau einen JSON-Wert ohne unbekannte Felder.
func streng(b []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("invalid JSON: %v", err)
	}
	if dec.More() {
		return errors.New("invalid JSON: more than one value")
	}
	if _, err := dec.Token(); err != io.EOF {
		return errors.New("invalid JSON: trailing data")
	}
	return nil
}

// KeineDoppelten meldet einen Fehler, wenn ein Objekt im JSON-Wert b (auf jeder Ebene) einen Schlüssel zweimal trägt.
// encoding/json ließe sonst still den letzten gewinnen (Kritik #202 B-6). b muss gültiges JSON sein (vorher dekodiert):
// Die Tiefe ist dann durch die Grenze von encoding/json beschränkt.
func KeineDoppelten(b []byte) error { return doppelte(b, true) }

// doppelte ist KeineDoppelten; tief = false prüft nur das äußerste Objekt.
func doppelte(b []byte, tief bool) error {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	return doppelteWert(dec, tief, true)
}

func doppelteWert(dec *json.Decoder, tief, pruefen bool) error {
	t, err := dec.Token()
	if err != nil {
		return fmt.Errorf("invalid JSON: %v", err)
	}
	d, ok := t.(json.Delim)
	if !ok {
		return nil
	}
	gesehen := map[string]bool{}
	for dec.More() {
		if d == '{' {
			k, err := dec.Token()
			if err != nil {
				return fmt.Errorf("invalid JSON: %v", err)
			}
			s, _ := k.(string)
			if pruefen && gesehen[s] {
				return fmt.Errorf("invalid JSON: duplicate key %q", s)
			}
			gesehen[s] = true
		}
		if err := doppelteWert(dec, tief, tief); err != nil {
			return err
		}
	}
	if _, err := dec.Token(); err != nil { // schließende Klammer
		return fmt.Errorf("invalid JSON: %v", err)
	}
	return nil
}

func enthaelt(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}

// Ergebnis zählt, was Wende angelegt hat.
type Ergebnis struct {
	Beschriftungen int // Pfeile, Kästen, Texte, Nummern
	Schwaerzungen  int // Schwärzen und Verpixeln
}

// imBild meldet, ob p im sichtbaren Bild von d liegt (Rand eingeschlossen).
func imBild(d *document.Dokument, p *Punkt) bool {
	g := d.Groesse()
	return endlich(p[0]) && endlich(p[1]) && p[0] >= 0 && p[1] >= 0 && p[0] <= float64(g.X) && p[1] <= float64(g.Y)
}

// schwaerzTyp meldet, ob t ein Typ ist, der Pixel überschreibt (Schwärzen, Verpixeln, Weichzeichnen).
func schwaerzTyp(t string) bool { return t == "redact" || t == "pixelate" || t == "blur" }

// schwaerzArt liefert die Art der Schwärzung zum Typ t (ADR-0058 Punkt 8).
func schwaerzArt(t string) canvas.SchwaerzArt {
	switch t {
	case "pixelate":
		return canvas.SchwaerzMosaik
	case "blur":
		return canvas.SchwaerzWeich
	}
	return canvas.SchwaerzSchwarz
}

// pruefeSchwaerzFlaeche summiert vorab die Fläche aller Schwärzungen und Verpixelungen der Liste im Original und lehnt
// die Liste ab, wenn sie mehr Pixelkopien in den Rückgängig-Verlauf legte, als er ohne Verwerfen aufnimmt (4 Bytes je
// Pixel ≤ d.VerlaufPlatz(), derselbe Maßstab wie beim Anwenden einer Rettungskopie, F-412). Das begrenzt zugleich die
// Rechenzeit (Kritik #202 B-3: 10 000 ganzflächige Verpixelungen dauerten eine Viertelstunde). Einträge mit ungültigen
// Punkten oder leerem Bereich überspringt sie: Deren Fehler meldet Wende in der Reihenfolge der Liste.
//
// Die Fläche begrenzt die Rechenzeit einer Form nicht: Ein Zickzack aus 4096 Punkten auf schmaler Hülle kostet je Zeile
// 4096 Kreuzungen (F-1439). Deshalb zählt sie zusätzlich den Aufwand der Zeilenfahrten (document.VieleckAufwand)
// gegen MaxFormAufwand und hört auf, sobald ctx endet. Der Aufwand wird für alle Formen gezählt, bevor die erste
// gefahren wird, auch für Formen ohne Pixelmitte (F-1453): Sonst übersprang die Prüfung sie erst nach ihrer ganzen
// Zeilenfahrt, ohne sie zu zählen, und eine Liste leerer Zickzacks lief ein Vielfaches der Grenze.
func pruefeSchwaerzFlaeche(ctx context.Context, d *document.Dokument, es []Eintrag) error {
	var aufwand int64
	for i, e := range es {
		if !schwaerzTyp(e.Type) {
			continue
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		b, err := schwaerzBereichAus(d, e)
		if err != nil {
			continue
		}
		// Eine Form über document.MaxFormPunkte (Nähte unter ihr) fährt SchwaerzForm nicht, sie scheitert als „too
		// complex“; mitgezählt verdeckten ihre Kanten² diese Meldung (F-1449).
		if f := canvas.FormImOriginal(d, b); f != nil && len(f) <= document.MaxFormPunkte {
			// Zeilenfahrt der Form und die Mindestgröße an der Form (Hüllfläche bei blur/pixelate, F-1459)
			aufwand += document.VieleckAufwand(f) + canvas.FormStaerkeAufwand(d, b, schwaerzArt(e.Type))
			if aufwand > MaxFormAufwand {
				return &Fehler{i, formZuTeuer}
			}
		}
	}
	platz := d.VerlaufPlatz()
	var bedarf int64
	for i, e := range es {
		if !schwaerzTyp(e.Type) {
			continue
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		b, err := schwaerzBereichAus(d, e)
		if err != nil {
			continue
		}
		px, sw, _, g := canvas.SchwaerzForm(d, b, schwaerzArt(e.Type))
		if g != canvas.BereichGeht {
			continue
		}
		q, err := d.PruefeSchwaerzung(px, sw)
		if err != nil {
			continue
		}
		if bedarf += 4 * int64(q.Dx()) * int64(q.Dy()); bedarf > platz { // q liegt im Bild: kein Überlauf
			return &Fehler{i, fmt.Sprintf("the redacted, pixelated and blurred areas of this list together exceed %d megapixels; "+
				"use several lists", platz/4/1_000_000)}
		}
	}
	return nil
}

// schwaerzBereichAus liest den Bereich eines Eintrags redact, pixelate oder blur in Ansichtspunkten, wie ihn das
// Werkzeug Bereich des Editors zieht (ADR-0030 Nachtrag 17): Rahmen aus "from"/"to" mit der Form aus "shape" (Rechteck
// voreingestellt, Ellipse im Rahmen) oder ein Vieleck aus "points" (geschlossen, Windungszahl; Rahmen = Hülle). Alle
// Punkte müssen im sichtbaren Bild liegen; der Fehler ist ein *Fehler ohne Index (Wende setzt ihn).
func schwaerzBereichAus(d *document.Dokument, e Eintrag) (canvas.Bereich, error) {
	if e.Points != nil {
		if len(e.Points) < MinFormPunkte || len(e.Points) > MaxFormPunkte {
			return canvas.Bereich{}, fmt.Errorf(`"points" needs %d to %d points`, MinFormPunkte, MaxFormPunkte)
		}
		pts := make([]document.Punkt, len(e.Points))
		for j, p := range e.Points {
			if !imBild(d, &p) {
				return canvas.Bereich{}, fmt.Errorf("%q %v lies outside the visible image", "points", p)
			}
			pts[j] = document.Pt(p[0], p[1])
		}
		h := document.VieleckHuelle(pts)
		if h.Breite() <= 0 || h.Hoehe() <= 0 {
			return canvas.Bereich{}, errors.New("the area is empty")
		}
		return canvas.Bereich{Form: canvas.BereichLasso, Rahmen: h, Punkte: pts}, nil
	}
	for _, q := range []struct {
		name string
		p    *Punkt
	}{{"from", e.From}, {"to", e.To}} {
		if !imBild(d, q.p) {
			return canvas.Bereich{}, fmt.Errorf("%q %v lies outside the visible image", q.name, *q.p)
		}
	}
	form := canvas.BereichRechteck
	if e.Shape != nil {
		f, ok := schwaerzFormen[*e.Shape]
		if !ok {
			return canvas.Bereich{}, errors.New(`"shape" must be "rect" or "ellipse"`)
		}
		form = f
	}
	r := document.R(document.Pt(e.From[0], e.From[1]), document.Pt(e.To[0], e.To[1]))
	if r.Breite() <= 0 || r.Hoehe() <= 0 {
		return canvas.Bereich{}, errors.New("the area is empty")
	}
	return canvas.Bereich{Form: form, Rahmen: r}, nil
}

// Wende legt die Einträge der Reihe nach auf d. Koordinaten gelten im sichtbaren Bild (d.Groesse()) und müssen darin
// liegen (Rand eingeschlossen); der Fehlertext nennt die Größe des Bilds nicht (ein Agent soll über eine fremde Datei
// nichts erfahren, Kritik #202 Anmerkung). Vorab prüft Wende das Flächenbudget der Schwärzungen
// (pruefeSchwaerzFlaeche); zwischen zwei Einträgen bricht es ab, sobald ctx endet (dann ctx.Err()). Bei einem Fehler
// ist d teilweise geändert: Der Aufrufer speichert dann nicht (ADR-0030 Nachtrag 10 Punkt 3).
func Wende(ctx context.Context, d *document.Dokument, es []Eintrag) (Ergebnis, error) {
	var erg Ergebnis
	if err := pruefeSchwaerzFlaeche(ctx, d, es); err != nil {
		return erg, err
	}
	st := canvas.StilMitFaktor(d.KantenFaktor())
	for i, e := range es {
		if err := ctx.Err(); err != nil {
			return erg, err
		}
		f := func(format string, a ...any) error { return &Fehler{i, fmt.Sprintf(format, a...)} }
		punkt := func(name string, p *Punkt) (document.Punkt, error) {
			if !imBild(d, p) {
				return document.Punkt{}, f("%q %v lies outside the visible image", name, *p)
			}
			return d.ZuOriginal(document.Pt(p[0], p[1])), nil
		}
		farbe := func(name string, s *string, vor color.NRGBA, keineErlaubt bool) (color.NRGBA, error) {
			if s == nil {
				return vor, nil
			}
			if keineErlaubt && *s == "none" {
				return color.NRGBA{}, nil
			}
			c, ok := leseFarbe(*s)
			if !ok {
				if keineErlaubt {
					return c, f("%q must be #RRGGBB, #RRGGBBAA or \"none\"", name)
				}
				return c, f("%q must be #RRGGBB or #RRGGBBAA", name)
			}
			return c, nil
		}
		groesse := func(name string, v *float64, vor float64) (float64, error) {
			if v == nil {
				return vor, nil
			}
			if !endlich(*v) || *v <= 0 || *v > document.MaxGroesse {
				return 0, f("%q must be greater than 0 and at most %g", name, document.MaxGroesse)
			}
			return *v, nil
		}
		var o document.Objekt
		typ := e.Type
		if typ == "highlight" && e.Points != nil {
			typ = "freehand" // freier Textmarker (ADR-0049 Punkt 7)
		}
		switch typ {
		case "freehand": // ADR-0049 Punkt 7: Punkte übernommen, nicht geglättet
			if len(e.Points) < 2 || len(e.Points) > document.MaxFreihandPunkte {
				return erg, f(`"points" needs 2 to %d points`, document.MaxFreihandPunkte)
			}
			w, vorBreite := canvas.WerkzeugFreihand, st.Breite
			if e.Type == "highlight" {
				w, vorBreite = canvas.WerkzeugTextmarker, canvas.TextmarkerBreite*st.Breite/canvas.StandardStil().Breite
			}
			vorn, _ := canvas.StandardPaar(w)
			pts := make([]document.Punkt, len(e.Points))
			for j := range e.Points {
				p, err := punkt("points", &e.Points[j])
				if err != nil {
					return erg, err
				}
				pts[j] = p
			}
			c, err := farbe("color", e.Color, vorn, false)
			if err != nil {
				return erg, err
			}
			breite, err := groesse("width", e.Width, vorBreite)
			if err != nil {
				return erg, err
			}
			strich := document.Strich{Farbe: c, Breite: breite}
			if e.LineStyle != nil {
				art, ok := document.StrichartAus(*e.LineStyle)
				if !ok {
					return erg, f(`"line_style" must be one of %s`, namenListe(document.StrichartNamen()))
				}
				strich.Art = art
			}
			fh := document.NeuerFreihand(pts, strich)
			if e.Type == "highlight" {
				fh.Mischung = document.MischMultiplizieren
			}
			o = fh
		case "polygon": // ADR-0065 Punkt 7: Ecken übernommen wie gegeben, Stil wie das Rechteck
			if len(e.Points) < 3 || len(e.Points) > document.MaxVieleckEcken {
				return erg, f(`"points" needs 3 to %d points`, document.MaxVieleckEcken)
			}
			vorn, fuel := canvas.StandardPaar(canvas.WerkzeugVieleck)
			pts := make([]document.Punkt, len(e.Points))
			for j := range e.Points {
				p, err := punkt("points", &e.Points[j])
				if err != nil {
					return erg, err
				}
				pts[j] = p
			}
			if !document.VieleckFormGueltig(pts) { // F-1470
				return erg, f(`"points" needs 3 different points that do not all lie on one straight line`)
			}
			c, err := farbe("color", e.Color, vorn, true)
			if err != nil {
				return erg, err
			}
			fuellung, err := farbe("fill", e.Fill, fuel, true)
			if err != nil {
				return erg, err
			}
			if c.A == 0 && fuellung.A == 0 { // unsichtbar (F-1469); der Editor sperrt das letzte Sichtbare ebenso
				return erg, f(`"color" and "fill" must not both be none or transparent`)
			}
			breite, err := groesse("width", e.Width, st.Breite)
			if err != nil {
				return erg, err
			}
			strich := document.Strich{Farbe: c, Breite: breite}
			if e.LineStyle != nil {
				art, ok := document.StrichartAus(*e.LineStyle)
				if !ok {
					return erg, f(`"line_style" must be one of %s`, namenListe(document.StrichartNamen()))
				}
				strich.Art = art
			}
			o = document.NeuesVieleck(pts, strich, fuellung)
		case "arrow", "rect", "ellipse", "highlight", "spotlight":
			w := canvas.WerkzeugPfeil
			vorBreite := st.Breite
			switch e.Type {
			case "rect":
				w = canvas.WerkzeugKasten
			case "ellipse":
				w = canvas.WerkzeugEllipse
			case "spotlight": // ADR-0053 Punkt 9: Rand nach Wunsch, Voreinstellung ohne
				w = canvas.WerkzeugSpotlight
			case "highlight": // ADR-0048 Punkte 5 und 8
				w = canvas.WerkzeugTextmarker
				vorBreite = canvas.TextmarkerBreite * st.Breite / canvas.StandardStil().Breite
			}
			vorn, fuel := canvas.StandardPaar(w)
			a, err := punkt("from", e.From)
			if err != nil {
				return erg, err
			}
			b, err := punkt("to", e.To)
			if err != nil {
				return erg, err
			}
			if *e.From == *e.To {
				return erg, f(`"from" and "to" must differ`)
			}
			if e.Type == "spotlight" && ((*e.From)[0] == (*e.To)[0] || (*e.From)[1] == (*e.To)[1]) {
				return erg, f(`a spotlight needs an area: "from" and "to" must differ in x and in y`) // F-1109
			}
			if e.Type == "spotlight" && (e.Width != nil || e.LineStyle != nil) && e.Color == nil {
				return erg, f(`"width" and "line_style" draw an outline only with "color"`) // F-1108, F-1115
			}
			c, err := farbe("color", e.Color, vorn, e.Type == "spotlight") // Rand des Spotlights darf „none“ sein (F-1108)
			if err != nil {
				return erg, err
			}
			breite, err := groesse("width", e.Width, vorBreite)
			if err != nil {
				return erg, err
			}
			strich := document.Strich{Farbe: c, Breite: breite}
			if e.LineStyle != nil {
				art, ok := document.StrichartAus(*e.LineStyle)
				if !ok {
					return erg, f(`"line_style" must be one of %s`, namenListe(document.StrichartNamen()))
				}
				strich.Art = art
			}
			if e.Type == "highlight" {
				o = canvas.NeuerTextmarker(a, b, strich, 0)
				break
			}
			if e.Type == "arrow" {
				pf := document.GeraderPfeil(a, b, strich)
				anfang, ende := document.KopfKeine, document.KopfDreieck
				for _, k := range []struct {
					name string
					wert *string
					ziel *document.Kopfart
				}{{"start_head", e.StartHead, &anfang}, {"end_head", e.EndHead, &ende}} {
					if k.wert == nil {
						continue
					}
					art, ok := document.KopfartAus(*k.wert)
					if !ok {
						return erg, f(`"%s" must be one of %s`, k.name, kopfListe())
					}
					*k.ziel = art
				}
				pf = pf.MitKoepfen(anfang, ende)
				o = pf
				break
			}
			fuellung, err := farbe("fill", e.Fill, fuel, true)
			if err != nil {
				return erg, err
			}
			k := document.Kasten{Bereich: document.R(a, b), Strich: strich, Fuellung: fuellung, Eckradius: st.Eckradius}
			if e.Type == "ellipse" {
				k.Form = document.FormEllipse
			}
			if e.Type == "spotlight" { // Füllung außen, Form wie die Lupe (ADR-0053 Punkte 1 und 7)
				form := document.LupeRechteck
				if e.Shape != nil {
					var ok bool
					if form, ok = document.LupenformAus(*e.Shape); !ok {
						return erg, f(`"shape" must be one of %s`, namenListe(lupenformNamen()))
					}
				}
				k.Aussen, k.Eckradius = true, 0
				k = document.MitSpotlightForm(k, form)
			}
			o = k
		case "text":
			vorn, fuel := canvas.StandardPaar(canvas.WerkzeugText)
			p, err := punkt("at", e.At)
			if err != nil {
				return erg, err
			}
			if strings.TrimSpace(*e.Text) == "" {
				return erg, f(`"text" must not be empty`)
			}
			c, err := farbe("color", e.Color, vorn, false)
			if err != nil {
				return erg, err
			}
			fuellung, err := farbe("fill", e.Fill, fuel, true)
			if err != nil {
				return erg, err
			}
			grad, err := groesse("size", e.Size, st.Schriftgrad)
			if err != nil {
				return erg, err
			}
			// "width": Textfeld mit fester Breite, ohne: freier Text (ADR-0021 Nachtrag 30 Punkt 8).
			feld, err := groesse("width", e.Width, 0)
			if err != nil {
				return erg, err
			}
			if feld > 0 { // in Pixeln der Ansicht wie "at": die rechte Kante über die Ansicht ins Original (F-1299)
				feld = max(d.ZuOriginal(document.Pt(e.At[0]+feld, e.At[1])).X-p.X, feld)
			}
			t := document.Text{Ort: p, Inhalt: *e.Text, Schriftgrad: grad, Farbe: c, Hintergrund: fuellung, BreiteGrenze: feld}
			if e.Font != nil {
				t.Schrift = *e.Font
			}
			t.Fett, t.Kursiv = wahr(e.Bold), wahr(e.Italic)
			t.Unterstrichen, t.Durchgestrichen = wahr(e.Underline), wahr(e.Strikethrough)
			if e.Align != nil {
				switch *e.Align {
				case "left":
				case "center":
					t.Ausrichtung = document.AusrichtungMitte
				case "right":
					t.Ausrichtung = document.AusrichtungRechts
				default:
					return erg, f(`"align" must be "left", "center" or "right"`)
				}
			}
			if e.Tip != nil { // Sprechblase (ADR-0021 Nachtrag 13 Punkt 8): gleiche Prüfung wie "at"
				sp, err := punkt("tip", e.Tip)
				if err != nil {
					return erg, err
				}
				t.Spitze = &sp
			}
			o = t
		case "step":
			vorn, _ := canvas.StandardPaar(canvas.WerkzeugNummer)
			p, err := punkt("at", e.At)
			if err != nil {
				return erg, err
			}
			c, err := farbe("color", e.Color, vorn, false)
			if err != nil {
				return erg, err
			}
			r, err := groesse("radius", e.Radius, st.Radius)
			if err != nil {
				return erg, err
			}
			n := d.NaechsteNummer()
			if n > document.MaxNummer {
				return erg, f("no step number left (at most %d)", document.MaxNummer)
			}
			o = document.Nummer{Mitte: p, Wert: n, Radius: r, Farbe: c}
		case "stamp": // ADR-0052 Punkt 8: at ist die Mitte, size die Kantenlänge
			z, bekannt := icons.StempelNach(*e.Stamp)
			if !bekannt {
				var namen []string
				for _, s := range icons.Stempel {
					namen = append(namen, s.Name)
				}
				return erg, f(`"stamp" must be one of %s`, namenListe(namen))
			}
			p, err := punkt("at", e.At)
			if err != nil {
				return erg, err
			}
			vorn, grund := canvas.StempelFarben(z.Name)
			c, err := farbe("color", e.Color, vorn, false)
			if err != nil {
				return erg, err
			}
			g, err := farbe("fill", e.Fill, grund, true)
			if err != nil {
				return erg, err
			}
			k, err := groesse("size", e.Size, st.Stempelgroesse)
			if err != nil {
				return erg, err
			}
			if k < document.MinStempel {
				return erg, f(`"size" must be at least %d`, document.MinStempel)
			}
			h := document.Pt(k/2, k/2)
			o = document.Stempel{Name: z.Name, Bereich: document.R(p.Minus(h), p.Plus(h)), Farbe: c, Grund: g}
		case "redact", "pixelate", "blur":
			b, err := schwaerzBereichAus(d, e)
			if err != nil {
				return erg, f("%s", err.Error())
			}
			// Dieselbe Rechnung wie das Werkzeug Bereich des Editors (ADR-0030 Nachtrag 17, ADR-0063 Nachtrag 4).
			px, sw, _, g := canvas.SchwaerzForm(d, b, schwaerzArt(e.Type))
			switch g {
			case canvas.BereichGeht:
			case canvas.BereichZuKomplex: // sehr viele Nähte unter der Form
				return erg, f("the area is too complex here (too many seams under it); use fewer points")
			case canvas.BereichFormLeer: // entartet oder kleiner als ein Pixel (F-1441)
				return erg, f("the shape contains no pixel centre of the image (points are rounded to 1/100 pixel)")
			default: // ganz im Rand (ADR-0059): dort ist nichts zu verbergen
				return erg, f("the area lies only in the margin, outside the image")
			}
			if err := d.Schwaerzen(px, sw); err != nil {
				return erg, f("cannot %s this area", e.Type)
			}
			erg.Schwaerzungen++
			continue
		}
		if e.Shadow != nil {
			sch, err := leseSchatten(e.Shadow, float64(d.KantenFaktor()))
			if err != nil {
				return erg, f("%s", err.Error())
			}
			eb := o.Ebenenwerte() // nur den Schatten setzen: die Mischung des Textmarkers bleibt (Kritik #329 K-1, F-1029)
			eb.Schatten = sch
			o = document.MitEbene(o, eb)
		}
		if e.Border != nil || e.BorderWidth != nil { // Rand (ADR-0021 Nachtrag 31 Punkt 8)
			if e.Border == nil {
				return erg, f(`"border_width" needs "border"`)
			}
			c, err := farbe("border", e.Border, color.NRGBA{}, false)
			if err != nil {
				return erg, err
			}
			r := document.Rand{Farbe: c}
			if e.BorderWidth != nil {
				grenze := float64(document.MaxRand * d.KantenFaktor())
				if !endlich(*e.BorderWidth) || *e.BorderWidth < document.MinRand || *e.BorderWidth > grenze {
					return erg, f(`"border_width" must be at least %g and at most %g`, document.MinRand, grenze)
				}
				r.Breite = *e.BorderWidth
			}
			neu, ok := document.MitRand(o, r)
			if !ok { // highlight: der Textmarker multipliziert, er trägt keinen Rand (Punkt 1)
				return erg, f(`%q takes no "border"`, e.Type)
			}
			o = neu
		}
		if e.Rotation != nil { // ADR-0062 Punkt 6: Grad im Uhrzeigersinn, normiert auf (−180, 180], 1/100 Grad
			if !endlich(*e.Rotation) {
				return erg, f(`"rotation" must be a finite number of degrees`)
			}
			neu, ok := document.MitDrehung(o, *e.Rotation)
			if !ok {
				return erg, f(`%q takes no "rotation"`, e.Type)
			}
			o = neu
		}
		if _, err := d.Hinzufuegen(o); err != nil {
			return erg, f("rejected by the document (values or limits out of range)")
		}
		erg.Beschriftungen++
	}
	return erg, nil
}

func endlich(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func wahr(b *bool) bool { return b != nil && *b }

// leseFarbe liest #RRGGBB (deckend) oder #RRGGBBAA.
func leseFarbe(s string) (color.NRGBA, bool) {
	if !strings.HasPrefix(s, "#") || (len(s) != 7 && len(s) != 9) {
		return color.NRGBA{}, false
	}
	return canvas.LeseHex(s, color.NRGBA{A: 255})
}

// kopfListe nennt die Namen der Spitzenarten für Fehlertexte: "triangle", "narrow", … or "none".
// leseSchatten liest "shadow": true (Voreinstellung zum Faktor f), false (keiner) oder die ausführliche Form; fehlende
// Angaben gelten wie die Voreinstellung.
func leseSchatten(roh json.RawMessage, f float64) (document.Schatten, error) {
	var an bool
	if json.Unmarshal(roh, &an) == nil {
		if !an {
			return document.Schatten{}, nil
		}
		return document.StandardSchatten(f), nil
	}
	var a schattenAngabe
	if err := streng(roh, &a); err != nil {
		return document.Schatten{}, errors.New(`"shadow" must be true, false or an object with "angle", "distance", "softness", "color"`)
	}
	sch := document.StandardSchatten(f)
	if a.Angle != nil {
		if !endlich(*a.Angle) {
			return sch, errors.New(`"shadow" "angle" must be a number`)
		}
		sch.Winkel = document.NormWinkel(*a.Angle)
	}
	if a.Distance != nil {
		if !endlich(*a.Distance) || *a.Distance < 0 || *a.Distance > document.MaxSchattenLaenge {
			return sch, fmt.Errorf(`"shadow" "distance" must be between 0 and %d`, document.MaxSchattenLaenge)
		}
		sch.Laenge = *a.Distance
	}
	if a.Softness != nil {
		if !endlich(*a.Softness) || *a.Softness < 0 || *a.Softness > document.MaxSchattenWeich {
			return sch, fmt.Errorf(`"shadow" "softness" must be between 0 and %d`, document.MaxSchattenWeich)
		}
		sch.Weich = *a.Softness
	}
	if a.Color != nil {
		c, ok := leseFarbe(*a.Color)
		if !ok {
			return sch, errors.New(`"shadow" "color" must be #RRGGBB or #RRGGBBAA`)
		}
		sch.Farbe = c
	}
	return sch, nil
}

func kopfListe() string { return namenListe(document.KopfNamen()) }

// namenListe ist die Liste der Namen n für Fehlertexte: "a", "b" or "c".
func namenListe(n []string) string {
	q := make([]string, len(n))
	for i, x := range n {
		q[i] = `"` + x + `"`
	}
	return strings.Join(q[:len(q)-1], ", ") + " or " + q[len(q)-1]
}

// lupenformNamen sind die Namen der Formen von Lupe und Spotlight in der Reihenfolge der Bedienung (ADR-0053 Punkt 9).
func lupenformNamen() []string {
	n := make([]string, len(document.Lupenformen))
	for i, f := range document.Lupenformen {
		n[i] = f.Name()
	}
	return n
}

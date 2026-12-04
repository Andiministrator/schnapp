// SPDX-License-Identifier: GPL-3.0-or-later

package settings

// Stil je Werkzeug (ADR-0041): `tools.ini` im Konfigurationsordner, neben `settings.ini` und `styles.ini`. Die Datei
// gehört dem Programm: Schnapp schreibt sie beim Schließen eines Editorfensters ganz neu. Der Leser folgt denselben
// Regeln wie bei `styles.ini` (höchstens 64 KiB, ohne Blockieren öffnen, Warnungen statt Abbruch), ist aber
// nachsichtiger: Ein ungültiger oder unbekannter Schlüssel fällt allein weg, der Rest des Abschnitts gilt.
//
// Format: ein Abschnitt je Werkzeug (`[arrow]`, `[box]`, `[text]`, `[step]`, `[magnifier]`; die Sprechblase teilt den
// Abschnitt des Texts), Schlüssel wie in styles.ini, dazu `line_style`, `start_head`, `end_head`, `corner_radius` und
// `shadow_on`. Größen auf Faktor 1.

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"unicode/utf8"

	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/errprefix"
	"github.com/Andiministrator/schnapp/internal/fonts"
	"github.com/Andiministrator/schnapp/internal/i18n"
)

// Fehler des Schreibens von tools.ini.
var (
	ErrWerkzeugeZuGross    = errors.New("the tools file would be larger than 64 KiB")
	ErrWerkzeugeKeineDatei = errors.New("the tools file is not a regular file")
	ErrWerkzeugeVerweis    = errors.New("the tools file is a link to nothing")
	ErrWerkzeugeKeinUTF8   = errors.New("a tool setting contains text that is not valid UTF-8")
)

// WerkzeugStil ist der gemerkte Stil eines Werkzeugs. Die Felder von Stil gelten wie in styles.ini; Gesetzt nennt die
// Schlüssel, die in der Datei standen (beim Lesen), die übrigen behalten die Voreinstellung des Werkzeugs.
type WerkzeugStil struct {
	Stil
	Strichart  document.Strichart
	KopfEnde   document.Kopfart
	KopfAnfang document.Kopfart // KopfKeine = keine Spitze am Anfang
	Eckradius  float64
	Freihand   bool                // Textmarker: freier Strich (ADR-0049 Punkt 5)
	Lupenform  document.Lupenform  // Lupe und Spotlight: Form (ADR-0050 Punkt 9, ADR-0053 Punkt 7)
	Blasenform document.Blasenform // Text und Sprechblase: Form der Blase (ADR-0051 Punkt 6)
	// Stempel: Name des Zeichens und Kantenlänge (ADR-0052 Punkt 7); ob das Zeichen bekannt ist, prüft canvas.
	Stempel        string
	Stempelgroesse float64
	// MehrOptionen: Kästchen „More options“ der rechten Leiste an (ADR-0031 Nachtrag 18).
	MehrOptionen bool
	// Rand: Farbe (Deckkraft 0 = aus, die Farbe bleibt gemerkt) und Breite (0 = automatisch) des Rands neuer Objekte
	// (ADR-0021 Nachtrag 31 Punkt 7), Schlüssel border = #RRGGBBAA [BREITE].
	Rand document.Rand
	// Gesetzt sind die Schlüssel, die beim Lesen gültig in der Datei standen (nil beim Schreiben: alle).
	Gesetzt map[string]bool
}

// werkzeugSchluessel sind die Schlüssel je Werkzeug, in der Reihenfolge, in der sie geschrieben werden.
func werkzeugSchluessel(art string) []string {
	switch art {
	case ArtPfeil:
		return []string{"color", "width", "line_style", "start_head", "end_head", "border", "shadow_on", "shadow", "more_options"}
	case ArtKasten:
		return []string{"color", "fill", "width", "corner_radius", "line_style", "shadow_on", "shadow", "more_options"}
	case ArtText: // shape: Form der Sprechblase (ADR-0051 Punkt 6)
		return []string{"color", "fill", "font", "size", "bold", "italic", "underline", "strike", "align", "shape", "border", "shadow_on", "shadow", "more_options"}
	case ArtNummer:
		return []string{"color", "radius", "border", "shadow_on", "shadow"}
	case ArtLupe: // dazu die Form (ADR-0050 Punkt 9)
		return []string{"color", "width", "line_style", "shape", "shadow_on", "shadow", "more_options"}
	case ArtEllipse: // wie der Kasten ohne Eckradius (ADR-0047 Punkt 4)
		return []string{"color", "fill", "width", "line_style", "shadow_on", "shadow", "more_options"}
	case ArtVieleck: // wie die Ellipse (ADR-0065 Punkt 5)
		return []string{"color", "fill", "width", "line_style", "shadow_on", "shadow", "more_options"}
	case ArtTextmarker: // wie der Pfeil ohne Köpfe (ADR-0048 Punkt 5), dazu frei oder gerade (ADR-0049 Punkt 5)
		return []string{"color", "width", "line_style", "freehand", "shadow_on", "shadow", "more_options"}
	case ArtFreihand, ArtLinie: // ADR-0049 Punkt 4; die Linie wie der Pfeil ohne Spitzen (ADR-0031 Nachtrag 20 Punkt 3)
		return []string{"color", "width", "line_style", "border", "shadow_on", "shadow", "more_options"}
	case ArtStempel: // ADR-0052 Punkt 7
		return []string{"color", "fill", "stamp", "stamp_size", "shadow_on", "shadow"}
	case ArtSpotlight: // wie die Ellipse, dazu die Form wie bei der Lupe (ADR-0053 Punkt 7)
		return []string{"color", "fill", "width", "line_style", "shape", "more_options"} // ohne Schatten (ADR-0053 Nachtrag 1)
	}
	return nil
}

func werkzeugeOrt() (string, error) {
	o, err := konfigOrdner()
	if err != nil {
		return "", err
	}
	return filepath.Join(o, "tools.ini"), nil
}

// LadeWerkzeugStile liest tools.ini im Konfigurationsordner. Fehlt die Datei, gibt es nichts und keine Warnung.
func LadeWerkzeugStile() ([]WerkzeugStil, []string) {
	pfad, err := werkzeugeOrt()
	if err != nil {
		return nil, []string{fmt.Sprintf(i18n.T("Cannot locate the tools file (%v); tools start with their defaults."), maske(err.Error()))}
	}
	return LadeWerkzeugStileDatei(pfad)
}

// LadeWerkzeugStileDatei liest die Datei pfad.
func LadeWerkzeugStileDatei(pfad string) ([]WerkzeugStil, []string) {
	f, err := os.OpenFile(pfad, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, []string{fmt.Sprintf(i18n.T("%s: cannot read the tools file (%v); tools start with their defaults."), maske(pfad), maske(err.Error()))}
	}
	defer f.Close()
	info, err := f.Stat()
	if err == nil && !info.Mode().IsRegular() {
		return nil, []string{fmt.Sprintf(i18n.T("%s: the tools file is not a regular file; tools start with their defaults."), maske(pfad))}
	}
	var daten []byte
	if err == nil {
		daten, err = io.ReadAll(io.LimitReader(f, maxDateigroesse+1))
	}
	if err != nil {
		return nil, []string{fmt.Sprintf(i18n.T("%s: cannot read the tools file (%v); tools start with their defaults."), maske(pfad), maske(err.Error()))}
	}
	if len(daten) > maxDateigroesse {
		return nil, []string{fmt.Sprintf(i18n.T("%s: the tools file is larger than 64 KiB; tools start with their defaults."), maske(pfad))}
	}
	return ParseWerkzeugStile(pfad, string(daten))
}

// ParseWerkzeugStile wertet den Inhalt von tools.ini aus; name erscheint in den Warnungen. Je Werkzeug gilt der erste
// Abschnitt, ein zweiter fällt mit einer Warnung weg.
func ParseWerkzeugStile(name, inhalt string) ([]WerkzeugStil, []string) {
	var (
		stile  []WerkzeugStil
		warn   []string
		zuviel int
		cur    *WerkzeugStil
		da     = map[string]bool{}
		im     bool // schon ein Abschnittskopf gesehen
	)
	melde := func(zeile int, format string, a ...any) {
		if len(warn) >= maxWarnungen {
			zuviel++
			return
		}
		warn = append(warn, fmt.Sprintf("%s:%d: ", maske(name), zeile)+fmt.Sprintf(format, a...))
	}
	inhalt = strings.TrimPrefix(inhalt, "\xef\xbb\xbf")
	for i, zeile := range strings.Split(inhalt, "\n") {
		nr := i + 1
		zeile = strings.TrimSpace(zeile)
		if zeile == "" || zeile[0] == '#' || zeile[0] == ';' {
			continue
		}
		if zeile[0] == '[' {
			im, cur = true, nil
			if !strings.HasSuffix(zeile, "]") {
				melde(nr, "%s", i18n.T("Broken section header; its settings up to the next section are ignored."))
				continue
			}
			art := strings.TrimSpace(zeile[1 : len(zeile)-1])
			switch {
			case werkzeugSchluessel(art) == nil:
				melde(nr, i18n.T("Unknown section [%s]; its keys are ignored."), maske(kuerze(art)))
			case da[art]:
				melde(nr, i18n.T("Section [%s] appears twice; the second one is ignored."), art)
			default:
				da[art] = true
				stile = append(stile, WerkzeugStil{Stil: Stil{Art: art}, KopfAnfang: document.KopfKeine, Gesetzt: map[string]bool{}})
				cur = &stile[len(stile)-1]
			}
			continue
		}
		schluessel, wert, ok := strings.Cut(zeile, "=")
		schluessel, wert = strings.TrimSpace(schluessel), strings.TrimSpace(wert)
		if !ok || schluessel == "" {
			melde(nr, "%s", i18n.T("Line is neither a section, a comment nor \"key = value\"; ignored."))
			continue
		}
		if !im {
			melde(nr, i18n.T("Setting %q is outside of any section; ignored."), kuerze(schluessel))
			continue
		}
		if cur == nil {
			continue // Abschnitt unbekannt oder doppelt: schon gemeldet
		}
		erlaubt := false
		for _, k := range werkzeugSchluessel(cur.Art) {
			erlaubt = erlaubt || k == schluessel
		}
		switch {
		case !erlaubt:
			melde(nr, i18n.T("Unknown key %q in section [%s]; ignored."), kuerze(schluessel), cur.Art)
		case cur.Gesetzt[schluessel]:
			melde(nr, i18n.T("Key %q is set twice in section [%s]; the second one is ignored."), schluessel, cur.Art)
		case !setzeWerkzeugWert(cur, schluessel, wert):
			melde(nr, i18n.T("Invalid value %q for key %q in section [%s]; ignored."), kuerze(wert), schluessel, cur.Art)
		default:
			cur.Gesetzt[schluessel] = true
		}
	}
	// shadow_on ohne shadow: der Schalter gilt mit den Werten der Voreinstellung; das setzt canvas.
	if zuviel > 0 {
		warn = append(warn, fmt.Sprintf(i18n.N("… and %d more warning", "… and %d more warnings", zuviel), zuviel))
	}
	return stile, warn
}

// setzeWerkzeugWert wertet wert für den Schlüssel k aus (false: ungültig, s bleibt unverändert).
func setzeWerkzeugWert(s *WerkzeugStil, k, wert string) bool {
	switch k {
	case "line_style":
		a, ok := document.StrichartAus(wert)
		s.Strichart = pick(ok, a, s.Strichart)
		return ok
	case "start_head", "end_head":
		kopf, ok := document.KopfartAus(wert)
		if !ok {
			return false
		}
		if k == "start_head" {
			s.KopfAnfang = kopf
		} else {
			s.KopfEnde = kopf
		}
		return true
	case "shape":
		if s.Art == ArtText { // Form der Sprechblase (ADR-0051), sonst die der Lupe (ADR-0050)
			f, ok := document.BlasenformAus(wert)
			s.Blasenform = pick(ok, f, s.Blasenform)
			return ok
		}
		f, ok := document.LupenformAus(wert)
		s.Lupenform = pick(ok, f, s.Lupenform)
		return ok
	case "stamp": // Name wie in der Datei (document.StempelNameGueltig, F-1095)
		if !document.StempelNameGueltig(wert) {
			return false
		}
		s.Stempel = wert
		return true
	case "stamp_size":
		g, err := strconv.ParseFloat(wert, 64)
		if err != nil || !(g >= document.MinStempel) || g > document.MaxSchrift {
			return false
		}
		s.Stempelgroesse = g
		return true
	case "corner_radius":
		g, err := strconv.ParseFloat(wert, 64)
		if err != nil || !(g >= 0) || g > document.MaxGroesse {
			return false
		}
		s.Eckradius = g
		return true
	case "shadow_on":
		b, ok := janein(wert)
		if ok {
			s.Schatten.An = b
		}
		return ok
	case "border": // ADR-0021 Nachtrag 31 Punkt 7
		r, ok := randAus(wert)
		s.Rand = pick(ok, r, s.Rand)
		return ok
	case "freehand":
		b, ok := janein(wert)
		if ok {
			s.Freihand = b
		}
		return ok
	case "more_options": // ADR-0031 Nachtrag 18
		b, ok := janein(wert)
		if ok {
			s.MehrOptionen = b
		}
		return ok
	case "shadow":
		sch, ok := schattenAus(wert)
		if ok {
			an := s.Schatten.An // shadow_on davor gelesen
			s.Schatten = sch
			s.Schatten.An = an
		}
		return ok
	}
	return setzeStilWert(&s.Stil, k, wert)
}

// kopfWerkzeuge steht am Anfang der geschriebenen Datei.
const kopfWerkzeuge = `# Last settings of each drawing tool of Schnapp (ADR-0041).
# Schnapp writes this file when an editor window closes and replaces it as a whole: changes made by hand while a
# window is open are lost. Sizes are given for a 1080-pixel image and grow with the image size.
`

// FormatWerkzeugStile ist der Inhalt von tools.ini für stile (je Werkzeug höchstens einer, sonst gilt der erste).
func FormatWerkzeugStile(stile []WerkzeugStil) (string, error) {
	var b strings.Builder
	b.WriteString(kopfWerkzeuge)
	da := map[string]bool{}
	for _, s := range stile {
		keys := werkzeugSchluessel(s.Art)
		if keys == nil || da[s.Art] {
			continue
		}
		da[s.Art] = true
		b.WriteString("\n[" + s.Art + "]\n")
		for _, k := range keys {
			var w string
			switch k {
			case "line_style":
				w = s.Strichart.Name()
			case "start_head":
				w = s.KopfAnfang.Name()
			case "end_head":
				w = s.KopfEnde.Name()
			case "corner_radius":
				w = zahlText(s.Eckradius)
			case "stamp":
				w = s.Stempel
			case "stamp_size":
				w = zahlText(s.Stempelgroesse)
			case "shape":
				w = s.Lupenform.Name()
				if s.Art == ArtText {
					w = s.Blasenform.Name()
				}
			case "shadow_on":
				w = jaNein(s.Schatten.An)
			case "border":
				w = randText(s.Rand)
			case "freehand":
				w = jaNein(s.Freihand)
			case "more_options":
				w = jaNein(s.MehrOptionen)
			case "shadow":
				w = schattenText(s.Schatten)
			case "color":
				w = farbeText(s.Farbe)
			case "fill":
				w = farbeText(s.Fuellung)
			case "width":
				w = zahlText(s.Breite)
			case "size":
				w = zahlText(s.Schriftgrad)
			case "radius":
				w = zahlText(s.Radius)
			case "font":
				w = s.Schrift
				if w == "" {
					w = fonts.Go
				}
			case "bold":
				w = jaNein(s.Fett)
			case "italic":
				w = jaNein(s.Kursiv)
			case "underline":
				w = jaNein(s.Unterstr)
			case "strike":
				w = jaNein(s.Durchgestr)
			case "align":
				w = [...]string{"left", "center", "right"}[min(int(s.Ausrichtung), 2)]
			}
			b.WriteString(k + " = " + w + "\n")
		}
	}
	if !utf8.ValidString(b.String()) {
		return "", ErrWerkzeugeKeinUTF8
	}
	if b.Len() > maxDateigroesse {
		return "", ErrWerkzeugeZuGross
	}
	return b.String(), nil
}

// SchreibeWerkzeugStile schreibt tools.ini im Konfigurationsordner ganz neu (ADR-0041 Punkt 4).
func SchreibeWerkzeugStile(stile []WerkzeugStil) error {
	pfad, err := werkzeugeOrt()
	if err != nil {
		return errprefix.Wrap("settings", err)
	}
	return SchreibeWerkzeugStileDatei(pfad, stile)
}

// SchreibeWerkzeugStileDatei schreibt die Datei pfad ganz neu (atomar, 0600, Ordner 0700).
func SchreibeWerkzeugStileDatei(pfad string, stile []WerkzeugStil) error {
	inhalt, err := FormatWerkzeugStile(stile)
	if err != nil {
		return errprefix.Wrap("settings", err)
	}
	return errprefix.Wrap("settings", schreibeEigeneDatei(pfad, inhalt, ErrWerkzeugeVerweis, ErrWerkzeugeKeineDatei))
}

// randAus liest „#RRGGBBAA“ oder „#RRGGBBAA BREITE“ (Breite in Pixeln bei Faktor 1, 0 bis MaxRand; 0 = automatisch).
func randAus(w string) (document.Rand, bool) {
	teile := strings.Fields(w)
	if len(teile) < 1 || len(teile) > 2 {
		return document.Rand{}, false
	}
	c, ok := farbeAus(teile[0])
	if !ok {
		return document.Rand{}, false
	}
	r := document.Rand{Farbe: c}
	if len(teile) == 2 {
		// Nur Dezimalziffern mit Punkt (kein 0x…, kein Vorzeichen); 0 = automatisch, sonst mindestens MinRand (F-1346).
		if strings.TrimLeft(teile[1], "0123456789.") != "" {
			return document.Rand{}, false
		}
		b, err := strconv.ParseFloat(teile[1], 64)
		if err != nil || !(b >= 0) || b > 0 && b < document.MinRand || b > document.MaxRand {
			return document.Rand{}, false
		}
		r.Breite = b
	}
	return r, true
}

// randText ist der Wert von border: Farbe, mit gesetzter Breite dahinter.
func randText(r document.Rand) string {
	if r.Breite > 0 {
		return farbeText(r.Farbe) + " " + zahlText(r.Breite)
	}
	return farbeText(r.Farbe)
}

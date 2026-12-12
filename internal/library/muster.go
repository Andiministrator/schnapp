// SPDX-License-Identifier: GPL-3.0-or-later

package library

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// VorgabeMuster ist das Muster der Dateinamen ohne Einstellung: `2026-12/2026-12-11_14-35-12` (ADR-0016 Nachtrag 13).
const VorgabeMuster = "{year}-{month}/{date}_{time}"

const (
	maxMusterStufen = 4   // Unterordner und Datei zusammen
	maxStufeBytes   = 200 // je Stufe; Platz für „-NNNN.png“ unter NAME_MAX
)

// Muster ist ein geprüftes Muster der Dateinamen ([library] name).
type Muster struct {
	stufen  []string
	zaehler bool // {n} in der letzten Stufe
}

// ErrMuster: Das Muster der Dateinamen ist ungültig; der Text sagt warum.
var ErrMuster = errors.New("library: ungültiges Muster der Dateinamen")

// platzhalter sind die erlaubten Namen in geschweiften Klammern.
var platzhalter = []string{"year", "month", "day", "hour", "minute", "second", "date", "time", "n", "screen", "window", "app"}

// Herkunft sind die Angaben der Aufnahme für die Platzhalter {screen}, {window} und {app} (ADR-0016 Nachtrag 18). Leere
// Felder lassen ihren Platzhalter weg. Fenstertitel und Programm stehen nur im Namen, nie in den Metadaten der Datei
// (Kernprinzip 3).
type Herkunft struct {
	Bildschirm string // Name des Monitors, z. B. DP-1
	Fenster    string // Fenstertitel
	Programm   string // Programm des Fensters (Desktop-Datei ohne Endung oder Fensterklasse)
}

// LeseMuster prüft s ([library] name); leer gilt VorgabeMuster. Ein `.png` am Ende fällt weg.
func LeseMuster(s string) (Muster, error) {
	if s == "" {
		s = VorgabeMuster
	}
	if len(s) > 4 && strings.EqualFold(s[len(s)-4:], ".png") {
		s = s[:len(s)-4]
	}
	falsch := func(grund string) (Muster, error) { return Muster{}, fmt.Errorf("%w: %s", ErrMuster, grund) }
	if !utf8.ValidString(s) {
		return falsch("kein gültiges UTF-8") // die Indexzeile zeigte sonst auf keine Datei (F-1751)
	}
	for _, r := range s {
		if unicode.IsControl(r) || r == '\\' {
			return falsch("Steuerzeichen oder Backslash")
		}
		// Unsichtbare Format- und Trennzeichen (Richtungswechsel U+202E, Zeilentrenner U+2028 …) täuschen über den
		// Namen (F-1751).
		if unicode.In(r, unicode.Cf, unicode.Zl, unicode.Zp) {
			return falsch("unsichtbares Format- oder Trennzeichen")
		}
	}
	stufen := strings.Split(s, "/")
	if len(stufen) > maxMusterStufen {
		return falsch("zu viele Unterordner")
	}
	var m Muster
	for i, st := range stufen {
		if st == "" {
			return falsch("leere Stufe (/ am Anfang, am Ende oder doppelt)")
		}
		if strings.HasPrefix(st, ".") {
			return falsch("Stufe beginnt mit einem Punkt")
		}
		if strings.HasPrefix(st, "-") { // die Bereinigung nähme ihn still weg (Verify S21 V-4)
			return falsch("Stufe beginnt mit einem Bindestrich")
		}
		if strings.TrimSpace(st) != st {
			// Die Datei liest den Wert ohne Leerraum am Rand, die Tafel mit; so gilt in beiden dasselbe (F-1751).
			return falsch("Leerzeichen am Anfang oder Ende einer Stufe")
		}
		if len(st) > maxStufeBytes || eingesetztLaenge(st)+len("-10000.png") > nameMax {
			return falsch("Stufe zu lang") // auch nach dem Einsetzen unter NAME_MAX (Kritik 11.12. K-5)
		}
		if i == 0 && strings.EqualFold(st, AgentenOrdner) && len(stufen) > 1 { // jede Schreibung (Kritik S21 K-8)
			return falsch("erste Stufe ist der Ordner der Agenten")
		}
		namen, err := platzhalterIn(st)
		if err != nil {
			return falsch(err.Error())
		}
		for _, n := range namen {
			if n == "n" {
				if i != len(stufen)-1 {
					return falsch("{n} nur im Dateinamen")
				}
				m.zaehler = true
			}
		}
	}
	m.stufen = stufen
	return m, nil
}

// nameMax ist NAME_MAX unter Linux abzüglich „.trashinfo“: Der Papierkorb legt <Name>.trashinfo an (Verify 4502bb5b
// V-5).
const nameMax = 255 - len(".trashinfo")

// breite ist die größte Länge eines eingesetzten Platzhalters in Bytes ({n} bis sechs Stellen; Freitext gekürzt von
// bereinigeFreitext).
var breite = map[string]int{"year": 4, "month": 2, "day": 2, "hour": 2, "minute": 2, "second": 2, "date": 10, "time": 8, "n": 6,
	"screen": 32, "window": 60, "app": 40}

// eingesetztLaenge ist die größte Länge der Stufe st nach dem Einsetzen (Platzhalter vorher geprüft).
func eingesetztLaenge(st string) int {
	l := len(st)
	for n, b := range breite {
		l += strings.Count(st, "{"+n+"}") * (b - len(n) - 2)
	}
	return l
}

// platzhalterIn liefert die Platzhalter einer Stufe; Fehler bei unbekannten oder einzelnen Klammern.
func platzhalterIn(st string) ([]string, error) {
	var namen []string
	for {
		a := strings.IndexAny(st, "{}")
		if a < 0 {
			return namen, nil
		}
		if st[a] == '}' {
			return nil, errors.New("einzelne }")
		}
		e := strings.IndexByte(st[a:], '}')
		if e < 0 {
			return nil, errors.New("einzelne {")
		}
		n := st[a+1 : a+e]
		if !enthaelt(platzhalter, n) {
			return nil, fmt.Errorf("unbekannter Platzhalter {%s}", n)
		}
		namen = append(namen, n)
		st = st[a+e+1:]
	}
}

func enthaelt(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}

// ersetzer setzt Zeit t (in ihrer Zone), den Text n für {n} und die bereinigte Herkunft h ein.
func ersetzer(t time.Time, n string, h Herkunft) *strings.Replacer {
	return strings.NewReplacer(
		"{year}", t.Format("2006"), "{month}", t.Format("01"), "{day}", t.Format("02"),
		"{hour}", t.Format("15"), "{minute}", t.Format("04"), "{second}", t.Format("05"),
		"{date}", t.Format("2006-01-02"), "{time}", t.Format("15-04-05"), "{n}", n,
		"{screen}", bereinigeFreitext(h.Bildschirm, breite["screen"]),
		"{window}", bereinigeFreitext(h.Fenster, breite["window"]),
		"{app}", bereinigeFreitext(h.Programm, breite["app"]))
}

// fremdZeichen lehnen FAT, exFAT, NTFS und SMB in Namen ab (`<>:"|?*`, Kritik S21 K-1); `$` und Backtick setzen in
// Skripten etwas ein (K-4).
const fremdZeichen = `<>:"|?*$` + "`"

// leerFolge ist ein Zeichen, das bereinigeFreitext durch ein Leerzeichen ersetzt: Leerraum (mit Zeilen- und
// Absatztrennern, F-1751), Steuerzeichen, die Pfadtrenner und fremdZeichen.
func leerFolge(r rune) bool {
	return unicode.IsSpace(r) || unicode.IsControl(r) || r == '/' || r == '\\' ||
		strings.ContainsRune(fremdZeichen, r)
}

// randWeg nimmt Leerzeichen und Punkte am Anfang und Ende weg: Kein Name beginnt mit einem Punkt (versteckte Datei, „..“).
func randWeg(s string) string { return strings.Trim(s, " .") }

// bereinigeFreitext macht aus einem Fenstertitel, Programm- oder Monitornamen ein Stück Dateinamen (ADR-0016 Nachtrag 18
// Punkt 3): ungültiges UTF-8 und unsichtbare Formatzeichen fallen weg; die Zeichen aus leerFolge werden zu einem
// Leerzeichen, Folgen davon zu einem; Leerzeichen und Punkte am Rand fallen weg; dann auf höchstens max Bytes gekürzt, an
// einer Zeichengrenze, und der Rand erneut bereinigt. Leer heißt: Der Platzhalter fällt weg.
func bereinigeFreitext(s string, max int) string {
	var b strings.Builder
	luecke := false
	for _, r := range strings.ToValidUTF8(s, "") {
		if unicode.Is(unicode.Cf, r) {
			continue // fällt weg, statt ein Wort zu trennen (weiches Trennzeichen, Kritik S21 K-8)
		}
		if leerFolge(r) {
			luecke = true
			continue
		}
		if luecke && b.Len() > 0 {
			b.WriteByte(' ')
		}
		luecke = false
		b.WriteRune(r)
	}
	s = randWeg(b.String())
	if len(s) > max {
		k := max
		for k > 0 && !utf8.RuneStart(s[k]) {
			k--
		}
		s = randWeg(s[:k])
	}
	return s
}

// stufeBereinigen räumt eine Stufe nach dem Einsetzen auf (Nachtrag 18 Punkt 4): Leerraumfolgen werden ein Leerzeichen,
// Leerzeichen am Rand, Punkte und Bindestriche am Anfang fallen weg (ein leerer Platzhalter vor einem Punkt ließe sonst
// einen versteckten Namen entstehen, einer vor einem Bindestrich einen Namen, den Programme als Option lesen, Kritik S21
// K-4).
func stufeBereinigen(s string) string {
	s = strings.Join(strings.FieldsFunc(s, unicode.IsSpace), " ")
	return strings.TrimLeft(s, " .-")
}

// Name setzt Zeit t (in ihrer Zone), Zähler n und die Herkunft h ein und liefert den Ordner relativ zur Ablage (mit
// `/`, leer: die Ablage selbst) und den Dateinamen samt `.png`. Ohne {n} im Muster hängt n > 1 `-n` an (ADR-0016
// Nachtrag 13 Punkt 4). Ein leerer Ordner fällt weg, ein leerer Dateiname heißt „capture“; heißt der erste Ordner wie
// der Ordner der Agenten, bekommt er ein `_` vorangestellt (Nachtrag 18 Punkt 4).
func (m Muster) Name(t time.Time, n int, h Herkunft) (ordner, datei string) {
	r := ersetzer(t, strconv.Itoa(n), h)
	var ordnerStufen []string
	for _, st := range m.stufen[:len(m.stufen)-1] {
		s := stufeBereinigen(r.Replace(st))
		if s == "" {
			continue // die Ordnerebene fällt weg
		}
		if len(ordnerStufen) == 0 && strings.EqualFold(s, AgentenOrdner) {
			s = "_" + s // sonst hielte die Bibliothek die Aufnahme für die eines Agenten
		}
		ordnerStufen = append(ordnerStufen, s)
	}
	datei = stufeBereinigen(r.Replace(m.stufen[len(m.stufen)-1]))
	if datei == "" {
		datei = "capture"
	}
	if !m.zaehler && n > 1 {
		datei += "-" + strconv.Itoa(n)
	}
	return strings.Join(ordnerStufen, "/"), datei + ".png"
}

// ErsteFreieNummer ist der Startwert von {n} im Ordner ordner zur Zeit t: eins mehr als die höchste Nummer, die dort
// schon nach diesem Muster vergeben ist, sonst 1. So füllt der Zähler keine Lücken (eine gelöschte Nummer kommt nicht
// wieder, Kritik 11.12. K-7). Ohne {n} oder mit mehreren {n} im Namen 1. h ist die Herkunft wie bei Name.
func (m Muster) ErsteFreieNummer(t time.Time, ordner string, h Herkunft) int {
	letzte := m.stufen[len(m.stufen)-1]
	if !m.zaehler || strings.Count(letzte, "{n}") != 1 {
		return 1
	}
	// Ein NUL statt der Zahl: Die Bereinigung lässt es stehen (kein Leerraum, kein Punkt) wie eine Ziffernfolge, und kein
	// bereinigter Freitext enthält eines.
	vor, nach, _ := strings.Cut(stufeBereinigen(ersetzer(t, "\x00", h).Replace(letzte)), "\x00")
	nach += ".png"
	es, err := os.ReadDir(ordner)
	if err != nil {
		return 1
	}
	hoechste := 0
	for _, e := range es {
		z, ok := strings.CutPrefix(e.Name(), vor)
		if !ok {
			continue
		}
		if z, ok = strings.CutSuffix(z, nach); !ok || z == "" || len(z) > 9 {
			continue
		}
		if n, err := strconv.Atoi(z); err == nil && z[0] != '-' && z[0] != '+' && n > hoechste {
			hoechste = n
		}
	}
	return hoechste + 1
}

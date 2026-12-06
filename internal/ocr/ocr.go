// SPDX-License-Identifier: GPL-3.0-or-later

// Package ocr erkennt Text in einem Bild über das Programm tesseract, wenn es installiert ist (ADR-0035), sonst über
// das eigene Hilfsprogramm schnapp-ocr (tesseract als WebAssembly, Modul ocr/, ADR-0035 Nachtrag 1). Das Bild geht
// als PNG über stdin, der Text kommt über stdout; es entsteht keine temporäre Datei und nichts verlässt den
// Rechner. Das Paket kennt weder Gio noch das Dokument: Der Aufrufer übergibt das sichtbare Bild (mit Schwärzungen),
// nie das Original.
package ocr

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/png"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"

	xdraw "golang.org/x/image/draw"

	"github.com/Andiministrator/schnapp/internal/errprefix"
)

// Fristen (ADR-0035 Punkt 2, Nachtrag 1 Punkt 4, Nachtrag 2 Punkte 2 und 5); Variablen, damit Tests sie verkürzen.
var (
	// fristTesseract ist die längste Dauer einer Erkennung mit tesseract.
	fristTesseract = 30 * time.Second
	// fristRuhe: schnapp-ocr ist 4- bis 17-mal langsamer und braucht für große Bereiche Minuten (Kritik 24.11., F-641).
	// Es meldet aber Fortschritt; die Frist läuft deshalb nur ab, solange keine neue Prozentzahl kommt, und beginnt mit
	// jeder neu. fristGesamt ist die Obergrenze auch mit Fortschritt (der Nutzer kann jederzeit mit Esc abbrechen).
	fristRuhe   = 3 * time.Minute
	fristGesamt = 20 * time.Minute
	// fristSuche gilt je abgefragtem Programm: Ein hängendes tesseract verbraucht nicht die Zeit von schnapp-ocr (F-650).
	fristSuche = 10 * time.Second
)

const (
	// maxAusgabe begrenzt den gelesenen Text, maxFehlerausgabe die gelesene Fehlerausgabe.
	maxAusgabe       = 1 << 20
	maxFehlerausgabe = 64 << 10
	// kleinSeite: Ist die kürzere Seite kleiner, wird das Bild vor der Erkennung verdoppelt (ADR-0035 Punkt 4).
	kleinSeite = 600
	// MaxPixel ist die größte Pixelzahl, die an tesseract geht (nach dem Vergrößern).
	MaxPixel = 40_000_000
	// MaxSeite ist die längste Seite, die tesseract (Leptonica) annimmt; darüber lehnt Vorbereite ab (F-633).
	MaxSeite = 32767
	// programmName ist der Name im PATH, eigenesName der des eigenen Hilfsprogramms (neben schnapp oder im PATH).
	programmName = "tesseract"
	eigenesName  = "schnapp-ocr"
)

// Fehler der Erkennung.
var (
	ErrKeinProgramm = errors.New("tesseract is not installed")
	ErrKeineSprache = errors.New("tesseract has no language data")
	ErrZuGross      = errors.New("the area is too large for text recognition")
	ErrLeer         = errors.New("the area is empty")
	ErrFrist        = errors.New("text recognition took too long")
	// ErrSucheFrist: Das Programm hat --list-langs nicht in der Frist beantwortet (F-650).
	ErrSucheFrist = errors.New("the text recognition program did not answer in time")
)

// Erkenner ist ein gefundenes tesseract oder schnapp-ocr mit seinen Sprachen.
type Erkenner struct {
	programm string
	sprachen []string // installierte Sprachen ohne osd, in der Reihenfolge von --list-langs
	eigenes  bool     // schnapp-ocr: eine Sprache je Aufruf, längere Frist, meldet Fortschritt
}

// Eigenes sagt, ob der Erkenner das eigene Hilfsprogramm schnapp-ocr ist (langsamer als tesseract).
func (e *Erkenner) Eigenes() bool { return e.eigenes }

// suchePfad ist exec.LookPath, eigenerOrdner der Ordner des laufenden Programms, eigeneUID die Benutzernummer des
// Prozesses und besitzer die Benutzernummer einer Datei; alle für Tests austauschbar (Eigentümer per Attrappe, F-647).
var (
	// paketTesseract ist der absolute Pfad eines tesseract, das ein Paket mitliefert (Nix-Flake, ADR-0070); gesetzt
	// beim Bau mit -ldflags "-X github.com/Andiministrator/schnapp/internal/ocr.paketTesseract=/…/bin/tesseract".
	// Leer im Normalbau. Ein Wrapper um schnapp, der tesseract in den PATH legt, ginge nicht: KWin bis 6.7 vergleicht
	// den Pfad des laufenden Programms mit Exec= der Desktop-Datei (knowledge/topics/kwin-screenshot.md).
	paketTesseract string
	suchePfad      = exec.LookPath
	eigenerOrdner  = func() (string, error) {
		p, err := os.Executable()
		if err != nil {
			return "", err
		}
		return filepath.Dir(p), nil
	}
	eigeneUID = os.Getuid
	besitzer  = func(fi os.FileInfo) (uint32, bool) {
		st, ok := fi.Sys().(*syscall.Stat_t)
		if !ok {
			return 0, false
		}
		return st.Uid, true
	}
)

// Suche findet erst tesseract im PATH, dann das tesseract des Pakets (paketTesseract, ADR-0070), dann schnapp-ocr
// neben dem eigenen Programm, dann im PATH (ADR-0035 Nachtrag 1), und fragt die Sprachen ab; jede Abfrage hat ihre
// eigene Frist (F-650). Geht tesseract nicht (keine Sprache, Fehler oder Frist beim Abfragen), wird das nächste
// versucht; scheitert die Nachbardatei, die im PATH (F-647). Geht keins, kommt der Fehler des letzten tesseract,
// sonst der des letzten schnapp-ocr. Fehlen alle, kommt ErrKeinProgramm; hat das Programm keine Sprache außer osd,
// ErrKeineSprache.
func Suche(ctx context.Context) (*Erkenner, error) {
	var errTesseract error
	var kandidaten []string
	if p, err := suchePfad(programmName); err == nil {
		kandidaten = append(kandidaten, p)
	}
	if paketTesseract != "" && !slices.Contains(kandidaten, paketTesseract) {
		kandidaten = append(kandidaten, paketTesseract)
	}
	for _, p := range kandidaten {
		e, err := frageMitFrist(ctx, p, false)
		if err == nil {
			return e, nil
		}
		// Nach einem Abbruch startet frageMitFrist kein Programm mehr (Kritik A-13, geprüft): kein eigener Abbruch nötig.
		errTesseract = err
	}
	var errEigenes error
	for _, p := range eigeneKandidaten() {
		e, err := frageMitFrist(ctx, p, true)
		if err == nil {
			return e, nil
		}
		errEigenes = err
		if ctx.Err() != nil {
			break // der Editor schließt: keine weitere Abfrage
		}
	}
	switch {
	case errTesseract != nil:
		return nil, errprefix.Wrap("ocr", errTesseract)
	case errEigenes != nil:
		return nil, errprefix.Wrap("ocr", errEigenes)
	}
	return nil, errprefix.Wrap("ocr", ErrKeinProgramm)
}

// frageMitFrist fragt p mit der Frist fristSuche ab; eine abgelaufene Frist heißt ErrSucheFrist.
func frageMitFrist(ctx context.Context, p string, eigenes bool) (*Erkenner, error) {
	ctx, ende := context.WithTimeout(ctx, fristSuche)
	defer ende()
	e, err := frage(ctx, p, eigenes)
	if errors.Is(err, ErrFrist) {
		return nil, ErrSucheFrist
	}
	return e, err
}

// eigeneKandidaten liefert die Pfade von schnapp-ocr in der Reihenfolge der Suche: neben dem eigenen Programm
// (install.sh legt beide in denselben Ordner), wenn diese Datei vertrauenswürdig ist, dann im PATH (ohne Doppel).
func eigeneKandidaten() []string {
	var r []string
	if o, err := eigenerOrdner(); err == nil {
		if p, ok := nachbarVertraut(filepath.Join(o, eigenesName)); ok {
			r = append(r, p)
		}
	}
	if p, err := suchePfad(eigenesName); err == nil && !slices.Contains(r, p) {
		r = append(r, p)
	}
	return r
}

// nachbarVertraut prüft schnapp-ocr neben dem eigenen Programm (F-647): Ein Verweis zählt mit seinem Ziel. Das Ziel ist
// eine reguläre, ausführbare Datei des eigenen Benutzers oder von root, nicht für Gruppe oder andere beschreibbar, in
// einem Ordner desselben Eigentümers (eigener Benutzer oder root), den weder Gruppe noch andere beschreiben dürfen.
// Sonst könnte ein anderer Benutzer eine Datei danebenlegen, die beim nächsten Editor-Start liefe. Geliefert wird der
// aufgelöste Pfad: Geprüft und gestartet wird dieselbe Datei.
func nachbarVertraut(p string) (string, bool) {
	ziel, err := filepath.EvalSymlinks(p)
	if err != nil {
		return "", false
	}
	vertraut := func(fi os.FileInfo) bool {
		uid, ok := besitzer(fi)
		return ok && (uid == uint32(eigeneUID()) || uid == 0) && fi.Mode().Perm()&0o022 == 0
	}
	fi, err := os.Stat(ziel)
	if err != nil || !fi.Mode().IsRegular() || fi.Mode().Perm()&0o111 == 0 || !vertraut(fi) {
		return "", false
	}
	oi, err := os.Stat(filepath.Dir(ziel))
	if err != nil || !oi.IsDir() || !vertraut(oi) {
		return "", false
	}
	return ziel, true
}

// frage fragt die Sprachen des Programms p ab.
func frage(ctx context.Context, p string, eigenes bool) (*Erkenner, error) {
	aus, err := lauf(ctx, p, nil, nil, "--list-langs")
	if err != nil {
		return nil, fmt.Errorf("list languages: %w", err)
	}
	e := &Erkenner{programm: p, sprachen: leseSprachen(aus), eigenes: eigenes}
	if len(e.sprachen) == 0 {
		return nil, ErrKeineSprache
	}
	return e, nil
}

// leseSprachen liest die Ausgabe von --list-langs: eine Kopfzeile („List of available languages …“), dann je Zeile ein
// Code. osd (Ausrichtung) ist keine Textsprache. Nur Codes aus Buchstaben, Ziffern, _ und - (kein Argument-Einschleusen).
func leseSprachen(aus string) []string {
	var r []string
	for _, z := range strings.Split(aus, "\n") {
		z = strings.TrimSpace(z)
		if z == "" || z == "osd" || strings.Contains(z, " ") || strings.HasPrefix(z, "-") {
			continue
		}
		gut := true
		for _, c := range z {
			if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-') {
				gut = false
				break
			}
		}
		if gut && !slices.Contains(r, z) {
			r = append(r, z)
		}
	}
	return r
}

// iso639 ordnet Sprachcodes der Oberfläche (ISO 639-1) den Tesseract-Codes (ISO 639-2/T) zu; nur die häufigen.
var iso639 = map[string]string{
	"de": "deu", "en": "eng", "fr": "fra", "es": "spa", "it": "ita", "pt": "por", "nl": "nld", "pl": "pol",
	"cs": "ces", "da": "dan", "sv": "swe", "nb": "nor", "no": "nor", "fi": "fin", "hu": "hun", "ru": "rus",
	"uk": "ukr", "tr": "tur", "el": "ell", "ja": "jpn", "ko": "kor", "zh": "chi_sim",
}

// Sprachen liefert das Argument für -l (ADR-0035 Punkt 3): die Sprache der Oberfläche (etwa „de“ oder „pt_BR“) und
// Englisch, soweit installiert; sonst die erste installierte Sprache. schnapp-ocr kann je Aufruf nur eine Sprache:
// dann die erste dieser Wahl.
func (e *Erkenner) Sprachen(oberflaeche string) string {
	var wahl []string
	code, _, _ := strings.Cut(oberflaeche, "_")
	for _, w := range []string{iso639[code], "eng"} {
		if w != "" && slices.Contains(e.sprachen, w) && !slices.Contains(wahl, w) {
			wahl = append(wahl, w)
		}
	}
	if len(wahl) == 0 {
		wahl = e.sprachen[:1]
	}
	if e.eigenes {
		wahl = wahl[:1]
	}
	return strings.Join(wahl, "+")
}

// Vorbereite vergrößert ein kleines Bild auf das Doppelte, wenn das Ergebnis noch passt (Fläche höchstens MaxPixel,
// jede Seite höchstens MaxSeite), sonst geht es unvergrößert weiter. Liegt schon das Bild selbst über einer Grenze,
// kommt ErrZuGross (ADR-0035 Punkt 4, F-633).
func Vorbereite(b image.Image) (image.Image, error) {
	r := b.Bounds()
	if r.Empty() {
		return nil, errprefix.Wrap("ocr", ErrLeer)
	}
	passt := func(f int64) bool {
		return int64(r.Dx())*f <= MaxSeite && int64(r.Dy())*f <= MaxSeite &&
			int64(r.Dx())*int64(r.Dy())*f*f <= MaxPixel
	}
	if !passt(1) {
		return nil, errprefix.Wrap("ocr", ErrZuGross)
	}
	if min(r.Dx(), r.Dy()) >= kleinSeite || !passt(2) {
		return b, nil
	}
	gross := image.NewNRGBA(image.Rect(0, 0, r.Dx()*2, r.Dy()*2))
	xdraw.BiLinear.Scale(gross, gross.Bounds(), b, r, xdraw.Src, nil)
	return gross, nil
}

// Erkenne liefert den Text im Bild b mit den Sprachen sprachen (Argument für -l, aus Sprachen). Der Text ist gültiges
// UTF-8 mit Zeilenenden \n, ohne Seitenvorschub und ohne Leerzeilen am Rand; leer, wenn nichts erkannt wurde.
// fortschritt (darf nil sein) bekommt bei schnapp-ocr den Fortschritt in Prozent, aus einer anderen Goroutine.
func (e *Erkenner) Erkenne(ctx context.Context, b image.Image, sprachen string, fortschritt func(int)) (string, error) {
	text, err := e.erkenne(ctx, b, sprachen, fortschritt)
	return text, errprefix.Wrap("ocr", err)
}

func (e *Erkenner) erkenne(ctx context.Context, b image.Image, sprachen string, fortschritt func(int)) (string, error) {
	teile := strings.Split(sprachen, "+")
	if e.eigenes && len(teile) > 1 {
		return "", fmt.Errorf("%s takes one language, not %q", eigenesName, sprachen)
	}
	for _, s := range teile {
		if !slices.Contains(e.sprachen, s) {
			return "", fmt.Errorf("unknown language %q", s)
		}
	}
	bild, err := Vorbereite(b)
	if err != nil {
		return "", err
	}
	var eingabe bytes.Buffer
	if err := (&png.Encoder{CompressionLevel: png.BestSpeed}).Encode(&eingabe, bild); err != nil {
		return "", err
	}
	argumente := []string{"-", "-", "-l", sprachen, "--psm", "3"}
	var ende context.CancelFunc
	if e.eigenes {
		argumente = append(argumente, "--progress")
		ctx, ende, fortschritt = ruheFrist(ctx, fortschritt)
	} else {
		fortschritt = nil // tesseract meldet keinen Fortschritt; Zeilen „progress N“ von ihm sind gewöhnliche Fehlerausgabe
		ctx, ende = context.WithTimeoutCause(ctx, fristTesseract, ErrFrist)
	}
	defer ende()
	aus, err := lauf(ctx, e.programm, &eingabe, fortschritt, argumente...)
	if err != nil {
		return "", err
	}
	return bereinige(aus), nil
}

// ruheFrist liefert für schnapp-ocr einen Kontext, der mit ErrFrist endet, wenn fristRuhe lang kein neuer Fortschritt
// kommt oder fristGesamt um ist (F-641), und die Meldung des Fortschritts, die die Ruhefrist neu beginnen lässt und an
// fortschritt (darf nil sein) weitergibt.
func ruheFrist(ctx context.Context, fortschritt func(int)) (context.Context, context.CancelFunc, func(int)) {
	ctx, gesamtEnde := context.WithTimeoutCause(ctx, fristGesamt, ErrFrist)
	ctx, abbruch := context.WithCancelCause(ctx)
	uhr := time.AfterFunc(fristRuhe, func() { abbruch(ErrFrist) })
	melde := func(p int) {
		uhr.Reset(fristRuhe)
		if fortschritt != nil {
			fortschritt(p)
		}
	}
	return ctx, func() {
		uhr.Stop()
		abbruch(context.Canceled)
		gesamtEnde()
	}, melde
}

// lauf startet das Programm mit festen Argumenten (kein Shell) und liefert stdout; stdout und stderr sind begrenzt.
// Mit fortschritt gehen Zeilen „progress N“ der Fehlerausgabe an fortschritt statt in die Meldung.
func lauf(ctx context.Context, programm string, eingabe io.Reader, fortschritt func(int), argumente ...string) (string, error) {
	cmd := exec.CommandContext(ctx, programm, argumente...)
	cmd.Stdin = eingabe
	var aus, fehler grenzPuffer
	aus.grenze, fehler.grenze = maxAusgabe, maxFehlerausgabe
	cmd.Stdout, cmd.Stderr = &aus, &fehler
	var fl *fortschrittLeser
	if fortschritt != nil {
		fl = &fortschrittLeser{ziel: &fehler, melde: fortschritt}
		cmd.Stderr = fl
	}
	cmd.WaitDelay = 2 * time.Second
	err := cmd.Run()
	if fl != nil && len(fl.zeile) > 0 {
		fl.zeileFertig() // letzte Zeile ohne Zeilenende
	}
	if ctx.Err() != nil {
		// Eigene Fristen enden mit der Ursache ErrFrist, eine Frist des Aufrufers mit DeadlineExceeded.
		if c := context.Cause(ctx); errors.Is(c, ErrFrist) || errors.Is(c, context.DeadlineExceeded) {
			return "", ErrFrist
		}
		return "", ctx.Err()
	}
	if err != nil {
		meldung := strings.TrimSpace(strings.ToValidUTF8(fehler.String(), "?"))
		if i := strings.LastIndexByte(meldung, '\n'); i >= 0 {
			meldung = meldung[i+1:] // die letzte Zeile sagt meist, was fehlt
		}
		if meldung != "" {
			return "", fmt.Errorf("%s failed: %w (%s)", filepath.Base(programm), err, meldung)
		}
		return "", fmt.Errorf("%s failed: %w", filepath.Base(programm), err)
	}
	return aus.String(), nil
}

// grenzPuffer nimmt höchstens grenze Bytes auf und verwirft den Rest still (der Kindprozess soll nicht blockieren).
type grenzPuffer struct {
	bytes.Buffer
	grenze int
}

func (g *grenzPuffer) Write(p []byte) (int, error) {
	if frei := g.grenze - g.Len(); frei > 0 {
		g.Buffer.Write(p[:min(len(p), frei)])
	}
	return len(p), nil
}

// fortschrittLeser trennt die Fehlerausgabe von schnapp-ocr in Zeilen: „progress N“ (0 ≤ N ≤ 100) geht an melde, alles
// andere an ziel. Eine Zeile wird höchstens bis maxFehlerausgabe gesammelt.
type fortschrittLeser struct {
	ziel  io.Writer
	melde func(int)
	zeile []byte
}

func (f *fortschrittLeser) Write(p []byte) (int, error) {
	for _, c := range p {
		if c != '\n' {
			if len(f.zeile) < maxFehlerausgabe {
				f.zeile = append(f.zeile, c)
			}
			continue
		}
		f.zeileFertig()
	}
	return len(p), nil
}

func (f *fortschrittLeser) zeileFertig() {
	z := string(f.zeile)
	f.zeile = f.zeile[:0]
	if rest, ok := strings.CutPrefix(z, "progress "); ok {
		if n, err := strconv.Atoi(rest); err == nil && n >= 0 && n <= 100 {
			f.melde(n)
			return
		}
	}
	f.ziel.Write([]byte(z + "\n"))
}

// bereinige macht aus der Ausgabe von tesseract den Text für die Zwischenablage.
func bereinige(s string) string {
	if !utf8.ValidString(s) {
		s = strings.ToValidUTF8(s, "�")
	}
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\f", "")
	zeilen := strings.Split(s, "\n")
	for i, z := range zeilen {
		zeilen[i] = strings.TrimRight(z, " \t")
	}
	return strings.Trim(strings.Join(zeilen, "\n"), "\n")
}

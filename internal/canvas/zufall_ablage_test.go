// SPDX-License-Identifier: GPL-3.0-or-later

package canvas_test

// Übernommen aus der Kritik A zum Abschluss von Sprint 14 (F-1484, Karte #474): dort 9 870 präparierte Objekt-Kopien
// ohne Befund, hier dieselbe deterministische Probe über alle Format-Beispiele.
// Die Zwischenablage ist Eingabe von außen (application/x-schnapp-objects kann jedes
// Programm anbieten). Jede Zahl jedes s:-Attributs der Format-Beispiele wird durch Grenzwerte ersetzt, als
// Objekt-Kopie gelesen und in eine kleine Aufnahme eingefügt. Sollwerte: kein Absturz; nach gelungenem Einfügen lässt
// sich der Stand schreiben und wieder lesen und rendern; Rückgängig stellt den Anfang her.
//
// Aufruf: go test ./internal/canvas -run TestZufallZwischenablageVonAussen -v

import (
	"bytes"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"strings"
	"testing"

	"github.com/Andiministrator/schnapp/internal/canvas"
	"github.com/Andiministrator/schnapp/internal/document"
	"github.com/Andiministrator/schnapp/internal/fileformat"
	"github.com/Andiministrator/schnapp/internal/render"
)

var (
	kaAblAttr = regexp.MustCompile(` (s:[a-z]+|width|height)="([^"]*)"`)
	kaAblZahl = regexp.MustCompile(`(^|[ ,])(-?[0-9]+(\.[0-9]+)?)`)
	kaAblWert = []string{"0", "-1", "0.004", "1e9", "-1e9", "NaN", "32767", "999999", "-999999", "1000000", "4096", "180", "400", ""}
)

func TestZufallZwischenablageVonAussen(t *testing.T) {
	svgs, _ := filepath.Glob("../../testdata/format/*.snap.svg")
	if len(svgs) < 20 {
		t.Fatalf("nur %d Beispiele", len(svgs))
	}
	faelle, gelesen, eingefuegt, fehler := 0, 0, 0, 0
	// Je Zahl ein Grenzwert reihum (jeder Wert kommt über alle Zahlen vor); SCHNAPP_ZUFALL_VOLL=1 nimmt je Zahl alle,
	// wie in der Kritik (unter -race rund 25 s statt 2 s).
	voll, reihum := os.Getenv("SCHNAPP_ZUFALL_VOLL") != "", 0
	for _, pfad := range svgs {
		roh, err := os.ReadFile(pfad)
		if err != nil {
			t.Fatal(err)
		}
		svg := string(roh)
		for _, m := range kaAblAttr.FindAllStringSubmatchIndex(svg, -1) {
			wert := svg[m[4]:m[5]]
			for _, zm := range kaAblZahl.FindAllStringSubmatchIndex(wert, -1) {
				werte := kaAblWert
				if !voll {
					werte = kaAblWert[reihum%len(kaAblWert) : reihum%len(kaAblWert)+1]
					reihum++
				}
				for _, w := range werte {
					fall := svg[:m[4]] + wert[:zm[4]] + w + wert[zm[5]:] + svg[m[5]:]
					name := fmt.Sprintf("%s %s=%q→%q", filepath.Base(pfad), svg[m[2]:m[3]], wert, w)
					faelle++
					func() {
						defer func() {
							if r := recover(); r != nil {
								fehler++
								st := string(debug.Stack())
								if len(st) > 2000 {
									st = st[:2000]
								}
								if fehler < 8 {
									t.Errorf("ABSTURZ %s: %v\n%s", name, r, st)
								}
							}
						}()
						q, err := fileformat.LeseObjekte(strings.NewReader(fall))
						if err != nil {
							return
						}
						gelesen++
						d, err := document.Neu(image.NewNRGBA(image.Rect(0, 0, 200, 100)))
						if err != nil {
							t.Fatal(err)
						}
						s := canvas.NeueSitzung(d)
						s.SetzeFenster(image.Pt(248, 148))
						ids, err := s.Einfuegen(q, render.Pruefe)
						if err != nil {
							return
						}
						eingefuegt++
						_ = s.Seitenleiste()
						_ = s.Ebenen()
						_, _, _ = s.Drehgriff()
						_ = s.FussFelder(nil)
						if _, err := fileformat.LeseAngaben(bytes.NewReader(fileformat.AngabenSVG(d))); err != nil {
							fehler++
							if fehler < 8 {
								t.Errorf("%s: nach dem Einfügen nicht mehr lesbar: %v", name, err)
							}
						}
						if render.Pruefe(d) != nil {
							fehler++
							if fehler < 8 {
								t.Errorf("%s: nach dem Einfügen über dem Budget", name)
							}
						} else if _, err := render.Bild(d); err != nil {
							fehler++
							if fehler < 8 {
								t.Errorf("%s: Bild scheitert: %v", name, err)
							}
						}
						s.Drehe(90)
						s.Doppeln()
						s.Loeschen()
						for s.Rueckgaengig() {
						}
						if n := len(d.Objekte()); n != 0 {
							fehler++
							if fehler < 8 {
								t.Errorf("%s: nach Rückgängig %d Objekte (eingefügt %v)", name, n, ids)
							}
						}
					}()
				}
			}
		}
	}
	t.Logf("%d Fälle, %d als Objekt-Kopie gelesen, %d eingefügt, %d Fehler", faelle, gelesen, eingefuegt, fehler)
	mindest := 250 // reihum; mit SCHNAPP_ZUFALL_VOLL waren es in der Kritik 4 445
	if voll {
		mindest = 2000
	}
	if eingefuegt < mindest {
		t.Errorf("nur %d eingefügt: der Test prüft nichts", eingefuegt)
	}
}

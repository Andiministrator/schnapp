// SPDX-License-Identifier: GPL-3.0-or-later

package pdf

// ADR-0077 Punkt 5: /Info und /Metadata — Objektnummern und xref auch mit Deckungsmaske, ohne qpdf geprüft (QA 08.12.
// Q-2, Kritik 08.12. K-9).

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"regexp"
	"strconv"
	"testing"
)

// pruefeXref prüft, dass jeder Eintrag der xref-Tabelle auf „N 0 obj“ zeigt und /Size passt; liefert die Objekte.
func pruefeXref(t *testing.T, b []byte) map[int]string {
	t.Helper()
	sx := bytes.LastIndex(b, []byte("startxref\n"))
	xref, err := strconv.Atoi(string(bytes.Fields(b[sx+10:])[0]))
	if err != nil || !bytes.HasPrefix(b[xref:], []byte("xref\n0 ")) {
		t.Fatalf("startxref %d: %v", xref, err)
	}
	var n int
	fmt.Sscanf(string(b[xref+7:]), "%d", &n)
	zeilen := bytes.Split(b[xref:], []byte("\n"))[3 : 3+n-1]
	obj := map[int]string{}
	for i, z := range zeilen {
		off, _ := strconv.Atoi(string(z[:10]))
		kopf := fmt.Sprintf("%d 0 obj\n", i+1)
		if !bytes.HasPrefix(b[off:], []byte(kopf)) {
			t.Errorf("xref %d zeigt auf %q", i+1, b[off:off+12])
			continue
		}
		ende := bytes.Index(b[off:], []byte("endobj"))
		obj[i+1] = string(b[off : off+ende])
	}
	if !regexp.MustCompile(fmt.Sprintf(`/Size %d\b`, n)).Match(b[xref:]) {
		t.Errorf("/Size passt nicht zu %d", n)
	}
	return obj
}

func TestSchreibeBildMitInfoUndMaske(t *testing.T) {
	for _, deckend := range []bool{true, false} {
		b := image.NewNRGBA(image.Rect(0, 0, 4, 3))
		for i := range b.Pix {
			b.Pix[i] = 200
			if i%4 == 3 {
				b.Pix[i] = 255 // deckend
			}
		}
		if !deckend {
			b.SetNRGBA(1, 1, color.NRGBA{R: 9, A: 128})
		}
		var buf bytes.Buffer
		if err := SchreibeBildMit(&buf, b, BildSeite(96), &Info{Titel: "Ä", Autor: "A", Thema: "T", Schlagworte: "k",
			XMP: []byte("<x/>")}); err != nil {
			t.Fatal(err)
		}
		obj := pruefeXref(t, buf.Bytes())
		meta, info := 6, 7
		if !deckend {
			meta, info = 7, 8
		}
		if m := regexp.MustCompile(`/Metadata (\d+) 0 R`).FindStringSubmatch(obj[1]); m == nil || m[1] != strconv.Itoa(meta) {
			t.Errorf("deckend %v: Katalog %q", deckend, obj[1])
		}
		if !bytes.Contains([]byte(obj[meta]), []byte("/Type /Metadata /Subtype /XML")) {
			t.Errorf("deckend %v: Objekt %d %q", deckend, meta, obj[meta])
		}
		if !bytes.Contains([]byte(obj[info]), []byte("/Title <FEFF00C4>")) ||
			!bytes.Contains(buf.Bytes(), []byte(fmt.Sprintf("/Info %d 0 R", info))) {
			t.Errorf("deckend %v: Info %q", deckend, obj[info])
		}
		if !deckend && !bytes.Contains([]byte(obj[5]), []byte("/SMask 6 0 R")) {
			t.Errorf("Maske fehlt: %q", obj[5])
		}
	}
}

// SPDX-License-Identifier: GPL-3.0-or-later

// Tests aus dem Verify (Fable) Sprint 14 zu ADR-0034 Nachtrag 3: Die Heilung doppelter Schlüssel ändert nie, was der
// Leser wirksam liest (V-1: eine ungültige letzte Zeile lässt die gültige frühere wirken).
package settings

import (
	"math/rand"
	"reflect"
	"strings"
	"testing"
)

func TestVerifyGueltigeFruehereZeile(t *testing.T) {
	faelle := []struct{ name, ein string }{
		{"cleanup", "[library]\ncleanup = false\ncleanup = no\n"},
		{"image", "[agents]\ncapture = yes\nimage = no\n\n[agents]\nimage = nein\n"},
		{"delay", "[capture]\ndelay = 5\ndelay = 99\n"},
		{"cursor", "[capture]\ncursor = yes\n[capture]\ncursor = ja\n"},
	}
	for _, f := range faelle {
		vor, _ := Parse("", f.ein)
		aus := setzeZeilen(f.ein, []Aenderung{{"toolbar", "names", "yes"}})
		nach, _ := Parse("", aus)
		vor.Werkzeugleiste.Namen = true
		if !reflect.DeepEqual(vor, nach) {
			t.Errorf("%s: wirksame Einstellungen ändern sich durch fremdes Schreiben\nvor:  %+v\nnach: %+v\nDatei:\n%s", f.name, vor, nach, aus)
		}
	}
}

func TestVerifyZufall(t *testing.T) {
	vokabel := []string{
		"[capture]", "[library]", "[agents]", "[toolbar]", "[general]", "[fremd]", "[kaputt", " [ toolbar ] ",
		"delay = 3", "delay = 5", "delay = x", "cursor = yes", "cursor = no", "cleanup = false", "cleanup = true", "cleanup = no",
		"names = yes", "names = no", "open-text = no", "open-text = yes", "image = no", "image = yes", "capture = yes",
		"# Kommentar", "; Notiz", "", "", "  ", "unsinn", "= 3", "fremd = 1", "fremd = 2", "language = de", "language = auto",
	}
	r := rand.New(rand.NewSource(14))
	gemeldet := 0
	for n := 0; n < 200000 && gemeldet < 6; n++ {
		var b strings.Builder
		if r.Intn(8) == 0 {
			b.WriteString("\xef\xbb\xbf")
		}
		nl := "\n"
		if r.Intn(4) == 0 {
			nl = "\r\n"
		}
		k := 1 + r.Intn(10)
		for i := 0; i < k; i++ {
			b.WriteString(vokabel[r.Intn(len(vokabel))])
			if i < k-1 || r.Intn(3) > 0 {
				b.WriteString(nl)
			}
		}
		ein := b.String()
		vor, wv := Parse("", ein)
		aus := setzeZeilen(ein, nil)
		nach, wn := Parse("", aus)
		if !reflect.DeepEqual(vor, nach) {
			// auch mit ungültigen Werten (V-1)
			{
				gemeldet++
				t.Errorf("wirksam anders:\nein: %q\naus: %q", ein, aus)
			}
			continue
		}
		if len(wn) > len(wv) {
			gemeldet++
			t.Errorf("mehr Warnungen danach:\nein: %q\naus: %q\n%v\n%v", ein, aus, wv, wn)
		}
		if zwei := setzeZeilen(aus, nil); zwei != aus {
			gemeldet++
			t.Errorf("nicht idempotent:\nein: %q\naus: %q\nzwei: %q", ein, aus, zwei)
		}
		// Kommentare bleiben alle
		if strings.Count(ein, "# Kommentar") != strings.Count(aus, "# Kommentar") || strings.Count(ein, "; Notiz") != strings.Count(aus, "; Notiz") {
			gemeldet++
			t.Errorf("Kommentar verloren:\nein: %q\naus: %q", ein, aus)
		}
		// Zeilen unbekannter Abschnitte und kaputter Köpfe bleiben
		for _, w := range []string{"[fremd]", "[kaputt", "unsinn", "\n= 3"} {
			if strings.Count(ein, w) != strings.Count(aus, w) {
				gemeldet++
				t.Errorf("%q verloren:\nein: %q\naus: %q", w, ein, aus)
			}
		}
		if strings.HasPrefix(ein, "\xef\xbb\xbf") != strings.HasPrefix(aus, "\xef\xbb\xbf") {
			gemeldet++
			t.Errorf("BOM:\nein: %q\naus: %q", ein, aus)
		}
	}
}

func TestVerifyBeispiele(t *testing.T) {
	for _, f := range []struct {
		ein string
		a   []Aenderung
	}{
		{"[toolbar]\r\nnames = yes\r\n\r\n[toolbar]\r\nnames = no", []Aenderung{{"toolbar", "open-text", "no"}}},
		{"\xef\xbb\xbf[toolbar]\nnames = yes\n\n[toolbar]\nnames = no\n", []Aenderung{{"capture", "cursor", "yes"}}},
		{"[capture]\ndelay = 3\n\n# Werkzeugleiste, von Hand\n[toolbar]\nnames = yes\n\n[toolbar]\nnames = no\n", []Aenderung{{"toolbar", "open-text", "no"}}},
		{"[toolbar]\nnames = yes\n# gehört zu names\n\n[toolbar]\nnames = no\n", nil},
		{"[toolbar]\nnames = yes\n[fremd]\nx = 1\n[toolbar]\nnames = no\n\n\n", []Aenderung{{"toolbar", "names", "yes"}, {"toolbar", "open-text", "no"}}},
		{"[capture]\ndelay = 3\n[kaputt\ndelay = 5\n[capture]\ndelay = 7\n", nil},
	} {
		aus := setzeZeilen(f.ein, f.a)
		t.Logf("\nein: %q\naus: %q", f.ein, aus)
		// Soll: geändert ist genau, was f.a setzt; alles übrige liest der Leser wie vorher, ohne neue Warnungen
		// (Kritik orch3 K-1: vorher nur geloggt).
		vor, wv := Parse("", f.ein)
		nach, wn := Parse("", aus)
		gesetzt := map[string]string{}
		for _, ae := range f.a {
			gesetzt[ae.Abschnitt+"."+ae.Schluessel] = ae.Wert
		}
		wvor := map[string]string{}
		for _, w := range Werte(vor) {
			wvor[w.Abschnitt+"."+w.Schluessel] = w.Wert
		}
		for _, w := range Werte(nach) {
			k := w.Abschnitt + "." + w.Schluessel
			soll, ok := gesetzt[k]
			if !ok {
				soll = wvor[k]
			}
			if w.Wert != soll {
				t.Errorf("%q: %s = %q nach dem Schreiben, Soll %q", f.ein, k, w.Wert, soll)
			}
		}
		if len(wn) > len(wv) {
			t.Errorf("%q: mehr Warnungen danach: %v", f.ein, wn)
		}
	}
}

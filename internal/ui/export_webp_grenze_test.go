// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"context"
	"errors"
	"image"
	"testing"

	"gioui.org/io/key"

	"github.com/Andiministrator/schnapp/internal/export"
	"github.com/Andiministrator/schnapp/internal/portal"
)

// Kritik A-5 zum Abschluss Sprint 15: Liegt das gerenderte Bild über der WebP-Grenze, bieten Export- und Web-Tafel
// „Export…“ bei WebP nicht an (sonst scheitert es erst nach dem Dateidialog); andere Formate bleiben bereit.
func TestTafelnWebPUeberGrenzeNichtBereit(t *testing.T) {
	gross := &druckVorschau{bild: image.NewNRGBA(image.Rect(0, 0, 4096, 2049))}
	passt := &druckVorschau{bild: image.NewNRGBA(image.Rect(0, 0, 4096, 2048))}

	var ex exportTafel
	ex.v.format, ex.vorlage = export.PNG, gross
	if !ex.bereit() {
		t.Fatal("PNG über der WebP-Grenze nicht bereit")
	}
	ex.v.format = export.WEBP
	if ex.bereit() {
		t.Error("Exporttafel: WebP über der Grenze bereit")
	}
	ex.vorlage = passt
	if !ex.bereit() {
		t.Error("Exporttafel: WebP an der Grenze nicht bereit")
	}

	var w webTafel
	w.v.format, w.vorlage = webWebPLos, gross
	if w.bereit() {
		t.Error("Web-Tafel: WebP über der Grenze bereit")
	}
	w.vorlage = passt
	if !w.bereit() {
		t.Error("Web-Tafel: WebP an der Grenze nicht bereit")
	}
	w.v.format, w.vorlage = webGIF, gross
	w.wText = "256"
	if !w.bereit() && w.wGueltig() {
		t.Error("Web-Tafel: GIF über der WebP-Grenze nicht bereit")
	}
}

// Verify V-1 zum Abschluss Sprint 15 (F-1583): Wechselt die Web-Tafel bei einem Bild über der WebP-Grenze auf WebP,
// kodiert sie trotzdem und zeigt rechts die Meldung des Kodierers, nicht weiter das Ergebnis des vorigen Formats;
// „Export…“ bleibt grau.
func TestWebTafelUeberWebPGrenzeMeldet(t *testing.T) {
	l := neuerWebLauf(t, image.Pt(1200, 800), 4096, 2049)
	l.taste("E", key.ModShortcut|key.ModShift|key.ModAlt)
	w := &l.e.web
	if !w.offen {
		t.Fatal("Web-Tafel nicht offen")
	}
	warteWeb(t, l) // JPEG kodiert
	jpeg := w.letztes
	w.setzeFormat(webWebPLos)
	warteWebLang(t, l, "WebP über der Grenze", func() bool { return w.letztes != jpeg && !w.veraltet() && !w.laeuft })
	if !errors.Is(w.letztes.err, export.ErrWebPZuGross) {
		t.Errorf("rechts kein Hinweis auf die WebP-Grenze: err %v", w.letztes.err)
	}
	if w.bereit() {
		t.Error("„Export…“ bereit über der WebP-Grenze")
	}
	// Sitzungs-QA Q-1 (F-1588): Weder Enter noch der Weg des Knopfs öffnen den Dateidialog; die Tafel bleibt offen.
	n := 0
	alt := exportDialog
	exportDialog = func(context.Context, portal.Anfrage) (portal.Ergebnis, error) {
		n++
		return portal.Ergebnis{}, portal.ErrAbgebrochen
	}
	t.Cleanup(func() { exportDialog = alt })
	w.fokusAuf(wzExportieren)
	l.taste(key.NameReturn, 0)
	l.e.webTafelExportieren(l.gtx())
	l.setle()
	if n != 0 || !w.offen {
		t.Errorf("über der WebP-Grenze: %d Dateidialoge, Tafel offen %v", n, w.offen)
	}
}

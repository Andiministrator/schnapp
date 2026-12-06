// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"image"
	"testing"

	"github.com/Andiministrator/schnapp/internal/export"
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

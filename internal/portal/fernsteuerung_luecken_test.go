// SPDX-License-Identifier: GPL-3.0-or-later

package portal

// Restliche Testlücken der Fernsteuerung (F-1595, Kritik B-8 zu Sprint 16): Mutanten KF4, KF6 und KF7.

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// KF4: Scheitert das Ersetzen der Token-Datei, bleibt keine Zwischendatei liegen. Das Ziel ist hier ein Ordner mit
// Inhalt, den rename nicht ersetzen kann.
func TestFernTokenKeineZwischendateiNachFehler(t *testing.T) {
	ordner := t.TempDir()
	pfad := filepath.Join(ordner, "remote-desktop-token")
	if err := os.MkdirAll(filepath.Join(pfad, "belegt"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := SchreibeFernToken(pfad, "neu"); err == nil {
		t.Fatal("Schreiben über einen Ordner gelang")
	}
	eintraege, err := os.ReadDir(ordner)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range eintraege {
		if strings.HasPrefix(e.Name(), ".remote-desktop-token-") {
			t.Errorf("Zwischendatei %s blieb liegen", e.Name())
		}
	}
}

// KF6, KF7: Auf einem Bus ohne Portal-Dienst melden der Start (Anfrage mit Antwort) und Rollen und Bewegen (Aufruf ohne
// Antwort) ErrKeinPortal, damit der Ablauf auf Weg a ausweichen kann (ADR-0073 Punkt 3) statt mit einem Busfehler zu
// enden.
func TestFernsteuerungOhnePortalDienst(t *testing.T) {
	eigenerBus(t)
	d, err := Neu()
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	ctx, ende := context.WithTimeout(context.Background(), 10*time.Second)
	defer ende()
	if _, err := d.FernsteuerungStarten(ctx, ""); !errors.Is(err, ErrKeinPortal) {
		t.Errorf("Start: %v, erwartet ErrKeinPortal", err)
	}
	f := &Fernsteuerung{d: d, sitzung: busSitzung}
	if err := f.Rolle(ctx, 1); !errors.Is(err, ErrKeinPortal) {
		t.Errorf("Rolle: %v, erwartet ErrKeinPortal", err)
	}
	if err := f.Bewege(ctx, 1, 1); !errors.Is(err, ErrKeinPortal) {
		t.Errorf("Bewege: %v, erwartet ErrKeinPortal", err)
	}
}

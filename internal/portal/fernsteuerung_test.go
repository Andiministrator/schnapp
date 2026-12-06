// SPDX-License-Identifier: GPL-3.0-or-later

package portal

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"

	"github.com/godbus/dbus/v5"
)

const testSitzung = dbus.ObjectPath("/org/freedesktop/portal/desktop/session/1_42/tok_1")

// fernAttrappe antwortet auf alle drei Schritte mit Erfolg; start sind die Ergebnisse von Start.
func fernAttrappe(start map[string]dbus.Variant) *attrappe {
	return &attrappe{name: ":1.42", fernAntworten: map[string]*Antwort{
		"CreateSession": {Code: 0, Ergebnisse: map[string]dbus.Variant{"session_handle": dbus.MakeVariant(string(testSitzung))}},
		"SelectDevices": {Code: 0, Ergebnisse: map[string]dbus.Variant{}},
		"Start":         {Code: 0, Ergebnisse: start},
	}}
}

// Gelungener Start: nur der Zeiger, Freigabe bis zum Widerruf, das alte Token geht mit, das neue kommt zurück; Rollen
// und Bewegen gehen an die Sitzung mit den richtigen Typen.
func TestFernsteuerungStarten(t *testing.T) {
	a := fernAttrappe(map[string]dbus.Variant{"devices": dbus.MakeVariant(uint32(2)), "restore_token": dbus.MakeVariant("neu-1")})
	d := neuerDialog(a)
	f, err := d.FernsteuerungStarten(mitFrist(t), "alt-1")
	if err != nil {
		t.Fatal(err)
	}
	if f.Token != "neu-1" {
		t.Errorf("Token %q", f.Token)
	}
	wahl := a.fernArgs["SelectDevices"]
	if len(wahl) != 2 || wahl[0] != testSitzung {
		t.Fatalf("SelectDevices-Argumente %v", wahl)
	}
	opt := wahl[1].(map[string]dbus.Variant)
	if opt["types"].Value() != uint32(2) || opt["persist_mode"].Value() != uint32(2) || opt["restore_token"].Value() != "alt-1" {
		t.Errorf("SelectDevices-Optionen %v", opt)
	}
	if st := a.fernArgs["Start"]; len(st) != 3 || st[0] != testSitzung || st[1] != "" {
		t.Errorf("Start-Argumente %v", st)
	}
	if err := f.Bewege(mitFrist(t), 12.5, -3); err != nil {
		t.Fatal(err)
	}
	if err := f.Rolle(mitFrist(t), 3); err != nil {
		t.Fatal(err)
	}
	want := []string{fernSchnittstelle + ".NotifyPointerMotion", fernSchnittstelle + ".NotifyPointerAxisDiscrete"}
	if !reflect.DeepEqual(a.gesendet, want) {
		t.Fatalf("gesendet %v", a.gesendet)
	}
	if g := a.gesendetArgs[0]; g[0] != testSitzung || g[2] != 12.5 || g[3] != -3.0 {
		t.Errorf("Bewege %v", g)
	}
	if g := a.gesendetArgs[1]; g[0] != testSitzung || g[2] != uint32(0) || g[3] != int32(3) {
		t.Errorf("Rolle %v", g)
	}
	if len(a.sitzungZu) != 0 {
		t.Errorf("Sitzung vorzeitig geschlossen: %v", a.sitzungZu)
	}
	f.Schliesse()
	if !reflect.DeepEqual(a.sitzungZu, []dbus.ObjectPath{testSitzung}) {
		t.Errorf("geschlossen %v", a.sitzungZu)
	}
}

// Ohne gespeichertes Token geht kein restore_token mit.
func TestFernsteuerungOhneToken(t *testing.T) {
	a := fernAttrappe(map[string]dbus.Variant{"devices": dbus.MakeVariant(uint32(2))})
	f, err := neuerDialog(a).FernsteuerungStarten(mitFrist(t), "")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := a.fernArgs["SelectDevices"][1].(map[string]dbus.Variant)["restore_token"]; ok {
		t.Error("restore_token ohne Token gesendet")
	}
	if f.Token != "" {
		t.Errorf("Token %q ohne Angabe des Portals", f.Token)
	}
}

// Ablehnen im Dialog: ErrAbgebrochen, die Sitzung wird geschlossen. Kein Zeiger in der Freigabe: ErrKeinZeiger,
// ebenfalls geschlossen. Ohne session_handle: Fehler, nichts zu schließen.
func TestFernsteuerungFehler(t *testing.T) {
	a := fernAttrappe(nil)
	a.fernAntworten["Start"] = &Antwort{Code: 1}
	if _, err := neuerDialog(a).FernsteuerungStarten(mitFrist(t), ""); !errors.Is(err, ErrAbgebrochen) {
		t.Errorf("abgelehnt: %v", err)
	}
	if !reflect.DeepEqual(a.sitzungZu, []dbus.ObjectPath{testSitzung}) {
		t.Errorf("abgelehnt, geschlossen %v", a.sitzungZu)
	}

	a = fernAttrappe(map[string]dbus.Variant{"devices": dbus.MakeVariant(uint32(1))})
	if _, err := neuerDialog(a).FernsteuerungStarten(mitFrist(t), ""); !errors.Is(err, ErrKeinZeiger) || !strings.HasPrefix(err.Error(), "portal: ") {
		t.Errorf("nur Tastatur: %v", err)
	}
	if len(a.sitzungZu) != 1 {
		t.Errorf("nur Tastatur, geschlossen %v", a.sitzungZu)
	}

	a = fernAttrappe(map[string]dbus.Variant{})
	if _, err := neuerDialog(a).FernsteuerungStarten(mitFrist(t), ""); !errors.Is(err, ErrKeinZeiger) {
		t.Errorf("ohne devices: %v", err)
	}

	// Kritik B-4: Zeiger und Tastatur (3) wird abgelehnt und geschlossen, das Token nicht übernommen.
	a = fernAttrappe(map[string]dbus.Variant{"devices": dbus.MakeVariant(uint32(3)), "restore_token": dbus.MakeVariant("breit")})
	if f, err := neuerDialog(a).FernsteuerungStarten(mitFrist(t), ""); !errors.Is(err, ErrZuVielFreigabe) || f != nil || len(a.sitzungZu) != 1 {
		t.Errorf("Zeiger und Tastatur: %v, %v, geschlossen %v", f, err, a.sitzungZu)
	}

	a = fernAttrappe(nil)
	a.fernAntworten["SelectDevices"] = &Antwort{Code: 2}
	if _, err := neuerDialog(a).FernsteuerungStarten(mitFrist(t), ""); !errors.Is(err, ErrAntwort) || len(a.sitzungZu) != 1 {
		t.Errorf("SelectDevices Code 2: %v, geschlossen %v", err, a.sitzungZu)
	}

	a = fernAttrappe(nil)
	a.fernAntworten["CreateSession"] = &Antwort{Code: 0, Ergebnisse: map[string]dbus.Variant{}}
	if _, err := neuerDialog(a).FernsteuerungStarten(mitFrist(t), ""); !errors.Is(err, ErrAntwort) || len(a.sitzungZu) != 0 {
		t.Errorf("ohne session_handle: %v, geschlossen %v", err, a.sitzungZu)
	}
	if _, ok := a.fernArgs["SelectDevices"]; ok {
		t.Error("ohne session_handle trotzdem SelectDevices")
	}

	a = fernAttrappe(nil)
	a.fernFehler = map[string]error{"CreateSession": ErrKeinPortal}
	if _, err := neuerDialog(a).FernsteuerungStarten(mitFrist(t), ""); !errors.Is(err, ErrKeinPortal) {
		t.Errorf("ohne Portal: %v", err)
	}
}

// session_handle als Objektpfad statt als Zeichenkette wird ebenfalls angenommen.
func TestFernsteuerungSitzungAlsObjektpfad(t *testing.T) {
	a := fernAttrappe(map[string]dbus.Variant{"devices": dbus.MakeVariant(uint32(2))})
	a.fernAntworten["CreateSession"] = &Antwort{Code: 0, Ergebnisse: map[string]dbus.Variant{"session_handle": dbus.MakeVariant(testSitzung)}}
	if _, err := neuerDialog(a).FernsteuerungStarten(mitFrist(t), ""); err != nil {
		t.Fatal(err)
	}
	if a.fernArgs["Start"][0] != testSitzung {
		t.Errorf("Start mit %v", a.fernArgs["Start"][0])
	}
}

// Token-Ablage: Pfad nach XDG_STATE_HOME, Rechte 0600/0700, Überschreiben, Ablehnung kaputter Dateien.
func TestFernToken(t *testing.T) {
	basis := t.TempDir()
	t.Setenv("XDG_STATE_HOME", basis)
	pfad, err := FernTokenPfad()
	if err != nil || pfad != filepath.Join(basis, "schnapp", "remote-desktop-token") {
		t.Fatalf("%q, %v", pfad, err)
	}
	if LiesFernToken(pfad) != "" {
		t.Error("Token ohne Datei")
	}
	if err := SchreibeFernToken(pfad, "abc-123"); err != nil {
		t.Fatal(err)
	}
	if got := LiesFernToken(pfad); got != "abc-123" {
		t.Errorf("gelesen %q", got)
	}
	fi, _ := os.Stat(pfad)
	oi, _ := os.Stat(filepath.Dir(pfad))
	if fi.Mode().Perm() != 0o600 || oi.Mode().Perm() != 0o700 {
		t.Errorf("Rechte Datei %v, Ordner %v", fi.Mode().Perm(), oi.Mode().Perm())
	}
	if err := SchreibeFernToken(pfad, "zweites"); err != nil || LiesFernToken(pfad) != "zweites" {
		t.Errorf("überschreiben: %v, %q", err, LiesFernToken(pfad))
	}
	eintraege, _ := os.ReadDir(filepath.Dir(pfad))
	if len(eintraege) != 1 {
		t.Errorf("Zwischendatei liegt noch: %v", eintraege)
	}
	if err := SchreibeFernToken(pfad, "a\nb"); err == nil || LiesFernToken(pfad) != "zweites" {
		t.Errorf("Zeilenumbruch angenommen: %v", err)
	}
	if err := SchreibeFernToken(pfad, strings.Repeat("x", maxTokenLaenge+1)); err == nil {
		t.Error("zu langes Token angenommen")
	}
	// Zu lange oder nicht reguläre Dateien gelten als kein Token.
	if err := os.WriteFile(pfad, []byte(strings.Repeat("y", maxTokenLaenge+1)), 0o600); err != nil {
		t.Fatal(err)
	}
	if LiesFernToken(pfad) != "" {
		t.Error("zu lange Datei gelesen")
	}
	anders := filepath.Join(basis, "anders")
	if err := os.WriteFile(anders, []byte("fremd"), 0o600); err != nil {
		t.Fatal(err)
	}
	verweis := filepath.Join(basis, "verweis")
	if err := os.Symlink(anders, verweis); err != nil {
		t.Fatal(err)
	}
	if LiesFernToken(verweis) != "" {
		t.Error("Token über einen Verweis gelesen")
	}
	// Ohne XDG_STATE_HOME (oder relativ): ~/.local/state.
	heim := t.TempDir()
	t.Setenv("HOME", heim)
	t.Setenv("XDG_STATE_HOME", "relativ")
	if p, err := FernTokenPfad(); err != nil || p != filepath.Join(heim, ".local", "state", "schnapp", "remote-desktop-token") {
		t.Errorf("Rückfall %q, %v", p, err)
	}
}

// Kritik B-8: Fehler beim Bewegen und Rollen kommen beim Aufrufer an (eine widerrufene Sitzung beendet die Aufnahme).
func TestFernsteuerungSendeFehler(t *testing.T) {
	a := fernAttrappe(map[string]dbus.Variant{"devices": dbus.MakeVariant(uint32(2))})
	f, err := neuerDialog(a).FernsteuerungStarten(mitFrist(t), "")
	if err != nil {
		t.Fatal(err)
	}
	weg := errors.New("Sitzung widerrufen")
	a.fernFehler = map[string]error{"NotifyPointerAxisDiscrete": weg, "NotifyPointerMotion": weg}
	if err := f.Rolle(mitFrist(t), 1); !errors.Is(err, weg) || !strings.HasPrefix(err.Error(), "portal: ") {
		t.Errorf("Rolle: %v", err)
	}
	if err := f.Bewege(mitFrist(t), 1, 1); !errors.Is(err, weg) {
		t.Errorf("Bewege: %v", err)
	}
}

// Kritik B-8: Ein leeres Token leert die Datei; ein Zeilenende am Schluss gehört nicht zum Token.
func TestFernTokenLeerUndZeilenende(t *testing.T) {
	pfad := filepath.Join(t.TempDir(), "schnapp", "remote-desktop-token")
	if err := SchreibeFernToken(pfad, "abc"); err != nil {
		t.Fatal(err)
	}
	if err := SchreibeFernToken(pfad, ""); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(pfad); len(b) != 0 || LiesFernToken(pfad) != "" {
		t.Errorf("leeres Token: Datei %q", b)
	}
	if err := os.WriteFile(pfad, []byte("def-4\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := LiesFernToken(pfad); got != "def-4" {
		t.Errorf("mit Zeilenende gelesen %q", got)
	}
	// Ein FIFO statt der Datei blockiert nicht und gilt als kein Token (O_NONBLOCK, reguläre Datei verlangt).
	fifo := filepath.Join(t.TempDir(), "fifo")
	if err := syscall.Mkfifo(fifo, 0o600); err != nil {
		t.Fatal(err)
	}
	if got := LiesFernToken(fifo); got != "" {
		t.Errorf("FIFO gelesen %q", got)
	}
}

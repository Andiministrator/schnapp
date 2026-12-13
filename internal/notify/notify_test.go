// SPDX-License-Identifier: GPL-3.0-or-later

package notify

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Andiministrator/schnapp/internal/appid"
	"github.com/godbus/dbus/v5"
)

// mitAttrappe setzt f für Notify ein; andere Methoden scheitern im Test.
func mitAttrappe(t *testing.T, f func(ctx context.Context, args []any) ([]any, error)) {
	t.Helper()
	alt := rufe
	rufe = func(ctx context.Context, m string, args []any) ([]any, error) {
		if m == faehigkeiten { // schicke fragt nach body-markup; die Attrappe kann nichts
			return []any{[]string{}}, nil
		}
		if m != methode {
			t.Errorf("unerwartete Methode %s", m)
			return nil, errors.New("unerwartet")
		}
		return f(ctx, args)
	}
	t.Cleanup(func() { rufe = alt })
}

func TestZeigeSchicktTitelUndText(t *testing.T) {
	var gesehen []any
	mitAttrappe(t, func(_ context.Context, args []any) ([]any, error) {
		gesehen = args
		return []any{uint32(42)}, nil
	})
	if id, err := Zeige(context.Background(), "Titel", "Text"); err != nil || id != 42 {
		t.Fatalf("Kennung %d, Fehler %v", id, err)
	}
	if len(gesehen) != 8 || gesehen[0] != "Schnapp" || gesehen[3] != "Titel" || gesehen[4] != "Text" {
		t.Errorf("Argumente: %v", gesehen)
	}
	if _, ok := gesehen[1].(uint32); !ok {
		t.Errorf("replaces_id muss uint32 sein: %T", gesehen[1])
	}
	if _, ok := gesehen[7].(int32); !ok {
		t.Errorf("expire_timeout muss int32 sein: %T", gesehen[7])
	}
	// Dringlichkeit critical (Byte 2): auch bei „Nicht stören“ sichtbar (ADR-0030 Nachtrag 4 Punkt 8, F-466).
	hints, ok := gesehen[6].(map[string]dbus.Variant)
	if !ok {
		t.Fatalf("hints: %T", gesehen[6])
	}
	if u, ok := hints["urgency"].Value().(byte); !ok || u != 2 {
		t.Errorf("urgency %v, erwartet byte 2 (critical)", hints["urgency"])
	}
}

// TestZeigeMeldetJedenFehler: Fehler des Busses, keine Antwort, falscher Typ und Kennung 0 gelten als gescheitert
// (die Aufnahme darf dann nicht weitergehen).
func TestZeigeMeldetJedenFehler(t *testing.T) {
	for name, antwort := range map[string]func() ([]any, error){
		"Busfehler":    func() ([]any, error) { return nil, errors.New("kein Dienst") },
		"leer":         func() ([]any, error) { return nil, nil },
		"falscher Typ": func() ([]any, error) { return []any{"x"}, nil },
		"Kennung 0":    func() ([]any, error) { return []any{uint32(0)}, nil },
	} {
		mitAttrappe(t, func(context.Context, []any) ([]any, error) { return antwort() })
		_, err := Zeige(context.Background(), "a", "b")
		if err == nil {
			t.Errorf("%s: kein Fehler", name)
			continue
		}
		if !strings.HasPrefix(err.Error(), "notify: ") {
			t.Errorf("%s: ohne Präfix: %v", name, err)
		}
	}
}

// TestZeigeHatFrist: Der Aufruf bekommt einen Kontext mit Frist.
func TestZeigeHatFrist(t *testing.T) {
	mitAttrappe(t, func(ctx context.Context, _ []any) ([]any, error) {
		if _, ok := ctx.Deadline(); !ok {
			t.Error("Kontext ohne Frist")
		}
		return []any{uint32(1)}, nil
	})
	if _, err := Zeige(context.Background(), "a", "b"); err != nil {
		t.Fatal(err)
	}
}

// TestSchliesseRuftCloseNotification (F-490): Schliesse schickt CloseNotification mit der Kennung, mit Frist; ein
// Fehler des Busses kommt mit Präfix zurück.
func TestSchliesseRuftCloseNotification(t *testing.T) {
	alt := rufe
	t.Cleanup(func() { rufe = alt })
	var m string
	var args []any
	rufe = func(ctx context.Context, methode string, a []any) ([]any, error) {
		if _, ok := ctx.Deadline(); !ok {
			t.Error("Kontext ohne Frist")
		}
		m, args = methode, a
		return nil, nil
	}
	if err := Schliesse(context.Background(), 42); err != nil {
		t.Fatal(err)
	}
	if m != "org.freedesktop.Notifications.CloseNotification" || len(args) != 1 || args[0] != uint32(42) {
		t.Errorf("Aufruf %s %v", m, args)
	}
	rufe = func(context.Context, string, []any) ([]any, error) { return nil, errors.New("kein Dienst") }
	if err := Schliesse(context.Background(), 42); err == nil || !strings.HasPrefix(err.Error(), "notify: ") {
		t.Errorf("Busfehler: %v", err)
	}
}

// ADR-0042: Ersetze schickt die Kennung des ersetzten Hinweises, Dringlichkeit normal und eine kurze Anzeigedauer.
func TestErsetzeSchicktKennungUndNormal(t *testing.T) {
	var gesehen []any
	mitAttrappe(t, func(_ context.Context, args []any) ([]any, error) {
		gesehen = args
		return []any{uint32(9)}, nil
	})
	if id, err := Ersetze(context.Background(), 5, "Titel", "noch 3"); err != nil || id != 9 {
		t.Fatalf("Kennung %d, Fehler %v", id, err)
	}
	if gesehen[1] != uint32(5) || gesehen[4] != "noch 3" || gesehen[7] != kurz {
		t.Errorf("Argumente %v", gesehen)
	}
	if h, ok := gesehen[6].(map[string]dbus.Variant); !ok || h["urgency"].Value() != byte(1) {
		t.Errorf("Hinweise %v", gesehen[6])
	}
}

// ADR-0042 Nachtrag 2: ErsetzeMitAktion schickt den Knopf als Paar aus Kennung und Beschriftung, sonst wie Ersetze;
// Ersetze selbst schickt keine Aktion.
func TestErsetzeMitAktion(t *testing.T) {
	var gesehen []any
	mitAttrappe(t, func(_ context.Context, args []any) ([]any, error) {
		gesehen = args
		return []any{uint32(4)}, nil
	})
	if id, err := ErsetzeMitAktion(context.Background(), 3, "T", "noch 2", "cancel", "Abbrechen"); err != nil || id != 4 {
		t.Fatalf("Kennung %d, Fehler %v", id, err)
	}
	if a, ok := gesehen[5].([]string); !ok || len(a) != 2 || a[0] != "cancel" || a[1] != "Abbrechen" {
		t.Errorf("Aktionen %v", gesehen[5])
	}
	if gesehen[1] != uint32(3) || gesehen[7] != kurz {
		t.Errorf("Argumente %v", gesehen)
	}
	if _, err := Ersetze(context.Background(), 3, "T", "x"); err != nil {
		t.Fatal(err)
	}
	if a, ok := gesehen[5].([]string); !ok || len(a) != 0 {
		t.Errorf("Ersetze mit Aktionen %v", gesehen[5])
	}
}

// ADR-0079 Nachtrag 1 Punkt 3: Frage zeigt einen neuen Hinweis ohne Ablaufzeit (0) mit allen Knöpfen.
func TestFrage(t *testing.T) {
	var gesehen []any
	mitAttrappe(t, func(_ context.Context, args []any) ([]any, error) {
		gesehen = args
		return []any{uint32(9)}, nil
	})
	id, err := Frage(context.Background(), "T", "Text", "delete", "Löschen", "keep", "Behalten")
	if err != nil || id != 9 {
		t.Fatalf("Kennung %d, Fehler %v", id, err)
	}
	if a, ok := gesehen[5].([]string); !ok || len(a) != 4 || a[0] != "delete" || a[3] != "Behalten" {
		t.Errorf("Aktionen %v", gesehen[5])
	}
	if gesehen[1] != uint32(0) || gesehen[7] != int32(0) || gesehen[3] != "T" || gesehen[4] != "Text" {
		t.Errorf("Argumente %v", gesehen)
	}
	if h := gesehen[6].(map[string]dbus.Variant); h["urgency"].Value() != byte(1) {
		t.Errorf("Dringlichkeit %v, erwartet normal", h["urgency"])
	}
}

// F-1689: ZeigeBleibend ist Zeige ohne Ablaufzeit (0), ohne Knöpfe, Dringlichkeit kritisch wie Zeige.
func TestZeigeBleibend(t *testing.T) {
	var gesehen []any
	mitAttrappe(t, func(_ context.Context, args []any) ([]any, error) {
		gesehen = args
		return []any{uint32(4)}, nil
	})
	id, err := ZeigeBleibend(context.Background(), "T", "Text")
	if err != nil || id != 4 {
		t.Fatalf("Kennung %d, Fehler %v", id, err)
	}
	if a, ok := gesehen[5].([]string); !ok || len(a) != 0 {
		t.Errorf("Aktionen %v", gesehen[5])
	}
	if gesehen[1] != uint32(0) || gesehen[7] != int32(0) || gesehen[3] != "T" || gesehen[4] != "Text" {
		t.Errorf("Argumente %v", gesehen)
	}
	if h := gesehen[6].(map[string]dbus.Variant); h["urgency"].Value() != byte(2) {
		t.Errorf("Dringlichkeit %v, erwartet kritisch", h["urgency"])
	}
}

// F-1707: ErsetzeBleibend schickt die Kennung des ersetzten Hinweises, keine Knöpfe, Ablaufzeit 0, Dringlichkeit normal.
func TestErsetzeBleibend(t *testing.T) {
	var gesehen []any
	mitAttrappe(t, func(_ context.Context, args []any) ([]any, error) {
		gesehen = args
		return []any{uint32(8)}, nil
	})
	id, err := ErsetzeBleibend(context.Background(), 7, "T", "Text")
	if err != nil || id != 8 {
		t.Fatalf("Kennung %d, Fehler %v", id, err)
	}
	if a, ok := gesehen[5].([]string); !ok || len(a) != 0 {
		t.Errorf("Aktionen %v", gesehen[5])
	}
	if gesehen[1] != uint32(7) || gesehen[7] != int32(0) || gesehen[3] != "T" || gesehen[4] != "Text" {
		t.Errorf("Argumente %v", gesehen)
	}
	if h := gesehen[6].(map[string]dbus.Variant); h["urgency"].Value() != byte(1) {
		t.Errorf("Dringlichkeit %v, erwartet normal", h["urgency"])
	}
}

// ADR-0042 Nachtrag 2: Nur ActionInvoked mit Kennung und Schlüssel zählt.
func TestAktionAus(t *testing.T) {
	gut := &dbus.Signal{Name: dienst + ".ActionInvoked", Body: []any{uint32(7), "cancel"}}
	if a, ok := aktionAus(gut); !ok || a != (Aktion{ID: 7, Schluessel: "cancel"}) {
		t.Errorf("gut: %v %v", a, ok)
	}
	zu := &dbus.Signal{Name: dienst + ".NotificationClosed", Body: []any{uint32(7), uint32(2)}}
	if a, ok := aktionAus(zu); !ok || a != (Aktion{ID: 7, Geschlossen: true, Grund: GrundVomNutzer}) {
		t.Errorf("geschlossen: %v %v", a, ok)
	}
	// F-1689: Der Grund kommt unverändert an, auch 1 und 3.
	for _, g := range []uint32{GrundAbgelaufen, GrundZurueckgenommen} {
		zu := &dbus.Signal{Name: dienst + ".NotificationClosed", Body: []any{uint32(7), g}}
		if a, ok := aktionAus(zu); !ok || a.Grund != g {
			t.Errorf("Grund %d: %v %v", g, a, ok)
		}
	}
	for name, sig := range map[string]*dbus.Signal{
		"nil":             nil,
		"Closed mit Text": {Name: dienst + ".NotificationClosed", Body: []any{uint32(7), "cancel"}},
		"anderes":         {Name: dienst + ".Irgendwas", Body: []any{uint32(7), "cancel"}},
		"kurz":            {Name: dienst + ".ActionInvoked", Body: []any{uint32(7)}},
		"falscher Typ":    {Name: dienst + ".ActionInvoked", Body: []any{int32(7), "cancel"}},
	} {
		if _, ok := aktionAus(sig); ok {
			t.Errorf("%s angenommen", name)
		}
	}
}

// Aktionen reicht das Abonnement durch und liefert seinen Kanal; ein Fehler kommt mit Paketpräfix zurück.
func TestAktionenAbonniert(t *testing.T) {
	alt := abonniere
	t.Cleanup(func() { abonniere = alt })
	var aufbau time.Duration
	abonniere = func(_ context.Context, a time.Duration, aus chan<- Aktion) error {
		aufbau = a
		aus <- Aktion{ID: 1, Schluessel: "cancel"}
		return nil
	}
	k, err := Aktionen(context.Background(), 700*time.Millisecond)
	if aufbau != 700*time.Millisecond {
		t.Errorf("Aufbaufrist %v", aufbau)
	}
	if err != nil || (<-k) != (Aktion{ID: 1, Schluessel: "cancel"}) {
		t.Errorf("Fehler %v", err)
	}
	abonniere = func(context.Context, time.Duration, chan<- Aktion) error { return errors.New("kein Bus") }
	if _, err := Aktionen(context.Background(), time.Second); err == nil || err.Error() != "notify: kein Bus" {
		t.Errorf("Fehler %v", err)
	}
}

// F-1672: KannKnoepfe fragt GetCapabilities und sagt ja nur mit „actions“; Fehler und unerwartete Antworten sind nein.
func TestKannKnoepfe(t *testing.T) {
	alt := rufe
	t.Cleanup(func() { rufe = alt })
	for _, f := range []struct {
		name string
		body []any
		err  error
		will bool
	}{
		{"mit actions", []any{[]string{"body", "actions", "persistence"}}, nil, true},
		{"ohne actions", []any{[]string{"body", "persistence"}}, nil, false},
		{"leer", []any{}, nil, false},
		{"falscher Typ", []any{"actions"}, nil, false},
		{"Fehler", nil, errors.New("kein Dienst"), false},
	} {
		var gerufen string
		rufe = func(_ context.Context, m string, _ []any) ([]any, error) {
			gerufen = m
			return f.body, f.err
		}
		ok, err := KannKnoepfe(context.Background())
		if ok != f.will || gerufen != "org.freedesktop.Notifications.GetCapabilities" {
			t.Errorf("%s: %v (%v), gerufen %q", f.name, ok, err, gerufen)
		}
		if (f.err != nil || len(f.body) != 1) && err == nil {
			t.Errorf("%s: kein Fehler gemeldet", f.name)
		}
	}
}

// Kritik 11.12. K-6: Liest der Dienst Markup, gehen &, < und > maskiert hinaus; sonst unverändert.
func TestTextMaskiertBeiMarkup(t *testing.T) {
	alt := rufe
	t.Cleanup(func() { rufe = alt })
	for _, f := range []struct {
		faehig []string
		soll   string
	}{
		{[]string{"actions", "body-markup"}, "Cannot open &lt;a href=\"x\"&gt;R&amp;D&lt;/a&gt;.png"},
		{[]string{"actions"}, "Cannot open <a href=\"x\">R&D</a>.png"},
	} {
		var text any
		rufe = func(_ context.Context, m string, args []any) ([]any, error) {
			if m == faehigkeiten {
				return []any{f.faehig}, nil
			}
			text = args[4]
			return []any{uint32(7)}, nil
		}
		if _, err := Zeige(context.Background(), "Schnapp", "Cannot open <a href=\"x\">R&D</a>.png"); err != nil {
			t.Fatal(err)
		}
		if text != f.soll {
			t.Errorf("Fähigkeiten %v: Text %q, soll %q", f.faehig, text, f.soll)
		}
	}
}

// F-1832, F-1836: Symbol (app_icon) und desktop-entry des Hinweises sind appid.Kennung, nativ wie im Flatpak.
func TestHinweisNenntKennung(t *testing.T) {
	alt := appid.Kennung
	t.Cleanup(func() { appid.Kennung = alt })
	for _, kennung := range []string{appid.Nativ, "io.github.andiministrator.Schnapp"} {
		appid.Kennung = kennung
		var args []any
		mitAttrappe(t, func(_ context.Context, a []any) ([]any, error) {
			args = a
			return []any{uint32(1)}, nil
		})
		if _, err := Zeige(context.Background(), "a", "b"); err != nil {
			t.Fatal(err)
		}
		if len(args) != 8 || args[2] != kennung {
			t.Fatalf("app_icon bei Kennung %q: %v", kennung, args)
		}
		hints, ok := args[6].(map[string]dbus.Variant)
		if !ok || hints["desktop-entry"].Value() != kennung {
			t.Errorf("desktop-entry bei Kennung %q: %v", kennung, args[6])
		}
	}
}

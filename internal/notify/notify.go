// SPDX-License-Identifier: GPL-3.0-or-later

// Package notify zeigt eine Desktop-Benachrichtigung über org.freedesktop.Notifications (Session-Bus). Schnapp braucht
// sie als sichtbaren Hinweis bei jeder Aufnahme über den MCP-Server (ADR-0030 Punkt 8, Nachtrag 2 Punkt 5): Scheitert
// sie, scheitert die Aufnahme. Darum meldet Zeige jeden Fehler, auch eine Antwort ohne Kennung.
package notify

import (
	"context"
	"errors"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/Andiministrator/schnapp/internal/errprefix"
	"github.com/godbus/dbus/v5"
)

const (
	dienst  = "org.freedesktop.Notifications"
	pfad    = "/org/freedesktop/Notifications"
	methode = dienst + ".Notify"
	// schliessen nimmt einen Hinweis zurück (F-490: sonst steht er in der nächsten Aufnahme).
	schliessen = dienst + ".CloseNotification"
	// faehigkeiten fragt, was der Dienst kann (KannKnoepfe).
	faehigkeiten = dienst + ".GetCapabilities"
	// Anzeigedauer in Millisekunden; der Server darf sie verkürzen.
	dauer int32 = 8000
	// frist begrenzt den Aufruf: Ein hängender Benachrichtigungsdienst darf die Aufnahme nicht ewig halten.
	frist = 5 * time.Second
)

// ErrKeineKennung: Der Dienst hat geantwortet, aber ohne gültige Kennung — als gescheitert gewertet.
var ErrKeineKennung = errors.New("notify: Antwort ohne Kennung")

// rufe ist die Naht für Tests: führt die Methode des Dienstes aus und liefert den Antwortkörper. nil = echter
// Session-Bus.
var rufe func(ctx context.Context, methode string, args []any) ([]any, error)

// Zeige schickt eine Benachrichtigung mit Titel und Text und liefert ihre Kennung (für Schliesse). Der Absendername
// ist „Schnapp“, das Symbol `schnapp`.
func Zeige(ctx context.Context, titel, text string) (id uint32, fehler error) {
	defer errprefix.Defer("notify", &fehler)
	// critical: auch bei „Nicht stören“ sichtbar (Plasma-Voreinstellung); der Hinweis ist der einzige sichtbare
	// Rest einer Aufnahme ohne Dialog (ADR-0030 Nachtrag 4 Punkt 8, F-466).
	return schicke(ctx, 0, titel, text, 2, dauer)
}

// ZeigeBleibend ist Zeige ohne Ablaufzeit: Der Hinweis steht, bis der Nutzer ihn schließt oder Schliesse ihn
// zurücknimmt. Für den Hinweis des MCP-Servers auf eine liegen gebliebene Kopie des Portals, den nach 8 s niemand mehr
// sähe (F-1689, ADR-0079 Nachtrag 4). Ein Dienst darf die Ablaufzeit trotzdem selbst wählen.
func ZeigeBleibend(ctx context.Context, titel, text string) (id uint32, fehler error) {
	defer errprefix.Defer("notify", &fehler)
	return schicke(ctx, 0, titel, text, 2, 0)
}

// ErsetzeBleibend zeigt einen Hinweis ohne Knöpfe und ohne Ablaufzeit (Dringlichkeit normal wie Frage); ersetzt 0 legt
// einen neuen an, sonst ersetzt er den mit dieser Kennung (nach der Spezifikation unter derselben Kennung). Der Helfer
// der Portal-Kopie zeigt so „Copy not deleted“ als neue Benachrichtigung (F-1707, ADR-0079 Nachträge 5 und 6).
func ErsetzeBleibend(ctx context.Context, ersetzt uint32, titel, text string) (id uint32, fehler error) {
	defer errprefix.Defer("notify", &fehler)
	return schicke(ctx, ersetzt, titel, text, 1, 0)
}

// Ersetze zeigt einen gewöhnlichen Hinweis (Dringlichkeit normal, 2 s) oder ersetzt den mit der Kennung ersetzt
// (0: neu), etwa für den Countdown vor einer verzögerten Aufnahme (ADR-0042). Liefert die Kennung des Hinweises.
func Ersetze(ctx context.Context, ersetzt uint32, titel, text string) (id uint32, fehler error) {
	defer errprefix.Defer("notify", &fehler)
	return schicke(ctx, ersetzt, titel, text, 1, kurz)
}

// ErsetzeMitAktion ist Ersetze mit einem Knopf am Hinweis: schluessel ist die Kennung der Aktion, die ActionInvoked
// meldet (Aktionen), beschriftung der sichtbare Text (ADR-0042 Nachtrag 2: „Cancel“ am Countdown).
func ErsetzeMitAktion(ctx context.Context, ersetzt uint32, titel, text, schluessel, beschriftung string) (id uint32, fehler error) {
	defer errprefix.Defer("notify", &fehler)
	return schicke(ctx, ersetzt, titel, text, 1, kurz, schluessel, beschriftung)
}

// Frage zeigt einen Hinweis ohne Ablaufzeit mit Knöpfen; aktionen sind Paare aus Schlüssel und Beschriftung, die Klicks
// meldet Aktionen (ADR-0079 Nachtrag 1 Punkt 3: „Delete copy“ und „Keep“ für die Kopie des Portals). Liefert die Kennung.
func Frage(ctx context.Context, titel, text string, aktionen ...string) (id uint32, fehler error) {
	defer errprefix.Defer("notify", &fehler)
	return schicke(ctx, 0, titel, text, 1, 0, aktionen...)
}

// kurz ist die Anzeigedauer eines Hinweises, den Ersetze jede Sekunde erneuert.
const kurz int32 = 2000

// schicke ruft Notify; aktionen sind Paare aus Kennung und Beschriftung (Spezifikation: actions).
func schicke(ctx context.Context, ersetzt uint32, titel, text string, dringlich byte, ms int32, aktionen ...string) (uint32, error) {
	ctx, ende := context.WithTimeout(ctx, frist)
	defer ende()
	if aktionen == nil {
		aktionen = []string{}
	}
	if kannMarkup(ctx) {
		// Der Text ist dann Markup (Notification-Spezifikation, „body-markup“): Ein Dateiname wie „<a href=…>“ oder
		// „R&D“ in einer Meldung würde sonst zum Verweis oder verstümmelt (Kritik 11.12. K-6).
		text = maskiere(text)
	}
	args := []any{"Schnapp", ersetzt, eintrag, titel, text, aktionen, map[string]dbus.Variant{
		"urgency":       dbus.MakeVariant(dringlich),
		"desktop-entry": dbus.MakeVariant(eintrag),
	}, ms}
	body, err := ruf(ctx, methode, args)
	if err != nil {
		return 0, err
	}
	if len(body) != 1 {
		return 0, ErrKeineKennung
	}
	id, ok := body[0].(uint32)
	if !ok || id == 0 {
		return 0, ErrKeineKennung
	}
	return id, nil
}

// kannMarkup meldet, ob der Dienst den Text als Markup liest (Fähigkeit „body-markup“). Ein Fehler der Abfrage gilt als
// nein: Ohne Markup zeigte ein maskierter Text „&amp;“ wörtlich.
func kannMarkup(ctx context.Context) bool {
	body, err := ruf(ctx, faehigkeiten, nil)
	if err != nil || len(body) != 1 {
		return false
	}
	liste, _ := body[0].([]string)
	return slices.Contains(liste, "body-markup")
}

// maskiere ersetzt &, < und > durch ihre Entitäten (der Markup-Teil der Spezifikation ist XML).
func maskiere(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(s)
}

// KannKnoepfe meldet, ob der Dienst Knöpfe an Hinweisen zeigt (Fähigkeit „actions“ in GetCapabilities). Ohne sie
// erscheint eine Frage ohne Knöpfe, und ein Klick schließt sie nur (Kritik Abschluss S19 S-2, F-1672).
// Ein Fehler der Abfrage gilt als nein (Ausfall in Richtung Nichtstun).
func KannKnoepfe(ctx context.Context) (ok bool, fehler error) {
	defer errprefix.Defer("notify", &fehler)
	ctx, ende := context.WithTimeout(ctx, frist)
	defer ende()
	body, err := ruf(ctx, faehigkeiten, nil)
	if err != nil {
		return false, err
	}
	if len(body) != 1 {
		return false, errors.New("Antwort ohne Liste der Fähigkeiten")
	}
	liste, _ := body[0].([]string)
	return slices.Contains(liste, "actions"), nil
}

// Schliesse nimmt den Hinweis mit der Kennung id zurück (CloseNotification). Der MCP-Server ruft es vor der nächsten
// Aufnahme, damit der vorige Hinweis nicht im Bild steht (F-490); ein schon geschlossener Hinweis ist kein Fehler des
// Dienstes.
func Schliesse(ctx context.Context, id uint32) (fehler error) {
	defer errprefix.Defer("notify", &fehler)
	ctx, ende := context.WithTimeout(ctx, frist)
	defer ende()
	_, err := ruf(ctx, schliessen, []any{id})
	return err
}

// Aktion ist ein gemeldeter Klick auf einen Knopf eines Hinweises (Signal ActionInvoked) oder, mit Geschlossen, das
// Ende eines Hinweises (Signal NotificationClosed: abgelaufen, weggeklickt, zurückgenommen); Schluessel ist dann leer
// und Grund sagt, warum (GrundAbgelaufen, GrundVomNutzer, GrundZurueckgenommen; sonst unbestimmt).
type Aktion struct {
	ID          uint32
	Schluessel  string
	Geschlossen bool
	Grund       uint32
}

// Gründe von NotificationClosed (Notification-Spezifikation).
const (
	GrundAbgelaufen      uint32 = 1 // Ablaufzeit vorbei
	GrundVomNutzer       uint32 = 2 // der Nutzer hat ihn geschlossen
	GrundZurueckgenommen uint32 = 3 // CloseNotification
)

// abonniere ist die Naht für Tests: meldet ActionInvoked auf aus, bis ctx endet; der Aufbau hat höchstens aufbau.
// nil = echter Session-Bus.
var abonniere func(ctx context.Context, aufbau time.Duration, aus chan<- Aktion) error

// Aktionen abonniert ActionInvoked des Benachrichtigungsdienstes (ADR-0042 Nachtrag 2) und liefert die Klicks auf
// Knöpfe aller Hinweise; wer nur seine eigenen will, vergleicht die Kennung. Das Abonnement steht, wenn Aktionen ohne
// Fehler zurückkehrt, und lebt, bis ctx endet (danach kommt nichts mehr, der Kanal bleibt offen). aufbau begrenzt nur
// das Anmelden beim Bus, nicht die Lebensdauer (Kritik F-1052: mit der Frist als Lebensdauer kam kein Klick an).
func Aktionen(ctx context.Context, aufbau time.Duration) (aus <-chan Aktion, fehler error) {
	defer errprefix.Defer("notify", &fehler)
	k := make(chan Aktion, 4)
	f := abonniere
	if f == nil {
		f = echtAbonniere
	}
	if err := f(ctx, aufbau, k); err != nil {
		return nil, err
	}
	return k, nil
}

// aufraeumFrist begrenzt das Abmelden der Regel beim Bus (F-1061): Ein hängender Bus hält die Goroutine sonst ewig.
const aufraeumFrist = 2 * time.Second

func echtAbonniere(ctx context.Context, aufbau time.Duration, aus chan<- Aktion) error {
	c, err := dbus.SessionBus()
	if err != nil {
		return err
	}
	// Nur Signale des Benachrichtigungsdienstes: Für gestreute Signale vergleicht der Bus den Absender mit dem Inhaber
	// des Namens (F-1054). Ein an diese Verbindung gerichtetes Signal stellt der Bus aber ohne Regel zu; deshalb
	// vergleicht die Goroutine den Absender selbst mit dem Inhaber (F-1058).
	regel := []dbus.MatchOption{dbus.WithMatchSender(dienst), dbus.WithMatchObjectPath(pfad),
		dbus.WithMatchInterface(dienst)} // ActionInvoked und NotificationClosed (ADR-0079 Nachtrag 2); aktionAus filtert
	abmelden := func() {
		actx, aende := context.WithTimeout(context.Background(), aufraeumFrist)
		_ = c.RemoveMatchSignalContext(actx, regel...)
		aende()
	}
	fctx, ende := context.WithTimeout(ctx, aufbau)
	defer ende()
	if err := c.AddMatchSignalContext(fctx, regel...); err != nil { // kehrt erst zurück, wenn der Bus die Regel kennt
		abmelden() // die Frist kann abgelaufen sein, als der Bus die Regel schon kannte (F-1061)
		return err
	}
	inhaber := func(fctx context.Context) string {
		var n string
		if c.BusObject().CallWithContext(fctx, "org.freedesktop.DBus.GetNameOwner", 0, dienst).Store(&n) != nil {
			return ""
		}
		return n
	}
	bekannt := inhaber(fctx) // leer: noch kein Dienst; dann wird beim ersten Signal gefragt
	roh := make(chan *dbus.Signal, 16)
	c.Signal(roh)
	go func() {
		defer func() {
			c.RemoveSignal(roh)
			abmelden()
		}()
		for {
			select {
			case <-ctx.Done():
				return
			case sig := <-roh:
				a, ok := aktionAus(sig)
				if !ok || sig.Sender == "" { // ohne Absender kein Vergleich möglich (F-1063)
					continue
				}
				if sig.Sender != bekannt {
					// Der Dienst kann neu gestartet sein: einmal nachfragen, sonst gilt das Signal nicht.
					qctx, qende := context.WithTimeout(ctx, aufraeumFrist)
					bekannt = inhaber(qctx)
					qende()
					if bekannt == "" || sig.Sender != bekannt {
						continue
					}
				}
				select {
				case aus <- a:
				default: // niemand liest: verwerfen statt den Bus zu blockieren
				}
			}
		}
	}()
	return nil
}

// aktionAus liest ein Signal ActionInvoked (Kennung uint32, Schlüssel string) oder NotificationClosed (Kennung uint32,
// Grund uint32); alles andere zählt nicht.
func aktionAus(sig *dbus.Signal) (Aktion, bool) {
	if sig != nil && sig.Name == dienst+".NotificationClosed" && len(sig.Body) == 2 {
		id, ok1 := sig.Body[0].(uint32)
		grund, ok2 := sig.Body[1].(uint32)
		if ok1 && ok2 {
			return Aktion{ID: id, Geschlossen: true, Grund: grund}, true
		}
		return Aktion{}, false
	}
	if sig == nil || sig.Name != dienst+".ActionInvoked" || len(sig.Body) != 2 {
		return Aktion{}, false
	}
	id, ok1 := sig.Body[0].(uint32)
	sch, ok2 := sig.Body[1].(string)
	if !ok1 || !ok2 {
		return Aktion{}, false
	}
	return Aktion{ID: id, Schluessel: sch}, true
}

func ruf(ctx context.Context, m string, args []any) ([]any, error) {
	if rufe != nil {
		return rufe(ctx, m, args)
	}
	return echt(ctx, m, args)
}

func echt(ctx context.Context, m string, args []any) ([]any, error) {
	// Die gemeinsame Verbindung des Prozesses: CloseNotification kommt so vom selben Absender wie Notify (ein Dienst darf
	// das Schließen fremder Hinweise ablehnen; Sitzungs-QA B-4). Sie bleibt offen, solange der Prozess läuft.
	c, err := dbus.SessionBus()
	if err != nil {
		return nil, err
	}
	call := c.Object(dienst, pfad).CallWithContext(ctx, m, 0, args...)
	return call.Body, call.Err
}

// eintrag ist Symbol und Desktop-Datei der Hinweise (app_icon, desktop-entry). Im Flatpak heißen beide nach der
// App-ID (rename-desktop-file, rename-icon); flatpak setzt sie als FLATPAK_ID, sonst gilt „schnapp“ (F-1832, wie
// ui.AppID, ADR-0017 Nachtrag 11).
var eintrag = desktopEintrag(os.Getenv)

func desktopEintrag(umgebung func(string) string) string {
	if id := umgebung("FLATPAK_ID"); id != "" {
		return id
	}
	return "schnapp"
}

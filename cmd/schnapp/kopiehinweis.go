// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"context"
	"io"
	"slices"
	"sync"
	"time"

	"github.com/Andiministrator/schnapp/internal/notify"
)

// kopieHinweisAbo merkt sich, welche Hinweise des MCP-Servers auf liegen gebliebene Kopien des Portals der Nutzer selbst
// geschlossen hat (F-1689, ADR-0079 Nachtrag 4). Der Hinweis hat keine Knöpfe; ihn zu schließen ist die einzige
// Antwort. Danach nennt der Server diese Kopien in keinem späteren Hinweis mehr. Abgelaufen (Grund 1, ein Dienst, der
// die Ablaufzeit 0 nicht achtet) und zurückgenommen (Grund 3, der Server selbst vor der nächsten Aufnahme) zählen nicht.
//
// Das Abonnement steht ab dem ersten Hinweis und lebt so lange wie der Server. Scheitert es, bleibt alles wie ohne
// Abonnement: Der Hinweis kommt nach jeder Aufnahme wieder, solange die Kopie liegt.
type kopieHinweisAbo struct {
	mu    sync.Mutex
	steht bool
	// beobachtet: Kennungen der eigenen Hinweise; true, sobald der Nutzer ihn geschlossen hat. Nur eigene Kennungen,
	// damit die Liste nicht mit den Hinweisen anderer Programme wächst.
	beobachtet map[uint32]bool
	// frueh: zuletzt vom Nutzer geschlossene fremde Kennungen (höchstens acht). Ein Schließen kann eintreffen, bevor
	// beobachte die Kennung kennt (Kritik 11.12. K-9).
	frueh []uint32
}

// starte abonniert NotificationClosed, wenn noch kein Abonnement steht; aktionen nil: nichts.
func (a *kopieHinweisAbo) starte(aktionen func(ctx context.Context, aufbau time.Duration) (<-chan notify.Aktion, error), fehler io.Writer) {
	if a == nil || aktionen == nil {
		return
	}
	a.mu.Lock()
	steht := a.steht
	a.mu.Unlock()
	if steht {
		return
	}
	// Der Server läuft, bis der Prozess endet; das Abonnement ebenso (es tut nichts als merken).
	k, err := aktionen(context.Background(), kopieAufbau)
	if err != nil {
		diagnose(fehler, "Hinweis auf die Kopie: Schließen nicht abonniert, er kommt nach jeder Aufnahme wieder: %v", err)
		return
	}
	a.mu.Lock()
	a.steht = true
	a.mu.Unlock()
	go func() {
		for ak := range k {
			if ak.Geschlossen && ak.Grund == notify.GrundVomNutzer {
				a.geschlossen(ak.ID)
			}
		}
	}()
}

// beobachte nimmt die Kennung eines eben gezeigten Hinweises auf.
func (a *kopieHinweisAbo) beobachte(id uint32) {
	if a == nil || id == 0 {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.beobachtet == nil {
		a.beobachtet = map[uint32]bool{}
	}
	a.beobachtet[id] = slices.Contains(a.frueh, id)
	a.frueh = nil // verbraucht; ältere Einträge können einen späteren Hinweis mit derselben Kennung nicht meinen
}

// vorZeigen vergisst frühe Schließen vor einem neuen Hinweis: Was davor schloss, meint ihn nicht, auch wenn ein Dienst
// die Kennung wieder vergibt (Verify 4502bb5b V-4).
func (a *kopieHinweisAbo) vorZeigen() {
	if a == nil {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.frueh = nil
}

// geschlossen vermerkt, dass der Nutzer den Hinweis id geschlossen hat; fremde Kennungen zählen nicht.
func (a *kopieHinweisAbo) geschlossen(id uint32) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, ok := a.beobachtet[id]; ok {
		a.beobachtet[id] = true
		return
	}
	a.frueh = append(a.frueh, id)
	if len(a.frueh) > 8 {
		a.frueh = a.frueh[1:]
	}
}

// vergiss meldet, ob der Nutzer den Hinweis id geschlossen hat, und beobachtet ihn nicht weiter.
func (a *kopieHinweisAbo) vergiss(id uint32) (vomNutzer bool) {
	if a == nil {
		return false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	vomNutzer = a.beobachtet[id]
	delete(a.beobachtet, id)
	return vomNutzer
}

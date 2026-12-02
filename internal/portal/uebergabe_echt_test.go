// SPDX-License-Identifier: GPL-3.0-or-later

package portal

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
)

// Nur von Hand gegen das echte Dokumenten-Portal der Sitzung (SCHNAPP_PORTAL_ECHT=Datei): anmelden und selbst abholen.
func TestUebergabeEcht(t *testing.T) {
	datei := os.Getenv("SCHNAPP_PORTAL_ECHT")
	if datei == "" {
		t.Skip("SCHNAPP_PORTAL_ECHT setzen")
	}
	abs, _ := filepath.Abs(datei)
	ctx, abbruch := context.WithTimeout(context.Background(), 10*time.Second)
	defer abbruch()
	u, err := StarteUebergabe(ctx, []string{abs})
	if err != nil {
		t.Fatal(err)
	}
	defer u.Schliesse()
	c, err := dbus.ConnectSessionBus()
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	var dateien []string
	err = c.Object(uebergabeDienst, uebergabeObjekt).CallWithContext(ctx, uebergabeSchnitt+".RetrieveFiles", 0,
		u.Schluessel, map[string]dbus.Variant{}).Store(&dateien)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Schlüssel %q, abgeholt %q", u.Schluessel, dateien)
	if len(dateien) != 1 {
		t.Fatalf("abgeholt %q", dateien)
	}
	inhalt, err := os.ReadFile(dateien[0])
	if err != nil || string(inhalt) != "hallo" {
		t.Errorf("Inhalt %q %v", inhalt, err)
	}
}

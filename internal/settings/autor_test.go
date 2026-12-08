// SPDX-License-Identifier: GPL-3.0-or-later

package settings

import (
	"strings"
	"testing"
)

// ADR-0077 Punkt 3: [general] author und copyright, eine Zeile, höchstens 200 Zeichen; zu lang heißt Warnung.
func TestAutorUndCopyright(t *testing.T) {
	e, warn := Parse("", "[general]\nauthor = Erika Muster\ncopyright = © 2026 Erika\n")
	if len(warn) > 0 || e.Autor != "Erika Muster" || e.Copyright != "© 2026 Erika" {
		t.Errorf("%q %q %v", e.Autor, e.Copyright, warn)
	}
	e, warn = Parse("", "[general]\nauthor = "+strings.Repeat("ä", 201)+"\n")
	if len(warn) != 1 || e.Autor != "" {
		t.Errorf("zu lang: %q, Warnungen %v", e.Autor, warn)
	}
	if e := Voreinstellungen(); e.Autor != "" || e.Copyright != "" {
		t.Errorf("Voreinstellung nicht leer: %+v", e)
	}
}

// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"

	"github.com/Andiministrator/schnapp/internal/document"
)

// ADR-0065 Punkt 7, F-1472 (H17): Das MCP-Schema begrenzt die Punkte beim Typ polygon auf 3 bis MaxVieleckEcken, wie
// annotate selbst.
func TestMcpSchemaVieleckEcken(t *testing.T) {
	l := neuerMcpLauf(t)
	for _, w := range l.an.werkzeuge() {
		if w.Name != "annotate" {
			continue
		}
		var s struct {
			Properties struct {
				Annotations struct {
					Items struct {
						AllOf []struct {
							If struct {
								Properties struct {
									Type struct {
										Const string `json:"const"`
									} `json:"type"`
								} `json:"properties"`
							} `json:"if"`
							Then struct {
								Properties struct {
									Points struct {
										MinItems int `json:"minItems"`
										MaxItems int `json:"maxItems"`
									} `json:"points"`
								} `json:"properties"`
							} `json:"then"`
						} `json:"allOf"`
					} `json:"items"`
				} `json:"annotations"`
			} `json:"properties"`
		}
		if err := json.Unmarshal(w.Eingabe, &s); err != nil {
			t.Fatal(err)
		}
		for _, a := range s.Properties.Annotations.Items.AllOf {
			if a.If.Properties.Type.Const != "polygon" {
				continue
			}
			if p := a.Then.Properties.Points; p.MinItems != 3 || p.MaxItems != document.MaxVieleckEcken {
				t.Errorf("polygon: points %d bis %d, Soll 3 bis %d", p.MinItems, p.MaxItems, document.MaxVieleckEcken)
			}
			if !strings.Contains(w.Beschreibung, "polygons") {
				t.Error("Beschreibung nennt die Vielecke nicht")
			}
			return
		}
		t.Fatal("kein Eintrag für polygon im Schema (maxItems " + strconv.Itoa(document.MaxVieleckEcken) + ")")
	}
	t.Fatal("kein Werkzeug annotate")
}

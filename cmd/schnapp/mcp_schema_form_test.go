// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"encoding/json"
	"slices"
	"testing"
)

// TestMcpAnnotateFormJeTyp (F-1442): Das Schema von annotate sagt je Typ, was gilt — Schwärzungen verlangen mindestens
// drei Punkte und kennen die Formen rect/rectangle/ellipse, das Spotlight rectangle/rounded/ellipse.
func TestMcpAnnotateFormJeTyp(t *testing.T) {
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
										Enum  []string `json:"enum"`
										Const string   `json:"const"`
									} `json:"type"`
								} `json:"properties"`
							} `json:"if"`
							Then struct {
								Properties struct {
									Points struct {
										MinItems int `json:"minItems"`
									} `json:"points"`
									Shape struct {
										Enum []string `json:"enum"`
									} `json:"shape"`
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
		schwaerz, spot := false, false
		for _, a := range s.Properties.Annotations.Items.AllOf {
			typ, then := a.If.Properties.Type, a.Then.Properties
			switch {
			case slices.Equal(typ.Enum, []string{"redact", "pixelate", "blur"}):
				schwaerz = then.Points.MinItems == 3 && slices.Equal(then.Shape.Enum, []string{"rect", "rectangle", "ellipse"})
			case typ.Const == "spotlight":
				spot = slices.Equal(then.Shape.Enum, []string{"rectangle", "rounded", "ellipse"})
			}
		}
		if !schwaerz || !spot {
			t.Errorf("Schema je Typ: Schwärzungen %v, Spotlight %v", schwaerz, spot)
		}
		return
	}
	t.Fatal("kein Werkzeug annotate")
}

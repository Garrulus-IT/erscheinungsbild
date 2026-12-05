// SPDX-License-Identifier: AGPL-3.0-only

package erscheinungsbild

import (
	"fmt"
	"math"
	"testing"
)

// Über den ganzen Farbkreis, hell und dunkel, bunt und blass: Die gewählte
// Farbe gilt genau so (Fassung 2); Schrift auf der Marke und Schrift in der
// Markenfarbe bleiben trotzdem lesbar, die Seitenleiste erst recht.
func TestFarbkreis(t *testing.T) {
	n := 0
	pruefe := func(farbe, leiste string) {
		t.Helper()
		tok, err := Ableiten(farbe, leiste, "")
		if err != nil {
			t.Fatalf("%s: %v", farbe, err)
		}
		if !tok.OK() {
			t.Errorf("%s %s: gesperrt: %s", farbe, leiste, tok.Fehlend())
		}
		for _, th := range []struct {
			name string
			t    thema
			m    map[string]string
		}{{"hell", hell, tok.Hell}, {"dunkel", dunkel, tok.Dunkel}} {
			if th.m["marke"] != farbe {
				t.Errorf("%s %s: Marke %s statt der gewählten Farbe", farbe, th.name, th.m["marke"])
			}
			text := mustHex(th.m["marke-text"])
			for _, f := range []string{"grund", "flaeche", "zart"} {
				fl := map[string]RGB{"grund": th.t.grund, "flaeche": th.t.flaeche, "zart": th.t.zart}[f]
				if c := Contrast(text, fl); c < 4.5-1e-9 {
					t.Errorf("%s %s: marke-text auf %s nur %.2f:1", farbe, th.name, f, c)
				}
			}
			marke, auf := mustHex(farbe), mustHex(th.m["auf-marke"])
			// Schrift auf der Marke: die lesbarere von Weiß und Dunkel.
			if c := Contrast(auf, marke); c+1e-9 < math.Max(Contrast(mustHex("#ffffff"), marke), Contrast(withLightness(marke, 0.15, 0.04), marke)) {
				t.Errorf("%s %s: auf-marke %.2f:1 ist nicht die lesbarere Wahl", farbe, th.name, c)
			}
			if leiste == "marke" && Contrast(th.t.nachtTinte, mustHex(th.m["nacht"])) < 7-1e-9 {
				t.Errorf("%s %s: Seitenleiste unter 7:1", farbe, th.name)
			}
		}
		n++
	}
	for h := 0; h < 360; h++ {
		for _, lc := range [][2]float64{{0.35, 0.12}, {0.55, 0.15}, {0.7, 0.12}, {0.9, 0.05}} {
			c := lch{lc[0], lc[1], float64(h) * math.Pi / 180}.toRGB()
			for _, leiste := range []string{"nacht", "marke"} {
				pruefe(c.Hex(), leiste)
			}
		}
	}
	for _, x := range []string{"#000000", "#ffffff", "#808080", "#ffff00", "#00ff00", "#0000ff", "#ff00ff", "#00ffff", "#a61b1b"} {
		pruefe(x, "marke")
	}
	t.Logf("%d Farben geprüft", n)
}

// Philipps Fall: „wenn ich rot will, dann mache ich rot“. Rot #a61b1b liegt
// nah an Kritisch; es gilt trotzdem, auf Knöpfen hell wie dunkel, und die
// Seite bekommt eine Warnung mit Messwert. Ein helles Gelb hat zu wenig
// Kontrast auf weißer Fläche: Warnung mit Wert, aber keine Sperre.
func TestGewaehlteFarbeGilt(t *testing.T) {
	tok, err := Ableiten("#a61b1b", "nacht", "")
	if err != nil || !tok.OK() {
		t.Fatalf("%v %s", err, tok.Fehlend())
	}
	if tok.Hell["marke"] != "#a61b1b" || tok.Dunkel["marke"] != "#a61b1b" {
		t.Fatalf("Rot nicht übernommen: %s / %s", tok.Hell["marke"], tok.Dunkel["marke"])
	}
	aehnlich := false
	for _, w := range tok.Warnungen {
		if w.Art == "aehnlich" && w.Zustand == "krit" && w.Wert < KonfliktAbstand {
			aehnlich = true
		}
	}
	if !aehnlich {
		t.Fatalf("keine Warnung „ähnlich wie Kritisch“: %+v", tok.Warnungen)
	}
	tok, _ = Ableiten("#ffe14d", "nacht", "")
	if !tok.OK() || tok.Hell["marke"] != "#ffe14d" {
		t.Fatalf("Gelb gesperrt oder geändert: %s %s", tok.Hell["marke"], tok.Fehlend())
	}
	var w *Warnung
	for i := range tok.Warnungen {
		if tok.Warnungen[i].Thema == "hell" && tok.Warnungen[i].Paar == "marke/flaeche" {
			w = &tok.Warnungen[i]
		}
	}
	if w == nil || w.Wert >= 3 || w.Ziel != 3 {
		t.Fatalf("keine Warnung zum Kontrast des Gelbs auf Weiß: %+v", tok.Warnungen)
	}
	if tok.Hell["auf-marke"] == "#ffffff" {
		t.Fatal("weiße Schrift auf hellem Gelb gewählt")
	}
}

func TestKonflikt(t *testing.T) {
	for _, c := range []struct {
		farbe    string
		konflikt bool
	}{
		{"#0b6a8a", false}, // Familie
		{"#1f4e9c", false}, // Blau
		{"#2e7d32", true},  // Grün nah an OK (rutschte im Entwurf über den Farbton durch)
		{"#c62828", true},  // Hausrot nah an Kritisch
		{"#b3362f", true},
		{"#e0a400", true},  // Gelb nah an Warnung
		{"#7a5a9e", true},  // gedämpftes Violett nah an Wartung
		{"#6a1b9a", false}, // kräftiges Lila: Abstand wie Petrol zu OK
		{"#ff6f00", true},  // Orange nah an Kritisch (dunkel)
		{"#d81b60", false}, // Magenta: genau so genommen weit genug von Kritisch
		{"#37474f", false}, // Schiefer
	} {
		tok, err := Ableiten(c.farbe, "nacht", "")
		if err != nil {
			t.Fatal(err)
		}
		if got := len(tok.Konflikte) > 0; got != c.konflikt {
			t.Errorf("%s: Konflikt %v, erwartet %v (%+v)", c.farbe, got, c.konflikt, tok.Konflikte)
		}
		if tok.Hell["marke"] != c.farbe {
			t.Errorf("%s: Marke %s, erwartet die gewählte Farbe", c.farbe, tok.Hell["marke"])
		}
		if !tok.OK() {
			t.Errorf("%s: %s", c.farbe, tok.Fehlend())
		}
	}
}

func TestFamilieUnveraendert(t *testing.T) {
	tok, err := Ableiten("", "nacht", "")
	if err != nil || !tok.OK() || len(tok.Warnungen) != 0 || tok.Hell["marke"] != "#0b6a8a" || tok.Dunkel["marke"] != "#45c3e6" {
		t.Fatalf("%v %+v", err, tok)
	}
	for k, v := range hell.familie {
		if familieFarben["hell"][k] != v || familieFarben["dunkel"][k] != dunkel.familie[k] {
			t.Errorf("%s: tokens.go und werte.go weichen ab", k)
		}
	}
	if _, err := Ableiten("rot", "nacht", ""); err == nil {
		t.Fatal("ungültige Farbe angenommen")
	}
	tok, _ = Ableiten("", "nacht", "#ffff00")
	if !tok.OK() || len(tok.Warnungen) != 1 || tok.Warnungen[0].Paar != "weiss/knopf" {
		t.Fatalf("gelber Mail-Knopf: erwartet genau eine Warnung, %+v", tok.Warnungen)
	}
}

func ExampleAbleiten() {
	tok, _ := Ableiten("#2e7d32", "nacht", "")
	fmt.Println(tok.Hell["marke"], len(tok.Konflikte) > 0)
	// Output: #2e7d32 true
}

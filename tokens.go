// SPDX-License-Identifier: AGPL-3.0-only

package erscheinungsbild

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Ableitung ist die Fassung der Rechenregeln. Gespeichert wird sie mit jeder
// Version, damit eine spätere Änderung der Regeln erkennbar bleibt.
// Fassung 2: Die gewählte Markenfarbe gilt genau so; Kontrast und Nähe zu
// Zustandsfarben sind nur noch Warnungen.
const Ableitung = 2

// textTon legt fest, welche Farbe Schrift in der Markenfarbe auf dem
// Seitengrund bekommt (Verweise, aktiver Eintrag, Plaketten; Variable
// --marke-text): „lesbar“ rechnet die gewählte Farbe so weit heller bzw.
// dunkler, bis 4,5:1 erreicht sind; „genau“ nimmt die gewählte Farbe.
var textTon = "lesbar"

// Feste Werte der Familie (web/src/tokens.css). Zustandsfarben, Flächen und
// Text ändert das Erscheinungsbild nie.
type thema struct {
	grund, flaeche, zart, tinte  RGB
	nachtTinte, nachtLeise       RGB
	zustand                      map[string]RGB
	familie                      map[string]string
	neutral, neutralAuf, neutHau RGB
}

var hell = thema{
	grund: mustHex("#eef2f6"), flaeche: mustHex("#ffffff"), zart: mustHex("#f5f8fa"), tinte: mustHex("#14202e"),
	nachtTinte: mustHex("#e4edf6"), nachtLeise: mustHex("#8ea3ba"),
	zustand: map[string]RGB{"ok": mustHex("#2c7a57"), "warn": mustHex("#b07c12"), "krit": mustHex("#b3362f"), "wartung": mustHex("#6b4f8f")},
	familie: map[string]string{"marke": "#0b6a8a", "marke-tief": "#0a4f68", "marke-hauch": "#dcedf3", "auf-marke": "#ffffff", "marke-text": "#0a4f68",
		"nacht": "#102238", "nacht-tinte": "#e4edf6", "nacht-leise": "#8ea3ba"},
	neutral: mustHex("#3a4a5c"), neutralAuf: mustHex("#ffffff"), neutHau: mustHex("#e6ebf0"),
}

var dunkel = thema{
	grund: mustHex("#0a121c"), flaeche: mustHex("#111c29"), zart: mustHex("#172435"), tinte: mustHex("#dfe8f2"),
	nachtTinte: mustHex("#dfe8f2"), nachtLeise: mustHex("#7d92a9"),
	zustand: map[string]RGB{"ok": mustHex("#5cb88b"), "warn": mustHex("#dba843"), "krit": mustHex("#e8685d"), "wartung": mustHex("#b49ad8")},
	familie: map[string]string{"marke": "#45c3e6", "marke-tief": "#86d9f0", "marke-hauch": "#123447", "auf-marke": "#04161e", "marke-text": "#86d9f0",
		"nacht": "#060c14", "nacht-tinte": "#dfe8f2", "nacht-leise": "#7d92a9"},
	neutral: mustHex("#c3cfdc"), neutralAuf: mustHex("#0a121c"), neutHau: mustHex("#1f2b3a"),
}

// KonfliktAbstand: Unter diesem Abstand in OKLab (Helligkeit und Farbe
// zusammen, nicht nur der Farbton) gilt die Markenfarbe als zu nah an einer
// Zustandsfarbe. Maßstab ist die Familie selbst: ihr Petrol liegt 0,109 vom
// OK-Grün entfernt und gilt als unterscheidbar. Grün, Rot, Gelb und
// gedämpftes Violett fallen darunter (tokens_test.go). Seit Fassung 2 ist
// das eine Warnung; die Farbe gilt trotzdem.
const KonfliktAbstand = 0.10

// Pruefung ist eine gemessene Kombination. Warnung: verfehlt, aber nur ein
// Hinweis (Markenfarbe und Feinschliff außer den Zuständen); sonst sperrt
// eine verfehlte Prüfung das Speichern.
type Pruefung struct {
	Thema    string  `json:"thema"`
	Paar     string  `json:"paar"`
	Wert     float64 `json:"wert"`
	Ziel     float64 `json:"ziel"`
	Erfuellt bool    `json:"erfuellt"`
	Warnung  bool    `json:"warnung,omitempty"`
}

// Konflikt: die Markenfarbe liegt nah an einem Zustand.
type Konflikt struct {
	Thema   string  `json:"thema"`
	Zustand string  `json:"zustand"`
	Abstand float64 `json:"abstand"`
}

// Warnung: etwas, das die Seite zeigt, ohne das Speichern zu sperren.
// Art „kontrast“: Paar mit gemessenem Wert und Ziel; Art „aehnlich“: die
// Markenfarbe liegt nah an Zustand (Wert = Abstand in OKLab, Ziel =
// KonfliktAbstand).
type Warnung struct {
	Thema   string  `json:"thema"`
	Art     string  `json:"art"`
	Paar    string  `json:"paar,omitempty"`
	Zustand string  `json:"zustand,omitempty"`
	Wert    float64 `json:"wert"`
	Ziel    float64 `json:"ziel"`
}

// Tokens: das Ergebnis der Ableitung für beide Darstellungen.
type Tokens struct {
	Hell       map[string]string `json:"hell"`
	Dunkel     map[string]string `json:"dunkel"`
	Pruefungen []Pruefung        `json:"pruefungen"`
	Konflikte  []Konflikt        `json:"konflikte"`
	Warnungen  []Warnung         `json:"warnungen"`
	// Angepasst: bis Fassung 1 wurde die Markenfarbe für den Kontrast
	// verändert. Seit Fassung 2 gilt sie genau so; das Feld bleibt leer und
	// nur für ältere Seiten bestehen.
	Angepasst map[string]bool `json:"angepasst"`
}

// OK: Keine sperrende Prüfung ist verfehlt. Warnungen zählen nicht.
func (t Tokens) OK() bool {
	for _, p := range t.Pruefungen {
		if !p.Erfuellt && !p.Warnung {
			return false
		}
	}
	return true
}

// Fehlend nennt die verfehlten sperrenden Paare.
func (t Tokens) Fehlend() string {
	var out []string
	for _, p := range t.Pruefungen {
		if !p.Erfuellt && !p.Warnung {
			out = append(out, fmt.Sprintf("%s %s %.2f:1 < %.1f:1", p.Thema, p.Paar, p.Wert, p.Ziel))
		}
	}
	return strings.Join(out, ", ")
}

// warnungenSammeln: verfehlte Hinweis-Prüfungen und Konflikte als Warnungen.
func (t *Tokens) warnungenSammeln() {
	t.Warnungen = []Warnung{}
	for _, p := range t.Pruefungen {
		if p.Warnung && !p.Erfuellt {
			t.Warnungen = append(t.Warnungen, Warnung{Thema: p.Thema, Art: "kontrast", Paar: p.Paar, Wert: p.Wert, Ziel: p.Ziel})
		}
	}
	for _, k := range t.Konflikte {
		t.Warnungen = append(t.Warnungen, Warnung{Thema: k.Thema, Art: "aehnlich", Zustand: k.Zustand, Wert: k.Abstand, Ziel: KonfliktAbstand})
	}
}

func round2(x float64) float64 { return math.Round(x*100) / 100 }

// Ableiten rechnet aus Markenfarbe (leer = Familie) und Leiste („nacht“ oder
// „marke“) die Werte beider Darstellungen, misst die Kontraste und erkennt
// Konflikte. knopf ist die Knopffarbe der Mails (leer = Marke hell).
//
// Die gewählte Farbe gilt genau so für Flächen (--marke: Knöpfe, aktiver
// Eintrag, Akzente), hell wie dunkel. Abgeleitet werden nur: die Schrift auf
// der Marke (weiß oder dunkel, was besser lesbar ist), der tiefere Ton für
// Hover (--marke-tief), der Hauch für markierte Zeilen und der Ton für
// Schrift auf dem Seitengrund (--marke-text, siehe textTon). Zustandsfarben
// ändert die Markenfarbe nie.
func Ableiten(markenfarbe, leiste, knopf string) (Tokens, error) {
	out := Tokens{Hell: map[string]string{}, Dunkel: map[string]string{}, Angepasst: map[string]bool{}, Konflikte: []Konflikt{}}
	var basis *RGB
	if markenfarbe != "" {
		c, err := ParseHex(markenfarbe)
		if err != nil {
			return out, err
		}
		basis = &c
	}
	for _, th := range []struct {
		name string
		t    thema
		dir  float64
		m    map[string]string
	}{{"hell", hell, -1, out.Hell}, {"dunkel", dunkel, +1, out.Dunkel}} {
		for k, v := range th.t.familie {
			th.m[k] = v
		}
		if basis == nil {
			continue
		}
		marke := *basis
		p := marke.lch()
		var tief RGB
		if th.name == "hell" {
			tief = withLightness(marke, math.Max(p.L-0.1, 0.15), -1)
		} else {
			tief = withLightness(marke, math.Min(p.L+0.1, 0.95), -1)
		}
		hauchL, hauchC := 0.95, 0.035
		if th.name == "dunkel" {
			hauchL, hauchC = 0.3, 0.05
		}
		hauch := withLightness(marke, hauchL, hauchC)
		// Schrift auf der Marke: weiß oder ein dunkler Ton der Marke, was
		// mehr Kontrast hat.
		auf := mustHex("#ffffff")
		dunkelAuf := withLightness(marke, 0.15, 0.04)
		if Contrast(dunkelAuf, marke) > Contrast(auf, marke) {
			auf = dunkelAuf
		}
		// Schrift in der Markenfarbe auf Grund, Fläche, zarter Fläche und Hauch.
		text := marke
		if textTon != "genau" {
			lesbar := func(x RGB) bool {
				for _, f := range []RGB{th.t.grund, th.t.flaeche, th.t.zart, hauch} {
					if Contrast(x, f) < 4.5 {
						return false
					}
				}
				return true
			}
			if t, ok := towards(marke, th.dir, lesbar); ok {
				text = t
			}
		}
		th.m["marke"], th.m["marke-tief"], th.m["marke-hauch"], th.m["auf-marke"], th.m["marke-text"] = marke.Hex(), tief.Hex(), hauch.Hex(), auf.Hex(), text.Hex()
		if leiste == "marke" {
			l := 0.27
			if th.name == "dunkel" {
				l = 0.17
			}
			n, _ := towards(withLightness(*basis, l, 0.09), -1, func(x RGB) bool {
				return Contrast(th.t.nachtTinte, x) >= 7 && Contrast(th.t.nachtLeise, x) >= 4.5
			})
			th.m["nacht"] = n.Hex()
		}
		// Nähe zu Zustandsfarben, gemessen an der gewählten Farbe.
		names := make([]string, 0, len(th.t.zustand))
		for z := range th.t.zustand {
			names = append(names, z)
		}
		sort.Strings(names)
		for _, z := range names {
			if d := Distance(marke, th.t.zustand[z]); d < KonfliktAbstand {
				out.Konflikte = append(out.Konflikte, Konflikt{th.name, z, round2(d)})
			}
		}
	}
	// Kontraste messen (auch für die Familie, als Nachweis). Alles hier ist
	// ein Hinweis: Die Markenfarbe sperrt nichts.
	add := func(th, paar string, a, b RGB, ziel float64) {
		v := Contrast(a, b)
		out.Pruefungen = append(out.Pruefungen, Pruefung{th, paar, round2(v), ziel, v >= ziel-1e-9, true})
	}
	for _, th := range []struct {
		name string
		t    thema
		m    map[string]string
	}{{"hell", hell, out.Hell}, {"dunkel", dunkel, out.Dunkel}} {
		m := func(k string) RGB { return mustHex(th.m[k]) }
		// Knöpfe und Akzente sind Bedienelemente: 3:1 (WCAG 1.4.11).
		add(th.name, "marke/flaeche", m("marke"), th.t.flaeche, 3)
		add(th.name, "marke/grund", m("marke"), th.t.grund, 3)
		add(th.name, "auf-marke/marke", m("auf-marke"), m("marke"), 4.5)
		add(th.name, "marke-text/flaeche", m("marke-text"), th.t.flaeche, 4.5)
		add(th.name, "marke-text/grund", m("marke-text"), th.t.grund, 4.5)
		add(th.name, "marke-text/marke-hauch", m("marke-text"), m("marke-hauch"), 4.5)
		add(th.name, "tinte/marke-hauch", th.t.tinte, m("marke-hauch"), 4.5)
		add(th.name, "nacht-tinte/nacht", th.t.nachtTinte, m("nacht"), 7)
		add(th.name, "nacht-leise/nacht", th.t.nachtLeise, m("nacht"), 4.5)
	}
	if knopf != "" {
		k, err := ParseHex(knopf)
		if err != nil {
			return out, err
		}
		add("mail", "weiss/knopf", mustHex("#ffffff"), k, 4.5)
	}
	out.warnungenSammeln()
	return out, nil
}

// SPDX-License-Identifier: AGPL-3.0-only

package erscheinungsbild

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// TestOberflaechentexte: Deutsch und Englisch haben dieselben Schlüssel, nur
// marke.*, ohne leere Texte; {produkt} wird ersetzt.
func TestOberflaechentexte(t *testing.T) {
	tx := Oberflaechentexte("Probe")
	de, en := tx["de"], tx["en"]
	if len(de) == 0 || len(de) != len(en) || len(tx) != 2 {
		t.Fatalf("Sprachen: %d, de %d, en %d", len(tx), len(de), len(en))
	}
	for k, v := range de {
		if !strings.HasPrefix(k, "marke.") {
			t.Errorf("%s: Schlüssel außerhalb von marke.*", k)
		}
		if strings.TrimSpace(v) == "" || strings.TrimSpace(en[k]) == "" {
			t.Errorf("%s: leer oder fehlt im Englischen", k)
		}
		if strings.Contains(v+en[k], "{produkt}") {
			t.Errorf("%s: {produkt} nicht ersetzt", k)
		}
	}
	if !strings.Contains(de["marke.fusszeile_hinweis"], "Über Probe") {
		t.Errorf("Produktname fehlt: %q", de["marke.fusszeile_hinweis"])
	}
}

// TestSeiteTexte: Jeder feste Schlüssel t("marke.…") der Seite steht im
// Katalog, ebenso die zusammengesetzten (Gruppen, Werte, Zustände, Themen,
// Aktionen, Leiste, Schrift).
func TestSeiteTexte(t *testing.T) {
	de := Oberflaechentexte("Probe")["de"]
	var quelle string
	for _, f := range []string{"web/Erscheinungsbild.tsx", "web/markeLaufzeit.ts"} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		quelle += string(b)
	}
	for _, m := range regexp.MustCompile(`"(marke\.[a-z0-9_]*[a-z0-9])"`).FindAllStringSubmatch(quelle, -1) {
		if _, ok := de[m[1]]; !ok {
			t.Errorf("Text %s fehlt in web/texte.json", m[1])
		}
	}
	pruefe := func(prefix string, namen ...string) {
		for _, n := range namen {
			if _, ok := de[prefix+n]; !ok {
				t.Errorf("Text %s%s fehlt in web/texte.json", prefix, n)
			}
		}
	}
	for _, d := range WertDefs() {
		pruefe("marke.gruppe_", d.Gruppe)
	}
	pruefe("marke.thema_", "hell", "dunkel")
	pruefe("marke.zustand_", "ok", "warn", "krit", "wartung")
	pruefe("marke.aktion_", "gespeichert", "eingespielt", "zurueckgeholt", "zurueckgesetzt")
	pruefe("marke.leiste_", "nacht", "marke")
	pruefe("marke.schrift_", "d-din", "system", "eigene")
	tok, err := Ableiten("#0b6a8a", "nacht", "")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range tok.Pruefungen {
		pruefe("marke.thema_", p.Thema)
	}
}

// TestSeiteOhneProgramm: Die Dateien in web/ nennen kein Programm und
// importieren nur aus der Umgebung des Programms und voneinander.
func TestSeiteOhneProgramm(t *testing.T) {
	erlaubt := map[string]bool{`"react"`: true, `"./erscheinungsbildUmgebung"`: true, `"./markeLaufzeit"`: true}
	for _, f := range []string{"web/Erscheinungsbild.tsx", "web/markeLaufzeit.ts", "web/erscheinungsbild.css", "web/texte.json"} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		s := string(b)
		for _, p := range []string{"OpenExclusa", "OpenInventar", "OpenPforte", "OpenWacht", "OpenChronik", "OpenQuartier", "OpenRedaktion"} {
			if strings.Contains(s, p) {
				t.Errorf("%s nennt %s", f, p)
			}
		}
		for _, m := range regexp.MustCompile(`(?m)^import .* from ("[^"]+");`).FindAllStringSubmatch(s, -1) {
			if !erlaubt[m[1]] {
				t.Errorf("%s: Import %s ist nicht erlaubt (nur über erscheinungsbildUmgebung)", f, m[1])
			}
		}
	}
}

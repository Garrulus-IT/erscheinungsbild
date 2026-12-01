// SPDX-License-Identifier: AGPL-3.0-only

package erscheinungsbild

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestMeldungenVollstaendig: Jede Meldung, die dieses Paket erzeugt, hat
// eine englische Fassung (wörtlich oder als Muster mit {1} bzw. %s).
func TestMeldungenVollstaendig(t *testing.T) {
	re := regexp.MustCompile(`(?:ungueltig|Errorf|errors\.New)\("((?:[^"\\]|\\.)*)"`)
	stellen := regexp.MustCompile(`\{[0-9]\}|%[sdgqv]|%\.[0-9][fg]`)
	dateien, _ := filepath.Glob("*.go")
	for _, f := range dateien {
		if strings.HasSuffix(f, "_test.go") || f == "meldungen.go" {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range re.FindAllStringSubmatch(string(b), -1) {
			de := m[1]
			if de == "%w: %s" || de == "ungültiges Erscheinungsbild" {
				continue // Rahmen; übersetzt als „ungültiges Erscheinungsbild: {1}“
			}
			if _, ok := meldungenEN[de]; ok {
				continue
			}
			gefunden := false
			for k := range meldungenEN {
				if stellen.ReplaceAllString(k, "§") == stellen.ReplaceAllString(de, "§") {
					gefunden = true
					break
				}
			}
			if !gefunden {
				t.Errorf("%s: keine englische Meldung für %q", f, de)
			}
		}
	}
	if _, ok := MeldungenEN()["ungültiges Erscheinungsbild: {1}"]; !ok {
		t.Error("Rahmen „ungültiges Erscheinungsbild: {1}“ fehlt")
	}
}

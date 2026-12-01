// SPDX-License-Identifier: AGPL-3.0-only

package erscheinungsbild

import (
	_ "embed"
	"encoding/json"
	"strings"
)

// Texte der Einstellungsseite im Browser (Schlüssel marke.*), Deutsch und
// Englisch. Die Seite selbst liegt in web/ und wird in jedes Programm
// kopiert; die Texte kommen über den Sprachkatalog des Programms.
//
//go:embed web/texte.json
var oberflaechenJSON []byte

// Oberflaechentexte liefert die Texte der Einstellungsseite je Sprache ("de",
// "en"), mit dem Namen des Programms an der Stelle von {produkt}. Das
// Programm legt sie in seinen Sprachkatalog; eigene Schlüssel marke.* hat es
// nicht.
func Oberflaechentexte(produkt string) map[string]map[string]string {
	var roh map[string]map[string]string
	if err := json.Unmarshal(oberflaechenJSON, &roh); err != nil {
		panic("erscheinungsbild: web/texte.json: " + err.Error())
	}
	for _, m := range roh {
		for k, v := range m {
			m[k] = strings.ReplaceAll(v, "{produkt}", produkt)
		}
	}
	return roh
}

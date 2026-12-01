// SPDX-License-Identifier: AGPL-3.0-only

package erscheinungsbild

// Meldungen entstehen auf Deutsch. MeldungenEN ordnet jeder deutschen
// Meldung dieses Pakets die englische zu, im Format der Sprachkataloge der
// Programme: veränderliche Teile als {1}, {2} …, Formatangaben wie %s bleiben.
// Jedes Programm nimmt die Liste in seinen Katalog auf (Test dort), damit
// die Oberfläche auf Englisch keine deutschen Meldungen zeigt.

// MeldungenEN liefert eine Kopie der Zuordnung Deutsch → Englisch.
func MeldungenEN() map[string]string {
	m := make(map[string]string, len(meldungenEN))
	for k, v := range meldungenEN {
		m[k] = v
	}
	return m
}

var meldungenEN = map[string]string{
	"%s (%s) bitte als #rrggbb":                                      "%s (%s) please as #rrggbb",
	"%s bitte als Zahl mit %s":                                       "%s please as a number with %s",
	"%s zwischen %g und %g %s":                                       "%s between %g and %g %s",
	"aus dieser Farbe lässt sich keine lesbare Markenfarbe ableiten": "no readable brand colour can be derived from this colour",
	"Datei zu groß":                                                  "file too large",
	"Farbe bitte als #rrggbb":                                        "Colour please as #rrggbb",
	"Feld {1}: {2}":                                                  "Field {1}: {2}",
	"Felder sperren kann nur die Installation":                       "only the installation can lock fields",
	"fette Schrift nur zusammen mit der normalen":                    "bold font only together with the regular one",
	"keine gültige erscheinungsbild.json ({1})":                      "not a valid erscheinungsbild.json ({1})",
	"Knopffarbe bitte als #rrggbb":                                   "button colour please as #rrggbb",
	"Kontrast nicht erreicht: {1}":                                   "Contrast not reached: {1}",
	"Leiste ist nacht oder marke":                                    "sidebar is nacht or marke",
	"Logo bitte als PNG oder SVG":                                    "logo please as PNG or SVG",
	"Logo fehlt oder ist größer als 256 kB":                          "logo missing or larger than 256 kB",
	"Logo zu groß":                                                   "logo too large",
	"Markenfarbe bitte als #rrggbb":                                  "brand colour please as #rrggbb",
	"PNG höchstens {1} × {2} Pixel":                                  "PNG at most {1} × {2} pixels",
	"PNG lässt sich nicht lesen":                                     "PNG cannot be read",
	"Prüfsumme des Logos stimmt nicht":                               "checksum of the logo does not match",
	"Schema-Version fehlt":                                           "schema version missing",
	"Schema-Version {1} wird nicht unterstützt (erwartet {2})":       "schema version {1} is not supported (expected {2})",
	"Schrift bitte als WOFF2, höchstens 512 kB":                      "font please as WOFF2, at most 512 kB",
	"Schrift ist d-din, system oder eigene":                          "font is d-din, system or own",
	"Steuerzeichen im Text":                                          "control characters in the text",
	"SVG lässt sich nicht lesen":                                     "SVG cannot be read",
	"SVG muss mit <svg> beginnen":                                    "SVG must start with <svg>",
	"SVG unvollständig":                                              "SVG incomplete",
	"SVG zu komplex":                                                 "SVG too complex",
	"Text zu lang (höchstens {1} Zeichen)":                           "text too long (at most {1} characters)",
	"unbekannter Farbwert %q":                                        "unknown colour value %q",
	"unbekannter Wert %q":                                            "unknown value %q",
	"unbekanntes Feld {1} zum Sperren":                               "unknown field {1} to lock",
	"ungültiges Erscheinungsbild: {1}":                               "invalid appearance: {1}",
	"{1}: {2} von {3}":                                               "{1}: {2} of {3}",
}

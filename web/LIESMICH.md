# Browser-Seite des Erscheinungsbilds

*English below.*

Die Einstellungsseite im Browser ist für alle Programme der Familie dieselbe. Sie liegt hier und wird **unverändert**
nach `web/src/` des Programms kopiert. Jedes Programm hat einen Test, der die Kopie mit dieser Fassung vergleicht
(über `go list -m -f {{.Dir}} github.com/garrulus-it/erscheinungsbild`); eine Änderung gehört deshalb zuerst hierher.

| Datei | Inhalt |
| --- | --- |
| `Erscheinungsbild.tsx` | Einstellungsseite: Vorgabe der Installation (mit sperrbaren Feldern) und je Mandant, Vorschau hell und dunkel mit den Werten des Servers, Kontraste, Feinschliff jedes Werts, Export/Import, Versionen |
| `markeLaufzeit.ts` | zur Laufzeit: wirksames Erscheinungsbild laden, Stildatei `marke.css` einhängen, Favicon, Adressen von Logo und Dateien, Ereignis nach dem Speichern |
| `erscheinungsbild.css` | Stil der Seite, der Vorschau und der Logo-Platte |
| `texte.json` | Texte `marke.*` auf Deutsch und Englisch; das Programm holt sie mit `Oberflaechentexte(produkt)` in seinen Sprachkatalog |

## Was das Programm bereitstellt

Die Seite importiert nur aus `./erscheinungsbildUmgebung` (und `react`). Diese Datei schreibt jedes Programm selbst:

```ts
// web/src/erscheinungsbildUmgebung.ts
export { api, ApiError } from "./api"; // api<T>(methode, pfad, body?): Promise<T>; ApiError mit .message
export { adresse } from "./basis"; // eigener Pfad ab „/“ → Pfad mit Basis (Unterpfad)
export { datum, useT, useTexte } from "./texte"; // t(schlüssel, ...args), Sprache, Datum
export { useMeldung } from "./Verwaltung"; // { ausfuehren(f, okText?), anzeige }
export { Zst } from "./Zustand"; // Zustand als Form mit Wort: <Zst form="ok|warn|krit" text="…" />
export const PRODUKT = "OpenBeispiel"; // Name des Programms (Platzhalter, Fußzeile)
export const MAILS = true; // verschickt das Programm Mails? Sonst ohne Felder für Mail-Name und Knopffarbe
// Vorschau: zwei Einträge der Leiste und drei Zustände aus dem eigenen Katalog.
export const VORSCHAU = {
  nav: ["rahmen.uebersicht", "rahmen.liste"],
  zustaende: [["ok", "z.ok"], ["krit", "z.krit"], ["warn", "z.warn"]],
} as const;
```

Ab Fassung 2 der Ableitung (Modul ab `farbe-gilt`) setzt das Programm zusätzlich in `tokens.css` die Variablen
`--marke-text` (Familie: wie `--marke-tief`) und `--fokus` (fester Fokusring, Familie: wie `--marke`) und benutzt
`--marke-text` für Schrift in Markenfarbe, `--fokus` für jeden Fokusring. `--marke` ist nur noch Fläche.

Dazu erwartet die Seite vom Server die Schnittstelle wie in OpenExclusa und OpenInventar:
`GET /api/v1/marke`, `GET /api/v1/marke.css`, `GET /api/v1/marke/logo`, `GET /api/v1/marke/datei/{art}` (ohne
Anmeldung) und `GET|PUT|DELETE /api/v1/erscheinungsbild/{ebene}`, `POST …/vorschau`, `POST …/import`,
`GET …/export`, `POST …/zurueckholen/{version}` (`ebene` = `installation` oder Kennung des Mandanten). Die Tokens der
Familie (`tokens.css` mit `data-thema="dunkel"`) und die gemeinsamen Klassen der Oberfläche (`panel`, `feld`, `reihe`,
`knopf`, `daten`, `tabelle-rahmen`, `meldung`, `haken-feld`, `raster-2`, `unterpanel`, `liste-schlicht` …) setzt sie
voraus.

## English

The browser page for the appearance is the same in every program of the family. It lives here and is copied
**unchanged** into the program's `web/src/`; each program has a test comparing the copy with this version. The page
imports only from `./erscheinungsbildUmgebung`, which each program writes itself (see the example above: `api`,
`ApiError`, `adresse`, `datum`, `useT`, `useTexte`, `useMeldung`, `Zst`, `PRODUKT`, `MAILS`, `VORSCHAU`). The texts (`marke.*`,
German and English) come from `Oberflaechentexte(product)` into the program's language catalogue.

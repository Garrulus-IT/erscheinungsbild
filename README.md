# erscheinungsbild

Das anpassbare Erscheinungsbild der Produktfamilie von Garrulus IT als Go-Modul: Jedes Programm der Familie bindet
es ein und bietet damit dieselben Möglichkeiten, mit derselben Datei `erscheinungsbild.json`. Eine Datei passt so in
jedes Programm. Zur Laufzeit hängt kein Programm von einem anderen ab; das Modul wird beim Bau einkompiliert.
*English below.*

Lizenz: GNU AGPL v3 (`AGPL-3.0-only`). Keine Abhängigkeiten außer der Go-Standardbibliothek.

## Was das Modul kann

- **Datenmodell und Format** von `erscheinungsbild.json` (Schema 1): Name, Logo hell und dunkel (SVG oder PNG),
  Markenfarbe, Leiste (`nacht` oder `marke`), Schrift (D-DIN, Systemschrift oder eigene als WOFF2, normal und fett),
  Siegel, Hinweis auf der Anmeldeseite, Bild der Anmeldeseite, Favicon, Fußzeile, Name und Knopffarbe in Mails und
  im Feinschliff **jeder Wert einzeln**: alle Farben hell und dunkel samt Zustandsfarben, Schriftgrößen, Abstände,
  Rundungen. Jede Datei trägt ihre SHA-256-Prüfsumme; `LeseDatei` prüft sie.
- **Prüfung:** Texte ohne Steuerzeichen und mit Höchstlänge, Farben als `#rrggbb`, PNG neu kodiert, SVG nur über eine
  Erlaubnisliste von Elementen und Attributen (kein Skript, keine externen Verweise), Schriften nur als WOFF2.
- **Farbrechnung:** Die gewählte Markenfarbe gilt genau so für Flächen (`--marke`: Knöpfe, aktiver Eintrag,
  Akzente), hell wie dunkel. `Ableiten` rechnet daraus nur die Schrift auf der Marke (weiß oder dunkel, was besser
  lesbar ist), den tieferen Ton für Hover, den Hauch für markierte Zeilen und `--marke-text` für Schrift in
  Markenfarbe auf dem Seitengrund (Verweise; ab Werk ein lesbarer Ton mit 4,5:1). Es misst die Kontraste nach WCAG 2
  und die Nähe zu den Zustandsfarben in OKLab. Seit Fassung 2 der Ableitung sind das bei Markenfarbe und Feinschliff
  **Warnungen** mit Messwert (`Tokens.Warnungen`); nur Zustandsfarben, die unlesbar oder verwechselbar würden,
  sperren das Speichern (`Tokens.OK`).
- **Zusammenführen** von Familie, Installation und Mandanten (`Zusammenfuehren`), mit Feldern, die die Installation
  sperrt, und der Herkunft jedes Werts.
- **Stildatei:** `CSS` schreibt nur Variablen aus einer festen Liste. Freies CSS gibt es nicht.
- **Meldungen** auf Deutsch, die englische Fassung liefert `MeldungenEN()` für den Sprachkatalog des Programms.

- **Browser-Seite** in `web/`: Einstellungsseite, Laufzeit (Stildatei, Favicon, Logo) und Stil, dazu die Texte
  `marke.*` auf Deutsch und Englisch (`Oberflaechentexte`). Jedes Programm kopiert die Dateien unverändert und prüft
  den Gleichstand in einem Test; was das Programm dafür bereitstellt, steht in `web/LIESMICH.md`.

Was beim Programm bleibt: Speicherung (eigene Datenbank), Rechte, Audit-Log, die letzten Fassungen zum Zurückholen,
der Rahmen der Oberfläche. Der Link „Über <Programm>“ mit Lizenz und Quellcode bleibt in jedem Programm immer stehen.

## Einbinden

```sh
go get github.com/garrulus-it/erscheinungsbild@<version>
```

Feste Version in `go.mod`, Prüfsumme in `go.sum`. Für einen Bau ohne Internet reicht der Modul-Cache bzw. ein
Go-Proxy im eigenen Netz.

## Prüfen

```sh
gofmt -l . && go vet ./... && go test -race ./...
```

---

# erscheinungsbild (English)

The customisable appearance of the Garrulus IT product family as a Go module. Every program of the family uses it and
so offers the same options, with the same file `erscheinungsbild.json`; one file fits every program. No program
depends on another at run time; the module is compiled in.

Licence: GNU AGPL v3 (`AGPL-3.0-only`). No dependencies beyond the Go standard library.

It provides the data model and file format (name, logos, brand colour, sidebar, font including your own WOFF2, seals,
login notice and image, favicon, footer, mail name and button colour, and every single value: all colours light and
dark including state colours, font sizes, spacing, radii), validation (no control characters, PNG re-encoded, SVG via
an allow-list, fonts only as WOFF2), colour derivation with measured WCAG 2 contrast and detection of conflicts with
state colours in OKLab, merging of family, installation and tenants with locked fields, a style sheet with a fixed
list of variables (no free CSS), English versions of all messages (`MeldungenEN`), and the browser page in `web/` (settings page, runtime, style and
the `marke.*` texts via `Oberflaechentexte`), copied unchanged into each program and checked by a test there. Storage, permissions, audit log
and the browser interface stay with each program.

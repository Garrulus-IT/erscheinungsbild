# Beiträge

Das Modul steht unter der GNU AGPL v3 (`AGPL-3.0-only`, siehe `LICENSE`).

**Pull Requests von Dritten nehmen wir derzeit nicht an.** Fehler und Wünsche gern als Issue. Sicherheitslücken
bitte nicht als Issue, sondern vertraulich an `security@garrulus.de`.

Regeln: jede Quelldatei beginnt mit `SPDX-License-Identifier: AGPL-3.0-only`; `gofmt`, `go vet`, `go test -race` und
`govulncheck` grün; keine Abhängigkeiten außer der Standardbibliothek; Meldungen auf Deutsch mit englischer Fassung in
`meldungen.go`. Eine Änderung am Format von `erscheinungsbild.json` erhöht `Schema`; eine Änderung der Rechenregeln
erhöht `Ableitung`.

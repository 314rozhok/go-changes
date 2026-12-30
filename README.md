# go-changes — what's new in Go, step by step

An interactive terminal program that walks you through the new features of every
Go version — minor releases **and** patch releases — from **Go 1.26** up to the
current one, in chronological order.

Data comes from the official release notes on [go.dev](https://go.dev/doc/devel/release).
Every Go version lives in its **own file**: `data/go1.26.json`, `data/go1.27.json`,
`data/go1.27.5.json`, … All files are embedded into the binary.

## Run

```sh
go run ./cmd/changes
```

You get the list of versions, pick one by number, and the program shows each
change on its own screen:

```
 14. Go 1.27            19.08.2026  · 16 изменений · текущая ветка · патчи до 1.27.5
 19. Go 1.27.5 (патч)   08.12.2026  · патч
Номер версии (0 — выход): 14

────────────────────────────────────────────────────────────────
Go 1.27 · Changes to the language · текущая ветка · шаг 1 из 16

Changes to the language

  Go 1.27 now supports generic methods: a method declaration may declare its
  own type parameters. …

  → generic methods
    https://go.dev/issue/77273

  Подробнее: https://go.dev/doc/go1.27#language

[Enter] далее · [b] назад · [q] выход:
```

Keys: **Enter** — next change, **b** — previous, **d** — run the demo program
for this change (when one exists), **q** — back to the version menu.
For a patch release the program shows a single screen with the list of fixes.

Each screen prints a progress bar and the step counter (\`3/16\`), the section,
the highlight text, links and a link to the official release notes. Colors and
screen clearing are enabled only in a real terminal; use \`-no-color\` to
force plain output.

## Demo programs

\`demos/\` contains small runnable examples embedded into the binary:
\`go1.26/language\` (\`new(expr)\`), \`go1.27/language\` (generic methods),
\`go1.27/uuid\` (new uuid package), \`go1.27/jsonv2\` (\`encoding/json/v2\`).
They are shown on the matching screen and executed with \`d\` (the \`go\` toolchain
is required for running them).

## Non-interactive use

```sh
go run ./cmd/changes -list               # just the version list
go run ./cmd/changes -version 1.27       # print all changes of Go 1.27 and exit
go run ./cmd/changes -version 1.27.5     # the fixes of a patch release
```

## Build

```sh
go build -o go-changes ./cmd/changes
./go-changes
```

## Refresh the data

```sh
go run ./cmd/gen -from 1.26 -out data
```

The generator fetches the release index and each `go.dev/doc/go1.NN` page, keeps
the language / tools / runtime / compiler / linker / standard library / ports
sections (the huge "minor library changes" list is skipped) and writes one file
per version — both minor releases (`go1.27.json`) and patches
(`go1.27.1.json`, with their fix summary). New Go minors are picked up
automatically.

## Layout

```
cmd/changes/       interactive terminal program
cmd/gen/           generator: go.dev → one JSON file per Go version
data/              embedded JSON files (go1.26.json … go1.27.5.json)
internal/changes/  loading, chronological sorting, filters
```

## License

MIT

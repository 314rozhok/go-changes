# go-changes — what's new in Go

A tiny web service that shows the notable changes and new features of every Go
release from **Go 1.26** up to the current one, in chronological order.

Data comes from the official release notes on [go.dev](https://go.dev/doc/devel/release).
Every Go minor version lives in its **own file**: `data/go1.26.json`, `data/go1.27.json`, …
The files are embedded into the binary, so the server needs no network access.

## Run

```sh
go run ./cmd/server -addr :8080
# open http://localhost:8080
```

## Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | `/` | HTML timeline with search (`?q=simd`) |
| GET | `/api/releases` | JSON: all releases; filters: `?q=`, `?version=1.27` |
| GET | `/healthz` | `ok` |

```sh
curl 'localhost:8080/api/releases?version=1.27'
curl 'localhost:8080/api/releases?q=generic'
```

## Refresh the data

The generator fetches the release index and the per-version notes pages, keeps the
language / tools / runtime / compiler / linker / standard library / ports sections
(the huge "minor library changes" list is skipped) and writes one file per version:

```sh
go run ./cmd/gen -from 1.26 -out data
```

It overwrites `data/go1.NN.json` and picks up new Go minors automatically.

## Data file

```json
{
  "version": "1.27",
  "released": "2026-08-19",
  "url": "https://go.dev/doc/go1.27",
  "latest": "1.27.5",
  "current": true,
  "patches": [{"version": "1.27.1", "released": "2026-09-01"}],
  "sections": [
    {
      "id": "language",
      "title": "Changes to the language",
      "items": [
        {"id": "language", "title": "Changes to the language", "summary": "…", "links": [{"title": "…", "url": "…"}]}
      ]
    }
  ]
}
```

## Layout

```
cmd/gen/        generator: go.dev → data/go1.NN.json
cmd/server/     HTTP server + HTML template
data/           embedded JSON files (one per Go version)
internal/changes/  loading, sorting, filtering
```

## Docker

```sh
docker build -t go-changes .
docker run --rm -p 8080:8080 go-changes
```

## License

MIT

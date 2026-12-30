// Command server serves the "What's new in Go" timeline.
package main

import (
	"embed"
	"encoding/json"
	"flag"
	"html/template"
	"log"
	"net/http"
	"strings"

	"github.com/314rozhok/go-changes/data"
	"github.com/314rozhok/go-changes/internal/changes"
)

//go:embed templates/index.html
var templatesFS embed.FS

type page struct {
	Releases []changes.Release
	Query    string
	Count    int
	Latest   string
}

func main() {
	addr := flag.String("addr", ":8080", "listen address")
	flag.Parse()

	releases, err := changes.Load(data.FS)
	if err != nil {
		log.Fatalf("load release notes: %v", err)
	}
	tmpl, err := template.ParseFS(templatesFS, "templates/index.html")
	if err != nil {
		log.Fatalf("parse templates: %v", err)
	}

	latest := ""
	for _, r := range releases {
		if r.Current {
			latest = r.Version
		}
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		q := strings.TrimSpace(r.URL.Query().Get("q"))
		shown := changes.Filter(releases, q)
		n := 0
		for _, rel := range shown {
			for _, s := range rel.Sections {
				n += len(s.Items)
			}
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := tmpl.Execute(w, page{Releases: shown, Query: q, Count: n, Latest: latest}); err != nil {
			log.Printf("render: %v", err)
		}
	})

	mux.HandleFunc("GET /api/releases", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		shown := changes.Filter(releases, q)
		if v := r.URL.Query().Get("version"); v != "" {
			var one []changes.Release
			for _, rel := range shown {
				if rel.Version == v {
					one = append(one, rel)
				}
			}
			shown = one
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		if err := enc.Encode(shown); err != nil {
			log.Printf("encode: %v", err)
		}
	})

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ok\n"))
	})

	log.Printf("what's new in Go: listening on %s (versions %d, latest %s)", *addr, len(releases), latest)
	if err := http.ListenAndServe(*addr, mux); err != nil {
		log.Fatal(err)
	}
}

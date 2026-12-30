// Package data embeds the generated per-version release notes.
package data

import "embed"

// FS holds one JSON file per Go minor version (go1.26.json, go1.27.json, ...).
//
//go:embed go1.*.json
var FS embed.FS

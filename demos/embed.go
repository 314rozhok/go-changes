// Package demos embeds small runnable programs that showcase selected
// language and library changes. Each demo lives under demos/go1.NN/<item-id>/.
package demos

import "embed"

// FS holds the demo programs: demos/go1.27/uuid/main.go, ...
//
//go:embed go1.*/*/main.go
var FS embed.FS

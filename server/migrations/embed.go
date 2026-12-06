// Package migrations embeds the versioned SQL migrations applied at startup.
package migrations

import "embed"

// FS contains all *.sql migration files. Versions are parsed from the numeric
// filename prefix (for example 0001_init.sql).
//
//go:embed *.sql
var FS embed.FS

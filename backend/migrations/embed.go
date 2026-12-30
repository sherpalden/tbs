// Package migrations embeds the SQL migration files so they ship inside the
// server binary — no separate migration container or file copying at deploy.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS

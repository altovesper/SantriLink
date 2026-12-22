// Package migrations embeds the goose SQL files so the server and the seed
// tool migrate the database without a separate CLI.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS

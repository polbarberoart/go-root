// Package migrations lleva dentro del binario las migraciones SQL de la
// app. Solo las aplica el subcomando migrate (spec image-contract).
package migrations

import "embed"

// FS son las migraciones de goose de la app, en el orden de su número.
//
//go:embed *.sql
var FS embed.FS

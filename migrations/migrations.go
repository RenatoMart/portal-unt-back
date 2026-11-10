package migrations

import "embed"

// FS contiene los .sql que se aplican al arrancar, en orden alfabético.
//
//go:embed *.sql
var FS embed.FS

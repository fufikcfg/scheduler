package migrations

import "embed"

//go:embed *.sql
var SchemaFS embed.FS

//go:embed seed/*.sql
var SeedFS embed.FS

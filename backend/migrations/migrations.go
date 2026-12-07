// Package migrations holds the SQL migrations, applied in file-name order by postgres.Migrate.
// Name: NNNN_<module>_<what>.sql. Never edit one that has shipped; add the next.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS

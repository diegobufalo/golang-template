// Package migrations embarca os arquivos SQL no binário para o auto-migrate.
// Os mesmos arquivos funcionam com o CLI golang-migrate (make migrate-up).
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS

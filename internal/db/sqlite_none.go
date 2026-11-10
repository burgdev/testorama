//go:build srv

// sqlite_none.go — the SRV build's sqlite answer (openspec
// add-serverless-deploy): this flavor is Postgres-only by user ruling
// ("No sqlite" — serverless containers have an ephemeral filesystem, a
// file DB is wrong there anyway), so NO sqlite driver links into the
// binary. openSQLite still exists in db.go (string-built DSN, no driver
// reference) but database/sql has nothing registered for the "sqlite"
// name; the flavor's main refuses a sqlite:// DSN up front with a clear
// error (cmd/testorama-srv), so the unreachable sql.Open path is a
// belt-and-braces "unknown driver" failure, never a silent fallback.
package db

// IsSQLiteBusy is constant false in this flavor: with no driver linked
// no sqlite error can exist. Busy-retry call sites (ingest, tus) simply
// never take the restart path — the only legal DSN here is Postgres.
func IsSQLiteBusy(err error) bool { return false }

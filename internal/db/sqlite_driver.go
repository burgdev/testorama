//go:build !srv

// sqlite_driver.go — the DEFAULT build's sqlite driver (openspec
// add-serverless-deploy): registers modernc.org/sqlite with database/sql
// and answers IsSQLiteBusy from the driver's error type. The srv build
// (sqlite_none.go) links no sqlite driver at all — the import lives here
// so only non-srv binaries pay for the ~10MB pure-Go driver.
package db

import (
	"errors"

	"modernc.org/sqlite" // pure-Go sqlite driver (CGO_ENABLED=0)
)

// IsSQLiteBusy reports whether err is SQLite lock contention — the
// SQLITE_BUSY primary code (5), including the extended forms the driver
// surfaces verbatim: SQLITE_BUSY_RECOVERY (261), SQLITE_BUSY_SNAPSHOT
// (517, the stale-snapshot read-to-write upgrade) and SQLITE_BUSY_TIMEOUT
// (773). busy_timeout only waits out TRANSIENT contention; callers use
// this to decide whether restarting an idempotent transaction (fresh
// snapshot / fresh lock attempt) can converge where waiting cannot.
func IsSQLiteBusy(err error) bool {
	var serr *sqlite.Error
	if errors.As(err, &serr) {
		return serr.Code()&0xff == 5 // sqlite3.SQLITE_BUSY
	}
	return false
}

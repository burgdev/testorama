package obs

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/storage"
)

// Readiness reason codes — failures carry these so a restart policy (or a
// human) can tell "storage gone" from "migrations behind binary".
const (
	ReasonDBPing        = "db-ping"
	ReasonStorageProbe  = "storage-unreachable"
	ReasonConfigInvalid = "config-invalid"
	ReasonMigrationsOld = "migrations-behind-binary"
)

// Check names (the "check" field of a result row).
const (
	CheckDB         = "db"
	CheckStorage    = "storage"
	CheckConfig     = "config"
	CheckMigrations = "migrations"
)

// CheckResult is one readiness probe row.
type CheckResult struct {
	Check  string `json:"check"`
	Status string `json:"status"` // "ok" | "fail"
	Reason string `json:"reason,omitempty"`
}

// Readiness bundles the /readyz probes (spec 11): db ping (READ pool), a
// storage HEAD probe — never a write — config validity and migration
// currency. Everything is a read: readiness must not mutate state.
type Readiness struct {
	DB    *db.DB
	Store storage.Storage
	// ConfigDrift reports the last-good alarm (nil = config valid /
	// statically validated at boot). nil func = always ok.
	ConfigDrift func() error
	// Now allows tests to freeze time; nil = time.Now.
	Now func() time.Time
}

// probeKey is the storage HEAD probe target — the tmp/ layout prefix is
// guaranteed to exist as a namespace (never a real object), so a healthy
// backend answers (false, nil) and an unreachable one answers an error.
// No bytes are written anywhere: readyz NEVER writes (spec 11).
const probeKey = "tmp/readyz-probe"

// Check runs all probes and returns per-check results plus the overall
// verdict. Every failure carries a reason code.
func (r Readiness) Check(ctx context.Context) ([]CheckResult, bool) {
	var out []CheckResult
	ok := true
	fail := func(check, reason string) CheckResult {
		ok = false
		return CheckResult{Check: check, Status: "fail", Reason: reason}
	}

	// 1. DB: ping the READ pool (no statement, no write).
	if err := r.DB.Read.PingContext(ctx); err != nil {
		out = append(out, fail(CheckDB, ReasonDBPing))
	} else {
		out = append(out, CheckResult{Check: CheckDB, Status: "ok"})
	}

	// 2. Storage: HEAD/stat the probe key — a read, never a write probe.
	if _, err := r.Store.Exists(ctx, probeKey); err != nil {
		out = append(out, fail(CheckStorage, ReasonStorageProbe))
	} else {
		out = append(out, CheckResult{Check: CheckStorage, Status: "ok"})
	}

	// 3. Config: the last reload attempt valid? (nil checker = static
	// config, validated at boot.)
	if r.ConfigDrift != nil {
		if err := r.ConfigDrift(); err != nil {
			out = append(out, fail(CheckConfig, ReasonConfigInvalid))
		} else {
			out = append(out, CheckResult{Check: CheckConfig, Status: "ok"})
		}
	} else {
		out = append(out, CheckResult{Check: CheckConfig, Status: "ok"})
	}

	// 4. Migrations: the applied goose version must match the binary's
	// embedded latest (a stale binary against a newer DB fails loudly on
	// the next migrate; a fresh binary against a stale DB is not ready).
	// `WHERE is_applied` (no `= 1`): goose's column is BOOLEAN on
	// Postgres — `= 1` is a type error there ("operator does not exist:
	// boolean = integer"), which made every PG deployment's readyz report
	// migrations-behind-binary forever; the bare truthiness reads 1/0 on
	// SQLite and true/false on PG alike (fix landed with the serverless
	// lane's startup-budget test — the first test that polls readyz to
	// 200 on a real Postgres).
	if applied, err := appliedMigration(ctx, r.DB); err != nil {
		out = append(out, fail(CheckMigrations,
			ReasonMigrationsOld+" (version table unreadable)"))
	} else if want := db.LatestEmbeddedMigration(); applied < want {
		out = append(out, fail(CheckMigrations,
			fmt.Sprintf("%s (applied %d, embedded %d)", ReasonMigrationsOld, applied, want)))
	} else {
		out = append(out, CheckResult{Check: CheckMigrations, Status: "ok"})
	}

	return out, ok
}

// appliedMigration reads the highest applied goose version (doctor's
// check, read-only).
func appliedMigration(ctx context.Context, d *db.DB) (int, error) {
	var v sql.NullInt64
	err := d.Read.QueryRowContext(ctx,
		`SELECT MAX(version_id) FROM goose_db_version WHERE is_applied`).Scan(&v)
	if err != nil {
		return 0, err
	}
	return int(v.Int64), nil
}

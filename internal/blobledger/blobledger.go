// Package blobledger owns the blobs ledger (fable B3-04). Before this
// seam existed, `blobs` was mutated from eleven hand-copied statements
// across five packages, and the copies had drifted where it counted:
// the GC sweep marked THREE referrer tables while the quota reconcile
// counted TWO — a blob referenced only by run_artifacts had its ledger
// row refcount-zeroed and deleted on every pass, quietly escaping
// quota (the bytes stayed, the accounting did not).
//
// The law here: Referrers is the ONE list of tables that reference
// blobs. It generates every referrer-aware SQL shape — the reconcile's
// drift scan, refcount recompute, missing-row inserts and deletion
// guard; the sweep's mark scan, pre-delete recheck and orphan check.
// A fourth referrer becomes one entry. Raw `INSERT INTO blobs` /
// `UPDATE blobs` / `DELETE FROM blobs` outside this package is a bug
// (TestBlobLedgerSingleOwner enforces it; test fixtures are exempt).
//
// The package imports the db package only (the data-plane law), and
// every helper takes the caller's transaction so the mutations compose
// exactly where they used to (same transactions, one seam).
package blobledger

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"strings"

	"github.com/burgdev/testorama/internal/db"
)

// Execer is the write surface *sql.DB and *sql.Tx share.
type Execer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// Querier is the single-row read surface *sql.DB and *sql.Tx share.
type Querier interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// RowsQuerier is the row-set read surface *sql.DB and *sql.Tx share (the
// registry probe).
type RowsQuerier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

// Referrer describes ONE table that references blobs on the blob plane.
type Referrer struct {
	// Table is the referencing table.
	Table string
	// Live is the live-ref predicate over the alias `t` ("" = every row
	// is a live ref). Tombstoned rows are not live refs.
	Live string
	// Any is the any-row predicate over `t` for the orphan check and the
	// reconcile's deletion guard ("" = any row references the blob — a
	// tombstoned referrer row still pins the ledger row until the row
	// itself cascades away). It carries non-predicate guards like
	// run_artifacts' pending `hash != ''` when they apply to every row.
	Any string
	// MissingRows is the reconcile's missing-ledger-row leg: a SELECT of
	// (org_id, hash, size, stored_at, n) over live refs that have no
	// blobs row (legacy puts, crashed writes).
	MissingRows string
	// HashCol is the table's hash column when it is not literally
	// "hash" (spaces' icon reference lives in icon_hash). "" = "hash".
	HashCol string
}

// hashCol is the referrer's hash column name.
func (r Referrer) hashCol() string {
	if r.HashCol == "" {
		return "hash"
	}
	return r.HashCol
}

// Referrers is the ONE list (the package law): result attachments,
// case-comment attachments, and run-level artifacts — the same three
// tables the sweep's mark scan knew about, now driving the reconcile
// too.
var Referrers = []Referrer{
	{
		Table: "attachments",
		Live:  "t.deleted_at IS NULL",
		// all_packed (add-ingest-batch-packs): 1 when every live ref of the
		// group names a pack member (a ref under p/ with a packs/ segment —
		// no blob key can match); the reconcile's re-created row carries
		// 'pack' only when every leg's minimum is 1.
		MissingRows: `SELECT org_id, hash, size, stored_at, COUNT(*) n,
			MIN(CASE WHEN ref LIKE 'p/%/packs/%' THEN 1 ELSE 0 END) AS all_packed FROM attachments
			WHERE deleted_at IS NULL AND NOT EXISTS
				(SELECT 1 FROM blobs b WHERE b.org_id = attachments.org_id AND b.hash = attachments.hash)
			GROUP BY org_id, hash, size, stored_at`,
	},
	{
		Table: "case_comment_attachments",
		MissingRows: `SELECT c.org_id, c.hash, c.size, cc.created_at, COUNT(*) n, 0 AS all_packed FROM case_comment_attachments c
			JOIN case_comments cc ON cc.id = c.comment_id
			WHERE NOT EXISTS
				(SELECT 1 FROM blobs b WHERE b.org_id = c.org_id AND b.hash = c.hash)
			GROUP BY c.org_id, c.hash, c.size, cc.created_at`,
	},
	{
		Table: "run_artifacts",
		Live:  "t.deleted_at IS NULL AND t.hash != ''",
		Any:   "t.hash != ''",
		MissingRows: `SELECT org_id, hash, size, created_at, COUNT(*) n,
			MIN(CASE WHEN ref LIKE 'p/%/packs/%' THEN 1 ELSE 0 END) AS all_packed FROM run_artifacts
			WHERE hash != '' AND deleted_at IS NULL AND NOT EXISTS
				(SELECT 1 FROM blobs b WHERE b.org_id = run_artifacts.org_id AND b.hash = run_artifacts.hash)
			GROUP BY org_id, hash, size, created_at`,
	},
	{
		// Space icons (fix-nav-selectors): one live ref per space — a set
		// replaces (old hash unrefs in the same tx), a space delete cascades
		// the row. An icon-less row (hash '') is no ref at all. The hash
		// lives in icon_hash (HashCol), size mirrors icon_size, the
		// timestamp icon_at.
		Table:   "spaces",
		Live:    "t.icon_hash != ''",
		Any:     "t.icon_hash != ''",
		HashCol: "icon_hash",
		MissingRows: `SELECT org_id, icon_hash AS hash, icon_size AS size, icon_at AS stored_at, COUNT(*) n, 0 AS all_packed FROM spaces
			WHERE icon_hash != '' AND NOT EXISTS
				(SELECT 1 FROM blobs b WHERE b.org_id = spaces.org_id AND b.hash = spaces.icon_hash)
			GROUP BY org_id, icon_hash, icon_size, icon_at`,
	},
}

// livePredicate renders the referrer's live predicate with its `t.`
// prefix stripped, for tables aliased to their own name.
func (r Referrer) livePredicate() string {
	if r.Live == "" {
		return ""
	}
	return strings.ReplaceAll(r.Live, "t.", "")
}

// anyPredicate is livePredicate for the Any predicate.
func (r Referrer) anyPredicate() string {
	if r.Any == "" {
		return ""
	}
	return strings.ReplaceAll(r.Any, "t.", "")
}

// liveGroupLegs builds one per-referrer GROUP BY leg for the drift
// scan's live-refs subquery (org_id, hash, n).
func liveGroupLegs() []string {
	out := make([]string, 0, len(Referrers))
	for _, r := range Referrers {
		q := "SELECT org_id, " + r.hashCol() + " AS hash, COUNT(*) n FROM " + r.Table
		if pred := r.livePredicate(); pred != "" {
			q += " WHERE " + pred
		}
		q += " GROUP BY org_id, " + r.hashCol()
		out = append(out, q)
	}
	return out
}

// LiveCountExpr builds the correlated live-ref count over a blobs row
// alias (e.g. "b"): the SUM of one COUNT(*) subquery per referrer. This
// is the reconcile's truth expression — refcounts and drift scans both
// read it.
func LiveCountExpr(blobsAlias string) string {
	parts := make([]string, 0, len(Referrers))
	for _, r := range Referrers {
		pred := ""
		if r.Live != "" {
			pred = " AND " + strings.ReplaceAll(r.Live, "t.", r.Table[0:1]+".")
		}
		parts = append(parts, fmt.Sprintf(
			"(SELECT COUNT(*) FROM %s %s WHERE %s.%s = %s.hash AND %s.org_id = %s.org_id%s)",
			r.Table, r.Table[0:1], r.Table[0:1], r.hashCol(), blobsAlias, r.Table[0:1], blobsAlias, pred))
	}
	return strings.Join(parts, " + ")
}

// MarkScans returns the sweep's mark queries: one DISTINCT (org_id,
// hash) scan per referrer over its LIVE refs.
func MarkScans() []string {
	out := make([]string, 0, len(Referrers))
	for _, r := range Referrers {
		q := "SELECT DISTINCT t.org_id, t." + r.hashCol() + " AS hash FROM " + r.Table + " t"
		if pred := r.livePredicate(); pred != "" {
			q += " WHERE " + pred
		}
		out = append(out, q)
	}
	return out
}

// LiveRefs counts the LIVE references to one (org, hash) blob across
// every referrer — the sweep's pre-delete recheck (the mark set is
// stale by design; this is the fresh answer).
func LiveRefs(ctx context.Context, q Querier, rebind func(string) string, org, hash string) (int64, error) {
	var n int64
	err := q.QueryRowContext(ctx, rebind(
		"SELECT "+strings.Join(liveCountTerms("?", "?"), " + ")),
		countScanArgs(org, hash)...).Scan(&n)
	return n, err
}

// HasAnyRef reports whether ANY referrer row (live or tombstoned)
// references the blob — the orphan check. A crashed ingest's blob with
// no referrer row at all is orphaned.
func HasAnyRef(ctx context.Context, q Querier, rebind func(string) string, org, hash string) (bool, error) {
	var n int64
	err := q.QueryRowContext(ctx, rebind(
		"SELECT "+strings.Join(anyCountTerms("?", "?"), " + ")),
		countScanArgs(org, hash)...).Scan(&n)
	return n > 0, err
}

// liveCountTerms builds per-referrer COUNT(*) terms parameterized on
// (org, hash) — one pair of placeholders per referrer, args in the same
// order (see countScanArgs).
func liveCountTerms(orgPh, hashPh string) []string {
	out := make([]string, 0, len(Referrers))
	for _, r := range Referrers {
		pred := ""
		if p := r.livePredicate(); p != "" {
			pred = " AND " + p
		}
		out = append(out, fmt.Sprintf("(SELECT COUNT(*) FROM %s WHERE org_id = %s AND %s = %s%s)",
			r.Table, orgPh, r.hashCol(), hashPh, pred))
	}
	return out
}

// anyCountTerms is liveCountTerms over the Any predicate.
func anyCountTerms(orgPh, hashPh string) []string {
	out := make([]string, 0, len(Referrers))
	for _, r := range Referrers {
		pred := ""
		if p := r.anyPredicate(); p != "" {
			pred = " AND " + p
		}
		out = append(out, fmt.Sprintf("(SELECT COUNT(*) FROM %s WHERE org_id = %s AND %s = %s%s)",
			r.Table, orgPh, r.hashCol(), hashPh, pred))
	}
	return out
}

// countScanArgs repeats the (org, hash) pair once per referrer, in the
// order liveCountTerms/anyCountTerms emit their placeholders.
func countScanArgs(org, hash string) []any {
	out := make([]any, 0, len(Referrers)*2)
	for range Referrers {
		out = append(out, org, hash)
	}
	return out
}

// --- the missing flag and the registry's answer (fix-storage-trust-registered-blobs) ---

// Standing is one (org, hash) ledger row as the registry answers it.
// Registered needs all three clauses (design §2): the row exists (the
// witness of the write order — every row is written after its object's
// write completed), its refcount is above zero (the sweep deletes only
// in the refcount = 0 state, so a writer that trusted that row could skip
// its write into the sweep's window), and it is not flagged missing (the
// flag is the ledger's own statement that the object is gone).
type Standing struct {
	Refcount       int64
	CompressedSize int64
	MissingAt      int64
	// StoredAs says where the hash's canonical copy lives (openspec
	// add-ingest-batch-packs): "blob" — an object exists, or is trusted
	// to, at the hash's blob key; "pack" — only pack members exist.
	StoredAs string
	// Place is the storage root that holds the blob's object (openspec
	// add-cold-storage-tier): PlaceHot or PlaceCold. A pack row's place
	// says nothing.
	Place string
}

// Registered reports whether the row is trusted to skip a write: a BLOB
// row only. A pack row says the bytes exist as pack members and nothing
// stands at the blob key, so a blob-plane writer writes the object (the
// row becomes blob; the packed references keep serving from their members).
// And a HOT row only: a cold hash uploaded again is written hot, because
// the content is in hand and in use again (add-cold-storage-tier C16).
func (s Standing) Registered() bool {
	return s.Refcount > 0 && s.MissingAt == 0 && s.StoredAs == StoredAsBlob && s.Place == PlaceHot
}

// Where a hash's canonical copy lives (the blobs.stored_as column).
const (
	StoredAsBlob = "blob"
	StoredAsPack = "pack"
)

// The storage root that holds an object (the blobs.place and
// raw_packs.place columns).
const (
	PlaceHot  = "hot"
	PlaceCold = "cold"
)

// registryChunk is the bounded IN-list of the registry probe (the
// bounded IN-list law every ingest probe follows).
const registryChunk = 500

// Registered asks the ledger ONCE per chunk for the pass's distinct
// hashes: the answer carries one Standing per hash that HAS a row (its
// compressed_size where known); a hash absent from the answer has no row.
// The blob write's door (internal/blobstore) reads it before any write:
// a registered hash lands no storage request; every other hash writes
// once and its landing runs Landed below where the row stands. A read on
// the caller's querier (the read pool, or the open batch transaction).
func Registered(ctx context.Context, q RowsQuerier, rebind func(string) string, org string, hashes []string) (map[string]Standing, error) {
	out := make(map[string]Standing, len(hashes))
	for start := 0; start < len(hashes); start += registryChunk {
		end := start + registryChunk
		if end > len(hashes) {
			end = len(hashes)
		}
		batch := hashes[start:end]
		ph := make([]string, 0, len(batch))
		args := make([]any, 0, len(batch)+1)
		args = append(args, org)
		for _, h := range batch {
			ph = append(ph, "?")
			args = append(args, h)
		}
		if err := func() error {
			rows, err := q.QueryContext(ctx, rebind(
				"SELECT hash, refcount, compressed_size, missing_at, stored_as, place FROM blobs WHERE org_id = ? AND hash IN ("+
					strings.Join(ph, ",")+")"), args...)
			if err != nil {
				return fmt.Errorf("blobledger: registered probe: %w", err)
			}
			defer func() { _ = rows.Close() }()
			for rows.Next() {
				var h string
				var s Standing
				if serr := rows.Scan(&h, &s.Refcount, &s.CompressedSize, &s.MissingAt, &s.StoredAs, &s.Place); serr != nil {
					return fmt.Errorf("blobledger: registered probe: %w", serr)
				}
				out[h] = s
			}
			return rows.Err()
		}(); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// Landed records a landing through any writer: it clears the hash's
// missing flag, records the stored size where the row's is unknown or
// the row was flagged or cold, sets stored_as to blob — an object now
// stands at the blob key whatever stood before (a pack row becomes a
// blob row; the packed references keep serving from their members) —
// and sets the place hot with now as placed_at, because every write goes
// hot (add-cold-storage-tier C16). A row with no live reference is a
// target too: with its old times the copy just written would qualify for
// the same night's move. ONE statement that changes nothing otherwise.
// Run only where a row stands: with no row the caller's Ref inserts it
// with its size (on SQLite the write pool is one `immediate` connection,
// and an UPDATE matching nothing still takes the lock for a turn). A
// PACK row is always a target: its stored size was a member's, and the
// object that just landed is the blob's. The landing is true as soon as
// the PUT completed, so it opens no transaction of its own: ex is the
// caller's executor — the open transaction where one is held (the batch
// transaction of insertRunArtifactsTx, whose writer IS the write pool's
// one connection), the write pool otherwise. Reports whether it wrote.
func Landed(ctx context.Context, ex Execer, rebind func(string) string,
	org, hash string, storedSize, now int64) (bool, error) {
	const target = `(missing_at > 0 OR compressed_size = 0 OR stored_as = '` + StoredAsPack + `' OR place = '` + PlaceCold + `' OR refcount = 0)`
	res, err := ex.ExecContext(ctx, rebind(`
		UPDATE blobs SET
			missing_at = 0,
			stored_as = '`+StoredAsBlob+`',
			place = '`+PlaceHot+`',
			placed_at = ?,
			compressed_size = CASE
				WHEN ? > 0 AND (missing_at > 0 OR compressed_size = 0 OR stored_as = '`+StoredAsPack+`' OR place = '`+PlaceCold+`') THEN ?
				ELSE compressed_size END
		WHERE org_id = ? AND hash = ? AND `+target),
		now, storedSize, storedSize, org, hash)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// ClearMissing clears a row's missing flag and nothing else: the object
// was found back where the row says, or in the other root. Clearing is
// not a landing (add-cold-storage-tier C17): the place stays. Reports
// whether it wrote.
func ClearMissing(ctx context.Context, ex Execer, rebind func(string) string, org, hash string) (bool, error) {
	res, err := ex.ExecContext(ctx, rebind(
		`UPDATE blobs SET missing_at = 0 WHERE org_id = ? AND hash = ? AND missing_at > 0`), org, hash)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// --- the place (add-cold-storage-tier) -------------------------------------------

// MoveToCold is the move's RECORD step (design §4 step 3): one UPDATE
// that sets the place cold, guarded on the whole condition of the move as
// it stands in the row — hot, unflagged, a blob, still referenced, and
// neither read (accessBefore, unix seconds), written nor changed in
// place (writtenBefore, unix ms) since the cutoff. Zero rows means the
// object was read, landed or died meanwhile: it stays hot.
func MoveToCold(ctx context.Context, ex Execer, rebind func(string) string,
	org, hash string, accessBefore, writtenBefore, now int64) (bool, error) {
	res, err := ex.ExecContext(ctx, rebind(`
		UPDATE blobs SET place = '`+PlaceCold+`', placed_at = ?
		WHERE org_id = ? AND hash = ? AND place = '`+PlaceHot+`' AND missing_at = 0
			AND stored_as = '`+StoredAsBlob+`' AND refcount > 0
			AND last_accessed_at < ? AND stored_at < ? AND placed_at < ?`),
		now, org, hash, accessBefore, writtenBefore, writtenBefore)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// SetPlace corrects a row's place to where its object was found (the
// sweep, design §6.2). Guarded on the other place, so a row that already
// says so is not rewritten. Reports whether it wrote.
func SetPlace(ctx context.Context, ex Execer, rebind func(string) string,
	org, hash, place string, now int64) (bool, error) {
	res, err := ex.ExecContext(ctx, rebind(
		`UPDATE blobs SET place = ?, placed_at = ? WHERE org_id = ? AND hash = ? AND place <> ?`),
		place, now, org, hash, place)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// anyColdScan is AnyCold's statement. 'cold' (PlaceCold) is written out,
// not bound: the partial indexes are `WHERE place = 'cold'`, and Postgres
// cannot use them in the generic plan it may settle on for a prepared
// statement, so a bound place reads every hot row.
const anyColdScan = `SELECT CASE WHEN
	EXISTS (SELECT 1 FROM blobs WHERE place = 'cold')
	OR EXISTS (SELECT 1 FROM raw_packs WHERE place = 'cold')
	THEN 1 ELSE 0 END`

// AnyCold reports whether any blob or pack row says cold: the one look
// the boot makes without a cold root, and half of the cold root's
// UNAVAILABLE (design §2.3). Both arms answer from a partial index that
// holds the cold rows alone.
func AnyCold(ctx context.Context, q Querier) (bool, error) {
	var n int64
	err := q.QueryRowContext(ctx, anyColdScan).Scan(&n)
	return n == 1, err
}

// FlagMissing flags a row missing: sets missing_at on an unflagged row,
// whatever its refcount (a read of a tombstoned row whose bytes are gone
// is a miss too — the report's truth table reads it, nothing else does).
// Reports whether it wrote: a flag is set, never cleared, by a read, and
// at most one write per row lands between two clears (the reader reads
// the row first and calls this only for an unflagged one, so a storm of
// misses on one hash costs one write and a miss on an unregistered key
// costs none).
func FlagMissing(ctx context.Context, ex Execer, rebind func(string) string, org, hash string, now int64) (bool, error) {
	res, err := ex.ExecContext(ctx, rebind(
		`UPDATE blobs SET missing_at = ? WHERE org_id = ? AND hash = ? AND missing_at = 0`), now, org, hash)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// --- the mutation seam ---------------------------------------------------------

// Ref records one live reference: the canonical ledger upsert. size is
// the uncompressed byte count (usage truth); compressed the stored size
// where the storage layer reports one (0 when it does not). On conflict
// the refcount increments and a zero size/compressed_size heals from
// this ref's values — never overwriting a known size with 0.
func Ref(ctx context.Context, ex Execer, rebind func(string) string,
	org, hash string, size, compressed, now int64) error {
	_, err := ex.ExecContext(ctx, rebind(`
		INSERT INTO blobs (org_id, hash, size, compressed_size, refcount, stored_at)
		VALUES (?, ?, ?, ?, 1, ?)
		ON CONFLICT (org_id, hash) DO UPDATE SET
			refcount = blobs.refcount + 1,
			size = CASE WHEN blobs.size = 0 THEN excluded.size ELSE blobs.size END,
			compressed_size = CASE WHEN blobs.compressed_size = 0 THEN excluded.compressed_size ELSE blobs.compressed_size END`),
		org, hash, size, compressed, now)
	return err
}

// RefPacked is Ref for a PACKED reference (openspec add-ingest-batch-packs,
// design §7): it creates the row with stored_as 'pack' — the hash's bytes
// exist only as pack members — and never changes an existing row's value
// (a blob row stays blob; its object stands). The refcount law is Ref's.
func RefPacked(ctx context.Context, ex Execer, rebind func(string) string,
	org, hash string, size, compressed, now int64) error {
	_, err := ex.ExecContext(ctx, rebind(`
		INSERT INTO blobs (org_id, hash, size, compressed_size, refcount, stored_at, stored_as)
		VALUES (?, ?, ?, ?, 1, ?, '`+StoredAsPack+`')
		ON CONFLICT (org_id, hash) DO UPDATE SET
			refcount = blobs.refcount + 1,
			size = CASE WHEN blobs.size = 0 THEN excluded.size ELSE blobs.size END,
			compressed_size = CASE WHEN blobs.compressed_size = 0 THEN excluded.compressed_size ELSE blobs.compressed_size END`),
		org, hash, size, compressed, now)
	return err
}

// Unref hands one reference back: the floor-at-zero decrement (drift
// can only overcount, never below).
func Unref(ctx context.Context, ex Execer, rebind func(string) string, org, hash string) error {
	_, err := ex.ExecContext(ctx, rebind(`
		UPDATE blobs SET refcount = CASE WHEN refcount > 0 THEN refcount - 1 ELSE 0 END
		WHERE org_id = ? AND hash = ?`), org, hash)
	return err
}

// UnrefByRow hands one reference back identified by a referrer ROW: the
// tombstone lanes' shape (the row still carries its org_id/hash after
// deleted_at is set). table must be one of the Referrers.
func UnrefByRow(ctx context.Context, ex Execer, rebind func(string) string, table, id string) error {
	_, err := ex.ExecContext(ctx, rebind(`
		UPDATE blobs SET refcount = CASE WHEN refcount > 0 THEN refcount - 1 ELSE 0 END
		WHERE (org_id, hash) = (SELECT org_id, hash FROM `+table+` WHERE id = ?)`), id)
	return err
}

// DropRowIfUnreferenced removes the ledger row after the object itself
// was deleted — guarded on refcount = 0 (a reference that already
// landed keeps its row; the sweep's confession after it, not this
// drop's outcome, flags a live object it deleted).
func DropRowIfUnreferenced(ctx context.Context, ex Execer, rebind func(string) string, org, hash string) error {
	_, err := ex.ExecContext(ctx, rebind(
		`DELETE FROM blobs WHERE org_id = ? AND hash = ? AND refcount = 0`), org, hash)
	return err
}

// --- the reconcile ---------------------------------------------------------------

// The reconcile's four statements, built ONCE from the Referrers list
// at package init (the gc.go pattern: generated-from-constants SQL,
// never per-call interpolation — the values that vary are bound as
// arguments; only the referrer list shapes the text).
var (
	reconcileDriftScan = fmt.Sprintf(`
		SELECT b.hash, b.refcount, COALESCE(live.n, 0)
		FROM blobs b
		LEFT JOIN (SELECT org_id, hash, SUM(n) n FROM (
			%s
		) u GROUP BY org_id, hash) live
			ON live.hash = b.hash AND live.org_id = b.org_id
		WHERE b.refcount <> COALESCE(live.n, 0)`, strings.Join(liveGroupLegs(), "\n\t\t\tUNION ALL\n\t\t\t"))

	reconcileRefcounts = fmt.Sprintf(`
		UPDATE blobs SET refcount = %s
		WHERE refcount <> %s`, LiveCountExpr("blobs"), LiveCountExpr("blobs"))

	reconcileInserts = fmt.Sprintf(`
		INSERT INTO blobs (org_id, hash, size, compressed_size, refcount, stored_at, stored_as)
		SELECT org_id, hash, MAX(size), 0, SUM(n), MIN(stored_at),
			CASE WHEN MIN(all_packed) = 1 THEN '`+StoredAsPack+`' ELSE '`+StoredAsBlob+`' END FROM (
			%s
		) live GROUP BY org_id, hash`, strings.Join(referrerMissingLegs(), "\n\t\t\tUNION ALL\n\t\t\t"))

	reconcileDeletes = fmt.Sprintf(`DELETE FROM blobs WHERE %s`, strings.Join(referrerPinGuards(), "\n\t\tAND "))
)

// referrerMissingLegs collects the Referrers' step-2 SELECTs.
func referrerMissingLegs() []string {
	legs := make([]string, 0, len(Referrers))
	for _, r := range Referrers {
		legs = append(legs, r.MissingRows)
	}
	return legs
}

// referrerPinGuards builds the step-3 NOT EXISTS guards: every
// referrer's ANY row pins the ledger row.
func referrerPinGuards() []string {
	guards := make([]string, 0, len(Referrers))
	for _, r := range Referrers {
		pred := ""
		if p := r.anyPredicate(); p != "" {
			pred = " AND " + p
		}
		guards = append(guards, fmt.Sprintf(
			"NOT EXISTS (SELECT 1 FROM %s t WHERE t.%s = blobs.hash AND t.org_id = blobs.org_id%s)",
			r.Table, r.hashCol(), pred))
	}
	return guards
}

// Reconcile re-derives the ledger from the referrer rows, all THREE
// tables (the B3-04 fix — the old copy counted two): refcounts are
// recomputed, live hashes missing a row are inserted, and rows nothing
// references anymore are dropped. Returns (fixes, driftedHashesSeen) —
// the drift count is reported BEFORE fixing so operators see it even
// when the fix is a no-op difference.
func Reconcile(ctx context.Context, d *db.DB, log *slog.Logger) (fixes, drifted int64, err error) {
	if log == nil {
		log = slog.Default()
	}
	rows, qerr := d.Read.QueryContext(ctx, reconcileDriftScan)
	if qerr != nil {
		return 0, 0, fmt.Errorf("blobledger: reconcile drift scan: %w", qerr)
	}
	defer rows.Close()
	var examples []string
	for rows.Next() {
		var h string
		var have, want int64
		if serr := rows.Scan(&h, &have, &want); serr != nil {
			return 0, 0, serr
		}
		drifted++
		if len(examples) < 5 {
			examples = append(examples, fmt.Sprintf("%s(%d→%d)", shortHash(h), have, want))
		}
	}
	if rerr := rows.Err(); rerr != nil {
		return 0, 0, rerr
	}
	if drifted > 0 {
		log.Warn("blobledger: ledger drift reconciled", "hashes", drifted, "examples", strings.Join(examples, ", "))
	}

	// (1) refcounts ← live refs (portable correlated update). The WHERE
	// guard narrows the write to drifted rows AND closes the lost-update
	// race with a concurrent put: an unguarded UPDATE recomputes every
	// row from this statement's snapshot, so on PG READ COMMITTED a put
	// that commits mid-scan gets its refcount+1 overwritten with the
	// stale count. With the guard, a row whose count already matches is
	// never a target.
	if _, err := d.Write.ExecContext(ctx, reconcileRefcounts); err != nil {
		return fixes, drifted, fmt.Errorf("blobledger: reconcile refcounts: %w", err)
	}
	// (2) missing rows for live hashes (legacy puts, crashed writes).
	res, err := d.Write.ExecContext(ctx, reconcileInserts)
	if err != nil {
		return fixes, drifted, fmt.Errorf("blobledger: reconcile inserts: %w", err)
	}
	if n, _ := res.RowsAffected(); n > 0 {
		fixes += n
		log.Warn("blobledger: ledger rows re-created for live hashes", "rows", n)
	}
	// (3) rows nothing references anymore (their object died with the
	// last referrer's cascade; a refcount=0 row with only tombstoned
	// refs is kept until those rows cascade away — it counts toward
	// nothing). Every referrer's ANY row pins the ledger row.
	res, err = d.Write.ExecContext(ctx, reconcileDeletes)
	if err != nil {
		return fixes, drifted, fmt.Errorf("blobledger: reconcile deletes: %w", err)
	}
	if n, _ := res.RowsAffected(); n > 0 {
		fixes += n
	}
	return fixes + drifted, drifted, nil
}

func shortHash(h string) string {
	if len(h) > 12 {
		return h[:12]
	}
	return h
}

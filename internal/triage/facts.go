package triage

// facts.go — the typed fingerprint FACTS layer (openspec
// add-fingerprint-types; add-detector-interface: the sync DETECTORS'
// seeding): result_fingerprints rows, one (fp_type, hash) pair per
// registered sync type per FAILING result, seeded at ingest in the
// result's own transaction and healed idempotently by the async
// consumer. The raw signature stays the source of truth; these rows
// are the point-lookup form the registry claims, the alternate-anchor
// query and the plugin storage all read.
//
// The millions bar: N rows per failure bounded by the registered sync
// types (the builtin four + the message identity always; async types
// only when the project's policy gates them on) — passing results
// never touch this table, and retention rides the results (ON DELETE
// CASCADE; no facts-specific GC exists or is wanted).

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

// FactSeedInput is one failing result's text — everything the builtin
// hash formulas need (the ingest stamp and the consumer's heal pass
// both fill it from the row they already hold) — plus the project's
// ACTIVE sync types (add-detection-policy's active-set ruling): the
// seeding filter. nil = seed every registered sync type (the legacy
// full set — the claim-release fallback and hand-built callers).
type FactSeedInput struct {
	ProjectID string
	ResultID  string
	Status    string
	Message   string
	Trace     string
	StableKey string
	// ActiveSync filters syncDetectorFacts to the project's active set
	// (activeSyncTypes — the default [top, bottom] + the coherence
	// extension + the message backbone). Callers holding a resolved
	// FingerprintConfig set it; nil seeds the full registered set.
	ActiveSync []string
}

// SeedResultFingerprintsTx writes the SYNC detectors' typed facts of
// one failing result inside the CALLER'S transaction (the ingest stamp
// runs it in the same tx as the result INSERT — the facts are part of
// the insert, like message_key; the consumer's heal pass runs it in
// its own tx). THE DETECTOR MIGRATION (add-detector-interface): the
// builtin four + the message identity now arrive through the
// registered detectors' batched Detect — byte-identical formulas, the
// equivalence oracle's gate. Idempotent by the (result_id, fp_type) PK:
// a replayed ingest or a re-polled event writes nothing. Rows already
// present are NEVER rewritten — facts are frozen at ingest (the flip
// law: storage never changes after the write).
func (s *Service) SeedResultFingerprintsTx(ctx context.Context, tx *sql.Tx, in FactSeedInput) error {
	facts := s.syncDetectorFacts(ctx, in)
	now := nowMillis()
	for _, f := range facts {
		// THE IDENTITY STAMP (add-async-detector-substrate): the sync
		// builtins write ('', '') — gen-0, the formula itself the
		// producer — and the conflict target is the versioned four-column
		// PK.
		if _, err := tx.ExecContext(ctx, s.db.Rebind(
			`INSERT INTO result_fingerprints (result_id, org_id, project_id, fp_type, detector_id, fp_gen, hash, created_at)
			 VALUES (?, (SELECT COALESCE(org_id,'org_00000000000000000000000001') FROM test_results WHERE id = ?), ?, ?, '', '', ?, ?)
			 ON CONFLICT (result_id, fp_type, detector_id, fp_gen) DO NOTHING`),
			in.ResultID, in.ResultID, in.ProjectID, f.Type, f.Hash, now); err != nil {
			return fmt.Errorf("seed result fingerprint %s [%s]: %w", in.ResultID, f.Type, err)
		}
	}
	return nil
}

// syncDetectorFacts computes the ACTIVE sync detectors' facts for one
// result (the registry's answer, in registration order — the seeded
// set is the project's activeSyncTypes answer: the active windows
// (default [top, bottom]) + the message identity, the owner's
// storage ruling — 2 window rows per failure usually, the case
// windows only where opted in). A sync detector that errors
// contributes nothing and logs rate-limited — a broken detector must
// never fail the ingest transaction; its types are simply absent and
// matching falls back (the same degraded posture the async paths
// carry). The shipped builtins cannot error.
func (s *Service) syncDetectorFacts(ctx context.Context, in FactSeedInput) []TypedFingerprint {
	var active map[string]bool
	if in.ActiveSync != nil {
		active = make(map[string]bool, len(in.ActiveSync))
		for _, t := range in.ActiveSync {
			active[t] = true
		}
	}
	req := FingerprintRequest{
		ProjectID: in.ProjectID, ResultID: in.ResultID,
		Status: in.Status, Message: in.Message, Trace: in.Trace, StableKey: in.StableKey,
	}
	var out []TypedFingerprint
	for _, d := range s.detectors.Detectors() {
		if d.Placement() != PlacementSync {
			continue // the async placement: the consumer's batched pre-pass, never here
		}
		if active != nil && !detectorTypesActive(d, active) {
			// the DETECTOR-granularity skip (add-assertion-strict): a sync
			// detector whose registered types are ALL outside the caller's
			// ActiveSync filter is not called at all — stock projects (the
			// default active set) never pay the fifth render. The
			// nil-ActiveSync callers (the legacy full set — the pre-facts
			// branch of shapesOfResultTx) still get every detector, which is
			// correct there: the full set is the full set.
			continue
		}
		ans, err := d.Detect(ctx, []FingerprintRequest{req}, nil)
		if err != nil {
			s.hookFallbackWarn(d.ID(), "sync detector failed: its types store nothing this result ("+err.Error()+")")
			continue
		}
		for _, a := range ans {
			if a.ResultID != in.ResultID {
				continue // a detector answers only its batch — a foreign row never lands
			}
			for _, f := range a.Facts {
				if f.Hash == "" {
					continue // an empty hash never enters the registry
				}
				if active != nil && !active[f.Type] {
					continue // the active-set ruling: only the project's active types seed
				}
				out = append(out, f)
			}
		}
	}
	return out
}

// fpQuerier lives in fpolicy.go (the settings-read seam); facts.go
// reuses it for row reads through the wider factsQuerier (Query +
// QueryRow — both *sql.Tx and the pools satisfy it).
type factsQuerier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// resultFactsTx loads one result's stored facts (a single point read on
// the PK — the claims writer and the alternate-anchor query's input).
// Works on both *sql.Tx and the read pool through the same seam.
func resultFactsTx(ctx context.Context, q factsQuerier, rebind func(string) string, resultID string) ([]TypedFingerprint, error) {
	rows, err := q.QueryContext(ctx, rebind(
		`SELECT fp_type, hash FROM result_fingerprints WHERE result_id = ? ORDER BY fp_type`), resultID)
	if err != nil {
		return nil, fmt.Errorf("load result fingerprints %s: %w", resultID, err)
	}
	defer func() { _ = rows.Close() }()
	out := []TypedFingerprint{}
	for rows.Next() {
		var f TypedFingerprint
		if err := rows.Scan(&f.Type, &f.Hash); err != nil {
			return nil, fmt.Errorf("scan result fingerprint: %w", err)
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

// resultFactsIncompleteTx answers whether a result's SYNC fact set is
// INCOMPLETE — fewer rows among the registered sync types than the
// registry expects (the heal check: a pre-change result carrying the
// four builtin rows plus a PLUGIN row counts FOUR against the sync
// set, so its missing message fact heals — the count deliberately
// ignores async-family rows, they must never mask a sync gap; the fix
// round's must-fix 2). One indexed count over the PK's few rows,
// never a scan.
func resultFactsIncompleteTx(ctx context.Context, q factsQuerier, rebind func(string) string, resultID string, syncTypes []string) (bool, error) {
	if len(syncTypes) == 0 {
		return false, nil
	}
	// THE HOLE RULE (the S3 review's fix 1): a HOLE-ABLE type
	// (assertion_strict) legitimately has NO row for a trace-less
	// failure (its §6 no-fact) — counting it as expected would mark
	// such results incomplete forever and churn write-tx re-renders
	// whose inserts all no-op. The incompleteness bar is the
	// ALWAYS-PRESENT sync types only; a strict row, when present,
	// simply pads the count harmless above the bar.
	expected := 0
	for _, t := range syncTypes {
		if t != FPTypeAssertionStrict {
			expected++
		}
	}
	if expected == 0 {
		return false, nil
	}
	ph := make([]string, len(syncTypes))
	args := make([]any, 0, len(syncTypes)+1)
	args = append(args, resultID)
	for i, t := range syncTypes {
		ph[i] = "?"
		args = append(args, t)
	}
	var n int
	if err := q.QueryRowContext(ctx, rebind(
		`SELECT COUNT(*) FROM result_fingerprints WHERE result_id = ? AND fp_type IN (`+strings.Join(ph, ",")+`)`), args...).Scan(&n); err != nil {
		return false, fmt.Errorf("probe result fingerprints %s: %w", resultID, err)
	}
	return n < expected, nil
}

// shapesOfResultTx answers one result's typed shape identities for
// claim release/probe paths: the STORED facts when they exist (the
// complete truth — plugin types included), else the computed sync
// facts (a legacy result that predates the facts table; its plugin
// types never existed, so the sync set is the whole shape).
func (s *Service) shapesOfResultTx(ctx context.Context, q factsQuerier, rebind func(string) string, cfg FingerprintConfig, in matchInput) []fpShape {
	facts, err := resultFactsTx(ctx, q, rebind, in.resultID)
	if err != nil {
		return nil // a read failure must not fail the caller's release; the typed claims stay
	}
	if len(facts) == 0 {
		// the seed is compute-only (the sync detectors write nothing; their
		// facts are written by SeedResultFingerprintsTx), so it runs on the
		// caller's context: a detector that honours it sees the request's end
		out := make([]fpShape, 0, len(BuiltinFingerprintTypes))
		for _, f := range s.syncDetectorFacts(ctx, FactSeedInput{
			ProjectID: in.project, ResultID: in.resultID, Status: in.status,
			Message: in.message, Trace: in.trace, StableKey: in.stableKey,
		}) {
			out = append(out, fpShape{fpType: f.Type, hash: f.Hash})
		}
		return out
	}
	out := make([]fpShape, 0, len(facts))
	for _, f := range facts {
		out = append(out, fpShape{fpType: f.Type, hash: f.Hash})
	}
	return out
}

// detectorTypesActive answers whether ANY of the detector's registered
// types is inside the active set — the detector-granularity skip's
// probe (add-assertion-strict): compute-when-active is honored at
// DETECTOR granularity, so a whole-detector miss costs zero renders.
func detectorTypesActive(d Detector, active map[string]bool) bool {
	for _, t := range d.Types() {
		if active[t.Name] {
			return true
		}
	}
	return false
}

// SeedFingerprintsIfMissing heals one result's ACTIVE facts when its
// fact set is incomplete (the consumer's pre-match step: results
// ingested before this change, before a type was enabled, or with the
// ingest stamp briefly unwired get their facts before matching runs —
// claims-for-every-type then covers them too). The expected set is
// the project's activeSyncTypes answer (the owner's dynamic count:
// the landed five-type probe becomes the ACTIVE set's count). One tx
// per call, idempotent (per-type ON CONFLICT DO NOTHING), and a no-op
// probe on the happy path.
func (s *Service) SeedFingerprintsIfMissing(ctx context.Context, in FactSeedInput) error {
	cfg := s.fpCfgFor(ctx, s.db.Read, in.ProjectID)
	in.ActiveSync = s.activeSyncTypes(cfg)
	missing, err := resultFactsIncompleteTx(ctx, s.db.Read, s.db.Rebind, in.ResultID, in.ActiveSync)
	if err != nil {
		return err
	}
	if !missing {
		return nil
	}
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := s.SeedResultFingerprintsTx(ctx, tx, in); err != nil {
		return err
	}
	return tx.Commit()
}

// confirmedShapes builds the members pass's attach key set for one
// confirmed suggestion: the row's own (type, hash) plus EVERY stored
// PRIMARY-role type's hash of the seed result (the X7 enrichment — the
// N-1 historical members of the shape probe their own generation's
// hash, whatever the project currently selects). ROLE LAW
// (add-detector-interface): suggest-role types (the message identity)
// NEVER enter the attach map — a suggest type's claims are routing
// hints for the suggestion tier, not attach keys. Routing the members
// pass through one would point a result whose anchor shapes are
// foreign (a retry attempt with a longer raise chain: its bottom and
// case_bottom differ, its case-scoped keys belong to another case) at
// whichever defect last confirmed within the MESSAGE family — the
// resolve gate would rightly refuse the wrong target, and the result
// would never reach its own defect (the equivalence oracle's finding:
// exactly one such attempt dropped per family).
func (s *Service) confirmedShapes(ctx context.Context, project, resultID, fpType, fingerprint, defectID string) map[fpShape]string {
	out := map[fpShape]string{}
	if fingerprint != "" {
		out[fpShape{fpType: fpTypeOrTop(fpType), hash: fingerprint}] = defectID
	}
	if resultID != "" {
		if facts, err := resultFactsTx(ctx, s.db.Read, s.db.Rebind, resultID); err == nil {
			for _, f := range facts {
				if f.Hash == "" || s.detectors.TypeRole(f.Type) == RoleSuggest {
					continue // an empty hash never enters; neither does a suggest-only shape
				}
				out[fpShape{fpType: f.Type, hash: f.Hash}] = defectID
			}
		}
	}
	return out
}

// StorePluginFacts writes ONE hook answer's async-typed facts (the
// async consumer's post-hook step, its own transaction — never the
// ingest tx). THE SEAM FLIP (add-async-detector-substrate): the
// answer field is READ AS A KEY (readable, ≤512B, valid UTF-8 — the
// Key-cap law); the HOST computes the stored hash
// (HostHashKey — hex(sha256(domainTag(type, detector_id, fp_gen) ||
// key))), so no producer ever mints a stored hash. Every row stamps
// its FULL identity: the PRODUCING hook's id (or the registered async
// detector's) + its current generation marker (” until a bump
// exists). Only types the project's policy gated on are stored (the
// settings gate; sync-detector names and malformed type names from a
// hook are ignored via the registry's placement answer — a plugin may
// name shapes in the async family, never the builtin vocabulary),
// existing rows are never rewritten (facts are frozen at first write;
// a plugin version change re-keys through its own identity), and THE
// CAP (triage.detector_max_types) truncates a result's async facts
// beyond the cap with a rate-limited log (the truncate-with-log: a
// producer registering more types than the cap never grows rows past
// it — the per-failure stored count rides this store gate). Answers
// how many rows landed (the report/log surface).
//
// JS ROWS (add-js-detector-runtime) store through the same gate under
// (row id, composite tag) — the resolver's identity, resolved per type
// here or handed in PINNED by the CPU-pool run (jsrun.go: the tag the
// job ran under, whatever an activation did meanwhile).
func (s *Service) StorePluginFacts(ctx context.Context, project string, facts []ResultTypedFingerprints) (int, error) {
	return s.storeAsyncFacts(ctx, project, facts, nil)
}

// storeAsyncFacts is StorePluginFacts' engine: pinned names carry the
// identity the caller fixed (nil = resolve each type's own).
func (s *Service) storeAsyncFacts(ctx context.Context, project string, facts []ResultTypedFingerprints, pinned map[string]asyncIdentity) (int, error) {
	stored := 0
	if len(facts) == 0 {
		return 0, nil
	}
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()
	now := nowMillis()
	// The settings gate, resolved ONCE per call (a call is one batch's
	// hook answer for one project): only gated-on plugin types store.
	enabled := map[string]bool{}
	for _, t := range s.fpCfgFor(ctx, s.db.Read, project).PluginTypes {
		enabled[t] = true
	}
	if len(enabled) == 0 {
		return 0, nil
	}
	// The identities resolve once per producer this call — through the
	// transaction, so the gen a row stamps shares the store's snapshot. A
	// PINNED name keeps the identity its run fixed.
	idOf := map[string]asyncIdentity{}
	identityFor := func(fpType string) (asyncIdentity, bool) {
		if id, ok := pinned[fpType]; ok {
			return id, true
		}
		if id, ok := idOf[fpType]; ok {
			return id, true
		}
		id, owned := s.asyncIdentityTx(ctx, tx, s.db.Rebind, project, fpType)
		if owned {
			idOf[fpType] = id
		}
		return id, owned
	}
	// THE CAP's per-result counter: distinct async types already written
	// for this result — the in-call set PLUS the rows earlier calls
	// stored (one lazy indexed count per result per call, loaded when a
	// NEW type first appears; rows from earlier calls ride the frozen-
	// at-first-write law — a re-answer never duplicates).
	typesOf := map[string]map[string]bool{}
	asyncCount := map[string]int{}
	for _, rf := range facts {
		if typesOf[rf.ResultID] == nil {
			typesOf[rf.ResultID] = map[string]bool{}
		}
		for _, f := range rf.Facts {
			// THE REGISTRY GATE (the vocabulary law — placement answered by
			// IsAsyncType, never the prefix): a hook's answer stores only
			// under an async placement — a builtin/sync name (the windows,
			// the message identity) or an unknown spelling never lands
			// through the async path, and the settings gate must have
			// enabled the type besides.
			if !s.detectors.IsAsyncType(f.Type) || !enabled[f.Type] {
				continue
			}
			// THE KEY-CAP LAW: the answer is a readable key — anything else
			// (empty, oversize, invalid UTF-8) contributes nothing.
			if !ValidProducerKey(f.Hash) {
				s.capWarn(project, f.Type, "a producer answer failed the Key-cap law (non-empty, ≤512B, valid UTF-8) — its fact stores nothing")
				continue
			}
			// THE PRODUCER: the type's FULL identity resolves (registered async
			// detector, attached hook, or a JS detectors row — the pinned one
			// when the caller fixed it); an unowned type never stores (the
			// unregistered classification's store-side twin).
			id, owned := identityFor(f.Type)
			if !owned {
				continue
			}
			// THE CAP: stored async types per failure beyond the builtins ≤
			// detector_max_types — the overflow drops with a rate-limited
			// log (the millions bar's async ceiling, enforced where rows
			// would appear; the count spans earlier calls too — the stored
			// count never exceeds the cap).
			if !typesOf[rf.ResultID][f.Type] {
				if _, cached := asyncCount[rf.ResultID]; !cached {
					var n2 int
					if cerr := tx.QueryRowContext(ctx, s.db.Rebind(
						`SELECT COUNT(DISTINCT fp_type) FROM result_fingerprints WHERE result_id = ? AND detector_id <> ''`),
						rf.ResultID).Scan(&n2); cerr != nil {
						return 0, fmt.Errorf("cap probe %s: %w", rf.ResultID, cerr)
					}
					asyncCount[rf.ResultID] = n2
				}
				if asyncCount[rf.ResultID]+len(typesOf[rf.ResultID]) >= s.cfg.DetectorMaxTypes {
					s.capWarn(project, f.Type, fmt.Sprintf("the detector cap (triage.detector_max_types=%d) dropped this type's fact — the stored async types per failure stay beyond the builtins at most the cap", s.cfg.DetectorMaxTypes))
					continue
				}
			}
			res, err := tx.ExecContext(ctx, s.db.Rebind(
				`INSERT INTO result_fingerprints (result_id, org_id, project_id, fp_type, detector_id, fp_gen, hash, created_at)
				 VALUES (?, (SELECT COALESCE(org_id,'org_00000000000000000000000001') FROM test_results WHERE id = ?), ?, ?, ?, ?, ?, ?)
				 ON CONFLICT (result_id, fp_type, detector_id, fp_gen) DO NOTHING`),
				rf.ResultID, rf.ResultID, project, f.Type, id.producer, id.gen, HostHashKey(f.Type, id.producer, id.gen, f.Hash), now)
			if err != nil {
				return 0, fmt.Errorf("store plugin fingerprint %s [%s]: %w", rf.ResultID, f.Type, err)
			}
			if n, _ := res.RowsAffected(); n > 0 {
				stored++
				typesOf[rf.ResultID][f.Type] = true
			}
		}
	}
	if stored == 0 {
		return 0, nil
	}
	return stored, tx.Commit()
}

// capWarn logs a cap/Key-cap drop, rate-limited per (project, type) —
// a producer that persistently overflows logs once per window, never
// per result (the hookFallbackWarn discipline).
func (s *Service) capWarn(project, fpType, why string) {
	s.hookFallbackWarn(fpType+"@"+project, why)
}

// ResultTypedFingerprints is one hook answer: a result plus its
// plugin-typed facts.
type ResultTypedFingerprints struct {
	ResultID string             `json:"resultId"`
	Facts    []TypedFingerprint `json:"facts"`
}
